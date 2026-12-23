package game

// replacement_commute.go — the third case in which the CR 616 ordering
// prompt has only one answer (#7549, ADR 0013 §5a's amendment).
//
// CR 616.1 lets the affected player choose which applicable replacement
// to apply first, and CR 616.1f repeats the choice with what still
// applies. ADR 0013 §5a skips the prompt when every order gives the same
// event: every effect is a pure cancel (#710), or every effect is one
// declared effect on two or more objects (#792). Two DIFFERENT cards that
// make the same modification still asked: Authority of the Consuls and
// Blind Obedience (both "enters tapped"), Rest in Peace and Leyline of
// the Void (both "exile it instead"), Hardened Scales and Benevolent
// Hydra (both "one more counter"). In the trig27 audit's 56 games, 288
// of 858 replacement-order prompts were one of these families.
//
// The closures cannot be compared, so each such effect DECLARES its
// modification (ReplacementEffect.Commutes), as PureCancel does, and
// TestDeclaredCommutingReplacementsDoOnlyThat (cards/effects/tests/r)
// runs every declaration in the catalog against a probe event to hold it
// to what it says.

// ReplacementCommute names the single modification a replacement's
// Replace makes, when it is one of a few whose members give the same
// result in every order. The zero value, CommuteNone, declares nothing.
type ReplacementCommute uint8

const (
	// CommuteNone: nothing declared. The effect is ordered with the
	// rest, as CR 616.1 asks.
	CommuteNone ReplacementCommute = iota

	// CommuteEntersTapped: Replace only sets ev.EntersTapped ("[objects] enter
	// tapped", CR 614.1d). Setting a flag that is already set
	// changes nothing, so any number of them give one tapped permanent.
	CommuteEntersTapped

	// CommuteToExile: Replace only makes the destination exile
	// (NewZone exile, NewZoneOwner cleared) and links or marks nothing
	// (no ExileCounter, no ExiledWith, nothing else done). "Exile it
	// instead" from Rest in Peace, Leyline of the Void, Stone of Erech:
	// whichever is applied first, the card goes to the same place, and
	// CR 616.1f then finds the others no longer apply or change nothing.
	CommuteToExile

	// CommuteCounterAdd: Replace only adds a fixed positive number to
	// ev.CounterDelta ("that many plus one"). Sums commute, and none of
	// these reads the count it adds to.
	CommuteCounterAdd

	// CommuteCounterMultiply: Replace only multiplies ev.CounterDelta by
	// a fixed factor ("twice that many"). Products commute.
	CommuteCounterMultiply

	// CommuteDamageAdd: Replace only adds a fixed positive number to
	// ev.DamageAmount ("it deals that much damage plus 2 instead",
	// Torbran). Sums commute.
	CommuteDamageAdd

	// CommuteDamageMultiply: Replace only multiplies ev.DamageAmount by
	// a fixed factor ("double that damage", Furnace of Rath, Gisela's
	// doubling; "triple", Fiery Emancipation). Products commute. A
	// prevention or a halving does not declare, so Gisela's doubling
	// beside her own "prevent half" still asks (CR 615, 616.1).
	CommuteDamageMultiply
)

// allCommute reports whether every gathered replacement declares the
// same ReplacementCommute, so every order gives the same event and the
// CR 616 ordering prompt has one answer.
//
// The guards are allPureCancels' and sameModification's: an effect that
// asks its own question (a "may", a copy selector) or chooses who
// controls the entry is never applied unasked. A self-replacement effect
// is applied before the others in any case (CR 614.15, 616.1a), so one
// is never folded into a family. Families do not mix: "one more counter"
// and "twice that many" is the question CR 616.1 asks (Scales then
// Season is 4, Season then Scales is 3).
func allCommute(applicable []activeReplacement) bool {
	if len(applicable) < 2 {
		return false
	}
	want := applicable[0].effect.Commutes
	if want == CommuteNone {
		return false
	}
	for _, a := range applicable {
		e := a.effect
		if e.Commutes != want || e.SelfReplacement || asksItsOwnQuestion(e) || e.EntryController != nil {
			return false
		}
	}
	return true
}
