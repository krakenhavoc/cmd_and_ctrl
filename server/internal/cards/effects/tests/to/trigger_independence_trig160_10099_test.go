package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_trig160_10099_test.go — #10099, rows trig158's
// trigger-order audit left asking where the order can't matter. Each was
// a closure, so its batch asked "can't compare <card>'s trigger":
//   - Mirko, Obsessive Theorist's end-step return (ReturnTargetWithACounter);
//   - Kari Zev, Skyship Raider's Ragavan
//     (TappedAttackingTokensExiledAtEndOfCombat);
//   - Strong, the Brutish Thespian's enrage, whose rad counters now declare
//     a player counter and whose own +1/+1 counters no longer count as a
//     rules change (ReadsOnlySourceController);
//   - Purestrain Genestealer's "you may remove a +1/+1 counter"
//     (MayRemoveAPlusOneCounterToSearchBasicLand).

// t160GraveCreature puts a creature card of the given power in p's
// graveyard and returns it.
func t160GraveCreature(p *game.Player, name string, power int) uuid.UUID {
	id := uuid.New()
	p.Graveyard.PushTop(game.Card{InstanceID: id, Owner: p.ID, Controller: p.ID, Name: name,
		TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: power, Toughness: 2})
	return id
}

// t160MirkoEndStep has seat 0 the monarch with Mirko (three +1/+1
// counters) and a 2/2 creature card in its graveyard, and moves to its end
// step: Mirko's return (targeting the card) beside the monarch's draw.
func t160MirkoEndStep(t *testing.T, setup func(g *game.Game, me *game.Player)) (*game.Game, *game.Player, *game.PendingChoice, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	mirko := effectstest.B12Push(g, me.ID, "Mirko, Obsessive Theorist", "Legendary Creature — Vampire Detective", effectstest.OracleByName("Mirko, Obsessive Theorist"), 1, 3)
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(mirko, game.CounterPlusOne, 3) })
	bear := t160GraveCreature(me, "Grizzly Bears", 2)
	if setup != nil {
		setup(g, me)
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	var first *game.PendingChoice
	for i := 0; i < 64; i++ {
		answered := false
		for _, c := range g.PendingChoices {
			if c == nil {
				continue
			}
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				if first == nil {
					cp := *c
					first = &cp
				}
				if err := g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs); err != nil {
					t.Fatalf("order: %v", err)
				}
				answered = true
			case game.PendingChoicePickTarget:
				if err := g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetCard, ID: bear}); err != nil {
					t.Fatalf("target: %v", err)
				}
				answered = true
			}
			if answered {
				break
			}
		}
		if !answered {
			break
		}
	}
	return g, me, first, bear
}

// Mirko's return beside Breeding Pit's Thrull: the target was chosen as
// the trigger went on the stack (CR 603.3d), the Thrull changes neither it
// nor Mirko's power, and the Bear returns either way. On develop it asked
// "can't compare Mirko's trigger".
func TestMirkosReturnBesideAThrullDoesNotAsk(t *testing.T) {
	g, me, ch, bear := t160MirkoEndStep(t, func(g *game.Game, me *game.Player) {
		effectstest.PushCatalogPermanent(g, me.ID, "Breeding Pit", "Enchantment", effectstest.OracleByName("Breeding Pit"), false)
	})
	if ch != nil {
		t.Fatalf("Mirko's return beside Breeding Pit's Thrull asked: %q", ch.TriggerOrderWhy)
	}
	t160Resolve(t, g)
	c, ok := g.LookupCardForEffect(bear)
	if !ok || !g.Battlefield.Contains(bear) {
		t.Fatal("the Bear did not return")
	}
	if c.Counters[game.CounterFinality] != 1 {
		t.Errorf("the Bear has %d finality counters, want 1", c.Counters[game.CounterFinality])
	}
	thrulls := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() && c.HasSubtypeWord("Thrull") {
			thrulls++
		}
	}
	if thrulls != 1 {
		t.Errorf("%d Thrulls, want 1", thrulls)
	}
}

