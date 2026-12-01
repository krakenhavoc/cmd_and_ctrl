package actions

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestDispatchResolveChoiceRoutesRedistributeLife — #5537: a
// redistribute_life answer rides `life_from` and is routed on the
// choice's kind to ResolveRedistributeLife.
func TestDispatchResolveChoiceRoutesRedistributeLife(t *testing.T) {
	g := newGame(t)
	me, other := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		me.Life, other.Life = 7, 30
		g.AskRedistributeLifeForEffect(me.ID, uuid.Nil, "")
	})
	choice := pendingChoiceOfKind(g, game.PendingChoiceRedistributeLife)
	if choice == nil {
		t.Fatal("AskRedistributeLifeForEffect queued no prompt")
	}
	from := make([]string, len(choice.ChoosePlayers))
	for i, id := range choice.ChoosePlayers {
		from[i] = id.String()
		switch id {
		case me.ID:
			from[i] = other.ID.String()
		case other.ID:
			from[i] = me.ID.String()
		}
	}
	a, err := Decode(string(TypeResolveChoice), me.ID.String(), params(t, map[string]any{
		"choice_id": choice.ID.String(),
		"life_from": from,
	}))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if err := Dispatch(g, a); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	if me.Life != 30 || other.Life != 7 {
		t.Errorf("life %d / %d, want 30 / 7", me.Life, other.Life)
	}
}
