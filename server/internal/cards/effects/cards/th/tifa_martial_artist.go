package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tifa, Martial Artist — Legendary Creature — Human Monk {1}{R}{G}{W},
// 4/4 (#3656):
//
//	"Melee (Whenever this creature attacks, it gets +1/+1 until end of
//	 turn for each opponent you attacked this combat.)
//	 Whenever one or more creatures you control with power 7 or greater
//	 deal combat damage to a player, untap all creatures you control. If
//	 it's the first combat phase of your turn, there is an additional
//	 combat phase after this phase."
//
// Melee is written out as its own attack trigger (it predates the engine
// keyword, melee.go, and the row is kept so a trigger already on the stack
// keeps its catalog ref). It counts the opponents attacked this combat as
// the engine's melee does (Game.OpponentsAttackedThisCombat), read as the
// trigger resolves, and Tifa gets that many +1/+1. The count is the combat's
// attack records: a creature put onto the battlefield attacking (Shredder's
// copies) never "attacked" (CR 508.4) and adds no one, an attack on a
// planeswalker or battle counts no player, and an attacker that has since
// left combat still counts (#9904). The damage trigger is the
// shared one-per-player shape over power 7 or greater, read off the
// damage source. The extra combat is added only in the turn's first
// combat phase, so an added phase does not add another.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0836c8d1-c453-4a3a-a52a-eb66839b8542",
		Name:         "Tifa, Martial Artist",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Tifa, Martial Artist — Melee: +1/+1 until end of turn for each opponent you attacked this combat",
				func(g *game.Game, item *game.StackItem) error {
					n := g.OpponentsAttackedThisCombat(item.Controller)
					if n == 0 || !effects.OnBattlefield(g, item.SourceCardID) {
						return nil
					}
					return effects.BoostUntilEOT{Target: item.SourceCardID, Power: n, Toughness: n, Label: "Tifa, Martial Artist — Melee"}.Apply(effects.NewContext(g, item))
				}),
			effects.WheneverOneOrMoreCreaturesYouControlDealCombatDamageToAPlayer(effects.PowerGE(7),
				"Tifa, Martial Artist — untap all creatures you control; if it's the first combat phase of your turn, an additional combat phase",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := (effects.UntapAllCreaturesYouControl{}).Apply(ctx); err != nil {
						return err
					}
					if !g.IsFirstCombatPhaseForEffect() {
						return nil
					}
					return effects.ExtraCombatAfterThisPhase().Apply(ctx)
				}),
		},
	})
}
