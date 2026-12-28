package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// team_each_loss_internal_test.go pins Config.TeamEachLoss and
// Config.TeamEachLossAtUs (#9573, team_each_loss.go). Seats 0 and 1 are
// team 1, seats 2 and 3 team 2, seen by seat 0.

type eachLossTable struct {
	us, them int
	// edit changes the view before the state is read off it.
	edit func(*protocol.GameView)
	off  bool
	bf   []protocol.CardView
}

func (tb eachLossTable) build(t *testing.T) (*Policy, *state) {
	t.Helper()
	v := protocol.GameView{State: "active", Turn: protocol.TurnView{Seq: 9, Number: 9, Step: "precombat_main"}}
	for i := range 4 {
		life := tb.us
		if i >= 2 {
			life = tb.them
		}
		v.Seats = append(v.Seats, protocol.PlayerView{ID: lossSeat(i).String(), Seat: i, Team: 1 + i/2, Life: life})
	}
	v.Battlefield = protocol.ZoneView{Kind: "battlefield", Count: len(tb.bf), Cards: tb.bf}
	if tb.edit != nil {
		tb.edit(&v)
	}
	c := DefaultConfig()
	c.TeamEachLoss, c.TeamEachLossAtUs = !tb.off, !tb.off
	p := NewWithConfig(c)
	return p, p.newState(aiseat.Input{View: v, Seat: lossSeat(0)})
}

func out(i int) func(*protocol.GameView) {
	return func(v *protocol.GameView) { v.Seats[i].Eliminated = true }
}

func seatCard(id string, seat int, rows ...protocol.PurposeView) protocol.CardView {
	return deathBody(id, lossSeat(seat), rows...)
}

var xDrain = protocol.CardView{InstanceID: "x", Name: "X drain", TypeLine: "Sorcery", ManaCost: "{X}{B}{B}",
	Purpose: &protocol.PurposeView{LoseLifeEachOpponentX: true}}

// Seed 9530030, turn 9: X=5 takes 10 from the team on 8. The team is one
// kill, and the damage past its life is worth nothing.
func TestAnXDrainTakesATeamsLifeOnceForEachPlayer(t *testing.T) {
	cfg := DefaultConfig()
	for _, tc := range []struct {
		name  string
		x     int
		tb    eachLossTable
		drain int
		kills int
	}{
		{"X=5 at 8", 5, eachLossTable{us: 30, them: 8}, 8, 1},
		{"X=4 at 8", 4, eachLossTable{us: 30, them: 8}, 8, 1},
		{"X=3 at 8", 3, eachLossTable{us: 30, them: 8}, 6, 0},
		{"X=9 at 8", 9, eachLossTable{us: 30, them: 8}, 8, 1},
		{"switch off, one kill a seat", 9, eachLossTable{us: 30, them: 8, off: true}, 16, 2},
		{"switch off", 5, eachLossTable{us: 30, them: 8, off: true}, 10, 0},
		{"one player out", 5, eachLossTable{us: 30, them: 8, edit: out(3)}, 5, 0},
		{"the other player out", 5, eachLossTable{us: 30, them: 8, edit: out(2)}, 5, 0},
		{"one player out, X=8", 8, eachLossTable{us: 30, them: 8, edit: out(3)}, 8, 1},
		{"one life total can't change", 5, eachLossTable{us: 30, them: 8, edit: func(v *protocol.GameView) { v.Seats[2].LifeTotalLocked = true }}, 5, 0},
		{"the team can't lose", 5, eachLossTable{us: 30, them: 8, edit: func(v *protocol.GameView) {
			v.Seats[2].CantLose, v.Seats[3].CantLose = []string{"life"}, []string{"life"}
		}}, 0, 0},
	} {
		p, st := tc.tb.build(t)
		card := xDrain
		got, _ := p.xDrainCastValue(st, &card, tc.x)
		want := cfg.DamageToOpponent*float64(tc.drain) + cfg.LethalBonus*float64(tc.kills)
		if d := got - want; d > 1e-9 || d < -1e-9 {
			t.Errorf("%s: priced %.2f, want %.2f (%d drained, %d kills)", tc.name, got, want, tc.drain, tc.kills)
		}
	}
}

