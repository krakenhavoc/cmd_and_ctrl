package heuristic

import "testing"

const riftAtVandal = "Cast Cyclonic Rift targeting Brimstone Vandal"

// TestTheCleanupKeepsCyclonicRiftOverTheSingleAnswers is #10343's window:
// look46's seed 46460100, round 4, seq 531. Esper-control is in its own
// end step with eight cards, all of them spells, after Y'shtola's draw.
// The cleanup priced the Rift as its printed two mana, the cheapest card,
// so the held Rift went at Brimstone Vandal rather than be discarded.
func TestTheCleanupKeepsCyclonicRiftOverTheSingleAnswers(t *testing.T) {
	in := loadWindow(t, "look46-rift-cleanup-discard")
	if got := decideLabel(t, DefaultConfig(), in); got != "Pass priority" {
		t.Errorf("chose %q, want the Rift held", got)
	}
	off := DefaultConfig()
	off.DiscardKeepsOverloadWipe = false
	if got := decideLabel(t, off, in); got != riftAtVandal {
		t.Errorf("switch off: chose %q, want %q as before", got, riftAtVandal)
	}
	for _, cfg := range []Config{DefaultConfig(), off} {
		p := NewWithConfig(cfg)
		st := p.newState(in)
		d := st.likelyDiscard(cfg)
		if d == nil {
			t.Fatal("no discard")
		}
		if isRift := d.Name == "Cyclonic Rift"; isRift != !cfg.DiscardKeepsOverloadWipe {
			t.Errorf("switch %v: the discard takes %s", cfg.DiscardKeepsOverloadWipe, d.Name)
		}
	}
	if BaselineConfig().DiscardKeepsOverloadWipe {
		t.Fatal("baseline must price the overload card by its mana value as before")
	}
}

// An overload with nothing of an opponent's to take, or one that sweeps
// the bot's own permanents too, keeps its printed price.
func TestAnOverloadIsKeptOnlyWhenItIsOneSidedAndLive(t *testing.T) {
	in := loadWindow(t, "look46-rift-cleanup-discard")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	rift := st.seatHand()[3]
	if rift.Name != "Cyclonic Rift" {
		t.Fatalf("hand card 3 is %s", rift.Name)
	}
	raised := st.discardKeepPrice(p.cfg, rift.InstanceID)

	// No opposing nonland permanent: nothing for the overload to take.
	bare := loadWindow(t, "look46-rift-cleanup-discard")
	cards := bare.View.Battlefield.Cards[:0]
	for _, c := range bare.View.Battlefield.Cards {
		if c.Controller == bare.Seat.String() || isLand(&c) {
			cards = append(cards, c)
		}
	}
	bare.View.Battlefield.Cards = cards
	st = p.newState(bare)
	if got := st.discardKeepPrice(p.cfg, rift.InstanceID); got >= raised {
		t.Errorf("with no opposing permanent the Rift keeps %.2f, want below %.2f", got, raised)
	}

	// A symmetric overload (Damn's wipe) is priced as before.
	sym := loadWindow(t, "look46-rift-cleanup-discard")
	for i := range sym.View.Seats {
		if sym.View.Seats[i].ID != sym.Seat.String() {
			continue
		}
		hand := sym.View.Seats[i].Hand.Cards
		for k := range hand {
			c := &hand[k]
			for j := range c.AlternativeCosts {
				if s := c.AlternativeCosts[j].Purpose; s != nil && s.Sweep != nil {
					cp := *s.Sweep
					cp.OpponentsOnly = false
					s.Sweep = &cp
				}
			}
		}
	}
	st = p.newState(sym)
	if got := st.discardKeepPrice(p.cfg, rift.InstanceID); got >= raised {
		t.Errorf("a symmetric overload keeps %.2f, want below %.2f", got, raised)
	}
}
