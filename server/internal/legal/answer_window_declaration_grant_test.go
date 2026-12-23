package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_declaration_grant_test.go — passaudit12. A row that gives
// its own creature only keywords that matter as attackers or blockers are
// declared (flying, menace, vigilance: declarationOnlyGrant) changed
// nothing once blockers were declared (CR 509.1b, 509.1h), yet its
// `combat_grant` matched in the declare blockers and first-strike damage
// steps of every fight its creature was in. In passaudit12's 108 games
// Migloz, Maze Crusher's "gains vigilance and menace" held 32 such idle
// stops and Olivia's Dragoon's flying 8. The Dragoon's row and 65 more
// declared `combat_grant` with no keyword body, so no rule could read
// them; each now declares its keywords. Before blocks the grant still
// matches: flying on a creature that could block a flier, vigilance on an
// attacker being declared.
func TestAnswersNowDeclarationOnlyGrantWaitsForNothingAfterBlocks(t *testing.T) {
	for _, tc := range []struct {
		card game.Card
		land string
	}{
		{game.Card{Name: "Towering Thunderfist", TypeLine: "Creature — Giant Soldier", ManaCost: "{4}{R}",
			Power: 4, Toughness: 4, OracleID: "d68adf9b-57b1-4c14-97b1-c5906dc5d29b"}, "Plains"},
		{game.Card{Name: "Shadowcloak Vampire", TypeLine: "Creature — Vampire", ManaCost: "{4}{B}",
			Power: 4, Toughness: 3, OracleID: "00fc773a-72aa-4b58-a17c-8ac0f17c4c85"}, "Swamp"},
		// A row that declared `combat_grant` with no keyword body: the body
		// lets the rule read it.
		{game.Card{Name: "Cobalt Golem", TypeLine: "Artifact Creature — Golem", ManaCost: "{4}",
			Power: 2, Toughness: 3, OracleID: "1e50af57-e49d-4b94-a370-44846d9f6b33"}, "Island"},
	} {
		for _, step := range []struct {
			name   string
			offset int
			build  func(t *testing.T, b *kindBoard, id uuid.UUID)
			want   bool
		}{
			{"your attack with it, blocked", 0, func(t *testing.T, b *kindBoard, id uuid.UUID) {
				b.attack(t, id, b.other.ID)
				b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: id}, b.other)
			}, false},
			{"your attack with it, unblocked", 0, func(t *testing.T, b *kindBoard, id uuid.UUID) {
				b.attack(t, id, b.other.ID)
				b.toBlockers(t, nil, b.other)
			}, false},
			{"its block of an opponent's attacker", 1, func(t *testing.T, b *kindBoard, id uuid.UUID) {
				a := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
				b.attack(t, a, b.seat.ID)
				b.toBlockers(t, map[uuid.UUID]uuid.UUID{id: a}, b.seat)
			}, false},
			{"your attack with it, before blockers", 0, func(t *testing.T, b *kindBoard, id uuid.UUID) {
				b.attack(t, id, b.other.ID)
			}, true},
		} {
			t.Run(tc.card.Name+"/"+step.name, func(t *testing.T) {
				b := newKindBoard(t, step.offset, false)
				lands(b.g, b.seat, tc.land, tc.land, 3)
				id := battlefieldCard(b.g, b.seat, tc.card)
				step.build(t, b, id)
				givePriority(b.g, b.seat)
				wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), tc.card.Name, id, legal.KindActivate, verdict(step.want))
			})
		}
	}
}
