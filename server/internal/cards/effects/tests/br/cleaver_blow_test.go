package testsbr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// cleaver_blow_test.go — S10-15 (#6479): Cleaver Blow's multicleave. The
// six brackets are six {1} offers; the three in the target clause pick
// one of eight clauses together (game.PaidSetTargets).

const cleaverBlowOracleForTest = "fd92bb50-de99-4f07-ad61-defc4b68515c"

func cleaverBlowCreature(g *game.Game, owner uuid.UUID, name, cost string, colors ...string) uuid.UUID {
	id := uuid.New()
	g.Battlefield.PushTop(game.Card{
		InstanceID: id, Name: name, TypeLine: "Creature — Test", ManaCost: cost, Colors: colors,
		Power: 2, Toughness: 2, Owner: owner, Controller: owner,
	})
	return id
}

// castCleaverBlow casts Cleaver Blow from the active seat's hand, paying
// `optional` from a pool of {B} plus one {C} per bracket, strictly.
func castCleaverBlow(t *testing.T, g *game.Game, target uuid.UUID, optional []int) (uuid.UUID, error) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{
		InstanceID: id, Name: "Cleaver Blow", TypeLine: "Instant", ManaCost: "{1}{B}",
		Colors: []string{"B"}, OracleID: cleaverBlowOracleForTest, Owner: me.ID, Controller: me.ID,
	})
	effectstest.AdvanceToMain(t, g)
	pool := "{C}{B}"
	for range optional {
		pool += "{C}"
	}
	effectstest.AddPool(t, g, me.ID, pool)
	return id, g.CastSpell(me.ID, id, game.CastSpellParams{
		Strict:        true,
		OptionalCosts: optional,
		Targets:       []game.TargetRef{{Kind: game.TargetCard, ID: target}},
	})
}

func cleaverBlowSpirits(g *game.Game, controller uuid.UUID) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Spirit" && c.Controller == controller {
			out = append(out, c)
		}
	}
	return out
}

// Unpaid, the clause is the whole printed one: a black creature, a
// creature with mana value 4 and the caster's own creature are refused.
func TestCleaverBlowUnpaidClauseRefusesEachBracket(t *testing.T) {
	cases := []struct {
		name   string
		cost   string
		colors []string
		mine   bool
	}{
		{"a black creature", "{1}{B}", []string{"B"}, false},
		{"mana value 4", "{3}{G}", []string{"G"}, false},
		{"the caster's own creature", "{1}{G}", []string{"G"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			owner := opp.ID
			if tc.mine {
				owner = me.ID
			}
			bear := cleaverBlowCreature(g, owner, "Bear", tc.cost, tc.colors...)
			if _, err := castCleaverBlow(t, g, bear, nil); err == nil {
				t.Fatal("an unpaid Cleaver Blow targeted a creature its clause excludes")
			}
		})
	}
}

// Unpaid, against a creature the whole clause allows: it is destroyed,
// the caster and its controller each draw a card and lose 2 life, and
// the Spirit enters tapped.
func TestCleaverBlowUnpaidResolvesEveryBracket(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := cleaverBlowCreature(g, opp.ID, "Bear", "{1}{G}", "G")
	myHand, oppHand := me.Hand.Size(), opp.Hand.Size()
	myLife, oppLife := me.Life, opp.Life
	if _, err := castCleaverBlow(t, g, bear, nil); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Fatal("the target survived")
	}
	// Measured before the spell was put in hand: +1 for the draw each.
	if me.Hand.Size() != myHand+1 || opp.Hand.Size() != oppHand+1 {
		t.Errorf("hands %d/%d, want %d/%d", me.Hand.Size(), opp.Hand.Size(), myHand+1, oppHand+1)
	}
	if me.Life != myLife-2 || opp.Life != oppLife-2 {
		t.Errorf("life %d/%d, want %d/%d", me.Life, opp.Life, myLife-2, oppLife-2)
	}
	sp := cleaverBlowSpirits(g, me.ID)
	if len(sp) != 1 || !sp[0].Tapped {
		t.Fatalf("spirits %+v, want one tapped Spirit", sp)
	}
}

