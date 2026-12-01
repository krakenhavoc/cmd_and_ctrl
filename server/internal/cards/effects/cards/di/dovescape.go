package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dovescape — Enchantment {3}{W/U}{W/U}{W/U} (Secret Lair Drop):
//
//	"({W/U} can be paid with either {W} or {U}.)
//	 Whenever a player casts a noncreature spell, counter that spell. That player
//	 creates X 1/1 white and blue Bird creature tokens with flying, where X is the
//	 spell's mana value."
//
// One trigger on every noncreature cast by any player (Medusa's condition, any
// caster). It reads the spell's mana value, announced X counted, before it
// counters it (CR 202.3e, CR 608.2h: by last-known information if the spell has
// left the stack in response), counters it (a spell that can't be countered stays
// on the stack, but its caster still gets the Birds), then the CASTER, not
// Dovescape's controller, creates the tokens.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d9f4af37-c85e-44ab-9fea-3c67e2f3cf27",
		Name:         "Dovescape",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.APlayerCastsANoncreatureSpell,
				"Dovescape — counter that spell; that player creates X 1/1 white and blue Bird creature tokens with flying",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					ev := ctx.Trigger().Event
					mv, _ := g.LastKnownSpellManaValueForEffect(ev.CardID)
					if err := (effects.CounterTarget{StackID: ev.CardID}).Apply(ctx); err != nil {
						return err
					}
					if mv <= 0 || g.PlayerByIDForEffect(ev.Actor) == nil {
						return nil
					}
					return effects.CreateToken{Controller: ev.Actor, Template: effects.TokenCard("1/1 white and blue Bird with flying"), N: mv}.Apply(ctx)
				}),
		},
	})
}
