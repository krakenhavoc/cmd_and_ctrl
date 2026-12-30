package teststo

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_lost_damned_9992_test.go — #9992 section 1: The
// Lost and the Damned's "Whenever a land you control enters from anywhere
// other than your hand or you cast a spell from anywhere other than your
// hand" is one closure over entries and casts, so it declared no
// EntryWatch, and beside any token maker it asked "The Lost and the Damned
// watches permanents entering the battlefield". Its entry half now
// declares a land you control. The cast half still reacts to a cast
// (entryWatchSetAsideLocked sets a row aside only when every kind it
// watches that the batch causes is an entry).

const t9992LostDamned = "22e70ad0-1a9c-4d9e-8cc1-ebea485282ca"

func TestTheLostAndTheDamnedDeclaresItsLandWatch(t *testing.T) {
	rows := game.CatalogTriggers(t9992LostDamned)
	if len(rows) != 1 {
		t.Fatalf("%d rows, want 1", len(rows))
	}
	if w := rows[0].EntryWatch; !w.Land || !w.YourControl {
		t.Fatalf("entry watch %+v, want a land you control", w)
	}
}

// t9992LostDamnedBeside puts The Lost and the Damned under owner (me, or
// the next seat), Soul Warden and the named permanents under me, then
// Rapacious Dragon onto my battlefield: its two Treasures and Soul
// Warden's gain are the batch. It returns the order prompt, if any.
func t9992LostDamnedBeside(t *testing.T, theirs bool, mine ...[3]string) *game.PendingChoice {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.AdvanceToMain(t, g)
	owner := me.ID
	if theirs {
		owner = g.Seats[1].ID
	}
	effectstest.PushCatalogPermanent(g, owner, "The Lost and the Damned", "Enchantment", t9992LostDamned, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle, false)
	for _, c := range mine {
		effectstest.PushCatalogPermanent(g, me.ID, c[0], c[1], c[2], false)
	}
	effectstest.EnterFromHand(t, g, me.ID, "Rapacious Dragon", t9992DragonLine, t9992Rapacious)
	return effectstest.SettleUntilOrderPrompt(t, g)
}

func TestTheLostAndTheDamnedBesideTreasuresDoesNotAsk(t *testing.T) {
	for _, theirs := range []bool{false, true} {
		if ch := t9992LostDamnedBeside(t, theirs); ch != nil {
			t.Errorf("The Lost and the Damned (an opponent's: %v) beside Treasures asked: %q", theirs, ch.TriggerOrderWhy)
		}
	}
}

// Life and Limb makes every Saproling a Forest land: a Saproling made by
// the batch would be a land entering, so the watch can't set the row
// aside, and the batch asks.
func TestTheLostAndTheDamnedBesideLifeAndLimbStillAsks(t *testing.T) {
	ch := t9992LostDamnedBeside(t, false, [3]string{"Life and Limb", "Enchantment", effectstest.OracleByName("Life and Limb")})
	if ch == nil {
		t.Fatal("no prompt beside Life and Limb, want one: its type change can make an entering token a land")
	}
	if !strings.Contains(ch.TriggerOrderWhy, "The Lost and the Damned") {
		t.Errorf("asked %q, want it to name The Lost and the Damned's watch", ch.TriggerOrderWhy)
	}
}
