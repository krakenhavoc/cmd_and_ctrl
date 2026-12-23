package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sac_kill_test.go pins Config.SacrificeKills (#6610): the drain kill at
// instant speed, with the tokens the deaths make, and where it is refused.

var noSacrificeKills = func(c *heuristic.Config) { c.SacrificeKills = false }

// pit is Spawning Pit: "Sacrifice a creature: Put a charge counter on this
// artifact", free.
func pit() protocol.CardView {
	c := permanentCard(cardID(3), "Spawning Pit", "Artifact")
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "Sacrifice a creature: Put a charge counter on this artifact", SacrificeOutlet: true}}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, SacrificeLabel: "a creature"}}
	return c
}

func permanentCard(id, name, typeLine string) protocol.CardView {
	c := creature(id, 0, name, 0, 0)
	c.TypeLine = typeLine
	return c
}

// elenda is Elenda, the Dusk Rose at power p.
func elenda(p int) protocol.CardView {
	c := creature(cardID(31), 0, "Elenda, the Dusk Rose", p, p)
	c.AbilityRows = []protocol.AbilityRowView{
		{Kind: "triggered", Label: "Put a +1/+1 counter on it", Purpose: &protocol.PurposeView{
			DeathPayoff: true, DeathPayoffAnyCreature: true, DeathPayoffOthersOnly: true, SourceCounters: 1}},
		{Kind: "triggered", Label: "A lifelink Vampire for each point of her power", Dies: true, Purpose: &protocol.PurposeView{
			Fires: "self_dies", TokensCounted: "source_power", CreatureTokenPower: 1, CreatureTokenToughness: 1}},
	}
	return c
}

// staticCard is seat controller's enchantment with one static row that stops deaths.
func staticCard(n, controller int, name, whose string, nontoken bool) protocol.CardView {
	c := creature(cardID(n), controller, name, 0, 0)
	c.TypeLine = "Enchantment"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "a static", StopsDeaths: &protocol.DeathStopView{Whose: whose, NontokenOnly: nontoken}}}
	return c
}

// sacWindow is a window on seat 1's turn with the Pit out: the bot may pass
// or sacrifice any of its creatures.
type sacWindow struct {
	seats []protocol.PlayerView
	board []protocol.CardView
	opts  []viewOpt
}

func (w sacWindow) decide(t *testing.T, pol *heuristic.Policy) (string, string) {
	t.Helper()
	board := append([]protocol.CardView{pit()}, w.board...)
	moves := []legal.Move{passMove(0)}
	for _, c := range board {
		if c.Controller == seatID(0).String() && strings.Contains(c.TypeLine, "Creature") {
			moves = append(moves, sacMove(t, 0, cardID(3), "sacrifice "+c.Name, c.InstanceID))
		}
	}
	seats := w.seats
	if seats == nil {
		seats = []protocol.PlayerView{newSeat(0), newSeat(1, withLife(6))}
	}
	opts := append([]viewOpt{withBattlefield(board...), withTurn(9, 1, "precombat_main")}, w.opts...)
	i, why := decideOn(t, pol, newView(seats, opts...), moves...)
	return moves[i].Label, why
}

func checkSac(t *testing.T, what string, w sacWindow, want string) {
	t.Helper()
	if got, why := w.decide(t, heuristic.New()); got != want {
		t.Errorf("%s: chose %q (%s), want %q", what, got, why, want)
	}
}

const passes = "Pass priority"

func table(lives ...int) []protocol.PlayerView {
	seats := []protocol.PlayerView{newSeat(0)}
	for i, n := range lives {
		seats = append(seats, newSeat(i+1, withLife(n)))
	}
	return seats
}

