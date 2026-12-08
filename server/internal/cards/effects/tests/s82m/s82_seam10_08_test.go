package testss82m

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam10_08_test.go — S82 GAP10 seam S10-08 (#6479): super haste
// (Rocket-Powered Turbo Slug; Need for Speed (Not the Odyssey One)) and
// Reverse Ninja's Ustujnin.

const (
	turboSlugOracle    = "8b7368a1-ac21-4bf4-a598-8f20c4ca5cb0"
	needForSpeedOracle = "0979b529-7427-4d5e-9bc7-6909ad4e8853"
	reverseNinjaOracle = "ef59c3c6-4e99-4d84-9a94-878cc02326b9"
)

func seam1008Full(t *testing.T, oracle string) {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec %s: %+v (ok %v)", oracle, spec.Completeness, ok)
	}
}

func turboSlugInHand(p *game.Player) uuid.UUID {
	c := game.Card{InstanceID: uuid.New(), Name: "Rocket-Powered Turbo Slug", TypeLine: "Creature — Slug",
		ManaCost: "{3}{R}", OracleID: turboSlugOracle, Power: 3, Toughness: 1, Owner: p.ID, Controller: p.ID}
	p.Hand.PushTop(c)
	return c.InstanceID
}

// superHasteDebt is the waiting delayed trigger a super haste scheduled for
// `player`, or nil.
func superHasteDebt(g *game.Game, player uuid.UUID) *game.DelayedTrigger {
	for _, dt := range g.DelayedTriggers {
		if dt != nil && dt.Controller == player && dt.At == game.StepEnd && dt.ControllerTurnOnly {
			return dt
		}
	}
	return nil
}

// superHasteSlug puts a Turbo Slug into the active player's hand, walks to
// their declare attackers step and takes super haste, attacking the
// defender at option `pick`. Returns the slug.
func superHasteSlug(t *testing.T, g *game.Game, pick int) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	slug := turboSlugInHand(me)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.PerformSpecialAction(me.ID, slug, game.SpecialActionSuperHaste, game.SpecialActionParams{}); err != nil {
		t.Fatalf("super haste: %v", err)
	}
	effectstest.AnswerOptionPick(t, g, me.ID, pick)
	return slug
}

func TestSeam1008TurboSlugEntersTappedAndAttackingTheChosenDefender(t *testing.T) {
	seam1008Full(t, turboSlugOracle)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	slug := turboSlugInHand(me)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.PerformSpecialAction(me.ID, slug, game.SpecialActionSuperHaste, game.SpecialActionParams{}); err != nil {
		t.Fatalf("super haste: %v", err)
	}
	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil || len(pick.PickOptions) != 3 {
		t.Fatalf("want a three-defender question, got %+v", pick)
	}
	defender := pick.PickOptions[1].Player
	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	c, ok := g.LookupCardForEffect(slug)
	if !ok || !c.Tapped || c.AttackingTarget != defender {
		t.Fatalf("slug tapped %v attacking %v, want tapped and attacking %v", c.Tapped, c.AttackingTarget, defender)
	}
	if me.Hand.Contains(slug) {
		t.Fatal("the slug is still in hand")
	}
	for _, ev := range g.Events {
		if ev.Kind == game.EventAttack && ev.CardID == slug {
			t.Fatal("the slug was declared as an attacker; super haste puts it attacking (CR 508.4)")
		}
	}
	dt := superHasteDebt(g, me.ID)
	if dt == nil || dt.PayToCancel == nil || dt.PayToCancel.Cost != "{3}{R}" || !dt.PayToCancel.NextTurnOnly {
		t.Fatalf("debt %+v, want a {3}{R} payment during the next turn", dt)
	}
	// Not payable this turn: "during your next turn".
	if _, ok := g.PayToCancelCostForEffect(me.ID, dt.ID); ok {
		t.Error("the debt is payable this turn")
	}
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{C}{C}{R}"); err != nil {
		t.Fatal(err)
	}
	err := g.PerformSpecialAction(me.ID, dt.ID, game.SpecialActionPayToCancel, game.SpecialActionParams{Strict: true})
	if !errors.Is(err, game.ErrSpecialActionTiming) {
		t.Fatalf("paying this turn: %v, want ErrSpecialActionTiming", err)
	}
}

