package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Planechase Anthology plane cards, S82 gap7 batches f005–f008 (#6479).

var PlaneAcademyAtTolariaWest = effectstest.PlaneFixture{Oracle: "15b979de-c8ee-4664-9ca7-6c4eb3346967", Name: "Academy at Tolaria West", TypeLine: "Plane — Dominaria"}

func TestAcademyAtTolariaWestDrawsSevenWithAnEmptyHand(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneAcademyAtTolariaWest)
	g, _ := effectstest.NewPlaneGame(t, PlaneAcademyAtTolariaWest)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	// With a card in hand nothing triggers.
	for me.Hand.Size() > 0 {
		_, _ = me.Hand.PopTop()
	}
	me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Spare", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := me.Hand.Size(); n != 1 {
		t.Fatalf("hand is %d with a card in it, want 1 (no trigger)", n)
	}
}

func TestAcademyAtTolariaWestEmptyHandDrawsSeven(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneAcademyAtTolariaWest)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	for me.Hand.Size() > 0 {
		_, _ = me.Hand.PopTop()
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := me.Hand.Size(); n != 7 {
		t.Fatalf("hand is %d after the end step with an empty hand, want 7", n)
	}
}

func TestAcademyAtTolariaWestChaosDiscardsTheHand(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneAcademyAtTolariaWest)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	if me.Hand.Size() == 0 {
		t.Fatal("no hand to discard")
	}
	gy := me.Graveyard.Size()
	n := me.Hand.Size()
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 0 || me.Graveyard.Size() != gy+n {
		t.Errorf("hand %d graveyard %d, want an empty hand and %d in the graveyard", me.Hand.Size(), me.Graveyard.Size(), gy+n)
	}
	// A blank does nothing.
	me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Spare", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	rollBlank(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 1 {
		t.Error("a blank roll discarded the hand")
	}
}

var PlaneUndercityReaches = effectstest.PlaneFixture{Oracle: "f3f5a033-d063-4250-9cfe-4c3c1a2725f1", Name: "Undercity Reaches", TypeLine: "Plane — Ravnica"}

func TestUndercityReachesLetsTheDamagingCreaturesControllerDraw(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneUndercityReaches)
	g, _ := effectstest.NewPlaneGame(t, PlaneUndercityReaches)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	hand := me.Hand.Size()
	effectstest.AttackWith(t, g, opp.ID, bear)
	g.RunStateChecksForTest()
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - hand; got != 1 {
		t.Errorf("hand grew by %d after combat damage to a player, want 1", got)
	}
}

func TestUndercityReachesPromptsTheCreaturesControllerNotThePlanarController(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneUndercityReaches)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	oppHand, myHand := opp.Hand.Size(), me.Hand.Size()
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: theirs, Target: me.ID, Amount: 2, Combat: true, Actor: opp.ID})
	})
	g.RunStateChecksForTest()
	effectstest.AnswerLatestTriggerPrompt(t, g, opp.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if got := opp.Hand.Size() - oppHand; got != 1 {
		t.Errorf("the damaging creature's controller drew %d, want 1", got)
	}
	if got := me.Hand.Size() - myHand; got != 0 {
		t.Errorf("the planar controller drew %d, want 0", got)
	}
}

func TestUndercityReachesDecliningAndNoncombatDamageDrawNothing(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneUndercityReaches)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	hand := me.Hand.Size()
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: bear, Target: opp.ID, Amount: 2, Actor: me.ID})
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand {
		t.Error("noncombat damage drew a card")
	}
	effectstest.AttackWith(t, g, opp.ID, bear)
	g.RunStateChecksForTest()
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand {
		t.Error("declining the may still drew a card")
	}
}

