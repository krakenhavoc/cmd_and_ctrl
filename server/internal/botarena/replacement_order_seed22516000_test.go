package botarena

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// replacement_order_seed22516000_test.go — #10376: the engine soak's deal.
// On round 9 of seed 22516000, simic-ramp attacks mkc-deadly-disguise,
// which answers with Take the Bait while Gisela, Blade of Goldnight is out.
// Every attacker's damage opened a CR 616.1 order prompt with one answer:
// 23 of them in one turn. Take the Bait prevents all of the damage and
// does nothing more, and Gisela's halving does nothing more either, so
// the shield is applied first and nothing is asked
// (preventAllShieldLocked).

// orderPromptTally counts the distinct "replacement_order" prompts the
// seats were shown, by the labels of their options.
type orderPromptTally struct {
	mu   sync.Mutex
	seen map[string]string // choice ID -> its option labels
}

func (o *orderPromptTally) Observe(ev aiseat.DecisionEvent) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.seen == nil {
		o.seen = map[string]string{}
	}
	for _, c := range ev.Input.View.PendingChoices {
		if c.Kind != "replacement_order" || c.Chooser != ev.Seat.String() {
			continue
		}
		var labels []string
		for _, opt := range c.ReplacementOptions {
			labels = append(labels, opt.Label)
		}
		o.seen[c.ID] = strings.Join(labels, " | ")
	}
}

// Gated on CMDCTRL_SCRYFALL_DUMP like the other curated-deck tests.
func TestSeed22516000TakeTheBaitBesideGiselaAsksNoOrder(t *testing.T) {
	dump := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if dump == "" {
		t.Skip("needs CMDCTRL_SCRYFALL_DUMP: the decks are built from the real catalog")
	}
	ParallelGame(t)
	idx := cards.NewIndex()
	if _, err := idx.Load(dump); err != nil {
		t.Fatalf("load %s: %v", dump, err)
	}
	var seats []SeatSpec
	for _, d := range []string{"mkc-deadly-disguise", "mono-red-aggro", "simic-ramp", "otc-grand-larceny"} {
		seats = append(seats, SeatSpec{Tier: tiers.Heuristic, Deck: d})
	}
	cfg := Config{Seats: seats, Games: 1, Seed: 22516000, Rotate: true, TurnBudget: 40, Wall: 20 * time.Minute, Lockstep: true, Index: idx}
	cfg.Runner.BlockGrace = -1 // --block-grace 0
	tally := &orderPromptTally{}
	cfg.Runner.Observer = tally
	res, err := Play(context.Background(), cfg, cfg.Seed, Order(len(cfg.Seats), 0, true))
	if err != nil {
		t.Fatalf("Play: %v", err)
	}
	if res.Stalled {
		t.Fatalf("the game stalled:\n%s", res.StallDump)
	}
	bait, gisela := 0, 0
	for id, labels := range tally.seen {
		t.Logf("order prompt %s: %s", id, labels)
		if strings.Contains(labels, "Gisela") {
			gisela++
			if strings.Contains(labels, "Take the Bait") {
				bait++
			}
		}
	}
	if bait != 0 {
		t.Errorf("%d order prompts for Take the Bait beside Gisela, want none (the issue saw 23)", bait)
	}
	if gisela == 0 {
		t.Errorf("no order prompt for Gisela at all: the deal no longer reaches the issue's turn, so the test shows nothing (it saw Gisela's doubling beside Torbran asked 5 times)")
	}
}
