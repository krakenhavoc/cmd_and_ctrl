package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// search_colors.go: a land search reads the colours the deck still
// needs, not only the hand's (#7184, Config.SearchColorsAhead).
//
// landColorFit counts the pips of the hand and of a commander in the
// command zone against the sources on the battlefield. Two windows of
// a Lord Windgrace deck showed where that stops short:
//
//   - judged-4f508dcf-739-s2: Windgrace was on the battlefield, so its
//     {B}{R}{G} asked for nothing, and Assassin's Trophy's {B} made a
//     Swamp (third black source) beat the Mountain the deck's only red
//     source, Cinder Glade, left it needing;
//   - judged-54c718ea-736-s0: the hand held Forest, Forest, Swamp and
//     Dragonskull Summit, so the Forest the search took was a fourth
//     green source next turn and black was coming anyway; red was not.
//
// searchColorFit is landColorFit with two more readings: the bot's own
// commander on the battlefield asks for its pips as it would from the
// command zone (its colours are the library's), and every other land
// in the bot's hand counts as one more source of each colour it makes.
// Only a search reads it; the land drop (land_order.go) and a put from
// hand (puts.go) keep landColorFit.

// searchColorFit scores a searched land by the colours it makes, as
// landColorFit does, against searchColorNeed and searchColorSources.
func (st *state) searchColorFit(cfg Config, c *protocol.CardView) float64 {
	if cfg.LandColorNeed == 0 || c == nil || !isLand(c) {
		return 0
	}
	need, have := st.landNeed(cfg), st.landSources(cfg, c)
	var fit float64
	for _, k := range byColour(landMakes(cfg, need, c)) {
		if need[k] > 0 {
			fit += 1 / float64(1+have[k])
		} else {
			fit += landColorUnneeded
		}
	}
	return cfg.LandColorNeed * fit
}

// searchColorNeed is handColorNeed plus the pips of each of the bot's
// commanders on the battlefield.
func (st *state) searchColorNeed() map[string]int {
	need := st.handColorNeed()
	for _, b := range st.bfCards() {
		if b.Controller != st.me || !b.IsCommander {
			continue
		}
		for k, n := range colorPips(b.ManaCost) {
			need[k] += n
		}
	}
	return need
}

// searchColorSources is colorSources plus each land in the bot's hand
// other than the searched card itself.
func (st *state) searchColorSources(searched *protocol.CardView) map[string]int {
	have := st.colorSources()
	if st.seat == nil {
		return have
	}
	for i := range st.seat.Hand.Cards {
		h := &st.seat.Hand.Cards[i]
		if !isLand(h) || h.InstanceID == searched.InstanceID {
			continue
		}
		for k := range producedColors(h) {
			have[k]++
		}
	}
	return have
}