func TestUndercityReachesChaosRemovesTheMaximumHandSizeForGood(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneUndercityReaches)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	if me.MaxHandSize == game.NoMaxHandSize {
		t.Fatal("the player starts with no maximum hand size")
	}
	rollBlank(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if me.MaxHandSize == game.NoMaxHandSize {
		t.Fatal("a blank roll removed the maximum hand size")
	}
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if me.MaxHandSize != game.NoMaxHandSize {
		t.Errorf("max hand size is %d after chaos, want none", me.MaxHandSize)
	}
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	if me.MaxHandSize != game.NoMaxHandSize {
		t.Error("planeswalking away took the effect off: it lasts the rest of the game")
	}
}

var (
	PlaneTrugaJungle = effectstest.PlaneFixture{Oracle: "d858e6db-9842-41d1-8006-574c8dcd98ed", Name: "Truga Jungle", TypeLine: "Plane — Ergamon"}
	PlaneTurriIsland = effectstest.PlaneFixture{Oracle: "1300b5e7-d741-4723-bb15-dabd04cb0c11", Name: "Turri Island", TypeLine: "Plane — Ir"}
)

// gap7TopOfLibrary replaces the top of p's library with the given cards, top first.
func gap7TopOfLibrary(p *game.Player, cards ...game.Card) []uuid.UUID {
	for i := range cards {
		cards[i].InstanceID = uuid.New()
		cards[i].Owner, cards[i].Controller = p.ID, p.ID
	}
	return effectstest.SetLibraryTopFirst(p, cards...)
}

func TestTrugaJungleGivesEveryLandAnyColorOfMana(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneTrugaJungle)
	g, _ := effectstest.NewPlaneGame(t, PlaneTrugaJungle)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	mine := effectstest.B12Permanent(g, me.ID, "Plain Land", "Land")
	theirs := effectstest.B12Permanent(g, opp.ID, "Their Land", "Land")
	rock := effectstest.B12Permanent(g, me.ID, "Rock", "Artifact")
	g.BumpLayerVersionForTest()
	for name, id := range map[string]uuid.UUID{"own land": mine, "opponent's land": theirs} {
		if got := effectstest.ManaAbilityProduced(t, g, id); len(got) != 1 || got[0] != "{W|U|B|R|G}" {
			t.Errorf("%s offers %v, want one any-color ability", name, got)
		}
	}
	if got := effectstest.ManaAbilityProduced(t, g, rock); len(got) != 0 {
		t.Errorf("a nonland permanent offers %v", got)
	}
	effectstest.ActivateManaFor(t, g, me.ID, mine, 0, game.ManaAbilityParams{})
	pick := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceMana, me.ID)
	if pick == nil {
		t.Fatal("no choice of a color for the any-color mana")
	}
	if err := g.ResolveManaChoice(pick.ID, me.ID, "G"); err != nil {
		t.Fatalf("ResolveManaChoice: %v", err)
	}
	if me.ManaPool.Total() != 1 {
		t.Errorf("tapping the land made %d mana, want 1", me.ManaPool.Total())
	}
	// Planeswalking away takes the ability off.
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	g.BumpLayerVersionForTest()
	if got := effectstest.ManaAbilityProduced(t, g, theirs); len(got) != 0 {
		t.Errorf("the grant outlived the plane: %v", got)
	}
}

