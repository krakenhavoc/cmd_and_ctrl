package heuristic

import "testing"

// block_doublers_internal_test.go is Config.BlockReadsDamageDoublers
// (judged160, #10372) on judged-135faa93-1133-s0: the bot on 20 life, 10
// power attacking it, and the attacking seat's Sawhorn Nemesis has chosen
// the bot.
const sawhornBlockWindow = "judged-135faa93-1133-s0"

func TestBlockReadsTheSawhornThatChoseIt(t *testing.T) {
	in := loadStrengthPosition(t, sawhornBlockWindow)
	if got := decidedLabel(t, DefaultConfig(), in); got != "Block Aetherborn with Glitch Interpreter" {
		t.Errorf("on: chose %q", got)
	}
	off := DefaultConfig()
	off.BlockReadsDamageDoublers = false
	if got := decidedLabel(t, off, in); got != "No blocks" {
		t.Errorf("off: chose %q; the test no longer shows the switch", got)
	}
	if BaselineConfig().BlockReadsDamageDoublers {
		t.Error("BlockReadsDamageDoublers is on in BaselineConfig")
	}
}

// Without the Nemesis's choice the 10 power leave the bot on 10, and it
// keeps Glitch Interpreter home; with CountsDamageDoublers off the
// doubler isn't read either.
func TestBlockDoublerIsTheNemesisChoice(t *testing.T) {
	in := loadStrengthPosition(t, sawhornBlockWindow)
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Name == "Sawhorn Nemesis" {
			c.ChosenPlayerID = ""
		}
	}
	if got := decidedLabel(t, DefaultConfig(), in); got != "No blocks" {
		t.Errorf("no player chosen: chose %q", got)
	}
	in = loadStrengthPosition(t, sawhornBlockWindow)
	cfg := DefaultConfig()
	cfg.CountsDamageDoublers = false
	if got := decidedLabel(t, cfg, in); got != "No blocks" {
		t.Errorf("CountsDamageDoublers off: chose %q", got)
	}
}
