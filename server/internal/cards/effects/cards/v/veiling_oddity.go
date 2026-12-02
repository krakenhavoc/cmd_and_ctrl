package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Veiling Oddity — Creature — Illusion {3}{U}, 2/3 (Planar Chaos, S82, #5595):
//
//	"Suspend 4—{1}{U}
//	 When the last time counter is removed from this card while it's exiled,
//	 creatures can't be blocked this turn."
//
// Suspend is the shared special action with its two countdown triggers. The
// printed trigger watches the same counter event as suspend's free-cast
// trigger, from exile (InExile), so both go on the stack when the last
// counter comes off and the controller orders them (CR 603.3b). It resolves
// as Venser's "creatures can't be blocked this turn" (a mass restriction
// until end of turn).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "5297c493-59ec-43e9-9980-8ae03e3264d8",
		Name:           "Veiling Oddity",
		Completeness:   effects.CompletenessFull,
		SpecialActions: []game.SpecialAction{effects.Suspend(4, "{1}{U}")},
		Triggered: []game.TriggeredAbility{
			effects.InExile(effects.On(game.EventCounterPlaced, effects.OldD085LastTimeCounterRemoved,
				"Veiling Oddity — creatures can't be blocked this turn",
				func(g *game.Game, item *game.StackItem) error {
					return effects.RestrictUntilEOT{
						Scope:        game.ScopeCreatures,
						Restrictions: game.CantBeBlocked,
						Label:        "Veiling Oddity — creatures can't be blocked this turn",
					}.Apply(effects.NewContext(g, item))
				})),
		},
	})
}
