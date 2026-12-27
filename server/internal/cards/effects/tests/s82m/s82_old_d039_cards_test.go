package testss82m

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d039_cards_test.go — Onslaught, gap batch d039 (#5610, S82). Every
// test plays the real catalog entry through the engine.

const (
	d039AphettoDredging = "6cb8c627-6b2f-48a7-b2d9-8772defea560"
	d039Aurification    = "3d98a656-1737-486f-9b25-449b7c871d1f"
	d039AvenSoulgazer   = "e7ac8c1d-d298-4d57-8e0e-c60c7e61b247"
	d039Biorhythm       = "447de961-106c-4189-83ce-ca63d487e1cd"
	d039BirchloreRanger = "667c5676-7a18-4fa9-b965-b26797538e23"
	d039Blackmail       = "2dc6da5d-c4d1-4f2c-8f46-11a935bc0044"
	d039BloodlineShaman = "a9c2bf1b-2d5e-42c5-bc76-8429aaae161c"
	d039CommandoRaid    = "3bd57758-00a6-4d49-b1fc-b14f8203da0b"
	d039Willbender      = "0aae277e-e58e-4115-b5fd-0459451e17ec"
)

func TestD039EveryCardIsRegisteredFull(t *testing.T) {
	for name, oracle := range map[string]string{
		"Aphetto Dredging": d039AphettoDredging, "Aurification": d039Aurification,
		"Aven Soulgazer": d039AvenSoulgazer, "Biorhythm": d039Biorhythm,
		"Birchlore Rangers": d039BirchloreRanger, "Blackmail": d039Blackmail,
		"Bloodline Shaman": d039BloodlineShaman, "Commando Raid": d039CommandoRaid,
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered as %q, %v, caveats %v; want its name, Full and none", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestD039BirchloreRangersMorphIsG(t *testing.T) {
	ac := game.AlternativeCostByKey(d039BirchloreRanger, "morph")
	if ac == nil || ac.FaceDown == nil || ac.ManaCost != effects.MorphCastCost || ac.FaceDown.FaceUpCost != "{G}" {
		t.Errorf("Birchlore Rangers has the wrong morph cost: %+v", ac)
	}
}

func TestD039AphettoDredgingReturnsUpToThreeOfTheNamedType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	var elves []uuid.UUID
	for _, n := range []string{"Elf A", "Elf B", "Elf C"} {
		elves = append(elves, effectstest.GraveCard(me, n, "Creature — Elf"))
	}
	goblin := effectstest.GraveCard(me, "Goblin", "Creature — Goblin")
	id := effectstest.HandCardFull(me, "Aphetto Dredging", "Sorcery", "{3}{B}", d039AphettoDredging, []string{"B"})
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPoolColored(me, "B", 4)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, ChosenCreatureType: "Elf",
		Targets: effectstest.CardTargets(elves[0], goblin)}); err == nil {
		t.Fatal("a Goblin was accepted as a target of the type Elf")
	}
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, ChosenCreatureType: "Elf",
		Targets: effectstest.CardTargets(elves[0], elves[1], elves[2])}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, e := range elves {
		if !me.Hand.Contains(e) {
			t.Error("an Elf did not return to the hand")
		}
	}
	if me.Hand.Contains(goblin) {
		t.Error("the Goblin returned")
	}
}

func TestD039AurificationMakesDamagingCreaturesWallsUntilItLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	aur := effectstest.PushCatalogPermanent(g, me.ID, "Aurification", "Enchantment", d039Aurification, false)
	attacker := effectstest.B12Creature(g, opp.ID, "Attacker", "Creature — Goblin", 2, 2)
	effectstest.DealCombatDamageToPlayer(g, attacker, me.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, attacker, "gold"); got != 1 {
		t.Fatalf("%d gold counters, want 1", got)
	}
	c := effectstest.LayeredCard(t, g, attacker)
	if !c.HasSubtypeWord("Wall") || !c.HasSubtypeWord("Goblin") {
		t.Errorf("type line %q, want Goblin and Wall", c.TypeLine)
	}
	if !effectstest.HasEffectiveKeyword(t, g, attacker, "defender") {
		t.Error("the creature with a gold counter lacks defender")
	}
	other := effectstest.B12Creature(g, opp.ID, "Bystander", "Creature — Bear", 2, 2)
	if effectstest.HasEffectiveKeyword(t, g, other, "defender") {
		t.Error("a creature with no counter has defender")
	}
	effectstest.P1Destroy(t, g, aur)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, attacker, "gold"); got != 0 {
		t.Errorf("%d gold counters after Aurification left, want 0", got)
	}
	if effectstest.HasEffectiveKeyword(t, g, attacker, "defender") {
		t.Error("the creature still has defender")
	}
}

