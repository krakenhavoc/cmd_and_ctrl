package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Haakon, Stromgald Scourge Avatar — Vanguard (MTGO Vanguard, S82 gap8
// g053, S8-32):
//
//	"Pay 1 life: You may cast target creature card in your graveyard this
//	 turn.
//	 Whenever you cast a creature spell from your graveyard, it becomes a
//	 black Zombie Knight.
//	 If a Zombie Knight would be put into your graveyard from the
//	 battlefield, exile it instead."
//
// A vanguard (ADR 0232): its abilities work from its owner's command zone,
// and "you" is its owner. The activation is Zul Ashur's permission for
// this turn. The trigger changes the spell as it resolves (CR 205.1b:
// "becomes a Zombie Knight" replaces its creature types, and black
// replaces its colours) with no duration: one record pinned to the spell,
// which hands it to the permanent the spell becomes (CR 400.7a,
// game.ModifySpellForEffect), so the creature stays a black Zombie Knight
// while it is that object. The replacement watches any Zombie Knight
// going from the battlefield to your graveyard (a card goes to its
// owner's graveyard, so a Zombie Knight you own).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3f8db031-27c8-4051-a221-3c7d20695ce6",
		Name:         "Haakon, Stromgald Scourge Avatar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Pay 1 life: You may cast target creature card in your graveyard this turn.",
			Zones:   effects.VanguardZone,
			Cost:    effects.PayLife(1),
			Targets: effects.TargetCardInGraveyard("target creature card in your graveyard", effects.Creature(), effects.YouOwn()),
			Effect:  effects.NeoB09MayCastFromGraveyardThisTurn("Haakon, Stromgald Scourge Avatar"),
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, haakonCreatureSpellFromYourGraveyard,
				"Haakon, Stromgald Scourge Avatar — it becomes a black Zombie Knight",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					g.ModifySpellForEffect(ctx.Source(), ctx.Trigger().Event.CardID,
						[]game.Mod{game.SetColorsMod(ctx.TextColor("B")), game.SetCreatureTypesMod(ctx.TextSubtypes("Zombie", "Knight")...)},
						game.IndefiniteDuration(), "Haakon, Stromgald Scourge Avatar — it becomes a black Zombie Knight")
					return nil
				}),
		},
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventZoneMove},
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if ev.Kind != game.RepEventMove || ev.OldZone != game.ZoneBattlefield || ev.NewZone != game.ZoneGraveyard {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.Owner == src.Controller && c.HasSubtype(src.TextSubtype("Zombie")) && c.HasSubtype(src.TextSubtype("Knight"))
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.NewZone = game.ZoneExile
				ev.NewZoneOwner = uuid.Nil
				return nil
			},
			Modification: game.ModifyExileInstead(),
			StopsDeaths:  game.DeathStop{Whose: game.DeathStopYours},
			Controller:   func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID { return src.Controller },
			Label:        "Haakon, Stromgald Scourge Avatar: exile a Zombie Knight instead of putting it into your graveyard",
		}},
	})
}

// haakonCreatureSpellFromYourGraveyard is "Whenever you cast a creature
// spell from your graveyard".
func haakonCreatureSpellFromYourGraveyard(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
	if !effects.YouCastASpellFromYourGraveyard(ev, source, lki, g) {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsCreature()
}
