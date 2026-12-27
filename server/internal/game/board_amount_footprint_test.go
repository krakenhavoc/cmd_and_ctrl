package game

import (
	"testing"

	"github.com/google/uuid"
)

// board_amount_footprint_test.go — FootprintStep.AmountFromBoard and
// FootprintCondOpponents (#9070).

func (f condFixture) push(owner *Player, name, typeLine string) {
	f.g.Battlefield.PushTop(Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, Power: 1, Toughness: 1, Owner: owner.ID, Controller: owner.ID})
}

func TestAnAmountFromTheBoardIsWhatItsControllerControls(t *testing.T) {
	f := newCondFixture(t) // one creature of mine
	f.push(f.me, "Mine", "Creature — Vampire")
	f.push(f.me, "Kindred", "Kindred Enchantment — Vampire")
	f.push(f.opp, "Theirs", "Creature — Vampire")
	board := cond(FootprintCondBoard, 0)
	for name, c := range map[string]struct {
		subtype string
		want    int
	}{"creatures": {"", 2}, "a subtype, creature or not": {"Vampire", 2}, "none": {"Goblin", 0}} {
		t.Run(name, func(t *testing.T) {
			a := f.mustAccess(t, board,
				FootprintStep{Kind: FootprintDraw, AmountFromBoard: true, Subtype: c.subtype},
				FootprintStep{Kind: FootprintLoseLife, AmountFromBoard: true, Subtype: c.subtype},
				FootprintStep{Kind: FootprintLoseLifeEachOpponent, AmountFromBoard: true, Subtype: c.subtype})
			if a.draws[f.me.ID] != c.want || a.lifeLoss[f.me.ID] != c.want || a.lifeLoss[f.opp.ID] != c.want {
				t.Errorf("draws %d, my loss %d, theirs %d, want %d of each", a.draws[f.me.ID], a.lifeLoss[f.me.ID], a.lifeLoss[f.opp.ID], c.want)
			}
		})
	}
}

// The number stands only while the read of the board guards it.
func TestAnAmountFromTheBoardReadsTheBoard(t *testing.T) {
	f := newCondFixture(t)
	draw := FootprintStep{Kind: FootprintDraw, AmountFromBoard: true}
	if a := f.mustAccess(t, draw); !a.boardReads || !a.ownReads {
		t.Error("the step does not read the board")
	}
	if _, ok := f.access(t, cond(FootprintCondBoard, 0), FootprintStep{Kind: FootprintCounterOnSource, N: 1, Counter: CounterMinusOne}, draw); ok {
		t.Error("read after a step that could remove a creature")
	}
	if _, ok := f.access(t, cond(FootprintCondBoard, 0), FootprintStep{Kind: FootprintScry, AmountFromBoard: true}); ok {
		t.Error("read on a kind it is not defined for")
	}
}

// Only a player who could leave the game changes how many opponents I have.
func TestAnOpponentCountConflictsOnlyWithAnOpponentWhoCouldLeave(t *testing.T) {
	f := newCondFixture(t)
	a := f.mustAccess(t, cond(FootprintCondOpponents, 0), gainOne)
	if a.boardReads || a.playerReads[f.me.ID] || !a.playerReads[f.opp.ID] {
		t.Fatalf("board %v, players %v, want the opponents alone", a.boardReads, a.playerReads)
	}
	f.opp.Life = 1
	drain := f.mustAccess(t, FootprintStep{Kind: FootprintLoseLifeEachOpponent, N: 1})
	statics := func() layerStatics { return f.g.layerStaticsLocked() }
	if w := f.g.accessesConflictLocked(&drain, &a, map[uuid.UUID]bool{}, statics); w.reason != "" {
		t.Errorf("a drain nobody can die to: %q", w.reason)
	}
	if w := f.g.accessesConflictLocked(&drain, &a, map[uuid.UUID]bool{f.opp.ID: true}, statics); w.reason == "" {
		t.Error("a drain an opponent can die to does not conflict")
	}
}
