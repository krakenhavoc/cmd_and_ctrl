package protocol

import (
	"testing"
)

// pay_to_prevent_view_test.go — S82 (#5458): Guardian Angel's pay-{1}
// shields a seat may buy ride its own PlayerView (pay_to_prevent), and no
// other seat's frame carries them.

func TestPayToPreventRowsAreTheSeatsOwn(t *testing.T) {
	g := busyTable(t, 1)
	payer := g.Seats[0]
	other := g.Seats[1]
	g.WithWriteLock(func() {
		if !g.GrantPayToPreventThisTurnForEffect(other.ID, payer.ID, other.ID, 1, "{1}", "test grant") {
			t.Fatal("grant not registered")
		}
	})
	seatOf := func(v GameView, idOf string) *PlayerView {
		for i := range v.Seats {
			if v.Seats[i].ID == idOf {
				return &v.Seats[i]
			}
		}
		return nil
	}
	own := seatOf(ViewOfGameFor(g, payer.ID.String()), payer.ID.String())
	if own == nil || len(own.PayToPrevent) != 1 || own.PayToPrevent[0].Target != other.ID.String() || own.PayToPrevent[0].Cost != "{1}" || own.PayToPrevent[0].Amount != 1 || own.PayToPrevent[0].TargetName != other.Name {
		t.Fatalf("payer's own row = %+v", own)
	}
	if theirs := seatOf(ViewOfGameFor(g, other.ID.String()), payer.ID.String()); theirs == nil || len(theirs.PayToPrevent) != 0 {
		t.Errorf("another seat sees the payer's rows: %+v", theirs)
	}
}
