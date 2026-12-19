package botarena_test

// LOCAL AUDIT PROBE — not committed (tapaudit7).

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/botarena"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

var auditTables = [][]string{
	{"mono-blue-artifacts", "simic-ramp", "m3c-tricky-terrain", "group-hug"},
	{"mono-green-stompy", "wubrg-dragons", "lcc-veloci-ramp-tor", "otc-desert-bloom"},
	{"esper-control", "jund-landfall", "blc-squirreled-away", "mkc-deep-clue-sea"},
	{"atraxa-superfriends", "izzet-spellslinger", "m3c-eldrazi-incursion", "dsc-miracle-worker"},
	{"blc-animated-army", "lcc-blood-rites", "otc-grand-larceny", "dsc-death-toll"},
	{"mkc-blame-game", "mkc-revenant-recon", "m3c-creative-energy", "golgari-reanimator"},
	{"azorius-counters", "dimir-ninjas", "lcc-explorers-of-the-deep", "blc-family-matters"},
	{"orzhov-aristocrats", "gruul-counters", "otc-most-wanted", "dsc-endless-punishment"},
	{"mardu-vampires", "selesnya-tokens", "mkc-deadly-disguise", "m3c-graveyard-overdrive"},
	{"boros-voltron", "mono-red-aggro", "lcc-ahoy-mateys", "blc-peace-offering"},
	{"mono-black-aristocrats", "mono-white-weenie", "otc-quick-draw", "dsc-jump-scare"},
}

type payOutcome struct {
	Locks      []string `json:"locks,omitempty"`
	Used       []string `json:"used"`
	Life       int      `json:"life"`
	Sac        int      `json:"sac"`
	Cards      int      `json:"cards"`
	Energy     int      `json:"energy"`
	Keep       int      `json:"keep"`
	Taps       int      `json:"taps"`
	Float      int      `json:"float"`
	MaxGeneric int      `json:"max_generic"`
	Held       []string `json:"held"`
	held       map[uuid.UUID]bool
	usedIDs    []uuid.UUID
	cl         *game.Game
	player     uuid.UUID
	filled     bool
}

func (o *payOutcome) fill() {
	if o.filled {
		return
	}
	o.filled = true
	var st game.AuditState
	st.Held = map[uuid.UUID]string{}
	game.AuditHeld(o.cl, o.player, &st)
	o.MaxGeneric = st.MaxGeneric
	for id, name := range st.Held {
		o.held[id] = true
		o.Held = append(o.Held, name)
	}
	sort.Strings(o.Held)
	o.cl = nil
}

// scalarOK: b no worse than a on the cheap axes.
func scalarOK(b, a payOutcome) bool {
	return b.Life <= a.Life && b.Sac <= a.Sac && b.Cards <= a.Cards && b.Energy <= a.Energy && b.Keep <= a.Keep
}

// dominates: b no worse than a on every axis and better on one.
func dominates(b, a payOutcome) (bool, []string) {
	var why []string
	worse := false
	cmp := func(name string, bv, av int, lowerBetter bool) {
		if !lowerBetter {
			bv, av = -bv, -av
		}
		if bv > av {
			worse = true
		}
		if bv < av {
			why = append(why, name)
		}
	}
	cmp("life", b.Life, a.Life, true)
	cmp("sac", b.Sac, a.Sac, true)
	cmp("cards", b.Cards, a.Cards, true)
	cmp("energy", b.Energy, a.Energy, true)
	cmp("keep", b.Keep, a.Keep, true)
	cmp("maxgeneric", b.MaxGeneric, a.MaxGeneric, false)
	for id := range a.held {
		if !b.held[id] {
			worse = true
		}
	}
	for id := range b.held {
		if !a.held[id] {
			why = append(why, "held")
			break
		}
	}
	if worse || len(why) == 0 {
		return false, nil
	}
	return true, why
}

