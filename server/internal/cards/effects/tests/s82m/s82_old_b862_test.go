package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b862_test.go — The Dark, "Creatures with keywords, Life gain and
// loss, Removal", batch 862 (#5638). Every test plays the real catalog entry
// through the engine.

const (
	o862Goblins = "3a620d92-ec92-4733-8c05-7fa1b956bab6"
	o862Pikemen = "5556a897-8947-4b78-81ce-a829508a4f11"
	o862Knights = "6d8e1a97-67bf-4260-888c-c10c498b98d8"
	o862Mob     = "967c2c79-7e49-448d-8d30-b2eb08b21d0a"
	o862Stones  = "2cc8c24f-cca8-462c-a5ad-1f8662e69a8a"
	o862Race    = "35a717ea-bd32-4714-b402-de7f15398e52"
	o862Wand    = "3ec1ccd7-4970-4032-be7a-9e76ca6a139e"
	o862Season  = "307813c5-c3a8-46c5-8ed4-3b244dd169dc"
	o862Savaen  = "330e109c-1885-4946-9edc-895408519b3d"
	o862Miracle = "86ddbc56-3318-49cf-be95-78772ef87637"
)

func TestS82OldB862EveryCardIsRegisteredFull(t *testing.T) {
	for _, oracle := range []string{o862Goblins, o862Pikemen, o862Knights, o862Mob, o862Stones, o862Race, o862Wand, o862Season, o862Savaen, o862Miracle} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", oracle)
			continue
		}
		if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: completeness %v with %d caveats, want Full with none", spec.Name, spec.Completeness, len(spec.Caveats))
		}
	}
}

func TestS82OldB862PikemenAndKnightsHaveTheirKeywords(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	pike := effectstest.B12Push(g, me.ID, "Pikemen", "Creature — Human Soldier", o862Pikemen, 1, 1)
	knight := effectstest.B12Push(g, me.ID, "Knights of Thorn", "Creature — Human Knight", o862Knights, 2, 2)
	for _, kw := range []string{"first strike", game.KeywordBanding} {
		if !effectstest.HasEffectiveKeyword(t, g, pike, kw) {
			t.Errorf("Pikemen lacks %s", kw)
		}
	}
	for _, kw := range []string{"protection from red", game.KeywordBanding} {
		if !effectstest.HasEffectiveKeyword(t, g, knight, kw) {
			t.Errorf("Knights of Thorn lacks %s", kw)
		}
	}
}

func TestS82OldB862GoblinsOfTheFlargDieWhenYouControlADwarf(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	gob := effectstest.B12Push(g, me.ID, "Goblins of the Flarg", "Creature — Goblin Warrior", o862Goblins, 1, 1)
	effectstest.B12Creature(g, opp.ID, "Their Dwarf", "Creature — Dwarf", 1, 1)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(gob) {
		t.Fatal("the Goblins were sacrificed for an opponent's Dwarf")
	}
	effectstest.B12Creature(g, me.ID, "My Dwarf", "Creature — Dwarf", 1, 1)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(gob) {
		t.Error("the Goblins stayed while I control a Dwarf")
	}
}

func TestS82OldB862StandingStonesMakeAnyColorForOneManaAndOneLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	stones := effectstest.B12Push(g, me.ID, "Standing Stones", "Artifact", o862Stones, 0, 0)
	spec, _ := effects.Lookup(o862Stones)
	if len(spec.ManaAbilities) != 1 {
		t.Fatalf("%d mana abilities, want 1", len(spec.ManaAbilities))
	}
	if c := spec.ManaAbilities[0].Cost; c.Mana != "{1}" || !c.Tap || c.Life != 1 {
		t.Errorf("cost = %+v, want {1}, tap and 1 life", c)
	}
	_ = stones
}

func o862Aura(g *game.Game, owner, host uuid.UUID) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Test Aura", TypeLine: "Enchantment — Aura", Owner: owner, Controller: owner,
		AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: host},
	})
}

func TestS82OldB862MiracleWorkerDestroysAuraOnYourCreatureOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	worker := effectstest.B12Push(g, me.ID, "Miracle Worker", "Creature — Human Cleric", o862Miracle, 1, 1)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	onMine := o862Aura(g, opp.ID, mine)
	onTheirs := o862Aura(g, opp.ID, theirs)
	if err := g.ActivateCatalogAbility(me.ID, worker, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(onTheirs)}); err == nil {
		t.Fatal("targeted an Aura on an opponent's creature")
	}
	effectstest.ApaActivate(t, g, me, worker, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(onMine)})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(onMine) {
		t.Error("the Aura on my creature was not destroyed")
	}
	if !g.Battlefield.Contains(onTheirs) {
		t.Error("the Aura on their creature was destroyed")
	}
}

