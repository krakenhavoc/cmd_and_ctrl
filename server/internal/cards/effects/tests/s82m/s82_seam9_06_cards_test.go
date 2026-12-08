package testss82m

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam9_06_cards_test.go — S82 seam S9-06 (#6479), player resources
// and designations II, batch h013, driven through the engine.

const (
	s906AcorneliaOracle = "c4edcdc0-91de-410c-95dd-219efcef692a"
)

func TestS906CardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		s906AcorneliaOracle: "Acornelia, Fashionable Filcher",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v, %+v", name, ok, spec.Name)
		}
	}
}

func s906Counters(g *game.Game, p *game.Player, kind string) int {
	n := 0
	g.ReadSnapshot(func() { n = p.Counters[kind] })
	return n
}

func s906Give(t *testing.T, g *game.Game, p *game.Player, kind string, n int) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.AddPlayerCounterForEffect(p.ID, kind, n); err != nil {
			t.Fatal(err)
		}
	})
}

// --- Acornelia, Fashionable Filcher ----------------------------------

func s906Acornelia(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g, me, opp := effectstest.P7Table(t)
	acornelia := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Acornelia, Fashionable Filcher", TypeLine: "Legendary Creature — Squirrel",
		ManaCost: "{3}{B}", OracleID: s906AcorneliaOracle, Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID,
	})
	return g, me, opp, acornelia
}

func s906SquirrelArt() *game.PrintedFacts {
	return &game.PrintedFacts{IllustrationID: "11111111-1111-4111-8111-111111111111", ArtTagged: true, ArtTags: []string{"squirrel", "tree"}}
}

// A spell with a squirrel in its art gets {A}; one whose art shows none, or
// whose art is not known, does not. A Squirrel you control entering gets
// {A}, and so does one dying; an opponent's Squirrel does neither.
func TestAcorneliaGetsAcornsFromSquirrelArtAndSquirrels(t *testing.T) {
	g, me, opp, _ := s906Acornelia(t)
	// A Squirrel creature spell whose art shows a squirrel: two acorns (the
	// cast and the Squirrel entering).
	sq := effectstest.CastFromHand(t, g, game.Card{Name: "Squirrel Spell", TypeLine: "Creature — Squirrel", ManaCost: "{G}",
		Power: 1, Toughness: 1, Printed: s906SquirrelArt()}, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := s906Counters(g, me, effects.CounterAcorn); got != 2 {
		t.Fatalf("acorns after a squirrel-art Squirrel %d, want 2", got)
	}
	// A spell whose art shows no squirrel, and one whose art is unknown.
	for _, printed := range []*game.PrintedFacts{
		{IllustrationID: "22222222-2222-4222-8222-222222222222", ArtTagged: true, ArtTags: []string{"tree"}},
		{IllustrationID: "33333333-3333-4333-8333-333333333333"},
		nil,
	} {
		effectstest.CastFromHand(t, g, game.Card{Name: "Plain Spell", TypeLine: "Artifact", ManaCost: "{1}", Printed: printed}, game.CastSpellParams{})
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PassPriorityAroundTable(t, g)
	}
	if got := s906Counters(g, me, effects.CounterAcorn); got != 2 {
		t.Fatalf("acorns after spells with no squirrel art %d, want 2", got)
	}
	// The Squirrel dies: one more.
	effectstest.KillCreature(t, g, me.ID, sq)
	effectstest.PassPriorityAroundTable(t, g)
	if got := s906Counters(g, me, effects.CounterAcorn); got != 3 {
		t.Fatalf("acorns after a Squirrel died %d, want 3", got)
	}
	// An opponent's Squirrel enters and dies: nothing.
	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Their Squirrel",
		TypeLine: "Creature — Squirrel", Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID})
	effectstest.KillCreature(t, g, opp.ID, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	if got := s906Counters(g, me, effects.CounterAcorn); got != 3 {
		t.Fatalf("acorns after an opponent's Squirrel died %d, want 3", got)
	}
	if got := s906Counters(g, opp, effects.CounterAcorn); got != 0 {
		t.Fatalf("the opponent has %d acorns", got)
	}
}

// Acornelia is a Squirrel: she gets you {A} as she dies.
func TestAcorneliaHerselfDyingGetsAnAcorn(t *testing.T) {
	g, me, _, acornelia := s906Acornelia(t)
	effectstest.KillCreature(t, g, me.ID, acornelia)
	effectstest.PassPriorityAroundTable(t, g)
	if got := s906Counters(g, me, effects.CounterAcorn); got != 1 {
		t.Fatalf("acorns after Acornelia died %d, want 1", got)
	}
}

// "{2}{B}, Pay X {A}: Target creature gets -X/-X" spends exactly X acorns;
// X may not exceed what you have (CR 118.3), and a refused activation spends
// nothing. "{G}, Pay X {A}" pumps by X.
func TestAcorneliaPaysXAcorns(t *testing.T) {
	g, me, opp, acornelia := s906Acornelia(t)
	victim := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Ogre",
		TypeLine: "Creature — Ogre", Power: 4, Toughness: 4, Owner: opp.ID, Controller: opp.ID})
	s906Give(t, g, me, effects.CounterAcorn, 3)
	at := []game.TargetRef{{Kind: game.TargetCard, ID: victim}}
	err := g.ActivateCatalogAbility(me.ID, acornelia, 0, game.ActivateAbilityParams{XValue: 4, Targets: at})
	if !errors.Is(err, game.ErrInsufficientPlayerCounters) {
		t.Fatalf("X=4 with 3 acorns: err = %v, want ErrInsufficientPlayerCounters", err)
	}
	if got := s906Counters(g, me, effects.CounterAcorn); got != 3 {
		t.Fatalf("a refused activation left %d acorns, want 3", got)
	}
	if !game.AbilityCost(effects.PayXPlayerCounters(effects.CounterAcorn)).DemandsX() {
		t.Fatal("Pay X {A} does not demand an X")
	}
	effectstest.P7Activate(t, g, me, acornelia, 0, game.ActivateAbilityParams{XValue: 2, Targets: at})
	if got := s906Counters(g, me, effects.CounterAcorn); got != 1 {
		t.Fatalf("acorns after paying X=2: %d, want 1", got)
	}
	if p, tg := effectstest.EffectivePower(t, g, victim), effectstest.EffectiveToughness(t, g, victim); p != 2 || tg != 2 {
		t.Fatalf("Ogre %d/%d after -2/-2, want 2/2", p, tg)
	}
	effectstest.P7Activate(t, g, me, acornelia, 1, game.ActivateAbilityParams{XValue: 1,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: acornelia}}})
	if got := s906Counters(g, me, effects.CounterAcorn); got != 0 {
		t.Fatalf("acorns after paying X=1: %d, want 0", got)
	}
	if p := effectstest.EffectivePower(t, g, acornelia); p != 4 {
		t.Fatalf("Acornelia power %d after +1/+1, want 4", p)
	}
	// X=0 with no acorns is a legal payment of nothing.
	effectstest.P7Activate(t, g, me, acornelia, 1, game.ActivateAbilityParams{XValue: 0,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: acornelia}}})
}
