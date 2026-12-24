package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// kicked_damage.go is #7780's Config.PriceKickedDamage: a target entry
// that says what its damage is when the kicker is paid (Burst Lightning's
// "it deals 4 damage instead", Shivan Fire, Roil Eruption) deals that
// damage on a cast that names the kicker. Without it a kicked cast is
// priced at the unkicked damage, so its {4} buys nothing and the bot
// never pays it: 0 of 102 Burst Lightnings in data65's 96 Standard games.

// entryAtKicker is a target entry with its kicker resolved: an entry
// declared DamageKicked deals that damage on a cast whose params pay the
// card's one optional cost, its kicker (effects.Register refuses
// DamageKicked on any other card), and its plain Damage on any other.
// Every other entry, and every entry with on false, is returned as it
// is. A copy, so the card's own view is untouched.
func entryAtKicker(e *protocol.TargetPurposeView, cp castParams, on bool) *protocol.TargetPurposeView {
	if e == nil || e.DamageKicked <= 0 {
		return e
	}
	out := *e
	if on && len(cp.OptionalCosts) > 0 {
		out.Damage = e.DamageKicked
	}
	out.DamageKicked = 0
	return &out
}
