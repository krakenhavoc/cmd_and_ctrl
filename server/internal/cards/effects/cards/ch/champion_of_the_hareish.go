package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Champion of the Hareish — Creature — Rabbit Soldier {W}, 1/1 (Mystery
// Booster 2 playtest, #5465):
//
//	"Buddy list (As this creature enters, if any of its creature types
//	 isn't on your buddy list, write one of them on your buddy list.)
//	 Whenever another creature enters the battlefield under your control,
//	 put a +1/+1 counter on Champion of the Hareish if one of that
//	 creature's creature types is on your buddy list. Otherwise, write one
//	 of its creature types on your buddy list."
//
// The buddy list is the player's (game/buddy_list.go): types written on
// it stay for the rest of the game, and each write is logged as the
// player's creature-type choice for this card. "Write one of them" offers
// the creature's types that are not on the list yet; a lone one is written
// without a question, and a creature with every creature type (changeling,
// CR 702.73a) asks over the whole vocabulary less what is already written.
//
// The as-enters write is the CR 614.12 slot (Spec.AsEnters), asked as the
// creature enters, as "choose a creature type" is. The trigger reads the
// entering creature's types as it resolves, or as it last existed if it
// has left (CR 608.2h), and puts the counter on this object only.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "91213e68-5a02-4a53-afd5-d317b02c5c93",
		Name:         "Champion of the Hareish",
		Completeness: effects.CompletenessFull,
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			ch := card.Effective()
			championWriteOneOf(ctx.Game, card.Controller, card.InstanceID, ch.Subtypes, ch.AllCreatureTypes)
			return nil
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, effects.AnotherCreatureEnteredUnderYourControl,
				"Champion of the Hareish — put a +1/+1 counter on it if one of that creature's creature types is on your buddy list; otherwise write one on it",
				championOfTheHareishEntered),
		},
	})
}

// championOfTheHareishEntered is the trigger's body.
func championOfTheHareishEntered(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	tc := ctx.Trigger()
	var subtypes []string
	all := false
	if tc.Object != nil && tc.Object.ID == tc.Event.CardID {
		// The permanent as it is, or as it last existed (CR 608.2h).
		if info, ok := g.PermanentForEffect(game.ObjectRef{ID: tc.Object.ID, Epoch: tc.Object.Epoch}); ok {
			subtypes, all = info.Characteristic.Subtypes, info.Characteristic.AllCreatureTypes
		} else {
			subtypes = tc.Object.Subtypes
		}
	} else if c, ok := g.LookupCardForEffect(tc.Event.CardID); ok && effects.OnBattlefield(g, c.InstanceID) {
		ch := c.Effective()
		subtypes, all = ch.Subtypes, ch.AllCreatureTypes
	}
	me := ctx.Controller()
	onList := all && len(g.BuddyListForEffect(me)) > 0
	for _, s := range subtypes {
		onList = onList || g.OnBuddyListForEffect(me, s)
	}
	if onList {
		if ctx.IsNewSourceObject(ctx.Source()) || !effects.OnBattlefield(g, ctx.Source()) {
			return nil
		}
		return effects.AddCounter{Target: ctx.Source(), Kind: "+1/+1", N: 1}.Apply(ctx)
	}
	championWriteOneOf(g, me, ctx.Source(), subtypes, all)
	return nil
}

// championWriteOneOf writes one of a creature's creature types that is not
// on `player`'s buddy list, asking which when there is a choice.
func championWriteOneOf(g *game.Game, player, source uuid.UUID, subtypes []string, all bool) {
	const question = "Champion of the Hareish — write one of its creature types on your buddy list"
	if all {
		g.QueueCreatureTypeChoiceThenForEffect(game.CreatureTypePrompt{
			Chooser:  player,
			Source:   source,
			Question: question,
			ThenTail: game.KeyedTail{Ref: championTypeChosen, Player: player, Source: source},
			Except:   g.BuddyListForEffect(player),
		})
		return
	}
	var options []game.ChoiceOption
	for _, s := range subtypes {
		t, ok := game.CanonicalCreatureType(s)
		if !ok || g.OnBuddyListForEffect(player, t) {
			continue
		}
		dup := false
		for _, o := range options {
			dup = dup || o.Label == t
		}
		if !dup {
			options = append(options, game.ChoiceOption{Label: t})
		}
	}
	switch len(options) {
	case 0:
		return
	case 1:
		g.WriteOnBuddyListForEffect(player, source, options[0].Label)
		return
	}
	g.QueueOptionPickForEffect(game.OptionPickPrompt{
		Chooser:  player,
		Source:   source,
		Question: question,
		Options:  options,
		ThenKey:  championTypePicked,
		Carry:    []uuid.UUID{player},
	})
}

// championTypePicked and championTypeChosen write the answer. On-disk
// keys: never renamed, never reused.
var championTypePicked = effects.OptionPickThen("option-pick/champion-of-the-hareish-buddy-list", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Option == nil {
		return nil
	}
	ctx.Game.WriteOnBuddyListForEffect(r.Chooser, r.Source, r.Option.Label)
	return nil
})

var championTypeChosen = effects.CreatureTypeChosen("creature-type/champion-of-the-hareish-buddy-list", func(ctx *effects.Context, t string, o game.TailOutcome) error {
	ctx.Game.WriteOnBuddyListForEffect(o.Tail.Player, o.Tail.Source, t)
	return nil
})
