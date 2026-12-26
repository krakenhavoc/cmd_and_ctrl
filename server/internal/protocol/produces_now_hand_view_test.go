package protocol

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// produces_now_hand_view_test.go is judged84: a land in its owner's hand
// carries the produces_now a library search's option does, what its
// board-read row would add once played, and only its owner is sent it.
func TestProducesNowOnATronPieceInHand(t *testing.T) {
	g := buildActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	newCard := func(name, typeLine, oracle string) game.Card {
		c := game.NewCard(name, me.ID)
		c.TypeLine, c.OracleID, c.Controller = typeLine, oracle, me.ID
		return c
	}
	var mine game.Card
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(newCard("Urza's Tower", "Land — Urza's Tower", urzasTowerOracle))
		mine = newCard("Urza's Mine", "Land — Urza's Mine", urzasMineOracle)
		mine.AddKnower(me.ID)
		me.Hand.PushTop(mine)
	})
	handRow := func(t *testing.T, viewer string) *ManaAbilityView {
		t.Helper()
		v := ViewOfGameFor(g, viewer)
		for _, s := range v.Seats {
			if s.ID != me.ID.String() {
				continue
			}
			for i := range s.Hand.Cards {
				c := &s.Hand.Cards[i]
				if c.InstanceID == mine.InstanceID.String() {
					if len(c.ManaAbilities) != 1 {
						return nil
					}
					return &c.ManaAbilities[0]
				}
			}
		}
		return nil
	}
	if got := handRow(t, me.ID.String()); got == nil || got.ProducesNow != "{C}" {
		t.Fatalf("Mine in hand beside a Tower alone: row %+v, want produces_now {C}", got)
	}
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(newCard("Urza's Power Plant", "Land — Urza's Power-Plant", urzasPowerPlantOracle))
	})
	if got := handRow(t, me.ID.String()); got == nil || got.ProducesNow != "{C}{C}" {
		t.Fatalf("Mine in hand beside a Tower and a Power-Plant: row %+v, want produces_now {C}{C}", got)
	}
	if got := handRow(t, them.ID.String()); got != nil && got.ProducesNow != "" {
		t.Errorf("an opponent's view of the hand Mine carries produces_now %q", got.ProducesNow)
	}
}
