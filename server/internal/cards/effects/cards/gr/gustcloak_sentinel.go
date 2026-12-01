package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gustcloak Sentinel — Creature — Human Soldier {2}{W}{W}, 3/3 (Duel Decks:
// Divine vs. Demonic, S82 OLD gap batch c017, #5562):
//
//	"Whenever this creature becomes blocked, you may untap it and remove it
//	 from combat."
//
// Port Inspector's once-per-attacker "becomes blocked" event, optional as it
// resolves (CR 603.5). Accepting untaps the Sentinel and removes it from
// combat (CR 506.4), if it is still the object that triggered (CR 400.7).
//
// No simplification.
func init() {
	const name = "Gustcloak Sentinel"
	effects.Register(effects.Spec{
		OracleID:     "715b4a12-a392-411b-935b-7bd64a270421",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.On(game.EventBecomesBlocked, effects.ThisBecameBlockedEvent,
				name+" — you may untap it and remove it from combat",
				func(g *game.Game, item *game.StackItem) error {
					if !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					id := item.SourceCardID
					if err := g.UntapTargetForEffect(id); err != nil {
						return err
					}
					return g.RemoveFromCombatForEffect(id)
				}),
				name+" — untap it and remove it from combat?"),
		},
	})
}
