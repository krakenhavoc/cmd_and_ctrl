package protocol

import "testing"

// The trigaudit11 audit (464 lockstep games on develop 80a1b7bfc with
// feat/trigaudit10-2, seeds 520000 and 530000 + 100 × table + game).

// #7363: Kinscaer Sentry's "X is the number of attacking creatures you
// control" was not read as a count of attackers, so Adeline's tapped and
// attacking Humans stayed after it (seed 530706, turn 12, table Y7): X
// is counted as the Sentry's trigger resolves (CR 608.2h), and a token
// that enters attacking first is one more attacker (CR 508.4). Rampaging
// Classmate's "+1/+0 … for each other attacking creature" is the same
// count. Lightmine Field's "damage … equal to the number of attacking
// creatures" is damage to the attackers, and stays where it is.
func TestSuggestTriggerOrderAttackingTokensBeforeACountOfAttackers(t *testing.T) {
	mariner := [3]string{"Elvish Mariner — scry 1", "Whenever this creature attacks, scry 1.", "mariner"}
	sentry := [3]string{"Kinscaer Sentry — you may put a creature card with mana value X or less from your hand onto the battlefield tapped and attacking, X the number of attacking creatures you control",
		"Whenever this creature attacks, you may put a creature card with mana value X or less from your hand onto the battlefield tapped and attacking, where X is the number of attacking creatures you control.", "sentry"}
	herald := [3]string{"Herald of War — put a +1/+1 counter on it", "Whenever this creature attacks, put a +1/+1 counter on it.", "herald"}
	adeline := [3]string{"Adeline — a tapped and attacking Human for each opponent",
		"Whenever you attack, for each opponent, create a 1/1 white Human creature token that's tapped and attacking that player or a planeswalker they control.", "adeline"}
	classmate := [3]string{"Rampaging Classmate — +1/+0 until end of turn for each other attacking creature",
		"Whenever this creature attacks, it gets +1/+0 until end of turn for each other attacking creature.", "classmate"}
	lightmine := [3]string{"Lightmine Field — deals damage to each attacking creature equal to the number of attacking creatures",
		"Whenever one or more creatures attack, this enchantment deals damage to each of those creatures equal to the number of attacking creatures.", "lightmine"}

	for _, tc := range []struct {
		name     string
		batch    [][3]string
		counter  int
		makerIdx int
	}{
		{"the audit's batch", [][3]string{mariner, sentry, herald, adeline}, 1, 3},
		{"the Sentry's label only", [][3]string{mariner, {sentry[0], "", "sentry"}, herald, adeline}, 1, 3},
		{"Rampaging Classmate", [][3]string{classmate, adeline}, 0, 1},
	} {
		got, sorted, traits := suggestForSources(20, tc.batch...)
		if !sorted || position(got, tc.makerIdx) > position(got, tc.counter) {
			t.Errorf("%s: got %v (sorted %v); want the attacking tokens (%d) before the count of attackers (%d); traits %+v",
				tc.name, got, sorted, tc.makerIdx, tc.counter, traits[tc.counter])
		}
	}

	// Lightmine Field counts attackers to damage them: more attackers is
	// more damage to each, so a maker of attacking tokens is not moved
	// before it.
	got, _, _ := suggestForSources(20, lightmine, adeline)
	if position(got, 0) > position(got, 1) {
		t.Errorf("Lightmine Field and Adeline: got %v, want Lightmine Field left first", got)
	}
}
