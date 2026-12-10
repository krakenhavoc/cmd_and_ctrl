package cardsx

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// You Encounter a Beholder! — Phenomenon (Unknown Event playtest, S82 GAP8
// g002, #6479):
//
//	"When you encounter this phenomenon, starting with you, each player rolls
//	 a d20. Players who control their commander roll with advantage. (They roll
//	 2d20 and ignore the lower roll.)
//	 1-9 | Create a Treasure token.
//	 10-19 | Draw a card.
//	 20 | Create a Treasure token, draw a card, then you may cast a spell from
//	 your hand without paying its mana cost.
//	 (Then planeswalk away from this phenomenon.)"
//
// A phenomenon (ADR 0216 slice 5): the encounter ability is one effect and
// the engine planeswalks away afterwards, waiting while a question is open. Each
// living player in turn order from the planar controller rolls in turn: two d20
// with the lower ignored (CR 706.6) for a player who controls a commander they
// own, one d20 otherwise. The result applies to the player who rolled ("you"
// in the table): a Treasure, a card, or both and an optional free cast from
// their own hand (CR 608.2g). The next player rolls once the previous
// player's result, including that cast, is done.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9cfa0bea-5d3f-4788-a29d-5516cd06f29a",
		Name:         "You Encounter a Beholder!",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouEncounterThis("You Encounter a Beholder! — starting with you, each player rolls a d20",
				func(g *game.Game, item *game.StackItem) error {
					return beholderRoll(g, item.Controller, item.SourceCardID, effects.LivingSeatsStartingWith(g, item.Controller))
				}),
		},
	})
}

// beholderRoll has the first of `seats` roll, and the rest follow once that
// result is done (the controller, the roller and the rest ride the tail's Carry).
func beholderRoll(g *game.Game, controller, source uuid.UUID, seats []uuid.UUID) error {
	if len(seats) == 0 {
		return nil
	}
	player, rest := seats[0], seats[1:]
	n, ignore := 1, 0
	if effects.B18ControlsYourCommander(g, player) {
		n, ignore = 2, 1
	}
	then := effects.KeyedContext(g, controller, source).Tail(beholderResult)
	then.Carry = append([]uuid.UUID{controller, player}, rest...)
	return g.RollDiceThenForEffect(game.DiceRoll{
		Player: player, Source: source, Sides: 20, N: n, IgnoreLowest: ignore, Then: then,
	})
}

// beholderResult is the d20 table for the player who rolled (Carry[1]); the
// planar controller is Carry[0] and the players still to roll the rest. An
// on-disk key.
var beholderResult game.TailRef

func init() {
	beholderResult = effects.CardTail("you-encounter-a-beholder/result", beholderResultBody)
	beholderNext = game.RegisterChooseCardsThen("choose-cards/you-encounter-a-beholder-next", func(g *game.Game, r game.CardsChosen) error {
		if len(r.Carry) == 0 {
			return nil
		}
		return beholderRoll(g, r.Carry[0], r.Source, r.Carry[1:])
	})
}

func beholderResultBody(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 || len(o.Tail.Carry) < 2 {
		return nil
	}
	g := ctx.Game
	controller, player, rest := o.Tail.Carry[0], o.Tail.Carry[1], o.Tail.Carry[2:]
	roll := effects.DiceResult(o)
	if roll <= 9 || roll == 20 {
		if err := effects.TreasureTokens(g, player, 1); err != nil {
			return err
		}
	}
	if roll >= 10 {
		if err := (effects.DrawCards{Player: player, N: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	if roll == 20 {
		perm := effects.AnySpell.On(g.FreeCastFromHandPermission(player, ctx.Source(), "You Encounter a Beholder!"))
		candidates := effects.FreeCastCandidates(g, &perm, effects.AllHandCardIDs(g, player))
		if g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
			Chooser:      player,
			Source:       ctx.Source(),
			Reason:       "You Encounter a Beholder!",
			Cards:        candidates,
			Permission:   &perm,
			Keyword:      game.MayCastKeywordHandCast,
			AcceptLabel:  "Cast it free",
			DeclineLabel: "Keep it in your hand",
			Then:         beholderNext,
			Carry:        append([]uuid.UUID{controller}, rest...),
		}) {
			return nil
		}
	}
	return beholderRoll(g, controller, ctx.Source(), rest)
}

// beholderNext is the free cast's answer: the next player rolls. An on-disk key.
var beholderNext game.ChooseCardsThen