// A kill line: the each-opponent part comes off the total for each player
// still in the game, and what is aimed at one of them comes off it once,
// whichever of them it is aimed at.
func TestAKillLineAddsAnAimedLossOnce(t *testing.T) {
	line := func(tb eachLossTable, each int, face map[int]int) (int, bool) {
		p, st := tb.build(t)
		k := &killPiece{card: &xDrain, eachOpp: each, face: map[string]int{}}
		for i, n := range face {
			k.face[lossSeat(i).String()] = n
		}
		plan, ok := p.lineKills(st, p.lethalBoardOf(st), []*killPiece{k}, nil)
		return plan.kills, ok
	}
	for _, tc := range []struct {
		name  string
		tb    eachLossTable
		each  int
		face  map[int]int
		kills int
	}{
		{"2 each and 4 at one", eachLossTable{us: 30, them: 8}, 2, map[int]int{3: 4}, 1},
		{"2 each and 4 at the other", eachLossTable{us: 30, them: 8}, 2, map[int]int{2: 4}, 1},
		{"2 each and 3 at one", eachLossTable{us: 30, them: 8}, 2, map[int]int{3: 3}, 0},
		{"2 each and 2 at both", eachLossTable{us: 30, them: 8}, 2, map[int]int{2: 2, 3: 2}, 1},
		{"8 at one alone", eachLossTable{us: 30, them: 8}, 0, map[int]int{3: 8}, 1},
		{"one player out: 2 each and 4", eachLossTable{us: 30, them: 8, edit: out(3)}, 2, map[int]int{2: 4}, 0},
		{"one player out: 2 each and 6", eachLossTable{us: 30, them: 8, edit: out(3)}, 2, map[int]int{2: 6}, 1},
		{"switch off", eachLossTable{us: 30, them: 8, off: true}, 2, map[int]int{3: 4}, 0},
	} {
		kills, ok := line(tc.tb, tc.each, tc.face)
		if kills != tc.kills || ok != (tc.kills > 0) {
			t.Errorf("%s: %d kills (%v), want %d", tc.name, kills, ok, tc.kills)
		}
	}
}

// "Each opponent loses N" beside "target opponent loses N", against a team
// whole and with one player out of the game: each death takes 1 from each
// player left and 1 from the total for the target.
func TestDeathDrainsAtATeam(t *testing.T) {
	each := protocol.PurposeView{DeathPayoff: true, LoseLifeEachOpponent: 1}
	target := protocol.PurposeView{DeathPayoff: true, Targets: &[]protocol.TargetPurposeView{{LifeLoss: 1}}}
	bf := []protocol.CardView{seatCard("each", 0, each), seatCard("target", 0, target), seatCard("fodder", 0)}
	dead := map[string]bool{"each": true, "target": true, "fodder": true}
	for _, tc := range []struct {
		name          string
		edit          func(*protocol.GameView)
		off           bool
		most, atSeat3 int
	}{
		{"both in", nil, false, 9, 9},
		{"seat 3 out", out(3), false, 6, 0},
		{"switch off", nil, true, 6, 6},
	} {
		// The bot's team is the lower: its own teammate is no target.
		p, st := eachLossTable{us: 5, them: 9, edit: tc.edit, off: tc.off, bf: bf}.build(t)
		_, most, kills := p.ownDeathDrainValue(st, dead)
		if want := map[bool]int{true: 1}[tc.most >= 9]; most != tc.most || kills != want {
			t.Errorf("%s: the deaths drain %d for %d kills, want %d for %d", tc.name, most, kills, tc.most, want)
		}
		if tc.atSeat3 > 0 && !tc.off {
			if got := st.deathDrainsOn(lossSeat(3).String(), st.me, dead, true); got != tc.atSeat3 {
				t.Errorf("%s: seat 3's total loses %d, want %d", tc.name, got, tc.atSeat3)
			}
		}
	}
}

