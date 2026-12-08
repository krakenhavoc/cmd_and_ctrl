package cardshu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// ImGoingOnAnAdventureOracle is I'm Going On An Adventure!'s oracle ID.
const ImGoingOnAnAdventureOracle = "d00b7954-0efe-4f90-8268-556a02131b34"

// imGoingExploresBody is "it explores": the creature that came back from
// its adventure, under the delayed trigger's controller's instruction,
// as it is now (CR 400.7: a creature that left again gets no counter,
// CR 701.44c). An on-disk key.
var imGoingExploresBody = game.SimpleDelayedBody("delayed/im-going-on-an-adventure-explores", func(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	entered := ctx.PayloadCards()
	if len(entered) == 0 {
		return nil
	}
	return effects.Explores{Explorer: entered[0]}.Apply(ctx)
})

// imGoingEntersFromAdventure is "when it enters from being on an
// adventure": the card the trigger names enters the battlefield as a
// spell cast from exile (its cast record's zone), the only way out of an
// adventure onto the battlefield. A card put onto the battlefield from
// exile by another effect, or cast from anywhere else, does not count. An
// on-disk key.
var imGoingEntersFromAdventure = game.DelayedCondition("condition/im-going-on-an-adventure-enters", func(ev game.Event, dt *game.DelayedTrigger, g *game.Game, _ game.EffectParams) bool {
	if ev.Kind != game.EventETB || len(dt.Cards) == 0 || ev.CardID != dt.Cards[0] {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.Provenance.FromZone == game.ZoneExile
})

// imGoingExiled sends the exiled creature on an adventure for its owner
// and sets up the explore. Nothing if the creature never reached exile (a
// token, or a commander its owner sent to the command zone). An on-disk key.
var imGoingExiled = effects.CardTail("card-tail/im-going-on-an-adventure-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		c, ok := ctx.Game.LookupCardForEffect(id)
		if !ok || !ctx.Game.SendOnAnAdventureForEffect(id, c.Owner, ctx.Source(), "I'm Going On An Adventure!") {
			continue
		}
		if err := (effects.DelayedOnEvent{
			Label:     "I'm Going On An Adventure! — it entered from being on an adventure: it explores",
			On:        []game.EventKind{game.EventETB},
			Condition: imGoingEntersFromAdventure,
			Cards:     []uuid.UUID{id},
			Body:      imGoingExploresBody,
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})

// I'm Going On An Adventure! — Sorcery {W} (Unknown Event playtest; S82
// GAP9 seam S9-22, #6479):
//
//	"Exile target creature. It's on an adventure. When it enters from
//	 being on an adventure, it explores. (Its owner may cast it from
//	 exile. ...)
//	 Flashback {4}{W}"
//
// "On an adventure" is CR 715.3d's permission (game/adventure_status.go),
// granted to the exiled card's owner as the reminder text says, cast
// only, for as long as the card remains exiled. "When it enters from being
// on an adventure, it explores" is a delayed triggered ability the spell
// creates (CR 603.7), controlled by the spell's controller: it fires when
// that card enters the battlefield as a spell cast from exile, once.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         ImGoingOnAnAdventureOracle,
		Name:             "I'm Going On An Adventure!",
		Completeness:     effects.CompletenessFull,
		Targets:          effects.TargetCreature("target creature"),
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Flashback("{4}{W}")},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := effects.FirstLegalTarget(ctx)
			if !ok {
				return nil
			}
			return effects.ExileTarget{Target: t.ID, ThenTail: ctx.ItemTail(imGoingExiled)}.Apply(ctx)
		},
	})
}
