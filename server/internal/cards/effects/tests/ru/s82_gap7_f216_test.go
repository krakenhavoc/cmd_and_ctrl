package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f216_test.go — the schemes of GAP7 batch f216 (Duskmourn
// Commander; seams S7-19 and S7-23, ADR 0231, #6479). Each test plays the
// real entry: the archenemy's precombat main phase begins and the top
// scheme is set in motion (CR 904.9); its abilities work from the command
// zone.

var (
	f216Followers = effectstest.SchemeFixture{Oracle: "a9215db1-093e-49e4-bb04-9e5c004b4fd7", Name: "My Followers Ascend"}
	f216Laughter  = effectstest.SchemeFixture{Oracle: "c8653411-318b-41a9-8a74-f8b2ddd77892", Name: "My Laughter Echoes", Ongoing: true}
	f216Tendrils  = effectstest.SchemeFixture{Oracle: "62c6eec8-f463-444e-a468-8b89760bcac5", Name: "My Tendrils Run Deep", Ongoing: true}
	f216Wealth    = effectstest.SchemeFixture{Oracle: "d48e876f-bf36-4468-8653-6a22911930cb", Name: "My Wealth Will Bury You"}
	f216Will      = effectstest.SchemeFixture{Oracle: "f6ea0eaf-c631-43fb-b214-e3de3b6995d6", Name: "My Will Is Irresistible"}
	f216Wings     = effectstest.SchemeFixture{Oracle: "70e88a40-a0fb-45e9-980e-70aad1fbf309", Name: "My Wings Enfold All"}
	f216NoSecret  = effectstest.SchemeFixture{Oracle: "1cb62ecf-91af-4663-b93a-3c3bed17ea74", Name: "No Secret Is Hidden from Me"}
	f216OnlyI     = effectstest.SchemeFixture{Oracle: "9df204e6-3c69-4e46-bb2a-8d6fbc644056", Name: "Only I Know What Awaits"}
	f216Plots     = effectstest.SchemeFixture{Oracle: "18614bab-42af-47f8-a7eb-b961e96e661a", Name: "Plots That Span Centuries"}
	f216Power     = effectstest.SchemeFixture{Oracle: "f6af8de1-4f92-4d18-a95a-c160d91830bb", Name: "Power Without Equal"}

	// Uncatalogued schemes for the tests that need a known second scheme.
	f216Plain   = effectstest.SchemeFixture{Oracle: uuid.NewSHA1(uuid.NameSpaceOID, []byte("f216 plain")).String(), Name: "Test Plain Scheme"}
	f216Lasting = effectstest.SchemeFixture{Oracle: uuid.NewSHA1(uuid.NameSpaceOID, []byte("f216 lasting")).String(), Name: "Test Lasting Scheme", Ongoing: true}
)

func TestF216SchemesAreRegisteredFull(t *testing.T) {
	for _, fx := range []effectstest.SchemeFixture{f216Followers, f216Laughter, f216Tendrils, f216Wealth, f216Will,
		f216Wings, f216NoSecret, f216OnlyI, f216Plots, f216Power} {
		spec, ok := effects.Lookup(fx.Oracle)
		if !ok {
			t.Errorf("%s is not registered", fx.Name)
			continue
		}
		if spec.Name != fx.Name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", fx.Name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// f216Settle passes priority until the stack is empty or a question is
// waiting, then runs the state checks (CR 314.6).
func f216Settle(t *testing.T, g *game.Game) {
	t.Helper()
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
}

func f216Opponents(g *game.Game, arch *game.Player) []*game.Player {
	var out []*game.Player
	for _, p := range g.Seats {
		if p.ID != arch.ID {
			out = append(out, p)
		}
	}
	return out
}

func f216SetInMotionCount(g *game.Game, card uuid.UUID) int {
	n := 0
	for _, ev := range g.Events {
		if ev.Kind == game.EventSetInMotion && (card == uuid.Nil || ev.CardID == card) {
			n++
		}
	}
	return n
}

// f216ChooseCards is the open choose_cards prompt for `who`.
func f216ChooseCards(t *testing.T, g *game.Game, who uuid.UUID) *game.PendingChoice {
	t.Helper()
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceChooseCards && c.Chooser == who {
			return c
		}
	}
	t.Fatalf("no choose_cards prompt for %v (pending %d)", who, len(g.PendingChoices))
	return nil
}

func f216Pick(t *testing.T, g *game.Game, who uuid.UUID, ids ...uuid.UUID) {
	t.Helper()
	c := f216ChooseCards(t, g, who)
	if err := g.ResolveChooseCards(c.ID, who, ids); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
}

func f216TriggerPrompt(t *testing.T, g *game.Game, who uuid.UUID, yes bool) {
	t.Helper()
	effectstest.PassPriorityUntilChoice(t, g)
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceTriggerPrompt && c.Chooser == who {
			if err := g.ResolveTriggerPrompt(c.ID, who, yes); err != nil {
				t.Fatalf("ResolveTriggerPrompt: %v", err)
			}
			return
		}
	}
	t.Fatalf("no trigger prompt for %v (pending %d)", who, len(g.PendingChoices))
}

func f216Lands(g *game.Game, owner uuid.UUID, n int) {
	for range n {
		effectstest.SeedPermanent(g, owner, "Forest", "Basic Land — Forest")
	}
}

func f216Zone(g *game.Game, id uuid.UUID) game.ZoneKind {
	if z := g.FindCardZoneForEffect(id); z != nil {
		return z.Kind
	}
	return ""
}

// --- Plots That Span Centuries (S7-23) -------------------------------------

// The next set in motion — here the archenemy's next turn-based one — sets
// three schemes in motion instead; the one after is back to one.
func TestF216PlotsThatSpanCenturiesSetsThreeNextTime(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f216Plots)
	effectstest.AdvanceToMain(t, g)
	f216Settle(t, g)
	if p := g.SchemesInMotionInsteadPending(arch.ID); len(p) != 1 || p[0] != 3 {
		t.Fatalf("pending replacement %v, want [3]", p)
	}
	if effectstest.SchemeFaceUp(g, arch, f216Plots.Oracle) {
		t.Error("the non-ongoing scheme stayed face up (CR 314.6)")
	}
	before := f216SetInMotionCount(g, uuid.Nil)
	effectstest.AdvanceToUpkeepOfSeat(t, g, (arch.Seat+1)%len(g.Seats))
	effectstest.AdvanceToMainOf(t, g, arch.Seat)
	if got := f216SetInMotionCount(g, uuid.Nil) - before; got != 3 {
		t.Fatalf("the next turn set %d schemes in motion, want 3", got)
	}
	if p := g.SchemesInMotionInsteadPending(arch.ID); len(p) != 0 {
		t.Fatalf("the replacement was not used up: %v", p)
	}
	f216Settle(t, g)
	before = f216SetInMotionCount(g, uuid.Nil)
	effectstest.AdvanceToUpkeepOfSeat(t, g, (arch.Seat+1)%len(g.Seats))
	effectstest.AdvanceToMainOf(t, g, arch.Seat)
	if got := f216SetInMotionCount(g, uuid.Nil) - before; got != 1 {
		t.Fatalf("the turn after set %d schemes in motion, want 1", got)
	}
}

