package testsex

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_conformance_upkeep_rows_9494_test.go — a conformance case for
// each step #9494 adds (TestFootprintStepsDoOnlyWhatTheyDeclare runs them).

func init() {
	descent := effects.EachPlayerTokensAndDamagePerCounter{Kind: "descent", Template: effects.TreasureToken()}
	for name, c := range map[string]conformanceCase{
		"If:devotion": ifCase(effects.CondDevotion{Colors: []string{"W", "B"}, AtLeast: 2}, effects.GainLife{Amount: 2},
			func(_ *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) {
				g.Battlefield.Cards = append(g.Battlefield.Cards, game.Card{InstanceID: uuid.New(), Name: "Conformance Shrine",
					TypeLine: "Enchantment", ManaCost: "{W/B}{W}", Owner: me.ID, Controller: me.ID})
			}),
		"ColorlessForEachArtifactYouControl": {step: effects.ColorlessForEachArtifactYouControl{
			Restrictions: []string{effects.ManaRestrictNotNonartifactSpell},
			Riders:       []game.ManaSpendRider{effects.KeepManaUntilEndOfTurn()},
		}, board: func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Conformance Rock", "Artifact", "", false)
			effectstest.PushCatalogPermanent(g, me.ID, "Conformance Golem", "Artifact Creature — Golem", "", false)
			effectstest.PushCatalogPermanent(g, g.Seats[1].ID, "Conformance Relic", "Artifact", "", false)
		}},
		"ExileEachOpponentsGraveyard": {step: effects.ExileEachOpponentsGraveyard{}, board: func(g *game.Game, _ *game.Player) {
			for _, p := range g.Seats {
				for range 2 {
					p.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Conformance Bear", TypeLine: "Creature — Bear", Owner: p.ID, Controller: p.ID})
				}
			}
		}},
		"DamageEachOtherCreatureYouControl": {step: effects.DamageEachOtherCreatureYouControl{N: 2}, board: func(g *game.Game, me *game.Player) {
			effectstest.PushVanillaCreature(g, me.ID, "Conformance Elk", 3, 3)
			effectstest.PushVanillaCreature(g, me.ID, "Conformance Bear", 2, 2)
			effectstest.PushVanillaCreature(g, g.Seats[1].ID, "Conformance Foe", 2, 2)
		}},
		"DamageEachOtherCreatureYouControl:none-dies": {step: effects.DamageEachOtherCreatureYouControl{N: 1}, board: func(g *game.Game, me *game.Player) {
			effectstest.PushVanillaCreature(g, me.ID, "Conformance Elk", 3, 3)
		}},
		"EachPlayerTokensAndDamagePerCounter": {step: descent, setup: func(t *testing.T, g *game.Game, _ *game.Player, src uuid.UUID) {
			if err := g.AddCounterForEffect(src, "descent", 3); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		if _, taken := footprintConformanceCases[name]; taken {
			panic("two conformance cases named " + name)
		}
		footprintConformanceCases[name] = c
	}
}

// The boards on which one of these steps isn't what its declaration says,
// so the check refuses it and the batch asks.
func TestUpkeepRowStepsRefuseWhatTheyDontDescribe(t *testing.T) {
	giant := effects.DamageEachOtherCreatureYouControl{N: 2}
	mine := func(change func(c *game.Card)) func(*game.Game, *game.Player, uuid.UUID) {
		return func(g *game.Game, me *game.Player, _ uuid.UUID) {
			c := game.Card{InstanceID: uuid.New(), Name: "Conformance Troll", TypeLine: "Creature — Troll", Power: 4, Toughness: 4, Owner: me.ID, Controller: me.ID}
			change(&c)
			g.Battlefield.Cards = append(g.Battlefield.Cards, c)
		}
	}
	source := func(change func(c *game.Card)) func(*game.Game, *game.Player, uuid.UUID) {
		return func(g *game.Game, _ *game.Player, src uuid.UUID) {
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == src {
					change(&g.Battlefield.Cards[i])
				}
			}
		}
	}
	descent := effects.EachPlayerTokensAndDamagePerCounter{Kind: "descent", Template: effects.TreasureToken()}
	for name, c := range map[string]struct {
		step    effects.Applier
		board   func(g *game.Game, me *game.Player, src uuid.UUID)
		refuses bool
	}{
		"damage to a plain creature":        {step: giant, board: mine(func(*game.Card) {})},
		"a regeneration shield":             {step: giant, refuses: true, board: mine(func(c *game.Card) { c.RegenerationShields = 1 })},
		"a creature that is a planeswalker": {step: giant, refuses: true, board: mine(func(c *game.Card) { c.TypeLine = "Planeswalker Creature — Troll" })},
		// Lifelink's gain is declared beside the damage (#8726).
		"damage from a source with lifelink": {step: giant, board: source(func(c *game.Card) { c.Keywords = []string{"lifelink"} })},
		"damage from a source with wither":   {step: giant, refuses: true, board: source(func(c *game.Card) { c.Keywords = []string{"wither"} })},
		"descent counters":                   {step: descent, board: source(func(c *game.Card) { c.Counters = map[string]int{"descent": 2} })},
		"descent damage with lifelink": {step: descent, board: source(func(c *game.Card) {
			c.Counters, c.Keywords = map[string]int{"descent": 2}, []string{"lifelink"}
		})},
		"an opponent's commander in their library": {step: effects.ExileEachOpponentsGraveyard{}, refuses: true, board: func(g *game.Game, _ *game.Player, _ uuid.UUID) {
			opp := g.Seats[1]
			opp.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Conformance Commander", TypeLine: "Legendary Creature — Bear", IsCommander: true, Owner: opp.ID, Controller: opp.ID})
		}},
	} {
		t.Run(name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			src := effectstest.PushBattlefieldCreature(g, me.ID)
			g.WithWriteLock(func() { c.board(g, me, src) })
			card := effectstest.CardByID(g, src)
			item := game.NewTriggeredItem(&card, "Footprint refusal probe")
			item.ID = uuid.New()
			steps, ok := effects.StepFootprints(c.step)
			if !ok {
				t.Fatal("the step declares no footprint")
			}
			g.ReadSnapshot(func() {})
			g.WithWriteLock(func() { _, ok = footprintDeclarationOfSteps(g, item, steps) })
			if ok == c.refuses {
				t.Errorf("described %v, want %v", ok, !c.refuses)
			}
		})
	}
}

