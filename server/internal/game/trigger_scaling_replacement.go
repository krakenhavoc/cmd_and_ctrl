package game

// trigger_scaling_replacement.go — #8095: a replacement effect that only
// scales the amount of each event it applies to, with a filter that reads
// only that event, is not a reactor to the trigger-order check.
//
// Doubling Season's "twice that many tokens", Hardened Scales' "that many
// plus one", Angel of Vitality's "that much life plus 1": reactorLocked
// counted every battlefield replacement whose Watches overlap the batch's
// events as a reactor, as if it put something on the stack between the
// items. A replacement puts nothing there. One that scales each event's
// amount by a fixed rule, and decides whether it applies from that event
// alone, applies the same way to each item's event in either order. See
// ADR 0018's amendment of 2026-12-25 (twenty-first).

// ScaledEvent is the one kind of event a ReplacementEffect.ScalesOnly
// declaration scales. Catalog data; never written to disk or sent on the
// wire.
type ScaledEvent string

const (
	// ScaledCounterPlacement: counters an effect puts on a permanent
	// (RepEventCounter, watched as EventCounterPlaced). Never a player's
	// counters, which can take a player out of the game.
	ScaledCounterPlacement ScaledEvent = "counter_placement"
	// ScaledTokenCreation: the tokens a creation makes
	// (RepEventCreateTokens, watched as EventTokenCreated).
	ScaledTokenCreation ScaledEvent = "token_creation"
	// ScaledLifeGain: a gain of life (RepEventLife with a positive
	// delta, watched as EventChangeLife). Never a loss: a loss amplifier
	// changes who can be brought to 0.
	ScaledLifeGain ScaledEvent = "life_gain"
)

// scaledEventWatch is the one event kind each ScaledEvent is watched as.
var scaledEventWatch = map[ScaledEvent]EventKind{
	ScaledCounterPlacement: EventCounterPlaced,
	ScaledTokenCreation:    EventTokenCreated,
	ScaledLifeGain:         EventChangeLife,
}

// ScalesAmount reports whether m adds a printed number to, or multiplies
// a printed number into, the event's amount (ModifyAdd, ModifyMultiply).
func (m ReplacementModification) ScalesAmount() bool {
	return (m.op == modificationAdd || m.op == modificationMultiply) && m.n >= 1
}

// WatchOfScaledEvent is the event kind a ScalesOnly declaration of e must
// watch, for the catalog's conformance test. "" for an unknown value.
func WatchOfScaledEvent(e ScaledEvent) EventKind { return scaledEventWatch[e] }

// scalingReplacementSetAside reports a battlefield replacement the
// reactor rule reads past (#8095): it declares ScalesOnly, watches exactly
// that event's kind, declares a modification that only adds to or
// multiplies the amount, and is mandatory. Its source's own changes are
// the rules flag's (markRulesLocked: an item that changes a permanent
// bearing a replacement conflicts with every other item), and a control
// change of the object an event names is a tie on that object.
func scalingReplacementSetAside(r *ReplacementEffect) bool {
	if r.ScalesOnly == "" || r.Optional || !r.Modification.ScalesAmount() {
		return false
	}
	want, ok := scaledEventWatch[r.ScalesOnly]
	return ok && len(r.Watches) == 1 && r.Watches[0] == want
}
