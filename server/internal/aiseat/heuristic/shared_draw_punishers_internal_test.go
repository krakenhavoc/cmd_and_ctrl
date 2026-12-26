package heuristic

import "testing"

// #8373: Spiteful Visions' damage to every drawer is priced.

func sharedDrawPunishersOff() Config {
	c := DefaultConfig()
	c.PriceSharedDrawPunishers = false
	return c
}

// TestSpitefulVisionsIsCastAtAFourSeatTable pins judged-4c6964af-1223-s2:
// turn 7, the Endless Punishment seat at 32 life with nothing else to cast,
// against seats on 6, 36 and 53.
func TestSpitefulVisionsIsCastAtAFourSeatTable(t *testing.T) {
	in := loadStrengthPosition(t, "judged-4c6964af-1223-s2")
	if got := chosenLabel(t, DefaultConfig(), in); got != "Cast Spiteful Visions" {
		t.Errorf("on: chose %q, want Spiteful Visions cast", got)
	}
	if got := chosenLabel(t, sharedDrawPunishersOff(), in); got != "Pass priority" {
		t.Errorf("off: chose %q, want the old pass", got)
	}
}

func TestSharedDrawPunisherPrice(t *testing.T) {
	in := loadStrengthPosition(t, "judged-4c6964af-1223-s2")
	price := func(cfg Config, myLife int) float64 {
		st := NewWithConfig(cfg).newState(in)
		if myLife > 0 {
			cp := *st.evals[st.me]
			cp.Life = myLife
			st.evals[st.me] = &cp
		}
		return NewWithConfig(cfg).sharedDrawPunisherValue(st, handCard(t, st, "Spiteful Visions"), 1)
	}
	if v := price(sharedDrawPunishersOff(), 0); v != 0 {
		t.Errorf("off: %.3f, want 0", v)
	}
	healthy := price(DefaultConfig(), 0)
	if healthy <= 0 {
		t.Fatalf("at 32 life: %.3f, want a gain", healthy)
	}
	// Near DangerLife the bot's own 4 life outweighs what it takes.
	if low := price(DefaultConfig(), 6); low >= 0 {
		t.Errorf("at 6 life: %.3f, want a cost", low)
	}
	// Howling Mine's rows hit nobody.
	in2 := loadStrengthPosition(t, "judged-0748cdbe-246-s1")
	st := NewWithConfig(DefaultConfig()).newState(in2)
	if v := NewWithConfig(DefaultConfig()).sharedDrawPunisherValue(st, handCard(t, st, "Howling Mine"), 1); v != 0 {
		t.Errorf("Howling Mine: %.3f, want 0", v)
	}
}
