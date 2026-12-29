package botarena

import (
	"context"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_order_audit_teams_test.go — the trig155 trigger-order audit at
// team tables. Like trig151's free-for-all audit it writes every
// trigger-order prompt a seat was asked and every batch the game ordered
// itself (a public "triggers_ordered" log line, #6697), with each
// trigger's controller and team, so a reader can check CR 805.7 (a
// Two-Headed Giant team orders its players' triggers together, asked of
// one player) and the plain CR 101.4 / 603.3b drain an Emperor table
// keeps (CR 809.4, ADR 0250). Four heuristic seats play each precon
// table as Two-Headed Giant, and six play an Emperor table made of one
// precon table and the next table's first two decks, lockstep and
// rotated by team. Off unless CMDCTRL_TEAM_TRIG_AUDIT_OUT names a JSONL
// file; it needs CMDCTRL_SCRYFALL_DUMP. CMDCTRL_TEAM_TRIG_AUDIT_GAMES is
// the games per table and format (default 2), CMDCTRL_TEAM_TRIG_AUDIT_SEED
// the seed base, CMDCTRL_TEAM_TRIG_AUDIT_FORMAT one format (2hg or
// emperor).

// teamTrigAuditRecord is one asked prompt ("asked") or one batch the game
// ordered itself ("auto") at a team table.
type teamTrigAuditRecord struct {
	Kind        string // "asked" or "auto"
	Format      string // "2hg" or "emperor"
	Table, Game int
	Seed        uint64
	Turn        int
	Step        string `json:",omitempty"`
	Active      int
	Seat        int
	Team        int
	Call        string `json:",omitempty"`
	Why         string `json:",omitempty"`
	Ask         string `json:",omitempty"`
	Amount      int    `json:",omitempty"`
	// Triggers is the batch top first (the order it resolves in).
	Triggers []teamAuditTrigger `json:",omitempty"`
	Found    int                `json:",omitempty"`
}

type teamAuditTrigger struct {
	Label, Text string
	Seat, Team  int
}

func TestTriggerOrderAuditTeams(t *testing.T) {
	out, dump := os.Getenv("CMDCTRL_TEAM_TRIG_AUDIT_OUT"), os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if out == "" || dump == "" {
		t.Skip("the trig155 team trigger-order audit: set CMDCTRL_TEAM_TRIG_AUDIT_OUT and CMDCTRL_SCRYFALL_DUMP to run it")
	}
	perTable := 2
	if n, err := strconv.Atoi(os.Getenv("CMDCTRL_TEAM_TRIG_AUDIT_GAMES")); err == nil && n > 0 {
		perTable = n
	}
	base := uint64(155000)
	if n, err := strconv.ParseUint(os.Getenv("CMDCTRL_TEAM_TRIG_AUDIT_SEED"), 10, 64); err == nil {
		base = n
	}
	formats := []string{"2hg", "emperor"}
	if f := os.Getenv("CMDCTRL_TEAM_TRIG_AUDIT_FORMAT"); f != "" {
		formats = []string{f}
	}
	// CMDCTRL_TEAM_TRIG_AUDIT_TABLES keeps the run to some precon
	// tables, by index ("3" or "0,2").
	only := map[int]bool{}
	for _, f := range strings.Split(os.Getenv("CMDCTRL_TEAM_TRIG_AUDIT_TABLES"), ",") {
		if n, err := strconv.Atoi(strings.TrimSpace(f)); err == nil {
			only[n] = true
		}
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(dump); err != nil {
		t.Fatal(err)
	}
	oracletext.SetSource(oracletext.FromIndex(idx))
	t.Cleanup(func() { oracletext.SetSource(nil) })
	tables := PreconStrengthTables

	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var mu sync.Mutex
	enc := json.NewEncoder(f)

	type job struct {
		format      string
		table, game int
	}
	jobs := make(chan job)
	var wg sync.WaitGroup
	for w := 0; w < 3; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				seed := base + uint64(100*j.table+j.game)
				decks := tables[j.table]
				if j.format == "emperor" {
					seed += 50
					next := tables[(j.table+1)%len(tables)]
					decks = append(append([]string{}, decks...), next[0], next[1])
				}
				st := &teamTrigAuditState{stackSeen: map[string]bool{}, asked: map[string]bool{}}
				obs := aiseat.ObserverFunc(func(ev aiseat.DecisionEvent) {
					for _, r := range st.observe(ev) {
						r.Format, r.Table, r.Game, r.Seed = j.format, j.table, j.game, seed
						mu.Lock()
						_ = enc.Encode(r)
						mu.Unlock()
					}
				})
				seats := make([]SeatSpec, len(decks))
				for i, d := range decks {
					seats[i] = SeatSpec{Tier: tiers.Heuristic, Deck: d}
				}
				cfg := Config{Seats: seats, Games: 1, Lockstep: true, Index: idx}
				var order []int
				if j.format == "emperor" {
					cfg.Emperor = true
					order = EmperorTeamOrder(j.game, true)
				} else {
					cfg.TwoHeadedGiant = true
					order = TeamOrder(j.game, true)
				}
				st.seats = len(decks)
				cfg.Runner.BlockGrace = -1
				cfg.Runner.Observer = obs
				res, err := Play(context.Background(), cfg, seed, order)
				if err != nil {
					t.Errorf("%s table %d seed %d: %v", j.format, j.table, seed, err)
					continue
				}
				t.Logf("%s table %d seed %d: %s after %d turns", j.format, j.table, seed, res.State, res.Turns)
			}
		}()
	}
	for g := 0; g < perTable; g++ {
		for _, fm := range formats {
			for ti := range tables {
				if len(only) > 0 && !only[ti] {
					continue
				}
				jobs <- job{fm, ti, g}
			}
		}
	}
	close(jobs)
	wg.Wait()
}

