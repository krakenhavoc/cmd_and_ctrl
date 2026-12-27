package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f017_test.go — Unfinity Attractions and Employees (S82 gap7
// batch f017): each card driven through the engine's open, visit and
// combat.

const (
	f017MerryGoRound  = "fab271da-bc9b-44fa-b3db-fb2dfd2724b0"
	f017QuickFixer    = "a4f50771-4a10-4d5d-a7c4-0e24c873a0ae"
	f017SoulSwindler  = "52d90fc8-bd72-432b-a6f8-d4bf6398c50d"
	f017Spinnerette   = "9372f286-5ea6-4abb-b695-1ad5f46efe34"
	f017SquirrelSquat = "7af6b952-9e53-4f5d-ba6f-d31b42e91bbe"
	f017PickABeeble   = "43ce339e-c595-4215-bdb3-d93d0808417e"
	f017PushYourLuck  = "04b0d194-4263-44e5-979d-40f793cc1ba0"
	f017MotionSick    = "d0bb7a44-f93b-4acb-b69f-81efe0a3ae2d"
)

func f017Names(t *testing.T) {
	t.Helper()
	for oracle, name := range map[string]string{
		f017MerryGoRound: "Merry-Go-Round", f017QuickFixer: "Quick Fixer", f017SoulSwindler: "Soul Swindler",
		f017Spinnerette: "Spinnerette, Arachnobat", f017SquirrelSquat: "Squirrel Squatters",
		f017PickABeeble: "Pick-a-Beeble", f017PushYourLuck: "Push Your Luck", f017MotionSick: "Motion Sickness",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v, %+v", name, ok, spec.Name)
		}
	}
}

func TestF017CardsAreRegisteredFull(t *testing.T) { f017Names(t) }

func TestF017MerryGoRoundGivesSmallCreaturesHorsemanship(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, them := g.Seats[0], g.Seats[1]
	small := effectstest.PushVanillaCreature(g, me.ID, "Small", 2, 2)
	big := effectstest.PushVanillaCreature(g, me.ID, "Big", 3, 3)
	theirs := effectstest.PushVanillaCreature(g, them.ID, "Theirs", 1, 1)
	effectstest.PushAttraction(g, me.ID, "Merry-Go-Round", f017MerryGoRound, effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, small, "horsemanship") {
		t.Error("a creature with power 2 gains horsemanship")
	}
	if effectstest.HasEffectiveKeyword(t, g, big, "horsemanship") {
		t.Error("a creature with power 3 does not")
	}
	if effectstest.HasEffectiveKeyword(t, g, theirs, "horsemanship") {
		t.Error("an opponent's creature does not")
	}
}

func TestF017QuickFixerOpensAnAttractionOnCombatDamageToAPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	deck := effectstest.AttractionCard(me.ID, "Filler Attraction", "", 1)
	g.WithWriteLock(func() {
		me.AttractionDeck = &game.Zone{Kind: game.ZoneCommand, Owner: me.ID}
		me.AttractionDeck.PushTop(deck)
	})
	fixer := effectstest.B12Push(g, me.ID, "Quick Fixer", "Creature — Azra Employee", f017QuickFixer, 2, 3)
	if !effectstest.HasKeywordOnBattlefield(t, g, fixer, "menace") {
		t.Error("Quick Fixer has no menace")
	}
	effectstest.DealCombatDamageToPlayer(g, fixer, them.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindBattlefieldCardForTest(g, deck.InstanceID); c == nil || c.Controller != me.ID {
		t.Fatalf("the Attraction was not opened: %+v", c)
	}
}

