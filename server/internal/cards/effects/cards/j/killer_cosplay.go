package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Killer Cosplay — {G} Artifact — Equipment (Unfinity, GAP8 batch g009,
// #6479):
//
//	"Whenever this Equipment becomes attached to a creature, choose a
//	 creature card name with an identical mana cost. That creature becomes a
//	 copy of the card with the chosen name until this Equipment becomes
//	 unattached from it.
//	 Equip {3}"
//
// The trigger is Blade of Shared Souls' attach trigger. As it resolves, its
// controller chooses among the catalog creature cards whose printed mana
// cost is identical to that creature's (symbol for symbol, CR 202.1), the
// closed vocabulary of seam S8-03: the card named is then copied, and the
// owner's Q2 a makes the C2 catalog the pool of cards from outside the game.
// The creature becomes a copy of that card's catalog template (CR 707.2,
// 707.13) for as long as this Equipment stays attached to it
// (CopyWhileSourceAttached, CR 611.2b): if it is already unattached, or the
// creature has left, as the name is chosen, nothing happens. No
// simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b6117038-b491-448a-ac06-f9fa618eb7ac",
		Name:         "Killer Cosplay",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttach, effects.ThisBecameAttachedToACreature,
				"Killer Cosplay — choose a creature card name with an identical mana cost; that creature becomes a copy of it until this Equipment becomes unattached from it",
				killerCosplayChoose),
		},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{3}")},
	})
}

// killerCosplayChoose asks for the name, reading the creature's mana cost as
// the ability resolves.
func killerCosplayChoose(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if item.Trigger == nil {
		return nil
	}
	creature := item.Trigger.Event.Target
	c, ok := g.LookupCardForEffect(creature)
	if !ok || !effects.OnBattlefield(g, creature) {
		return nil
	}
	then := ctx.Tail(killerCosplayNamed)
	then.Carry = []uuid.UUID{creature}
	effects.ChooseCatalogCardName(ctx, killerCosplayFilter(c.ManaCost),
		"Killer Cosplay — choose a creature card name with the mana cost "+killerCosplayCost(c.ManaCost), then)
	return nil
}

func killerCosplayFilter(cost string) game.CatalogCardFilter {
	return game.CatalogCardFilter{CardType: "creature", ManaCost: cost, HasManaCost: true}
}

func killerCosplayCost(cost string) string {
	if cost == "" {
		return "(no mana cost)"
	}
	return cost
}

// killerCosplayNamed makes the creature a copy of the named card while this
// Equipment stays attached to it. The tail's Word is the chosen name, one of
// the prompt's closed vocabulary; Carry is the creature. An on-disk key:
// never renamed, never reused.
var killerCosplayNamed = effects.CardTail("card-name/killer-cosplay-copy", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 {
		return nil
	}
	creature := o.Tail.Carry[0]
	t, ok := effects.CatalogTemplateNamed(o.Tail.Word, game.CatalogCardFilter{CardType: "creature"})
	if !ok {
		return nil
	}
	v := game.SingleFacedCopiableValuesOf(t)
	return effects.BecomeCopy{
		Targets:  []uuid.UUID{creature},
		Values:   &v,
		Duration: effects.CopyWhileSourceAttached,
		Label:    "Killer Cosplay — a copy of " + t.PublicName() + " until this Equipment becomes unattached from it",
	}.Apply(ctx)
})
