package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Prophet of the Planeswalker — Creature — Human Cleric {1}{W}, 1/4
// (Alchemy: Aetherdrift / FRA, S8-31, #6479):
//
//	"When this creature enters, you may behold a planeswalker. If you do,
//	 it perpetually gains "Loyalty abilities of this planeswalker cost an
//	 additional [+1] to activate.""
//
// To behold a planeswalker is to choose a planeswalker you control or
// reveal a planeswalker card from your hand (CR 701.4a): one prompt over
// both, up to one card; a card from the hand is revealed. The beheld card
// perpetually gains the addition (game.ModPerpetualLoyaltyCostAdd), which
// follows it into every zone and is combined with each loyalty symbol of
// its own when it is activated (CR 606.5): a −3 costs −2, a +1 costs +2.
//
// No simplification.
func init() {
	const name = "Prophet of the Planeswalker"
	effects.Register(effects.Spec{
		OracleID:     "25bd2d7a-1134-443e-99c4-fe75c87265ad",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(name+" — you may behold a planeswalker; it perpetually gains \"Loyalty abilities of this planeswalker cost an additional [+1] to activate.\"",
				prophetOfThePlaneswalkerAsk),
		},
	})
}

// prophetOfThePlaneswalkerAsk offers the behold.
func prophetOfThePlaneswalkerAsk(g *game.Game, item *game.StackItem) error {
	me := item.Controller
	var cands []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == me && c.IsPlaneswalker() {
			cands = append(cands, c.InstanceID)
		}
	}
	if p := g.PlayerByIDForEffect(me); p != nil && p.Hand != nil {
		for _, c := range p.Hand.Cards {
			if c.IsPlaneswalker() {
				cands = append(cands, c.InstanceID)
			}
		}
	}
	if len(cands) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  me,
		Source:   item.SourceCardID,
		Question: "Prophet of the Planeswalker — you may behold a planeswalker (choose one you control or reveal one from your hand)",
		Cards:    cands,
		Min:      0,
		Max:      1,
		ThenKey:  prophetOfThePlaneswalkerBeheld,
		Asked:    game.NewAskedItem(item),
	})
	return nil
}

// prophetOfThePlaneswalkerBeheld reveals a card from the hand and gives
// the beheld card the perpetual addition. An on-disk key.
var prophetOfThePlaneswalkerBeheld = effects.AskedPick("choose-cards/prophet-of-the-planeswalker-behold", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) != 1 {
		return nil
	}
	g := ctx.Game
	id := r.Picked[0]
	if p := g.PlayerByIDForEffect(r.Chooser); p != nil && p.Hand != nil && p.Hand.Contains(id) {
		g.RevealForEffect(game.RevealSpec{
			Player: r.Chooser, Source: ctx.Source(),
			Reason: "Prophet of the Planeswalker — behold a planeswalker", Cards: r.Picked,
		})
	}
	return g.PerpetuallyModifyForEffect(id, "Prophet of the Planeswalker", game.PerpetualLoyaltyCostAddMod(1))
})