func TestTrugaJungleChaosTakesLandsAndOrdersTheRest(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneTrugaJungle)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	ids := gap7TopOfLibrary(me,
		game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2},
		game.Card{Name: "Island", TypeLine: "Basic Land — Island"},
		game.Card{Name: "Fourth", TypeLine: "Sorcery"})
	hand, lib := me.Hand.Size(), me.Library.Size()
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - hand; got != 2 || !me.Hand.Contains(ids[0]) || !me.Hand.Contains(ids[2]) {
		t.Fatalf("hand grew by %d; want exactly the two revealed lands", got)
	}
	// The Bear goes to the bottom (the player may be asked to order one card; answer it if so).
	for i := 0; i < 3; i++ {
		if ch := effectstest.ChooseCardsChoiceFor(g, me.ID); ch != nil {
			effectstest.AnswerChooseCards(t, g, me.ID, ch.ChooseCards...)
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	if me.Library.Size() != lib-2 {
		t.Fatalf("library is %d, want %d (two lands taken, the rest kept)", me.Library.Size(), lib-2)
	}
	if me.Graveyard.Contains(ids[1]) || me.Hand.Contains(ids[1]) {
		t.Error("the nonland card left the library other than to the bottom")
	}
	if !me.Library.Contains(ids[1]) || !me.Library.Contains(ids[3]) {
		t.Error("a revealed nonland card is not in the library")
	}
}

func TestTurriIslandCreatureSpellsCostTwoLessForEveryone(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneTurriIsland)
	g, _ := effectstest.NewPlaneGame(t, PlaneTurriIsland)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	price := func(who *game.Player, typeLine, cost string) int {
		base, err := game.ParseCost(cost)
		if err != nil {
			t.Fatalf("ParseCost: %v", err)
		}
		out, err := g.ApplyCostModifiers(base, game.CostQuery{
			Card:       game.Card{InstanceID: uuid.New(), Name: "Spell", TypeLine: typeLine, ManaCost: cost, Owner: who.ID, Controller: who.ID},
			Controller: who.ID, FromZone: game.ZoneHand,
		})
		if err != nil {
			t.Fatalf("ApplyCostModifiers: %v", err)
		}
		return out.ManaValue()
	}
	for _, tc := range []struct {
		who      *game.Player
		typeLine string
		cost     string
		want     int
	}{
		{me, "Creature — Bear", "{3}{G}", 2},
		{opp, "Creature — Bear", "{3}{G}", 2},
		{opp, "Creature — Bear", "{1}{G}", 1}, // the colored pip is never reduced
		{me, "Artifact Creature — Golem", "{5}", 3},
		{me, "Sorcery", "{3}{G}", 4},
		{opp, "Instant", "{2}", 2},
	} {
		if got := price(tc.who, tc.typeLine, tc.cost); got != tc.want {
			t.Errorf("%s %s costs %d, want %d", tc.typeLine, tc.cost, got, tc.want)
		}
	}
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	if got := price(me, "Creature — Bear", "{3}{G}"); got != 4 {
		t.Errorf("a creature spell costs %d after leaving the plane, want 4", got)
	}
}

func TestTurriIslandChaosTakesCreaturesAndGravesTheRest(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneTurriIsland)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	ids := gap7TopOfLibrary(me,
		game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2},
		game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Elk", TypeLine: "Creature — Elk", Power: 2, Toughness: 2},
		game.Card{Name: "Fourth", TypeLine: "Sorcery"})
	hand, gy, lib := me.Hand.Size(), me.Graveyard.Size(), me.Library.Size()
	rollBlank(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Library.Size() != lib {
		t.Fatal("a blank roll revealed cards")
	}
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - hand; got != 2 || !me.Hand.Contains(ids[0]) || !me.Hand.Contains(ids[2]) {
		t.Errorf("hand grew by %d; want the two creature cards", got)
	}
	if got := me.Graveyard.Size() - gy; got != 1 || !me.Graveyard.Contains(ids[1]) {
		t.Errorf("graveyard grew by %d; want the revealed land", got)
	}
	if me.Library.Size() != lib-3 || me.Library.Cards[0].InstanceID != ids[3] {
		t.Error("the fourth card was touched, or the library is the wrong size")
	}
}

var PlaneAkoum = effectstest.PlaneFixture{Oracle: "25650a32-4014-4065-ad01-7357c3ad3995", Name: "Akoum", TypeLine: "Plane — Zendikar"}

func gap7CastStrict(g *game.Game, who *game.Player, typeLine string) error {
	id := uuid.New()
	who.Hand.PushTop(game.Card{InstanceID: id, Name: "Test " + typeLine, TypeLine: typeLine, ManaCost: "{1}", Owner: who.ID, Controller: who.ID})
	effectstest.FloatForTest(g, who, "{C}")
	return g.CastSpell(who.ID, id, game.CastSpellParams{Strict: true})
}

