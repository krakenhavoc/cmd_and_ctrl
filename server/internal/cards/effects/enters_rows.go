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

// IsWhenThisEntersOrRow reports a row that watches EventETB beside other
// kinds, and whose condition is Self or B06SelfETB: "Whenever ~ enters or
// attacks", "When ~ enters or dies", "When this enters and at the
// beginning of your upkeep" spelled as a literal (Skysovereign, Consul
// Flagship; Archon of Cruelty), or through ThisEntersOrYourUpkeep or
// ThisEntersOrYourFirstMain (Unshakable Tail, Crack in Time). Its entry half is its
// own object's entry alone, which is what OwnEntry declares (#8498).
// WhenThisEntersOrAttacks, WhenThisEntersOrDies and WhenThisEntersOrLeaves
// set the flag themselves; 23 rows spell the same trigger out, so
// the trigger-order check read each one, once its permanent was in play,
// as watching every token a batch makes (data151, #9969).
func IsWhenThisEntersOrRow(t game.TriggeredAbility) bool {
	if t.OwnEntry {
		return true
	}
	if t.Enters || t.AppliesTo == nil || len(t.Watches) < 2 || !slices.Contains(t.Watches, game.EventETB) {
		return false
	}
	switch reflect.ValueOf(t.AppliesTo).Pointer() {
	case selfPC, b06SelfETBPC, thisEntersOrYourUpkeepPC, thisEntersOrYourFirstMainPC:
		return true
	}
	return false
}

// thisEntersOrYourUpkeepPC and thisEntersOrYourFirstMainPC are the code
// pointers of the two shared "When this enters and at the beginning of
// your …" conditions, whose entry half is Self (#9970).
var (
	thisEntersOrYourUpkeepPC    = reflect.ValueOf(ThisEntersOrYourUpkeep).Pointer()
	thisEntersOrYourFirstMainPC = reflect.ValueOf(ThisEntersOrYourFirstMain).Pointer()
)

// classifyEnters sets Enters on every triggered row of a definition that
// IsWhenThisEntersRow finds, and OwnEntry on every one that
// IsWhenThisEntersOrRow finds.
func classifyEnters(d *game.CardDef) {
	if d == nil {
		return
	}
	for i := range d.Triggered {
		if IsWhenThisEntersRow(d.Triggered[i]) {
			d.Triggered[i].Enters = true
		}
		if IsWhenThisEntersOrRow(d.Triggered[i]) {
			d.Triggered[i].OwnEntry = true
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
	t := WhenThisEnters(label, effect)
	t.AppliesTo = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return Self(ev, source, lki, g) && cond(ev, source, lki, g)
	}
	return t
}
