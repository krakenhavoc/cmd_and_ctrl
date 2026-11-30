package cardsn

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Noxious Vapors — Sorcery {1}{B}{B} (Planeshift, #5615):
//
//	"Each player reveals their hand, chooses one card of each color from it,
//	 then discards all other nonland cards."
//
// Every player reveals their hand. Then, in APNAP order (CR 101.4), each
// chooses from it a different card for each of the five colours (ADR 0230:
// a multicoloured card fills one colour's slot, not several), as many
// colours as their hand can fill; a hand that can fill none chooses nothing.
// When every player has chosen, each discards every nonland card they did
// not choose, in APNAP order.
//
// The choices ride the prompts as plain data: Carry is the players still to
// choose followed by every card chosen so far, and Nums[0] how many of Carry
// are players.
//
// No simplification.
var noxiousVaporsSlots = []game.SlotFits{effects.ColorSlot("W"), effects.ColorSlot("U"), effects.ColorSlot("B"), effects.ColorSlot("R"), effects.ColorSlot("G")}

var (
	noxiousVaporsChosen  game.ChooseCardsThen
	noxiousVaporsDiscard game.TailRef
)

func init() {
	// A player's choice: a different card for each colour. An on-disk key.
	noxiousVaporsChosen = game.RegisterChooseCardsThenRule("choose-cards/noxious-vapors-one-of-each-color",
		func(picked []game.Card) bool { return game.FillsDistinctSlots(picked, noxiousVaporsSlots) },
		func(g *game.Game, r game.CardsChosen) error {
			seats, kept := noxiousVaporsSplit(r.Carry, r.Nums)
			kept = append(kept, r.Picked...)
			return noxiousVaporsAsk(g, r.Source, seats, kept)
		})
	// The discards, one player after another. An on-disk key.
	noxiousVaporsDiscard = game.RegisterTail("noxious-vapors/discard-next", func(g *game.Game, o game.TailOutcome) error {
		seats, kept := noxiousVaporsSplit(o.Tail.Carry, []int{o.Tail.N})
		return noxiousVaporsDiscardNext(g, o.Tail.Source, seats, kept)
	})
	effects.Register(effects.Spec{
		OracleID:     "cd16634e-b894-4cff-9d5b-408932863c1f",
		Name:         "Noxious Vapors",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			seats := effects.ApnapLivingSeats(ctx.Game)
			for _, seat := range seats {
				ctx.Game.RevealHandForEffect(seat)
			}
			return noxiousVaporsAsk(ctx.Game, item.SourceCardID, seats, nil)
		},
	})
}

// noxiousVaporsSplit separates Carry into the players still to act (the
// first nums[0]) and the cards chosen.
func noxiousVaporsSplit(carry []uuid.UUID, nums []int) ([]uuid.UUID, []uuid.UUID) {
	n := 0
	if len(nums) > 0 {
		n = min(max(nums[0], 0), len(carry))
	}
	return slices.Clone(carry[:n]), slices.Clone(carry[n:])
}

// noxiousVaporsAsk asks the next player who can choose anything, and starts
// the discards when nobody is left to ask.
func noxiousVaporsAsk(g *game.Game, source uuid.UUID, seats, kept []uuid.UUID) error {
	for len(seats) > 0 {
		seat, rest := seats[0], seats[1:]
		p := g.PlayerByIDForEffect(seat)
		if p == nil || p.Eliminated {
			seats = rest
			continue
		}
		var fit []uuid.UUID
		var cards []game.Card
		for _, c := range p.Hand.Cards {
			if effects.FitsAnySlot(c, noxiousVaporsSlots) {
				fit = append(fit, c.InstanceID)
				cards = append(cards, c)
			}
		}
		n := game.MaxDistinctSlotFill(cards, noxiousVaporsSlots)
		if n == 0 {
			seats = rest
			continue
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:    seat,
			FromPlayer: seat,
			Source:     source,
			Question:   "Noxious Vapors — choose one card of each color from your hand (a different card for each); you discard every other nonland card",
			Cards:      fit,
			Min:        n,
			Max:        n,
			Zone:       game.ZoneHand,
			ThenKey:    noxiousVaporsChosen,
			Carry:      append(slices.Clone(rest), kept...),
			CarryNums:  []int{len(rest)},
		})
		return nil
	}
	return noxiousVaporsDiscardNext(g, source, effects.ApnapLivingSeats(g), kept)
}

// noxiousVaporsDiscardNext has the first of `seats` discard every nonland
// card in their hand that was not chosen, then goes on to the next.
func noxiousVaporsDiscardNext(g *game.Game, source uuid.UUID, seats, kept []uuid.UUID) error {
	for len(seats) > 0 {
		seat, rest := seats[0], seats[1:]
		p := g.PlayerByIDForEffect(seat)
		var discard []uuid.UUID
		if p != nil && !p.Eliminated {
			for _, c := range p.Hand.Cards {
				if !c.IsLand() && !slices.Contains(kept, c.InstanceID) {
					discard = append(discard, c.InstanceID)
				}
			}
		}
		if len(discard) == 0 {
			seats = rest
			continue
		}
		return g.DiscardCardsKeyedForEffect(seat, discard, source, game.KeyedTail{
			Ref:    noxiousVaporsDiscard,
			Source: source,
			Carry:  append(slices.Clone(rest), kept...),
			N:      len(rest),
		})
	}
	return nil
}
