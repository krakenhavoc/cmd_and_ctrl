package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "until/n-land-cards" is the stop clause of the mill Mind Grind used before
// ADR 0013's amendment of 2026-12-28. No card starts one now; a table saved in
// the middle of one still names it. An on-disk key.
var _ = game.RegisterMillUntil("until/n-land-cards", func(landed []game.Card, n int) bool {
	return landsAmong(landed) >= n
})

// landsAmong is how many of the cards are lands.
func landsAmong(cards []game.Card) int {
	lands := 0
	for _, c := range cards {
		if c.IsLand() {
			lands++
		}
	}
	return lands
}

// soulFoundryImprintPick exiles the picked card linked to the permanent that
// asked (CR 607.2a), keyed: the asking item rides the prompt as data. An
// on-disk key.
var soulFoundryImprintPick = AskedPick("choose-cards/s82-buildable-now-soul-foundry-imprint", func(ctx *Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	ref, ok := ctx.Game.SourceObjectForEffect(ctx.Item)
	if !ok {
		return nil
	}
	return ctx.Game.ExileLinkedForEffect(ref, r.Picked[0])
})

// ImprintCreatureCardFromHand is Soul Foundry's "Imprint — When this artifact
// enters, you may exile a creature card from your hand": the pick exiles the
// card linked to the Foundry object (CR 607.2a), so a second Foundry's card,
// or one a Foundry imprinted before it left and came back, is never the one
// copied.
func ImprintCreatureCardFromHand(question string) func(g *game.Game, item *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		controller, source := item.Controller, item.SourceCardID
		if _, ok := g.SourceObjectForEffect(item); !ok {
			return nil
		}
		p := g.PlayerByIDForEffect(controller)
		if p == nil || p.Hand == nil {
			return nil
		}
		var candidates []uuid.UUID
		for _, c := range p.Hand.Cards {
			if c.IsCreature() {
				candidates = append(candidates, c.InstanceID)
			}
		}
		if len(candidates) == 0 {
			return nil
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:  controller,
			Source:   source,
			Question: question,
			Cards:    candidates,
			Min:      0,
			Max:      1,
			ThenKey:  soulFoundryImprintPick,
			LiveZone: game.ZoneHand,
			Asked:    game.NewAskedItem(item),
		})
		return nil
	}
}

// TokenCopyOfTheExiledCard is "Create a token that's a copy of the exiled
// card": the card exiled with this permanent, copied by its printed copiable
// values where it sits in exile (CR 707.2). With nothing imprinted it makes
// nothing.
func TokenCopyOfTheExiledCard(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	linked := g.ExiledWithForEffect(game.PermissionCardRef(ref))
	if len(linked) == 0 {
		return nil
	}
	return CreateTokenCopy{Controller: item.Controller, Copy: linked[len(linked)-1].InstanceID, N: 1}.Apply(ctx)
}

// TapEnchantedLand is "Tap enchanted land" as an Aura's activation cost: one
// untapped land, the one the Aura is attached to (TargetSpec.IsTheSourcesHost).
// Like every tap-others cost it is not the {T} symbol, and it does not
// target.
func TapEnchantedLand() game.AbilityCost {
	spec := TargetPermanent("enchanted land", Land())
	spec.IsTheSourcesHost = true
	return game.AbilityCost{TapOthers: &game.TapOthersCost{
		Count:  1,
		Filter: spec,
		Label:  "enchanted land",
	}}
}

// MayRevealFirstDrawPrompt is the body of "you may reveal the first card you
// draw each turn as you draw it" for a reveal that only matters when the card
// is an instant or sorcery (Inquisitor Eisenhorn, God-Eternal Kefnet): the
// controller is asked whether to reveal it, and a yes runs `then` on the
// trigger's item. Revealing any other first card does nothing but show it, so
// that card has no prompt.
func MayRevealFirstDrawPrompt(question string, then game.ConfirmThen) func(g *game.Game, item *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		return MayChoice{Question: question, Then: then}.Apply(NewContext(g, item))
	}
}

// FirstCardDrawnIsAnInstantOrSorcery is the When of "the first card you draw
// each turn" being an instant or sorcery card (Inquisitor Eisenhorn,
// God-Eternal Kefnet): a draw by the permanent's controller that is the first
// of their turn, of a card that is an instant or a sorcery.
func FirstCardDrawnIsAnInstantOrSorcery(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Actor != source.Controller || g.TurnTallyFor(source.Controller).CardsDrawn != 1 {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && (c.IsInstant() || c.HasCardType("sorcery"))
}
