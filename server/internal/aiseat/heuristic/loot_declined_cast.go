package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// loot_declined_cast.go is #9994's Config.LootSkipsDeclinedCasts.
//
// CastBeforeLoot (cast_before_loot.go, #6788) charges a row that discards
// on resolution what each card it must throw away is worth to keep, when
// the window also offers that card's cast: casting it first is the better
// order, since the row is there afterwards. That holds for a card the bot
// would cast now (#6788's Mossborn Hydra), not for one it holds. On
// judged129's seed 12910102 (game 3, rounds 8 and 9) Lord Windgrace's +2
// had only Heroic Intervention to discard, whose cast is declined in the
// bot's main phase ("a shield with nothing to save", #6596). The +2 was
// charged the Intervention's keep value as "a card it can cast first"
// and priced +0.00, level with passing, and Windgrace stayed at 3
// loyalty for a turn and then at 5. The cast first was never going to
// happen, so the loot is the only use of the card this window offers.
//
// With the switch on, a card counts as castable first only when one of
// its casts in the window is priced above passing. A held instant
// discarded keeps the flat DiscardWeight, as a card with no cast does.

// dropDeclinedCasts removes from castable the cards none of whose casts
// in this window is priced above passing (Config.LootSkipsDeclinedCasts).
func (p *Policy) dropDeclinedCasts(st *state, castable map[string]bool) {
	if !p.cfg.LootSkipsDeclinedCasts || len(castable) == 0 {
		return
	}
	worth := map[string]bool{}
	for _, m := range st.landChoices {
		if m.Kind != legal.KindCast {
			continue
		}
		id := decode[castParams](m.Params).InstanceID
		if !castable[id] || worth[id] {
			continue
		}
		if v, _ := p.valueOf(st, m); v > 0 {
			worth[id] = true
		}
	}
	for id := range castable {
		if !worth[id] {
			delete(castable, id)
		}
	}
}