// drainKills: the target drains finish the one total, once.
func TestDrainKillsCountsATeamOnce(t *testing.T) {
	_, st := eachLossTable{us: 30, them: 8}.build(t)
	if plan := st.drainKills(st.opps, noHit, 3, 2); plan.kills != 1 || plan.margin != 0 {
		t.Errorf("3 each and 2 targeted at 8 = %+v, want one kill and nothing over", plan)
	}
	if plan := st.drainKills(st.opps, noHit, 3, 1); plan.kills != 0 {
		t.Errorf("3 each and 1 targeted at 8 = %+v, want no kill", plan)
	}
	_, st = eachLossTable{us: 30, them: 8, edit: out(3)}.build(t)
	if plan := st.drainKills(st.opps, noHit, 3, 4); plan.kills != 0 {
		t.Errorf("one player out: 3 each and 4 targeted at 8 = %+v, want no kill", plan)
	}
}

// drainWin's count: four deaths at 2 a death empty a team on 8.
func TestDrainWinCountsATeamOnce(t *testing.T) {
	for _, tc := range []struct {
		edit   func(*protocol.GameView)
		off    bool
		deaths int
	}{{nil, false, 4}, {out(3), false, 0}, {nil, true, 0}} {
		_, st := eachLossTable{us: 30, them: 8, edit: tc.edit, off: tc.off}.build(t)
		seat := lossSeat(0).String()
		st.seat = &protocol.PlayerView{ID: seat, Library: protocol.ZoneView{Count: 50}}
		var bodies []winBody
		for i := range 4 {
			c := seatCard(string(rune('a'+i)), 0)
			b := winBody{drainBody: drainBody{id: c.InstanceID, creature: true}, card: &c, dies: true, move: i}
			bodies = append(bodies, b)
		}
		bodies = append(bodies, winBody{drainBody: drainBody{id: "payoff", rows: []drainRow{{each: 1}}}, card: &protocol.CardView{}, move: -1})
		if _, deaths, ok := st.playDrain(bodies, 0); deaths != tc.deaths || ok != (tc.deaths > 0) {
			t.Errorf("%+v: %d deaths (%v), want %d", tc, deaths, ok, tc.deaths)
		}
	}
}

// Each-opponent damage: 4 to each player of a team on 8 is one kill.
func TestGiftsAtATeamAreOneKill(t *testing.T) {
	gifts := map[string]*giftAmounts{lossSeat(2).String(): {damage: 4}, lossSeat(3).String(): {damage: 4}}
	kills := func(tb eachLossTable) bool {
		p, st := tb.build(t)
		return p.giftsValue(st, gifts, nil) > p.cfg.LethalBonus
	}
	if !kills(eachLossTable{us: 30, them: 8}) {
		t.Error("4 damage to each player of a team on 8 is no kill")
	}
	if kills(eachLossTable{us: 30, them: 9}) || kills(eachLossTable{us: 30, them: 8, off: true}) || kills(eachLossTable{us: 30, them: 8, edit: out(3)}) {
		t.Error("a kill where the total is not reached")
	}
}

// The other direction: what the opponents' items and deaths take from the
// bot's team.
func TestEachOpponentLossAtTheBotsTeam(t *testing.T) {
	spell := protocol.CardView{InstanceID: "s", Name: "X drain", TypeLine: "Sorcery",
		Purpose: &protocol.PurposeView{LoseLifeEachOpponentX: true, Targets: &[]protocol.TargetPurposeView{{LifeLoss: 3}}}}
	item := func(st *state, by int, x int, at ...int) int {
		card := spell
		st.stack[card.InstanceID] = &card
		it := protocol.StackItemView{Kind: "spell", Controller: lossSeat(by).String(), SourceCardID: card.InstanceID, XValue: x}
		for _, i := range at {
			it.Targets = append(it.Targets, protocol.TargetRefView{Kind: "player", ID: lossSeat(i).String()})
		}
		return st.itemLossAtMe(&it)
	}
	_, on := eachLossTable{us: 10, them: 30}.build(t)
	_, alone := eachLossTable{us: 10, them: 30, edit: out(1)}.build(t)
	_, off := eachLossTable{us: 10, them: 30, off: true}.build(t)
	for _, tc := range []struct {
		name string
		got  int
		want int
	}{
		{"X=4 from an opponent", item(on, 2, 4), 8},
		{"and 3 at the teammate", item(on, 2, 4, 1), 11},
		{"and 3 at the bot", item(on, 2, 4, 0), 11},
		{"the teammate's own X=4", item(on, 1, 4), 0},
		{"X=4, the teammate out", item(alone, 2, 4, 0), 7},
		{"switch off", item(off, 2, 4, 1), 4},
	} {
		if tc.got != tc.want {
			t.Errorf("%s takes %d, want %d", tc.name, tc.got, tc.want)
		}
	}

	each := protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, LoseLifeEachOpponent: 1}
	target := protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, Targets: &[]protocol.TargetPurposeView{{LifeLoss: 1}}}
	bf := []protocol.CardView{seatCard("theirs", 2, each, target), seatCard("mates", 1, each), seatCard("victim", 3)}
	dead := map[string]bool{"victim": true}
	for _, tc := range []struct {
		name string
		edit func(*protocol.GameView)
		off  bool
		want int
	}{{"both in", nil, false, 3}, {"the teammate out", out(1), false, 2}, {"switch off", nil, true, 2}} {
		// The other team is on less life: the drain still can't go there.
		_, st := eachLossTable{us: 20, them: 10, edit: tc.edit, off: tc.off, bf: bf}.build(t)
		if got := st.deathDrainsOn(st.me, "", dead, true); got != tc.want {
			t.Errorf("%s: a sweep's death costs %d, want %d", tc.name, got, tc.want)
		}
		if got := st.killDrainLoss(st.bf["victim"], true); got != tc.want {
			t.Errorf("%s: a kill's death costs %d, want %d", tc.name, got, tc.want)
		}
	}
}

