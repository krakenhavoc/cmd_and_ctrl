package testsp

import (
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_f003_test.go — March of the Machine Commander planes, S82 gap7
// batch f003 (#6479). Every test plays the real entry on a Planechase table
// (effectstest.NewPlaneGame).

var (
	f003Orochi    = effectstest.PlaneFixture{Oracle: "6e008fdc-48f2-40ef-95bd-80d014535ca3", Name: "Orochi Colony", TypeLine: "Plane — Kamigawa"}
	f003Paliano   = effectstest.PlaneFixture{Oracle: "c5f0da12-b76f-42fb-a52e-cd09535e72fb", Name: "Paliano", TypeLine: "Plane — Fiora"}
	f003Panoptic  = effectstest.PlaneFixture{Oracle: "cd8ce6f1-9753-40a7-a625-5ed63c15c29e", Name: "Panopticon", TypeLine: "Plane — Mirrodin"}
	f003Riptide   = effectstest.PlaneFixture{Oracle: "91fe554b-13db-451d-ab25-717ab2b70649", Name: "Riptide Island", TypeLine: "Plane — Dominaria"}
	f003Selesnya  = effectstest.PlaneFixture{Oracle: "0a4bf88d-106a-413b-9d80-8775c1ff5ded", Name: "Selesnya Loft Gardens", TypeLine: "Plane — Ravnica"}
	f003Sokenzan  = effectstest.PlaneFixture{Oracle: "c09d304a-87d0-4a2a-bcb2-e81341b2dbf2", Name: "Sokenzan", TypeLine: "Plane — Kamigawa"}
	f003Stensia   = effectstest.PlaneFixture{Oracle: "38bdd034-0375-403c-97ca-6f93a5e12e54", Name: "Stensia", TypeLine: "Plane — Innistrad"}
	f003Strix     = effectstest.PlaneFixture{Oracle: "022e38c3-fcea-428f-a0d0-a6cca057faa3", Name: "Strixhaven", TypeLine: "Plane — Arcavios"}
	f003Furnace   = effectstest.PlaneFixture{Oracle: "ff76b576-8ad3-44f9-8043-80003a078e84", Name: "Stronghold Furnace", TypeLine: "Plane — Rath"}
	f003TenWizard = effectstest.PlaneFixture{Oracle: "a0cb118e-6af1-41d2-847f-d685ced2165d", Name: "Ten Wizards Mountain", TypeLine: "Plane — Shenmeng"}

	f003DivinationOracle = "273b339c-964b-4a18-8eb5-ceb8abcdfd9e"
	f003ShockOracle      = "a9d288b8-cdc1-4e55-a0c9-d6edfc95e65d"
)

func TestF003PlanesAreRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, f003Orochi, f003Paliano, f003Panoptic, f003Riptide, f003Selesnya,
		f003Sokenzan, f003Stensia, f003Strix, f003Furnace, f003TenWizard)
}

