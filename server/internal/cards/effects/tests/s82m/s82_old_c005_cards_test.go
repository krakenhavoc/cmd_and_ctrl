package testss82m

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	c005Upheaval  = "7cafc972-a6f5-4cac-a3d3-8a3ae36ffb1e"
	c005Wellwish  = "c3b1b7bd-cff8-4275-b6d3-868f4e4b2cc0"
	c005Gnomes    = "00ad27a1-9162-408d-ac75-970e45d7e06c"
	c005Wheel     = "a7c6f07c-3cc3-4271-bbc7-9f7d5bbed3e8"
	c005Braids    = "d85aa59b-c6aa-4b2f-885c-59d6e5e6e8b9"
	c005Renewal   = "6a6e0f0b-af11-40a5-b454-0aea2d1b99cf"
	c005Novijen   = "b3b5137d-0225-4dba-9231-d235ab0f137c"
	c005WarsToll  = "ba4e4afb-24bb-47de-aba8-89d21b11d45c"
	c005WardSlivr = "7c259e83-1d85-4267-a2e6-1a0fbacae3fe"
	c005Ignus     = "eca27964-accc-46cc-8aff-a06183e61e9c"
)

func TestC005CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		c005Upheaval: "Upheaval", c005Wellwish: "Wellwisher", c005Gnomes: "Patchwork Gnomes",
		c005Wheel: "Wheel and Deal", c005Braids: "Braids, Cabal Minion", c005Renewal: "Nissa's Renewal",
		c005Novijen: "Novijen, Heart of Progress", c005WarsToll: "War's Toll", c005WardSlivr: "Ward Sliver", c005Ignus: "Grinning Ignus",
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
}

func TestC005UpheavalReturnsEveryPermanentAndTokensVanish(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	land := effectstest.B12Permanent(g, opp.ID, "Island", "Basic Land — Island")
	rock := effectstest.B12Permanent(g, opp.ID, "Rock", "Artifact")
	tok := effectstest.PushToken(g, me.ID, game.Card{Name: "Goblin", TypeLine: "Token Creature — Goblin", Power: 1, Toughness: 1})
	effectstest.CastCatalogSpell(t, g, "Upheaval", "Sorcery", c005Upheaval, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(mine) || !opp.Hand.Contains(land) || !opp.Hand.Contains(rock) {
		t.Error("a permanent did not return to its owner's hand")
	}
	if g.Battlefield.Contains(tok) || me.Hand.Contains(tok) {
		t.Error("the token stayed")
	}
}

func TestC005WellwisherGainsOneLifePerElfOnTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	w := effectstest.B12Push(g, me.ID, "Wellwisher", "Creature — Elf", c005Wellwish, 1, 1)
	effectstest.B12Creature(g, opp.ID, "Their Elf", "Creature — Elf Druid", 1, 1)
	effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	before := me.Life
	effectstest.P7Activate(t, g, me, w, 0, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != before+2 {
		t.Errorf("life %d, want %d (two Elves)", me.Life, before+2)
	}
}

func TestC005WellwisherNeedsToTap(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	w := effectstest.B12Push(g, me.ID, "Wellwisher", "Creature — Elf", c005Wellwish, 1, 1)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, w).Tapped = true })
	if err := g.ActivateCatalogAbility(me.ID, w, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("a tapped Wellwisher paid {T}")
	}
}

func TestC005PatchworkGnomesRegeneratesByDiscarding(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	gnomes := effectstest.B12Push(g, me.ID, "Patchwork Gnomes", "Artifact Creature — Gnome", c005Gnomes, 2, 1)
	if err := g.ActivateCatalogAbility(me.ID, gnomes, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated without a discard")
	}
	card := effectstest.HandSpell(me, "Spare", "Sorcery", "")
	hand := me.Hand.Size()
	if err := g.ActivateCatalogAbility(me.ID, gnomes, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{card}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand-1 {
		t.Errorf("hand %d, want %d", me.Hand.Size(), hand-1)
	}
	if g.RegenerationShieldsOn(gnomes) <= 0 {
		t.Error("no regeneration shield")
	}
}

func TestC005WheelAndDealWheelsTheTargetedOpponentsAndDrawsOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, other := g.Seats[0], g.Seats[1], g.Seats[2]
	for i := 0; i < 20; i++ {
		for _, p := range g.Seats {
			p.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Land", Owner: p.ID, Controller: p.ID})
		}
	}
	old := effectstest.HandSpell(opp, "Old", "Sorcery", "")
	otherHand := other.Hand.Size()
	myHand := me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Wheel and Deal", "Instant", c005Wheel, []game.TargetRef{effectstest.PlayerTarget(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Contains(old) || opp.Hand.Size() != 7 {
		t.Errorf("the targeted opponent holds %d cards (old still there: %v), want 7 new ones", opp.Hand.Size(), opp.Hand.Contains(old))
	}
	if other.Hand.Size() != otherHand {
		t.Error("an opponent who was not targeted had their hand wheeled")
	}
	if me.Hand.Size() != myHand+1 {
		t.Errorf("caster's hand %d, want %d (one card drawn)", me.Hand.Size(), myHand+1)
	}
}

