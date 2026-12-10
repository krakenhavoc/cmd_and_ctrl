package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap12_polis_helpers.go — S82 GAP12 (#6479): "Rolls of the planar die
// don't affect <this>" (Polis the Planeshifter's reminder), as data.
//
// A plane's chaos ability (WheneverChaosEnsues and its OnAny siblings) and
// its "whenever you roll the planar die" rows watch the planar die's
// EventRollDie (CR 901.9b, 901.9d). The rows cannot tell the face-up plane
// in the command zone from the same row lent to a creature (the layer-6
// text-box part, game.GiveTextBoxOf): both are harvested with their own
// object as the source, and by the rules a roll of chaos is chaos ensuing
// (CR 901.9b), which triggers every chaos ability (CR 311.7). A creature
// that says the planar die does not affect it needs the roll kept away
// from ITS rows alone, whichever row it is: so the scope lives on the
// object, not on the ~200 plane rows.
//
// The engine already has that shape: a TriggerSuppressor (ADR 0018
// amendment 2026-10-01), the static that says an event "doesn't cause
// abilities to trigger", asked by harvestMatchLocked before anything else.
// PlanarDieRollsDontAffectThis is one whose event is any roll of the
// planar die (EventRollDie with a PlanarFace: blank, chaos or
// planeswalker) and whose abilities are those of its own object. The face-up
// plane's own row is untouched (its source is the plane), and so is every
// other permanent's "whenever a player rolls one or more dice". A
// resolving "chaos ensues" (game.EventChaosEnsues, CR 311.7's second and
// third cases) is not a roll, so a chaos ability the object has still
// triggers on it. No engine change: the suppressor slot, the harvest and
// the catalog route all exist, so the closure census does not move.

// PlanarDieRollsDontAffectThis is "Rolls of the planar die don't affect
// <this>": no ability of this object triggers on a roll of the planar die.
func PlanarDieRollsDontAffectThis() game.TriggerSuppressor {
	return game.TriggerSuppressor{
		Label:    "planar die",
		RowLabel: "Rolls of the planar die don't affect this.",
		Suppresses: func(_ *game.Game, q game.TriggerSuppressionQuery) bool {
			return IsPlanarDieRoll(q.Event) && q.Source.InstanceID == q.Suppressor.InstanceID
		},
	}
}

// IsPlanarDieRoll reports whether ev is a roll of the planar die (CR 901.9):
// an EventRollDie showing one of its faces. A numbered die's roll has no
// PlanarFace.
func IsPlanarDieRoll(ev game.Event) bool {
	return ev.Kind == game.EventRollDie && ev.PlanarFace != ""
}
