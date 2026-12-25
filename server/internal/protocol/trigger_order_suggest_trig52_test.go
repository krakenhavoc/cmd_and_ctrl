package protocol

import (
	"reflect"
	"testing"
)

// #8150 (trig52): a doubling of power reads the power it doubles (CR 701.10b), so
// a +1/+1 counter or a pump that may land on the doubled creature goes
// first. Labels are the engine's, ability texts the printed lines.

var (
	trig52Harmonizer = [2]string{"Mightform Harmonizer — double the power of target creature you control until end of turn",
		"Landfall — Whenever a land you control enters, double the power of target creature you control until end of turn."}
	trig52Tifa = [2]string{"Tifa Lockhart — double Tifa Lockhart's power until end of turn (landfall)",
		"Landfall — Whenever a land you control enters, double Tifa Lockhart's power until end of turn."}
	trig52Growth = [2]string{"Unnatural Growth — double the power and toughness of each creature you control until end of turn",
		"At the beginning of each combat, double the power and toughness of each creature you control until end of turn."}
	trig52Electromancer = [2]string{"Overclocked Electromancer — double its power until end of turn",
		"Whenever this creature attacks, double its power until end of turn."}
	trig52Scythecat = [2]string{"Scythecat Cub — put a +1/+1 counter on target creature you control (the second time this turn, double its +1/+1 counters instead)",
		"Landfall — Whenever a land you control enters, put a +1/+1 counter on target creature you control. If this is the second time this ability has resolved this turn, double the number of +1/+1 counters on that creature instead."}
	trig52Bill = [2]string{"Bristly Bill, Spine Sower — a +1/+1 counter on target creature",
		"Landfall — Whenever a land you control enters, put a +1/+1 counter on target creature. If you control six or more lands, put two +1/+1 counters on that creature instead."}
	trig52Aspirant = [2]string{"Luminarch Aspirant — put a +1/+1 counter on target creature you control",
		"At the beginning of combat on your turn, put a +1/+1 counter on target creature you control."}
	trig52Godmaw = [2]string{"Glacier Godmaw — creatures you control get +1/+1 and gain vigilance and haste until end of turn",
		"Landfall — Whenever a land you control enters, creatures you control get +1/+1 and gain vigilance and haste until end of turn."}
	trig52Bird = [2]string{"Bird — +1/+0 until end of turn (landfall)",
		"Whenever a land you control enters, this creature gets +1/+0 until end of turn."}
	trig52Kalonian = [2]string{"Kalonian Hydra — double the number of +1/+1 counters on each creature you control",
		"Whenever Kalonian Hydra attacks, double the number of +1/+1 counters on each creature you control."}
)

// Seed 5200013, turn 6 (trig52 audit): Mightform Harmonizer's doubling
// resolved before Bristly Bill's counter; seed 5200014, turn 4: Neyith of
// the Dire Hunt's beginning-of-combat doubling before Ouroboroid's
// counters.
func TestSuggestTriggerOrderCountersAndPumpsBeforeAPowerDoubling(t *testing.T) {
	for _, doubler := range [][2]string{trig52Harmonizer, trig52Tifa, trig52Growth} {
		wantFirst(t, 40, trig52Scythecat, doubler, "counters before what reads power")
		wantFirst(t, 40, trig52Bill, doubler, "counters before what reads power")
		wantFirst(t, 40, trig52Aspirant, doubler, "counters before what reads power")
		wantFirst(t, 40, trig52Godmaw, doubler, "pumps before what reads power")
	}
	wantFirst(t, 40, trig52Aspirant, trig52Electromancer, "counters before what reads power")
}

// Tifa doubles only her own power: a Bird's +1/+0 on itself is not
// doubled, so the pair keeps its harvest order (#7045). A doubling of
// +1/+1 counters is not a power doubling.
func TestSuggestTriggerOrderAPowerDoublingSkipsAnotherSourcesSelfPump(t *testing.T) {
	bird := [3]string{trig52Bird[0], trig52Bird[1], "bird"}
	tifa := [3]string{trig52Tifa[0], trig52Tifa[1], "tifa"}
	for _, batch := range [][][3]string{{bird, tifa}, {tifa, bird}} {
		if got, sorted, _ := suggestForSources(40, batch...); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("batch %q first: order %v (sorted %v), want it kept", batch[0][0], got, sorted)
		}
	}
	// Her own counter is doubled: Bristly Bill's may land on her.
	if got, _, _ := suggestForSources(40, tifa, [3]string{trig52Bill[0], trig52Bill[1], "bill"}); !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("Bristly Bill's counter after Tifa's doubling: order %v", got)
	}
	if !traitsOf(trig52Tifa).ReadsOwnPower {
		t.Errorf("Tifa Lockhart's doubling of her own power was not read as her own")
	}
	if traitsOf(trig52Kalonian).ReadsPower {
		t.Errorf("Kalonian Hydra's doubling of +1/+1 counters was read as a power read")
	}
	if doublesPower("it gains double strike until end of turn and deals damage equal to that creature's power") {
		t.Errorf("double strike was read as a power doubling")
	}
}
