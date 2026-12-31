package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// trigger_order_block_closures_8693_test.go — #8693's "whenever this
// becomes blocked" closures. Dwarven Berserker's "it gets +3/+0 and gains
// trample until end of turn" is a Do of the source pump and the source
// keyword grant, so beside another described block trigger it no longer
// asks "can't yet compare", and it still does nothing to a Berserker that
// left and came back while the trigger waited (CR 400.7).

// Beside bushido (Kitsune Blademaster), beside a second Berserker, and
// beside a pump of each blocked attacker: neither order changes anything.
func TestDwarvenBerserkerBesideDescribedBlockTriggersDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, tc := range []struct {
		pair  [2]string
		power [2]int
	}{
		{[2]string{"Dwarven Berserker", "Kitsune Blademaster"}, [2]int{4, 2}},
		{[2]string{"Numai Outcast", "Dwarven Berserker"}, [2]int{3, 4}},
		{[2]string{"Dwarven Berserker", "Dwarven Berserker"}, [2]int{4, 4}},
	} {
		t.Run(tc.pair[0]+"+"+tc.pair[1], func(t *testing.T) {
			g, ids := t8683Blocked(t, tc.pair[0], tc.pair[1])
			if ch := t8616Settle(t, g); ch != nil {
				t.Fatalf("the block asked: %q", ch.TriggerOrderWhy)
			}
			for i, id := range ids {
				t8683WantPower(t, g, id, tc.power[i])
				if tc.pair[i] == "Dwarven Berserker" && !effectstest.HasEffectiveKeyword(t, g, id, "trample") {
					t.Errorf("Berserker %d did not gain trample", i)
				}
			}
		})
	}
}

// A Berserker bounced and returned while its trigger waits is a new
// object: the trigger gives it neither the +3/+0 nor trample.
func TestDwarvenBerserkerTriggerSkipsAReturnedBerserker(t *testing.T) {
	g, ids := t8683Blocked(t, "Dwarven Berserker", "Grizzly Bears")
	if effectstest.StackFullyEmpty(g) {
		t.Fatal("setup: the Berserker's trigger is not on the stack")
	}
	effectstest.FlickerInResponse(t, g, ids[0])
	if ch := t8616Settle(t, g); ch != nil {
		t.Fatalf("asked: %q", ch.TriggerOrderWhy)
	}
	t8683WantPower(t, g, ids[0], 1)
	if effectstest.HasEffectiveKeyword(t, g, ids[0], "trample") {
		t.Error("the returned Berserker gained trample")
	}
}
