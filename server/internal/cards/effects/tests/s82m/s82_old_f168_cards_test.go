package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f168_cards_test.go — gap7 batch f168 (#6479): Hammerfest
// Boomtacular, three Ineffable Blessings and three Knights of the Kitchen
// Sink, on S7-10's printed facts, driven through the engine.

const (
	f168Hammerfest   = "327c96dc-c7a6-4c32-b9cb-5ed11f5c932f"
	f168BlessNumber  = "f876a190-8c4f-4dce-a603-f5b825e6be9d"
	f168BlessParity  = "ab5e118c-c385-48d0-8dc4-ac58662c11ca"
	f168BlessRarity  = "32ee8291-d3f8-4e5f-95f0-ad139fb0200f"
	f168KnightBlack  = "849dd2f2-c89a-46fb-bb89-7c506e9f7e82"
	f168KnightMarks  = "d6f8aac5-2c38-4a3b-af84-0d3d26704a98"
	f168KnightOddNum = "f3819ef2-8ed5-431e-8eff-2477bc496dac"
)

func TestF168CardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f168Hammerfest: "Hammerfest Boomtacular", f168BlessNumber: "Ineffable Blessing", f168BlessParity: "Ineffable Blessing",
		f168BlessRarity: "Ineffable Blessing", f168KnightBlack: "Knight of the Kitchen Sink",
		f168KnightMarks: "Knight of the Kitchen Sink", f168KnightOddNum: "Knight of the Kitchen Sink",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
}

func f168Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func f168Stock(p *game.Player) {
	for i := 0; i < 10; i++ {
		effectstest.PushLibraryTyped(p, "Card", "Creature — Bear")
	}
}

func TestF168HammerfestPingsOnAWatermarkedSpell(t *testing.T) {
	for _, tc := range []struct {
		name    string
		printed *game.PrintedFacts
		damage  int
	}{
		{"goblin explosioneers", &game.PrintedFacts{Watermark: "goblinexplosioneers"}, 2},
		{"another watermark", &game.PrintedFacts{Watermark: "orderofthewidget"}, 0},
		{"none", &game.PrintedFacts{}, 0},
		{"no printing", nil, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, opp := f168Table(t)
			effectstest.PushCatalogPermanent(g, me.ID, "Hammerfest Boomtacular", "Enchantment", f168Hammerfest, false)
			life := opp.Life
			effectstest.CastFromHand(t, g, game.Card{Name: "Spell", TypeLine: "Artifact", Printed: tc.printed}, game.CastSpellParams{})
			if tc.damage > 0 {
				effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
			}
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.PassPriorityAroundTable(t, g)
			if got := life - opp.Life; got != tc.damage {
				t.Errorf("damage %d, want %d", got, tc.damage)
			}
		})
	}
}

func f168Blessing(t *testing.T, oracle, choice string) (*game.Game, *game.Player) {
	t.Helper()
	g, me, _ := f168Table(t)
	f168Stock(me)
	effectstest.CastSiege(t, g, "Ineffable Blessing", oracle, choice)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me
}

