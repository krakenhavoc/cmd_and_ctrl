package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_pick_gain.go is #6895's Config.PriceOwnPickGain: a trigger that
// helps one of the bot's own creatures goes where it adds the most.
//
// A pick_target among the bot's own creatures ("target creature you
// control") priced every candidate at the flat OwnPermanentTarget, so the
// first one listed won: Summon: Ixion's last +1/+1 counter went on Ixion
// itself as its final chapter resolved, Earthbender Ascension's counter
// and trample on a 24/24 trampling Mountain, Singer of Swift Rivers'
// shield counter on an animated Forest over the commander. With the
// switch each candidate is priced by what the effect adds to it, as a
// tiebreak below OwnPermanentTarget so ownership still decides first:
//
//   - nothing on a Saga creature whose last chapter has been reached: it
//     is sacrificed when the chapter resolves (CR 704.5s);
//   - nothing for a keyword grant it already has;
//   - nothing for growth on a creature whose power already kills every
//     opponent it connects with;
//   - a shield, indestructible, hexproof or regeneration is worth what
//     losing the creature costs (sacrificeLoss), the commander's recast
//     included;
//   - otherwise the creature's body, as beneficial_pick.go's tiebreak.
//
// The same gain replaces beneficial_pick.go's tiebreak for a clause the
// engine declares Beneficial. A clause whose wording moves, kills or
// fights with the pick (return, exile, sacrifice, destroy, damage, fight,
// tap) is left to the price it had.

// ownPickText is the wording the prompt carries about what the trigger
// does: its reason and its shared target key (which names the row), or
// without a key the label of its source's only targeting triggered row.
// Lower case.
func (st *state) ownPickText(ch *protocol.PendingChoiceView) string {
	if ch == nil {
		return ""
	}
	parts := []string{ch.Reason, ch.SharedTargetKey}
	// The shared key names the row; without one, the source's only
	// targeting triggered row is the one asking.
	if src := st.bf[ch.Source]; src != nil && ch.SharedTargetKey == "" {
		var only string
		n := 0
		for i := range src.AbilityRows {
			r := &src.AbilityRows[i]
			if r.Kind == "triggered" && strings.Contains(strings.ToLower(r.Label), "target") {
				only = r.Label
				n++
			}
		}
		if n == 1 {
			parts = append(parts, only)
		}
	}
	return strings.ToLower(strings.Join(parts, " "))
}

// ownPickMovesOrHurts reports wording that does something other than
// help the pick, so the gain is not read into it.
func ownPickMovesOrHurts(text string) bool {
	for _, w := range []string{"return", "exile", "sacrifice", "destroy", "damage", "fight", "tap ", "untap", "copy", "phase"} {
		if strings.Contains(text, w) {
			return true
		}
	}
	return false
}

// ownPickAllMine reports whether every candidate the prompt offers is a
// creature the bot controls.
func (st *state) ownPickAllMine(ch *protocol.PendingChoiceView) bool {
	if ch == nil || ch.PickTarget == nil || len(ch.PickTarget.Cards) == 0 || len(ch.PickTarget.Players) > 0 {
		return false
	}
	for _, id := range ch.PickTarget.Cards {
		c := st.bf[id]
		if c == nil || c.Controller != st.me || !isCreature(c) {
			return false
		}
	}
	return true
}

var protectWords = []string{"shield counter", "indestructible", "hexproof", "regenerat", "protection from"}

var grantKeywords = []string{"flying", "trample", "lifelink", "deathtouch", "vigilance", "haste", "first strike", "double strike", "menace", "reach", "indestructible", "hexproof"}

