package effects

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b865_helpers.go — Legends, batch 865 (S82 older sets, #5639):
// the shared pieces of Alchor's Tomb, Giant Slug and Nebuchadnezzar.

// alchorsTombColor is the second half of Alchor's Tomb: the target permanent
// becomes the chosen color with no end (CR 611.2a, 613.1e). The chosen letter
// is the tail's Word and the permanent its one carried ID. An on-disk key.
var alchorsTombColor = CardTail("then/s82-old-b865-alchors-tomb-color", func(ctx *Context, o game.TailOutcome) error {
	color := o.Tail.Word
	if color == "" || len(o.Tail.Carry) == 0 {
		return nil
	}
	return ScopedEffectFor{
		Target:   o.Tail.Carry[0],
		Mods:     []game.Mod{game.SetColorsMod(color)},
		Duration: game.IndefiniteDuration(),
		Label:    "Alchor's Tomb — becomes " + game.ColorName(color),
	}.Apply(ctx)
})

// OldB865AlchorsTomb is "Target permanent you control becomes the color of
// your choice": the target is chosen on activation, the color as the ability
// resolves. A target gone by then makes it do nothing and asks nothing
// (CR 608.2b).
func OldB865AlchorsTomb(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	then := ctx.ItemTail(alchorsTombColor)
	then.Carry = []uuid.UUID{id}
	ChooseColorTail(game.ColorForBenefit, g, item.Controller, item.SourceCardID, "Alchor's Tomb — choose a color", then)
	return nil
}

// giantSlugLandwalk is the second half of Giant Slug: the creature gains the
// landwalk of the chosen basic land type until end of that turn. The type is
// the tail's Word, the Slug its one carried ID. An on-disk key.
var giantSlugLandwalk = CardTail("then/s82-old-b865-giant-slug-landwalk", func(ctx *Context, o game.TailOutcome) error {
	if o.Tail.Word == "" || len(o.Tail.Carry) == 0 || !OnBattlefield(ctx.Game, o.Tail.Carry[0]) {
		return nil
	}
	return GrantKeywordUntilEOT{
		Target:   o.Tail.Carry[0],
		Keywords: []string{strings.ToLower(o.Tail.Word) + "walk"},
		Label:    "Giant Slug — " + strings.ToLower(o.Tail.Word) + "walk until end of turn",
	}.Apply(ctx)
})

// giantSlugUpkeep is the delayed trigger's body: if the Slug is still the
// permanent that was activated, its controller chooses a basic land type
// (CR 400.7: a Slug that left and came back is a new object).
var giantSlugUpkeep = game.SimpleDelayedBody("s82-old-b865/giant-slug-upkeep",
	func(g *game.Game, item *game.StackItem) error {
		if !SourceIsStillThisPermanent(g, item) {
			return nil
		}
		ctx := NewContext(g, item)
		then := ctx.ItemTail(giantSlugLandwalk)
		then.Carry = []uuid.UUID{item.SourceCardID}
		return ChooseBasicLandTypeTail(ctx, "Giant Slug — choose a basic land type", nil, then)
	})

// OldB865GiantSlug is "At the beginning of your next upkeep, choose a basic
// land type. This creature gains landwalk of the chosen type until the end of
// that turn": a delayed trigger for the controller's next upkeep (CR 603.7).
func OldB865GiantSlug(g *game.Game, item *game.StackItem) error {
	return ScheduleDelayedTrigger{
		At:                 game.StepUpkeep,
		ControllerTurnOnly: true,
		Label:              "Giant Slug — choose a basic land type; this creature gains landwalk of that type until end of turn",
		Body:               giantSlugUpkeep,
	}.Apply(NewContext(g, item))
}

// nebuchadnezzarNamed is the second half of Nebuchadnezzar: the target
// opponent reveals X cards at random from their hand, then discards every
// revealed card with the chosen name (CR 201.2). X, read from the
// activation, is the tail's first number. An on-disk key.
var nebuchadnezzarNamed = CardTail("card-name/s82-old-b865-nebuchadnezzar", func(ctx *Context, o game.TailOutcome) error {
	opp := TargetedPlayerOf(ctx)
	if opp == uuid.Nil || len(o.Tail.Nums) == 0 || o.Tail.Nums[0] <= 0 || o.Tail.Word == "" {
		return nil
	}
	pick := ctx.Game.ChooseAtRandomForEffect(RandomDraw(ctx), HandCardIDs(ctx.Game, opp), o.Tail.Nums[0])
	if len(pick) == 0 {
		return nil
	}
	ctx.Game.RevealForEffect(game.RevealSpec{Player: opp, Source: ctx.Source(), Cards: pick, Reason: "Nebuchadnezzar — cards at random from the hand"})
	var named []uuid.UUID
	for _, id := range pick {
		if c, ok := ctx.Game.LookupCardForEffect(id); ok && game.CardNameMatches(c, o.Tail.Word) {
			named = append(named, id)
		}
	}
	if len(named) == 0 {
		return nil
	}
	return ctx.Game.DiscardCardsKeyedForEffect(opp, named, ctx.Source(), game.KeyedTail{})
})

// OldB865Nebuchadnezzar is "Choose a card name. Target opponent reveals X
// cards at random from their hand. Then that player discards all cards with
// that name revealed this way." The name is free text asked as the ability
// resolves.
func OldB865Nebuchadnezzar() Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		then := ctx.ItemTail(nebuchadnezzarNamed)
		then.Nums = []int{ctx.X()}
		g.QueueCardNameChoiceKeyedForEffect(ctx.Controller(), ctx.Source(),
			"Nebuchadnezzar — choose a card name", then)
		return nil
	}
}

// OldB865KnowledgeVaultSacrifice is Knowledge Vault's {0} ability: "Sacrifice
// this artifact. If you do, discard your hand, then put all cards exiled with
// this artifact into their owners' hands." The cards are found by the object
// the Vault is now, before it goes.
func OldB865KnowledgeVaultSacrifice(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if !SourceIsStillThisPermanent(g, item) {
		return nil
	}
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range g.ExiledWithForEffect(game.PermissionCardRef(ref)) {
		ids = append(ids, c.InstanceID)
	}
	return SacrificePermanent{Target: item.SourceCardID, ThenTail: WithCarry(ctx.ItemTail(knowledgeVaultSacrificed), ids...)}.Apply(ctx)
}

// knowledgeVaultSacrificed is "if you do": discard the hand, then put the
// exiled cards (those still in exile) into their owners' hands. An on-disk key.
var knowledgeVaultSacrificed = CardTail("then/s82-old-b865-knowledge-vault-sacrificed", func(ctx *Context, o game.TailOutcome) error {
	if !OneWentThisWay(o) {
		return nil
	}
	if _, err := DiscardWholeHand(ctx.Game, ctx.Controller()); err != nil {
		return err
	}
	var ids []uuid.UUID
	for _, id := range o.Tail.Carry {
		if z := ctx.Game.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneExile {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	ctx.Game.BounceCardsToHandForEffect(ids)
	return nil
})
