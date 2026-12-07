package cardsdi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Don't Worry About It — Enchantment — Aura {1}{G}{U} (Mystery Booster 2
// playtest; S82 GAP9 seam S9-04, batch h011, #6479):
//
//	"Enchant card in your hand (This Aura remains on the battlefield. If you
//	 play enchanted card or it otherwise leaves your hand, put this Aura into
//	 the graveyard.)
//	 Enchanted card costs {1} less to cast.
//	 When you cast enchanted card, copy it."
//
// An Aura attached to a card off the battlefield (ADR 0154's relation, seam
// S9-04): its enchant clause targets a card in its caster's own hand, and
// AttachForEffect admits that host because the clause lists the hand. The
// link is pinned to that object (CR 400.7), so once the card is played or
// otherwise leaves the hand, or the Aura's controller no longer owns the
// hand it is in, the Aura is illegal and goes to its owner's graveyard
// (CR 704.5m), as the reminder text says. The hand stays hidden: the card's
// characteristics reach only those who know it; the table sees which card
// in the hand it is, as it would in paper.
//
// The cost reduction is a cost modifier on the battlefield Aura that
// applies to the spell whose card is the enchanted one. The cast trigger
// fires as that card is cast (the Aura is still attached; the state-based
// check that buries it runs after) and copies the spell from last-known
// information (CR 608.2h: it names, does not target), the copy controlled
// by the Aura's controller, with no new targets (CR 707.10c).
//
// No simplification.
func init() {
	const name = "Don't Worry About It"
	enchanted := func(aura game.Card, id uuid.UUID) bool {
		return aura.AttachedTo.Kind == game.TargetCard && id != uuid.Nil && aura.AttachedTo.ID == id
	}
	effects.Register(effects.Spec{
		OracleID:     "ff57cf4a-be86-4ef6-9165-dc1e2324615e",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Targets: &game.TargetSpec{
			Mode:  "card_in_your_hand",
			Label: "enchant card in your hand",
			Zones: []game.ZoneKind{game.ZoneHand},
			CardOK: func(_ *game.Game, caster uuid.UUID, c game.Card, zone game.ZoneKind) bool {
				return zone == game.ZoneHand && c.Owner == caster
			},
			Min: 1, Max: 1,
		},
		Purpose: game.Purpose{Aura: game.AuraBenefit},
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, name+" — enchanted card costs {1} less to cast", func(q game.CostQuery) bool {
				return enchanted(q.Source, q.Card.InstanceID)
			}),
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Actor == source.Controller && enchanted(*source, ev.CardID)
			}, name+" — copy the enchanted card's spell",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.CopySpell{StackID: ctx.Trigger().Event.CardID, Controller: item.Controller, FromLastKnown: true}.Apply(ctx)
				}),
		},
	})
}
