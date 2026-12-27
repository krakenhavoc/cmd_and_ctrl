package aiseat

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// The runner swaps a cast only for the same cast: another target, X or
// kicker is another decision, and the locks are the one thing that may
// differ (#8821).
func TestSameCastBesidesLocks(t *testing.T) {
	seat, card := uuid.New(), uuid.New()
	mv := func(params string) legal.Move {
		return legal.Move{Kind: legal.KindCast, Type: "cast_spell", Player: seat, Source: card, Params: json.RawMessage(params)}
	}
	base := mv(`{"instance_id":"a","x_value":2,"locked_sources":["f"]}`)
	for params, want := range map[string]bool{
		`{"instance_id":"a","x_value":2,"locked_sources":["m","p"]}`: true,
		`{"instance_id":"a","x_value":2}`:                            true,
		`{"instance_id":"a","x_value":3,"locked_sources":["f"]}`:     false,
		`{"instance_id":"a","x_value":2,"optional_costs":[0]}`:       false,
	} {
		if got := sameCastBesidesLocks(base, mv(params)); got != want {
			t.Errorf("%s the same cast = %v, want %v", params, got, want)
		}
	}
	other := base
	other.Source = uuid.New()
	if sameCastBesidesLocks(base, other) {
		t.Error("a cast of another card is not the same cast")
	}
}