// #9494: every static that declares GrowsWithPermanents applies to its own
// source alone, reads nothing but the permanents on the battlefield, and
// never lowers power or toughness as one enters.
func TestGrowsWithPermanentsStaticsOnlyGrow(t *testing.T) {
	declared := 0
	for _, spec := range effects.All() {
		d := effects.Defs[spec.OracleID]
		if d == nil {
			continue
		}
		for i, st := range d.Static {
			if !st.GrowsWithPermanents {
				continue
			}
			declared++
			if st.Layer != game.Layer7PT || st.AppliesTo == nil || st.Apply == nil || st.RemovesAbilities ||
				st.DependsOnLifeTotal || st.DependsOnHandSize || st.DependsOnLibraryTop || st.DependsOnLibrarySize {
				t.Errorf("%s static %d is not a plain layer-7 static of permanents", spec.Name, i)
				continue
			}
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			src := effectstest.PushCatalogPermanent(g, me.ID, spec.Name, "Artifact Creature — Golem", spec.OracleID, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Probe Bear", "Creature — Bear", "", false)
			read := func() (out [2]int) {
				g.WithWriteLock(func() {
					source := effectstest.CardByID(g, src)
					for n := range g.Battlefield.Cards {
						c := &g.Battlefield.Cards[n]
						if !st.AppliesTo(c, g, &source) {
							continue
						}
						if c.InstanceID != src {
							t.Errorf("%s static %d applies to %s", spec.Name, i, c.Name)
							continue
						}
						ch := game.Characteristic{Power: 1, Toughness: 1}
						st.Apply(&ch, c, g, &source)
						out = [2]int{ch.Power, ch.Toughness}
					}
				})
				return out
			}
			first := read()
			last := first
			for _, p := range []*game.Player{opp, me} {
				for _, line := range []string{"Token Artifact — Treasure", "Creature — Bear", "Artifact", "Enchantment", "Basic Land — Forest", "Artifact Creature — Golem", "Legendary Planeswalker — Jace", "Artifact"} {
					for _, cost := range []string{"", "{4}{W}", "{1}"} {
						id := effectstest.PushCatalogPermanent(g, p.ID, "Probe "+line, line, "", false)
						g.WithWriteLock(func() {
							for n := range g.Battlefield.Cards {
								if g.Battlefield.Cards[n].InstanceID == id {
									g.Battlefield.Cards[n].ManaCost = cost
									// A flier, for a static that counts them
									// (Skycat Sovereign, #10406).
									if strings.Contains(line, "Creature") {
										g.Battlefield.Cards[n].Keywords = []string{"flying"}
									}
								}
							}
						})
						now := read()
						if now[0] < last[0] || now[1] < last[1] {
							t.Errorf("%s static %d: a %s with cost %q lowers %v to %v", spec.Name, i, line, cost, last, now)
						}
						last = now
					}
				}
			}
			if last == first {
				t.Errorf("%s static %d never grew: the probe proves nothing", spec.Name, i)
			}
			for what, change := range ptProbeChanges {
				g.WithWriteLock(func() { change(g, me, opp) })
				if got := read(); got != last {
					t.Errorf("%s static %d: with %s it gives %v, before %v", spec.Name, i, what, got, last)
				}
			}
		}
	}
	if declared < 1 {
		t.Error("no declaration found: the test has lost sight of Karn, Legacy Reforged")
	}
}
