package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Souls of the Faultless — Creature — Spirit {W}{B}{B}, 0/4 (Guildpact):
//
//	"Defender
//	 Whenever this creature is dealt combat damage, you gain that much life
//	 and attacking player loses that much life."
//
// Brash Taunter's trigger waiting for the damage to finish, so the TOTAL of
// the combat damage it was dealt is "that much" (CR 120.3, CR 510.2). It
// triggers on combat damage only; damage from a spell does not. The attacking
// player is the player whose creatures attacked, the active player (CR 506.2),
// who loses the life. Under shared team turns it is the controller of the
// attacker that dealt the damage; if both players' did, the Souls' controller
// chooses one (CR 805.10c). The Souls' controller gains the life whether or not it
// survived the damage.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "5a12e989-d6bc-441e-88dd-779e68a9fee3",
		Name:            "Souls of the Faultless",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Combat && effects.B35SelfWasDealtDamage(ev, source)
			},
			Key:        "Souls of the Faultless — you gain that much life and attacking player loses that much life",
			AtBatchEnd: effects.ThatMuchDamage(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil || item.Trigger.Event.Amount <= 0 {
					return nil
				}
				n := item.Trigger.Event.Amount
				ctx := effects.NewContext(g, item)
				if err := (effects.GainLife{Amount: n}).Apply(ctx); err != nil {
					return err
				}
				return soulsOfTheFaultlessDrain.ApplyAmong(ctx, effects.AttackingPlayersOf(g, soulsOfTheFaultlessDamagers(g, item)...),
					"Souls of the Faultless — choose the attacking player who loses the life", game.ControlForHarm)
			},
		}},
	})
}

// soulsOfTheFaultlessDamagers is every creature that dealt the Souls the
// combat damage the trigger counts.
func soulsOfTheFaultlessDamagers(g *game.Game, item *game.StackItem) []uuid.UUID {
	first := item.Trigger.Event
	out := []uuid.UUID{first.Source}
	for _, ev := range g.EventsThisTurn() {
		if ev.Kind == game.EventDealDamage && ev.Combat && ev.Batch == first.Batch && ev.Target == first.Target && ev.Source != first.Source {
			out = append(out, ev.Source)
		}
	}
	return out
}

// soulsOfTheFaultlessDrain is the attacking player's life loss. An on-disk
// key: never renamed, never reused.
var soulsOfTheFaultlessDrain = effects.TheActivePlayerThen("option-pick/souls-of-the-faultless-attacking-player", func(ctx *effects.Context, attacking uuid.UUID) error {
	n := ctx.Trigger().Event.Amount
	if p := ctx.Game.PlayerByIDForEffect(attacking); p == nil || p.Eliminated || n <= 0 {
		return nil
	}
	return ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), attacking, -n)
})
