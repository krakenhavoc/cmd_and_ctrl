package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wilson, Subtle Bear — Legendary Creature — Bear Warrior {1}{G}{U}, 3/3
// (Alchemy: Baldur's Gate, S82 GAP7 f115, #6479):
//
//	"Reach, trample
//	 Ward {2}
//	 Wilson, Subtle Bear can't be blocked.
//	 {1}{G}{U}, Exile Wilson from your graveyard: Target creature you
//	 control perpetually gains "This creature can't be blocked." Activate
//	 only as a sorcery."
//
// Ward {2} is the Ward trigger (Wilson, Refined Grizzly's) and "can't be
// blocked" a self restriction (Benthic Infiltrator's). The graveyard
// ability exiles this card as a cost and, as it resolves, puts a perpetual
// grant of the same restriction on the target's card, a bundle this card
// registers (ADR 0093, S7-04).
//
// No simplification.
const wilsonSubtleUnblockable = "wilson-subtle-bear/unblockable"

func init() {
	effects.Register(effects.Spec{
		OracleID:        "9b7a54d1-2bd3-423f-aebd-0285e3c6c7eb",
		Name:            "Wilson, Subtle Bear",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach", "trample"},
		Grants: []effects.AbilityGrant{{
			Key:    wilsonSubtleUnblockable,
			Static: []game.StaticAbility{effects.RestrictSelf(game.CantBeBlocked)},
			Text:   "This creature can't be blocked.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{2}"), "Wilson, Subtle Bear — ward {2}"),
		},
		Static: []game.StaticAbility{effects.RestrictSelf(game.CantBeBlocked)},
		Activated: []effects.ActivatedAbility{
			effects.Gap7WilsonGraveyardAbility("{1}{G}{U}, Exile Wilson from your graveyard: Target creature you control perpetually gains \"This creature can't be blocked.\" Activate only as a sorcery.", "{1}{G}{U}",
				func(g *game.Game, id uuid.UUID) error {
					return g.PerpetuallyModifyForEffect(id, "Wilson, Subtle Bear", game.GrantAbilitiesMod(wilsonSubtleUnblockable))
				}),
		},
	})
}
