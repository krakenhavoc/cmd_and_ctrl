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

// HasAllAbilitiesOfTheChosenPlane is "<this> has all abilities of the last
// chosen plane" (Polis the Planeshifter): a layer-6 static on the
// permanent itself whose lender is the catalog plane named by its chosen
// card name (game.ChooseRandomPlaneForEffect stores it), given whole by
// game.GiveTextBoxOf. A plane's abilities are all in its text box, so the
// plane's statics, triggers, activated and mana abilities and its rule
// statics (game.TextBoxPartDef) become the permanent's own: "you" is its
// controller and "this" is the permanent (CR 113.7, 201.5b). With no
// plane chosen yet it grants nothing.
func HasAllAbilitiesOfTheChosenPlane(label string) game.StaticAbility {
	return game.StaticAbility{
		Label:     label,
		Layer:     game.Layer6Ability,
		AppliesTo: SelfOnly,
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
			if lender, ok := game.ChosenPlaneLender(source.ChosenName); ok {
				game.GiveTextBoxOf(c, lender, source)
			}
		},
	}
}

// ChooseAPlaneAtRandom is "choose a plane at random from among all
// planechase planes" for the resolving item's source permanent; with
// newPlane, "choose a new plane" (the plane it has now is left out).
func ChooseAPlaneAtRandom(newPlane bool) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		g.ChooseRandomPlaneForEffect(item.Controller, item.SourceCardID, newPlane)
		return nil
	}
}

// polisFlipped is "If you win the flip, do Polis the Planeshifter's chaos
// ensues effect. If you lose the flip, choose a new plane for Polis the
// Planeshifter." The coin's source is the permanent. An on-disk key:
// never renamed, never reused.
var polisFlipped = CoinFlipThen("coin-flip/polis-the-planeshifter", func(ctx *Context, r game.CoinFlipped) error {
	if WonFirstFlip(r) {
		ctx.Game.DoChaosEnsuesEffectForEffect(r.Flipper, r.Source)
		return nil
	}
	ctx.Game.ChooseRandomPlaneForEffect(r.Flipper, r.Source, true)
	return nil
})

// FlipThenDoChaosEnsuesEffectOrChooseANewPlane is Polis the Planeshifter's
// activated ability's effect: flip a coin; win, and the permanent's chaos
// ensues effect is done as part of this resolution
// (game.DoChaosEnsuesEffectForEffect: no ability is put on the stack, its
// targets are chosen now); lose, and a new plane is chosen at random.
func FlipThenDoChaosEnsuesEffectOrChooseANewPlane(question string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		g.FlipCoinForEffect(game.CoinFlipSpec{
			Flipper:  item.Controller,
			Source:   item.SourceCardID,
			Question: question,
			ThenKey:  polisFlipped,
			Asked:    game.NewAskedItem(item),
		})
		return nil
	}
}
