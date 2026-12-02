package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d110_cards_test.go — Champions of Kamigawa, gap batch d110 (#5603).
// Each test plays the real catalog entry and asserts what its text says.

const (
	d110HarshOracle    = "d83bf132-e67e-4af0-b236-4f7a32fa3dec"
	d110HearthOracle   = "2496424b-2312-40d9-acbf-e22272d90bad"
	d110HikariOracle   = "98a89d5c-871c-4da6-a502-9fdb7bdfccff"
	d110HorizonOracle  = "3970e021-209d-41d3-9466-8b3ef9ab1a4c"
	d110BudokaOracle   = "9508efe6-0528-4a13-9961-c2a1b05085a6"
	d110ImiOracle      = "1201520a-d76a-4c8a-be5c-ff37ffd2c024"
	d110InameDeathOID  = "46c7f465-304c-4c4b-a1f6-9707706dbf94"
	d110InameLifeOID   = "cb806239-32bf-4850-be65-239444c347a5"
	d110InnocenceOID   = "dc9b963e-eae7-4919-a5a9-16aad04e4b22"
	d110JadeIdolOracle = "36b4daf5-6568-402b-a4f9-fe3ffddc847c"
)

func TestD110EveryCardIsRegisteredFull(t *testing.T) {
	for id, name := range map[string]string{
		d110HarshOracle: "Harsh Deceiver", d110HearthOracle: "Hearth Kami", d110HikariOracle: "Hikari, Twilight Guardian",
		d110HorizonOracle: "Horizon Seed", d110BudokaOracle: "Humble Budoka", d110ImiOracle: "Imi Statue",
		d110InameDeathOID: "Iname, Death Aspect", d110InameLifeOID: "Iname, Life Aspect",
		d110InnocenceOID: "Innocence Kami", d110JadeIdolOracle: "Jade Idol",
	} {
		spec, ok := effects.Lookup(id)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s registration: %+v", name, spec)
		}
	}
}

func TestD110PrintedKeywords(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	budoka := effectstest.B12Push(g, me.ID, "Humble Budoka", "Creature — Human Monk", d110BudokaOracle, 2, 2)
	hikari := effectstest.B12Push(g, me.ID, "Hikari, Twilight Guardian", "Legendary Creature — Spirit", d110HikariOracle, 4, 4)
	if !effectstest.HasKeywordOnBattlefield(t, g, budoka, "shroud") {
		t.Error("Humble Budoka lacks shroud")
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, hikari, "flying") {
		t.Error("Hikari lacks flying")
	}
}

func TestD110ImiStatueLetsOnlyOneArtifactUntap(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	owner := g.Seats[1]
	effectstest.PushPermanentForTest(g, owner.ID, "Imi Statue", d110ImiOracle, "Artifact")
	a := effectstest.PushTappedForTest(g, owner.ID, "Rock A", "", "Artifact")
	b := effectstest.PushTappedForTest(g, owner.ID, "Rock B", "", "Artifact")
	forest := effectstest.PushTappedForTest(g, owner.ID, "Forest", "", "Basic Land — Forest")
	choice := effectstest.AdvanceToUntapChoiceOf(t, g, 1)
	if choice.ChooseMin != 1 || choice.ChooseMax != 1 {
		t.Fatalf("bounds %d..%d, want 1..1", choice.ChooseMin, choice.ChooseMax)
	}
	if err := g.ResolveUntapChoice(choice.ID, owner.ID, []uuid.UUID{a, b}); err == nil {
		t.Fatal("two artifacts were accepted")
	}
	if err := g.ResolveUntapChoice(choice.ID, owner.ID, []uuid.UUID{b}); err != nil {
		t.Fatalf("one artifact was refused: %v", err)
	}
	if effectstest.TappedForTest(t, g, b) || !effectstest.TappedForTest(t, g, a) || effectstest.TappedForTest(t, g, forest) {
		t.Error("only the chosen artifact untaps; a land is not capped")
	}
}

func TestD110HearthKamiDestroysAnArtifactWithManaValueX(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	kami := effectstest.B12Push(g, me.ID, "Hearth Kami", "Creature — Spirit", d110HearthOracle, 2, 1)
	rock := effectstest.B12Push(g, opp.ID, "Two Rock", "Artifact", "", 0, 0)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == rock {
				g.Battlefield.Cards[i].ManaCost = "{2}"
			}
		}
	})
	effectstest.AdvanceToMain(t, g)
	target := game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: rock}}, XValue: 3}
	if err := effectstest.RavB2Activate(t, g, me.ID, kami, 0, target, "C", "C", "C"); err == nil {
		t.Fatal("X=3 targeted a mana value 2 artifact")
	}
	target.XValue = 2
	effectstest.RavB2MustActivate(t, g, me.ID, kami, 0, target, "C", "C")
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rock) {
		t.Error("the artifact survived")
	}
	if g.Battlefield.Contains(kami) {
		t.Error("the Kami was not sacrificed")
	}
}

