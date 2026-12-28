package testsp

import (
	"testing"

	"github.com/google/uuid"

	cardsp "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/p"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// An as-enters pick whose permanents belong to a player who leaves the game
// (#9497's audit, CR 800.4a). Phylactery Lich's is not a "may", so with no
// artifact left there was no answer and the table waited for one.
func TestPhylacteryLichPickFollowsWhatIsLeft(t *testing.T) {
	for _, left := range []int{0, 1, 2} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		opp := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
		stone := func(owner uuid.UUID) uuid.UUID {
			return effectstest.ApaPush(g, owner, me.ID, game.Card{Name: "Stone", TypeLine: "Artifact", BaseController: me.ID})
		}
		stone(opp.ID)
		stone(opp.ID)
		var mine []uuid.UUID
		for range left {
			mine = append(mine, stone(me.ID))
		}
		id := effectstest.CastPhylacteryLich(t, g)
		if c := effectstest.EntryChoiceOfKind(g, game.PendingChoiceEntryChoosePermanents, me.ID); c == nil || len(c.ChooseCards) != 2+left {
			t.Fatalf("setup: prompt %+v, want %d artifacts", c, 2+left)
		}
		if err := g.Concede(opp.ID); err != nil {
			t.Fatal(err)
		}
		c := effectstest.EntryChoiceOfKind(g, game.PendingChoiceEntryChoosePermanents, me.ID)
		if left > 0 {
			if c == nil || len(c.ChooseCards) != left {
				t.Fatalf("prompt %+v, want my %d artifacts", c, left)
			}
			effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntryChoosePermanents, me.ID, mine[0])
			if effectstest.B12Counter(t, g, mine[0], cardsp.PhylacteryCounter) != 1 {
				t.Error("no phylactery counter on the artifact named")
			}
			continue
		}
		if c != nil {
			t.Fatal("still asking for artifacts that left the game")
		}
		// It enters with no phylactery and is sacrificed, as with none to
		// begin with.
		effectstest.PassPriorityAroundTable(t, g)
		if !me.Graveyard.Contains(id) {
			t.Errorf("the Lich is in %v, want sacrificed to the graveyard", effectstest.AdZone(g, id))
		}
	}
}
