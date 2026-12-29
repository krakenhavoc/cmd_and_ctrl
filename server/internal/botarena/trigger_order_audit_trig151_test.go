package botarena

import (
	"context"
	"encoding/json"
	"os"
	"strconv"
	"sync"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_order_audit_trig151_test.go — the trig151 trigger-order audit.
// TestPromptAudit (#6720) sees only the trigger-order prompts a seat was
// asked. This one also writes each batch the game ordered itself: every
// public "triggers_ordered" log line (#6697), with the triggers it
// placed, read off the stack in the first view that shows them. Four
// heuristic seats play the precon tables, lockstep and rotated. Off
// unless CMDCTRL_TRIG_AUDIT_OUT names a JSONL file; it needs
// CMDCTRL_SCRYFALL_DUMP. CMDCTRL_TRIG_AUDIT_GAMES is the games per table
// (default 5, so 30 games), CMDCTRL_TRIG_AUDIT_SEED the seed base.

// trigAuditRecord is one asked prompt ("asked") or one batch the game
// ordered itself ("auto").
type trigAuditRecord struct {
	Kind        string // "asked" or "auto"
	Table, Game int
	Seed        uint64
	Turn        int
	Step        string `json:",omitempty"`
	Seat        int
	// Call is an auto batch's reason (independent / never); Why an asked
	// prompt's sentence.
	Call     string         `json:",omitempty"`
	Why      string         `json:",omitempty"`
	Ask      string         `json:",omitempty"`
	Amount   int            `json:",omitempty"`
	Triggers []auditTrigger `json:",omitempty"`
	// Found is how many of an auto batch's Amount triggers the stack
	// showed as new items of that seat.
	Found int `json:",omitempty"`
}

func TestTriggerOrderAuditTrig151(t *testing.T) {
	out, dump := os.Getenv("CMDCTRL_TRIG_AUDIT_OUT"), os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if out == "" || dump == "" {
		t.Skip("the trig151 trigger-order audit: set CMDCTRL_TRIG_AUDIT_OUT and CMDCTRL_SCRYFALL_DUMP to run it")
	}
	perTable := 5
	if n, err := strconv.Atoi(os.Getenv("CMDCTRL_TRIG_AUDIT_GAMES")); err == nil && n > 0 {
		perTable = n
	}
	base := uint64(151000)
	if n, err := strconv.ParseUint(os.Getenv("CMDCTRL_TRIG_AUDIT_SEED"), 10, 64); err == nil {
		base = n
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

	type job struct{ table, game int }
	jobs := make(chan job)
	var wg sync.WaitGroup
	for w := 0; w < 3; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				seed := base + uint64(100*j.table+j.game)
				st := newTrigAuditState()
				obs := aiseat.ObserverFunc(func(ev aiseat.DecisionEvent) {
					for _, r := range st.observe(ev) {
						r.Table, r.Game, r.Seed = j.table, j.game, seed
						mu.Lock()
						_ = enc.Encode(r)
						mu.Unlock()
					}
				})
				seats := make([]SeatSpec, len(tables[j.table]))
				for i, d := range tables[j.table] {
					seats[i] = SeatSpec{Tier: tiers.Heuristic, Deck: d}
				}
				cfg := Config{Seats: seats, Games: 1, Lockstep: true, Index: idx}
				cfg.Runner.BlockGrace = -1
				cfg.Runner.Observer = obs
				res, err := Play(context.Background(), cfg, seed, Order(len(seats), j.game, true))
				if err != nil {
					t.Errorf("table %d seed %d: %v", j.table, seed, err)
					continue
				}
				t.Logf("table %d seed %d: %s after %d turns", j.table, seed, res.State, res.Turns)
			}
		}()
	}
	for g := 0; g < perTable; g++ {
		for ti := range tables {
			jobs <- job{ti, g}
		}
	}
	close(jobs)
	wg.Wait()
}

// trigAuditState is one game's memory: the log lines and stack items
// already read, the prompts already written, and the auto batches whose
// triggers have not shown on the stack yet.
type trigAuditState struct {
	mu        sync.Mutex
	logSeq    uint64
	stackSeen map[string]bool
	asked     map[string]bool
	waiting   []*trigAuditRecord
}

func newTrigAuditState() *trigAuditState {
	return &trigAuditState{stackSeen: map[string]bool{}, asked: map[string]bool{}}
}

func (s *trigAuditState) observe(ev aiseat.DecisionEvent) []trigAuditRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := &ev.Input.View
	var out []trigAuditRecord
	seatOf := map[string]int{}
	for i, p := range v.Seats {
		seatOf[p.ID] = i
	}
	// Asked prompts: every trigger_order choice in the view, once.
	for _, c := range v.PendingChoices {
		if c.Kind != "trigger_order" || s.asked[c.ID] {
			continue
		}
		s.asked[c.ID] = true
		trigs, _ := auditBatch(v, c)
		out = append(out, trigAuditRecord{Kind: "asked", Turn: v.Turn.Number, Step: v.Turn.Step, Seat: seatOf[c.Chooser], Why: c.TriggerOrderSuggestedWhy, Ask: c.TriggerOrderWhy, Amount: len(trigs), Triggers: trigs})
	}
	// New triggers_ordered lines start a wait for their items.
	for _, e := range v.Log {
		if e.Seq <= s.logSeq {
			continue
		}
		s.logSeq = e.Seq
		if e.Kind == protocol.LogTriggersOrdered {
			s.waiting = append(s.waiting, &trigAuditRecord{Kind: "auto", Turn: e.Turn, Step: e.Step, Seat: e.Seat, Call: e.Call, Amount: e.Amount})
		}
	}
	// The stack items this view shows for the first time, by seat,
	// bottom first.
	fresh := map[int][]protocol.StackItemView{}
	for _, it := range v.StackItems {
		// Only a triggered ability is a drain's item.
		if s.stackSeen[it.ID] || it.Kind != "triggered" {
			continue
		}
		s.stackSeen[it.ID] = true
		fresh[seatOf[it.Controller]] = append(fresh[seatOf[it.Controller]], it)
	}
	var keep []*trigAuditRecord
	for _, w := range s.waiting {
		items := fresh[w.Seat]
		if len(items) == 0 {
			keep = append(keep, w)
			continue
		}
		// Top first: the order they resolve in.
		for i := len(items) - 1; i >= 0; i-- {
			w.Triggers = append(w.Triggers, auditTrigger{Label: items[i].Label, Text: items[i].AbilityText})
		}
		w.Found = len(items)
		// The turn as the asked records count it.
		w.Turn = v.Turn.Number
		delete(fresh, w.Seat)
		out = append(out, *w)
	}
	s.waiting = keep
	return out
}
