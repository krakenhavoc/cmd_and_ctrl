package cardsn

import (
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Night Dealings — Enchantment {2}{B}{B} (Champions of Kamigawa, S82 OLD gap
// batch d114, #5603):
//
//	"Whenever a source you control deals damage to another player, put that many
//	 theft counters on this enchantment.
//	 {2}{B}{B}, Remove X theft counters from this enchantment: Search your
//	 library for a nonland card with mana value X, reveal it, put it into your
//	 hand, then shuffle."
//
// The trigger is Quest for Pure Flame's damage event (a source you control
// dealing damage to a player other than you, each source its own trigger), with
// the damage dealt carried on the item as "that many" (Belltower Sphinx). X is
// the number of counters the cost removed, paid at announce (Brain in a Jar);
// the search finds a nonland card of exactly that mana value, X of zero
// included.
//
// No simplification.
func init() {
	const (
		name = "Night Dealings"
		key  = name + " — put that many theft counters on this enchantment"
	)
	effects.Register(effects.Spec{
		OracleID:     "9d52641e-b9ad-4781-a374-1d2868eb32a8",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches:   []game.EventKind{game.EventDealDamage},
			AppliesTo: effects.SourceYouControlDamagedAnotherPlayer,
			Key:       key,
			Build: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
				item := game.NewTriggeredItem(source, key)
				item.Params.Amount = ev.Amount
				return item
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.AddCounter{Target: item.SourceCardID, Kind: "theft", N: item.Params.Amount}.Apply(effects.NewContext(g, item))
			},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{B}{B}, Remove X theft counters from this enchantment: Search your library for a nonland card with mana value X, reveal it, put it into your hand, then shuffle.",
			Purpose: game.Purpose{Tutors: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{2}{B}{B}"), effects.RemoveCountersXFromThis("theft", 0)),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				x := ctx.CountersRemoved()
				return effects.SearchLibrary{
					Player:    item.Controller,
					Predicate: func(c game.Card) bool { return !c.IsLand() && c.ManaValue() == x },
					Dest:      game.ZoneHand,
					Limit:     1,
					Reveal:    true,
					Shuffle:   true,
					Reason:    name + " — a nonland card with mana value " + strconv.Itoa(x) + ", to your hand",
				}.Apply(ctx)
			},
		}},
	})
}
