package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Xeketh, Revenist Faithful — Legendary Creature — Squid Warlock
// {1}{B}{G}{U}, 3/3 (#6537; previewed as "Zekes, Acid Rock Fan"):
//
//	"Each sea monster spell you cast has emerge. The emerge cost is equal
//	 to its mana cost. (You may cast a Kraken, Leviathan, Octopus,
//	 Serpent, or Whale spell by sacrificing a creature and paying the
//	 emerge cost reduced by that creature's mana value.)
//	 Whenever a creature you control enters, if it emerged, draw two
//	 cards, then discard a card."
//
// The first ability is Herigast's granted emerge narrowed to the five
// sea monster creature types (ADR 0118 §3, ADR 0135): the spell's own
// mana cost, reduced by the sacrificed creature's mana value. Xeketh may
// be the creature sacrificed.
//
// "If it emerged" reads the entering creature's cast record (CR 400.7d):
// it was cast for an emerge cost, its own printed emerge or one a
// permanent gave it (Herigast's, or this card's). It is an intervening
// "if" (CR 603.4), checked as the trigger fires and again as it resolves;
// the cast record is the object's own and does not change, and the
// second check reads it from the snapshot taken as the trigger fired, so
// a creature that has left by then still counts. A creature put onto the
// battlefield without being cast, or cast for its mana cost, did not
// emerge. The discard is the controller's choice.
//
// The loot declares Fires creature_emerges (#9597), so the bot credits an
// emerge cast with it, and nothing when Xeketh is the creature
// sacrificed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                "b08dc5e4-04fc-48ae-a5f8-7d6cbad00a74",
		Name:                    "Xeketh, Revenist Faithful",
		Completeness:            effects.CompletenessFull,
		GrantedAlternativeCosts: []game.GrantedAlternativeCost{effects.EmergeForSeaMonsterSpellsYouCast()},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.On(game.EventETB, xekethEmergedCreatureEntered,
				"Xeketh, Revenist Faithful — draw two cards, then discard a card",
				xekethLoot),
				// #9597: the loot of an emerged creature, a frequency of its
				// own so no creature_enters reader prices it on every entry.
				game.Purpose{Fires: game.FiresCreatureEmerges, Draws: 2, Discards: 1}),
		},
	})
}

// xekethEmergedCreatureEntered is "whenever a creature you control
// enters, if it emerged", Xeketh itself included.
func xekethEmergedCreatureEntered(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
	if !effects.CreatureEnteredUnderYourControl(ev, source, lki, g) {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && effects.PaidEmerge(c.Provenance.AltCost)
}

// xekethLoot rechecks the "if" off the trigger's snapshot of the
// creature, then draws two and discards one.
func xekethLoot(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if obj := ctx.Trigger().Object; obj != nil && !effects.PaidEmerge(obj.AltCost) {
		return nil
	}
	return effects.DrawThenDiscard(g, item.Controller, item.SourceCardID, 2, 1, "")
}
