package heuristic

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// Seed 2600101 (mono-black-aristocrats, esper-control, orzhov-aristocrats,
// golgari-reanimator), round 8, seat 3: an opponent's Noxious Gearhulk
// trigger targets Sun Titan. With the switch on Sun Titan is sacrificed in
// response; off, the bot passed and Gearhulk's controller gained 6 life.
func TestGearhulksTriggerDoomsItsTarget(t *testing.T) {
	in := loadTestdataInput(t, "testdata/bot260-gearhulk-at-sun-titan.json.gz")
	run := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	if got := run(DefaultConfig()); !strings.HasSuffix(got, "(sacrificing Sun Titan)") {
		t.Errorf("chose %q, want Sun Titan sacrificed in response", got)
	}
	off := DefaultConfig()
	off.EntersRemovalDooms = false
	if got := run(off); got != "Pass priority" {
		t.Errorf("switch off, chose %q: want the pass of the game", got)
	}
}

func TestEntersDestroyTrigger(t *testing.T) {
	src := func(n int) *protocol.CardView {
		return &protocol.CardView{Purpose: &protocol.PurposeView{EntersRemovesCreature: n}}
	}
	cases := []struct {
		name  string
		src   *protocol.CardView
		label string
		want  bool
	}{
		{"Gearhulk", src(1), "Noxious Gearhulk — destroy another target creature, gain life equal to its toughness", true},
		{"Chupacabra", src(1), "Ravenous Chupacabra — Destroy target creature an opponent controls", true},
		{"Mutineer's exile", src(1), "Amphin Mutineer — exile up to one target non-Elemental creature", false},
		{"undeclared source", src(0), "Some Creature — destroy target creature", false},
		{"no source", nil, "destroy target creature", false},
	}
	for _, c := range cases {
		if got := entersDestroyTrigger(c.src, &protocol.StackItemView{Kind: "triggered", Label: c.label}); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
