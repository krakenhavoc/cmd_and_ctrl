package cardsu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Uvilda, Dean of Perfection // Nassari, Dean of Expression — a modal
// double-faced card (Strixhaven: School of Mages, S82 OLD batch 040, #5502,
// seam #5458).
//
//	Uvilda, Dean of Perfection   {2}{U}   2/2
//	Legendary Creature — Djinn Wizard
//	  {T}: You may exile an instant or sorcery card from your hand and put
//	  three refine counters on it. It gains "At the beginning of your
//	  upkeep, if this card is exiled, remove a refine counter from it" and
//	  "When the last refine counter is removed from this card, if it's
//	  exiled, you may cast it. It costs {4} less to cast this way."
//
//	Nassari, Dean of Expression  {3}{R}{R}   4/4
//	Legendary Creature — Efreet Shaman
//	  At the beginning of your upkeep, exile the top card of each opponent's
//	  library. Until end of turn, you may cast spells from among those
//	  exiled cards, and you may spend mana as though it were mana of any
//	  color to cast those spells.
//	  Whenever you cast a spell from exile, put a +1/+1 counter on Nassari.
//
// Uvilda's "you may" is a pick of none or one instant or sorcery card from
// the hand. The card named is exiled, gets three refine counters, and gains
// the two abilities (CR 113.10) as the engine's exile countdown
// (game.GrantExileCountdownForEffect): each of its owner's upkeeps takes a
// refine counter off while it is exiled, and when the last one comes off
// (by that upkeep or by anything else) its owner may cast it during that
// trigger's resolution (CR 608.2g) for {4} less (CR 601.2f). The gain is the
// exiled object's (CR 400.7): a card that leaves exile loses it. A card a
// replacement sent somewhere else gets no counters and no abilities.
//
// Nassari's upkeep is Stolen Strategy's (each opponent's top card in turn,
// cast-only, any colour, until end of turn); the second ability is Kami of
// Celebration's read of a cast from exile, with the counter on Nassari.
//
// No simplification.
const (
	uvildaOracle        = "63c4915f-5ad9-468f-95c5-d44f1b71631e"
	uvildaRefineCounter = "refine"
)

func init() {
	effects.Register(effects.Spec{
		OracleID:     uvildaOracle,
		Name:         "Uvilda, Dean of Perfection",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Label:   "{T}: You may exile an instant or sorcery card from your hand and put three refine counters on it. It gains \"At the beginning of your upkeep, if this card is exiled, remove a refine counter from it\" and \"When the last refine counter is removed from this card, if it's exiled, you may cast it. It costs {4} less to cast this way.\"",
			Cost:    effects.TapCost(),
			Effect:  uvildaRefine,
		}},
	})
	effects.Register(effects.Spec{
		OracleID:     uvildaOracle + "#1",
		Name:         "Nassari, Dean of Expression",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Nassari, Dean of Expression — exile the top card of each opponent's library; you may cast spells from among them this turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.ExileTopEachPlayerInTurn(ctx, ctx.Opponents(),
						effects.ExileTopWithPermission{GrantTo: item.Controller, N: 1, CastOnly: true, AnyColor: true}, game.KeyedTail{})
				}),
			effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Actor == source.Controller && ev.OldZone == game.ZoneExile
			}, "Nassari, Dean of Expression — put a +1/+1 counter on Nassari", effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
	})
}

// uvildaRefine is Uvilda's ability: the pick of an instant or sorcery card
// from the controller's hand, none being the "you may" declined.
func uvildaRefine(g *game.Game, item *game.StackItem) error {
	p := g.PlayerByIDForEffect(item.Controller)
	if p == nil || p.Hand == nil {
		return nil
	}
	var candidates []uuid.UUID
	for _, c := range p.Hand.Cards {
		if c.IsInstant() || c.IsSorcery() {
			candidates = append(candidates, c.InstanceID)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Uvilda, Dean of Perfection — you may exile an instant or sorcery card from your hand with three refine counters",
		Cards:    candidates,
		Min:      0,
		Max:      1,
		ThenKey:  uvildaRefined,
		LiveZone: game.ZoneHand,
	})
	return nil
}

// uvildaRefined is the keyed answer: the card is exiled, and once it is in
// exile it gets three refine counters and the countdown. An on-disk key:
// never renamed, never reused.
var uvildaRefined = game.RegisterChooseCardsThen("choose-cards/uvilda-refine", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) != 1 {
		return nil
	}
	id := r.Picked[0]
	if err := g.ExileCardForEffect(id); err != nil {
		return err
	}
	if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneExile {
		return nil
	}
	if err := g.AddCounterForEffect(id, uvildaRefineCounter, 3); err != nil {
		return err
	}
	g.GrantExileCountdownForEffect(id, uvildaRefineCounter, 4)
	return nil
})