// f003Seats is the active player (the planar controller) and the next seat.
func f003Seats(g *game.Game) (me, opp *game.Player) {
	return g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

// f003Settle puts any pending triggers on the stack and resolves the stack.
func f003Settle(t *testing.T, g *game.Game) {
	t.Helper()
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
}

func f003NoChaosOnBlank(t *testing.T, g *game.Game, plane game.Card, me uuid.UUID) {
	t.Helper()
	rollBlank(t, g, me)
	g.RunStateChecksForTest()
	if n := effectstest.ItemsFromPlane(g, plane.InstanceID); n != 0 {
		t.Fatalf("a blank roll triggered %d abilities of %s", n, plane.Name)
	}
}

func f003Counters(t *testing.T, g *game.Game, id uuid.UUID) int {
	t.Helper()
	return effectstest.LayeredCard(t, g, id).Counters[game.CounterPlusOne]
}

func f003PlaneswalkAway(t *testing.T, g *game.Game, me uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
}

// --- Orochi Colony -------------------------------------------------------------

func TestF003OrochiColonySearchesForABasicOnCombatDamage(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f003Orochi)
	effectstest.AdvanceToMain(t, g)
	me, opp := f003Seats(g)
	bear := effectstest.PushVanillaCreature(g, me.ID, "My Bear", 2, 2)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	forest := uuid.New()
	g.WithWriteLock(func() {
		me.Library.PushTop(game.Card{InstanceID: forest, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	})

	// An opponent's creature connecting does not trigger it.
	effectstest.DealCombatDamageToPlayer(g, theirs, me.ID, 2)
	g.RunStateChecksForTest()
	if n := effectstest.TriggerPrompts(g, me.ID) + effectstest.TriggerPrompts(g, opp.ID); n != 0 {
		t.Fatalf("an opponent's creature's combat damage asked %d questions", n)
	}
	// Noncombat damage does not either.
	effectstest.EmitNoncombatDamage(g, bear, opp.ID, 2)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestTriggerPromptFor(g, me.ID) != nil {
		t.Fatal("noncombat damage triggered the search")
	}

	effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 2)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no library search after saying yes")
	}
	effectstest.BeginSearchIfAsked(t, g, c)
	effectstest.AnswerSearchByID(t, g, me.ID, forest)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(forest) {
		t.Fatal("the basic land is not on the battlefield")
	}
	if !effectstest.IsTapped(g, forest) {
		t.Error("the basic land entered untapped")
	}
}

func TestF003OrochiColonyChaosMakesACreatureUnblockable(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f003Orochi)
	effectstest.AdvanceToMain(t, g)
	me, opp := f003Seats(g)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	f003NoChaosOnBlank(t, g, plane, me.ID)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, theirs)
	f003Settle(t, g)
	if effectstest.AuraRestrictions(t, g, theirs)&game.CantBeBlocked == 0 {
		t.Fatal("the target can still be blocked")
	}
	effectstest.EndTurn(t, g)
	if effectstest.AuraRestrictions(t, g, theirs)&game.CantBeBlocked != 0 {
		t.Error("the restriction outlasted the turn")
	}
}

// --- Paliano -------------------------------------------------------------------

func TestF003PalianoCrownsYouWhenThereIsNoMonarch(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f003Paliano)
	effectstest.AdvanceToMain(t, g)
	me, opp := f003Seats(g)
	a := effectstest.PushVanillaCreature(g, me.ID, "A", 2, 2)
	b := effectstest.PushVanillaCreature(g, me.ID, "B", 2, 2)
	// Two creatures hitting one player in one batch: one trigger.
	effectstest.DealCombatDamageToPlayer(g, a, opp.ID, 2)
	effectstest.DealCombatDamageToPlayer(g, b, opp.ID, 2)
	g.RunStateChecksForTest()
	if n := effectstest.ItemsFromPlane(g, plane.InstanceID); n != 1 {
		t.Fatalf("%d triggers from two creatures hitting one player, want 1", n)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Monarch != me.ID {
		t.Fatal("the planar controller did not become the monarch")
	}
	// There is a monarch now: no trigger, and an opponent's crown stays.
	g.WithWriteLock(func() { _ = g.SetMonarchForEffect(opp.ID) })
	effectstest.EndTurn(t, g)
	effectstest.AdvanceToMain(t, g)
	effectstest.DealCombatDamageToPlayer(g, a, opp.ID, 2)
	g.RunStateChecksForTest()
	if n := effectstest.ItemsFromPlane(g, plane.InstanceID); n != 0 {
		t.Fatalf("%d triggers while there is a monarch", n)
	}
}

func TestF003PalianoChaosMakesAnAssassin(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f003Paliano)
	effectstest.AdvanceToMain(t, g)
	me, _ := f003Seats(g)
	f003NoChaosOnBlank(t, g, plane, me.ID)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	got := effectstest.S58Named(g, me.ID, "Assassin")
	if len(got) != 1 {
		t.Fatalf("%d Assassins, want 1", len(got))
	}
	a := got[0]
	if !a.IsToken() || !a.HasColor("B") || a.Power != 1 || a.Toughness != 1 ||
		!effectstest.HasEffectiveKeyword(t, g, a.InstanceID, "deathtouch") || !effectstest.HasEffectiveKeyword(t, g, a.InstanceID, "haste") {
		t.Errorf("the Assassin is %q %d/%d %v, want a 1/1 black token with deathtouch and haste", a.TypeLine, a.Power, a.Toughness, a.Colors)
	}
}

