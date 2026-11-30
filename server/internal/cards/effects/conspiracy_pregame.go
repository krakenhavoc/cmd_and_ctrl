package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// conspiracy_pregame.go — the card-side helpers of the conspiracies that
// change the start of the game (ADR 0227's 2026-11-30 amendment; the engine
// half is game/conspiracy_pregame.go).

// YouMaySpendManaAsAnyColorToCastCreatureSpellsWithTheChosenManaValue is
// Emissary's Ploy's "You may spend mana as though it were mana of any color
// to cast creature spells with mana value equal to the chosen number." A
// player spend grant (CR 609.4b), read from the command zone (CR 315.5): it
// covers a cast of a creature spell whose mana value (as it is on the
// stack, CR 202.3) is the number the conspiracy's owner chose before the
// opening hand was drawn. No number chosen covers nothing.
func YouMaySpendManaAsAnyColorToCastCreatureSpellsWithTheChosenManaValue() []game.AnyColorSpendStatic {
	return []game.AnyColorSpendStatic{{
		Label: "You may spend mana as though it were mana of any color to cast creature spells with mana value equal to the chosen number.",
		Whose: game.AnyColorSpendYou,
		Covers: func(ctx game.ManaSpendContext) bool {
			if ctx.Purpose != game.SpendPurposeCast || !ctx.ManaValueKnown {
				return false
			}
			for _, t := range ctx.Types {
				if t == "Creature" {
					return true
				}
			}
			return false
		},
		CoversFrom: func(ctx game.ManaSpendContext, source *game.Card) bool {
			return source != nil && source.ChosenNumber > 0 && ctx.ManaValue == source.ChosenNumber
		},
	}}
}

// BasicLandsYouControl is the "basic lands you control" AppliesTo (CR
// 205.4c), read off the effective types and supertypes.
func BasicLandsYouControl(target *game.Card, _ *game.Game, source *game.Card) bool {
	return target.IsLand() && target.HasSupertype("Basic") && target.Controller == source.Controller
}

// LandsYouControlWhileYourCardPoolStartedInTheGame is Worldknit's "As long
// as every card in your card pool started the game in your library or in
// the command zone, lands you control …": LandsYouControl, while the
// condition recorded as the game began holds for the conspiracy's owner.
func LandsYouControlWhileYourCardPoolStartedInTheGame(target *game.Card, g *game.Game, source *game.Card) bool {
	return LandsYouControl(target, g, source) && g.CardPoolStartedInLibraryOrCommandZoneForEffect(source.Controller)
}

// PlayBasicLandsFromOutsideTheGameThisTurn is Sovereign's Realm's "This
// turn, you may play basic lands from outside the game": a standing,
// until-end-of-turn permission over the activator's sideboard (ADR 0191),
// for basic land cards, with no count; each one played is a land drop
// (CR 305.2).
func PlayBasicLandsFromOutsideTheGameThisTurn(name string) func(g *game.Game, item *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		g.GrantOutsideBasicLandPlaysForEffect(item.Controller, item.SourceCardID, name)
		return nil
	}
}
