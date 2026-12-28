package protocol

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// team_view_test.go: the wire half of the team seam (ADR 0248 §6).

func twoHeadedGiantForView(t *testing.T) (*game.Game, []string) {
	t.Helper()
	g := game.NewGame()
	var ids []string
	for i := range 4 {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i+1), uuid.Nil)}
		for j := range 20 {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d", j+1), uuid.Nil))
		}
		p, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), deck)
		if err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
		ids = append(ids, p.ID.String())
	}
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		t.Fatal(err)
	}
	if err := g.Start(rand.New(rand.NewPCG(5, 6))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return g, ids
}

// CR 810.4, 805.4a: the teams, their shared totals and the active team
// are on every viewer's wire.
func TestTeamsAreOnTheWire(t *testing.T) {
	g, ids := twoHeadedGiantForView(t)
	v := ViewOfGameFor(g, ids[2])
	if len(v.Teams) != 2 || v.Teams[0].Life != 30 || len(v.Teams[1].Players) != 2 || v.Teams[1].Players[0] != ids[2] {
		t.Fatalf("teams %+v", v.Teams)
	}
	if v.Turn.ActiveTeam != 1 {
		t.Errorf("active_team %d, want 1", v.Turn.ActiveTeam)
	}
	for i, s := range v.Seats {
		if s.Team != i/2+1 || s.Life != 30 {
			t.Errorf("seat %d: team %d life %d", i, s.Team, s.Life)
		}
	}
	if !v.Settings.TwoHeadedGiant {
		t.Error("settings.two_headed_giant is off on the wire")
	}
	ffa := ViewOfGame(game.NewGame())
	if ffa.Teams != nil || ffa.Turn.ActiveTeam != 0 {
		t.Error("a table without teams carries team fields")
	}
}

// CR 810.5: teammates may review each other's hands; the other team may
// not.
func TestTeammateSeesTheHand(t *testing.T) {
	g, ids := twoHeadedGiantForView(t)
	known := func(viewer string, seat int) int {
		v := ViewOfGameFor(g, viewer)
		n := 0
		for _, c := range v.Seats[seat].Hand.Cards {
			if c.Name != "" {
				n++
			}
		}
		return n
	}
	if n := known(ids[1], 0); n == 0 {
		t.Error("seat 1 sees none of its teammate's hand")
	}
	if n := known(ids[2], 0); n != 0 {
		t.Errorf("seat 2 sees %d cards of an opponent's hand", n)
	}
}

// #9322, CR 805.4a: a step of a shared turn names both teammates in the
// log, and carries their seats, so a stored line can be read back.
func TestTheLogsTurnHeadingNamesBothTeammates(t *testing.T) {
	g := keptTwoHeadedGiant(t)
	var step *LogEvent
	v := ViewOfGameFor(g, g.Seats[3].ID.String())
	for i := range v.Log {
		if v.Log[i].Kind == LogStep {
			step = &v.Log[i]
		}
	}
	if step == nil {
		t.Fatal("no step line")
	}
	if want := "Turn 1 (round 1) — P1 & P2 · upkeep"; step.Text != want {
		t.Errorf("heading %q, want %q", step.Text, want)
	}
	if len(step.Seats) != 2 || step.Seats[0] != 0 || step.Seats[1] != 1 || step.Seat != 0 {
		t.Errorf("seat %d, seats %v, want 0 and [0 1]", step.Seat, step.Seats)
	}
	seats := []SeatNames{{Was: []string{"P1"}, Now: "P1"}, {Was: []string{"P2"}, Now: "Deleted player"}, {}, {}}
	got, ok := RenameSeatsInLogText(*step, *step, seats, func(string, int, int) bool { return false })
	if want := "Turn 1 (round 1) — P1 & Deleted player · upkeep"; !ok || got != want {
		t.Errorf("renamed %q, %v, want %q", got, ok, want)
	}
	if name, ok := SeatNameInLogText(*step, 4); ok {
		t.Errorf("a line with two names was read as %q", name)
	}
}