func TestD110InnocenceKamiTapsACreatureAndUntapsOnASpiritSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	kami := effectstest.B12Push(g, me.ID, "Innocence Kami", "Creature — Spirit", d110InnocenceOID, 2, 3)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.RavB2MustActivate(t, g, me.ID, kami, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}},
	}, "W")
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.TappedForTest(t, g, bear) || !effectstest.TappedForTest(t, g, kami) {
		t.Fatal("the target and the Kami should both be tapped")
	}
	effectstest.CastCatalogSpell(t, g, "Plain Bear", "Creature — Bear", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.TappedForTest(t, g, kami) {
		t.Fatal("a Bear spell untapped the Kami")
	}
	effectstest.CastCatalogSpell(t, g, "An Arcane Spell", "Instant — Arcane", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.TappedForTest(t, g, kami) {
		t.Error("an Arcane spell did not untap the Kami")
	}
}

func TestD110JadeIdolBecomesAFourFourSpiritUntilEndOfTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	idol := effectstest.B12Push(g, me.ID, "Jade Idol", "Artifact", d110JadeIdolOracle, 0, 0)
	effectstest.CastCatalogSpell(t, g, "Plain Bear", "Creature — Bear", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.B12Card(t, g, idol); c.IsCreature() {
		t.Fatal("a Bear spell animated the Idol")
	}
	effectstest.CastCatalogSpell(t, g, "A Spirit", "Creature — Spirit", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, idol); p != 4 || tough != 4 {
		t.Fatalf("the Idol is %d/%d, want 4/4", p, tough)
	}
	c := effectstest.B12Card(t, g, idol)
	if !c.IsCreature() || !c.HasSubtype("Spirit") || !c.IsArtifact() {
		t.Errorf("the Idol is %q, want an artifact Spirit creature", c.TypeLine)
	}
	effectstest.DcCleanup(g)
	if p, tough := effectstest.EffectivePTOf(t, g, idol); p == 4 || tough == 4 {
		t.Errorf("the animation outlived the turn (%d/%d)", p, tough)
	}
}

func TestD110HorizonSeedRegeneratesTheTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Horizon Seed", "Creature — Spirit", d110HorizonOracle, 2, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "An Arcane Spell", "Instant — Arcane", "", nil)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.DestroyIt(t, g, bear)
	if !g.Battlefield.Contains(bear) {
		t.Error("the Bear was destroyed through its regeneration shield")
	}
}

func TestD110HarshDeceiverLooksAndRevealsTheTopCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	kami := effectstest.B12Push(g, me.ID, "Harsh Deceiver", "Creature — Spirit", d110HarshOracle, 1, 4)
	top := effectstest.SeedLibraryTop(me, "A Nonland", "Creature — Bear", "{1}{G}")
	effectstest.AdvanceToMain(t, g)
	effectstest.RavB2MustActivate(t, g, me.ID, kami, 0, game.ActivateAbilityParams{}, "C")
	effectstest.PassPriorityAroundTable(t, g)
	if c, err := me.Library.Top(); err != nil || c.InstanceID != top {
		t.Fatal("looking moved the top card")
	}
	// A nonland reveal does nothing and uses up the turn's one activation.
	effectstest.RavB2MustActivate(t, g, me.ID, kami, 1, game.ActivateAbilityParams{}, "C", "C")
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.EffectivePTOf(t, g, kami); p != 1 {
		t.Errorf("a nonland reveal changed the power to %d", p)
	}
	if err := effectstest.RavB2Activate(t, g, me.ID, kami, 1, game.ActivateAbilityParams{}, "C", "C"); err == nil {
		t.Error("the reveal was activated twice in a turn")
	}
}

func TestD110HarshDeceiverRevealingALandUntapsAndPumps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	kami := effectstest.B12Push(g, me.ID, "Harsh Deceiver", "Creature — Spirit", d110HarshOracle, 1, 4)
	effectstest.SeedLibraryTop(me, "A Forest", "Basic Land — Forest", "")
	effectstest.AdvanceToMain(t, g)
	effectstest.ArnTap(t, g, kami)
	effectstest.RavB2MustActivate(t, g, me.ID, kami, 1, game.ActivateAbilityParams{}, "C", "C")
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.TappedForTest(t, g, kami) {
		t.Error("revealing a land did not untap the Deceiver")
	}
	if p, tough := effectstest.EffectivePTOf(t, g, kami); p != 2 || tough != 5 {
		t.Errorf("the Deceiver is %d/%d, want 2/5", p, tough)
	}
}

