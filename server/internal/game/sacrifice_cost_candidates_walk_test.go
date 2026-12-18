package game

import (
	"fmt"
	"slices"
	"testing"

	"github.com/google/uuid"
)

// sacrifice_cost_candidates_walk_test.go pins #6997:
// SacrificeCostCandidatesForEffect reads the battlefield's "players
// can't pay life or sacrifice …" world rules once per walk, not once per
// candidate, and offers exactly the candidates the per-candidate walk
// offered. The reference below is that walk as it was, kept here so the
// two can be compared on one board.

// sacrificeCostCandidatesPerCandidate is SacrificeCostCandidatesForEffect
// before #6997: sacrificeCostBarredLocked asked of every candidate, each
// ask a walk of the whole battlefield.
func sacrificeCostCandidatesPerCandidate(g *Game, playerID, sourceID uuid.UUID, spec *TargetSpec) []uuid.UUID {
	var out []uuid.UUID
	for _, id := range g.costCandidatesLocked(playerID, sourceID, spec).Cards {
		c := findBattlefieldCard(g, id)
		if c == nil || c.Controller != playerID || g.sacrificeCostBarredLocked(c) {
			continue
		}
		if spec != nil && spec.Different != nil {
			if _, ok := g.sacrificeDifferentKeyLocked(spec, id); !ok {
				continue
			}
		}
		out = append(out, id)
	}
	return out
}

// pushWalkPermanent seats a controlled permanent with the given type line.
func pushWalkPermanent(g *Game, p *Player, name, typeLine string) *Card {
	c := NewCard(name, p.ID)
	c.TypeLine = typeLine
	c.Controller = p.ID
	if c.IsCreature() {
		c.Power, c.Toughness = 1, 1
	}
	g.Battlefield.PushTop(c)
	return &g.Battlefield.Cards[len(g.Battlefield.Cards)-1]
}

// walkBoard is a wide four-seat board: per seat, creature tokens, lands,
// artifacts and an enchantment, so every world rule has something to
// bar and something to leave alone. The first seat's first token can't
// be sacrificed this turn (#3275), so the static bar is in the mix too.
func walkBoard(t testing.TB, perSeat int) *Game {
	t.Helper()
	g := newActiveGameWithSeats(t, 4)
	for _, p := range g.Seats {
		for i := range perSeat {
			switch i % 5 {
			case 0, 1:
				pushWalkPermanent(g, p, fmt.Sprintf("Spirit %d", i), "Token Creature — Spirit")
			case 2:
				pushWalkPermanent(g, p, fmt.Sprintf("Forest %d", i%3), "Basic Land — Forest")
			case 3:
				pushWalkPermanent(g, p, fmt.Sprintf("Treasure %d", i%4), "Token Artifact — Treasure")
			default:
				pushWalkPermanent(g, p, "Aura Shell", "Enchantment")
			}
		}
	}
	return g
}

func walkSpecs() map[string]*TargetSpec {
	permanent := func(label string, ok func(Card) bool) *TargetSpec {
		return &TargetSpec{
			Mode: "permanent", Label: label, Zones: []ZoneKind{ZoneBattlefield},
			CardOK: func(_ *Game, _ uuid.UUID, c Card, _ ZoneKind) bool { return ok(c) },
			Min:    1, Max: 1,
		}
	}
	return map[string]*TargetSpec{
		"a permanent": permanent("a permanent", func(Card) bool { return true }),
		"a creature":  permanent("a creature", func(c Card) bool { return c.IsCreature() }),
		"a land":      permanent("a land", func(c Card) bool { return c.IsLand() }),
		"two with different names": permanent("two permanents with different names", func(Card) bool { return true }).
			EachDifferent(&TargetDifference{
				Label: "have different names",
				Key: func(_ *Game, c Card, _ ZoneKind) (string, bool) {
					// Enchantments have no key, so the rule drops them.
					return c.Name, !c.IsEnchantment()
				},
			}),
	}
}

const (
	walkYasharnOracle = "walk-fixture-yasharn" // Players can't pay life or sacrifice nonland permanents …
	walkAngelOracle   = "walk-fixture-angel"   // Players can't pay life or sacrifice creatures …
)

