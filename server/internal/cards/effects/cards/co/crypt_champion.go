package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Crypt Champion — Creature — Zombie {3}{B}, 2/2 (Dissension, S82 OLD gap d070,
// #5598):
//
//	"Double strike
//	 When this creature enters, each player puts a creature card with mana
//	 value 3 or less from their graveyard onto the battlefield.
//	 When this creature enters, sacrifice it unless {R} was spent to cast it."
//
// Two separate ETB triggers. The first is Exhume's each-player reanimation with
// the mana-value filter (eachPlayerReanimatesSmallCreature); the second
// is Court Hussar's DisSacrificeUnlessSpent, so the auto-tapper is asked to
// spend {R} (WantsColors) as an ordering, never a filter. Both go on the stack
// together, and their controller orders them: with the sacrifice resolving
// first the Champion is gone before the reanimation, which still happens.
//
// No simplification.
func init() {
	const name = "Crypt Champion"
	effects.Register(effects.Spec{
		OracleID:        "59135531-6189-4c44-9f6f-602f44f20422",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"double strike"},
		ReadsManaSpent:  game.ReadsOwnPayment,
		WantsColors:     []string{"R"},
		// #7579: Exhume's return, of mana value 3 or less, as it enters.
		Purpose: game.Purpose{EachPlayerReanimates: 1, EachPlayerReanimatesMaxMV: 3},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(name+" — each player puts a creature card with mana value 3 or less from their graveyard onto the battlefield",
				func(g *game.Game, item *game.StackItem) error {
					return eachPlayerReanimatesSmallCreature(g, item,
						name+" — put a creature card with mana value 3 or less from your graveyard onto the battlefield")
				}),
			effects.DisSacrificeUnlessSpent(name, "R"),
		},
	})
}

// eachPlayerReanimatesSmallCreature is Crypt Champion's "each player
// puts a creature card with mana value 3 or less from their graveyard onto the
// battlefield" (CR 101.4b: starting with the active player, each player
// chooses in turn order, and then the chosen cards enter together). It is
// Exhume's B38EachPlayerReanimatesOne with the mana-value filter. A player with
// no such card is not asked.
func eachPlayerReanimatesSmallCreature(g *game.Game, item *game.StackItem, question string) error {
	return oldD070ReanimateAskNext(g, item, question, effects.ApnapPlayers(g), nil)
}

func oldD070SmallCreatureCard(c game.Card) bool {
	return c.IsCreature() && c.ManaValue() <= 3
}

func oldD070ReanimateAskNext(g *game.Game, item *game.StackItem, question string, order, chosen []uuid.UUID) error {
	ctx := effects.NewContext(g, item)
	for i, owner := range order {
		candidates := effects.GraveyardCardIDs(ctx, owner, oldD070SmallCreatureCard)
		if len(candidates) == 0 {
			continue
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:    owner,
			FromPlayer: owner,
			Source:     item.SourceCardID,
			Question:   question,
			Cards:      candidates,
			Min:        1,
			Max:        1,
			LiveZone:   game.ZoneGraveyard,
			ThenKey:    oldD070ReanimatePick,
			Carry:      effects.PackIDLists(order[i+1:], chosen),
			CarryWord:  question,
			Asked:      game.NewAskedItem(item),
		})
		return nil
	}
	return g.PutByEnteringPlayerForEffect(func() error {
		return effects.ReturnFromGraveyardTogether{Targets: chosen}.Apply(ctx)
	})
}

// oldD070ReanimatePick is one player's pick answered, keyed: the next player
// is asked, or the chosen cards enter together. An on-disk key: never renamed,
// never reused.
var oldD070ReanimatePick game.ChooseCardsThen

func init() {
	oldD070ReanimatePick = effects.AskedPick("choose-cards/old-d070-each-player-reanimates-small", func(ctx *effects.Context, r game.CardsChosen) error {
		rest, chosen := effects.UnpackIDPair(r.Carry)
		next := append(append([]uuid.UUID(nil), chosen...), r.Picked...)
		return oldD070ReanimateAskNext(ctx.Game, ctx.Item, r.Word, rest, next)
	})
}
