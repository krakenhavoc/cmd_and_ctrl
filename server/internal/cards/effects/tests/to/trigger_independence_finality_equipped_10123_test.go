package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_finality_equipped_10123_test.go — #10123's
// attachment cause. trig166's replay found Demolisher Spawn's finality
// counter refused because it carried an attachment's fixed bonus
// (boardProps.hosts): any permanent with a FixedPT static attached was
// refused outright, since the bonus may end partway through the batch. The
// bonus can end, but it can't change size, so a host that would still be
// alive without it can't die through it. One that only the bonus keeps
// alive still asks.

// t10123Equipped is t10123BoardWith's bystander, damaged by damage, with
// Vulshok Morningstar ("Equipped creature gets +2/+2") attached to it.
func t10123Equipped(power, toughness, damage int) func(g *game.Game, me *game.Player) {
	bystander := t10123BoardWith("Creature — Human", power, toughness, damage)
	return func(g *game.Game, me *game.Player) {
		sword := effectstest.PushCatalogPermanent(g, me.ID, "Vulshok Morningstar", "Artifact — Equipment", effectstest.OracleByName("Vulshok Morningstar"), false)
		bystander(g, me)
		host := g.Battlefield.Cards[len(g.Battlefield.Cards)-1].InstanceID
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID == sword {
				c.AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: host}
			}
		}
	}
}

func TestAnEquippedFinalityPermanentAsksOnlyWhenTheBonusKeepsItAlive(t *testing.T) {
	parallelUnlessRace(t)
	forest := []t8572Land{{"Forest", "Basic Land — Forest"}}
	// A 1/1 that is 3/3 equipped: 1 toughness without the +2.
	sturdy := t10123Equipped(1, 1, 0)
	a, b := uroOrdersAgree(t, "Forest", forest, nil, sturdy)
	if a != b {
		t.Fatalf("the order shows:\n%s\n%s", a, b)
	}
	if asked, got := t8572Uro(t, game.TriggerOrderWhenItMatters, false, "Forest", forest, nil, sturdy); asked != 0 {
		t.Errorf("an equipped finality creature that survives without the bonus asked %d times", asked)
	} else if got != a {
		t.Errorf("the unasked game differs:\n%s\n%s", got, a)
	}
	// With 1 damage marked it would die if the Equipment came off.
	propped := t10123Equipped(1, 1, 1)
	if asked, _ := t8572Uro(t, game.TriggerOrderWhenItMatters, false, "Forest", forest, nil, propped); asked != 1 {
		t.Errorf("an equipped finality creature the bonus keeps alive asked %d times, want 1", asked)
	}
}
