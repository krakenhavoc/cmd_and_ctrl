package botarena

import (
	"os"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// BenchmarkPerf4BigBoardView is one room view rebuild on a big board
// (#3615, perf4, #7065). The bots got better since perf3 and its
// 150-permanent board is no longer reached, so the board is the first
// of BOTARENA_PERF_BOARD (default 80) permanents in the tokens table at
// BOTARENA_PERF_SEED (default 47004), played lockstep. Each iteration
// takes a write lock first, so every view is built for a new
// generation, as after a real commit. Needs CMDCTRL_SCRYFALL_DUMP:
//
//	CMDCTRL_SCRYFALL_DUMP=<dump> go test ./internal/botarena/ -run '^$' -bench Perf4BigBoard -benchmem
func BenchmarkPerf4BigBoardView(b *testing.B) {
	dump := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if dump == "" {
		b.Skip("needs CMDCTRL_SCRYFALL_DUMP: the decks are built from the real catalog")
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(dump); err != nil {
		b.Fatalf("load %s: %v", dump, err)
	}
	seed := uint64(47004)
	if s := os.Getenv("BOTARENA_PERF_SEED"); s != "" {
		n, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			b.Fatalf("BOTARENA_PERF_SEED: %v", err)
		}
		seed = n
	}
	board := 80
	if s := os.Getenv("BOTARENA_PERF_BOARD"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil {
			b.Fatalf("BOTARENA_PERF_BOARD: %v", err)
		}
		board = n
	}
	var seats []SeatSpec
	for _, d := range WideStrengthTables[0] {
		seats = append(seats, SeatSpec{Tier: tiers.Heuristic, Deck: d})
	}
	cfg := Config{Seats: seats, Games: 1, Seed: seed, TurnBudget: 40, Wall: 20 * time.Minute, Lockstep: true, Index: idx}
	var big *game.Game
	perfPlayChecked(b, cfg, seed, 1<<30, false, func(g *game.Game) bool {
		var n int
		g.ReadSnapshot(func() { n = len(g.Battlefield.Cards) })
		if n >= board {
			big = g
			return true
		}
		return false
	})
	if big == nil {
		b.Fatalf("the game never reached %d permanents", board)
	}
	g := big
	for b.Loop() {
		g.WithWriteLock(func() {})
		_ = protocol.ViewOfGame(g)
	}
}

// TestPerf4AnswersAsBefore holds perf4's view speed-ups (#3615, #7065)
// to the answers they replace, after every committed move of a lockstep
// table:
//
//   - the target walks (game.specMatchesLocked) read each candidate in
//     place instead of a heap copy: safe only while nothing a walk calls
//     writes to a card, so a full room view, which runs every walk the
//     table has, must leave every card in every zone exactly as it was;
//   - the view's charged-cost stamp asks one frame-wide "is any mana
//     ability taxed" gate (game.ManaAbilityChargesManaWith): for every
//     mana ability on the battlefield it answers as the per-row
//     ManaAbilityChargesManaForEffect does.
//
// The starting-loyalty test has its own (protocol,
// TestMentionsPlaneswalkerIsTheLoweredContains). The synthetic table
// runs on every PR; with CMDCTRL_SCRYFALL_DUMP the token and wide
// tables run too.
func TestPerf4AnswersAsBefore(t *testing.T) {
	// #10342: a lockstep game, the package's longest (about 400 s alone
	// under -race), so it starts at once instead of queueing for a
	// ParallelGame slot behind the others.
	t.Parallel()
	type table struct {
		name  string
		decks []string
		turns int
	}
	tables := []table{{"synthetic", []string{"", TricksDeckID, "", AnswersDeckID}, 12}}
	var idx *cards.Index
	if dump := os.Getenv("CMDCTRL_SCRYFALL_DUMP"); dump != "" {
		idx = cards.NewIndex()
		if _, err := idx.Load(dump); err != nil {
			t.Fatalf("load %s: %v", dump, err)
		}
		tables = append(tables, table{"tokens", WideStrengthTables[0], 25}, table{"wide", WideStrengthTables[1], 25})
	}
	for _, tb := range tables {
		t.Run(tb.name, func(t *testing.T) {
			var seats []SeatSpec
			for _, d := range tb.decks {
				seats = append(seats, SeatSpec{Tier: tiers.Heuristic, Deck: d})
			}
			cfg := Config{Seats: seats, Games: 1, Seed: 47004, TurnBudget: tb.turns, Wall: 20 * time.Minute, Lockstep: true, Index: idx}
			var commits, cardsChecked, manaAbilities, gatedFalse int
			perfPlayChecked(t, cfg, 47004, 1<<30, false, func(g *game.Game) bool {
				commits++
				// A new generation, so the view is built and not reused,
				// and the layers are fresh before the clone is taken.
				g.WithWriteLock(func() {})
				g.ReadSnapshot(func() {})
				before := perf4Cards(g.Clone())
				_ = protocol.ViewOfGame(g)
				after := perf4Cards(g)
				if len(before) != len(after) {
					t.Fatalf("commit %d: the view changed the number of cards: %d, then %d", commits, len(before), len(after))
				}
				for i := range before {
					if !reflect.DeepEqual(before[i], after[i]) {
						t.Fatalf("commit %d: building the view wrote to %s (%s)", commits, before[i].Name, before[i].InstanceID)
					}
				}
				cardsChecked += len(before)
				g.ReadSnapshot(func() {
					var gate game.ImposedSacrificeGate
					for _, c := range g.Battlefield.Cards {
						for i, ab := range game.ManaAbilitiesOf(&c) {
							manaAbilities++
							got := g.ManaAbilityChargesManaWith(&gate, c.Controller, c, ab)
							want := g.ManaAbilityChargesManaForEffect(c.Controller, c, ab)
							if got != want {
								t.Fatalf("commit %d, %s ability %d: gated %v, per row %v", commits, c.Name, i, got, want)
							}
							if !got {
								gatedFalse++
							}
						}
					}
				})
				return false
			})
			if commits < 100 || cardsChecked == 0 || manaAbilities == 0 {
				t.Fatalf("too little exercised: %d commits, %d cards, %d mana abilities", commits, cardsChecked, manaAbilities)
			}
			t.Logf("%d commits, %d card states held, %d mana abilities checked (%d charge nothing)", commits, cardsChecked, manaAbilities, gatedFalse)
		})
	}
}

// perf4Cards is every card in every zone of g, in zone order. Compared
// with reflect.DeepEqual against a deep g.Clone() taken before the view,
// so a write through a card's slices or maps shows too.
func perf4Cards(g *game.Game) []game.Card {
	var out []game.Card
	g.ReadSnapshot(func() {
		zones := []*game.Zone{g.Battlefield, g.Stack, g.Exile, g.PhasedOut}
		for _, p := range g.Seats {
			zones = append(zones, p.Hand, p.Library, p.Graveyard, p.Command)
		}
		for _, z := range zones {
			if z != nil {
				out = append(out, z.Cards...)
			}
		}
	})
	return out
}
