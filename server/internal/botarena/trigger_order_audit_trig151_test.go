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
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"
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
// CMDCTRL_TRIG_AUDIT_TABLES replaces the precon tables with explicit
// lineups, decks comma-separated and tables separated by ';' (trig199's
// trigger-heavy tables are trig199AuditTables, so #10319 and #10321 can
// be measured again).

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
	// Board is an asked prompt's battlefield, each permanent as
	// "seat:name" (with "*" for a token), so a row can be rebuilt as a
	// position (trig204).
	Board []string `json:",omitempty"`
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
	if spec := os.Getenv("CMDCTRL_TRIG_AUDIT_TABLES"); spec != "" {
		tables = trigAuditTables(spec)
	}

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
		out = append(out, trigAuditRecord{Kind: "asked", Turn: v.Turn.Number, Step: v.Turn.Step, Seat: seatOf[c.Chooser], Why: c.TriggerOrderSuggestedWhy, Ask: c.TriggerOrderWhy, Amount: len(trigs), Triggers: trigs, Board: trigAuditBoard(v, seatOf)})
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

// trigAuditBoard is the view's battlefield as "seat:name" strings, a
// token marked "*".
func trigAuditBoard(v *protocol.GameView, seatOf map[string]int) []string {
	var b []string
	for _, c := range v.Battlefield.Cards {
		tok := ""
		if c.IsToken {
			tok = "*"
		}
		b = append(b, strconv.Itoa(seatOf[c.Controller])+":"+c.Name+tok)
	}
	return b
}

// trig199AuditTables are trig199's trigger-heavy tables (tokens,
// aristocrats, landfall, enters-the-battlefield value and Panharmonicon),
// as a CMDCTRL_TRIG_AUDIT_TABLES value. Its seed base was 199000.
const trig199AuditTables = "selesnya-tokens,jund-landfall,orzhov-aristocrats,m3c-creative-energy;" +
	"mono-black-aristocrats,otc-desert-bloom,m3c-tricky-terrain,dsc-death-toll;" +
	"blc-animated-army,lcc-veloci-ramp-tor,golgari-reanimator,blc-family-matters;" +
	"mkc-revenant-recon,lcc-blood-rites,blc-peace-offering,mardu-vampires"

// trigAuditTables reads CMDCTRL_TRIG_AUDIT_TABLES: "trig199" for
// trig199AuditTables, or explicit lineups.
func trigAuditTables(spec string) [][]string {
	if spec == "trig199" {
		spec = trig199AuditTables
	}
	var tables [][]string
	for _, line := range strings.Split(spec, ";") {
		var decks []string
		for _, d := range strings.Split(line, ",") {
			if d = strings.TrimSpace(d); d != "" {
				decks = append(decks, d)
			}
		}
		if len(decks) > 0 {
			tables = append(tables, decks)
		}
	}
	return tables
}

// The trig199 tables are four seats each, and every deck is one the
// arena knows.
func TestTrig199AuditTablesAreKnownDecks(t *testing.T) {
	tables := trigAuditTables("trig199")
	if len(tables) != 4 {
		t.Fatalf("%d tables, want 4", len(tables))
	}
	for i, tb := range tables {
		if len(tb) != 4 {
			t.Errorf("table %d has %d decks, want 4", i, len(tb))
		}
		for _, d := range tb {
			_, wide := wideDeck(d)
			_, precon := preconDeck(d)
			_, curated := decks.Lookup(d)
			if !wide && !precon && !curated {
				t.Errorf("table %d: %s is no deck the arena knows", i, d)
			}
		}
	}
}
