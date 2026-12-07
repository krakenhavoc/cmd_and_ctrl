package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Five Stages of Grief — Enchantment — Saga {5} (Unknown Event, S82 gap8
// g003, #6479):
//
//	"I Denial — Until your next turn, noncreature spells cost {2} more to cast.
//	 II Anger — Goad target creature.
//	 III Bargaining — Each player sacrifices an artifact, enchantment, or token.
//	 IV Depression — Target creature loses all abilities until your next turn.
//	 Create a Food token.
//	 V Acceptance — The next spell you cast has epic."
//
// I is a timed cost record for every caster, the controller included
// (game.ModNoncreatureSpellsCostMore, read by the cast pricer; a spell is
// noncreature by its types as cast, CR 205.2a). II is the sandbox's goad (CR
// 701.15). III is an edict each player answers for themselves, one permanent
// that is an artifact, an enchantment or a token (APNAP, sacrificed together).
// IV removes the target's abilities until the controller's next turn begins
// (CR 613.1f) and makes a Food even when the target went away. V is a promise
// spent by the next spell the controller casts, which gives that spell epic
// (CR 702.50): a granted epic is applied as the spell begins to resolve
// (game.grantedEpicSpellLocked), with the same ban and upkeep copies as a
// printed one. The promise has no end but the cast.
//
// No simplification.
var fiveStagesGrantsEpic = game.RegisterCastFollowUp("s82-gap8-g003/five-stages-of-grief-epic", func(g *game.Game, f game.CastFollowUp) error {
	g.GrantKeywordsToSpellForEffect(f.Source, f.Spell, []string{"epic"}, game.IndefiniteDuration(), "The Five Stages of Grief — Acceptance: it has epic")
	return nil
})

func init() {
	const name = "The Five Stages of Grief"
	chapter := func(n int, text string) string {
		return name + " — " + [...]string{"", "I", "II", "III", "IV", "V"}[n] + ": " + text
	}
	effects.Register(effects.Spec{
		OracleID:     "a8ed25e1-b95c-469e-865f-738b09a7f56f",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.ChapterTrigger(1, chapter(1, "until your next turn, noncreature spells cost {2} more to cast"),
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					g.RegisterScopedRuleEffectForEffect(ctx.Source(), game.ScopeGame, ctx.Controller(),
						[]game.Mod{game.NoncreatureSpellsCostMoreMod(2)},
						effects.DurationUntilYourNextTurn(ctx, ctx.Controller()),
						name+" — noncreature spells cost {2} more to cast")
					return nil
				}),
			effects.ChapterTriggerTargeting(2, chapter(2, "goad target creature"), effects.TargetCreature("target creature"),
				func(g *game.Game, item *game.StackItem) error {
					id, ok := effects.B16FirstLegalTargetCard(effects.NewContext(g, item))
					if !ok {
						return nil
					}
					effects.B33Goad(g, id, item.Controller)
					return nil
				}),
			effects.ChapterTrigger(3, chapter(3, "each player sacrifices an artifact, enchantment, or token"),
				effects.Do(effects.EachPlayerSacrifices{
					Match: effects.Or(effects.Artifact(), effects.Enchantment(), effects.IsTokenPredicate()),
					Label: "an artifact, enchantment, or token",
				})),
			effects.ChapterTriggerTargeting(4, chapter(4, "target creature loses all abilities until your next turn; create a Food token"),
				effects.TargetCreature("target creature"),
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if id, ok := effects.B16FirstLegalTargetCard(ctx); ok {
						if err := (effects.ScopedEffectFor{
							Target:   id,
							Mods:     []game.Mod{game.LoseAllAbilitiesMod()},
							Duration: effects.DurationUntilYourNextTurn(ctx, ctx.Controller()),
							Label:    name + " — it loses all abilities until your next turn",
						}).Apply(ctx); err != nil {
							return err
						}
					}
					return effects.CreateToken{Template: effects.RuleDefinedToken(effects.FoodToken()), N: 1}.Apply(ctx)
				}),
			effects.ChapterTrigger(5, chapter(5, "the next spell you cast has epic"),
				effects.Do(effects.GrantNextSpellPromise{From: name, NoExpiry: true, Promise: game.NextSpellPromise{
					FollowUp: fiveStagesGrantsEpic,
					Text:     "The next spell you cast has epic.",
				}})),
		},
	})
}
