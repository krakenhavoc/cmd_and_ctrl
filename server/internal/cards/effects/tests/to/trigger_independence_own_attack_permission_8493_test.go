package teststo

import (
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_own_attack_permission_8493_test.go — #8493: a
// counter on Thoughtbound Phantasm read as a rules write, because its one
// static ("as long as it has three or more +1/+1 counters, it can attack
// as though it didn't have defender") counted as rules-bearing. That
// static changes only whether Phantasm itself may be declared as an
// attacker, which no trigger resolving reads. trig74 saw 15 prompts:
// Phantasm's counter beside Mirko, Obsessive Theorist's (seeds 7474102,
// 7474106, 7474107).

const (
	t75PhantasmOracle = "ca14f1b6-e8c2-4ea5-9375-5ed63f355052"
	t75MirkoOracle    = "1692f19e-4906-4808-965f-5f0284004f55"
)

// t75PhantasmAndMirkoSurveil is Phantasm and Mirko under the active
// player, who surveils: both "whenever you surveil" counters trigger.
func t75PhantasmAndMirkoSurveil(t *testing.T) (*game.Game, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	phantasm := effectstest.B21Push(g, me.ID, "Thoughtbound Phantasm", "Creature — Spirit", t75PhantasmOracle, 2, 2)
	mirko := effectstest.B21Push(g, me.ID, "Mirko, Obsessive Theorist", "Legendary Creature — Vampire Detective", t75MirkoOracle, 1, 3)
	effectstest.ToMain(t, g)
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventSurveil, Actor: me.ID, LookedAt: 1}) })
	return g, phantasm, mirko
}

func t75Counters(g *game.Game, id uuid.UUID) int {
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == id {
			return c.Counters[game.CounterPlusOne]
		}
	}
	return -1
}

func TestAPhantasmCounterBesideMirkosDoesNotAsk(t *testing.T) {
	g, phantasm, mirko := t75PhantasmAndMirkoSurveil(t)
	if ch := t61Settle(t, g); ch != nil {
		t.Fatalf("Thoughtbound Phantasm's counter beside Mirko's asked: %q", ch.TriggerOrderWhy)
	}
	if t75Counters(g, phantasm) != 1 || t75Counters(g, mirko) != 1 {
		t.Errorf("counters %d and %d, want one each", t75Counters(g, phantasm), t75Counters(g, mirko))
	}
}

// A static on the counter's object that reaches past it still makes the
// counter a rules write: here Phantasm's def is given an anthem whose
// condition reads its counters.
func TestACounterOnAnObjectWithAnAnthemStillAsks(t *testing.T) {
	prev := game.CatalogLookup
	game.CatalogLookup = func(key string) *game.CardDef {
		d := prev(key)
		if d == nil || key != t75PhantasmOracle {
			return d
		}
		cp := *d
		cp.Static = append(append([]game.StaticAbility(nil), d.Static...), game.StaticAbility{
			Layer: game.Layer7PT,
			Label: "As long as this creature has a +1/+1 counter on it, other creatures you control get +1/+0.",
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID != source.InstanceID && target.Controller == source.Controller &&
					source.Counters[game.CounterPlusOne] > 0
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) { c.Power++ },
		})
		return &cp
	}
	t.Cleanup(func() { game.CatalogLookup = prev })
	g, _, _ := t75PhantasmAndMirkoSurveil(t)
	if ch := t61Settle(t, g); ch == nil {
		t.Fatal("a counter on a creature with a counter-gated anthem beside Mirko's counter did not ask")
	}
}

// Every static that declares OwnAttackPermission adds only a defender
// waiver, and only to its own source, however many counters it has and
// whether or not it is monstrous.
func TestOwnAttackPermissionStaticsOnlyWaiveTheirSourcesDefender(t *testing.T) {
	declared, applied := 0, 0
	for _, spec := range effects.All() {
		for i, st := range spec.Static {
			if !st.OwnAttackPermission {
				continue
			}
			declared++
			if st.AppliesTo == nil || st.Apply == nil {
				t.Errorf("%s static %d declares OwnAttackPermission with no AppliesTo or Apply", spec.Name, i)
				continue
			}
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			src := effectstest.B21Push(g, me.ID, spec.Name, "Creature — Wall", spec.OracleID, 0, 4)
			mine := effectstest.B21Push(g, me.ID, "Probe Wall", "Creature — Wall", "", 0, 4)
			theirs := effectstest.B21Push(g, opp.ID, "Probe Wall", "Creature — Wall", "", 0, 4)
			sawSource := false
			g.WithWriteLock(func() {
				var source *game.Card
				for j := range g.Battlefield.Cards {
					c := &g.Battlefield.Cards[j]
					if c.InstanceID == src {
						c.Counters = map[string]int{game.CounterPlusOne: 9}
						c.Monstrous = true
						source = c
					}
				}
				for j := range g.Battlefield.Cards {
					c := &g.Battlefield.Cards[j]
					applies := st.AppliesTo(c, g, source)
					switch c.InstanceID {
					case src:
						sawSource = applies
					case mine, theirs:
						if applies {
							t.Errorf("%s static %d declares OwnAttackPermission but applies to another creature", spec.Name, i)
						}
					}
				}
				var before, after game.Characteristic
				st.Apply(&after, source, g, source)
				after.DefenderWaivers = nil
				if !reflect.DeepEqual(before, after) {
					t.Errorf("%s static %d declares OwnAttackPermission but changes more than its defender waivers: %+v", spec.Name, i, after)
				}
			})
			if sawSource {
				applied++
			}
		}
	}
	if declared < 20 {
		t.Errorf("%d OwnAttackPermission statics, want at least 20: the probe has lost sight of the catalog", declared)
	}
	// A condition the probe doesn't meet (an artifact entered this turn)
	// leaves a row unapplied; Phantasm's nine counters and Colossus of
	// Akros' monstrosity at least must show the probe reaches the source.
	if applied < 2 {
		t.Errorf("%d OwnAttackPermission statics applied to their source: the probe's source is wrong", applied)
	}
}
