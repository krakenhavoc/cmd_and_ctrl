package aiseat_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_sweep_test.go is aiseat.TriggeredItemSweep (#7803).
func TestTriggeredItemSweep(t *testing.T) {
	sweep := &protocol.SweepView{Matches: "artifacts_and_enchantments", How: "destroy"}
	bane := func() *protocol.CardView {
		return &protocol.CardView{Name: "Bane of Progress", Purpose: &protocol.PurposeView{Sweep: sweep},
			AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "Destroy all artifacts and enchantments"}}}
	}
	item := &protocol.StackItemView{Kind: "triggered", Label: "Bane of Progress — destroy all artifacts and enchantments"}
	if got := aiseat.TriggeredItemSweep(bane(), item); got != sweep {
		t.Errorf("Bane's trigger: got %v, want its card's sweep", got)
	}
	if got := aiseat.TriggeredItemSweep(bane(), &protocol.StackItemView{Kind: "spell", Label: item.Label}); got != nil {
		t.Errorf("a spell item: got %v, want nil", got)
	}
	if got := aiseat.TriggeredItemSweep(bane(), &protocol.StackItemView{Kind: "triggered", Label: "Bane of Progress — something granted"}); got != nil {
		t.Errorf("another label: got %v, want nil", got)
	}
	two := bane()
	two.AbilityRows = append(two.AbilityRows, protocol.AbilityRowView{Kind: "triggered", Label: "Draw a card"})
	if got := aiseat.TriggeredItemSweep(two, item); got != nil {
		t.Errorf("a second triggered row: got %v, want nil", got)
	}
	priced := bane()
	priced.AbilityRows[0].Purpose = &protocol.PurposeView{Draws: 1}
	if got := aiseat.TriggeredItemSweep(priced, item); got != nil {
		t.Errorf("a row that declares something else: got %v, want nil", got)
	}
	own := &protocol.SweepView{Matches: "creatures", How: "destroy"}
	two.AbilityRows[0].Purpose = &protocol.PurposeView{Sweep: own}
	if got := aiseat.TriggeredItemSweep(two, item); got != own {
		t.Errorf("a row's own sweep: got %v, want it", got)
	}
	if got := aiseat.TriggeredItemSweep(nil, item); got != nil {
		t.Errorf("no source: got %v", got)
	}
}
