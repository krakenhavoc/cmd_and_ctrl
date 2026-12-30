package game

import "github.com/google/uuid"

// return_up_to_source_power_10216.go — a FootprintReturnFromGraveyard step
// marked AmountFromSourcePower: "return up to one target permanent card
// with mana value less than or equal to Carmen's power from your graveyard
// to the battlefield" (Carmen, Cruel Skymarcher, #10216).

// targetsUpToSourcePowerLocked is the item's targets that still have mana
// value at most its source's power. The rest are no longer legal targets
// as the item resolves (CR 608.2b), so they stay where they are: each is
// only read, which the caller has marked. The source's power is read as
// footprintSourcePowerLocked reads it (its object and characteristics), so
// another item that pumps it, or puts a counter on it, ties with this one.
//
// Caller must hold g.mu.
func (g *Game) targetsUpToSourcePowerLocked(a *triggerAccess, t *StackItem, targets []uuid.UUID) ([]uuid.UUID, bool) {
	n, ok := g.footprintSourcePowerLocked(a, t)
	if !ok {
		return nil, false
	}
	var out []uuid.UUID
	for _, id := range targets {
		a.reads[id] = true
		c, ok := g.LookupCardForEffect(id)
		if ok && c.ManaValue() <= n {
			out = append(out, id)
		}
	}
	return out, true
}
