package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// leftover_answers.go is #6696's Config.LeftoverKeepsAnswers: mana that
// would empty does not spend a removal card.
//
// The leftover bar (ADR 0126 §5) lets a move under PassThreshold go
// when all it spends is mana that empties anyway. A removal spell also
// spends the card, and the card keeps: held, it answers whatever an
// opponent casts next. In judged-5b100a3a-218-s3 (#3615 round 9) the
// bot, on 40 life with three burn spells in hand, fired Lightning Bolt
// at a lone Carrion Feeder (+0.58) in the end step before its turn
// because its one Mountain was untapped; the blind judge kept it.
//
// So a cast that aims removal at an opposing permanent is not leftover-
// eligible: it must clear PassThreshold on its own price. It still is
// when it answers something (an opponent's item on the stack) or the
// pick is in combat with the bot, the windows where a kept answer is
// spent anyway.

// leftoverSpendsAnswer reports whether m is a cast whose picks remove
// an opposing permanent outside a fight the bot is in
// (Config.LeftoverKeepsAnswers).
func (p *Policy) leftoverSpendsAnswer(st *state, m legal.Move) bool {
	if !p.cfg.LeftoverKeepsAnswers || m.Kind != legal.KindCast || st.opponentOnStack() {
		return false
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if card == nil || isPermanentSpell(card) {
		return false
	}
	removes := false
	for _, t := range spellTargets(card, cp) {
		if t.Kind != "card" {
			continue
		}
		bc := st.bf[t.ID]
		if bc == nil || bc.Controller == st.me || !p.leftoverRemovalPick(card, cp, t) {
			continue
		}
		if st.inCombatWithMe(bc.InstanceID) {
			return false
		}
		removes = true
	}
	return removes
}

// leftoverRemovalPick is removalPick for leftoverSpendsAnswer. With
// Config.LeftoverReadsBareModes (#8612) a chosen mode that declares no
// purpose of its own reads the card's, as keepsAnswer's keptRemovalPick
// does (keep_answers_modes.go). Prismari Command declares "remove" on the
// card and nothing on its "Destroy target artifact." bullet, so the bullet
// at an opponent's Mind Stone was no removal here, and the Command went on
// the leftover bar for +0.00 in the end step before the bot's turn
// (data120, seed 12000100 round 3). A bullet aimed at "you control" stays
// bare (bareModeCardPurpose).
func (p *Policy) leftoverRemovalPick(card *protocol.CardView, cp castParams, t targetRef) bool {
	if removalPick(card, cp, t) {
		return true
	}
	if !p.cfg.LeftoverReadsBareModes || !qualifiesOnly(castStatementPurpose(card, cp, t)) {
		return false
	}
	return removesOwn(bareModeCardPurpose(card, cp, t))
}
