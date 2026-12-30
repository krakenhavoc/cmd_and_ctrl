package testsex

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// fixed_pt_per_object_static_test.go — #10216. The trigger-order check reads past a
// lord's anthem that declares StaticAbility.PerObject when an item writes
// some other creature: what the anthem gives one creature may depend on
// that creature and the lord, never on another object. A wrong declaration
// would let a batch go unasked where the order shows, so every declaration
// in the catalog is held to it here.

// perObjectRead is what st gives one object: whether it applies, and the
// power and toughness it adds.
type perObjectRead struct {
	applies bool
	p, t    int
}

// perObjectRecompute brings every effective view up to date. Caller holds
// the write lock.
func perObjectRecompute(g *game.Game) {
	g.BumpLayerVersionForTest()
	g.RecomputeLayersIfStaleLocked()
}

// perObjectChanges change everything but the probe creature and the lord,
// then the lord's counters alone, then the probe creature in ways a fixed
// amount can't see.
var perObjectChanges = map[string]func(g *game.Game, me, opp *game.Player, probe, lord uuid.UUID){
	"every other permanent tapped, with counters": func(g *game.Game, _, _ *game.Player, probe, lord uuid.UUID) {
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID != probe && c.InstanceID != lord {
				c.Tapped = true
				c.Counters = map[string]int{game.CounterPlusOne: 2, game.CounterMinusOne: 1}
			}
		}
	},
	"every other creature an Ox": func(g *game.Game, _, _ *game.Player, probe, lord uuid.UUID) {
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID != probe && c.InstanceID != lord {
				c.TypeLine, c.Keywords = "Creature — Ox", nil
			}
		}
		perObjectRecompute(g)
	},
	"the other creatures gone": func(g *game.Game, _, _ *game.Player, probe, lord uuid.UUID) {
		kept := g.Battlefield.Cards[:0]
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == probe || c.InstanceID == lord || !c.IsCreature() {
				kept = append(kept, c)
			}
		}
		g.Battlefield.Cards = kept
		perObjectRecompute(g)
	},
	"more creatures": func(g *game.Game, me, opp *game.Player, _, _ uuid.UUID) {
		for _, p := range []*game.Player{me, opp} {
			g.Battlefield.Cards = append(g.Battlefield.Cards, game.Card{
				InstanceID: uuid.New(), Name: "Probe Changeling More", TypeLine: "Creature — Shapeshifter",
				Keywords: []string{game.KeywordChangeling}, Power: 1, Toughness: 1, Owner: p.ID, Controller: p.ID,
			})
		}
		perObjectRecompute(g)
	},
	"cards drawn, life changed and the next turn": func(g *game.Game, me, opp *game.Player, _, _ uuid.UUID) {
		ptProbeChanges["cards drawn and put into graveyards"](g, me, opp)
		ptProbeChanges["life totals changed"](g, me, opp)
		ptProbeChanges["the next turn"](g, me, opp)
	},
	// #10049: the trigger-order check reads +1/+1 counters put on a lord
	// as changing no rule its PerObject static makes
	// (withoutCounterBlindStatics), so they must not change its bonus.
	"+1/+1 counters on the lord": func(g *game.Game, _, _ *game.Player, _, lord uuid.UUID) {
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID == lord {
				c.Counters = map[string]int{game.CounterPlusOne: 3}
			}
		}
		perObjectRecompute(g)
	},
	"the probe tapped, with counters": func(g *game.Game, _, _ *game.Player, probe, _ uuid.UUID) {
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID == probe {
				c.Tapped = true
				c.Counters = map[string]int{game.CounterPlusOne: 3}
			}
		}
		perObjectRecompute(g)
	},
}