// An Emperor table has teams and separate turns (CR 809.4): its headings
// name the one player.
func TestAnEmperorTablesLogHeadingNamesOnePlayer(t *testing.T) {
	v := GameView{
		Seats: []PlayerView{{Name: "P1", Team: 1}, {Name: "P2", Team: 1}},
		Turn:  TurnView{ActiveSeat: 0},
	}
	out := finishLog([]LogEvent{{Kind: LogStep, Turn: 1, Round: 1, Step: "upkeep"}}, &v)
	if want := "Turn 1 (round 1) — P1 · upkeep"; out[0].Text != want || out[0].Seats != nil {
		t.Errorf("heading %q, seats %v, want %q and none", out[0].Text, out[0].Seats, want)
	}
}

// keptTwoHeadedGiant is twoHeadedGiantForView past the mulligans.
func keptTwoHeadedGiant(t *testing.T) *game.Game {
	t.Helper()
	g, _ := twoHeadedGiantForView(t)
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	return g
}

// #9322: attack_targets is the set of the teammate who is declaring, so it
// is priced for their creatures. Only P2 has one here.
func TestAttackTargetsAreTheDeclaringTeammates(t *testing.T) {
	prev := game.CatalogAttackTaxes
	t.Cleanup(func() { game.CatalogAttackTaxes = prev })
	game.CatalogAttackTaxes = func(key string) []game.AttackTax {
		if key != attackTaxLogOracle {
			return nil
		}
		return []game.AttackTax{{ManaCost: func(game.AttackTaxQuery) string { return "{2}" }}}
	}
	g := keptTwoHeadedGiant(t)
	p2, p3 := g.Seats[1].ID, g.Seats[2].ID
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Prison", TypeLine: "Enchantment",
			OracleID: attackTaxLogOracle, Owner: p3, Controller: p3})
		g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear",
			Power: 2, Toughness: 2, Owner: p2, Controller: p2})
		g.Turn.Step = game.StepDeclareAttackers
	})
	for holder, want := range []string{"", "{2}", "", ""} {
		g.WithWriteLock(func() { g.Turn.PriorityHolder = holder })
		rows := ViewOfGame(g).Turn.AttackTargets
		if len(rows) != 2 || rows[0].ID != p3.String() || rows[0].Tax != want {
			t.Errorf("seat %d holding priority: targets %+v, want both opponents and tax %q", holder, rows, want)
		}
	}
}

// #9322, CR 805.4a: the pass hint reads the turn as the team's.
func TestPassHintIsBothTeammates(t *testing.T) {
	g := keptTwoHeadedGiant(t)
	for viewer, want := range []string{PassHintEndsTurn, PassHintEndsTurn, PassHintYourTurnNext, PassHintYourTurnNext} {
		if got := hintAt(t, g, game.StepEnd, viewer, viewer); got != want {
			t.Errorf("seat %d: pass_hint = %q, want %q", viewer, got, want)
		}
	}
}

// #9438: the frame says when the team's one attack can't change any more.
func TestTeamAttackDeclaredIsOnTheWire(t *testing.T) {
	g := keptTwoHeadedGiant(t)
	ready := func(seat int) uuid.UUID {
		id := uuid.New()
		g.WithWriteLock(func() {
			g.Battlefield.PushTop(game.Card{InstanceID: id, Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2,
				Owner: g.Seats[seat].ID, Controller: g.Seats[seat].ID})
		})
		return id
	}
	mine, mates := ready(0), ready(1)
	for g.Turn.Step != game.StepDeclareAttackers {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	attack := func(id uuid.UUID) {
		if _, err := g.DeclareAttackers([]game.AttackDeclaration{{Attacker: id, Target: g.Seats[2].ID}}); err != nil {
			t.Fatal(err)
		}
	}
	want := func(when string, declared bool, holder int) {
		if v := ViewOfGame(g).Turn; v.TeamAttackDeclared != declared || v.PriorityHolder != holder {
			t.Errorf("%s: declared %v with seat %d, want %v with seat %d", when, v.TeamAttackDeclared, v.PriorityHolder, declared, holder)
		}
	}
	attack(mine)
	want("the first player attacks", false, 0)
	if err := g.PassPriority(); err != nil {
		t.Fatal(err)
	}
	want("and passes", false, 1)
	attack(mates)
	want("the teammate attacks", true, 0)
}
