package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_removal.go is #6566's Config.PriceOwnRemoval: removal aimed at the
// bot's own permanent.
//
// cardTargetValue prices every pick of the bot's own permanent at the
// small OwnPermanentTarget, on the reading that a spell aimed at its own
// side is a pump or a protection. A removal spell breaks that reading.
// When no opponent controls a legal target, Go for the Throat's only
// picks are the bot's own creatures, each priced +0.40 against passing at
// 0, so the strength measurement had it destroy its own Consecrated
// Sphinx and its own 42/42 Miirym, and Despark exile its own Sorin.
//
// A spell's statement that declares "remove" among its answers (ADR 0142)
// and none of the answers that help the permanent it picks (protect,
// survive, pump) removes what it picks. Such a pick of the bot's own
// permanent is priced as harmful_target.go prices a Harmful clause: at
// what losing the permanent costs, so the spell is held. Only a pick its
// clause declares nothing for is read this way (plainPick): a declared
// damage, pump or reanimation entry keeps its own price.

// helpfulAnswers are the answers a statement may declare that make a pick
// of the bot's own permanent a benefit rather than a loss: a bounce that
// saves (protect), a blink (survive), a pump.
var helpfulAnswers = []string{"protect", "survive", "pump", "prevent", "combat_grant", "animate"}

// removesOwn reports whether statement purpose pv removes what it picks
// and declares nothing that helps it.
func removesOwn(pv *protocol.PurposeView) bool {
	if !pv.Declares("remove") {
		return false
	}
	for _, a := range helpfulAnswers {
		if pv.Declares(a) {
			return false
		}
	}
	return true
}

// castStatementPurpose is the purpose of the statement one pick of a cast
// belongs to: the chosen mode's, the alternative cost's when it declares
// its own, else the card's. Mirrors castEntryFor.
func castStatementPurpose(c *protocol.CardView, cp castParams, t targetRef) *protocol.PurposeView {
	if c == nil {
		return nil
	}
	if c.Modes != nil && len(cp.Modes) > 0 {
		if t.Mode < 0 || t.Mode >= len(cp.Modes) {
			return nil
		}
		opt := cp.Modes[t.Mode]
		if opt < 0 || opt >= len(c.Modes.Options) {
			return nil
		}
		return c.Modes.Options[opt].Purpose
	}
	if t.Mode != 0 {
		return nil
	}
	if cp.AlternativeCost != "" {
		for i := range c.AlternativeCosts {
			if ac := &c.AlternativeCosts[i]; ac.Key == cp.AlternativeCost && ac.Purpose != nil {
				return ac.Purpose
			}
		}
	}
	return c.Purpose
}

// castRemovesOwn reports whether pick t of a cast is removal aimed at a
// permanent of the bot's own (the switch on, an instant or a sorcery, a
// plain pick of a statement that removes).
func (p *Policy) castRemovesOwn(st *state, c *protocol.CardView, cp castParams, t targetRef) bool {
	if !p.cfg.PriceOwnRemoval || c == nil || isPermanentSpell(c) || t.Kind != "card" {
		return false
	}
	bc := st.bf[t.ID]
	// data119 (team_losses.go): the teammate's permanent is the bot's.
	if bc == nil || (bc.Controller != st.me && !p.teamLossCard(st, bc)) || st.passesAway(bc) {
		return false
	}
	if p.cfg.BeneficialClauseKeeps && castBeneficial(c, cp, t) {
		// #7818 (beneficial_clause.go): the clause helps what it picks.
		return false
	}
	e := castEntryFor(c, cp, t)
	if !plainPick(e) {
		return false
	}
	if e != nil && e.Returns != nil && p.salvagesDoomed(st, bc) {
		// #7206 (net_removal.go): the stack takes it anyway, and the
		// return is the bot's.
		return false
	}
	pv := castStatementPurpose(c, cp, t)
	if qualifiesOnly(pv) && p.cfg.BareModesRemove {
		pv = bareModeCardPurpose(c, cp, t)
	}
	return removesOwn(pv)
}

// qualifiesOnly reports whether a mode's purpose declares nothing, or
// only how its removal removes (#7088: Cryptic Command's bounce mode
// declares RemovesByBounce and no Answers), so it reads as a bare mode.
func qualifiesOnly(pv *protocol.PurposeView) bool {
	return pv == nil || pv.Answers == nil && !pv.Priced()
}

// bareModeCardPurpose is the card's purpose for pick t of a chosen mode
// that declares none of its own (#6849, Config.BareModesRemove): Abrade
// declares "remove" on the card and a purpose only on its damage mode, so
// its "Destroy target artifact." mode at the bot's own Sol Ring read as a
// pump. A bullet whose label aims at "you control" is a benefit to the
// bot's own side (a charm's counter or protection mode) and keeps nil.
func bareModeCardPurpose(c *protocol.CardView, cp castParams, t targetRef) *protocol.PurposeView {
	if c.Modes == nil || len(cp.Modes) == 0 || t.Mode < 0 || t.Mode >= len(cp.Modes) {
		return nil
	}
	opt := cp.Modes[t.Mode]
	if opt < 0 || opt >= len(c.Modes.Options) {
		return nil
	}
	if strings.Contains(strings.ToLower(c.Modes.Options[opt].Label), "you control") {
		return nil
	}
	return c.Purpose
}

// onlyRemovesOwn reports whether every pick of a cast is removal at a
// permanent of the bot's own (Config.OwnRemovalKeepsNoProxy, #7631). Such
// a spell does nothing else, so the mana-value proxy for what an
// undeclared spell does is dropped and the cast is worth the loss alone. ownRemovalReturnValue already reads a declared return
// this way. With the proxy, four mana of Commit at the bot's own Arcane
// Signet priced +3.80 (judged-854d4654-624-s1): the pick is not held as
// removal at an opponent's permanent is, so it won the window, and
// atBestPick then cast the held card at Twilight Prophet over Cultivate.
//
// A pick of a beneficial clause at the bot's own permanent rides along
// (#10392): Ruinous Intrusion's counters go on the bot's creature whatever
// it exiles, so with its only artifact or enchantment the bot's own Sol
// Ring the spell's removal does nothing for it, and the proxy priced the
// discovered cast +0.80 over keeping the card. Its pick there is still
// priced at the flat own-target bonus.
func (p *Policy) onlyRemovesOwn(st *state, card *protocol.CardView, cp castParams, targets []targetRef) bool {
	if !p.cfg.OwnRemovalKeepsNoProxy || len(targets) == 0 {
		return false
	}
	removes := false
	for _, t := range targets {
		if p.castRemovesOwn(st, card, cp, t) {
			removes = true
			continue
		}
		if !p.ownBeneficialPick(st, card, cp, t) {
			return false
		}
	}
	return removes
}

// ownBeneficialPick reports whether pick t of a cast is a beneficial
// clause's pick of a permanent of the bot's own (#10392).
func (p *Policy) ownBeneficialPick(st *state, card *protocol.CardView, cp castParams, t targetRef) bool {
	if t.Kind != "card" || !castBeneficial(card, cp, t) {
		return false
	}
	bc := st.bf[t.ID]
	return bc != nil && st.countsAsMine(bc)
}
