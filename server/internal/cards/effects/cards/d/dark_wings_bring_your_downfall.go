package cardsd

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dark Wings Bring Your Downfall — Ongoing Scheme (Duskmourn Commander,
// GAP7 batch f214, seam S7-19, ADR 0231):
//
//	"(An ongoing scheme remains face up until it's abandoned.)
//	 Whenever you attack, create a 5/5 black Demon creature token with
//	 flying that's tapped and attacking.
//	 At the beginning of each end step, if two or more creatures died
//	 under your control this turn, abandon this scheme."
//
// "Whenever you attack" is once per attack declaration (War Effort's
// shape); the Demon attacks a player or planeswalker the archenemy
// chooses (CR 508.4), the one the declaration attacked preferred. The end
// step trigger checks the archenemy's tally of creatures that died under
// their control this turn as it triggers and again as it resolves (CR
// 603.4), at every player's end step.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0302df0a-0c8e-4b50-8c31-ae37c82a15d5",
		Name:         "Dark Wings Bring Your Downfall",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.OncePerBatch(effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.AttackDeclaredByYou(ev, source.Controller)
			}, "Dark Wings Bring Your Downfall — create a 5/5 black Demon with flying, tapped and attacking",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CreateTokensAttackingYourChoice{
						Template: effects.TokenCard("5/5 black Demon with flying"),
						N:        1,
						Tapped:   true,
						Prefer:   effects.TriggerAttackTarget(item),
						Label:    "Dark Wings Bring Your Downfall",
					}.Apply(effects.NewContext(g, item))
				})),
			effects.On(game.EventBeginEndStep, func(_ game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return darkWingsTwoDied(g, source.Controller)
			}, "Dark Wings Bring Your Downfall — abandon this scheme",
				func(g *game.Game, item *game.StackItem) error {
					if darkWingsTwoDied(g, item.Controller) {
						effects.AbandonThisScheme(g, item)
					}
					return nil
				}),
		},
	})
}

// darkWingsTwoDied is "two or more creatures died under your control this
// turn".
func darkWingsTwoDied(g *game.Game, you uuid.UUID) bool {
	return g.TurnTallyFor(you).CreaturesDied >= 2
}
