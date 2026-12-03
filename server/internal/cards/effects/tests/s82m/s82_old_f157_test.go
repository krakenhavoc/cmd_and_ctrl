package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f157_test.go — gap7 batch f157 (#6479): Ineffable Blessing (both),
// Oddly Uneven, Old Fogey, Watermarket and Abstract Iguanart, on S7-10's
// printed facts, driven through the engine.

const (
	f157BlessingBorder = "b918fee5-8602-4c1a-a802-19c5f1a0aa81"
	f157BlessingFlavor = "c74f2cd8-e06d-4ceb-babd-f16864de57c8"
	f157OddlyUneven    = "ef2ca5fc-aadb-4490-98b0-fa34d9554c27"
	f157OldFogey       = "9fc8eeea-a146-44de-ab79-0f41c59003a5"
	f157Watermarket    = "84d89a3d-4b28-4e19-8298-737ec6a06238"
	f157Iguanart       = "87a4806e-8d5e-473b-8d6d-665e45a5e042"
)

func TestF157CardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f157BlessingBorder: "Ineffable Blessing", f157BlessingFlavor: "Ineffable Blessing", f157OddlyUneven: "Oddly Uneven",
		f157OldFogey: "Old Fogey", f157Watermarket: "Watermarket", f157Iguanart: "Abstract Iguanart",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
}

func f157Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

// f157Enter casts a free creature with the given printing and lets it resolve.
func f157Enter(t *testing.T, g *game.Game, name string, printed *game.PrintedFacts) {
	t.Helper()
	effectstest.CastFromHand(t, g, game.Card{Name: name, TypeLine: "Creature — Bear", Power: 1, Toughness: 1, Printed: printed}, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
}

func f157Hand(p *game.Player) int { return len(p.Hand.Cards) }

func f157Stock(p *game.Player) {
	for i := 0; i < 10; i++ {
		effectstest.PushLibraryTyped(p, "Card", "Creature — Bear")
	}
}

func TestF157IneffableBlessingBorder(t *testing.T) {
	for _, tc := range []struct {
		choice  string
		printed *game.PrintedFacts
		draws   int
	}{
		{"silver-bordered", &game.PrintedFacts{BorderColor: "silver"}, 1},
		{"silver-bordered", &game.PrintedFacts{BorderColor: "white"}, 0},
		{"silver-bordered", &game.PrintedFacts{BorderColor: "black"}, 0},
		{"silver-bordered", nil, 0},
		{"white-bordered", &game.PrintedFacts{BorderColor: "white"}, 1},
		{"white-bordered", &game.PrintedFacts{BorderColor: "silver"}, 0},
	} {
		g, me, _ := f157Table(t)
		f157Stock(me)
		effectstest.CastSiege(t, g, "Ineffable Blessing", f157BlessingBorder, tc.choice)
		effectstest.PassPriorityAroundTable(t, g)
		before := f157Hand(me)
		f157Enter(t, g, "Bear", tc.printed)
		if got := f157Hand(me) - before; got != tc.draws {
			t.Errorf("%s, %+v: drew %d, want %d", tc.choice, tc.printed, got, tc.draws)
		}
	}
}

func TestF157IneffableBlessingFlavor(t *testing.T) {
	for _, tc := range []struct {
		choice  string
		printed *game.PrintedFacts
		draws   int
	}{
		{"Flavorful", &game.PrintedFacts{FlavorText: "Grr."}, 1},
		{"Flavorful", &game.PrintedFacts{}, 0},
		{"Flavorful", nil, 0},
		{"Bland", &game.PrintedFacts{FlavorText: "Grr."}, 0},
		{"Bland", &game.PrintedFacts{SetCode: "ust"}, 1},
		{"Bland", nil, 1},
	} {
		g, me, _ := f157Table(t)
		f157Stock(me)
		effectstest.CastSiege(t, g, "Ineffable Blessing", f157BlessingFlavor, tc.choice)
		effectstest.PassPriorityAroundTable(t, g)
		before := f157Hand(me)
		f157Enter(t, g, "Bear", tc.printed)
		if got := f157Hand(me) - before; got != tc.draws {
			t.Errorf("%s, %+v: drew %d, want %d", tc.choice, tc.printed, got, tc.draws)
		}
	}
}

func TestF157OddlyUneven(t *testing.T) {
	for _, mode := range []int{0, 1} {
		g, me, opp := f157Table(t)
		names := []string{"Bear", "Half-Orc", "Half-Orc Warrior", "Phoebe, Head of S.N.E.A.K.", "Wall of Ice Bears"}
		// 1, 1, 2, 4, 4 words: odd are Bear and Half-Orc; even the rest.
		ids := map[string]uuid.UUID{}
		for i, n := range names {
			owner := me
			if i%2 == 1 {
				owner = opp
			}
			ids[n] = effectstest.B12Creature(g, owner.ID, n, "Creature — Bear", 2, 2)
		}
		effectstest.CastCatalogSpellWithModes(t, g, "Oddly Uneven", "Sorcery", f157OddlyUneven, []int{mode})
		effectstest.PassPriorityAroundTable(t, g)
		alive := map[string]bool{}
		for n, id := range ids {
			alive[n] = effectstest.FindBattlefieldCardForTest(g, id) != nil
		}
		want := map[string]bool{}
		if mode == 0 { // odd destroyed: survivors are the even-worded ones
			want = map[string]bool{"Half-Orc Warrior": true, "Phoebe, Head of S.N.E.A.K.": true, "Wall of Ice Bears": true}
		} else { // even destroyed
			want = map[string]bool{"Bear": true, "Half-Orc": true}
		}
		for _, n := range names {
			if alive[n] != want[n] {
				t.Errorf("mode %d: %q alive=%v, want %v", mode, n, alive[n], want[n])
			}
		}
	}
}

func TestF157OldFogeyHasItsKeywords(t *testing.T) {
	g, me, _ := f157Table(t)
	id := effectstest.PushCatalogPermanent(g, me.ID, "Old Fogey", "Summon — Dinosaur", f157OldFogey, false)
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, id)
		c.Power, c.Toughness = 7, 7
	})
	c := effectstest.FindBattlefieldCardForTest(g, id)
	if !c.IsCreature() || !c.HasSubtype("Dinosaur") {
		t.Fatalf("Summon — Dinosaur is a Dinosaur creature: %q", c.TypeLine)
	}
	spec, _ := effects.Lookup(f157OldFogey)
	for _, kw := range []string{"phasing", "flanking", "rampage 2", "snow plainswalk", "protection from Homarids", game.BandsWithOtherType("Dinosaur")} {
		found := false
		for _, k := range spec.PrintedKeywords {
			found = found || k == kw
		}
		if !found {
			t.Errorf("Old Fogey lacks %q", kw)
		}
	}
	if len(spec.Triggered) != 3 || len(spec.Replacements) != 1 {
		t.Errorf("cumulative upkeep, echo and fading: %d triggers, %d replacements", len(spec.Triggered), len(spec.Replacements))
	}
	if !game.IsBandsWithOther(game.BandsWithOtherType("Dinosaur")) {
		t.Error("the engine reads 'bands with other Dinosaurs'")
	}
}

