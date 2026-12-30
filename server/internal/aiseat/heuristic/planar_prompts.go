package heuristic

import (
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// planar_prompts.go is #8336: the planar prompts that reached no reader.
// bot139's 24 Planechase games saw every answer to them score the same,
// so the enumerator's first was taken whatever the board. Each is read
// off its options' labels or its question, as food_treasure.go and
// redirect_choices.go read theirs, since the wire carries nothing else
// about them:
//
//   - Config.PriceBlackMarketModes: High and Dry Black Market's "up to
//     five ♦ worth of modes" (a Treasure ♦, a card ♦♦, a 3/2 Shapeshifter
//     ♦♦♦). The first option, "1 card drawn, 1 Shapeshifter", won every
//     time. Each option is priced by what it makes: a card at the Hand
//     weight, a Shapeshifter as the board prices a 3/2 changeling token
//     (tokenBodyValue), and a Treasure at a mana source's worth for each
//     mana the hand is short of its dearest card and a quarter of that
//     past it, since a Treasure is spent once.
//   - Config.PriceTwoStreamsChoice: Two Streams Facility's "green anchor
//     or red waterfall". Green anchor always won. The anchor's extra land
//     drop is worth a mana source for each land in hand past the turn's
//     first drop (at most two), and the waterfall's +2/+0 and haste is
//     worth twoStreamsPowerShare of two power for each creature of the
//     bot's that can attack.
//   - Config.PriceCircusReturns: Circus of the Sun's "return any of those
//     creatures to your hand and draw cards equal to each one's power".
//     Every answer scored 0.5, so nothing was returned. Each named
//     creature is priced as #7952's own return is (ownReturnGain), for
//     the cards its power draws.
//
// Ketria's "a vigilance, menace, or trample counter" is priced by #7834's
// Config.PriceKeywordCounters, now that effects.PutChosenCounterOn marks
// its options' keyword (Grants) when every option is a keyword counter.
//
// Left unpriced, with the reason:
//
//   - The Pit's "create your choice of token": the first option is the
//     3/3 flying Angel, and the 6/6 Demon's upkeep "sacrifice another
//     creature; if you can't, 6 damage to you" costs a creature or 6 life
//     a turn, more than its extra power is worth on nearly every board.
//   - Interplanar Tunnel's "choose the plane to put on top": the heuristic
//     has no price for a plane (what its statics and chaos do for the bot
//     is #8337's open question), so it cannot rank them.
//
// Off (the baseline and the arena's `heuristic-without:<field>`), each
// prompt keeps the enumerator's first answer.

const (
	// blackMarketQuestion opens High and Dry Black Market's question.
	blackMarketQuestion = "High and Dry Black Market"
	// twoStreamsAnchor and twoStreamsWaterfall are Two Streams
	// Facility's option labels.
	twoStreamsAnchor    = "Green anchor"
	twoStreamsWaterfall = "Red waterfall"
	// circusReturnQuestion ends Circus of the Sun's return question.
	circusReturnQuestion = "draw cards equal to each one's power"
	// twoStreamsPowerShare is the share of +2/+0's board price an
	// attacker's lasting +2/+0 and haste is credited: it is attack, not
	// a bigger body.
	twoStreamsPowerShare = 0.5
	// spareTreasureShare is the share of a mana source a Treasure past the
	// hand's need is worth.
	spareTreasureShare = 0.25
)

// blackMarketMix is one Black Market option: how many of each mode.
type blackMarketMix struct{ treasures, cards, shapeshifters int }

// parseBlackMarketLabel reads an option's label ("2 Treasures, 1 card
// drawn", "Nothing"). ok is false for any other label.
func parseBlackMarketLabel(label string) (blackMarketMix, bool) {
	var m blackMarketMix
	if label == "Nothing" {
		return m, true
	}
	for _, part := range strings.Split(label, ", ") {
		num, rest, found := strings.Cut(part, " ")
		n, err := strconv.Atoi(num)
		if !found || err != nil || n <= 0 {
			return m, false
		}
		switch rest {
		case "Treasure", "Treasures":
			m.treasures += n
		case "card drawn", "cards drawn":
			m.cards += n
		case "Shapeshifter", "Shapeshifters":
			m.shapeshifters += n
		default:
			return m, false
		}
	}
	return m, true
}

// planarPromptValue prices an option pick of #8336's Black Market or Two
// Streams Facility. ok is false for any other prompt, or with the
// prompt's switch off.
func (p *Policy) planarPromptValue(st *state, ch *protocol.PendingChoiceView, index *int) (float64, string, bool) {
	if ch == nil || index == nil || *index < 0 || *index >= len(ch.PickOptions) {
		return 0, "", false
	}
	if p.cfg.PriceBlackMarketModes && strings.HasPrefix(ch.Reason, blackMarketQuestion) {
		if v, ok := p.blackMarketValue(st, ch, *index); ok {
			return v, "Black Market: " + ch.PickOptions[*index].Label, true
		}
	}
	if p.cfg.PriceTwoStreamsChoice && len(ch.PickOptions) == 2 &&
		ch.PickOptions[0].Label == twoStreamsAnchor && ch.PickOptions[1].Label == twoStreamsWaterfall {
		if *index == 0 {
			return st.twoStreamsAnchorValue(), "Two Streams: green anchor, an extra land drop", true
		}
		return st.twoStreamsWaterfallValue(), "Two Streams: red waterfall, +2/+0 and haste", true
	}
	return 0, "", false
}

// blackMarketValue is what option i makes for the bot. ok is false when
// any option's label is not one of Black Market's.
func (p *Policy) blackMarketValue(st *state, ch *protocol.PendingChoiceView, i int) (float64, bool) {
	var mix blackMarketMix
	for j, o := range ch.PickOptions {
		m, ok := parseBlackMarketLabel(o.Label)
		if !ok {
			return 0, false
		}
		if j == i {
			mix = m
		}
	}
	need := st.handManaNeed(p.cfg)
	treasures := float64(min(mix.treasures, need)) + spareTreasureShare*float64(max(mix.treasures-need, 0))
	shape := st.tokenBodyValue(p.cfg, declaredTokenBody(3, 2, "changeling"))
	return treasures*st.w.ManaSource + float64(mix.cards)*st.w.Hand + float64(mix.shapeshifters)*shape, true
}

// handManaNeed is how many mana the bot is short of casting the dearest
// nonland card in its hand or command zone.
func (st *state) handManaNeed(cfg Config) int {
	sources, need := st.manaSources(), 0
	for _, c := range st.mine {
		if c == nil || isType(c, "land") {
			continue
		}
		need = max(need, st.manaShort(cfg, c, sources, ""))
	}
	return need
}

// twoStreamsAnchorValue is the extra land drop: a mana source for each
// land in hand past the turn's own drop, at most two.
func (st *state) twoStreamsAnchorValue() float64 {
	lands := 0
	for _, c := range st.mine {
		if c != nil && isType(c, "land") {
			lands++
		}
	}
	return st.w.ManaSource * float64(min(max(lands-1, 0), 2))
}

// twoStreamsWaterfallValue is +2/+0 and haste on the bot's creatures that
// can attack.
func (st *state) twoStreamsWaterfallValue() float64 {
	n := 0
	for _, c := range st.bfCards() {
		if c == nil || c.Controller != st.me || !isCreature(c) ||
			hasKeyword(c, "defender") || hasRestriction(c, "cant_attack") {
			continue
		}
		n++
	}
	return twoStreamsPowerShare * 2 * st.w.Power * float64(n)
}

// circusReturnValue prices Circus of the Sun's return: each named creature
// at ownReturnGain for the cards its power draws. ok is false for any other
// prompt, or with Config.PriceCircusReturns off.
func (p *Policy) circusReturnValue(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.PriceCircusReturns || ch == nil || !strings.HasSuffix(ch.Reason, circusReturnQuestion) {
		return 0, false
	}
	v := 0.0
	for _, id := range named {
		if c := st.bf[id]; c != nil {
			v += p.ownReturnGain(st, c, max(c.Power, 0))
		}
	}
	return v, true
}