// --- My Laughter Echoes (S7-23) --------------------------------------------

func f216LaughterThenPlain(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g, arch := effectstest.NewSchemeGameDeck(t, f216Laughter, f216Plain, f216Lasting)
	effectstest.AdvanceToMain(t, g)
	f216Settle(t, g)
	if !effectstest.SchemeFaceUp(g, arch, f216Laughter.Oracle) {
		t.Fatal("My Laughter Echoes is not face up")
	}
	plain := effectstest.SchemeID(g, arch, f216Plain.Oracle)
	g.WithWriteLock(func() { g.SetSchemeInMotionForEffect(arch.ID) })
	return g, arch, plain
}

func TestF216MyLaughterEchoesAbandonToSetItAgain(t *testing.T) {
	g, arch, plain := f216LaughterThenPlain(t)
	f216TriggerPrompt(t, g, arch.ID, true)
	f216Settle(t, g)
	if effectstest.SchemeFaceUp(g, arch, f216Laughter.Oracle) {
		t.Error("My Laughter Echoes was not abandoned")
	}
	if n := f216SetInMotionCount(g, plain); n != 2 {
		t.Fatalf("the non-ongoing scheme was set in motion %d times, want 2", n)
	}
	if effectstest.SchemeFaceUp(g, arch, f216Plain.Oracle) {
		t.Error("the non-ongoing scheme stayed face up once its abilities had left the stack (CR 314.6)")
	}
}

