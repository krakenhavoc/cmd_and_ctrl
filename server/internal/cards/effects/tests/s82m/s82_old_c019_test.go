package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c019_test.go — gap batch c019 (S82 OLD, #5574, #5578). Every card is
// the real catalog entry played through the engine.

const (
	c019Wurm      = "99e3b8ee-29e3-41de-af31-a4e8800c4619"
	c019Secrets   = "50885640-cdf1-4c62-b3bc-f37db6ab38b5"
	c019Triskel   = "e958f7bf-3011-4175-b467-ca225a9b7ad2"
	c019Vorosh    = "fda3c312-1a76-425c-8b23-0196452c4a5e"
	c019Daru      = "29f27482-724d-4c15-b177-13337246d007"
	c019Chamber   = "c0880a44-27d5-4e21-915c-678ee46fa3d9"
	c019Seeker    = "55c60b29-52c5-428c-9229-11ed0e26bd71"
	c019Masticore = "ee45b588-b424-49d3-9e37-270f2ae9490d"
	c019Clachan   = "cde68428-0033-4ede-92f1-ab91de0a41fb"
	c019Saltblast = "a6a9776b-87f4-4a08-8074-d49fbbe417ae"
)

func TestS82OldC019EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		c019Wurm: "Symbiotic Wurm", c019Secrets: "Trade Secrets", c019Triskel: "Triskelavus",
		c019Vorosh: "Vorosh, the Hunter", c019Daru: "Daru Encampment", c019Chamber: "Energy Chamber",
		c019Seeker: "Glory Seeker", c019Masticore: "Razormane Masticore", c019Clachan: "Rustic Clachan",
		c019Saltblast: "Saltblast",
	} {
		effectstest.CmdrB21AssertFull(t, oracle, name)
	}
}

func TestS82OldC019SymbioticWurmLeavesSevenInsectsWhenItDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	wurm := effectstest.B12Push(g, me.ID, "Symbiotic Wurm", "Creature — Wurm", c019Wurm, 7, 7)
	effectstest.B27Kill(g, wurm)
	effectstest.PassPriorityAroundTable(t, g)
	n, _ := effectstest.CountTokensNamed(g, me.ID, "Insect")
	if n != 7 {
		t.Errorf("%d Insect tokens, want 7", n)
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Insect" && (c.CurrentPower() != 1 || c.CurrentToughness() != 1 || !c.HasColor("G")) {
			t.Errorf("an Insect is %d/%d %v, want a 1/1 green", c.CurrentPower(), c.CurrentToughness(), c.Colors)
		}
	}
}

func c019TradeSecrets(t *testing.T) (g *game.Game, me, opp *game.Player, oppHand, myHand int) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	for i := 0; i < 30; i++ {
		effectstest.SeedLibraryTop(me, "Mine", "Sorcery", "")
		effectstest.SeedLibraryTop(opp, "Theirs", "Sorcery", "")
	}
	oppHand, myHand = opp.Hand.Size(), me.Hand.Size()
	effectstest.CastAt(t, g, "Trade Secrets", "Sorcery", c019Secrets, effectstest.PbPlayer(opp.ID))
	return g, me, opp, oppHand, myHand
}