func TestF017QuickFixerIgnoresDamageToACreatureAndOthersDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	deck := effectstest.AttractionCard(me.ID, "Filler Attraction", "", 1)
	g.WithWriteLock(func() {
		me.AttractionDeck = &game.Zone{Kind: game.ZoneCommand, Owner: me.ID}
		me.AttractionDeck.PushTop(deck)
	})
	effectstest.B12Push(g, me.ID, "Quick Fixer", "Creature — Azra Employee", f017QuickFixer, 2, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.DealCombatDamageToPlayer(g, bear, them.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldCardForTest(g, deck.InstanceID) != nil {
		t.Error("another creature's damage opened an Attraction")
	}
}

func TestF017SoulSwindlerIsIndestructibleOnlyAfterAVisit(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	swindler := effectstest.B12Push(g, me.ID, "Soul Swindler", "Creature — Demon Employee", f017SoulSwindler, 5, 3)
	if effectstest.HasEffectiveKeyword(t, g, swindler, "indestructible") {
		t.Fatal("indestructible before any visit")
	}
	effectstest.PushAttraction(g, me.ID, "Roller Coaster", "6efcf15a-2204-486f-9cff-7311054dcee0", effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, swindler, "indestructible") {
		t.Error("not indestructible after visiting an Attraction this turn")
	}
	// An opponent's visit is not yours.
	g2 := effectstest.InMainPhase(t)
	swindler2 := effectstest.B12Push(g2, g2.Seats[0].ID, "Soul Swindler", "Creature — Demon Employee", f017SoulSwindler, 5, 3)
	effectstest.PushAttraction(g2, g2.Seats[1].ID, "Roller Coaster", "6efcf15a-2204-486f-9cff-7311054dcee0", effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g2, g2.Seats[1].ID)
	effectstest.FrSettle(t, g2)
	if effectstest.HasEffectiveKeyword(t, g2, swindler2, "indestructible") {
		t.Error("an opponent's visit gave indestructible")
	}
}

func TestF017SoulSwindlerOpensAnAttractionOnEntry(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	deck := effectstest.AttractionCard(me.ID, "Filler Attraction", "", 1)
	g.WithWriteLock(func() {
		me.AttractionDeck = &game.Zone{Kind: game.ZoneCommand, Owner: me.ID}
		me.AttractionDeck.PushTop(deck)
	})
	effectstest.CastAndResolveCreature(t, g, "Soul Swindler", "Creature — Demon Employee", f017SoulSwindler)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldCardForTest(g, deck.InstanceID) == nil {
		t.Error("the Attraction was not opened")
	}
}

func TestF017SpinneretteGrowsWithThreeAttractions(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	spin := effectstest.B12Push(g, me.ID, "Spinnerette, Arachnobat", "Legendary Creature — Spider Performer", f017Spinnerette, 2, 4)
	for i := 0; i < 2; i++ {
		effectstest.PushAttraction(g, me.ID, "Filler Attraction", "", 1)
	}
	g.BumpLayerVersionForTest()
	if p := effectstest.EffectivePower(t, g, spin); p != 2 || effectstest.HasEffectiveKeyword(t, g, spin, "menace") {
		t.Fatalf("two Attractions: power %d", p)
	}
	effectstest.PushAttraction(g, me.ID, "Filler Attraction", "", 1)
	g.BumpLayerVersionForTest()
	if p := effectstest.EffectivePower(t, g, spin); p != 4 || !effectstest.HasEffectiveKeyword(t, g, spin, "menace") {
		t.Errorf("three Attractions: power %d, want 4 with menace", p)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, spin, "reach") {
		t.Error("no reach")
	}
	// Only your own Attractions count.
	g2 := effectstest.InMainPhase(t)
	spin2 := effectstest.B12Push(g2, g2.Seats[0].ID, "Spinnerette, Arachnobat", "Legendary Creature — Spider Performer", f017Spinnerette, 2, 4)
	for i := 0; i < 3; i++ {
		effectstest.PushAttraction(g2, g2.Seats[1].ID, "Filler Attraction", "", 1)
	}
	g2.BumpLayerVersionForTest()
	if p := effectstest.EffectivePower(t, g2, spin2); p != 2 {
		t.Errorf("an opponent's Attractions pumped it to %d", p)
	}
}

func TestF017SquirrelSquattersMakesASquirrelPerAttractionVisited(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, them := g.Seats[0], g.Seats[1]
	effectstest.PushAttraction(g, me.ID, "Roller Coaster", "6efcf15a-2204-486f-9cff-7311054dcee0", effectstest.EveryNumber...)
	effectstest.PushAttraction(g, me.ID, "Kiddie Coaster", "c99ce798-e332-4672-8fba-6da74ab14582", effectstest.EveryNumber...)
	effectstest.PushAttraction(g, me.ID, "Unlit", "", 0)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g)
	squat := effectstest.B12Push(g, me.ID, "Squirrel Squatters", "Creature — Squirrel", f017SquirrelSquat, 4, 4)
	effectstest.DeclareAttack(t, g, them.ID, squat)
	effectstest.PassAndSettleAttackSplit(t, g, me.ID)
	n := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Squirrel" && c.Controller == me.ID {
				n++
				if !c.Tapped || c.AttackingTarget != them.ID {
					t.Errorf("Squirrel tapped=%v attacking=%v", c.Tapped, c.AttackingTarget)
				}
			}
		}
	})
	if n != 2 {
		t.Errorf("%d Squirrels, want one per Attraction visited (2)", n)
	}
}

func TestF017SquirrelSquattersWithNoVisitsMakesNothing(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, them := g.Seats[0], g.Seats[1]
	squat := effectstest.B12Push(g, me.ID, "Squirrel Squatters", "Creature — Squirrel", f017SquirrelSquat, 4, 4)
	effectstest.DeclareAttack(t, g, them.ID, squat)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.FrTokens(g, me.ID, "Squirrel"); n != 0 {
		t.Errorf("%d Squirrels with no Attraction visited", n)
	}
}