func TestF216MyLaughterEchoesDeclineKeepsIt(t *testing.T) {
	g, arch, plain := f216LaughterThenPlain(t)
	f216TriggerPrompt(t, g, arch.ID, false)
	f216Settle(t, g)
	if !effectstest.SchemeFaceUp(g, arch, f216Laughter.Oracle) {
		t.Error("declining abandoned My Laughter Echoes")
	}
	if n := f216SetInMotionCount(g, plain); n != 1 {
		t.Fatalf("the non-ongoing scheme was set in motion %d times, want 1", n)
	}
}

// An ongoing scheme set in motion does not trigger it.
func TestF216MyLaughterEchoesIgnoresOngoingSchemes(t *testing.T) {
	g, arch, _ := f216LaughterThenPlain(t)
	f216TriggerPrompt(t, g, arch.ID, false)
	f216Settle(t, g)
	g.WithWriteLock(func() { g.SetSchemeInMotionForEffect(arch.ID) })
	if !effectstest.SchemeFaceUp(g, arch, f216Lasting.Oracle) {
		t.Fatal("the ongoing test scheme is not face up")
	}
	effectstest.PassPriorityUntilChoice(t, g)
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceTriggerPrompt {
			t.Fatal("setting an ongoing scheme in motion triggered My Laughter Echoes")
		}
	}
}

// --- My Tendrils Run Deep --------------------------------------------------

func TestF216MyTendrilsRunDeepExtraLandAndAbandon(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f216Tendrils)
	before := g.LandDropsRemainingFor(arch.ID)
	effectstest.AdvanceToMain(t, g)
	f216Settle(t, g)
	if got := g.LandDropsRemainingFor(arch.ID); got != before+1 {
		t.Fatalf("land drops %d with the scheme face up, want %d", got, before+1)
	}
	opp := f216Opponents(g, arch)[0]
	if got := g.LandDropsRemainingFor(opp.ID); got > 1 {
		t.Errorf("an opponent got the extra land play: %d", got)
	}
	// Five lands: the end-step ability does not trigger (CR 603.4).
	f216Lands(g, arch.ID, 5)
	hand := arch.Hand.Size()
	effectstest.AdvanceToEndStep(t, g)
	f216Settle(t, g)
	if arch.Hand.Size() != hand || !effectstest.SchemeFaceUp(g, arch, f216Tendrils.Oracle) {
		t.Fatalf("with five lands: hand %d (was %d), face up %v", arch.Hand.Size(), hand, effectstest.SchemeFaceUp(g, arch, f216Tendrils.Oracle))
	}
	// Six lands, next end step: draw two, then abandon.
	f216Lands(g, arch.ID, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, (arch.Seat+1)%len(g.Seats))
	effectstest.AdvanceToMainOf(t, g, arch.Seat)
	f216Settle(t, g)
	hand = arch.Hand.Size()
	effectstest.AdvanceToEndStep(t, g)
	f216Settle(t, g)
	if arch.Hand.Size() != hand+2 {
		t.Fatalf("hand %d, want %d", arch.Hand.Size(), hand+2)
	}
	if effectstest.SchemeFaceUp(g, arch, f216Tendrils.Oracle) {
		t.Fatal("the scheme was not abandoned")
	}
	if got := g.LandDropsRemainingFor(arch.ID); got > 1 {
		t.Errorf("the extra land play outlived the scheme: %d", got)
	}
}

