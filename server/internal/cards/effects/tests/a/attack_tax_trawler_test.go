package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

const trawlerOracle = "164f3f85-21fc-40b7-9871-4f303ba98428"

// #10415, data198's stall (Star, seed 19840102, turn 15): mono-blue-artifacts paid
// Propaganda's {2} for one more attacker by cracking two Treasures under
// Scrap Trawler. Each Treasure set off "return to your hand target artifact
// card in your graveyard with lesser mana value", and nothing has a mana
// value below a Treasure's 0. The two Treasures left as one batch, so each
// prompt was held, empty, for the rest of the batch to arrive. A
// per-creature declaration only stages, so no priority boundary read the
// prompts again, and no seat had a legal move: the game stalled. The tax
// payment now re-reads them, and CR 603.3d removes both abilities.
func TestTrawlerTriggersFromTreasuresPayingAnAttackTaxDoNotWedgeTheTable(t *testing.T) {
	g, bear, opp := effectstest.TaxTable(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, opp.ID, "Propaganda", "Enchantment", propagandaOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Scrap Trawler", "Artifact Creature — Construct", trawlerOracle, false)
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{
			InstanceID: uuid.New(), Name: "Ornithopter", TypeLine: "Artifact Creature — Thopter",
			ManaCost: "{0}", Owner: me.ID, Controller: me.ID,
		})
	})
	tmpl, ok := effects.Tokens().TokenTemplate("Treasure")
	if !ok {
		t.Fatal("no Treasure template")
	}
	if _, err := g.SpawnCards(me.ID, me.ID, game.ZoneBattlefield, tmpl, 2); err != nil {
		t.Fatalf("SpawnCards: %v", err)
	}
	if err := g.DeclareAttackerWith(bear, opp.ID, game.DeclareAttackersParams{AutoTap: true}); err != nil {
		t.Fatalf("attacking into Propaganda with two Treasures: %v", err)
	}
	if n := effectstest.CountTreasuresControlledBy(g, me.ID); n != 0 {
		t.Fatalf("%d Treasures left, want both spent on the tax", n)
	}
	for _, c := range g.PendingChoices {
		t.Errorf("pending %s %q offering %d cards, want none: nothing has a lesser mana value than a Treasure (CR 603.3d)",
			c.Kind, c.Reason, len(c.PickTargetCards))
	}
	if len(g.StackMeta) != 0 {
		t.Errorf("%d stack items, want none", len(g.StackMeta))
	}
	if moves := legal.EnumerateFor(g, me.ID); len(moves) == 0 {
		t.Error("the attacking seat has no legal move: the table is wedged")
	}
	if c := effectstest.FindBattlefieldCardForTest(g, bear); c == nil || c.AttackingTarget != opp.ID {
		t.Error("the Bear is not attacking")
	}
}
