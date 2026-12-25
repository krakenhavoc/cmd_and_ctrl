package legal_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_sac_payment_test.go — #7925. When `sac_outlet` matches
// only because an opponent's item targets permanents of the seat's, a
// sacrifice outlet's move answers only if its sacrifice payment gives up
// one of those permanents (the item's target is gone). Woe
// Strider's "Sacrifice another creature" can never give up Woe Strider,
// so removal aimed at it no longer holds the outlet. A sweep, a combat,
// and a payment that gives up the target are unchanged.

const oracleWoeStriderSP = "3adbd963-e85d-4569-963a-4472594f06f9"

func TestAnswersNowSacOutletPaymentMustGiveUpATarget(t *testing.T) {
	wrath := game.Card{Name: "Wrath of God", TypeLine: "Sorcery", ManaCost: "{2}{W}{W}", OracleID: oracleWrathOfGodAW}
	type board struct {
		b                 *kindBoard
		strider, goat     uuid.UUID
		seatBear, oppSide uuid.UUID
	}
	build := func(t *testing.T, offset int) *board {
		b := newKindBoard(t, offset, false)
		advanceTo(t, b.g, game.StepPrecombatMain)
		s := &board{b: b, seatBear: b.bear, oppSide: b.otherBear}
		s.strider = battlefieldCard(b.g, b.seat, game.Card{
			Name: "Woe Strider", TypeLine: "Creature — Horror", OracleID: oracleWoeStriderSP,
			ManaCost: "{2}{B}", Power: 3, Toughness: 2,
		})
		s.goat = battlefieldCard(b.g, b.seat, game.Card{Name: "Goat", TypeLine: "Token Creature — Goat", Power: 0, Toughness: 1})
		return s
	}
	destroy := func(s *board, ids ...uuid.UUID) {
		var refs []game.TargetRef
		for _, id := range ids {
			refs = append(refs, game.TargetRef{Kind: game.TargetCard, ID: id})
		}
		pushAbilityAW(s.b.g, s.b.other, s.oppSide, game.StackItemActivated, "Other Bear — destroy target permanent", nil, refs...)
	}
	cases := []struct {
		name   string
		offset int
		setup  func(t *testing.T, s *board)
		// want is the verdict a move gets by what it sacrifices; a
		// creature not listed must not be offered.
		want func(s *board) map[uuid.UUID]bool
	}{
		{"removal at Woe Strider: no payment gives it up", 1, func(t *testing.T, s *board) {
			destroy(s, s.strider)
		}, func(s *board) map[uuid.UUID]bool {
			return map[uuid.UUID]bool{s.seatBear: false, s.goat: false}
		}},
		{"removal at the Bear: only the payment that gives it up", 1, func(t *testing.T, s *board) {
			destroy(s, s.seatBear)
		}, func(s *board) map[uuid.UUID]bool {
			return map[uuid.UUID]bool{s.seatBear: true, s.goat: false}
		}},
		{"removal at Woe Strider and the Goat", 1, func(t *testing.T, s *board) {
			destroy(s, s.strider, s.goat)
		}, func(s *board) map[uuid.UUID]bool {
			return map[uuid.UUID]bool{s.seatBear: false, s.goat: true}
		}},
		{"removal at Woe Strider above a Wrath of God", 1, func(t *testing.T, s *board) {
			pushSpellAW(s.b.g, s.b.other, wrath)
			destroy(s, s.strider)
		}, func(s *board) map[uuid.UUID]bool {
			return map[uuid.UUID]bool{s.seatBear: true, s.goat: true}
		}},
		{"removal at Woe Strider while the Bear is blocked", 0, func(t *testing.T, s *board) {
			s.b.attack(t, s.seatBear, s.b.other.ID)
			s.b.toBlockers(t, map[uuid.UUID]uuid.UUID{s.oppSide: s.seatBear}, s.b.other)
			destroy(s, s.strider)
		}, func(s *board) map[uuid.UUID]bool {
			return map[uuid.UUID]bool{s.seatBear: true, s.goat: true}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := build(t, c.offset)
			c.setup(t, s)
			givePriority(s.b.g, s.b.seat)
			want := c.want(s)
			names := map[uuid.UUID]string{s.seatBear: "Seat Bear", s.goat: "Goat"}
			moves := movesFrom(legal.EnumerateFor(s.b.g, s.b.seat.ID), s.strider, legal.KindActivate)
			if len(moves) == 0 {
				t.Fatal("Woe Strider offered no activation")
			}
			seen := map[uuid.UUID]bool{}
			for _, m := range moves {
				var p struct {
					SacrificeIDs []string `json:"sacrifice_ids"`
				}
				if err := json.Unmarshal(m.Params, &p); err != nil || len(p.SacrificeIDs) != 1 {
					t.Fatalf("%s: sacrifice_ids %v (%v)", m.Label, p.SacrificeIDs, err)
				}
				id := uuid.MustParse(p.SacrificeIDs[0])
				w, ok := want[id]
				if !ok {
					t.Fatalf("%s: offered sacrificing %s", m.Label, id)
				}
				seen[id] = true
				if verdictString(m.AnswersNow) != verdictString(verdict(w)) {
					t.Errorf("sacrificing %s: answers_now %s, want %v", names[id], verdictString(m.AnswersNow), w)
				}
			}
			for id := range want {
				if !seen[id] {
					t.Errorf("no move sacrifices %s", names[id])
				}
			}
		})
	}
}

// wantVerdictByPayment asserts, for every activation from source whose
// label holds `row`, that answers_now is true exactly when its sacrifice
// payment gives up `giveUp` (#7925), and that one such move exists.
func wantVerdictByPayment(t *testing.T, moves []legal.Move, name string, source uuid.UUID, row string, giveUp uuid.UUID) {
	t.Helper()
	found := false
	for _, m := range movesFrom(moves, source, legal.KindActivate) {
		if !strings.Contains(m.Label, row) {
			continue
		}
		var p struct {
			SacrificeIDs []string `json:"sacrifice_ids"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatalf("%s: %v", m.Label, err)
		}
		want := false
		for _, id := range p.SacrificeIDs {
			if id == giveUp.String() {
				want, found = true, true
			}
		}
		if verdictString(m.AnswersNow) != verdictString(verdict(want)) {
			t.Errorf("%s: answers_now %s, want %v (%s)", name, verdictString(m.AnswersNow), want, m.Label)
		}
	}
	if !found {
		t.Errorf("%s offered no move that gives up the target: %v", name, labels(moves))
	}
}
