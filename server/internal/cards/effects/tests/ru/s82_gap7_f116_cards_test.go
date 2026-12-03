package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f116_cards_test.go — S82 GAP7 batch f116 (#6479): perpetual
// changes (seam S7-04) and seek (S7-03): the Jumpstart 2021 and Historic
// Horizons cards.

const (
	f116GraspOracle      = "010b22f5-ea2f-4de2-b8b9-0439347a61d0"
	f116FreyaliseOracle  = "318f6f35-3e5b-4397-a9d1-2f830b08e07e"
	f116SanctifierOracle = "4387b6b4-661f-4a4b-adc9-8493b7c2a4e7"
	f116LongtuskOracle   = "8c5a08b7-7b1f-4ef4-9406-2f62b9f0c09d"
	f116PhoenixOracle    = "1ddfa356-9f8e-4052-a427-708bf48fc050"
	f116MentorOracle     = "c64f0dd6-50cc-48fa-a6bc-9153638632dc"
	f116FamiliarOracle   = "4e6747f8-abd4-4e97-a91e-17c7025a07ad"
	f116RingleaderOracle = "bc9cb8d1-9bbb-4b3f-82ef-ea0cd7e44e35"
	f116ScionOracle      = "a689fabe-24b6-4cc5-bab5-931edde6f451"
)

func TestF116EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f116GraspOracle: "Ethereal Grasp", f116FreyaliseOracle: "Freyalise, Skyshroud Partisan",
		f116SanctifierOracle: "Leonin Sanctifier", f116LongtuskOracle: "Longtusk Stalker",
		f116PhoenixOracle: "Managorger Phoenix", f116MentorOracle: "Mentor of Evos Isle",
		f116FamiliarOracle: "Plaguecrafter's Familiar", f116RingleaderOracle: "Reckless Ringleader",
		f116ScionOracle: "Scion of Shiv",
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

func f116Card(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func f116Hand(me *game.Player, name, typeLine string, p, tt int) uuid.UUID {
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: "{1}{G}", Power: p, Toughness: tt, Owner: me.ID, Controller: me.ID})
	return id
}

// --- the four "choose a creature card in your hand" creatures ---------------

func TestF116EntersChoosesAHandCreatureToGainAKeyword(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine, oracle, keyword string
	}{
		{"Leonin Sanctifier", "Creature — Cat Cleric", f116SanctifierOracle, "lifelink"},
		{"Mentor of Evos Isle", "Creature — Bird Wizard", f116MentorOracle, "flying"},
		{"Plaguecrafter's Familiar", "Creature — Rat", f116FamiliarOracle, "deathtouch"},
		{"Reckless Ringleader", "Creature — Goblin Rogue", f116RingleaderOracle, "haste"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me := g.Seats[g.Turn.ActiveSeat]
			for me.Hand.Size() > 0 {
				_, _ = me.Hand.PopTop()
			}
			// A hand with no creature card asks nothing.
			f116Hand(me, "Shock", "Instant", 0, 0)
			effectstest.CastCatalogSpell(t, g, tc.name, tc.typeLine, tc.oracle, nil)
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.PassPriorityAroundTable(t, g)
			if effectstest.ChooseCardsChoiceFor(g, me.ID) != nil {
				t.Fatal("a prompt with no creature card in hand")
			}
			bear := f116Hand(me, "Grizzly Bears", "Creature — Bear", 2, 2)
			elf := f116Hand(me, "Llanowar Elves", "Creature — Elf Druid", 1, 1)
			other := effectstest.CastCatalogSpell(t, g, tc.name, tc.typeLine, tc.oracle, nil)
			_ = other
			effectstest.PassPriorityAroundTable(t, g)
			pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
			if pick == nil {
				t.Fatal("no choose-cards prompt")
			}
			if len(pick.ChooseCards) != 2 || !slices.Contains(pick.ChooseCards, bear) || !slices.Contains(pick.ChooseCards, elf) {
				t.Fatalf("offered %v, want the two creature cards", pick.ChooseCards)
			}
			effectstest.AnswerChooseCards(t, g, me.ID, elf)
			effectstest.PassPriorityAroundTable(t, g)
			if !slices.Contains(f116Card(g, elf).Effective().Abilities, tc.keyword) {
				t.Errorf("the chosen card has %v, want %s", f116Card(g, elf).Effective().Abilities, tc.keyword)
			}
			if slices.Contains(f116Card(g, bear).Effective().Abilities, tc.keyword) {
				t.Error("the other creature card gained the keyword too")
			}
		})
	}
}

// --- Scion of Shiv ----------------------------------------------------------

