package testsso

import (
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// some_disassembly_required_test.go — Some Disassembly Required and the
// keyword division (S82 GAP12, game/keyword_division.go): the division is
// announced with the activation (CR 601.2d), each target gets at least one
// keyword ability, the shares last until end of turn, a keyword written as
// a catalog row moves whole, and in December the controller gains 1 life
// per keyword divided.

const (
	sdrOracle       = "26eb864c-da34-4896-9e67-32efe441d28d"
	sdrBattler      = "592689f2-f17c-40d6-b880-431f4b6a6b0c" // Bristlebane Battler: trample, ward {2}
	sdrBattlerTL    = "Creature — Kithkin Soldier"
	sdrEnchantment  = "Enchantment"
	sdrBearTypeLine = "Creature — Bear"
)

func TestSomeDisassemblyRequiredIsFull(t *testing.T) {
	spec, ok := effects.Lookup(sdrOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("want Full with no caveats, got %v %v (registered %v)", spec.Completeness, spec.Caveats, ok)
	}
}

// sdrCalendar pins the server calendar to a day of `month`.
func sdrCalendar(t *testing.T, month time.Month) {
	t.Helper()
	now := time.Date(2026, month, 10, 12, 0, 0, 0, time.UTC)
	t.Cleanup(game.SetWallClockNowForTest(func() time.Time { return now }))
}

// sdrTable is the enchantment, a three-keyword creature to sacrifice and
// two bears under the first seat, in its precombat main phase.
func sdrTable(t *testing.T) (g *game.Game, me *game.Player, sdr, fodder, a, b uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	me = g.Seats[0]
	sdr = effectstest.GaPut(g, me.ID, "Some Disassembly Required", sdrEnchantment, sdrOracle)
	fodder = effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Fodder", TypeLine: "Creature — Bird", Power: 1, Toughness: 1, Keywords: []string{"flying", "haste", "lifelink"}})
	a = effectstest.B12Creature(g, me.ID, "Bear A", sdrBearTypeLine, 2, 2)
	b = effectstest.B12Creature(g, me.ID, "Bear B", sdrBearTypeLine, 2, 2)
	return g, me, sdr, fodder, a, b
}

func sdrActivate(g *game.Game, me *game.Player, sdr, fodder uuid.UUID, targets []uuid.UUID, div map[string]uuid.UUID) error {
	effectstest.B06AddMana(me, "B")
	refs := make([]game.TargetRef, 0, len(targets))
	for _, id := range targets {
		refs = append(refs, game.TargetRef{Kind: game.TargetCard, ID: id})
	}
	return g.ActivateCatalogAbility(me.ID, sdr, 0, game.ActivateAbilityParams{
		Strict: true, SacrificeIDs: []uuid.UUID{fodder}, Targets: refs, KeywordDivision: div,
	})
}

func TestSomeDisassemblyRequiredDividesAndTheSharesLastTheTurn(t *testing.T) {
	sdrCalendar(t, time.June)
	g, me, sdr, fodder, a, b := sdrTable(t)
	life := me.Life
	if err := sdrActivate(g, me, sdr, fodder, []uuid.UUID{a, b}, map[string]uuid.UUID{"flying": a, "haste": a, "lifelink": b}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if g.Battlefield.Contains(fodder) {
		t.Fatal("the creature was not sacrificed")
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range []struct {
		id   uuid.UUID
		kw   string
		want bool
	}{{a, "flying", true}, {a, "haste", true}, {a, "lifelink", false}, {b, "lifelink", true}, {b, "flying", false}} {
		if got := effectstest.EffectiveAbilitiesContain(t, g, c.id, c.kw); got != c.want {
			t.Errorf("%s has %s = %v, want %v", c.id, c.kw, got, c.want)
		}
	}
	if me.Life != life {
		t.Errorf("life %d, want %d: it is not December", me.Life, life)
	}
	effectstest.EndTurn(t, g)
	if effectstest.EffectiveAbilitiesContain(t, g, a, "flying") || effectstest.EffectiveAbilitiesContain(t, g, b, "lifelink") {
		t.Error("the shares outlived the turn")
	}
}

func TestSomeDisassemblyRequiredInDecemberGainsALifePerKeyword(t *testing.T) {
	sdrCalendar(t, time.December)
	g, me, sdr, fodder, a, _ := sdrTable(t)
	life := me.Life
	// A lone target may omit the division: it takes them all.
	if err := sdrActivate(g, me, sdr, fodder, []uuid.UUID{a}, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+3 {
		t.Errorf("life %d, want %d (three keywords)", me.Life, life+3)
	}
	for _, kw := range []string{"flying", "haste", "lifelink"} {
		if !effectstest.EffectiveAbilitiesContain(t, g, a, kw) {
			t.Errorf("the lone target lacks %s", kw)
		}
	}
}

// CR 601.2d: each target at least one, every ability given, never to a
// non-target or to the sacrificed creature itself.
func TestSomeDisassemblyRequiredRefusesABadDivision(t *testing.T) {
	sdrCalendar(t, time.June)
	for _, c := range []struct {
		name string
		div  func(a, b, fodder uuid.UUID) ([]uuid.UUID, map[string]uuid.UUID)
	}{
		{"a target with nothing", func(a, b, _ uuid.UUID) ([]uuid.UUID, map[string]uuid.UUID) {
			return []uuid.UUID{a, b}, map[string]uuid.UUID{"flying": a, "haste": a, "lifelink": a}
		}},
		{"an ability left out", func(a, b, _ uuid.UUID) ([]uuid.UUID, map[string]uuid.UUID) {
			return []uuid.UUID{a, b}, map[string]uuid.UUID{"flying": a, "haste": b}
		}},
		{"a share to a non-target", func(a, b, _ uuid.UUID) ([]uuid.UUID, map[string]uuid.UUID) {
			return []uuid.UUID{a}, map[string]uuid.UUID{"flying": a, "haste": a, "lifelink": b}
		}},
		{"an ability it does not have", func(a, b, _ uuid.UUID) ([]uuid.UUID, map[string]uuid.UUID) {
			return []uuid.UUID{a, b}, map[string]uuid.UUID{"flying": a, "haste": a, "lifelink": b, "trample": b}
		}},
		{"two targets, no division", func(a, b, _ uuid.UUID) ([]uuid.UUID, map[string]uuid.UUID) {
			return []uuid.UUID{a, b}, nil
		}},
		{"the sacrificed creature as a target", func(a, _, fodder uuid.UUID) ([]uuid.UUID, map[string]uuid.UUID) {
			return []uuid.UUID{a, fodder}, map[string]uuid.UUID{"flying": a, "haste": a, "lifelink": fodder}
		}},
	} {
		g, me, sdr, fodder, a, b := sdrTable(t)
		targets, div := c.div(a, b, fodder)
		if err := sdrActivate(g, me, sdr, fodder, targets, div); err == nil {
			t.Errorf("%s: activated", c.name)
		}
		if !g.Battlefield.Contains(fodder) {
			t.Errorf("%s: the refused activation sacrificed the creature", c.name)
		}
	}
}

// Bristlebane Battler's ward is a catalog row: divided to a bear, it is the
// bear's until end of turn, and an opponent's spell targeting it meets ward.
func TestSomeDisassemblyRequiredMovesAKeywordRowWhole(t *testing.T) {
	sdrCalendar(t, time.June)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	me, opp := g.Seats[0], g.Seats[1]
	sdr := effectstest.GaPut(g, me.ID, "Some Disassembly Required", sdrEnchantment, sdrOracle)
	battler := effectstest.GaPut(g, me.ID, "Bristlebane Battler", sdrBattlerTL, sdrBattler)
	bear := effectstest.B12Creature(g, me.ID, "Bear", sdrBearTypeLine, 2, 2)
	var kws []game.KeywordAbility
	g.ReadSnapshot(func() { kws = g.KeywordAbilitiesForEffect(battler) })
	var ward string
	for _, k := range kws {
		if k.Name == "ward" {
			ward = k.ID
		}
	}
	if ward == "" {
		t.Fatalf("the Battler's keyword abilities %v have no ward", kws)
	}
	div := map[string]uuid.UUID{}
	for _, k := range kws {
		div[k.ID] = bear
	}
	if err := sdrActivate(g, me, sdr, battler, []uuid.UUID{bear}, div); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var names []string
	g.ReadSnapshot(func() {
		for _, k := range g.KeywordAbilitiesForEffect(bear) {
			names = append(names, k.Name)
		}
	})
	if !slices.Contains(names, "ward") {
		t.Fatalf("the bear's keyword abilities %v have no ward", names)
	}
	if err := g.PassPriority(); err != nil {
		t.Fatalf("PassPriority: %v", err)
	}
	blade := effectstest.CastAtWardedCreature(t, g, opp, bear)
	for i := 0; i < 8 && !effectstest.HasPayUnlessFor(g, opp.ID); i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if !effectstest.HasPayUnlessFor(g, opp.ID) {
		t.Fatal("no ward payment prompt: the bear did not get the Battler's ward")
	}
	effectstest.AnswerPayUnless(t, g, opp.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) || !opp.Graveyard.Contains(blade) {
		t.Error("declining the divided ward must counter the spell")
	}
}
