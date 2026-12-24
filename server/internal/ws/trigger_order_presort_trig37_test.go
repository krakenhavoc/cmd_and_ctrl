package ws

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7875, decided 2026-12-24: Abdel Adrian, Gorion's Ward enters as Child
// of Alara dies. From either harvest order the pre-sort puts Abdel's
// exile first, so the Grizzly Bears he exiles escape "destroy all nonland
// permanents" and come back when it destroys him (CR 610.3). With the
// destroy first they die, and Abdel, gone too, exiles nothing (CR 610.3c).
func TestPresortPlaysAbdelAdrianBeforeYourDestroyAll(t *testing.T) {
	const (
		abdelOracle = "cab092f9-b7ff-43b9-935f-310869a4daf8"
		childOracle = "70dbe8a9-505d-41c2-9b5b-a991d13ab459"
	)
	usePrintedText(t)
	for _, run := range []struct {
		harvest string
		played  string
		bears   int
	}{
		{"as harvested", "suggested", 1}, {"harvested the other way", "suggested", 1},
		// The order before #7875, played for comparison.
		{"as harvested", "destroy first", 0},
	} {
		harvest := run.harvest
		t.Run(harvest+"/"+run.played, func(t *testing.T) {
			_, g := newAutoAnswerRoom(t)
			for _, p := range g.Seats {
				if err := g.SetTriggerOrderPreference(p.ID, game.TriggerOrderAlways); err != nil {
					t.Fatal(err)
				}
			}
			me := g.Seats[g.Turn.ActiveSeat]
			bears := effectstest.PushDiesCreatureForTest(g, me.ID, "Grizzly Bears", "", "Creature — Bear", 2, 2)
			child := effectstest.PushDiesCreatureForTest(g, me.ID, "Child of Alara", childOracle, "Legendary Creature — Avatar", 6, 6)
			abdel := game.NewCard("Abdel Adrian, Gorion's Ward", me.ID)
			abdel.TypeLine, abdel.OracleID = "Legendary Creature — Human Warrior", abdelOracle
			me.Hand.PushTop(abdel)
			// One event's worth: both triggers are harvested together.
			g.WithWriteLock(func() {
				if _, err := g.PutFromHandOntoBattlefieldForEffect(abdel.InstanceID, game.HandEntryOptions{Controller: me.ID}); err != nil {
					t.Fatal(err)
				}
				if err := g.DestroyPermanentForEffect(child); err != nil {
					t.Fatal(err)
				}
			})
			g.RunStateChecksForTest()
			for i := 0; i < 4 && triggerOrderPromptOf(g, me.ID) == nil; i++ {
				if err := g.PassPriority(); err != nil {
					break
				}
			}
			prompt := triggerOrderPromptOf(g, me.ID)
			if prompt == nil || len(prompt.TriggerOrderIDs) != 2 {
				t.Fatalf("trigger-order prompt = %+v, want one for two triggers", prompt)
			}
			if harvest != "as harvested" {
				g.WithWriteLock(func() { slices.Reverse(prompt.TriggerOrderIDs) })
			}
			label := func(id uuid.UUID) string {
				for _, it := range g.PendingTriggers {
					if it.ID == id {
						return it.Label
					}
				}
				return ""
			}
			order := protocol.SuggestedTriggerOrder(g, prompt.ID)
			if len(order) != 2 || !strings.HasPrefix(label(order[0]), "Abdel Adrian") {
				t.Fatalf("suggested %q then %q, want Abdel Adrian first", label(order[0]), label(order[len(order)-1]))
			}
			if run.played != "suggested" {
				slices.Reverse(order)
			}
			if err := g.ResolveTriggerOrder(prompt.ID, me.ID, order); err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 8 && len(g.StackMeta) > 0; i++ {
				if len(g.PendingChoices) > 0 {
					c := g.PendingChoices[0]
					if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{bears}); err != nil {
						t.Fatal(err)
					}
					continue
				}
				effectstest.PassPriorityAroundTable(t, g)
			}
			if n := controlsNamed(g, me, "Grizzly Bears"); n != run.bears {
				t.Errorf("Grizzly Bears on the battlefield %d, want %d", n, run.bears)
			}
			if n := controlsNamed(g, me, "Abdel Adrian, Gorion's Ward"); n != 0 {
				t.Errorf("Abdel Adrian on the battlefield %d, want him destroyed", n)
			}
		})
	}
}
