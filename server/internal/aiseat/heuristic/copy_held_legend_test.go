package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// copy_held_legend_test.go is #7575: a cast that copies its target
// (Stolen Identity and its cipher copies) reads the legend rule
// (Config.CastCopiesReadLegends).

const widowName = "Black Widow, Daring Operative"

func withoutHeldLegendCopies() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.CastCopiesReadLegends = false })
}

func stolenIdentity(id string, declared bool) protocol.CardView {
	c := spell(id, 0, "Stolen Identity", "{4}{U}{U}")
	c.TypeLine = "Sorcery"
	if declared {
		c.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, MakesTokenCopy: true}}}
	}
	return c
}

// widow is Black Widow, 3/4 menace, mv 5, with her two triggered rows; a
// token copy when mine.
func widow(id string, controller int, opts ...cardOpt) protocol.CardView {
	c := creature(id, controller, widowName, 3, 4, keywords("menace"))
	c.TypeLine, c.ManaCost = "Legendary Creature — Human Spy Hero", "{4}{B}"
	c.AbilityRows = []protocol.AbilityRowView{
		{Kind: "triggered", Label: "When Black Widow enters, mill three cards."},
		{Kind: "triggered", Label: "Whenever Black Widow deals combat damage to a player, each opponent loses life equal to the number of creature cards in your graveyard."},
	}
	if controller == 0 {
		c.TypeLine, c.IsToken = "Token "+c.TypeLine, true
	}
	for _, o := range opts {
		o(&c)
	}
	return c
}

// cipherWindow is the offer of a free cipher copy at combat damage: the
// copy in exile, castable until the bot passes, at each opposing creature.
func cipherWindow(t *testing.T, declared bool, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	id := cardID(90)
	copied := stolenIdentity(id, declared)
	copied.ExilePlay = &protocol.ExilePlayView{Player: seatID(0).String(), ClosesOnPass: true}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(board, manaLands(6, 0, 100)...)...),
		withExile(copied), withTurn(9, 0, "combat_damage"))
	return copyInput(t, v, id, "exile", board)
}

// handWindow is the same cast from hand in the bot's main phase.
func handWindow(t *testing.T, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	id := cardID(90)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(stolenIdentity(id, true))), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(board, manaLands(6, 0, 100)...)...), withTurn(9, 0, "precombat_main"))
	return copyInput(t, v, id, "hand", board)
}

func copyInput(t *testing.T, v protocol.GameView, id, zone string, board []protocol.CardView) aiseat.Input {
	t.Helper()
	moves := []legal.Move{passMove(0)}
	for _, c := range board {
		if c.Controller == seatID(0).String() {
			continue
		}
		m := castMove(t, 0, id, "copy "+c.Name)
		m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": zone, "targets": []map[string]string{cardTarget(c.InstanceID)}})
		moves = append(moves, m)
	}
	return input(0, v, moves...)
}

// widowBoard is data56's seed 7710001 at turn 9's combat damage, as #7575
// lists it: the bot's Black Widow token from the first Stolen Identity and
// Memory Guardian carrying the cipher, and the opponents' creatures.
func widowBoard(mine ...protocol.CardView) []protocol.CardView {
	return append(mine,
		creature(cardID(2), 0, "Memory Guardian", 3, 4, keywords("flying"), tapped()),
		widow(cardID(10), 1),
		creature(cardID(11), 3, "Resilient Wanderer", 2, 3, keywords("first strike")),
		creature(cardID(12), 3, "Scalding Salamander", 2, 1),
		creature(cardID(13), 3, "Audacious Infiltrator", 3, 1),
		creature(cardID(14), 1, "Miasmic Mummy", 2, 2),
	)
}

const copyWidow = "copy " + widowName

func TestCipherCopyPassesUpALegendTheBotHas(t *testing.T) {
	in := cipherWindow(t, true, widowBoard(widow(cardID(1), 0))...)
	got := chose(t, in, decide(t, heuristic.New(), in))
	if got == copyWidow || got == "Pass priority" {
		t.Errorf("the heuristic chose %q, want a copy the legend rule leaves", got)
	}
	if v := rankValue(t, heuristic.New(), in, copyWidow); v != 0 {
		t.Errorf("a second Black Widow is worth %.2f, want nothing gained", v)
	}
	if got := chose(t, in, decide(t, withoutHeldLegendCopies(), in)); got != copyWidow {
		t.Errorf("with the switch off the heuristic chose %q: the test shows nothing", got)
	}
}

// With nothing else to copy, the free copy is declined and the card stays
// in hand.
func TestAHeldLegendAloneIsNotCopied(t *testing.T) {
	board := []protocol.CardView{widow(cardID(1), 0), widow(cardID(10), 1)}
	for name, in := range map[string]aiseat.Input{"cipher": cipherWindow(t, true, board...), "hand": handWindow(t, board...)} {
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
			t.Errorf("%s: the heuristic chose %q, want to pass", name, got)
		}
		if got := chose(t, in, decide(t, withoutHeldLegendCopies(), in)); got != copyWidow {
			t.Errorf("%s: with the switch off the heuristic chose %q: the test shows nothing", name, got)
		}
	}
}

