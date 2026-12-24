package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// empty_when_test.go pins Config.RefuseEmptyWhen (#7613): a row is not
// activated on the board where it declares it does nothing.

// emptyWhenRow gives c the activated row a card declares EmptyWhen on.
func emptyWhenRow(c protocol.CardView, label, cost string, p protocol.PurposeView) protocol.CardView {
	c.ManaAbilities = nil
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: label, ManaCost: cost, Purpose: &p}}
	return c
}

// emptyWhenCase checks what today's heuristic does with move, and that
// with the switch off it is activated.
func emptyWhenCase(t *testing.T, v protocol.GameView, move legal.Move, refused bool) {
	t.Helper()
	in := input(0, v, passMove(0), move)
	want := move.Label
	if refused {
		want = passMove(0).Label
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != want {
		t.Errorf("chose %q, want %q", got, want)
	}
	off := withConfig(func(c *heuristic.Config) {
		c.RefuseEmptyWhen = false
		// #7584's SinkWaitsOnOwnStack also holds an {X} sink behind the
		// bot's own pending item (Lazav's earlier copy), for another reason.
		c.SinkWaitsOnOwnStack = false
		// #7632's AnimateNeedsUntapped also declines animating a tapped
		// land that makes its own mana (Cactus Preserve), for another reason.
		c.AnimateNeedsUntapped = false
	})
	if got := chose(t, in, decide(t, off, in)); got != move.Label {
		t.Errorf("RefuseEmptyWhen off chose %q, want %q", got, move.Label)
	}
}

// judged-f1de7fdc-1591-s2: Cactus Preserve, tapped, animated in the bot's
// own main phase. A land that can still fight keeps its price.
func TestALandThatCannotFightIsNotAnimated(t *testing.T) {
	const label = "{3}: Until end of turn, this land becomes an X/X green Plant creature with reach."
	combat := []string{"begin_combat", "declare_attackers", "declare_blockers", "combat_damage", "postcombat_main", "end"}
	answers := []string{"animate"}
	for _, tc := range []struct {
		name     string
		active   int
		step     string
		upcoming []string
		edit     func(*protocol.CardView)
		refused  bool
	}{
		{"tapped, my main phase", 0, "precombat_main", combat, func(c *protocol.CardView) { c.Tapped = true }, true},
		{"untapped, my main phase", 0, "precombat_main", combat, func(*protocol.CardView) {}, false},
		{"after my combat", 0, "postcombat_main", []string{"end", "cleanup"}, func(*protocol.CardView) {}, true},
		{"a creature already", 0, "precombat_main", combat, func(c *protocol.CardView) { c.TypeLine, c.Tapped = "Land Creature — Plant", true }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			preserve := emptyWhenRow(land(cardID(1), 0), label, "{3}", protocol.PurposeView{Answers: &answers, EmptyWhen: "without_combat"})
			preserve.Name = "Cactus Preserve"
			tc.edit(&preserve)
			v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
				withBattlefield(preserve, land(cardID(10), 0), land(cardID(11), 0), land(cardID(12), 0)),
				withTurn(8, tc.active, tc.step), withUpcoming(tc.upcoming...))
			emptyWhenCase(t, v, activate(t, 0, cardID(1), "Cactus Preserve: "+label, nil), tc.refused)
		})
	}
}

