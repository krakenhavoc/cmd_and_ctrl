package mcpseat

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/rules"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func TestParseInvite(t *testing.T) {
	id := uuid.NewString()
	for _, tc := range []struct {
		raw    string
		ok     bool
		kind   inviteKind
		origin string
	}{
		{"https://cmd-dev.labxp.io/#/games/" + id + "/join?t=abc", true, inviteJoin, "https://cmd-dev.labxp.io"},
		{"http://127.0.0.1:5173/#/games/" + id + "/reclaim?t=tick", true, inviteReclaim, "http://127.0.0.1:5173"},
		{"https://cmd.labxp.io/games/" + id + "/join?t=abc", true, inviteJoin, "https://cmd.labxp.io"},
		{"https://cmd.labxp.io/#/games/" + id + "/join", false, 0, ""},
		{"https://cmd.labxp.io/#/games/not-a-uuid/join?t=abc", false, 0, ""},
		{"javascript:alert(1)", false, 0, ""},
		{"https://cmd.labxp.io/#/games/" + id + "/spectate?t=abc", false, 0, ""},
	} {
		inv, err := parseInvite(tc.raw)
		if (err == nil) != tc.ok {
			t.Errorf("%s: err = %v", tc.raw, err)
			continue
		}
		if tc.ok && (inv.Kind != tc.kind || inv.Origin != tc.origin || inv.GameID.String() != id) {
			t.Errorf("%s: %+v", tc.raw, inv)
		}
	}
}

