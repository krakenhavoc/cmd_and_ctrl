package heuristic

import (
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// dice_ignore.go is Config.PriceDiceIgnore (#8112, data87): "choose one of
// those rolls to ignore" (game/dice_roll.go's askDiceIgnoreLocked), the
// question Probability Flux puts to every roller until its controller's
// next turn, Ichor Elixir and Squid Fire Knight's sticker to theirs. No
// reader priced it: every answer was "unrecognised choice" at 0, so the
// bot always ignored die 1. In seed 8087200's round 4, under Probability
// Flux on City of the Daleks, heuristic2 rolled a chaos and a blank and
// ignored the chaos, which would have made three hasty 3/3 menace Daleks.
//
// With the switch on, the roller ignores the worst roll. A numbered die's
// worst is its lowest. On the planar die a chaos is the one face worth
// keeping: a plane's chaos ability is its controller's own trigger. The
// bot does not price planes, so a blank and a planeswalk are equal, and
// between them the enumerator's first answer stands, as before.
//
// Only the roller's own question is read: the question names who rolled,
// and a prompt about another player's dice keeps today's answer.

const (
	// diceIgnoreQuestion is the engine's question, after the roller's name
	// ("<label> — <roller> rolled 2 planar dice. Choose ...").
	diceIgnoreQuestion = "Choose one of those rolls to ignore."
	// diceIgnorePrefix and diceIgnoreSuffix bracket a roll in its answer's
	// label ("Ignore the chaos (die 1)", "Ignore the 17 (die 2)").
	diceIgnorePrefix = "Ignore the "
	diceIgnoreSuffix = " (die "
	planarDiceWords  = " planar dice."
)

// diceIgnoreValue prices ignoring the roll answer *index names. ok is false
// with the switch off, for any other prompt, and for someone else's roll.
func (st *state) diceIgnoreValue(cfg Config, ch *protocol.PendingChoiceView, index *int) (float64, string, bool) {
	if !cfg.PriceDiceIgnore || ch == nil || index == nil || ch.Chooser != st.me {
		return 0, "", false
	}
	if *index < 0 || *index >= len(ch.PickOptions) || !strings.HasSuffix(ch.Reason, diceIgnoreQuestion) {
		return 0, "", false
	}
	if !st.namesMyRoll(ch.Reason) {
		return 0, "", false
	}
	planar := strings.Contains(ch.Reason, planarDiceWords)
	keeps := make([]float64, len(ch.PickOptions))
	best := -1.0
	chaosKeep := 1.0
	if planar && cfg.PriceChaosRows && st.chaosHurts(cfg) {
		// #8337 (chaos_price.go): a chaos that costs the bot is the roll
		// to ignore first.
		chaosKeep = -1
	}
	for i, o := range ch.PickOptions {
		k, ok := diceKeepValue(o.Label, planar, chaosKeep)
		if !ok {
			return 0, "", false
		}
		keeps[i] = k
		best = max(best, k)
	}
	face, _ := diceIgnoredRoll(ch.PickOptions[*index].Label)
	return best - keeps[*index], "dice: ignore the " + face, true
}

// namesMyRoll reports whether the dice question says the bot rolled.
func (st *state) namesMyRoll(question string) bool {
	for _, s := range st.view.Seats {
		if s.ID == st.me && s.Name != "" {
			return strings.Contains(question, " — "+s.Name+" rolled ")
		}
	}
	return false
}

// diceKeepValue is what keeping the roll an answer names is worth to the
// roller: a numbered die's result, and on the planar die 1 for a chaos and
// 0 for a blank or a planeswalk.
//
// chaosKeep is what a chaos is worth: 1, or -1 when Config.PriceChaosRows
// reads the face-up planes' chaos as a cost (#8337).
func diceKeepValue(label string, planar bool, chaosKeep float64) (float64, bool) {
	roll, ok := diceIgnoredRoll(label)
	if !ok {
		return 0, false
	}
	if planar {
		if roll == "chaos" {
			return chaosKeep, true
		}
		return 0, true
	}
	n, err := strconv.Atoi(roll)
	if err != nil {
		return 0, false
	}
	return float64(n), true
}

// diceIgnoredRoll is the roll an answer's label ignores.
func diceIgnoredRoll(label string) (string, bool) {
	if !strings.HasPrefix(label, diceIgnorePrefix) {
		return "", false
	}
	rest := strings.TrimPrefix(label, diceIgnorePrefix)
	end := strings.LastIndex(rest, diceIgnoreSuffix)
	if end <= 0 {
		return "", false
	}
	return rest[:end], true
}
