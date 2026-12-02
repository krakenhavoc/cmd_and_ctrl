package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d086_test.go — Future Sight gap batch d086 (#5594): each test plays
// the real catalog entry through the real cast, activation and trigger paths.

const (
	d086ArcBlade   = "2c7c42e1-b097-4443-aa02-1f1dfcbb9732"
	d086Wings      = "b8cc7a78-a627-4e56-b1fc-0b2bd844ef68"
	d086Glory      = "e0523435-bf0b-4568-879c-cb5dce5e0bc1"
	d086Baru       = "b6021700-992a-4faa-8f83-a9af03dc7296"
	d086Omenreader = "76b65b2a-9905-4857-806a-6dbcf195fc81"
	d086Cloudseed  = "4ba75d9e-e3f1-424a-95ca-37784b8d9479"
	d086Annelid    = "32ebc862-3bf6-4754-b7b8-8bb73f1651cf"
	d086Cyclical   = "bc8213f9-bef7-4077-a919-4347ec373de7"
	d086Garrison   = "48bf020e-45b9-4c27-82e0-80d942656a67"
	d086Dust       = "41ccd197-aaec-45cb-9e8f-919c0fb54bb0"
)

func TestD086CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d086ArcBlade: "Arc Blade", d086Wings: "Arcanum Wings", d086Glory: "Barren Glory", d086Baru: "Baru, Fist of Krosa",
		d086Omenreader: "Centaur Omenreader", d086Cloudseed: "Cloudseeder", d086Annelid: "Cryptic Annelid",
		d086Cyclical: "Cyclical Evolution", d086Garrison: "Darksteel Garrison", d086Dust: "Dust of Moments",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func d086SetTime(g *game.Game, id uuid.UUID, n int) {
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, id).Counters = map[string]int{game.CounterTime: n} })
}

func d086PT(t *testing.T, g *game.Game, id uuid.UUID, p, tough int) {
	t.Helper()
	gp, gt := effectstest.EffectivePTOf(t, g, id)
	if gp != p || gt != tough {
		t.Errorf("P/T = %d/%d, want %d/%d", gp, gt, p, tough)
	}
}

// --- Arc Blade ---

func TestD086ArcBladeDamagesThenExilesItselfSuspended(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPoolColored(me, "R", 5)
	id := effectstest.HandCardForTest(me, "Arc Blade", "Sorcery", d086ArcBlade)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.PlayerRefs(opp.ID)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassUntilSpellResolves(t, g)
	if opp.Life != 40-2 {
		t.Errorf("the opponent is at %d, want 38", opp.Life)
	}
	if got := effectstest.ZoneOfCard(g, id); got != game.ZoneExile {
		t.Fatalf("Arc Blade is in %q, want exile", got)
	}
	if got := effectstest.CounterCountInExile(g, id, game.CounterTime); got != 3 {
		t.Errorf("Arc Blade has %d time counters, want 3", got)
	}
}

func TestD086ArcBladeSuspendsForTwoRed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	id := effectstest.HandCardForTest(me, "Arc Blade", "Sorcery", d086ArcBlade)
	effectstest.StampLayout(g, me, id, "normal")
	effectstest.FillPoolColored(me, "R", 3)
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionSuspend, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("suspend: %v", err)
	}
	if got := effectstest.CounterCountInExile(g, id, game.CounterTime); got != 3 {
		t.Errorf("suspended with %d counters, want 3", got)
	}
}

// --- Arcanum Wings ---

func d086CastWings(t *testing.T, g *game.Game, me *game.Player, host uuid.UUID) uuid.UUID {
	t.Helper()
	effectstest.FillPoolColored(me, "U", 2)
	id := effectstest.HandCardForTest(me, "Arcanum Wings", "Enchantment — Aura", d086Wings)
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == id {
				me.Hand.Cards[i].ManaCost = "{1}{U}"
			}
		}
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(host)}); err != nil {
		t.Fatalf("cast Wings: %v", err)
	}
	effectstest.PassUntilSpellResolves(t, g)
	return id
}