func TestS82OldC019TradeSecretsDrawsTwoThenUpToFourThenAsksToRepeat(t *testing.T) {
	g, me, opp, oppHand, myHand := c019TradeSecrets(t)
	prompt := effectstest.AnswerNumber(t, g, me.ID, 3)
	if prompt.Max != 4 || prompt.Min != 0 {
		t.Errorf("the draw was offered %d..%d, want 0..4", prompt.Min, prompt.Max)
	}
	if opp.Hand.Size() != oppHand+2 {
		t.Errorf("the opponent holds %d cards, want %d", opp.Hand.Size(), oppHand+2)
	}
	if me.Hand.Size() != myHand+3 {
		t.Errorf("the caster holds %d cards, want %d", me.Hand.Size(), myHand+3)
	}
	// The opponent, not the caster, decides whether to repeat.
	effectstest.AnswerMayChoice(t, g, opp.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Size() != oppHand+2 || me.Hand.Size() != myHand+3 {
		t.Error("declining the repeat still drew cards")
	}
}

func TestS82OldC019TradeSecretsRepeatsAsManyTimesAsTheOpponentChooses(t *testing.T) {
	g, me, opp, oppHand, myHand := c019TradeSecrets(t)
	effectstest.AnswerNumber(t, g, me.ID, 4)
	effectstest.AnswerMayChoice(t, g, opp.ID, true)
	// A second pass: two more for the opponent, and the caster is asked again
	// and may take none.
	effectstest.AnswerNumber(t, g, me.ID, 0)
	effectstest.AnswerMayChoice(t, g, opp.ID, true)
	effectstest.AnswerNumber(t, g, me.ID, 1)
	effectstest.AnswerMayChoice(t, g, opp.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Size() != oppHand+6 {
		t.Errorf("the opponent holds %d cards, want %d (three passes of two)", opp.Hand.Size(), oppHand+6)
	}
	if me.Hand.Size() != myHand+5 {
		t.Errorf("the caster holds %d cards, want %d (4 + 0 + 1)", me.Hand.Size(), myHand+5)
	}
}

func TestS82OldC019TradeSecretsOnlyTargetsAnOpponent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	if err := effectstest.CastCatalogSpellErr(t, g, "Trade Secrets", "Sorcery", c019Secrets, effectstest.PlayerRefs(me.ID)); err == nil {
		t.Error("Trade Secrets accepted its own caster as the target opponent")
	}
}

func TestS82OldC019TriskelavusEntersWithCountersAndMakesTriskelavites(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	tri := effectstest.CastCreatureCard(t, g, "Triskelavus", "Artifact Creature — Construct", c019Triskel, 1, 1)
	if got := effectstest.CounterOn(g, tri, game.CounterPlusOne); got != 3 {
		t.Fatalf("counters = %d, want 3", got)
	}
	if !effectstest.HasEffectiveKeyword(t, g, tri, "flying") {
		t.Error("Triskelavus lost flying")
	}
	effectstest.ApaMana(me, "C")
	if err := g.ActivateCatalogAbility(me.ID, tri, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activation: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterOn(g, tri, game.CounterPlusOne); got != 2 {
		t.Errorf("counters = %d after one activation, want 2", got)
	}
	var token uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Triskelavite" && c.Controller == me.ID {
			token = c.InstanceID
			if c.CurrentPower() != 1 || c.CurrentToughness() != 1 || len(c.Colors) != 0 || !c.IsArtifact() || !c.IsCreature() {
				t.Errorf("the token is %d/%d %v artifact=%v, want a colorless 1/1 artifact creature", c.CurrentPower(), c.CurrentToughness(), c.Colors, c.IsArtifact())
			}
		}
	}
	if token == uuid.Nil {
		t.Fatal("no Triskelavite token")
	}
	if !effectstest.HasEffectiveKeyword(t, g, token, "flying") {
		t.Error("the Triskelavite has no flying")
	}
	// The token's own ability: sacrifice it to deal 1 damage to any target.
	life := effectstest.LifeOf(g, opp.ID)
	effectstest.B16Activate(t, g, me.ID, token, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{effectstest.PbPlayer(opp.ID)}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(token) {
		t.Error("the token was not sacrificed")
	}
	if got := effectstest.LifeOf(g, opp.ID); got != life-1 {
		t.Errorf("life %d, want %d", got, life-1)
	}
}

func TestS82OldC019TriskelavusCantActivateWithoutACounterOrMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	tri := effectstest.CastCreatureCard(t, g, "Triskelavus", "Artifact Creature — Construct", c019Triskel, 1, 1)
	if err := g.ActivateCatalogAbility(me.ID, tri, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("activated with no mana")
	}
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, tri).Counters[game.CounterPlusOne] = 0 })
	effectstest.ApaMana(me, "C")
	if err := g.ActivateCatalogAbility(me.ID, tri, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("activated with no +1/+1 counter to remove")
	}
}

func c019VoroshTable(t *testing.T, pay bool) (*game.Game, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	vorosh := effectstest.B12Push(g, me.ID, "Vorosh, the Hunter", "Legendary Creature — Dragon", c019Vorosh, 6, 6)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, vorosh).Keywords = append(effectstest.FindBattlefieldCardForTest(g, vorosh).Keywords, "flying")
	})
	effectstest.AttackWith(t, g, opp.ID, vorosh)
	effectstest.ApaMana(me, "G", "C", "C")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, pay)
	effectstest.PassPriorityAroundTable(t, g)
	return g, vorosh
}

