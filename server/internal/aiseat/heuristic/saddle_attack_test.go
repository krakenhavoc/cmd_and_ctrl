package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// saddle_attack_test.go is #6851's Config.PriceSaddleAttacks: Autarch
// Mammoth's Saddle 5 was offered in 59 windows of round 12 and taken in
// none. A saddle before attackers is priced by the saddled attack's
// payoff, a 3/3 Elephant.

// mammoth is Autarch Mammoth as the catalog declares it: an 8/8 Mount
// with Saddle 5 and a "saddled_attacks" row that makes a 3/3.
func mammoth(id string) protocol.CardView {
	c := creature(id, 0, "Autarch Mammoth", 8, 8)
	c.TypeLine = "Creature — Elephant Mount"
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: "Saddle 5", CrewCost: 5, Saddle: true}}
	c.AbilityRows = []protocol.AbilityRowView{
		{Kind: "activated", Label: "Saddle 5"},
		{Kind: "triggered", Label: "create a 3/3 green Elephant", Purpose: &protocol.PurposeView{Fires: "saddled_attacks", Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 3, CreatureTokenToughness: 3}},
	}
	return c
}

func saddleMove(t *testing.T, src string, saddlers ...string) legal.Move {
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: "Autarch Mammoth: Saddle 5", Source: uuid.MustParse(src),
		Params: mustJSON(t, map[string]any{"source_card_id": src, "ability_index": 0, "crew_ids": saddlers}),
	}
}

// saddleBoard is the bot's turn with the Mammoth and an untapped 5/5 that
// walks into the opponent's 7/7 if it attacks.
func saddleBoard(step string) protocol.GameView {
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(mammoth(cardID(1)), creature(cardID(2), 0, "Ooze", 5, 5), creature(cardID(5), 1, "Wurm", 7, 7)),
		withTurn(10, 0, step),
		withUpcoming("begin_combat", "declare_attackers", "declare_blockers", "combat_damage", "end_combat", "postcombat_main", "end", "cleanup"))
}

// M2 30228: the 5/5 would not attack profitably, so it saddles the
// Mammoth for an Elephant; with the price off the bot passed.
func TestTheBotSaddlesAMountWithACreatureThatWouldNotAttack(t *testing.T) {
	in := input(0, saddleBoard("precombat_main"), passMove(0), saddleMove(t, cardID(1), cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Autarch Mammoth: Saddle 5" {
		t.Errorf("the bot chose %q, want to saddle the Mammoth", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.PriceSaddleAttacks = false })
	if got := chose(t, in, decide(t, off, in)); got != passMove(0).Label {
		t.Fatalf("with PriceSaddleAttacks off the bot chose %q; the test no longer shows #6851", got)
	}
}

// After combat the saddle buys nothing.
func TestTheBotDoesNotSaddleAfterCombat(t *testing.T) {
	v := saddleBoard("postcombat_main")
	v.Turn.Step = "postcombat_main"
	in := input(0, v, passMove(0), saddleMove(t, cardID(1), cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("the bot chose %q after combat, want a pass", got)
	}
}

// A saddler whose own attack kills keeps attacking: the 5/5 into an open
// seat on 5 is worth more than the Elephant.
func TestTheBotKeepsAGoodAttackerOutOfTheSaddle(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(5))},
		withBattlefield(mammoth(cardID(1)), creature(cardID(2), 0, "Ooze", 5, 5)),
		withTurn(10, 0, "precombat_main"),
		withUpcoming("begin_combat", "declare_attackers", "declare_blockers", "combat_damage", "end_combat", "postcombat_main", "end", "cleanup"))
	in := input(0, v, passMove(0), saddleMove(t, cardID(1), cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("the bot chose %q, want the 5/5 kept to attack a seat on 5", got)
	}
}
