package cardssy

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Talon Gates — Plane — Dominaria (Planechase; S82 GAP9 seam S9-02, batch
// h008, #6479):
//
//	"Any time you could cast a sorcery, you may exile a nonland card from
//	 your hand with X time counters on it, where X is its mana value. If the
//	 exiled card doesn't have suspend, it gains suspend. (At the beginning of
//	 its owner's upkeep, they remove a time counter. When the last is
//	 removed, the player may cast it without paying its mana cost. If it's a
//	 creature, it has haste.)
//	 Whenever chaos ensues, remove two time counters from each suspended card
//	 you own."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. The first
// ability is a special action the plane grants (CR 116.2f's shape, seam
// S9-02): a SpecialActionGrant of suspend in the hand, SuspendAtManaValue,
// offered on each nonland card in the planar controller's hand at sorcery
// timing whatever the card's own casting window, for no cost
// (game.handSuspendGrantOffersLocked). The card goes to exile with its mana
// value in time counters ({X} is 0) and gains suspend if it has none
// (GainSuspendExileTail); a card that prints suspend keeps its own offer
// beside this one. A card of mana value 0 is exiled with no time counter:
// it has suspend but is not suspended (CR 702.62b), as the text gives it.
//
// The chaos ability removes up to two time counters from each suspended
// card the planar controller owns, the set read as it resolves; removing
// the last one triggers that card's suspend cast (CR 702.62a).
//
// No simplification.
func init() {
	const name = "Talon Gates"
	effects.Register(effects.Spec{
		OracleID:     "c85d3740-8c8d-4fef-ad33-a6f446b883ac",
		Name:         name,
		Completeness: effects.CompletenessFull,
		SpecialActionGrants: []game.SpecialActionGrant{{
			Kind:               game.SpecialActionSuspend,
			Zone:               game.ZoneHand,
			Nonland:            true,
			SuspendAtManaValue: true,
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues(name+" — remove two time counters from each suspended card you own",
				func(g *game.Game, item *game.StackItem) error {
					var ids []uuid.UUID
					if g.Exile != nil {
						for _, c := range g.Exile.Cards {
							if c.Owner == item.Controller && game.CardIsSuspended(c) && game.CardHasSuspend(c) {
								ids = append(ids, c.InstanceID)
							}
						}
					}
					for _, id := range ids {
						c, ok := g.LookupCardForEffect(id)
						if !ok {
							continue
						}
						n := min(2, c.Counters[game.CounterTime])
						if n <= 0 {
							continue
						}
						if err := g.AddCounterByForEffect(item.Controller, id, game.CounterTime, -n); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