// --- My Wealth Will Bury You -----------------------------------------------

func TestF216MyWealthWillBuryYouAtLeastFour(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f216Wealth)
	effectstest.SeedPermanent(g, f216Opponents(g, arch)[0].ID, "Test Relic", "Artifact")
	effectstest.AdvanceToMain(t, g)
	f216Settle(t, g)
	if n := effectstest.CountTreasuresControlledBy(g, arch.ID); n != 4 {
		t.Fatalf("%d Treasures, want 4", n)
	}
}

func TestF216MyWealthWillBuryYouCountsArtifactsAndEnchantments(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f216Wealth)
	opps := f216Opponents(g, arch)
	effectstest.SeedPermanent(g, opps[0].ID, "Test Relic", "Artifact")
	effectstest.SeedPermanent(g, opps[0].ID, "Test Aura Engine", "Artifact Enchantment")
	effectstest.SeedPermanent(g, opps[1].ID, "Test Rune", "Enchantment")
	effectstest.SeedPermanent(g, opps[1].ID, "Test Idol", "Artifact")
	effectstest.SeedPermanent(g, opps[2].ID, "Test Charm", "Enchantment")
	effectstest.SeedPermanent(g, opps[2].ID, "Test Golem", "Artifact Creature — Golem")
	effectstest.SeedPermanent(g, arch.ID, "Test Own Relic", "Artifact")
	effectstest.SeedBear(g, opps[2].ID)
	effectstest.AdvanceToMain(t, g)
	f216Settle(t, g)
	if n := effectstest.CountTreasuresControlledBy(g, arch.ID); n != 6 {
		t.Fatalf("%d Treasures, want 6 (an artifact enchantment counts once; yours and a plain creature don't)", n)
	}
}

// --- My Will Is Irresistible -----------------------------------------------

func TestF216MyWillIsIrresistibleGainControlOfTheRest(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f216Will)
	opps := f216Opponents(g, arch)
	a := effectstest.SeedBear(g, opps[0].ID)
	b := effectstest.SeedPermanent(g, opps[1].ID, "Test Relic", "Artifact")
	c := effectstest.SeedPermanent(g, opps[0].ID, "Test Rune", "Enchantment")
	land := effectstest.SeedPermanent(g, opps[0].ID, "Forest", "Basic Land — Forest")
	effectstest.AdvanceToMain(t, g)
	effectstest.AnswerPickTargetPlayer(t, g, opps[0].ID)
	effectstest.PassPriorityUntilChoice(t, g)
	prompt := f216ChooseCards(t, g, arch.ID)
	for _, id := range prompt.ChooseCards {
		if id == land {
			t.Fatal("a land was offered")
		}
	}
	f216Pick(t, g, arch.ID, a, b, c)
	f216Pick(t, g, opps[0].ID, b)
	f216Settle(t, g)
	ctl := func(id uuid.UUID) uuid.UUID {
		cc, _ := g.LookupCardForEffect(id)
		return cc.Controller
	}
	if ctl(a) != arch.ID || ctl(c) != arch.ID {
		t.Fatal("the archenemy did not gain control of the rest")
	}
	if ctl(b) != opps[1].ID {
		t.Fatal("the permanent the opponent chose changed control")
	}
	// For good: still the archenemy's on a later turn.
	effectstest.AdvanceToUpkeepOfSeat(t, g, (arch.Seat+1)%len(g.Seats))
	if ctl(a) != arch.ID {
		t.Error("the control change ended")
	}
}

// --- My Wings Enfold All ---------------------------------------------------

func TestF216MyWingsEnfoldAllDrawTwo(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f216Wings)
	hand := arch.Hand.Size()
	effectstest.AdvanceToMain(t, g)
	effectstest.AnswerMode(t, g, effectstest.ModePickChoiceFor(g, arch.ID), arch.ID, 0)
	f216Settle(t, g)
	if arch.Hand.Size() != hand+2 {
		t.Fatalf("hand %d, want %d", arch.Hand.Size(), hand+2)
	}
}