func TestS82OldC019VoroshGetsSixCountersWhenYouPay(t *testing.T) {
	g, vorosh := c019VoroshTable(t, true)
	if got := effectstest.CounterOn(g, vorosh, game.CounterPlusOne); got != 6 {
		t.Errorf("counters = %d, want 6", got)
	}
}

func TestS82OldC019VoroshGetsNothingWhenYouDecline(t *testing.T) {
	g, vorosh := c019VoroshTable(t, false)
	if got := effectstest.CounterOn(g, vorosh, game.CounterPlusOne); got != 0 {
		t.Errorf("counters = %d, want 0", got)
	}
}

func TestS82OldC019DaruEncampmentTapsForColorlessAndPumpsASoldier(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	land := effectstest.PushCatalogPermanent(g, me.ID, "Daru Encampment", "Land", c019Daru, false)
	soldier := effectstest.B12Creature(g, g.Seats[1].ID, "Soldier", "Creature — Human Soldier", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaMana(me, "W")
	if err := g.ActivateCatalogAbility(me.ID, land, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.B16TargetCard(bear)}); err == nil {
		t.Fatal("the pump accepted a Bear")
	}
	effectstest.B16Activate(t, g, me.ID, land, 0, game.ActivateAbilityParams{Targets: effectstest.B16TargetCard(soldier)})
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.EffectivePower(t, g, soldier), effectstest.EffectiveToughness(t, g, soldier); p != 3 || th != 3 {
		t.Errorf("the Soldier is %d/%d, want 3/3", p, th)
	}
	if !effectstest.B16Tapped(t, g, land) {
		t.Error("the pump did not tap the land")
	}
}

func TestS82OldC019DaruEncampmentAddsColorless(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	land := effectstest.PushCatalogPermanent(g, me.ID, "Daru Encampment", "Land", c019Daru, false)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateManaAbility(me.ID, land, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap for mana: %v", err)
	}
	if got := me.ManaPool.Total(); got != 1 {
		t.Errorf("pool holds %d mana, want {C}", got)
	}
}

func c019ChamberUpkeep(t *testing.T, mode int, target uuid.UUID, g *game.Game, me *game.Player) {
	t.Helper()
	effectstest.B12ToMyNextUpkeep(t, g)
	c := effectstest.ModePickChoiceFor(g, me.ID)
	if c == nil {
		effectstest.PassPriorityAroundTable(t, g)
		c = effectstest.ModePickChoiceFor(g, me.ID)
	}
	if c == nil {
		t.Fatal("the upkeep trigger asked for no mode")
	}
	if err := g.ResolveModePick(c.ID, me.ID, []int{mode}); err != nil {
		t.Fatalf("ResolveModePick: %v", err)
	}
	effectstest.PickCard(t, g, me.ID, target)
	effectstest.PassPriorityAroundTable(t, g)
}

func TestS82OldC019EnergyChamberPutsAPlusOneCounterOnAnArtifactCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Energy Chamber", "Artifact", c019Chamber, 0, 0)
	golem := effectstest.B12Creature(g, me.ID, "Golem", "Artifact Creature — Golem", 2, 2)
	c019ChamberUpkeep(t, 0, golem, g, me)
	if got := effectstest.CounterOn(g, golem, game.CounterPlusOne); got != 1 {
		t.Errorf("+1/+1 counters = %d, want 1", got)
	}
}

func TestS82OldC019EnergyChamberPutsAChargeCounterOnANoncreatureArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Energy Chamber", "Artifact", c019Chamber, 0, 0)
	rock := effectstest.B12Permanent(g, g.Seats[1].ID, "Rock", "Artifact")
	effectstest.B12Creature(g, me.ID, "Golem", "Artifact Creature — Golem", 2, 2)
	c019ChamberUpkeep(t, 1, rock, g, me)
	if got := effectstest.CounterOn(g, rock, "charge"); got != 1 {
		t.Errorf("charge counters = %d, want 1", got)
	}
}

