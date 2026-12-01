package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldC002PumpPerOtherAttacking is "Whenever this creature attacks, it gets +N/+0
// until end of turn for each other attacking <type>" (Goblin Piledriver): the
// attacking creatures of the type other than the source, counted as the trigger
// resolves through the layered view. The type is a word of the source's text
// (CR 612.2).
func OldC002PumpPerOtherAttacking(subtype string, perCreature int, label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		word := g.TextReaderForEffect(item).TextSubtype(subtype)
		n := 0
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.InstanceID != item.SourceCardID && c.IsCreature() && c.HasSubtype(word) && c.AttackingTarget != uuid.Nil {
				n++
			}
		}
		if n == 0 {
			return nil
		}
		return BoostUntilEOT{Target: item.SourceCardID, Power: n * perCreature, Label: label}.Apply(NewContext(g, item))
	}
}

// OldC002PumpTargetSliverByTheSlivers is "Target Sliver creature gets +X/+0 until
// end of turn, where X is the number of Slivers on the battlefield" (Magma Sliver):
// the Slivers (any permanent with the type, a changeling's included) of every
// player, counted as the ability resolves.
func OldC002PumpTargetSliverByTheSlivers(label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		id, ok := B16FirstLegalTargetCard(ctx)
		if !ok {
			return nil
		}
		word := g.TextReaderForEffect(item).TextSubtype("Sliver")
		n := 0
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].HasSubtype(word) {
				n++
			}
		}
		if n == 0 {
			return nil
		}
		return BoostUntilEOT{Target: id, Power: n, Label: label}.Apply(ctx)
	}
}

// OldC002FreneticFlip is Frenetic Sliver's granted ability: "If this permanent is
// on the battlefield, flip a coin. If you win the flip, exile this permanent and
// return it to the battlefield under its owner's control at the beginning of the
// next end step. If you lose the flip, sacrifice it."
func OldC002FreneticFlip(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id := ctx.Source()
	if id == uuid.Nil || ctx.IsNewSourceObject(id) || !OnBattlefield(g, id) {
		return nil
	}
	g.FlipCoinForEffect(game.CoinFlipSpec{
		Flipper:  ctx.Controller(),
		Source:   id,
		Question: "Frenetic Sliver — call the coin flip",
		ThenKey:  oldC002FreneticFlipped,
		Asked:    game.NewAskedItem(item),
	})
	return nil
}

// oldC002FreneticFlipped is the settled call. An on-disk key: never renamed, never
// reused.
var oldC002FreneticFlipped = CoinFlipThen("coin-flip/frenetic-sliver", func(ctx *Context, r game.CoinFlipped) error {
	id := ctx.Source()
	if id == uuid.Nil || ctx.IsNewSourceObject(id) || !OnBattlefield(ctx.Game, id) || len(r.Result.Won) == 0 {
		return nil
	}
	if !r.Result.Won[0] {
		return SacrificeThisIfStillOnBattlefield(ctx.Game, ctx.Item)
	}
	return exileCardsThenScheduleReturnBody(ctx, []uuid.UUID{id},
		"Frenetic Sliver — return it to the battlefield under its owner's control", ReturnExiledToOwnersBody)
})

// OldC002KaronaUpkeep is Karona's first trigger: the player whose upkeep it is
// untaps Karona and gains control of it, indefinitely.
func OldC002KaronaUpkeep(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id := ctx.Source()
	taker := ctx.Trigger().Event.Actor
	if id == uuid.Nil || ctx.IsNewSourceObject(id) || !OnBattlefield(g, id) || g.PlayerByIDForEffect(taker) == nil {
		return nil
	}
	if err := (UntapTarget{Target: id}).Apply(ctx); err != nil {
		return err
	}
	return GainControl{Target: id, Controller: taker, Duration: game.IndefiniteDuration(),
		Label: "Karona, False God — that player gains control of it"}.Apply(ctx)
}

// oldC002KaronaTypeChosen gives every creature of the chosen type +3/+3 until end
// of turn. An on-disk key.
var OldC002KaronaTypeChosen = CreatureTypeChosen("then/karona-false-god-type-chosen", func(ctx *Context, t string, _ game.TailOutcome) error {
	return BoostUntilEOT{
		Match:     OfCreatureType(t),
		Power:     3,
		Toughness: 3,
		Label:     "Karona, False God — +3/+3",
	}.Apply(ctx)
})

// OldC002Fateseal1 is "fateseal 1" (CR 701.29): the controller chooses an opponent,
// looks at the top card of that player's library, then may put it on the bottom.
func OldC002Fateseal1(g *game.Game, item *game.StackItem) error {
	return ChoosePlayer{
		Among:    Opponents,
		Question: "Fateseal 1 — choose an opponent",
		ThenKey:  oldC002FatesealChosen,
	}.Apply(NewContext(g, item))
}

