package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// trigger_independence_entry_controller_8404_test.go — #8404: ADR 0102's
// "This artifact enters under the control of an opponent of your choice"
// (Pendant of Prosperity) is a replacement on its own entry, which a
// permanent in play has made. It was not declared EntryOnly, so every
// batch that made a token or moved a card asked "Pendant of Prosperity
// watches cards changing zones".

const (
	t65PendantOracle        = "d958321b-789d-4f9a-bdbe-f907166a0216"
	t65MysticOracle8404     = "dcd4da46-5438-4454-8b1b-43ca51bda1f9"
	t65IconoclastOracle8404 = "f7156897-2b02-4ecd-868d-d4d59244e9ed"
)

// An instant under Murmuring Mystic and Third Path Iconoclast makes a
// Bird and a Soldier, with an opponent's gift Pendant of Prosperity in
// play: no prompt, both tokens made.
func TestAGiftArtifactInPlayIsNotAReactor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, opp.ID, "Pendant of Prosperity", "Artifact", t65PendantOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Murmuring Mystic", "Creature — Human Wizard", t65MysticOracle8404, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Third Path Iconoclast", "Creature — Human Monk", t65IconoclastOracle8404, false)
	effectstest.ToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
	if ch := t61Settle(t, g); ch != nil {
		t.Fatalf("Pendant of Prosperity in play kept the batch asking: %q", ch.TriggerOrderWhy)
	}
	tokens := map[string]int{}
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() {
			for _, sub := range []string{"Bird", "Soldier"} {
				if c.HasSubtypeWord(sub) {
					tokens[sub]++
				}
			}
		}
	}
	if tokens["Bird"] != 1 || tokens["Soldier"] != 1 {
		t.Errorf("tokens %v, want one Bird and one Soldier", tokens)
	}
}
