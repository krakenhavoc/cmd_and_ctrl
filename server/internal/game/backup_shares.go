package game

// backup_shares.go — what a backup ability shares, as data (S82 seam
// S11-01, #6479). Huge Truck: "Whenever another creature you control
// becomes the target of a backup ability, Huge Truck permanently gains
// all of the backup abilities shared this way."
//
// CR 702.165a: backup N is "When this creature enters, put N +1/+1
// counters on target creature. If that's another creature, it also gains
// the non-backup abilities of this creature printed below this one until
// end of turn." Which abilities those are is the card's printed text,
// fixed in the catalog (CR 702.165c, 702.165d). The keyword's constructor
// (effects.BackupAlso) kept them inside its closure; it now also writes
// them on the row (TriggeredAbility.BackupShares), and the became-target
// event names the row (Event.TargeterAbility), so a watcher reads what
// was shared through the catalog, with no closure stored and no need for
// the backup ability to still be on the stack.

// BackupShare is what one backup ability gives the other creature it
// targets: a granted bundle of the card's (a Spec.Grants key, empty when
// none), keyword abilities, and other modifications (a "can't be blocked
// by" rule, "assigns combat damage equal to its toughness"). Plain data.
type BackupShare struct {
	GrantKey string
	Keywords []string
	Mods     []Mod
}

// Empty reports whether the share gives nothing.
func (b BackupShare) Empty() bool {
	return b.GrantKey == "" && len(b.Keywords) == 0 && len(b.Mods) == 0
}

// BackupSharesOf is what the backup ability whose catalog row `ref` names
// shares, read from the running catalog; false when the ref names no row
// this binary has, or a row that shares nothing.
func BackupSharesOf(ref *AbilityRef) (BackupShare, bool) {
	if ref == nil {
		return BackupShare{}, false
	}
	row, _, outcome := resolveTriggeredAbilityRef(*ref)
	if outcome == abilityRefLost || row.BackupShares == nil || row.BackupShares.Empty() {
		return BackupShare{}, false
	}
	return *row.BackupShares, true
}
