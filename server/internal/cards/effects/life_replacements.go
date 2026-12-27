package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// life_replacements.go — the CR 614 replacement on the LIFE GAINED:
// "if you would gain life, you gain twice that much life instead"
// (Rhox Faithmender, Alhammarret's Archive's first half). Its own file
// rather than helpers.go, per the convention enters_tapped.go,
// mill_replacements.go and mana_replacements.go set.
//
// The event is game.RepEventLife, and nothing here is new engine work:
// since #482 every writer of a life total runs the CR 614 window and
// lands in one tail (game/life_tail.go), so a clause in this family
// doubles a catalog GainLife, a drain's gain half and the CR 702.15b
// lifelink credit alike. What this file adds is the second card on the
// family, which is what turned an inline clause into a shared one.
//
// DAMAGE is not this window. A Lightning Helix's three damage is
// neither reduced nor doubled by a life replacement (CR 120.3); only
// its three life of gain is. The life the damage COSTS its target is a
// loss and does run this window (ADR 0169), which a gain replacement
// never matches.

// LifeGainBecomes is "if <Scope> would gain life, they gain
// <Amount(n)> life instead" — with the arithmetic as a function.
//
// Amount is applied to the delta the event currently carries, NOT to
// the printed one, which is the rules' own composition: CR 616.1
// applies one replacement and then re-gathers, so two DIFFERENT
// doublers in one window are ×4 with an ordering prompt, and two
// copies of the same card are ×4 without one (#792).
//
// It applies to a GAIN only — a positive delta. A life LOSS and a life
// PAYMENT go through untouched, which is what "gain life" says.
type LifeGainBecomes struct {
	Amount func(n int) int
	Scope  LifeGainScope
	Label  string
	// Modification declares Amount as a fixed change (game.ModifyAdd(1) for
	// "that much life plus 1", game.ModifyMultiply(2) for "twice that
	// much"), so two cards that make the same one, or an adder beside a
	// doubler, need no prompt or get a suggested order (#7930, ADR 0013).
	// Leave it unset when Amount is anything else (a gain turned into a
	// loss). TestReplacementModificationsAreWhatReplaceDoes checks it.
	Modification game.ReplacementModification
}

// LifeGainScope narrows whose life gain a replacement of this family
// watches.
type LifeGainScope string

const (
	// LifeGainByAnyone is the zero value: every player's gain. Nothing
	// prints it in this family yet — the honest zero rather than a
	// silent narrowing.
	LifeGainByAnyone LifeGainScope = ""

	// LifeGainByController is "if YOU would gain life" — Rhox
	// Faithmender, Alhammarret's Archive.
	LifeGainByController LifeGainScope = "controller"

	// LifeGainByOpponents is "if an OPPONENT would gain life" —
	// Plague Drone's Rot Fly, which turns the gain into a loss.
	LifeGainByOpponents LifeGainScope = "opponents"
)

// Build turns the description into the ReplacementEffect a Spec
// declares.
func (l LifeGainBecomes) Build() game.ReplacementEffect {
	// AppliesTo reads only who gains (#8095): a fixed scaling of the gain
	// declares it.
	var scales game.ScaledEvent
	if l.Modification.ScalesAmount() {
		scales = game.ScaledLifeGain
	}
	return game.ReplacementEffect{
		ScalesOnly: scales,
		Watches:    []game.EventKind{game.EventChangeLife},
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			if ev.Kind != game.RepEventLife || ev.LifeDelta <= 0 {
				return false
			}
			return l.scopeMatches(g, ev.LifePlayer, src)
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			if l.Amount == nil {
				return nil
			}
			ev.LifeDelta = l.Amount(ev.LifeDelta)
			return nil
		},
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
			return src.Controller
		},
		Label:        l.Label,
		Modification: l.Modification,
	}
}

// scopeMatches answers "is this a gain this card cares about?".
func (l LifeGainBecomes) scopeMatches(g *game.Game, gainer uuid.UUID, src *game.Card) bool {
	if src == nil || src.Controller == uuid.Nil {
		return false
	}
	switch l.Scope {
	case LifeGainByOpponents:
		return g.IsOpponent(src.Controller, gainer)
	case LifeGainByController:
		return gainer == src.Controller
	}
	return true
}

// YouGainTwiceThatMuchLife is "if you would gain life, you gain twice
// that much life instead" — Rhox Faithmender, Alhammarret's Archive.
func YouGainTwiceThatMuchLife(label string) game.ReplacementEffect {
	return LifeGainBecomes{Amount: timesTwo, Scope: LifeGainByController, Label: label, Modification: game.ModifyMultiply(2)}.Build()
}

// OpponentsLoseTwiceThatMuchLifeDuringYourTurn is "if an opponent would
// lose life during your turn, they lose twice that much life instead"
// (Bloodletter of Aclazotz). A CR 614 replacement on a life LOSS (a
// negative delta) for a player other than the source's controller,
// while that controller is the active player.
//
// Every way a player loses life runs this window: a drain, "each
// opponent loses N", a life payment (CR 119.4, payLifeAsCostLocked) and,
// since ADR 0169, the life that damage costs (CR 120.3a). The damage
// itself is not doubled, so lifelink and "is dealt damage" triggers
// still see the damage dealt. Two copies quadruple without a prompt
// (#792).
func OpponentsLoseTwiceThatMuchLifeDuringYourTurn(label string) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches: []game.EventKind{game.EventChangeLife},
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			if ev.Kind != game.RepEventLife || ev.LifeDelta >= 0 {
				return false
			}
			if src == nil || src.Controller == uuid.Nil || !g.IsOpponent(src.Controller, ev.LifePlayer) {
				return false
			}
			return IsActivePlayer(g, src.Controller)
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.LifeDelta = timesTwo(ev.LifeDelta)
			return nil
		},
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
			return src.Controller
		},
		Label:        label,
		Modification: game.ModifyMultiply(2),
	}
}
