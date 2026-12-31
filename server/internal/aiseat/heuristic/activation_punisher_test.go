package heuristic_test

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// activation_punisher_test.go pins Config.PriceActivationPunishers
// (#10397): an activation under an opponent's Harsh Mentor costs the 2
// damage the Mentor deals, and one on 2 life is refused.

func noActivationPunishers() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceActivationPunishers = false
	return heuristic.NewWithConfig(cfg)
}

// harshMentor is seat's Harsh Mentor with its declared row.
func harshMentor(id string, seat int) protocol.CardView {
	c := creature(id, seat, "Harsh Mentor", 2, 2)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Harsh Mentor — 2 damage to that player",
		Purpose: &protocol.PurposeView{Fires: "opponent_activates", ActivatorLosesLife: 2, ActivatorSourceTypes: "artifact,creature,land"}}}
	return c
}

// caythTable is seed 16230000's seq 1847 cut down: the bot, on `life`,
// with a creature whose "{2}, {T}: draw a card" stands in for Cayth's
// populate, four Plains, and an opponent's Harsh Mentor. The window is
// the postcombat main, where nothing holds the activation for combat.
func caythTable(t *testing.T, life int) (protocol.GameView, []legal.Move) {
	t.Helper()
	const label = "{2}, {T}: Draw a card."
	draw := &protocol.PurposeView{Draws: 1, Answers: &[]string{"value"}}
	cayth := creature(cardID(20), 0, "Cayth, Famed Mechanist", 2, 4)
	cayth.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: label, Purpose: draw}}
	cayth.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: label, ManaCost: "{2}", TapCost: true, Purpose: draw}}
	board := append(plainsRow(4), cayth, harshMentor(cardID(40), 1))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1, withLife(30))},
		withBattlefield(board...), withTurn(10, 0, "postcombat_main"))
	moves := []legal.Move{passMove(0), activate(t, 0, cardID(20), "Cayth, Famed Mechanist: "+label, nil)}
	return v, moves
}

func TestActivationOnTwoLifeUnderHarshMentorIsRefused(t *testing.T) {
	v, moves := caythTable(t, 2)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Fatalf("chose %q (%s), want a pass: Harsh Mentor's 2 is the bot's last life", moves[i].Label, why)
	}
	declined := func(p *heuristic.Policy) bool {
		for _, c := range p.Rank(context.Background(), input(0, v, moves...)) {
			if c.Index == 1 {
				return strings.Contains(c.Reason, "punisher takes the bot's last life")
			}
		}
		t.Fatal("the activation is not ranked")
		return false
	}
	if !declined(heuristic.New()) {
		t.Error("the activation is not refused as the bot's last life")
	}
	// Off, nothing reads the Mentor, as in the game.
	if declined(noActivationPunishers()) {
		t.Error("switch off still refused the activation")
	}
}

func TestActivationUnderHarshMentorIsChargedItsDamage(t *testing.T) {
	v, moves := caythTable(t, 20)
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 1 {
		t.Fatalf("chose %q (%s), want the activation on 20 life", moves[i].Label, why)
	}
	if !strings.Contains(why, "punisher hits me") {
		t.Errorf("reason %q does not name the Mentor's charge", why)
	}
	// The bot's own Mentor punishes only its opponents.
	for j := range v.Battlefield.Cards {
		if v.Battlefield.Cards[j].Name == "Harsh Mentor" {
			v.Battlefield.Cards[j].Controller = seatID(0).String()
		}
	}
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "punisher") {
		t.Errorf("the bot's own Harsh Mentor charged its activation: %s", why)
	}
}
