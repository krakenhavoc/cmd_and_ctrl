package game

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// #9439: a declared attacker that leaves the battlefield before its attack
// was announced still attacked. Tables with shared team turns aren't covered.

const leavingAttackerOracle = "9439-attacker"

// withAttackAndAltarTriggers gives leavingAttackerOracle "whenever this
// creature attacks" and "sacrifice this creature: add {C}".
func withAttackAndAltarTriggers(t *testing.T) {
	t.Helper()
	prevT, prevM := CatalogTriggers, CatalogManaAbilities
	t.Cleanup(func() { CatalogTriggers, CatalogManaAbilities = prevT, prevM })
	CatalogTriggers = func(id string) []TriggeredAbility {
		if !strings.HasPrefix(id, leavingAttackerOracle) { // Emperor adds a grant to the key.
			return prevT(id)
		}
		return []TriggeredAbility{{
			Watches: []EventKind{EventAttack}, Key: "attacks",
			AppliesTo: func(ev Event, src *Card, _ Characteristic, _ *Game) bool { return ev.CardID == src.InstanceID },
			Build: func(_ Event, src *Card, _ Characteristic, _ *Game) *StackItem {
				return &StackItem{ID: uuid.New(), Controller: src.Controller, SourceCardID: src.InstanceID, Kind: StackItemTriggered, Label: "attacks"}
			},
		}}
	}
	CatalogManaAbilities = func(id string) []ManaAbilityShape {
		if !strings.HasPrefix(id, leavingAttackerOracle) {
			return prevM(id)
		}
		return []ManaAbilityShape{{Label: "sac", SacrificeCost: true, Produced: "{C}"}}
	}
}

func attackTriggersSeen(g *Game) int {
	n := 0
	for _, ev := range g.Events {
		if ev.Kind == EventTrigger && ev.Label == "attacks" {
			n++
		}
	}
	return n
}

