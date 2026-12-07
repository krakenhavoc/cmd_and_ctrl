package cardsv

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Viconia, Disciple of Rebirth — Legendary Creature — Elf Cleric
// {1}{W}{B}, 3/4 (Alchemy Horizons: Baldur's Gate; S82 GAP8 batch g060,
// seam S8-34, #6479), the white specialization of Viconia, Nightsinger's
// Disciple:
//
//	"When this creature specializes, conjure a duplicate of target creature
//	 card exiled with this creature into your hand. The duplicate
//	 perpetually gains prismatic. If it has mana value 3 or less, you may
//	 put it onto the battlefield.
//	 {1}: Exile target card from a graveyard."
//
// The family's shared pieces (s82_gap8_g060_viconia_helpers.go). The
// duplicate's mana value is read in the hand (a perpetual cost change
// counts); only that card is offered for the put.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d402cfff-6245-436c-b39b-61cb62c17e4f",
		Name:         "Viconia, Disciple of Rebirth",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.ViconiaExileFromAGraveyard()},
		Triggered: []game.TriggeredAbility{
			effects.ViconiaWhenThisSpecializesDuplicate("Viconia, Disciple of Rebirth — conjure a duplicate of target creature card exiled with it; if its mana value is 3 or less, you may put it onto the battlefield",
				func(ctx *effects.Context, dups []game.Card) error {
					if len(dups) == 0 || dups[0].ManaValue() > 3 {
						return nil
					}
					dup := dups[0].InstanceID
					return effects.PutFromHandOntoBattlefield{
						Optional: true,
						Match:    func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.InstanceID == dup },
						Label:    "Viconia, Disciple of Rebirth — you may put the duplicate onto the battlefield",
					}.Apply(ctx)
				}),
		},
	})
}
