package protocol

import (
	"reflect"
	"testing"
)

// trig60: attack triggers. Tokens that enter attacking go before battle
// cry's pump of the attackers, and battle cry, exalted and melee go
// before Krenko, Tin Street Kingpin's "equal to Krenko's power". Labels
// are the engine's, ability texts the printed lines.

var (
	trig60HeroCry = [2]string{"Hero of Bladehold — battle cry: each other attacking creature gets +1/+0",
		"Battle cry (Whenever this creature attacks, each other attacking creature gets +1/+0 until end of turn.)"}
	trig60HeroTokens = [2]string{"Hero of Bladehold — two tapped and attacking 1/1 Soldiers",
		"Whenever this creature attacks, create two 1/1 white Soldier creature tokens that are tapped and attacking."}
	trig60Adeline = [2]string{"Adeline — a tapped and attacking Human for each opponent",
		"Whenever you attack, for each opponent, create a 1/1 white Human creature token that's tapped and attacking that player or a planeswalker they control."}
	trig60Myriad = [2]string{"Blade of Selves — myriad: token copies attacking each other opponent",
		"Equipped creature has myriad. (Whenever it attacks, for each opponent other than defending player, you may create a token that's a copy of that creature that's tapped and attacking that player or a planeswalker they control. Exile the tokens at end of combat.)"}
	trig60Krenko = [2]string{"Krenko, Tin Street Kingpin — +1/+1 counter, then Goblins",
		"Whenever Krenko attacks, put a +1/+1 counter on it, then create a number of 1/1 red Goblin creature tokens equal to Krenko's power."}
	trig60Exalted = [2]string{"Exalted — +1/+1 until end of turn", ""}
	trig60Melee   = [2]string{"Melee — +1/+1 until end of turn for each opponent attacked", ""}
	trig60Signal  = [2]string{"Signal Pest — battle cry: each other attacking creature gets +1/+0",
		"Battle cry (Whenever this creature attacks, each other attacking creature gets +1/+0 until end of turn.)"}
	trig60Increasing = [2]string{"Rally — attacking creatures you control get +1/+1 until end of turn",
		"Whenever this creature attacks, attacking creatures you control get +1/+1 until end of turn."}
	trig60Pia = [2]string{"Pia Nalaar — create a 1/1 Thopter",
		"Whenever this creature attacks, create a 1/1 colorless Thopter artifact creature token with flying."}
)

func TestSuggestTriggerOrderAttackingTokensBeforeBattleCry(t *testing.T) {
	for _, maker := range [][2]string{trig60HeroTokens, trig60Adeline, trig60Myriad} {
		wantFirst(t, 40, maker, trig60HeroCry, "tokens before what counts them")
		wantFirst(t, 40, maker, trig60Signal, "tokens before what counts them")
		wantFirst(t, 40, maker, trig60Increasing, "tokens before what counts them")
	}
	// A token that doesn't enter attacking isn't pumped (CR 508.4): the
	// Thopter and Krenko's Goblins keep their place.
	wantUnsorted(t, 40, trig60Pia, trig60HeroCry)
	if tr := traitsOf(trig60Krenko); tr.MakesAttackers {
		t.Errorf("Krenko's Goblins were read as entering attacking")
	}
}

func TestSuggestTriggerOrderAttackPumpsBeforeKrenkoCountsHisPower(t *testing.T) {
	if !traitsOf(trig60Krenko).ReadsPower {
		t.Fatal(`"equal to Krenko's power" was not read as a power read`)
	}
	wantFirst(t, 40, trig60HeroCry, trig60Krenko, "pumps before what reads power")
	wantFirst(t, 40, trig60Exalted, trig60Krenko, "pumps before what reads power")
	// Melee on another creature pumps only that creature (#7045).
	melee := [3]string{trig60Melee[0], trig60Melee[1], "other"}
	krenko := [3]string{trig60Krenko[0], trig60Krenko[1], "krenko"}
	for _, batch := range [][][3]string{{melee, krenko}, {krenko, melee}} {
		if got, sorted, _ := suggestForSources(40, batch...); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("melee on another creature beside Krenko: order %v (sorted %v), want it kept", got, sorted)
		}
	}
	// Krenko's own melee goes first.
	if got, _, _ := suggestForSources(40, krenko, [3]string{trig60Melee[0], trig60Melee[1], "krenko"}); !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("Krenko's own melee after his tokens: order %v", got)
	}
}

func TestReadsNamedPowerNamesOneCreature(t *testing.T) {
	for _, text := range []string{
		"create a number of 1/1 red goblin creature tokens equal to krenko's power.",
		"create a number of 1/1 white rabbit creature tokens equal to jacked rabbit's power.",
		"it deals damage equal to this creature's power to any target.",
	} {
		if !readsNamedPower(text) {
			t.Errorf("%q: not read as its source's power", text)
		}
	}
	for _, text := range []string{
		"you gain life equal to that creature's power.",
		"draw cards equal to the sacrificed creature's power.",
		"it deals damage equal to target creature's power to that creature's controller.",
		"you gain life equal to equipped creature's power.",
		"draw cards equal to the greatest power among creatures you control.",
	} {
		if readsNamedPower(text) {
			t.Errorf("%q: read as a named creature's power", text)
		}
	}
}
