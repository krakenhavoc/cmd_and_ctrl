package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d014_helpers.go — shapes the second Odyssey gap batch (d014, #5613)
// shares. Its own file so a concurrent batch never collides here.
//
// Append-only: add a builder, never change what one means.

// OldD014SelfPTWhileYourGraveyardIsEmpty is "This creature gets +P/+T as long
// as there are no cards in your graveyard" (Gorilla Titan): a layer 7c
// self-modifier read live on every recompute, the way FraThresholdSelfPT is
// for seven cards.
func OldD014SelfPTWhileYourGraveyardIsEmpty(power, toughness int) game.StaticAbility {
	return game.StaticAbility{
		Label:    "Gets " + SignedPT(power, toughness) + " while there are no cards in your graveyard.",
		Layer:    game.Layer7PT,
		SubLayer: game.SubLayer7C_Modify,
		AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
			return target.InstanceID == source.InstanceID && B31GraveyardSize(g, source.Controller) == 0
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Power += power
			c.Toughness += toughness
		},
	}
}

// OldD014DiscardForKeywordRow is the one ability of Face of Fear and Fledgling
// Imp, "<cost>, Discard a card: This creature gains <keyword> until end of
// turn." The discard is a cost, paid as the ability is activated (CR 602.2b).
func OldD014DiscardForKeywordRow(name, mana, keyword string) ActivatedAbility {
	return ActivatedAbility{
		Label:   mana + ", Discard a card: This creature gains " + keyword + " until end of turn.",
		Purpose: game.Purpose{Answers: game.AnswerCombatGrant, Pump: &game.Pump{Keywords: []string{keyword}}},
		Cost:    Plus(ManaCost(mana), DiscardACard()),
		Effect:  ThisGainsKeywordUntilEndOfTurn(keyword, name+" — "+keyword+" until end of turn"),
	}
}

// OldD014TheyExileOrYouMayDraw is the body of Gravestorm's upkeep trigger,
// "target opponent may exile a card from their graveyard. If that player
// doesn't, you may draw a card." The opponent is offered their graveyard (a
// pick of none, or an empty graveyard, is "doesn't"), then the trigger's
// controller is asked whether to draw.
func OldD014TheyExileOrYouMayDraw(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok || t.Kind != game.TargetPlayer || !ctx.IsTargetLegal(t) {
		return nil
	}
	cards := EchoOfEonsGraveyardCardIDs(g, t.ID)
	if len(cards) == 0 {
		return oldD014AskToDraw(ctx)
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    t.ID,
		FromPlayer: t.ID,
		Source:     item.SourceCardID,
		Question:   "Gravestorm — exile a card from your graveyard, or its controller may draw a card",
		Cards:      cards,
		Min:        0,
		Max:        1,
		ThenKey:    oldD014ExilePicked,
		LiveZone:   game.ZoneGraveyard,
		Asked:      game.NewAskedItem(item),
	})
	return nil
}

var oldD014ExilePicked = AskedPick("choose-cards/gravestorm-exile-or-draw", func(ctx *Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return oldD014AskToDraw(ctx)
	}
	return ExileTarget{Target: r.Picked[0]}.Apply(ctx)
})

func oldD014AskToDraw(ctx *Context) error {
	return MayChoice{
		Player:   ctx.Controller(),
		Question: "Gravestorm — draw a card?",
		Draws:    1,
		Then:     oldD014MayDraw,
	}.Apply(ctx)
}

var oldD014MayDraw = MayYes("confirm/gravestorm-draw", func(ctx *Context, _ game.ConfirmAnswer) error {
	return DrawCards{Player: ctx.Controller(), N: 1}.Apply(ctx)
})

// OldD014RevealAndDiscardDuplicates is Hint of Insanity's body: the target
// player reveals their hand, then discards every nonland card in it whose name
// is the same as another card in that hand (every copy of a pair, not all but
// one). The discards are one batch (CR 701.8).
func OldD014RevealAndDiscardDuplicates(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	player, ok := FirstLegalPlayerTarget(ctx)
	if !ok {
		return nil
	}
	p := g.PlayerByIDForEffect(player)
	if p == nil || p.Hand == nil {
		return nil
	}
	g.RevealHandForEffect(player)
	count := map[string]int{}
	for _, c := range p.Hand.Cards {
		count[c.Name]++
	}
	var doomed []uuid.UUID
	for _, c := range p.Hand.Cards {
		if !c.IsLand() && count[c.Name] >= 2 {
			doomed = append(doomed, c.InstanceID)
		}
	}
	if len(doomed) == 0 {
		return nil
	}
	return g.DiscardCardsKeyedForEffect(player, doomed, item.SourceCardID, game.KeyedTail{})
}
