package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_d114_helpers.go — shared pieces of S82 OLD gap batch d114 (#5603).

// MyojinDivinityCounter is the counter kind the Champions of Kamigawa Myojin
// print: a keyword counter (CR 122.1b) read live by their indestructible.
const MyojinDivinityCounter = "divinity"

// MyojinOfDivinity is the whole Spec of a Champions of Kamigawa Myojin:
//
//	"<Name> enters with a divinity counter on it if you cast it from your hand.
//	 <Name> has indestructible as long as it has a divinity counter on it.
//	 Remove a divinity counter from <Name>: <effect>"
//
// The counter is a CR 614.1c entry clause read off the resolving spell's cast
// record (CountersIfCastFrom): cast as a commander from the command zone it is
// not cast from the hand, and a reanimated Myojin has none. Indestructible is a
// layer 6 self grant that reads the counter live. The ability's cost is removing
// the counter, so it can be activated once per counter and in response to
// removal. `text` is the effect's printed words, `purpose` its declared
// purpose, `effect` its resolution.
func MyojinOfDivinity(oracleID, name, text string, purpose game.Purpose, effect Effect) Spec {
	hasDivinity := func(target *game.Card, g *game.Game, source *game.Card) bool {
		return SelfOnly(target, g, source) && target.Counters[MyojinDivinityCounter] > 0
	}
	indestructible := KeywordGrant(hasDivinity, "indestructible")
	indestructible.Label = "Has indestructible as long as it has a divinity counter on it."
	return Spec{
		OracleID:     oracleID,
		Name:         name,
		Completeness: CompletenessFull,
		EntersWithCountersFromCast: []game.EntryCountersFromCast{
			CountersIfCastFrom(game.ZoneHand, MyojinDivinityCounter, 1),
		},
		Static: []game.StaticAbility{indestructible},
		Activated: []ActivatedAbility{{
			Label:   "Remove a divinity counter from " + name + ": " + text,
			Cost:    RemoveCountersFromThis(MyojinDivinityCounter, 1),
			Purpose: purpose,
			Effect:  effect,
		}},
	}
}

// SourceYouControlDamagedAnOpponent is the trigger condition "a source you
// control deals damage to an opponent" (Quest for Pure Flame):
// SourceYouControlDamagedAnotherPlayer, but not a teammate (CR 102.3).
func SourceYouControlDamagedAnOpponent(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
	return g.IsOpponent(source.Controller, ev.Target) && SourceYouControlDamagedAnotherPlayer(ev, source, lki, g)
}

// SourceYouControlDamagedAnotherPlayer is the trigger condition "a source you
// control deals damage to another player" (Night Dealings): one damage event
// of more than zero whose target is a player other than the permanent's
// controller and whose source its controller controls. Each source hitting a
// player is its own event.
func SourceYouControlDamagedAnotherPlayer(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Amount <= 0 || ev.Target == source.Controller || g.PlayerByIDForEffect(ev.Target) == nil {
		return false
	}
	controller, ok := B34DamageSourceController(ev, g)
	return ok && controller == source.Controller
}
