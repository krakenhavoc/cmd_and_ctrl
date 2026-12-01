package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	c007Rise       = "4e769107-0f32-4181-9e57-ffebc2228d3a"
	c007Crab       = "8cbac2e8-5755-433b-9f42-7fd5c214aab3"
	c007Blackguard = "b72cedc2-73b3-4e7f-8b58-8db532a69f6e"
	c007Scrabbler  = "b1afaf1c-2311-4fdc-b78c-98bf1892d1de"
	c007Riddle     = "ea480035-9f1b-40c9-a3a5-ce7cd093dfcf"
	c007Assassin   = "370c5e5f-709b-415b-9b65-3f224d6ef1c7"
	c007Baloth     = "ee771e66-72f8-480f-9920-92c68ab93c3b"
	c007Ivy        = "38517711-e570-4337-b269-addcf8bfdd74"
	c007Dryad      = "6d1a1ea3-6d83-4bee-a7fe-0ddd0f3019cf"
	c007Recluse    = "e6c9a699-0468-42f8-aad5-b9d45a3c1d37"
)

func TestC007CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		c007Rise: "Rise from the Grave", c007Crab: "Chromeshell Crab", c007Blackguard: "Oona's Blackguard",
		c007Scrabbler: "Grave Scrabbler", c007Riddle: "Riddle of Lightning", c007Assassin: "Nightshade Assassin",
		c007Baloth: "Ravenous Baloth", c007Ivy: "Ivy Elemental", c007Dryad: "Yavimaya Dryad", c007Recluse: "Gorgon Recluse",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s (%s) is not registered", name, oracle)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
	for oracle, cost := range map[string]string{c007Scrabbler: "{1}{B}", c007Assassin: "{1}{B}", c007Recluse: "{B}{B}"} {
		if spec, _ := effects.Lookup(oracle); spec.Madness != cost {
			t.Errorf("%s has madness %q, want %q", spec.Name, spec.Madness, cost)
		}
	}
}

func c007OnBattlefieldNamed(g *game.Game, name string, controller uuid.UUID) (game.Card, bool) {
	for _, c := range g.Battlefield.Cards {
		if c.Name == name && c.Controller == controller {
			return c, true
		}
	}
	return game.Card{}, false
}

func TestC007RiseFromTheGraveReturnsAnyGraveyardsCreatureUnderYourControlAsABlackZombie(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	corpse := effectstest.PushGraveyardPermanent(opp, "Corpse", "Creature — Elf Druid", "")
	spell := effectstest.PushGraveyardPermanent(opp, "Old Spell", "Sorcery", "")
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Rise from the Grave", "Sorcery", c007Rise, effectstest.CardTarget(spell)); err == nil {
		t.Fatal("targeted a noncreature card")
	}
	effectstest.CastCatalogSpell(t, g, "Rise from the Grave", "Sorcery", c007Rise, effectstest.CardTarget(corpse))
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := c007OnBattlefieldNamed(g, "Corpse", me.ID)
	if !ok {
		t.Fatal("the creature did not enter under my control")
	}
	if lc := effectstest.LayeredCard(t, g, c.InstanceID); !lc.HasSubtype("Zombie") || !lc.HasSubtype("Elf") {
		t.Error("it is not a Zombie in addition to its other types")
	}
	if !effectstest.LayeredCard(t, g, c.InstanceID).HasColor("B") {
		t.Error("it is not black")
	}
}

