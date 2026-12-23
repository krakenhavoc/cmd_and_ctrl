package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// race_trades_test.go pins #7544 (Config.RaceDefenderTrades): the race's
// model of a defender trades a cheap killer for an attacker worth more,
// as decideBlock's own "trade" does.

// TestBlockToSurviveTradesACheapKiller: otc 7610000 A, round 7. Olivia,
// Opulent Outlaw (5/5 flying, lifelink, the bot's commander) attacked a
// seat on 22 with an untapped Tower Winder (1/1 reach, deathtouch) and a
// Perennial Behemoth (2/7, no reach). The attrition line read the swing
// as "0 of mine for 0 of theirs"; the Winder blocked and Olivia died.
func TestBlockToSurviveTradesACheapKiller(t *testing.T) {
	st := &state{view: &protocol.GameView{}, w: DefaultWeights()}
	olivia := named(body(5, 5, "flying", "lifelink"), "olivia")
	olivia.IsCommander = true
	winder := named(body(1, 1, "reach", "deathtouch"), "winder")
	behemoth := named(body(2, 7), "behemoth")
	def := &SeatEval{ID: "def", Life: 22}

	p := New()
	d := p.blockToSurvive(st, def, []*protocol.CardView{olivia}, []*protocol.CardView{winder, behemoth})
	if got := d.blockedBy["olivia"]; len(got) != 1 || got[0] != winder {
		t.Fatalf("Olivia blocked by %v; want the Tower Winder", got)
	}
	if d.through != 0 || !d.deadDef["winder"] || d.survives(st, "def", olivia) {
		t.Errorf("through %d, dead %v, Olivia survives %v; want 0 through, the Winder and Olivia dead", d.through, d.deadDef, d.survives(st, "def", olivia))
	}

	cfg := DefaultConfig()
	cfg.RaceDefenderTrades = false
	d = NewWithConfig(cfg).blockToSurvive(st, def, []*protocol.CardView{olivia}, []*protocol.CardView{winder, behemoth})
	if d.through != 5 || d.blockedMine["olivia"] {
		t.Errorf("switch off: through %d, blocked %v; want the old model's 5 unblocked", d.through, d.blockedMine)
	}
}

// TestBlockToSurviveTradesOnlyADeathtoucherForTheCommander: the
// trade is a deathtoucher's in front of my commander. A 2/2 token in
// front of a 2/2 commander, or a deathtoucher in front of an ordinary
// creature, is left to the race's other answers, as before.
func TestBlockToSurviveTradesOnlyADeathtoucherForTheCommander(t *testing.T) {
	st := &state{view: &protocol.GameView{}, w: DefaultWeights()}
	def := &SeatEval{ID: "def", Life: 30}
	p := New()

	kaust := named(body(2, 2), "kaust")
	kaust.IsCommander = true
	detective := named(body(2, 2), "detective")
	detective.IsToken = true
	if d := p.blockToSurvive(st, def, []*protocol.CardView{kaust}, []*protocol.CardView{detective}); d.blockedMine["kaust"] {
		t.Errorf("a 2/2 token trades with the 2/2 commander: %v", d.blockedBy)
	}
	rats := named(body(1, 1, "deathtouch"), "rats")
	if d := p.blockToSurvive(st, def, []*protocol.CardView{kaust}, []*protocol.CardView{rats}); !d.blockedMine["kaust"] || !d.deadDef["rats"] {
		t.Errorf("the deathtoucher does not trade with the commander: blocked %v, dead %v", d.blockedMine, d.deadDef)
	}
	groff := named(body(5, 4), "groff")
	if d := p.blockToSurvive(st, def, []*protocol.CardView{groff}, []*protocol.CardView{rats}); d.blockedMine["groff"] {
		t.Error("the deathtoucher trades with an ordinary creature")
	}
}

// TestCommanderTradedDown pins #7544's Config.AttritionKeepsCommander:
// an exchange that kills my commander, cast again or not, is refused
// when the defender loses less than it.
func TestCommanderTradedDown(t *testing.T) {
	const me, def = "me", "def"
	olivia := protocol.CardView{InstanceID: "olivia", Owner: me, Controller: me, TypeLine: "Legendary Creature — Vampire Assassin",
		Power: 5, Toughness: 5, Abilities: []string{"flying", "lifelink"}, IsCommander: true}
	winder := protocol.CardView{InstanceID: "winder", Owner: def, Controller: def, TypeLine: "Creature — Snake",
		Power: 1, Toughness: 1, Abilities: []string{"reach", "deathtouch"}}
	wurm := protocol.CardView{InstanceID: "wurm", Owner: def, Controller: def, TypeLine: "Creature — Wurm", Power: 7, Toughness: 7, Abilities: []string{"trample"}}
	view := &protocol.GameView{Seats: []protocol.PlayerView{{ID: me}, {ID: def}}}
	view.Battlefield.Cards = []protocol.CardView{olivia, winder, wurm}
	st := &state{w: DefaultWeights(), me: me, view: view, myEval: &SeatEval{ID: me, Life: 32}}
	d := &SeatEval{ID: def, Life: 22}
	set := func(ids ...string) map[string]bool {
		m := map[string]bool{}
		for _, id := range ids {
			m[id] = true
		}
		return m
	}
	for _, tc := range []struct {
		name string
		o    outcome
		want bool
	}{
		{"Olivia cast again for the Tower Winder", outcome{mineDead: set("olivia"), mineBack: set("olivia"), theirLost: set("winder")}, true},
		{"Olivia for nothing", outcome{mineDead: set("olivia"), theirLost: set()}, true},
		{"Olivia for the 7/7", outcome{mineDead: set("olivia"), mineBack: set("olivia"), theirLost: set("wurm")}, false},
		{"no commander of mine dies", outcome{mineDead: set(), theirLost: set("winder")}, false},
	} {
		if got := st.commanderTradedDown(d, tc.o); got != tc.want {
			t.Errorf("%s: commanderTradedDown = %v, want %v", tc.name, got, tc.want)
		}
	}
}
