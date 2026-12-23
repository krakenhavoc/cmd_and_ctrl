package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_stops_test.go is #7319's Config.TapStopsAttackers: a tapper taps
// the attacker it stops, charged only for the other attackers it would
// have blocked, and never taps the bot's own permanent. The board is
// data33's cube 734104 A, seat 0, turn 11: Giant Killer at 9 life,
// Goldspan Dragon untapped at its controller's beginning of combat.

const giantKillerRow = "{1}{W}, {T}: Tap target creature."

func tapKeepsAttacker() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.TapStopsAttackers = false
	return heuristic.NewWithConfig(c)
}

func giantKiller(id string) protocol.CardView {
	return creature(id, 0, "Giant Killer", 1, 2, func(c *protocol.CardView) {
		c.TypeLine = "Creature — Human Peasant"
		c.ManaCost = "{W}"
		c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: giantKillerRow, ManaCost: "{1}{W}", TapCost: true}}
	})
}

func goldspan(id string, controller int) protocol.CardView {
	return creature(id, controller, "Goldspan Dragon", 5, 7, func(c *protocol.CardView) {
		c.TypeLine = "Creature — Dragon"
		c.ManaCost = "{3}{R}{R}"
		c.Abilities = []string{"flying", "haste", "reach"}
	})
}

func giantKillerMove(t *testing.T, src, target, label string) legal.Move {
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: label, Source: uuid.MustParse(src),
		Params: mustJSON(t, map[string]any{
			"source_card_id": src, "ability_index": 0,
			"targets": []map[string]string{{"kind": "card", "id": target}},
		}),
	}
}

func TestATapperTapsTheFlierItCannotBlock(t *testing.T) {
	gk, dragon := giantKiller(cardID(1)), goldspan(cardID(2), 1)
	sick := func(c protocol.CardView) protocol.CardView { c.SummoningSick = true; return c }
	tapped := func(c protocol.CardView) protocol.CardView { c.Tapped = true; return c }
	board := withBattlefield(gk, dragon, land(cardID(3), 0), land(cardID(4), 0),
		// Seat 1's other creatures, as on turn 11.
		creature(cardID(5), 1, "Raven of Fell Omens", 1, 2, keywords("flying")),
		tapped(creature(cardID(6), 1, "Deathbloom Ritualist", 3, 5)),
		sick(creature(cardID(7), 1, "Vein Ripper", 6, 5, keywords("flying"))),
		sick(creature(cardID(8), 1, "Kiln Fiend", 7, 2)),
		// The bot's.
		creature(cardID(9), 0, "High Priest of Penance", 1, 1),
		creature(cardID(10), 0, "Soul Scourge", 5, 2, keywords("flying", "haste")),
		tapped(creature(cardID(11), 0, "Pegasus Courser", 1, 3)))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(9)), newSeat(1, withLife(19)), newSeat(2), newSeat(3)},
		board, withTurn(11, 1, "begin_combat"))
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0), giantKillerMove(t, gk.InstanceID, dragon.InstanceID, "tap Goldspan Dragon"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "tap Goldspan Dragon" {
		t.Errorf("at 9 life before Goldspan Dragon's attack the heuristic chose %q, want the tap", got)
	}
	// #7319's bug, kept runnable: the 1/2 is charged as the blocker for
	// the flier it taps.
	if got := chose(t, in, decide(t, tapKeepsAttacker(), in)); got != "Pass priority" {
		t.Errorf("with TapStopsAttackers off the heuristic chose %q, want the old pass", got)
	}
}

func TestATapperDoesNotTapItsOwnCreature(t *testing.T) {
	// The end step before the bot's turn, mana left over: the old leftover
	// window took the tap at its own Giant Killer.
	gk := giantKiller(cardID(1))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(gk, land(cardID(3), 0), land(cardID(4), 0)), withTurn(11, 3, "end"))
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0), giantKillerMove(t, gk.InstanceID, gk.InstanceID, "tap Giant Killer"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to pass: tapping its own creature stops nothing", got)
	}
	// #7319's bug, kept runnable: the leftover window takes the tap at
	// the flat price.
	if got := chose(t, in, decide(t, tapKeepsAttacker(), in)); got != "tap Giant Killer" {
		t.Errorf("with TapStopsAttackers off the heuristic chose %q, want the old self-tap", got)
	}
}