func TestD086ArcanumWingsGivesFlyingAndSwapsForAnAuraInHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	first := d086CastWings(t, g, me, bear)
	if !effectstest.HasEffectiveKeyword(t, g, bear, "flying") {
		t.Fatal("the enchanted creature has no flying")
	}
	second := effectstest.HandCardForTest(me, "Arcanum Wings", "Enchantment — Aura", d086Wings)
	effectstest.RavB2MustActivate(t, g, me.ID, first, 0, game.ActivateAbilityParams{}, "C", "C", "U")
	effectstest.AnswerChooseCards(t, g, me.ID, second)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ZoneOfCard(g, second); got != game.ZoneBattlefield {
		t.Fatalf("the Aura from the hand is in %q, want the battlefield", got)
	}
	if got := effectstest.ZoneOfCard(g, first); got != game.ZoneHand {
		t.Errorf("the old Aura is in %q, want the hand", got)
	}
	if c := effectstest.ApaLive(g, second); c.AttachedTo.ID != bear {
		t.Errorf("the new Aura is attached to %v, want the Bear", c.AttachedTo.ID)
	}
	if !effectstest.HasEffectiveKeyword(t, g, bear, "flying") {
		t.Error("the Bear lost flying across the swap")
	}
}

func TestD086ArcanumWingsSwapWithNoAuraInHandDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	first := d086CastWings(t, g, me, bear)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	effectstest.HandSpell(me, "Shock", "Instant", "{R}")
	effectstest.RavB2MustActivate(t, g, me.ID, first, 0, game.ActivateAbilityParams{}, "C", "C", "U")
	if got := effectstest.ZoneOfCard(g, first); got != game.ZoneBattlefield {
		t.Errorf("the Aura is in %q, want it still on the battlefield", got)
	}
}

// --- Barren Glory ---

func d086GloryTable(t *testing.T, extraPermanent, cardInHand bool) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Barren Glory", OracleID: d086Glory, TypeLine: "Enchantment"})
	if extraPermanent {
		effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Rock", TypeLine: "Artifact"})
	}
	if cardInHand {
		effectstest.HandSpell(me, "Filler", "Sorcery", "{1}")
	}
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.AdvanceToUpkeepOf(t, g, g.Turn.ActiveSeat)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me
}

func TestD086BarrenGloryWinsWithNothingElseAndAnEmptyHand(t *testing.T) {
	g, me := d086GloryTable(t, false, false)
	if g.State != game.StateEnded || g.Outcome == nil || g.Outcome.Winner != me.ID {
		t.Fatalf("the game did not end with my win: state %v outcome %+v", g.State, g.Outcome)
	}
}

func TestD086BarrenGloryDoesNotWinWithAnotherPermanentOrACardInHand(t *testing.T) {
	for _, tc := range []struct {
		name         string
		perm, inHand bool
	}{{"another permanent", true, false}, {"a card in hand", false, true}} {
		g, _ := d086GloryTable(t, tc.perm, tc.inHand)
		if g.State == game.StateEnded {
			t.Errorf("%s: the game ended", tc.name)
		}
	}
}

// --- Baru, Fist of Krosa ---

func d086PlayForest(t *testing.T, g *game.Game, p *game.Player) {
	t.Helper()
	id := uuid.New()
	p.Hand.PushTop(game.Card{InstanceID: id, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: p.ID, Controller: p.ID})
	p.LandDropsPerTurn++
	if err := g.CastSpell(p.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("play Forest: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestD086BaruPumpsGreenCreaturesWhenAForestEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	baru := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Baru, Fist of Krosa", OracleID: d086Baru, TypeLine: "Legendary Creature — Human Druid", Power: 4, Toughness: 4, Colors: []string{"G"}})
	elf := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Elf", TypeLine: "Creature — Elf", Power: 1, Toughness: 1, Colors: []string{"G"}})
	red := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Imp", TypeLine: "Creature — Imp", Power: 1, Toughness: 1, Colors: []string{"R"}})
	d086PlayForest(t, g, me)
	d086PT(t, g, baru, 5, 5)
	d086PT(t, g, elf, 2, 2)
	d086PT(t, g, red, 1, 1)
	if !effectstest.HasEffectiveKeyword(t, g, elf, "trample") || effectstest.HasEffectiveKeyword(t, g, red, "trample") {
		t.Error("trample went to the wrong creatures")
	}
}

func TestD086BaruIgnoresOtherLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	baru := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Baru, Fist of Krosa", OracleID: d086Baru, TypeLine: "Legendary Creature — Human Druid", Power: 4, Toughness: 4, Colors: []string{"G"}})
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Island", TypeLine: "Basic Land — Island", Owner: me.ID, Controller: me.ID})
	me.LandDropsPerTurn++
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("play Island: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	d086PT(t, g, baru, 4, 4)
}

