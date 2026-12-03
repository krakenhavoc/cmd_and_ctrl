package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f118_cards_test.go — S82 GAP7 batch f118 (#6479): perpetual
// changes (seam S7-04): the Alchemy cards of The Brothers' War and Crimson Vow.

const (
	f118WelcomeOracle   = "eee0e016-8529-45b3-ab3d-0651ce08b6bd"
	f118AutomatonOracle = "f580bb85-819e-4aef-8e0a-75ad0a88e0a4"
	f118ProdigyOracle   = "6b40ccee-0ff3-4a19-8937-57002f5b0066"
	f118LegionOracle    = "32ca8503-b36a-48ee-9628-7d882a1f7597"
	f118PenregonOracle  = "2c483e01-7e07-46f3-be41-0dd987b76b5b"
	f118RattleOracle    = "c4dc8757-2b54-44ed-ba21-b3917f193085"
)

func TestF118EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f118WelcomeOracle: "Argivian Welcome", f118AutomatonOracle: "Forgefire Automaton",
		f118ProdigyOracle: "Hurkyl's Prodigy", f118LegionOracle: "Legion of Clay",
		f118PenregonOracle: "Penregon Besieged", f118RattleOracle: "Thought Rattle",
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

func f118Card(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func TestF118ArgivianWelcomeDestroysABigCreatureAndGivesAHandCardFlash(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMainForCost(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for me.Hand.Size() > 0 {
		_, _ = me.Hand.PopTop()
	}
	big := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 4)
	effectstest.HandCard(me, "Forest", "Basic Land — Forest")
	bear := effectstest.HandCard(me, "Grizzly Bears", "Creature — Bear")
	effectstest.CastCatalogSpell(t, g, "Argivian Welcome", "Instant", f118WelcomeOracle, []game.TargetRef{{Kind: game.TargetCard, ID: big}})
	effectstest.PassPriorityAroundTable(t, g)
	if _, alive := effectstest.BattlefieldCard(g, big); alive {
		t.Error("the 4/4 survived")
	}
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick != nil && len(pick.ChooseCards) != 1 {
		for _, id := range pick.ChooseCards {
			c, _ := effectstest.HandCardByID(g, me, id)
			t.Logf("offered %s %s", c.Name, c.TypeLine)
		}
		t.Fatalf("offered %v, want only the nonland card", pick.ChooseCards)
	}
	if pick != nil {
		effectstest.AnswerChooseCards(t, g, me.ID, bear)
	}
	if c := f118Card(g, bear); !slices.Contains(c.PerpetualKeywords, "flash") {
		t.Errorf("the chosen card has perpetual keywords %v, want flash", c.PerpetualKeywords)
	}
}

func TestF118ArgivianWelcomeRefusesACreatureWithPowerUnderFour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMainForCost(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	small := effectstest.B12Creature(g, opp.ID, "Imp", "Creature — Imp", 3, 3)
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Argivian Welcome", "Instant", f118WelcomeOracle, []game.TargetRef{{Kind: game.TargetCard, ID: small}}); err == nil {
		t.Error("targeted a creature with power 3")
	}
}

func TestF118ArgivianWelcomeWithNoTargetStillGivesFlash(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMainForCost(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	for me.Hand.Size() > 0 {
		_, _ = me.Hand.PopTop()
	}
	bear := effectstest.HandCard(me, "Grizzly Bears", "Creature — Bear")
	effectstest.CastCatalogSpell(t, g, "Argivian Welcome", "Instant", f118WelcomeOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if pick := effectstest.ChooseCardsChoiceFor(g, me.ID); pick != nil {
		effectstest.AnswerChooseCards(t, g, me.ID, bear)
	}
	if c := f118Card(g, bear); !slices.Contains(c.PerpetualKeywords, "flash") {
		t.Errorf("perpetual keywords %v, want flash", c.PerpetualKeywords)
	}
}

func TestF118HurkylsProdigyMakesATappedPowerstone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.CastCatalogSpell(t, g, "Hurkyl's Prodigy", "Creature — Human Soldier", f118ProdigyOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Powerstone" && c.Controller == me.ID {
			found = true
			if !c.Tapped {
				t.Error("the Powerstone entered untapped")
			}
		}
	}
	if !found {
		t.Error("no Powerstone token")
	}
}

func f118ProdigyAttack(t *testing.T, pay bool) (*game.Game, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	prodigy := effectstest.B12Push(g, me.ID, "Hurkyl's Prodigy", "Creature — Human Soldier", f118ProdigyOracle, 1, 4)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	effectstest.B06AddMana(me, "C", "C")
	if err := g.DeclareAttacker(prodigy, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, pay)
	effectstest.PassPriorityAroundTable(t, g)
	return g, prodigy
}

func TestF118HurkylsProdigyPaidGetsPlusTwoAndCantBeBlocked(t *testing.T) {
	g, prodigy := f118ProdigyAttack(t, true)
	if dp, dt := f118Card(g, prodigy).PerpetualPTDelta(); dp != 2 || dt != 0 {
		t.Errorf("perpetual change %+d/%+d, want +2/+0", dp, dt)
	}
	if f118Card(g, prodigy).Effective().Restrictions&game.CantBeBlocked == 0 {
		t.Error("the Prodigy can be blocked after paying")
	}
}

func TestF118HurkylsProdigyUnpaidGetsNothing(t *testing.T) {
	g, prodigy := f118ProdigyAttack(t, false)
	if dp, _ := f118Card(g, prodigy).PerpetualPTDelta(); dp != 0 {
		t.Errorf("perpetual power change %+d without paying", dp)
	}
	if f118Card(g, prodigy).Effective().Restrictions&game.CantBeBlocked != 0 {
		t.Error("the Prodigy can't be blocked without paying")
	}
}

func TestF118LegionOfClayGivesTrampleAndGrowsOnANontokenArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Legion of Clay", "Enchantment", f118LegionOracle, 0, 0)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if !effectstest.HasAbility(effectstest.EffectiveAbilities(t, g, bear), "trample") {
		t.Error("creatures you control lack trample")
	}
	// A token artifact does nothing.
	if err := g.CreateTokenForEffect(me.ID, effects.TreasureToken(), 1); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if dp, _ := f118Card(g, bear).PerpetualPTDelta(); dp != 0 {
		t.Fatalf("a Treasure token grew the Bear: %+d", dp)
	}
	art := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: art, Name: "Trinket", TypeLine: "Artifact", Owner: me.ID, Controller: me.ID})
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, art); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if dp, dt := f118Card(g, bear).PerpetualPTDelta(); dp != 1 || dt != 1 {
		t.Errorf("the Bear's perpetual change is %+d/%+d, want +1/+1", dp, dt)
	}
}

