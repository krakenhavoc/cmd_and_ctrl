package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ambling Stormshell — Creature — Turtle {3}{U}{U}, 5/9 (Tarkir:
// Dragonstorm, #4463):
//
//	"Ward {2}
//	 Whenever this creature attacks, put three stun counters on it and
//	 draw three cards. (If a permanent with a stun counter would become
//	 untapped, remove one from it instead.)
//	 Whenever you cast a Turtle spell, untap this creature."
//
// Ward is the shared trigger. The attack trigger puts the counters on the
// Stormshell only while it is still on the battlefield, and draws the
// three cards either way. Stun counters are the engine's untap
// replacement (CR 122.1d), applied wherever a permanent would untap, so
// the Turtle trigger's untap removes a stun counter instead while one is
// there.
//
// The attack trigger declares its draw (Fires self_attacks, Draws 3): a
// bot reads it before it declares the Stormshell, since three draws from
// a library of two lose the game (CR 704.5b; #7563).
//
// No simplification.
func init() {
	attack := effects.WheneverThisAttacks("Ambling Stormshell — put three stun counters on it and draw three cards",
		effects.Do(effects.CounterOnThis{Kind: game.CounterStun, N: 3}, effects.DrawCards{N: 3}))
	attack.Purpose = game.Purpose{Fires: game.FiresSelfAttacks, Draws: 3}
	effects.Register(effects.Spec{
		OracleID:     "75070eaf-c931-46e5-9aa1-b849e33580c6",
		Name:         "Ambling Stormshell",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{2}"), "Ambling Stormshell — ward {2}"),
			attack,
			effects.WheneverYouCast(effects.Subtype("Turtle"), "Ambling Stormshell — untap this creature",
				func(g *game.Game, item *game.StackItem) error {
					return effects.UntapTarget{Target: item.SourceCardID}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
