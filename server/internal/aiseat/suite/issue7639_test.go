package suite

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// issue7639Position is a fresh copy of a strength position, free to edit.
func issue7639Position(t *testing.T, id string) Position {
	t.Helper()
	p, err := LoadFile(strengthDir + "/" + id + ".json.gz")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestPawnBlocksBeforeDamnation pins #7639's judged-7c00e4d3-925-s1 to
// Config.BlockSweepPaysDeaths.
func TestPawnBlocksBeforeDamnation(t *testing.T) {
	p := issue7639Position(t, "judged-7c00e4d3-925-s1")
	for _, on := range []bool{true, false} {
		cfg := heuristic.DefaultConfig()
		cfg.BlockSweepPaysDeaths = on
		r := Run(context.Background(), []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
		if (r.Outcome == OutcomeAgree) != on {
			t.Errorf("BlockSweepPaysDeaths %v: chose %q (%s)", on, r.Label, r.Reason)
		}
	}
}

// TestDeathDrainsChumpAfterTheWalkerBlock is judged-15d9f600-1225-s3 one
// block later: Thopter is in front of Solemn Simulacrum, Tezzeret lives,
// and Myr Retriever is still home. The bot spent it on killing Solemn, and
// the next seat's death drains took the 10 life left; with
// Config.BlockReadsDeathDrains it chumps Satoru.
func TestDeathDrainsChumpAfterTheWalkerBlock(t *testing.T) {
	p := issue7639Position(t, "judged-15d9f600-1225-s3")
	solemn := ""
	cards := p.Input.View.Battlefield.Cards
	for i := range cards {
		if cards[i].Name == "Solemn Simulacrum" {
			solemn = cards[i].InstanceID
		}
	}
	for i := range cards {
		if cards[i].Name == "Thopter" {
			cards[i].BlockingTarget = solemn
		}
	}
	var moves []legal.Move
	for _, m := range p.Input.Moves {
		if !strings.HasSuffix(m.Label, "with Thopter") {
			moves = append(moves, m)
		}
	}
	p.Input.Moves = moves
	for on, want := range map[bool]string{true: "Block Satoru Umezawa with Myr Retriever", false: "Block Solemn Simulacrum with Myr Retriever"} {
		cfg := heuristic.DefaultConfig()
		cfg.BlockReadsDeathDrains = on
		d, err := heuristic.NewWithConfig(cfg).Decide(context.Background(), p.Input)
		if err != nil {
			t.Fatal(err)
		}
		if got := moves[d.Index].Label; got != want {
			t.Errorf("BlockReadsDeathDrains %v: chose %q (%s), want %q", on, got, d.Reason, want)
		}
	}
}
