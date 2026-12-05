package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f169_cards_test.go — gap7 batch f169 (#6479): two Knights of the
// Kitchen Sink, Knight of the Widget, S.N.E.A.K. Dispatcher, Secret Base, Sly
// Spy, Staff of the Letter Magus, Stamp of Approval and two Very Cryptic
// Commands, on S7-10's printed facts, driven through the engine.

const (
	f169KnightTwoWords = "335e72d0-bcc1-4774-8d3d-649675cb9479"
	f169KnightEven     = "ea7aaf0f-0bb3-453f-9a7a-803bad0e77cd"
	f169KnightWidget   = "2bd08110-ece1-4d64-a8bf-ce0d3332290e"
	f169Dispatcher     = "4f2155dd-f694-45a0-9a68-6c5998a556d8"
	f169SecretBase     = "1017088c-08a3-45d9-a7f7-01fb2f309717"
	f169SlySpy         = "aea37cab-79c7-44c9-b2fa-f505df267425"
	f169Staff          = "e0dcf457-35fd-4380-bdeb-5fb492f00b0a"
	f169Stamp          = "17482a65-dd29-4405-a48a-d73a48229e01"
	f169VeryCrypticW   = "48d94218-a460-4974-82b9-d3a9cba9998e"
	f169VeryCrypticB   = "a84f0b11-5c59-4bab-81ef-a84470fb2ade"
)

func TestF169CardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f169KnightTwoWords: "Knight of the Kitchen Sink", f169KnightEven: "Knight of the Kitchen Sink",
		f169KnightWidget: "Knight of the Widget", f169Dispatcher: "S.N.E.A.K. Dispatcher", f169SecretBase: "Secret Base",
		f169SlySpy: "Sly Spy", f169Staff: "Staff of the Letter Magus", f169Stamp: "Stamp of Approval",
		f169VeryCrypticW: "Very Cryptic Command", f169VeryCrypticB: "Very Cryptic Command",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
}

func f169Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func f169Print(g *game.Game, id uuid.UUID, p *game.PrintedFacts) {
	g.WithWriteLock(func() {
		if c := effectstest.FindBattlefieldCardForTest(g, id); c != nil {
			c.Printed = p
		}
	})
	g.BumpLayerVersionForTest()
}

func TestF169KnightsAreFirstStrikersWithTheirProtection(t *testing.T) {
	for oracle, want := range map[string]string{
		f169KnightTwoWords: "protection from two-word names", f169KnightEven: "protection from even collector numbers",
	} {
		g, me, _ := f169Table(t)
		id := effectstest.PushCatalogPermanent(g, me.ID, "Knight of the Kitchen Sink", "Artifact Creature — Cyborg Knight", oracle, false)
		if !effectstest.HasKeywordOnBattlefield(t, g, id, "first strike") || !effectstest.HasKeywordOnBattlefield(t, g, id, want) {
			t.Errorf("%s: missing first strike or protection", want)
		}
	}
}

func TestF169KnightIsProtectedFromTwoWordNamesAndEvenCollectorNumbers(t *testing.T) {
	for _, tc := range []struct {
		oracle    string
		srcName   string
		printed   *game.PrintedFacts
		protected bool
	}{
		{f169KnightTwoWords, "Grizzly Bears", nil, true},
		{f169KnightTwoWords, "Half-Orc", nil, false},
		{f169KnightTwoWords, "Wall of Ice Bears", nil, false},
		{f169KnightTwoWords, "Phoebe, Head of S.N.E.A.K.", nil, false},
		{f169KnightEven, "Bear", &game.PrintedFacts{CollectorNumber: "112"}, true},
		{f169KnightEven, "Bear", &game.PrintedFacts{CollectorNumber: "113"}, false},
		{f169KnightEven, "Bear", &game.PrintedFacts{CollectorNumber: "112b"}, true},
		{f169KnightEven, "Bear", &game.PrintedFacts{CollectorNumber: "★"}, false},
		{f169KnightEven, "Bear", nil, false},
	} {
		g, me, opp := f169Table(t)
		knight := effectstest.PushCatalogPermanent(g, me.ID, "Knight of the Kitchen Sink", "Artifact Creature — Cyborg Knight", tc.oracle, false)
		g.WithWriteLock(func() {
			c := effectstest.FindBattlefieldCardForTest(g, knight)
			c.Power, c.Toughness = 2, 2
		})
		src := effectstest.B12Creature(g, opp.ID, tc.srcName, "Creature — Bear", 2, 2)
		f169Print(g, src, tc.printed)
		effectstest.Pr6Damage(t, g, src, knight, 1)
		if dealt := effectstest.Pr6Marked(g, knight) > 0; dealt == tc.protected {
			t.Errorf("%q %+v: damage dealt=%v, protected=%v", tc.srcName, tc.printed, dealt, tc.protected)
		}
	}
}

