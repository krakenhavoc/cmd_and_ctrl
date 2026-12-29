package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Syr Konrad, the Grim — Legendary Creature — Human Knight {3}{B}{B},
// 5/4 (EDHREC rank 259):
//
//	"Whenever another creature dies, or a creature card is put into a
//	 graveyard from anywhere other than the battlefield, or a creature
//	 card leaves your graveyard, Syr Konrad deals 1 damage to each
//	 opponent.
//	 {1}{B}: Each player mills a card."
//
// One triggered ability with three conditions (CR 603.2c — one
// trigger per event, never more), so one TriggeredAbility watching
// four event kinds:
//
//   - "another creature dies" — EventLTB into a graveyard, any
//     controller, the Knight itself excluded.
//   - "a creature card is put into a graveyard from anywhere other
//     than the battlefield" — a discard (EventDiscardCard), a mill
//     (EventMill), or a creature spell countered or otherwise
//     leaving the stack for a graveyard (EventZoneMove). Each path
//     emits exactly one of those, so nothing is counted twice; a
//     death's own ZoneMove is FROM the battlefield and excluded.
//   - "a creature card leaves your graveyard" — EventZoneMove out of
//     a graveyard, or an EventCast from one, for a card its controller
//     OWNS (creatureCardLeftYourGraveyard). Reanimation, Regrowth, a
//     Bojuka Bog on your own pile, a creature cast from it: all count,
//     per card.
//
// The damage is dealt by the Knight, so it is noncombat damage from
// a black source. The mill ability feeds all three clauses at once
// — every player mills, and every creature card milled pings the
// table — which is the card's whole engine.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "14c3ff84-1e82-4606-a433-869fc52cc382",
		Name:         "Syr Konrad, the Grim",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{MillPlan: true},
		Triggered: []game.TriggeredAbility{
			// Its zone moves are creature cards into or out of a graveyard (#8403).
			effects.WatchingCreaturesLeave(effects.GraveyardMovesOnly(effects.TriggerWithPurpose(effects.OnAny([]game.EventKind{game.EventLTB, game.EventDiscardCard, game.EventMill, game.EventZoneMove, game.EventCast}, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind == game.EventLTB {
					if ev.CardID == source.InstanceID {
						return false // "another"
					}
					_, died := effects.DiedCreature(ev, g)
					return died
				}
				return effects.B02CreatureCardEnteredGraveyardNotFromBattlefield(ev, g) ||
					effects.CreatureCardLeftYourGraveyard(ev, source, g)
			}, "Syr Konrad, the Grim — 1 damage to each opponent", effects.Do(effects.DamageEachOpponent{N: 1})), game.Purpose{DeathPayoff: true, DeathPayoffOthersOnly: true, DeathPayoffAnyCreature: true, DeathPayoffCreatureCards: true, DamageEachOpponent: 1,
				// #6767: "or a creature card leaves your graveyard".
				GraveyardLeavePayoff: &game.GraveyardLeavePayoff{CreatureCards: true, DamageEachOpponent: 1}}))),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{B}: Each player mills a card.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{1}{B}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.B02EachPlayerMills(g, item, 1)
			},
		}},
	})
}
