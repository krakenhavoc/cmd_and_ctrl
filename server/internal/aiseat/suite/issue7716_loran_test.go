package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestLoranDestroysTheBombardment pins Config.PriceEnterDestroys (#7716):
// with 7 lands the bot cast Secret Arcade over Loran of the Third Path,
// whose enters trigger destroys an opponent's Arcane Bombardment. The
// frozen view predates Loran's `enters_destroys`. Since #7879 the position
// passes without it, because Secret Arcade is no longer priced with Dusty
// Parlor's mana too. So the switch is pinned with SplitHalfCasts off: with
// the declaration stamped on its Loran, as a live view now carries it, the
// bot casts Loran, and without the switch it does not.
func TestLoranDestroysTheBombardment(t *testing.T) {
	var pos *Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-5707d650-1445-s3" {
			pos = &p
		}
	}
	if pos == nil {
		t.Fatalf("judged-5707d650-1445-s3 is not in %s", strengthDir)
	}
	stamped := *pos
	stamped.Input.View.Seats = append([]protocol.PlayerView(nil), pos.Input.View.Seats...)
	n := 0
	for i := range stamped.Input.View.Seats {
		s := &stamped.Input.View.Seats[i]
		cards := append([]protocol.CardView(nil), s.Hand.Cards...)
		for j := range cards {
			if cards[j].Name != "Loran of the Third Path" {
				continue
			}
			pv := protocol.PurposeView{}
			if cards[j].Purpose != nil {
				pv = *cards[j].Purpose
			}
			pv.EntersDestroys = "artifact,enchantment"
			cards[j].Purpose = &pv
			n++
		}
		s.Hand.Cards = cards
	}
	if n != 1 {
		t.Fatalf("stamped %d Lorans, want the one in hand", n)
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, []Position{stamped}, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s with Loran's declaration: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.SplitHalfCasts = false
	for _, r := range Run(ctx, []Position{stamped}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s with Loran's declaration and SplitHalfCasts off: chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
	cfg.PriceEnterDestroys = false
	for _, r := range Run(ctx, []Position{stamped}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
}
