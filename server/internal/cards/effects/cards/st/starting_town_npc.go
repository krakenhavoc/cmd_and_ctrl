package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Starting Town NPC — Creature — Human Peasant {2}{G}, 3/3 (Mystery Booster
// 2 playtest card, S82 GAP11 k009, seam S11-09):
//
//	"Each creature card in your hand has a {1}{G} Adventure sorcery named
//	 Fetch Herbs with 'You gain 2 life.' (You may cast it as the Adventure
//	 for {1}{G}. Then exile it, and you may cast the creature later from
//	 exile.)
//	 Each creature card you cast from exile enters the battlefield with an
//	 additional +1/+1 counter on it."
//
// The granted Adventure is a cast-as declaration (game.CastAsGrantedAdventure,
// game/cast_as_adventure.go): the "Cast as Fetch Herbs" row on a creature
// card in your hand stamps it as the green sorcery — Adventure Fetch Herbs,
// {1}{G} (CR 715.3b: only the Adventure's characteristics), and the cast that
// follows is that spell. As it resolves you gain 2 life and the card is
// exiled, and you may cast the creature later from exile (CR 715.3d). A
// declaration you don't follow with the cast is undone when you pass
// priority. A creature card that prints its own Adventure keeps it beside
// this one.
//
// The second ability is a replacement on the creature spell that resolves
// (CR 614.1c): a creature card you cast from exile, by any permission,
// enters with an additional +1/+1 counter, so the Adventurer you cast later
// gets it while Starting Town NPC is on the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "88309ff4-a49f-4a16-b3ac-4fc1710e5223",
		Name:         "Starting Town NPC",
		Completeness: effects.CompletenessFull,
		CastAs: []game.CastAsPermission{{
			Label:    "Cast as Fetch Herbs (Adventure) {1}{G}",
			Text:     "Each creature card in your hand has a {1}{G} Adventure sorcery named Fetch Herbs with \"You gain 2 life.\"",
			Who:      game.CastAsYou,
			To:       game.CastAsGrantedAdventure,
			CardType: "creature",
			FromHand: true,
			Adventure: &game.GrantedAdventure{
				Name:     "Fetch Herbs",
				ManaCost: "{1}{G}",
				TypeLine: "Sorcery — Adventure",
				Key:      startingTownNPCFetchHerbs,
			},
		}},
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventZoneMove},
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if ev.Kind != game.RepEventMove || ev.NewZone != game.ZoneBattlefield || src == nil {
					return false
				}
				zone, caster, ok := g.EntrySpellCastFromForEffect(ev)
				if !ok || zone != game.ZoneExile || caster != src.Controller {
					return false
				}
				entering, ok := g.LookupCardForEffect(ev.CardID)
				return ok && entering.IsCreature()
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.AddCounterAtETB(game.CounterPlusOne, 1)
				return nil
			},
			Modification: game.ModifyEntersWithCounters(game.CounterPlusOne, 1),
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label: "Starting Town NPC: each creature card you cast from exile enters with an additional +1/+1 counter on it",
		}},
	})
	// Fetch Herbs, the granted Adventure's own row: "You gain 2 life."
	effects.Register(effects.Spec{
		OracleID:     startingTownNPCFetchHerbs,
		Name:         "Fetch Herbs",
		Completeness: effects.CompletenessFull,
		OnResolve:    effects.ResolveSteps(effects.GainLife{Amount: 2}),
	})
}

// startingTownNPCFetchHerbs is the catalog key of the granted Adventure.
// An on-disk key (a stamped card's OracleID): never renamed, never reused.
const startingTownNPCFetchHerbs = "88309ff4-a49f-4a16-b3ac-4fc1710e5223#fetch-herbs"
