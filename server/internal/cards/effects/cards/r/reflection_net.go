package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// reflectionNetExileKey is the exiling trigger's key, the row the copy ability
// reads its linked cards from (CR 607.2a). An on-disk identity: never renamed.
const reflectionNetExileKey = "Reflection Net — exile target creature until Reflection Net leaves the battlefield"

// Reflection Net — Artifact {1}{W}{U} (Alchemy: Lost Caverns of Ixalan, S82
// GAP7 f096, #6479):
//
//	"Flash
//	 When Reflection Net enters, exile target creature until Reflection Net
//	 leaves the battlefield.
//	 {2}: Target creature you control becomes a copy of a creature card exiled
//	 with Reflection Net. Activate only as a sorcery and only once."
//
// Assimilation Aegis's exile and copy: the exile is linked to this object
// (CR 607.2a), returns the creature if the Net leaves (CR 610.3), and the
// copy has no stated duration (CR 611.2a), so it lasts while the creature
// stays on the battlefield. With two or more creature cards exiled with it
// the controller chooses one each time it resolves; with none the creature
// stays as it was. The ability is sorcery-speed and once per object
// (Activation record, CR 400.7: a Net that left and came back is a new one).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "150bb637-4250-42bf-af23-3eb52da89967",
		Name:            "Reflection Net",
		Purpose:         game.Purpose{Answers: game.AnswerRemove},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(
				effects.WhenThisEnters(reflectionNetExileKey, func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind == game.TargetCard {
							return effects.ExileUntil{
								Target:     t.ID,
								ThisLeaves: true,
								Linked:     true,
								Label:      "Reflection Net — the exiled creature returns when Reflection Net leaves the battlefield",
							}.Apply(ctx)
						}
					}
					return nil
				}),
				effects.TargetCreature("target creature")), game.Purpose{ExilesUntilLeaves: true}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:        "{2}: Target creature you control becomes a copy of a creature card exiled with Reflection Net. Activate only as a sorcery and only once.",
			Cost:         effects.ManaCost("{2}"),
			SorcerySpeed: true,
			OnlyOnce:     true,
			Targets:      effects.TargetCreature("target creature you control", effects.YouControl()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				return effects.BecomeCopyOfExiledWith{
					Target:   id,
					Row:      reflectionNetExileKey,
					Match:    func(c game.Card) bool { return c.IsCreature() },
					Duration: effects.CopyIndefinite,
					Question: "Reflection Net — choose a creature card exiled with it; the creature becomes a copy of it",
					Label:    "Reflection Net",
				}.Apply(ctx)
			},
		}},
	})
}
