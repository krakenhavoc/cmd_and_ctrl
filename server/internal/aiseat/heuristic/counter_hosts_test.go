package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_hosts_test.go is Config.PriceCounterHosts (#7618,
// counter_hosts.go).

// stampedWindow is a strength position with pp declared on the named
// creature's triggered row, as a live view now carries it: the frozen one
// predates the declaration.
func stampedWindow(t *testing.T, id, name, label string, pp protocol.PurposeView) (aiseat.Input, *protocol.CardView) {
	t.Helper()
	in := loadStrengthPosition(t, id)
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Name != name {
			continue
		}
		for j := range c.AbilityRows {
			if c.AbilityRows[j].Label == label {
				c.AbilityRows[j].Purpose = &pp
				return in, c
			}
		}
	}
	t.Fatalf("%s: no %s with a row %q", id, name, label)
	return in, nil
}

func exemplarWindow(t *testing.T) (aiseat.Input, *protocol.CardView) {
	t.Helper()
	return stampedWindow(t, "judged-5faebc87-1510-s3", "Exemplar of Light", "Draw a card",
		protocol.PurposeView{Fires: "counters_on_self", Draws: 1, OncePerTurn: true})
}

func mycolothWindow(t *testing.T) (aiseat.Input, *protocol.CardView) {
	t.Helper()
	return stampedWindow(t, "judged-e950a20d-1124-s1", "Mycoloth", "Create a Saproling for each +1/+1 counter on it",
		protocol.PurposeView{Fires: "your_upkeep", TokensCounted: "source_plus_one_counters", CreatureTokenPower: 1, CreatureTokenToughness: 1})
}

func TestCountersGoWhereTheyDoTheMost(t *testing.T) {
	exemplar, _ := exemplarWindow(t)
	mycoloth, _ := mycolothWindow(t)
	for _, c := range []struct {
		name string
		in   aiseat.Input
		want string
	}{
		{"a token for each counter", mycoloth, "Mycoloth"},
		{"a flier over a tap ability", loadStrengthPosition(t, "judged-d09313f1-1825-s1"), "Shark"},
		{"past the fight in Fight Rigging's name", loadStrengthPosition(t, "judged-ee4b6db0-987-s0"), "Fear of Sleep Paralysis"},
		{"a draw on the first counters each turn", exemplar, "Exemplar of Light"},
	} {
		if got := decidedLabel(t, DefaultConfig(), c.in); !strings.HasSuffix(got, " "+c.want) {
			t.Errorf("%s: chose %q, want %s", c.name, got, c.want)
		}
		off := DefaultConfig()
		off.PriceCounterHosts = false
		if got := decidedLabel(t, off, c.in); strings.HasSuffix(got, " "+c.want) {
			t.Errorf("%s: with the switch off it still chose %q; the test shows nothing", c.name, got)
		}
	}
}

// TestCounterDrawSpentThisTurn: once Exemplar of Light's draw has
// triggered this turn, a counter on it is only a counter.
func TestCounterDrawSpentThisTurn(t *testing.T) {
	in, ex := exemplarWindow(t)
	in.View.Log = append(in.View.Log, protocol.LogEvent{
		Kind: protocol.LogTrigger, Turn: in.View.Turn.Seq, CardID: ex.InstanceID, Label: "Exemplar of Light — draw a card",
	})
	if got := decidedLabel(t, DefaultConfig(), in); strings.HasSuffix(got, "Exemplar of Light") {
		t.Errorf("chose %q for a draw that has fired already this turn", got)
	}
}

// TestCounterHostsKeepTheBody is the control: with nothing on offer that
// counts, flies or gains life with the counter, it stays on the body that
// was best before.
func TestCounterHostsKeepTheBody(t *testing.T) {
	const id = "judged-f31497d1-1313-s0"
	off := DefaultConfig()
	off.PriceCounterHosts = false
	in := loadStrengthPosition(t, id)
	on, was := decidedLabel(t, DefaultConfig(), in), decidedLabel(t, off, in)
	if on != was || !strings.HasSuffix(on, "Ob Nixilis, the Fallen") {
		t.Errorf("chose %q, before %q; want Ob Nixilis, the Fallen both times", on, was)
	}
}

