package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_attack_tokens.go is #10363: the race's and the attrition
// horizon's crack-back count the creature tokens an opponent's "whenever
// you attack" rows make attacking the bot, and the power those tokens
// give an attacker whose power counts its controller's creatures.
//
// In seed 474701200 (curated table 2, look47) round 7, wubrg-dragons was
// on 2 life with Tiamat (7/7 flier) and Dragonlord Atarka (8/8 flier).
// mono-white-weenie's Adeline, Resplendent Cathar stood untapped as a
// 1/4: her power is the number of creatures her controller has, and
// she makes a 1/1 Human tapped and attacking each opponent as her side
// attacks. The bot sent both dragons at the seat on 33 ("attrition …
// crack-back 1 < my 2"). On its next turn mono-white cast Emeria Angel,
// attacked with Adeline, and the Humans made her 5/4: 5 from Adeline and
// 1 from the Human at the bot, and it died at −4.
//
// The bot's own attack has read these rows since #6723
// (attack_tokens.go), and a removal pick's and a one-draw kill's read of
// an opponent's swing add attackTokensOf. The race (raceCrack,
// raceCrackOthers) and attrition's own check (attrition.go) did not:
// they took Adeline at 1 and no Human. Nor did keep-home's crack-back
// (crackTheirs, crack_back.go), so with the race refused the wide swing
// still sent Tiamat with no home cost. Now, behind
// Config.CrackBackTeamGrowth, all of them add the tokens aimed at the
// bot as 1/1 attackers, and the race and attrition also grow each
// PowerCountsCreatures attacker by every token the rows make, one per
// live opponent of the seat (the bot included); keep-home does not
// (withAttackTokensOnly says why). The 1/1 and the count err low, as
// attack_tokens.go says: the rows declare how many tokens, not how big,
// and creatures the seat casts before it attacks are not counted.

// withAttackTokens is theirs, seat's attackers at the bot on its next
// turn, with its "whenever you attack" creature tokens aimed at the bot
// added and its PowerCountsCreatures attackers grown by all the tokens
// those rows make. A row on a permanent in gone is not there to fire,
// and with no attacker the rows do not fire at all. theirs itself when
// nothing changes; the view is not touched.
func (st *state) withAttackTokens(seat string, theirs []*protocol.CardView, gone ...map[string]bool) []*protocol.CardView {
	return st.attackTokensInto(seat, theirs, true, gone...)
}

// withAttackTokensOnly is withAttackTokens without the growth: the tokens
// aimed at the bot alone. Keep-home's crack-back (crackTheirs) reads it.
// That read is an expected cost weighed against an attack's value, with
// every opponent swinging everything at the bot together
// (crack_seat_spread.go), and the growth there flipped a judged window
// (judged-d2b2ab61-871-s1: Shredder kept home from a 22-life seat it
// halves, with Adeline's 4 counted in a 13-point table swing at 17). The
// race and attrition read a bound the bot must stay under, and keep it.
func (st *state) withAttackTokensOnly(seat string, theirs []*protocol.CardView) []*protocol.CardView {
	return st.attackTokensInto(seat, theirs, false)
}

// attackTokensInto is withAttackTokens, growing the PowerCountsCreatures
// attackers only with grow.
func (st *state) attackTokensInto(seat string, theirs []*protocol.CardView, grow bool, gone ...map[string]bool) []*protocol.CardView {
	if !st.crackGrowth || len(theirs) == 0 || st.view == nil {
		return theirs
	}
	isGone := func(id string) bool {
		return slices.ContainsFunc(gone, func(m map[string]bool) bool { return m[id] })
	}
	var tokens []*protocol.CardView
	for _, t := range st.attackTokensOf(seat, st.me) {
		// attackTokensOf names each "attack-token:<source>:<row>:<k>".
		src, _, _ := strings.Cut(strings.TrimPrefix(t.InstanceID, "attack-token:"), ":")
		if !isGone(src) {
			tokens = append(tokens, t)
		}
	}
	if len(tokens) == 0 {
		return theirs
	}
	if !grow {
		return append(slices.Clone(theirs), tokens...)
	}
	// Each row makes its tokens once for each opponent of seat, the bot
	// among them.
	made := len(tokens) * st.seatsAgainst(seat)
	return append(slices.Clone(grownByAttackTokens(theirs, made)), tokens...)
}

// seatsAgainst is how many seats still in the game are opponents of
// seat, the bot included: not seat, not its teammate. (liveOpponentsOf,
// opposing_yield.go, counts st.evals, which leaves the bot out.)
func (st *state) seatsAgainst(seat string) int {
	n := 0
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if s.ID == seat || s.Eliminated || s.Life <= 0 || st.shareTeam(s.ID, seat) {
			continue
		}
		n++
	}
	return n
}
