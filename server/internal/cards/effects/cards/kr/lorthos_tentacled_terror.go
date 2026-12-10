package cardskr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lorthos, Tentacled Terror — Legendary Creature — Octopus {6}{U}{U}, 8/8 (Unknown Event playtest):
//
//	"Mono Eminence — As the game begins, if Lorthos is your commander and your deck's color identity is mono-blue, your
//	 starting hand size becomes 8. (You draw 8 cards and your maximum hand size is 8.)
//	 Whenever Lorthos attacks, tap all permanents your opponent controls.
//	 Partner (You can have two commanders if both have partner.)"
//
// The first line is a commander's start-of-game rule (game.ConspiracyPregame.CommanderMonoColor, game/conspiracy_pregame.go):
// the deal and every mulligan's new hand draw 8, and the owner's maximum hand size is 8 from then on, a player-level
// grant that stays when Lorthos leaves the command zone. It applies only while Lorthos is a commander in the command
// zone as the game begins and the combined colour identity of the owner's commanders is exactly blue (CR 903.4): a
// partner of another colour switches it off. "Your opponent" is singular, so the permanents tapped are those of the
// player Lorthos is attacking (the controller of the planeswalker or battle it attacks, CR 506.3d), the Jangling
// Automaton reading of an attack trigger's one opponent.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "eb2e1d45-31de-4b4a-995e-2663b5e4a85b",
		Name:            "Lorthos, Tentacled Terror",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"partner"},
		Pregame:         &game.ConspiracyPregame{StartingHandSize: 8, CommanderMonoColor: "U"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Lorthos — tap all permanents your opponent controls",
				func(g *game.Game, item *game.StackItem) error {
					defender := effects.DefendingPlayerOfAttack(g, item.Trigger.Event)
					if defender == uuid.Nil {
						return nil
					}
					ctx := effects.NewContext(g, item)
					var ids []uuid.UUID
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller == defender && !c.Tapped {
							ids = append(ids, c.InstanceID)
						}
					}
					for _, id := range ids {
						if err := (effects.TapTarget{Target: id}).Apply(ctx.AsGroupMember()); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
