package legal_test

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// life_sum_offers_test.go — #9403: a cast that pays life twice, once as a
// cost of its own and once for a {B} under K'rrik, is offered when the sum
// is payable (CR 119.4) and at no larger X. Both spells here have one {B}
// and no source of black mana.

const tapsKrrikOracle = "cbe3a4e7-5dbe-4f58-8ee6-a1762b65acfd"

func tapsPermanent(g *game.Game, p *game.Player, name, typeLine, oracle string, colors ...string) uuid.UUID {
	return battlefieldCard(g, p, game.Card{Name: name, TypeLine: typeLine, OracleID: oracle, Colors: colors, Power: 2, Toughness: 2})
}

type lifeSumMove struct {
	X      int  `json:"x_value"`
	Life   int  `json:"phyrexian_life"`
	Branch *int `json:"cost_branch"`
}

func lifeSumMoves(t *testing.T, casts []legal.Move) []lifeSumMove {
	t.Helper()
	out := make([]lifeSumMove, len(casts))
	for i, m := range casts {
		if err := json.Unmarshal(m.Params, &out[i]); err != nil {
			t.Fatalf("decode %s: %v", m.Params, err)
		}
	}
	return out
}

// Toxic Deluge under K'rrik with two Forests: 2 life for the {B}, and an
// X the rest of the life pays, one kept back as x.go keeps it.
func TestPayXLifeIsOfferedBesidePhyrexianLife(t *testing.T) {
	for life, wantX := range map[int]int{3: 0, 4: 1, 6: 3} {
		g, me := castTapsTable(t)
		tapsPermanent(g, me, "K'rrik, Son of Yawgmoth", "Legendary Creature — Phyrexian Horror Minion", tapsKrrikOracle, "B")
		basicLands(g, me, 2, "Forest")
		spell := handCard(me, game.Card{Name: "Toxic Deluge", TypeLine: "Sorcery", ManaCost: "{2}{B}", OracleID: "afaef788-34d1-460b-b884-9d7ae6ddeb18", Colors: []string{"B"}})
		me.Life = life
		moves := legal.EnumerateFor(g, me.ID)
		best := 0
		for _, m := range lifeSumMoves(t, cantSpendManaCastMoves(moves, spell)) {
			if m.Life != 1 {
				t.Errorf("%d life: a move claims %d symbols, want 1", life, m.Life)
			}
			best = max(best, m.X)
		}
		if best != wantX {
			t.Errorf("%d life: largest X offered = %d, want %d", life, best, wantX)
		}
		dispatchAll(t, g, me.ID, moves)
	}
}

// Bitter Triumph ({1}{B}; discard a card or pay 3 life) under K'rrik with
// one Forest: with a card to discard it costs 2 life, and the life branch
// 5, which the bot policy never offers as the seat's last life.
func TestBranchLifeIsOfferedBesidePhyrexianLife(t *testing.T) {
	for _, tc := range []struct {
		life, spare int
		branches    []int
	}{{4, 0, nil}, {4, 1, []int{0}}, {6, 0, []int{1}}} {
		g, me := castTapsTable(t)
		tapsPermanent(g, me, "K'rrik, Son of Yawgmoth", "Legendary Creature — Phyrexian Horror Minion", tapsKrrikOracle, "B")
		battlefieldCard(g, g.Seats[1], game.Card{Name: "Big", TypeLine: "Creature — Giant", Power: 3, Toughness: 3})
		basicLands(g, me, 1, "Forest")
		for i := 0; i < tc.spare; i++ {
			handCard(me, game.Card{Name: "Spare", TypeLine: "Sorcery", ManaCost: "{9}"})
		}
		spell := handCard(me, game.Card{Name: "Bitter Triumph", TypeLine: "Instant", ManaCost: "{1}{B}", OracleID: "776341cb-d2ec-423f-9250-92dc8bd8d503", Colors: []string{"B"}})
		me.Life = tc.life
		moves := legal.EnumerateFor(g, me.ID)
		seen := map[int]bool{}
		for _, m := range lifeSumMoves(t, cantSpendManaCastMoves(moves, spell)) {
			if m.Branch == nil || m.Life != 1 {
				t.Errorf("%d life: a move pays branch %v and %d symbols by life", tc.life, m.Branch, m.Life)
				continue
			}
			seen[*m.Branch] = true
		}
		if len(seen) != len(tc.branches) {
			t.Errorf("%d life, %d cards to discard: branches offered %v, want %v", tc.life, tc.spare, seen, tc.branches)
		}
		for _, b := range tc.branches {
			if !seen[b] {
				t.Errorf("%d life, %d cards to discard: branch %d not offered", tc.life, tc.spare, b)
			}
		}
		dispatchAll(t, g, me.ID, moves)
	}
}
