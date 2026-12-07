package cardsri

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Runeblade Raiser — Creature — Human Warrior {B}, 2/1 (Alchemy: Tarkir:
// Dragonstorm, S82 GAP8 g005, #6479):
//
//	"This creature enters tapped.
//	 When this creature dies, return it to the battlefield under its owner's
//	 control. It perpetually loses this ability."
//
// The return is Presumed Dead's: only the card that died, still in its
// graveyard, comes back, under its owner's control and tapped (its own entry
// replacement). "It perpetually loses this ability" is S8-01's perpetual
// loss of one own row: the dies trigger (triggered row 0) is switched off in
// layer 6 on the permanent that came back (own_ability_removal.go), so it
// dies for good the next time. A card that did not come back loses nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "86f730e9-8fcd-46cc-a93a-e7aa81ea0256",
		Name:         "Runeblade Raiser",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Runeblade Raiser — return it to the battlefield under its owner's control; it perpetually loses this ability",
				func(g *game.Game, item *game.StackItem) error {
					z := g.FindCardZoneForEffect(item.SourceCardID)
					if z == nil || z.Kind != game.ZoneGraveyard || !effects.SameGraveyardObject(z, item) {
						return nil
					}
					return g.ReturnFromGraveyardToBattlefieldKeyedForEffect(item.SourceCardID, uuid.Nil, false,
						game.KeyedTail{Ref: runebladeRaiserReturned})
				}),
		},
	})
}

// runebladeRaiserReturned is "It perpetually loses this ability", for the
// permanent that came back.
var runebladeRaiserReturned = game.RegisterTail("runeblade-raiser/loses-dies-return", func(g *game.Game, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if err := g.PerpetuallyModifyForEffect(id, "Runeblade Raiser", game.LoseOwnAbilityMod(game.AbilitySlotTriggered, 0)); err != nil {
			return err
		}
	}
	return nil
})