// --- Panopticon ----------------------------------------------------------------

func TestF003PanopticonDraws(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f003Panoptic)
	effectstest.AdvanceToMain(t, g)
	me, _ := f003Seats(g)

	// Planeswalking to it draws a card.
	hand := me.Hand.Size()
	planeswalkToPlane(t, g, f003Panoptic.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != hand+1 {
		t.Fatalf("hand %d after planeswalking to it, want %d", got, hand+1)
	}

	// Chaos draws a card; a blank does nothing.
	up, _ := effectstest.FaceUpPlane(g, f003Panoptic.Oracle)
	f003NoChaosOnBlank(t, g, up, me.ID)
	hand = me.Hand.Size()
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != hand+1 {
		t.Fatalf("hand %d after chaos, want %d", got, hand+1)
	}
	_ = plane

	// The next player's draw step: the turn's draw and one more.
	next := effectstest.ToNextUpkeep(t, g)
	hand = next.Hand.Size()
	effectstest.AdvanceTo(t, g, game.StepDraw)
	f003Settle(t, g)
	if got := next.Hand.Size(); got != hand+2 {
		t.Errorf("hand %d after the draw step, want %d (the draw and an additional card)", got, hand+2)
	}
}

// --- Riptide Island ------------------------------------------------------------

func TestF003RiptideIslandMakesSliversAndPumpsThem(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f003Riptide)
	effectstest.AdvanceToMain(t, g)
	me, opp := f003Seats(g)
	planeswalkToPlane(t, g, f003Riptide.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	slivers := effectstest.S58Named(g, me.ID, "Sliver")
	if len(slivers) != 2 {
		t.Fatalf("%d Slivers after planeswalking to it, want 2", len(slivers))
	}
	for _, s := range slivers {
		if !s.IsToken() || s.Power != 1 || s.Toughness != 1 || len(s.Colors) != 0 || !s.HasSubtype("Sliver") {
			t.Errorf("token %q %d/%d %v, want a 1/1 colorless Sliver", s.TypeLine, s.Power, s.Toughness, s.Colors)
		}
	}
	theirs := effectstest.TspB1Sliver(g, opp.ID, "Their Sliver", 1, 1)
	other := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)

	up, _ := effectstest.FaceUpPlane(g, f003Riptide.Oracle)
	f003NoChaosOnBlank(t, g, up, me.ID)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	for _, s := range slivers {
		if p, tg := effectstest.EffectivePTOf(t, g, s.InstanceID); p != 3 || tg != 3 {
			t.Errorf("your Sliver is %d/%d, want 3/3 (two Slivers)", p, tg)
		}
		if !effectstest.HasEffectiveKeyword(t, g, s.InstanceID, "haste") {
			t.Error("your Sliver lacks haste")
		}
	}
	if p, _ := effectstest.EffectivePTOf(t, g, theirs); p != 1 || effectstest.HasEffectiveKeyword(t, g, theirs, "haste") {
		t.Error("an opponent's Sliver was pumped")
	}
	if p, _ := effectstest.EffectivePTOf(t, g, other); p != 2 {
		t.Error("a non-Sliver was pumped")
	}
	_ = plane

	// The next planar controller's upkeep makes two more, for them.
	next := effectstest.ToNextUpkeep(t, g)
	f003Settle(t, g)
	if got := len(effectstest.S58Named(g, next.ID, "Sliver")); got != 2 {
		t.Errorf("%d Slivers for the next player after their upkeep, want 2", got)
	}
}

// --- Selesnya Loft Gardens -----------------------------------------------------

func TestF003SelesnyaLoftGardensDoublesTokensAndCounters(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f003Selesnya)
	effectstest.AdvanceToMain(t, g)
	_, opp := f003Seats(g)
	effectstest.MakeTokens(t, g, opp.ID, effects.TreasureToken(), 1)
	if got := effectstest.OnBattlefieldNamed(g, "Treasure"); got != 2 {
		t.Errorf("an opponent's effect made %d Treasures, want 2", got)
	}
	bear := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	effectstest.PutCounters(t, g, bear, game.CounterPlusOne, 1)
	if got := f003Counters(t, g, bear); got != 2 {
		t.Errorf("an opponent's creature got %d +1/+1 counters, want 2", got)
	}
}

