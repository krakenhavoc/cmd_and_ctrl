package game

import "github.com/google/uuid"

// speed_footprint.go — a player's speed in the trigger-order check
// (#8545). Speed is a number on the player, not a counter (ADR 0138), so
// it has its own write and its own read.
//
// The write is the inherent speed trigger's body, "speed/increase": the
// item's controller's speed goes up by 1 while it is below the cap
// (CR 702.179d). The read is an amount "where X is your speed"
// (FootprintStep.AmountFromSpeed: Ghirapur Grand Prix's counters). Two
// increases of one player's speed commute (each adds 1 up to the cap), so
// only a read beside a write of the same player's speed ties.
//
// What else reads a speed is a static or a "Max speed —" ability on a
// permanent (CR 702.178a): Samut's +X/+0, Need for Speed's grants, a max
// speed pump. Speed is a layer input, so a write could change what any of
// them gives mid-batch. The write is therefore refused while any
// permanent on the battlefield has "Start your engines!" or a max speed
// ability: every catalog card that reads a speed has one of the two
// (TestSpeedReadersStartEnginesOrHaveMaxSpeed in cards/effects).

const (
	// FootprintIncreaseSpeed: the item's controller's speed increases by
	// 1 if it is below the cap (speedIncreaseBody, CR 702.179d). It emits
	// EventSpeedChanged when the speed moves.
	FootprintIncreaseSpeed FootprintKind = "increase_speed"
)

// addIncreaseSpeedLocked adds a FootprintIncreaseSpeed step.
//
// Caller must hold g.mu.
func (g *Game) addIncreaseSpeedLocked(a *triggerAccess, you uuid.UUID) bool {
	p := g.playerByIDLocked(you)
	if p == nil || p.Eliminated || g.speedReadOnBattlefieldLocked() {
		return false
	}
	if a.speedWrites == nil {
		a.speedWrites = map[uuid.UUID]bool{}
	}
	a.speedWrites[you] = true
	if p.Speed < g.speedCapLocked(you) {
		a.emit(EventSpeedChanged)
	}
	return true
}

// addSpeedRead records that the item reads player's speed as it
// resolves.
func (a *triggerAccess) addSpeedRead(player uuid.UUID) {
	if a.speedReads == nil {
		a.speedReads = map[uuid.UUID]bool{}
	}
	a.speedReads[player] = true
}

// speedReadOnBattlefieldLocked reports whether a permanent on the
// battlefield has "Start your engines!" or a max speed ability: one whose
// abilities may read a player's speed.
//
// Caller must hold g.mu.
func (g *Game) speedReadOnBattlefieldLocked() bool {
	if g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		for _, k := range KeywordAbilitiesOf(&g.Battlefield.Cards[i]) {
			if k.Name == KeywordStartYourEngines || k.Name == "max speed" {
				return true
			}
		}
	}
	return false
}

// speedConflictLocked is the tie between b's read of a player's speed and
// a's write of it.
//
// Caller must hold g.mu.
func (g *Game) speedConflictLocked(a, b *triggerAccess) triggerOrderWhy {
	for _, p := range sortedIDs(b.speedReads) {
		if a.speedWrites[p] {
			return triggerOrderWhy{reason: TriggerOrderReasonCondition, card: g.whyCardNameLocked(b.source), counts: "a player's speed"}
		}
	}
	return triggerOrderWhy{}
}
