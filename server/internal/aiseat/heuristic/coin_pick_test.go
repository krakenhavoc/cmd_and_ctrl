package heuristic

import "testing"

// coin_pick_test.go covers #7627's Config.CoinPickNeedsReturn
// (coin_pick.go) on judged-64c0fcbe-2989-s2: Athreos, Shroud-Veiled's end
// step, with Kamber, the Plunderer (indestructible under Darksteel
// Mutation), the bot's own commander Aminatou and an opposing Pitiless
// Plunderer on offer.

const athreosCoin = "judged-64c0fcbe-2989-s2"

const coinPick = "another target creature targeting "

func TestAthreosCoinsACreatureThatCanComeBack(t *testing.T) {
	if got := pickedLabel(t, DefaultConfig(), athreosCoin); got != coinPick+"Pitiless Plunderer" {
		t.Errorf("coined %q, want Pitiless Plunderer", got)
	}
	off := switchedOff(func(c *Config) { c.CoinPickNeedsReturn = false })
	if got := pickedLabel(t, off, athreosCoin); got != coinPick+"Kamber, the Plunderer" {
		t.Errorf("with CoinPickNeedsReturn off coined %q, want Kamber as played", got)
	}
}

// Guard: an opposing 5/5 that can die is the bigger prize, and keeps the
// coin over the 1/4.
func TestAthreosStillCoinsTheBiggerBodyThatCanDie(t *testing.T) {
	in := loadStrengthPosition(t, athreosCoin)
	kamber := permanentNamed(t, &in, "Kamber, the Plunderer")
	kamber.Abilities, kamber.Power, kamber.Toughness = nil, 5, 5
	if got := decidedLabel(t, DefaultConfig(), in); got != coinPick+"Kamber, the Plunderer" {
		t.Errorf("coined %q, want Kamber once it can die", got)
	}
}

// Guard: a token never comes back, and one already coined gains nothing.
func TestAthreosSkipsATokenAndACoinedCreature(t *testing.T) {
	in := loadStrengthPosition(t, athreosCoin)
	permanentNamed(t, &in, "Kamber, the Plunderer").Abilities = nil
	plunderer := permanentNamed(t, &in, "Pitiless Plunderer")
	plunderer.Counters = map[string]int{"coin": 1}
	kamber := permanentNamed(t, &in, "Kamber, the Plunderer")
	kamber.IsToken = true
	st := NewWithConfig(DefaultConfig()).newState(in)
	for _, name := range []string{"Kamber, the Plunderer", "Pitiless Plunderer"} {
		if coinCanReturn(st.bf[permanentNamed(t, &in, name).InstanceID]) {
			t.Errorf("%s: a coin counter is priced as bringing it back", name)
		}
	}
}
