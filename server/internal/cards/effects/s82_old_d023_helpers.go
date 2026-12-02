package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d023_helpers.go — Odyssey, gap batch d023 (#5613): Tombfire,
// Unifying Theory, Verdant Succession and Traveling Plague.

// OldD023Tombfire is "Target player exiles all cards with flashback from their
// graveyard": every card in that player's graveyard that has flashback
// (CR 702.34a), judged as the spell resolves, exiled together.
func OldD023Tombfire(g *game.Game, item *game.StackItem) error {
	if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetPlayer {
		return nil
	}
	p := g.PlayerByIDForEffect(item.Targets[0].ID)
	if p == nil {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range p.Graveyard.Cards {
		if game.HasFlashback(c) {
			ids = append(ids, c.InstanceID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	g.ExileCardsForEffect(ids)
	return nil
}

// OldD023UnifyingTheoryPaid is the paid branch of "that player may pay {2}. If
// the player does, they draw a card": the caster, who paid, draws.
var OldD023UnifyingTheoryPaid = PayUnlessBranches("pay-unless/old-d023-unifying-theory-draw",
	func(ctx *Context, r game.PayUnlessAnswer) error {
		return DrawCards{Player: r.Chooser, N: 1}.Apply(ctx)
	}, nil)

// OldD023AGreenNontokenCreatureDied is "a green nontoken creature dies": any
// player's, green as it last existed on the battlefield (CR 603.10a).
func OldD023AGreenNontokenCreatureDied(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	dead, ok := DiedCreature(ev, g)
	return ok && !IsToken(dead) && LeftAsColor(ev, dead, source.TextColor("G"))
}

// OldD023VerdantSuccession is the effect: the dead creature's controller (as it
// last was) may search their library for a card with the same name, put it onto
// the battlefield, then shuffle. The name is the creature's as it last existed.
func OldD023VerdantSuccession(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil || item.Trigger.Object == nil {
		return nil
	}
	dead, ok := g.LookupCardForEffect(item.Trigger.Event.CardID)
	if !ok {
		return nil
	}
	name := item.Trigger.Object.Name
	owner := LeftUnderControlOf(item.Trigger.Event, dead)
	return SearchLibrary{
		Player:    owner,
		Predicate: func(c game.Card) bool { return game.CardNameMatches(c, name) },
		Dest:      game.ZoneBattlefield,
		Limit:     1,
		Shuffle:   true,
		Optional:  true,
		Reason:    "Verdant Succession — you may search for a card named " + name,
	}.Apply(NewContext(g, item))
}

// OldD023TravelingPlagueMinus is "Enchanted creature gets -1/-1 for each plague
// counter on this Aura": a layer 7c modify, read live from the Aura's counters.
func OldD023TravelingPlagueMinus() game.StaticAbility {
	return game.StaticAbility{
		Label:     "Enchanted creature gets -1/-1 for each plague counter on this Aura.",
		Layer:     game.Layer7PT,
		SubLayer:  game.SubLayer7C_Modify,
		AppliesTo: AttachedToSource,
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
			n := source.Counters["plague"]
			c.Power -= n
			c.Toughness -= n
		},
	}
}

// OldD023TravelingPlagueReturn is "When enchanted creature leaves the
// battlefield, that creature's controller returns this Aura from its owner's
// graveyard to the battlefield": the controller, as the creature last was, picks
// the creature it enchants (CR 303.4f) and the Aura comes back under its owner's
// control, only if it is still in the graveyard.
func OldD023TravelingPlagueReturn(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	gone, ok := g.LookupCardForEffect(item.Trigger.Event.CardID)
	if !ok {
		return nil
	}
	chooser := LeftUnderControlOf(item.Trigger.Event, gone)
	z := g.FindCardZoneForEffect(item.SourceCardID)
	if z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	var creatures []uuid.UUID
	for _, b := range g.BattlefieldCardsForEffect() {
		if b.IsCreature() {
			creatures = append(creatures, b.InstanceID)
		}
	}
	if len(creatures) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  chooser,
		Source:   item.SourceCardID,
		Question: "Traveling Plague — choose the creature it enchants",
		Cards:    creatures,
		Min:      1,
		Max:      1,
		ThenKey:  oldD023TravelingPlaguePlaced,
		LiveZone: game.ZoneBattlefield,
		Asked:    game.NewAskedItem(NewContext(g, item).Item),
	})
	return nil
}

var oldD023TravelingPlaguePlaced = AskedPick("choose-cards/old-d023-traveling-plague-return", func(ctx *Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	z := ctx.Game.FindCardZoneForEffect(r.Source)
	if z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	return ctx.Game.PutOntoBattlefieldTogetherKeyedForEffect(
		[]game.BatchEntry{{CardID: r.Source, From: z.Kind}},
		game.ZoneEntryOptions{AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: r.Picked[0]}},
		game.KeyedTail{})
})
