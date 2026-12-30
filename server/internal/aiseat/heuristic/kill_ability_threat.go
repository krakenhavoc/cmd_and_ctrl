package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// kill_ability_threat.go is Config.KillReadsAbilityThreat (#7641): a
// blocker that the bot's combat damage division can kill is worth more
// when it carries an activated ability that destroys one of the bot's
// permanents.
//
// The division priced each killed blocker (blockerKillValue) by its body.
// In judged-ab6922d2-1137-s1 one point of damage could kill Loyal Warhound
// 3/1 or Cathar Commando 3/1, "{1}, Sacrifice this creature: Destroy target
// artifact or enchantment", with the bot's Seer's Sundial and Thought
// Vessel on the board. The bodies price the same and the first one offered
// died. Dead, the Commando never makes its activation.
//
// With the switch on, the kill adds killThreatShare of the best permanent
// of the bot's the row can target now, at RemovalConfidence. It adds
// nothing when the bot has no such permanent (or only indestructible
// ones), when the row can't be activated, when its controller has too
// few mana sources to ever pay for it, or when the blocker is itself
// indestructible, since the damage does not destroy it. Only a row whose
// text destroys and does nothing else is read (destroyOnlyLabel).

// killThreatShare is the part of the threatened permanent's worth a kill
// saves: the ability may go at another player's permanent, or never be
// used.
const killThreatShare = 0.5

// abilityThreat is what killing opposing creature b saves the bot from
// b's own activated destroy abilities.
func (st *state) abilityThreat(cfg Config, b *protocol.CardView) float64 {
	if !cfg.KillReadsAbilityThreat || b == nil || b.Controller == st.me || hasKeyword(b, "indestructible") {
		return 0
	}
	read := cfg
	read.DestroyLabelSkipsCost = true
	mana := -1
	best := 0.0
	for i := range b.ActivatedAbilities {
		r := &b.ActivatedAbilities[i]
		if r.CantActivate != "" || r.LegalTargets == nil || !destroyOnlyLabel(read, r.Label) {
			continue
		}
		if mana < 0 {
			mana = st.manaSourcesOf(b.Controller)
		}
		if manaValue(r.ManaCost, 0) > mana {
			continue
		}
		for _, id := range r.LegalTargets.Cards {
			if c := st.bf[id]; c != nil && c.Controller == st.me && !hasKeyword(c, "indestructible") {
				best = max(best, st.permanentValue(c))
			}
		}
	}
	return killThreatShare * cfg.RemovalConfidence * best
}

// manaSourcesOf is the mana seat's permanents make in a turn, tapped now
// or not.
func (st *state) manaSourcesOf(seat string) int {
	n := 0
	for _, c := range st.bfCards() {
		if c.Controller == seat {
			n += repeatableMana(c)
		}
	}
	return n
}
