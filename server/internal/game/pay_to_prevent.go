package game

import (
	"strconv"

	"github.com/google/uuid"
)

// pay_to_prevent.go — "Until end of turn, you may pay {1} any time you
// could cast an instant. If you do, prevent the next 1 damage that would
// be dealt to that permanent or player this turn." (S82, #5458, Guardian
// Angel; ADR 0108 amendment 2026-11-30).
//
// The payment is not an activated ability of any object: Guardian Angel
// is an instant, and by the time a player pays it is in a graveyard. It is
// CR 116.2e's shape (Circling Vultures' "You may discard Circling Vultures
// any time you could cast an instant. Doing so is a special action."): an
// action the player may take any time they have priority and could cast
// an instant, which doesn't use the stack (CR 116.1) and after which they
// receive priority again (CR 116.3).
//
// The grant is a ScopedEffect of kind ModPayToPrevent, plain data, lasting
// until end of turn:
//
//   - the record's Controller is the player who may pay (the spell's
//     controller);
//   - a PERMANENT recipient is the record's one pinned affected object,
//     with the duration pinned to it, so the grant ends when that object
//     leaves the battlefield (CR 400.7: a new object is not "that
//     permanent");
//   - a PLAYER recipient is a ScopeGame record with Mod.Player set to them;
//   - Mod.Amount is the damage one payment prevents and Mod.Text its cost.
//
// Each payment is the `special_action` kind pay_to_prevent with the
// recipient's ID (a permanent or a player) as card_id. It pays the cost
// and registers an ordinary charged shield on the recipient for this turn
// (CR 615.7, PreventNextDamageThisTurnForEffect), so the shields stack one
// payment at a time and are spent as the printed shields are. It may be
// paid any number of times.

// SpecialActionPayToPrevent pays a live ModPayToPrevent grant's cost and
// shields its recipient. Its card_id is the recipient's ID.
const SpecialActionPayToPrevent SpecialActionKind = "pay_to_prevent"

// PayToPreventOffer is one payment a player may make now: the recipient
// (a permanent's or a player's ID), what it is called, the cost, the
// damage it prevents, and the card that granted it.
type PayToPreventOffer struct {
	Target     uuid.UUID
	TargetName string
	Cost       string
	Amount     int
	SourceName string
}

// GrantPayToPreventThisTurnForEffect gives `payer`, until end of turn,
// the pay_to_prevent action on `target` (a permanent on the battlefield
// or a player): pay `cost` to prevent the next `amount` damage that would
// be dealt to it this turn. False when nothing was registered (no such
// recipient, or a malformed grant).
//
// Caller must hold g.mu (write).
func (g *Game) GrantPayToPreventThisTurnForEffect(sourceID, payer, target uuid.UUID, amount int, cost, label string) bool {
	if payer == uuid.Nil || target == uuid.Nil || amount < 1 {
		return false
	}
	if _, err := ParseCost(cost); err != nil || cost == "" {
		return false
	}
	m := Mod{Kind: ModPayToPrevent, Amount: amount, Text: cost}
	d := g.UntilEndOfTurnDuration()
	if g.playerByIDLocked(target) != nil {
		m.Player = target
		return g.RegisterScopedRuleEffectForEffect(sourceID, ScopeGame, payer, []Mod{m}, d, label)
	}
	affected := g.PinnedObjectsLocked(target)
	if len(affected) == 0 {
		return false
	}
	return g.appendScopedEffectLocked(sourceID, affected, ScopeNone, payer, []Mod{m},
		g.PinnedTo(d, target), label, timeNowUnixNano())
}

// payToPreventGrant is one live grant found for a payer and a recipient.
type payToPreventGrant struct {
	source     uuid.UUID
	sourceRef  ObjectRef
	sourceName string
	mod        Mod
}

// payToPreventRecipientLocked is the recipient a live record names: its
// player, or its one pinned permanent while that permanent is still the
// same object on the battlefield (CR 400.7). uuid.Nil when it names none.
func (g *Game) payToPreventRecipientLocked(e *ScopedEffect, m Mod) uuid.UUID {
	if m.Player != uuid.Nil {
		if p := g.playerByIDLocked(m.Player); p != nil && !p.Eliminated {
			return m.Player
		}
		return uuid.Nil
	}
	if len(e.Affected) != 1 {
		return uuid.Nil
	}
	a := e.Affected[0]
	c, ok := g.battlefieldCardLocked(a.ID)
	if !ok || c.ObjectEpoch != a.Epoch {
		return uuid.Nil
	}
	return a.ID
}

// payToPreventGrantsLocked walks the live grants `payer` holds, in record
// order, calling fn with each grant and its recipient.
func (g *Game) payToPreventGrantsLocked(payer uuid.UUID, fn func(target uuid.UUID, gr payToPreventGrant)) {
	if payer == uuid.Nil {
		return
	}
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		if e.Controller != payer {
			continue
		}
		for _, m := range e.Mods {
			if m.Kind != ModPayToPrevent {
				continue
			}
			if g.durationExpiredLocked(e.Duration, false) {
				continue
			}
			target := g.payToPreventRecipientLocked(e, m)
			if target == uuid.Nil {
				continue
			}
			fn(target, payToPreventGrant{source: e.Source.ID, sourceRef: e.Source, sourceName: e.SourceName, mod: m})
		}
	}
}