type auditRecord struct {
	Game    string       `json:"game"`
	Turn    int          `json:"turn"`
	Card    string       `json:"card"`
	Cost    string       `json:"cost"`
	Player  string       `json:"player"`
	Board   []string     `json:"board"`
	Hand    []string     `json:"held_all"`
	Base    payOutcome   `json:"base"`
	Better  *payOutcome  `json:"better,omitempty"`
	Why     []string     `json:"why,omitempty"`
	Tried   int          `json:"tried"`
	PoolBefore int       `json:"pool_before"`
}

var (
	auditCasts  atomic.Int64
	auditX      atomic.Int64
	auditFailed atomic.Int64
	auditAlts   atomic.Int64
	auditNoTap  atomic.Int64
	auditMu     sync.Mutex
	auditOut    *os.File
)

func runPay(g *game.Game, a actions.Action, params map[string]any, player uuid.UUID, locks []uuid.UUID) (payOutcome, bool) {
	cl := g.Clone()
	before := game.AuditRead(cl, player, uuid.Nil)
	p := map[string]any{}
	for k, v := range params {
		p[k] = v
	}
	delete(p, "locked_sources")
	if len(locks) > 0 {
		ls := make([]string, len(locks))
		for i, id := range locks {
			ls[i] = id.String()
		}
		p["locked_sources"] = ls
	}
	raw, _ := json.Marshal(p)
	a.Params = raw
	if err := actions.DispatchRaw(cl, a); err != nil {
		return payOutcome{}, false
	}
	after := game.AuditRead(cl, player, uuid.Nil)
	out := payOutcome{held: map[uuid.UUID]bool{}, cl: cl, player: player}
	out.Life = before.Life - after.Life
	out.Energy = before.Energy - after.Energy
	out.Cards = before.Hand - after.Hand
	out.Float = after.Pool
	for id, name := range before.Perms {
		_, still := after.Perms[id]
		if !still {
			out.Sac++
			out.Used = append(out.Used, "SAC:"+name)
			out.usedIDs = append(out.usedIDs, id)
			continue
		}
		if !before.Tapped[id] && after.Tapped[id] {
			out.Taps++
			if name == "City of Brass" {
				out.Life++ // its tap trigger, still on the stack
			}
			tag := ""
			if before.Keep[id] > 0 {
				out.Keep++
				tag = fmt.Sprintf("[k%d]", before.Keep[id])
			}
			out.Used = append(out.Used, name+tag)
			out.usedIDs = append(out.usedIDs, id)
		}
	}
	sort.Strings(out.Used)
	for _, id := range locks {
		out.Locks = append(out.Locks, before.Perms[id])
	}
	return out, true
}