// pickABeebleTable is a main-phase table where Pick-a-Beeble (instance id)
// is on the battlefield and the next d6 from it shows `natural`.
func f017Beeble(t *testing.T, natural int) (*game.Game, uuid.UUID) {
	t.Helper()
	id := uuid.New()
	key := effectstest.D5681Key(t, id, 6, 1, func(r []int) bool { return r[0] == natural })
	g := effectstest.NewCatalogGame(t)
	g.SetRNGKeyForTest(key)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	c := effectstest.AttractionCard(g.Seats[0].ID, "Pick-a-Beeble", f017PickABeeble, effectstest.EveryNumber...)
	c.InstanceID = id
	g.WithWriteLock(func() { g.Battlefield.PushTop(c) })
	return g, id
}

func TestF017PickABeebleCountsLuckAndMakesATreasure(t *testing.T) {
	g, id := f017Beeble(t, 4)
	me := g.Seats[0]
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g)
	c := effectstest.FindBattlefieldCardForTest(g, id)
	if c == nil || c.Counters["luck"] != 4 {
		t.Fatalf("luck counters: %+v", c)
	}
	if n := effectstest.CountTreasuresControlledBy(g, me.ID); n != 1 {
		t.Errorf("%d Treasures, want 1", n)
	}
}

func TestF017PickABeebleClaimsThePrizeAtSixLuckCounters(t *testing.T) {
	g, id := f017Beeble(t, 3)
	me := g.Seats[0]
	deck := effectstest.AttractionCard(me.ID, "Filler Attraction", "", 1)
	g.WithWriteLock(func() {
		me.AttractionDeck = &game.Zone{Kind: game.ZoneCommand, Owner: me.ID}
		me.AttractionDeck.PushTop(deck)
		_ = g.AddCounterForEffect(id, "luck", 3)
	})
	from := len(g.Events)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g)
	if effectstest.FindBattlefieldCardForTest(g, id) != nil {
		t.Error("Pick-a-Beeble was not sacrificed")
	}
	if me.Junkyard == nil || !me.Junkyard.Contains(id) {
		t.Error("Pick-a-Beeble did not go to the junkyard")
	}
	if n := effectstest.CountTreasuresControlledBy(g, me.ID); n != 3 {
		t.Errorf("%d Treasures, want 1 from the visit and 2 from the prize", n)
	}
	if effectstest.FindBattlefieldCardForTest(g, deck.InstanceID) == nil {
		t.Error("the prize did not open an Attraction")
	}
	claimed := 0
	g.ReadSnapshot(func() {
		for _, ev := range g.Events[from:] {
			if ev.Kind == game.EventClaimPrize && ev.Actor == me.ID && ev.CardID == id {
				claimed++
			}
		}
	})
	if claimed != 1 {
		t.Errorf("%d claim announcements, want 1", claimed)
	}
}

func TestF017PickABeebleBelowSixClaimsNothing(t *testing.T) {
	g, id := f017Beeble(t, 2)
	me := g.Seats[0]
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(id, "luck", 3) })
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g)
	c := effectstest.FindBattlefieldCardForTest(g, id)
	if c == nil || c.Counters["luck"] != 5 {
		t.Fatalf("5 luck counters expected, got %+v", c)
	}
	if n := effectstest.CountTreasuresControlledBy(g, me.ID); n != 1 {
		t.Errorf("%d Treasures, want 1", n)
	}
}

// f017Library gives `p` a library of cards with the given mana values,
// the first of them on top.
func f017Library(g *game.Game, p *game.Player, values ...int) []uuid.UUID {
	var ids []uuid.UUID
	g.WithWriteLock(func() {
		p.Library = &game.Zone{Kind: game.ZoneLibrary, Owner: p.ID}
		for i := len(values) - 1; i >= 0; i-- {
			c := game.Card{InstanceID: uuid.New(), Name: "Card", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID}
			if values[i] > 0 {
				c.ManaCost = "{" + string(rune('0'+values[i])) + "}"
			}
			p.Library.PushTop(c)
		}
		for i := len(p.Library.Cards) - 1; i >= 0; i-- {
			ids = append(ids, p.Library.Cards[i].InstanceID)
		}
	})
	return ids
}

func f017Visit(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID) {
	t.Helper()
	c := effectstest.AttractionCard(me.ID, "Push Your Luck", f017PushYourLuck, effectstest.EveryNumber...)
	c.InstanceID = id
	g.WithWriteLock(func() { g.Battlefield.PushTop(c) })
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
}