func TestD086BaruGrandeurMakesAWurmAsBigAsYourLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	baru := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Baru, Fist of Krosa", OracleID: d086Baru, TypeLine: "Legendary Creature — Human Druid", Power: 4, Toughness: 4, Colors: []string{"G"}})
	for i := 0; i < 3; i++ {
		effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	}
	if err := g.ActivateCatalogAbility(me.ID, baru, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("grandeur activated with no other Baru in hand")
	}
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	other := effectstest.HandCardForTest(me, "Baru, Fist of Krosa", "Legendary Creature — Human Druid", d086Baru)
	effectstest.RavB2MustActivate(t, g, me.ID, baru, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{other}})
	var wurm uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Controller == me.ID && c.IsToken() && c.HasSubtype("Wurm") {
				wurm = c.InstanceID
			}
		}
	})
	if wurm == uuid.Nil {
		t.Fatal("no Wurm token")
	}
	d086PT(t, g, wurm, 3, 3)
	if me.Hand.Size() != 0 {
		t.Errorf("the discard cost left %d cards in hand", me.Hand.Size())
	}
}

// --- Centaur Omenreader ---

func TestD086OmenreaderMakesCreatureSpellsCheaperOnlyWhileTapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	ox := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Centaur Omenreader", OracleID: d086Omenreader, TypeLine: "Snow Creature — Centaur Shaman", Power: 3, Toughness: 3})
	effectstest.FillPoolColored(me, "G", 1)
	if _, err := effectstest.CastFromHandErr(g, me, "Bear", "Creature — Bear", "{2}{G}", "", game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("the Bear cast for {G} while the Omenreader was untapped")
	}
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, ox).Tapped = true })
	if _, err := effectstest.CastFromHandErr(g, me, "Bear", "Creature — Bear", "{2}{G}", "", game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("the Bear could not be cast for {G} while the Omenreader was tapped: %v", err)
	}
	effectstest.FillPoolColored(me, "G", 2)
	if _, err := effectstest.CastFromHandErr(g, me, "Shock", "Instant", "{2}{G}", "", game.CastSpellParams{Strict: true}); err == nil {
		t.Error("a noncreature spell got the discount")
	}
}

// --- Cloudseeder ---

func TestD086CloudseederMakesACloudSpriteThatBlocksOnlyFliers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	seeder := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Cloudseeder", OracleID: d086Cloudseed, TypeLine: "Creature — Faerie Spellshaper", Power: 1, Toughness: 1, Keywords: []string{"flying"}})
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	fodder := effectstest.HandSpell(me, "Fodder", "Sorcery", "{1}")
	effectstest.RavB2MustActivate(t, g, me.ID, seeder, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{fodder}}, "U")
	var sprite uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Controller == me.ID && c.IsToken() && c.Name == "Cloud Sprite" {
				sprite = c.InstanceID
			}
		}
	})
	if sprite == uuid.Nil {
		t.Fatal("no Cloud Sprite token")
	}
	d086PT(t, g, sprite, 1, 1)
	if !effectstest.HasEffectiveKeyword(t, g, sprite, "flying") {
		t.Error("the Cloud Sprite has no flying")
	}
	if !effectstest.ApaLive(g, seeder).Tapped {
		t.Error("the {T} cost left Cloudseeder untapped")
	}
}

func TestD086CloudSpriteTokenBlocksOnlyCreaturesWithFlying(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	sprite := effectstest.ApaPush(g, opp.ID, opp.ID, effects.OldD086CloudSpriteToken())
	ground := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	flier := effectstest.TypedCreature(g, me.ID, "Bird", "Creature — Bird", "", 1, 1, "flying")
	effectstest.ReqToBlockers(t, g, ground, flier)
	if err := effectstest.ReqBlock(t, g, ground, sprite); err == nil {
		t.Error("the Cloud Sprite blocked a creature without flying")
	}
	if err := effectstest.ReqBlock(t, g, flier, sprite); err != nil {
		t.Errorf("the Cloud Sprite could not block a creature with flying: %v", err)
	}
}

// --- Cryptic Annelid ---

