package cardsd

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Death-Mask Duplicant — Artifact Creature — Shapeshifter {7}, 5/5 (Darksteel, S82 OLD, #5605):
//
//	"Imprint — {1}: Exile target creature card from your graveyard.
//	 As long as a card exiled with this creature has flying, this creature has
//	 flying. The same is true for fear, first strike, double strike, haste,
//	 landwalk, protection, and trample."
//
// The exile is linked to this creature as an object (CR 607.2a), so a Duplicant
// that left and came back reads none of it. The static is a layer 6 read of the
// creature cards exiled with it (game.KeywordsOfCreatureCardsExiledWithLocked):
// each named keyword the exiled cards print, every landwalk and every protection
// with its own quality. A card leaving exile is a new object and stops counting
// (CR 400.7), so the static declares DependsOnExile.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8bdaa661-861b-4f91-83ea-467e34e11cc3",
		Name:         "Death-Mask Duplicant",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Imprint — {1}: Exile target creature card from your graveyard.",
			Cost:    effects.ManaCost("{1}"),
			Targets: effects.TargetCardInGraveyard("target creature card from your graveyard", effects.Creature(), effects.YouOwn()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok || effects.SourceIsNewObject(g, item) {
					return nil
				}
				if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
					return nil
				}
				return effects.ExileTarget{Target: id, Linked: true}.Apply(ctx)
			},
		}},
		Static: []game.StaticAbility{{
			Label:          "As long as a card exiled with this creature has flying, this creature has flying. The same is true for fear, first strike, double strike, haste, landwalk, protection, and trample.",
			Layer:          game.Layer6Ability,
			AppliesTo:      effects.SelfOnly,
			DependsOnExile: true,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				ref := game.PermissionCardRef{ID: source.InstanceID, Epoch: source.ObjectEpoch}
				for _, kw := range g.KeywordsOfCreatureCardsExiledWithLocked(ref, deathMaskDuplicantKeywords, true, true) {
					if !slices.Contains(c.Abilities, kw) {
						c.Abilities = append(c.Abilities, kw)
					}
				}
			},
		}},
	})
}

// deathMaskDuplicantKeywords are the keywords the static names besides landwalk
// and protection.
var deathMaskDuplicantKeywords = []string{"flying", "fear", "first strike", "double strike", "haste", "trample"}