func TestF118PenregonBesiegedShrinksTheWeakestOpposingCreatureAndSacrificesWhenAlone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 1, 1)
	weak := effectstest.B12Creature(g, opp.ID, "Imp", "Creature — Imp", 2, 2)
	strong := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 4)
	effectstest.B12Push(g, me.ID, "Penregon Besieged", "Enchantment", f118PenregonOracle, 0, 0)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if dp, dt := f118Card(g, weak).PerpetualPTDelta(); dp != -1 || dt != -1 {
		t.Errorf("the weakest creature's change is %+d/%+d, want -1/-1", dp, dt)
	}
	if dp, _ := f118Card(g, strong).PerpetualPTDelta(); dp != 0 {
		t.Error("the stronger creature shrank")
	}
	if dp, _ := f118Card(g, mine).PerpetualPTDelta(); dp != 0 {
		t.Error("your own creature shrank")
	}
}

func TestF118PenregonBesiegedIsSacrificedWhenOpponentsControlNoCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 1, 1)
	weak := effectstest.B12Creature(g, opp.ID, "Imp", "Creature — Imp", 2, 2)
	pen := effectstest.B12Push(g, me.ID, "Penregon Besieged", "Enchantment", f118PenregonOracle, 0, 0)
	if n := effectstest.StStateItems(g, pen, "Penregon Besieged"); n != 0 {
		t.Fatalf("%d state-trigger items while an opposing creature is on the battlefield", n)
	}
	effectstest.StDestroy(t, g, weak)
	if n := effectstest.StStateItems(g, pen, "Penregon Besieged"); n != 1 {
		t.Fatalf("%d state-trigger items after the last opposing creature went, want 1", n)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if _, alive := effectstest.BattlefieldCard(g, pen); alive {
		t.Error("Penregon Besieged stayed with no opposing creatures")
	}
}

