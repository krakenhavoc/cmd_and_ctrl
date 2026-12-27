package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kozilek, Compleated — Legendary Creature — Phyrexian Eldrazi
// {8}{C/P}{C/P}, 12/12 (Mystery Booster 2 playtest, #5465):
//
//	"({C/P} can be paid with either {C} or 2 life.)
//	 When you cast this spell, each opponent gets two poison counters, then
//	 each opponent with more than two cards in hand discards cards equal to
//	 the difference.
//	 Annihinfect (Whenever this creature attacks, defending player
//	 sacrifices a permanent for each poison counter they have.)"
//
// {C/P} is the Phyrexian symbol over colorless (CR 107.4f's shape with
// {C} as its one option): the cost parser reads it as one Phyrexian slot
// payable with {C} or 2 life, announced on the cast as every Phyrexian
// symbol is (CastSpellParams.PhyrexianLife).
//
// The cast trigger resolves above the spell, even if the spell is
// countered (the titans' WhenYouCastThisSpell). The caster puts the
// poison counters (CR 122.1f), then each opponent, in APNAP order, with
// more than two cards in hand discards down to two, choosing the cards.
//
// Annihinfect is annihilator's attack trigger (game/annihilator.go)
// whose number is the defending player's poison counters as it resolves;
// the defending player is read the way annihilator reads it (CR 508.5).
// It is not annihilator, so the row carries no annihilator keyword.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fd0592e0-021a-450f-b0fb-e4a242dc16bf",
		Name:         "Kozilek, Compleated",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouCastThisSpell("Kozilek, Compleated — each opponent gets two poison counters, then discards down to two cards",
				kozilekCompleatedCast),
			effects.TriggerEdictOf(game.EdictOpponents, kozilekCompleatedAnnihinfect()),
		},
	})
}

// kozilekCompleatedCast is the cast trigger's body.
func kozilekCompleatedCast(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	opps := ctx.Opponents()
	for _, opp := range opps {
		if err := g.AddPlayerCounterByForEffect(ctx.Controller(), opp, game.CounterPoison, 2); err != nil {
			return err
		}
	}
	// CR 101.4: the opponents choose their discards in APNAP order.
	for i := range g.Seats {
		p := g.Seats[g.SeatInTurnOrderForEffect(g.Turn.ActiveSeat, i)]
		if p == nil || p.Eliminated || !g.IsOpponent(ctx.Controller(), p.ID) || p.Hand == nil {
			continue
		}
		if n := p.Hand.Size() - 2; n > 0 {
			g.PlayersDiscardForEffect([]uuid.UUID{p.ID}, game.DiscardPrompt{Source: ctx.Source(), N: n})
		}
	}
	return nil
}

// kozilekCompleatedAnnihinfect is "Whenever this creature attacks,
// defending player sacrifices a permanent for each poison counter they
// have."
func kozilekCompleatedAnnihinfect() game.TriggeredAbility {
	const label = "Kozilek, Compleated — annihinfect: defending player sacrifices a permanent for each poison counter they have"
	return game.TriggeredAbility{
		Watches:   []game.EventKind{game.EventAttack},
		AppliesTo: effects.ThisAttacked,
		Key:       label,
		Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
			item := game.NewTriggeredItem(source, label)
			item.Params.Player = g.AnnihilatorDefenderForEffect(ev, source.InstanceID)
			return item
		},
		Effect: func(g *game.Game, item *game.StackItem) error {
			n := 0
			if p := g.PlayerByIDForEffect(g.AnnihilatorDefenderAtResolutionForEffect(item)); p != nil {
				n = p.Counters[game.CounterPoison]
			}
			return g.AnnihilatorSacrificeForEffect(item, n)
		},
	}
}