func TestOriginAllowlist(t *testing.T) {
	def, err := NewOriginAllowlist(nil)
	if err != nil {
		t.Fatal(err)
	}
	for raw, want := range map[string]bool{
		"https://cmd.labxp.io":      true,
		"https://cmd-dev.labxp.io":  true,
		"http://localhost:8080":     true,
		"http://127.0.0.1:41234":    true,
		"http://cmd.labxp.io":       false, // wrong scheme
		"https://cmd.labxp.io:8443": false, // wrong port
		"https://evil.labxp.io":     false,
		"https://localhost:8080":    false,
	} {
		u, _ := url.Parse(raw)
		if got := def.Allows(u); got != want {
			t.Errorf("default allows %s = %v, want %v", raw, got, want)
		}
	}
	only, err := NewOriginAllowlist([]string{"https://cmd-dev.labxp.io/"})
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse("https://cmd.labxp.io")
	if only.Allows(u) {
		t.Error("an explicit list must replace the defaults")
	}
	for _, bad := range []string{"cmd.labxp.io", "ftp://x", "https://x/path", "https://user@x"} {
		if _, err := NewOriginAllowlist([]string{bad}); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}

func TestStateFileRefusesLoosePermissions(t *testing.T) {
	root := filepath.Join(t.TempDir(), "state")
	st := stateStore{root: root}
	ss := &savedSession{Origin: "https://cmd-dev.labxp.io", GameID: uuid.New(), PlayerID: uuid.New(), Token: "tok-123456789", ExpiresAt: time.Now().Add(time.Hour)}
	if err := st.save(ss); err != nil {
		t.Fatal(err)
	}
	got, err := st.load(ss.Origin, ss.GameID)
	if err != nil || got == nil || got.Token != ss.Token {
		t.Fatalf("load = %+v, %v", got, err)
	}
	path := st.pathFor(ss.Origin, ss.GameID)
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := st.load(ss.Origin, ss.GameID); !errors.Is(err, errInsecureState) {
		t.Errorf("a 0644 token file was read: %v", err)
	}
	_ = os.Chmod(path, 0o600)
	if err := os.Chmod(st.dirFor(ss.Origin), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := st.load(ss.Origin, ss.GameID); !errors.Is(err, errInsecureState) {
		t.Errorf("a 0755 directory was used: %v", err)
	}
	_ = os.Chmod(st.dirFor(ss.Origin), 0o700)
	if err := st.remove(ss.Origin, ss.GameID); err != nil {
		t.Fatal(err)
	}
	if got, err := st.load(ss.Origin, ss.GameID); got != nil || err != nil {
		t.Errorf("after remove: %+v %v", got, err)
	}
}

func TestAgentClientName(t *testing.T) {
	for in, want := range map[string]string{
		"claude-code":                 "claude-code",
		"Claude Code":                 "claude-code",
		"codex_cli.v2":                "codex_cli.v2",
		"":                            "unknown",
		"!!!":                         "unknown",
		strings.Repeat("abcdefgh", 6): strings.Repeat("abcdefgh", 4),
		"Ünïcode/../../etc":           "n-code-..-..-etc",
	} {
		if got := agentClientName(in); got != want {
			t.Errorf("agentClientName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseAbsorbOnlyNamesLayerARules(t *testing.T) {
	got, err := ParseAbsorb("forced,mana-only,coin-call")
	if err != nil || len(got) != 3 || got[rules.RuleSameLand] {
		t.Fatalf("default: %v %v", got, err)
	}
	if got, err := ParseAbsorb("none"); err != nil || len(got) != 0 {
		t.Errorf("none: %v %v", got, err)
	}
	if got, err := ParseAbsorb("forced,same-land"); err != nil || !got[rules.RuleSameLand] {
		t.Errorf("same-land can be switched on: %v %v", got, err)
	}
	for _, bad := range []string{"escalate", "no-moves", "heuristic", "everything"} {
		if _, err := ParseAbsorb(bad); err == nil {
			t.Errorf("--absorb=%s was accepted; nothing outside Layer A may be added", bad)
		}
	}
}

func TestDecideAutomaticallyFollowsTheTable(t *testing.T) {
	me := uuid.New()
	v := &protocol.GameView{State: "active", Seats: []protocol.PlayerView{{ID: me.String(), Seat: 0}, {ID: uuid.NewString(), Seat: 1}},
		Turn: protocol.TurnView{ActiveSeat: 1}}
	pass := legal.Move{Type: legal.TypePassPriority, Kind: legal.KindPass, Label: "Pass"}
	mana := legal.Move{Type: legal.TypeActivateManaAbility, Kind: legal.KindMana, Label: "Tap"}
	land := legal.Move{Type: "play_land", Kind: legal.KindLand, Label: "Play Forest"}
	cast := legal.Move{Type: legal.TypeCastSpell, Kind: legal.KindCast, Label: "Cast"}
	attack := legal.Move{Type: legal.TypeDeclareAttacker, Kind: legal.KindAttack, Label: "Attack"}
	def, _ := ParseAbsorb(strings.Join(DefaultAbsorb, ","))

	for _, tc := range []struct {
		name      string
		moves     []legal.Move
		absorb    map[string]bool
		passUntil passMode
		wantAuto  bool
		wantRule  string
	}{
		{"forced", []legal.Move{pass}, def, passNone, true, rules.RuleForced},
		{"mana-only", []legal.Move{pass, mana}, def, passNone, true, rules.RuleManaOnly},
		{"same-land escalates by default", []legal.Move{pass, land, land}, def, passNone, false, ""},
		{"same-land when switched on", []legal.Move{pass, land, land}, map[string]bool{rules.RuleSameLand: true}, passNone, true, rules.RuleSameLand},
		{"a removed rule escalates", []legal.Move{pass}, map[string]bool{}, passNone, false, ""},
		{"a real choice", []legal.Move{pass, cast}, def, passNone, false, ""},
		{"pass_until on another's turn", []legal.Move{pass, cast}, def, passOthers, true, rulePassUntil},
		{"pass_until never answers a declaration", []legal.Move{attack, attack}, def, passOthers, false, ""},
	} {
		ans, ok := decideAutomatically(v, me, tc.moves, tc.absorb, tc.passUntil)
		if ok != tc.wantAuto || (ok && ans.rule != tc.wantRule) {
			t.Errorf("%s: auto=%v rule=%q, want %v %q", tc.name, ok, ans.rule, tc.wantAuto, tc.wantRule)
		}
	}

	// ADR 0121: the opening roll. The die is absorbed by default; the
	// winner's choice of who goes first reaches the model unless the
	// owner absorbs it too, and then Layer A takes the first turn.
	roll := legal.Move{Type: legal.TypeRollOpening, Kind: legal.KindOpeningRoll, Label: "Roll a d20 for the first turn", AlwaysLegal: true}
	chooseOther := legal.Move{Type: legal.TypeChooseStartingPlayer, Kind: legal.KindOpeningRoll, Label: "Them goes first", Params: json.RawMessage(`{"seat":1}`)}
	chooseMe := legal.Move{Type: legal.TypeChooseStartingPlayer, Kind: legal.KindOpeningRoll, Label: "I go first", Params: json.RawMessage(`{"seat":0}`), AlwaysLegal: true}
	if ans, ok := decideAutomatically(v, me, []legal.Move{roll}, def, passNone); !ok || ans.rule != rules.RuleOpeningRoll {
		t.Errorf("the opening die: auto=%v rule=%q, want absorbed as %q", ok, ans.rule, rules.RuleOpeningRoll)
	}
	if ans, ok := decideAutomatically(v, me, []legal.Move{chooseOther, chooseMe}, def, passOthers); ok {
		t.Errorf("the opening roll's choice was answered without the model (%q); CR 103.1 makes it a real choice", ans.rule)
	}
	if ans, ok := decideAutomatically(v, me, []legal.Move{chooseOther, chooseMe}, map[string]bool{rules.RuleOpeningChoice: true}, passNone); !ok || ans.rule != rules.RuleOpeningChoice || ans.index != 1 {
		t.Errorf("opening-choice switched on: %+v %v, want the seat's own first turn (1)", ans, ok)
	}

	stacked := *v
	stacked.StackItems = []protocol.StackItemView{{ID: "x"}}
	if _, ok := decideAutomatically(&stacked, me, []legal.Move{pass, cast}, def, passOthers); ok {
		t.Error("pass_until passed with something on the stack")
	}
	own := *v
	own.Turn.ActiveSeat = 0
	if _, ok := decideAutomatically(&own, me, []legal.Move{pass, cast}, def, passOthers); ok {
		t.Error("pass_until passed on the seat's own turn")
	}
	loop := *v
	loop.LoopNotice = &protocol.LoopNoticeView{Label: "x", Count: 3}
	if _, ok := decideAutomatically(&loop, me, []legal.Move{pass}, def, passOthers); ok {
		t.Error("a pass went out under the loop notice")
	}
}

// ADR 0121: the opening roll's windows have kinds of their own, never
// "priority" (nothing has priority before the first turn).
func TestTheOpeningRollWindowsAreNamed(t *testing.T) {
	me := uuid.NewString()
	v := &protocol.GameView{State: "active", MulligansOpen: true, Seats: []protocol.PlayerView{{ID: me, Seat: 0}}}
	roll := legal.Move{Type: legal.TypeRollOpening, Kind: legal.KindOpeningRoll}
	choose := legal.Move{Type: legal.TypeChooseStartingPlayer, Kind: legal.KindOpeningRoll}
	if got := windowKind(v, me, []legal.Move{roll}); got != "opening_roll" {
		t.Errorf("the die's window: %q, want opening_roll", got)
	}
	if got := windowKind(v, me, []legal.Move{choose, choose}); got != "choice:starting_player" {
		t.Errorf("the winner's window: %q, want choice:starting_player", got)
	}
}

// bigBoard is a table far past the compact budget.
func bigBoard(me string) *protocol.GameView {
	v := &protocol.GameView{State: "active", Turn: protocol.TurnView{Number: 9, Step: "main1"}}
	for s := 0; s < 4; s++ {
		id := me
		if s > 0 {
			id = uuid.NewString()
		}
		p := protocol.PlayerView{ID: id, Name: fmt.Sprintf("Player %d", s), Seat: s, Life: 30}
		for i := 0; i < 60; i++ {
			p.Graveyard.Cards = append(p.Graveyard.Cards, protocol.CardView{InstanceID: uuid.NewString(), Name: fmt.Sprintf("Long Graveyard Card Name Number %d", i)})
		}
		p.Graveyard.Count = 60
		v.Seats = append(v.Seats, p)
		for i := 0; i < 40; i++ {
			v.Battlefield.Cards = append(v.Battlefield.Cards, protocol.CardView{
				InstanceID: uuid.NewString(), Controller: id, Name: fmt.Sprintf("Enormous Creature With A Long Name %d", i),
				TypeLine: "Creature — Beast", Power: i, Toughness: i, Abilities: []string{"flying", "trample", "vigilance"},
				Counters: map[string]int{"+1/+1": 2},
			})
		}
	}
	return v
}

func TestTheCompactBoardHoldsItsBudgetAndTheMovesAreNeverCut(t *testing.T) {
	me := uuid.NewString()
	v := bigBoard(me)
	var logLines, chat []string
	for i := 0; i < 30; i++ {
		logLines = append(logLines, untrusted(fmt.Sprintf("Player 1 cast a very long spell name number %d at Player 2", i), maxLogLen))
		chat = append(chat, chatLine(protocol.ChatPayload{AuthorName: "Bob", Text: strings.Repeat("blah ", 50)}))
	}
	board := compactBoard(v, me, nil, sinceLog{lines: logLines, weights: ones(len(logLines)), ranks: make([]logRank, len(logLines))}, chat)
	if len(board) > budgetCompact {
		t.Fatalf("compact board is %d bytes, budget %d", len(board), budgetCompact)
	}
	if !strings.Contains(board, "(YOU)") {
		t.Errorf("the seat's own line was cut:\n%s", board)
	}
	if !strings.Contains(board, "earlier log entries not shown") {
		t.Errorf("log lines cut to fit the budget went unmentioned:\n%s", board)
	}
	full := fullBoard(v, me, nil)
	if len(full) > budgetFull {
		t.Fatalf("full board is %d bytes, budget %d", len(full), budgetFull)
	}

	w := &window{token: "w0.1"}
	for i := 0; i < 400; i++ {
		w.moves = append(w.moves, legal.Move{Type: legal.TypeCastSpell, Kind: legal.KindCast, Label: fmt.Sprintf("Cast thing %d", i)})
	}
	moves := renderMoves(v, w, "")
	if !strings.Contains(moves, "  399: Cast thing 399") {
		t.Error("the move list was cut")
	}
}

func TestTheUnimplementedNoteIsSpelledOut(t *testing.T) {
	me := uuid.NewString()
	v := &protocol.GameView{State: "active", Seats: []protocol.PlayerView{{ID: me, Name: "Agent"}}}
	v.Battlefield.Cards = []protocol.CardView{{InstanceID: "a", Controller: me, Name: "Odd Card", Unimplemented: true}}
	board := compactBoard(v, me, nil, sinceLog{}, nil)
	if !strings.Contains(board, "unimplemented: the engine does not run this card's text") {
		t.Errorf("no unimplemented note:\n%s", board)
	}
}

func ones(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = 1
	}
	return out
}

// #2791: a mass counter effect writes one line per Plant. Repeats collapse
// to one line with a count, so what resolved before them stays in the
// window, and whatever the cap still cuts is counted, not hidden.
func TestTheSinceLogCollapsesRepeatsAndCountsWhatItCuts(t *testing.T) {
	var lines []string
	lines = append(lines, "«Field of the Dead — create a 2/2 Zombie resolved»")
	for i := 0; i < 6; i++ {
		lines = append(lines, "«Plant now has 3 +1/+1 counters»")
	}
	lines = append(lines, "«Avenger of Zendikar — +1/+1 counter on each Plant (landfall) resolved»")
	for i := 0; i < 14; i++ {
		lines = append(lines, "«Plant now has 4 +1/+1 counters»")
	}
	got := collapseLog(lines)
	want := []string{
		"«Field of the Dead — create a 2/2 Zombie resolved»",
		"«Plant now has 3 +1/+1 counters» (x6)",
		"«Avenger of Zendikar — +1/+1 counter on each Plant (landfall) resolved»",
		"«Plant now has 4 +1/+1 counters» (x14)",
	}
	if strings.Join(got.lines, "\n") != strings.Join(want, "\n") || got.dropped != 0 {
		t.Fatalf("collapsed = %q (dropped %d); want %q", got.lines, got.dropped, want)
	}

	got.keepLast(2)
	if got.dropped != 7 || len(got.lines) != 2 {
		t.Fatalf("keepLast(2): dropped %d (want 7: one line and a run of six), lines %q", got.dropped, got.lines)
	}
	me := uuid.NewString()
	v := &protocol.GameView{State: "active", Seats: []protocol.PlayerView{{ID: me, Name: "Agent"}}}
	board := compactBoard(v, me, nil, got, nil)
	if !strings.Contains(board, "SINCE YOUR LAST DECISION (public log, oldest first)\n  … 7 earlier log entries not shown (get_state(detail: \"full\") has the last 24)\n  «Avenger") {
		t.Errorf("the cut is not stated:\n%s", board)
	}
}

// get_state(full) titles its log LOG, not "since your last decision", and
// says how many older entries it did not carry (#3607).
func TestFullBoardTitlesItsLogAndSaysWhenEntriesWereCut(t *testing.T) {
	me := uuid.NewString()
	v := &protocol.GameView{State: "active", Seats: []protocol.PlayerView{{ID: me, Name: "Agent"}}}
	for i := 0; i < 30; i++ {
		v.Log = append(v.Log, protocol.LogEvent{Seq: uint64(i + 1), Text: fmt.Sprintf("entry %d", i)})
	}
	full := fullBoard(v, me, nil)
	if strings.Contains(full, "SINCE YOUR LAST DECISION") {
		t.Errorf("full view calls its log since the last decision:\n%s", full)
	}
	if !strings.Contains(full, "LOG (last 24 entries, oldest first)\n  … 6 earlier entries not shown\n") {
		t.Errorf("full view does not say the log was cut:\n%s", full)
	}
	if !strings.Contains(full, "entry 29") || strings.Contains(full, "entry 5»") {
		t.Errorf("full view carries the wrong entries:\n%s", full)
	}

	short := &protocol.GameView{State: "active", Seats: v.Seats, Log: v.Log[:5]}
	if got := fullBoard(short, me, nil); !strings.Contains(got, "LOG (last 5 entries, oldest first)\n") || strings.Contains(got, "not shown") {
		t.Errorf("a short log is mislabelled:\n%s", got)
	}
}

// #2939: a window whose only alternatives to passing are rows declared
// `value` (a Clue with a spell on the stack) is absorbed by default, and
// reaches the model once the owner drops value-only from --absorb.
func TestValueOnlyIsAbsorbedByDefault(t *testing.T) {
	me := uuid.New()
	other := uuid.NewString()
	answers := []string{"value"}
	clue := protocol.CardView{
		InstanceID: "clue-1", Name: "Clue", Controller: me.String(), Owner: me.String(), TypeLine: "Token Artifact \u2014 Clue",
		ActivatedAbilities: []protocol.ActivatedAbilityView{{Index: 0, Label: "{2}, Sacrifice this artifact: Draw a card.",
			ManaCost: "{2}", SacrificeSelf: true, Purpose: &protocol.PurposeView{Draws: 1, Answers: &answers}}},
	}
	v := &protocol.GameView{
		State:       "active",
		Seats:       []protocol.PlayerView{{ID: me.String(), Seat: 0}, {ID: other, Seat: 1}},
		Battlefield: protocol.ZoneView{Kind: "battlefield", Cards: []protocol.CardView{clue}},
		Stack: protocol.ZoneView{Kind: "stack", Cards: []protocol.CardView{
			{InstanceID: "div-1", Name: "Divination", Controller: other, Owner: other, TypeLine: "Sorcery"}}},
		StackItems: []protocol.StackItemView{{ID: "i", Kind: "spell", Controller: other, SourceCardID: "div-1"}},
	}
	pass := legal.Move{Type: legal.TypePassPriority, Kind: legal.KindPass, Label: "Pass"}
	crack := legal.Move{Type: legal.TypeActivateAbility, Kind: legal.KindActivate, Player: me, Label: "Crack the Clue",
		Params: json.RawMessage(`{"source_card_id":"clue-1","ability_index":0}`)}
	def, err := ParseAbsorb(strings.Join(DefaultAbsorb, ","))
	if err != nil {
		t.Fatal(err)
	}
	if ans, ok := decideAutomatically(v, me, []legal.Move{pass, crack}, def, passNone); !ok || ans.rule != rules.RuleValueOnly || ans.index != 0 {
		t.Errorf("default absorb: %+v %v, want a value-only pass", ans, ok)
	}
	without := map[string]bool{rules.RuleForced: true, rules.RuleManaOnly: true}
	if ans, ok := decideAutomatically(v, me, []legal.Move{pass, crack}, without, passNone); ok {
		t.Errorf("value-only removed from --absorb still answered it (%q)", ans.rule)
	}
}