func TestF003SelesnyaLoftGardensChaosAddsManaForYourLandsThisTurn(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f003Selesnya)
	effectstest.AdvanceToMain(t, g)
	me, _ := f003Seats(g)
	forest := effectstest.SeedLand(g, me.ID, "Forest", "Basic Land — Forest", "")
	island := effectstest.SeedLand(g, me.ID, "Island", "Basic Land — Island", "")
	plains := effectstest.SeedLand(g, me.ID, "Plains", "Basic Land — Plains", "")
	f003NoChaosOnBlank(t, g, plane, me.ID)

	effectstest.TapForMana(t, g, me.ID, plains)
	if got := effectstest.SortedPool(me); !reflect.DeepEqual(got, []string{"W"}) {
		t.Fatalf("before chaos the pool is %v, want {W}", got)
	}
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.TapForMana(t, g, me.ID, forest)
	if got := effectstest.SortedPool(me); !reflect.DeepEqual(got, []string{"G", "G", "W"}) {
		t.Fatalf("after chaos the Forest made %v, want {G}{G} beside the {W}", got)
	}
	// It is not tied to the plane.
	f003PlaneswalkAway(t, g, me.ID)
	effectstest.TapForMana(t, g, me.ID, island)
	if got := effectstest.SortedPool(me); !reflect.DeepEqual(got, []string{"G", "G", "U", "U", "W"}) {
		t.Fatalf("after planeswalking away the Island made %v, want {U}{U} more", got)
	}
	// It ends with the turn.
	effectstest.EndTurn(t, g)
	g.WithWriteLock(func() {
		for _, dt := range g.DelayedTriggers {
			if dt != nil && dt.ManaAdds == game.ManaAddsOneOfTheTypesProduced {
				t.Error("the mana trigger outlasted the turn")
			}
		}
	})
}

// --- Sokenzan ------------------------------------------------------------------

func TestF003SokenzanPumpsAndHastesEveryCreature(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f003Sokenzan)
	effectstest.AdvanceToMain(t, g)
	me, opp := f003Seats(g)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 1, 1)
	for _, id := range []uuid.UUID{mine, theirs} {
		if p, tg := effectstest.EffectivePTOf(t, g, id); p != map[uuid.UUID]int{mine: 3, theirs: 2}[id] || tg != p {
			t.Errorf("creature is %d/%d, want +1/+1", p, tg)
		}
		if !effectstest.HasEffectiveKeyword(t, g, id, "haste") {
			t.Error("a creature lacks haste")
		}
	}
	f003PlaneswalkAway(t, g, me.ID)
	if p, _ := effectstest.EffectivePTOf(t, g, mine); p != 2 || effectstest.HasEffectiveKeyword(t, g, mine, "haste") {
		t.Error("the bonus outlasted the plane")
	}
}

func TestF003SokenzanChaosInAMainPhaseUntapsAttackersAndAddsCombat(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f003Sokenzan)
	me, opp := f003Seats(g)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	idle := effectstest.PushVanillaCreature(g, me.ID, "Idle", 2, 2)
	effectstest.AttackWith(t, g, opp.ID, bear)
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(idle) })
	if !effectstest.IsTapped(g, bear) {
		t.Fatal("setup: the attacker is untapped")
	}
	f003NoChaosOnBlank(t, g, plane, me.ID)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.IsTapped(g, bear) {
		t.Error("a creature that attacked this turn is still tapped")
	}
	if !effectstest.IsTapped(g, idle) {
		t.Error("a creature that did not attack was untapped")
	}
	if next := effectstest.StepOnce(t, g); next.Step != game.StepBeginCombat {
		t.Fatalf("after the main phase: %+v, want an additional combat", next)
	}
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	if next := effectstest.StepOnce(t, g); next.Step != game.StepEnd {
		t.Errorf("after the additional main phase: %+v, want the end step", next)
	}
}

