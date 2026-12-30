package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// copy_land.go is Config.PriceCopiedLand (#7260): which land a Copy Land
// or a Vesuva enters as.
//
// copyTargetValue prices every untapped land at ManaSource, so the first
// land offered was copied: a fifth Forest over the blue source the hand's
// Arcane Denial needed (seed 250201, m3c-tricky-terrain, turn 7).
//
// With the switch on, a prompt that offers only lands prices each as the
// bot's own land:
//
//   - ManaSource, and ManaSource more for each mana past the first it makes
//     a turn. A Tron piece makes what the bot's own pieces would let it
//     make, plus what it adds to them (tronExtra). A row whose condition is
//     not met, and a bounce land, which costs a land drop, count as one;
//   - the colours it makes, by searchColorFit's reading of the hand, the
//     commander and the sources the bot has;
//   - copyLandRowShare of its ability rows (Rogue's Passage), leaving out
//     the ones that are a drawback ("Enters tapped.", City of Brass's
//     damage). The share is small so that a row does not beat the first
//     source of a colour the hand needs.
//
// A copy takes no counters and no animation (CR 707.2), so a land that is
// a creature now is still priced as a land. A legendary land the bot
// already controls keeps copyTargetValue's price.

// copyLandRowShare is the part of a row's board price a copied land's row
// counts: a triggered row is then 0.12, against 0.30 for the first source
// of a needed colour and 0.15 for the second.
const copyLandRowShare = 0.2

// copyLandDrawbacks are the label fragments of a land row that costs its
// controller something. An activated row is never one: it is optional.
var copyLandDrawbacks = []string{"enters tapped", "damage to you", "you lose", "return a land you control", "sacrifice"}

// tronRow reads a Tron land's mana row: what it makes with the two other
// pieces, and which they are. Its output is computed, so the row carries no
// `produced`.
var tronRow = regexp.MustCompile(`^Add \{C\}, or ((?:\{C\})+) with an Urza's (\S+) and an Urza's (\S+)$`)

// tronPieces are the land types Tron counts, as a type line spells them.
var tronPieces = []string{"mine", "power-plant", "tower"}

// copyLandValue scores one answer to a copy_target prompt that offers only
// lands. False when the switch is off or copyTargetValue should answer.
func (p *Policy) copyLandValue(st *state, ch *protocol.PendingChoiceView, ids []string, lookup func(string) *protocol.CardView) (float64, string, bool) {
	if !p.cfg.PriceCopiedLand || ch == nil || len(ch.Options) == 0 || len(ids) == 0 {
		return 0, "", false
	}
	for i := range ch.Options {
		if !isLand(&ch.Options[i]) {
			return 0, "", false
		}
	}
	c := lookup(ids[0])
	if b := st.bf[ids[0]]; b != nil {
		// The prompt's own option may not carry the ability rows.
		c = b
	}
	if c == nil || st.legendaryIControl(c) {
		return 0, "", false
	}
	v := st.w.ManaSource * float64(1+st.copiedLandExtraMana(c))
	v += st.searchColorFit(p.cfg, c)
	useful := protocol.CardView{Unimplemented: c.Unimplemented}
	for _, r := range c.AbilityRows {
		if !landRowDrawback(&r) {
			useful.AbilityRows = append(useful.AbilityRows, r)
		}
	}
	v += copyLandRowShare * st.w.rowUtility(&useful)
	return v, "copy: the land worth most to the bot", true
}

// landRowDrawback reports whether a land's row costs its controller.
func landRowDrawback(r *protocol.AbilityRowView) bool {
	if r.Kind == "activated" {
		return false
	}
	label := strings.ToLower(r.Label)
	for _, d := range copyLandDrawbacks {
		if strings.Contains(label, d) {
			return true
		}
	}
	return false
}

// copiedLandExtraMana is the mana a turn a copy of land c adds past the
// first.
func (st *state) copiedLandExtraMana(c *protocol.CardView) int {
	if n, ok := st.tronExtra(c); ok {
		return n
	}
	if c.Purpose != nil && c.Purpose.ReturnsLandOnEntry {
		return 0
	}
	for i := range c.ManaAbilities {
		if c.ManaAbilities[i].ConditionUnmet {
			return 0
		}
	}
	return max(repeatableMana(c)-1, 0)
}

// tronExtra is copiedLandExtraMana for a Tron land, false for any other:
// what it makes past the first mana beside the bot's own lands, plus what
// it adds to the pieces the bot has when it completes the set.
func (st *state) tronExtra(c *protocol.CardView) (int, bool) {
	full, needs := tronOutput(c)
	if full == 0 {
		return 0, false
	}
	have := map[string]bool{}
	for _, b := range st.bfCards() {
		if b.Controller != st.me {
			continue
		}
		for _, t := range tronPieces {
			have[t] = have[t] || hasSubtypeWord(b, t)
		}
	}
	after := map[string]bool{}
	for _, t := range tronPieces {
		after[t] = have[t] || t != needs[0] && t != needs[1]
	}
	extra := 0
	if after[needs[0]] && after[needs[1]] {
		extra = full - 1
	}
	for _, b := range st.bfCards() {
		if b.Controller != st.me {
			continue
		}
		n, bn := tronOutput(b)
		if n > 0 && after[bn[0]] && after[bn[1]] && !(have[bn[0]] && have[bn[1]]) {
			extra += n - 1
		}
	}
	return extra, true
}

// tronOutput is what a Tron land makes with the other two pieces, and the
// two land types it needs. Zero for any other card.
func tronOutput(c *protocol.CardView) (int, [2]string) {
	for i := range c.ManaAbilities {
		if m := tronRow.FindStringSubmatch(c.ManaAbilities[i].Label); m != nil {
			return manaAmount(m[1]), [2]string{strings.ToLower(m[2]), strings.ToLower(m[3])}
		}
	}
	return 0, [2]string{}
}
