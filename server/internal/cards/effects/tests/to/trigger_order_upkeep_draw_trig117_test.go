package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_upkeep_draw_trig117_test.go — Mishra's Bauble's, Portent's
// and Ritual of Steel's "draw a card at the beginning of the next turn's
// upkeep" used `portent/draw`, which declared no footprint, so cracking a
// Bauble before your turn made your own upkeep ask beside Bitterblossom.

const (
	bitterblossomOracle  = "fb868840-09fa-49b1-85cb-b08ad065e972"
	sulfuricVortexOracle = "7652f328-e142-494b-a869-772ced10c26a"
)

// scheduleAtNextUpkeep queues a delayed trigger controlled by `controller`
// for the next upkeep, as Mishra's Bauble does.
func scheduleAtNextUpkeep(g *game.Game, controller uuid.UUID, label string, body game.BodyRef) {
	g.WithWriteLock(func() {
		g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{At: game.StepUpkeep, Controller: controller, Label: label, Body: body})
	})
}

// Seat 1 cracks a Bauble on seat 0's turn; at seat 1's upkeep its draw
// goes on the stack beside seat 1's Bitterblossom with no prompt, and
// both resolve.
func TestBaubleUpkeepDrawBesideBitterblossomDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	nap := g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, nap.ID, "Bitterblossom", "Kindred Enchantment — Faerie", bitterblossomOracle, false)
	scheduleAtNextUpkeep(g, nap.ID, "Mishra's Bauble — draw a card", effects.PortentDrawBody)
	effectstest.AdvanceTo(t, g, game.StepCleanup)
	effectstest.AdvanceTo(t, g, game.StepUpkeep)
	if g.Seats[g.Turn.ActiveSeat].ID != nap.ID {
		t.Fatalf("the next upkeep is seat %d's, want seat 1's", g.Turn.ActiveSeat)
	}
	hand, life := len(nap.Hand.Cards), nap.Life
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if len(nap.Hand.Cards) != hand+1 {
		t.Errorf("hand %d, want %d", len(nap.Hand.Cards), hand+1)
	}
	if nap.Life != life-1 {
		t.Errorf("life %d, want %d", nap.Life, life-1)
	}
	if n := len(effectstest.BattlefieldIDsNamed(g, "Faerie Rogue")); n != 1 {
		t.Errorf("%d Faerie Rogues, want 1", n)
	}
}

// Two delayed draws by one player are the same two cards either way, so
// they don't ask either.
func TestTwoDelayedUpkeepDrawsDoNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	nap := g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	scheduleAtNextUpkeep(g, nap.ID, "Mishra's Bauble — draw a card", effects.PortentDrawBody)
	scheduleAtNextUpkeep(g, nap.ID, "Urza's Bauble — draw a card", effects.DrawOneBody)
	effectstest.AdvanceTo(t, g, game.StepCleanup)
	effectstest.AdvanceTo(t, g, game.StepUpkeep)
	hand := len(nap.Hand.Cards)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if len(nap.Hand.Cards) != hand+2 {
		t.Errorf("hand %d, want %d", len(nap.Hand.Cards), hand+2)
	}
}

// It still asks where the order shows: Bitterblossom's life loss at 1 life
// ends the player's game partway through the batch (CR 104.3b), and a
// draw from an empty library does too.
func TestBaubleUpkeepDrawStillAsksWhereTheOrderShows(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(g *game.Game, nap *game.Player)
		want  string
	}{
		{"Bitterblossom at 1 life", func(g *game.Game, nap *game.Player) {
			effectstest.PushCatalogPermanent(g, nap.ID, "Bitterblossom", "Kindred Enchantment — Faerie", bitterblossomOracle, false)
			nap.Life = 1
		}, "You could leave the game partway through these triggers, which changes what the rest do."},
		{"Bitterblossom with an empty library", func(g *game.Game, nap *game.Player) {
			effectstest.PushCatalogPermanent(g, nap.ID, "Bitterblossom", "Kindred Enchantment — Faerie", bitterblossomOracle, false)
			g.WithWriteLock(func() { nap.Library.Cards = nil })
		}, "You could leave the game partway through these triggers, which changes what the rest do."},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			nap := g.Seats[1]
			effectstest.AdvanceToMain(t, g)
			c.setup(g, nap)
			scheduleAtNextUpkeep(g, nap.ID, "Mishra's Bauble — draw a card", effects.PortentDrawBody)
			effectstest.AdvanceTo(t, g, game.StepCleanup)
			effectstest.AdvanceTo(t, g, game.StepUpkeep)
			ch := effectstest.SettleUntilOrderPrompt(t, g)
			if ch == nil {
				t.Fatal("no prompt, want one")
			}
			if ch.TriggerOrderWhy != c.want {
				t.Errorf("why = %q, want %q", ch.TriggerOrderWhy, c.want)
			}
		})
	}
}
