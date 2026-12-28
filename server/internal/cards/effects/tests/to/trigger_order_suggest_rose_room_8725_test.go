package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_order_suggest_rose_room_8725_test.go — #8725: Rose Room
// Treasurer and Mentor of the Meek, and a 2-power creature enters. The
// batch asks (Mentor's "you may pay {1}" can use the Treasure only if Rose
// Room resolves first), and the suggestion put Mentor first: Rose Room's
// text names both "create a Treasure token" and "you may pay {X}", so it
// read as a payer and the "mana before a payment of mana" rule (#7491)
// skipped it. On its first and second resolutions this turn it only makes
// the Treasure.

// useRoseRoomAndMentorText answers oracletext with the two cards' printed
// text, as the Scryfall index does in production: the view's suggestion
// reads a trigger's printed clause.
func useRoseRoomAndMentorText(t *testing.T) {
	t.Helper()
	texts := map[string]oracletext.Card{
		t83RoseRoomOracle: {Name: "Rose Room Treasurer", Faces: []oracletext.Face{{Name: "Rose Room Treasurer",
			Text: "Alliance — Whenever another creature you control enters, create a Treasure token if this is the first or second time this ability has resolved this turn. Otherwise, you may pay {X}. When you do, Rose Room Treasurer deals X damage to any target."}}},
		effectstest.B05MentorOfTheMeekOracle: {Name: "Mentor of the Meek", Faces: []oracletext.Face{{Name: "Mentor of the Meek",
			Text: "Whenever another creature with power 2 or less you control enters, you may pay {1}. If you do, draw a card."}}},
	}
	oracletext.SetSource(func(id uuid.UUID) (oracletext.Card, bool) {
		c, ok := texts[id.String()]
		return c, ok
	})
	t.Cleanup(func() { oracletext.SetSource(nil) })
}

// t8725Suggested settles Rose Room and Mentor's batch, Rose Room's row
// noted as resolved `before` times this turn, and returns the suggested
// order's first item's label, why it was suggested, and the batch's view.
func t8725Suggested(t *testing.T, before int) (first, why string, items []protocol.StackItemView) {
	t.Helper()
	useRoseRoomAndMentorText(t)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	rose := effectstest.PushCatalogPermanent(g, me.ID, "Rose Room Treasurer", "Creature — Ogre Warrior", t83RoseRoomOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Mentor of the Meek", "Creature — Human Soldier", effectstest.B05MentorOfTheMeekOracle, false)
	effectstest.ToMain(t, g)
	g.WithWriteLock(func() {
		for i := 0; i < before; i++ {
			g.NoteDoneThisTurn(rose, t83RoseRoomLabel)
		}
	})
	t61CastCreature(t, g, "Grizzly Bears", "Creature — Bear", "")
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatalf("resolution %d: Rose Room Treasurer beside Mentor of the Meek did not ask", before+1)
	}
	v := protocol.ViewOfGame(g)
	for i := range v.PendingChoices {
		c := &v.PendingChoices[i]
		if c.ID != ch.ID.String() {
			continue
		}
		if len(c.TriggerOrderSuggested) != 2 {
			t.Fatalf("suggested %v, want two items", c.TriggerOrderSuggested)
		}
		for _, it := range v.PendingTriggers {
			if it.ID == c.TriggerOrderSuggested[0] {
				first = it.Label
			}
		}
		return first, c.TriggerOrderSuggestedWhy, v.PendingTriggers
	}
	t.Fatal("the prompt is not in the view")
	return "", "", nil
}

func TestRoseRoomTreasurersTreasureIsSuggestedBeforeMentorsPayment(t *testing.T) {
	for _, before := range []int{0, 1} {
		first, why, items := t8725Suggested(t, before)
		if first != t83RoseRoomLabel || !strings.Contains(why, "mana before a payment") {
			t.Errorf("resolution %d: suggested %q first (why %q), want Rose Room Treasurer's Treasure before the payment", before+1, first, why)
		}
		for _, it := range items {
			if it.Label == t83RoseRoomLabel && (it.FirstResolutionsUpTo != 2 || it.ResolvedThisTurn != before) {
				t.Errorf("resolution %d: Rose Room's item reads up to %d, resolved %d", before+1, it.FirstResolutionsUpTo, it.ResolvedThisTurn)
			}
		}
	}
}

// The third resolution is the "you may pay {X}" branch: two payers, and
// the mana rule does not reorder them.
func TestRoseRoomTreasurersThirdResolutionIsReadAsAPayment(t *testing.T) {
	if _, why, _ := t8725Suggested(t, 2); strings.Contains(why, "mana before a payment") {
		t.Errorf("third resolution: suggested by %q, but Rose Room pays rather than makes mana", why)
	}
}
