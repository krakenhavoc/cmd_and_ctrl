package effects

import (
	"reflect"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// enters_rows.go: TriggeredAbility.Enters for a "When this enters" row a
// card file writes as a literal (#8019). WhenThisEnters sets it, but about
// 160 rows spell the same trigger out (Watches EventETB, AppliesTo Self or
// B06SelfETB: the gain lands, Bojuka Bog), so the trigger-order check read
// each one as watching every token a batch makes. The registry reads the
// condition the way enters_treasures.go reads Self, and never clears a
// flag a card file set.

// b06SelfETBPC is the code pointer of B06SelfETB, which is Self by
// another name.
var b06SelfETBPC = reflect.ValueOf(B06SelfETB).Pointer()

// IsWhenThisEntersRow reports a row that triggers only as its own object
// enters: it watches EventETB alone, and its condition is Self or
// B06SelfETB, nothing narrower or wider.
func IsWhenThisEntersRow(t game.TriggeredAbility) bool {
	if t.Enters {
		return true
	}
	if t.AppliesTo == nil || !slices.Equal(t.Watches, []game.EventKind{game.EventETB}) {
		return false
	}
	pc := reflect.ValueOf(t.AppliesTo).Pointer()
	return pc == selfPC || pc == b06SelfETBPC
}

// classifyEnters sets Enters on every triggered row of a definition that
// IsWhenThisEntersRow finds.
func classifyEnters(d *game.CardDef) {
	if d == nil {
		return
	}
	for i := range d.Triggered {
		if IsWhenThisEntersRow(d.Triggered[i]) {
			d.Triggered[i].Enters = true
		}
	}
}

// WhenThisEntersIf is "When ~ enters, if …": WhenThisEnters whose
// condition also asks cond, an intervening "if" read as the object enters
// (#8658). The row still triggers only on its own object's entry, so it
// declares Enters: the trigger-order check does not read a permanent
// already in play as watching every entry (ownEntrySetAside, #7813), and
// the bot does not price a used trigger on it (#7637). cond is the "if"
// alone; the row's own Self is added here.
func WhenThisEntersIf(cond When, label string, effect Effect) game.TriggeredAbility {
	t := On(game.EventETB, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return Self(ev, source, lki, g) && cond(ev, source, lki, g)
	}, label, effect)
	t.Enters = true
	return t
}
