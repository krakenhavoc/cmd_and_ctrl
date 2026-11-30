package cardsj

import (
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jihad — Enchantment {W}{W}{W} (Arabian Nights, S82 OLD batch 893, #5641):
//
//	"As this enchantment enters, choose a color and an opponent.
//	 White creatures get +2/+1 as long as the chosen player controls a nontoken permanent of the
//	 chosen color.
//	 When the chosen player controls no nontoken permanents of the chosen color, sacrifice this
//	 enchantment."
//
// Both choices are made as it enters, as Call to Arms makes them, and stored on the permanent. The
// bonus is a layer 7c static over every white creature, whoever controls it. The sacrifice is a
// CR 603.8 state trigger that waits for both choices: an unchosen colour or player holds nothing.
// A chosen player who has left the game controls nothing, so it is sacrificed.
//
// No simplification.
func init() {
	chosen := effects.S82OldB893ChosenPlayerAndColor
	effects.Register(effects.Spec{
		OracleID:     "b18b9869-8490-4875-a5bb-484c3299f2c5",
		Name:         "Jihad",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.S82OldB893ChooseColorAndOpponentAsEnters("Jihad"),
		Static: []game.StaticAbility{{
			Label: "White creatures get +2/+1 as long as the chosen player controls a nontoken permanent of the chosen color.",
			Layer: game.Layer7PT, SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
				if !target.IsCreature() || !slices.Contains(target.EffectiveColors(), "W") {
					return false
				}
				player, color, ok := chosen(g, source)
				return ok && effects.S82OldB893ControlsNontokenPermanentOfColor(g, player, color)
			},
			Apply: effects.PumpBy(2, 1),
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenState("Jihad — sacrifice it", func(g *game.Game, source *game.Card, _ uuid.UUID) bool {
				player, color, ok := chosen(g, source)
				return ok && !effects.S82OldB893ControlsNontokenPermanentOfColor(g, player, strings.ToUpper(color))
			}, effects.SacrificeThisIfStillOnBattlefield),
		},
	})
}