func TestD039AvenSoulgazerLooksAtAFaceDownCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	gazer := effectstest.B12Push(g, me.ID, "Aven Soulgazer", "Creature — Bird Cleric", d039AvenSoulgazer, 3, 3)
	down := effectstest.MorphCardOnBattlefield(g, opp.ID, "Willbender", d039Willbender)
	g.WithWriteLock(func() { g.TurnFaceDownForEffect(down, opp.ID, down) })
	face := effectstest.B12Creature(g, opp.ID, "Face Up", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatMana(t, g, me, "{W}{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, gazer, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(face)}); err == nil {
		t.Fatal("a face-up creature was a legal target")
	}
	if err := g.ActivateCatalogAbility(me.ID, gazer, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(down)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestD039BiorhythmSetsEveryLifeToTheirCreatureCount(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	third := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	effectstest.B12Creature(g, me.ID, "Mine One", "Creature — Bear", 1, 1)
	effectstest.B12Creature(g, me.ID, "Mine Two", "Creature — Bear", 1, 1)
	for i := 0; i < 5; i++ {
		effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 1, 1)
	}
	effectstest.CastCatalogSpell(t, g, "Biorhythm", "Sorcery", d039Biorhythm, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != 2 || opp.Life != 5 {
		t.Errorf("life %d and %d, want 2 and 5", me.Life, opp.Life)
	}
	if third.Life != 0 && !third.Eliminated {
		t.Errorf("a player with no creatures is at %d life", third.Life)
	}
}

// CR 810.9d: at a Two-Headed Giant table Biorhythm's team chooses the one
// member it sets. Team 1's members control 2 and 5 creatures, so its
// primary player is asked and picks 2; team 2's both control one, so it is
// set to 1 without a question.
func TestD039BiorhythmTwoHeadedGiantTeamChoosesItsMember(t *testing.T) {
	g := game.NewGame()
	for i := 0; i < 4; i++ {
		deck := make([]game.Card, 20)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	s := g.Seats
	for i, n := range []int{2, 5, 1, 1} {
		for j := 0; j < n; j++ {
			effectstest.B12Creature(g, s[i].ID, "Bear", "Creature — Bear", 1, 1)
		}
	}
	effectstest.CastCatalogSpell(t, g, "Biorhythm", "Sorcery", d039Biorhythm, nil)
	effectstest.PassPriorityAroundTable(t, g)
	var ask *game.PendingChoice
	for _, c := range g.PendingChoices {
		if c.Kind == game.PendingChoiceOptionPick {
			ask = c
		}
	}
	if ask == nil || ask.Chooser != s[0].ID || len(ask.PickOptions) != 2 {
		t.Fatalf("no CR 810.9d prompt to team 1's primary player: %+v", ask)
	}
	idx := -1
	for i, o := range ask.PickOptions {
		if o.Player == s[0].ID {
			idx = i
		}
	}
	if err := g.ResolveOptionPick(ask.ID, s[0].ID, idx); err != nil {
		t.Fatalf("answer: %v", err)
	}
	for i, want := range []int{2, 2, 1, 1} {
		if s[i].Life != want {
			t.Errorf("seat %d at %d life, want %d", i, s[i].Life, want)
		}
	}
}

func TestD039BirchloreRangersTapTwoElvesForAnyColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	rangers := effectstest.B12Push(g, me.ID, "Birchlore Rangers", "Creature — Elf Druid Ranger", d039BirchloreRanger, 1, 1)
	elf := effectstest.B12Creature(g, me.ID, "An Elf", "Creature — Elf", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "A Bear", "Creature — Bear", 2, 2)
	if err := g.ActivateManaAbility(me.ID, rangers, 0, game.ManaAbilityParams{TapIDs: []uuid.UUID{elf, bear}}); err == nil {
		t.Fatal("a Bear paid the Elf cost")
	}
	effectstest.AssertTapped(t, g, false, elf, bear, rangers)
	effectstest.ActivateManaFor(t, g, me.ID, rangers, 0, game.ManaAbilityParams{TapIDs: []uuid.UUID{elf, rangers}})
	effectstest.ResolveManaPickAnyColor(t, g, me.ID)
	effectstest.AssertTapped(t, g, true, elf, rangers)
	if me.ManaPool.Total() != 1 {
		t.Errorf("mana pool = %v, want one mana", me.ManaPool)
	}
}

func TestD039BlackmailRevealsThreeAndDiscardsTheChosenOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	opp.Hand.Cards = nil
	var hand []uuid.UUID
	for _, name := range []string{"A", "B", "C", "D", "E"} {
		hand = append(hand, effectstest.HandCardForTest(opp, name, "Sorcery", ""))
	}
	effectstest.CastAt(t, g, "Blackmail", "Sorcery", d039Blackmail, effectstest.PbPlayer(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	ask := effectstest.ChooseCardsChoiceFor(g, opp.ID)
	if ask == nil || ask.ChooseMin != 3 || ask.ChooseMax != 3 {
		t.Fatalf("the player reveals exactly three cards, got %+v", ask)
	}
	effectstest.AnswerChooseCards(t, g, opp.ID, hand[0], hand[1], hand[2])
	rp := effectstest.RevealPickFor(g, me.ID)
	if rp == nil || len(rp.ChooseCards) != 3 {
		t.Fatalf("want three revealed cards to choose from, got %+v", rp)
	}
	if err := g.ResolveRevealPick(rp.ID, me.ID, []uuid.UUID{hand[2]}); err != nil {
		t.Fatalf("ResolveRevealPick: %v", err)
	}
	if !opp.Graveyard.Contains(hand[2]) || opp.Hand.Size() != 4 {
		t.Errorf("the chosen card was not discarded (hand %d)", opp.Hand.Size())
	}
}

func TestD039BloodlineShamanTakesAMatchingCreatureElseMillsIt(t *testing.T) {
	for _, tc := range []struct {
		name, topType string
		toHand        bool
	}{{"match", "Creature — Elf Warrior", true}, {"wrong type", "Creature — Goblin", false}, {"not a creature", "Sorcery", false}} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			shaman := effectstest.B12Push(g, me.ID, "Bloodline Shaman", "Creature — Elf Wizard Shaman", d039BloodlineShaman, 1, 1)
			effectstest.Unsick(g, shaman)
			top := effectstest.SeedLibraryTop(me, "Top Card", tc.topType, "")
			effectstest.AdvanceToMain(t, g)
			if err := g.ActivateCatalogAbility(me.ID, shaman, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
				t.Fatalf("activate: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.AnswerCreatureType(t, g, me.ID, "Elf")
			effectstest.PassPriorityAroundTable(t, g)
			if tc.toHand && !me.Hand.Contains(top) {
				t.Error("the matching creature card did not go to the hand")
			}
			if !tc.toHand && !me.Graveyard.Contains(top) {
				t.Error("the card did not go to the graveyard")
			}
		})
	}
}

func TestD039CommandoRaidGrantsADamageTriggerForTheTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	raider := effectstest.B12Creature(g, me.ID, "Raider", "Creature — Goblin", 3, 3)
	plain := effectstest.B12Creature(g, me.ID, "Plain", "Creature — Goblin", 3, 3)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 3)
	bystander := effectstest.B12Creature(g, g.Seats[2].ID, "Bystander", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Commando Raid", "Instant", d039CommandoRaid, effectstest.CardRefs(raider))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.DealCombatDamageToPlayer(g, plain, opp.ID, 3)
	if effectstest.LatestPickTarget(g, me.ID) != nil {
		t.Fatal("a creature without the grant triggered")
	}
	effectstest.DealCombatDamageToPlayer(g, raider, opp.ID, 3)
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("no target prompt for the granted trigger")
	}
	if effectstest.HasID(p.PickTargetCards, bystander) {
		t.Error("a creature another player controls was offered")
	}
	effectstest.PickCard(t, g, me.ID, victim)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(victim) {
		t.Error("the 2/3 survived 3 damage")
	}
}
