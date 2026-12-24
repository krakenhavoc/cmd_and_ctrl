package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestADeadFoodBecomesACardPosition pins #7626 on judged42's
// judged-803493ee-2548-s2: Trading Post, a Food and an opponent's Rampaging
// Ferocidon. The frozen view predates the Food's declared life (#7080) and
// Trading Post's declared draw, so it stays a known miss; a copy with both,
// as the catalog sends them today, spends the Food for a card.
func TestADeadFoodBecomesACardPosition(t *testing.T) {
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-803493ee-2548-s2" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d #7626 positions in %s", len(positions), strengthDir)
	}
	cards := append([]protocol.CardView(nil), positions[0].Input.View.Battlefield.Cards...)
	found := false
	for i := range cards {
		if cards[i].Name == "Trading Post" {
			rows := append([]protocol.ActivatedAbilityView(nil), cards[i].ActivatedAbilities...)
			rows[3].Purpose = &protocol.PurposeView{Answers: rows[3].Purpose.Answers, Draws: 1}
			cards[i].ActivatedAbilities = rows
		}
		if cards[i].Name != "Food" {
			continue
		}
		found = true
		rows := append([]protocol.ActivatedAbilityView(nil), cards[i].ActivatedAbilities...)
		for j := range rows {
			rows[j].Purpose = &protocol.PurposeView{Answers: rows[j].Purpose.Answers, LifeGain: 3}
		}
		cards[i].ActivatedAbilities = rows
	}
	if !found {
		t.Fatal("no Food in the window")
	}
	positions[0].Input.View.Battlefield.Cards = cards

	ctx := context.Background()
	for _, r := range Run(ctx, positions, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("chose %q (%s); want the Food for a card", r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.ReadLifeGainLock = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Error("the switch off spends the Food too; the test shows nothing")
		}
	}
}
