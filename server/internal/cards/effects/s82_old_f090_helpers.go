package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f090_helpers.go — gap7 batch f090 (S82, #6479): the sacrifice clause
// Phyrexian Negator and Subversive Acolyte share, and Gem Bazaar's random
// colour.

// OldF090WhenThisIsDealtDamageSacrificeThatMany is "Whenever this creature is
// dealt damage, sacrifice that many permanents": one trigger per damage batch
// (CR 603.2c) carrying the total, and the controller sacrifices that many
// permanents of their choice, as many as they have (CR 701.21a).
func OldF090WhenThisIsDealtDamageSacrificeThatMany(label string) game.TriggeredAbility {
	return game.TriggeredAbility{
		Watches: []game.EventKind{game.EventDealDamage},
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return B35SelfWasDealtDamage(ev, source)
		},
		Key:        label,
		AtBatchEnd: ThatMuchDamage(),
		Effect: func(g *game.Game, item *game.StackItem) error {
			if item.Trigger == nil {
				return nil
			}
			B17PlayerSacrificesN(g, item.SourceCardID, item.Controller, item.Trigger.Event.Amount, label)
			return nil
		},
	}
}

// OldF090ChooseRandomColor is "choose a random color" for the permanent that
// is the source of the resolving ability or mana ability.
func OldF090ChooseRandomColor(g *game.Game, player, source uuid.UUID) error {
	g.ChooseRandomColorForEffect(player, source)
	return nil
}
