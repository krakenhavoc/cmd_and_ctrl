package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// until_source_gone_first_test.go — #9449: an "exile … until this leaves the
// battlefield" trigger whose source is destroyed in response exiles nothing.
// The two-trigger cards (Oblivion Ring) exile their target for good then:
// TestTwoTriggerExilesReturnTheirCardOrExileItForGood.
func TestUntilThisLeavesExilesNothingOnceItsSourceIsGone(t *testing.T) {
	for _, tc := range []struct {
		name, oracleID string
		each           bool
	}{
		{"Banisher Priest", "9f560b83-32d4-4bb4-a956-8f5db18599db", false},
		{"Banishing Light", "f28b21a6-f7ce-437a-8c5b-0423cb55cefb", false},
		{"Bronzebeak Foragers", "0f5f6f3e-1b3c-43e2-b11d-bd454366845c", true},
		{"Grasp of Fate", "1b26a54f-6c27-4940-b77e-2a66175c5eff", true},
	} {
		for _, gone := range []bool{false, true} {
			name := tc.name + " stays"
			if gone {
				name = tc.name + " is destroyed in response"
			}
			t.Run(name, func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				active := g.Turn.ActiveSeat
				var picks []uuid.UUID
				for i := 1; i < len(g.Seats) && (tc.each || i == 1); i++ {
					opp := g.Seats[(active+i)%len(g.Seats)]
					picks = append(picks, effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2))
				}
				source := effectstest.CastHoldCreature(t, g, tc.name, "Enchantment Creature — Test", tc.oracleID, 2, 2)
				for _, id := range picks {
					effectstest.AnswerPickTarget(t, g, id)
				}
				if len(g.StackMeta) == 0 {
					t.Fatal("the enters trigger is not on the stack")
				}
				if gone {
					g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(source) })
					g.RunStateChecksForTest()
				}
				effectstest.PassPriorityAroundTable(t, g)
				for _, id := range picks {
					if on := g.Battlefield.Contains(id); on != gone {
						t.Errorf("a target is on the battlefield: %v, want %v", on, gone)
					}
					if held := g.Exile.Contains(id); held == gone {
						t.Errorf("a target is in exile: %v, want %v", held, !gone)
					}
				}
			})
		}
	}
}
