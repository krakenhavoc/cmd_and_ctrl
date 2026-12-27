package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// War's Toll — Enchantment {3}{R} (Secret Lair Drop, S82 older-set gap c005, #5462):
//
//	"Whenever an opponent taps a land for mana, tap all lands that player
//	 controls.
//	 If a creature an opponent controls attacks, all creatures that opponent
//	 controls attack if able."
//
// The first line is Treasure Nabber's watch (EventManaAbilityActivated) narrowed
// to a land an opponent tapped; it is not a mana ability, so it uses the stack
// (CR 605.5a), and it taps every land that player controls as it resolves, the
// land just tapped included. The second line is a static attack requirement on
// each opponent's creature (CR 508.1d, IfAnOpponentsCreatureAttacksAllTheirCreaturesAttack).
//
// No simplification.
func init() {
	const label = "War's Toll — tap all lands that player controls"
	effects.Register(effects.Spec{
		OracleID:     "ba4e4afb-24bb-47de-aba8-89d21b11d45c",
		Name:         "War's Toll",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventManaAbilityActivated},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventManaAbilityActivated || ev.Source == uuid.Nil || ev.Actor == uuid.Nil ||
					source == nil || !g.IsOpponent(source.Controller, ev.Actor) { // tap73 (#8696): CR 102.3, a teammate is no opponent
					return false
				}
				c, ok := g.LookupCardForEffect(ev.Source)
				return ok && c.IsLand() && c.Tapped && effects.OnBattlefield(g, c.InstanceID)
			},
			Key: label,
			// tap55 (#8386, #8387): the auto-tapper ranks this tap as it costs.
			TapToll: game.TapToll{Loss: true, OpponentsOnly: true},
			Effect: func(g *game.Game, item *game.StackItem) error {
				player := effects.TriggeringActor(item)
				if player == uuid.Nil {
					return nil
				}
				var ids []uuid.UUID
				for _, c := range g.BattlefieldCardsForEffect() {
					if c.IsLand() && c.Controller == player && !c.Tapped {
						ids = append(ids, c.InstanceID)
					}
				}
				return effects.TapEach(effects.NewContext(g, item), ids)
			},
		}},
		Static: []game.StaticAbility{effects.IfAnOpponentsCreatureAttacksAllTheirCreaturesAttack()},
	})
}
