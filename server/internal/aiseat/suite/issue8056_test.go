package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestMulchIsTheLandDropOnALiveView: judged-f819b04f-786-s3 stays a known
// miss because its frozen Mulch declares no reveal. With the four cards the
// catalog now declares (RevealsLandsToHand, #8056), Mulch is cast before a
// 3-drop over Kheru Spellsnatcher, and with Config.PriceRevealedLands off
// it is not.
func TestMulchIsTheLandDropOnALiveView(t *testing.T) {
	p, err := LoadFile(strengthDir + "/judged-f819b04f-786-s3.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	stamped := false
	for si := range p.Input.View.Seats {
		cards := append([]protocol.CardView(nil), p.Input.View.Seats[si].Hand.Cards...)
		for i := range cards {
			if cards[i].Name != "Mulch" || cards[i].Purpose == nil {
				continue
			}
			pv := *cards[i].Purpose
			pv.RevealsLandsToHand = 4
			cards[i].Purpose = &pv
			stamped = true
		}
		p.Input.View.Seats[si].Hand.Cards = cards
	}
	if !stamped {
		t.Fatal("no Mulch in the frozen hand")
	}
	one := []Position{p}
	if r := Run(context.Background(), one, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("%s with the live field: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceRevealedLands = false
	if r := Run(context.Background(), one, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Errorf("%s agrees with PriceRevealedLands off too; the switch is not what fixes it", r.ID)
	}
}
