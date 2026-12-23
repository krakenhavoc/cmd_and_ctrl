package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_keyword_grant_rows_test.go — #7278, passaudit9, on
// four-player cube and precon tables: a catalog shape declared an answer
// kind its rows can't deliver, so smart auto-pass stopped the player for
// nothing.

// TestAnswersNowKeywordGrantRowsDontSurvive (#7278): the nine rows built by
// effects.S82OldB510ThisGainsRow ("{G}: This creature gains banding until
// end of turn.", islandwalk, deathtouch, trample, fear, vigilance, haste)
// declared `survive`. None of those keywords keeps a creature on the
// battlefield, so the row matched every opponent's removal, sweep and
// edict and held a stop it can't answer. They now declare `combat_grant`
// with the keyword as their Pump body, as their siblings do (Shore
// Snapper's twin rows, Llanowar Cavalry's): an opponent's removal aimed at
// the creature no longer matches. A grant of fight keywords to its own
// creature (selfFightGrant) matches `combat_grant` only while that
// creature attacks or blocks: not in your attack without it.
func TestAnswersNowKeywordGrantRowsDontSurvive(t *testing.T) {
	for _, tc := range []struct {
		card game.Card
		land string
		// blocking is the verdict while the creature blocks. Fear on a
		// creature already blocking changes nothing (CR 509.1b), so
		// declarationOnlyGrant (#7350) holds no stop for it there.
		blocking bool
	}{
		{game.Card{Name: "Beast Walkers", TypeLine: "Creature — Human Beast Soldier", ManaCost: "{1}{W}{W}",
			Power: 2, Toughness: 2, OracleID: "68dfc626-66d5-4a40-9410-2b15676ebcec"}, "Forest", true},
		{game.Card{Name: "Hooded Kavu", TypeLine: "Creature — Kavu", ManaCost: "{2}{B}",
			Power: 2, Toughness: 2, OracleID: "52934f16-eb9b-4d0a-b372-155461660f6e"}, "Swamp", false},
		{game.Card{Name: "Henge Guardian", TypeLine: "Artifact Creature — Dragon Wurm", ManaCost: "{5}",
			Power: 3, Toughness: 4, OracleID: "71744428-65ae-42ac-893d-0802fd41e9b4"}, "Mountain", true},
	} {
		t.Run(tc.card.Name+"/an opponent's removal at it", func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			lands(b.g, b.seat, tc.land, tc.land, 3)
			id := battlefieldCard(b.g, b.seat, tc.card)
			advanceTo(t, b.g, game.StepPrecombatMain)
			pushSpellAW(b.g, b.active, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}"},
				game.TargetRef{Kind: game.TargetCard, ID: id})
			givePriority(b.g, b.seat)
			wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), tc.card.Name, id, legal.KindActivate, verdict(false))
		})
		t.Run(tc.card.Name+"/your attack without it", func(t *testing.T) {
			b := newKindBoard(t, 0, false)
			lands(b.g, b.seat, tc.land, tc.land, 3)
			id := battlefieldCard(b.g, b.seat, tc.card)
			b.attack(t, b.bear, b.other.ID)
			givePriority(b.g, b.seat)
			wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), tc.card.Name, id, legal.KindActivate, verdict(false))
		})
		t.Run(tc.card.Name+"/an attack on you, it blocking", func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			lands(b.g, b.seat, tc.land, tc.land, 3)
			id := battlefieldCard(b.g, b.seat, tc.card)
			attacker := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
			b.attack(t, attacker, b.seat.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{id: attacker}, b.seat)
			givePriority(b.g, b.seat)
			wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), tc.card.Name, id, legal.KindActivate, verdict(tc.blocking))
		})
		t.Run(tc.card.Name+"/its own attack before blockers", func(t *testing.T) {
			b := newKindBoard(t, 0, false)
			lands(b.g, b.seat, tc.land, tc.land, 3)
			id := battlefieldCard(b.g, b.seat, tc.card)
			b.attack(t, id, b.other.ID)
			givePriority(b.g, b.seat)
			wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), tc.card.Name, id, legal.KindActivate, verdict(true))
		})
	}
}
