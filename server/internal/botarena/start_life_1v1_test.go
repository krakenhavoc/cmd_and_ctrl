package botarena_test

import (
	"context"
	"fmt"
	"math"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/botarena"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/draft"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// start_life_limited_test.go is #7192's 1v1 head to head: one
// contestant against another on 20-life duels. By default it is today's
// heuristic (Config.ScaleLifeToStart and ScaleReserveLife on) against
// heuristic-fixedlife, on decks the draft bot drafted and built from the
// c2d fixture set (Limited): each pair of neighbouring seats of a draft
// is a deal. With H2H_DECKS=standard the deals are the two curated
// Standard decks (both mirrors and the cross pairing) on successive
// seeds, which needs $CMDCTRL_SCRYFALL_DUMP. Each deal is played four
// times: each contestant on each deck, each seating. A measurement, not
// a gate: it logs the numbers and fails only if no game was decided.
//
// Gated like the other whole-game tests (AISEAT_GAME_TESTS). H2H_ON and
// H2H_OFF name the contestants (default heuristic and
// heuristic-fixedlife), H2H_DEALS the number of drafts (Limited, four
// deals each) or of seeds (Standard, three deals each), default 4.
func TestStartLifeOneVOneHeadToHead(t *testing.T) {
	requireGameTests(t)
	spec := func(env, def string) (botarena.SeatSpec, string) {
		name := os.Getenv(env)
		if name == "" {
			name = def
		}
		s, err := botarena.ParseContestant(name)
		if err != nil {
			t.Fatalf("ParseContestant(%q): %v", name, err)
		}
		return s, name
	}
	onSpec, on := spec("H2H_ON", string(tiers.Heuristic))
	offSpec, off := spec("H2H_OFF", botarena.FixedLifeContestant)
	n := 4
	if s := os.Getenv("H2H_DEALS"); s != "" {
		var err error
		if n, err = strconv.Atoi(s); err != nil {
			t.Fatalf("H2H_DEALS: %v", err)
		}
	}

	type deal struct {
		name  string
		seed  uint64
		a, b  string
		lists map[string]func() []game.Card
	}
	var deals []deal
	var index *cards.Index
	format := "Limited (c2d drafts)"
	seed0 := uint64(230000)
	if os.Getenv("H2H_DECKS") == "standard" {
		format, seed0 = "Standard", 240000
		path := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
		if path == "" {
			t.Skip("H2H_DECKS=standard needs CMDCTRL_SCRYFALL_DUMP")
		}
		index = cards.NewIndex()
		if _, err := index.Load(path); err != nil {
			t.Fatalf("load %s: %v", path, err)
		}
		const gr, og = "standard-goblin-rush", "standard-overgrowth"
		for i := range n {
			seed := seed0 + uint64(i)
			for _, p := range [][2]string{{gr, og}, {gr, gr}, {og, og}} {
				deals = append(deals, deal{name: fmt.Sprintf("seed %d %s/%s", seed, p[0], p[1]), seed: seed, a: p[0], b: p[1]})
			}
		}
	} else {
		idx, src := draftFixture(t)
		rater := draft.Rater{Facts: draft.CatalogFacts(idx)}
		for d := range n {
			seed := seed0 + uint64(d)
			pools := draftPools(t, src, seed, draft.BotPicker{Seed: seed, Rater: &rater})
			for p := 0; p+1 < len(pools); p += 2 {
				deals = append(deals, deal{
					name: fmt.Sprintf("draft %d seats %d/%d", seed, p, p+1),
					seed: seed*100 + uint64(p), a: "a", b: "b",
					lists: map[string]func() []game.Card{
						"a": draftedDeck(t, idx, rater, pools[p], seed),
						"b": draftedDeck(t, idx, rater, pools[p+1], seed),
					},
				})
			}
		}
	}

	won, lost, undecided := 0, 0, 0
	pairOn, pairOff, pairSplit := 0, 0, 0
	started := time.Now()
	for _, dl := range deals {
		// wins[s] is the games H2H_ON won with deck a (s 0) or b (s 1).
		var wins, games [2]int
		for s, decks := range [][2]string{{dl.a, dl.b}, {dl.b, dl.a}} {
			o, f := onSpec, offSpec
			o.Name, o.Deck = "on", decks[0]
			f.Name, f.Deck = "off", decks[1]
			cfg := botarena.Config{
				Seats:        []botarena.SeatSpec{o, f},
				Lists:        dl.lists,
				Index:        index,
				Games:        1,
				Lockstep:     true,
				TurnBudget:   40,
				Wall:         2 * time.Minute,
				StartingLife: 20,
			}
			for _, order := range [][]int{{0, 1}, {1, 0}} {
				res, err := botarena.Play(context.Background(), cfg, dl.seed, order)
				if err != nil {
					t.Fatalf("Play: %v", err)
				}
				switch {
				case res.Winner < 0:
					undecided++
					continue
				case order[res.Winner] == 0:
					won++
					wins[s]++
				default:
					lost++
				}
				games[s]++
			}
		}
		// A deal is H2H_ON's when it won more games with both decks,
		// H2H_OFF's when it lost more with both.
		switch {
		case 2*wins[0] > games[0] && 2*wins[1] > games[1]:
			pairOn++
		case 2*wins[0] < games[0] && 2*wins[1] < games[1]:
			pairOff++
		default:
			pairSplit++
		}
		t.Logf("%s: deck a %d/%d, deck b %d/%d", dl.name, wins[0], games[0], wins[1], games[1])
	}
	total := won + lost
	if total == 0 {
		t.Fatal("no game was decided")
	}
	lo, hi := botarena.Wilson(won, total, 1.96)
	rate := float64(won) / float64(total)
	elo := 0.0
	if rate > 0 && rate < 1 {
		elo = -400 * math.Log10(1/rate-1)
	}
	t.Logf("%s vs %s, %s, seeds %d–%d, 20 life: %d / %d, %.1f%% (%.1f–%.1f), Elo %+.0f, %d undecided; deals %d / %d / %d split; %s",
		on, off, format, seed0, seed0+uint64(n)-1, won, total, 100*rate, 100*lo, 100*hi, elo, undecided, pairOn, pairOff, pairSplit, time.Since(started).Round(time.Second))
}
