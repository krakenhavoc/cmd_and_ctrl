package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Eye of Singularity — World Enchantment {3}{W}:
//
//	"When this enchantment enters, destroy each permanent with the same
//	 name as another permanent, except for basic lands. They can't be
//	 regenerated.
//	 Whenever a permanent other than a basic land enters, destroy all
//	 other permanents with that name. They can't be regenerated."
//
// Two destructions, each one simultaneous sweep with regeneration
// ignored (CR 701.19c), through DestroyAllMatching, so indestructible
// permanents survive (CR 702.12b).
//
// "The same name" is the face-up name (CR 201.2): a face-down
// permanent has none (CR 708.2a), so it shares a name with nothing and
// its entry destroys nothing. The second trigger fires for the Eye's
// own entry too — it is a permanent other than a basic land — and
// reads the entering permanent's name as it resolves, or as it last
// existed once it has gone (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e13edf92-cdba-4c24-b81b-088b1554fde6",
		Name:         "Eye of Singularity",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Eye of Singularity — destroy each permanent that shares a name with another, except basic lands",
				effects.Do(effects.DestroyAllMatching{Match: eyeSharesANameWithAnother, CantBeRegenerated: true})),
			effects.On(game.EventETB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && !effects.IsBasicLand(c)
			}, "Eye of Singularity — destroy all other permanents with that name", eyeOfSingularityOnEntry),
		},
	})
}

// eyeSharesANameWithAnother is the entry sweep's predicate: a face-up
// permanent other than a basic land that another face-up permanent
// shares its name with.
func eyeSharesANameWithAnother(g *game.Game, _ uuid.UUID, c game.Card) bool {
	if effects.IsBasicLand(c) || c.FaceDownIsPermanent() {
		return false
	}
	for _, other := range g.BattlefieldCardsForEffect() {
		if other.InstanceID != c.InstanceID && !other.FaceDownIsPermanent() && effects.SameFaceUpName(other, c.Name) {
			return true
		}
	}
	return false
}

func eyeOfSingularityOnEntry(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	entered := ctx.Trigger().Event.CardID
	it, ok := ctx.TriggerSubjectInfo()
	if !ok || it.Characteristic.Name == "" {
		return nil
	}
	// The one that entered, come back as a new object, is another permanent
	// with that name.
	here := ctx.TriggerSubjectHere(entered)
	return effects.DestroyAllMatching{
		Match: func(_ *game.Game, _ uuid.UUID, other game.Card) bool {
			return (!here || other.InstanceID != entered) && !other.FaceDownIsPermanent() && effects.SameFaceUpName(other, it.Characteristic.Name)
		},
		CantBeRegenerated: true,
	}.Apply(ctx)
}
