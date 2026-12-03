package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Maître Tree — Creature — Tree {2}{G}, 0/2 (Unknown Event playtest, gap7 f063,
// #6479):
//
//	"Tempting offer — When Maître Tree enters the battlefield, create a token from
//	 the menu. Each opponent may also create a token from the menu. For each
//	 opponent who does, you create a token of the same type.
//	 • Treasure
//	 • Food
//	 • 1/1 green Squirrel
//	 • 3/3 green Beast"
//
// A tempting offer (Tempt with Vengeance's shape) whose parts are each player's own
// choice from the menu, so every question is an option pick with a registered
// answer: you pick first, each opponent in turn order then picks a token or none,
// and for each who picked one, they create it and so do you, the same type. The
// opponents still to ask and the controller ride the prompt as its carry.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5a357a92-e6b0-40b3-a7a2-816b81de5a94",
		Name:         "Maître Tree",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Maître Tree — tempting offer: create a token from the menu", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				g.QueueOptionPickForEffect(game.OptionPickPrompt{
					Chooser:  ctx.Controller(),
					Source:   item.SourceCardID,
					Question: "Maître Tree — create a token from the menu",
					Options:  maitreTreeMenu(false),
					ThenKey:  maitreTreeYouPicked,
					Asked:    game.NewAskedItem(item),
					Carry:    append([]uuid.UUID{ctx.Controller()}, effects.OpponentsInTurnOrder(g, ctx.Controller())...),
				})
				return nil
			}),
		},
	})
}

// maitreTreeMenu is the four tokens, and "no token" for an opponent's offer.
func maitreTreeMenu(withNone bool) []game.ChoiceOption {
	out := []game.ChoiceOption{{Label: "Treasure"}, {Label: "Food"}, {Label: "1/1 green Squirrel"}, {Label: "3/3 green Beast"}}
	if withNone {
		out = append(out, game.ChoiceOption{Label: "Don't create a token"})
	}
	return out
}

// maitreTreeIsAToken reports whether a menu label names one of the four tokens.
func maitreTreeIsAToken(label string) bool {
	switch label {
	case "Treasure", "Food", "1/1 green Squirrel", "3/3 green Beast":
		return true
	}
	return false
}

// maitreTreeCreate creates the token the menu names for `player`: Treasure and Food
// are the rules' predefined tokens (CR 111.10), the other two are read through the
// text (CR 612.2).
func maitreTreeCreate(ctx *effects.Context, player uuid.UUID, label string) error {
	var tok game.Card
	switch label {
	case "Treasure":
		tok = effects.RuleDefinedToken(effects.TreasureToken())
	case "Food":
		tok = effects.RuleDefinedToken(effects.FoodToken())
	case "1/1 green Squirrel", "3/3 green Beast":
		tok = ctx.TextToken(effects.TokenCard(label))
	default:
		return nil
	}
	_, err := ctx.Game.CreateTokensForEffect(player, tok, 1, game.TokenEntryOptions{})
	return err
}

// maitreTreeAsk asks the first of `opponents` whether to take a token; the rest ride the carry.
func maitreTreeAsk(g *game.Game, asked *game.StackItem, source, controller uuid.UUID, opponents []uuid.UUID) {
	if len(opponents) == 0 {
		return
	}
	g.QueueOptionPickForEffect(game.OptionPickPrompt{
		Chooser:  opponents[0],
		Source:   source,
		Question: "Maître Tree — you may also create a token from the menu (its controller creates one of the same type for each opponent who does)",
		Options:  maitreTreeMenu(true),
		ThenKey:  maitreTreeOpponentPicked,
		Asked:    game.NewAskedItem(asked),
		Carry:    append([]uuid.UUID{controller}, opponents[1:]...),
	})
}

// maitreTreeYouPicked creates your token, then offers the menu to the first opponent.
// An on-disk key.
var maitreTreeYouPicked = game.RegisterOptionPickThen("option-pick/maitre-tree-you-picked", func(g *game.Game, r game.OptionPicked) error {
	if len(r.Carry) == 0 {
		return nil
	}
	controller := r.Carry[0]
	ctx, _ := effects.AskedContext(g, r.Asked, r.Chooser, r.Source, nil)
	if r.Option != nil {
		if err := maitreTreeCreate(ctx, controller, r.Option.Label); err != nil {
			return err
		}
	}
	maitreTreeAsk(g, r.Asked, r.Source, controller, r.Carry[1:])
	return nil
})

// maitreTreeOpponentPicked has an opponent who took a token create it and the
// controller create one of the same type, then offers the menu to the next opponent.
// It asks the next opponent with its own key, so it is registered in init rather than
// as an initialised variable (a Go initialisation cycle otherwise). An on-disk key.
var maitreTreeOpponentPicked game.OptionPickThen

func init() {
	maitreTreeOpponentPicked = game.RegisterOptionPickThen("option-pick/maitre-tree-opponent-picked", func(g *game.Game, r game.OptionPicked) error {
		if len(r.Carry) == 0 {
			return nil
		}
		controller := r.Carry[0]
		ctx, _ := effects.AskedContext(g, r.Asked, r.Chooser, r.Source, nil)
		if r.Option != nil {
			if maitreTreeIsAToken(r.Option.Label) {
				if err := maitreTreeCreate(ctx, r.Chooser, r.Option.Label); err != nil {
					return err
				}
				if err := maitreTreeCreate(ctx, controller, r.Option.Label); err != nil {
					return err
				}
			}
		}
		maitreTreeAsk(g, r.Asked, r.Source, controller, r.Carry[1:])
		return nil
	})
}