func castProbe(g *game.Game, a actions.Action) {
	var params map[string]any
	if json.Unmarshal(a.Params, &params) != nil {
		return
	}
	if at, _ := params["auto_tap"].(bool); !at {
		return
	}
	for _, k := range []string{"controlled_play", "resolution_cast", "search_cast", "scry_cast"} {
		if s, _ := params[k].(string); s != "" {
			return
		}
	}
	if x, _ := params["x_value"].(float64); x > 0 {
		auditX.Add(1)
		return
	}
	idStr, _ := params["instance_id"].(string)
	cardID, _ := uuid.Parse(idStr)
	name, cost := game.AuditName(g, cardID)
	if strings.Contains(cost, "{X}") {
		auditX.Add(1)
		return
	}
	player := a.Player
	base, ok := runPay(g, a, params, player, nil)
	if !ok {
		auditFailed.Add(1)
		return
	}
	auditCasts.Add(1)
	if len(base.usedIDs) == 0 {
		auditNoTap.Add(1)
		return
	}
	type node struct{ locks []uuid.UUID }
	seen := map[string]bool{"": true}
	key := func(ls []uuid.UUID) string {
		s := make([]string, len(ls))
		for i, id := range ls {
			s[i] = id.String()
		}
		sort.Strings(s)
		return strings.Join(s, ",")
	}
	queue := []struct {
		locks []uuid.UUID
		used  []uuid.UUID
	}{{nil, base.usedIDs}}
	tried := 0
	var best *payOutcome
	var bestWhy []string
	for len(queue) > 0 && tried < 48 {
		cur := queue[0]
		queue = queue[1:]
		if len(cur.locks) >= 3 {
			continue
		}
		for _, id := range cur.used {
			if tried >= 48 {
				break
			}
			ls := append(append([]uuid.UUID(nil), cur.locks...), id)
			k := key(ls)
			if seen[k] {
				continue
			}
			seen[k] = true
			tried++
			alt, ok := runPay(g, a, params, player, ls)
			if !ok {
				continue
			}
			auditAlts.Add(1)
			if !scalarOK(alt, base) {
				goto expand
			}
			base.fill()
			alt.fill()
			if d, why := dominates(alt, base); d {
				if best == nil || len(why) > len(bestWhy) {
					o := alt
					best, bestWhy = &o, why
				}
			}
		expand:
			queue = append(queue, struct {
				locks []uuid.UUID
				used  []uuid.UUID
			}{ls, alt.usedIDs})
		}
	}
	if best == nil {
		return
	}
	st := game.AuditRead(g, player, uuid.Nil)
	var board []string
	for id, n := range st.Perms {
		t := ""
		if st.Tapped[id] {
			t = "(T)"
		}
		board = append(board, n+t)
	}
	sort.Strings(board)
	game.AuditHeld(g, player, &st)
	var heldNames []string
	for _, n := range st.Held {
		heldNames = append(heldNames, n)
	}
	sort.Strings(heldNames)
	rec := auditRecord{Game: g.ID.String(), Turn: g.Snapshot().Turn.Round, Card: name, Cost: cost, Player: player.String(), Board: board, Hand: heldNames, Base: base, Better: best, Why: bestWhy, Tried: tried, PoolBefore: st.Pool}
	b, _ := json.Marshal(rec)
	if dir := os.Getenv("TAPAUDIT_SNAPS"); dir != "" {
		snap := g.Clone().CaptureSnapshot()
		sb, err := json.Marshal(map[string]any{"snapshot": snap, "action": a, "record": rec})
		if err == nil {
			os.WriteFile(fmt.Sprintf("%s/%s-r%d-%s.json", dir, g.ID.String()[:8], rec.Turn, strings.ReplaceAll(name, " ", "_")), sb, 0o644)
		}
	}
	auditMu.Lock()
	auditOut.Write(append(b, '\n'))
	auditMu.Unlock()
}

