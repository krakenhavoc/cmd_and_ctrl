package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stonebrow, Krosan Hero — Legendary Creature — Centaur Warrior {3}{R}{G}, 4/4
// (Time Spiral, #5596):
//
//	"Trample
//	 Whenever a creature you control with trample attacks, it gets +2/+2 until
//	 end of turn."
//
// Hooded Blightfang's per-attacker watch: a trigger for each attacking creature
// the controller controls that has trample, read through the layered view as it
// is declared (Stonebrow itself counts), boosting that creature if it is still
// on the battlefield as the trigger resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "5f7f553d-ec94-49e5-ba17-68126a94cdbd",
		Name:            "Stonebrow, Krosan Hero",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if !effects.AttackDeclaredByYou(ev, source.Controller) {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.IsCreature() && c.Controller == source.Controller && game.HasKeyword(&c, "trample")
			}, "Stonebrow, Krosan Hero — that creature gets +2/+2 until end of turn", func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil || !effects.OnBattlefield(g, item.Trigger.Event.CardID) {
					return nil
				}
				return effects.BoostUntilEOT{Target: item.Trigger.Event.CardID, Power: 2, Toughness: 2, Label: "Stonebrow, Krosan Hero — +2/+2 until end of turn"}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}
