package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f123_helpers.go — S82 GAP7 batch f123 (#6479): perpetual changes
// (seam S7-04), Edge of Eternities and Foundations-era Alchemy cards.

// Gap7F123DinaPick is Dina, Flesh Sower's death trigger body: "choose a
// creature card in your hand. It perpetually gains trample and gets +X/+X,
// where X is Dina's power". X is Dina's last-known power (the item's
// Params.Amount, CR 603.10a) and rides the prompt as data.
var Gap7F123DinaPick = func() Effect {
	then := game.RegisterChooseCardsThen("choose-cards/dina-flesh-sower-trample-and-grow", func(g *game.Game, r game.CardsChosen) error {
		if len(r.Picked) == 0 || len(r.Nums) == 0 {
			return nil
		}
		if err := g.GainKeywordPerpetuallyForEffect(r.Picked[0], "trample"); err != nil {
			return err
		}
		if r.Nums[0] == 0 {
			return nil
		}
		return g.PerpetuallyModifyForEffect(r.Picked[0], "Dina, Flesh Sower", game.ModifyPTMod(r.Nums[0], r.Nums[0]))
	})
	return func(g *game.Game, item *game.StackItem) error {
		var ids []uuid.UUID
		for _, c := range Gap7F123HandCreatureCards(g, item.Controller) {
			ids = append(ids, c.InstanceID)
		}
		if len(ids) == 0 {
			return nil
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:    item.Controller,
			FromPlayer: item.Controller,
			Source:     item.SourceCardID,
			Question:   "Dina, Flesh Sower — choose a creature card in your hand",
			Cards:      ids,
			Min:        1,
			Max:        1,
			ThenKey:    then,
			LiveZone:   game.ZoneHand,
			CarryNums:  []int{item.Params.Amount},
		})
		return nil
	}
}()

// Gap7F123OwnedCards lists the cards `player` owns, in every zone but the
// stack, that match: "all artifact creature cards and Spacecraft cards you
// own" (Network Marauder). A perpetual change is part of the card in every
// zone (S7-04), so the permanents among them count; a token is never a card
// (CR 108.2b).
func Gap7F123OwnedCards(g *game.Game, player uuid.UUID, match func(c game.Card) bool) []game.Card {
	p := g.PlayerByIDForEffect(player)
	if p == nil {
		return nil
	}
	var out []game.Card
	for _, z := range []*game.Zone{p.Hand, p.Library, p.Graveyard, g.Exile} {
		if z == nil {
			continue
		}
		for _, c := range z.Cards {
			if c.Owner == player && !c.IsToken() && match(c) {
				out = append(out, c)
			}
		}
	}
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Owner == player && !c.IsToken() && match(c) {
			out = append(out, c)
		}
	}
	return out
}

// Gap7F123KavaronEntered is Kavaron Consumed's rider on the card that
// entered: it perpetually becomes an artifact creature with base power and
// toughness 4/4 and gains haste, and is sacrificed at the beginning of the
// next end step.
var Gap7F123KavaronEntered = PutFromHandTail("kavaron-consumed/entered", func(ctx *Context, res PutFromHandResult) error {
	if res.Entered == uuid.Nil {
		return nil
	}
	mods := append([]game.Mod{game.AddTypesMod("Artifact", "Creature")}, game.SetBasePTMods(4, 4)...)
	mods = append(mods, game.AddKeywordsMod("haste"))
	if err := PerpetuallyModifyCard(ctx, res.Entered, mods...); err != nil {
		return err
	}
	return oldB835SacrificeAtNextEndStep(ctx, res.Entered, "Kavaron Consumed")
})

// Gap7F123MarauderEntered is "when this creature enters and whenever another
// artifact you control with mana value 3 or greater enters": the source
// itself, or another artifact its controller controls whose mana value is 3
// or more.
func Gap7F123MarauderEntered(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.CardID == source.InstanceID {
		return true
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.Controller == source.Controller && c.IsArtifact() && c.ManaValue() >= 3
}

// Gap7F123AnotherCreatureYouControlEnters is "whenever another creature you
// control enters".
func Gap7F123AnotherCreatureYouControlEnters(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.CardID == source.InstanceID {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.Controller == source.Controller && c.IsCreature()
}

// gap7F123PupaKeywords are the twelve keywords Mutable Pupa copies, in the
// order the card prints them.
var gap7F123PupaKeywords = []string{"flying", "first strike", "double strike", "deathtouch", "haste", "hexproof",
	"indestructible", "lifelink", "menace", "reach", "trample", "vigilance"}

// Gap7F123PupaCopyKeywords is Mutable Pupa's trigger: the entering creature's
// keywords, among the listed ones, become perpetual keywords of the source.
// The trigger's object is the creature that entered (the item's Params.Object).
func Gap7F123PupaCopyKeywords(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if !OnBattlefield(g, ctx.Source()) {
		return nil
	}
	c, ok := g.LookupCardForEffect(item.Params.Object.ID)
	if !ok {
		return nil
	}
	for _, kw := range gap7F123PupaKeywords {
		if game.HasKeyword(&c, kw) {
			if err := g.GainKeywordPerpetuallyForEffect(ctx.Source(), kw); err != nil {
				return err
			}
		}
	}
	return nil
}

// Gap7F123EnteredObject is Build for a trigger whose body reads the creature
// that entered: the item's Params.Object names it, with its object epoch
// (CR 400.7).
func Gap7F123EnteredObject(label string) func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
}

// Gap7F123HandCreatureCards lists the creature cards in `player`'s hand.
func Gap7F123HandCreatureCards(g *game.Game, player uuid.UUID) []game.Card {
	p := g.PlayerByIDForEffect(player)
	if p == nil || p.Hand == nil {
		return nil
	}
	var out []game.Card
	for _, c := range p.Hand.Cards {
		if c.IsCreature() {
			out = append(out, c)
		}
	}
	return out
}

// Gap7F123PerpetuallyEach is "<those cards> perpetually <mods>".
func Gap7F123PerpetuallyEach(ctx *Context, cards []game.Card, mods ...game.Mod) error {
	for _, c := range cards {
		if err := PerpetuallyModifyCard(ctx, c.InstanceID, mods...); err != nil {
			return err
		}
	}
	return nil
}