func TestF116ScionOfShivGetsPlusOnePlusZeroEachActivation(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	scion := effectstest.B12Push(g, me.ID, "Scion of Shiv", "Creature — Dragon", f116ScionOracle, 3, 3)
	for i := 1; i <= 2; i++ {
		effectstest.B06AddMana(me, "R", "R", "R")
		if err := g.ActivateCatalogAbility(me.ID, scion, 0, game.ActivateAbilityParams{}); err != nil {
			t.Fatalf("activate %d: %v", i, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if c := f116Card(g, scion); c.CurrentPower() != 3+i || c.CurrentToughness() != 3 {
			t.Fatalf("after %d: %d/%d, want %d/3", i, c.CurrentPower(), c.CurrentToughness(), 3+i)
		}
	}
	// Perpetual: it survives a trip to the hand.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, scion); err != nil {
		t.Fatal(err)
	}
	if c := f116Card(g, scion); c.CurrentPower() != 5 {
		t.Errorf("in hand the Scion has power %d, want 5", c.CurrentPower())
	}
}

// --- Longtusk Stalker -------------------------------------------------------

func TestF116LongtuskStalkerPaysEnergyAndMayPumpAHandCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.CastCatalogSpell(t, g, "Longtusk Stalker", "Creature — Cat", f116LongtuskOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Counters[game.CounterEnergy]; got != 1 {
		t.Fatalf("energy after entering = %d, want 1", got)
	}
	var stalker uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Longtusk Stalker" {
			stalker = c.InstanceID
		}
	}
	if err := g.ActivateCatalogAbility(me.ID, stalker, 1, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("paid two energy with one")
	}
	g.WithWriteLock(func() { _ = g.AddPlayerCounterByForEffect(me.ID, me.ID, game.CounterEnergy, 3) })
	bear := f116Hand(me, "Grizzly Bears", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, stalker, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("no choice offered for the hand creature")
	}
	effectstest.AnswerChooseCards(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Counters[game.CounterEnergy]; got != 2 {
		t.Errorf("energy after paying = %d, want 2", got)
	}
	if dp, _ := f116Card(g, stalker).PerpetualPTDelta(); dp != 1 {
		t.Errorf("the Stalker's perpetual power change is %+d, want +1", dp)
	}
	if c := f116Card(g, bear); c.CurrentPower() != 3 {
		t.Errorf("the chosen card has power %d, want 3", c.CurrentPower())
	}
	// "You may": decline.
	if err := g.ActivateCatalogAbility(me.ID, stalker, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("second activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if c := f116Card(g, bear); c.CurrentPower() != 3 {
		t.Errorf("declining still changed the card: power %d", c.CurrentPower())
	}
	if dp, _ := f116Card(g, stalker).PerpetualPTDelta(); dp != 2 {
		t.Errorf("the Stalker's perpetual power change is %+d, want +2", dp)
	}
}

// --- Managorger Phoenix -----------------------------------------------------

func TestF116ManagorgerPhoenixCountsRedSymbolsAndReturnsAtFive(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	phoenix := effectstest.CondZoneGraveyardCard(t, g, me, "Managorger Phoenix", "Creature — Phoenix", "{R}{R}", f116PhoenixOracle)
	cast := func(cost string) {
		id := effectstest.HandSorcery(me, "Test Spell", cost)
		effectstest.B06AddMana(me, "R", "R", "R", "R")
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast %s: %v", cost, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	cast("{2}{R}")
	if got := f116Card(g, phoenix).Counters["flame"]; got != 1 {
		t.Fatalf("%d flame counters after {2}{R}, want 1", got)
	}
	cast("{R}{R}")
	cast("{1}{R/G}")
	if got := f116Card(g, phoenix).Counters["flame"]; got != 3 {
		t.Fatalf("%d flame counters after {R}{R} and a hybrid, want 3", got)
	}
	if _, onBF := effectstest.BattlefieldCard(g, phoenix); onBF {
		t.Fatal("returned early")
	}
	cast("{R}{R}")
	if got := f116Card(g, phoenix).Counters["flame"]; got != 5 {
		// returned already: counters are gone with the zone change
		if _, onBF := effectstest.BattlefieldCard(g, phoenix); !onBF {
			t.Fatalf("%d flame counters and still in the graveyard", got)
		}
	}
	c, onBF := effectstest.BattlefieldCard(g, phoenix)
	if !onBF {
		t.Fatal("Phoenix did not return at five flame counters")
	}
	if c.Counters["flame"] != 0 {
		t.Errorf("the returned Phoenix has %d flame counters", c.Counters["flame"])
	}
	if dp, dt := f116Card(g, phoenix).PerpetualPTDelta(); dp != 1 || dt != 1 {
		t.Errorf("perpetual change %+d/%+d, want +1/+1", dp, dt)
	}
	// On the battlefield it counts nothing more.
	cast("{R}{R}")
	if f116Card(g, phoenix).Counters["flame"] != 0 {
		t.Error("a flame counter went on the permanent")
	}
}

// --- Ethereal Grasp ---------------------------------------------------------

func TestF116EtherealGraspTapsAndKeepsItTapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	n := len(g.Seats)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%n]
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	effectstest.CastCatalogSpell(t, g, "Ethereal Grasp", "Instant", f116GraspOracle, []game.TargetRef{{Kind: game.TargetCard, ID: ogre}})
	effectstest.PassPriorityAroundTable(t, g)
	if c := f116Card(g, ogre); !c.Tapped {
		t.Fatal("the Ogre is not tapped")
	}
	effectstest.AdvanceToStepOf(t, g, (g.Turn.ActiveSeat+1)%n, game.StepUpkeep)
	if c := f116Card(g, ogre); !c.Tapped {
		t.Error("the Ogre untapped during its controller's untap step")
	}
	// The granted {8} ability untaps it.
	effectstest.B06AddMana(opp, "C", "C", "C", "C", "C", "C", "C", "C")
	rows := effectstest.ActivatedRowOf(t, g, opp.ID, ogre, 0)
	if rows.Label == "" {
		t.Fatal("the Ogre has no granted activated ability")
	}
	if err := g.ActivateCatalogAbility(opp.ID, ogre, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate the granted untap: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := f116Card(g, ogre); c.Tapped {
		t.Error("the {8} ability did not untap the Ogre")
	}
}

// --- Freyalise, Skyshroud Partisan ------------------------------------------

func TestF116FreyalisePlusOneUntapsAnElfAndPumpsARandomHandElf(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	frey := effectstest.PushWalkerForTest(g, me.ID, "Freyalise, Skyshroud Partisan", f116FreyaliseOracle, 4)
	effectstest.AdvanceToMain(t, g)
	elf := effectstest.B12Creature(g, me.ID, "Llanowar Elves", "Creature — Elf Druid", 1, 1)
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(elf) })
	handElf := f116Hand(me, "Elvish Mystic", "Creature — Elf Druid", 1, 1)
	handBear := f116Hand(me, "Grizzly Bears", "Creature — Bear", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, frey, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err == nil {
		t.Fatal("targeted a non-Elf")
	}
	if err := g.ActivateCatalogAbility(me.ID, frey, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: elf}}}); err != nil {
		t.Fatalf("+1: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := f116Card(g, elf); c.Tapped || c.CurrentPower() != 2 || c.CurrentToughness() != 2 {
		t.Errorf("the Elf: tapped %v, %d/%d; want untapped 2/2", c.Tapped, c.CurrentPower(), c.CurrentToughness())
	}
	if c := f116Card(g, handElf); c.CurrentPower() != 2 || c.CurrentToughness() != 2 {
		t.Errorf("the hand Elf is %d/%d, want 2/2", c.CurrentPower(), c.CurrentToughness())
	}
	if c := f116Card(g, handBear); c.CurrentPower() != 2 {
		t.Errorf("the hand Bear is %d/%d, want 2/2 unchanged", c.CurrentPower(), c.CurrentToughness())
	}
	if got := effectstest.LoyaltyCount(g, frey); got != 5 {
		t.Errorf("loyalty %d, want 5", got)
	}
}

func TestF116FreyaliseMinusOneSeeksAnElf(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	frey := effectstest.PushWalkerForTest(g, me.ID, "Freyalise, Skyshroud Partisan", f116FreyaliseOracle, 4)
	effectstest.AdvanceToMain(t, g)
	me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Library Elf", TypeLine: "Creature — Elf Warrior", Owner: me.ID, Controller: me.ID})
	me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Library Bear", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	hand := me.Hand.Size()
	if err := g.ActivateCatalogAbility(me.ID, frey, 1, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("-1: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Fatalf("hand %d, want %d", me.Hand.Size(), hand+1)
	}
	found := false
	for _, c := range me.Hand.Cards {
		if c.Name == "Library Elf" {
			found = true
		}
	}
	if !found {
		t.Error("the Elf was not sought")
	}
}

func TestF116FreyaliseMinusSixConjuresRegalForce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	frey := effectstest.PushWalkerForTest(g, me.ID, "Freyalise, Skyshroud Partisan", f116FreyaliseOracle, 6)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, frey, 2, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("-6: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	conjured := false
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Regal Force" && c.Controller == me.ID && c.Conjured {
			conjured = true
		}
	}
	if !conjured {
		t.Error("no conjured Regal Force on the battlefield")
	}
}
