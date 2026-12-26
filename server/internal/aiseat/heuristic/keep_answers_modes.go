package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// keep_answers_modes.go is Config.KeepAnswersReadBareModes: a kept answer
// (keep_answers.go, #6626) reads a chosen mode that declares no purpose of
// its own with the card's purpose, as #6849's BareModesRemove does for
// removal at the bot's own permanent (own_removal.go).
//
// keepsAnswer keeps a cast only when every pick is one removalPick reads
// as removal: a target entry that deals damage or exiles, or a statement
// that declares "remove". For a modal card the statement is the chosen
// mode's, and a mode with no purpose of its own declares nothing, so
// keepsAnswer let the card go at once. Abrade declares "remove" on the
// card and a purpose only on its damage mode: its "Destroy target
// artifact." mode went at an opponent's Wayfarer's Bauble (+1.49) on turn
// 2, the only answer in hand (arena seed 1584001, round 2). With the
// switch on the mode reads the card's "remove", so the bar that keeps
// Abrade's damage mode for a real threat keeps this one too. A bullet
// aimed at "you control" stays bare (bareModeCardPurpose).

// keptRemovalPick is removalPick for keepsAnswer: with the switch on, a
// bare chosen mode reads the card's purpose.
func (p *Policy) keptRemovalPick(card *protocol.CardView, cp castParams, t targetRef) bool {
	if removalPick(card, cp, t) {
		return true
	}
	if !p.cfg.KeepAnswersReadBareModes || !qualifiesOnly(castStatementPurpose(card, cp, t)) {
		return false
	}
	return removesOwn(bareModeCardPurpose(card, cp, t))
}
