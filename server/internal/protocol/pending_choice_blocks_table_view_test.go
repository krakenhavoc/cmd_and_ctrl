package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestPendingChoiceSaysWhetherTheTableWaits — #8786: every seat's view
// carries the engine's own answer to "is every pass refused until this is
// answered?", so a client never works it out from the prompt's kind.
func TestPendingChoiceSaysWhetherTheTableWaits(t *testing.T) {
	g := newTwoSeatGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		// Asked outside a resolution: the one prompt play goes on around
		// (ADR 0018 §6).
		if err := g.QueuePayUnlessForEffect(opp.ID, uuid.New(), "{1}", "Pay {1}?"); err != nil {
			t.Fatalf("QueuePayUnlessForEffect: %v", err)
		}
		queueConfirmHooked(g, game.ConfirmPrompt{Chooser: opp.ID, Question: "Draw two cards?"}, nil, nil)
	})
	for _, viewer := range []string{me.ID.String(), opp.ID.String()} {
		v := FilterViewFor(ViewOfGame(g), viewer)
		got := map[string]bool{}
		for _, c := range v.PendingChoices {
			got[c.Kind] = c.BlocksTable
		}
		if len(got) != 2 || got["pay_unless"] || !got["confirm"] {
			t.Errorf("blocks_table by kind = %v, want pay_unless false and confirm true", got)
		}
	}
	if err := g.PassPriority(); err == nil {
		t.Error("a pass went through while a prompt the view calls blocking is open")
	}
}