// PayToPreventOffersLocked lists the payments `player` may make, one per
// recipient, in record order. Nil when there are none,
// which is nearly always. It does not ask about timing or mana; the
// enumerator and the action do.
//
// Caller must hold g.mu.
func (g *Game) PayToPreventOffersLocked(player uuid.UUID) []PayToPreventOffer {
	var out []PayToPreventOffer
	seen := map[uuid.UUID]bool{}
	g.payToPreventGrantsLocked(player, func(target uuid.UUID, gr payToPreventGrant) {
		// Two grants on one recipient (two Guardian Angels on one
		// creature) buy the same thing: one offer, the first grant's.
		if seen[target] {
			return
		}
		seen[target] = true
		name := ""
		if p := g.playerByIDLocked(target); p != nil {
			name = p.Name
		} else if c, ok := g.battlefieldCardLocked(target); ok {
			name = c.PublicName()
		}
		out = append(out, PayToPreventOffer{
			Target:     target,
			TargetName: name,
			Cost:       gr.mod.Text,
			Amount:     gr.mod.Amount,
			SourceName: gr.sourceName,
		})
	})
	return out
}

// payToPreventGrantForLocked is the first live grant `player` holds on
// `target`. Two grants on one recipient (two Guardian Angels) buy the
// same thing, so the first answers for both.
func (g *Game) payToPreventGrantForLocked(player, target uuid.UUID) (payToPreventGrant, bool) {
	var (
		found payToPreventGrant
		ok    bool
	)
	g.payToPreventGrantsLocked(player, func(t uuid.UUID, gr payToPreventGrant) {
		if !ok && t == target {
			found, ok = gr, true
		}
	})
	return found, ok
}

// PayToPreventCostForEffect is the parsed cost of `player`'s payment on
// `target`, for the enumerator's affordability check. False when there is
// no such payment. Caller must hold g.mu.
func (g *Game) PayToPreventCostForEffect(player, target uuid.UUID) (ParsedCost, bool) {
	gr, ok := g.payToPreventGrantForLocked(player, target)
	if !ok {
		return ParsedCost{}, false
	}
	cost, err := ParseCost(gr.mod.Text)
	if err != nil {
		return ParsedCost{}, false
	}
	return cost, true
}

// performPayToPreventLocked is the pay_to_prevent special action: `p`
// pays the grant's cost and the recipient `target` gets a charged shield
// for this turn (CR 615.7). Timing is CR 116.2e's "any time you could
// cast an instant": with priority, and not while a split-second spell is
// on the stack (CR 702.61a). The payment is the last thing that can fail,
// so a refused action changes nothing.
//
// Caller must hold g.mu.
func (g *Game) performPayToPreventLocked(p *Player, target uuid.UUID, params SpecialActionParams) error {
	if params.SacrificeID != uuid.Nil || params.AttachID != uuid.Nil || params.RevealID != uuid.Nil ||
		len(params.ExileIDs) > 0 || params.Door != DoorNone || params.Cost != "" || params.Route != "" || params.XValue != 0 {
		return ErrInvalidParam
	}
	gr, ok := g.payToPreventGrantForLocked(p.ID, target)
	if !ok {
		return ErrSpecialActionNotOffered
	}
	if !g.SpecialActionTimingOKLocked(p.ID, Card{}, SpecialActionPayToPrevent) {
		return ErrSpecialActionTiming
	}
	cost, err := ParseCost(gr.mod.Text)
	if err != nil {
		return ErrInvalidParam
	}
	g.beginEventBatchLocked()
	name := gr.sourceName
	if name == "" {
		name = "the payment"
	}
	if _, err := g.payAbilityManaCostLocked(p, gr.source, name, cost, ActivateAbilityParams{
		Strict:  params.Strict,
		AutoTap: params.AutoTap,
	}, EffectCostSpend(SpendPurposeUnknown), nil); err != nil {
		return err
	}
	label := name + ": prevent the next " + strconv.Itoa(gr.mod.Amount) + " damage"
	if !g.topUpPayToPreventShieldLocked(gr.sourceRef, target, gr.mod.Amount) {
		g.PreventNextDamageThisTurnForEffect(gr.source, target, gr.mod.Amount, false, label)
	}
	g.EmitEvent(Event{
		Kind:   EventSpecialAction,
		Actor:  p.ID,
		CardID: gr.source,
		Target: target,
		Label:  "Pay " + gr.mod.Text + ": " + label,
	})
	// CR 116.3: the player receives priority afterward, and passes made
	// before the action no longer count.
	g.noteActionTakenLocked(p.ID)
	g.runStateChecksLocked()
	return nil
}

// topUpPayToPreventShieldLocked adds `amount` to the charge of a live
// plain shield the same source object already put on `target` this turn
// (the spell's own X shield, or an earlier payment's), and reports whether
// it found one.
//
// Two charged shields from one source on one recipient are two prevention
// effects, and CR 616.1 would have the recipient's controller order them
// at every damage event. Every order prevents the same damage (each is
// "prevent the next N", with no follow-up and no source filter, CR
// 615.7), so one shield with the summed charge is the same outcome
// without the question.
//
// Caller must hold g.mu (write).
func (g *Game) topUpPayToPreventShieldLocked(src ObjectRef, target uuid.UUID, amount int) bool {
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		if e.Source != src || e.Seq == 0 || len(e.Mods) != 1 {
			continue
		}
		m := e.Mods[0]
		if m.Kind != ModPreventDamage || m.Amount < 1 || m.CombatOnly || m.Then != "" || m.Half || m.AndDealtBy {
			continue
		}
		if g.durationExpiredLocked(e.Duration, false) {
			continue
		}
		onTarget := m.Player == target
		if !onTarget && m.Player == uuid.Nil && len(e.Affected) == 1 && e.Affected[0].ID == target {
			c, ok := g.battlefieldCardLocked(target)
			onTarget = ok && c.ObjectEpoch == e.Affected[0].Epoch
		}
		if !onTarget {
			continue
		}
		g.setShieldChargeLocked(e.Seq, 0, m.Amount+amount)
		return true
	}
	return false
}