func TestSeam1008SuperHasteOnlyDuringYourDeclareAttackersStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	slug := turboSlugInHand(me)
	if err := g.PerformSpecialAction(me.ID, slug, game.SpecialActionSuperHaste, game.SpecialActionParams{}); !errors.Is(err, game.ErrSpecialActionTiming) {
		t.Fatalf("super haste in the main phase: %v, want ErrSpecialActionTiming", err)
	}
	// Another player's declare attackers step is not "your".
	other := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	theirs := turboSlugInHand(other)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.PerformSpecialAction(other.ID, theirs, game.SpecialActionSuperHaste, game.SpecialActionParams{}); err == nil {
		t.Fatal("super haste on another player's turn was accepted")
	}
	if !other.Hand.Contains(theirs) || !me.Hand.Contains(slug) {
		t.Fatal("a refused super haste moved a card")
	}
}

func TestSeam1008PayingDuringTheNextTurnKeepsYouInTheGame(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	superHasteSlug(t, g, 0)
	dt := superHasteDebt(g, me.ID)
	if dt == nil {
		t.Fatal("no debt")
	}
	effectstest.PassTurnsTo(t, g, seat)
	effectstest.AdvanceToMain(t, g)
	if _, ok := g.PayToCancelCostForEffect(me.ID, dt.ID); !ok {
		t.Fatal("the debt is not payable during the next turn")
	}
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{C}{C}{R}"); err != nil {
		t.Fatal(err)
	}
	if err := g.PerformSpecialAction(me.ID, dt.ID, game.SpecialActionPayToCancel, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("pay {3}{R}: %v", err)
	}
	if superHasteDebt(g, me.ID) != nil {
		t.Fatal("the paid debt is still waiting")
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Eliminated {
		t.Fatal("paid, and still lost the game")
	}
}

func TestSeam1008UnpaidDebtLosesTheGameAtTheNextTurnsEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	superHasteSlug(t, g, 0)
	// This turn's end step is not the one.
	effectstest.AdvanceTo(t, g, game.StepEnd)
	if superHasteDebt(g, me.ID) == nil {
		t.Fatal("the debt fired in the turn it was made")
	}
	effectstest.PassTurnsTo(t, g, seat)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	if superHasteDebt(g, me.ID) != nil {
		t.Fatal("the debt did not trigger at the next turn's end step")
	}
	effectstest.PassUntilChoice(t, g, game.PendingChoicePayUnless)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	if !me.Eliminated {
		t.Fatal("unpaid, and still in the game")
	}
}

func TestSeam1008DebtPaidAsItResolvesKeepsYouInTheGame(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	superHasteSlug(t, g, 0)
	effectstest.PassTurnsTo(t, g, seat)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassUntilChoice(t, g, game.PendingChoicePayUnless)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{C}{C}{R}"); err != nil {
		t.Fatal(err)
	}
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	if me.Eliminated {
		t.Fatal("paid as it resolved, and still lost")
	}
}

func TestSeam1008NeedForSpeedGrantsByYourSpeed(t *testing.T) {
	seam1008Full(t, needForSpeedOracle)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Need for Speed (Not the Odyssey One)",
		TypeLine: "Enchantment", ManaCost: "{3}{R}", OracleID: needForSpeedOracle, Owner: me.ID, Controller: me.ID})
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	ogre := game.Card{InstanceID: uuid.New(), Name: "Ogre", TypeLine: "Creature — Ogre", ManaCost: "{2}{R}", Power: 3, Toughness: 3,
		Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(ogre)
	has := func(kw string) bool { return effectstest.HasEffectiveKeyword(t, g, bear, kw) }
	for speed, want := range map[int][3]bool{
		0: {false, false, false},
		1: {true, false, false},
		2: {true, true, false},
		3: {true, true, true},
		4: {true, true, true},
	} {
		g.SetSpeedForTest(me.ID, speed)
		if got := [3]bool{has("haste"), has("trample"), has("first strike")}; got != want {
			t.Errorf("speed %d: haste/trample/first strike %v, want %v", speed, got, want)
		}
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	g.SetSpeedForTest(me.ID, 3)
	if err := g.PerformSpecialAction(me.ID, ogre.InstanceID, game.SpecialActionSuperHaste, game.SpecialActionParams{}); !errors.Is(err, game.ErrSpecialActionNotOffered) {
		t.Fatalf("super haste at speed 3: %v, want ErrSpecialActionNotOffered", err)
	}
	g.SetSpeedForTest(me.ID, 4)
	if err := g.PerformSpecialAction(me.ID, ogre.InstanceID, game.SpecialActionSuperHaste, game.SpecialActionParams{}); err != nil {
		t.Fatalf("super haste at speed 4: %v", err)
	}
	effectstest.AnswerOptionPick(t, g, me.ID, 0)
	c, ok := g.LookupCardForEffect(ogre.InstanceID)
	if !ok || !c.Tapped || c.AttackingTarget == uuid.Nil {
		t.Fatalf("the Ogre is tapped %v attacking %v", c.Tapped, c.AttackingTarget)
	}
	dt := superHasteDebt(g, me.ID)
	if dt == nil || dt.PayToCancel == nil || dt.PayToCancel.Cost != "{2}{R}" {
		t.Fatalf("debt %+v, want the Ogre's {2}{R}", dt)
	}
}

func TestSeam1008NeedForSpeedGivesNoSuperHasteToANoncreatureCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Need for Speed (Not the Odyssey One)",
		TypeLine: "Enchantment", ManaCost: "{3}{R}", OracleID: needForSpeedOracle, Owner: me.ID, Controller: me.ID})
	shock := game.Card{InstanceID: uuid.New(), Name: "Shock", TypeLine: "Instant", ManaCost: "{R}", Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(shock)
	g.SetSpeedForTest(me.ID, 4)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.PerformSpecialAction(me.ID, shock.InstanceID, game.SpecialActionSuperHaste, game.SpecialActionParams{}); !errors.Is(err, game.ErrSpecialActionNotOffered) {
		t.Fatalf("super haste on an instant: %v, want ErrSpecialActionNotOffered", err)
	}
}

