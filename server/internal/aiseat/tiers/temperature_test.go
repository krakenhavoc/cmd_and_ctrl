package tiers_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/model"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

type sharedOwnKey struct{ client model.Client }

func (k sharedOwnKey) SeatClient(aiseat.SeatSpec) model.Client { return k.client }

// The configured temperature reaches the server's model and never a
// seat on its owner's own key, whose hosted model may refuse the field.
func TestTheTemperatureIsForTheServersModelOnly(t *testing.T) {
	temp := 0.0
	server, own := model.AlwaysIndex(1), model.AlwaysIndex(1)
	f := tiers.NewFactory(tiers.FactoryOptions{Client: server, OwnKeys: sharedOwnKey{own}, Temperature: &temp})

	ask := func(seat aiseat.SeatSpec, client *model.FakeClient) model.Request {
		t.Helper()
		p, err := f.NewPolicy(seat)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if _, err := p.Decide(ctx, window()); err != nil {
			t.Fatal(err)
		}
		reqs := client.Requests()
		if len(reqs) != 1 {
			t.Fatalf("model calls = %d, want 1", len(reqs))
		}
		return reqs[0]
	}

	if got := ask(aiseat.SeatSpec{PlayerID: seat, Tier: "assisted"}, server); got.Temperature == nil || *got.Temperature != 0 {
		t.Errorf("the server's model got temperature %v, want 0", got.Temperature)
	}
	got := ask(aiseat.SeatSpec{PlayerID: seat, Tier: "assisted", KeyOwner: uuid.New(), KeyModel: "theirs"}, own)
	if got.Temperature != nil {
		t.Errorf("an own-key seat got temperature %v, want none", *got.Temperature)
	}
}
