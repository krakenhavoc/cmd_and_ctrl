package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Julian Bashir, Frontier Doctor — Legendary Creature — Human Doctor
// {2}{W}, 1/1 (Star Trek Commander, #4974):
//
//	"Seek out — Whenever you draw your second card each turn, put a +1/+1
//	 counter on Julian Bashir.
//	 Whenever Julian Bashir attacks, return target creature card with mana
//	 value X or less from your graveyard to the battlefield, where X is
//	 Julian Bashir's power."
//
// Seek out is an ability word: the trigger is Atlantean Cavalry's (the
// turn's draw tally reads exactly two on the second draw, so it fires
// once a turn). The attack trigger is Winter Soldier's: the mana-value
// bound is data on the clause (RelativeToSource with
// ManaValueNoGreaterThanPower), judged against Bashir's power through the
// layers as the target is chosen and again as the ability resolves (CR
// 608.2b), and against his last-known power once he has left (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bbc8c2b4-9949-416f-a722-b1645eff64d7",
		Name:         "Julian Bashir, Frontier Doctor",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouDrawOnly(effects.On(game.EventDrawCard, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B41DrewYourSecondCardThisTurn(ev, source, g)
			}, "Julian Bashir — seek out: put a +1/+1 counter on Julian Bashir",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1}))),
			effects.Targeting(
				effects.On(game.EventAttack, effects.ThisAttacked,
					"Julian Bashir — return target creature card with mana value X or less from your graveyard to the battlefield, where X is his power",
					effects.ReturnFirstLegalGraveyardTargetToBattlefield),
				effects.RelativeToSource(
					effects.TargetCardInGraveyard("target creature card with mana value X or less from your graveyard, where X is Julian Bashir's power",
						effects.Creature(), effects.YouOwn()),
					effects.ManaValueNoGreaterThanPower())),
		},
	})
}
