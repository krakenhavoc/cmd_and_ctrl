package botarena

import (
	"context"
	"encoding/json"
	"fmt"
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

// prompt_audit_test.go — the trigger-prompt audit of #6720, kept so it
// can be rerun (docs/bot-measurements/6720-trigger-prompts-a-player-sees.md).
// Four heuristic seats play on the curated, wide and first three precon
// tables, and every prompt a seat owed is written once (by game and
// choice id) to a JSONL file, with what a human in that seat would have
// been offered: the legal targets of a pick, the moves answering the
// prompt, a trigger order's triggers with their printed text and the
// order the view suggests. Off unless CMDCTRL_PROMPT_AUDIT_OUT names the
// file; it needs CMDCTRL_SCRYFALL_DUMP. CMDCTRL_PROMPT_AUDIT_GAMES is the
// games per table (default 40, so 320 games).

var auditSeedBase = 12000

// auditPrompt is one prompt a seat owed.
type auditPrompt struct {
	Table, Game int
	Seed        uint64
	Turn        int
	Kind        string
	Reason      string
	// Moves is how many of the seat's offered moves answer the prompt.
	Moves int
	// Targets, TargetMin and TargetMax are a pick_target's legal set.
	Targets              int
	TargetMin, TargetMax int
	// StandingAnswer is set on a "you may" a player can answer for
	// good (ADR 0127).
	StandingAnswer bool
	Life           int
	// Triggers is a trigger_order's batch in the order it would
	// resolve unasked, and Suggested the view's pre-sort as indices.
	Triggers  []auditTrigger `json:",omitempty"`
	Suggested []int          `json:",omitempty"`
	Why       string         `json:",omitempty"`
	AskWhy    string         `json:",omitempty"`
	Source    string         `json:",omitempty"`
}

type auditTrigger struct {
	Label, Text string
}

func TestPromptAudit(t *testing.T) {
	out, dump := os.Getenv("CMDCTRL_PROMPT_AUDIT_OUT"), os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if out == "" || dump == "" {
		t.Skip("the #6720 prompt audit: set CMDCTRL_PROMPT_AUDIT_OUT and CMDCTRL_SCRYFALL_DUMP to run it")
	}
	perTable := 40
	if n, err := strconv.Atoi(os.Getenv("CMDCTRL_PROMPT_AUDIT_GAMES")); err == nil && n > 0 {
		perTable = n
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(dump); err != nil {
		t.Fatal(err)
	}
	// The views carry printed text, as the live server's do (#6752).
	oracletext.SetSource(oracletext.FromIndex(idx))
	t.Cleanup(func() { oracletext.SetSource(nil) })
	tables := append(append(append([][]string{}, DefaultStrengthTables...), WideStrengthTables...), PreconStrengthTables[:3]...)
	if os.Getenv("CMDCTRL_PROMPT_AUDIT_PRECON") != "" {
		tables = PreconStrengthTables
	}
	if n, err := strconv.Atoi(os.Getenv("CMDCTRL_PROMPT_AUDIT_SEED")); err == nil {
		auditSeedBase = n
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
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				seed := uint64(auditSeedBase + 100*j.table + j.game)
				var seenMu sync.Mutex
				seen := map[string]bool{}
				obs := aiseat.ObserverFunc(func(ev aiseat.DecisionEvent) {
					for _, p := range owedPrompts(ev, seen, &seenMu) {
						p.Table, p.Game, p.Seed = j.table, j.game, seed
						mu.Lock()
						_ = enc.Encode(p)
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

// owedPrompts is each prompt in the window's view that the deciding seat
// owes and has not been recorded yet.
func owedPrompts(ev aiseat.DecisionEvent, seen map[string]bool, mu *sync.Mutex) []auditPrompt {
	v := &ev.Input.View
	var out []auditPrompt
	for _, c := range v.PendingChoices {
		if c.Chooser != ev.Seat.String() {
			continue
		}
		moves := 0
		for _, m := range ev.Input.Moves {
			var p struct {
				ChoiceID string `json:"choice_id"`
			}
			if json.Unmarshal(m.Params, &p) == nil && p.ChoiceID == c.ID {
				moves++
			}
		}
		if moves == 0 {
			continue
		}
		key := fmt.Sprint(ev.Game, c.ID)
		mu.Lock()
		dup := seen[key]
		seen[key] = true
		mu.Unlock()
		if dup {
			continue
		}
		p := auditPrompt{Source: c.Source, Turn: v.Turn.Number, Kind: c.Kind, Reason: c.Reason, Moves: moves, StandingAnswer: c.AutoAnswerKey != ""}
		if c.PickTarget != nil {
			p.Targets = len(c.PickTarget.Players) + len(c.PickTarget.Cards)
			p.TargetMin, p.TargetMax = c.PickTarget.Min, c.PickTarget.Max
		}
		for _, s := range v.Seats {
			if s.ID == c.Chooser {
				p.Life = s.Life
			}
		}
		if c.Kind == "trigger_order" {
			p.Triggers, p.Suggested = auditBatch(v, c)
			p.Why = c.TriggerOrderSuggestedWhy
			p.AskWhy = c.TriggerOrderWhy
		}
		out = append(out, p)
	}
	return out
}

// auditBatch is a trigger_order prompt's triggers in the order they
// would resolve unasked (the last collected first) and the view's
// suggested order as indices into them.
func auditBatch(v *protocol.GameView, c protocol.PendingChoiceView) ([]auditTrigger, []int) {
	n := len(c.TriggerOptions)
	trigs := make([]auditTrigger, n)
	at := make(map[string]int, n)
	for i := 0; i < n; i++ {
		o := c.TriggerOptions[n-1-i]
		trigs[i] = auditTrigger{Label: o.Label}
		for _, it := range v.PendingTriggers {
			if it.ID == o.ID {
				trigs[i] = auditTrigger{Label: it.Label, Text: it.AbilityText}
			}
		}
		at[o.ID] = i
	}
	suggested := make([]int, 0, len(c.TriggerOrderSuggested))
	for _, id := range c.TriggerOrderSuggested {
		suggested = append(suggested, at[id])
	}
	return trigs, suggested
}
