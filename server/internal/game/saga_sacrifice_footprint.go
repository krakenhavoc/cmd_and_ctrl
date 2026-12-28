package game

// saga_sacrifice_footprint.go — the trigger-order check's reading of a
// finished Saga (CR 714.4).

// addSagaSacrificeLocked adds to a the sacrifice that follows t when t's
// source is a Saga with its last lore counter on it: once no chapter of
// it is left on the stack, state-based actions sacrifice it (CR 704.5s),
// before the batch's next item resolves. So an item that counts
// enchantments, or anything that watches the Saga leave, tells the orders
// apart. With two chapters of one Saga in the batch the sacrifice waits
// for the second, and reading it after each only asks more.
//
// It reports false for a Saga whose controller is not t's: who sacrifices
// it is then not the item's controller, which no step describes.
//
// Caller must hold g.mu.
func (g *Game) addSagaSacrificeLocked(a *triggerAccess, t *StackItem) bool {
	z := g.findCardZoneLocked(t.SourceCardID)
	if z == nil || z.Kind != ZoneBattlefield {
		return true
	}
	c, ok := g.LookupCardForEffect(t.SourceCardID)
	if !ok || !IsSaga(c) {
		return true
	}
	if final := SagaFinalChapter(c); final <= 0 || c.Counters[CounterLore] < final {
		return true
	}
	if c.Controller != t.Controller {
		return false
	}
	return g.addFootprintStepLocked(a, t, FootprintStep{Kind: FootprintSacrificeSource}, nil)
}