func TestF003SokenzanChaosOutsideAMainPhaseOnlyUntaps(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f003Sokenzan)
	me, opp := f003Seats(g)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.AttackWith(t, g, opp.ID, bear)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.IsTapped(g, bear) {
		t.Error("the attacker is still tapped")
	}
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	if next := effectstest.StepOnce(t, g); next.Step != game.StepEnd {
		t.Errorf("chaos at end of combat added phases: %+v, want the end step", next)
	}
}

// --- Stensia -------------------------------------------------------------------

func TestF003StensiaCountersACreatureTheFirstTimeItDamagesPlayers(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f003Stensia)
	effectstest.AdvanceToMain(t, g)
	me, opp := f003Seats(g)
	mine := effectstest.PushVanillaCreature(g, me.ID, "Mine", 2, 2)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Theirs", 2, 2)
	victim := effectstest.PushVanillaCreature(g, opp.ID, "Victim", 1, 5)

	// Damage to a creature is not damage to a player.
	effectstest.EmitNoncombatDamage(g, mine, victim, 1)
	f003Settle(t, g)
	if got := f003Counters(t, g, mine); got != 0 {
		t.Fatalf("damage to a creature put %d counters on it", got)
	}
	// Any player's creature, noncombat damage too.
	effectstest.EmitNoncombatDamage(g, theirs, me.ID, 1)
	f003Settle(t, g)
	if got := f003Counters(t, g, theirs); got != 1 {
		t.Fatalf("an opponent's creature has %d counters after first damaging a player, want 1", got)
	}
	// Two players at once from one creature is one trigger.
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: mine, Target: opp.ID, Amount: 1})
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: mine, Target: g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)].ID, Amount: 1})
	})
	g.RunStateChecksForTest()
	if n := effectstest.ItemsFromPlane(g, plane.InstanceID); n != 1 {
		t.Fatalf("%d triggers for one creature hitting two players at once, want 1", n)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := f003Counters(t, g, mine); got != 1 {
		t.Fatalf("your creature has %d counters, want 1", got)
	}
	// Not the first time this turn: nothing.
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	effectstest.EmitNoncombatDamage(g, mine, opp.ID, 1)
	effectstest.EmitNoncombatDamage(g, theirs, me.ID, 1)
	g.RunStateChecksForTest()
	if n := effectstest.ItemsFromPlane(g, plane.InstanceID); n != 0 {
		t.Fatalf("%d triggers for damage that is not the first this turn", n)
	}
	// Next turn it counts again.
	effectstest.EndTurn(t, g)
	effectstest.AdvanceToMain(t, g)
	effectstest.EmitNoncombatDamage(g, mine, opp.ID, 1)
	f003Settle(t, g)
	if got := f003Counters(t, g, mine); got != 2 {
		t.Errorf("your creature has %d counters after first damage on a new turn, want 2", got)
	}
}

func TestF003StensiaChaosGivesYourCreaturesAPing(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f003Stensia)
	effectstest.AdvanceToMain(t, g)
	me, opp := f003Seats(g)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	f003NoChaosOnBlank(t, g, plane, me.ID)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.ActivateCatalogAbility(opp.ID, theirs, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.PlayerRefs(me.ID)}); err == nil {
		t.Error("an opponent's creature got the ping")
	}
	life := effectstest.LifeOf(g, opp.ID)
	if err := g.ActivateCatalogAbility(me.ID, mine, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.PlayerRefs(opp.ID)}); err != nil {
		t.Fatalf("your creature has no ping: %v", err)
	}
	f003Settle(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != life-1 {
		t.Errorf("opponent life %d, want %d", got, life-1)
	}
	// Its first damage to a player this turn: Stensia's counter.
	if got := f003Counters(t, g, mine); got != 1 {
		t.Errorf("the pinging creature has %d counters, want 1", got)
	}
	late := effectstest.B12Creature(g, me.ID, "Late", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, late, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.PlayerRefs(opp.ID)}); err == nil {
		t.Error("a creature that arrived after the chaos ability got the ping")
	}
}