// Beside the monarch's draw it still asks, now for the "you may" alone:
// whether to return the card is decided as Mirko's trigger resolves, and
// the drawn card is what its controller would know by then (#7821).
func TestMirkosReturnBesideTheMonarchsDrawAsksOnlyForTheMay(t *testing.T) {
	_, _, ch, _ := t160MirkoEndStep(t, func(g *game.Game, me *game.Player) {
		if err := g.SetMonarch(me.ID); err != nil {
			t.Fatal(err)
		}
	})
	if ch == nil {
		t.Fatal("Mirko's \"you may\" beside the monarch's draw must ask")
	}
	if !strings.Contains(ch.TriggerOrderWhy, "you may") {
		t.Errorf("asked for another reason: %q", ch.TriggerOrderWhy)
	}
}

// t160Resolve passes priority until the stack is empty, answering "yes"
// to every "you may".
func t160Resolve(t *testing.T, g *game.Game) {
	t.Helper()
	for i := 0; i < 64 && !effectstest.StackFullyEmpty(g); i++ {
		answered := false
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceTriggerPrompt {
				if err := g.ResolveTriggerPrompt(c.ID, c.Chooser, true); err != nil {
					t.Fatalf("may: %v", err)
				}
				answered = true
				break
			}
		}
		if !answered {
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
}

// t160KariZevAttack has Kari Zev and a 4/4 (plus any catalog permanents
// named) under seat 0 attack seat 1, and returns the order prompt, if any.
func t160KariZevAttack(t *testing.T, extra ...[2]string) (*game.Game, *game.Player, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	kari := effectstest.B12Push(g, me.ID, "Kari Zev, Skyship Raider", "Legendary Creature — Human Pirate", effectstest.OracleByName("Kari Zev, Skyship Raider"), 1, 3)
	giant := effectstest.B12Creature(g, me.ID, "Giant", "Creature — Giant", 4, 4)
	for _, e := range extra {
		effectstest.PushCatalogPermanent(g, me.ID, e[0], e[1], effectstest.OracleByName(e[0]), false)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range []uuid.UUID{kari, giant} {
		if err := g.DeclareAttacker(id, g.Seats[1].ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
	return g, me, effectstest.TriggerOrderPromptFor(g, me.ID)
}

func t160Ragavans(g *game.Game, me *game.Player) (n, attacking int) {
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() && c.Name == "Ragavan" {
			n++
			if c.Tapped && c.AttackingTarget != uuid.Nil {
				attacking++
			}
		}
	}
	return n, attacking
}

// Kari Zev's Ragavan beside Soaring Lightbringer's Glimmer: both tokens are
// made tapped and attacking, neither item reads the other's, and nothing
// either does can give Ragavan another thing to attack. On develop it asked
// "can't compare Kari Zev's trigger" (158103 T4–T6, beside Sunfrill
// Imitator).
func TestKariZevsRagavanBesideTheLightbringersGlimmerDoesNotAsk(t *testing.T) {
	g, me, ch := t160KariZevAttack(t, [2]string{"Soaring Lightbringer", "Creature — Bird Glimmer"})
	if ch != nil {
		t.Fatalf("Kari Zev's Ragavan beside the Glimmer asked: %q", ch.TriggerOrderWhy)
	}
	effectstest.PassAndSettleAttackSplit(t, g, me.ID)
	if n, attacking := t160Ragavans(g, me); n != 1 || attacking != 1 {
		t.Fatalf("%d Ragavans, %d tapped and attacking; want 1 and 1", n, attacking)
	}
	glimmers := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() && c.HasSubtypeWord("Glimmer") && c.Tapped {
			glimmers++
		}
	}
	if glimmers != 1 {
		t.Errorf("%d tapped Glimmers, want 1", glimmers)
	}
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := t160Ragavans(g, me); n != 0 {
		t.Errorf("%d Ragavans after end of combat, want 0 (exiled)", n)
	}
}

// The counter-case: Bitter Work's draw beside Ragavan still asks. What
// Ragavan attacks is chosen as it resolves, and the card drawn first is
// what Kari Zev's controller would know by then (#9067).
func TestKariZevsRagavanStillAsksBesideADraw(t *testing.T) {
	_, _, ch := t160KariZevAttack(t, [2]string{"Bitter Work", "Enchantment"})
	if ch == nil {
		t.Fatal("Kari Zev's Ragavan beside Bitter Work's draw must ask")
	}
	if strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("asked because the check can't read a trigger: %q", ch.TriggerOrderWhy)
	}
}

// t160StrongDamaged has seat 0's Strong, the Brutish Thespian and the
// catalog creature named take 1 damage each from one source in one damage
// instance: Strong's enrage beside the other's.
func t160StrongDamaged(t *testing.T, other, otherType string, power, toughness int) (*game.Game, *game.Player, *game.PendingChoice, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	strong := effectstest.B12Push(g, me.ID, "Strong, the Brutish Thespian", "Legendary Creature — Mutant Berserker", effectstest.OracleByName("Strong, the Brutish Thespian"), 7, 7)
	o := effectstest.B12Push(g, me.ID, other, otherType, effectstest.OracleByName(other), power, toughness)
	src := effectstest.Pr7Creature(g, opp.ID, "Source", 1, "R")
	g.WithWriteLock(func() {
		_ = g.DamageInstanceForEffect(func() error {
			_ = g.DealDamageToCreatureForEffect(src, strong, 1)
			return g.DealDamageToCreatureForEffect(src, o, 1)
		})
	})
	g.RunStateChecksForTest()
	return g, me, effectstest.TriggerOrderPromptFor(g, me.ID), strong
}

// Strong's enrage beside Ripjaw Raptor's draw: the rad counters do nothing
// until Strong's controller's precombat main phase (CR 728.1), and the
// +1/+1 counters go on Strong, whose ward and radiation replacement can't
// see them. On develop it asked "can't compare Strong's trigger" (158103
// T9, T12).
func TestStrongsEnrageBesideRipjawRaptorsDrawDoesNotAsk(t *testing.T) {
	g, me, ch, strong := t160StrongDamaged(t, "Ripjaw Raptor", "Creature — Dinosaur", 4, 5)
	if ch != nil {
		t.Fatalf("Strong's enrage beside Ripjaw Raptor's draw asked: %q", ch.TriggerOrderWhy)
	}
	hand := len(me.Hand.Cards)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.RadOf(me) != 3 || effectstest.Pr8Counters(g, strong, game.CounterPlusOne) != 3 {
		t.Errorf("rad %d, counters %d; want 3 and 3", effectstest.RadOf(me), effectstest.Pr8Counters(g, strong, game.CounterPlusOne))
	}
	if got := len(me.Hand.Cards); got != hand+1 {
		t.Errorf("hand %d, want %d (Ripjaw's draw)", got, hand+1)
	}
}

// Only a replacement declared to read nothing of its source but who
// controls it is set aside: Strong is counter-blind, and Rest in Peace,
// whose replacement isn't so declared, is not. A +1/+1 counter on it stays
// a rules change.
func TestOnlyADeclaredReplacementIsCounterBlind(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	strong := effectstest.B12Push(g, me.ID, "Strong, the Brutish Thespian", "Legendary Creature — Mutant Berserker", effectstest.OracleByName("Strong, the Brutish Thespian"), 7, 7)
	rip := effectstest.PushCatalogPermanent(g, me.ID, "Rest in Peace", "Enchantment", effectstest.OracleByName("Rest in Peace"), false)
	if !g.CounterBlindForTest(strong) {
		t.Error("Strong is not counter-blind")
	}
	if g.CounterBlindForTest(rip) {
		t.Error("Rest in Peace is counter-blind")
	}
}

// t160GenestealerAttack has Purestrain Genestealer (two +1/+1 counters,
// damage marked on it), a
// 4/4 and the catalog permanents named under seat 0, a Forest on top of its
// library, and the Genestealer and the 4/4 attack seat 1.
func t160GenestealerAttack(t *testing.T, damage int, extra ...[2]string) (g *game.Game, me *game.Player, ch *game.PendingChoice, gs, forest uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me = g.Seats[0]
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	gs = effectstest.B12Push(g, me.ID, "Purestrain Genestealer", "Creature — Tyranid", effectstest.OracleByName("Purestrain Genestealer"), 1, 1)
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(gs, game.CounterPlusOne, 2) })
	if damage > 0 {
		effectstest.Damage(t, g, effectstest.Pr7Creature(g, g.Seats[1].ID, "Source", 1, "R"), gs, damage)
	}
	giant := effectstest.B12Creature(g, me.ID, "Giant", "Creature — Giant", 4, 4)
	for _, e := range extra {
		effectstest.PushCatalogPermanent(g, me.ID, e[0], e[1], effectstest.OracleByName(e[0]), false)
	}
	forest = effectstest.SeedSearchLibrary(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})[0]
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range []uuid.UUID{gs, giant} {
		if err := g.DeclareAttacker(id, g.Seats[1].ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
	return g, me, effectstest.TriggerOrderPromptFor(g, me.ID), gs, forest
}

// The Genestealer's "you may remove a +1/+1 counter" beside the
// Lightbringer's Glimmer: the Glimmer shows nothing and touches neither the
// Genestealer nor the library. On develop it asked "can't compare
// Purestrain Genestealer's trigger" (158201 T5–T7, beside Pip-Boy 3000 and
// Hakbal).
func TestPurestrainGenestealerBesideTheLightbringersGlimmerDoesNotAsk(t *testing.T) {
	g, me, ch, gs, forest := t160GenestealerAttack(t, 0, [2]string{"Soaring Lightbringer", "Creature — Bird Glimmer"})
	if ch != nil {
		t.Fatalf("the Genestealer beside the Glimmer asked: %q", ch.TriggerOrderWhy)
	}
	lands := func() int {
		n := 0
		for _, c := range g.Battlefield.Cards {
			if c.Controller == me.ID && c.Name == "Forest" && c.Tapped {
				n++
			}
		}
		return n
	}
	before := lands()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.TakeSearchPrompts(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(forest) {
		t.Error("the Forest was not found")
	}
	if n := effectstest.Pr8Counters(g, gs, game.CounterPlusOne); n != 1 {
		t.Errorf("the Genestealer has %d +1/+1 counters, want 1", n)
	}
	if got := lands(); got != before+1 {
		t.Errorf("%d tapped Forests, want %d", got, before+1)
	}
}

// The counter-case: beside Bitter Work's draw it still asks, for the "you
// may": the drawn card is what its controller would know when deciding.
func TestPurestrainGenestealerStillAsksBesideADraw(t *testing.T) {
	_, _, ch, _, _ := t160GenestealerAttack(t, 0, [2]string{"Bitter Work", "Enchantment"})
	if ch == nil {
		t.Fatal("the Genestealer beside Bitter Work's draw must ask")
	}
	if strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("asked because the check can't read a trigger: %q", ch.TriggerOrderWhy)
	}
}

// A Genestealer that would die once the counter is gone (a 3/3 with 2
// damage) is left undescribed: what dies, and when, is the order's to show.
func TestPurestrainGenestealerThatWouldDieStillAsks(t *testing.T) {
	_, _, ch, _, _ := t160GenestealerAttack(t, 2, [2]string{"Soaring Lightbringer", "Creature — Bird Glimmer"})
	if ch == nil {
		t.Fatal("a Genestealer that dies to its own removal must ask")
	}
}
