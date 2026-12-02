package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d092_helpers.go — S82 gap batch d092 (Future Sight, #5594).

// OldD092NonlandPermanentOrSuspendedCard is "target nonland permanent or
// suspended card" (Venser's Diffusion): a nonland permanent, or a card in exile
// that has suspend and a time counter on it (CR 702.62b). Mode "any" with no
// players lets the picker reach the battlefield and exile.
func OldD092NonlandPermanentOrSuspendedCard() *game.TargetSpec {
	return &game.TargetSpec{
		Mode:  "any",
		Label: "target nonland permanent or suspended card",
		Zones: []game.ZoneKind{game.ZoneBattlefield, game.ZoneExile},
		CardOK: func(_ *game.Game, _ uuid.UUID, c game.Card, zone game.ZoneKind) bool {
			switch zone {
			case game.ZoneBattlefield:
				return !c.IsLand()
			case game.ZoneExile:
				return game.CardHasSuspend(c) && c.Counters[game.CounterTime] > 0
			}
			return false
		},
		Min: 1, Max: 1,
	}
}

// OldD092CreaturesYouControlCantBeTargetedThisTurn is "creatures you control
// can't be the targets of spells or abilities your opponents control this
// turn" (Veilstone Amulet): a live-rule record over the controller's creatures
// (CR 611.2c: it changes no characteristic, so a creature that arrives later
// this turn is covered too). Not hexproof: spells and abilities controlled by
// the resolving ability's controller's opponents are refused, triggered ones
// included.
func OldD092CreaturesYouControlCantBeTargetedThisTurn(label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		g.RegisterScopedRuleEffectForEffect(item.SourceCardID, game.ScopeYourCreatures, item.Controller,
			[]game.Mod{game.CantBeTargetedByOpponentsMod()}, g.UntilEndOfTurnDuration(), label)
		return nil
	}
}
