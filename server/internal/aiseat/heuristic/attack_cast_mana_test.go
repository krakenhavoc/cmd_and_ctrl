package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_cast_mana_test.go — #7191 (Config.AttackKeepsCastMana): an
// attack with a mana creature is charged the casts its mana pays for
// this turn.

func dorksAttack() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.AttackKeepsCastMana = false
	return heuristic.NewWithConfig(cfg)
}

func manaDork(id, name string, power, tough int, produced string) protocol.CardView {
	c := creature(id, 0, name, power, tough)
	c.TypeLine = "Creature — Elf Druid"
	c.ManaCost = "{G}"
	c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: produced}}
	return c
}

// judged-a89f0504-652-s2 (seed 176808, turn 15): Forest, Birds and
// Llanowar Elves untapped, Chromatic Lantern ({3}) in hand, an
// opponent at 42 life. Swinging the Elves for 1 leaves 2 mana after
// combat and the Lantern waits a turn. A Bear already attacks the
// seat; with no card in hand that needs the third mana, the Elves join
// it as before.
func TestManaCreatureAttackKeepsTheCastItPays(t *testing.T) {
	table := func(hand ...protocol.CardView) (protocol.GameView, []legal.Move) {
		elves := manaDork(cardID(20), "Llanowar Elves", 1, 1, "{G}")
		birds := manaDork(cardID(21), "Birds of Paradise", 0, 1, "{W|U|B|R|G}")
		keywords("flying")(&birds)
		bear := creature(cardID(22), 0, "Bear", 2, 2, tapped(), attacking(1))
		played := func(p *protocol.PlayerView) { p.LandsPlayedThisTurn = 1 }
		v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...), played), newSeat(1, withLife(42))},
			withBattlefield(manaLand(cardID(40), 0, "Forest", "Basic Land — Forest", "{G}"), elves, birds, bear),
			withTurn(15, 0, "declare_attackers"))
		return v, []legal.Move{passMove(0), attackMove(t, 0, elves.InstanceID, 1)}
	}
	lantern := spell(cardID(1), 0, "Chromatic Lantern", "{3}")
	lantern.TypeLine = "Artifact"

	v, moves := table(lantern)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i == 1 {
		t.Errorf("swung the Elves with the Lantern in hand: %s", why)
	}
	if i, why := decideOn(t, dorksAttack(), v, moves...); i != 1 {
		t.Errorf("switch off: chose %d (%s); want the Elves, as before #7191", i, why)
	}
	v, moves = table()
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("no cast needs the Elves' mana: chose %d (%s); want the Elves", i, why)
	}
}

func TestAttackKeepsCastManaIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().AttackKeepsCastMana {
		t.Error("DefaultConfig attacks with a mana creature whatever its mana pays for")
	}
	if heuristic.BaselineConfig().AttackKeepsCastMana {
		t.Error("BaselineConfig charges a mana creature's attack its mana; want it off")
	}
}