// Echo Storm also declares the token it makes: that token is the copy the
// legend rule takes, so it is not counted beside the pick.
func TestAHeldLegendsCopyIsNotAlsoAToken(t *testing.T) {
	board := []protocol.CardView{widow(cardID(1), 0), widow(cardID(10), 1)}
	in := cipherWindow(t, true, board...)
	in.View.Exile.Cards[0].Purpose.Tokens = 1
	if v := rankValue(t, heuristic.New(), in, copyWidow); v != 0 {
		t.Errorf("a second Black Widow is worth %.2f, want nothing gained", v)
	}
}

// The legend rule reads one player's legendary permanents of one name
// (CR 704.5j): none of these picks changes price.
func TestTheLegendRuleLeavesOtherCopiesTheirPrice(t *testing.T) {
	plain := func(c *protocol.CardView) { c.TypeLine = "Creature — Human Spy Hero" }
	renamed := func(c *protocol.CardView) { c.Name = "Black Widow, Super Spy" }
	indestructible := func(c *protocol.CardView) { c.Abilities = append(c.Abilities, "indestructible") }
	for name, board := range map[string][]protocol.CardView{
		"the bot has none":            {widow(cardID(10), 1)},
		"another opponent has one":    {widow(cardID(1), 2), widow(cardID(10), 1)},
		"neither is legendary":        {widow(cardID(1), 0, plain), widow(cardID(10), 1, plain)},
		"the bot's isn't legendary":   {widow(cardID(1), 0, plain), widow(cardID(10), 1)},
		"the bot's has another name":  {widow(cardID(1), 0, renamed), widow(cardID(10), 1)},
		"an indestructible non-match": {widow(cardID(10), 1, indestructible)},
	} {
		for zone, in := range map[string]aiseat.Input{"cipher": cipherWindow(t, true, board...), "hand": handWindow(t, board...)} {
			on, off := rankValue(t, heuristic.New(), in, copyWidow), rankValue(t, withoutHeldLegendCopies(), in, copyWidow)
			if on != off {
				t.Errorf("%s, %s: priced %.3f with the switch on and %.3f off, want no change", name, zone, on, off)
			}
		}
	}
	// "Except it isn't legendary" declares no plain copy.
	in := cipherWindow(t, false, widowBoard(widow(cardID(1), 0))...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != copyWidow {
		t.Errorf("a copy that isn't legendary: the heuristic chose %q, want the Black Widow", got)
	}
}

// What the legend rule leaves is still worth something: a better copy than
// the one the bot has, an enters effect, a dies effect.
func TestACopyOfAHeldLegendKeepsWhatTheLegendRuleLeaves(t *testing.T) {
	shrunk := func(c *protocol.CardView) {
		c.Counters = map[string]int{"-1/-1": 2}
		c.Power, c.Toughness = 1, 2
	}
	draws := func(c *protocol.CardView) { c.Purpose = &protocol.PurposeView{Draws: 2} }
	drains := func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "When this creature dies, each opponent loses 3 life.",
			Purpose: &protocol.PurposeView{Fires: "self_dies", LoseLifeEachOpponent: 3}}}
	}
	payoff := creature(cardID(3), 0, "Blood Artist", 0, 1, func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Whenever another creature dies, each opponent loses 1 life.",
			Purpose: &protocol.PurposeView{DeathPayoff: true, LoseLifeEachOpponent: 1}}}
	})
	for name, board := range map[string][]protocol.CardView{
		"the bot's is shrunk":      {widow(cardID(1), 0, shrunk), widow(cardID(10), 1)},
		"the bot's is held down":   {widow(cardID(1), 0, func(c *protocol.CardView) { c.Restrictions = []string{"cant_attack", "cant_block"} }), widow(cardID(10), 1)},
		"it draws as it enters":    {widow(cardID(1), 0, draws), widow(cardID(10), 1, draws)},
		"it drains as it dies":     {widow(cardID(1), 0, drains), widow(cardID(10), 1, drains)},
		"the bot's rows pay on it": {payoff, widow(cardID(1), 0), widow(cardID(10), 1)},
	} {
		in := cipherWindow(t, true, board...)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != copyWidow {
			t.Errorf("%s: the heuristic chose %q, want the copy", name, got)
		}
		on, off := rankValue(t, heuristic.New(), in, copyWidow), rankValue(t, withoutHeldLegendCopies(), in, copyWidow)
		if on >= off {
			t.Errorf("%s: worth %.2f, a whole new Black Widow %.2f: want less", name, on, off)
		}
	}
	// A tapped one untaps, and an opponent's restriction or counter on
	// the copied legend is not copied: neither makes the pick worth more.
	in := cipherWindow(t, true, widow(cardID(1), 0, tapped(), sick()), widow(cardID(10), 1, func(c *protocol.CardView) {
		c.Counters = map[string]int{"+1/+1": 3}
		c.Power, c.Toughness = 6, 7
	}))
	if v := rankValue(t, heuristic.New(), in, copyWidow); v != 0 {
		t.Errorf("a tapped Widow and a grown one to copy: worth %.2f, want nothing", v)
	}
}
