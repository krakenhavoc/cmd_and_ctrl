package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b866_test.go: Legends, batch 866 (#5639). Each test plays the real
// catalog entry through the real activation and resolution paths.

const (
	o866Horror   = "b2e1a1c4-9147-4dfc-b202-c3d3f9c2d3dc"
	o866Hyperion = "bafad165-c2aa-45d1-8f99-05e752450dfd"
	o866Sentinel = "c30e8efb-d097-4388-8d5c-1037ccc29fba"
	o866Radjan   = "c9ffce6c-a113-4c9d-9148-5ace68f68793"
	o866Master   = "cdf89ad2-ce08-4708-88c2-8acdc861526d"
	o866Quarum   = "ce5e52c9-4cb1-42aa-8403-bcd143d68704"
	o866Angus    = "d5e6ac6b-5786-4d98-8037-0867e365fc93"
	o866Gwendlyn = "de44e7c8-01f9-44f9-9716-9e8a5b82b1ff"
	o866Petra    = "f1ae89ff-b23b-44b2-a30c-6f2ae3216189"
	o866Kei      = "f3229980-994e-4492-be98-267b781614c1"
)

func TestS82OldB866CardsAreRegisteredComplete(t *testing.T) {
	for oracle, name := range map[string]string{
		o866Horror: "Horror of Horrors", o866Hyperion: "Hyperion Blacksmith", o866Sentinel: "Sentinel",
		o866Radjan: "Radjan Spirit", o866Master: "Master of the Hunt", o866Quarum: "Quarum Trench Gnomes",
		o866Angus: "Angus Mackenzie", o866Gwendlyn: "Gwendlyn Di Corci", o866Petra: "Petra Sphinx",
		o866Kei: "Kei Takahashi",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func o866Activate(g *game.Game, who *game.Player, id uuid.UUID, params game.ActivateAbilityParams) error {
	params.Strict = true
	return g.ActivateCatalogAbility(who.ID, id, 0, params)
}

func TestS82OldB866HorrorOfHorrorsSacrificesASwampToRegenerateABlackCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1]
	horror := effectstest.PushCatalogPermanent(g, me.ID, "Horror of Horrors", "Enchantment", o866Horror, false)
	black := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Black Bear", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Colors: []string{"B"}, Owner: me.ID, Controller: me.ID})
	green := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Green Bear", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Colors: []string{"G"}, Owner: me.ID, Controller: me.ID})
	src := effectstest.B12Creature(g, opp.ID, "Source", "Creature — Ogre", 5, 5)
	plains := effectstest.SeedLand(g, me.ID, "Plains", "Basic Land — Plains", "")
	swamp := effectstest.SeedLand(g, me.ID, "Swamp", "Basic Land — Swamp", "")
	if err := o866Activate(g, me, horror, game.ActivateAbilityParams{Targets: effectstest.CardRefs(green), SacrificeIDs: []uuid.UUID{swamp}}); err == nil {
		t.Fatal("a non-black creature was a legal target")
	}
	if err := o866Activate(g, me, horror, game.ActivateAbilityParams{Targets: effectstest.CardRefs(black), SacrificeIDs: []uuid.UUID{plains}}); err == nil {
		t.Fatal("a Plains paid the cost")
	}
	effectstest.ApaActivate(t, g, me, horror, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(black), SacrificeIDs: []uuid.UUID{swamp}})
	if g.Battlefield.Contains(swamp) {
		t.Error("the Swamp was not sacrificed")
	}
	effectstest.Cmdr2B08Damage(g, src, black, 5)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if _, ok := effectstest.BattlefieldCard(g, black); !ok {
		t.Error("the regenerated black creature died")
	}
	if !effectstest.B13Tapped(t, g, black) {
		t.Error("a regenerated creature is tapped")
	}
}