func TestAkoumLetsPlayersCastEnchantmentsAtInstantSpeed(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneAkoum)
	g, _ := effectstest.NewPlaneGame(t, PlaneAkoum)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	if err := gap7CastStrict(g, me, "Sorcery"); err == nil {
		t.Error("a sorcery was cast outside a main phase")
	}
	if err := gap7CastStrict(g, me, "Enchantment"); err != nil {
		t.Errorf("the planar controller cannot flash in an enchantment: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	// Every player, not only the planar controller, and not on their own turn only.
	if err := gap7CastStrict(g, opp, "Enchantment"); err != nil {
		t.Errorf("an opponent cannot flash in an enchantment on another player's turn: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := gap7CastStrict(g, opp, "Creature — Bear"); err == nil {
		t.Error("a creature spell was cast at instant speed")
	}
}

func TestAkoumFlashEndsWhenYouPlaneswalkAway(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneAkoum)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	if err := gap7CastStrict(g, me, "Enchantment"); err == nil {
		t.Error("an enchantment was flashed in after planeswalking away from Akoum")
	}
}

func TestAkoumChaosDestroysAnUnenchantedCreature(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneAkoum)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	plain := effectstest.B12Creature(g, opp.ID, "Plain", "Creature — Giant", 3, 3)
	enchanted := effectstest.B12Creature(g, opp.ID, "Enchanted", "Creature — Giant", 3, 3)
	aura := effectstest.B12Permanent(g, me.ID, "Pacifism", "Enchantment — Aura")
	g.WithWriteLock(func() {
		if err := g.AttachForEffect(aura, game.TargetRef{Kind: game.TargetCard, ID: enchanted}); err != nil {
			t.Fatalf("AttachForEffect: %v", err)
		}
	})
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.PickTargetPrompt(t, g)
	if err := g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(enchanted)); err == nil {
		t.Fatal("an enchanted creature was accepted as the target")
	}
	effectstest.AnswerPickTarget(t, g, plain)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(plain) {
		t.Error("the unenchanted creature was not destroyed")
	}
	if !g.Battlefield.Contains(enchanted) {
		t.Error("the enchanted creature was destroyed")
	}
}

var PlaneAstralArena = effectstest.PlaneFixture{Oracle: "805f9dc2-e172-481d-bae7-9a136a3d1e49", Name: "Astral Arena", TypeLine: "Plane — Kolbahan"}

func TestAstralArenaAllowsOneAttackerEachCombat(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneAstralArena)
	g, _ := effectstest.NewPlaneGame(t, PlaneAstralArena)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	a := effectstest.B12Creature(g, me.ID, "Bear A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Bear B", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(a, opp.ID); err != nil {
		t.Fatalf("the first attacker: %v", err)
	}
	if err := g.DeclareAttacker(b, opp.ID); err == nil {
		t.Error("a second creature was declared as an attacker")
	}
}

func TestAstralArenaAllowsOneBlockerEachCombat(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneAstralArena)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	atkA := effectstest.B12Creature(g, me.ID, "Hill Giant", "Creature — Giant", 3, 3)
	blkA := effectstest.B12Creature(g, opp.ID, "Bear A", "Creature — Bear", 2, 2)
	blkB := effectstest.B12Creature(g, opp.ID, "Bear B", "Creature — Bear", 2, 2)
	effectstest.BrAttack(t, g, atkA)
	if err := g.DeclareBlocker(blkA, atkA); err != nil {
		t.Fatalf("one block is legal: %v", err)
	}
	if err := g.DeclareBlocker(blkB, atkA); err == nil {
		t.Error("a second blocker was declared")
	}
}

