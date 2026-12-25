package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestCommanderKillPrice pins blockerKillValue (#7316): an opposing
// commander's kill grows with the casts that make its next one dear and
// with the counters it loses, stays between its removal cap and its
// uncapped price, and leaves every other blocker alone.
func TestCommanderKillPrice(t *testing.T) {
	cfg := DefaultConfig()
	off := cfg
	off.CommanderKillByRecast = false
	// #8195: the bare cap, without the counters the removal cap now counts.
	off.CommanderCapCounters = false
	open := cfg
	open.NetRemoval = false

	me, them := uuid.MustParse("00000000-0000-0000-0000-000000000001").String(), uuid.MustParse("00000000-0000-0000-0000-000000000002").String()
	price := func(c Config, casts int, opts ...func(*protocol.CardView)) float64 {
		boss := protocol.CardView{
			InstanceID: "boss", Name: "Boss", Owner: them, Controller: them,
			TypeLine: "Legendary Creature — Bear", ManaCost: "{2}{B}{G}",
			Power: 3, Toughness: 4, KnownByYou: true,
		}
		for _, o := range opts {
			o(&boss)
		}
		view := protocol.GameView{
			State: "active",
			Seats: []protocol.PlayerView{
				{ID: me, Seat: 0, Life: 40},
				{ID: them, Seat: 1, Life: 40, CommanderCasts: map[string]int{"boss": casts}},
			},
			Battlefield: protocol.ZoneView{Kind: "battlefield", Count: 1, Cards: []protocol.CardView{boss}},
			Turn:        protocol.TurnView{Seq: 1, Number: 1, Step: "combat_damage"},
		}
		st := NewWithConfig(c).newState(aiseat.Input{View: view, Seat: uuid.MustParse(me)})
		return st.blockerKillValue(c, st.bf["boss"])
	}
	commander := func(c *protocol.CardView) { c.IsCommander = true }
	counters := func(c *protocol.CardView) {
		c.Counters = map[string]int{"+1/+1": 10}
		c.Power += 10
		c.Toughness += 10
	}

	once, thrice := price(cfg, 1, commander), price(cfg, 3, commander)
	if once >= thrice {
		t.Errorf("cast once %.2f, cast three times %.2f: the dearer recast is not worth more", once, thrice)
	}
	if lo, hi := price(off, 1, commander), price(open, 1, commander); once <= lo || once >= hi {
		t.Errorf("cast once %.2f, want between the cap %.2f and the whole body %.2f", once, lo, hi)
	}
	if hi := price(open, 9, commander); price(cfg, 9, commander) != hi {
		t.Errorf("cast nine times %.2f, want the whole body %.2f and no more", price(cfg, 9, commander), hi)
	}
	if grown, lo := price(cfg, 1, commander, counters), price(off, 1, commander, counters); grown <= 2*lo {
		t.Errorf("ten counters %.2f, cap %.2f: the lost counters are not priced", grown, lo)
	}
	if on, was := price(cfg, 3), price(off, 3); on != was {
		t.Errorf("a creature that is no commander moved from %.2f to %.2f", was, on)
	}
	stolen := func(c *protocol.CardView) { c.Owner = me }
	if on, was := price(cfg, 3, commander, stolen), price(off, 3, commander, stolen); on != was {
		t.Errorf("the bot's own commander under an opponent moved from %.2f to %.2f", was, on)
	}
}