func TestS82OldB866HyperionBlacksmithTapsOrUntapsAnOpponentsArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1]
	smith := effectstest.B12Push(g, me.ID, "Hyperion Blacksmith", "Creature — Human Artificer", o866Hyperion, 2, 2)
	theirs := effectstest.B12Push(g, opp.ID, "Their Rock", "Artifact", "", 0, 0)
	mine := effectstest.B12Push(g, me.ID, "My Rock", "Artifact", "", 0, 0)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	for _, bad := range []uuid.UUID{mine, bear} {
		if err := o866Activate(g, me, smith, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bad)}); err == nil {
			t.Fatal("a target that is not an artifact an opponent controls was accepted")
		}
	}
	effectstest.ApaActivate(t, g, me, smith, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(theirs)})
	effectstest.AnswerOptionPick(t, g, me.ID, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if tapped, _ := effectstest.BattlefieldCardTapped(g, theirs); !tapped {
		t.Fatal("the artifact was not tapped")
	}
	effectstest.UntapForTest(g, smith)
	effectstest.ApaActivate(t, g, me, smith, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(theirs)})
	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if tapped, _ := effectstest.BattlefieldCardTapped(g, theirs); tapped {
		t.Error("the artifact was not untapped")
	}
}

func TestS82OldB866SentinelTakesOnePlusTheBlockersPowerAsItsBaseToughnessForGood(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	sentinel := effectstest.B12Push(g, opp.ID, "Sentinel", "Artifact Creature — Shapeshifter", o866Sentinel, 1, 1)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Ogre", 4, 4)
	bystander := effectstest.B12Creature(g, me.ID, "Bystander", "Creature — Ogre", 6, 6)
	effectstest.CrtBlock(g, sentinel, attacker, opp.ID)
	if err := effectstest.CrtActivateRaw(t, g, opp.ID, sentinel, 0, effectstest.LtCardTarget(bystander)); err == nil {
		t.Fatal("a creature not in combat with the Sentinel was accepted")
	}
	if err := effectstest.CrtActivateRaw(t, g, opp.ID, sentinel, 0, effectstest.LtCardTarget(attacker)); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, sentinel); p != 1 || tough != 5 {
		t.Errorf("Sentinel is %d/%d, want 1/5", p, tough)
	}
	// Indefinite: it outlasts the turn.
	effectstest.AdvanceToNextSeatsTurn(t, g)
	if _, tough := effectstest.PtOf(t, g, sentinel); tough != 5 {
		t.Errorf("next turn Sentinel toughness %d, want 5", tough)
	}
}

func TestS82OldB866RadjanSpiritTakesFlyingFromATargetCreatureUntilEndOfTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1]
	spirit := effectstest.B12Push(g, me.ID, "Radjan Spirit", "Creature — Spirit", o866Radjan, 3, 2)
	flyer := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Flyer", TypeLine: "Creature — Bird",
		Power: 1, Toughness: 1, Keywords: []string{"flying"}, Owner: opp.ID, Controller: opp.ID})
	if !effectstest.HasEffectiveKeyword(t, g, flyer, "flying") {
		t.Fatal("setup: the flyer does not fly")
	}
	effectstest.ApaActivate(t, g, me, spirit, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(flyer)})
	if effectstest.HasEffectiveKeyword(t, g, flyer, "flying") {
		t.Error("the creature still has flying")
	}
	effectstest.AdvanceToNextSeatsTurn(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, flyer, "flying") {
		t.Error("flying did not come back at end of turn")
	}
}

func TestS82OldB866MasterOfTheHuntMakesBandingWolvesOfTheHunt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	master := effectstest.B12Push(g, me.ID, "Master of the Hunt", "Creature — Human", o866Master, 2, 2)
	effectstest.FloatForTest(g, me, "CCGG")
	effectstest.ApaActivate(t, g, me, master, 0, game.ActivateAbilityParams{})
	var wolf uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Wolves of the Hunt" {
				wolf = c.InstanceID
			}
		}
	})
	if wolf == uuid.Nil {
		t.Fatal("no Wolves of the Hunt token")
	}
	c := effectstest.LayeredCard(t, g, wolf)
	if !c.IsToken() || c.Power != 1 || c.Toughness != 1 || !c.HasSubtype("Wolf") || len(c.Colors) != 1 || c.Colors[0] != "G" {
		t.Errorf("token is %+v, want a 1/1 green Wolf token", c)
	}
	if !effectstest.HasEffectiveKeyword(t, g, wolf, game.BandsWithOtherNamed("Wolves of the Hunt")) {
		t.Error("the token lacks \"bands with other creatures named Wolves of the Hunt\"")
	}
	effectstest.FloatForTest(g, me, "CC")
	if err := o866Activate(g, me, master, game.ActivateAbilityParams{}); err == nil {
		t.Error("activated without {G}{G}")
	}
}

