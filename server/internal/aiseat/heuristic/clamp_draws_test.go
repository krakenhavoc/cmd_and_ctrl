package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clamp_draws_test.go — #3615 judged19: Skullclamp's equip onto a
// creature it kills is priced by the two cards it draws.

const clampEquip = "Skullclamp: Equip {1}"

// skullclamp is Skullclamp as the wire sends it: two rows with no
// purpose and an equip row.
func skullclamp(id string, controller int, opts ...cardOpt) protocol.CardView {
	c := equipment(id, controller, "Skullclamp", opts...)
	c.ManaCost = "{1}"
	c.AbilityRows = []protocol.AbilityRowView{
		{Kind: "triggered", Label: "Draw two cards"},
		{Kind: "static", Label: "Attached creature gets +1/-1."},
	}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Ref: "own:0", Label: "Equip {1}", ManaCost: "{1}", SorcerySpeed: true, Equip: true,
	}}
	return c
}

func clampMove(t *testing.T, src, target, name string) legal.Move {
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: clampEquip + " targeting " + name, Source: uuid.MustParse(src),
		Params: mustJSON(t, map[string]any{
			"source_card_id": src, "ability_index": 0,
			"targets": []map[string]string{{"kind": "card", "id": target}},
		}),
	}
}

// judged-d4e01848-832-s1: the clamp sits on a 3/3, the bot's Elvish
// Mystic is already tapped for the turn, and the hand is empty. Moving
// the clamp onto the Mystic kills it and draws two.
func clampBoard(mysticOpts ...cardOpt) protocol.GameView {
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(
			creature(cardID(1), 0, "Turntimber Sower", 4, 2),
			creature(cardID(2), 0, "Elvish Mystic", 1, 1, append([]cardOpt{tapped()}, mysticOpts...)...),
			skullclamp(cardID(3), 0, attachedToCard(cardID(1))),
			land(cardID(10), 0),
			land(cardID(11), 0),
		))
}

func TestClampDrawsOnACreatureItKills(t *testing.T) {
	kill := clampMove(t, cardID(3), cardID(2), "Elvish Mystic")
	for _, tc := range []struct {
		name   string
		policy *heuristic.Policy
		want   string
	}{
		{"on", heuristic.New(), kill.Label},
		{"off", withConfig(func(c *heuristic.Config) { c.PriceClampDraws = false }), passMove(0).Label},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := input(0, clampBoard(), passMove(0), kill)
			if got := chose(t, in, decide(t, tc.policy, in)); got != tc.want {
				t.Errorf("the bot chose %q, want %q", got, tc.want)
			}
		})
	}
}

// A creature the clamp does not kill is not a draw: the rule leaves a
// 2/2 to the ordinary equip price, which moving off a 4/2 does not pay.
func TestClampLeavesACreatureItDoesNotKill(t *testing.T) {
	in := input(0, clampBoard(func(c *protocol.CardView) { c.Power, c.Toughness = 2, 2 }),
		passMove(0), clampMove(t, cardID(3), cardID(2), "Elvish Mystic"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("the bot chose %q: the clamp leaves a 2/2 alive, so nothing is drawn", got)
	}
}

// A 1/1 commander is never clamped for the draws: it would go to the
// command zone and cost more to cast again.
func TestClampLeavesTheCommander(t *testing.T) {
	in := input(0, clampBoard(commander()), passMove(0), clampMove(t, cardID(3), cardID(2), "Elvish Mystic"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("the bot chose %q: it clamped its own commander for two cards", got)
	}
}
