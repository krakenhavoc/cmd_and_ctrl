package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Weatherseed Totem — Artifact {3} (Time Spiral, #5596):
//
//	"{T}: Add {G}.
//	 {2}{G}{G}{G}: This artifact becomes a 5/3 green Treefolk artifact
//	 creature with trample until end of turn.
//	 When this artifact is put into a graveyard from the battlefield, if it
//	 was a creature, return this card to its owner's hand."
//
// The trigger is "put into a graveyard from the battlefield" (the engine's
// died-to-graveyard test, CR 700.4), with the printed intervening "if it was a
// creature" read off the Totem's last-known types (CR 603.10a, LeftAsType): a
// Totem that was only an artifact does not trigger.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5d19c68d-6eb8-4b34-9f31-c26931e59670",
		Name:         "Weatherseed Totem",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{G}",
			Label:    "Add {G}",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{G}{G}{G}: This artifact becomes a 5/3 green Treefolk artifact creature with trample until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerAnimate, EmptyWhen: game.EmptyWithoutCombat},
			Cost:    effects.ManaCost("{2}{G}{G}{G}"),
			Effect:  weatherseedTotemAnimate,
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.CardDied(ev, source) && effects.LeftAsType(ev, *source, "creature")
			}, "Weatherseed Totem — return this card to its owner's hand", effects.Do(effects.ReturnDiedThisToHand{})),
		},
	})
}

// weatherseedTotemAnimate makes the Totem a 5/3 green Treefolk artifact
// creature with trample until end of turn, if it is still the permanent the
// ability came from: one layered record at one timestamp (CR 613.7), pinned to
// this object so a Totem flickered in response stays an artifact (CR 400.7).
func weatherseedTotemAnimate(g *game.Game, item *game.StackItem) error {
	if !effects.SourceIsStillThisPermanent(g, item) {
		return nil
	}
	ctx := effects.NewContext(g, item)
	return effects.ScopedEffectFor{
		Target: item.SourceCardID,
		Mods: append([]game.Mod{
			game.AddTypesMod("Artifact", "Creature"),
			game.AddSubtypesMod(ctx.TextSubtypes("Treefolk")...),
			game.SetColorsMod(ctx.TextColors("G")...),
			game.AddKeywordsMod("trample"),
		}, game.SetBasePTMods(5, 3)...),
		Duration: effects.DurationUntilEndOfTurn(ctx),
		Label:    "Weatherseed Totem — becomes a 5/3 green Treefolk artifact creature",
	}.Apply(ctx)
}