// stubWalkWorldRules gives the two fixture oracles their world rule as a
// self-only layer-6 static, the way Yasharn and Angel of Jubilation
// carry theirs, so the walk reads it off the layered view.
func stubWalkWorldRules(t testing.TB) {
	t.Helper()
	self := func(target *Card, _ *Game, source *Card) bool { return target.InstanceID == source.InstanceID }
	statics := map[string][]StaticAbility{
		walkYasharnOracle: {{Layer: Layer6Ability, AppliesTo: self,
			Apply: func(c *Characteristic, _ *Card, _ *Game, _ *Card) {
				c.ExtraRestrictions |= PlayersCantPayLifeOrSacrificeNonlandToCastOrActivate
			}}},
		walkAngelOracle: {{Layer: Layer6Ability, AppliesTo: self,
			Apply: func(c *Characteristic, _ *Card, _ *Game, _ *Card) {
				c.ThirdRestrictions |= PlayersCantPayLifeOrSacrificeCreaturesToCastOrActivate
			}}},
	}
	prev := CatalogStaticAbilities
	t.Cleanup(func() { CatalogStaticAbilities = prev })
	CatalogStaticAbilities = func(key string) []StaticAbility {
		if s, ok := statics[key]; ok {
			return s
		}
		if prev != nil {
			return prev(key)
		}
		return nil
	}
}

// setWalkWorldRule seats the rule's source under the last seat, so the
// rule is on the board the way a real game has it.
func setWalkWorldRule(t *testing.T, g *Game, rule string) {
	t.Helper()
	last := g.Seats[len(g.Seats)-1].ID
	push := func(name, oracle string) {
		pushTypedTestCard(g, Card{Name: name, TypeLine: "Legendary Creature — Angel", OracleID: oracle, Owner: last, Controller: last, Power: 3, Toughness: 3})
	}
	switch rule {
	case "Yasharn":
		push("Walk Yasharn", walkYasharnOracle)
	case "Angel of Jubilation":
		push("Walk Angel", walkAngelOracle)
	case "both":
		push("Walk Yasharn", walkYasharnOracle)
		push("Walk Angel", walkAngelOracle)
	}
	g.WithWriteLock(func() {
		g.layerVersion.Add(1)
		g.RecomputeLayersIfStaleLocked()
	})
}

// #6997: on a 200-permanent board the one-read walk offers exactly the
// per-candidate walk's list, in its order, for every seat and every
// clause, under no rule, Yasharn's, Angel of Jubilation's and both.
func TestSacrificeCostCandidatesReadTheWorldRulesOnce(t *testing.T) {
	for _, rule := range []string{"none", "Yasharn", "Angel of Jubilation", "both"} {
		t.Run(rule, func(t *testing.T) {
			stubWalkWorldRules(t)
			g := walkBoard(t, 50)
			first := g.Seats[0]
			var firstToken uuid.UUID
			for i := range g.Battlefield.Cards {
				if c := &g.Battlefield.Cards[i]; c.Controller == first.ID && c.IsCreature() {
					firstToken = c.InstanceID
					break
				}
			}
			setWalkWorldRule(t, g, rule)
			markCantBeSacrificed(t, g, firstToken)
			nonEmpty := 0
			for name, spec := range walkSpecs() {
				for _, p := range g.Seats {
					var got, want []uuid.UUID
					g.WithWriteLock(func() {
						want = sacrificeCostCandidatesPerCandidate(g, p.ID, uuid.Nil, spec)
						got = g.SacrificeCostCandidatesForEffect(p.ID, uuid.Nil, spec)
					})
					if !slices.Equal(got, want) {
						t.Errorf("%s, seat %s: got %d candidates, want %d (%v vs %v)", name, p.ID, len(got), len(want), got, want)
					}
					if len(want) > 0 {
						nonEmpty++
					}
					if p == first && slices.Contains(got, firstToken) {
						t.Errorf("%s: the token that can't be sacrificed is offered", name)
					}
					// The rule must actually be read, or the two walks
					// agree for the wrong reason.
					for _, id := range got {
						c := findBattlefieldCard(g, id)
						if (rule == "Yasharn" || rule == "both") && !c.IsLand() {
							t.Errorf("%s: %s is offered under Yasharn's rule", name, c.Name)
						}
						if rule == "Angel of Jubilation" && c.IsCreature() {
							t.Errorf("%s: %s is offered under Angel's rule", name, c.Name)
						}
					}
				}
			}
			if nonEmpty == 0 {
				t.Fatal("no clause had any candidate: the comparison proved nothing")
			}
		})
	}
}

// BenchmarkSacrificeCostCandidatesOnATokenBoard is one candidate walk for
// one seat on a board of 200 creature tokens (#6997).
func BenchmarkSacrificeCostCandidatesOnATokenBoard(b *testing.B) {
	g := newActiveGameWithSeats(b, 2)
	me := g.Seats[0]
	for i := range 200 {
		pushWalkPermanent(g, me, fmt.Sprintf("Spirit %d", i), "Token Creature — Spirit")
	}
	spec := walkSpecs()["a creature"]
	b.ResetTimer()
	for b.Loop() {
		g.WithWriteLock(func() {
			if len(g.SacrificeCostCandidatesForEffect(me.ID, uuid.Nil, spec)) != 200 {
				b.Fatal("want 200 candidates")
			}
		})
	}
}