// TestCounterHostsNeverAnOpponents: every creature of the bot's own ranks
// above every opponent's, and the best gift is worth what it was.
func TestCounterHostsNeverAnOpponents(t *testing.T) {
	in, _ := exemplarWindow(t)
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	ch := &in.View.PendingChoices[0]
	worstOwn, bestOpposing := 1e9, -1e9
	for _, id := range ch.PickTarget.Cards {
		v, ok := p.counterHostPickValue(st, ch, []targetRef{{Kind: "card", ID: id}})
		if !ok {
			t.Fatalf("%s: not priced as a counter pick", st.bf[id].Name)
		}
		if st.bf[id].Controller == st.me {
			worstOwn = min(worstOwn, v)
		} else {
			bestOpposing = max(bestOpposing, v)
		}
	}
	if bestOpposing >= 0 || worstOwn <= 0 {
		t.Errorf("worst own %.2f, best opposing %.2f; want the bot's own above nothing and an opponent's below", worstOwn, bestOpposing)
	}

	gift := loadStrengthPosition(t, "judged-e950a20d-1124-s1")
	best := func(cfg Config) float64 {
		p := NewWithConfig(cfg)
		st := p.newState(gift)
		v := 0.0
		for _, m := range gift.Moves {
			mv, _ := p.valueOfChoice(st, m)
			v = max(v, mv)
		}
		return v
	}
	off := DefaultConfig()
	off.PriceCounterHosts = false
	if a, b := best(DefaultConfig()), best(off); a != b {
		t.Errorf("the best gift is worth %.2f, was %.2f; whether to take one must not change", a, b)
	}
}

// TestPutsCountersOnPick: which prompts the switch reads. The bot's own
// two creatures are on offer, from a source named name.
func TestPutsCountersOnPick(t *testing.T) {
	in := loadStrengthPosition(t, "judged-ee4b6db0-987-s0")
	st := NewWithConfig(DefaultConfig()).newState(in)
	ch := in.View.PendingChoices[0]
	src := st.bf[ch.Source]
	for _, c := range []struct {
		name, summary          string
		beneficial, harm, want bool
	}{
		{name: "Fight Rigging", summary: "put a +1/+1 counter on target creature you control", want: true},
		{name: "Foo", summary: "put a +1/+1 counter on target creature you control, then it fights another"},
		{name: "Foo", summary: "a +1/+1 counter on target creature you control, then return a creature card"},
		{name: "Foo", summary: "a +1/+1 counter on target creature you control, then return a creature card", beneficial: true, want: true},
		{name: "Foo", summary: "a +1/+1 counter on target creature you control, which gains indestructible", beneficial: true},
		{name: "Foo", summary: "an everything counter on target creature", beneficial: true},
		{name: "Foo", summary: "a -1/-1 counter on target creature you control", harm: true},
	} {
		src.Name = c.name
		pick := *ch.PickTarget
		pick.Beneficial, pick.Harmful = c.beneficial, c.harm
		ch.PickTarget = &pick
		ch.SharedTargetKey = "x|triggered|0|" + c.name + " — " + c.summary + "|step0"
		if got := st.putsCountersOnPick(DefaultConfig(), &ch); got != c.want {
			t.Errorf("%s — %s (beneficial %v): read as a counter pick %v, want %v", c.name, c.summary, c.beneficial, got, c.want)
		}
	}
}

// TestBetorsDeclaredClause: Betor's counters clause is declared Beneficial
// since judged-0d62238d-1811-s2 was frozen, so "then return a creature
// card" no longer leaves the pick to the first creature listed. The
// declaration does it, with the switch or without.
func TestBetorsDeclaredClause(t *testing.T) {
	in := loadStrengthPosition(t, "judged-0d62238d-1811-s2")
	in.View.PendingChoices[0].PickTarget.Beneficial = true
	off := DefaultConfig()
	off.PriceCounterHosts = false
	for _, cfg := range []Config{DefaultConfig(), off} {
		if got := decidedLabel(t, cfg, in); !strings.HasSuffix(got, " Dragonlord Dromoka") {
			t.Errorf("PriceCounterHosts %v: chose %q, want Dragonlord Dromoka", cfg.PriceCounterHosts, got)
		}
	}
}
