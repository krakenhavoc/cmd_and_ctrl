package game

import (
	"testing"

	"github.com/google/uuid"
)

// An "if you have N or more cards in hand" (broken by a fall) sees a land
// put from that hand, and one "or fewer" (broken by a rise) sees a card
// returned to it (#8572). Neither sees the other direction, or another
// player's hand.
func TestAHandSizeConditionSeesALandLeaveOrJoinTheHand(t *testing.T) {
	you, them := uuid.New(), uuid.New()
	for _, c := range []struct {
		name        string
		moves       lifeDirection
		broken      lifeDirection
		mover, read uuid.UUID
		want        bool
	}{
		{"a land put from the hand, at least N", lifeDown, lifeDown, you, you, true},
		{"a land put from the hand, at most N", lifeDown, lifeUp, you, you, false},
		{"a land returned, at most N", lifeUp, lifeUp, you, you, true},
		{"a land returned, at least N", lifeUp, lifeDown, you, you, false},
		{"another player's hand", lifeDown, lifeDown | lifeUp, them, you, false},
	} {
		a, b := newTriggerAccess(c.mover), newTriggerAccess(c.read)
		a.handMoves[c.mover] = c.moves
		b.handReads[c.read] = c.broken
		if got := playerConditionSees(&a, &b); got != c.want {
			t.Errorf("%s: seen %v, want %v", c.name, got, c.want)
		}
	}
}