func TestF017PushYourLuckStopsAtSevenAndClaimsThePrize(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	ids := f017Library(g, me, 3, 4, 5)
	deck := effectstest.AttractionCard(me.ID, "Filler Attraction", "", 1)
	g.WithWriteLock(func() {
		me.AttractionDeck = &game.Zone{Kind: game.ZoneCommand, Owner: me.ID}
		me.AttractionDeck.PushTop(deck)
	})
	id := uuid.New()
	f017Visit(t, g, me, id)
	effectstest.AnswerMayChoice(t, g, me.ID, true) // reveal the 4 (total 7)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, false) // stop at exactly 7
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	var bear *game.Card
	g.ReadSnapshot(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].Name == "Teddy Bear" && g.Battlefield.Cards[i].Controller == me.ID {
				c := g.Battlefield.Cards[i]
				bear = &c
			}
		}
	})
	if bear == nil {
		t.Fatal("no Teddy Bear")
	}
	if bear.Counters[game.CounterPlusOne] != 5 || bear.CurrentPower() != 7 {
		t.Errorf("Teddy Bear counters %d power %d, want 5 counters and 7 power", bear.Counters[game.CounterPlusOne], bear.CurrentPower())
	}
	if !effectstest.HasEffectiveKeyword(t, g, bear.InstanceID, "haste") {
		t.Error("the Teddy Bear has no haste")
	}
	if effectstest.FindBattlefieldCardForTest(g, id) != nil || me.Junkyard == nil || !me.Junkyard.Contains(id) {
		t.Error("Push Your Luck was not sacrificed to the junkyard")
	}
	if effectstest.FindBattlefieldCardForTest(g, deck.InstanceID) == nil {
		t.Error("the prize did not open an Attraction")
	}
	if me.Library.Size() != len(ids) {
		t.Errorf("library %d, want the revealed cards still in it (%d)", me.Library.Size(), len(ids))
	}
}

func TestF017PushYourLuckUnderSevenMakesABearButNoPrize(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	f017Library(g, me, 3, 2, 5)
	id := uuid.New()
	f017Visit(t, g, me, id)
	effectstest.AnswerMayChoice(t, g, me.ID, false) // stop at 3
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.FrTokens(g, me.ID, "Teddy Bear"); n != 1 {
		t.Errorf("%d Teddy Bears, want 1", n)
	}
	if effectstest.FindBattlefieldCardForTest(g, id) == nil {
		t.Error("the Attraction was sacrificed without a prize")
	}
}

func TestF017PushYourLuckOverSevenMakesNothing(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	f017Library(g, me, 5, 4, 1)
	id := uuid.New()
	f017Visit(t, g, me, id)
	effectstest.AnswerMayChoice(t, g, me.ID, true) // 9
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.FrTokens(g, me.ID, "Teddy Bear"); n != 0 {
		t.Errorf("%d Teddy Bears after going over 7", n)
	}
}

func TestF017MotionSicknessTapsAndLocksTheCreature(t *testing.T) {
	g := effectstest.InMainPhase(t)
	them := g.Seats[1]
	bear := effectstest.PushVanillaCreature(g, them.ID, "Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Motion Sickness", "Enchantment — Aura", f017MotionSick, effectstest.B16TargetCard(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.IsTapped(g, bear) {
		t.Fatal("the enchanted creature was not tapped as the Aura entered")
	}
}

func TestF017MotionSicknessMovesToATappedCreatureOnAVisit(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, them := g.Seats[0], g.Seats[1]
	first := effectstest.PushVanillaCreature(g, them.ID, "First", 2, 2)
	second := effectstest.PushVanillaCreature(g, them.ID, "Second", 2, 2)
	untapped := effectstest.PushVanillaCreature(g, them.ID, "Untapped", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Motion Sickness", "Enchantment — Aura", f017MotionSick, effectstest.B16TargetCard(first))
	effectstest.PassPriorityAroundTable(t, g)
	aura := f017ByName(g, "Motion Sickness")
	if aura == nil || !aura.IsAttachedTo(first) {
		t.Fatalf("the Aura is not on the first creature: %+v", aura)
	}
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == second {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	effectstest.PushAttraction(g, me.ID, "Filler Attraction", "", effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestPickTarget(g, me.ID)
	if pick == nil {
		t.Fatal("no target prompt for the visit trigger")
	}
	if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: untapped}); err == nil {
		t.Error("an untapped creature was accepted as the target")
	}
	effectstest.PickTriggerTarget(t, g, me.ID, second)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if aura = f017ByName(g, "Motion Sickness"); aura == nil || !aura.IsAttachedTo(second) {
		t.Error("the Aura did not move to the tapped creature")
	}
}

// f017ByName is the first battlefield card with that name.
func f017ByName(g *game.Game, name string) *game.Card {
	var out *game.Card
	g.ReadSnapshot(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].Name == name {
				c := g.Battlefield.Cards[i]
				out = &c
				return
			}
		}
	})
	return out
}