func TestF157WatermarketManaOnlyForWatermarkedSpells(t *testing.T) {
	for _, tc := range []struct {
		name    string
		printed *game.PrintedFacts
		ok      bool
	}{
		{"a watermark", &game.PrintedFacts{Watermark: "orderofthewidget"}, true},
		{"no watermark", &game.PrintedFacts{SetCode: "ust"}, false},
		{"no printing", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, _ := effectstest.SpendTable(t)
			land := effectstest.PushCatalogPermanent(g, me.ID, "Watermarket", "Land", f157Watermarket, false)
			effectstest.ActivateManaFor(t, g, me.ID, land, 0, game.ManaAbilityParams{})
			id := uuid.New()
			me.Hand.PushTop(game.Card{InstanceID: id, Name: "Test", TypeLine: "Creature — Bear", ManaCost: "{2}", Power: 1, Toughness: 1,
				Printed: tc.printed, Owner: me.ID, Controller: me.ID})
			err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true})
			if tc.ok && err != nil {
				t.Errorf("the mana could not pay for a spell with a watermark: %v", err)
			}
			if !tc.ok {
				effectstest.RefusedForMana(t, err, "Watermarket's mana for a spell without a watermark")
			}
		})
	}
}

func TestF157AbstractIguanartNotesArtistLetters(t *testing.T) {
	g, me, _ := f157Table(t)
	iguana := effectstest.PushCatalogPermanent(g, me.ID, "Abstract Iguanart", "Creature — Art Lizard", f157Iguanart, false)
	cast := func(artist string, want int) {
		t.Helper()
		var printed *game.PrintedFacts
		if artist != "" {
			printed = &game.PrintedFacts{Artist: artist}
		}
		f157Enter(t, g, "Bear", printed)
		if got := effectstest.PlusOneCounters(g, iguana); got != want {
			t.Fatalf("after a spell by %q: %d counters, want %d", artist, got, want)
		}
	}
	cast("Chris Seaman", 1)
	cast("Carl Critchlow", 1) // C was already noted
	cast("chris seaman", 1)   // the same letter, whatever the case
	cast("Bram Sels", 2)
	cast("", 2) // no printing, no artist
	cast("Bram Sels", 2)
	cast("Ron Spencer", 3)
	if notes := g.NotesForEffect(iguana); len(notes) != 3 {
		t.Fatalf("notes %v, want C, B and R", notes)
	}
}
