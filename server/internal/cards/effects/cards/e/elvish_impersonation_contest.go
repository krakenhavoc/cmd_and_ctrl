package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Elvish Impersonation Contest — Plane — Las Vegas (Unknown Event
// playtest):
//
//	"Whenever you planeswalk here and at the beginning of your upkeep,
//	 create an Elvish Impersonators token. (It's a {3}{G} Elf creature with
//	 "As this creature enters, roll a six-sided die twice. Its base power
//	 becomes the first result and its base toughness becomes the second
//	 result.")
//	 Thank you very much — Whenever Chaos ensues, target Elvish
//	 Impersonators becomes a 6/6. Its controller creates a Treasure token."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. The token is
// one the reminder text describes in full (S82 seams S8-36 and S9-01, Q18
// (a)): named Elvish Impersonators, mana cost {3}{G} (so green, mana value
// 4, CR 105.2, 202.3), an Elf creature, with S8-05's entry roll as a
// replacement under its token key, so it rolls its base power and
// toughness however it enters.
//
// "Target Elvish Impersonators" is a permanent with that name (the card
// Elvish Impersonators or this token). "Becomes a 6/6" sets its base power
// and toughness (layer 7b, CR 613.4b) with no end, for as long as that
// object is on the battlefield; "its controller" is the target's as the
// ability resolves.
//
// No simplification.
func init() {
	const oracle = "23a1cd82-75bc-4e3b-bbab-8a1ca9b9be88"
	token := effects.RegisterSelfDefinedToken(oracle, effects.TokenTemplate{
		Slug: "elvish-impersonation-contest-impersonators",
		Card: game.Card{
			Name: elvishImpersonatorsName, TypeLine: "Token Creature — Elf", ManaCost: "{3}{G}", Colors: []string{"G"},
		},
		Text:         elvishImpersonatorsRollText,
		Replacements: []game.ReplacementEffect{elvishImpersonatorsRoll()},
	})
	create := effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Elvish Impersonation Contest — create an Elvish Impersonators token",
		effects.Do(effects.CreateToken{Template: token, N: 1}))
	chaos := effects.Targeting(effects.WheneverChaosEnsues("Thank you very much — Elvish Impersonation Contest — target Elvish Impersonators becomes a 6/6; its controller creates a Treasure token",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			id := effects.FirstLegalBattlefieldTarget(ctx)
			if id == uuid.Nil {
				return nil
			}
			c, ok := g.LookupCardForEffect(id)
			if !ok {
				return nil
			}
			if err := (effects.ScopedEffectFor{
				Target: id, Mods: game.SetBasePTMods(6, 6),
				Duration: g.PinnedTo(game.IndefiniteDuration(), id),
				Label:    "Elvish Impersonation Contest — becomes a 6/6",
			}).Apply(ctx); err != nil {
				return err
			}
			return g.CreateTokenForEffect(c.Controller, ctx.TextToken(effects.TreasureToken()), 1)
		}),
		effects.TargetPermanent("target Elvish Impersonators", effects.NamedCard(elvishImpersonatorsName)))
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "Elvish Impersonation Contest",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{create, chaos},
	})
}

// elvishImpersonatorsName is the name the Elvish Impersonation Contest
// cards give their tokens, the name of the Unhinged card.
const elvishImpersonatorsName = "Elvish Impersonators"

const elvishImpersonatorsRollText = "As this creature enters, roll a six-sided die twice. Its base power becomes the first result and its base toughness becomes the second result."

// elvishImpersonatorsRoll is the tokens' "As this creature enters, roll a
// six-sided die twice ..." (S8-05's entry roll, as the card Elvish
// Impersonators has it).
func elvishImpersonatorsRoll() game.ReplacementEffect {
	return effects.SelfEntersRolling(elvishImpersonatorsRollText, game.EntryRoll{Sides: 6, N: 2, BasePT: true})
}
