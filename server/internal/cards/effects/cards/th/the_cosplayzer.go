package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Cosplayzer — Legendary Creature — Shapeshifter {4}{U}, 0/0 (Unknown
// Event, S82 GAP9 h019, S9-10, #6479):
//
//	"You may have The Cosplayzer enter as a copy of any creature on the
//	 battlefield, except it has "The first time each turn an ability of
//	 this creature is activated or triggered, copy it. You may choose new
//	 targets for the copy" and the first letter of its name is Z."
//
// Clone's copy effect (CR 707.2) with two exceptions, both copiable
// values (CR 707.9a, 707.9b): the name's first letter becomes Z (so the
// legend rule sees a different name), and an ability grant carrying the
// quoted trigger. The trigger watches every activation of this object's
// abilities (mana abilities included) and every triggered ability of it
// put on the stack (EventTriggerPlaced, Aboleth Spawn's event), and fires
// only once each turn, so the first of them is copied (Rings of
// Brighthearth's copy, CR 707.10c's new targets). A mana ability never
// uses the stack, so when one is the first there is nothing to copy and
// the turn's chance is spent. Its own placement is never the first: it
// triggered on an earlier one.
//
// No simplification.
const cosplayzerGrant = "the-cosplayzer/copy-first-ability"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "6a82d247-749f-48ff-acad-414553f02fcd",
		Name:         "The Cosplayzer",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:  cosplayzerGrant,
			Text: "The first time each turn an ability of this creature is activated or triggered, copy it. You may choose new targets for the copy.",
			Triggered: []game.TriggeredAbility{
				effects.TriggersOnlyOnceEachTurn(effects.OnAny(
					[]game.EventKind{game.EventActivateAbility, game.EventManaAbilityActivated, game.EventTriggerPlaced},
					effects.AbilityOfThisActivatedOrTriggered,
					"The Cosplayzer — copy the first ability of this creature activated or triggered this turn",
					effects.CopyTheTriggeringAbility)),
			},
		}},
		Replacements: []game.ReplacementEffect{
			effects.EntersAsCopyOf(
				"The Cosplayzer",
				effects.AnyCreatureOnBattlefield,
				func(_ *game.ReplacementEvent, v *game.PrintedValues, _ *game.Game, _ *game.Card) {
					v.SetName(effects.FirstLetterZ(v.Name))
					v.GrantAbility(cosplayzerGrant)
				},
			),
		},
	})
}
