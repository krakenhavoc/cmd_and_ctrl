package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// seal_burn.go is #7629's Config.SealsKeepForCreatures: a permanent that
// sacrifices itself for damage is not spent on a face the bot cannot
// finish.
//
// On turn 1, with no creature on the table, the bot sacrificed Seal of
// Fire for 2 damage to a player at 40 (judged-eb932d80-102-s3, +0.50). The
// Seal stays on the battlefield until a creature is worth it, and costs no
// mana to hold. duel_burn.go says the same of a burn spell in a duel.
//
// So an activated row that sacrifices its own source, a noncreature, for
// damage that could hit a creature is priced below passing when every pick
// is an opponent's face and that opponent stays out of reach: above
// DangerLife, and above what the bot's creatures would deal in one swing,
// once the damage is dealt. A creature's own sacrifice has other reasons
// (it is dying, or it is a chump block's last use), and a Seal that is
// leaving anyway is spent as before.

// sealBurnOutOfReach reports whether activating row of src spends a Seal
// on a face it doesn't bring into reach.
func (p *Policy) sealBurnOutOfReach(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, targets []targetRef) bool {
	if !p.cfg.SealsKeepForCreatures || src == nil || row == nil || !row.SacrificeSelf || isCreature(src) ||
		len(targets) == 0 || row.Purpose == nil || row.TargetMode != "any" || p.dyingAnyway(st, src) > 0 {
		return false
	}
	damage := map[string]int{}
	for _, t := range targets {
		e := entryAt(row.Purpose, t.Slot)
		if t.Kind != "player" || t.ID == st.me || e == nil || e.Damage <= 0 || e.DamageIsX {
			return false
		}
		damage[t.ID] += e.Damage
	}
	reach := st.myCombatPower()
	for _, o := range st.opps {
		if d, hit := damage[o.ID]; hit && !o.CantLoseLife && (o.Life <= st.w.DangerLife || o.Life-d <= reach) {
			return false
		}
	}
	return true
}
