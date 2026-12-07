package game

import "testing"

// S82 S8-01 (#6479): a drain whose amount the item froze as it was put on
// the stack (Lurking Spinecrawler's "for each of that spell's colors")
// counts the item's Params.Amount toward each opponent's loss, not N.
func TestALossReadOffTheItemCountsItsFrozenAmount(t *testing.T) {
	f := newCondFixture(t)
	step := FootprintStep{Kind: FootprintLoseLifeEachOpponent, AmountFromItem: true}
	item := f.item()
	item.Params.Amount = 3
	a := newTriggerAccess(item.Controller)
	if !f.g.addFootprintStepLocked(&a, item, step, nil) {
		t.Fatal("the check refused a drain read off the item")
	}
	if got := a.lifeLoss[f.opp.ID]; got != 3 {
		t.Errorf("opponent's loss = %d, want the item's 3", got)
	}
	if got := a.lifeLoss[f.me.ID]; got != 0 {
		t.Errorf("controller's loss = %d, want 0", got)
	}
	if a.life[f.opp.ID]&lifeDown == 0 {
		t.Error("the opponent's life must be marked as going down")
	}
}
