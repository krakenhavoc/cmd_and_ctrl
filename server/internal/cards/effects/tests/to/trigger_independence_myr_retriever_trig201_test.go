package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_myr_retriever_trig201_test.go — trig201's audit
// (seed 201202 T6): Myr Retriever's "return another target artifact card
// from your graveyard to your hand" was a closure
// (effects.ReturnTargetedCardToHand), so beside Skullclamp's draw it asked
// "The game can't yet compare Myr Retriever's trigger with the others". It
// is now Scrap Trawler's declared return (ReturnChosenGraveyardCardsToHand).

// Myr Retriever and a Bear die under Bastion of Remembrance: the return
// and the two drains give the same game in every order.
func TestMyrRetrieverBesideBastionDoesNotAsk(t *testing.T) {
	b := t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			t10126Push(g, me, "Myr Retriever", "Artifact Creature — Myr", "{2}", 1, 1)
			effectstest.PushCatalogPermanent(g, me.ID, "Bastion of Remembrance", "Enchantment", effectstest.OracleByName("Bastion of Remembrance"), false)
			effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
			me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Old Trinket", TypeLine: "Artifact", ManaCost: "{1}", Owner: me.ID, Controller: me.ID})
		},
		act: t10126Wrath,
	}
	k8089Same(t, func(mode string) (bool, string) { return t10126Play(t, b, mode) })
	_, final := t10126Play(t, b, "")
	// The Trinket went back to my hand, and the Retriever is in my graveyard.
	if strings.Contains(final, "Old Trinket") || !strings.Contains(final, "Myr Retriever") {
		t.Errorf("want Old Trinket returned and Myr Retriever in the graveyard:\n%s", final)
	}
}

// The return still needs a card to take: beside Scrap Trawler both can
// take the one artifact card, so the order shows
// (TestScrapTrawlerBesideMyrRetrieverStillAsks holds it). Here the row
// itself is declared.
func TestMyrRetrieverRowDeclaresItsReturn(t *testing.T) {
	t10126Row(t, "Myr Retriever", game.FootprintReturnToHandTargets)
}