// judged-5beb7d33-1551-s3: Lazav, the Multifarious activated on top of his
// own pending copy, which resolves last and takes over. The first copy
// keeps its price.
func TestACopyUnderAnEarlierOneIsNotMade(t *testing.T) {
	const label = "{X}: Lazav becomes a copy of target creature card in your graveyard with mana value X."
	lazav := emptyWhenRow(creature(cardID(1), 0, "Lazav, the Multifarious", 1, 3), label, "{X}", protocol.PurposeView{EmptyWhen: "under_own_copy"})
	board := func(items ...protocol.StackItemView) protocol.GameView {
		return newView([]protocol.PlayerView{newSeat(0, withGraveyard(
			creature(cardID(20), 0, "Copy Catchers", 2, 1), creature(cardID(21), 0, "Umbral Collar Zealot", 3, 2))), newSeat(1)},
			withBattlefield(lazav, land(cardID(10), 0), land(cardID(11), 0)),
			withStackItems(items...), withTurn(8, 1, "end"))
	}
	move := activate(t, 0, cardID(1), "Lazav, the Multifarious: "+label, map[string]any{
		"x_value": 2, "targets": []map[string]string{{"kind": "card", "id": cardID(21)}},
	})
	pending := protocol.StackItemView{
		ID: cardID(30), Kind: "activated", Controller: seatID(0).String(), SourceCardID: cardID(1), Label: label,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: cardID(20)}},
	}
	t.Run("one pending", func(t *testing.T) { emptyWhenCase(t, board(pending), move, true) })
	t.Run("none pending", func(t *testing.T) { emptyWhenCase(t, board(), move, false) })
}

// judged-14a6038e-621-s0: Ozolith, the Shattered Spire put a +1/+1 counter
// on itself. A creature takes the counter.
func TestNoCounterOnANoncreature(t *testing.T) {
	const label = "{1}{G}, {T}: Put a +1/+1 counter on target artifact or creature you control. Activate only as a sorcery."
	ozolith := emptyWhenRow(artifact(cardID(1), 0, "Ozolith, the Shattered Spire"), label, "{1}{G}", protocol.PurposeView{EmptyWhen: "on_noncreature"})
	vehicle := artifact(cardID(3), 0, "Smuggler's Copter")
	vehicle.TypeLine = "Artifact — Vehicle"
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(ozolith, creature(cardID(2), 0, "Grizzly Bears", 2, 2), vehicle, land(cardID(10), 0), land(cardID(11), 0)),
		withTurn(4, 0, "precombat_main"))
	at := func(id string) legal.Move {
		return activate(t, 0, cardID(1), "Ozolith, the Shattered Spire: "+label, map[string]any{
			"targets": []map[string]string{{"kind": "card", "id": id}},
		})
	}
	t.Run("itself", func(t *testing.T) { emptyWhenCase(t, v, at(cardID(1)), true) })
	t.Run("a creature", func(t *testing.T) { emptyWhenCase(t, v, at(cardID(2)), false) })
	t.Run("a Vehicle", func(t *testing.T) { emptyWhenCase(t, v, at(cardID(3)), false) })
}

// judged-c592e9ab-1878-s1: Geier Reach Sanitarium with an empty hand
// discards the card it draws. With a hand it loots, and with a graveyard
// plan the discard is the point.
func TestNoLootWithAnEmptyHand(t *testing.T) {
	const label = "{2}, {T}: Each player draws a card, then discards a card."
	reach := emptyWhenRow(land(cardID(1), 0), label, "{2}", protocol.PurposeView{Draws: 1, Discards: 1, EmptyWhen: "without_hand"})
	reach.Name = "Geier Reach Sanitarium"
	move := activate(t, 0, cardID(1), "Geier Reach Sanitarium: "+label, nil)
	board := func(seat protocol.PlayerView, more ...protocol.CardView) protocol.GameView {
		return newView([]protocol.PlayerView{seat, newSeat(1)},
			withBattlefield(append([]protocol.CardView{reach, land(cardID(10), 0), land(cardID(11), 0)}, more...)...),
			withTurn(13, 0, "precombat_main"))
	}
	t.Run("no hand", func(t *testing.T) { emptyWhenCase(t, board(newSeat(0, withLibraryCount(70))), move, true) })
	t.Run("a hand", func(t *testing.T) {
		emptyWhenCase(t, board(newSeat(0, withLibraryCount(70), withHand(land(cardID(20), 0)))), move, false)
	})
	t.Run("a graveyard plan", func(t *testing.T) {
		tail := creature(cardID(5), 0, "Mirko, Obsessive Theorist", 1, 3)
		tail.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Return target creature card from your graveyard to the battlefield."}}
		emptyWhenCase(t, board(newSeat(0, withLibraryCount(70)), tail), move, false)
	})
}
