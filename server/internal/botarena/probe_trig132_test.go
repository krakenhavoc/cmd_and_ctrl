package botarena

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// probe_trig132_test.go — local trigger-order outcome probe (not for commit).
// At every trigger_order prompt of an arena game it clones the game, plays
// each order of the batch (at most 4 items) to the point the stack is back
// where it was, and compares the boards.

type probeRec struct {
	Table, Game int
	Seed        uint64
	Turn        int
	Reason, Why string
	Items       []string
	Orders      int
	Outcomes    int
	Stuck       int
}

func TestTrig132Probe(t *testing.T) {
	out, dump := os.Getenv("TRIG132_OUT"), os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if out == "" || dump == "" {
		t.Skip("local probe")
	}
	perTable := 4
	if n, err := strconv.Atoi(os.Getenv("TRIG132_GAMES")); err == nil && n > 0 {
		perTable = n
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(dump); err != nil {
		t.Fatal(err)
	}
	oracletext.SetSource(oracletext.FromIndex(idx))
	t.Cleanup(func() { oracletext.SetSource(nil) })
	tables := [][]string{
		{"mono-black-aristocrats", "orzhov-aristocrats", "mardu-vampires", "golgari-reanimator"},
		{"selesnya-tokens", "jund-landfall", "gruul-counters", "izzet-spellslinger"},
		{"dsc-endless-punishment", "dsc-miracle-worker", "dsc-death-toll", "dsc-jump-scare"},
		{"blc-animated-army", "blc-family-matters", "blc-peace-offering", "blc-squirreled-away"},
		{"lcc-blood-rites", "lcc-explorers-of-the-deep", "lcc-ahoy-mateys", "lcc-veloci-ramp-tor"},
		{"m3c-tricky-terrain", "m3c-graveyard-overdrive", "m3c-eldrazi-incursion", "m3c-creative-energy"},
		{"mkc-blame-game", "mkc-deep-clue-sea", "mkc-revenant-recon", "mkc-deadly-disguise"},
		{"otc-most-wanted", "otc-desert-bloom", "otc-grand-larceny", "otc-quick-draw"},
	}
	if s := os.Getenv("TRIG132_TABLES"); s != "" {
		var keep [][]string
		for _, p := range strings.Split(s, ",") {
			i, _ := strconv.Atoi(p)
			keep = append(keep, tables[i])
		}
		tables = keep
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
	workers := 4
	if n, err := strconv.Atoi(os.Getenv("TRIG132_WORKERS")); err == nil && n > 0 {
		workers = n
	}
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				seed := uint64(13200 + 100*j.table + j.game)
				seen := map[uuid.UUID]bool{}
				probe := func(g *game.Game) {
					for _, rec := range probeGame(g, seen) {
						rec.Table, rec.Game, rec.Seed = j.table, j.game, seed
						mu.Lock()
						_ = enc.Encode(rec)
						mu.Unlock()
					}
				}
				seats := make([]SeatSpec, len(tables[j.table]))
				for i, d := range tables[j.table] {
					seats[i] = SeatSpec{Tier: tiers.Heuristic, Deck: d}
				}
				cfg := Config{Seats: seats, Games: 1, Lockstep: true, Index: idx, probeStep: probe}
				cfg.Runner.BlockGrace = -1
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

func probeGame(g *game.Game, seen map[uuid.UUID]bool) []probeRec {
	var choice *game.PendingChoice
	var turn int
	var items []string
	var reason string
	g.ReadSnapshot(func() {
		turn = g.Turn.Round
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceTriggerOrder && !seen[c.ID] {
				cc := *c
				choice = &cc
				break
			}
		}
		if choice == nil {
			return
		}
		for _, id := range choice.TriggerOrderIDs {
			name := id.String()[:8]
			for _, it := range g.PendingTriggers {
				if it != nil && it.ID == id {
					name = it.Label
				}
			}
			items = append(items, name)
		}
	})
	if choice == nil {
		return nil
	}
	seen[choice.ID] = true
	_ = reason
	rec := probeRec{Turn: turn, Why: choice.TriggerOrderWhy, Items: items}
	n := len(choice.TriggerOrderIDs)
	if n > 4 {
		rec.Orders = -1
		return []probeRec{rec}
	}
	outcomes := map[string]bool{}
	for _, perm := range perms(choice.TriggerOrderIDs) {
		rec.Orders++
		c := g.Clone()
		fp, ok := playOrder(c, choice, perm)
		if !ok {
			rec.Stuck++
			continue
		}
		outcomes[fp] = true
	}
	rec.Outcomes = len(outcomes)
	return []probeRec{rec}
}

func perms(ids []uuid.UUID) [][]uuid.UUID {
	if len(ids) <= 1 {
		return [][]uuid.UUID{append([]uuid.UUID(nil), ids...)}
	}
	var out [][]uuid.UUID
	for i := range ids {
		rest := make([]uuid.UUID, 0, len(ids)-1)
		rest = append(rest, ids[:i]...)
		rest = append(rest, ids[i+1:]...)
		for _, p := range perms(rest) {
			out = append(out, append([]uuid.UUID{ids[i]}, p...))
		}
	}
	return out
}

func stackDepth(g *game.Game) int { return g.Stack.Size() + len(g.StackMeta) }

func playOrder(g *game.Game, ch *game.PendingChoice, order []uuid.UUID) (fp string, ok bool) {
	defer func() {
		if r := recover(); r != nil {
			ok = false
		}
	}()
	base := stackDepth(g)
	if err := g.ResolveTriggerOrder(ch.ID, ch.Chooser, order); err != nil {
		return "", false
	}
	for step := 0; step < 400; step++ {
		if g.CurrentState() != game.StateActive {
			return fingerprint(g), true
		}
		if len(g.PendingChoices) == 0 && len(g.PendingTriggers) == 0 && stackDepth(g) <= base {
			return fingerprint(g), true
		}
		acted := false
		for _, p := range g.Seats {
			moves := legal.EnumerateFor(g, p.ID)
			var pick *legal.Move
			for i := range moves {
				if moves[i].Kind == legal.KindChoice {
					pick = &moves[i]
					break
				}
			}
			if pick == nil {
				for i := range moves {
					if moves[i].Kind == legal.KindPass {
						pick = &moves[i]
						break
					}
				}
			}
			if pick == nil {
				continue
			}
			a, err := actions.Decode(pick.Type, pick.Player.String(), pick.Params)
			if err != nil {
				continue
			}
			if err := actions.Dispatch(g, a); err != nil {
				continue
			}
			acted = true
			break
		}
		if !acted {
			return "", false
		}
	}
	return "", false
}

func fingerprint(g *game.Game) string {
	var b strings.Builder
	names := map[uuid.UUID]string{}
	for i, p := range g.Seats {
		names[p.ID] = fmt.Sprint("P", i)
	}
	g.ReadSnapshot(func() {
		fmt.Fprintf(&b, "state=%v\n", g.State)
		for i, p := range g.Seats {
			fmt.Fprintf(&b, "P%d life=%d poison=%d energy=%d hand=%v lib=%d gy=%v pool=%v\n", i, p.Life, p.Poison, p.Energy,
				zoneNames(p.Hand.Cards), p.Library.Size(), zoneNames(p.Graveyard.Cards), p.ManaPool)
		}
		fmt.Fprintf(&b, "exile=%v\n", zoneNames(g.Exile.Cards))
		var bf []string
		for _, c := range g.Battlefield.Cards {
			var ks []string
			for k, v := range c.Counters {
				if v != 0 {
					ks = append(ks, fmt.Sprint(k, v))
				}
			}
			sort.Strings(ks)
			bf = append(bf, fmt.Sprintf("%s/%s/t%v/%v/%d/%d/d%d", c.Name, names[c.Controller], c.Tapped, ks,
				g.PowerAnywhereForEffect(c), g.ToughnessAnywhereForEffect(c), c.DamageMarked))
		}
		sort.Strings(bf)
		fmt.Fprintf(&b, "bf=%v\nstack=%d\n", bf, stackDepth(g))
	})
	return b.String()
}

func zoneNames(cs []game.Card) []string {
	out := make([]string, 0, len(cs))
	for _, c := range cs {
		out = append(out, c.Name)
	}
	sort.Strings(out)
	return out
}
