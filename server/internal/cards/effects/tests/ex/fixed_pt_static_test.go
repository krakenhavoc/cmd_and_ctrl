package testsex

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// fixed_pt_static_test.go — #8540. The trigger-order check reads past a
// P/T static that declares StaticAbility.FixedPT (a fixed amount on its
// source's host, whatever else changes) or ReadsCreaturesOnly (its output
// reads only the creatures on the battlefield, never a tap, a counter, a
// hand, a library, a graveyard or a life total). A wrong declaration would
// let a batch go unasked where the order shows, so every declaration in
// the catalog is held to it here.

// ptProbe seats st's card attached to a Bear, with more creatures around,
// and reports what st gives each object it applies to before and after
// change, and whether it applies to anything but the host.
func ptProbe(t *testing.T, oracle, name string, st game.StaticAbility, change func(g *game.Game, me, opp *game.Player)) (problems []string) {
	t.Helper()
	if st.AppliesTo == nil || st.Apply == nil {
		return []string{"it has no AppliesTo or Apply"}
	}
	if st.Layer != game.Layer7PT {
		return []string{fmt.Sprintf("it is in layer %v, not 7", st.Layer)}
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	src := effectstest.PushCatalogPermanent(g, me.ID, name, "Artifact — Equipment", oracle, false)
	host := effectstest.PushCatalogPermanent(g, me.ID, "Probe Bear", "Creature — Bear", "", false)
	effectstest.PushCatalogPermanent(g, me.ID, "Probe Ox", "Creature — Ox", "", false)
	effectstest.PushCatalogPermanent(g, opp.ID, "Probe Bear", "Creature — Bear", "", false)
	effectstest.PushToken(g, me.ID, game.Card{Name: "Saproling", TypeLine: "Token Creature — Saproling", Power: 1, Toughness: 1})
	effectstest.PushLands(g, me.ID, 3)
	effectstest.AttachForTest(t, g, src, host)
	read := func() map[uuid.UUID][2]int {
		out := map[uuid.UUID][2]int{}
		g.WithWriteLock(func() {
			var source *game.Card
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == src {
					source = &g.Battlefield.Cards[i]
				}
			}
			for i := range g.Battlefield.Cards {
				c := &g.Battlefield.Cards[i]
				if !st.AppliesTo(c, g, source) {
					continue
				}
				var ch game.Characteristic
				st.Apply(&ch, c, g, source)
				out[c.InstanceID] = [2]int{ch.Power, ch.Toughness}
			}
		})
		return out
	}
	before := read()
	g.WithWriteLock(func() { change(g, me, opp) })
	after := read()
	if len(before) != len(after) {
		problems = append(problems, fmt.Sprintf("it applies to %d objects before and %d after", len(before), len(after)))
	}
	for id, b := range before {
		if a := after[id]; a != b {
			problems = append(problems, fmt.Sprintf("it gives %v before and %v after", b, a))
		}
		if st.FixedPT && id != host {
			problems = append(problems, "it applies to an object its source is not attached to")
		}
	}
	return problems
}

// ptProbeChanges are what neither declaration may see: taps, counters,
// a draw, cards put into a graveyard, life totals and the turn.
var ptProbeChanges = map[string]func(g *game.Game, me, opp *game.Player){
	"every permanent tapped": func(g *game.Game, _, _ *game.Player) {
		for i := range g.Battlefield.Cards {
			g.Battlefield.Cards[i].Tapped = true
		}
	},
	"counters on every creature": func(g *game.Game, _, _ *game.Player) {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.Counters == nil {
				c.Counters = map[string]int{}
			}
			c.Counters[game.CounterPlusOne] += 2
			c.Counters[game.CounterMinusOne]++
		}
	},
	"cards drawn and put into graveyards": func(g *game.Game, me, opp *game.Player) {
		for _, p := range []*game.Player{me, opp} {
			for i := 0; i < 3 && p.Library.Size() > 0; i++ {
				c, _ := p.Library.PopTop()
				p.Hand.PushTop(c)
			}
			p.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Probe Grizzly", TypeLine: "Creature — Bear", Owner: p.ID, Controller: p.ID, Power: 1, Toughness: 1})
			p.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Probe Bolt", TypeLine: "Instant", Owner: p.ID, Controller: p.ID})
		}
	},
	"life totals changed": func(_ *game.Game, me, opp *game.Player) {
		me.Life += 13
		opp.Life -= 9
	},
	"the next turn": func(g *game.Game, _, _ *game.Player) {
		g.Turn.Seq++
		g.Turn.Round++
		g.Turn.ActiveSeat = (g.Turn.ActiveSeat + 1) % len(g.Seats)
	},
}