func TestS82OldB862SavaenElvesDestroyAnAuraOnALand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	elves := effectstest.B12Push(g, me.ID, "Savaen Elves", "Creature — Elf", o862Savaen, 1, 1)
	land := effectstest.B12Permanent(g, opp.ID, "Swamp", "Basic Land — Swamp")
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	onLand := o862Aura(g, opp.ID, land)
	onBear := o862Aura(g, opp.ID, bear)
	effectstest.FloatForTest(g, me, "GG")
	if err := g.ActivateCatalogAbility(me.ID, elves, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(onBear)}); err == nil {
		t.Fatal("targeted an Aura on a creature")
	}
	effectstest.ApaActivate(t, g, me, elves, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(onLand)})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(onLand) || !g.Battlefield.Contains(onBear) {
		t.Errorf("land Aura present = %v, creature Aura present = %v; want gone and kept", g.Battlefield.Contains(onLand), g.Battlefield.Contains(onBear))
	}
}

func TestS82OldB862AngryMobCountsOpponentsSwampsOnlyOnYourTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	mob := effectstest.B12Push(g, me.ID, "Angry Mob", "Creature — Human", o862Mob, 2, 2)
	effectstest.B12Permanent(g, opp.ID, "Swamp", "Basic Land — Swamp")
	effectstest.B12Permanent(g, opp.ID, "Swamp", "Basic Land — Swamp")
	effectstest.B12Permanent(g, me.ID, "Swamp", "Basic Land — Swamp")
	effectstest.B12Permanent(g, opp.ID, "Island", "Basic Land — Island")
	if p, tough := effectstest.PtOf(t, g, mob); p != 4 || tough != 4 {
		t.Errorf("on my turn it is %d/%d, want 4/4 (2 + their two Swamps)", p, tough)
	}
	effectstest.AdvanceToNextSeatsTurn(t, g)
	if p, tough := effectstest.PtOf(t, g, mob); p != 2 || tough != 2 {
		t.Errorf("on their turn it is %d/%d, want 2/2", p, tough)
	}
}

func o862Perm(g *game.Game, owner uuid.UUID, name, typeLine string, colors []string, token bool) uuid.UUID {
	if token {
		typeLine = "Token " + typeLine
	}
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: typeLine, Colors: colors, Owner: owner, Controller: owner,
	})
}

func TestS82OldB862NamelessRacePaysUpToTheWhiteOpponentsHave(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	me.Life = 20
	o862Perm(g, opp.ID, "White One", "Creature — Knight", []string{"W"}, false)
	o862Perm(g, opp.ID, "White Two", "Enchantment", []string{"W"}, false)
	o862Perm(g, opp.ID, "White Token", "Creature — Soldier", []string{"W"}, true)
	o862Perm(g, opp.ID, "Blue One", "Creature — Merfolk", []string{"U"}, false)
	o862Perm(g, me.ID, "My White", "Creature — Knight", []string{"W"}, false)
	opp.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "White Corpse", TypeLine: "Creature — Cleric", Colors: []string{"W"}, Owner: opp.ID, Controller: opp.ID})
	race := effectstest.CastCatalogSpell(t, g, "Nameless Race", "Creature", o862Race, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.PayAmountPrompt(g, me.ID)
	if c == nil {
		t.Fatal("no life prompt as the Race entered")
	}
	if pa := c.PayAmount; pa.ResourceOrEnergy() != game.PayResourceLife || pa.Max != 3 {
		t.Fatalf("prompt = %+v, want life up to 3 (two nontoken white permanents and one white card)", *pa)
	}
	if err := g.ResolvePayAmount(c.ID, me.ID, 3); err != nil {
		t.Fatal(err)
	}
	g.RunStateChecksForTest()
	if me.Life != 17 {
		t.Errorf("life %d, want 17", me.Life)
	}
	if p, tough := effectstest.PtOf(t, g, race); p != 3 || tough != 3 {
		t.Errorf("the Race is %d/%d, want 3/3", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, race, "trample") {
		t.Error("the Race has no trample")
	}
}

func TestS82OldB862NamelessRaceWithNothingWhiteDiesAsAZeroZero(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	o862Perm(g, opp.ID, "Blue One", "Creature — Merfolk", []string{"U"}, false)
	race := effectstest.CastCatalogSpell(t, g, "Nameless Race", "Creature", o862Race, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.PayAmountPrompt(g, me.ID); c != nil {
		t.Fatalf("asked to pay life with nothing white to count: %+v", *c.PayAmount)
	}
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(race) {
		t.Error("a Race that paid nothing survived as a 0/0")
	}
}

func o862Hand(p *game.Player, name, typeLine, cost string) uuid.UUID {
	id := uuid.New()
	p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, Owner: p.ID, Controller: p.ID})
	return id
}