func TestC005WheelAndDealWithNoTargetsOnlyDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	old := effectstest.HandSpell(opp, "Old", "Sorcery", "")
	myHand := me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Wheel and Deal", "Instant", c005Wheel, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Hand.Contains(old) {
		t.Error("an untargeted opponent discarded")
	}
	if me.Hand.Size() != myHand+1 {
		t.Errorf("caster's hand %d, want %d (one card drawn)", me.Hand.Size(), myHand+1)
	}
}

func TestC005BraidsMakesEachUpkeepPlayerSacrificeOneOfTheirChoice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Braids, Cabal Minion", "Legendary Creature — Human Minion", c005Braids, 2, 2)
	rock := effectstest.B12Permanent(g, opp.ID, "Rock", "Artifact")
	land := effectstest.B12Permanent(g, opp.ID, "Island", "Basic Land — Island")
	ench := effectstest.B12Permanent(g, opp.ID, "Pacifism", "Enchantment — Aura")
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, opp.ID, rock)
	effectstest.PassPriorityAroundTable(t, g)
	if effects.OnBattlefield(g, rock) || !effects.OnBattlefield(g, land) || !effects.OnBattlefield(g, ench) {
		t.Error("the sacrifice was not exactly the picked artifact")
	}
}

func TestC005BraidsHitsItsOwnControllerToo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	braids := effectstest.B12Push(g, me.ID, "Braids, Cabal Minion", "Legendary Creature — Human Minion", c005Braids, 2, 2)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	// Braids is the only artifact, creature or land they control: the one choice.
	effectstest.AnswerChooseCards(t, g, me.ID, braids)
	effectstest.PassPriorityAroundTable(t, g)
	if effects.OnBattlefield(g, braids) {
		t.Error("the controller kept their only permanent through their own upkeep")
	}
}