func TestF169KnightOfTheWidgetCountsOrderOfTheWidgetWatermarks(t *testing.T) {
	g, me, opp := f169Table(t)
	knight := effectstest.PushCatalogPermanent(g, me.ID, "Knight of the Widget", "Artifact Creature — Cyborg Knight", f169KnightWidget, false)
	pt := func() (int, int) {
		c := effectstest.LayeredCard(t, g, knight)
		return c.Effective().Power, c.Effective().Toughness
	}
	if p, tough := pt(); p != 0 || tough != 0 {
		t.Fatalf("with no watermark anywhere the Knight is %d/%d, want 0/0", p, tough)
	}
	f169Print(g, knight, &game.PrintedFacts{Watermark: "orderofthewidget"})
	if p, tough := pt(); p != 1 || tough != 1 {
		t.Fatalf("the Knight counts itself: %d/%d, want 1/1", p, tough)
	}
	a := effectstest.B12Permanent(g, me.ID, "A", "Artifact")
	f169Print(g, a, &game.PrintedFacts{Watermark: "OrderOfTheWidget"})
	b := effectstest.B12Permanent(g, me.ID, "B", "Artifact")
	f169Print(g, b, &game.PrintedFacts{Watermark: "crossbreedlabs"})
	c := effectstest.B12Permanent(g, me.ID, "C", "Artifact")
	f169Print(g, c, nil)
	theirs := effectstest.B12Permanent(g, opp.ID, "Theirs", "Artifact")
	f169Print(g, theirs, &game.PrintedFacts{Watermark: "orderofthewidget"})
	if p, tough := pt(); p != 2 || tough != 2 {
		t.Fatalf("two permanents of mine have it: %d/%d, want 2/2", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, knight, "vigilance") {
		t.Error("no vigilance")
	}
}

func TestF169SecretBaseManaIsForSpellsThatShareItsWatermark(t *testing.T) {
	for _, tc := range []struct {
		name    string
		land    *game.PrintedFacts
		spell   *game.PrintedFacts
		allowed bool
	}{
		{"same watermark", &game.PrintedFacts{Watermark: "agentsofsneak"}, &game.PrintedFacts{Watermark: "agentsofsneak"}, true},
		{"same, other case", &game.PrintedFacts{Watermark: "agentsofsneak"}, &game.PrintedFacts{Watermark: "AgentsOfSneak"}, true},
		{"another watermark", &game.PrintedFacts{Watermark: "agentsofsneak"}, &game.PrintedFacts{Watermark: "orderofthewidget"}, false},
		{"spell without one", &game.PrintedFacts{Watermark: "agentsofsneak"}, &game.PrintedFacts{SetCode: "ust"}, false},
		{"spell without a printing", &game.PrintedFacts{Watermark: "agentsofsneak"}, nil, false},
		{"land without a watermark", &game.PrintedFacts{}, &game.PrintedFacts{}, false},
		{"land without a printing", nil, &game.PrintedFacts{Watermark: "agentsofsneak"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, _ := effectstest.SpendTable(t)
			land := effectstest.PushCatalogPermanent(g, me.ID, "Secret Base", "Land", f169SecretBase, false)
			f169Print(g, land, tc.land)
			effectstest.ActivateManaFor(t, g, me.ID, land, 1, game.ManaAbilityParams{Colors: []string{"W"}})
			id := uuid.New()
			me.Hand.PushTop(game.Card{InstanceID: id, Name: "Test", TypeLine: "Creature — Bear", ManaCost: "{1}", Power: 1, Toughness: 1,
				Printed: tc.spell, Owner: me.ID, Controller: me.ID})
			err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true})
			if tc.allowed && err != nil {
				t.Errorf("the mana could not pay for the spell: %v", err)
			}
			if !tc.allowed {
				effectstest.RefusedForMana(t, err, "Secret Base's mana for a spell that shares no watermark")
			}
		})
	}
}

