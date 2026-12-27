package cardsap

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Azorius Traffic Enforcement — Creature — Human Soldier {2}{W}, 2/3 (Unknown
// Event, S82 gap batch f051, #6479):
//
//	"Creatures opponents control entering the battlefield don't cause backup
//	 abilities to trigger.
//	 At the beginning of your combat step, detain target creature with backup or
//	 vehicle an opponent controls. (Until your next turn, that permanent can't
//	 attack or block and its activated abilities can't be activated.)"
//
// The first line is a trigger suppressor (CR 603.2, Hushbringer's family)
// narrowed to the one ability: an enter event whose subject is a creature an
// opponent of this permanent's controller controls, asked about a trigger that is
// a backup ability (the row's keyword, TriggeredAbility.Keyword). Other enter
// abilities of that creature still trigger.
//
// The target is a permanent an opponent controls that is a Vehicle or a creature
// with backup: "creature with backup or vehicle" is read as "[creature with
// backup] or [Vehicle]", so an uncrewed Vehicle may be detained (which also stops
// it being crewed, an activated ability). Detain is the pinned restriction
// (CR 701.35a) over the permanent chosen.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ac069d94-75df-47b1-85aa-1e9081d40b84",
		Name:         "Azorius Traffic Enforcement",
		Completeness: effects.CompletenessFull,
		TriggerSuppressors: []game.TriggerSuppressor{{
			Label:    "Azorius Traffic Enforcement",
			RowLabel: "Creatures opponents control entering the battlefield don't cause backup abilities to trigger.",
			Suppresses: func(g *game.Game, q game.TriggerSuppressionQuery) bool {
				return q.HasSubject && effects.IsEntering(q.Event) && q.Ability != nil && q.Ability.Keyword == game.KeywordBackup &&
					slices.Contains(q.SubjectLKI.Types, "Creature") && q.SubjectLKI.Controller != uuid.Nil &&
					g.IsOpponent(q.SuppressorLKI.Controller, q.SubjectLKI.Controller)
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.AtBeginningOfYourCombat("Azorius Traffic Enforcement — detain target creature with backup or Vehicle an opponent controls",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						id, ok := effects.B16FirstLegalTargetCard(ctx)
						if !ok {
							return nil
						}
						return effects.Detain{
							Match: func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.InstanceID == id },
							Label: "Azorius Traffic Enforcement — detain",
						}.Apply(ctx)
					}),
				effects.TargetPermanent("target creature with backup or Vehicle an opponent controls",
					effects.And(effects.OpponentControls(), effects.Or(effects.And(effects.Creature(), func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return game.HasBackup(c) }), effects.HasSubtype("Vehicle"))))),
		},
	})
}