// Each switch reads only its own side.
func TestTheTwoTeamLossSwitchesAreApart(t *testing.T) {
	_, st := eachLossTable{us: 10, them: 10}.build(t)
	st.teamEachLoss = false
	if a, b := st.eachLossOn(lossSeat(0).String(), false), st.eachLossOn(lossSeat(2).String(), false); a != 2 || b != 1 {
		t.Errorf("without TeamEachLoss: us %d, them %d, want 2 and 1", a, b)
	}
	st.teamEachLoss, st.teamEachLossAtUs = true, false
	if a, b := st.eachLossOn(lossSeat(0).String(), false), st.eachLossOn(lossSeat(2).String(), false); a != 1 || b != 2 {
		t.Errorf("without TeamEachLossAtUs: us %d, them %d, want 1 and 2", a, b)
	}
}

// Where life isn't shared nothing changes: a free-for-all, an Emperor table
// (teams on the wire, each player's own life) and an Archenemy table.
func TestTeamEachLossNeedsASharedLife(t *testing.T) {
	for name, edit := range map[string]func(*protocol.GameView){
		"free-for-all": func(v *protocol.GameView) {
			for i := range v.Seats {
				v.Seats[i].Team = 0
			}
		},
		"emperor": func(v *protocol.GameView) {
			for i := range v.Seats {
				v.Seats[i].RangeOfInfluence = 1
			}
		},
		"archenemy": func(v *protocol.GameView) {
			for i := range v.Seats {
				v.Seats[i].Team = 0
			}
			v.Archenemy = &protocol.ArchenemyView{Archenemy: lossSeat(3).String()}
		},
	} {
		p, st := eachLossTable{us: 8, them: 8, edit: edit}.build(t)
		if got := st.oneLifeEach(st.opps); len(got) != len(st.opps) || len(got) == 0 {
			t.Errorf("%s: %d life totals among %d opponents", name, len(got), len(st.opps))
		}
		for i := range 4 {
			if n := st.eachLossOn(lossSeat(i).String(), false); n != 1 {
				t.Errorf("%s: a loss comes off seat %d's life %d times", name, i, n)
			}
		}
		for i := range 4 {
			for j := range 4 {
				if a, b := lossSeat(i).String(), lossSeat(j).String(); i != j && st.sameLife(a, b) {
					t.Errorf("%s: seats %d and %d share a life", name, i, j)
				}
			}
		}
		offP, offSt := eachLossTable{us: 8, them: 8, edit: edit, off: true}.build(t)
		card := xDrain
		for x := 3; x < 10; x++ {
			on, _ := p.xDrainCastValue(st, &card, x)
			if was, _ := offP.xDrainCastValue(offSt, &card, x); on != was {
				t.Errorf("%s: X=%d priced %.2f, %.2f with the switches off", name, x, on, was)
			}
		}
	}
}
