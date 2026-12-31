package botarena

import (
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// perf3_identity_internal_test.go holds perf3's two speed-ups (#3615)
// to the answers they replace, after every committed move of a
// lockstep table:
//
//   - legal's shared default enumeration (shared_enumeration.go): what
//     EnumerateFor and EnumerateReportDefaultLocked answer for every
//     seat, after the room's view has enumerated the state, is exactly
//     a fresh enumeration's moves and cuts;
//   - game.ManaAbilityIdentity: for every mana ability of every
//     permanent, the three answers the view stamps are the three
//     separate functions' answers, and (#10299, perf12)
//     game.ManaAbilityIdentityProduces adds ManaAbilityProducesLocked's.
//
// The synthetic table runs on every PR. With CMDCTRL_SCRYFALL_DUMP the
// token and wide tables (boards of 40 to 250 permanents, Exotic Orchard
// and Reflecting Pool among them) run too.
func TestPerf3AnswersAsBefore(t *testing.T) {
	ParallelGame(t) // #10342: a lockstep game, beside the others like it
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
			var commits, sharedAsks, manaAbilities, derived int
			perfPlayChecked(t, cfg, 47004, 1<<30, false, func(g *game.Game) bool {
				commits++
				for _, p := range g.Seats {
					// The view at this state has kept its report; ask
					// as the runner and as the view do, and fresh.
					got := legal.EnumerateFor(g, p.ID)
					var gotRep, wantRep legal.Report
					g.ReadSnapshot(func() {
						gotRep = legal.EnumerateReportDefaultLocked(g, p.ID)
						wantRep = legal.EnumerateReportLocked(g, p.ID, legal.Options{})
					})
					want := legal.EnumerateForWithOptions(g, p.ID, legal.Options{})
					if len(want) > 0 {
						sharedAsks++
					}
					if !reflect.DeepEqual(got, want) {
						t.Fatalf("commit %d, seat %s: shared EnumerateFor differs from a fresh enumeration:\n got  %d moves\n want %d moves", commits, p.Name, len(got), len(want))
					}
					if !reflect.DeepEqual(gotRep, wantRep) {
						t.Fatalf("commit %d, seat %s: shared report differs from a fresh one: %d/%d moves, %d/%d cuts",
							commits, p.Name, len(gotRep.Moves), len(wantRep.Moves), len(gotRep.Cuts), len(wantRep.Cuts))
					}
				}
				g.ReadSnapshot(func() {
					for _, c := range g.Battlefield.Cards {
						for i, ab := range game.ManaAbilitiesOf(&c) {
							manaAbilities++
							if ab.DerivedMatch != nil {
								derived++
							}
							noMana, opts, diff := game.ManaAbilityIdentity(g, c.Controller, c.InstanceID, ab)
							wantNoMana := game.ManaAbilityAddsNoMana(g, c.Controller, c.InstanceID, ab)
							wantOpts := game.ManaAbilityColorOptions(g, c.Controller, c.InstanceID, ab)
							wantDiff := len(wantOpts) > 0 && game.ManaAbilityAddsDifferentColors(g, c.Controller, c.InstanceID, ab)
							if noMana != wantNoMana || !reflect.DeepEqual(opts, wantOpts) || diff != wantDiff {
								t.Fatalf("commit %d, %s ability %d: identity (%v, %v, %v), separately (%v, %v, %v)",
									commits, c.Name, i, noMana, opts, diff, wantNoMana, wantOpts, wantDiff)
							}
							// #10299 (perf12): and the view's one reading
							// for the identity and what the row adds now.
							wantNow := ""
							if !wantNoMana {
								wantNow = game.ManaAbilityProducesLocked(g, c.Controller, c.InstanceID, ab)
							}
							noMana, opts, diff, now := game.ManaAbilityIdentityProduces(g, c.Controller, c.InstanceID, ab, "")
							if noMana != wantNoMana || !reflect.DeepEqual(opts, wantOpts) || diff != wantDiff || now != wantNow {
								t.Fatalf("commit %d, %s ability %d: shared (%v, %v, %v, %q), separately (%v, %v, %v, %q)",
									commits, c.Name, i, noMana, opts, diff, now, wantNoMana, wantOpts, wantDiff, wantNow)
							}
						}
					}
				})
				return false
			})
			if commits < 100 || sharedAsks == 0 || manaAbilities == 0 {
				t.Fatalf("too little exercised: %d commits, %d seat asks with moves, %d mana abilities", commits, sharedAsks, manaAbilities)
			}
			t.Logf("%d commits, %d seat asks with moves, %d mana abilities checked (%d derived)", commits, sharedAsks, manaAbilities, derived)
		})
	}
}
