package botarena

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/model"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func TestMergeFunnelAddsPromptTruncations(t *testing.T) {
	var dst model.Stats
	mergeFunnel(&dst, model.Stats{PromptTruncations: 2})
	mergeFunnel(&dst, model.Stats{PromptTruncations: 3})
	if dst.PromptTruncations != 5 {
		t.Errorf("PromptTruncations = %d, want 5", dst.PromptTruncations)
	}
}

// A run's temperature reaches the model and the report's model line, and
// a run without one sends and says nothing.
func TestTheTemperatureReachesTheSeatAndTheReport(t *testing.T) {
	zero := 0.0
	seat := uuid.New()
	in := aiseat.Input{
		Seat: seat,
		View: protocol.GameView{Seats: []protocol.PlayerView{{ID: seat.String(), Name: "Bot0", Life: 40}}},
		Moves: []legal.Move{
			{Kind: legal.KindPass, Label: "Pass priority", Player: seat},
			{Kind: legal.KindCast, Label: "Cast Bear", Player: seat, Params: []byte(`{"instance_id":"b"}`)},
		},
	}
	for _, temp := range []*float64{nil, &zero} {
		client := model.AlwaysIndex(1)
		cfg := Config{Client: client, Temperature: temp, Models: tiers.Models{Routine: "m"}}
		pol, _, err := newSeat(cfg, SeatSpec{Tier: tiers.Assisted}, 1, 0)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_, err = pol.Decide(ctx, in)
		cancel()
		if err != nil {
			t.Fatal(err)
		}
		reqs := client.Requests()
		if len(reqs) != 1 || reqs[0].Temperature != temp {
			t.Fatalf("temperature %v: requests %+v", temp, reqs)
		}
		md := Summary{Config: describeConfig(cfg)}.Markdown()
		if got := strings.Contains(md, ", temperature 0\n"); got != (temp != nil) {
			t.Errorf("temperature %v on the report's model line: %v\n%s", temp, got, md)
		}
	}
}
