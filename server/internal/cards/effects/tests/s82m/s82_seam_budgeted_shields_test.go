package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam_budgeted_shields_test.go — S82 seam "budgeted-damage-shields"
// (#5458): Barbed Wire (#5619), Divine Deflection (#5570), Cover of Winter
// (#5597) and Soul Echo (#5633), each driven through the engine,
// including the clause it was skipped for.

const (
	bdsBarbedWireOracle       = "cdc6e187-73d2-4f79-a0ff-daa6d2de5bdb"
	bdsDivineDeflectionOracle = "fe4a9464-1581-40a3-a50f-fc4df8f91444"
	bdsCoverOfWinterOracle    = "f85a157f-d7ec-4e61-97df-2ca851b6c666"
	bdsSoulEchoOracle         = "8bc5546e-554f-430d-80b1-99578b5ea188"
)

func bdsOpenChoice(g *game.Game, kind game.PendingChoiceKind) *game.PendingChoice {
	var out *game.PendingChoice
	g.ReadSnapshot(func() {
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == kind {
				out = c
			}
		}
	})
	return out
}

func bdsHit(t *testing.T, g *game.Game, source, to uuid.UUID, n int) {
	t.Helper()
	g.WithWriteLock(func() {
		var err error
		if g.Battlefield.Contains(to) {
			err = g.DealDamageToCreatureForEffect(source, to, n)
		} else {
			err = g.DealDamageToPlayerForEffect(source, to, n)
		}
		if err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
}

func bdsMarked(g *game.Game, id uuid.UUID) int {
	c := effectstest.FindBattlefieldCardForTest(g, id)
	if c == nil {
		return -1
	}
	return c.DamageMarked
}

// Barbed Wire: its upkeep trigger deals 1 to the player whose upkeep it
// is; "{2}: Prevent the next 1 damage that would be dealt by this
// artifact this turn" is a 1-point charge, not a whole event.
func TestBarbedWirePreventsOnlyTheNextOneDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	wire := effectstest.PushCatalogPermanent(g, me.ID, "Barbed Wire", "Artifact", bdsBarbedWireOracle, false)
	effectstest.AdvanceToMain(t, g)
	if err := effectstest.HobActivateStrict(t, g, me.ID, wire, "{C}{C}"); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	life := opp.Life
	bdsHit(t, g, wire, opp.ID, 3)
	if opp.Life != life-2 {
		t.Fatalf("life %d, want %d: only 1 of the 3 damage is prevented", opp.Life, life-2)
	}
	bdsHit(t, g, wire, opp.ID, 1)
	if opp.Life != life-3 {
		t.Fatalf("life %d, want %d: the charge is spent", opp.Life, life-3)
	}
	other := effectstest.Pr7Creature(g, opp.ID, "Pinger", 1, "R")
	if err := effectstest.HobActivateStrict(t, g, me.ID, wire, "{C}{C}"); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	mine := me.Life
	bdsHit(t, g, other, me.ID, 1)
	if me.Life != mine-1 {
		t.Fatal("the shield prevented damage from another source")
	}
}

// Barbed Wire's {2} is a cost: a pool that can't pay it is refused.
func TestBarbedWireActivationNeedsTwoMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	wire := effectstest.PushCatalogPermanent(g, me.ID, "Barbed Wire", "Artifact", bdsBarbedWireOracle, false)
	effectstest.AdvanceToMain(t, g)
	if err := effectstest.HobActivateStrict(t, g, me.ID, wire, "{C}"); err == nil {
		t.Fatal("activated with one mana")
	}
}

// Barbed Wire's trigger: 1 damage to the player whose upkeep it is.
func TestBarbedWireDealsOneAtEachUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Barbed Wire", "Artifact", bdsBarbedWireOracle, false)
	life := opp.Life
	effectstest.StepToSeat(t, g, 1, game.StepUpkeep)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 {
		t.Fatalf("life %d, want %d", opp.Life, life-1)
	}
}

