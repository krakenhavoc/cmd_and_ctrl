package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

const oracleOrcishBowmastersAW = "ea5103f5-27e0-4eb1-902c-7f34652d6bf3"

// TestAnswersNowBowmastersIsNoDrawPunisherInYourOwnUpkeep is #7747
// (pass31): #7590 matches removal at an opponent's draw punisher in the
// seat's own upkeep, because the draw step's draw would fire it before
// anyone gets priority. Orcish Bowmasters' row declares Fires
// opponent_draw, but it fires only on a card other than the first one an
// opponent draws in each of their draw steps, so that draw never fires
// it and removing it in the upkeep saves the seat nothing: Swords to
// Plowshares there keeps no verdict, as at any other creature, and the
// seat's upkeep passes. Sheoldred beside it still matches.
func TestAnswersNowBowmastersIsNoDrawPunisherInYourOwnUpkeep(t *testing.T) {
	b := newKindBoard(t, 1, false) // active at the next upkeep
	lands(b.g, b.seat, "Plains", "Plains", 1)
	bowmasters := battlefieldCard(b.g, b.other, game.Card{Name: "Orcish Bowmasters", TypeLine: "Creature — Orc Archer", ManaCost: "{1}{B}",
		OracleID: oracleOrcishBowmastersAW, Power: 1, Toughness: 1})
	sheoldred := battlefieldCard(b.g, b.other, sheoldredAW())
	advanceTo(t, b.g, game.StepUpkeep)
	swords := handCard(b.seat, game.Card{Name: "Swords to Plowshares", TypeLine: "Instant", ManaCost: "{W}", OracleID: oracleSwordsAW})
	givePriority(b.g, b.seat)
	moves := legal.EnumerateFor(b.g, b.seat.ID)
	if got := swordsAt(t, moves, swords, bowmasters).AnswersNow; got != nil {
		t.Errorf("Swords at the opponent's Orcish Bowmasters in your own upkeep: answers_now %s, want absent", verdictString(got))
	}
	if got := swordsAt(t, moves, swords, sheoldred).AnswersNow; verdictString(got) != "true" {
		t.Errorf("Swords at the opponent's Sheoldred in your own upkeep: answers_now %s, want true", verdictString(got))
	}
}

// TestAnswersNowBurnBelowAPunishersToughnessInYourOwnUpkeep is #7752
// (pass31): in the seat's own upkeep, Lightning Bolt aimed at an
// opponent's Sheoldred, the Apocalypse matched as removal of a draw
// punisher, though its 3 damage doesn't kill a 4/5 and the row fires on
// the draw all the same. It keeps no verdict there now, as at any other
// creature. With 2 damage already marked on Sheoldred the Bolt kills it,
// and it matches again.
func TestAnswersNowBurnBelowAPunishersToughnessInYourOwnUpkeep(t *testing.T) {
	for _, tc := range []struct {
		name   string
		marked int
		want   string
	}{
		{"an undamaged 4/5", 0, "absent"},
		{"a 4/5 with 2 damage marked", 2, "true"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, 1, false) // active at the next upkeep
			lands(b.g, b.seat, "Mountain", "Mountain", 1)
			sheoldred := battlefieldCard(b.g, b.other, sheoldredAW())
			advanceTo(t, b.g, game.StepUpkeep)
			for i := range b.g.Battlefield.Cards {
				if b.g.Battlefield.Cards[i].InstanceID == sheoldred {
					b.g.Battlefield.Cards[i].DamageMarked = tc.marked
				}
			}
			bolt := handCard(b.seat, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oracleLightningBolt})
			givePriority(b.g, b.seat)
			var aimed []legal.Move
			for _, m := range movesFrom(legal.EnumerateFor(b.g, b.seat.ID), bolt, legal.KindCast) {
				if paramsName(m, sheoldred) {
					aimed = append(aimed, m)
				}
			}
			if len(aimed) == 0 {
				t.Fatal("no Lightning Bolt aimed at Sheoldred")
			}
			for _, m := range aimed {
				if verdictString(m.AnswersNow) != tc.want {
					t.Errorf("Lightning Bolt at Sheoldred in your own upkeep: answers_now %s, want %s", verdictString(m.AnswersNow), tc.want)
				}
			}
		})
	}
}