// teamTrigAuditState is one game's memory, as trig151's audit keeps it,
// with the table size so each seat's team can be named.
type teamTrigAuditState struct {
	mu        sync.Mutex
	seats     int
	logSeq    uint64
	stackSeen map[string]bool
	asked     map[string]bool
	waiting   []*teamTrigAuditRecord
}

func (s *teamTrigAuditState) observe(ev aiseat.DecisionEvent) []teamTrigAuditRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := &ev.Input.View
	var out []teamTrigAuditRecord
	seatOf := map[string]int{}
	teamOf := map[string]int{}
	for i, p := range v.Seats {
		seatOf[p.ID] = i
		teamOf[p.ID] = p.Team
	}
	trig := func(it protocol.StackItemView) teamAuditTrigger {
		return teamAuditTrigger{Label: it.Label, Text: it.AbilityText, Seat: seatOf[it.Controller], Team: teamOf[it.Controller]}
	}
	active := v.Turn.ActiveSeat
	for _, c := range v.PendingChoices {
		if c.Kind != "trigger_order" || s.asked[c.ID] {
			continue
		}
		s.asked[c.ID] = true
		n := len(c.TriggerOptions)
		var trigs []teamAuditTrigger
		for i := n - 1; i >= 0; i-- {
			o := c.TriggerOptions[i]
			tr := teamAuditTrigger{Label: o.Label, Seat: -1}
			for _, it := range v.PendingTriggers {
				if it.ID == o.ID {
					tr = trig(it)
				}
			}
			trigs = append(trigs, tr)
		}
		out = append(out, teamTrigAuditRecord{Kind: "asked", Turn: v.Turn.Number, Step: v.Turn.Step, Active: active, Seat: seatOf[c.Chooser], Team: teamOf[c.Chooser], Why: c.TriggerOrderSuggestedWhy, Ask: c.TriggerOrderWhy, Amount: n, Triggers: trigs})
	}
	for _, e := range v.Log {
		if e.Seq <= s.logSeq {
			continue
		}
		s.logSeq = e.Seq
		if e.Kind == protocol.LogTriggersOrdered {
			team := 0
			if e.Seat >= 0 && e.Seat < len(v.Seats) {
				team = v.Seats[e.Seat].Team
			}
			s.waiting = append(s.waiting, &teamTrigAuditRecord{Kind: "auto", Turn: e.Turn, Step: e.Step, Active: active, Seat: e.Seat, Team: team, Call: e.Call, Amount: e.Amount})
		}
	}
	fresh := map[int][]protocol.StackItemView{}
	for _, it := range v.StackItems {
		if s.stackSeen[it.ID] || it.Kind != "triggered" {
			continue
		}
		s.stackSeen[it.ID] = true
		fresh[seatOf[it.Controller]] = append(fresh[seatOf[it.Controller]], it)
	}
	var keep []*teamTrigAuditRecord
	for _, w := range s.waiting {
		items := fresh[w.Seat]
		if len(items) == 0 {
			keep = append(keep, w)
			continue
		}
		for i := len(items) - 1; i >= 0; i-- {
			w.Triggers = append(w.Triggers, trig(items[i]))
		}
		w.Found = len(items)
		w.Turn = v.Turn.Number
		delete(fresh, w.Seat)
		out = append(out, *w)
	}
	s.waiting = keep
	return out
}
