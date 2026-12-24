package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

const (
	oracleSheoldredApocalypseAW = "34f34409-326d-4994-a0ea-1a69aa278f03"
	oracleSmotheringTitheAW     = "153376c9-dffd-458c-8ce3-a4c8269bc4e9"
	oracleDisenchantAW          = "a7e97fa9-4b72-4548-b854-5be5f18a6f1a"
)

func sheoldredAW() game.Card {
	return game.Card{Name: "Sheoldred, the Apocalypse", TypeLine: "Legendary Creature — Phyrexian Praetor", ManaCost: "{2}{B}{B}",
		OracleID: oracleSheoldredApocalypseAW, Power: 4, Toughness: 5}
}

// swordsAt is the seat's Swords to Plowshares cast aimed at target.
func swordsAt(t *testing.T, moves []legal.Move, swords, target uuid.UUID) legal.Move {
	t.Helper()
	for _, m := range movesFrom(moves, swords, legal.KindCast) {
		if paramsName(m, target) {
			return m
		}
	}
	t.Fatalf("no Swords to Plowshares aimed at %s: %v", target, labels(moves))
	return legal.Move{}
}

// TestAnswersNowRemovalAtADrawPunisherInYourOwnUpkeep is pass28's cause
// (#7590): in the seat's own upkeep with an empty stack, smart auto-pass
// passed a removal spell aimed at an opponent's Sheoldred, the
// Apocalypse, and the seat lost 2 life to the draw that followed.
// Swords to Plowshares declares remove, so it carried no verdict there;
// aimed at a permanent with a row declared Fires opponent_draw it now
// matches. Aimed at a bear it keeps none.
func TestAnswersNowRemovalAtADrawPunisherInYourOwnUpkeep(t *testing.T) {
	b := newKindBoard(t, 1, false) // active at the next upkeep
	lands(b.g, b.seat, "Plains", "Plains", 1)
	sheoldred := battlefieldCard(b.g, b.other, sheoldredAW())
	advanceTo(t, b.g, game.StepUpkeep)
	swords := handCard(b.seat, game.Card{Name: "Swords to Plowshares", TypeLine: "Instant", ManaCost: "{W}", OracleID: oracleSwordsAW})
	givePriority(b.g, b.seat)
	moves := legal.EnumerateFor(b.g, b.seat.ID)
	if got := swordsAt(t, moves, swords, sheoldred).AnswersNow; verdictString(got) != "true" {
		t.Errorf("Swords at the opponent's Sheoldred in your own upkeep: answers_now %s, want true", verdictString(got))
	}
	if got := swordsAt(t, moves, swords, b.otherBear).AnswersNow; got != nil {
		t.Errorf("Swords at the opponent's bear in your own upkeep: answers_now %s, want absent", verdictString(got))
	}
}

// TestAnswersNowDisenchantAtSmotheringTitheInYourOwnUpkeep: the same
// match for Smothering Tithe's Treasure row (Fires opponent_draw,
// Tokens 1), with a removal that declares nothing of its kind.
func TestAnswersNowDisenchantAtSmotheringTitheInYourOwnUpkeep(t *testing.T) {
	b := newKindBoard(t, 1, false) // active at the next upkeep
	lands(b.g, b.seat, "Plains", "Plains", 2)
	tithe := battlefieldCard(b.g, b.other, game.Card{Name: "Smothering Tithe", TypeLine: "Enchantment", ManaCost: "{3}{W}", OracleID: oracleSmotheringTitheAW})
	advanceTo(t, b.g, game.StepUpkeep)
	dis := handCard(b.seat, game.Card{Name: "Disenchant", TypeLine: "Instant", ManaCost: "{1}{W}", OracleID: oracleDisenchantAW})
	givePriority(b.g, b.seat)
	var aimed []legal.Move
	for _, m := range movesFrom(legal.EnumerateFor(b.g, b.seat.ID), dis, legal.KindCast) {
		if paramsName(m, tithe) {
			aimed = append(aimed, m)
		}
	}
	if len(aimed) == 0 {
		t.Fatal("no Disenchant aimed at Smothering Tithe")
	}
	for _, m := range aimed {
		if verdictString(m.AnswersNow) != "true" {
			t.Errorf("Disenchant at the opponent's Smothering Tithe in your own upkeep: answers_now %s, want true", verdictString(m.AnswersNow))
		}
	}
}

// TestAnswersNowDrawPunisherMatchesOnlyBeforeYourOwnDraw pins the windows
// the match leaves alone, each with no verdict as before: the seat's own
// draw step (the draw has happened, CR 504.1), an opponent's upkeep (the
// draw it guards is not the seat's), the seat's own Sheoldred, and an
// opponent's spell on the stack in the seat's upkeep, where the cast
// already holds as a response with no verdict.
func TestAnswersNowDrawPunisherMatchesOnlyBeforeYourOwnDraw(t *testing.T) {
	for _, tc := range []struct {
		name    string
		offset  int
		step    game.Step
		ownSide bool
		oppItem bool
		want    string
	}{
		// The seat one after the starting player is active at the next
		// upkeep and draw step; two after it is an opponent of that player.
		{"own upkeep", 1, game.StepUpkeep, false, false, "true"},
		{"own draw step", 1, game.StepDraw, false, false, "absent"},
		{"an opponent's upkeep", 2, game.StepUpkeep, false, false, "absent"},
		{"own upkeep, your own Sheoldred", 1, game.StepUpkeep, true, false, "absent"},
		{"own upkeep, an opponent's spell on the stack", 1, game.StepUpkeep, false, true, "true"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, tc.offset, false)
			lands(b.g, b.seat, "Plains", "Plains", 1)
			owner := b.other
			if tc.ownSide {
				owner = b.seat
			}
			sheoldred := battlefieldCard(b.g, owner, sheoldredAW())
			advanceTo(t, b.g, tc.step)
			swords := handCard(b.seat, game.Card{Name: "Swords to Plowshares", TypeLine: "Instant", ManaCost: "{W}", OracleID: oracleSwordsAW})
			if tc.oppItem {
				pushSpellAW(b.g, b.other, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleOptVO})
			}
			givePriority(b.g, b.seat)
			got := swordsAt(t, legal.EnumerateFor(b.g, b.seat.ID), swords, sheoldred).AnswersNow
			if tc.oppItem && got == nil {
				return // no verdict under an opponent's item holds as before
			}
			if verdictString(got) != tc.want {
				t.Errorf("answers_now %s, want %s", verdictString(got), tc.want)
			}
		})
	}
}
