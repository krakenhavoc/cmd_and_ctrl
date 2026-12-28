package heuristic

import "testing"

// TestLandfallPayoffGoesBeforeALandThatUnlocksACheaperCast is
// judged-4c636458-286-s3 (bot244's seed 24400002, turn 2): the Forest
// makes Earthbender Ascension payable, but the bot prices Druid Class
// above it and casts Druid Class this turn either way, so Druid Class
// goes first and the Forest triggers it.
func TestLandfallPayoffGoesBeforeALandThatUnlocksACheaperCast(t *testing.T) {
	in := loadStrengthPosition(t, "judged-4c636458-286-s3")
	if got := decidedLabel(t, DefaultConfig(), in); got != "Cast Druid Class" {
		t.Errorf("on: chose %q, want Druid Class before the land", got)
	}
	off := DefaultConfig()
	off.LandfallBestCastPricesUnlocked = false
	if got := decidedLabel(t, off, in); got != "Play Forest" {
		t.Errorf("off: chose %q, want the old Forest first; the test no longer shows the switch", got)
	}
}

// TestOutpricesUnlockedReadsTheUnlockedCast is the guard's other side: a
// payoff priced below the card the Forest unlocks does not go first,
// because that card is the one the bot would cast after the land.
func TestOutpricesUnlockedReadsTheUnlockedCast(t *testing.T) {
	in := loadStrengthPosition(t, "judged-4c636458-286-s3")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	var forest = -1
	for i, m := range in.Moves {
		if m.Label == "Play Forest" {
			forest = i
			break
		}
	}
	if forest < 0 {
		t.Fatal("no Play Forest on offer")
	}
	land := st.castSource(decode[castParams](in.Moves[forest].Params).InstanceID)
	if land == nil {
		t.Fatal("no Forest in hand")
	}
	unlocked := p.landUnlockedCards(st, land, false)
	if len(unlocked) != 1 || unlocked[0].Name != "Earthbender Ascension" {
		t.Fatalf("the Forest unlocks %v, want Earthbender Ascension alone", unlocked)
	}
	if !p.outpricesUnlocked(st, land, 4.0) {
		t.Errorf("a cast at 4.00 does not outprice Earthbender Ascension")
	}
	if p.outpricesUnlocked(st, land, 0.5) {
		t.Errorf("a cast at 0.50 outprices Earthbender Ascension")
	}
}

// TestLandfallPayoffDoesNotCrowdOutTheCommander is judged-b7b86c61-436-s1
// (bot244's seed 24400000, turn 3): Druid Class before the Mountain leaves
// four mana, and Lord Windgrace, castable now at five and priced above
// it, stays home. With LandfallPayoffKeepsBestCast the land goes first.
func TestLandfallPayoffDoesNotCrowdOutTheCommander(t *testing.T) {
	in := loadStrengthPosition(t, "judged-b7b86c61-436-s1")
	if got := decidedLabel(t, DefaultConfig(), in); got == "Cast Druid Class" {
		t.Errorf("on: chose %q, want the Mountain or Lord Windgrace", got)
	}
	off := DefaultConfig()
	off.LandfallPayoffKeepsBestCast = false
	if got := decidedLabel(t, off, in); got != "Cast Druid Class" {
		t.Errorf("off: chose %q, want the old Druid Class first; the test no longer shows the switch", got)
	}
}
