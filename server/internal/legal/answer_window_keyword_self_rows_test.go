package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_keyword_self_rows_test.go — passaudit12. A row that only
// gives its own creature a keyword until end of turn ("{B}: This creature
// gains deathtouch") declares `combat_grant` with a Pump{Keywords} body,
// as 25 rows did already (Bastion Mastodon, Moorland Inquisitor). 29
// rows of the same shape declared a bare `pump` instead, which is
// threat-gated: an opponent's Murder at the creature stopped you for a
// deathtouch, first strike or vigilance that saves nothing from it, and
// the rows never reached the combat_grant narrowings (#7109, #7278). In passaudit12's 108 games Migloz, Maze
// Crusher's "gains vigilance and menace" was the only matched answer
// in 185 idle stops, Boros Reckoner's first strike in 43.
func TestAnswersNowSelfKeywordRowsAreCombatGrants(t *testing.T) {
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder}
	for _, tc := range []struct {
		card game.Card
		land string
	}{
		{game.Card{Name: "Twilight Panther", TypeLine: "Creature — Cat Spirit", ManaCost: "{W}",
			Power: 1, Toughness: 2, OracleID: "5e19aa52-5b76-40d7-ba9c-0e5d64f2b773"}, "Swamp"},
		{game.Card{Name: "Mardu Hateblade", TypeLine: "Creature — Human Warrior", ManaCost: "{W}",
			Power: 1, Toughness: 1, OracleID: "acff2573-cf8a-4aee-96a3-28721a4128f6"}, "Swamp"},
		{game.Card{Name: "Boros Reckoner", TypeLine: "Creature — Minotaur Wizard", ManaCost: "{R/W}{R/W}{R/W}",
			Power: 3, Toughness: 3, OracleID: "5f079a75-899e-467d-b443-3b87ce2fb548"}, "Mountain"},
	} {
		for _, step := range []struct {
			name   string
			offset int
			build  func(t *testing.T, b *kindBoard, id uuid.UUID)
			want   bool
		}{
			{"an opponent's Murder at it", 1, func(t *testing.T, b *kindBoard, id uuid.UUID) {
				pushSpellAW(b.g, b.other, murder, game.TargetRef{Kind: game.TargetCard, ID: id})
			}, false},
			{"your attack with it, blocked", 0, func(t *testing.T, b *kindBoard, id uuid.UUID) {
				b.attack(t, id, b.other.ID)
				b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: id}, b.other)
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
