package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ninjutsu_test.go — #6808: in 40 games of wide table E, dimir-ninjas
// had a ninjutsu on offer 222 times and never used it, every row priced
// at the flat ActivateBase, below every combat window's bar. A ninjutsu
// is now priced by the swap: the Ninja's body, its damage and its hit
// trigger before combat damage, less the attacker it returns.

// ninjaCard is Ninja of the Deep Hours as the hand projects it: a 2/2
// for {3}{U} with "Ninjutsu {1}{U}" and its draw-a-card hit trigger.
func ninjaCard(id string) protocol.CardView {
	c := creature(id, 0, "Ninja of the Deep Hours", 2, 2)
	c.TypeLine = "Creature — Human Ninja"
	c.ManaCost = "{3}{U}"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Draw a card"}}
	c.ZoneAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "Ninjutsu {1}{U}", ManaCost: "{1}{U}"}}
	return c
}

// unblockedAttacker marks a creature as attacking seat 1, unblocked.
func unblockedAttacker(c protocol.CardView) protocol.CardView {
	attacking(1)(&c)
	c.AttackingTargetKind = "player"
	c.Tapped = true
	return c
}

func ninjutsuMove(t *testing.T, ninja, ret string) legal.Move {
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: "Ninja of the Deep Hours: Ninjutsu {1}{U}", Source: uuid.MustParse(ninja),
		Params: mustJSON(t, map[string]any{"source_card_id": ninja, "ability_index": 0, "return_ids": []string{ret}}),
	}
}

// ninjutsuBoard is the bot's combat on turn 6: `atk` attacks seat 1
// unblocked, and the Ninja is in hand.
func ninjutsuBoard(step string, defenderLife int, atk protocol.CardView) protocol.GameView {
	return newView([]protocol.PlayerView{
		newSeat(0, withHand(ninjaCard(cardID(1)))),
		newSeat(1, withLife(defenderLife)),
	},
		withBattlefield(unblockedAttacker(atk)),
		withTurn(6, 0, step),
	)
}

func TestTheBotSwapsAnUnblockedFlierForANinjaBeforeDamage(t *testing.T) {
	thopter := creature(cardID(2), 0, "Ornithopter", 0, 2, keywords("flying"))
	thopter.ManaCost = "{0}"
	v := ninjutsuBoard("declare_blockers", 40, thopter)
	move := ninjutsuMove(t, cardID(1), cardID(2))
	in := input(0, v, passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != move.Label {
		t.Errorf("the bot chose %q: a 2/2 that draws a card on its hit, for an Ornithopter's 0 damage", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.PriceNinjutsu = false })
	if got := chose(t, in, decide(t, off, in)); got != passMove(0).Label {
		t.Fatalf("with PriceNinjutsu off the bot chose %q; the control needs the flat price that never cleared the bar", got)
	}
}

func TestTheBotDoesNotNinjutsuAfterCombatDamage(t *testing.T) {
	// The hit is gone, and the Ninja is cast in the main phase without
	// returning anything; {1}{U} saves two mana over {3}{U}, which is
	// not worth a card's worth of tempo on the Bear.
	for _, step := range []string{"combat_damage", "end_combat"} {
		v := ninjutsuBoard(step, 40, creature(cardID(2), 0, "Bear", 2, 2))
		in := input(0, v, passMove(0), ninjutsuMove(t, cardID(1), cardID(2)))
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
			t.Errorf("%s: the bot chose %q", step, got)
		}
	}
}

func TestTheBotDoesNotSwapABigAttackerForASmallNinja(t *testing.T) {
	// A 6/6 connects for six; the Ninja's two and a card are less than
	// the four damage and the 6/6 sent back to hand.
	giant := creature(cardID(2), 0, "Giant", 6, 6)
	giant.ManaCost = "{4}{G}{G}"
	v := ninjutsuBoard("declare_blockers", 40, giant)
	in := input(0, v, passMove(0), ninjutsuMove(t, cardID(1), cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("the bot chose %q: it returns a 6/6 for a 2/2", got)
	}
}

func TestTheBotDoesNotNinjutsuAwayALethalAttack(t *testing.T) {
	// Seat 1 is at 3 and the 3/1 is lethal; the 2/2 Ninja is not.
	v := ninjutsuBoard("declare_blockers", 3, creature(cardID(2), 0, "Raider", 3, 1))
	in := input(0, v, passMove(0), ninjutsuMove(t, cardID(1), cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("the bot chose %q: the swap throws away the kill", got)
	}
	// The control: at 40 the same swap is worth making.
	v = ninjutsuBoard("declare_blockers", 40, creature(cardID(2), 0, "Raider", 3, 1))
	move := ninjutsuMove(t, cardID(1), cardID(2))
	in = input(0, v, passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != move.Label {
		t.Fatalf("at 40 life the bot chose %q; the control needs the swap taken when it costs no kill", got)
	}
}

func TestTheBotDoesNotTradeANinjasHitForAnotherOfTheSameSize(t *testing.T) {
	// Round 11's logs: Yuriko, unblocked, returned for a 1/1 Mistblade
	// Shinobi. Yuriko's own reveal is the hit given up for Mistblade's.
	yuriko := creature(cardID(2), 0, "Yuriko, the Tiger's Shadow", 1, 3)
	yuriko.TypeLine = "Legendary Creature — Human Ninja"
	yuriko.ManaCost = "{1}{U}{B}"
	yuriko.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Reveal the top card of your library"}}
	mistblade := creature(cardID(1), 0, "Mistblade Shinobi", 1, 1)
	mistblade.TypeLine = "Creature — Human Ninja"
	mistblade.ManaCost = "{2}{U}"
	mistblade.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Return target creature that player controls to its owner's hand"}}
	mistblade.ZoneAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "Ninjutsu {U}", ManaCost: "{U}"}}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(mistblade)), newSeat(1)},
		withBattlefield(unblockedAttacker(yuriko)), withTurn(6, 0, "declare_blockers"))
	in := input(0, v, passMove(0), ninjutsuMove(t, cardID(1), cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("the bot chose %q: one Ninja's hit for another's, and Yuriko back to hand", got)
	}
}
