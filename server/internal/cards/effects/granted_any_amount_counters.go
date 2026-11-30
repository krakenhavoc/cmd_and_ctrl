package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// granted_any_amount_counters.go — #5574 (S82 seam "optional-variable-
// extra-cost"): Chorus of the Conclave's
//
//	"As an additional cost to cast creature spells, you may pay any
//	 amount of mana. If you do, that creature enters with that many
//	 additional +1/+1 counters on it."
//
// The cost is a granted optional cost (game/granted_optional_cost.go) of
// {1} that may be paid any number of times, so "any amount of mana" N is
// announced as N payments (CR 601.2b) and joins the total cost as {N}
// generic at CR 601.2f: any mana may pay it. The counters are the entry
// half (game/granted_entry_counters.go): one +1/+1 counter per payment,
// put on as the creature enters (CR 614.1c), read off the spell's own
// payment record, so they arrive even if the permanent that granted the
// cost has left by then.
//
// The engine caps one announcement at anyAmountOfManaMax payments, as it
// caps a multikicker (Multikicker): "any amount" is unbounded in paper,
// but an announcement and the client's stepper must stop somewhere, and
// no board pays for more.

// GrantedAnyAmountCountersKey is the key of the granted "pay any amount of
// mana" cost whose payments become +1/+1 counters, as recorded on
// PaidCost.GrantedOptional (game.GrantedAnyAmountCountersKey). An on-disk
// identity: never renamed, never reused.
const GrantedAnyAmountCountersKey = game.GrantedAnyAmountCountersKey

// anyAmountOfManaMax is the engine's cap on one announcement of "any
// amount of mana".
const anyAmountOfManaMax = 99

// PayAnyAmountForCountersOnCreatureSpells is "As an additional cost to
// cast creature spells, you may pay any amount of mana. If you do, that
// creature enters with that many additional +1/+1 counters on it."
// (Chorus of the Conclave), declared in Spec.GrantedOptionalCosts. `from`
// is the permanent's name, shown in the cost picker.
func PayAnyAmountForCountersOnCreatureSpells(from string) game.GrantedOptionalCost {
	return SpellsYouCastHave(
		"As an additional cost to cast creature spells, you may pay any amount of mana. If you do, that creature enters with that many additional +1/+1 counters on it.",
		Creature(),
		game.AdditionalCost{
			Optional: true,
			Key:      GrantedAnyAmountCountersKey,
			ManaCost: "{1}",
			Repeat:   anyAmountOfManaMax,
			Label:    "Pay any amount of mana, {1} per +1/+1 counter (" + from + ")",
		})
}