// Two Spirits and Zulaport Cutthroat, doubled by Teysa: the Spirits' and
// the Cutthroat's deaths drain 2 each. The last opponent at 6 dies on its
// own turn; at 7 the bot keeps its board.
func TestATableDrainKillIsMadeOnAnOpponentsTurn(t *testing.T) {
	zul := drainer(cardID(1), 0, "Zulaport Cutthroat", 1, 0)
	board := []protocol.CardView{teysa(cardID(30)), zul, spirit(cardID(5)), spirit(cardID(6))}
	kill := sacWindow{board: board}
	checkSac(t, "at 6", kill, "sacrifice Spirit")
	if got, why := kill.decide(t, withConfig(noSacrificeKills)); got != passes {
		t.Errorf("with the switch off chose %q (%s)", got, why)
	}
	checkSac(t, "one short", sacWindow{board: board, seats: table(7)}, passes)
	// A kill of one opponent of two is not worth the board here.
	checkSac(t, "one of two", sacWindow{board: board, seats: table(6, 30)}, passes)
	checkSac(t, "both", sacWindow{board: board, seats: table(6, 5)}, "sacrifice Spirit")

	angel := newSeat(1, withLife(1))
	angel.CantLose = []string{"life"}
	checkSac(t, "Platinum Angel", sacWindow{board: board, seats: []protocol.PlayerView{newSeat(0), angel}}, passes)

	for name, c := range map[string]protocol.CardView{
		"Rest in Peace":        staticCard(50, 1, "Rest in Peace", "all", false),
		"Leyline of the Void":  staticCard(50, 1, "Leyline of the Void", "opponents", true),
		"Hushbringer":          staticCard(50, 1, "Hushbringer", "all", false),
		"opposing BloodArtist": anyCreature(drainer(cardID(50), 1, "Blood Artist", 0, 1)),
	} {
		checkSac(t, name, sacWindow{board: append([]protocol.CardView{c}, board...)}, passes)
	}
	// Neither of these exiles the bot's own creatures.
	for name, c := range map[string]protocol.CardView{
		"its own Leyline of the Void":     staticCard(50, 0, "Leyline of the Void", "opponents", true),
		"an opponent's Yawgmoth's Agenda": staticCard(50, 1, "Yawgmoth's Agenda", "yours", false),
	} {
		checkSac(t, name, sacWindow{board: append([]protocol.CardView{c}, board...)}, "sacrifice Spirit")
	}
	mine := staticCard(50, 0, "Yawgmoth's Agenda", "yours", false)
	checkSac(t, "its own Yawgmoth's Agenda", sacWindow{board: append([]protocol.CardView{mine}, board...)}, passes)
	// Leyline of Sanctity stops no drain that doesn't target.
	checkSac(t, "each opponent past hexproof", sacWindow{board: board, seats: []protocol.PlayerView{newSeat(0), newSeat(1, withLife(6), withKeywords("hexproof"))}}, "sacrifice Spirit")

	// A Leyline or Kalitas across the table exiles cards, not tokens: a
	// third Spirit makes up for the Cutthroat, whose own death no longer
	// drains and who is never sacrificed.
	tokens := append([]protocol.CardView{staticCard(50, 1, "Leyline of the Void", "opponents", true), spirit(cardID(7))}, board...)
	checkSac(t, "three tokens under Leyline of the Void", sacWindow{board: tokens}, "sacrifice Spirit")
	checkSac(t, "three tokens one short", sacWindow{board: tokens, seats: table(7)}, passes)
	marked := append([]protocol.CardView{}, board...)
	marked[2].ExiledIfItDies = []string{"Lava Coil"}
	checkSac(t, "a Spirit marked by Lava Coil", sacWindow{board: marked}, passes)
}

func withKeywords(ks ...string) seatOpt {
	return func(p *protocol.PlayerView) { p.Keywords = ks }
}

func anyCreature(c protocol.CardView) protocol.CardView {
	c.AbilityRows[0].Purpose.DeathPayoffAnyCreature = true
	return c
}

// Blood Artist's drain targets: a seat with hexproof is out of its reach.
func TestATargetedDrainNeedsATarget(t *testing.T) {
	artist := anyCreature(drainer(cardID(1), 0, "Blood Artist", 0, 1))
	board := []protocol.CardView{teysa(cardID(30)), artist, spirit(cardID(5)), spirit(cardID(6))}
	checkSac(t, "open", sacWindow{board: board}, "sacrifice Spirit")
	for _, k := range []string{"hexproof", "shroud", "protection from everything", "protection from each of your opponents"} {
		checkSac(t, k, sacWindow{board: board, seats: []protocol.PlayerView{newSeat(0), newSeat(1, withLife(6), withKeywords(k))}}, passes)
	}
	// Doubled drains of 2 go to one seat each: three deaths can't split 6
	// into 3 and 3.
	checkSac(t, "3 and 3", sacWindow{board: board, seats: table(3, 3)}, passes)
	checkSac(t, "2 and 3", sacWindow{board: board, seats: table(2, 3)}, "sacrifice Spirit")
}

// judged-1fead797-1582-s2's shape: the deaths before hers grow Elenda, and
// her Vampires are fodder too. She is fed only after the fodder, once the
// counters are on her.
func TestElendasVampiresCountAsFodder(t *testing.T) {
	artist := anyCreature(drainer(cardID(1), 0, "Blood Artist", 0, 1))
	board := []protocol.CardView{teysa(cardID(30)), artist, elenda(1), spirit(cardID(5))}
	// The Spirit drains 2 and makes her 3/3, her death drains 2 and leaves
	// six Vampires for 12, and Blood Artist's own drains 2.
	kill := sacWindow{board: board, seats: table(18)}
	checkSac(t, "at 18", kill, "sacrifice Spirit")
	checkSac(t, "one short", sacWindow{board: board, seats: table(19)}, passes)

	fed := []protocol.CardView{teysa(cardID(30)), artist, elenda(3)}
	checkSac(t, "fodder gone", sacWindow{board: fed, seats: table(16)}, "sacrifice Elenda, the Dusk Rose")
	// With her counters still on the stack she waits.
	grow := protocol.StackItemView{ID: "g", Kind: "triggered", Controller: seatID(0).String(), SourceCardID: cardID(31),
		Label: "Elenda, the Dusk Rose — put a +1/+1 counter on it"}
	checkSac(t, "counters pending", sacWindow{board: fed, seats: table(16), opts: []viewOpt{withStackItems(grow)}}, passes)
}

