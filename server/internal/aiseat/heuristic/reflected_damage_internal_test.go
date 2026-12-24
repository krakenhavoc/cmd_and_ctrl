package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6610: reflectedBound, blocker by blocker.
func TestReflectedBoundByBlocker(t *testing.T) {
	dino := func(id string, p, tough int, kw ...string) protocol.CardView {
		return protocol.CardView{InstanceID: id, Controller: "me", TypeLine: "Creature — Dinosaur", Power: p, Toughness: tough, Abilities: kw}
	}
	raptors := dino("r", 5, 5, "trample")
	raptors.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "reflect", Purpose: &protocol.PurposeView{ReflectsDamageOf: "dinosaur"}}}
	elf := protocol.CardView{InstanceID: "e", Controller: "me", TypeLine: "Creature — Elf", Power: 9, Toughness: 9}
	wall := func(p, tough int, kw ...string) protocol.CardView {
		return protocol.CardView{InstanceID: "w", Controller: "them", TypeLine: "Creature — Wall", Power: p, Toughness: tough, Abilities: kw}
	}
	for _, c := range []struct {
		name      string
		attackers []protocol.CardView
		blockers  []protocol.CardView
		keywords  []string
		noDamage  bool
		notMine   bool
		off       bool
		want      int
	}{
		{name: "unblocked", attackers: []protocol.CardView{raptors}, want: 5},
		{name: "a blocker as big saves nothing", attackers: []protocol.CardView{raptors}, blockers: []protocol.CardView{wall(7, 7)}, want: 5},
		{name: "a 0/3 saves 3 of a trampler", attackers: []protocol.CardView{raptors}, blockers: []protocol.CardView{wall(0, 3)}, want: 2},
		{name: "a 2/3 saves 1", attackers: []protocol.CardView{raptors}, blockers: []protocol.CardView{wall(2, 3)}, want: 4},
		{name: "a 2/3 stops all but 2 without trample", attackers: []protocol.CardView{raptors, dino("d", 5, 5)}, blockers: []protocol.CardView{wall(2, 3)}, want: 7},
		{name: "a first striker's Dinosaur is handed nothing back", attackers: []protocol.CardView{raptors, dino("d", 5, 5, "trample", "first strike")}, blockers: []protocol.CardView{wall(2, 3)}, want: 7},
		{name: "a first-striking blocker", attackers: []protocol.CardView{raptors}, blockers: []protocol.CardView{wall(2, 3, "first strike")}, want: 0},
		{name: "no Dinosaur's power", attackers: []protocol.CardView{elf}, want: 0},
		{name: "a hexproof player", attackers: []protocol.CardView{raptors}, keywords: []string{"hexproof"}, want: 0},
		{name: "a player no damage reaches", attackers: []protocol.CardView{raptors}, noDamage: true, want: 0},
		{name: "another player's Raptors", attackers: []protocol.CardView{raptors}, notMine: true, want: 0},
		{name: "switch off", attackers: []protocol.CardView{raptors}, off: true, want: 0},
	} {
		src := raptors
		if c.notMine {
			src.Controller = "them"
		}
		v := &protocol.GameView{Seats: []protocol.PlayerView{{ID: "me"}, {ID: "them", Keywords: c.keywords}},
			Battlefield: protocol.ZoneView{Cards: []protocol.CardView{src}}}
		st := &state{me: "me", myTurn: true, reflectedDamage: !c.off, view: v, evals: map[string]*SeatEval{"them": {ID: "them", Life: 20, NoDamage: c.noDamage}},
			bf: map[string]*protocol.CardView{"r": &v.Battlefield.Cards[0]}, stack: map[string]*protocol.CardView{}}
		ptrs := func(cs []protocol.CardView) (out []*protocol.CardView) {
			for i := range cs {
				out = append(out, &cs[i])
			}
			return out
		}
		if got := reflectedBound(st, "them", ptrs(c.attackers), ptrs(c.blockers)); got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
}

// #6610: what an opponent loses to draw punishers as it draws two.
func TestForcedDrawLoss(t *testing.T) {
	row := func(any, once bool) []protocol.AbilityRowView {
		return []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: "opponent_draw", DrawerLosesLife: 1, DrawerAnyPlayer: any, OncePerTurn: once}}}
	}
	for _, c := range []struct {
		name       string
		controller string
		any, once  bool
		library    int
		limit      *protocol.DrawLimitView
		noDamage   bool
		off        bool
		want       int
	}{
		{name: "its own Spiteful Visions", controller: "them", any: true, library: 40, want: 2},
		{name: "its own Underworld Dreams", controller: "them", library: 40, want: 0},
		{name: "the bot's Underworld Dreams", controller: "me", library: 40, want: 2},
		{name: "a third seat's", controller: "other", library: 40, want: 2},
		{name: "once each turn", controller: "me", once: true, library: 40, want: 1},
		{name: "one card left", controller: "me", library: 1, want: 1},
		{name: "one draw left this turn", controller: "me", library: 40, limit: &protocol.DrawLimitView{Max: 1, Left: 1}, want: 1},
		{name: "no draw left this turn", controller: "me", library: 40, limit: &protocol.DrawLimitView{Max: 1}, want: 0},
		{name: "damage prevented", controller: "me", library: 40, noDamage: true, want: 0},
		{name: "switch off", controller: "me", library: 40, off: true, want: 0},
	} {
		v := &protocol.GameView{Seats: []protocol.PlayerView{{ID: "me"}, {ID: "them", Library: protocol.ZoneView{Count: c.library}, DrawLimit: c.limit}},
			Battlefield: protocol.ZoneView{Cards: []protocol.CardView{{InstanceID: "p", Controller: c.controller, AbilityRows: row(c.any, c.once)}}}}
		st := &state{me: "me", view: v, evals: map[string]*SeatEval{"them": {ID: "them", Life: 20, NoDamage: c.noDamage}}}
		cfg := DefaultConfig()
		cfg.ForcedDrawKills = !c.off
		if got := NewWithConfig(cfg).forcedDrawLoss(st, "them", 2); got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
}

// #6610: the bot's own Spiteful Visions costs it a life for each card it
// draws, and is priced as no engine; its Underworld Dreams costs it none.
func TestOwnSpitefulVisionsPunishesTheBotsDraws(t *testing.T) {
	for _, any := range []bool{true, false} {
		pp := &protocol.PurposeView{Fires: "opponent_draw", DrawerLosesLife: 1, DrawerAnyPlayer: any}
		v := &protocol.GameView{Battlefield: protocol.ZoneView{Cards: []protocol.CardView{{InstanceID: "p", Controller: "me",
			AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: pp}}}}}}
		st := &state{me: "me", view: v, opps: []*SeatEval{{ID: "them", Life: 20}}}
		cfg := DefaultConfig()
		if got := st.drawPunish(cfg); (got == 1) != any {
			t.Errorf("any player %v: a draw costs the bot %d", any, got)
		}
		if got := st.firingRowYield(cfg, &v.Battlefield.Cards[0], pp); (got == 0) != any {
			t.Errorf("any player %v: yield %v", any, got)
		}
	}
}
