package tiers_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/model"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

type sharedOwnKey struct{ client model.Client }

func (k sharedOwnKey) SeatClient(aiseat.SeatSpec) model.Client { return k.client }

// The configured temperature and context size are the server's model's
// own, and never reach a seat on its owner's own key: its hosted model
// may refuse the first, and the second says nothing about it.
func TestTheServersModelSettingsStayOffAnOwnKeySeat(t *testing.T) {
	temp := 0.0
	server, own := model.AlwaysIndex(1), model.AlwaysIndex(1)
	f := tiers.NewFactory(tiers.FactoryOptions{Client: server, OwnKeys: sharedOwnKey{own}, Temperature: &temp, ContextTokens: 1})

	ask := func(seat aiseat.SeatSpec, client *model.FakeClient) (model.Request, []string) {
		t.Helper()
		p, err := f.NewPolicy(seat)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		tracer, ok := aiseat.Capability[aiseat.Tracer](p)
		if !ok {
			t.Fatal("a model seat has no Tracer")
		}
		in := window()
		in.View.Seats = append(in.View.Seats, protocol.PlayerView{ID: "opp", Name: "Opponent",
			Graveyard: protocol.ZoneView{Cards: []protocol.CardView{{Name: "A Card With A Long Enough Name To Be Worth Dropping"}}}})
		_, tr, err := tracer.DecideTraced(ctx, in)
		if err != nil {
			t.Fatal(err)
		}
		reqs := client.Requests()
		if len(reqs) != 1 {
			t.Fatalf("model calls = %d, want 1", len(reqs))
		}
		return reqs[0], tr.PromptDropped
	}

	got, dropped := ask(aiseat.SeatSpec{PlayerID: seat, Tier: "assisted"}, server)
	if got.Temperature == nil || *got.Temperature != 0 {
		t.Errorf("the server's model got temperature %v, want 0", got.Temperature)
	}
	if len(dropped) == 0 {
		t.Error("a one-token context dropped nothing from the server's model's prompt")
	}
	got, dropped = ask(aiseat.SeatSpec{PlayerID: seat, Tier: "assisted", KeyOwner: uuid.New(), KeyModel: "theirs"}, own)
	if got.Temperature != nil {
		t.Errorf("an own-key seat got temperature %v, want none", *got.Temperature)
	}
	if len(dropped) != 0 {
		t.Errorf("an own-key seat's prompt lost %v to the server's context size", dropped)
	}
}