// perObjectProbe seats st's card as a creature beside a changeling of mine
// (every creature type, so a lord of any tribe reaches it), more creatures
// on both sides, and reports what st gives the changeling before and after
// change. applied is whether it reached the changeling at all.
func perObjectProbe(t *testing.T, oracle, name string, st game.StaticAbility, change func(g *game.Game, me, opp *game.Player, probe, lord uuid.UUID)) (applied bool, problems []string) {
	t.Helper()
	if st.AppliesTo == nil || st.Apply == nil {
		return false, []string{"it has no AppliesTo or Apply"}
	}
	if st.Layer != game.Layer7PT {
		return false, []string{fmt.Sprintf("it is in layer %v, not 7", st.Layer)}
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	lord := effectstest.PushCatalogPermanent(g, me.ID, name, "Creature — Shapeshifter", oracle, false)
	probe := effectstest.B34Changeling(g, me.ID, "Probe Changeling")
	effectstest.B34Changeling(g, me.ID, "Probe Changeling Mine")
	effectstest.B34Changeling(g, opp.ID, "Probe Changeling Theirs")
	effectstest.PushCatalogPermanent(g, me.ID, "Probe Bear", "Creature — Bear", "", false)
	effectstest.PushToken(g, me.ID, game.Card{Name: "Saproling", TypeLine: "Token Creature — Saproling", Power: 1, Toughness: 1})
	g.WithWriteLock(func() { perObjectRecompute(g) })
	read := func() perObjectRead {
		var out perObjectRead
		g.WithWriteLock(func() {
			var source, target *game.Card
			for i := range g.Battlefield.Cards {
				switch c := &g.Battlefield.Cards[i]; c.InstanceID {
				case lord:
					source = c
				case probe:
					target = c
				}
			}
			if source == nil || target == nil || !st.AppliesTo(target, g, source) {
				return
			}
			var ch game.Characteristic
			st.Apply(&ch, target, g, source)
			out = perObjectRead{true, ch.Power, ch.Toughness}
		})
		return out
	}
	before := read()
	g.WithWriteLock(func() { change(g, me, opp, probe, lord) })
	if after := read(); after != before {
		problems = append(problems, fmt.Sprintf("it gives the probe creature %+v before and %+v after", before, after))
	}
	return before.applies, problems
}

func TestPerObjectStaticsReadOnlyTheirObject(t *testing.T) {
	declared, reached := 0, 0
	for _, spec := range effects.All() {
		d := effects.Defs[spec.OracleID]
		if d == nil {
			continue
		}
		for i, st := range d.Static {
			if !st.PerObject {
				continue
			}
			declared++
			hit := false
			for what, change := range perObjectChanges {
				applied, problems := perObjectProbe(t, spec.OracleID, spec.Name, st, change)
				hit = hit || applied
				for _, p := range problems {
					t.Errorf("%s static %d (%q) declares PerObject, but with %s %s", spec.Name, i, st.Label, what, p)
				}
			}
			if hit {
				reached++
			}
		}
	}
	t.Logf("%d PerObject declarations, %d reached the probe", declared, reached)
	// Every lord built on effects.TribalAnthem; a chosen-tribe lord with no
	// tribe chosen reaches nothing.
	if declared < 100 || reached < declared/2 {
		t.Errorf("%d PerObject declarations found, %d reached the probe: the test has lost sight of the catalog's lords", declared, reached)
	}
}

// A card file that narrows a lord's AppliesTo loses the declaration as it
// is filed, and so does a static that isn't built on TribalAnthem.
func TestANarrowedLordIsNotPerObject(t *testing.T) {
	merfolk := effects.TribeFilter{Tribes: []string{"Merfolk"}, Others: true, YoursOnly: true}
	lord := effects.TribalAnthem(merfolk, 1, 1)
	narrowed := lord
	narrowed.AppliesTo = func(c *game.Card, g *game.Game, s *game.Card) bool {
		return merfolk.Matches(c, g, s) && g.Turn.Round%2 == 0
	}
	d := &game.CardDef{Static: []game.StaticAbility{lord, narrowed}}
	effects.FileDef("per-object-probe", d)
	if !d.Static[0].PerObject {
		t.Error("TribalAnthem lost PerObject as filed")
	}
	if d.Static[1].PerObject {
		t.Error("a narrowed lord kept PerObject")
	}
	if !narrowed.PerObject {
		t.Error("the card file's own static was changed, not a copy")
	}
}

// The guard above is only as good as what it catches: a "+1/+1 for each
// other creature you control" declared PerObject is refused.
func TestAWrongPerObjectDeclarationIsCaught(t *testing.T) {
	const merfolkSovereign = "16aba9af-7a12-4c3d-87eb-06278921cb7c"
	wrong := effects.TribalAnthem(effects.TribeFilter{Others: true, YoursOnly: true}, 1, 1)
	wrong.Apply = func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
		for i := range g.Battlefield.Cards {
			if o := &g.Battlefield.Cards[i]; o.IsCreature() && o.Controller == source.Controller {
				c.Power++
				c.Toughness++
			}
		}
	}
	caught := false
	for _, change := range perObjectChanges {
		if _, p := perObjectProbe(t, merfolkSovereign, "Merfolk Sovereign", wrong, change); len(p) > 0 {
			caught = true
		}
	}
	if !caught {
		t.Error("a count of the other creatures passed as PerObject")
	}
}