// leavingAttackers is a table in the active seat's declare attackers step
// with n ready attackers that trigger, each staged at `at` in turn.
func leavingAttackers(t *testing.T, g *Game, at uuid.UUID, n int) []uuid.UUID {
	t.Helper()
	withAttackAndAltarTriggers(t)
	var ids []uuid.UUID
	g.WithWriteLock(func() {
		for range n {
			id := pushReadyAttackerForTest(g, g.Seats[0].ID, "Attacker", 2)
			findBattlefieldCard(g, id).OracleID = leavingAttackerOracle
			ids = append(ids, id)
		}
	})
	advanceToStepOfSeat(t, g, 0, StepDeclareAttackers)
	for _, id := range ids {
		if err := g.DeclareAttacker(id, at); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(attackEvents(g)); n != 0 {
		t.Fatalf("%d attacks announced while still declaring", n)
	}
	return ids
}

func sacrificeForMana(t *testing.T, g *Game, id uuid.UUID) {
	t.Helper()
	if err := g.ActivateManaAbility(g.Seats[0].ID, id, 0, ManaAbilityParams{}); err != nil {
		t.Fatal(err)
	}
}

func wantAttackTriggers(t *testing.T, g *Game, when string, want int) {
	t.Helper()
	if got := attackTriggersSeen(g); got != want {
		t.Errorf("%s: %d attack triggers, want %d (%d attacks announced)", when, got, want, len(attackEvents(g)))
	}
}

func TestAnAttackerThatLeavesBeforeTheLockInStillAttacked(t *testing.T) {
	leave := map[string]func(t *testing.T, g *Game, id uuid.UUID){
		"mana ability": sacrificeForMana,
		"sacrificed": func(t *testing.T, g *Game, id uuid.UUID) {
			if err := g.SacrificePermanent(g.Seats[0].ID, id); err != nil {
				t.Fatal(err)
			}
		},
		"moved": func(t *testing.T, g *Game, id uuid.UUID) {
			if err := g.MoveCardByID(ZoneRef{Kind: ZoneBattlefield}, ZoneRef{Kind: ZoneGraveyard, Owner: g.Seats[0].ID}, id); err != nil {
				t.Fatal(err)
			}
		},
	}
	// The table, and who seat 0 may attack there. Emperor and Star play
	// separate turns.
	tables := map[string]struct {
		game func(*testing.T) *Game
		at   int
	}{
		"free-for-all": {newFourPlayerActiveGame, 2},
		"emperor":      {newEmperorGame, 5},
		"star":         {newStarGame, 2},
	}
	for how, f := range leave {
		for table, tc := range tables {
			t.Run(how+" "+table, func(t *testing.T) {
				g := tc.game(t)
				at := g.Seats[tc.at].ID
				ids := leavingAttackers(t, g, at, 2)
				var late uuid.UUID
				g.WithWriteLock(func() { late = pushReadyAttackerForTest(g, g.Seats[0].ID, "Late", 2) })
				f(t, g, ids[0])

				wantAttackTriggers(t, g, "after it left", 2)
				// One declaration, closed as it always was once something is done.
				if got := attackEvents(g); len(got) != 2 || got[0].Batch != got[1].Batch {
					t.Errorf("attacks announced = %+v, want both in one batch", got)
				}
				if err := g.DeclareAttacker(late, at); err == nil {
					t.Error("another creature attacked after the declaration was over")
				}
				g.WithWriteLock(func() {
					if n := g.CreaturesAttackedThisTurn(); n != 2 {
						t.Errorf("%d creatures attacked this turn, want 2", n)
					}
					if n := len(g.AttackersThisCombatForEffect()); n != 2 {
						t.Errorf("%d attackers this combat, want 2", n)
					}
				})
			})
		}
	}
}

// CR 506.5: one of two attackers leaving doesn't make the other attack
// alone, and a lone attacker that leaves did attack alone. A watcher
// sacrificed with it saw it attack, whichever goes first.
func TestAttacksAloneCountsAnAttackerThatLeft(t *testing.T) {
	for _, tc := range []struct {
		declared, want int
		watcherToo     bool
	}{{declared: 1, want: 1}, {declared: 2}, {declared: 1, want: 1, watcherToo: true}} {
		g := newFourPlayerActiveGame(t)
		var knight uuid.UUID
		g.WithWriteLock(func() { knight = pushKeywordCreature(t, g, g.Seats[0], 1, 1, KeywordExalted) })
		ids := leavingAttackers(t, g, g.Seats[2].ID, tc.declared)
		if tc.watcherToo {
			g.WithWriteLock(func() {
				if err := g.payCostSacrificesLocked([]uuid.UUID{knight, ids[0]}, nil); err != nil {
					t.Fatal(err)
				}
				g.runStateChecksLocked()
			})
		} else {
			sacrificeForMana(t, g, ids[0])
		}
		exalted := 0
		for _, ev := range g.Events {
			if ev.Kind == EventTrigger && ev.Label != "attacks" {
				exalted++
			}
		}
		if exalted != tc.want {
			t.Errorf("%+v: exalted triggered %d times", tc, exalted)
		}
	}
}

// CR 508.1g: an exert chosen as it attacked is paid before it leaves.
func TestAnAttackerThatLeavesWasExerted(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	stubExert(t, nil)
	var id uuid.UUID
	g.WithWriteLock(func() { id = pushExerter(t, g, g.Seats[0]) })
	advanceToStepOfSeat(t, g, 0, StepDeclareAttackers)
	if err := g.DeclareAttackerDeclWith(AttackDeclaration{Attacker: id, Target: g.Seats[2].ID, Exert: true}, DeclareAttackersParams{}); err != nil {
		t.Fatal(err)
	}
	if err := g.SacrificePermanent(g.Seats[0].ID, id); err != nil {
		t.Fatal(err)
	}
	if n := len(exertEvents(g, id)); n != 1 {
		t.Errorf("%d exert events, want 1", n)
	}
	if n := len(attackDeclEvents(g, id)); n != 1 {
		t.Errorf("%d attack events, want 1", n)
	}
}

func TestSeveralAttackersLeavingAtOnceAllAttacked(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	ids := leavingAttackers(t, g, g.Seats[2].ID, 3)
	g.WithWriteLock(func() {
		if err := g.payCostSacrificesLocked(ids[:2], nil); err != nil {
			t.Fatal(err)
		}
		g.runStateChecksLocked()
	})
	wantAttackTriggers(t, g, "two of three sacrificed together", 3)
	if evs := attackEvents(g); len(evs) != 3 || evs[0].Batch != evs[2].Batch {
		t.Errorf("attacks announced = %+v, want three in one batch", evs)
	}
}

// A take-back and an undo leave nothing: that creature never attacked.
func TestAnAttackerTakenBackThenSacrificedNeverAttacked(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	ids := leavingAttackers(t, g, g.Seats[2].ID, 2)
	if err := g.UndeclareAttacker(g.Seats[0].ID, ids[0]); err != nil {
		t.Fatal(err)
	}
	sacrificeForMana(t, g, ids[0])
	wantAttackTriggers(t, g, "taken back, then sacrificed", 1)
	if n := len(attackDeclEvents(g, ids[0])); n != 0 {
		t.Errorf("the creature taken back attacked %d times", n)
	}

	// Undoing the sacrifice takes its announcement and triggers with it.
	g = newFourPlayerActiveGame(t)
	ids = leavingAttackers(t, g, g.Seats[2].ID, 1)
	before := g.Clone()
	sacrificeForMana(t, g, ids[0])
	wantAttackTriggers(t, g, "before the undo", 1)
	g.WithWriteLock(func() { g.RestoreFrom(before) })
	wantAttackTriggers(t, g, "after the undo", 0)
	if len(g.StackMeta) != 0 || len(g.PendingTriggers) != 0 || g.CreaturesAttackedThisTurn() != 0 {
		t.Error("the undo left something of the attack behind")
	}
	// And the declaration is open again: it can still be taken back.
	if err := g.UndeclareAttacker(g.Seats[0].ID, ids[0]); err != nil {
		t.Fatalf("taking it back after the undo: %v", err)
	}
	sacrificeForMana(t, g, ids[0])
	wantAttackTriggers(t, g, "undone, taken back, sacrificed", 0)
}

// CR 508.1j-k: a creature sacrificed to pay a cost to attack is gone before
// the chosen creatures become attacking creatures, so it never attacked;
// and paying doesn't end the declaration.
func TestAnAttackerSacrificedToPayAnAttackCostNeverAttacked(t *testing.T) {
	for _, bulk := range []bool{false, true} {
		g := newFourPlayerActiveGame(t)
		withCatalogAttackTaxes(t, func(key string) []AttackTax {
			if key != sacrificeTaxOracle {
				return nil
			}
			return []AttackTax{sacrificeToAttackTax(&TargetSpec{
				Mode: "permanent", Label: "a creature", Min: 1, Max: 1, Zones: []ZoneKind{ZoneBattlefield},
				CardOK: func(_ *Game, _ uuid.UUID, c Card, _ ZoneKind) bool { return c.IsCreature() },
			}, "a creature")}
		})
		ids := leavingAttackers(t, g, g.Seats[2].ID, 2)
		var taxed, late uuid.UUID
		g.WithWriteLock(func() {
			taxed = pushReadyAttackerForTest(g, g.Seats[0].ID, "Taxed", 2)
			findBattlefieldCard(g, taxed).OracleID = sacrificeTaxOracle
			late = pushReadyAttackerForTest(g, g.Seats[0].ID, "Late", 2)
		})
		pay := DeclareAttackersParams{Pay: CombatCostPayment{SacrificeIDs: []uuid.UUID{ids[0]}}}
		want := []uuid.UUID{ids[1], taxed}
		if bulk {
			if _, err := g.DeclareAttackersWith([]AttackDeclaration{{Attacker: taxed, Target: g.Seats[3].ID}}, pay); err != nil {
				t.Fatal(err)
			}
		} else {
			if err := g.DeclareAttackerWith(taxed, g.Seats[3].ID, pay); err != nil {
				t.Fatal(err)
			}
			if n := len(attackEvents(g)); n != 0 {
				t.Errorf("paying the cost announced %d attacks", n)
			}
			if err := g.DeclareAttacker(late, g.Seats[2].ID); err != nil {
				t.Errorf("the declaration ended as its cost was paid: %v", err)
			}
			want = append(want, late)
			lockInAttacksByPriorityWrap(t, g)
		}
		var got []uuid.UUID
		for _, ev := range attackEvents(g) {
			got = append(got, ev.CardID)
		}
		if !slices.Equal(got, want) {
			t.Errorf("bulk %v: attacked = %v, want %v (not %v)", bulk, got, want, ids[0])
		}
		wantAttackTriggers(t, g, "the other triggering attacker", 1)
	}
}

// CR 506.4: a creature whose control changes leaves combat. It was declared,
// so it attacked: here its thief's hold ends as another permanent is
// sacrificed for mana.
func TestAnAttackerWhoseControlEndsStillAttacked(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	withAttackAndAltarTriggers(t)
	var stolen, source uuid.UUID
	g.WithWriteLock(func() {
		stolen = pushReadyAttackerForTest(g, g.Seats[1].ID, "Stolen", 2)
		source = pushReadyAttackerForTest(g, g.Seats[0].ID, "Thief", 2)
		findBattlefieldCard(g, stolen).OracleID = leavingAttackerOracle
		findBattlefieldCard(g, source).OracleID = leavingAttackerOracle
		d, ok := g.ForAsLongAsOnBattlefieldDuration(source)
		if !ok || !g.GainControlForEffect(source, stolen, g.Seats[0].ID, d, "stolen") {
			t.Fatal("no control effect")
		}
		g.RecomputeLayersIfStaleLocked()
		findBattlefieldCard(g, stolen).SummonedThisTurn = false
	})
	advanceToStepOfSeat(t, g, 0, StepDeclareAttackers)
	if err := g.DeclareAttacker(stolen, g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	sacrificeForMana(t, g, source)
	c := findCard(g, stolen)
	if c.Controller != g.Seats[1].ID || c.AttackingTarget != uuid.Nil {
		t.Fatalf("controller %v, attacking %v: want it back and out of combat", c.Controller, c.AttackingTarget)
	}
	wantAttackTriggers(t, g, "control ended", 1)
}

// Phasing out and gaining control happen as something resolves, and the
// attack is announced before anything can go on the stack.
func TestAttacksAreAnnouncedBeforeAnythingResolves(t *testing.T) {
	for name, effect := range map[string]func(g *Game, id uuid.UUID){
		"phased out": func(g *Game, id uuid.UUID) { _ = g.PhaseOutForEffect(uuid.Nil, id) },
		"stolen": func(g *Game, id uuid.UUID) {
			g.GainControlForEffect(uuid.Nil, id, g.Seats[1].ID, Duration{Kind: UntilEndOfTurn}, "stolen")
			g.RecomputeLayersIfStaleLocked()
		},
	} {
		g := newFourPlayerActiveGame(t)
		ids := leavingAttackers(t, g, g.Seats[2].ID, 1)
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
		g.WithWriteLock(func() {
			effect(g, ids[0])
			g.runStateChecksLocked()
		})
		wantAttackTriggers(t, g, name, 1)
		if n := len(attackEvents(g)); n != 1 {
			t.Errorf("%s: %d attacks announced, want 1", name, n)
		}
	}
}

// #4154: under Master Warcraft nobody has declared until both halves are
// done, so a creature that leaves in either wasn't an attacker, and its
// leaving ends neither half.
func TestAChosenAttackIsNotAnnouncedAsACreatureLeaves(t *testing.T) {
	for _, stage := range []AttackHandoffStage{AttackHandoffDeclarer, AttackHandoffTargets} {
		g := newFourPlayerActiveGame(t)
		g.WithWriteLock(func() {
			g.BeginDeclarationControlForEffect(DeclarationControl{Declarer: g.Seats[3].ID, SourceName: "Master Warcraft", Attackers: true})
		})
		ids := leavingAttackers(t, g, g.Seats[2].ID, 2)
		if stage == AttackHandoffTargets {
			if err := g.PassPriority(); err != nil {
				t.Fatal(err)
			}
		}
		if err := g.SacrificePermanent(g.Seats[0].ID, ids[0]); err != nil {
			t.Fatal(err)
		}
		if n := len(attackEvents(g)); n != 0 || g.AttackHandoff == nil || g.AttackHandoff.Stage != stage {
			t.Fatalf("stage %q: %d attacks announced, handoff %+v; want the half still open", stage, n, g.AttackHandoff)
		}
		for i := 0; i < 2 && g.AttackHandoff.Stage != AttackHandoffChosen; i++ {
			if err := g.PassPriority(); err != nil {
				t.Fatal(err)
			}
		}
		if n := len(attackDeclEvents(g, ids[1])); n != 1 {
			t.Errorf("stage %q: the other creature attacked %d times, want 1", stage, n)
		}
		wantAttackTriggers(t, g, "chosen", 1)
	}
}

// A player leaving takes what they own and control with them, and the
// active player's declaration goes on: it isn't announced for them.
func TestALeavingPlayerDoesNotEndTheAttackDeclaration(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	g.WithWriteLock(func() {
		// Seat 2 controls a permanent of seat 1's, which is exiled.
		lent := pushReadyAttackerForTest(g, g.Seats[1].ID, "Lent", 2)
		c := findBattlefieldCard(g, lent)
		c.Controller, c.BaseController = g.Seats[2].ID, g.Seats[2].ID
	})
	ids := leavingAttackers(t, g, g.Seats[2].ID, 1)
	if err := g.Concede(g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	if n := len(attackEvents(g)); n != 0 {
		t.Errorf("%d attacks announced at a player who left", n)
	}
	if err := g.DeclareAttacker(ids[0], g.Seats[3].ID); err != nil {
		t.Errorf("declaring it at someone else: %v", err)
	}
}
