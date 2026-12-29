package suite

import (
	"context"
	"sync"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// countingPolicy counts the positions it is asked.
type countingPolicy struct {
	aiseat.Policy
	mu    sync.Mutex
	asked []string
}

func (c *countingPolicy) Decide(ctx context.Context, in aiseat.Input) (aiseat.Decision, error) {
	c.mu.Lock()
	c.asked = append(c.asked, in.Seat.String())
	c.mu.Unlock()
	return c.Policy.Decide(ctx, in)
}

// #9999: RunOptions.PolicyFor answers a position that carries its seat's
// decklist, and only such a position; nil from it keeps Run's policy.
func TestPolicyForAnswersOnlyAPositionWithItsOwnDeck(t *testing.T) {
	told := loadOwnDeckFixture(t)
	untold := told
	untold.ID += "-untold"
	untold.OwnDeck = nil
	run := &countingPolicy{Policy: heuristicTier(t)}
	own := &countingPolicy{Policy: heuristicTier(t)}
	var offered []string
	Run(context.Background(), []Position{told, untold}, run, RunOptions{
		Parallel: 2,
		PolicyFor: func(p Position) aiseat.Policy {
			offered = append(offered, p.ID)
			return own
		},
	})
	if len(offered) != 1 || offered[0] != told.ID {
		t.Errorf("PolicyFor was offered %v, want only %s", offered, told.ID)
	}
	if len(own.asked) != 1 || len(run.asked) != 1 {
		t.Errorf("PolicyFor's policy asked %d, Run's %d; want 1 and 1", len(own.asked), len(run.asked))
	}

	run = &countingPolicy{Policy: heuristicTier(t)}
	Run(context.Background(), []Position{told}, run, RunOptions{
		PolicyFor: func(Position) aiseat.Policy { return nil },
	})
	if len(run.asked) != 1 {
		t.Errorf("with PolicyFor returning nil, Run's policy was asked %d times, want 1", len(run.asked))
	}
}
