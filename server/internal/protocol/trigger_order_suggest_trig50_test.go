package protocol

import "testing"

// trig50 (#8123): a counter or pump before a named power read. Labels are
// the engine's, ability texts the printed lines.

var (
	trig50Aspirant = [2]string{"Luminarch Aspirant — put a +1/+1 counter on target creature you control",
		"At the beginning of combat on your turn, put a +1/+1 counter on target creature you control."}
	trig50Siege = [2]string{"Citadel Siege — put two +1/+1 counters on target creature you control",
		"At the beginning of combat on your turn, put two +1/+1 counters on target creature you control."}
	trig50Halana = [2]string{"Halana and Alena, Partners — put X +1/+1 counters on another target creature you control, where X is their power; it gains haste until end of turn",
		"At the beginning of combat on your turn, put X +1/+1 counters on another target creature you control, where X is Halana and Alena's power. That creature gains haste until end of turn."}
	trig50Seymour = [2]string{"Maester Seymour — +1/+1 counters equal to his power on another creature you control",
		"At the beginning of combat on your turn, put a number of +1/+1 counters equal to Maester Seymour's power on another target creature you control."}
	trig50Fang = [2]string{"Fang, Roku's Companion — another target legendary creature you control gets +X/+0 until end of turn, where X is Fang's power",
		"Whenever Fang attacks, another target legendary creature you control gets +X/+0 until end of turn, where X is Fang's power."}
	trig50Kami = [2]string{"One with the Kami — create X 1/1 colorless Spirit creature tokens, where X is that creature's power",
		"Whenever enchanted creature or another modified creature you control dies, create X 1/1 colorless Spirit creature tokens, where X is that creature's power."}
)

// "Where X is Halana and Alena's power", "equal to his power", "where X is
// Fang's power" read their source's power as they resolve (CR 608.2h), so
// a counter that may land on that source goes first (seed 5052003, turn
// 12: Citadel Siege's two counters after Halana and Alena's X).
func TestSuggestTriggerOrderCountersBeforeANamedPowerRead(t *testing.T) {
	const rule = "counters before what reads power"
	for _, reader := range [][2]string{trig50Halana, trig50Seymour, trig50Fang} {
		wantFirst(t, 40, trig50Aspirant, reader, rule)
		wantFirst(t, 40, trig50Siege, reader, rule)
	}
	// The dying creature's power is read as it last existed: no counter
	// reaches it.
	if traitsOf(trig50Kami).ReadsPower {
		t.Errorf("One with the Kami's \"that creature's power\" was read as a power a counter can raise")
	}
}
