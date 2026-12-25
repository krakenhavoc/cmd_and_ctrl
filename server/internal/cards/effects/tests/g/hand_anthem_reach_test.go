package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hand_anthem_reach_test.go — #8173: a declared anthem in its owner's
// hand lists the creatures it would pump if cast now. Glorious Anthem's
// "creatures you control get +1/+1" reaches its owner's two creatures and
// not an opponent's, and a seat that can't see the card gets no anthems.
func TestGloriousAnthemInHandListsWhatItWouldPump(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B21Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
	token := effectstest.B21Push(g, me.ID, "Soldier", "Creature — Soldier", "", 1, 1)
	theirs := effectstest.B21Push(g, opp.ID, "Their Bear", "Creature — Bear", "", 2, 2)
	anthem := effectstest.B13HandCard(me, "Glorious Anthem", "Enchantment", effectstest.GloriousAnthemOracle)
	if effectstest.EffectivePower(t, g, bear) != 2 {
		t.Fatal("the Anthem pumps from the hand; the test shows nothing")
	}
	find := func(v protocol.GameView, seat int) *protocol.CardView {
		for i := range v.Seats[seat].Hand.Cards {
			if v.Seats[seat].Hand.Cards[i].InstanceID == anthem.String() {
				return &v.Seats[seat].Hand.Cards[i]
			}
		}
		return nil
	}
	// A drawn card is known to its owner; the seeded one is made so.
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if c := &me.Hand.Cards[i]; c.InstanceID == anthem {
				c.KnownBy = map[uuid.UUID]bool{me.ID: true}
			}
		}
	})
	c := find(protocol.ViewOfGameFor(g, me.ID.String()), 0)
	if c == nil {
		t.Fatal("the Anthem is not in its owner's hand view")
	}
	if len(c.Anthems) != 1 {
		t.Fatalf("the Anthem (%q) anthems = %+v, want one", c.Name, c.Anthems)
	}
	a := c.Anthems[0]
	got := map[string]bool{}
	for _, id := range a.Creatures {
		got[id] = true
	}
	if a.Power != 1 || a.Toughness != 1 || len(a.Creatures) != 2 || !got[bear.String()] || !got[token.String()] || got[theirs.String()] {
		t.Errorf("the Anthem's anthem = %+v, want +1/+1 reaching the Bear %s and the Soldier %s, not their Bear %s", a, bear, token, theirs)
	}
	if c := find(protocol.ViewOfGameFor(g, opp.ID.String()), 0); c != nil && len(c.Anthems) != 0 {
		t.Errorf("the opponent sees the hidden Anthem's anthems %+v", c.Anthems)
	}
}
