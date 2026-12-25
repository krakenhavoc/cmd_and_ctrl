package game

import "github.com/google/uuid"

// autotap_held_restricted.go — #7676: restricted mana left for a held
// card it can pay for.
//
// The held cards' judge plans a held card with no spend context, and with
// none the planner refuses every restricted source
// (autoTapAdmitsRestricted). So Ancient Ziggurat read as paying for
// nothing held, and it was tapped for Delver of Secrets where an Island
// pays and the Ziggurat still casts a held Goblin Guide.

// restrictedWish is the wish a held card's solve plans under when the
// payer controls an untapped source of restricted mana: `h`'s own cast,
// so a source counts exactly when its restriction admits that card. Nil
// when there is no such source, and for a card that may be paid only from
// some sources, which the judge does not read.
//
// It carries the cast and none of the cast's preferences (riders, colours
// read back): the judge asks only whether the card can be paid for. The
// wish and its gathers are kept for the payment.
func (j *heldJudge) restrictedWish(h heldCard) *autoTapWish {
	if j.wish == nil || j.wish.held == nil || (h.card == uuid.Nil && h.abilitySource == uuid.Nil) {
		return nil
	}
	m := j.wish.held
	if !m.looked {
		m.looked, m.restricted = true, j.g.controlsRestrictedSourceLocked(j.controller)
	}
	if !m.restricted {
		return nil
	}
	if h.card == uuid.Nil {
		return j.abilityWish(h) // tap50 (#8226)
	}
	w, ok := m.casts[h.card]
	if !ok {
		if c, found := j.g.cardInZoneLocked(playerManaZone(j.g.playerByIDLocked(j.controller), h.zone), h.card); found {
			c.Controller = j.controller
			ctx := j.g.WithSpellNumberForEffect(ManaSpendForCastFrom(c, h.zone).PaidBy(j.controller))
			if j.wish.paidCard() != uuid.Nil {
				ctx.SpellNumber++ // after the spell being paid for
			}
			if ctx.SourceOnly == 0 && !ctx.NoMana {
				ctx.wish = nil
				w = &autoTapWish{spend: ctx, g: j.g, controller: j.controller, sources: NewCastManaSourceMemo(j.g, j.sources), needs: j.wish.needs}
			}
		}
		if m.casts == nil {
			m.casts = map[uuid.UUID]*autoTapWish{}
		}
		m.casts[h.card] = w
	}
	if w != nil {
		w.tapped, w.pairs = j.tapped, false
	}
	return w
}

// controlsRestrictedSourceLocked reports whether `controller` controls an
// untapped permanent with a mana ability whose mana only some spells or
// abilities may spend.
//
// Caller must hold g.mu.
func (g *Game) controlsRestrictedSourceLocked(controller uuid.UUID) bool {
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != controller || c.Tapped {
			continue
		}
		for _, a := range manaAbilitiesOf(c) {
			if manaAbilityRestricted(a) {
				return true
			}
		}
	}
	return false
}
