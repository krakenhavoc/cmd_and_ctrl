package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d059_helpers.go — shared rows for the Morningtide batch d059 (#5592).

// OldD059Kinship is the ability word kinship (CR 207.2c): "At the beginning of
// your upkeep, you may look at the top card of your library. If it shares a
// creature type with this creature, you may reveal it. If you do, <body>."
//
// The upkeep trigger is optional (the look), the type test reads this creature as
// it is (changeling included, game.SharesCreatureType), and the reveal is a second
// question; a card that is not shared, not revealed, or whose body does nothing
// stays on top, having only been looked at. key is the on-disk key of the reveal
// answer: never renamed, never reused.
func OldD059Kinship(name, key string, body func(ctx *Context) error) game.TriggeredAbility {
	reveal := MayYes(key, func(ctx *Context, r game.ConfirmAnswer) error {
		g, you, id := ctx.Game, ctx.Controller(), CarryAt(r, 0)
		p := g.PlayerByIDForEffect(you)
		if p == nil || p.Library == nil || len(p.Library.Cards) == 0 || p.Library.Cards[len(p.Library.Cards)-1].InstanceID != id {
			return nil
		}
		g.RevealTopOfLibraryForEffect(you, ctx.Source(), 1, name+" — kinship reveal")
		return body(ctx)
	})
	return Optional(AtYourUpkeep(name+" — kinship: look at the top card of your library; if it shares a creature type with this creature, you may reveal it",
		func(g *game.Game, item *game.StackItem) error {
			ctx := NewContext(g, item)
			looked := g.LookAtTopOfLibraryForEffect(item.Controller, 1)
			if len(looked) == 0 {
				return nil
			}
			creature, ok1 := g.LookupCardForEffect(item.SourceCardID)
			top, ok2 := g.LookupCardForEffect(looked[0])
			if !ok1 || !ok2 || !game.SharesCreatureType(&creature, &top) {
				return nil
			}
			return MayChoice{
				Player:   item.Controller,
				Question: name + " — reveal the top card of your library?",
				YesLabel: "Reveal it",
				NoLabel:  "Leave it on top",
				Then:     reveal,
				Carry:    []uuid.UUID{looked[0]},
			}.Apply(ctx)
		}), name+" — look at the top card of your library?")
}

// OldD059AttachToAnEnteringSubtype is "Whenever a <subtype> creature enters, you
// may attach this Equipment to it" (Obsidian Battle-Axe): any creature of the type
// entering under any player's control, read through the layered view (a changeling
// counts). The attach happens only if the Equipment and the creature are both
// still on the battlefield as it resolves (CR 301.5c, 701.3b).
func OldD059AttachToAnEnteringSubtype(name, subtype string) game.TriggeredAbility {
	return game.TriggeredAbility{
		Watches: []game.EventKind{game.EventETB},
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
			if ev.Kind != game.EventETB || ev.CardID == source.InstanceID {
				return false
			}
			c, ok := g.LookupCardForEffect(ev.CardID)
			return ok && c.IsCreature() && c.HasSubtype(source.TextSubtype(subtype))
		},
		Key: name + " — you may attach this Equipment to the " + subtype + " that entered",
		Effect: func(g *game.Game, item *game.StackItem) error {
			return attachSourceToEntered(g, item.SourceCardID, item.Trigger.Event.CardID)
		},
		OptionalPrompt: &game.TriggerOptionalPrompt{
			Question: name + " — attach this Equipment to the " + subtype + " that entered?",
		},
	}
}

// OldD059RevealPickN is "<opponent> reveals three cards from their hand. You
// choose two of them. That player discards those cards." (Noggin Whack): the
// revealing player picks the cards to show (a hand of three or fewer is revealed
// whole and nobody is asked), only those are revealed to every player (CR
// 701.20a), and the effect's controller then picks up to two of the revealed cards
// (fewer when fewer were revealed) through the reveal-pick prompt; the revealing
// player discards them. Both prompts carry the asking item and a registered key, so
// a table waiting on either is a restore point.
type OldD059RevealPickN struct {
	name         string
	reveal, pick game.ChooseCardsThen
}

// NewOldD059RevealPickN registers the pair under two on-disk keys: never renamed,
// never reused.
func NewOldD059RevealPickN(name, revealKey, pickKey string) *OldD059RevealPickN {
	r := &OldD059RevealPickN{name: name}
	r.pick = AskedPick(pickKey, func(ctx *Context, c game.CardsChosen) error {
		if len(c.Picked) == 0 {
			return nil
		}
		return ctx.Game.DiscardCardsKeyedForEffect(c.From, c.Picked, ctx.Source(), game.KeyedTail{})
	})
	r.reveal = AskedPick(revealKey, func(ctx *Context, c game.CardsChosen) error {
		return r.revealAndPick(ctx, c.Chooser, c.Picked, 2)
	})
	return r
}

// Ask has opp reveal n cards from their hand and the controller choose pick of
// them. An empty hand reveals and asks nothing.
func (r *OldD059RevealPickN) Ask(ctx *Context, opp uuid.UUID, n, pick int) error {
	g := ctx.Game
	p := g.PlayerByIDForEffect(opp)
	if p == nil || p.Hand == nil {
		return nil
	}
	hand := make([]uuid.UUID, 0, len(p.Hand.Cards))
	for _, c := range p.Hand.Cards {
		hand = append(hand, c.InstanceID)
	}
	if n <= 0 || len(hand) == 0 {
		return nil
	}
	if n >= len(hand) {
		return r.revealAndPick(ctx, opp, hand, pick)
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    opp,
		FromPlayer: opp,
		Source:     ctx.Source(),
		Question:   r.name + " — reveal cards from your hand",
		Cards:      hand,
		Min:        n,
		Max:        n,
		LiveZone:   game.ZoneHand,
		ThenKey:    r.reveal,
		Asked:      game.NewAskedItem(ctx.Item),
	})
	return nil
}

func (r *OldD059RevealPickN) revealAndPick(ctx *Context, opp uuid.UUID, revealed []uuid.UUID, pick int) error {
	if len(revealed) == 0 {
		return nil
	}
	g := ctx.Game
	g.RevealForEffect(game.RevealSpec{
		Player: opp,
		Source: ctx.Source(),
		Reason: r.name + " — reveal cards from your hand",
		Cards:  revealed,
	})
	if pick > len(revealed) {
		pick = len(revealed)
	}
	_, err := g.RevealPickThenForEffect(game.RevealPickPrompt{
		Chooser:  ctx.Controller(),
		Owner:    opp,
		Source:   ctx.Source(),
		Question: r.name + " — choose two of those cards; that player discards them",
		Cards:    revealed,
		Min:      pick,
		Max:      pick,
		ThenKey:  r.pick,
		Asked:    game.NewAskedItem(ctx.Item),
	})
	return err
}
