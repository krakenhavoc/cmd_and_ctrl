package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_shock_life.go is Config.PainlessLandBeforeShock (#6765): of an
// untapped land and a shockland that buy the same play this turn, the one
// that costs no life goes first.
//
// slowLandOnOffer leaves a shockland out, since it can enter untapped, so
// a land that buys a play tied with it and the colour tie-break
// (landDropColourFit) decided. A shockland makes two colours and won. In
// judged-f2bf9f24-564-s2 a Forest and Overgrown Tomb each made the seventh
// mana for Omnath, Locus of Rage, and the bot played the Tomb, which costs
// 2 life to enter untapped. The Forest first casts Omnath for nothing, and
// the Tomb is the next turn's drop, tapped if that turn has mana to spare.
//
// The shockland keeps its place when its colours pay for more this turn,
// and when playing it tapped would cost the turn no more than the one mana
// a tapped land costs: on turn 1 with a Fog and a Spore Frog in hand,
// Temple Garden tapped now saves the 2 life later
// (judged-085b122c-46-s2).
//
// With Config.ShockTappedOnlyIfPromptTaps (#9462) that exception holds only
// while the pay-life prompt would then enter the shockland tapped
// (shockPromptPays, the prompt's own rule). It paid instead: the frog's one
// mana is spent this turn, so the Tomb cost 2 life for the Forest's mana.
// In seed 8710005 (seat 3, turn 7) Hallowed Fountain went down
// over an Island with six lands untapped and a hand of instants, the
// Island's one mana value was the exception, and the prompt paid 2 life
// for the mana the Island makes for free. A land whose coloured mana costs
// life each time (City of Brass, Mana Confluence) is not that free land, and
// keeps the old reading.

// shockBuysNoMore reports that a shockland is on offer beside land c, m's,
// that none on offer, entering untapped, lets this turn cast more mana
// value than c does, and that c adds more than one to it.
func (p *Policy) shockBuysNoMore(st *state, m legal.Move, c *protocol.CardView) bool {
	if !p.cfg.PainlessLandBeforeShock || st.seat == nil {
		return false
	}
	mm := p.landSpendModel(st)
	cards := p.spendCards(st, mm)
	mine, found := -1, false
	for _, other := range st.landChoices {
		if other.Kind != legal.KindLand || other.Source == m.Source {
			continue
		}
		shock := st.castSource(decode[castParams](other.Params).InstanceID)
		if shock == nil || p.landEntry(st, shock) != "pay_life" {
			continue
		}
		if mine < 0 {
			mine, _ = maxSpendSet(st.withUntappedLand(c).manaAvailable(mm), cards, 0, true)
			if none, _ := maxSpendSet(st.manaAvailable(mm), cards, 0, true); mine-none <= 1 &&
				!(p.cfg.ShockTappedOnlyIfPromptTaps && !p.colouredManaHurts(c) && p.shockPromptPays(st, shockLife)) {
				return false
			}
		}
		if with, _ := maxSpendSet(st.withUntappedLand(shock).manaAvailable(mm), cards, 0, true); with > mine {
			return false
		}
		found = true
	}
	return found
}

// shockLife is a shockland's entry price, the life the land drop reads
// the prompt at before the prompt names it.
const shockLife = 2

// shockPromptPays reports that entryPayLifeValue would pay life now, for
// a shockland played this decision: the same rule, read before the land
// is down.
func (p *Policy) shockPromptPays(st *state, life int) bool {
	v, _ := p.entryPayLifeAt(st, life)
	return v > 0
}
