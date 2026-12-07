package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// That Which Was Compleated — Artifact Creature — Eldrazi Phyrexian
// Processor {8}{C/P}{C/P}, 10/10 (Unknown Event playtest, S8-31, #6479):
//
//	"Ward—You get two poison counters.
//	 Annihilator X, where X is the total number of poison counters your
//	 opponents have.
//	 When you cast That Which Was Compleated, you may put a card an
//	 opponent owns in exile into their graveyard. If you do, they get two
//	 poison counters."
//
// {C/P} is the Phyrexian colorless slot Kozilek, Compleated already pays
// ({C} or 2 life). The ward is effects.WardPoison: the player whose spell
// or ability targets it is offered the counters, and it is countered on a
// decline. Annihilator X is effects.AnnihilatorCounted, X read as the
// trigger resolves (every poison counter on every opponent of its
// controller). The cast trigger resolves above the spell even if the
// spell is countered; the caster may pick one card an opponent owns in
// exile, it goes to its owner's graveyard, and only if it got there does
// that owner get two poison counters (CR 608.2c).
//
// No simplification.
func init() {
	const name = "That Which Was Compleated"
	effects.Register(effects.Spec{
		OracleID:     "8dcccb10-7f10-4be8-b945-4c87b6d2f052",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardPoison(2), name+" — ward, you get two poison counters"),
			effects.AnnihilatorCounted(name+" — annihilator X, where X is the total number of poison counters your opponents have",
				thatWhichWasCompleatedX),
			effects.WhenYouCastThisSpell(name+" — you may put a card an opponent owns in exile into their graveyard; if you do, they get two poison counters",
				thatWhichWasCompleatedCast),
		},
	})
}

// thatWhichWasCompleatedX is the total number of poison counters the
// controller's opponents have.
func thatWhichWasCompleatedX(ctx *effects.Context) int {
	n := 0
	for _, opp := range ctx.Opponents() {
		if p := ctx.Game.PlayerByIDForEffect(opp); p != nil {
			n += p.Counters[game.CounterPoison]
		}
	}
	return n
}

// thatWhichWasCompleatedCandidates are the cards in exile owned by an
// opponent of the trigger's controller.
func thatWhichWasCompleatedCandidates(ctx *effects.Context) []uuid.UUID {
	opps := map[uuid.UUID]bool{}
	for _, opp := range ctx.Opponents() {
		opps[opp] = true
	}
	var out []uuid.UUID
	for _, id := range effects.OldB305OpponentExileCards(ctx.Game, ctx.Controller()) {
		if c, ok := ctx.Game.LookupCardForEffect(id); ok && opps[c.Owner] {
			out = append(out, id)
		}
	}
	return out
}

// thatWhichWasCompleatedCast is the cast trigger's body: "you may" is a
// pick of up to one card.
func thatWhichWasCompleatedCast(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	cards := thatWhichWasCompleatedCandidates(ctx)
	if len(cards) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  ctx.Controller(),
		Source:   ctx.Source(),
		Question: "That Which Was Compleated — you may put a card an opponent owns in exile into their graveyard; if you do, they get two poison counters",
		Cards:    cards,
		Min:      0,
		Max:      1,
		LiveZone: game.ZoneExile,
		ThenKey:  thatWhichWasCompleatedPicked,
		Asked:    game.NewAskedItem(item),
	})
	return nil
}

// thatWhichWasCompleatedPicked moves the picked card. An on-disk key.
var thatWhichWasCompleatedPicked = effects.AskedPick("choose-cards/that-which-was-compleated-picked", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) != 1 {
		return nil
	}
	return ctx.Game.PutCardsIntoGraveyardKeyedForEffect(r.Picked, ctx.ItemTail(thatWhichWasCompleatedPoison))
})

// thatWhichWasCompleatedPoison is "if you do, they get two poison
// counters", once the card has landed in its owner's graveyard. An
// on-disk key.
var thatWhichWasCompleatedPoison = effects.CardTail("then/that-which-was-compleated-poison", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		c, ok := ctx.Game.LookupCardForEffect(id)
		if !ok {
			continue
		}
		if err := ctx.Game.AddPlayerCounterByForEffect(ctx.Controller(), c.Owner, game.CounterPoison, 2); err != nil {
			return err
		}
	}
	return nil
})
