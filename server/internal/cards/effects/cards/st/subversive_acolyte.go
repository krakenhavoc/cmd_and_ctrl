package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Subversive Acolyte — Creature — Human {1}{B}, 2/3 (Jumpstart: Historic
// Horizons, Alchemy):
//
//	"{2}, Pay 2 life: Choose one. Activate only once.
//	 • This creature becomes a Human Cleric. It gets +1/+1 and gains lifelink.
//	 • This creature becomes a Phyrexian. It gets +3/+2 and gains trample and
//	   'Whenever this creature is dealt damage, sacrifice that many
//	   permanents.'"
//
// The ability is spent once per permanent (OnlyOnce, CR 602.5b). Either mode
// is an effect with no duration, so it lasts while this is the same permanent
// (Evolved Sleeper's IndefiniteDuration pinned to the object): the creature
// types are replaced, the bonus is a layer-7 modification, and the keyword
// and the granted triggered ability (a catalog bundle, ADR 0093) come with
// it. The granted trigger is Phyrexian Negator's: one trigger per damage
// batch, sacrificing that many permanents of the controller's choice.
//
// No simplification.
func init() {
	const grant = "subversive-acolyte/sacrifice-that-many"
	becomes := func(label string, types []string, power, toughness int, keyword string, grants bool) func(item *game.StackItem, ctx *effects.Context, occurrence int) error {
		return func(item *game.StackItem, ctx *effects.Context, _ int) error {
			if !effects.SourceIsStillThisPermanent(ctx.Game, item) {
				return nil
			}
			mods := []game.Mod{
				game.SetCreatureTypesMod(ctx.TextSubtypes(types...)...),
				game.ModifyPTMod(power, toughness),
				game.AddKeywordsMod(keyword),
			}
			if grants {
				mods = append(mods, game.GrantAbilitiesMod(grant))
			}
			return effects.ScopedEffectFor{
				Target:   item.SourceCardID,
				Mods:     mods,
				Duration: ctx.Game.PinnedTo(game.IndefiniteDuration(), item.SourceCardID),
				Label:    label,
			}.Apply(ctx)
		}
	}
	effects.Register(effects.Spec{
		OracleID:     "df05d9e3-f045-4818-8eae-625e86453741",
		Name:         "Subversive Acolyte",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       grant,
			Text:      "Whenever this creature is dealt damage, sacrifice that many permanents.",
			Triggered: []game.TriggeredAbility{effects.OldF090WhenThisIsDealtDamageSacrificeThatMany("Subversive Acolyte — sacrifice that many permanents")},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:    "{2}, Pay 2 life: Choose one. Activate only once.",
			Purpose:  game.Purpose{Answers: game.AnswerPump},
			Cost:     effects.Plus(effects.ManaCost("{2}"), effects.PayLife(2)),
			OnlyOnce: true,
			Modes: effects.ChooseOne(
				effects.ModeDoing("This creature becomes a Human Cleric. It gets +1/+1 and gains lifelink.", nil,
					becomes("Subversive Acolyte — becomes a Human Cleric, +1/+1, lifelink", []string{"Human", "Cleric"}, 1, 1, "lifelink", false)),
				effects.ModeDoing("This creature becomes a Phyrexian. It gets +3/+2 and gains trample and \"Whenever this creature is dealt damage, sacrifice that many permanents.\"", nil,
					becomes("Subversive Acolyte — becomes a Phyrexian, +3/+2, trample, sacrifice that many permanents", []string{"Phyrexian"}, 3, 2, "trample", true)),
			),
		}},
	})
}