// Pitiless Plunderer, priced below a Spirit, still goes after it: its
// Treasures come with each other death.
func TestADrainKillKeepsAPayoffForLast(t *testing.T) {
	zul := drainer(cardID(1), 0, "Zulaport Cutthroat", 1, 0)
	plunderer := creature(cardID(7), 0, "Pitiless Plunderer", 0, 1)
	plunderer.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Create a Treasure", Purpose: &protocol.PurposeView{
		Tokens: 1, DeathPayoff: true, DeathPayoffOthersOnly: true}}}
	checkSac(t, "a Spirit is left", sacWindow{board: []protocol.CardView{plunderer, teysa(cardID(30)), zul, spirit(cardID(5))}}, "sacrifice Spirit")
}

// The line runs to its end across decisions: the drains on the stack count,
// so with too few creatures left without them the bot still goes on, and
// once they are enough by themselves it stops.
func TestADrainKillCountsItsTriggersOnTheStack(t *testing.T) {
	zul := drainer(cardID(1), 0, "Zulaport Cutthroat", 1, 0)
	zul.AbilityRows[0].Label = "Each opponent loses 1 life"
	item := func(id string) protocol.StackItemView {
		return protocol.StackItemView{ID: id, Kind: "triggered", Controller: seatID(0).String(), SourceCardID: cardID(1),
			Label: "Zulaport Cutthroat — each opponent loses 1 life"}
	}
	board := []protocol.CardView{teysa(cardID(30)), zul, spirit(cardID(5))}
	two := withStackItems(item("a"), item("b"))
	checkSac(t, "6 with 2 pending", sacWindow{board: board, opts: []viewOpt{two}}, "sacrifice Spirit")
	checkSac(t, "7 with 2 pending", sacWindow{board: board, seats: table(7), opts: []viewOpt{two}}, passes)
	checkSac(t, "2 with 2 pending", sacWindow{board: board, seats: table(2), opts: []viewOpt{two}}, passes)
	checkSac(t, "6 with none", sacWindow{board: board}, passes)
}

// The deaths must not kill the bot first: Syr Konrad across the table deals
// it 1 for each.
func TestADrainKillTheBotDoesNotSurviveIsRefused(t *testing.T) {
	zul := drainer(cardID(1), 0, "Zulaport Cutthroat", 1, 0)
	konrad := konradOthers(cardID(50))
	konrad.Owner, konrad.Controller = seatID(1).String(), seatID(1).String()
	board := []protocol.CardView{teysa(cardID(30)), zul, spirit(cardID(5)), spirit(cardID(6)), konrad}
	seats := func(life int) []protocol.PlayerView {
		return []protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1, withLife(6))}
	}
	checkSac(t, "at 4 life", sacWindow{board: board, seats: seats(4)}, "sacrifice Spirit")
	checkSac(t, "at 3 life", sacWindow{board: board, seats: seats(3)}, passes)
}

// An outlet that costs mana is not a free one.
func TestAPaidOutletStartsNoDrainKill(t *testing.T) {
	zul := drainer(cardID(1), 0, "Zulaport Cutthroat", 1, 0)
	paid := pit()
	paid.AbilityRows[0].SacrificeOutlet = false
	paid.ActivatedAbilities[0].ManaCost = "{1}"
	v := newView(table(6), withBattlefield(paid, teysa(cardID(30)), zul, spirit(cardID(5)), spirit(cardID(6))), withTurn(9, 1, "precombat_main"))
	moves := []legal.Move{passMove(0), sacMove(t, 0, cardID(3), "sacrifice Spirit", cardID(5)), sacMove(t, 0, cardID(3), "sacrifice Spirit", cardID(6))}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Errorf("chose %q (%s)", moves[i].Label, why)
	}
}

// In its own main phase the refusals hold too: Rest in Peace out, and a
// one-seat kill the drains would make is not started.
func TestAMainPhaseDrainKillReadsRestInPeace(t *testing.T) {
	zul := drainer(cardID(1), 0, "Zulaport Cutthroat", 1, 0)
	board := []protocol.CardView{teysa(cardID(30)), zul, spirit(cardID(5)), spirit(cardID(6))}
	mine := []viewOpt{withTurn(9, 0, "postcombat_main")}
	checkSac(t, "main phase", sacWindow{board: board, seats: table(6, 30), opts: mine}, "sacrifice Spirit")
	rip := staticCard(50, 1, "Rest in Peace", "all", false)
	checkSac(t, "Rest in Peace", sacWindow{board: append([]protocol.CardView{rip}, board...), seats: table(6, 30), opts: mine}, passes)
}