func f168Enter(t *testing.T, g *game.Game, me *game.Player, name string, printed *game.PrintedFacts) int {
	t.Helper()
	before := me.Hand.Size()
	effectstest.CastFromHand(t, g, game.Card{Name: name, TypeLine: "Creature — Bear", Power: 1, Toughness: 1, Printed: printed}, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	return me.Hand.Size() - before
}

func TestF168IneffableBlessingNumberCountsWordsInTheName(t *testing.T) {
	for _, tc := range []struct {
		choice string
		name   string
		draws  int
	}{
		{"2", "Grizzly Bears", 1},
		{"2", "Half-Orc Bear", 1},
		{"2", "Half-Orc", 0},
		{"2", "Phoebe, Head of S.N.E.A.K.", 0},
		{"4", "Phoebe, Head of S.N.E.A.K.", 1},
		{"1", "Bear", 1},
		{"1", "Grizzly Bears", 0},
		{"25", "Our Market Research Shows That Players Like Really Long Card Names So We Made this Card to Have the Absolute Longest Card Name Ever Elemental", 1},
	} {
		g, me := f168Blessing(t, f168BlessNumber, tc.choice)
		if got := f168Enter(t, g, me, tc.name, nil); got != tc.draws {
			t.Errorf("chose %s, %q entered: drew %d, want %d", tc.choice, tc.name, got, tc.draws)
		}
	}
}

func TestF168IneffableBlessingNumberOffersOneToTwentyFive(t *testing.T) {
	opts := effects.F168NumberOptions()
	if len(opts) != 25 || opts[0] != "1" || opts[24] != "25" {
		t.Fatalf("options %v", opts)
	}
}

func TestF168IneffableBlessingParityReadsTheCollectorNumber(t *testing.T) {
	for _, tc := range []struct {
		choice string
		number string
		draws  int
	}{
		{"odd", "113", 1},
		{"odd", "113e", 1},
		{"odd", "112", 0},
		{"odd", "112a", 0},
		{"even", "112b", 1},
		{"even", "113", 0},
		{"even", "0", 1},
		{"even", "★", 0},
		{"odd", "★", 0},
		{"odd", "", 0},
	} {
		g, me := f168Blessing(t, f168BlessParity, tc.choice)
		if got := f168Enter(t, g, me, "Bear", &game.PrintedFacts{CollectorNumber: tc.number}); got != tc.draws {
			t.Errorf("chose %s, collector number %q: drew %d, want %d", tc.choice, tc.number, got, tc.draws)
		}
	}
	for _, choice := range []string{"odd", "even"} {
		g, me := f168Blessing(t, f168BlessParity, choice)
		if got := f168Enter(t, g, me, "Bear", nil); got != 0 {
			t.Errorf("chose %s, no printing: drew %d", choice, got)
		}
	}
}

func TestF168IneffableBlessingRarity(t *testing.T) {
	for _, tc := range []struct {
		choice string
		rarity string
		draws  int
	}{
		{"common", "common", 1},
		{"common", "uncommon", 0},
		{"mythic rare", "mythic", 1},
		{"rare", "mythic", 0},
		{"rare", "rare", 1},
		{"uncommon", "uncommon", 1},
		{"special", "special", 1},
		{"bonus", "bonus", 1},
		{"common", "", 0},
	} {
		g, me := f168Blessing(t, f168BlessRarity, tc.choice)
		if got := f168Enter(t, g, me, "Bear", &game.PrintedFacts{Rarity: tc.rarity}); got != tc.draws {
			t.Errorf("chose %s, rarity %q: drew %d, want %d", tc.choice, tc.rarity, got, tc.draws)
		}
	}
	g, me := f168Blessing(t, f168BlessRarity, "common")
	if got := f168Enter(t, g, me, "Bear", nil); got != 0 {
		t.Errorf("no printing drew %d", got)
	}
	if opts := effects.F168RarityOptions(); len(opts) != 6 || opts[3] != "mythic rare" {
		t.Errorf("options %v", opts)
	}
}

func TestF168KnightsAreFirstStrikersWithTheirProtection(t *testing.T) {
	for oracle, want := range map[string]string{
		f168KnightBlack: "protection from black borders", f168KnightMarks: "protection from watermarks",
		f168KnightOddNum: "protection from odd collector numbers",
	} {
		g, me, _ := f168Table(t)
		id := effectstest.PushCatalogPermanent(g, me.ID, "Knight of the Kitchen Sink", "Artifact Creature — Cyborg Knight", oracle, false)
		if !effectstest.HasKeywordOnBattlefield(t, g, id, "first strike") {
			t.Errorf("%s: no first strike", want)
		}
		if !effectstest.HasKeywordOnBattlefield(t, g, id, want) {
			t.Errorf("no %q", want)
		}
		if _, ok := game.ParseProtectionQuality(want); !ok {
			t.Errorf("%q is outside the protection grammar", want)
		}
	}
}

// f168Matches asks whether the quality `phrase` matches a source with this
// name and printing.
func f168Matches(phrase string, name string, p *game.PrintedFacts) bool {
	q, ok := game.ParseProtectionQuality(phrase)
	if !ok {
		return false
	}
	return q.Matches(&game.Characteristic{Name: name, SourcePrinted: p})
}

func TestF168ProtectionQualities(t *testing.T) {
	for _, tc := range []struct {
		phrase string
		name   string
		p      *game.PrintedFacts
		want   bool
	}{
		{"protection from black borders", "X", &game.PrintedFacts{BorderColor: "black"}, true},
		{"protection from black borders", "X", &game.PrintedFacts{BorderColor: "silver"}, false},
		{"protection from black borders", "X", &game.PrintedFacts{BorderColor: "white"}, false},
		{"protection from black borders", "X", &game.PrintedFacts{BorderColor: "borderless"}, false},
		{"protection from black borders", "X", nil, false},
		{"protection from watermarks", "X", &game.PrintedFacts{Watermark: "orzhov"}, true},
		{"protection from watermarks", "X", &game.PrintedFacts{}, false},
		{"protection from watermarks", "X", nil, false},
		{"protection from odd collector numbers", "X", &game.PrintedFacts{CollectorNumber: "113e"}, true},
		{"protection from odd collector numbers", "X", &game.PrintedFacts{CollectorNumber: "112"}, false},
		{"protection from odd collector numbers", "X", &game.PrintedFacts{CollectorNumber: "★"}, false},
		{"protection from even collector numbers", "X", &game.PrintedFacts{CollectorNumber: "112"}, true},
		{"protection from even collector numbers", "X", &game.PrintedFacts{CollectorNumber: "113"}, false},
		{"protection from even collector numbers", "X", nil, false},
		{"protection from two-word names", "Grizzly Bears", nil, true},
		{"protection from two-word names", "Half-Orc", nil, false},
		{"protection from two-word names", "Half-Orc Bear", nil, true},
		{"protection from two-word names", "Phoebe, Head of S.N.E.A.K.", nil, false},
		{"protection from two-word names", "Bear", nil, false},
	} {
		if got := f168Matches(tc.phrase, tc.name, tc.p); got != tc.want {
			t.Errorf("%s vs %q %+v: %v, want %v", tc.phrase, tc.name, tc.p, got, tc.want)
		}
	}
}

func f168SourceCreature(g *game.Game, owner uuid.UUID, p *game.PrintedFacts) uuid.UUID {
	id := effectstest.B12Creature(g, owner, "Source", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		if c := effectstest.FindBattlefieldCardForTest(g, id); c != nil {
			c.Printed = p
		}
	})
	return id
}