// oldC002FatesealChosen looks at the chosen opponent's top card and asks whether to
// put it on the bottom. An on-disk key: never renamed, never reused.
var oldC002FatesealChosen = ChoosePlayerThen("option-pick/old-c002-fateseal", func(ctx *Context, chosen uuid.UUID, _ []uuid.UUID) error {
	if chosen == uuid.Nil {
		return nil
	}
	looked := ctx.Game.LookAtTopOfPlayersLibraryForEffect(ctx.Controller(), chosen, 1)
	if len(looked) == 0 {
		return nil
	}
	return MayChoice{
		Player:   ctx.Controller(),
		Question: "Fateseal 1 — put the top card of that library on the bottom?",
		YesLabel: "Put it on the bottom",
		NoLabel:  "Leave it on top",
		Then:     oldC002FatesealBottom,
		Carry:    []uuid.UUID{looked[0]},
	}.Apply(ctx)
})

// oldC002FatesealBottom puts the looked-at card, if it is still in a library, on
// the bottom of its owner's library. An on-disk key.
var oldC002FatesealBottom = MayYes("may/old-c002-fateseal-bottom", func(ctx *Context, r game.ConfirmAnswer) error {
	id := CarryAt(r, 0)
	if !BisonWhistleStillInLibrary(ctx.Game, id) {
		return nil
	}
	return ctx.Game.PutOnBottomInRandomOrderForEffect(ctx.Controller(), game.ZoneLibrary, []uuid.UUID{id})
})

// OldC002KinshipLook is Leaf-Crowned Elder's upkeep ability: look at the top card;
// if it shares a creature type with this creature, ask whether to reveal it.
func OldC002KinshipLook(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	looked := g.LookAtTopOfLibraryForEffect(item.Controller, 1)
	if len(looked) == 0 {
		return nil
	}
	elder, ok1 := g.LookupCardForEffect(item.SourceCardID)
	top, ok2 := g.LookupCardForEffect(looked[0])
	if !ok1 || !ok2 || !game.SharesCreatureType(&elder, &top) {
		return nil
	}
	return MayChoice{
		Player:   item.Controller,
		Question: "Leaf-Crowned Elder — reveal the top card of your library?",
		YesLabel: "Reveal it",
		NoLabel:  "Leave it on top",
		Then:     oldC002KinshipReveal,
		Carry:    looked,
	}.Apply(ctx)
}

// oldC002KinshipReveal reveals the card and offers to play it free. An on-disk key.
var oldC002KinshipReveal = MayYes("may/old-c002-kinship-reveal", func(ctx *Context, r game.ConfirmAnswer) error {
	g, you, id := ctx.Game, ctx.Controller(), CarryAt(r, 0)
	p := g.PlayerByIDForEffect(you)
	if p == nil || p.Library == nil || len(p.Library.Cards) == 0 || p.Library.Cards[len(p.Library.Cards)-1].InstanceID != id {
		return nil
	}
	g.RevealTopOfLibraryForEffect(you, ctx.Source(), 1, "Leaf-Crowned Elder — kinship reveal")
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return nil
	}
	if c.IsLand() {
		if !g.CanPlayLandDuringResolutionForEffect(you, id) {
			return nil
		}
		return MayChoice{
			Player:   you,
			Question: "Leaf-Crowned Elder — play the revealed land without paying its mana cost?",
			YesLabel: "Play it",
			NoLabel:  "Leave it on top",
			Then:     oldC002KinshipPlayLand,
			Carry:    []uuid.UUID{id},
		}.Apply(ctx)
	}
	perm := AnySpell.On(g.FreeCastFromLibraryPermission(you, ctx.Source(), "Leaf-Crowned Elder"))
	perm.LapseOnPass = game.LapseStaysInHand
	if len(FreeCastCandidates(g, &perm, []uuid.UUID{id})) == 0 {
		return nil
	}
	g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser:      you,
		Source:       ctx.Source(),
		Reason:       "Leaf-Crowned Elder",
		Cards:        []uuid.UUID{id},
		Permission:   &perm,
		Keyword:      game.MayCastKeywordFreeCast,
		AcceptLabel:  "Cast it free",
		DeclineLabel: "Leave it on top",
		Carry:        []uuid.UUID{id},
	})
	return nil
})

// oldC002KinshipPlayLand plays the revealed land from the top of the library. An
// on-disk key.
var oldC002KinshipPlayLand = MayYes("may/old-c002-kinship-play-land", func(ctx *Context, r game.ConfirmAnswer) error {
	id := CarryAt(r, 0)
	if !BisonWhistleStillInLibrary(ctx.Game, id) {
		return nil
	}
	_, err := ctx.Game.PlayLandDuringResolutionForEffect(ctx.Controller(), id)
	return err
})
