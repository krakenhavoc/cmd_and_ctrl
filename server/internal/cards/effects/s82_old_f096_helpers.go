package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f096_helpers.go — S82 GAP7 batch f096 (#6479): Alchemy cards of
// Lost Caverns of Ixalan, Innistrad, Dominaria United, Edge of Eternities
// and Aetherdrift.

// OldF096WasStartingPlayer is "you were the starting player": the seat that
// took the game's first turn is `player`'s.
func OldF096WasStartingPlayer(g *game.Game, player uuid.UUID) bool {
	id := startingSeatPlayer(g)
	return id != uuid.Nil && id == player
}

// OldF096NotStartingPlayerCost is "If you weren't the starting player, this
// spell costs {1} less to cast", a SelfCostModifiers entry.
func OldF096NotStartingPlayerCost() game.CostModifier {
	return CostsLess(1, "If you weren't the starting player, this spell costs {1} less to cast",
		func(q game.CostQuery) bool { return !OldF096WasStartingPlayer(q.Game, q.Controller) })
}

// OldF096GainLifeIfNotStartingPlayer gains `n` life for the resolving item's
// controller when they weren't the starting player.
func OldF096GainLifeIfNotStartingPlayer(ctx *Context, n int) error {
	if OldF096WasStartingPlayer(ctx.Game, ctx.Controller()) {
		return nil
	}
	return GainLife{Amount: n}.Apply(ctx)
}

// OldF096CardDrawnThisTurnBy reports whether `card` is one `player` drew this
// turn (Game.CardsDrawnThisTurnFor): a card that has since changed zones is
// a new object and is not among them.
func OldF096CardDrawnThisTurnBy(g *game.Game, player, card uuid.UUID) bool {
	for _, id := range g.CardsDrawnThisTurnFor(player) {
		if id == card {
			return true
		}
	}
	return false
}

// OldF096EberhartCostModifiers are Captain Eberhart's two statics: spells
// cast from among cards you drew this turn cost {1} less, and spells cast
// from among cards your opponents drew this turn cost {1} more. The modifier's
// source is the Captain, so "you" is its controller and "your opponents" every
// other player; the caster is the one who drew the card.
func OldF096EberhartCostModifiers() []game.CostModifier {
	return []game.CostModifier{
		CostsLess(1, "Spells cast from among cards you drew this turn cost {1} less to cast.",
			func(q game.CostQuery) bool {
				return q.Controller == q.Source.Controller && OldF096CardDrawnThisTurnBy(q.Game, q.Controller, q.Card.InstanceID)
			}),
		CostsMore(1, "Spells cast from among cards your opponents drew this turn cost {1} more to cast.",
			func(q game.CostQuery) bool {
				return q.Game.IsOpponent(q.Source.Controller, q.Controller) && OldF096CardDrawnThisTurnBy(q.Game, q.Controller, q.Card.InstanceID)
			}),
	}
}

// OldF096KamachalHits is Kamachal's combat-damage trigger: "create a Treasure
// token. Then exile from that player's library a random card with mana value
// equal to the damage dealt. You may cast that card this turn." The damage and
// the player are the trigger's event; the random card is drawn from the keyed
// pick stream among the cards whose mana value equals the damage (CR 202.3);
// a land among them (mana value 0) is exiled and cannot be cast, as printed.
func OldF096KamachalHits(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if err := (CreateToken{Template: TreasureToken(), N: 1}).Apply(ctx); err != nil {
		return err
	}
	ev := ctx.Trigger().Event
	victim := g.PlayerByIDForEffect(ev.Target)
	if victim == nil || victim.Library == nil {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range victim.Library.Cards {
		if mv, ok := g.ManaValueForEffect(c); ok && mv == ev.Amount {
			ids = append(ids, c.InstanceID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	picked := g.ChooseAtRandomForEffect(game.RandomDraw{Player: item.Controller, Source: item.SourceCardID}, ids, 1)
	if len(picked) == 0 {
		return nil
	}
	return g.ExileCardWithPermissionForEffect(picked[0], game.CastPermission{
		Player:     item.Controller,
		Duration:   g.UntilEndOfTurnDuration(),
		CastOnly:   true,
		Source:     item.SourceCardID,
		SourceName: "Kamachal, Ship's Mascot",
		Label:      "Kamachal, Ship's Mascot — you may cast the exiled card this turn",
	})
}

// CondNotStartingPlayer is "if you weren't the starting player" as an
// intervening "if" (CR 603.4), re-checked as the item resolves. It declares
// FootprintCondNotStartingPlayer: the starting seat is fixed before the first
// turn, so the read conflicts with nothing.
type CondNotStartingPlayer struct{}

func (CondNotStartingPlayer) Holds(ctx *Context) bool {
	return !OldF096WasStartingPlayer(ctx.Game, ctx.Controller())
}

func (CondNotStartingPlayer) Condition() (game.FootprintStep, bool) {
	return CondStep(game.FootprintCondNotStartingPlayer, 0), true
}