func TestD086CrypticAnnelidScriesOneThenTwoThenThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < 6; i++ {
		effectstest.PushLibraryTopForTest(me, "Card")
	}
	effectstest.FillPoolColored(me, "U", 4)
	id := effectstest.HandCardForTest(me, "Cryptic Annelid", "Creature — Worm Beast", d086Annelid)
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == id {
				me.Hand.Cards[i].ManaCost, me.Hand.Cards[i].Power, me.Hand.Cards[i].Toughness = "{3}{U}", 1, 4
			}
		}
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for want := 1; want <= 3; want++ {
		p := effectstest.ScryChoiceFor(g, me.ID)
		if p == nil {
			t.Fatalf("no scry prompt %d", want)
		}
		if len(p.ScryCards) != want {
			t.Fatalf("scry prompt %d shows %d cards, want %d", want, len(p.ScryCards), want)
		}
		effectstest.AnswerScryKeepAll(t, g, me.ID)
		effectstest.PassPriorityAroundTable(t, g)
	}
	if effectstest.ScryChoiceFor(g, me.ID) != nil {
		t.Error("a fourth scry prompt appeared")
	}
}

// --- Cyclical Evolution ---

func TestD086CyclicalEvolutionPumpsThenSuspendsItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.FillPoolColored(me, "G", 5)
	id := effectstest.HandCardForTest(me, "Cyclical Evolution", "Sorcery", d086Cyclical)
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == id {
				me.Hand.Cards[i].ManaCost = "{3}{G}{G}"
			}
		}
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassUntilSpellResolves(t, g)
	d086PT(t, g, bear, 5, 5)
	if got := effectstest.CounterCountInExile(g, id, game.CounterTime); got != 3 {
		t.Errorf("Cyclical Evolution has %d time counters in exile, want 3", got)
	}
}

// --- Darksteel Garrison ---

func TestD086DarksteelGarrisonFortifiesAndPumpsWhenTheLandTaps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	garrison := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Darksteel Garrison", OracleID: d086Garrison, TypeLine: "Artifact — Fortification"})
	land := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.RavB2MustActivate(t, g, me.ID, garrison, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(land)}, "C", "C", "C")
	if c := effectstest.ApaLive(g, garrison); c.AttachedTo.ID != land {
		t.Fatalf("the Garrison is attached to %v, want the Forest", c.AttachedTo.ID)
	}
	if !effectstest.HasEffectiveKeyword(t, g, land, "indestructible") {
		t.Error("the fortified land is not indestructible")
	}
	if err := g.ActivateManaAbility(me.ID, land, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap the land: %v", err)
	}
	p := effectstest.PassUntilPickTarget(t, g, me.ID)
	if p == nil {
		t.Fatal("no target prompt for the Garrison's trigger")
	}
	if err := g.ResolvePickTargets(p.ID, me.ID, effectstest.CardRefs(bear)); err != nil {
		t.Fatalf("ResolvePickTargets: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	d086PT(t, g, bear, 3, 3)
}

// --- Dust of Moments ---

func TestD086DustOfMomentsRemovesTwoFromEachAndPutsTwoOnEach(t *testing.T) {
	for _, tc := range []struct {
		mode               int
		withTwo, withOne   int
		wantTwo, wantOne   int
		wantNone, wantSusp int
	}{
		{0, 2, 1, 0, 0, 0, 0},
		{1, 2, 1, 4, 3, 0, 2},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.AdvanceToMain(t, g)
		a := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "A", TypeLine: "Artifact"})
		b := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "B", TypeLine: "Artifact"})
		none := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "None", TypeLine: "Artifact"})
		d086SetTime(g, a, tc.withTwo)
		d086SetTime(g, b, tc.withOne)
		effectstest.FillPoolColored(me, "W", 3)
		id := effectstest.CastCatalogSpellWithModes(t, g, "Dust of Moments", "Instant", d086Dust, []int{tc.mode})
		_ = id
		effectstest.PassUntilSpellResolves(t, g)
		if got := effectstest.CounterCount(g, a, game.CounterTime); got != tc.wantTwo {
			t.Errorf("mode %d: counters on A = %d, want %d", tc.mode, got, tc.wantTwo)
		}
		if got := effectstest.CounterCount(g, b, game.CounterTime); got != tc.wantOne {
			t.Errorf("mode %d: counters on B = %d, want %d", tc.mode, got, tc.wantOne)
		}
		if got := effectstest.CounterCount(g, none, game.CounterTime); got != tc.wantNone {
			t.Errorf("mode %d: counters on the permanent without any = %d, want %d", tc.mode, got, tc.wantNone)
		}
	}
}
