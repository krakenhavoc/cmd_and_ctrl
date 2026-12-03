package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f084_test.go — gap7 batch f084 (#6479). Each test plays the real
// catalog entry and asserts what its text says.

const (
	f084ShrineKeeper  = "c3319f74-1771-4679-bdad-0ab4b34e9106"
	f084Soulhunter    = "0f26be86-eab1-45fd-8b69-5ecff2565c60"
	f084Tactical      = "1e3f31cc-a295-4688-abd1-c7d543fe6f7a"
	f084TinStreet     = "5697fe4c-9817-4c54-be6d-d0f73a7753c1"
	f084TreetopWarden = "8bb63574-6e8e-499b-8e61-843f06b19313"
	f084ZephyrGull    = "22936eb4-8712-4ba7-94da-e124487acda8"
	f084AloraAssassin = "7a13bf71-8b48-4e29-993e-5c117782d3f1"
	f084AloraMind     = "b5c21cb0-95fc-4056-9c69-d1eba3bc853b"
	f084AloraSwash    = "3953cf2b-f6b6-482f-b730-05185b40eab4"
	f084Ambergris     = "5e2a076b-3afd-432b-9246-c6a979c2b61d"
)

func TestF084EveryCardIsRegisteredFull(t *testing.T) {
	for _, id := range []string{f084ShrineKeeper, f084Soulhunter, f084Tactical, f084TinStreet, f084TreetopWarden,
		f084ZephyrGull, f084AloraAssassin, f084AloraMind, f084AloraSwash, f084Ambergris} {
		s, ok := effects.Lookup(id)
		if !ok {
			t.Errorf("%s is not registered", id)
			continue
		}
		if s.Completeness != effects.CompletenessFull {
			t.Errorf("%s is %v, want Full", s.Name, s.Completeness)
		}
	}
}

func TestF084ZephyrGullFlies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := effectstest.PushCatalogPermanent(g, g.Seats[0].ID, "Zephyr Gull", "Creature — Bird", f084ZephyrGull, false)
	if !effectstest.HasEffectiveKeyword(t, g, id, "flying") {
		t.Error("Zephyr Gull has flying")
	}
}

func f084Swamps(g *game.Game, owner uuid.UUID, n int) {
	for i := 0; i < n; i++ {
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Swamp", TypeLine: "Basic Land — Swamp",
			Owner: owner, Controller: owner})
	}
}

func TestF084SoulhunterRakshasaDamagesOnePerSwampWhenCastFromHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	f084Swamps(g, me.ID, 3)
	f084Swamps(g, opp.ID, 2) // an opponent's Swamps are not yours
	life := opp.Life
	effectstest.CastAndResolveCreature(t, g, "Soulhunter Rakshasa", "Creature — Demon", f084Soulhunter)
	effectstest.PickPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("one damage per Swamp you control: %d → %d, want %d", life, opp.Life, life-3)
	}
}

func TestF084SoulhunterRakshasaDoesNothingWhenItDidNotComeFromYourHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	f084Swamps(g, me.ID, 3)
	life := opp.Life
	effectstest.PushCatalogPermanent(g, me.ID, "Soulhunter Rakshasa", "Creature — Demon", f084Soulhunter, false)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestPickTarget(g, me.ID) != nil {
		t.Error("no target prompt when it was not cast from your hand")
	}
	if opp.Life != life {
		t.Errorf("no damage: %d → %d", life, opp.Life)
	}
}

func TestF084SoulhunterRakshasaCantBlock(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := effectstest.SeatsForCombat(g)
	soul := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Soulhunter Rakshasa", OracleID: f084Soulhunter,
		TypeLine: "Creature — Demon", Power: 5, Toughness: 5, Owner: them.ID, Controller: them.ID})
	atk := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Attacker", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	effectstest.AttackIntoBlocks(t, g, them.ID, atk)
	if effectstest.BlockRefusal(t, g, soul, atk) == "" {
		t.Error("Soulhunter Rakshasa blocked")
	}
}

func TestF084TacticalAdvantageNeedsABlockedOrBlockingCreatureYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := effectstest.SeatsForCombat(g)
	blocked := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Blocked", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	free := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Free", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	wall := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Wall", TypeLine: "Creature — Wall",
		Power: 0, Toughness: 4, Owner: them.ID, Controller: them.ID})
	effectstest.AttackIntoBlocks(t, g, them.ID, blocked, free)
	if err := g.DeclareBlocker(wall, blocked); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	spell := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: spell, Name: "Tactical Advantage", TypeLine: "Instant", OracleID: f084Tactical, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: free}}}); err == nil {
		t.Fatal("an unblocked attacker is not a legal target")
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: wall}}}); err == nil {
		t.Fatal("a creature you don't control is not a legal target")
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: blocked}}}); err != nil {
		t.Fatalf("a blocked creature you control is legal: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.EffectivePTOf(t, g, blocked); p != 4 || th != 4 {
		t.Errorf("the blocked creature is %d/%d, want 4/4", p, th)
	}
}

func TestF084TinStreetCadetMakesAGoblinWhenBlocked(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := effectstest.SeatsForCombat(g)
	cadet := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Tin Street Cadet", OracleID: f084TinStreet,
		TypeLine: "Creature — Goblin", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	b1 := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Wall", TypeLine: "Creature — Wall",
		Power: 0, Toughness: 4, Owner: them.ID, Controller: them.ID})
	b2 := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Wall Two", TypeLine: "Creature — Wall",
		Power: 0, Toughness: 4, Owner: them.ID, Controller: them.ID})
	effectstest.AttackIntoBlocks(t, g, them.ID, cadet)
	if err := g.DeclareBlocker(b1, cadet); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	if err := g.DeclareBlocker(b2, cadet); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Goblin"); n != 1 {
		t.Errorf("one Goblin token however many block: %d", n)
	}
}

