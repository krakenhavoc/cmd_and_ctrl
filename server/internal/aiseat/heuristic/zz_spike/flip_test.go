package zzspike

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/suite"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

type rec struct {
	Step  string       `json:"step"`
	Input aiseat.Input `json:"input"`
}

func kindOf(in aiseat.Input) string {
	for _, m := range in.Moves {
		if m.Kind == legal.KindAttack {
			return "attack"
		}
	}
	for _, m := range in.Moves {
		if m.Kind == legal.KindBlock {
			return "block"
		}
	}
	return in.View.Turn.Step
}

func pct(d []time.Duration, q float64) time.Duration {
	if len(d) == 0 {
		return 0
	}
	sort.Slice(d, func(i, j int) bool { return d[i] < d[j] })
	return d[int(q*float64(len(d)-1))]
}

func TestFlips(t *testing.T) {
	glob := os.Getenv("SPIKE_LOGS")
	if glob == "" {
		t.Skip()
	}
	on := heuristic.DefaultConfig()
	on.Lookahead = true
	on.LookaheadSurvival = true
	pOn, pOff := heuristic.NewWithConfig(on), heuristic.NewWithConfig(heuristic.DefaultConfig())
	files, _ := filepath.Glob(glob)
	n, flips, adj := map[string]int{}, map[string]int{}, map[string]int{}
	var lOn, lOff []time.Duration
	samples := 0
	for _, f := range files {
		fh, _ := os.Open(f)
		sc := bufio.NewScanner(fh)
		sc.Buffer(make([]byte, 64<<20), 64<<20)
		for sc.Scan() {
			var r rec
			if json.Unmarshal(sc.Bytes(), &r) != nil || len(r.Input.Moves) < 2 {
				continue
			}
			k := kindOf(r.Input)
			t0 := time.Now()
			dOff, _ := pOff.Decide(context.Background(), r.Input)
			lOff = append(lOff, time.Since(t0))
			t0 = time.Now()
			dOn, _ := pOn.Decide(context.Background(), r.Input)
			lOn = append(lOn, time.Since(t0))
			n[k]++
			if strings.Contains(dOn.Reason, "lookahead") {
				adj[k]++
			}
			if dOn.Index != dOff.Index {
				flips[k]++
				if samples < 40 && os.Getenv("SPIKE_SHOW") != "" {
					samples++
					lab := func(i int) string {
						if i >= 0 && i < len(r.Input.Moves) {
							return r.Input.Moves[i].Label
						}
						return "decline"
					}
					fmt.Printf("FLIP %s t%d: off=%q [%s]\n   on=%q [%s]\n", k, r.Input.View.Turn.Seq, lab(dOff.Index), dOff.Reason, lab(dOn.Index), dOn.Reason)
				}
			}
		}
		fh.Close()
	}
	keys := []string{}
	for k := range n {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("%-18s decisions %6d  lookahead-reason %5d  flips %5d\n", k, n[k], adj[k], flips[k])
	}
	fmt.Printf("latency off p50 %v p95 %v p99 %v max %v\n", pct(lOff, .5), pct(lOff, .95), pct(lOff, .99), pct(lOff, 1))
	fmt.Printf("latency on  p50 %v p95 %v p99 %v max %v\n", pct(lOn, .5), pct(lOn, .95), pct(lOn, .99), pct(lOn, 1))
	_ = suite.Load
}
