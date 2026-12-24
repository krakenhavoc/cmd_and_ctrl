package cardsr

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rayami, First of the Fallen — Legendary Creature — Vampire {1}{B}{G}{U},
// 5/4 (Commander 2019, S82 OLD batch 151, #5517, seam #5458):
//
//	"If a nontoken creature would die, exile that card with a blood counter
//	 on it instead.
//	 As long as an exiled creature card with a blood counter on it has
//	 flying, Rayami has flying. The same is true for first strike, double
//	 strike, deathtouch, haste, hexproof, indestructible, lifelink, menace,
//	 protection, reach, trample, and vigilance."
//
// The replacement is Ravenloft Adventurer's (Dauthi Voidwalker's
// ExileCounter shape, CR 614.1a) over every nontoken creature, whoever
// controls it: the creature never dies (CR 700.4) and the blood counter is
// on the card as it lands in exile. Rayami itself is one of them. A token
// still dies.
//
// The second ability is a layer 6 static of Rayami's own (CR 613.1f) that
// reads the creature cards in exile with a blood counter, whoever owns them
// and however they got there (game.KeywordsOfExiledCreatureCardsWithCounterLocked):
// each listed keyword one of them has, Rayami has; and every protection one
// of them has, with its quality (CR 702.16a). A card in exile has what it
// prints (and any keyword counter on it, CR 122.1b).
//
// No simplification.
const rayamiBlood = "blood"

// rayamiKeywords are the twelve keywords the static names, besides
// protection.
var rayamiKeywords = []string{
	"flying", "first strike", "double strike", "deathtouch", "haste", "hexproof",
	"indestructible", "lifelink", "menace", "reach", "trample", "vigilance",
}

func init() {
	effects.Register(effects.Spec{
		OracleID:     "f196ae91-be5c-461b-a69f-aecb538923b4",
		Name:         "Rayami, First of the Fallen",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches:     []game.EventKind{game.EventZoneMove},
			AppliesTo:   rayamiNontokenCreatureWouldDie,
			StopsDeaths: game.DeathStop{Whose: game.DeathStopAll, NontokenOnly: true},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.NewZone = game.ZoneExile
				ev.NewZoneOwner = uuid.Nil
				ev.ExileCounter = rayamiBlood
				return nil
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label: "Rayami, First of the Fallen: exile instead of dying, with a blood counter",
		}},
		Static: []game.StaticAbility{{
			Label:     "As long as an exiled creature card with a blood counter on it has flying, Rayami has flying. The same is true for first strike, double strike, deathtouch, haste, hexproof, indestructible, lifelink, menace, protection, reach, trample, and vigilance.",
			Layer:     game.Layer6Ability,
			AppliesTo: effects.SelfOnly,
			// A card leaving exile is a new object that no longer counts
			// (CR 400.7): the layers are recomputed on its way out.
			DependsOnExile: true,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, _ *game.Card) {
				for _, kw := range g.KeywordsOfExiledCreatureCardsWithCounterLocked(rayamiBlood, rayamiKeywords, true) {
					if !slices.Contains(c.Abilities, kw) {
						c.Abilities = append(c.Abilities, kw)
					}
				}
			},
		}},
	})
}

// rayamiNontokenCreatureWouldDie is "if a nontoken creature would die": a
// nontoken creature going from the battlefield to a graveyard, whoever
// controls it.
func rayamiNontokenCreatureWouldDie(ev *game.ReplacementEvent, g *game.Game, _ *game.Card) bool {
	if ev.Kind != game.RepEventMove || ev.OldZone != game.ZoneBattlefield || ev.NewZone != game.ZoneGraveyard {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsCreature() && !c.IsToken()
}
