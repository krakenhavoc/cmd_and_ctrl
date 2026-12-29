package heuristic

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_loot.go is #7652: a loot that draws one more card for a land
// ("Discard a card, then draw a card. If a land card is discarded this
// way, draw an additional card", Lord Windgrace's +2).
//
// The land drop is priced far above the loot (+8 beside +1.4), so with
// eleven or more mana sources the bot played its last land and then had
// no land to throw, or nothing at all: one card where two were on offer
// (judged-21e40024-1483-s0). Two rules, each with its own switch:
//
//   - Config.CreditLandLoot: the discard prompt such a row asks credits a
//     land answer with the extra card, at Weights.Unknown, the price
//     rummage.go gives a card not seen yet.
//   - Config.LandLootBeforeDrop: in the bot's own main phase, when the
//     decision is a land drop, such a row that costs no mana goes first.
//     The land drop stays, for a land the loot draws.
//
// The second only fires when the land is worth more thrown than played:
// the bot's sources (with the other lands in hand) already reach
// RampWantCap, no spell in hand waits for the land's mana, no permanent
// of the bot's pays for a land entering, and the discard would in fact
// take a land, by the prices the prompt itself uses.
//
// No purpose field says "one more for a land", so the clause is read off
// the row's label, as edict_row.go reads "Each opponent sacrifices".

// landLootClause is the clause, lowercase, as the label prints it.
const landLootClause = "if a land card is discarded this way, draw an additional card"

// landLootRow reports whether row discards on resolution and draws one
// more card for a land.
func landLootRow(row *protocol.ActivatedAbilityView) bool {
	return row != nil && strings.Contains(strings.ToLower(row.Label), landLootClause)
}

// landLootCard is what the extra card is worth: nothing below the library
// clock's floor.
func (p *Policy) landLootCard(st *state) float64 {
	kept, decks := p.libraryDraws(st, 2)
	if decks {
		return 0
	}
	return st.w.Unknown * min(1, kept)
}

// landLootCredit is what an answer to the discard prompt ch adds when it
// names a land and the prompt's source has a landLootRow.
func (p *Policy) landLootCredit(st *state, ch *protocol.PendingChoiceView, named []string) float64 {
	if !p.cfg.CreditLandLoot || ch == nil || !strings.Contains(strings.ToLower(ch.Reason), "discard a card, then draw a card") {
		return 0
	}
	if p.cfg.DiscardSeesGains && p.discardRowDraws(st, ch, named) != 0 {
		// #7242: the row declares the extra card (discard_payoff.draws),
		// and discardGains has already counted it.
		return 0
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me {
		return 0
	}
	loots := false
	for i := range src.ActivatedAbilities {
		loots = loots || landLootRow(&src.ActivatedAbilities[i])
	}
	if !loots {
		return 0
	}
	for i := range ch.Options {
		if isLand(&ch.Options[i]) && len(named) == 1 && ch.Options[i].InstanceID == named[0] {
			return p.landLootCard(st)
		}
	}
	return 0
}

// landLootFirst returns the loot to activate before the land drop d, and
// true, or d and false.
func (p *Policy) landLootFirst(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.LandLootBeforeDrop || !st.sorcerySpeed || !st.myTurn || d.Index < 0 || d.Index >= len(moves) ||
		moves[d.Index].Kind != legal.KindLand || len(st.generalVals) != len(moves) {
		return d, false
	}
	best, bestVal := -1, p.cfg.PassThreshold
	for i, m := range moves {
		if m.Kind != legal.KindActivate || st.generalVals[i] <= bestVal || !st.loyaltyNoMana(m) {
			continue
		}
		cp := decode[activateParams](m.Params)
		if landLootRow(rowAt(st.bf[cp.SourceCardID], cp.AbilityIndex)) {
			best, bestVal = i, st.generalVals[i]
		}
	}
	if best < 0 || !p.landLootTakesLand(st) || !p.landLootKeepsLandfall(st) {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("loot a spare land before the land drop (+%.2f); %s", bestVal, d.Reason)}, true
}

// landLootTakesLand reports whether the loot's discard would take a land
// the bot does not need.
func (p *Policy) landLootTakesLand(st *state) bool {
	extra := p.landLootCard(st)
	if extra <= 0 {
		return false
	}
	sources := st.manaSources()
	hand := st.seatHand()
	land, other := -1, -1
	var landKeep, otherKeep float64
	for i := range hand {
		c := &hand[i]
		keep := st.handKeepValue(p.cfg, c) - st.discardPayoff(p.cfg, c)
		if !isLand(c) {
			if other < 0 || keep < otherKeep {
				other, otherKeep = i, keep
			}
			continue
		}
		if p.landUnlocksSpell(st, c) || (sources < p.cfg.RampWantCap && !st.landsCoverCap(p.cfg, c, sources)) {
			continue
		}
		if p.cfg.CreditLandLoot {
			keep -= extra
		}
		if land < 0 || keep < landKeep {
			land, landKeep = i, keep
		}
	}
	return land >= 0 && (other < 0 || landKeep < otherKeep)
}

// landLootDraws is what the loot draws when it discards a land: one, and
// one more for the land.
const landLootDraws = 2

// landLootKeepsLandfall reports whether looting the land away first is
// worth what it may cost the bot's landfall payoffs. The drop stays for a
// land the loot draws, so with Config.LandLootRisksLandfall (#9991) the
// payoff is lost only when neither card drawn is a land, and the loot
// goes first when that expected loss is below the extra card. Without the
// switch any landfall payoff keeps the land on the battlefield.
func (p *Policy) landLootKeepsLandfall(st *state) bool {
	payoff := st.landfallPayoff(p.cfg)
	if payoff == 0 {
		return true
	}
	if !p.cfg.LandLootRisksLandfall {
		return false
	}
	return payoff*(1-st.drawFindsLand(landLootDraws)) < p.landLootCard(st)
}
