package suite

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// issue8264_test.go — #8264: Dig Through Time takes two of seven, 21
// pairs, and legal offered the first twelve in reveal order. These two
// windows passed only because the pair the bot would otherwise take was
// cut.

// withPairs is p with the look's moves rebuilt: every pair of its seven
// cards when ranked is false, else the pairs legal offers once the pool is
// walked in the order the bot's SearchOrder hook ranks it (pairs by pool
// index, the first MaxExpansionPerSource of them). Labels name the two
// cards in reveal order, as the frozen moves do.
func withPairs(t *testing.T, p Position, pol *heuristic.Policy, ranked bool) Position {
	t.Helper()
	ch := p.Input.View.PendingChoices[0]
	if ch.Kind != "choose_cards" || ch.ChooseMax != 2 || len(ch.Options) != 7 {
		t.Fatalf("%s: not a two-of-seven look: %s %d of %d", p.ID, ch.Kind, ch.ChooseMax, len(ch.Options))
	}
	base := p.Input.Moves[0]
	cut := strings.Index(base.Label, ": choose ")
	if cut < 0 {
		t.Fatalf("%s: unexpected label %q", p.ID, base.Label)
	}
	prefix := base.Label[:cut+len(": choose ")]
	at := map[string]int{}
	for i, o := range ch.Options {
		at[o.InstanceID] = i
	}
	pool := append([]protocol.CardView(nil), ch.Options...)
	limit := 21
	if ranked {
		order := pol.SearchOrder(p.Input)
		if order == nil {
			t.Fatalf("%s: no order for the bot's own look", p.ID)
		}
		score := func(c protocol.CardView) float64 {
			return order(legal.TargetCandidate{ID: uuid.MustParse(c.InstanceID)})
		}
		sort.SliceStable(pool, func(i, j int) bool { return score(pool[i]) > score(pool[j]) })
		limit = 12
	}
	var moves []legal.Move
	for i := range pool {
		for j := i + 1; j < len(pool) && len(moves) < limit; j++ {
			a, b := pool[i], pool[j]
			if at[a.InstanceID] > at[b.InstanceID] {
				a, b = b, a
			}
			raw, err := json.Marshal(map[string]any{"choice_id": ch.ID, "card_ids": []string{a.InstanceID, b.InstanceID}})
			if err != nil {
				t.Fatal(err)
			}
			m := base
			m.Params, m.Label = raw, prefix+a.Name+" "+b.Name
			moves = append(moves, m)
		}
	}
	p.Input.Moves = moves
	// A reject label the cut leaves out is not offered, which is fine.
	var keep []Matcher
	for _, r := range p.Expected.Reject {
		for _, m := range moves {
			if m.Label == r.Label {
				keep = append(keep, r)
				break
			}
		}
	}
	p.Expected.Reject = keep
	if err := p.prepare(); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestLookOffersTheBotsBestPair8264: with Config.LookOrderByPick the 12
// pairs legal offers hold the pair the bot takes out of all 21, in both
// windows; with it off, the reveal order's 12 do not.
func TestLookOffersTheBotsBestPair8264(t *testing.T) {
	for _, id := range []string{"judged-85ef7b58-1866-s3", "judged-8faad35d-1174-s1"} {
		p := loadIDs(t, id)[0]
		pol := heuristic.NewWithConfig(heuristic.DefaultConfig())
		pick := func(q Position) string {
			return Run(context.Background(), []Position{q}, pol, RunOptions{}).Results[0].Label
		}
		best := pick(withPairs(t, p, pol, false))
		if got := pick(withPairs(t, p, pol, true)); got != best {
			t.Errorf("%s: the ranked 12 pairs gave %q, all 21 give %q", id, got, best)
		}
		if got := pick(p); got == best {
			t.Errorf("%s: the reveal order's 12 pairs already hold %q; the window no longer shows the cut", id, got)
		}
		off := heuristic.DefaultConfig()
		off.LookOrderByPick = false
		if heuristic.NewWithConfig(off).SearchOrder(p.Input) != nil {
			t.Errorf("%s: with LookOrderByPick off the look keeps its reveal order (nil hook)", id)
		}
	}
}

// TestLookChargesTreasureCruiseUnderSheoldred8264: at 7 life under
// Sheoldred, the Apocalypse, Treasure Cruise's three draws cost 6 life.
// Offered all 21 pairs the bot takes it with Rapid Hybridization unless
// Config.LookPickDrawPunish charges those draws; the judge rejects it.
//
// It takes Thousand-Year Storm with Rapid Hybridization instead, which the
// label neither accepts nor rejects (the judge accepts Negate or Sol Ring):
// with eight mana the Storm is cast next turn beside Veyran and Storm-Kiln
// Artist. Recorded on #8264.
func TestLookChargesTreasureCruiseUnderSheoldred8264(t *testing.T) {
	p := loadIDs(t, "judged-85ef7b58-1866-s3")[0]
	for _, on := range []bool{true, false} {
		cfg := heuristic.DefaultConfig()
		cfg.LookPickDrawPunish = on
		pol := heuristic.NewWithConfig(cfg)
		r := Run(context.Background(), []Position{withPairs(t, p, pol, false)}, pol, RunOptions{}).Results[0]
		cruise := strings.Contains(r.Label, "Treasure Cruise")
		if cruise == on {
			t.Errorf("LookPickDrawPunish %v: chose %q", on, r.Label)
		}
		if !strings.Contains(r.Label, "Rapid Hybridization") {
			t.Errorf("LookPickDrawPunish %v: chose %q without the answer to Sheoldred", on, r.Label)
		}
	}
}
