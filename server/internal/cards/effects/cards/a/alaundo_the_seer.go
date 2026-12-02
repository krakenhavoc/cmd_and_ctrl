package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Alaundo the Seer — Legendary Creature — Human Shaman {2}{G}{U}, 3/5
// (Commander Legends: Battle for Baldur's Gate, S82 gap batch d128, #5490):
//
//	"{T}: Draw a card, then exile a card from your hand and put a number of
//	 time counters on it equal to its mana value. It gains 'When the last
//	 time counter is removed from this card, if it's exiled, you may cast it
//	 without paying its mana cost. If you cast a creature spell this way, it
//	 gains haste until end of turn.' Then remove a time counter from each
//	 other card you own in exile."
//
// The draw is first; the exile is a mandatory pick from the hand as it now
// is (the card just drawn included). The counters equal the card's mana
// value as it was in the hand (CR 202.3), none for a mana value of 0. The
// gain is the engine's exile countdown with no upkeep ability
// (game.ExileCountdown{NoUpkeep, Free, HasteUntilEndOfTurn}): the card
// carries only the last-counter ability, which offers a free cast during
// that trigger's resolution (CR 608.2g) and gives a creature spell haste
// until end of turn. It is the exiled object's (CR 400.7). The last
// sentence removes one time counter from each card its owner owns in exile
// that has one, other than the card just exiled — suspended cards and
// earlier Alaundo cards alike — through the ordinary counter removal, so a
// last counter off any of them triggers its cast. With no card to exile
// (an empty hand), the removal still happens.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1e048c15-50d6-4313-880a-e04348952a51",
		Name:         "Alaundo the Seer",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
			Label:   "{T}: Draw a card, then exile a card from your hand and put a number of time counters on it equal to its mana value. It gains \"When the last time counter is removed from this card, if it's exiled, you may cast it without paying its mana cost. If you cast a creature spell this way, it gains haste until end of turn.\" Then remove a time counter from each other card you own in exile.",
			Cost:    effects.TapCost(),
			Effect:  alaundoActivate,
		}},
	})
}

// alaundoActivate is the ability's resolution: draw, then the hand pick (the
// rest runs from its answer), or straight to the removal with no hand.
func alaundoActivate(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if err := (effects.DrawCards{N: 1}).Apply(ctx); err != nil {
		return err
	}
	p := g.PlayerByIDForEffect(item.Controller)
	if p == nil || p.Hand == nil || p.Hand.Size() == 0 {
		return alaundoRemoveCounters(g, item.Controller, uuid.Nil)
	}
	candidates := make([]uuid.UUID, 0, p.Hand.Size())
	for _, c := range p.Hand.Cards {
		candidates = append(candidates, c.InstanceID)
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Alaundo the Seer — exile a card from your hand and put time counters on it equal to its mana value",
		Cards:    candidates,
		Min:      1,
		Max:      1,
		ThenKey:  alaundoExiled,
		LiveZone: game.ZoneHand,
	})
	return nil
}

// alaundoExiled is the answer: exile the card, put the counters and the
// grant on it once it is in exile, then take a counter off every other
// card. An on-disk key: never renamed, never reused.
var alaundoExiled = game.RegisterChooseCardsThen("choose-cards/alaundo-the-seer-exile", func(g *game.Game, r game.CardsChosen) error {
	exiled := uuid.Nil
	if len(r.Picked) == 1 {
		id := r.Picked[0]
		mv := 0
		if c, ok := g.LookupCardForEffect(id); ok {
			mv = c.ManaValue()
		}
		if err := g.ExileCardForEffect(id); err != nil {
			return err
		}
		if z := g.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneExile {
			exiled = id
			// A mana value of 0 puts none: a zero addition changes nothing.
			if err := g.AddCounterForEffect(id, game.CounterTime, mv); err != nil {
				return err
			}
			g.GrantExileCountdownWithForEffect(id, game.ExileCountdown{
				Counter: game.CounterTime, NoUpkeep: true, Free: true, HasteUntilEndOfTurn: true,
			})
		}
	}
	return alaundoRemoveCounters(g, r.Chooser, exiled)
})

// alaundoRemoveCounters is "Then remove a time counter from each other card
// you own in exile": every card `owner` owns in exile with a time counter,
// except `except`.
func alaundoRemoveCounters(g *game.Game, owner, except uuid.UUID) error {
	var ids []uuid.UUID
	for _, c := range g.Exile.Cards {
		if c.Owner == owner && c.InstanceID != except && c.Counters[game.CounterTime] > 0 {
			ids = append(ids, c.InstanceID)
		}
	}
	for _, id := range ids {
		if err := g.AddCounterForEffect(id, game.CounterTime, -1); err != nil {
			return err
		}
	}
	return nil
}