// ownPickGain is what the helping effect described by text adds to the
// bot's own creature c, before scaling to a tiebreak.
func (st *state) ownPickGain(cfg Config, c *protocol.CardView, text string) float64 {
	if c == nil || !isCreature(c) {
		return 0
	}
	if sagaLeaving(c) {
		return 0
	}
	// #8192 (death_grant_pick.go): a payoff its death cashes.
	if g, ok := st.deathGrantGain(cfg, c, text); ok {
		return g
	}
	body := *c
	body.Tapped, body.SummoningSick = false, false
	grows := strings.Contains(text, "+1/+1") || strings.Contains(text, "counter") || strings.Contains(text, "gets +")
	var g float64
	protects := false
	for _, w := range protectWords {
		if strings.Contains(text, w) {
			protects = true
			break
		}
	}
	if protects {
		has := false
		for _, kw := range []string{"indestructible", "hexproof"} {
			if strings.Contains(text, kw) && hasKeyword(c, kw) {
				has = true
			}
		}
		if !has || strings.Contains(text, "shield counter") {
			g = st.sacrificeLoss(cfg, c)
		}
	}
	// A grant of keywords alone, every one of which it already has.
	if named, had := keywordsNamed(text, c); named > 0 && named == had && !grows && !protects {
		return 0
	}
	if !protects || grows {
		if !st.powerAlreadyLethal(c) {
			g = max(g, st.w.CreatureValue(&body))
		}
	}
	return g
}

// keywordsNamed counts the keywords text grants and how many of them c
// already has.
func keywordsNamed(text string, c *protocol.CardView) (named, had int) {
	for _, kw := range grantKeywords {
		if strings.Contains(text, "gains "+kw) || strings.Contains(text, "gain "+kw) || strings.Contains(text, "and "+kw) {
			named++
			if hasKeyword(c, kw) {
				had++
			}
		}
	}
	return named, had
}

// powerAlreadyLethal reports whether c's power already meets the life of
// every living opponent: one more point does nothing when it connects.
func (st *state) powerAlreadyLethal(c *protocol.CardView) bool {
	if len(st.opps) == 0 || c.Power <= 0 {
		return false
	}
	for _, o := range st.opps {
		if o == nil {
			continue
		}
		if c.Power < o.Life {
			return false
		}
	}
	return true
}

// sagaLeaving reports a Saga creature whose lore counters have reached
// its final chapter: it is sacrificed once that chapter resolves (CR
// 704.5s), so nothing put on it lasts.
func sagaLeaving(c *protocol.CardView) bool {
	last := sagaFinalChapter(c)
	return last > 0 && c.Counters["lore"] >= last
}

// sagaFinalChapter is a Saga's final chapter number, read from its
// triggered rows' chapter numerals ("I, II: ..."); 0 for a card that is
// not a Saga or shows no chapter row.
func sagaFinalChapter(c *protocol.CardView) int {
	if c == nil || !strings.Contains(c.TypeLine, "Saga") {
		return 0
	}
	last := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" {
			continue
		}
		head, _, ok := strings.Cut(r.Label, ":")
		if !ok {
			continue
		}
		for _, f := range strings.Split(head, ",") {
			if n := romanChapter(strings.TrimSpace(f)); n > last {
				last = n
			}
		}
	}
	return last
}

// romanChapter reads a chapter numeral, I to X; 0 when s is not one.
func romanChapter(s string) int {
	switch s {
	case "I":
		return 1
	case "II":
		return 2
	case "III":
		return 3
	case "IV":
		return 4
	case "V":
		return 5
	case "VI":
		return 6
	case "VII":
		return 7
	case "VIII":
		return 8
	case "IX":
		return 9
	case "X":
		return 10
	}
	return 0
}

// ownPickTie scales a gain to the tiebreak beneficialPickValue uses:
// at most half of OwnPermanentTarget.
func ownPickTie(cfg Config, gain float64) float64 {
	return min(gain, 10) * cfg.OwnPermanentTarget / 20
}

// ownPickValue prices a pick among the bot's own creatures by what the
// effect adds to each (#6895). ok is false when the prompt is not one.
func (p *Policy) ownPickValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.PriceOwnPickGain || ch == nil || ch.PickTarget == nil || ch.PickTarget.Harmful {
		return 0, false
	}
	if !st.ownPickAllMine(ch) {
		return 0, false
	}
	text := st.ownPickText(ch)
	if ownPickMovesOrHurts(text) {
		return 0, false
	}
	repeats := p.beneficialRepeats(st, ch.Source)
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind != "card" || c == nil {
			continue
		}
		if repeats[t.ID] >= beneficialRepeatLimit {
			v += p.cfg.OwnPermanentTarget / 4
			continue
		}
		v += p.cfg.OwnPermanentTarget + ownPickTie(p.cfg, st.ownPickGain(p.cfg, c, text))
	}
	return v, true
}