func f084AloraRun(t *testing.T, oracle, name string) (g *game.Game, me, opp *game.Player, bear uuid.UUID, lifeBefore int, tokensBefore int) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, name, "Legendary Creature — Halfling Rogue", oracle, 4, 4)
	bear = effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	lifeBefore = opp.Life
	tokensBefore = len(g.Battlefield.Cards)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.AuraRestrictions(t, g, bear); got&game.CantBeBlocked == 0 {
		t.Error("the target can't be blocked this turn")
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	return
}

func TestF084AloraAssassinBouncesAndDrainsEachOpponent(t *testing.T) {
	g, me, opp, bear, life, _ := f084AloraRun(t, f084AloraAssassin, "Alora, Cheerful Assassin")
	if !me.Hand.Contains(bear) {
		t.Fatal("the Bear did not return to its owner's hand")
	}
	// The unblocked Bear also dealt 2 combat damage to the defender.
	if opp.Life != life-4 {
		t.Errorf("the defender took 2 combat damage and lost 2: %d → %d", life, opp.Life)
	}
	for _, p := range g.Seats[2:] {
		if p.Life != life-2 {
			t.Errorf("seat %s: each opponent loses 2 life: %d → %d", p.Name, life, p.Life)
		}
	}
}

func TestF084AloraMastermindBouncesAndMakesASoldier(t *testing.T) {
	g, me, _, bear, _, _ := f084AloraRun(t, f084AloraMind, "Alora, Cheerful Mastermind")
	if !me.Hand.Contains(bear) {
		t.Fatal("the Bear did not return to its owner's hand")
	}
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Soldier"); n != 1 {
		t.Errorf("one Soldier token: %d", n)
	}
}

func TestF084AloraSwashbucklerBouncesAndMakesATreasure(t *testing.T) {
	g, me, _, bear, _, _ := f084AloraRun(t, f084AloraSwash, "Alora, Cheerful Swashbuckler")
	if !me.Hand.Contains(bear) {
		t.Fatal("the Bear did not return to its owner's hand")
	}
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Treasure"); n != 1 {
		t.Errorf("one Treasure token: %d", n)
	}
}

func TestF084AloraRiderNeedsTheCreatureToReachAHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Alora, Cheerful Mastermind", "Legendary Creature — Halfling Rogue", f084AloraMind, 4, 4)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatal(err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B18Kill(t, g, bear)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Soldier"); n != 0 {
		t.Errorf("no Soldier when the creature was not returned: %d", n)
	}
}

// f084AnswerMay answers the open "you may" of an optional trigger (CR 603.5).
func f084AnswerMay(t *testing.T, g *game.Game, chooser uuid.UUID, yes bool) {
	t.Helper()
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceTriggerPrompt && c.Chooser == chooser {
			if err := g.ResolveTriggerPrompt(c.ID, chooser, yes); err != nil {
				t.Fatalf("ResolveTriggerPrompt: %v", err)
			}
			return
		}
	}
	t.Fatalf("no optional-trigger prompt for %s: %+v", chooser, g.PendingChoices)
}

func f084Attack(t *testing.T, g *game.Game, me, opp *game.Player, id uuid.UUID) {
	t.Helper()
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(id, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
}

func TestF084AmbergrisDiscardsHandDrawsTwoAndPutsCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	amb := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Ambergris, Agent of Balance", OracleID: f084Ambergris,
		TypeLine: "Legendary Creature — Dwarf Cleric", Power: 4, Toughness: 3, Keywords: []string{"haste"}, Owner: me.ID, Controller: me.ID})
	ally := effectstest.PushVanillaCreature(g, me.ID, "Ally", 1, 1)
	handBefore := me.Hand.Size()
	f084Attack(t, g, me, opp, amb)
	effectstest.PassPriorityAroundTable(t, g)
	f084AnswerMay(t, g, me.ID, true)
	if effectstest.LatestPickTarget(g, me.ID) == nil {
		effectstest.PassPriorityAroundTable(t, g)
	}
	// "another" is object identity: Ambergris is not a legal pick.
	pick := effectstest.LatestPickTarget(g, me.ID)
	if pick == nil {
		t.Fatal("the reflexive trigger asks for its target")
	}
	for _, id := range pick.PickTargetCards {
		if id == amb {
			t.Error("Ambergris is not its own 'another target creature'")
		}
	}
	effectstest.PickCard(t, g, me.ID, ally)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 2 {
		t.Errorf("hand after discarding %d and drawing two: %d, want 2", handBefore, me.Hand.Size())
	}
	if n := effectstest.CounterCount(g, ally, game.CounterPlusOne); n != handBefore {
		t.Errorf("X is the cards discarded this turn (%d): %d counters", handBefore, n)
	}
	if n := effectstest.CounterCount(g, amb, game.CounterPlusOne); n != 0 {
		t.Errorf("Ambergris gets none: %d", n)
	}
}

func TestF084AmbergrisDecliningDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	amb := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Ambergris, Agent of Balance", OracleID: f084Ambergris,
		TypeLine: "Legendary Creature — Dwarf Cleric", Power: 4, Toughness: 3, Keywords: []string{"haste"}, Owner: me.ID, Controller: me.ID})
	effectstest.PushVanillaCreature(g, me.ID, "Ally", 1, 1)
	handBefore := me.Hand.Size()
	f084Attack(t, g, me, opp, amb)
	effectstest.PassPriorityAroundTable(t, g)
	f084AnswerMay(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != handBefore {
		t.Errorf("declined: hand %d → %d", handBefore, me.Hand.Size())
	}
}
