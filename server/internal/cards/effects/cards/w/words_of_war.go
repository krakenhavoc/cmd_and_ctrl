package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Words of War — Enchantment {2}{R} (Onslaught, #5610):
//
//	"{1}: The next time you would draw a card this turn, this enchantment
//	 deals 2 damage to any target instead."
//
// Aladdin's Lamp's next-draw replacement (game.NextDrawInsteadForEffect)
// with a damage body. The target is chosen as the replacement applies,
// with no stack object (CR 614.1a: a replacement doesn't use the stack, so
// no one can respond): the legal targets are what "any target" admits
// from this enchantment as its controller targets (CR 115.4 — a creature,
// player, planeswalker or battle; hexproof, shroud and protection
// respected). With both players and permanents among them the controller
// first says which kind, then picks one — one choice made in two steps.
// The damage is dealt by this enchantment, as it last existed if it has
// left (CR 608.2h), then the rest of the draw instruction goes on. With no
// legal target the draw is still replaced and nothing is dealt. Each
// activation replaces one draw; activated twice, the next two draws are
// replaced.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "76d6d4cc-607f-4a33-a964-a38b5dbfe710",
		Name:         "Words of War",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}: The next time you would draw a card this turn, this enchantment deals 2 damage to any target instead.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{1}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				g.NextDrawInsteadForEffect(item.SourceCardID, item.Controller, item.Controller, wordsOfWarBody, 0,
					"Words of War — the next time you would draw a card this turn, it deals 2 damage to any target instead")
				return nil
			},
		}},
	})
}

const (
	wordsOfWarQuestion        = "Words of War — deals 2 damage to any target"
	wordsOfWarPermanentOption = "A creature, planeswalker or battle"
)

// wordsOfWarBody is the replacement's body: choose any target, then the
// damage. An on-disk key.
var wordsOfWarBody = game.RegisterNextDrawBody("words-of-war/damage-instead", func(g *game.Game, drawer, source uuid.UUID, _ int, done game.DrawDone) error {
	src := game.TargetSource{Controller: drawer}
	if c, ok := g.LookupCardForEffect(source); ok {
		src.Object = &c
	}
	legal := g.LegalTargetsForEffect(src, effects.TargetAny())
	parked := done.Park(g)
	switch {
	case len(legal.Players) == 0 && len(legal.Cards) == 0:
		return game.DrawDoneByID(parked).Run(g)
	case len(legal.Cards) == 0:
		return wordsOfWarAskPlayer(g, drawer, source, legal.Players, parked)
	case len(legal.Players) == 0:
		return wordsOfWarAskPermanent(g, drawer, source, legal.Cards, parked)
	}
	g.QueueOptionPickForEffect(game.OptionPickPrompt{
		Chooser:  drawer,
		Source:   source,
		Question: wordsOfWarQuestion + ": a player, or a creature, planeswalker or battle?",
		Options: []game.ChoiceOption{
			{Label: "A player"},
			{Label: wordsOfWarPermanentOption},
		},
		ThenKey: wordsOfWarKind,
		Carry:   []uuid.UUID{parked},
	})
	return nil
})

// wordsOfWarKind is the answer to "a player or a permanent": the legal
// targets are read again now, and the matching pick is asked. An on-disk
// key.
var wordsOfWarKind = game.RegisterOptionPickThen("option-pick/words-of-war-kind", func(g *game.Game, r game.OptionPicked) error {
	if len(r.Carry) == 0 {
		return nil
	}
	parked := r.Carry[0]
	src := game.TargetSource{Controller: r.Chooser}
	if c, ok := g.LookupCardForEffect(r.Source); ok {
		src.Object = &c
	}
	legal := g.LegalTargetsForEffect(src, effects.TargetAny())
	permanent := r.Option != nil && r.Option.Label == wordsOfWarPermanentOption
	if (permanent && len(legal.Cards) > 0) || len(legal.Players) == 0 {
		return wordsOfWarAskPermanent(g, r.Chooser, r.Source, legal.Cards, parked)
	}
	return wordsOfWarAskPlayer(g, r.Chooser, r.Source, legal.Players, parked)
})

func wordsOfWarAskPlayer(g *game.Game, chooser, source uuid.UUID, players []uuid.UUID, parked uuid.UUID) error {
	if g.QueueChoosePlayerForEffect(game.ChoosePlayerPrompt{
		Chooser:  chooser,
		Among:    players,
		Source:   source,
		Question: wordsOfWarQuestion,
		ThenKey:  wordsOfWarPlayerChosen,
		Carry:    []uuid.UUID{parked},
	}) == uuid.Nil {
		return game.DrawDoneByID(parked).Run(g)
	}
	return nil
}

func wordsOfWarAskPermanent(g *game.Game, chooser, source uuid.UUID, cards []uuid.UUID, parked uuid.UUID) error {
	if len(cards) == 0 {
		return game.DrawDoneByID(parked).Run(g)
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  chooser,
		Source:   source,
		Question: wordsOfWarQuestion,
		Cards:    cards,
		Min:      1,
		Max:      1,
		LiveZone: game.ZoneBattlefield,
		ThenKey:  wordsOfWarPermanentChosen,
		Carry:    []uuid.UUID{parked},
	})
	return nil
}

// wordsOfWarPlayerChosen deals the damage to the chosen player. An on-disk key.
var wordsOfWarPlayerChosen = game.RegisterOptionPickThen("option-pick/words-of-war-player", func(g *game.Game, r game.OptionPicked) error {
	if len(r.Carry) == 0 {
		return nil
	}
	var target uuid.UUID
	if r.Option != nil {
		target = r.Option.Player
	}
	return wordsOfWarDamage(g, r.Source, target, r.Carry[0])
})

// wordsOfWarPermanentChosen deals the damage to the chosen permanent. An
// on-disk key.
var wordsOfWarPermanentChosen = game.RegisterChooseCardsThen("choose-cards/words-of-war-permanent", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Carry) == 0 {
		return nil
	}
	var target uuid.UUID
	if len(r.Picked) > 0 {
		target = r.Picked[0]
	}
	return wordsOfWarDamage(g, r.Source, target, r.Carry[0])
})

// wordsOfWarDamage is "this enchantment deals 2 damage" to the chosen
// target, then the rest of the replaced draw instruction.
func wordsOfWarDamage(g *game.Game, source, target, parked uuid.UUID) error {
	if target == uuid.Nil {
		return game.DrawDoneByID(parked).Run(g)
	}
	return g.DealDamageEachKeyedForEffect(source, []uuid.UUID{target}, 2,
		game.KeyedTail{Ref: wordsOfWarDrawResumes, Carry: []uuid.UUID{parked}})
}

// wordsOfWarDrawResumes pays what the replaced draw still owed. An on-disk
// key.
var wordsOfWarDrawResumes = game.RegisterTail("words-of-war/draw-resumes", func(g *game.Game, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 {
		return nil
	}
	return game.DrawDoneByID(o.Tail.Carry[0]).Run(g)
})