// --- Strixhaven ----------------------------------------------------------------

func TestF003StrixhavenGivesInstantsAndSorceriesDemonstrate(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f003Strix)
	effectstest.AdvanceToMain(t, g)
	me, opp := f003Seats(g)
	mine, theirs := me.Hand.Size(), opp.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Divination", "Sorcery", f003DivinationOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChoosePlayer(t, g, me.ID, opp)
	effectstest.PassPriorityAroundTable(t, g)
	// The spell and your copy draw four (the cast card was put in the hand
	// after it was counted); the opponent's copy draws them two.
	if got := me.Hand.Size(); got != mine+4 {
		t.Errorf("your hand %d, want %d", got, mine+4)
	}
	if got := opp.Hand.Size(); got != theirs+2 {
		t.Errorf("the chosen opponent's hand %d, want %d", got, theirs+2)
	}

	// An opponent's instant demonstrates too, and its caster is asked.
	effectstest.AppCastAsSeat(t, g, opp, "Shock", "Instant", f003ShockOracle, effectstest.PlayerRefs(me.ID))
	g.RunStateChecksForTest()
	if effectstest.AwaitTriggerPrompt(t, g, opp.ID) == nil {
		t.Fatal("an opponent's instant was not offered demonstrate")
	}
	effectstest.AnswerLatestTriggerPrompt(t, g, opp.ID, false)
	effectstest.PassPriorityAroundTable(t, g)

	// A creature spell does not demonstrate.
	effectstest.CastCatalogSpell(t, g, "Bear Cub", "Creature — Bear", "", nil)
	g.RunStateChecksForTest()
	if effectstest.LatestTriggerPromptFor(g, me.ID) != nil {
		t.Error("a creature spell was offered demonstrate")
	}
}

func TestF003StrixhavenChaosReturnsAnInstantOrSorceryCard(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f003Strix)
	effectstest.AdvanceToMain(t, g)
	me, opp := f003Seats(g)
	bolt := effectstest.PushGraveyardCardTyped(opp, "Their Bolt", "Instant")
	bear := effectstest.PushGraveyardCardTyped(opp, "Their Bear", "Creature — Bear")
	f003NoChaosOnBlank(t, g, plane, me.ID)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.PickTargetPrompt(t, g)
	if err := g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(bear)); err == nil {
		t.Fatal("a creature card was accepted as an instant or sorcery card")
	}
	effectstest.AnswerPickTarget(t, g, bolt)
	f003Settle(t, g)
	if !opp.Hand.Contains(bolt) {
		t.Error("the instant card is not in its owner's hand")
	}
	if me.Hand.Contains(bolt) {
		t.Error("the card went to the planar controller's hand")
	}
}

// --- Stronghold Furnace --------------------------------------------------------

func TestF003StrongholdFurnaceDoublesDamage(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f003Furnace)
	effectstest.AdvanceToMain(t, g)
	me, opp := f003Seats(g)
	src := effectstest.PushVanillaCreature(g, opp.ID, "Source", 1, 1)
	victim := effectstest.PushVanillaCreature(g, me.ID, "Victim", 1, 9)
	effectstest.Pr6Damage(t, g, src, victim, 2)
	if got := effectstest.Pr6Marked(g, victim); got != 4 {
		t.Errorf("2 damage marked %d, want 4", got)
	}

	f003NoChaosOnBlank(t, g, plane, me.ID)
	life := effectstest.LifeOf(g, opp.ID)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickPlayer(t, g, me.ID, opp.ID)
	f003Settle(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != life-2 {
		t.Errorf("opponent life %d, want %d (1 damage, doubled)", got, life-2)
	}
	f003PlaneswalkAway(t, g, me.ID)
	effectstest.Pr6Damage(t, g, src, victim, 1)
	if got := effectstest.Pr6Marked(g, victim); got != 5 {
		t.Errorf("after planeswalking away 1 more damage marked %d in all, want 5", got)
	}
}

// --- Ten Wizards Mountain ------------------------------------------------------

