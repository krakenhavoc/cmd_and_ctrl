package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_seam8_05_helpers.go — S8-05 (#6479): "as this permanent enters, roll
// <dice>" for any entry, and "you choose which one counter it enters with"
// (game/entry_roll.go).

// selfEntering is the entry of the declaring card itself, however it
// enters.
func selfEntering(ev *game.ReplacementEvent, src *game.Card) bool {
	return ev.Kind == game.RepEventMove && ev.NewZone == game.ZoneBattlefield &&
		src != nil && ev.CardID == src.InstanceID
}

// SelfEntersRolling is a CR 614.1c self-replacement "As this permanent
// enters, roll <dice>. <It enters with counters / its base power and
// toughness become the results>", rolled for every entry, cast or not. The
// roll goes through the dice door inside the entry window, so a replacement
// of the roll applies and "whenever you roll" sees the kept dice.
func SelfEntersRolling(rowLabel string, roll game.EntryRoll) game.ReplacementEffect {
	r := roll
	return game.ReplacementEffect{
		RowLabel:  rowLabel,
		Label:     rowLabel,
		EntryOnly: true,
		Watches:   []game.EventKind{game.EventZoneMove},
		AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
			return selfEntering(ev, src)
		},
		EntryRoll: &r,
	}
}

// SelfEntersWithOneCounterOfYourChoice is "you choose which one counter it
// enters with" among `kinds`, when `when` holds for the entry: the entering
// permanent's controller picks, and an entry that cannot ask takes the first
// kind.
func SelfEntersWithOneCounterOfYourChoice(rowLabel, question string, kinds []string, when func(ev *game.ReplacementEvent, g *game.Game) bool) game.ReplacementEffect {
	return game.ReplacementEffect{
		RowLabel:  rowLabel,
		Label:     question,
		EntryOnly: true,
		Watches:   []game.EventKind{game.EventZoneMove},
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			return selfEntering(ev, src) && when(ev, g)
		},
		EntryCounterKinds: append([]string(nil), kinds...),
	}
}
