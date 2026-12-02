package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d086_helpers.go — the shared parts of Future Sight gap batch d086
// (#5594): aura swap (Arcanum Wings), the mass time-counter modes of Dust of
// Moments, Cloudseeder's Cloud Sprite token and Baru's Forest landfall.

// --- Aura swap (CR 702.65) ---

// OldD086AuraSwap is "Aura swap {cost}" (CR 702.65a): "{Cost}: You may
// exchange this permanent with an Aura card in your hand." The Aura card
// that can legally enchant what this one enchants is offered; the chosen one
// enters from the hand attached to that same permanent and this Aura returns
// to its owner's hand. If either half can't be completed the ability has no
// effect (CR 702.65b): an Aura its controller does not own, one attached to
// nothing, and a hand with no Aura that could enchant the host all do
// nothing.
func OldD086AuraSwap(cost string) ActivatedAbility {
	return ActivatedAbility{
		Label:   "Aura swap " + cost,
		Purpose: game.Purpose{Answers: game.AnswerValue},
		Cost:    ManaCost(cost),
		Effect:  oldD086AuraSwapOffer,
	}
}

func oldD086AuraSwapOffer(g *game.Game, item *game.StackItem) error {
	src, ok := BattlefieldCardForEffect(g, item.SourceCardID)
	if !ok || SourceIsNewObject(g, item) || src.Owner != item.Controller || src.AttachedTo.Kind != game.TargetCard {
		return nil
	}
	host := src.AttachedTo.ID
	p := g.PlayerByIDForEffect(item.Controller)
	if p == nil || p.Eliminated || p.Hand == nil {
		return nil
	}
	var cands []uuid.UUID
	for _, c := range p.Hand.Cards {
		if c.IsAura() && !c.IsToken() && CanBeAttachedTo(g, item.Controller, c, host) {
			cands = append(cands, c.InstanceID)
		}
	}
	if len(cands) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Destination: game.ChooseOntoBattlefield,
		Chooser:     item.Controller,
		Source:      item.SourceCardID,
		Question:    "Aura swap — you may exchange " + src.Name + " with an Aura card in your hand",
		Cards:       cands,
		Min:         0,
		Max:         1,
		ThenKey:     oldD086AuraSwapPick,
		Carry:       []uuid.UUID{item.SourceCardID, host},
	})
	return nil
}

// oldD086AuraSwapPick puts the chosen Aura onto the battlefield attached to
// the host and, once it has entered, returns the old Aura to its owner's
// hand. The answer is checked again as it arrives (CR 608.2b). An on-disk
// key: never renamed, never reused.
var oldD086AuraSwapPick = game.RegisterChooseCardsThen("choose-cards/old-d086-aura-swap", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 || len(r.Carry) < 2 {
		return nil
	}
	old, host := r.Carry[0], r.Carry[1]
	src, ok := BattlefieldCardForEffect(g, old)
	if !ok || src.Owner != r.Chooser || src.AttachedTo.Kind != game.TargetCard || src.AttachedTo.ID != host {
		return nil
	}
	card, ok := g.LookupCardForEffect(r.Picked[0])
	z := g.FindCardZoneForEffect(r.Picked[0])
	if !ok || z == nil || z.Kind != game.ZoneHand || !CanBeAttachedTo(g, r.Chooser, card, host) {
		return nil
	}
	return g.PutFromHandOntoBattlefieldKeyedForEffect(r.Picked[0], game.HandEntryOptions{
		Controller: r.Chooser,
		AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: host},
	}, game.KeyedTail{Ref: oldD086AuraSwapEntered, Player: r.Chooser, Source: old, Carry: []uuid.UUID{old}})
})

// oldD086AuraSwapEntered is the second half of the exchange: the old Aura
// goes to its owner's hand once the new one is on the battlefield. An on-disk
// key: never renamed, never reused.
var oldD086AuraSwapEntered = CardTail("old-d086/aura-swap-entered", func(ctx *Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 || len(o.Tail.Carry) == 0 || !OnBattlefield(ctx.Game, o.Tail.Carry[0]) {
		return nil
	}
	return BounceToHand{Target: o.Tail.Carry[0]}.Apply(ctx)
})

// --- Dust of Moments ---

// OldD086TimeCounterObjects lists every permanent, and every suspended card in
// exile, as the instruction begins. withCounter keeps only the permanents that
// have a time counter on them.
func OldD086TimeCounterObjects(g *game.Game, withCounter bool) []uuid.UUID {
	var ids []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if !withCounter || c.Counters[game.CounterTime] > 0 {
			ids = append(ids, c.InstanceID)
		}
	}
	if g.Exile != nil {
		for _, c := range g.Exile.Cards {
			if game.CardHasSuspend(c) && c.Counters[game.CounterTime] > 0 {
				ids = append(ids, c.InstanceID)
			}
		}
	}
	return ids
}

// OldD086EachTimeCounters is Dust of Moments' two bullets: remove two time
// counters from each permanent and each suspended card, or put two on each
// permanent with a time counter on it and each suspended card. Removal takes
// up to two (CR 122.1); each object is read as it is reached (CR 608.2b).
func OldD086EachTimeCounters(ctx *Context, remove bool) error {
	for _, id := range OldD086TimeCounterObjects(ctx.Game, !remove) {
		c, ok := ctx.Game.LookupCardForEffect(id)
		if !ok {
			continue
		}
		delta := 2
		if remove {
			delta = -min(2, c.Counters[game.CounterTime])
		}
		if delta == 0 {
			continue
		}
		if err := ctx.Game.AddCounterByForEffect(ctx.Controller(), id, game.CounterTime, delta); err != nil {
			return err
		}
	}
	return nil
}

// --- Cloudseeder and Cloud Sprite ---

// OldD086CloudSpriteToken is the 1/1 blue Faerie Cloudseeder makes: "It has
// flying and 'This token can block only creatures with flying.'"
func OldD086CloudSpriteToken() game.Card { return TokenFromCatalog(printedOldD086CloudSpriteToken) }

// printedOldD086CloudSpriteToken is that token as PRINTED. Its slug is an
// on-disk identity.
func printedOldD086CloudSpriteToken() TokenTemplate {
	return TokenTemplate{
		Slug: "cloud-sprite",
		Card: game.Card{
			Name:      "Cloud Sprite",
			TypeLine:  "Token Creature — Faerie",
			Power:     1,
			Toughness: 1,
			Colors:    []string{"U"},
			Keywords:  []string{"flying"},
		},
		Text:       "Flying\nCloud Sprite can block only creatures with flying.",
		BlockRules: NemBlocksOnlyFlyers(OnSelf()),
	}
}

// OldD086AForestEntered is "whenever a Forest enters" (Baru): any player's
// Forest, read through the entering permanent's types.
func OldD086AForestEntered(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsLand() && c.HasSubtype(source.TextSubtype("Forest"))
}

// OldD086LandsYouControl counts the lands a player controls as the ability
// resolves.
func OldD086LandsYouControl(g *game.Game, you uuid.UUID) int {
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == you && c.IsLand() {
			n++
		}
	}
	return n
}
