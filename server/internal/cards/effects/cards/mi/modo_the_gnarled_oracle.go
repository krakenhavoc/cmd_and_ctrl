package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// M'Odo, the Gnarled Oracle — Legendary Creature — Zombie Elf Wizard
// {B}{U}{G}, 0/3 (Unknown Event playtest, gap7 f045, #6479):
//
//	"Eminence — {X}, Discard a card: Target player reveals cards from the
//	 top of their library until they reveal a creature card with mana value
//	 X or less. Put that card onto the battlefield under your control, then
//	 that player shuffles the rest into their library. Activate only if
//	 M'Odo, the Gnarled Oracle is on the battlefield or in the command
//	 zone."
//
// The ability functions from both zones (Zones, as Derevi's does from the
// command zone alone). X is announced with the activation and read as it
// resolves. The target player's library is revealed down to the first
// creature card, tokens never counting (CR 108.2); the card enters under
// the ability's controller, who "puts" it (CR 110.2a), and the revealed
// cards, still in that library, are shuffled with it — the shuffle happens
// even when no creature card qualified.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8579ff4f-6e23-47dd-bae6-06e827644b20",
		Name:         "M'Odo, the Gnarled Oracle",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Activated: []effects.ActivatedAbility{{
			Label:   "Eminence — {X}, Discard a card: Target player reveals cards from the top of their library until they reveal a creature card with mana value X or less. Put that card onto the battlefield under your control, then that player shuffles the rest into their library. Activate only if M'Odo, the Gnarled Oracle is on the battlefield or in the command zone.",
			Cost:    effects.Plus(effects.ManaCost("{X}"), effects.DiscardACard()),
			Zones:   []game.ZoneKind{game.ZoneBattlefield, game.ZoneCommand},
			Targets: effects.TargetPlayer("target player"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				target, ok := effects.FirstLegalPlayerTarget(ctx)
				if !ok {
					return nil
				}
				x := ctx.X()
				run, hit := effects.RevealUntil(ctx, target, func(c game.Card) bool { return c.IsCreature() && c.ManaValue() <= x },
					"M'Odo, the Gnarled Oracle — reveal until a creature card with mana value X or less")
				return effects.PutFromLibraryOntoBattlefield{
					Player:       ctx.Controller(),
					LibraryOwner: target,
					Cards:        run,
					Match:        func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return hit != uuid.Nil && c.InstanceID == hit },
					All:          true,
					ThenCarry:    []uuid.UUID{target},
					ThenTail:     modoShuffleTheRest,
				}.Apply(ctx)
			},
		}},
	})
}

// modoShuffleTheRest is "then that player shuffles the rest into their
// library": the target player, carried as data. An on-disk key.
var modoShuffleTheRest = effects.PutFromLibraryTailCarrying("modo-the-gnarled-oracle/shuffle-the-rest", 1,
	func(ctx *effects.Context, res effects.PutFromLibraryResult) error {
		if len(res.Carry) == 0 {
			return nil
		}
		return ctx.Game.ShuffleLibraryForEffect(res.Carry[0])
	})