// Divine Deflection: one X shared by you and your permanents from any
// source, and it deals what it prevented to its target.
func TestDivineDeflectionSharesXAndDealsThatMuch(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 9)
	a := effectstest.Pr7Creature(g, opp.ID, "Dragon", 5, "R")
	b := effectstest.Pr7Creature(g, opp.ID, "Shocker", 1, "R")
	effectstest.CastXSpell(t, g, "Divine Deflection", "Instant", bdsDivineDeflectionOracle, "{X}{W}", 3,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	mine, theirs := me.Life, opp.Life
	bdsHit(t, g, a, me.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != mine || opp.Life != theirs-2 {
		t.Fatalf("me %d (want %d), opponent %d (want %d)", me.Life, mine, opp.Life, theirs-2)
	}
	bdsHit(t, g, b, bear, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if bdsMarked(g, bear) != 1 || opp.Life != theirs-3 {
		t.Fatalf("Bear %d damage (want 1), opponent %d (want %d)", bdsMarked(g, bear), opp.Life, theirs-3)
	}
	bdsHit(t, g, a, me.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != mine-2 || opp.Life != theirs-3 {
		t.Fatal("the spent shield prevented more or dealt more")
	}
}

// Divine Deflection protects only your things: an opponent's creature is
// not shielded and nothing is dealt for it.
func TestDivineDeflectionDoesNotShieldOpponents(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 9)
	a := effectstest.Pr7Creature(g, me.ID, "Dragon", 5, "R")
	effectstest.CastXSpell(t, g, "Divine Deflection", "Instant", bdsDivineDeflectionOracle, "{X}{W}", 3,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	life := opp.Life
	bdsHit(t, g, a, theirs, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if bdsMarked(g, theirs) != 2 || opp.Life != life {
		t.Fatal("an opponent's creature was shielded")
	}
}

// Divine Deflection is an instant with a target: strict casting refuses
// one with no target.
func TestDivineDeflectionNeedsATarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Divine Deflection", "Instant", bdsDivineDeflectionOracle, nil); err == nil {
		t.Fatal("cast with no target")
	}
}

// coverOfWinter puts Cover of Winter with `age` age counters under the
// defending seat.
func coverOfWinter(g *game.Game, who uuid.UUID, age int) uuid.UUID {
	id := effectstest.PushCatalogPermanent(g, who, "Cover of Winter", "Snow Enchantment", bdsCoverOfWinterOracle, false)
	effectstest.FindBattlefieldCardForTest(g, id).Counters = map[string]int{game.CounterAge: age}
	return id
}

// Cover of Winter: X of an unblocked creature's combat damage to you is
// prevented, X its age counters; non-combat damage is not.
func TestCoverOfWinterPreventsXOfEachCreaturesCombatDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	att, def := g.Seats[0], g.Seats[1]
	coverOfWinter(g, def.ID, 2)
	a := effectstest.B12Creature(g, att.ID, "Ogre", "Creature — Ogre", 5, 5)
	b := effectstest.B12Creature(g, att.ID, "Goblin", "Creature — Goblin", 1, 1)
	life := def.Life
	effectstest.DeclareAttack(t, g, def.ID, a, b)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	if def.Life != life-3 {
		t.Fatalf("life %d, want %d: 2 of the Ogre's 5 and all of the Goblin's 1 are prevented", def.Life, life-3)
	}
	bdsHit(t, g, a, def.ID, 2)
	if def.Life != life-5 {
		t.Fatal("non-combat damage was prevented")
	}
}

// Cover of Winter: X is shared by one creature's combat damage to you and
// your creatures. A trampler blocked by your creature deals damage to both;
// with more than X between them, you divide X (CR 615.7's chooser).
func TestCoverOfWinterDividesXAcrossOneCreaturesRecipients(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	att, def := g.Seats[0], g.Seats[1]
	coverOfWinter(g, def.ID, 2)
	tramp := effectstest.B12Creature(g, att.ID, "Rhino", "Creature — Rhino", 5, 5)
	effectstest.FindBattlefieldCardForTest(g, tramp).Keywords = []string{"trample"}
	wall := effectstest.B12Creature(g, def.ID, "Wall", "Creature — Wall", 0, 2)
	life := def.Life
	effectstest.DeclareAttack(t, g, def.ID, tramp)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(wall, tramp); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.FinishBlockDeclarations(t, g)
	var c *game.PendingChoice
	for i := 0; i < 40 && g.Turn.Step != game.StepEndCombat; i++ {
		if c = bdsOpenChoice(g, game.PendingChoiceDivideShield); c != nil {
			break
		}
		effectstest.AnswerOpenOrderingIfAny(t, g, att.ID)
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	if c == nil {
		t.Fatal("no divide_shield prompt for the trampler's damage to the Wall and to you")
	}
	if c.Chooser != def.ID || c.DivideShield.Charge != 2 || len(c.DivideShield.Entries) != 2 {
		t.Fatalf("prompt %+v, want the defender dividing 2 between two events", c.DivideShield)
	}
	dist := map[uuid.UUID]int{}
	for _, en := range c.DivideShield.Entries {
		if en.Target == def.ID {
			dist[en.ID] = 2
		}
	}
	if err := g.ResolveDivideShield(c.ID, def.ID, dist); err != nil {
		t.Fatalf("ResolveDivideShield: %v", err)
	}
	g.RunStateChecksForTest()
	if def.Life != life-1 {
		t.Fatalf("life %d, want %d: 2 of the 3 trampling over are prevented", def.Life, life-1)
	}
	if g.Battlefield.Contains(wall) {
		t.Fatal("the Wall was shielded too: X is shared, not per recipient")
	}
}

// Cover of Winter with no age counters prevents nothing.
func TestCoverOfWinterWithNoAgeCountersPreventsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	att, def := g.Seats[0], g.Seats[1]
	coverOfWinter(g, def.ID, 0)
	a := effectstest.B12Creature(g, att.ID, "Ogre", "Creature — Ogre", 5, 5)
	life := def.Life
	effectstest.DeclareAttack(t, g, def.ID, a)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	if def.Life != life-5 {
		t.Fatalf("life %d, want %d", def.Life, life-5)
	}
}

// Cover of Winter's {S}: a pool with no snow mana can't pay it.
func TestCoverOfWinterAgeAbilityNeedsSnowMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	cover := coverOfWinter(g, me.ID, 0)
	effectstest.AdvanceToMain(t, g)
	if err := effectstest.HobActivateStrict(t, g, me.ID, cover, "{W}"); err == nil {
		t.Fatal("paid {S} with non-snow mana")
	}
}

