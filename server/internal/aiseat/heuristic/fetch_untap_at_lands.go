package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// fetch_untap_at_lands.go is #8482's Config.FetchUntapAtLands: a fetch
// whose land enters tapped and is untapped once its controller controls
// enough lands counts that land as untapped when the bot's lands reach
// the count.
//
// Fabled Passage reads "then if you control four or more lands, untap
// that land". Its row declares Lands 1 and no LandsUntapped, because
// below four lands the basic stays tapped. The main phase's fetch timing
// read only LandsUntapped: fetchNeededNow (activation_wait.go, #7217)
// gave up on a fetch with none, so the Passage always waited for the end
// step before the bot's turn, and untappedFetch (fetch_first.go, #6903)
// never cracked it before a cast. bot180's audit (seed 1800005, round 7,
// seat 3): eight other lands tapped, a Treasure and the Passage untapped,
// Night's Whisper in hand. Cracked, the Passage's Swamp untaps and pays
// the Whisper with the Treasure; held, the Whisper waited a turn.
//
// The row now declares LandsUntappedAtLands 4. With the switch on, the
// bot's lands after the fetch are its lands now, less the fetch itself
// when it is a land (it is sacrificed), plus the lands it puts down; at
// or above the count, every land it puts down is counted untapped. Only
// the timing reads it: what the fetch is worth is priced as before.

// fetchLandsUntapped is how many lands the fetch row puts down untapped
// on this board.
func (p *Policy) fetchLandsUntapped(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, ps purposeSet) int {
	n := ps.landsUntapped
	if !p.cfg.FetchUntapAtLands || row == nil || row.Purpose == nil || row.Purpose.LandsUntappedAtLands <= 0 || ps.lands <= n {
		return n
	}
	lands := 0
	for _, c := range st.bfCards() {
		if c.Controller == st.me && isLand(c) {
			lands++
		}
	}
	if src != nil && isLand(src) {
		lands--
	}
	if lands+ps.lands >= row.Purpose.LandsUntappedAtLands {
		return ps.lands
	}
	return n
}
