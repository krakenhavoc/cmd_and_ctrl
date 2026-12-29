package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// dies_tokens_credit_test.go pins #8527's Config.DiesTokensCredit: the
// bot's own creature whose death makes declared creature tokens is
// credited with them when an edict asks for a creature.

func wurmcoil(id string) protocol.CardView {
	c := creature(id, 0, "Wurmcoil Engine", 6, 6, keywords("deathtouch", "lifelink"), withCost("{6}"))
	c.TypeLine = "Artifact Creature — Phyrexian Wurm"
	return selfDiesTokens(c, "", 2, 3, 3)
}

// myNoble is kill_drains_test.go's Falkenrath Noble on the bot's side.
func myNoble(id string) protocol.CardView {
	c := falkenrathNoble(id)
	c.Controller, c.Owner = seatID(0).String(), seatID(0).String()
	keywords("flying")(&c)
	c.ManaCost = "{3}{B}"
	return c
}

func TestAnEdictCreditsWurmcoilsWurms(t *testing.T) {
	in := edict(t, wurmcoil(cardID(1)), myNoble(cardID(2)))
	off := heuristic.DefaultConfig()
	off.DiesTokensCredit = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "sacrifice Falkenrath Noble" {
		t.Fatalf("DiesTokensCredit off chose %q; the test no longer shows the difference", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "sacrifice Wurmcoil Engine" {
		t.Errorf("chose %q, want Wurmcoil: its death makes two 3/3 Wurms and fires the Noble", got)
	}
	if heuristic.BaselineConfig().DiesTokensCredit {
		t.Error("the baseline must pay a token-making dies row the flat DeathPayoff")
	}
}

// A dies row with no declared token size pays the flat DeathPayoff as
// before: the credit reads only what the row declares.
func TestAnUnsizedDiesRowKeepsTheFlatPayoff(t *testing.T) {
	big := creature(cardID(1), 0, "Big Thing", 6, 6)
	big = selfDiesTokens(big, "", 2, 0, 0)
	noble := myNoble(cardID(2))
	in := edict(t, big, noble)
	off := heuristic.DefaultConfig()
	off.DiesTokensCredit = false
	on := chose(t, in, decide(t, heuristic.New(), in))
	if was := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); on != was {
		t.Errorf("an unsized dies row changed the pick from %q to %q", was, on)
	}
}
