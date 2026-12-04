package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	f165Knights = "b964c69c-2efe-420c-be7b-52d78caa1aef"
	f165Rinta   = "7e2a654e-ac0a-4ab6-9916-b0a7fde379ad"
	f165Sixth   = "4c747f2d-613d-4f11-81f9-d15dab3b7967"
	f165Stika   = "ad6b90c4-739c-49ab-9735-20dd4b7b9338"
)

func TestF165CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		f165Knights: "Must Be Knights", f165Rinta: "Rinta, Cousin of Sitka", f165Sixth: "Sixth Stage of Magic Design", f165Stika: "Stika, Playtestress",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

var f165Playtest = &game.PrintedFacts{PromoTypes: []string{"playtest"}}

func f165CastPlaytest(t *testing.T, g *game.Game, me *game.Player, name string, printed *game.PrintedFacts) uuid.UUID {
	t.Helper()
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Sorcery", ManaCost: "{1}", Owner: me.ID, Controller: me.ID, Printed: printed})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	return id
}

func TestF165RintaReducesPlaytestSpellsAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	effectstest.B7Put(g, me.ID, "Rinta, Cousin of Sitka", "Legendary Creature — Human Wizard", f165Rinta, 3, 3)
	effectstest.TrekB48Library(me, game.Card{Name: "Top", TypeLine: "Instant"}, game.Card{Name: "Next", TypeLine: "Instant"})
	// A non-playtest spell with a cost of {1} cannot be cast with an empty pool.
	plain := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: plain, Name: "Plain", TypeLine: "Sorcery", ManaCost: "{1}", Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, plain, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("a non-playtest spell was cast for free")
	}
	before := len(me.Hand.Cards)
	f165CastPlaytest(t, g, me, "Playtest Thing", f165Playtest)
	effectstest.PassPriorityAroundTable(t, g)
	// The playtest card came into the hand (+1), was cast (-1) and a card was drawn (+1).
	if len(me.Hand.Cards) != before+1 {
		t.Errorf("hand went from %d to %d, want %d", before, len(me.Hand.Cards), before+1)
	}
}

func TestF165StikaDrawsOnlyOncePerTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	effectstest.B7Put(g, me.ID, "Stika, Playtestress", "Legendary Creature — Human Druid", f165Stika, 2, 3)
	effectstest.TrekB48Library(me, game.Card{Name: "A", TypeLine: "Instant"}, game.Card{Name: "B", TypeLine: "Instant"}, game.Card{Name: "C", TypeLine: "Instant"})
	effectstest.FloatForTest(g, me, "CCC")
	libBefore := len(me.Library.Cards)
	f165CastPlaytest(t, g, me, "First", f165Playtest)
	effectstest.PassPriorityAroundTable(t, g)
	f165CastPlaytest(t, g, me, "Second", f165Playtest)
	effectstest.PassPriorityAroundTable(t, g)
	f165CastPlaytest(t, g, me, "Third", &game.PrintedFacts{Rarity: "rare"})
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(me.Library.Cards); n != libBefore-1 {
		t.Errorf("the library went from %d to %d cards, want exactly one draw", libBefore, n)
	}
}

func TestF165SixthStageLegendaryAndByExpansionSymbol(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Sixth Stage of Magic Design", "Enchantment", f165Sixth, false)
	mk := func(name string, printed *game.PrintedFacts) uuid.UUID {
		return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Bear",
			Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID, Printed: printed})
	}
	common := mk("Common", &game.PrintedFacts{Rarity: "common"})
	uncommon := mk("Uncommon", &game.PrintedFacts{Rarity: "uncommon"})
	rare := mk("Rare", &game.PrintedFacts{Rarity: "rare"})
	mythic := mk("Mythic", &game.PrintedFacts{Rarity: "mythic"})
	bare := mk("Token-ish", nil)
	for id, want := range map[uuid.UUID]int{common: 2, uncommon: 2, rare: 3, mythic: 3, bare: 3} {
		if p, tt := effectstest.PtOf(t, g, id); p != want || tt != want {
			t.Errorf("%v is %d/%d, want %d/%d", id, p, tt, want, want)
		}
	}
	g.WithWriteLock(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == common && !c.HasSupertype("legendary") {
				t.Error("a creature is not legendary")
			}
			if c.Name == "Sixth Stage of Magic Design" && c.HasSupertype("legendary") {
				t.Error("the enchantment became legendary")
			}
		}
	})
}

func TestF165MustBeKnightsDamagesOnlyWhenDefenderControlsAnEnchantingTale(t *testing.T) {
	for _, tc := range []struct {
		set  string
		hits bool
	}{{"wot", true}, {"woe", false}, {"", false}} {
		g := effectstest.NewCatalogGame(t)
		me, opp := effectstest.SeatsForCombat(g)
		knight := effectstest.B7Put(g, me.ID, "Must Be Knights", "Creature — Human Knight", f165Knights, 2, 2)
		var printed *game.PrintedFacts
		if tc.set != "" {
			printed = &game.PrintedFacts{SetCode: tc.set}
		}
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "A Tale", TypeLine: "Enchantment",
			Owner: opp.ID, Controller: opp.ID, Printed: printed})
		before := opp.Life
		effectstest.DeclareAttack(t, g, opp.ID, knight)
		effectstest.PassPriorityAroundTable(t, g)
		if tc.hits {
			effectstest.AnswerPickTargetPlayerIfOpen(t, g, opp.ID)
			effectstest.PassPriorityAroundTable(t, g)
		}
		if got := before - opp.Life; tc.hits && got < 2 {
			t.Errorf("set %q: the defender lost %d, want the trigger's 2 at least", tc.set, got)
		} else if !tc.hits && got != 0 {
			t.Errorf("set %q: the defender lost %d before blocks, want 0", tc.set, got)
		}
	}
}