func TestS82OldC019RazormaneMasticoreUpkeepDiscardKeepsItAndDecliningSacrificesIt(t *testing.T) {
	for _, tc := range []struct {
		name          string
		hand          int
		discard, kept bool
	}{{"discard", 1, true, true}, {"decline", 1, false, false}, {"empty hand", 0, false, false}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		g.WithWriteLock(func() { me.Hand.Cards = nil })
		var card uuid.UUID
		if tc.hand > 0 {
			card = effectstest.B13HandCard(me, "Spare", "Sorcery", "")
		}
		mast := effectstest.B12Push(g, me.ID, "Razormane Masticore", "Artifact Creature — Masticore", c019Masticore, 5, 5)
		if !effectstest.HasEffectiveKeyword(t, g, mast, "first strike") {
			t.Error("Razormane Masticore lost first strike")
		}
		effectstest.AdvanceToUpkeepOf(t, g, 0)
		effectstest.PassPriorityAroundTable(t, g)
		if tc.hand > 0 {
			if tc.discard {
				effectstest.AnswerDiscard(t, g, me.ID, card)
			} else {
				effectstest.AnswerDiscard(t, g, me.ID)
			}
			effectstest.PassPriorityAroundTable(t, g)
		}
		if got := g.Battlefield.Contains(mast); got != tc.kept {
			t.Errorf("%s: the Masticore on the battlefield = %v, want %v", tc.name, got, tc.kept)
		}
	}
}

func c019MasticoreDrawStep(t *testing.T) (*game.Game, *game.Player, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	spare := effectstest.B13HandCard(me, "Spare", "Sorcery", "")
	effectstest.B12Push(g, me.ID, "Razormane Masticore", "Artifact Creature — Masticore", c019Masticore, 5, 5)
	big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Giant", 4, 4)
	small := effectstest.B12Creature(g, opp.ID, "Small", "Creature — Bear", 2, 3)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, me.ID, spare)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToDrawStepOf(t, g, 0)
	return g, me, big, small, spare
}

func TestS82OldC019RazormaneMasticoreMayDealThreeDamageAtYourDrawStep(t *testing.T) {
	g, me, big, small, _ := c019MasticoreDrawStep(t)
	effectstest.PickCard(t, g, me.ID, small)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(small) {
		t.Error("the 2/3 survived 3 damage")
	}
	if !g.Battlefield.Contains(big) {
		t.Error("the other creature died")
	}
}

func TestS82OldC019RazormaneMasticoreDrawStepDamageIsOptional(t *testing.T) {
	g, me, _, small, _ := c019MasticoreDrawStep(t)
	effectstest.PickCard(t, g, me.ID, small)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(small) {
		t.Error("the creature died though the controller declined")
	}
}

func TestS82OldC019RusticClachanEntersTappedUnlessYouRevealAKithkin(t *testing.T) {
	effectstest.S12RevealLandCase(t, "Rustic Clachan", c019Clachan, "Creature — Kithkin Soldier", "Creature — Giant")
}

func TestS82OldC019RusticClachanReinforcesFromTheHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	card := effectstest.B13HandCard(me, "Rustic Clachan", "Land", c019Clachan)
	effectstest.ApaMana(me, "W", "C")
	effectstest.ApaActivate(t, g, me, card, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(bear)})
	if got := effectstest.CountersOn(g, bear, game.CounterPlusOne); got != 1 {
		t.Errorf("%d +1/+1 counters, want 1", got)
	}
	if effectstest.B12ZoneOf(g, card) != game.ZoneGraveyard {
		t.Error("the card was not discarded to pay for reinforce")
	}
}

func TestS82OldC019SaltblastDestroysANonwhitePermanentOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	green := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Green", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Colors: []string{"G"}})
	white := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "White", TypeLine: "Creature — Soldier", Power: 2, Toughness: 2, Colors: []string{"W"}})
	rock := effectstest.B12Permanent(g, me.ID, "Rock", "Artifact")
	effectstest.AdvanceToMain(t, g)
	spell := effectstest.HandCardFull(me, "Saltblast", "Sorcery", "", c019Saltblast, nil)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(white)}); err == nil {
		t.Fatal("Saltblast targeted a white permanent")
	}
	effectstest.CastCatalogSpell(t, g, "Saltblast", "Sorcery", c019Saltblast, effectstest.CardTarget(green))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(green) {
		t.Error("the green creature survived")
	}
	if !g.Battlefield.Contains(white) {
		t.Error("the white creature died")
	}
	effectstest.CastCatalogSpell(t, g, "Saltblast", "Sorcery", c019Saltblast, effectstest.CardTarget(rock))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rock) {
		t.Error("a colorless artifact is nonwhite and should have been destroyed")
	}
}
