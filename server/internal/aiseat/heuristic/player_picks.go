package heuristic

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// player_picks.go is #7148's Config.PricePlayerPickGains: a "target
// player" or "target opponent" pick whose payoff depends on who is
// picked, read from the board rather than priced as plain harm to the
// opponent the bot fears most.
//
//   - Oblivion Sower ("target opponent exiles the top four cards of their
//     library, then you may put any number of land cards that player
//     owns from exile onto the battlefield under your control") takes
//     every land card the target owns in exile, not only the four. The
//     bot aimed it at the seat with no lands in exile over one with a
//     Forest and Hostile Desert already there (judged-a56e3e03-1049-s2).
//     The gain is the bot's, not harm to the target: the pick is worth
//     sowerPickBase, plus a land (Weights.ManaSource) for each land card
//     the target already owns in exile, with the pick's usual price only
//     as a tie-break (sowerTieBreak).
//   - "Target player mills N cards" (Hedron Crab) went to the opponent
//     at 2 life, as if milling three of 77 cards hurt them
//     (judged-e2348c1f-1374-s3, and judged18's judged-cdd808dc-685-s2).
//     When the bot's own permanents and commander read its graveyard
//     (selfMillPayoffs: Lazav, Mirko, Unshakable Tail) at least
//     selfMillMinPayoffs times and its library holds selfMillLibrary
//     cards past the mill, the mill goes to the bot itself, priced as
//     SelfMillWeight × Weights.Hand a card. An opponent's mill is then
//     worth selfMillOpponent a card, the same for every opponent.
//
// Off, as the arena's `heuristic-playerpickharm`, both picks keep the
// ordinary target price.

const (
	// selfMillMinPayoffs is how many graveyard-reading rows the bot's
	// permanents and command zone must hold before it mills itself.
	selfMillMinPayoffs = 1
	// selfMillLibrary is the least library left after the mill for the
	// bot to mill itself.
	selfMillLibrary = 30
	// selfMillOpponent is what one card milled from an opponent is worth.
	selfMillOpponent = 0.05
	// sowerPickBase is an Oblivion Sower pick before the lands already in
	// exile, and sowerTieBreak the share of the usual target price that
	// breaks a tie between seats with as many.
	sowerPickBase = 1.0
	sowerTieBreak = 0.01
)

var (
	millPickRe    = regexp.MustCompile(`target player mills (a|one|two|three|four|five|\d+) cards?`)
	sowerPickRe   = regexp.MustCompile(`(?:take|put) (?:any number of )?(?:their )?land(?:s| cards)? .*from exile`)
	gyPayoffRe    = regexp.MustCompile(`(?:from|in) your graveyard`)
	millPickWords = map[string]int{"a": 1, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5}
)

// playerPickValue prices a one-player pick of the two kinds above. ok is
// false for every other pick.
func (p *Policy) playerPickValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, string, bool) {
	if !p.cfg.PricePlayerPickGains || ch == nil || ch.Kind != "pick_target" || len(targets) != 1 || targets[0].Kind != "player" {
		return 0, "", false
	}
	text := st.ownPickText(ch)
	t := targets[0]
	if sowerPickRe.MatchString(text) && t.ID != st.me {
		return sowerPickBase + st.w.ManaSource*float64(st.exiledLandsOf(t.ID)) + sowerTieBreak*st.targetsValue(p.cfg, targets), "pick target: the opponent with lands in exile", true
	}
	if m := millPickRe.FindStringSubmatch(text); m != nil {
		n, isWord := millPickWords[m[1]]
		if !isWord {
			n, _ = strconv.Atoi(m[1])
		}
		if n <= 0 || !st.wantsSelfMill(n) {
			return 0, "", false
		}
		if t.ID == st.me {
			return p.cfg.SelfMillWeight * st.w.Hand * float64(n), "pick target: mill our own graveyard plan", true
		}
		return selfMillOpponent * float64(n), "pick target: an opponent's mill does little", true
	}
	return 0, "", false
}

// exiledLandsOf counts the land cards player owns in exile.
func (st *state) exiledLandsOf(player string) int {
	n := 0
	for _, c := range st.exile {
		if c != nil && c.Owner == player && isLand(c) {
			n++
		}
	}
	return n
}

// wantsSelfMill reports whether the bot gains from milling n of its own
// cards: graveyard payoffs on its board or in its command zone, and the
// library to spare.
func (st *state) wantsSelfMill(n int) bool {
	if st.seat == nil || st.seat.Library.Count-n < selfMillLibrary {
		return false
	}
	payoffs := 0
	count := func(c *protocol.CardView) {
		for i := range c.AbilityRows {
			if gyPayoffRe.MatchString(strings.ToLower(c.AbilityRows[i].Label)) {
				payoffs++
			}
		}
	}
	for _, c := range st.bfCards() {
		if c.Controller == st.me {
			count(c)
		}
	}
	for i := range st.seat.Command.Cards {
		count(&st.seat.Command.Cards[i])
	}
	return payoffs >= selfMillMinPayoffs
}