func TestS82OldB866QuarumTrenchGnomesMakeOnePlainsColorlessForGood(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	gnomes := effectstest.B12Push(g, me.ID, "Quarum Trench Gnomes", "Creature — Gnome", o866Quarum, 1, 1)
	plains := effectstest.Basics(g, me, "Plains", 2)
	swamp := effectstest.Basics(g, me, "Swamp", 1)[0]
	if err := o866Activate(g, me, gnomes, game.ActivateAbilityParams{Targets: effectstest.CardRefs(swamp)}); err == nil {
		t.Fatal("a Swamp was a legal target")
	}
	effectstest.ApaActivate(t, g, me, gnomes, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(plains[0])})
	for _, tc := range []struct {
		name string
		land uuid.UUID
		want string
	}{
		{"the chosen Plains", plains[0], "C"},
		{"another Plains", plains[1], "W"},
		{"a Swamp", swamp, "B"},
	} {
		me.ManaPool = game.ManaPool{}
		if err := g.ActivateManaAbility(me.ID, tc.land, 0, game.ManaAbilityParams{}); err != nil {
			t.Fatalf("%s: tap for mana: %v", tc.name, err)
		}
		got := effectstest.PoolColors(me)
		if len(got) != 1 || got[0] != tc.want {
			t.Errorf("%s made %v, want %s", tc.name, got, tc.want)
		}
	}
	// Indefinite: it outlasts the turn.
	effectstest.AdvanceToNextSeatsTurn(t, g)
	effectstest.UntapForTest(g, plains[0])
	me.ManaPool = game.ManaPool{}
	if err := g.ActivateManaAbility(me.ID, plains[0], 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("later tap: %v", err)
	}
	if got := effectstest.PoolColors(me); len(got) != 1 || got[0] != "C" {
		t.Errorf("a later turn the Plains made %v, want C", got)
	}
}

func TestS82OldB866AngusMackenzieFogsCombatDamageOnlyBeforeTheDamageStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := effectstest.SeatsForCombat(g)
	angus := effectstest.B12Push(g, them.ID, "Angus Mackenzie", "Legendary Creature — Human Cleric", o866Angus, 2, 2)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Ogre", 3, 3)
	effectstest.AttackIntoBlocks(t, g, them.ID, attacker)
	life := them.Life
	effectstest.FloatForTest(g, them, "GW")
	if err := o866Activate(g, them, angus, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("activated without {U}")
	}
	them.ManaPool = game.ManaPool{}
	effectstest.FloatForTest(g, them, "GWU")
	effectstest.ApaActivate(t, g, them, angus, 0, game.ActivateAbilityParams{})
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	if them.Life != life {
		t.Errorf("life %d → %d, want no combat damage", life, them.Life)
	}
}

func TestS82OldB866AngusMackenzieCannotActivateOnceCombatDamageBegins(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := effectstest.SeatsForCombat(g)
	angus := effectstest.B12Push(g, them.ID, "Angus Mackenzie", "Legendary Creature — Human Cleric", o866Angus, 2, 2)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Ogre", 3, 3)
	effectstest.AttackIntoBlocks(t, g, them.ID, attacker)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.FloatForTest(g, them, "GWU")
	if err := o866Activate(g, them, angus, game.ActivateAbilityParams{}); err == nil {
		t.Error("activated in the combat damage step")
	}
}

