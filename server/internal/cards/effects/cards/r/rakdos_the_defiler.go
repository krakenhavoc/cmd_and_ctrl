package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rakdos the Defiler — Legendary Creature — Demon {2}{B}{B}{R}{R}, 7/6
// (Dissension, S82 gap batch d074, #5598):
//
//	"Flying, trample
//	 Whenever Rakdos attacks, sacrifice half the non-Demon permanents you
//	 control, rounded up.
//	 Whenever Rakdos deals combat damage to a player, that player sacrifices
//	 half the non-Demon permanents they control of their choice, rounded up."
//
// Fraying Omnipotence's count, worked out as the ability resolves: half of the
// non-Demon permanents the player controls then (Demon read through the layers,
// so a changeling counts as one), rounded up, each sacrificed by its owner's
// choice one at a time (CR 701.21). Rakdos is a Demon and never counted nor
// asked for. The attack trigger's player is Rakdos's controller; the damage
// trigger's is the player it hit.
//
// No simplification.
func init() {
	const name = "Rakdos the Defiler"
	effects.Register(effects.Spec{
		OracleID:        "789bf406-38f0-4888-b2ff-c4a95ac79283",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "trample"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks(name+" — sacrifice half the non-Demon permanents you control, rounded up",
				func(g *game.Game, item *game.StackItem) error {
					return sacrificeHalfTheNonDemonPermanents(effects.NewContext(g, item), item.Controller)
				}),
			effects.TriggerEdictOf(game.EdictEventTarget, effects.WheneverThisDealsCombatDamageToAPlayer(name+" — that player sacrifices half the non-Demon permanents they control, rounded up",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					return sacrificeHalfTheNonDemonPermanents(effects.NewContext(g, item), item.Trigger.Event.Target)
				})),
		},
	})
}

// sacrificeHalfTheNonDemonPermanents asks `player` for half (rounded up) of the
// non-Demon permanents they control now, one sacrifice at a time.
func sacrificeHalfTheNonDemonPermanents(ctx *effects.Context, player uuid.UUID) error {
	if p := ctx.PlayerByID(player); p == nil || p.Eliminated {
		return nil
	}
	nonDemon := effects.Not(effects.HasSubtype("Demon"))
	owed := (len(effects.PermanentsControlledByMatching(ctx.Game, player, nonDemon)) + 1) / 2
	if owed <= 0 {
		return nil
	}
	asks := make([]uuid.UUID, owed)
	for i := range asks {
		asks[i] = player
	}
	ctx.Game.PlayersSacrificeForEffect(ctx.Source(), asks, effects.SacrificeSpec("a non-Demon permanent", nonDemon),
		"Rakdos the Defiler — sacrifice half the non-Demon permanents you control, rounded up")
	return nil
}
