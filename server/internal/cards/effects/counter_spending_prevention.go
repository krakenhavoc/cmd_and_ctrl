package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// counter_spending_prevention.go — S82 seam "counter-spending-prevention-
// static" (#5458): a prevention static on a permanent that prevents each 1
// damage that would be dealt to it by removing one of its own counters
// (game.ReplacementEffect.BudgetSpent, budgeted_shields.go shape 4).

// PreventEachDamageToThisSpendingCounters is "For each 1 damage that would
// be dealt to this creature, if it has a <kind> counter on it, remove a
// <kind> counter from it and prevent that 1 damage" (Rock Hydra). A
// prevention static (CR 615.1a) whose budget is the counters of `kind` on
// the permanent, read as the damage would be dealt: each 1 damage it
// prevents removes one, and the rest is dealt. Several sources' damage at
// once shares the counters, and when it is more than they cover the
// permanent's controller divides them (CR 615.7). Damage that can't be
// prevented is dealt in full and removes no counter (CR 615.12). The row
// declares no Replace: the apply loop prevents within the budget and
// removes the counters.
func PreventEachDamageToThisSpendingCounters(kind, label, rowLabel string) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches:         []game.EventKind{game.EventDealDamage},
		Prevention:      true,                          // CR 615.1a
		PreventionNames: game.PreventionNamesRecipient, // CR 801.13b
		BudgetCounters:  kind,
		BudgetSpent:     true,
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			if src == nil || ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 || ev.DamageTarget != src.InstanceID {
				return false
			}
			return src.Counters[kind] > 0 && g.StaticBudgetOpenToLocked(src, ev)
		},
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID { return src.Controller },
		Label:      label,
		RowLabel:   rowLabel,
	}
}
