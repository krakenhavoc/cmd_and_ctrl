package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hideaway_pick.go is Config.PriceHideawayPicks (#7147): which of the
// looked-at cards a hideaway exiles face down (CR 702.75a).
//
// The hidden card is not a card drawn. It is a card the permanent's
// second ability later PLAYS without paying its mana cost (Evercoat
// Ursine on combat damage, Windbrisk Heights on its condition), and the
// rest go to the bottom. The prompt declares no destination, so it fell
// to valueTakenFromLibrary's tutor price (searchValue), which prices a
// land by the mana sources the bot is short of. #3615's judged20 found
// Evercoat Ursine hiding a Mountain over Kalonian Hydra, and Woe Strider
// or Mycoloth over Rolling Hamsphere; judged19 found it hiding a Forest.
//
// With the switch on, each candidate is priced as the free play it will
// be: a nonland card at what it resolves into (resolvedValueFor, as a
// free cast is in free_play_pick.go) plus SpellPerMana for each mana the
// free play saves, so the dearest good spell is hidden and a cheap one
// stays castable from a later draw. A land is a free land play at most,
// worth the take floor. Off, the arena's `heuristic-hideawaysearch`,
// the pick keeps the tutor price.
//
// The wire carries no purpose for this prompt, so the question's
// wording is the signal, as manifestDreadReason is for manifest dread.
// The aiseat hideaway test fails if effects.Hideaway's wording drifts.
// Vivien, Champion of the Wilds asks the same question, but her card is
// only cast if it is a creature and is paid for, so she is left out.
// A heist ("— heist: exile one of them face down") looks at an
// opponent's library and is not matched.

// HideawayQuestionSuffix ends effects.Hideaway's question. It is exported
// only so the aiseat test that drives a real hideaway can pin it.
const HideawayQuestionSuffix = " — exile one of them face down"

// vivienQuestionPrefix opens Vivien, Champion of the Wilds' question.
const vivienQuestionPrefix = "Vivien, Champion of the Wilds"

// isHideawayPick reports whether ch is a hideaway's face-down exile over
// the bot's own library.
func (st *state) isHideawayPick(ch *protocol.PendingChoiceView) bool {
	if ch == nil || ch.Kind != "choose_cards" || len(ch.Options) == 0 || st.seat == nil {
		return false
	}
	if !strings.HasSuffix(ch.Reason, HideawayQuestionSuffix) || strings.HasPrefix(ch.Reason, vivienQuestionPrefix) {
		return false
	}
	inLibrary := make(map[string]bool, len(st.seat.Library.Cards))
	for i := range st.seat.Library.Cards {
		inLibrary[st.seat.Library.Cards[i].InstanceID] = true
	}
	for i := range ch.Options {
		if !inLibrary[ch.Options[i].InstanceID] {
			return false
		}
	}
	return true
}

// hideawayLandShare keeps the colour fit of a hidden land a tie-break
// between lands: at most 0.02, under any spell worth hiding.
const hideawayLandShare = 0.1

// valueHideawayPick scores one answer to a hideaway's pick by what the
// named card is worth played for free later. The second return is false
// when the rule has no opinion: the Config is off, or the prompt is not
// a hideaway over the bot's own library.
func (p *Policy) valueHideawayPick(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.PriceHideawayPicks || !st.isHideawayPick(ch) {
		return 0, false
	}
	opts := make(map[string]*protocol.CardView, len(ch.Options))
	for i := range ch.Options {
		opts[ch.Options[i].InstanceID] = &ch.Options[i]
	}
	var v float64
	for _, id := range named {
		c := opts[id]
		if c == nil {
			continue
		}
		v += libraryTakeFloor
		if isLand(c) {
			if p.cfg.PriceLandWorth {
				// #7612: the land it will play, by its colours.
				v += hideawayLandShare * p.landDropColourFit(st, c)
			}
			continue
		}
		v += p.resolvedValueFor(st, c, 0, cardPurpose(c), false, false)
		v += p.cfg.SpellPerMana * float64(manaValue(c.ManaCost, 0))
	}
	return v, true
}
