package heuristic

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7632: an idle rock keeps mana for a held instant when the open mana pays
// for it, when the turn's land drop would, or when the window offers its cast
// (an alternative or reduced cost).
func TestPayableInstantMana(t *testing.T) {
	me := uuid.New()
	swamp := func() protocol.CardView {
		return protocol.CardView{InstanceID: uuid.NewString(), Controller: me.String(), TypeLine: "Basic Land — Swamp",
			ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, Produced: "{B}"}}}
	}
	trick := protocol.CardView{InstanceID: uuid.NewString(), Controller: me.String(), TypeLine: "Instant", ManaCost: "{1}{U}{R}"}
	v := protocol.GameView{Seats: []protocol.PlayerView{{ID: me.String()}, {ID: uuid.NewString(), Seat: 1}}}
	v.Seats[0].Hand.Cards = []protocol.CardView{trick}
	v.Battlefield.Cards = []protocol.CardView{swamp(), swamp()}
	params, err := json.Marshal(map[string]string{"instance_id": trick.InstanceID})
	if err != nil {
		t.Fatal(err)
	}
	pass := legal.Move{Kind: legal.KindPass}
	off := DefaultConfig()
	off.IdleRockKeepsPayable = false
	for _, c := range []struct {
		name  string
		cfg   Config
		moves []legal.Move
		want  int
	}{
		{"out of reach", DefaultConfig(), []legal.Move{pass}, 0},
		{"a land to play", DefaultConfig(), []legal.Move{pass, {Kind: legal.KindLand}}, 3},
		{"on offer", DefaultConfig(), []legal.Move{pass, {Kind: legal.KindCast, Params: params}}, 3},
		{"switch off", off, []legal.Move{pass}, 3},
	} {
		p := NewWithConfig(c.cfg)
		st := p.newState(aiseat.Input{View: v, Seat: me, Moves: c.moves})
		if got := p.payableInstantMana(st, c.moves); got != c.want {
			t.Errorf("%s: keeps %d mana, want %d", c.name, got, c.want)
		}
	}
}
