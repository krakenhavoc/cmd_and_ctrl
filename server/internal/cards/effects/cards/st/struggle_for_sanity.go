package cardsst

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Struggle for Sanity — Sorcery {2}{B}{B} (Champions of Kamigawa, #5603):
//
//	"Target opponent reveals their hand. That player exiles a card from it,
//	 then you exile a card from it. Repeat this process until all cards in
//	 that hand have been exiled. That player returns the cards they exiled
//	 this way to their hand and puts the rest into their graveyard."
//
// The opponent and the caster take turns choosing a card of the revealed hand,
// the opponent first, each pick exiled at once; the picks of each side ride the
// prompts as data, so a table waiting on either seat is a restore point. When
// the hand is empty the cards the opponent exiled return to their hand and the
// caster's picks go to their graveyard (both still in exile; a card that left
// exile meanwhile stays where it went, CR 400.7).
func init() {
	struggleForSanityPick = effects.AskedPick("choose-cards/old-d119-struggle-for-sanity-pick", struggleForSanityPicked)
	struggleForSanityExiled = effects.CardTail("tail/old-d119-struggle-for-sanity-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
		lists := effects.UnpackIDLists(o.Tail.Carry)
		for len(lists) < 3 {
			lists = append(lists, nil)
		}
		if len(lists[0]) == 0 {
			return nil
		}
		return struggleForSanityAsk(ctx, lists[0][0], lists[1], lists[2])
	})
	effects.Register(effects.Spec{
		OracleID:     "5c0f63ad-4bb1-479e-9760-5421265da40b",
		Name:         "Struggle for Sanity",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind == game.TargetPlayer {
					ctx.Game.RevealHandForEffect(t.ID)
					return struggleForSanityAsk(ctx, t.ID, nil, nil)
				}
			}
			return nil
		},
	})
}

var (
	struggleForSanityPick   game.ChooseCardsThen
	struggleForSanityExiled game.TailRef
)

// struggleForSanityAsk asks the next seat to exile a card of the hand: the
// opponent while an even number of cards have been exiled, the caster after. An
// empty hand ends the process.
func struggleForSanityAsk(ctx *effects.Context, player uuid.UUID, theirs, mine []uuid.UUID) error {
	g := ctx.Game
	p := g.PlayerByIDForEffect(player)
	if p == nil || p.Hand == nil || p.Hand.Size() == 0 {
		return struggleForSanityFinish(ctx, theirs, mine)
	}
	pool := make([]uuid.UUID, 0, p.Hand.Size())
	for _, c := range p.Hand.Cards {
		pool = append(pool, c.InstanceID)
	}
	chooser, who := player, "exile a card from your hand"
	if (len(theirs)+len(mine))%2 == 1 {
		chooser, who = ctx.Controller(), "exile a card from that player's hand"
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    chooser,
		FromPlayer: player,
		Source:     ctx.Source(),
		Question:   "Struggle for Sanity — " + who,
		Cards:      pool,
		Min:        1,
		Max:        1,
		ThenKey:    struggleForSanityPick,
		LiveZone:   game.ZoneHand,
		Carry:      effects.PackIDLists([]uuid.UUID{player}, theirs, mine),
		Asked:      game.NewAskedItem(ctx.Item),
	})
	return nil
}

func struggleForSanityPicked(ctx *effects.Context, r game.CardsChosen) error {
	lists := effects.UnpackIDLists(r.Carry)
	for len(lists) < 3 {
		lists = append(lists, nil)
	}
	if len(lists[0]) == 0 {
		return nil
	}
	player, theirs, mine := lists[0][0], lists[1], lists[2]
	p := ctx.Game.PlayerByIDForEffect(player)
	if p == nil || p.Hand == nil || len(r.Picked) == 0 || !p.Hand.Contains(r.Picked[0]) {
		return struggleForSanityAsk(ctx, player, theirs, mine)
	}
	pick := r.Picked[0]
	if (len(theirs)+len(mine))%2 == 0 {
		theirs = append(slices.Clone(theirs), pick)
	} else {
		mine = append(slices.Clone(mine), pick)
	}
	// The exile is keyed: the walk goes on once the card has really landed in
	// exile (a replacement may send it elsewhere), and the picks so far ride
	// the tail as data.
	tail := ctx.ItemTail(struggleForSanityExiled)
	tail.Carry = effects.PackIDLists([]uuid.UUID{player}, theirs, mine)
	return ctx.Game.ExileCardKeyedForEffect(pick, tail)
}

// struggleForSanityFinish returns the opponent's exiled cards to their hand and
// puts the caster's into the graveyard.
func struggleForSanityFinish(ctx *effects.Context, theirs, mine []uuid.UUID) error {
	if left := effects.CardsStillInExile(ctx.Game, theirs); len(left) > 0 {
		if err := ctx.Game.BounceCardsToHandKeyedForEffect(left, game.KeyedTail{}); err != nil {
			return err
		}
	}
	if left := effects.CardsStillInExile(ctx.Game, mine); len(left) > 0 {
		return ctx.Game.PutCardsIntoGraveyardKeyedForEffect(left, game.KeyedTail{})
	}
	return nil
}