func TestF168KnightIsProtectedFromBlackBorderedDamageAndTargets(t *testing.T) {
	for _, tc := range []struct {
		name      string
		p         *game.PrintedFacts
		protected bool
	}{
		{"black", &game.PrintedFacts{BorderColor: "black"}, true},
		{"silver", &game.PrintedFacts{BorderColor: "silver"}, false},
		{"no printing", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, opp := f168Table(t)
			knight := effectstest.PushCatalogPermanent(g, me.ID, "Knight of the Kitchen Sink", "Artifact Creature — Cyborg Knight", f168KnightBlack, false)
			g.WithWriteLock(func() {
				c := effectstest.FindBattlefieldCardForTest(g, knight)
				c.Power, c.Toughness = 2, 2
			})
			src := f168SourceCreature(g, opp.ID, tc.p)
			effectstest.Pr6Damage(t, g, src, knight, 1)
			dealt := effectstest.Pr6Marked(g, knight) > 0
			if dealt == tc.protected {
				t.Errorf("damage dealt=%v, protected=%v", dealt, tc.protected)
			}
			var targetable bool
			g.WithWriteLock(func() {
				kc := effectstest.FindBattlefieldCardForTest(g, knight)
				sc := effectstest.FindBattlefieldCardForTest(g, src)
				targetable = game.CanBeTargetedBy(kc, game.ZoneBattlefield, game.SourceObject(opp.ID, sc))
			})
			if targetable == tc.protected {
				t.Errorf("targetable=%v, protected=%v", targetable, tc.protected)
			}
		})
	}
}

