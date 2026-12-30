package heuristic

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opponent_gifts.go is #7148's Config.PriceOpponentGifts: a "target
// opponent" pick that hands that opponent something is priced as the gift
// it is. Without a declared target entry it was priced as harm
// (targetsValue), which points it at the seat the bot fears most:
//
//   - Ms. Bumbleflower's "target opponent draws a card" went to the clear
//     leader over a seat with one Blood Artist (judged-c2908436-1131-s2),
//     and to the player attacking the bot at 2 life, on that player's own
//     turn, while the bot's Tataru Taru makes a Treasure when an opponent
//     draws outside their turn (judged-e0205111-1501-s0);
//   - Generous Plunderer's Treasure went to the clear threat, who had 8
//     cards in hand (judged-c0709acc-1450-s3).
//
// The gift is read from the trigger's label (cards drawn, tokens created,
// life gained) and priced by giftsValue, whose ScoreEval weighs the
// strongest opponent twice. Two things are added:
//
//   - a card handed to the player whose turn it is can be played at once,
//     so it costs giftOnTheirTurn more of a card;
//   - a card an opponent draws outside their own turn is worth a token to
//     a bot with Scions' Secretary (Tataru Taru).
//
// A label that also takes something from the opponent (a discard, a loss
// of life) is no gift and keeps its price. Off, as the arena's
// `heuristic-giftatthreat`, so do they all.

// giftOnTheirTurn is the share of a card's worth added to the price of
// one given to the player whose turn it is.
const giftOnTheirTurn = 0.5

var (
	giftDrawRe  = regexp.MustCompile(`target opponent (?:may )?draws? (a|an|one|two|three|four|five|\d+) (?:additional )?cards?\b`)
	giftTokenRe = regexp.MustCompile(`target opponent (?:draws? [a-z]+ cards? and )?creates? (a|an|one|two|three|four|five|\d+) [^.;]*?\b(?:creature|treasure|clue|food|gold|map|powerstone) tokens?\b`)
	giftLifeRe  = regexp.MustCompile(`target opponent gains (\d+) life`)
	// giftTakesRe is a label that takes something from someone as well.
	giftTakesRe = regexp.MustCompile(`\b(?:lose|loses|discards?|damage|sacrifices?|mills?|skips?|exiles?|destroys?)\b`)
)

func giftCount(w string) int {
	if n, ok := millPickWords[w]; ok {
		return n
	}
	if w == "an" {
		return 1
	}
	n, _ := strconv.Atoi(w)
	return n
}

// opponentGift reads what the trigger asking ch gives the opponent it
// targets, nil when it is no plain gift.
func opponentGift(ch *protocol.PendingChoiceView, src *protocol.CardView) *giftAmounts {
	label := outcomeLabel(ch, src)
	if label == "" {
		// A reflexive "When you do" names no row on the prompt. Generous
		// Plunderer's only target is the opponent its Treasure goes to; its
		// two rows make a Treasure and count the defender's artifacts.
		if hasTriggeredRow(src, "create a treasure") && hasTriggeredRow(src, "equal to their artifacts") {
			return &giftAmounts{tokens: 1}
		}
		return nil
	}
	if giftTakesRe.MatchString(label) {
		return nil
	}
	var g giftAmounts
	if m := giftDrawRe.FindStringSubmatch(label); m != nil {
		g.draws = giftCount(m[1])
	}
	if m := giftTokenRe.FindStringSubmatch(label); m != nil {
		g.tokens = giftCount(m[1])
	}
	if m := giftLifeRe.FindStringSubmatch(label); m != nil {
		g.lifeGain = giftCount(m[1])
	}
	if g == (giftAmounts{}) {
		return nil
	}
	return &g
}

func hasTriggeredRow(c *protocol.CardView, text string) bool {
	for i := range c.AbilityRows {
		if c.AbilityRows[i].Kind == "triggered" && strings.Contains(strings.ToLower(c.AbilityRows[i].Label), text) {
			return true
		}
	}
	return false
}

// opponentGiftValue prices a one-opponent pick of the bot's own trigger
// that gives the opponent something. ok is false for every other pick,
// and for a row that declares its target entries (trigger_targets.go).
func (p *Policy) opponentGiftValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.PriceOpponentGifts || ch == nil || ch.Kind != "pick_target" || len(targets) != 1 ||
		targets[0].Kind != "player" || targets[0].ID == st.me {
		return 0, false
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me || triggerRowTargets(src, ch.SharedTargetKey) != nil {
		return 0, false
	}
	g := opponentGift(ch, src)
	if g == nil {
		return 0, false
	}
	seat := targets[0].ID
	v := p.giftsValue(st, map[string]*giftAmounts{seat: g}, src)
	// #9157: a tie goes to the least threat (gift_to_player.go).
	v -= p.giftTieBreak(st, targets, func(targetRef) *protocol.TargetPurposeView {
		return &protocol.TargetPurposeView{Draws: g.draws, Tokens: g.tokens, LifeGain: g.lifeGain}
	})
	if g.draws > 0 {
		if st.isActive(seat) {
			v -= giftOnTheirTurn * st.w.Hand * float64(g.draws)
		} else if st.ownsScionsSecretary() {
			v += p.cfg.TokenWeight
		}
	}
	return v, true
}

// ownsScionsSecretary reports whether the bot has Tataru Taru's
// "Whenever an opponent draws a card, if it isn't that player's turn,
// create a tapped Treasure token" (its row's label names the ability).
func (st *state) ownsScionsSecretary() bool {
	for _, c := range st.bfCards() {
		if c.Controller == st.me && hasTriggeredRow(c, "scions' secretary") {
			return true
		}
	}
	return false
}
