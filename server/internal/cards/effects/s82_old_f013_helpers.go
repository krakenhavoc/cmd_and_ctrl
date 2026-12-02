package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_f013_helpers.go — shared pieces of the S82 gap7 plane batches f013
// and f014 (#6479). Append-only within the batch.

// WhenYouPlaneswalkToThisOrChaosEnsues is "Whenever you planeswalk here and
// whenever chaos ensues, <effect>" (Shy Town): ONE triggered ability with two
// trigger conditions, the planeswalk half being WhenYouPlaneswalkToThis's (CR
// 901.11b, the starting plane does not trigger it, CR 901.5) and the chaos
// half WheneverChaosEnsues's (CR 311.7).
func WhenYouPlaneswalkToThisOrChaosEnsues(label string, effect Effect) game.TriggeredAbility {
	return OnAny([]game.EventKind{game.EventPlaneswalkTo, game.EventRollDie, game.EventChaosEnsues},
		func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
			if ev.Kind == game.EventPlaneswalkTo {
				return youPlaneswalkedToThisOrYourUpkeep(ev, source, lki, g)
			}
			return chaosEnsued(ev, source, lki, g)
		}, label, effect)
}

// WhenYouPlaneswalkToThisAtYourUpkeepOrWheneverChaosEnsues is "Whenever you
// planeswalk here, at the beginning of your upkeep, or whenever chaos
// ensues, <effect>" (Sky Deck): ONE triggered ability with the three
// conditions of the two helpers above.
func WhenYouPlaneswalkToThisAtYourUpkeepOrWheneverChaosEnsues(label string, effect Effect) game.TriggeredAbility {
	return OnAny([]game.EventKind{game.EventPlaneswalkTo, game.EventBeginUpkeep, game.EventRollDie, game.EventChaosEnsues},
		func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
			switch ev.Kind {
			case game.EventPlaneswalkTo, game.EventBeginUpkeep:
				return youPlaneswalkedToThisOrYourUpkeep(ev, source, lki, g)
			}
			return chaosEnsued(ev, source, lki, g)
		}, label, effect)
}

// printedShyTownWarriorToken is Shy Town's "2/2 red Warrior creature token
// with haste and 'Cowards can't block Warriors.'": the Warrior as printed, its
// block rule included (the Boldwyr Intimidator's rule, on the token). No token
// card was printed for it. Its slug is an on-disk identity: never renamed,
// never reused.
func printedShyTownWarriorToken() TokenTemplate {
	return TokenTemplate{
		Slug: "warrior-cowards-cant-block-warriors",
		Card: game.Card{
			Name:      "Warrior",
			TypeLine:  "Token Creature — Warrior",
			Power:     2,
			Toughness: 2,
			Colors:    []string{"R"},
			Keywords:  []string{"haste"},
		},
		BlockRules: []game.BlockRule{
			CantBlockAttackers(OnMatching(OfCreatureType("Coward")), OnMatching(OfCreatureType("Warrior")), "Cowards can't block Warriors"),
		},
		Text: "Cowards can't block Warriors.",
	}
}

// ShyTownWarriorToken is the Warrior's card value for CreateToken.
func ShyTownWarriorToken() game.Card { return TokenFromCatalog(printedShyTownWarriorToken) }
