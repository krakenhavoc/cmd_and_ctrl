package cardskr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Liesa, Forgotten Archangel — Legendary Creature — Angel {2}{W}{W}{B},
// 4/5 (EDHREC rank 2104):
//
//	"Flying, lifelink
//	 Whenever another nontoken creature you control dies, return that
//	 card to its owner's hand at the beginning of the next end step.
//	 If a creature an opponent controls would die, exile it instead."
//
// Your creatures come back, theirs never do. Two keywords on
// PrintedKeywords and two abilities:
//
//   - The dies trigger is b15AnotherCreatureDied narrowed to nontoken
//     creatures the controller controls, and its body schedules The
//     Locust God's CR 603.7 delayed trigger for the next end step —
//     any player's, as printed — carrying the dead card's ID, read at
//     resolution off the item's carried trigger context
//     (item.Trigger.Event.CardID, #1223). When it fires, the card
//     comes back to hand only if it is still in a graveyard: one
//     reanimated or exiled in the meantime is a different object and
//     is left alone.
//   - The exile is a CR 614 replacement on the battlefield-to-
//     graveyard move of a creature an opponent controls (Cosmic
//     Intervention's shape, made permanent by living on Liesa). It
//     catches destruction, lethal damage, sacrifice and a 0-toughness
//     death alike, since every one of them is the same move; the
//     creature's own dies-triggers do not fire, because it never
//     died (CR 700.4).
//
// An opponent's dying COMMANDER is exiled too, and its owner then
// decides. CR 903.9a (pinned edition, ADR 0115) makes a commander's
// trip from a graveyard or exile a state-based "may" AFTER it
// arrives, so this replacement exiles the commander like any other of
// the opponent's creatures (no ordering prompt: it is the only
// replacement that applies), and the owner is then offered the
// command zone. Both printed outcomes are reachable and nothing else
// is, pinned by
// TestB19LiesaExilesAnOpponentsDyingCommanderThenAsksItsOwner.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "efcaadbe-24e3-4dfc-b08c-a910f003d427",
		Name:            "Liesa, Forgotten Archangel",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "lifelink"},
		Triggered: []game.TriggeredAbility{{
			Watches:    []game.EventKind{game.EventLTB},
			LeaveWatch: game.LeaveWatch{Creature: true},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B19AnotherNontokenCreatureYouControlDied(ev, source, g)
			},
			Key: "Liesa, Forgotten Archangel — return that card to hand at the next end step",
			// #8089's step, so the row declares a footprint (#8462).
			Effect: effects.Do(effects.ScheduleForTheDeadCard{
				Label: "Liesa, Forgotten Archangel — return the creature card to its owner's hand",
				Body:  effects.ReturnListedGraveyardToHandBody,
			}),
		}},
		Replacements: []game.ReplacementEffect{{
			Watches:     []game.EventKind{game.EventZoneMove},
			AppliesTo:   effects.RfOpponentCreatureWouldDie,
			StopsDeaths: game.DeathStop{Whose: game.DeathStopOpponents},
			// #10346: only a death, so a batch that kills nothing
			// doesn't ask for it.
			DiesOnly: true,
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.NewZone = game.ZoneExile
				ev.NewZoneOwner = uuid.Nil
				return nil
			},
			Modification: game.ModifyExileInstead(),
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label: "Liesa, Forgotten Archangel: exile instead of dying",
		}},
	})
}