func TestD110InameDeathAspectSearchesForAnyNumberOfSpiritsIntoTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	effectstest.SeedLibraryTop(me, "Bear Cub", "Creature — Bear", "{1}{G}")
	k1 := effectstest.SeedLibraryTop(me, "Forest Kami", "Creature — Spirit", "{3}{G}")
	k2 := effectstest.SeedLibraryTop(me, "Plains Kami", "Creature — Spirit", "{3}{W}")
	effectstest.CastAndResolveCreature(t, g, "Iname, Death Aspect", "Legendary Creature — Spirit", d110InameDeathOID)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatalf("no search prompt: %+v", g.PendingChoices)
	}
	if effectstest.SearchOptionNamed(g, c, "Bear Cub") != uuid.Nil {
		t.Error("a non-Spirit was offered")
	}
	effectstest.AnswerSearchNamed(t, g, me.ID, "Forest Kami", "Plains Kami")
	for _, id := range []uuid.UUID{k1, k2} {
		if z := effectstest.ZoneOf(g, id); z != game.ZoneGraveyard {
			t.Errorf("a found Spirit is in %v, want the graveyard", z)
		}
	}
}

func TestD110InameLifeAspectExilesItselfToReturnAnyNumberOfSpirits(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	k1 := effectstest.GraveyardCardOf(g, me, "Dead Kami One", "Creature — Spirit", "{2}", "")
	k2 := effectstest.GraveyardCardOf(g, me, "Dead Kami Two", "Creature — Spirit", "{2}", "")
	bear := effectstest.GraveyardCardOf(g, me, "Dead Bear", "Creature — Bear", "{2}", "")
	iname := effectstest.PushCatalogPermanent(g, me.ID, "Iname, Life Aspect", "Legendary Creature — Spirit", d110InameLifeOID, false)
	effectstest.KillCreature(t, g, me.ID, iname)
	effectstest.AnswerTriggerTargets(t, g, me.ID, k1, k2)
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.ConfirmForTriggerPrompt(g, me.ID)
	if prompt == nil {
		t.Fatalf("no \"you may exile it\" prompt: %+v", g.PendingChoices)
	}
	if err := g.ResolveTriggerPrompt(prompt.ID, me.ID, true); err != nil {
		t.Fatalf("ResolveTriggerPrompt: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{k1, k2} {
		if !me.Hand.Contains(id) {
			t.Error("a targeted Spirit did not return to hand")
		}
	}
	if me.Hand.Contains(bear) {
		t.Error("a non-Spirit returned")
	}
	if z := effectstest.ZoneOf(g, iname); z != game.ZoneExile {
		t.Errorf("Iname is in %v, want exile", z)
	}
}

func TestD110InameLifeAspectDeclinedReturnsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	k1 := effectstest.GraveyardCardOf(g, me, "Dead Kami One", "Creature — Spirit", "{2}", "")
	iname := effectstest.PushCatalogPermanent(g, me.ID, "Iname, Life Aspect", "Legendary Creature — Spirit", d110InameLifeOID, false)
	effectstest.KillCreature(t, g, me.ID, iname)
	effectstest.AnswerTriggerTargets(t, g, me.ID, k1)
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.ConfirmForTriggerPrompt(g, me.ID)
	if prompt == nil {
		t.Fatal("no prompt")
	}
	if err := g.ResolveTriggerPrompt(prompt.ID, me.ID, false); err != nil {
		t.Fatalf("decline: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Contains(k1) {
		t.Error("the Spirit returned although Iname was not exiled")
	}
	if z := effectstest.ZoneOf(g, iname); z != game.ZoneGraveyard {
		t.Errorf("Iname is in %v, want the graveyard", z)
	}
}

func TestD110HikariBlinksAtTheNextEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	hikari := effectstest.B12Push(g, me.ID, "Hikari, Twilight Guardian", "Legendary Creature — Spirit", d110HikariOracle, 4, 4)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Plain Bear", "Creature — Bear", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ConfirmForTriggerPrompt(g, me.ID) != nil {
		t.Fatal("a Bear spell triggered Hikari")
	}
	effectstest.CastCatalogSpell(t, g, "An Arcane Spell", "Instant — Arcane", "", nil)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if z := effectstest.ZoneOf(g, hikari); z != game.ZoneExile {
		t.Fatalf("Hikari is in %v, want exile", z)
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Hikari, Twilight Guardian" && c.Controller == me.ID {
			found = true
		}
	}
	if !found {
		t.Error("Hikari did not return at the beginning of the next end step")
	}
}
