package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Black Tulip — Artifact {0} (Unknown Event, S82 gap batch f052, #6479):
//
//	"{T}, Exile Black Tulip: Add three mana of any one color. You can't
//	 activate this ability until you've begun your sixth turn of the game.
//	 (Keep track if this is in your deck!)"
//
// Abyssal Lotus's mana ability: tap and exile it as the cost (CR 605.1a, 118.3)
// for three mana of one color, the colour chosen as it resolves. "Begun your
// sixth turn" is the controller's own turn count, the turns that seat has
// begun, extra turns included (Player.TurnsBegun, the count every "your Nth
// turn" reads), so it is refused on the first five turns and on the sixth only
// once that turn has begun. The parenthesis is reminder text for a deck
// builder and does nothing in a game.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4055732b-b1c9-407c-b04c-d73951a77ac4",
		Name:         "Black Tulip",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Zones:    []game.ZoneKind{game.ZoneBattlefield},
			Cost:     effects.ManaAbilityCost{Tap: true, ExileSelf: true},
			Produced: effects.OneColorOfAmount(3),
			Label:    "{T}, Exile Black Tulip: Add three mana of any one color. You can't activate this ability until you've begun your sixth turn of the game.",
			Condition: func(g *game.Game, controller, _ uuid.UUID) bool {
				p := g.PlayerByIDForEffect(controller)
				return p != nil && p.TurnsBegun >= 6
			},
		}},
	})
}