func TestS82OldB866GwendlynDiCorciDiscardsAtRandomOnlyOnYourTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1]
	theirs := effectstest.B12Push(g, opp.ID, "Gwendlyn Di Corci", "Legendary Creature — Human Rogue", o866Gwendlyn, 3, 5)
	if err := o866Activate(g, opp, theirs, game.ActivateAbilityParams{Targets: effectstest.PlayerRefs(me.ID)}); err == nil {
		t.Fatal("activated during another player's turn")
	}
	mine := effectstest.B12Push(g, me.ID, "Gwendlyn Di Corci", "Legendary Creature — Human Rogue", o866Gwendlyn, 3, 5)
	opp.Hand.Cards = nil
	a := effectstest.PushHandCardOfType(opp, "Card A", "Sorcery")
	b := effectstest.PushHandCardOfType(opp, "Card B", "Sorcery")
	effectstest.ApaActivate(t, g, me, mine, 0, game.ActivateAbilityParams{Targets: effectstest.PlayerRefs(opp.ID)})
	if len(opp.Hand.Cards) != 1 || len(opp.Graveyard.Cards) != 1 {
		t.Fatalf("hand %d, graveyard %d, want one card discarded", len(opp.Hand.Cards), len(opp.Graveyard.Cards))
	}
	if !opp.Graveyard.Contains(a) && !opp.Graveyard.Contains(b) {
		t.Error("the discarded card is neither of the two")
	}
}

func o866PetraSphinx(t *testing.T, g *game.Game, top string) (*game.Player, uuid.UUID) {
	t.Helper()
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	sphinx := effectstest.B12Push(g, me.ID, "Petra Sphinx", "Creature — Sphinx", o866Petra, 3, 4)
	opp.Library.Cards = nil
	for i := 0; i < 3; i++ {
		opp.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Basic Land — Forest", Owner: opp.ID, Controller: opp.ID})
	}
	topID := uuid.New()
	opp.Library.PushTop(game.Card{InstanceID: topID, Name: top, TypeLine: "Instant", Owner: opp.ID, Controller: opp.ID})
	effectstest.ApaActivate(t, g, me, sphinx, 0, game.ActivateAbilityParams{Targets: effectstest.PlayerRefs(opp.ID)})
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceCardName {
			if c.Chooser != opp.ID {
				t.Fatalf("the name prompt asks %v, want the target player %v", c.Chooser, opp.ID)
			}
			return opp, topID
		}
	}
	t.Fatal("no card-name prompt")
	return nil, uuid.Nil
}

func o866Name(t *testing.T, g *game.Game, chooser uuid.UUID, name string) {
	t.Helper()
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceCardName && c.Chooser == chooser {
			if err := g.ResolveCardNameChoice(c.ID, chooser, name); err != nil {
				t.Fatalf("name: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			return
		}
	}
	t.Fatal("no card-name prompt")
}

func TestS82OldB866PetraSphinxRightGuessPutsTheCardIntoTheirHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp, top := o866PetraSphinx(t, g, "Counterspell")
	life := opp.Life
	o866Name(t, g, opp.ID, "counterspell")
	if z, _ := effectstest.CardWhere(g, opp, top); z != "hand" {
		t.Errorf("a right guess: the card is in %s, want the hand", z)
	}
	if opp.Life != life {
		t.Errorf("a right guess cost %d life", life-opp.Life)
	}
}

func TestS82OldB866PetraSphinxWrongGuessPutsTheCardIntoTheirGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp, top := o866PetraSphinx(t, g, "Counterspell")
	life := opp.Life
	o866Name(t, g, opp.ID, "Opt")
	if z, _ := effectstest.CardWhere(g, opp, top); z != "graveyard" {
		t.Errorf("a wrong guess: the card is in %s, want the graveyard", z)
	}
	if opp.Life != life {
		t.Errorf("a wrong guess cost %d life, want none", life-opp.Life)
	}
}

func TestS82OldB866KeiTakahashiPreventsTheNextTwoDamageToATargetCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1]
	kei := effectstest.B12Push(g, me.ID, "Kei Takahashi", "Legendary Creature — Human Cleric", o866Kei, 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 5)
	src := effectstest.B12Creature(g, opp.ID, "Source", "Creature — Ogre", 5, 5)
	effectstest.ApaActivate(t, g, me, kei, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)})
	effectstest.Cmdr2B08Damage(g, src, bear, 3)
	if got := effectstest.LayeredCard(t, g, bear).DamageMarked; got != 1 {
		t.Errorf("damage on the creature = %d, want 1 (3 minus the 2 prevented)", got)
	}
	effectstest.Cmdr2B08Damage(g, src, bear, 2)
	if got := effectstest.LayeredCard(t, g, bear).DamageMarked; got != 3 {
		t.Errorf("damage on the creature = %d, want 3 (the shield was used up)", got)
	}
}
