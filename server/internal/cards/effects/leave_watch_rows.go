package effects

import (
	"reflect"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// leave_watch_rows.go: game.LeaveWatch.Creature for a row whose condition
// is one of the catalog's named "a creature dies" predicates (#10017).
// About 80 card files watch creatures dying through these (Crowded Crypt,
// Zulaport Cutthroat, Blood Artist, Hofri, Edea), and none declared a
// filter, so the trigger-order check read each one as reacting to a land
// returning to hand or a noncreature being sacrificed. The registry reads
// the condition the way entry_watch_rows.go does (#8340), and never
// changes a filter a card file declared. Each predicate goes through
// DiedCreature, which reads the permanent's last-known types (CR 603.10a).

var creatureDiedPCs = map[uintptr]bool{
	reflect.ValueOf(ACreatureYouControlDied).Pointer():                    true,
	reflect.ValueOf(AnotherCreatureDied).Pointer():                        true,
	reflect.ValueOf(AnotherLegendaryCreatureYouControlDied).Pointer():     true,
	reflect.ValueOf(ANontokenCreatureYouControlDied).Pointer():            true,
	reflect.ValueOf(GapArtifactCreatureYouControlDied).Pointer():          true,
	reflect.ValueOf(SkullsporeNontokenCreatureYouControlDied).Pointer():   true,
	reflect.ValueOf(HofriGhostforgeAnotherNontokenCreatureDied).Pointer(): true,
	reflect.ValueOf(EdeaCreatureYouControlButDontOwnDied).Pointer():       true,
}

// CreatureDiesLeaveWatchOf reports whether a row watching permanents leave
// the battlefield has one of the "a creature dies" predicates as its
// condition, so it sees only creatures leave.
func CreatureDiesLeaveWatchOf(t game.TriggeredAbility) bool {
	if t.AppliesTo == nil || !slices.Contains(t.Watches, game.EventLTB) {
		return false
	}
	return creatureDiedPCs[reflect.ValueOf(t.AppliesTo).Pointer()]
}

// classifyLeaveWatch declares the creature leave filter on every triggered
// row of a definition that CreatureDiesLeaveWatchOf finds.
func classifyLeaveWatch(d *game.CardDef) {
	if d == nil {
		return
	}
	for i := range d.Triggered {
		if !d.Triggered[i].LeaveWatch.Creature && CreatureDiesLeaveWatchOf(d.Triggered[i]) {
			d.Triggered[i].LeaveWatch.Creature = true
		}
	}
}