func TestS82OldB862WandOfIthDiscardsUnlessTheTargetPaysLife(t *testing.T) {
	for _, tc := range []struct {
		name       string
		typeLine   string
		cost       string
		wantPrompt string
		pay        bool
		wantLife   int
	}{
		{"a land costs 1 life", "Basic Land — Swamp", "", "1 life", true, 19},
		{"a land discarded", "Basic Land — Swamp", "", "1 life", false, 20},
		{"a spell costs its mana value", "Creature — Ogre", "{3}{R}", "4 life", true, 16},
		{"a spell discarded", "Creature — Ogre", "{3}{R}", "4 life", false, 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me, opp := g.Seats[0], g.Seats[1]
			wand := effectstest.B12Push(g, me.ID, "Wand of Ith", "Artifact", o862Wand, 0, 0)
			for opp.Hand.Size() > 0 {
				opp.Hand.PopTop()
			}
			card := o862Hand(opp, "The Card", tc.typeLine, tc.cost)
			opp.Life = 20
			effectstest.FloatForTest(g, me, "CCC")
			effectstest.ApaActivate(t, g, me, wand, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}})
			effectstest.PassUntilChoice(t, g, game.PendingChoicePayUnless)
			c := effectstest.PendingOfKind(g, game.PendingChoicePayUnless)
			if c == nil || c.Chooser != opp.ID {
				t.Fatalf("no payment prompt for the target player: %+v", c)
			}
			effectstest.AnswerPayUnless(t, g, opp.ID, tc.pay)
			effectstest.PassPriorityAroundTable(t, g)
			if opp.Life != tc.wantLife {
				t.Errorf("life %d, want %d", opp.Life, tc.wantLife)
			}
			inHand := opp.Hand.Contains(card)
			if tc.pay && !inHand || !tc.pay && (inHand || !opp.Graveyard.Contains(card)) {
				t.Errorf("paid=%v: card in hand %v, in graveyard %v", tc.pay, inHand, opp.Graveyard.Contains(card))
			}
		})
	}
}

func TestS82OldB862WandOfIthIsRefusedOnAnotherPlayersTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	wand := effectstest.B12Push(g, opp.ID, "Wand of Ith", "Artifact", o862Wand, 0, 0)
	effectstest.FloatForTest(g, opp, "CCC")
	if err := g.ActivateCatalogAbility(opp.ID, wand, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}}); err == nil {
		t.Error("the Wand was activated on another player's turn")
	}
}

func TestS82OldB862SeasonOfTheWitchDestroysIdleUntappedCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	season := effectstest.B12Push(g, me.ID, "Season of the Witch", "Enchantment", o862Season, 0, 0)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Ogre", 2, 2)
	idle := effectstest.B12Creature(g, me.ID, "Idle", "Creature — Bear", 2, 2)
	tapped := effectstest.B12Creature(g, me.ID, "Tapped", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == tapped {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(idle) {
		t.Error("an untapped creature that could attack but didn't survived")
	}
	for name, id := range map[string]uuid.UUID{"the attacker": attacker, "the tapped creature": tapped, "the opponent's creature": theirs, "Season": season} {
		if !g.Battlefield.Contains(id) {
			t.Errorf("%s was destroyed", name)
		}
	}
}

func TestS82OldB862SeasonOfTheWitchUpkeepCostsTwoLifeOrIsSacrificed(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		seat := g.Turn.ActiveSeat
		me := g.Seats[seat]
		season := effectstest.B12Push(g, me.ID, "Season of the Witch", "Enchantment", o862Season, 0, 0)
		life := me.Life
		effectstest.AdvanceToUpkeepOfSeat(t, g, seat)
		effectstest.PassUntilChoice(t, g, game.PendingChoicePayUnless)
		effectstest.AnswerPayUnless(t, g, me.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		if pay && (me.Life != life-2 || !g.Battlefield.Contains(season)) {
			t.Errorf("paid: life %d→%d, Season present %v", life, me.Life, g.Battlefield.Contains(season))
		}
		if !pay && (me.Life != life || g.Battlefield.Contains(season)) {
			t.Errorf("declined: life %d→%d, Season present %v; want it sacrificed", life, me.Life, g.Battlefield.Contains(season))
		}
	}
}
