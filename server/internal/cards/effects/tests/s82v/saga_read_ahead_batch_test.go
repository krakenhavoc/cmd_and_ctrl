package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 614.12 looks at continuous effects that already exist, so a Barbara
// Wright entering together with a Saga does not give it read ahead's entry
// choice. The Saga then enters with the one lore counter CR 714.3a gives a
// Saga without read ahead, and chapter I triggers: the Saga has exactly one
// (CR 702.155a). It used to enter with no lore counter and no question.
func TestASagaEnteringWithBarbaraWrightEntersOnChapterOne(t *testing.T) {
	for _, order := range [][]string{{"History of Benalia", "Barbara Wright"}, {"Barbara Wright", "History of Benalia"}} {
		t.Run(order[0]+" first", func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
			me := g.Seats[g.Turn.ActiveSeat]
			var batch []game.BatchEntry
			for _, name := range order {
				c := game.NewCard(name, me.ID)
				c.OracleID = effectstest.OracleByName(name)
				if name == "Barbara Wright" {
					c.TypeLine, c.Power, c.Toughness = "Legendary Creature — Human Advisor", 1, 3
				} else {
					c.TypeLine = "Enchantment — Saga"
				}
				me.Graveyard.PushTop(c)
				batch = append(batch, game.BatchEntry{CardID: c.InstanceID, From: game.ZoneGraveyard})
			}
			g.WithWriteLock(func() {
				if err := g.PutOntoBattlefieldTogetherKeyedForEffect(batch, game.ZoneEntryOptions{}, game.KeyedTail{}); err != nil {
					t.Fatal(err)
				}
			})
			g.RunStateChecksForTest()
			if len(g.PendingChoices) != 0 {
				t.Fatalf("no chapter choice was owed: %+v", g.PendingChoices)
			}
			var saga uuid.UUID
			for _, c := range g.Battlefield.Cards {
				if game.IsSaga(c) {
					saga = c.InstanceID
				}
			}
			if got := effectstest.LoreCountersOn(g, saga); got != 1 {
				t.Fatalf("lore counters = %d, want 1", got)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if got := effectstest.CountBattlefieldByName(g, "Knight"); got != 1 {
				t.Errorf("Knights after chapter I = %d, want 1", got)
			}
		})
	}
}