func TestFixedPTStaticsAddAFixedAmountToTheirHost(t *testing.T) {
	declared := 0
	for _, spec := range effects.All() {
		d := effects.Defs[spec.OracleID]
		if d == nil {
			continue
		}
		for i, st := range d.Static {
			if !st.FixedPT {
				continue
			}
			declared++
			for what, change := range ptProbeChanges {
				for _, p := range ptProbe(t, spec.OracleID, spec.Name, st, change) {
					t.Errorf("%s static %d (%q) declares FixedPT, but with %s %s", spec.Name, i, st.Label, what, p)
				}
			}
		}
	}
	// Every Equipment and Aura built on effects.PumpAttached.
	if declared < 50 {
		t.Errorf("%d FixedPT declarations found, want at least 50: the test has lost sight of the catalog", declared)
	}
}

func TestReadsCreaturesOnlyStaticsIgnoreTapsCardsAndLife(t *testing.T) {
	declared := 0
	for _, spec := range effects.All() {
		d := effects.Defs[spec.OracleID]
		if d == nil {
			continue
		}
		for i, st := range d.Static {
			if !st.ReadsCreaturesOnly {
				continue
			}
			declared++
			for what, change := range ptProbeChanges {
				for _, p := range ptProbe(t, spec.OracleID, spec.Name, st, change) {
					t.Errorf("%s static %d (%q) declares ReadsCreaturesOnly, but with %s %s", spec.Name, i, st.Label, what, p)
				}
			}
		}
	}
	if declared < 1 {
		t.Errorf("%d ReadsCreaturesOnly declarations found: the test has lost sight of Sword of the Squeak", declared)
	}
}

// A card file that narrows PumpAttached's AppliesTo loses the declaration
// as it is filed: Toralf's "+3/+0 as long as it's legendary" reads the
// host's supertype, which a batch could change.
func TestANarrowedPumpAttachedIsNotFixed(t *testing.T) {
	for _, spec := range effects.All() {
		if spec.Name != "Toralf's Hammer" {
			continue
		}
		d := effects.Defs[spec.OracleID]
		if d == nil {
			t.Fatal("Toralf's Hammer is not filed")
		}
		for _, st := range d.Static {
			if st.Layer == game.Layer7PT && st.FixedPT {
				t.Errorf("%q keeps FixedPT", st.Label)
			}
		}
		return
	}
	t.Skip("Toralf's Hammer is not in the catalog")
}

// The guard above is only as good as what it catches.
func TestAWrongFixedPTDeclarationIsCaught(t *testing.T) {
	const skullclamp = "65986c1b-8e51-4604-b685-d82fa7d1263a"
	right := effects.PumpAttached(1, -1)
	for what, change := range ptProbeChanges {
		if p := ptProbe(t, skullclamp, "Skullclamp", right, change); len(p) != 0 {
			t.Fatalf("Skullclamp's own pump is refused with %s: %v", what, p)
		}
	}
	wrong := map[string]game.StaticAbility{}
	perCard := right
	perCard.Apply = func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
		c.Power += seatOf(g, source.Controller).Hand.Size()
	}
	wrong["a pump per card in hand"] = perCard
	perLife := right
	perLife.Apply = func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
		c.Power += seatOf(g, source.Controller).Life / 10
	}
	wrong["a pump per ten life"] = perLife
	perCounter := right
	perCounter.Apply = func(c *game.Characteristic, target *game.Card, _ *game.Game, _ *game.Card) {
		c.Power += target.Counters[game.CounterPlusOne]
	}
	wrong["a pump per counter"] = perCounter
	perTapped := right
	perTapped.Apply = func(c *game.Characteristic, _ *game.Card, g *game.Game, _ *game.Card) {
		for _, o := range g.Battlefield.Cards {
			if !o.Tapped {
				c.Power++
			}
		}
	}
	wrong["a pump per untapped permanent"] = perTapped
	anthem := right
	anthem.AppliesTo = func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.Controller == source.Controller && target.IsCreature()
	}
	wrong["an anthem"] = anthem
	for name, st := range wrong {
		caught := false
		for _, change := range ptProbeChanges {
			if len(ptProbe(t, skullclamp, "Skullclamp", st, change)) > 0 {
				caught = true
			}
		}
		if !caught {
			t.Errorf("%s: the declaration was accepted", name)
		}
	}
}

// seatOf is the seated player with id, read without the game's lock (a
// static's Apply runs under it).
func seatOf(g *game.Game, id uuid.UUID) *game.Player {
	for _, p := range g.Seats {
		if p != nil && p.ID == id {
			return p
		}
	}
	return &game.Player{}
}