func TestAstralArenaLimitEndsWhenYouPlaneswalkAway(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneAstralArena)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	a := effectstest.B12Creature(g, me.ID, "Bear A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Bear B", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range []uuid.UUID{a, b} {
		if err := g.DeclareAttacker(id, opp.ID); err != nil {
			t.Fatalf("a limit outlived Astral Arena: %v", err)
		}
	}
}

func TestAstralArenaChaosDealsTwoToEachCreature(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, PlaneAstralArena)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	small := effectstest.B12Creature(g, me.ID, "Small", "Creature — Bear", 2, 2)
	big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Giant", 5, 5)
	lifeMe, lifeOpp := me.Life, opp.Life
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(small) {
		t.Error("the 2/2 survived 2 damage")
	}
	if !g.Battlefield.Contains(big) {
		t.Fatal("the 5/5 died to 2 damage")
	}
	if c := effectstest.TmtB1Card(t, g, big); c.DamageMarked != 2 {
		t.Errorf("the 5/5 has %d damage, want 2", c.DamageMarked)
	}
	if me.Life != lifeMe || opp.Life != lifeOpp {
		t.Error("the plane damaged a player")
	}
	for _, ev := range g.Events {
		if ev.Kind == game.EventDealDamage && ev.Source != plane.InstanceID {
			t.Errorf("damage source is %v, want Astral Arena", ev.Source)
		}
	}
}

var PlaneAgyrem = effectstest.PlaneFixture{Oracle: "38f84e55-049c-441e-b4e2-1e207ab5dbe5", Name: "Agyrem", TypeLine: "Plane — Ravnica"}

func gap7Colored(g *game.Game, owner uuid.UUID, name string, colors ...string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Bear", Power: 2, Toughness: 2,
		Colors: colors, Owner: owner, Controller: owner,
	})
}

func TestAgyremReturnsAWhiteCreatureAtTheNextEndStep(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneAgyrem)
	g, _ := effectstest.NewPlaneGame(t, PlaneAgyrem)
	effectstest.AdvanceToMain(t, g)
	opp := effectstest.OpponentOf(g)
	white := gap7Colored(g, opp.ID, "White Bear", "W")
	effectstest.B14Kill(g, white)
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Graveyard.Contains(white) {
		t.Fatal("the white creature is not in the graveyard before the end step")
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(white) {
		t.Fatal("the white creature was not returned to the battlefield")
	}
	if c := effectstest.TmtB1Card(t, g, white); c.Controller != opp.ID {
		t.Errorf("returned under %v's control, want its owner %v", c.Controller, opp.ID)
	}
}

func TestAgyremReturnsANonwhiteCreatureToItsOwnersHand(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneAgyrem)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	black := gap7Colored(g, opp.ID, "Black Bear", "B")
	colorless := gap7Colored(g, opp.ID, "Colorless Bear")
	// Controlled by the active player but owned by the opponent, it goes to its owner's hand.
	borrowed := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Borrowed", TypeLine: "Creature — Bear", Power: 2, Toughness: 2,
		Colors: []string{"R"}, Owner: opp.ID, Controller: me.ID,
	})
	effectstest.B14Kill(g, black)
	effectstest.B14Kill(g, colorless)
	effectstest.B14Kill(g, borrowed)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for name, id := range map[string]uuid.UUID{"black": black, "colorless": colorless, "borrowed": borrowed} {
		if !opp.Hand.Contains(id) {
			t.Errorf("the %s creature is not back in its owner's hand", name)
		}
		if g.Battlefield.Contains(id) {
			t.Errorf("the %s creature came back to the battlefield", name)
		}
	}
}

func TestAgyremNothingReturnsFromAGraveyardLeftBeforeTheEndStep(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneAgyrem)
	effectstest.AdvanceToMain(t, g)
	opp := effectstest.OpponentOf(g)
	white := gap7Colored(g, opp.ID, "White Bear", "W")
	effectstest.B14Kill(g, white)
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneGraveyard, Owner: opp.ID}, game.ZoneRef{Kind: game.ZoneExile}, white); err != nil {
		t.Fatalf("exile: %v", err)
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(white) {
		t.Error("a card exiled from the graveyard came back to the battlefield")
	}
}

