package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Calim, Djinn Emperor — Legendary Creature — Djinn Noble {3}{U}{U}{U}, 5/6
// (Baldur's Gate, Arena Alchemy; #6479):
//
//	"Flying, ward {2}
//	 Calim's Breath — {1}{U}, Discard Calim: Tap up to one target nonland
//	 permanent. Draw a card. Then you may exile two other cards named Calim,
//	 Djinn Emperor from your graveyard. When you do, return Calim from your
//	 graveyard to the battlefield tapped.
//	 When you discard Calim, conjure a card named Calim, Djinn Emperor into your
//	 library seventh from the top."
//
// Two printed abilities beside the keywords. The first works from the hand
// (Zones, DiscardSelf: the channel shape), the discard being a cost. Its "then
// you may exile two other cards named Calim" asks at resolution over the other
// Calims in the graveyard: picking two exiles them and raises the reflexive
// "when you do" (CR 603.12), which returns the discarded Calim from the
// graveyard to the battlefield tapped, if it is still there. Fewer than two
// picked is declining. The second watches every zone a discard sends the card
// to (WhereverDiscarded), whether paid as that cost or made by any effect, and
// conjures another Calim seventh from the top of its owner's library
// (ConjureSpec.FromTop 7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7021aaad-549d-48be-996a-f3b439f5c10b",
		Name:            "Calim, Djinn Emperor",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "Calim's Breath — {1}{U}, Discard Calim: Tap up to one target nonland permanent. Draw a card. Then you may exile two other cards named Calim, Djinn Emperor from your graveyard. When you do, return Calim from your graveyard to the battlefield tapped.",
			Cost:    game.AbilityCost{Mana: "{1}{U}", DiscardSelf: true},
			Zones:   []game.ZoneKind{game.ZoneHand},
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Targets: effects.TargetPermanent("up to one target nonland permanent", effects.Nonland()).WithCount(0, 1),
			Effect:  calimBreath,
		}},
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{2}"), "Calim, Djinn Emperor — ward {2}"),
			effects.WhereverDiscarded(effects.On(game.EventDiscardCard,
				func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return ev.CardID == source.InstanceID && ev.Actor == source.Owner
				},
				"Calim, Djinn Emperor — conjure a card named Calim, Djinn Emperor into your library seventh from the top",
				effects.Do(effects.CheckConjure("Calim, Djinn Emperor", effects.Conjure{Names: []string{"Calim, Djinn Emperor"}, Zone: game.ZoneLibrary, FromTop: 7})))),
		},
	})
}

// calimBreath taps the target (if any is still legal), draws, and then offers
// the exile of two other Calims from the graveyard.
func calimBreath(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetCard {
			if err := (effects.TapTarget{Target: t.ID}).Apply(ctx); err != nil {
				return err
			}
			break
		}
	}
	if err := (effects.DrawCards{N: 1}).Apply(ctx); err != nil {
		return err
	}
	p := g.PlayerByIDForEffect(item.Controller)
	if p == nil || p.Graveyard == nil {
		return nil
	}
	var others []uuid.UUID
	for _, c := range p.Graveyard.Cards {
		if c.InstanceID != item.SourceCardID && c.Name == "Calim, Djinn Emperor" {
			others = append(others, c.InstanceID)
		}
	}
	if len(others) < 2 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Calim, Djinn Emperor — you may exile two other cards named Calim, Djinn Emperor from your graveyard (pick two, or none to decline)",
		Cards:    others,
		Min:      0,
		Max:      2,
		Zone:     game.ZoneGraveyard,
		LiveZone: game.ZoneGraveyard,
		ThenKey:  calimExiled,
		Asked:    game.NewAskedItem(item),
	})
	return nil
}

// calimExiled exiles the two picked Calims (one picked is declining) and raises
// "when you do, return Calim from your graveyard to the battlefield tapped". An
// on-disk key: never renamed, never reused.
var calimExiled = effects.AskedPick("choose-cards/calim-djinn-emperor-exile-two", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) != 2 {
		return nil
	}
	return ctx.Game.ExileCardsKeyedForEffect(r.Picked, ctx.ItemTail(calimBothExiled))
})

// calimBothExiled is "when you do" once both Calims have reached exile (a card
// a replacement sent elsewhere, or that left the graveyard in response, is not
// exiled, and the reflexive trigger needs both). An on-disk key: never
// renamed, never reused.
var calimBothExiled = effects.CardTail("exile/calim-djinn-emperor-both-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) != 2 {
		return nil
	}
	return effects.WhenYouDo("Calim, Djinn Emperor — return Calim from your graveyard to the battlefield tapped", calimReturnBody).Apply(ctx)
})

// calimReturnBody returns the discarded Calim, if it is still in its owner's
// graveyard, to the battlefield tapped.
var calimReturnBody = game.ReflexiveBody("calim-djinn-emperor/return-tapped",
	effects.SimpleBody(func(g *game.Game, item *game.StackItem) error {
		z := g.FindCardZoneForEffect(item.SourceCardID)
		if z == nil || z.Kind != game.ZoneGraveyard {
			return nil
		}
		return effects.ReturnFromGraveyard{Target: item.SourceCardID, Dest: game.ZoneBattlefield, Tapped: true}.Apply(effects.NewContext(g, item))
	}), nil)
