package legal

import (
	"reflect"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// last_tap.go is #7542 (the owner's decision of 2026-12-23): at the end
// step of the player whose turn comes just before the seat's, an untapped
// permanent's untargeted {T} ability answers now. The permanent untaps in
// the seat's untap step (CR 502.3), so an activation not made here is lost:
// Thermo-Alchemist's ping, Hangarback Walker's counter, Krenko's Goblins.
// It narrows #2853 (a value ability is no response) and #6860 (an
// activation does not match an opponent's end step) at that one step and
// nowhere else, so it holds at most one more end step a round.
//
// #7758 (the owner's decision of 2026-12-24): a {T} row whose every target
// is a player follows the same rule, for the whole class (PlayerTapRow).
// It used to stop the seat in every window, since a targeted move that
// declares nothing does.

// lastTapVerdict is v, or true for an activation that is a tap the seat
// would otherwise lose: the window is lastEndStep, the row is one of the
// seat's own permanents' and names no target, its price is {T} alone or
// with mana (onlyTapsAndMana), what it does outlasts the turn
// (outlastsTurn) and is not known to be nothing (doesNothingNow), and the
// permanent will untap (untapsNext). life is whether the announcement pays
// life for Phyrexian mana, and x the X it announces. A row whose every
// target is a player counts as one with none (playerTapMove, #7758). Every
// other move keeps v, any other targeted row included.
func (e *enumerator) lastTapVerdict(source *game.Card, zone game.ZoneKind, ab game.ActivatedAbilityShape, targets []game.TargetRef, life bool, x int, v *bool) *bool {
	if !e.answerWindow().lastEndStep || zone != game.ZoneBattlefield || source.Controller != e.seat ||
		((ab.Targets != nil || hasTargets(targets)) && !playerTapMove(ab, targets)) || life || !onlyTapsAndMana(ab.Cost, x) ||
		!(outlastsTurn(ab.Purpose) || playerTapMove(ab, targets)) || e.doesNothingNow(source, ab.Purpose) || !e.untapsNext(source) {
		return v
	}
	yes := true
	return &yes
}

// PlayerTapRow reports whether a row is one #7758 reads: {T} is in its cost,
// it has a target clause, every target clause it has (its modes' included)
// takes only players, and it isn't a sorcery-speed or loyalty row. "Any
// target" is not such a clause. The catalog's answers guard asks it too: a
// `value` on such a row says something (effects.CheckActivatedAnswers).
func PlayerTapRow(ab game.ActivatedAbilityShape) bool {
	if !ab.Cost.Tap || ab.SorcerySpeed || ab.Cost.Loyalty != nil {
		return false
	}
	specs := []*game.TargetSpec{ab.Targets}
	if ab.Modes != nil {
		for i := range ab.Modes.Options {
			specs = append(specs, ab.Modes.Options[i].Targets)
		}
	}
	any := false
	for _, s := range specs {
		if s == nil {
			continue
		}
		any = true
		if !s.Players || len(s.Zones) > 0 {
			return false
		}
		for i := range s.Rest {
			if !s.Rest[i].Players || len(s.Rest[i].Zones) > 0 {
				return false
			}
		}
	}
	return any
}

// playerTapMove reports whether an activation names a target and is one of
// PlayerTapRow's that declares no kind, or only `value`. A row that declares
// what it answers (Relic of Progenitus's graveyard) is judged by that.
func playerTapMove(ab game.ActivatedAbilityShape, targets []game.TargetRef) bool {
	a := ab.Purpose.Answers
	return hasTargets(targets) && (a == 0 || a == game.AnswerValue) && PlayerTapRow(ab)
}

// playerTapVerdict is #7758: a playerTapMove answers nothing, so it is false
// where it would carry no verdict and stop the seat through has_targets.
// lastTapVerdict, laid over it, makes it true where an untargeted {T} row
// is. A row that sacrifices its own creature keeps v while that creature is
// threatened (owner answer 4 of ADR 0142, which holds whatever a row
// declares): self is selfSacrificed's.
//
// A row that removes only creatures in combat (Sweep.CombatOnly: Brigid,
// Hero of Kinsbaile) is true while another player's creature is attacking
// or blocking and false otherwise. Any other `remove` row keeps v (Q1).
func (w *answerWindow) playerTapVerdict(ab game.ActivatedAbilityShape, targets []game.TargetRef, self *game.Card, v *bool) *bool {
	if v == nil && ab.Purpose.Answers == game.AnswerRemove && ab.Purpose.Sweep.CombatOnly &&
		hasTargets(targets) && PlayerTapRow(ab) && !w.selfSacrificeMatches(self) {
		fight := w.othersInCombat
		return &fight
	}
	if v != nil || !playerTapMove(ab, targets) || w.selfSacrificeMatches(self) {
		return v
	}
	no := false
	return &no
}

// onlyTapsAndMana reports whether a row's whole price is {T}, with or
// without mana. The lands that pay the mana untap with the permanent. Any
// other cost spends something that doesn't come back (the source or
// another permanent, life, a card, a counter, energy), which is a choice
// to make in its own time, so the row keeps its class. So does an {X} of 0.
func onlyTapsAndMana(c game.AbilityCost, x int) bool {
	if !c.Tap || (c.XSlots() > 0 && x <= 0) {
		return false
	}
	c.Tap, c.Mana = false, ""
	return reflect.DeepEqual(c, game.AbilityCost{})
}

// outlastsTurn reports whether a row's declared purpose is something the
// seat keeps once the turn ends: value, a token or a creature put onto the
// battlefield, or counters. A row that declares any other kind (a combat
// grant, a shield, a removal) answers something in the turn it is used and
// is judged by that kind; so is a pump declared until end of turn. A pump
// that declares no amount counts: Steel Overseer's counters look like that.
func outlastsTurn(p game.Purpose) bool {
	const lasting = game.AnswerValue | game.AnswerMakesBlocker | game.AnswerPump
	return p.Answers != 0 && p.Answers&^lasting == 0 && p.Pump == nil && p.TeamPump == nil &&
		!p.TeamBaseX && !p.StripsProtection && !p.NextSpellForLife && p.ExtraLoyaltyActivations == 0 &&
		p.NextSpellReduces == 0 && p.NextSpellReducesPer == ""
}

// doesNothingNow reports whether the row's declaration says it would do
// nothing on this board: it moves a card exiled with its source and there
// is none (NeedsExiledCard, #7459), or it puts a land from a hand with no
// land in it.
func (e *enumerator) doesNothingNow(source *game.Card, p game.Purpose) bool {
	if p.NeedsExiledCard && len(e.g.ExiledWithForEffect(game.ObjectRefOf(*source))) == 0 {
		return true
	}
	if p.LandsFromHand && p.Draws == 0 {
		for i := range e.p.Hand.Cards {
			if e.p.Hand.Cards[i].IsLand() {
				return false
			}
		}
		return true
	}
	return false
}

// emptyBlockerVerdict is v, except that a row whose only answer is
// makes_blocker answers nothing on a board where it does nothing
// (doesNothingNow): Endless Sands with no creature exiled with it makes no
// blocker.
func (e *enumerator) emptyBlockerVerdict(source *game.Card, p game.Purpose, v *bool) *bool {
	if v == nil || !*v || p.Answers != game.AnswerMakesBlocker || !e.doesNothingNow(source, p) {
		return v
	}
	no := false
	return &no
}

// untapsNext reports whether the permanent will untap in the seat's next
// untap step as the board stands. One that won't (Basalt Monolith's
// static, a Frost Titan's marker) pays more than a tap that comes back.
// The same readings as the wire's no_untap (protocol.stampNoUntap).
func (e *enumerator) untapsNext(c *game.Card) bool {
	if e.g.UntapHeldLocked(c) || e.g.CantBecomeUntappedLocked(c) || (!c.FaceDown && e.g.UntapStepRestrictedLocked(c)) ||
		len(e.g.PlayerUntapSkipsCoveringLocked(c)) > 0 {
		return false
	}
	for _, skip := range c.NextUntapSkips {
		if skip.While == nil && (skip.Player == e.seat || skip.Player == uuid.Nil) {
			return false
		}
	}
	return true
}
