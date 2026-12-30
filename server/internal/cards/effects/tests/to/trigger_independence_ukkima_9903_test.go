package teststo

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_ukkima_9903_test.go — #9903 (bot291, seeds 91000
// t13 and 92303 t11): Ukkima, Stalking Shadow's "When Ukkima leaves the
// battlefield, it deals X damage to target player and you gain X life,
// where X is its power" was a closure, so beside Skullclamp's draw, or
// any other trigger of its death, the batch asked "The game can't yet
// compare Ukkima's trigger with the others". X is the power it left with
// (CR 608.2h), which nothing in the batch can change. The row now declares
// a damage to its target player and a life gain, both sized by that power.

const t9903Ukkima = "b8c3cb84-0a30-420d-8fc3-bb85ce69b5e8"

func TestUkkimaDeclaresItsLeaveSteps(t *testing.T) {
	var got []game.FootprintKind
	for _, r := range game.CatalogTriggers(t9903Ukkima) {
		for _, s := range r.Footprint {
			if !s.AmountFromDepartedSourcePower {
				t.Errorf("%s step is not sized by the departed power", s.Kind)
			}
			got = append(got, s.Kind)
		}
	}
	if len(got) != 2 || got[0] != game.FootprintDamageTargetPlayer || got[1] != game.FootprintGainLife {
		t.Fatalf("footprint %v, want a damage to the target player and a life gain", got)
	}
}

// t9903UkkimaDies puts Ukkima, grown to 5 power, beside the named permanents,
// destroys it, aims its trigger at the first opponent, and settles the
// stack. It returns the first order prompt, the opponent and the power
// Ukkima left with.
func t9903UkkimaDies(t *testing.T, cards ...[2]string) (*game.PendingChoice, *game.Game, *game.Player, *game.Player, int) {
	t.Helper()
	g, me := t8684Table(t, append([][2]string{{"Ukkima, Stalking Shadow", "Legendary Creature — Whale Wolf"}}, cards...)...)
	opp := effectstest.M3cb1Opponent(g)
	uk := t8684Named(g, "Ukkima, Stalking Shadow")
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == uk {
			g.Battlefield.Cards[i].Counters = map[string]int{game.CounterPlusOne: 3}
		}
	}
	x := effectstest.EffectivePowerWithCounters(t, g, uk)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(uk); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	var first *game.PendingChoice
	for i := 0; i < 128; i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				if first == nil {
					cp := *c
					first = &cp
				}
				if err := g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs); err != nil {
					t.Fatalf("order: %v", err)
				}
			case game.PendingChoicePickTarget:
				if err := g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
					t.Fatalf("target: %v", err)
				}
			default:
				t.Fatalf("a %q prompt opened: %q", c.Kind, c.Reason)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return first, g, me, opp, x
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	t.Fatal("the stack did not settle")
	return nil, nil, nil, nil, 0
}

// Seed 91000 t13's shape: Ukkima dies beside a Treasure made for it
// (Pitiless Plunderer). The opponent takes X and I gain X in either order,
// X the power Ukkima left with, its three counters counted.
func TestUkkimaLeavingBesideATreasureMakerDoesNotAsk(t *testing.T) {
	first, g, me, opp, x := t9903UkkimaDies(t, [2]string{"Pitiless Plunderer", "Creature — Human Pirate"})
	if first != nil {
		t.Fatalf("the batch asked: %q", first.TriggerOrderWhy)
	}
	if x < 4 {
		t.Fatalf("Ukkima left with power %d, want its counters counted", x)
	}
	if me.Life != 40+x {
		t.Errorf("my life %d, want %d", me.Life, 40+x)
	}
	if opp.Life != 40-x {
		t.Errorf("the opponent's life %d, want %d", opp.Life, 40-x)
	}
	if got := effectstest.CountOnBattlefield(g, "Treasure", me.ID); got != 1 {
		t.Errorf("%d Treasures, want 1", got)
	}
}

// Beside another death trigger that is still a closure, the batch asks,
// but not because of Ukkima.
func TestUkkimaIsNotTheUndescribedRow(t *testing.T) {
	first, _, _, _, _ := t9903UkkimaDies(t, [2]string{"Pitiless Plunderer", "Creature — Human Pirate"}, [2]string{"Pitiless Plunderer", "Creature — Human Pirate"})
	if first != nil && strings.Contains(first.TriggerOrderWhy, "can't yet compare Ukkima") {
		t.Errorf("asked because Ukkima is undescribed: %q", first.TriggerOrderWhy)
	}
}