func TestF216MyWingsEnfoldAllCopiesInstantsThisTurn(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f216Wings)
	effectstest.AdvanceToMain(t, g)
	effectstest.AnswerMode(t, g, effectstest.ModePickChoiceFor(g, arch.ID), arch.ID, 1)
	f216Settle(t, g)
	spell := effectstest.HandSpell(arch, "Test Insight", "Instant", "{0}")
	if err := g.CastSpell(arch.ID, spell, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	f216Settle(t, g)
	if copies := f216SpellsCopied(g); copies != 1 {
		t.Fatalf("%d copies made, want 1", copies)
	}
	// A creature spell is not copied.
	bear := effectstest.HandSpell(arch, "Test Cub", "Creature — Bear", "{0}")
	if err := g.CastSpell(arch.ID, bear, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast creature: %v", err)
	}
	f216Settle(t, g)
	if f216SpellsCopied(g) != 1 {
		t.Fatal("a creature spell was copied")
	}
	// Next turn: over.
	effectstest.AdvanceToUpkeepOfSeat(t, g, (arch.Seat+1)%len(g.Seats))
	effectstest.AdvanceToMainOf(t, g, arch.Seat)
	f216Settle(t, g)
	again := effectstest.HandSpell(arch, "Test Insight Two", "Instant", "{0}")
	if err := g.CastSpell(arch.ID, again, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast next turn: %v", err)
	}
	f216Settle(t, g)
	if f216SpellsCopied(g) != 1 {
		t.Fatal("an instant was copied on a later turn")
	}
}

// f216SpellsCopied counts the spell copies made so far (EventSpellCopied).
func f216SpellsCopied(g *game.Game) int {
	n := 0
	for _, ev := range g.Events {
		if ev.Kind == game.EventSpellCopied {
			n++
		}
	}
	return n
}

// --- No Secret Is Hidden from Me -------------------------------------------

func TestF216NoSecretIsHiddenFromMeOneRoundWithFewLands(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f216NoSecret)
	second := effectstest.B02TopOfLibrary(arch, "Test Second Ogre", "Creature — Ogre")
	first := effectstest.B02TopOfLibrary(arch, "Test Ogre", "Creature — Ogre")
	land := effectstest.B02TopOfLibrary(arch, "Forest", "Basic Land — Forest")
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityUntilChoice(t, g)
	if f216Zone(g, land) != game.ZoneExile {
		t.Fatal("the land on top was not exiled")
	}
	effectstest.MustResolutionCastOffer(t, g, arch.ID, game.MayCastKeywordPaidCast, first)
	if err := effectstest.CastThroughResolutionCast(t, g, arch.ID, first, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast free: %v", err)
	}
	f216Settle(t, g)
	if f216Zone(g, first) != game.ZoneBattlefield {
		t.Fatal("the free spell did not resolve")
	}
	if f216Zone(g, second) != game.ZoneLibrary {
		t.Fatal("the process repeated without six lands")
	}
}

func TestF216NoSecretIsHiddenFromMeRepeatsWithSixLands(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f216NoSecret)
	f216Lands(g, arch.ID, 6)
	third := effectstest.B02TopOfLibrary(arch, "Test Third Ogre", "Creature — Ogre")
	second := effectstest.B02TopOfLibrary(arch, "Test Second Ogre", "Creature — Ogre")
	first := effectstest.B02TopOfLibrary(arch, "Test Ogre", "Creature — Ogre")
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityUntilChoice(t, g)
	// Decline the first: the repeat still happens.
	effectstest.DeclineResolutionCasts(t, g, arch.ID)
	effectstest.PassPriorityUntilChoice(t, g)
	if f216Zone(g, first) != game.ZoneExile || f216Zone(g, second) != game.ZoneExile {
		t.Fatalf("zones: first %v, second %v (want both exiled)", f216Zone(g, first), f216Zone(g, second))
	}
	effectstest.MustResolutionCastOffer(t, g, arch.ID, game.MayCastKeywordPaidCast, second)
	if err := effectstest.CastThroughResolutionCast(t, g, arch.ID, second, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast free: %v", err)
	}
	f216Settle(t, g)
	if f216Zone(g, second) != game.ZoneBattlefield {
		t.Fatal("the second free spell did not resolve")
	}
	if f216Zone(g, third) != game.ZoneLibrary {
		t.Fatal("the process ran a third time")
	}
}

