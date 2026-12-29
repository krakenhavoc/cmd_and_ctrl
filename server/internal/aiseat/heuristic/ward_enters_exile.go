package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// ward_enters_exile.go is Config.WardPaysForEntersExile (#10005, judged131).
//
// In seed 13110503 (heads-up, round 7) the bot on 16 life cast Bronzebeak
// Foragers, whose enters trigger exiles up to one target nonland permanent
// of each opponent, and aimed it at Valgavoth, Harrower of Souls ("Ward—Pay
// 2 life"), a 6/6 flier that had already dealt it 15 commander damage. It
// then let the trigger be countered: 0.50 for the decline against -1.74 for
// the 2 life. The next swing took the commander damage to 21.
//
// WardPaysForHarm (ward_agrees.go, #9414) prices the ward's confirm by the
// pick's worth when the bot's own enters trigger answers the warded
// permanent, but it read only enters_removes_creature and enters_destroys.
// Bronzebeak Foragers declares enters_exiles_each_opponent (#7986), so the
// 2 life was priced against nothing. With the switch the trigger is an
// answer too: it exiles any nonland permanent it targets, indestructible or
// not. The last life is still refused (wardOwnRemovalValue's costValue).

// entersExilesAnswer reports whether pv's enters trigger exiles a permanent
// like c: one opponent's nonland permanent per opponent.
func entersExilesAnswer(pv *protocol.PurposeView, c *protocol.CardView) bool {
	return pv != nil && pv.EntersExilesEachOpponent && c != nil && !isType(c, "land")
}
