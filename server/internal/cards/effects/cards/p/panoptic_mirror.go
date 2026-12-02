package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Panoptic Mirror — Artifact {5} (Darksteel, S82 OLD gap batch d066, #5605):
//
//	"Imprint — {X}, {T}: You may exile an instant or sorcery card with mana
//	 value X from your hand.
//	 At the beginning of your upkeep, you may copy a card exiled with this
//	 artifact. If you do, you may cast the copy without paying its mana cost."
//
// Isochron Scepter's linked exile and free copy-and-cast. The imprint is an
// activated ability whose X is announced and read as it resolves: the choose-cards
// pick is over the instants and sorceries of exactly that mana value in the hand,
// with a floor of zero for the "may", and the pick is exiled linked to the Mirror
// object (CR 607.2a). The upkeep trigger copies a card exiled with this object
// (any of them, when it holds several) and offers the free cast (CR 707.12).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "505cb78d-b292-4d16-b3f2-110164b4cc93",
		Name:         "Panoptic Mirror",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}, {T}: You may exile an instant or sorcery card with mana value X from your hand.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{X}"), effects.TapCost()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.OldD066MirrorImprint(g, item, ctx.X())
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.AtYourUpkeep("Panoptic Mirror — you may copy a card exiled with it and cast the copy without paying its mana cost",
				effects.CopyExiledWithAndCast),
				"Panoptic Mirror — copy a card exiled with it?"),
		},
	})
}