func TestF003TenWizardsMountainCountersOnEveryPlanarRoll(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f003TenWizard)
	effectstest.AdvanceToMain(t, g)
	me, opp := f003Seats(g)
	mine := effectstest.PushVanillaCreature(g, me.ID, "Mine", 2, 2)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Theirs", 2, 2)

	// A blank roll: the counter, and no chaos.
	rollBlank(t, g, me.ID)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, theirs)
	f003Settle(t, g)
	if got := f003Counters(t, g, theirs); got != 1 {
		t.Fatalf("the target has %d counters after a blank roll, want 1", got)
	}
	if effectstest.HasEffectiveKeyword(t, g, mine, "flying") {
		t.Fatal("a blank roll granted flying")
	}

	// An effect's chaos is not a roll of the planar die.
	g.WithWriteLock(func() { g.ChaosEnsuesForEffect(me.ID, plane.InstanceID) })
	g.RunStateChecksForTest()
	if n := effectstest.ItemsFromPlane(g, plane.InstanceID); n != 1 || effectstest.LatestPickTarget(g, me.ID) != nil {
		t.Fatalf("an effect's chaos made %d items or a target pick, want only the chaos ability", n)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, mine, "flying") {
		t.Error("your creature did not gain flying")
	}
	if effectstest.HasEffectiveKeyword(t, g, theirs, "flying") {
		t.Error("an opponent's creature gained flying")
	}
	if got := f003Counters(t, g, mine); got != 0 {
		t.Fatalf("an effect's chaos put %d counters", got)
	}

	// A chaos roll: both abilities.
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, mine)
	// Both are the planar controller's, and neither order shows (#8089).
	if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
		t.Errorf("a trigger-order prompt opened: %q", ch.TriggerOrderWhy)
	}
	f003Settle(t, g)
	if got := f003Counters(t, g, mine); got != 1 {
		t.Errorf("a chaos roll left %d counters on the target, want 1", got)
	}
}

// #8089: the chaos roll's counter and flying commute. The skipped batch
// and both answers give one game, on a creature that gains flying and on
// an opponent's that does not.
func TestF003TenWizardsMountainChaosRollOrdersGiveOneGame(t *testing.T) {
	play := func(t *testing.T, onMine bool, mode string) (asked bool, mineCounters, theirCounters int, mineFlies, theirsFlies bool) {
		g, _ := effectstest.NewPlaneGame(t, f003TenWizard)
		effectstest.AdvanceToMain(t, g)
		me, opp := f003Seats(g)
		mine := effectstest.PushVanillaCreature(g, me.ID, "Mine", 2, 2)
		theirs := effectstest.PushVanillaCreature(g, opp.ID, "Theirs", 2, 2)
		if mode != "" {
			if err := g.SetTriggerOrderPreference(me.ID, game.TriggerOrderAlways); err != nil {
				t.Fatal(err)
			}
		}
		rollChaos(t, g, me.ID)
		effectstest.PassPriorityAroundTable(t, g)
		target := theirs
		if onMine {
			target = mine
		}
		effectstest.AnswerPickTarget(t, g, target)
		if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
			asked = true
			order := append([]uuid.UUID(nil), ch.TriggerOrderIDs...)
			if mode == "reversed" {
				order[0], order[1] = order[1], order[0]
			}
			if err := g.ResolveTriggerOrder(ch.ID, ch.Chooser, order); err != nil {
				t.Fatal(err)
			}
		}
		f003Settle(t, g)
		return asked, f003Counters(t, g, mine), f003Counters(t, g, theirs),
			effectstest.HasEffectiveKeyword(t, g, mine, "flying"), effectstest.HasEffectiveKeyword(t, g, theirs, "flying")
	}
	for _, onMine := range []bool{true, false} {
		for _, mode := range []string{"", "offered", "reversed"} {
			asked, m, th, mf, tf := play(t, onMine, mode)
			if asked != (mode != "") {
				t.Errorf("mine %v, mode %q: asked %v", onMine, mode, asked)
			}
			if m+th != 1 || (m == 1) != onMine || !mf || tf {
				t.Errorf("mine %v, mode %q: counters %d and %d, flying %v and %v", onMine, mode, m, th, mf, tf)
			}
		}
	}
}
