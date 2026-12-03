package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f124_helpers.go — S82 GAP7 batch f124 (#6479): perpetual changes
// (seam S7-04), Alchemy cards.

// Gap7F124Player returns `player`'s zone of the kind, or nil.
func gap7F124ZoneOf(g *game.Game, player uuid.UUID, kind game.ZoneKind) *game.Zone {
	p := g.PlayerByIDForEffect(player)
	if p == nil {
		return nil
	}
	switch kind {
	case game.ZoneHand:
		return p.Hand
	case game.ZoneLibrary:
		return p.Library
	case game.ZoneGraveyard:
		return p.Graveyard
	}
	return nil
}

// Gap7F124CardsIn lists the cards of `player`'s zone that match.
func Gap7F124CardsIn(g *game.Game, player uuid.UUID, kind game.ZoneKind, match func(c game.Card) bool) []game.Card {
	z := gap7F124ZoneOf(g, player, kind)
	if z == nil {
		return nil
	}
	var out []game.Card
	for _, c := range z.Cards {
		if match == nil || match(c) {
			out = append(out, c)
		}
	}
	return out
}

// Gap7F124Perpetually is "<those cards> perpetually <mods>".
func Gap7F124Perpetually(ctx *Context, cards []game.Card, mods ...game.Mod) error {
	for _, c := range cards {
		if err := PerpetuallyModifyCard(ctx, c.InstanceID, mods...); err != nil {
			return err
		}
	}
	return nil
}

// Gap7F124SpeartailEnrage is Stalwart Speartail's enrage body: "other
// Dinosaurs you control and Dinosaur cards in your hand and library
// perpetually get +1/+1". The permanents are the Dinosaurs on the battlefield
// other than the source, read as the ability resolves; the cards are those in
// the hand and the library. Each gets one perpetual +1/+1 (S7-04).
func Gap7F124SpeartailEnrage(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	dino := ctx.TextSubtype("Dinosaur")
	isDino := func(c game.Card) bool { return c.HasSubtype(dino) }
	var cards []game.Card
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == ctx.Controller() && c.InstanceID != ctx.Source() && isDino(c) {
			cards = append(cards, c)
		}
	}
	cards = append(cards, Gap7F124CardsIn(g, ctx.Controller(), game.ZoneHand, isDino)...)
	cards = append(cards, Gap7F124CardsIn(g, ctx.Controller(), game.ZoneLibrary, isDino)...)
	return Gap7F124Perpetually(ctx, cards, game.ModifyPTMod(1, 1))
}

// Gap7F124IsPartyCard is "a party creature card": a creature that is a
// Cleric, a Rogue, a Warrior or a Wizard (CR 700.8).
func Gap7F124IsPartyCard(c game.Card) bool {
	if !c.IsCreature() {
		return false
	}
	for _, t := range FinB9PartyTypes {
		if c.HasSubtype(t) {
			return true
		}
	}
	return false
}

// Gap7F124YouCastAPartySpell is "whenever you cast a party spell": a spell
// of a Cleric, Rogue, Warrior or Wizard.
func Gap7F124YouCastAPartySpell(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
	return YouCast(func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		for _, t := range FinB9PartyTypes {
			if c.HasSubtype(t) {
				return true
			}
		}
		return false
	})(ev, source, lki, g)
}

// Gap7F124MycoidResurrection is the whole spell: "Fathomless descent — Each
// creature card in your graveyard perpetually gets +X/+X, where X is the
// number of permanent cards in your graveyard. Then return a creature card
// from your graveyard to the battlefield." X is read once, as the spell
// starts to resolve, then the creature cards (a card in a graveyard is a
// creature card by its printed types, plus perpetual type changes) each get it;
// the return is the controller's choice among the creature cards.
func Gap7F124MycoidResurrection(_ *game.StackItem, ctx *Context) error {
	g := ctx.Game
	x := PermanentCardsInGraveyard(g, ctx.Controller())
	creatures := Gap7F124CardsIn(g, ctx.Controller(), game.ZoneGraveyard, func(c game.Card) bool { return c.IsCreature() })
	if x > 0 {
		if err := Gap7F124Perpetually(ctx, creatures, game.ModifyPTMod(x, x)); err != nil {
			return err
		}
	}
	// "A creature card" is read again now: the first step cannot change which
	// cards are creature cards, so the same list is the choice.
	if len(creatures) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, 0, len(creatures))
	for _, c := range creatures {
		ids = append(ids, c.InstanceID)
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    ctx.Controller(),
		FromPlayer: ctx.Controller(),
		Source:     ctx.Source(),
		Question:   "Mycoid Resurrection — return a creature card from your graveyard to the battlefield",
		Cards:      ids,
		Min:        1,
		Max:        1,
		ThenKey:    gap7F124MycoidReturn,
		LiveZone:   game.ZoneGraveyard,
	})
	return nil
}

var gap7F124MycoidReturn = game.RegisterChooseCardsThen("choose-cards/gap7-f124-mycoid-resurrection-return", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	return g.ReturnFromGraveyardUnderControlForEffect(r.Picked[0], game.ZoneBattlefield, r.Chooser)
})