// All six paid: any creature, the caster's own black mana value 5 one
// included; only the caster draws, nobody loses life, and the Spirit
// enters untapped.
func TestCleaverBlowEveryBracketRemoved(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	big := cleaverBlowCreature(g, me.ID, "Big Black", "{3}{B}{B}", "B")
	myHand, myLife := me.Hand.Size(), me.Life
	if _, err := castCleaverBlow(t, g, big, []int{0, 1, 2, 3, 4, 5}); err != nil {
		t.Fatalf("CastSpell with every bracket removed: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(big) {
		t.Fatal("the target survived")
	}
	if me.Hand.Size() != myHand+1 {
		t.Errorf("hand %d, want %d (one card drawn)", me.Hand.Size(), myHand+1)
	}
	if me.Life != myLife {
		t.Errorf("life %d, want %d", me.Life, myLife)
	}
	sp := cleaverBlowSpirits(g, me.ID)
	if len(sp) != 1 || sp[0].Tapped {
		t.Fatalf("spirits %+v, want one untapped Spirit", sp)
	}
}

// Each combination of the three target brackets is its own clause: with
// only [an opponent controls] removed, the caster's own nonblack
// two-drop is legal and their black one is not; "you and its controller
// each" is then one player, who draws once and loses 2 life once.
func TestCleaverBlowCombinationClauses(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	black := cleaverBlowCreature(g, me.ID, "Black Bear", "{1}{B}", "B")
	if _, err := castCleaverBlow(t, g, black, []int{2}); err == nil {
		t.Fatal("[an opponent controls] removed still left [nonblack]; a black creature was accepted")
	}
	g2 := effectstest.NewCatalogGame(t)
	me = g2.Seats[g2.Turn.ActiveSeat]
	bear := cleaverBlowCreature(g2, me.ID, "Bear", "{1}{G}", "G")
	myHand, myLife := me.Hand.Size(), me.Life
	if _, err := castCleaverBlow(t, g2, bear, []int{2}); err != nil {
		t.Fatalf("CastSpell at the caster's own creature with [an opponent controls] removed: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g2)
	if g2.Battlefield.Contains(bear) {
		t.Fatal("the target survived")
	}
	if me.Hand.Size() != myHand+1 || me.Life != myLife-2 {
		t.Errorf("hand %d life %d, want %d and %d", me.Hand.Size(), me.Life, myHand+1, myLife-2)
	}
	for mask := 0; mask < 8; mask++ {
		var paid []int
		for k := 0; k < 3; k++ {
			if mask&(1<<k) != 0 {
				paid = append(paid, k)
			}
		}
		spec := game.TargetSpecUnderOptionalCosts(nil, game.OptionalCostsFor(cleaverBlowOracleForTest), append(paid, 4))
		if spec == nil {
			t.Fatalf("mask %d: no clause", mask)
		}
		wantB, wantMV, wantOpp := mask&1 == 0, mask&2 == 0, mask&4 == 0
		if got := containsWord(spec.Label, "nonblack"); got != wantB {
			t.Errorf("mask %d: %q nonblack=%v", mask, spec.Label, got)
		}
		if got := containsWord(spec.Label, "mana value"); got != wantMV {
			t.Errorf("mask %d: %q mana value=%v", mask, spec.Label, got)
		}
		if got := containsWord(spec.Label, "opponent"); got != wantOpp {
			t.Errorf("mask %d: %q opponent=%v", mask, spec.Label, got)
		}
	}
}

func containsWord(s, w string) bool {
	for i := 0; i+len(w) <= len(s); i++ {
		if s[i:i+len(w)] == w {
			return true
		}
	}
	return false
}