func TestTapAudit7(t *testing.T) {
	dump := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	outPath := os.Getenv("TAPAUDIT_OUT")
	if dump == "" || outPath == "" {
		t.Skip("probe")
	}
	games, _ := strconv.Atoi(os.Getenv("TAPAUDIT_GAMES"))
	if games == 0 {
		games = 19
	}
	tables := os.Getenv("TAPAUDIT_TABLES")
	base, _ := strconv.Atoi(os.Getenv("TAPAUDIT_SEED"))
	if base == 0 {
		base = 37000
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(dump); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(outPath)
	if err != nil {
		t.Fatal(err)
	}
	auditOut = f
	defer f.Close()
	gf, _ := os.Create(outPath + ".games")
	defer gf.Close()
	actions.CastProbe = castProbe
	type job struct{ table, game int }
	var jobs []job
	for ti := range auditTables {
		if tables != "" && !strings.Contains(","+tables+",", ","+strconv.Itoa(ti)+",") {
			continue
		}
		for gi := 0; gi < games; gi++ {
			if only := os.Getenv("TAPAUDIT_ONLY"); only != "" && !strings.Contains(","+only+",", fmt.Sprintf(",%d:%d,", ti, gi)) {
				continue
			}
			jobs = append(jobs, job{ti, gi})
		}
	}
	ch := make(chan job)
	var wg sync.WaitGroup
	var gmu sync.Mutex
	workers, _ := strconv.Atoi(os.Getenv("TAPAUDIT_WORKERS"))
	if workers == 0 {
		workers = 4
	}
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range ch {
				var seats []botarena.SeatSpec
				for _, d := range auditTables[j.table] {
					seats = append(seats, botarena.SeatSpec{Tier: tiers.Heuristic, Deck: d})
				}
				seed := uint64(base + 100*j.table + j.game)
				cfg := botarena.Config{Seats: seats, Games: 1, Seed: seed, TurnBudget: 60, Wall: 20 * time.Minute, Lockstep: true, Index: idx}
				start := time.Now()
				res, err := botarena.Play(context.Background(), cfg, seed, botarena.Order(4, j.game, true))
				gmu.Lock()
				fmt.Fprintf(gf, "%d\t%d\t%d\t%s\t%d\t%v\t%v\t%v\n", j.table, j.game, seed, res.GameID, res.Turns, res.Stalled, time.Since(start).Round(time.Second), err)
				gmu.Unlock()
			}
		}()
	}
	for _, j := range jobs {
		ch <- j
	}
	close(ch)
	wg.Wait()
	fmt.Fprintf(gf, "casts=%d x=%d failed=%d alts=%d notap=%d\n", auditCasts.Load(), auditX.Load(), auditFailed.Load(), auditAlts.Load(), auditNoTap.Load())
}

func TestTapAuditReplay(t *testing.T) {
	path := os.Getenv("TAPAUDIT_REPLAY")
	dump := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if path == "" {
		t.Skip("probe")
	}
	if dump != "" {
		idx := cards.NewIndex()
		if _, err := idx.Load(dump); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Snapshot json.RawMessage `json:"snapshot"`
		Action   actions.Action  `json:"action"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	var snap game.GameSnapshot
	if err := json.Unmarshal(doc.Snapshot, &snap); err != nil {
		t.Fatal(err)
	}
	g, err := snap.Restore()
	if err != nil {
		t.Fatal(err)
	}
	var params map[string]any
	json.Unmarshal(doc.Action.Params, &params)
	out, ok := runPay(g, doc.Action, params, doc.Action.Player, nil)
	t.Logf("ok=%v used=%v life=%d float=%d", ok, out.Used, out.Life, out.Float)
	actions.CastProbe = castProbe
	auditOut, _ = os.Create(path + ".replay.jsonl")
	castProbe(g, doc.Action)
	auditOut.Close()
	b, _ := os.ReadFile(path + ".replay.jsonl")
	t.Logf("probe: %s", b)
}

func TestTapAuditTrace(t *testing.T) {
	path := os.Getenv("TAPAUDIT_TRACE")
	if path == "" {
		t.Skip("probe")
	}
	raw, _ := os.ReadFile(path)
	var doc struct {
		Snapshot json.RawMessage `json:"snapshot"`
		Action   actions.Action  `json:"action"`
	}
	json.Unmarshal(raw, &doc)
	var snap game.GameSnapshot
	json.Unmarshal(doc.Snapshot, &snap)
	g, err := snap.Restore()
	if err != nil {
		t.Fatal(err)
	}
	var params map[string]any
	json.Unmarshal(doc.Action.Params, &params)
	var locks []uuid.UUID
	if l := os.Getenv("TAPAUDIT_LOCK"); l != "" {
		st := game.AuditRead(g, doc.Action.Player, uuid.Nil)
		for id, n := range st.Perms {
			if n == l && !st.Tapped[id] {
				locks = append(locks, id)
				break
			}
		}
	}
	game.AuditTrace = true
	out, ok := runPay(g, doc.Action, params, doc.Action.Player, locks)
	game.AuditTrace = false
	t.Logf("ok=%v used=%v life=%d float=%d", ok, out.Used, out.Life, out.Float)
}