func TestF169SecretBasePlainManaIsUnrestricted(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	land := effectstest.PushCatalogPermanent(g, me.ID, "Secret Base", "Land", f169SecretBase, false)
	f169Print(g, land, &game.PrintedFacts{Watermark: "agentsofsneak"})
	effectstest.ActivateManaFor(t, g, me.ID, land, 0, game.ManaAbilityParams{})
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Test", TypeLine: "Artifact", ManaCost: "{1}", Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Errorf("{C} could not pay for an artifact with no watermark: %v", err)
	}
}

func TestF169SlySpyDiscardsTheLongestNamedCard(t *testing.T) {
	g, me, opp := f169Table(t)
	spy := effectstest.B12Push(g, me.ID, "Sly Spy", "Creature — Human Spy", f169SlySpy, 2, 2)
	ids := effectstest.RevealHand(opp,
		game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Lightning Bolt", TypeLine: "Instant"},
		game.Card{Name: "Lightning Helix", TypeLine: "Instant"},
		game.Card{Name: "Counterspell", TypeLine: "Instant"})
	effectstest.DealCombatDamageToPlayer(g, spy, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.PendingOfKind(g, game.PendingChoiceDiscardFromHand)
	if p == nil {
		t.Fatalf("no discard prompt: %+v", g.PendingChoices)
	}
	offered := map[uuid.UUID]bool{}
	for _, id := range p.DiscardOptions {
		offered[id] = true
	}
	if len(offered) != 1 || !offered[ids[2]] {
		t.Fatalf("offered %v, want only Lightning Helix (15 characters)", p.DiscardOptions)
	}
	if err := g.ResolvePendingChoice(p.ID, me.ID, []uuid.UUID{ids[1]}); err == nil {
		t.Error("a shorter name was accepted")
	}
	if err := g.ResolvePendingChoice(p.ID, me.ID, []uuid.UUID{ids[2]}); err != nil {
		t.Fatalf("pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Graveyard.Contains(ids[2]) || opp.Hand.Contains(ids[2]) || opp.Hand.Size() != 3 {
		t.Error("the longest-named card was not discarded")
	}
}

func TestF169SlySpyOffersEveryCardThatTiesForTheLongestName(t *testing.T) {
	g, me, opp := f169Table(t)
	spy := effectstest.B12Push(g, me.ID, "Sly Spy", "Creature — Human Spy", f169SlySpy, 2, 2)
	ids := effectstest.RevealHand(opp,
		game.Card{Name: "Shock", TypeLine: "Instant"},
		game.Card{Name: "Doom Blade", TypeLine: "Instant"},
		game.Card{Name: "Dark Rites", TypeLine: "Instant"},
		game.Card{Name: "Opt", TypeLine: "Instant"})
	effectstest.DealCombatDamageToPlayer(g, spy, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.PendingOfKind(g, game.PendingChoiceDiscardFromHand)
	if p == nil {
		t.Fatalf("no discard prompt: %+v", g.PendingChoices)
	}
	offered := map[uuid.UUID]bool{}
	for _, id := range p.DiscardOptions {
		offered[id] = true
	}
	if len(offered) != 2 || !offered[ids[1]] || !offered[ids[2]] {
		t.Fatalf("offered %v, want Doom Blade and Dark Rites (10 characters each)", p.DiscardOptions)
	}
}

func TestF169StaffGainsLifeForEachChosenLetterInAnySpellsName(t *testing.T) {
	g, me, opp := f169Table(t)
	effectstest.CastCatalogSpell(t, g, "Staff of the Letter Magus", "Artifact", f169Staff, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerAnchorWord(t, g, me.ID, "B")
	cast := func(p *game.Player, name string) int {
		before := me.Life
		effectstest.CastFor(t, g, p, name, "Instant", "", game.CastSpellParams{})
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		return me.Life - before
	}
	if got := cast(me, "Bob Bobb"); got != 5 {
		t.Errorf("my Bob Bobb gained %d, want 5 (B, b, B, b, b)", got)
	}
	if got := cast(opp, "Rebuke"); got != 1 {
		t.Errorf("their Rebuke gained %d to me, want 1", got)
	}
	if got := cast(opp, "Shock"); got != 0 {
		t.Errorf("Shock gained %d, want 0", got)
	}
}

func TestF169StaffOffersEveryConsonantButNRSTAndTheVowels(t *testing.T) {
	got := effects.F169Consonants("NRST")
	want := "BCDFGHJKLMPQVWXZ"
	if len(got) != len(want) {
		t.Fatalf("consonants %v", got)
	}
	for i, l := range got {
		if l != string(want[i]) {
			t.Errorf("consonant %d is %s, want %c", i, l, want[i])
		}
	}
}

func TestF169StampOfApprovalPumpsCreaturesWithTheChosenWatermark(t *testing.T) {
	g, me, opp := f169Table(t)
	effectstest.CastCatalogSpell(t, g, "Stamp of Approval", "Artifact", f169Stamp, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerAnchorWord(t, g, me.ID, "Order of the Widget")
	pt := func(id uuid.UUID) int { return effectstest.LayeredCard(t, g, id).Effective().Power }
	marked := effectstest.B12Creature(g, me.ID, "Marked", "Creature — Bear", 2, 2)
	f169Print(g, marked, &game.PrintedFacts{Watermark: "orderofthewidget"})
	other := effectstest.B12Creature(g, me.ID, "Other", "Creature — Bear", 2, 2)
	f169Print(g, other, &game.PrintedFacts{Watermark: "crossbreedlabs"})
	bare := effectstest.B12Creature(g, me.ID, "Bare", "Creature — Bear", 2, 2)
	f169Print(g, bare, nil)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	f169Print(g, theirs, &game.PrintedFacts{Watermark: "orderofthewidget"})
	notCreature := effectstest.B12Permanent(g, me.ID, "Rock", "Artifact")
	f169Print(g, notCreature, &game.PrintedFacts{Watermark: "orderofthewidget"})
	if pt(marked) != 3 || pt(other) != 2 || pt(bare) != 2 || pt(theirs) != 2 {
		t.Errorf("powers marked %d other %d bare %d theirs %d, want 3 2 2 2", pt(marked), pt(other), pt(bare), pt(theirs))
	}
	opts := effects.F169WatermarkOptions()
	if len(opts) != len(effects.F169Watermarks) || opts[0] != "Abzan" {
		t.Errorf("options %v", opts)
	}
	if effects.F169WatermarkKey("Goblin Explosioneers") != "goblinexplosioneers" || effects.F169WatermarkKey("nonsense") != "" {
		t.Error("watermark names do not map back to Scryfall's")
	}
}

func f169Hand(p *game.Player, names ...string) []uuid.UUID {
	var ids []uuid.UUID
	for _, n := range names {
		id := uuid.New()
		p.Hand.PushTop(game.Card{InstanceID: id, Name: n, TypeLine: "Instant", Owner: p.ID, Controller: p.ID})
		ids = append(ids, id)
	}
	return ids
}

func TestF169DispatcherTakesAWatermarkedCardAndPutsBackTheRest(t *testing.T) {
	g, me, opp := f169Table(t)
	id := effectstest.PushCatalogPermanent(g, me.ID, "S.N.E.A.K. Dispatcher", "Creature — Human Spy", f169Dispatcher, false)
	top := uuid.New()
	opp.Library.PushTop(game.Card{InstanceID: top, Name: "Spy Card", TypeLine: "Instant", Printed: &game.PrintedFacts{Watermark: "agentsofsneak"}, Owner: opp.ID, Controller: opp.ID})
	effectstest.FloatForTest(g, me, "CCU")
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if c == nil {
		for _, pc := range g.PendingChoices {
			t.Logf("pending %s", pc.Kind)
		}
		t.Fatal("a watermarked card on top was not offered")
	}
	effectstest.AnswerChooseCards(t, g, me.ID, top)
	if !opp.Hand.Contains(top) || opp.Library.Contains(top) {
		t.Error("the card did not go to its owner's hand")
	}
}

func TestF169DispatcherPutsAnotherCardOnTopOrBottom(t *testing.T) {
	g, me, opp := f169Table(t)
	id := effectstest.PushCatalogPermanent(g, me.ID, "S.N.E.A.K. Dispatcher", "Creature — Human Spy", f169Dispatcher, false)
	top := uuid.New()
	opp.Library.PushTop(game.Card{InstanceID: top, Name: "Plain Card", TypeLine: "Instant", Printed: &game.PrintedFacts{Watermark: "orderofthewidget"}, Owner: opp.ID, Controller: opp.ID})
	effectstest.FloatForTest(g, me, "CCU")
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ChooseCardsChoiceFor(g, me.ID) != nil {
		t.Fatal("a card without the watermark was offered for the hand")
	}
	pending := effectstest.PendingOfKind(g, game.PendingChoicePutInLibrary)
	if pending == nil {
		t.Fatalf("no top-or-bottom prompt: %+v", g.PendingChoices)
	}
	if opp.Hand.Contains(top) {
		t.Error("the card went to a hand")
	}
}

func TestF169VeryCrypticCommandWordsTapsOneWordPermanentsAndDiscardsTheHand(t *testing.T) {
	g, me, opp := f169Table(t)
	one := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	hyphen := effectstest.B12Creature(g, opp.ID, "Half-Orc", "Creature — Orc", 2, 2)
	two := effectstest.B12Creature(g, opp.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	mine := effectstest.B12Creature(g, me.ID, "Wolf", "Creature — Wolf", 2, 2)
	f169Hand(me, "A", "B", "C")
	for i := 0; i < 6; i++ {
		effectstest.PushLibraryTyped(me, "Card", "Creature — Bear")
	}
	hand := me.Hand.Size()
	effectstest.CastModal(t, g, "Very Cryptic Command", "Instant", f169VeryCrypticW, []int{1, 2},
		[]game.TargetRef{effectstest.ModeRef(game.TargetPlayer, opp.ID, 0, 0)})
	effectstest.PassPriorityAroundTable(t, g)
	for name, id := range map[string]uuid.UUID{"Bear": one, "Half-Orc": hyphen} {
		if c := effectstest.FindBattlefieldCardForTest(g, id); c == nil || !c.Tapped {
			t.Errorf("%s (one word) was not tapped", name)
		}
	}
	for name, id := range map[string]uuid.UUID{"Grizzly Bears": two, "my Wolf": mine} {
		if c := effectstest.FindBattlefieldCardForTest(g, id); c == nil || c.Tapped {
			t.Errorf("%s was tapped", name)
		}
	}
	if got := me.Hand.Size(); got != hand {
		t.Errorf("hand %d, want %d (the three cards discarded and as many drawn, the spell itself having left)", got, hand)
	}
	if me.Graveyard.Size() < 3 {
		t.Errorf("graveyard %d, want the three discarded cards and the spell", me.Graveyard.Size())
	}
}

func TestF169VeryCrypticCommandWordsUntapsTwoAndReturnsAnInstant(t *testing.T) {
	g, me, _ := f169Table(t)
	a := effectstest.B12Permanent(g, me.ID, "A", "Artifact")
	b := effectstest.B12Permanent(g, me.ID, "B", "Artifact")
	effectstest.B16Tap(g, a)
	effectstest.B16Tap(g, b)
	bolt := effectstest.PushGraveyardCardTyped(me, "Bolt", "Instant")
	bear := effectstest.PushGraveyardCardTyped(me, "Bear", "Creature — Bear")
	_ = bear
	effectstest.CastModal(t, g, "Very Cryptic Command", "Instant", f169VeryCrypticW, []int{0, 3},
		[]game.TargetRef{
			effectstest.ModeRef(game.TargetCard, a, 0, 0), effectstest.ModeRef(game.TargetCard, b, 0, 0),
			effectstest.ModeRef(game.TargetCard, bolt, 1, 0),
		})
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{a, b} {
		if c := effectstest.FindBattlefieldCardForTest(g, id); c == nil || c.Tapped {
			t.Error("a target was not untapped")
		}
	}
	if !me.Hand.Contains(bolt) {
		t.Error("the instant did not return to hand")
	}
}

func TestF169VeryCrypticCommandBordersCountersOnlyBlackBorderedSpells(t *testing.T) {
	for _, tc := range []struct {
		border  string
		legal   bool
		printed bool
	}{{"black", true, true}, {"silver", false, true}, {"white", false, true}, {"", false, false}} {
		g, me, _ := f169Table(t)
		var p *game.PrintedFacts
		if tc.printed {
			p = &game.PrintedFacts{BorderColor: tc.border}
		}
		spell := uuid.New()
		g.WithWriteLock(func() {
			me.Hand.PushTop(game.Card{InstanceID: spell, Name: "Mine", TypeLine: "Artifact", Printed: p, Owner: me.ID, Controller: me.ID})
		})
		if err := g.CastSpell(me.ID, spell, game.CastSpellParams{}); err != nil {
			t.Fatalf("the cast: %v", err)
		}
		hand := me.Hand.Size()
		id, err := effectstest.CastModalErr(t, g, "Very Cryptic Command", "Instant", f169VeryCrypticB, []int{0, 2},
			[]game.TargetRef{effectstest.ModeRef(game.TargetCard, spell, 0, 0)})
		_ = hand
		if tc.legal != (err == nil) {
			t.Errorf("border %q printed=%v: err=%v, legal=%v", tc.border, tc.printed, err, tc.legal)
			continue
		}
		if tc.legal {
			effectstest.PassPriorityAroundTable(t, g)
			if g.Battlefield.Contains(spell) {
				t.Error("the black-bordered spell resolved")
			}
			_ = id
		}
	}
}

func TestF169VeryCrypticCommandBordersBouncesAndUntapsWatermarkedPermanents(t *testing.T) {
	g, me, opp := f169Table(t)
	marked := effectstest.B12Permanent(g, me.ID, "Marked", "Artifact")
	f169Print(g, marked, &game.PrintedFacts{Watermark: "orzhov"})
	plain := effectstest.B12Permanent(g, me.ID, "Plain", "Artifact")
	f169Print(g, plain, &game.PrintedFacts{})
	theirs := effectstest.B12Permanent(g, opp.ID, "Theirs", "Artifact")
	f169Print(g, theirs, &game.PrintedFacts{Watermark: "orzhov"})
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	for _, id := range []uuid.UUID{marked, plain, theirs} {
		effectstest.B16Tap(g, id)
	}
	effectstest.CastModal(t, g, "Very Cryptic Command", "Instant", f169VeryCrypticB, []int{1, 2},
		[]game.TargetRef{effectstest.ModeRef(game.TargetCard, bear, 0, 0)})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) || !opp.Hand.Contains(bear) {
		t.Error("the creature was not returned")
	}
	for name, want := range map[string]struct {
		id     uuid.UUID
		tapped bool
	}{"marked": {marked, false}, "plain": {plain, true}, "theirs": {theirs, true}} {
		if c := effectstest.FindBattlefieldCardForTest(g, want.id); c == nil || c.Tapped != want.tapped {
			t.Errorf("%s: tapped=%v, want %v", name, c != nil && c.Tapped, want.tapped)
		}
	}
}

func TestF169VeryCrypticCommandBordersRollsTwoDiceAndMills(t *testing.T) {
	g, me, opp := f169Table(t)
	for i := 0; i < 30; i++ {
		effectstest.PushLibraryTyped(opp, "Card", "Creature — Bear")
	}
	before := opp.Library.Size()
	effectstest.CastModal(t, g, "Very Cryptic Command", "Instant", f169VeryCrypticB, []int{2, 3},
		[]game.TargetRef{effectstest.ModeRef(game.TargetPlayer, opp.ID, 1, 0)})
	effectstest.PassPriorityAroundTable(t, g)
	total, dice := 0, 0
	for _, ev := range g.EventsThisTurn() {
		if ev.Kind == game.EventRollDie && ev.Actor == me.ID {
			total += ev.RollResult()
			dice++
		}
	}
	if dice != 2 {
		t.Fatalf("%d dice rolled, want 2", dice)
	}
	if got := before - opp.Library.Size(); got != total {
		t.Errorf("milled %d, want the total %d", got, total)
	}
}
