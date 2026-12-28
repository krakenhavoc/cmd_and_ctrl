package heuristic

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// Seed 2600102 (orzhov-aristocrats, mono-black-aristocrats, esper-control,
// golgari-reanimator), round 11, seat 0's precombat main. Generous Gift is
// held for Avenger of Zendikar; with the switch off Teysa, Orzhov Scion
// exiles Avenger by sacrificing Selfless Spirit, Teysa herself and the
// commander Teysa Karlov. With it on the Gift is cast at Avenger instead.
func TestAHeldGiftGoesBeforeTeysasSacrifice(t *testing.T) {
	in := loadTestdataInput(t, "testdata/bot260-teysa-over-held-gift.json.gz")
	run := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label + " | " + d.Reason
	}
	if got := run(DefaultConfig()); !strings.HasPrefix(got, "Cast Generous Gift targeting Avenger of Zendikar") {
		t.Errorf("chose %q, want the held Gift at Avenger", got)
	}
	off := DefaultConfig()
	off.HeldRemovalBeforeSacrifice = false
	if got := run(off); !strings.HasPrefix(got, "Teysa, Orzhov Scion:") {
		t.Errorf("switch off, chose %q: want Teysa's sacrifice, as in the game", got)
	}
}

// The rule reads only a sacrificing activation, a held cast at one of its
// targets, and a held cast worth more.
func TestHeldRemovalBeforeSacrificeBounds(t *testing.T) {
	act := func(sac []string, target string) legal.Move {
		return legal.Move{Type: legal.TypeActivateAbility, Kind: legal.KindActivate, Params: mustJSONInternal(t, map[string]any{
			"source_card_id": "teysa", "ability_index": 0, "sacrifice_ids": sac,
			"targets": []map[string]string{{"kind": "card", "id": target}}})}
	}
	cast := func(target string) legal.Move {
		return legal.Move{Type: legal.TypeCastSpell, Kind: legal.KindCast, Params: mustJSONInternal(t, map[string]any{
			"instance_id": "gift", "from_zone": "hand",
			"targets": []map[string]string{{"kind": "card", "id": target}}})}
	}
	p := NewWithConfig(DefaultConfig())
	cases := []struct {
		name    string
		take    legal.Move
		held    legal.Move
		heldVal float64
		want    bool
	}{
		{"sacrifice at the held card's target", act([]string{"a", "b"}, "avenger"), cast("avenger"), 99, true},
		{"held card worth less", act([]string{"a"}, "avenger"), cast("avenger"), 50, false},
		{"another target", act([]string{"a"}, "avenger"), cast("six"), 99, false},
		{"a row that sacrifices nothing", act(nil, "avenger"), cast("avenger"), 99, false},
	}
	for _, c := range cases {
		moves := []legal.Move{c.take, c.held}
		if _, got := p.heldRemovalBeforeSacrifice(moves, 0, 87, []int{1}, []float64{c.heldVal}); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
	off := DefaultConfig()
	off.HeldRemovalBeforeSacrifice = false
	moves := []legal.Move{act([]string{"a"}, "avenger"), cast("avenger")}
	if _, got := NewWithConfig(off).heldRemovalBeforeSacrifice(moves, 0, 87, []int{1}, []float64{99}); got {
		t.Error("switch off: the rule fired")
	}
}

func mustJSONInternal(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
