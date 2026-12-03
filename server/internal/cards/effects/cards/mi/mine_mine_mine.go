package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mine, Mine, Mine! — Enchantment {4}{G}{G} (Unglued, gap7 f047, #6479):
//
//	"When this enchantment enters, each player puts their library into their
//	 hand.
//	 Players have no maximum hand size and don't lose the game for drawing
//	 from an empty library.
//	 Each player can't cast more than one spell each turn.
//	 When this enchantment leaves the battlefield, each player shuffles their
//	 hand and graveyard into their library."
//
// The enter trigger moves every card of every library to its owner's hand
// (not a draw: nothing triggers "whenever you draw"). "No maximum hand size"
// is Price of Knowledge's static. "Don't lose for drawing from an empty
// library" is a replacement on every player's draw from an empty library that
// does nothing, as Living Conundrum's skip does (CR 614.10): no draw happens,
// so the state-based loss (CR 704.5b) never sets. The spell limit is Rule of
// Law's. The leave trigger is Echo of Eons' shuffle of each player's hand and
// graveyard into their own library.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dc9da00f-7624-4926-8d75-fd945f1b8a29",
		Name:         "Mine, Mine, Mine!",
		Completeness: effects.CompletenessFull,
		HandSize:     []game.HandSizeStatic{effects.PlayersHaveNoMaxHandSize()},
		CastRestrictions: []game.CastRestriction{
			effects.EachPlayerMaxSpellsPerTurn(1, "Mine, Mine, Mine! — each player can't cast more than one spell each turn."),
		},
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventDrawCard},
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, _ *game.Card) bool {
				if ev.Kind != game.RepEventDraw || ev.DrawCount <= 0 {
					return false
				}
				p := g.PlayerByIDForEffect(ev.DrawPlayer)
				return p != nil && !p.Eliminated && p.Library.Size() == 0
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.Cancel()
				return nil
			},
			Controller: effects.DrawingPlayerControlsTheReplacement,
			Label:      "Mine, Mine, Mine!: a draw from an empty library does nothing",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Mine, Mine, Mine! — each player puts their library into their hand",
				func(g *game.Game, item *game.StackItem) error {
					for _, id := range effects.TablePlayers(effects.NewContext(g, item)) {
						p := g.PlayerByIDForEffect(id)
						if p == nil || p.Library == nil {
							continue
						}
						ids := make([]uuid.UUID, 0, len(p.Library.Cards))
						for _, c := range p.Library.Cards {
							ids = append(ids, c.InstanceID)
						}
						for _, cid := range ids {
							if err := g.BounceToHandForEffect(cid); err != nil {
								return err
							}
						}
					}
					return nil
				}),
			effects.WhenThisLeaves("Mine, Mine, Mine! — each player shuffles their hand and graveyard into their library",
				func(g *game.Game, item *game.StackItem) error {
					return effects.EchoOfEonsShuffleEach(g, effects.TablePlayers(effects.NewContext(g, item)), nil)
				}),
		},
	})
}
