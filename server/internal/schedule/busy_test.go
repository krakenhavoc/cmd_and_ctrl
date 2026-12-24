package schedule

import (
	"testing"
	"time"
)

// Another player's write landing between a plan's checks and its insert
// (any write: the database has one write lock) must not fail the create.
func TestCreateSurvivesAnotherWriteLandingMidway(t *testing.T) {
	f := newFixture(t, "ann", "bob")
	other := make(chan error, 1)
	finished := false
	var otherErr error
	// allow runs after Create's reads and before its first write.
	allow := func() bool {
		go func() {
			_, err := f.d.ExecContext(ctx, `UPDATE users SET last_seen_at = 2 WHERE id = 'bob'`)
			other <- err
		}()
		select {
		case otherErr = <-other:
			finished = true
		case <-time.After(200 * time.Millisecond): // waiting for Create to commit
		}
		return true
	}
	p, err := f.s.Create(ctx, f.now, "ann", draft(f.now.Add(24*time.Hour), 4), allow)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if !finished {
		otherErr = <-other
	}
	if otherErr != nil {
		t.Fatalf("the other write: %v", otherErr)
	}
	if got := f.states(t, p.ID); got != "ann:seat" {
		t.Errorf("list = %q, want the host holding seat 1", got)
	}
}
