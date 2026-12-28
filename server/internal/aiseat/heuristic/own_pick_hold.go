package heuristic

import (
	"encoding/json"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_pick_hold.go is #9467's Config.OwnPickKeepsHold: a permanent of the
// bot's own named beside an opponent's is no reason to cast removal now.
//
// Unexplained Absence exiles "up to one target nonland permanent" of each
// player, so it may name one of the caster's own. The hold rules
// (hold_removal.go, keep_answers.go) keep an instant whose every pick is
// an opponent's, and a pick of the bot's own ended them. In seed 13571201
// "Esix, Fractal Bloom" alone (+6.14) was held for an opponent's turn, and
// "Swiftfoot Boots and Esix" (+5.54, the Boots charged at what they are
// worth) was not, so the turn plan took the second: the bot exiled the
// Boots off its own 12/12. Seed 13571001 lost an Arcane Signet the same way.
//
// So the hold rules read such a cast without the picks of the bot's own
// that it could have left out: an "up to" clause's pick that the spell
// removes. A permanent the stack takes anyway (salvagesDoomed) still
// counts, because the cast is only worth making before that resolves.
//
// Such a pick also hid that the cast is one-for-one removal at a token
// (token_removal.go): in seed 13571001 a Vampire Demon token alone was
// worth +1.21, and the Signet and the Demon +3.71, the Signet's loss
// charged. The token's share is now taken either way.
//
// The same switch counts the face-down 2/2 (a manifest, a cloak) that such
// a removal gives back for a creature of the bot's own named beside
// something else, as net_removal.go counts a creature token: exiling its
// own 1/1 token, or a creature an opponent's Aura holds, can come out ahead. As with a token, the 2/2
// replaces no mana rock, Equipment or commander.

// optionalOwnLoss reports whether pick t of a cast is a permanent of the
// bot's own that the spell removes, from a clause that may be left empty.
func (p *Policy) optionalOwnLoss(st *state, card *protocol.CardView, cp castParams, t targetRef) bool {
	if t.Kind != "card" {
		return false
	}
	c := st.bf[t.ID]
	if c == nil || (c.Controller != st.me && !p.teamLossCard(st, c)) || st.passesAway(c) {
		return false
	}
	return clauseOptional(card, cp, t) && removalPick(card, cp, t) && !castBeneficial(card, cp, t) && !p.salvagesDoomed(st, c)
}

// clauseOptional reports whether the clause pick t answers may name no
// target. Only a card's own statement is read, not a chosen mode's.
func clauseOptional(card *protocol.CardView, cp castParams, t targetRef) bool {
	if card.Modes != nil || cp.AlternativeCost != "" || t.Mode != 0 {
		return false
	}
	if len(card.Clauses) > 0 {
		return t.Slot >= 0 && t.Slot < len(card.Clauses) && card.Clauses[t.Slot].Min == 0
	}
	return t.Slot == 0 && card.LegalTargets != nil && card.LegalTargets.Min == 0
}

// withoutOwnLosses is cast m without its picks that optionalOwnLoss names,
// for the hold rules to read. m itself when it has none, when it has no
// other pick, or with the switch off.
func (p *Policy) withoutOwnLosses(st *state, m legal.Move) legal.Move {
	if !p.cfg.OwnPickKeepsHold || m.Kind != legal.KindCast {
		return m
	}
	cp := decode[castParams](m.Params)
	if len(cp.Targets) < 2 {
		return m
	}
	card := st.castCard(cp)
	if card == nil || isPermanentSpell(card) {
		return m
	}
	var raw map[string]json.RawMessage
	var picks, kept []json.RawMessage
	for i, t := range cp.Targets {
		if !p.optionalOwnLoss(st, card, cp, t) {
			continue
		}
		if raw == nil {
			if json.Unmarshal(m.Params, &raw) != nil || json.Unmarshal(raw["targets"], &picks) != nil || len(picks) != len(cp.Targets) {
				return m
			}
		}
		picks[i] = nil
	}
	if raw == nil {
		return m
	}
	for _, t := range picks {
		if t != nil {
			kept = append(kept, t)
		}
	}
	if len(kept) == 0 {
		return m
	}
	targets, err := json.Marshal(kept)
	if err != nil {
		return m
	}
	raw["targets"] = targets
	params, err := json.Marshal(raw)
	if err != nil {
		return m
	}
	m.Params = params
	return m
}

// ridingReturns is what comes back for the bot's own creatures that cast cp
// removes beside something else (optionalOwnLoss), on top of the loss
// own_removal.go charges for them. A cast at its own permanents alone gets
// nothing: a removal card is not spent to trade the bot's own token.
func (p *Policy) ridingReturns(st *state, card *protocol.CardView, cp castParams, targets []targetRef) float64 {
	if !p.cfg.OwnPickKeepsHold || !p.cfg.NetRemoval || card == nil || len(targets) < 2 || len(p.opposingPicks(st, card, cp, targets)) == 0 {
		return 0
	}
	v := 0.0
	for _, t := range targets {
		e := castEntryFor(card, cp, t)
		c := st.bf[t.ID]
		if e == nil || e.Returns == nil || c == nil || c.Controller != st.me || !isCreature(c) || c.IsCommander || !p.optionalOwnLoss(st, card, cp, t) {
			continue
		}
		v += st.returnValue(c, e.Returns) + p.ownFaceDownReturn(st, c, e.Returns)
	}
	return v
}

// ownFaceDownReturn is faceDownReturnValue for a permanent of the bot's own
// (Config.OwnPickKeepsHold): the 2/2 comes back to the bot.
func (p *Policy) ownFaceDownReturn(st *state, c *protocol.CardView, r *protocol.TargetReturnView) float64 {
	if !p.cfg.OwnPickKeepsHold {
		return 0
	}
	return p.faceDownReturnValue(st, c, r)
}

// opposingPicks is targets without the ones optionalOwnLoss names, or
// targets itself with the switch off or none to drop.
func (p *Policy) opposingPicks(st *state, card *protocol.CardView, cp castParams, targets []targetRef) []targetRef {
	if !p.cfg.OwnPickKeepsHold || card == nil || len(targets) < 2 {
		return targets
	}
	var kept []targetRef
	for _, t := range targets {
		if !p.optionalOwnLoss(st, card, cp, t) {
			kept = append(kept, t)
		}
	}
	return kept
}
