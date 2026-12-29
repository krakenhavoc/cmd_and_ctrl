package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Underworld Fantasy Queen — Legendary Creature — God {2}{B}, 3/3 (Unknown Event
// playtest, gap7 f180, #6479):
//
//	"As The Underworld Fantasy Queen enters, it becomes spring.
//	 At the beginning of your upkeep, the next season arrives.
//	 Spring — Whenever Her Majesty enters or attacks, you may sacrifice another
//	 creature. If you do, draw a card.
//	 Summer — Whenever a creature an opponent controls dies, put a +1/+1 counter on
//	 Her Majesty.
//	 Fall — Whenever another creature dies, target opponent loses 1 life and you
//	 gain 1 life.
//	 Winter — Her Majesty can't attack or block."
//
// The card's own text defines the season: it is the permanent's season, kept in
// Card.ChosenOption beside the anchor-word choices (per instance, not copiable, gone
// when the permanent leaves, CR 400.7) and set without a prompt as it enters and as
// each upkeep trigger resolves, in the order spring, summer, fall, winter, spring.
// Each season's ability only works while it is that season: the triggers and the
// winter restriction read the season off the source as it is when they would
// trigger. A leaves-the-battlefield trigger reads the season the card had as it
// left (CR 603.10a), so Her Majesty dying with a creature sees summer or fall.
//
// No simplification.
func init() {
	season := func(name string) func(source *game.Card) bool {
		return func(source *game.Card) bool { return source.ChosenOption == name }
	}
	spring, summer, fall, winter := season("Spring"), season("Summer"), season("Fall"), season("Winter")

	effects.Register(effects.Spec{
		OracleID:     "6206e6b7-20b4-4299-8c99-0dbc407badda",
		Name:         "The Underworld Fantasy Queen",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			ctx.Game.SetChosenOptionForEffect(card.InstanceID, card.Controller, "Spring")
			return nil
		},
		Static: []game.StaticAbility{{
			Layer: game.Layer6Ability,
			Label: "Winter — Her Majesty can't attack or block.",
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID && winter(source)
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Restrictions |= game.CantAttackOrBlock
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("The Underworld Fantasy Queen — the next season arrives", func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				g.SetChosenOptionForEffect(item.SourceCardID, item.Controller, nextSeason(g.ChosenOptionOf(item.SourceCardID)))
				return nil
			}),
			effects.WithOwnEntry(effects.OnAny([]game.EventKind{game.EventETB, game.EventAttack}, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				// Entering is always in spring: "as it enters, it becomes spring" is
				// done before anything can see it, though the engine announces the
				// entry first, so the entry reads no stored season.
				if ev.Kind == game.EventETB {
					return ev.CardID == source.InstanceID
				}
				return spring(source) && effects.AttackDeclared(ev, source)
			}, "Spring — The Underworld Fantasy Queen — you may sacrifice another creature; if you do, draw a card",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MaySacrificeOne(g, item, "The Underworld Fantasy Queen — sacrifice another creature to draw a card?", effects.Creature(), true, underworldQueenSacrificed)
				})),
			effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if !summer(source) {
					return false
				}
				dead, ok := effects.DiedCreature(ev, g)
				if !ok {
					return false
				}
				who := effects.LeftUnderControlOf(ev, dead)
				return who != uuid.Nil && g.IsOpponent(source.Controller, who)
			}, "Summer — The Underworld Fantasy Queen — put a +1/+1 counter on Her Majesty", effects.PlusOneCountersOnThis(1)),
			effects.Targeting(effects.On(game.EventLTB, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
				return fall(source) && effects.AnotherCreatureDied(ev, source, lki, g)
			}, "Fall — The Underworld Fantasy Queen — target opponent loses 1 life and you gain 1 life", effects.Do(effects.TargetPlayerLosesYouGain{N: 1})),
				effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}

// nextSeason is the season after `current`: spring, summer, fall, winter, spring.
func nextSeason(current string) string {
	switch current {
	case "Spring":
		return "Summer"
	case "Summer":
		return "Fall"
	case "Fall":
		return "Winter"
	}
	return "Spring"
}

// underworldQueenSacrificed is "If you do, draw a card". An on-disk key: never
// renamed, never reused.
var underworldQueenSacrificed = effects.RegisterSacrificedOne("prompt-run/the-underworld-fantasy-queen-sacrifice", func(ctx *effects.Context, _ uuid.UUID) error {
	return effects.DrawCards{N: 1}.Apply(ctx)
})
