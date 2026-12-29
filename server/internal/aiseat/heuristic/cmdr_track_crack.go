package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// cmdr_track_crack.go — #10015 (Config.CrackBackCommanderTrack): the
// crack-back weighs commander damage on its way to the limit.
//
// #7055 counted an opposing commander only when its next hit takes the
// bot's commander damage to the lethal setting (cmdrKills). Short of
// that, its hit weighed its damage, as any attacker's does, so progress
// toward 21 was free: judged131's seed 13110401 had Ulalek, Fused
// Atrocity (2/5, the bot's only creature) attack for 2 in rounds 13–15
// while Stella Lee, Wild Card swung back unblocked for 4 each time,
// commander damage 5 → 9 → 13 → 17, at 28 life. Ulalek at home blocks
// her for no loss.
//
// With the switch on, an opposing commander that has already dealt the
// bot commander damage weighs its hit's share of what is left of the
// track, scaled to the bot's life (the crack-back's poison weight:
// perPoison), when that is more than the hit's damage: Stella's 4 with 8
// left at 28 life weighs 14, not 4. Life falls to every other attacker
// too, so the track is read only once what is left of it is at most half
// the bot's life: at 23 life with 4 from Nelly Borca (17 left) her hit
// keeps its damage weight, and a 0/1 chump stays a chump that saves 4
// (TestTapOfferGuards). A fresh commander keeps its damage weight.

// cmdrTrackWeight is what opposing commander a's next unblocked hit
// weighs on the commander-damage track at the bot's life: zero when a is
// not an opposing commander, has dealt it no commander damage, its hit
// already kills (cmdrKills weighs that), or more than half the bot's life
// is left of the track.
func (st *state) cmdrTrackWeight(a *protocol.CardView, life int) float64 {
	if a == nil || !a.IsCommander || st.seat == nil || a.Controller == st.me {
		return 0
	}
	dealt := st.seat.CommanderDamage[a.InstanceID]
	left := st.cmdrLethal() - dealt
	hit := st.cmdrHit(a, 0)
	if dealt <= 0 || left <= 0 || hit <= 0 || hit >= left || 2*left > life {
		return 0
	}
	return float64(hit) * float64(max(life, 1)) / float64(left)
}
