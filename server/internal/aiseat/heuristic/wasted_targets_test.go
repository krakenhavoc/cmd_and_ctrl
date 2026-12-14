package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// wasted_targets_test.go is #3615's Config.PriceWastedTargets: an
// instant's or a sorcery's pick that removes nothing.

func noWastedTargets() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.PriceWastedTargets = false
	return heuristic.NewWithConfig(c)
}

// myGrip is the bot's Krosan Grip-like removal: an instant that declares
// only that it removes, so the wire does not say it destroys.
func myGrip(id string) protocol.CardView {
	c := spell(id, 0, "Krosan Grip", "{2}{G}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	return c
}

// The arena's case: an opponent's indestructible God and a smaller
// creature at another seat. Removal goes at the creature it can remove;
// with the price off it goes at the God.
func TestRemovalPrefersWhatItCanRemoveOverAnIndestructibleGod(t *testing.T) {
	god := creature(cardID(1), 1, "Purphoros", 6, 5, func(c *protocol.CardView) {
		c.Abilities = []string{"indestructible"}
	})
	bear := creature(cardID(2), 2, "Bear", 3, 3)
	mine := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myGrip(mine))), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{god, bear}, manaLands(3, 0, 100)...)...),
		withTurn(5, 0, "precombat_main"),
	)
	in := input(0, v, passMove(0),
		castMove(t, 0, mine, "Grip the God", cardTarget(god.InstanceID)),
		castMove(t, 0, mine, "Grip the Bear", cardTarget(bear.InstanceID)))
	// #6596: the choice of target, not its timing; instant removal is
	// otherwise held for an opponent's turn in the bot's own main phase.
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != "Grip the Bear" {
		t.Errorf("the heuristic chose %q, want the Bear it can remove", got)
	}
	if got := chose(t, in, decide(t, noWastedTargets(), in)); got != "Grip the God" {
		t.Errorf("with PriceWastedTargets off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// With only an opponent's indestructible commander to point at, the
// removal is held.
func TestRemovalIsHeldWhenOnlyAnIndestructibleTargetIsOffered(t *testing.T) {
	god := creature(cardID(1), 1, "Purphoros", 6, 5, func(c *protocol.CardView) {
		c.Abilities = []string{"indestructible"}
		c.IsCommander = true
	})
	mine := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myGrip(mine))), newSeat(1)},
		withBattlefield(append([]protocol.CardView{god}, manaLands(3, 0, 100)...)...),
		withTurn(5, 0, "precombat_main"),
	)
	in := input(0, v, passMove(0), castMove(t, 0, mine, "Grip the God", cardTarget(god.InstanceID)))
	on := rankValue(t, heuristic.New(), in, "Grip the God")
	off := rankValue(t, noWastedTargets(), in, "Grip the God")
	if !(on < off) {
		t.Errorf("Grip at an indestructible God priced %.3f, want below the old %.3f", on, off)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to keep its removal", got)
	}
}

// A repeatable modal spell that returns the same creature three times is
// one bounce, not three: the bot returns it once and draws two.
func TestOneCreatureReturnedThriceIsReturnedOnce(t *testing.T) {
	bear := creature(cardID(1), 1, "Bear", 2, 2)
	id := cardID(20)
	c := spell(id, 0, "Mystic Confluence", "{3}{U}{U}")
	c.Modes = &protocol.ModeSpecView{Min: 3, Max: 3, Repeatable: true, Options: []protocol.ModeOptionView{
		{Label: "Return target creature to its owner's hand."},
		{Label: "Draw a card.", Purpose: &protocol.PurposeView{Draws: 1, Answers: &[]string{"value"}}},
	}}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(c)), newSeat(1)},
		withBattlefield(append([]protocol.CardView{bear}, manaLands(5, 0, 100)...)...),
		withTurn(5, 0, "precombat_main"),
	)
	bounce := func(label string, modes []int, picks int) legal.Move {
		m := castMove(t, 0, id, label)
		targets := make([]map[string]any, 0, picks)
		for i := 0; i < picks; i++ {
			targets = append(targets, map[string]any{"kind": "card", "id": bear.InstanceID, "mode": i})
		}
		m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "modes": modes, "targets": targets})
		return m
	}
	in := input(0, v, passMove(0),
		bounce("Return the Bear three times", []int{0, 0, 0}, 3),
		bounce("Return the Bear and draw two", []int{0, 1, 1}, 1),
		bounce("Draw three", []int{1, 1, 1}, 0))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Return the Bear and draw two" {
		t.Errorf("the heuristic chose %q, want one return and two cards", got)
	}
	const thrice = "Return the Bear three times"
	on, off := rankValue(t, heuristic.New(), in, thrice), rankValue(t, noWastedTargets(), in, thrice)
	if !(on < off/2) {
		t.Errorf("one Bear returned three times priced %.3f, want well under the three removals' %.3f", on, off)
	}
	if got := chose(t, in, decide(t, noWastedTargets(), in)); got != thrice {
		t.Errorf("with PriceWastedTargets off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// The arena's later case: two creatures to return. Returning one of them
// twice loses to returning each once and drawing a card.
func TestTwoReturnsAndACardBeatReturningOneCreatureTwice(t *testing.T) {
	bear := creature(cardID(1), 1, "Bear", 2, 2)
	ogre := creature(cardID(2), 2, "Ogre", 3, 3)
	id := cardID(20)
	c := spell(id, 0, "Mystic Confluence", "{3}{U}{U}")
	c.Modes = &protocol.ModeSpecView{Min: 3, Max: 3, Repeatable: true, Options: []protocol.ModeOptionView{
		{Label: "Return target creature to its owner's hand."},
		{Label: "Draw a card.", Purpose: &protocol.PurposeView{Draws: 1, Answers: &[]string{"value"}}},
	}}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(c)), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{bear, ogre}, manaLands(5, 0, 100)...)...),
		withTurn(5, 0, "precombat_main"),
	)
	cast := func(label string, modes []int, picks ...string) legal.Move {
		m := castMove(t, 0, id, label)
		targets := make([]map[string]any, 0, len(picks))
		for i, p := range picks {
			targets = append(targets, map[string]any{"kind": "card", "id": p, "mode": i})
		}
		m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "modes": modes, "targets": targets})
		return m
	}
	in := input(0, v, passMove(0),
		cast("Return the Ogre twice", []int{0, 0, 0}, bear.InstanceID, ogre.InstanceID, ogre.InstanceID),
		cast("Return both and draw", []int{0, 0, 1}, bear.InstanceID, ogre.InstanceID))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Return both and draw" {
		t.Errorf("the heuristic chose %q, want both returned and a card", got)
	}
	if got := chose(t, in, decide(t, noWastedTargets(), in)); got != "Return the Ogre twice" {
		t.Errorf("with PriceWastedTargets off the heuristic chose %q; the test no longer shows the difference", got)
	}
}
