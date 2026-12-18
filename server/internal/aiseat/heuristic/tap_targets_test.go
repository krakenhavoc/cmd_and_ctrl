package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_targets_test.go is #6968's Config.PriceTapPicks: Drowner of Hope's
// "Sacrifice an Eldrazi Scion: Tap target creature." is worth what the
// tap stops, and nothing at a creature already tapped.

const drownerRow = "Sacrifice an Eldrazi Scion: Tap target creature."

func noTapPicks() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceTapPicks = false
	return heuristic.NewWithConfig(c)
}

func drowner(id string) protocol.CardView {
	return creature(id, 0, "Drowner of Hope", 5, 5, func(c *protocol.CardView) {
		c.TypeLine = "Creature — Eldrazi"
		c.ManaCost = "{5}{U}"
		c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: drownerRow}}
	})
}

func scion(id string) protocol.CardView {
	return creature(id, 0, "Eldrazi Scion", 1, 1, func(c *protocol.CardView) {
		c.TypeLine = "Token Creature — Eldrazi Scion"
		c.IsToken = true
	})
}

func steelbane(id string, controller int, tapped bool) protocol.CardView {
	return creature(id, controller, "Steelbane Hydra", 12, 12, func(c *protocol.CardView) {
		c.TypeLine = "Creature — Turtle Hydra"
		c.ManaCost = "{X}{G}{G}"
		c.Tapped = tapped
	})
}

func tapMove(t *testing.T, src, sac, target, label string) legal.Move {
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: label, Source: uuid.MustParse(src),
		Params: mustJSON(t, map[string]any{
			"source_card_id": src, "ability_index": 0,
			"sacrifice_ids": []string{sac},
			"targets":       []map[string]string{{"kind": "card", "id": target}},
		}),
	}
}

// bbcde329-1415-s3: in its own combat, after its attackers are declared,
// the bot sacrificed a Scion to tap a Steelbane Hydra that was already
// tapped, at +15.99. The tap stops nothing, so the bot passes.
func TestTheBotDoesNotTapACreatureAlreadyTapped(t *testing.T) {
	d, s := drowner(cardID(1)), scion(cardID(2))
	h := steelbane(cardID(3), 1, true)
	for _, tc := range []struct {
		name, step string
		active     int
	}{
		{"its own declare attackers", "declare_attackers", 0},
		{"its own first main", "precombat_main", 0},
		{"the Hydra's controller's first main", "precombat_main", 1},
	} {
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
			withBattlefield(d, s, h), withTurn(9, tc.active, tc.step))
		v.Turn.PriorityHolder = 0
		in := input(0, v, passMove(0), tapMove(t, d.InstanceID, s.InstanceID, h.InstanceID, "tap Steelbane Hydra"))
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
			t.Errorf("%s: the heuristic chose %q, want to pass: the Hydra is already tapped", tc.name, got)
		}
		if tc.step == "declare_attackers" {
			if got := chose(t, in, decide(t, noTapPicks(), in)); got == "Pass priority" {
				t.Errorf("with PriceTapPicks off the heuristic passed; the test no longer shows the difference")
			}
		}
	}
}

// 151574c1-2122-s3: on a third player's turn, the tap stops nothing
// either; between a tapped creature and an untapped one, neither is
// worth a Scion.
func TestTheBotDoesNotTapOnAThirdPlayersTurn(t *testing.T) {
	d, s := drowner(cardID(1)), scion(cardID(2))
	h := steelbane(cardID(3), 2, false)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
		withBattlefield(d, s, h), withTurn(9, 1, "precombat_main"))
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0), tapMove(t, d.InstanceID, s.InstanceID, h.InstanceID, "tap Steelbane Hydra"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to pass: the Hydra's controller is not attacking this turn", got)
	}
}

// Before its controller's attack, tapping an untapped 12/12 stops that
// attack, and it is the tap to make over one at a creature already
// tapped.
func TestTheBotTapsTheAttackerBeforeItsAttack(t *testing.T) {
	d, s := drowner(cardID(1)), scion(cardID(2))
	big := steelbane(cardID(3), 1, false)
	done := steelbane(cardID(4), 1, true)
	done.Name = "Tapped Hydra"
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(d, s, big, done), withTurn(9, 1, "begin_combat"))
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0),
		tapMove(t, d.InstanceID, s.InstanceID, done.InstanceID, "tap the tapped Hydra"),
		tapMove(t, d.InstanceID, s.InstanceID, big.InstanceID, "tap the untapped Hydra"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "tap the untapped Hydra" {
		t.Errorf("the heuristic chose %q, want to tap the Hydra about to attack", got)
	}
}