func TestF118ForgefireAutomatonReturnsAWeakerCreatureWithItsBasePower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Forgefire Automaton", "Artifact Creature — Construct", f118AutomatonOracle, 8, 5)
	small := uuid.New()
	big := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: small, Name: "Grub", TypeLine: "Creature — Insect", Power: 1, Toughness: 6, Owner: me.ID, Controller: me.ID})
	me.Graveyard.PushTop(game.Card{InstanceID: big, Name: "Titan", TypeLine: "Creature — Giant", Power: 9, Toughness: 9, Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToStepOf(t, g, 0, game.StepUpkeep)
	effectstest.AnswerPickTarget(t, g, small)
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, small)
	if !ok {
		t.Fatal("the Grub did not return")
	}
	if p := f118Card(g, small).CurrentPower(); p != 8 || c.Toughness != 6 {
		t.Errorf("the Grub is %d/%d, want 8/6", p, c.Toughness)
	}
	if !me.Graveyard.Contains(big) {
		t.Error("the Titan (power 9, not less than 8) left the graveyard")
	}
}

func TestF118ThoughtRattleExilesAndWithThresholdSeeksARatThatCostsLess(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMainForCost(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for me.Hand.Size() > 0 {
		_, _ = me.Hand.PopTop()
	}
	for i := 0; i < 7; i++ {
		me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	}
	rat := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: rat, Name: "Sewer Rat", TypeLine: "Creature — Rat", ManaCost: "{2}{B}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	ids := effectstest.RevealHand(opp, effectstest.RhForest(), effectstest.RhBolt())
	life := me.Life
	effectstest.CastCatalogSpell(t, g, "Thought Rattle", "Sorcery", f118RattleOracle, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.OpenVariant(t, g)
	if len(pick.DiscardOptions) != 1 || pick.DiscardOptions[0] != ids[1] {
		t.Fatalf("offered %v, want only the nonland card", pick.DiscardOptions)
	}
	if err := g.ResolvePendingChoice(pick.ID, me.ID, []uuid.UUID{ids[1]}); err != nil {
		t.Fatal(err)
	}
	if !g.Exile.Contains(ids[1]) {
		t.Error("the chosen card was not exiled")
	}
	if !me.Hand.Contains(rat) {
		t.Fatal("the Rat was not sought into the hand")
	}
	c := f118Card(g, rat)
	if len(c.Perpetual) != 1 || c.Perpetual[0].Mod.Kind != game.ModPerpetualCostLess {
		t.Errorf("perpetual changes %+v, want one cost reduction", c.Perpetual)
	}
	if me.Life != life+1 {
		t.Errorf("life %d, want %d (one Rat in hand)", me.Life, life+1)
	}
}

func TestF118ThoughtRattleWithoutThresholdSeeksNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMainForCost(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for me.Hand.Size() > 0 {
		_, _ = me.Hand.PopTop()
	}
	rat := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: rat, Name: "Sewer Rat", TypeLine: "Creature — Rat", Owner: me.ID, Controller: me.ID})
	ids := effectstest.RevealHand(opp, effectstest.RhBolt())
	effectstest.CastCatalogSpell(t, g, "Thought Rattle", "Sorcery", f118RattleOracle, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.OpenVariant(t, g)
	if err := g.ResolvePendingChoice(pick.ID, me.ID, []uuid.UUID{ids[0]}); err != nil {
		t.Fatal(err)
	}
	if me.Hand.Contains(rat) {
		t.Error("a Rat was sought without threshold")
	}
}
