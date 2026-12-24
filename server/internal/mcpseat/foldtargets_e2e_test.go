package mcpseat_test

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// Strip Mine: "{T}, Sacrifice this land: Destroy target land." (#7571)
const oracleStripMine = "d21a89eb-7c5b-459a-acc7-12b20b13bf79"

// lateLands is how many distinct lands injectStripMine puts on the table
// besides the Strip Mine: a late board's worth, past the enumerator's
// per-card cap.
var lateLands = strings.Split("Command Tower,Reliquary Tower,Bojuka Bog,Fetid Heath,Godless Shrine,Temple of Silence,Caves of Koilos,"+
	"Isolated Chapel,Overgrown Tomb,Woodland Cemetery,Twilight Mire,Steam Vents,Shivan Reef,Sulfur Falls,Cascade Bluffs,"+
	"Breeding Pool,Hinterland Harbor,Flooded Grove,Yavimaya Coast,Rogue's Passage", ",")

// #7571 against the real server: a Strip Mine over twenty distinct lands is
// one row in the agent's window, and act aims it at any of them.
func TestE2EAStripMineIsOneRowAndCanBeAimed(t *testing.T) {
	st := newE2EStack(t)
	meta, err := st.lobby.Create("e2e-strip")
	if err != nil {
		t.Fatal(err)
	}
	admin := st.post(t, "/admin/login", "", map[string]string{"token": e2eAdminToken})["token"].(string)
	cs, _, _ := newE2ESeat(t)
	invite := st.srv.URL + "/#/games/" + meta.ID.String() + "/join?t=" + meta.InviteToken
	text, isErr := call(t, cs, "join", map[string]any{"invite_url": invite, "display_name": "Claude",
		"deck": map[string]any{"list": plainsDeck}})
	if isErr {
		t.Fatalf("join: %s", text)
	}
	agentID := field(text, "player_id")
	bot := st.post(t, "/games/"+meta.ID.String()+"/seats/bot", admin, map[string]any{"tier": "random", "format": "text", "source": plainsDeck})
	botID, _ := bot["player_id"].(string)
	st.post(t, "/games/"+meta.ID.String()+"/start", admin, map[string]any{})

	injected := false
	var row []string
	for decisions := 0; decisions < maxDecisions && row == nil; {
		text, isErr = call(t, cs, "wait_for_decision", map[string]any{"timeout_s": 20})
		if isErr {
			t.Fatalf("wait_for_decision: %s", text)
		}
		if field(text, "status") != "decision" {
			continue
		}
		decisions++
		if injected && strings.Contains(text, "Strip Mine (battlefield)") {
			row = regexp.MustCompile(`(?m)^  (\d+): Strip Mine: .*Destroy target land.*$`).FindStringSubmatch(text)
			break
		}
		if !injected && strings.Contains(text, "kind: priority") && strings.Contains(text, "precombat main") &&
			strings.Contains(text, "active player: «Claude» (YOU)") {
			injected = true
			injectStripMine(t, st, meta.ID, agentID, botID)
			continue // the window just went stale; wait for the new one
		}
		call(t, cs, "act", map[string]any{"window": field(text, "window"), "move": choose(text)})
	}
	if row == nil {
		t.Fatalf("no Strip Mine row:\n%s", text)
	}
	t.Logf("MOVES is %d characters, Strip Mine's lines %d", len(text[strings.Index(text, "\nMOVES ("):]), stripMineBytes(text))
	if n := strings.Count(text, "Destroy target land"); n != 1 {
		t.Fatalf("the Strip Mine takes %d rows; want 1:\n%s", n, text)
	}
	tok := field(text, "window")
	n, _ := strconv.Atoi(row[1])
	args := map[string]any{"window": tok, "move": n}
	if r, bad := call(t, cs, "act", args); !bad || !strings.Contains(r, "nothing was sent") {
		t.Errorf("act on the row with no target: %s", r)
	}
	list, _ := call(t, cs, "legal_moves", map[string]any{"targets_for": n})
	var last string
	for _, name := range lateLands {
		m := regexp.MustCompile(regexp.QuoteMeta(name) + ` \[([0-9a-f-]{36})\]`).FindStringSubmatch(list)
		if m == nil {
			t.Fatalf("targets_for does not list %s:\n%s", name, list)
		}
		last = m[1]
	}
	args["targets"] = []map[string]any{{"slot": 0, "ids": []string{last}}}
	if r, _ := call(t, cs, "act", args); !strings.Contains(r, "status: accepted") {
		t.Fatalf("act aimed at %s: %s", lateLands[len(lateLands)-1], r)
	}
	g, err := st.lobby.LookupGame(meta.ID)
	if err != nil {
		t.Fatal(err)
	}
	aimed := false
	_, _, err = st.mgr.Get(meta.ID).ApplyExternal(func() error {
		for _, it := range g.StackMeta {
			for _, tr := range it.Targets {
				aimed = aimed || tr.ID.String() == last
			}
		}
		for _, p := range g.Seats {
			for _, c := range p.Graveyard.Cards {
				aimed = aimed || c.InstanceID.String() == last
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !aimed {
		t.Errorf("the ability is not aimed at %s", lateLands[len(lateLands)-1])
	}
}

// stripMineBytes is what the Strip Mine's own lines take of a window.
func stripMineBytes(text string) int {
	n := 0
	for _, l := range strings.Split(text, "\n") {
		if strings.Contains(l, "Destroy target land") {
			n += len(l) + 1
		}
	}
	return n
}

// injectStripMine gives the agent a Strip Mine and puts lateLands on the
// table, every other one the agent's.
func injectStripMine(t *testing.T, st *e2eStack, gameID uuid.UUID, agentID, botID string) {
	t.Helper()
	g, err := st.lobby.LookupGame(gameID)
	if err != nil {
		t.Fatal(err)
	}
	seats := []uuid.UUID{uuid.MustParse(agentID), uuid.MustParse(botID)}
	view, seq, err := st.mgr.Get(gameID).ApplyExternal(func() error {
		if _, err := g.SpawnCards(seats[0], seats[0], game.ZoneBattlefield,
			game.Card{Name: "Strip Mine", TypeLine: "Land", OracleID: oracleStripMine}, 1); err != nil {
			return err
		}
		for i, name := range lateLands {
			if _, err := g.SpawnCards(seats[0], seats[i%2], game.ZoneBattlefield, game.Card{Name: name, TypeLine: "Land"}, 1); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// The enumerator the bots read is untouched: one move per target, to
	// its cap.
	rows := 0
	for _, m := range legal.EnumerateFor(g, seats[0]) {
		if strings.Contains(m.Label, "Destroy target land. targeting ") {
			rows++
		}
	}
	if rows != 12 {
		t.Errorf("the enumerator lists %d Strip Mine moves; want its cap of 12", rows)
	}
	st.hub.BroadcastState(gameID, seq, view)
}