// soulEcho casts Soul Echo with X and resolves it.
func soulEcho(t *testing.T, g *game.Game, x int) uuid.UUID {
	t.Helper()
	id := effectstest.CastXSpell(t, g, "Soul Echo", "Enchantment", bdsSoulEchoOracle, "{X}{W}{W}", x, nil)
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

// Soul Echo: enters with X echo counters; at your upkeep the target
// opponent may choose that each 1 damage to you removes a counter instead,
// until your next upkeep.
func TestSoulEchoDamageRemovesEchoCountersInstead(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	echo := soulEcho(t, g, 3)
	if got := effectstest.FindBattlefieldCardForTest(g, echo).Counters["echo"]; got != 3 {
		t.Fatalf("echo counters %d, want 3", got)
	}
	src := effectstest.Pr7Creature(g, opp.ID, "Dragon", 5, "R")
	bdsToMyNextUpkeep(t, g, me.ID, opp.ID)
	c := effectstest.LatestConfirmFor(g, opp.ID)
	if c == nil {
		t.Fatal("the opponent was not asked")
	}
	if err := g.ResolveConfirm(c.ID, opp.ID, true); err != nil {
		t.Fatalf("ResolveConfirm: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	life := me.Life
	bdsHit(t, g, src, me.ID, 2)
	if me.Life != life || effectstest.FindBattlefieldCardForTest(g, echo).Counters["echo"] != 1 {
		t.Fatalf("life %d (want %d), counters %d (want 1)", me.Life, life, effectstest.FindBattlefieldCardForTest(g, echo).Counters["echo"])
	}
	bdsHit(t, g, src, me.ID, 3)
	if me.Life != life-2 {
		t.Fatalf("life %d, want %d: one counter, the rest dealt", me.Life, life-2)
	}
}

// Soul Echo: you don't lose for 0 or less life.
func TestSoulEchoKeepsYouInAtZeroLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	soulEcho(t, g, 1)
	src := effectstest.Pr7Creature(g, opp.ID, "Dragon", 5, "R")
	bdsHit(t, g, src, me.ID, me.Life+3)
	if me.Eliminated || me.Life > 0 {
		t.Fatalf("eliminated %v at life %d", me.Eliminated, me.Life)
	}
}

// Soul Echo with no echo counters is sacrificed at your upkeep.
func TestSoulEchoWithNoCountersIsSacrificed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	echo := soulEcho(t, g, 0)
	bdsToMyNextUpkeep(t, g, g.Seats[0].ID, g.Seats[1].ID)
	if g.Battlefield.Contains(echo) {
		t.Fatal("Soul Echo with no counters stayed")
	}
}

// bdsToMyNextUpkeep advances to seat 0's next upkeep, targets `opp` with
// Soul Echo's trigger and resolves it.
func bdsToMyNextUpkeep(t *testing.T, g *game.Game, me, opp uuid.UUID) {
	t.Helper()
	for i := 0; i < 400; i++ {
		if p := effectstest.LatestPickTarget(g, me); p != nil {
			if err := g.ResolvePickTarget(p.ID, me, game.TargetRef{Kind: game.TargetPlayer, ID: opp}); err != nil {
				t.Fatalf("ResolvePickTarget: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			return
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	t.Fatal("Soul Echo's upkeep trigger never asked for its target")
}
