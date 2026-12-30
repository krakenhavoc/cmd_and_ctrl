package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// entered_counters.go is #6715's Config.PriceEnteredCounters.
//
// Oran-Rief, the Vastwood's "{T}: Put a +1/+1 counter on each green
// creature that entered this turn." declares only that it answers with a
// pump, so it was priced at the flat ActivateBase (0.50) whatever had
// entered. In judged-1a511956-1086-s3 no creature had entered that turn,
// and the bot tapped the land for nothing rather than go to combat with
// Beast Within's mana up.
//
// With the switch on, an activated row of the bot's own whose label puts
// a +1/+1 counter on each creature (or each creature of one colour, or
// each creature you control) that entered this turn is priced by the
// counters it puts, as teamCountersPutValue prices Leyline of
// Abundance's: one per such creature of the bot's, times its counter
// doublers, at a creature's Power and Toughness weights, less the same
// for an opponent's creature when the label does not say "you control".
// The view carries no "entered this turn" bit, so a summoning-sick
// creature stands for one: a creature that came under the bot's control
// since its turn began is sick, and on its own turn that is one that
// entered. With nothing to count it is worth less than passing.

// enteredCountersLabel matches the label of a row that puts a +1/+1
// counter on each creature that entered this turn: the colour word, and
// whether only the controller's creatures count.
var enteredCountersLabel = regexp.MustCompile(`put a \+1/\+1 counter on each (white |blue |black |red |green )?creature (you control )?that entered this turn`)

// enteredCountersValue prices such a row of the bot's own, and whether
// row is one.
func (p *Policy) enteredCountersValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) (float64, bool) {
	if !p.cfg.PriceEnteredCounters || src == nil || row == nil || src.Controller != st.me {
		return 0, false
	}
	m := enteredCountersLabel.FindStringSubmatch(strings.ToLower(row.Label))
	if m == nil {
		return 0, false
	}
	color := colorLetter(strings.TrimSpace(m[1]))
	onlyMine := m[2] != ""
	mine, theirs := 0, 0
	for _, b := range st.bfCards() {
		if !isCreature(b) || !b.SummoningSick || b.CantHaveCounters || (color != "" && !hasColor(b, color)) {
			continue
		}
		switch {
		case b.Controller == st.me:
			mine++
		case !onlyMine:
			theirs++
		}
	}
	if mine == 0 && theirs == 0 {
		return idleCounterDoubling, true
	}
	pt := st.w.Power + st.w.Toughness
	return float64(mine*st.counterMultiplier())*pt - float64(theirs)*pt, true
}

// colorLetter is the wire letter of a colour word, "" for none.
func colorLetter(word string) string {
	switch word {
	case "white":
		return "W"
	case "blue":
		return "U"
	case "black":
		return "B"
	case "red":
		return "R"
	case "green":
		return "G"
	}
	return ""
}