// --- Only I Know What Awaits -----------------------------------------------

func TestF216OnlyIKnowWhatAwaitsOnePerTypeTheyHave(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f216OnlyI)
	opp := f216Opponents(g, arch)[0]
	effectstest.SeedBear(g, opp.ID)
	effectstest.SeedPermanent(g, opp.ID, "Test Relic", "Artifact")
	relic := effectstest.HandSpell(arch, "Test Hand Relic", "Artifact", "{4}")
	ogre := effectstest.HandSpell(arch, "Test Hand Ogre", "Creature — Ogre", "{5}")
	rune := effectstest.HandSpell(arch, "Test Hand Rune", "Enchantment", "{3}")
	ogre2 := effectstest.HandSpell(arch, "Test Hand Ogre Two", "Creature — Ogre", "{5}")
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityUntilChoice(t, g)
	// Artifact first.
	c := f216ChooseCards(t, g, arch.ID)
	if len(c.ChooseCards) != 1 || c.ChooseCards[0] != relic {
		t.Fatalf("artifact candidates %v, want only the relic", c.ChooseCards)
	}
	f216Pick(t, g, arch.ID, relic)
	c = f216ChooseCards(t, g, arch.ID)
	if len(c.ChooseCards) != 2 {
		t.Fatalf("creature candidates %v, want the two creatures", c.ChooseCards)
	}
	f216Pick(t, g, arch.ID, ogre)
	f216Settle(t, g)
	for _, id := range []uuid.UUID{relic, ogre} {
		if f216Zone(g, id) != game.ZoneBattlefield {
			t.Errorf("%v is not on the battlefield", id)
		}
	}
	for _, id := range []uuid.UUID{rune, ogre2} {
		if f216Zone(g, id) != game.ZoneHand {
			t.Errorf("%v left the hand (no enchantment opposes it; one per type)", id)
		}
	}
}

// --- Power Without Equal ---------------------------------------------------

func TestF216PowerWithoutEqualDrawsAndNoCastsWithFewLands(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f216Power)
	hand := arch.Hand.Size()
	effectstest.HandSpell(arch, "Test Ogre", "Creature — Ogre", "{5}{R}")
	effectstest.AdvanceToMain(t, g)
	f216Settle(t, g)
	if arch.Hand.Size() != hand+1+3 {
		t.Fatalf("hand %d, want %d", arch.Hand.Size(), hand+4)
	}
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceResolutionCast {
			t.Fatal("a free cast was offered with fewer than six lands")
		}
	}
	var limit int
	g.WithWriteLock(func() { limit = g.EffectiveMaxHandSizeLocked(arch) })
	if limit >= 0 {
		t.Errorf("max hand size %d, want none", limit)
	}
}

func TestF216PowerWithoutEqualCastsUpToThree(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f216Power)
	f216Lands(g, arch.ID, 6)
	var spells []uuid.UUID
	for _, n := range []string{"Test Ogre A", "Test Ogre B", "Test Ogre C", "Test Ogre D"} {
		spells = append(spells, effectstest.HandSpell(arch, n, "Creature — Ogre", "{6}{R}"))
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityUntilChoice(t, g)
	for i := range 3 {
		effectstest.MustResolutionCastOffer(t, g, arch.ID, game.MayCastKeywordHandCast)
		if err := effectstest.CastThroughResolutionCast(t, g, arch.ID, spells[i], game.CastSpellParams{}); err != nil {
			t.Fatalf("cast %d free: %v", i+1, err)
		}
	}
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceResolutionCast {
			t.Fatal("a fourth free cast was offered")
		}
	}
	f216Settle(t, g)
	for i, id := range spells {
		want := game.ZoneBattlefield
		if i == 3 {
			want = game.ZoneHand
		}
		if got := f216Zone(g, id); got != want {
			t.Errorf("spell %d in %v, want %v", i+1, got, want)
		}
	}
}

