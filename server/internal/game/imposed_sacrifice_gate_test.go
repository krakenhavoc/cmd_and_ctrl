package game

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
)

// imposed_sacrifice_gate_test.go: the auto-tapper's gather asks "does
// any permanent impose a sacrifice?" (Drought, #6205) once per gather
// through an ImposedSacrificeGate, not once per mana ability. Each
// source's candidates are the ones the per-ability question gave, with
// Drought on the board and without it.

// gateBoard is seat 0 with Swamps, Mountains, a Treasure, a Signet-like
// "{1}, {T}" rock and a filter-like "{B}, {T}: Add {R}{R}" land, the one
// Drought taxes.
func gateBoard(t *testing.T, g *Game, me *Player) {
	t.Helper()
	put := func(name, typeLine string, abs ...ManaAbilityShape) {
		c := NewCard(name, me.ID)
		c.TypeLine, c.Controller, c.ManaAbilities = typeLine, me.ID, abs
		g.Battlefield.PushTop(c)
	}
	for i := range 6 {
		put(fmt.Sprintf("Swamp %d", i), "Basic Land — Swamp")
		put(fmt.Sprintf("Mountain %d", i), "Basic Land — Mountain")
	}
	put("Treasure", "Token Artifact — Treasure", ManaAbilityShape{TapCost: true, SacrificeCost: true, Produced: "{W|U|B|R|G}", Label: "{T}, Sacrifice: Add one mana of any color"})
	put("Rock Signet", "Artifact", ManaAbilityShape{TapCost: true, ManaCost: "{1}", Produced: "{B}{R}", Label: "{1}, {T}: Add {B}{R}"})
	put("Filter Land", "Land", ManaAbilityShape{TapCost: true, Produced: "{C}", Label: "{T}: Add {C}"},
		ManaAbilityShape{TapCost: true, ManaCost: "{B}", Produced: "{R}{R}", Label: "{B}, {T}: Add {R}{R}"})
}

func candidateLabels(cs []autoTapCandidate) string {
	out := ""
	for _, c := range cs {
		out += fmt.Sprintf("[%s %s %v]", c.ab.Label, c.ref, c.cost)
	}
	return out
}

func TestGatherReadsImposedSacrificesOncePerGather(t *testing.T) {
	for _, drought := range []bool{false, true} {
		t.Run(fmt.Sprintf("drought %v", drought), func(t *testing.T) {
			var g *Game
			var me *Player
			if drought {
				g, me = imposedTable(t, droughtOracle, droughtStatics()...)
			} else {
				g = newActiveGame(t)
				advanceTo(t, g, StepPrecombatMain)
				me = g.Seats[0]
			}
			gateBoard(t, g, me)
			g.WithWriteLock(func() {
				var gate ImposedSacrificeGate
				taxed := false
				for _, c := range g.Battlefield.Cards {
					if c.Controller != me.ID {
						continue
					}
					want := candidateLabels(g.autoTapAbilitiesFor(me.ID, c, nil))
					got := candidateLabels(g.autoTapAbilitiesGatedFor(me.ID, c, nil, &gate))
					if got != want {
						t.Errorf("%s: gated %s, per ability %s", c.Name, got, want)
					}
					want = candidateLabels(g.autoTapCostedAbilitiesFor(me.ID, c))
					got = candidateLabels(g.autoTapCostedAbilitiesGatedFor(me.ID, c, &gate))
					if got != want {
						t.Errorf("%s costed: gated %s, per ability %s", c.Name, got, want)
					}
					if c.Name == "Filter Land" {
						for _, ab := range c.ManaAbilities {
							folded, _ := g.ImposedSacrificeManaAbilityWith(&gate, me.ID, c, ab)
							taxed = taxed || folded.SacrificeOther != nil
						}
					}
				}
				if !gate.asked || gate.exist != drought {
					t.Errorf("gate asked %v, exist %v; want asked, exist %v", gate.asked, gate.exist, drought)
				}
				if taxed != drought {
					t.Errorf("the filter land's {B} row is taxed %v, want %v: the fixture does not exercise the fold", taxed, drought)
				}
				// The gathers themselves, through the gate inside them.
				for _, costed := range []bool{false, true} {
					a := gatherSourcesRaw(g, me.ID, map[uuid.UUID]bool{}, &autoTapWish{}, costed)
					if len(a) == 0 && !costed {
						t.Error("fixture: no ordinary sources gathered")
					}
				}
			})
		})
	}
}
