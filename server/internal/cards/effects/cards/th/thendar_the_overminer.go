package cardsth

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thendar, the Overminer — Legendary Creature — Kavu Pirate {2}{R}{R}, 4/4 (Year
// of Edge of Eternities, Arena Alchemy; #6479):
//
//	"Menace
//	 Whenever a nonbasic land is put into a graveyard from the battlefield, its
//	 controller conjures a card named Wastes onto the battlefield tapped.
//	 At the beginning of your end step, if you control two or more tapped
//	 creatures, destroy up to one target nonbasic land."
//
// The first trigger is any player's land (CR 603.10a: it looks back at the
// land as it left, its types, supertypes and controller read from the exit):
// the land's last controller conjures the Wastes, owning it. The end-step
// trigger carries its intervening "if" (CR 603.4) and an "up to one" target.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3a928b39-413b-4b4c-9a05-c421b185e5b5",
		Name:            "Thendar, the Overminer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventLTB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventLTB || ev.NewZone != game.ZoneGraveyard {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				if !ok || !effects.LeftAsType(ev, c, "land") {
					return false
				}
				return !slices.ContainsFunc(ev.LastKnownSupertypes, func(s string) bool { return s == "Basic" || s == "basic" })
			}, "Thendar — its controller conjures a card named Wastes onto the battlefield tapped", thendarWastes),
			effects.Targeting(effects.InterveningIf(effects.CondBoard{Name: "you control two or more tapped creatures", Test: effects.TwoOrMoreTappedCreatures},
				effects.AtYourEndStep("Thendar — destroy up to one target nonbasic land",
					effects.DestroyFirstLegalTarget)),
				effects.TargetPermanent("up to one target nonbasic land", effects.B10NonbasicLand()).WithCount(0, 1)),
		},
	})
}

// thendarWastes conjures the Wastes for the land's last controller (its owner
// when the exit recorded none).
func thendarWastes(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	ev := item.Trigger.Event
	who := ev.LastKnownController
	if who == uuid.Nil {
		if c, ok := g.LookupCardForEffect(ev.CardID); ok {
			who = c.Owner
		}
	}
	if who == uuid.Nil {
		return nil
	}
	effects.CheckConjure("Thendar, the Overminer", effects.Conjure{Names: []string{"Wastes"}, Zone: game.ZoneBattlefield})
	_, err := g.ConjureForEffect(game.ConjureSpec{
		Player: who, Source: item.SourceCardID, Names: []string{"Wastes"}, Zone: game.ZoneBattlefield, Tapped: true,
	})
	return err
}