// --- My Followers Ascend ---------------------------------------------------

func TestF216MyFollowersAscendGrowsAChosenCreature(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f216Followers)
	effectstest.SeedBear(g, arch.ID)
	bear := effectstest.SeedBear(g, arch.ID)
	theirs := effectstest.SeedBear(g, f216Opponents(g, arch)[0].ID)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityUntilChoice(t, g)
	c := f216ChooseCards(t, g, arch.ID)
	for _, id := range c.ChooseCards {
		if id == theirs {
			t.Fatal("an opponent's creature was offered")
		}
	}
	f216Pick(t, g, arch.ID, bear)
	f216Settle(t, g)
	if p := effectstest.PowerOf(t, g, bear); p != 7 {
		t.Fatalf("power %d, want 7", p)
	}
	if !effectstest.HasKeywordOf(g, bear, "flying") || !effectstest.HasKeywordOf(g, bear, "vigilance") {
		t.Fatal("no flying and vigilance")
	}
	for _, cc := range g.Battlefield.Cards {
		if cc.IsToken() && cc.Name == "Scarecrow" {
			t.Fatal("a Scarecrow was made although you control a creature")
		}
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, (arch.Seat+1)%len(g.Seats))
	if effectstest.HasKeywordOf(g, bear, "flying") || effectstest.PowerOf(t, g, bear) != 7 {
		t.Error("flying outlived the turn, or the counters left")
	}
}

func TestF216MyFollowersAscendScarecrowWithNoCreatures(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f216Followers)
	effectstest.SeedBear(g, f216Opponents(g, arch)[0].ID)
	effectstest.AdvanceToMain(t, g)
	f216Settle(t, g)
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Name == "Scarecrow" && c.Controller == arch.ID && c.Power == 4 && c.Toughness == 4 &&
			effectstest.HasKeywordOf(g, c.InstanceID, "vigilance") {
			found = true
		}
	}
	if !found {
		t.Fatal("no 4/4 Scarecrow with vigilance")
	}
}

// Plots sets three in motion: My Laughter Echoes, set second, triggers for
// the non-ongoing scheme set after it, never for the one set before it
// (it was face down then, CR 314.4).
func TestF216PlotsThenLaughterTriggersOnlyForLaterSchemes(t *testing.T) {
	g, arch := effectstest.NewSchemeGameDeck(t, f216Plots, f216Plain, f216Laughter)
	effectstest.AdvanceToMain(t, g)
	f216Settle(t, g)
	effectstest.AdvanceToUpkeepOfSeat(t, g, (arch.Seat+1)%len(g.Seats))
	effectstest.AdvanceToMainOf(t, g, arch.Seat)
	if len(g.SchemesOf(arch.ID)) != 3 {
		t.Fatalf("%d schemes face up, want 3", len(g.SchemesOf(arch.ID)))
	}
	prompts := 0
	for range 4 {
		effectstest.PassPriorityUntilChoice(t, g)
		answered := false
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceTriggerPrompt && c.Chooser == arch.ID {
				prompts++
				if err := g.ResolveTriggerPrompt(c.ID, arch.ID, false); err != nil {
					t.Fatalf("ResolveTriggerPrompt: %v", err)
				}
				answered = true
				break
			}
		}
		if !answered {
			break
		}
	}
	if prompts != 1 {
		t.Fatalf("My Laughter Echoes triggered %d times, want 1 (only for the scheme set after it)", prompts)
	}
}
