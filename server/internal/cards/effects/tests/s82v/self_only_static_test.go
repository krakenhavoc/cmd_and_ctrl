package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// self_only_static_test.go — #8383. A static that declares
// StaticAbility.SelfOnly is read past by the trigger-order check's
// "could a static give an entering token a type" question: it is trusted
// to apply to no object but its own source. A wrong declaration would let
// an entry filter be set aside beside a static that types the token, so
// every declaration in the catalog is held to it here.

// selfOnlyProblems is what is wrong with st's SelfOnly declaration on the
// catalog card with that oracle ID, or nothing.
func selfOnlyProblems(t *testing.T, oracle, name string, st game.StaticAbility) (problems []string) {
	t.Helper()
	if st.AppliesTo == nil {
		return []string{"it has no AppliesTo"}
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	src := effectstest.SeedReplacementPermanent(g, oracle, name, me.ID)
	effectstest.PushCatalogPermanent(g, me.ID, name, "Legendary Enchantment Creature — God", oracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Probe Bear", "Creature — Bear", "", false)
	effectstest.PushCatalogPermanent(g, opp.ID, "Probe Bear", "Creature — Bear", "", false)
	effectstest.PushToken(g, me.ID, game.Card{Name: "Treasure", TypeLine: "Token Artifact — Treasure"})
	effectstest.PushToken(g, me.ID, game.Card{Name: "Saproling", TypeLine: "Token Creature — Saproling", Power: 1, Toughness: 1})
	sawSource := false
	check := func(state string) {
		g.WithWriteLock(func() {
			var source *game.Card
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == src {
					source = &g.Battlefield.Cards[i]
				}
			}
			for i := range g.Battlefield.Cards {
				c := &g.Battlefield.Cards[i]
				applies := st.AppliesTo(c, g, source)
				if c.InstanceID == src {
					sawSource = sawSource || applies
					continue
				}
				if applies {
					problems = append(problems, "it applies to "+c.Name+" "+state)
				}
			}
		})
	}
	check("at low devotion")
	if st.WhileOwnCounter != "" {
		// A static gated on a counter of its source's (#8616): one on
		// everything, so it applies to the source and shows if it reads
		// another object's.
		g.WithWriteLock(func() {
			for i := range g.Battlefield.Cards {
				g.Battlefield.Cards[i].Counters = map[string]int{st.WhileOwnCounter: max(st.WhileOwnCounterAtLeast, 1)}
			}
		})
		check("with a " + st.WhileOwnCounter + " counter on everything")
	}
	// Devotion of five or more to every colour, for a gate that reads it.
	for i := 0; i < 2; i++ {
		id := effectstest.PushCatalogPermanent(g, me.ID, "Devotion Rock", "Artifact", "", false)
		for j := range g.Battlefield.Cards {
			if g.Battlefield.Cards[j].InstanceID == id {
				g.Battlefield.Cards[j].ManaCost = "{W}{W}{W}{U}{U}{U}{B}{B}{B}{R}{R}{R}{G}{G}{G}"
			}
		}
	}
	check("at high devotion")
	if st.DependsOnLifeTotal {
		// A static gated on a life total (Bloodghast's haste while an
		// opponent is at 10 or less, #10346): every player low.
		g.WithWriteLock(func() {
			for _, p := range g.Seats {
				p.Life = 5
			}
		})
		check("with every life total at 5")
	}
	if !sawSource {
		problems = append(problems, "it applies to its own source in neither state, so nothing here shows it is the source's")
	}
	return problems
}

func TestSelfOnlyStaticsApplyToTheirSourceOnly(t *testing.T) {
	declared := 0
	for _, spec := range effects.All() {
		for i, st := range spec.Static {
			if !st.SelfOnly {
				continue
			}
			declared++
			for _, p := range selfOnlyProblems(t, spec.OracleID, spec.Name, st) {
				t.Errorf("%s static %d (%q) declares SelfOnly, but %s", spec.Name, i, st.Label, p)
			}
		}
	}
	// The Theros Gods' devotion gates at least (17 cards).
	if declared < 17 {
		t.Errorf("%d SelfOnly declarations found, want at least 17: the test has lost sight of the catalog", declared)
	}
}

// The guard above is only as good as what it catches.
func TestAWrongSelfOnlyDeclarationIsCaught(t *testing.T) {
	const purphoros = "4fdbbec2-e921-4b63-958d-f9ba1e417197"
	notACreature := func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) { effects.NotACreature(c) }
	right := game.StaticAbility{Layer: game.Layer4Type, SelfOnly: true, Apply: notACreature,
		AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
			return target.InstanceID == source.InstanceID
		}}
	if p := selfOnlyProblems(t, purphoros, "Purphoros, God of the Forge", right); len(p) != 0 {
		t.Fatalf("a plain self-only static is refused: %v", p)
	}
	for name, applies := range map[string]func(*game.Card, *game.Game, *game.Card) bool{
		"every creature you control": func(target *game.Card, _ *game.Game, source *game.Card) bool {
			return target.Controller == source.Controller && target.IsCreature()
		},
		"every card of its name": func(target *game.Card, _ *game.Game, source *game.Card) bool {
			return target.Name == source.Name
		},
		"never": func(*game.Card, *game.Game, *game.Card) bool { return false },
		"tokens": func(target *game.Card, _ *game.Game, source *game.Card) bool {
			return target.InstanceID == source.InstanceID || (target.IsToken() && target.Owner != uuid.Nil)
		},
	} {
		st := right
		st.AppliesTo = applies
		if len(selfOnlyProblems(t, purphoros, "Purphoros, God of the Forge", st)) == 0 {
			t.Errorf("%s: the declaration was accepted", name)
		}
	}
}