func TestAgyremChaosStopsCreaturesAttackingYouUntilAPlayerPlaneswalks(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneAgyrem)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	next := effectstest.ToNextUpkeep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	var third *game.Player
	for _, p := range g.Seats {
		if p.ID != me.ID && p.ID != next.ID {
			third = p
			break
		}
	}
	a := effectstest.B12Creature(g, next.ID, "Attacker A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, next.ID, "Attacker B", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(a, me.ID); err == nil {
		t.Fatal("a creature attacked the player whose chaos ability resolved")
	}
	if err := g.DeclareAttacker(b, third.ID); err != nil {
		t.Errorf("the restriction reached a different player: %v", err)
	}
}

func TestAgyremChaosRestrictionEndsAtThePlaneswalk(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneAgyrem)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	next := effectstest.ToNextUpkeep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToMain(t, g)
	a := effectstest.B12Creature(g, next.ID, "Attacker A", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(next.ID) })
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(a, me.ID); err != nil {
		t.Errorf("the restriction outlived the planeswalk: %v", err)
	}
}

var PlaneAretopolis = effectstest.PlaneFixture{Oracle: "d6ab4159-e04e-4991-8a9b-9da302c98e9d", Name: "Aretopolis", TypeLine: "Plane — Kephalai"}

func gap7Scrolls(g *game.Game) int {
	c, ok := effectstest.FaceUpPlane(g, PlaneAretopolis.Oracle)
	if !ok {
		return -1
	}
	return c.Counters["scroll"]
}

func TestAretopolisGrowsAndGainsLifeOnPlaneswalkAndUpkeep(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneAretopolis)
	g, _ := effectstest.NewPlaneGame(t, PlaneAretopolis)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	life := me.Life
	planeswalkToPlane(t, g, PlaneAretopolis.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	if n := gap7Scrolls(g); n != 1 || me.Life != life+1 {
		t.Fatalf("after planeswalking: %d counters, life %+d; want 1 counter and +1 life", n, me.Life-life)
	}
	next := effectstest.ToNextUpkeep(t, g)
	nextLife := next.Life
	effectstest.PassPriorityAroundTable(t, g)
	if n := gap7Scrolls(g); n != 2 || next.Life != nextLife+2 {
		t.Errorf("after the next upkeep: %d counters, life %+d for the new planar controller; want 2 and +2", n, next.Life-nextLife)
	}
}

func TestAretopolisChaosPutsACounterThenDrawsThatMany(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneAretopolis)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	hand := me.Hand.Size()
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n := gap7Scrolls(g); n != 1 || me.Hand.Size() != hand+1 {
		t.Fatalf("first chaos: %d counters, drew %d; want 1 and 1", n, me.Hand.Size()-hand)
	}
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n := gap7Scrolls(g); n != 2 || me.Hand.Size() != hand+3 {
		t.Errorf("second chaos: %d counters, drew %d in all; want 2 and 3", n, me.Hand.Size()-hand)
	}
}

func TestAretopolisPlaneswalksAwayAtTenCounters(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneAretopolis)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	for i := 0; i < 60; i++ { // nine chaos rolls draw 1+2+…+9 cards
		effectstest.PushLibraryCardForTest(me, game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	}
	for i := 0; i < 9; i++ {
		rollChaos(t, g, me.ID)
		effectstest.PassPriorityAroundTable(t, g)
	}
	if n := gap7Scrolls(g); n != 9 {
		t.Fatalf("%d counters after nine chaos rolls, want 9", n)
	}
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if _, still := effectstest.FaceUpPlane(g, PlaneAretopolis.Oracle); still {
		t.Error("Aretopolis is still face up with ten scroll counters on it")
	}
}
