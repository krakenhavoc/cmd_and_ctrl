package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const theBloodbileSwarmBloodGrant = "the-bloodbile-swarm/blood"

// The Bloodbile Swarm — {3}{B}{R} Legendary Creature — Elemental Insect 6/6
// (Alchemy: Foundations, GAP9 batch h004, #6479):
//
//	"Ward—Sacrifice a Blood artifact.
//	 Other creatures are Blood artifacts in addition to their other types
//	 and have '{1}, {T}, Discard a card, Sacrifice this creature: Draw a
//	 card.'
//	 Whenever a player sacrifices a nontoken creature or discards a
//	 creature card, exile it. It perpetually gains prismatic. You may cast
//	 it until the end of your next turn."
//
// Ygra, Eater of All's shape with Blood for Food: the ward is
// Ward(WardSacrifice(…)) over a Blood artifact; the static is the layer-4
// type add (Artifact and the Blood subtype, CR 205.1b) and the layer-6 grant
// of the Blood ability as a bundle (ADR 0093). The trigger is Tergrid's one
// ability over two events (a sacrifice by any player, read as the permanent
// last existed, CR 603.10a; a discard of a creature card). It exiles the card
// from the graveyard it went to (CR 400.7; a card that went anywhere else is
// not found, CR 608.2b), the card perpetually gains prismatic (S8-34, the
// owner's Q16 a: "mana of any type can be spent to cast this spell"), and the
// Swarm's controller may cast it, not play it, from exile until the end of
// their next turn, paying its costs.
//
// No simplification.
func init() {
	otherCreatures := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.IsCreature() && target.InstanceID != source.InstanceID
	}
	effects.Register(effects.Spec{
		OracleID:     "0c6df20b-c553-4910-8d3b-570278cc967a",
		Name:         "The Bloodbile Swarm",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: theBloodbileSwarmBloodGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{1}, {T}, Discard a card, Sacrifice this creature: Draw a card.",
				Purpose: game.Purpose{Answers: game.AnswerSacOutlet, Draws: 1},
				Cost:    effects.Plus(effects.ManaCost("{1}"), effects.TapCost(), effects.DiscardACard(), effects.SacrificeThis()),
				Effect:  effects.Do(effects.DrawCards{N: 1}),
			}},
			Text: "{1}, {T}, Discard a card, Sacrifice this creature: Draw a card.",
		}},
		Static: []game.StaticAbility{
			{
				Label:     "Other creatures are Blood artifacts in addition to their other types and have \"{1}, {T}, Discard a card, Sacrifice this creature: Draw a card.\"",
				Layer:     game.Layer4Type,
				AppliesTo: otherCreatures,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					if !effects.EotHasType(c.Types, "Artifact") {
						c.Types = append(append([]string(nil), c.Types...), "Artifact")
					}
					if !effects.EotHasType(c.Subtypes, "Blood") {
						c.Subtypes = append(append([]string(nil), c.Subtypes...), "Blood")
					}
				},
			},
			effects.ContinuesFromEarlierLayer(effects.GrantAbilities(otherCreatures, theBloodbileSwarmBloodGrant)),
		},
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardSacrifice("a Blood artifact", effects.And(effects.Artifact(), effects.HasSubtype("Blood"))),
				"The Bloodbile Swarm — ward, sacrifice a Blood artifact"),
			effects.OnAny([]game.EventKind{game.EventSacrifice, game.EventDiscardCard},
				theBloodbileSwarmSacrificedOrDiscardedCreature,
				"The Bloodbile Swarm — exile it; it perpetually gains prismatic; you may cast it until the end of your next turn",
				theBloodbileSwarmExile),
		},
	})
}

// theBloodbileSwarmSacrificedOrDiscardedCreature is "a player sacrifices a
// nontoken creature or discards a creature card": any player, the sacrificed
// permanent judged as it last existed on the battlefield (CR 603.10a).
func theBloodbileSwarmSacrificedOrDiscardedCreature(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
	c, ok := g.LookupCardForEffect(ev.CardID)
	if !ok || effects.IsToken(c) {
		return false
	}
	switch ev.Kind {
	case game.EventSacrifice:
		return effects.LeftAsType(ev, c, "Creature")
	case game.EventDiscardCard:
		return c.HasCardType("Creature")
	}
	return false
}

// theBloodbileSwarmExile exiles the card from the graveyard it went to, gives
// it prismatic perpetually and lets the trigger's controller cast it until the
// end of their next turn.
func theBloodbileSwarmExile(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	ctx := effects.NewContext(g, item)
	id := item.Trigger.Event.CardID
	if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	return effects.ExileTarget{Target: id, ThenTail: ctx.Tail(theBloodbileSwarmExiled)}.Apply(ctx)
}

// theBloodbileSwarmExiled runs once the exile is done, with the card that
// actually went (none when a replacement sent it elsewhere): it perpetually
// gains prismatic and the Swarm's controller may cast it until the end of
// their next turn. An on-disk key: never renamed, never reused.
var theBloodbileSwarmExiled = effects.CardTail("then/the-bloodbile-swarm-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	g := ctx.Game
	for _, id := range o.IDs {
		if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneExile {
			continue
		}
		if err := effects.GainPrismatic(ctx, id); err != nil {
			return err
		}
		g.GrantCastPermissionOverCardForEffect(id, game.CastPermission{
			Player:   ctx.Controller(),
			Zone:     game.ZoneExile,
			CastOnly: true,
			Duration: g.UntilEndOfYourNextTurnDuration(ctx.Controller()),
			Label:    "The Bloodbile Swarm — you may cast it until the end of your next turn",
		})
	}
	return nil
})