func TestF168KnightIsProtectedFromWatermarkedDamage(t *testing.T) {
	g, me, opp := f168Table(t)
	knight := effectstest.PushCatalogPermanent(g, me.ID, "Knight of the Kitchen Sink", "Artifact Creature — Cyborg Knight", f168KnightMarks, false)
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, knight)
		c.Power, c.Toughness = 2, 2
	})
	marked := f168SourceCreature(g, opp.ID, &game.PrintedFacts{Watermark: "orzhov"})
	plain := f168SourceCreature(g, opp.ID, &game.PrintedFacts{})
	effectstest.Pr6Damage(t, g, marked, knight, 1)
	if effectstest.Pr6Marked(g, knight) != 0 {
		t.Error("a watermarked source dealt damage to a Knight with protection from watermarks")
	}
	effectstest.Pr6Damage(t, g, plain, knight, 1)
	if effectstest.Pr6Marked(g, knight) != 1 {
		t.Errorf("an unwatermarked source dealt %d, want 1", effectstest.Pr6Marked(g, knight))
	}
}

func TestF168KnightIsProtectedFromADepartedBlackBorderedSource(t *testing.T) {
	g, me, opp := f168Table(t)
	knight := effectstest.PushCatalogPermanent(g, me.ID, "Knight of the Kitchen Sink", "Artifact Creature — Cyborg Knight", f168KnightBlack, false)
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, knight)
		c.Power, c.Toughness = 2, 2
	})
	src := f168SourceCreature(g, opp.ID, &game.PrintedFacts{BorderColor: "black", Artist: "Not Kept"})
	effectstest.P1Destroy(t, g, src)
	if _, ok := effectstest.BattlefieldCard(g, src); ok {
		t.Fatal("the source did not die")
	}
	effectstest.Pr6Damage(t, g, src, knight, 1)
	if effectstest.Pr6Marked(g, knight) != 0 {
		t.Error("a black-bordered source that has since left dealt damage")
	}
}

func TestF168ProtectionFactsKeepOnlyWhatAProtectionQualityReads(t *testing.T) {
	var none *game.PrintedFacts
	if none.ProtectionFacts() != nil || (&game.PrintedFacts{Artist: "A", Rarity: "rare"}).ProtectionFacts() != nil {
		t.Error("a printing with none of the three facts kept something")
	}
	got := (&game.PrintedFacts{BorderColor: "black", Watermark: "orzhov", CollectorNumber: "12a", Artist: "A", FlavorText: "x"}).ProtectionFacts()
	if got == nil || got.BorderColor != "black" || got.Watermark != "orzhov" || got.CollectorNumber != "12a" || got.Artist != "" || got.FlavorText != "" {
		t.Errorf("kept %+v", got)
	}
}

func TestF168KnightOddCollectorNumbers(t *testing.T) {
	g, me, opp := f168Table(t)
	knight := effectstest.PushCatalogPermanent(g, me.ID, "Knight of the Kitchen Sink", "Artifact Creature — Cyborg Knight", f168KnightOddNum, false)
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, knight)
		c.Power, c.Toughness = 2, 2
	})
	odd := f168SourceCreature(g, opp.ID, &game.PrintedFacts{CollectorNumber: "113"})
	even := f168SourceCreature(g, opp.ID, &game.PrintedFacts{CollectorNumber: "114"})
	effectstest.Pr6Damage(t, g, odd, knight, 1)
	if effectstest.Pr6Marked(g, knight) != 0 {
		t.Error("an odd-numbered source dealt damage")
	}
	effectstest.Pr6Damage(t, g, even, knight, 1)
	if effectstest.Pr6Marked(g, knight) != 1 {
		t.Error("an even-numbered source was stopped")
	}
}

func TestF168CollectorNumberValue(t *testing.T) {
	for _, tc := range []struct {
		in string
		n  int
		ok bool
	}{{"113e", 113, true}, {"7", 7, true}, {"0", 0, true}, {"★", 0, false}, {"A-12", 0, false}, {"", 0, false}, {"99999999999999", 0, false}} {
		n, ok := game.CollectorNumberValue(&game.PrintedFacts{CollectorNumber: tc.in})
		if n != tc.n || ok != tc.ok {
			t.Errorf("%q: %d %v, want %d %v", tc.in, n, ok, tc.n, tc.ok)
		}
	}
	if _, ok := game.CollectorNumberValue(nil); ok {
		t.Error("nil printing has a number")
	}
}