func reverseNinjaInHand(p *game.Player) uuid.UUID {
	c := game.Card{InstanceID: uuid.New(), Name: "Reverse Ninja", TypeLine: "Creature — Snake Ninja",
		ManaCost: "{1}{B}", OracleID: reverseNinjaOracle, Power: 1, Toughness: 1, Owner: p.ID, Controller: p.ID}
	p.Hand.PushTop(c)
	return c.InstanceID
}

func TestSeam1008ReverseNinjaBlocksTheSameCreature(t *testing.T) {
	seam1008Full(t, reverseNinjaOracle)
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[g.Turn.ActiveSeat]
	me := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	attacker := effectstest.B12Creature(g, opp.ID, "Raider", "Creature — Human", 3, 3)
	blocker := effectstest.B12Creature(g, me.ID, "Wall", "Creature — Wall", 0, 4)
	ninja := reverseNinjaInHand(me)
	effectstest.Pr7aBlockedCombat(t, g, me.ID, attacker, blocker)
	effectstest.LockInBlocks(t, g)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{B}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, ninja, 0, game.ActivateAbilityParams{ReturnIDs: []uuid.UUID{blocker}}); err != nil {
		t.Fatalf("Ustujnin: %v", err)
	}
	if !me.Hand.Contains(blocker) {
		t.Fatal("the Wall was not returned to hand")
	}
	effectstest.PassUntilOnBattlefield(t, g, ninja)
	c, ok := g.LookupCardForEffect(ninja)
	if !ok || c.BlockingTarget != attacker || c.Tapped {
		t.Fatalf("Reverse Ninja blocks %v (tapped %v), want %v untapped", c.BlockingTarget, c.Tapped, attacker)
	}
	if !effectstest.HasEffectiveKeyword(t, g, ninja, "deathtouch") {
		t.Error("Reverse Ninja has no deathtouch")
	}
	for _, ev := range g.Events {
		if ev.Kind == game.EventBlock && ev.CardID == ninja {
			t.Fatal("Reverse Ninja was declared as a blocker; it is put onto the battlefield blocking (CR 509.4)")
		}
	}
}

func TestSeam1008UstujninNeedsABlockingCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[g.Turn.ActiveSeat]
	me := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	attacker := effectstest.B12Creature(g, opp.ID, "Raider", "Creature — Human", 3, 3)
	idle := effectstest.B12Creature(g, me.ID, "Wall", "Creature — Wall", 0, 4)
	ninja := reverseNinjaInHand(me)
	effectstest.DeclareAttack(t, g, me.ID, attacker)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	effectstest.LockInBlocks(t, g)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{B}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, ninja, 0, game.ActivateAbilityParams{ReturnIDs: []uuid.UUID{idle}, Strict: true}); err == nil {
		t.Fatal("Ustujnin paid with a creature that is not blocking")
	}
	if !me.Hand.Contains(ninja) {
		t.Fatal("a refused Ustujnin moved the card")
	}
}
