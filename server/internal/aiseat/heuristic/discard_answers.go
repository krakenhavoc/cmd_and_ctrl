package heuristic

import (
	"math"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discard_answers.go is #7242's Config.DiscardKeepsAnswers. A card in hand is
// kept by its body or its mana value, so an answer was worth no more than
// a vanilla card of its size: the bot gave Mindlash Sliver its High Priest
// of Penance, whose trigger destroys a nonland permanent, and kept Elvish
// Healer, a 1/2 for three (judged-d085e272-341-s2).

// answerInHandKeep is what declaring the "remove" answer adds to a hand
// card's keep value. It is half a mana of a spell (DiscardSpellPerMana):
// enough to settle a near tie for the answer, not to keep a cheap one over
// a real threat.
const answerInHandKeep = 0.5

// answerDiscardCost is answerInHandKeep for a hand card that declares it
// removes a permanent or counters a spell, discounted for the mana the bot
// is short of casting it as the rest of its keep value is, and 0 for any
// other. A spell the bot can never use is no answer.
func (st *state) answerDiscardCost(cfg Config, c *protocol.CardView) float64 {
	if !cfg.DiscardKeepsAnswers || c == nil || c.Purpose == nil || c.Purpose.Answers == nil ||
		!slices.Contains(*c.Purpose.Answers, "remove") ||
		cfg.DiscardSeesGraveyard && st.killsItsCaster(c) || st.deadInHand(cfg, c) || st.decksItsCaster(cfg, c) {
		return 0
	}
	short := st.manaShort(cfg, c, st.manaSources(), "")
	if short <= 0 {
		return answerInHandKeep
	}
	return answerInHandKeep * math.Pow(cfg.DistanceDiscount, float64(short))
}
