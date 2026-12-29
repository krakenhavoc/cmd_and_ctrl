package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// cmdr_damage_amps.go is Config.CommanderDamageAmps (#9452): the
// commander-damage track counts the damage amplifiers on the hit.
//
// A player who has been dealt 21 or more combat damage by the same
// commander loses (CR 903.10a). A damage doubler changes the damage the
// commander deals, so the doubled hit is what goes on that track. The bot
// read the track at the commander's power: lethalCombat and the block
// read amplifiers (damage_bonus.go, block_incoming_amps.go), but the
// commander-damage reads didn't. In seed 26410000, round 7
// (boros-voltron, blc-animated-army, otc-most-wanted, mkc-blame-game),
// otc-most-wanted cast Angrath's Marauders and sent Olivia, Opulent
// Outlaw (9/7, flying, menace) at boros-voltron, which had 5 of her
// damage. The attack read "toward next turn's kill: commander damage 16",
// but she dealt 18, and boros-voltron died on 23 commander damage.
//
// With the switch on:
//
//   - an opposing commander's next unblocked hit at the bot (cmdrHit,
//     read by cmdrKills, commanderLethalNext and commanderClock) carries
//     what incomingAmps gives its controller: that seat's amplifiers and
//     a third seat's AnySource ones (Gisela, Blade of Goldnight);
//   - the bot's own commander, in the kill-this-turn track
//     (trackKillPast), carries the bot's amplifiers (ampAttackers), the
//     way the life track's lethalCombat already does.
//
// A double striker's two hits are each amplified. Off (the baseline and
// `heuristic-without:CommanderDamageAmps`) the hit is threatHit, and the
// bot's commander its power.

// cmdrHit is what opposing commander a deals the bot with one unblocked
// hit, with grow more power before it (team_growth_lethal.go).
func (st *state) cmdrHit(a *protocol.CardView, grow int) int {
	hit := st.threatHit(a)
	if !st.cmdrAmps || a == nil || hit <= 0 {
		return hit + grow
	}
	amps := st.incomingAmpsOf(a.Controller)
	if len(amps) == 0 {
		return hit + grow
	}
	hits, per := 1, combatPower(a)+grow
	if hit > combatPower(a) {
		hits = 2
	}
	return hits * st.ampDamageOf(a, per, amps)
}

// ownCmdrHit is the bot's commander c as its hit lands on the
// commander-damage track: a copy with its power amplified, or c.
func (st *state) ownCmdrHit(c *protocol.CardView) *protocol.CardView {
	if !st.cmdrAmps || c == nil {
		return c
	}
	return ampAttackers(st, []*protocol.CardView{c}, nil)[0]
}
