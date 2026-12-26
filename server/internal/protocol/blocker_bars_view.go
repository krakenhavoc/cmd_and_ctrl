package protocol

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// BlockerBarView is one "can't be blocked by <creatures>" rule that binds a
// battlefield creature now (game.BlockerBar, #7550, ADR 0045's amendment of
// 2026-12-23). A reader that does not know a kind ignores the row.
type BlockerBarView struct {
	// Kind is "power_at_most" or "power_at_least" (blockers whose power is
	// Amount or less, or Amount or greater, are barred), or
	// "power_greater_than_own" or "power_less_than_own" (blockers whose
	// power is greater, or less, than this creature's).
	Kind string `json:"kind"`
	// Amount is the bound, sent with the first two kinds only, 0 included.
	Amount *int `json:"amount,omitempty"`
}

// stampBlockerBars sets CardView.CantBeBlockedBy on each battlefield
// creature a declared bar binds (game.BlockerBarsForEffect).
func stampBlockerBars(g *game.Game, view *ZoneView) {
	if g == nil || g.Battlefield == nil || view == nil {
		return
	}
	bars := g.BlockerBarsForEffect()
	if len(bars) == 0 {
		return
	}
	for i := range view.Cards {
		if i >= len(g.Battlefield.Cards) {
			break
		}
		for _, b := range bars[g.Battlefield.Cards[i].InstanceID] {
			row := BlockerBarView{Kind: string(b.Kind)}
			if b.Kind == game.BlockerPowerAtMost || b.Kind == game.BlockerPowerAtLeast {
				n := b.Amount
				row.Amount = &n
			}
			view.Cards[i].CantBeBlockedBy = append(view.Cards[i].CantBeBlockedBy, row)
		}
	}
}

// AttackerBarView is one blocker-side rule on the wire (#8392): the
// attackers this creature can't block.
type AttackerBarView struct {
	// Kind is "power_at_most" or "power_at_least": attackers whose power
	// is Amount or less, or Amount or greater, can't be blocked by this
	// creature.
	Kind string `json:"kind"`
	// Amount is the bound, 0 included.
	Amount int `json:"amount"`
}

// stampAttackerBars sets CardView.CantBlockAttackers on each battlefield
// creature a declared blocker-side bar binds (game.AttackerBarsForEffect).
func stampAttackerBars(g *game.Game, view *ZoneView) {
	if g == nil || g.Battlefield == nil || view == nil {
		return
	}
	bars := g.AttackerBarsForEffect()
	if len(bars) == 0 {
		return
	}
	for i := range view.Cards {
		if i >= len(g.Battlefield.Cards) {
			break
		}
		for _, b := range bars[g.Battlefield.Cards[i].InstanceID] {
			view.Cards[i].CantBlockAttackers = append(view.Cards[i].CantBlockAttackers, AttackerBarView{Kind: string(b.Kind), Amount: b.Amount})
		}
	}
}