func TestC005NissasRenewalFetchesThreeBasicsTappedAndGainsSeven(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	var f []uuid.UUID
	for i := 0; i < 4; i++ {
		id := uuid.New()
		me.Library.PushTop(game.Card{InstanceID: id, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
		f = append(f, id)
	}
	before := me.Life
	effectstest.CastCatalogSpell(t, g, "Nissa's Renewal", "Sorcery", c005Renewal, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt")
	}
	effectstest.BeginSearchIfAsked(t, g, c)
	if err := g.ResolveSearchLibrary(c.ID, me.ID, f); err == nil {
		t.Error("four lands were accepted")
	}
	if err := g.ResolveSearchLibrary(c.ID, me.ID, f[:3]); err != nil {
		t.Fatalf("three basics refused: %v", err)
	}
	for _, id := range f[:3] {
		if !g.Battlefield.Contains(id) || !effectstest.PermanentTapped(g, id) {
			t.Error("a fetched Forest is not on the battlefield tapped")
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != before+7 {
		t.Errorf("life %d, want %d", me.Life, before+7)
	}
}

func TestC005NovijenCountersEveryCreatureThatEnteredThisTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	me, opp = g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	nov := effectstest.B12Push(g, me.ID, "Novijen, Heart of Progress", "Land", c005Novijen, 0, 0)
	old := effectstest.B12Creature(g, me.ID, "Old", "Creature — Bear", 2, 2)
	fresh := effectstest.TrekB31Enter(t, g, me, game.Card{Name: "Fresh", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	theirs := effectstest.TrekB31Enter(t, g, opp, game.Card{Name: "Theirs", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	effectstest.FloatMana(t, g, me, "{G}{U}")
	effectstest.P7Activate(t, g, me, nov, 0, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{fresh, theirs} {
		if effectstest.CountersOn(g, id, game.CounterPlusOne) != 1 {
			t.Errorf("a creature that entered this turn lacks its counter")
		}
	}
	_ = old
}

func TestC005WarsTollTapsAllOfAnOpponentsLandsWhenTheyTapOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "War's Toll", "Enchantment", c005WarsToll, 0, 0)
	a := effectstest.B12Push(g, opp.ID, "Mountain", "Basic Land — Mountain", "", 0, 0)
	b := effectstest.B12Permanent(g, opp.ID, "Island", "Basic Land — Island")
	mine := effectstest.B12Push(g, me.ID, "Mountain", "Basic Land — Mountain", "", 0, 0)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateManaAbility(me.ID, mine, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("my land: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.PermanentTapped(g, b) {
		t.Error("tapping my own land tapped an opponent's")
	}
	if err := g.ActivateManaAbility(opp.ID, a, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("their land: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.PermanentTapped(g, b) {
		t.Error("the opponent's other land stayed untapped")
	}
}

func TestC005WarsTollForcesAnOpponentsWholeTeamToAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "War's Toll", "Enchantment", c005WarsToll, 0, 0)
	a := effectstest.B12Creature(g, opp.ID, "A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, opp.ID, "B", "Creature — Bear", 2, 2)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	effectstest.AdvanceToDeclareAttackersOf(t, g, 1)
	if err := g.DeclareAttacker(a, me.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	// B is required to attack once A does: passing without it is refused.
	if err := g.PassPriority(); !errors.Is(err, game.ErrAttackRequirement) {
		t.Fatalf("pass with one attacker = %v, want an attack-requirement refusal", err)
	}
	if err := g.DeclareAttacker(b, me.ID); err != nil {
		t.Fatalf("DeclareAttacker B: %v", err)
	}
	if err := g.PassPriority(); err != nil {
		t.Fatalf("pass with the whole team attacking: %v", err)
	}
	// Nothing is owed by a creature of the War's Toll controller, nor with no attack at all.
	if g.Battlefield.Contains(mine) && effectstest.FindBattlefieldCardForTest(g, mine).Tapped {
		t.Error("a creature of the controller was dragged into combat")
	}
}

func TestC005WardSliverGivesEverySliverProtectionFromTheChosenColour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ward := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: ward, Name: "Ward Sliver", TypeLine: "Creature — Sliver", OracleID: c005WardSlivr, Power: 2, Toughness: 2, Colors: []string{"W"}, Owner: me.ID, Controller: me.ID})
	theirs := effectstest.B12Creature(g, opp.ID, "Their Sliver", "Creature — Sliver", 1, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, ward, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerColor(t, g, me.ID, "R")
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{ward, theirs} {
		if !effectstest.HasKeywordOf(g, id, "protection from red") {
			t.Error("a Sliver lacks protection from red")
		}
		if effectstest.HasKeywordOf(g, id, "protection from blue") {
			t.Error("protection from a colour that was not chosen")
		}
	}
	if effectstest.HasKeywordOf(g, bear, "protection from red") {
		t.Error("a non-Sliver gained protection")
	}
}

func TestC005GrinningIgnusReturnsToHandForCCRAtSorcerySpeed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	ignus := effectstest.B12Push(g, me.ID, "Grinning Ignus", "Creature — Elemental", c005Ignus, 2, 2)
	if err := g.ActivateManaAbility(me.ID, ignus, 0, game.ManaAbilityParams{}); err == nil {
		t.Fatal("activated without paying {R}")
	}
	if !effects.OnBattlefield(g, ignus) {
		t.Fatal("a failed activation returned the creature")
	}
	effectstest.FloatMana(t, g, me, "{R}")
	if err := g.ActivateManaAbility(me.ID, ignus, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if effects.OnBattlefield(g, ignus) || !me.Hand.Contains(ignus) {
		t.Error("the Ignus was not returned to its owner's hand")
	}
	pool := effectstest.PoolColours(me)
	if pool["R"] != 1 || pool["C"] != 2 {
		t.Errorf("pool %v, want {C}{C}{R}", pool)
	}
	if g.Stack.Size() != 0 {
		t.Error("a mana ability used the stack")
	}
}

func TestC005GrinningIgnusRefusedOutsideSorcerySpeed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	me := g.Seats[g.Turn.ActiveSeat]
	ignus := effectstest.B12Push(g, me.ID, "Grinning Ignus", "Creature — Elemental", c005Ignus, 2, 2)
	effectstest.FloatMana(t, g, me, "{R}")
	if err := g.ActivateManaAbility(me.ID, ignus, 0, game.ManaAbilityParams{}); err == nil {
		t.Fatal("activated in the beginning of combat step")
	}
	if !effects.OnBattlefield(g, ignus) {
		t.Error("a refused activation returned the creature")
	}
}
