package game

import "github.com/google/uuid"

// autotap_held_generic.go — tap44 (#8122): a held card of generic mana alone
// that restricted mana may pay for.
//
// heldCardsFor leaves out a card whose cost is generic mana alone (#6938):
// any mana pays it, so which sources a payment leaves can't change
// whether it is payable. That stops being true beside a source whose
// mana only some spells may spend. Eldrazi Temple's {C}{C} pays a
// colourless Eldrazi spell and nothing else, and its plain {C} pays
// anything. With the Temple and two Islands, a {1}{U} spell was paid with
// the Temple's {C} and an Island, and a held Eldrazi Mimic {2} was
// stranded: the two Islands pay the {1}{U} and leave the Temple's two for
// the Mimic. The same holds for Shrine of the Forsaken Gods, Cavern of
// Souls, Secluded Courtyard and Unclaimed Territory beside a held
// creature of the chosen type, and Myr Reservoir beside a held Myr.
//
// So a generic-only card is judged too when an untapped source the payer
// controls has restricted mana that may pay for it (heldRestricted). The
// judge then plans it under its own cast (restrictedWish, #7676), as it
// plans any held card beside restricted mana. Ordering only, within ADR
// 0136's bound: this changes which held cards are counted, never what a
// plan may spend.

// heldRestricted is the untapped restricted mana abilities a payer
// controls, read once per heldCardsFor call.
type heldRestricted struct {
	g          *Game
	controller uuid.UUID
	paid       uuid.UUID
	looked     bool
	sources    []heldRestrictedSource
}

type heldRestrictedSource struct {
	card    Card
	ability ManaAbilityShape
}

// admits reports whether restricted mana from an untapped source of the
// payer's may pay for casting `c` from `zone`, after the spell being paid
// for when there is one (as restrictedWish counts it).
//
// Caller must hold g.mu.
func (r *heldRestricted) admits(c Card, zone ZoneKind) bool {
	if !r.looked {
		r.looked = true
		for i := range r.g.Battlefield.Cards {
			src := &r.g.Battlefield.Cards[i]
			if src.Controller != r.controller || src.Tapped {
				continue
			}
			for _, a := range manaAbilitiesOf(src) {
				if manaAbilityRestricted(a) {
					r.sources = append(r.sources, heldRestrictedSource{card: *src, ability: a})
				}
			}
		}
	}
	if len(r.sources) == 0 {
		return false
	}
	c.Controller = r.controller
	ctx := r.g.WithSpellNumberForEffect(ManaSpendForCastFrom(c, zone).PaidBy(r.controller))
	if r.paid != uuid.Nil {
		ctx.SpellNumber++ // after the spell being paid for
	}
	if ctx.SourceOnly != 0 || ctx.NoMana {
		return false
	}
	for _, s := range r.sources {
		if r.g.autoTapAdmitsRestricted(r.controller, s.card, s.ability, &ctx) {
			return true
		}
	}
	return false
}