func TestC007ChromeshellCrabExchangesControlWhenTurnedFaceUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.B12Creature(g, me.ID, "My Mouse", "Creature — Mouse", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 4, 4)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Chromeshell Crab", TypeLine: "Creature — Crab Beast", OracleID: c007Crab, Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{AlternativeCost: "morph"}); err != nil {
		t.Fatalf("cast face down: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { me.ManaPool.AddMana(effectstest.ManaTokens("U", "C", "C", "C", "C")...) })
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	effectstest.CloudDeckPickTargets(t, g, me.ID, mine)
	effectstest.CloudDeckPickTargets(t, g, me.ID, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindBattlefieldCardByID(g, mine); c.Controller != opp.ID {
		t.Errorf("my creature is controlled by %v, want the opponent", c.Controller)
	}
	if c := effectstest.FindBattlefieldCardByID(g, theirs); c.Controller != me.ID {
		t.Errorf("their creature is controlled by %v, want me", c.Controller)
	}
}

func TestC007OonasBlackguardGivesOtherRoguesACounterAsTheyEnter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	guard := effectstest.B12Push(g, me.ID, "Oona's Blackguard", "Creature — Faerie Rogue", c007Blackguard, 1, 1)
	rogue := effectstest.TrekB31Enter(t, g, me, game.Card{Name: "Rogue", TypeLine: "Creature — Human Rogue", Power: 1, Toughness: 1})
	bear := effectstest.TrekB31Enter(t, g, me, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	if n := effectstest.CountersOn(g, rogue, game.CounterPlusOne); n != 1 {
		t.Errorf("a Rogue entered with %d +1/+1 counters, want 1", n)
	}
	if n := effectstest.CountersOn(g, bear, game.CounterPlusOne); n != 0 {
		t.Errorf("a non-Rogue entered with %d counters", n)
	}
	if n := effectstest.CountersOn(g, guard, game.CounterPlusOne); n != 0 {
		t.Errorf("the Blackguard itself has %d counters, want none (\"each other\")", n)
	}
}

func TestC007OonasBlackguardMakesAPlayerDiscardWhenACounteredCreatureConnects(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Oona's Blackguard", "Creature — Faerie Rogue", c007Blackguard, 1, 1)
	counter := effectstest.B12Creature(g, me.ID, "Counter Bear", "Creature — Bear", 2, 2)
	plain := effectstest.B12Creature(g, me.ID, "Plain Bear", "Creature — Bear", 2, 2)
	effectstest.AddCountersForTest(g, counter, game.CounterPlusOne, 1)
	keep := effectstest.HandSpell(opp, "Keep", "Sorcery", "")
	gone := effectstest.HandSpell(opp, "Gone", "Sorcery", "")
	hand := opp.Hand.Size()
	effectstest.AttackWith(t, g, opp.ID, counter, plain)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.DiscardChoiceFor(g, opp.ID) == nil {
		t.Fatal("the damaged player was not asked to discard")
	}
	effectstest.AnswerDiscard(t, g, opp.ID, gone)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Size() != hand-1 || !opp.Hand.Contains(keep) || opp.Hand.Contains(gone) {
		t.Errorf("hand %d, want exactly one card discarded (once, for the creature with the counter)", opp.Hand.Size())
	}
	if effectstest.DiscardChoiceFor(g, opp.ID) != nil {
		t.Error("the creature without a counter also triggered a discard")
	}
}

func TestC007GraveScrabblerReturnsACreatureCardOnlyWhenCastForMadness(t *testing.T) {
	// Hard-cast: nothing.
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	dead := effectstest.PushGraveyardPermanent(opp, "Dead Bear", "Creature — Bear", "")
	effectstest.EnterFromHand(t, g, me.ID, "Grave Scrabbler", "Creature — Zombie", c007Scrabbler)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestPickTarget(g, me.ID) != nil || !opp.Graveyard.Contains(dead) {
		t.Error("a Scrabbler that was not cast for madness triggered")
	}

	// Discarded and cast for {1}{B}: returns a creature card to its owner's hand.
	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	dead = effectstest.PushGraveyardPermanent(opp, "Dead Bear", "Creature — Bear", "")
	scrabbler := effectstest.PushCatalogHandCard(me, "Grave Scrabbler", "Creature — Zombie", c007Scrabbler)
	spare := effectstest.PushCatalogHandCard(me, "Spare", "Sorcery", "")
	effectstest.CastCatalogSpell(t, g, "Faithless Looting", "Sorcery", effectstest.FaithlessLootingOracl, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, scrabbler, spare)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestChoiceOfKind(g, game.PendingChoiceResolutionCast) == nil {
		t.Fatal("the madness cast was not offered")
	}
	// {1}{B}, not the printed {3}{B}.
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{B}{C}"); err != nil {
		t.Fatalf("AddManaForEffect: %v", err)
	}
	if err := g.CastSpell(me.ID, scrabbler, game.CastSpellParams{Strict: true, FromZone: "exile", AlternativeCost: game.AltCostKeyMadness}); err != nil {
		t.Fatalf("the madness cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
		effectstest.PickCard(t, g, me.ID, dead)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Hand.Contains(dead) {
		t.Error("the creature card did not go to its owner's hand")
	}
}

func TestC007RiddleOfLightningDealsTheRevealedCardsManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for i := 0; i < 3; i++ {
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Land", Owner: me.ID, Controller: me.ID})
	}
	me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Four Drop", TypeLine: "Creature — Bear", ManaCost: "{2}{G}{G}", Owner: me.ID, Controller: me.ID})
	before := opp.Life
	effectstest.CastCatalogSpell(t, g, "Riddle of Lightning", "Instant", c007Riddle, []game.TargetRef{effectstest.PlayerTarget(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerScryKeepAll(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != before-4 {
		t.Errorf("life %d, want %d (the revealed card has mana value 4)", opp.Life, before-4)
	}
}

func TestC007NightshadeAssassinShrinksTargetByTheBlackCardsRevealed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Ogre", 4, 4)
	b1 := effectstest.HandCardFull(me, "Black One", "Sorcery", "", "", []string{"B"})
	b2 := effectstest.HandCardFull(me, "Black Two", "Sorcery", "", "", []string{"B"})
	effectstest.HandCardFull(me, "Green One", "Sorcery", "", "", []string{"G"})
	effectstest.EnterFromHand(t, g, me.ID, "Nightshade Assassin", "Creature — Human Assassin", c007Assassin)
	effectstest.PickCard(t, g, me.ID, victim)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, me.ID)
	if pick == nil || len(pick.ChooseCards) != 2 {
		t.Fatalf("pick = %+v, want exactly the two black cards offered", pick)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, b1, b2)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, victim); p != 2 || tough != 2 {
		t.Errorf("the target is %d/%d, want 2/2 (-2/-2)", p, tough)
	}
	if !me.Hand.Contains(b1) || !me.Hand.Contains(b2) {
		t.Error("a revealed card left the hand")
	}
}

func TestC007RavenousBalothSacrificesABeastForFourLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	baloth := effectstest.B12Push(g, me.ID, "Ravenous Baloth", "Creature — Beast", c007Baloth, 4, 4)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, baloth, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{bear}}); err == nil {
		t.Fatal("sacrificed a non-Beast")
	}
	before := me.Life
	effectstest.P7Activate(t, g, me, baloth, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{baloth}})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != before+4 {
		t.Errorf("life %d, want %d", me.Life, before+4)
	}
	if effects.OnBattlefield(g, baloth) {
		t.Error("the Baloth was not sacrificed")
	}
}

func TestC007IvyElementalEntersWithXCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Ivy Elemental", TypeLine: "Creature — Elemental", OracleID: c007Ivy, ManaCost: "{X}{G}", Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() { effectstest.FillPoolColored(me, "G", 4) })
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{XValue: 3}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, id, game.CounterPlusOne); n != 3 {
		t.Errorf("%d +1/+1 counters, want 3", n)
	}
}

func TestC007YavimayaDryadPutsAForestOntoTheBattlefieldTappedUnderTheTargetPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	forest := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: forest, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Island", TypeLine: "Basic Land — Island", Owner: me.ID, Controller: me.ID})
	effectstest.EnterFromHand(t, g, me.ID, "Yavimaya Dryad", "Creature — Dryad", c007Dryad)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt")
	}
	effectstest.BeginSearchIfAsked(t, g, c)
	if err := g.ResolveSearchLibrary(c.ID, me.ID, []uuid.UUID{forest}); err != nil {
		t.Fatalf("the Forest was refused: %v", err)
	}
	f := effectstest.FindBattlefieldCardByID(g, forest)
	if f == nil || f.Controller != opp.ID || !f.Tapped {
		t.Errorf("the Forest is %+v, want a tapped permanent under the target player's control", f)
	}
}

func TestC007GorgonRecluseDestroysANonblackCreatureItFightsAtEndOfCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	rec := effectstest.B12Push(g, me.ID, "Gorgon Recluse", "Creature — Gorgon", c007Recluse, 2, 4)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 1, 9)
	effectstest.Pr7bAttack(t, g, opp.ID, rec)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{bear: rec})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.Pr7bDamageStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) {
		t.Fatal("the creature was destroyed before the end of combat")
	}
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the nonblack blocker survived the end of combat")
	}

	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	rec = effectstest.B12Push(g, me.ID, "Gorgon Recluse", "Creature — Gorgon", c007Recluse, 2, 4)
	black := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Zombie", TypeLine: "Creature — Zombie",
		Power: 1, Toughness: 9, Colors: []string{"B"}, Owner: opp.ID, Controller: opp.ID})
	effectstest.Pr7bAttack(t, g, opp.ID, rec)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{black: rec})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.Pr7bDamageStep(t, g)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(black) {
		t.Error("a black creature was destroyed")
	}
}
