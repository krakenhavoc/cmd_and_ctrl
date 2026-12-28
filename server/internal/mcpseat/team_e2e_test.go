package mcpseat_test

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// team_e2e_test.go: a whole Two-Headed Giant game through the MCP seat
// against the real server, the agent in each seat of its team in turn. A
// team's turn is both teammates' (CR 805.4a), so with pass_until "smart"
// the agent must reach its own main phases, play lands (CR 805.4c), cast
// creatures and be offered "attack with all" from either seat.

const teamSoldiers = 45

// teamDecks is the agent's deck of castable creatures and its index.
func teamDecks() (string, []cards.Card) {
	list := "Commander:\n1 Test Commander\nMainboard:\n" + fmt.Sprintf("%d Plains\n", 99-teamSoldiers)
	var out []cards.Card
	for i := range teamSoldiers {
		name := fmt.Sprintf("Test Soldier %02d", i+1)
		list += "1 " + name + "\n"
		out = append(out, cards.Card{ID: uuid.New(), OracleID: uuid.New(), Name: name, TypeLine: "Creature — Human Soldier",
			ManaCost: "{W}", Power: "3", Toughness: "3", ColorIdentity: []string{"W"},
			Legalities: map[string]string{"commander": "legal"}})
	}
	return list, out
}

var (
	activeSegment = regexp.MustCompile(`TURN (\d+) \(round \d+\) — ([a-z ]+).*? — active players?: (.*?) — priority`)
	soldierCast   = regexp.MustCompile(`^Cast Test Soldier`)
)

// teamGame is what the agent did in one game.
type teamGame struct {
	mains, lands, casts, attackAlls int
	heldLands, heldSoldiers         int // in hand at the last window
	offTurn                         []string
	over                            bool
	last                            string
}

func playTeamGame(t *testing.T, agentSeat int) teamGame {
	t.Helper()
	list, soldiers := teamDecks()
	st := newE2EStack(t, soldiers...)
	admin := st.post(t, "/admin/login", "", map[string]string{"token": e2eAdminToken})["token"].(string)
	meta := st.post(t, "/games", admin, map[string]any{"name": "giants", "two_headed_giant": true})
	id, invite := meta["id"].(string), meta["invite_token"].(string)
	addBot := func() {
		st.post(t, "/games/"+id+"/seats/bot", admin, map[string]any{"tier": "random", "format": "text", "source": plainsDeck})
	}
	for range agentSeat {
		addBot()
	}
	cs, _, _ := newE2ESeat(t)
	text, isErr := call(t, cs, "join", map[string]any{"invite_url": st.srv.URL + "/#/games/" + id + "/join?t=" + invite, "display_name": "Claude"})
	if isErr {
		t.Fatalf("join: %s", text)
	}
	if text, isErr = call(t, cs, "set_deck", map[string]any{"deck": map[string]any{"list": list}}); isErr {
		t.Fatalf("set_deck: %s", text)
	}
	for range 3 - agentSeat {
		addBot()
	}
	st.post(t, "/games/"+id+"/start", admin, map[string]any{})

	g, err := st.lobby.LookupGame(uuid.MustParse(id))
	if err != nil {
		t.Fatal(err)
	}
	mainsSeen := map[string]bool{}
	var out teamGame
	for deadline := time.Now().Add(5 * time.Minute); time.Now().Before(deadline) && !out.over; {
		text, isErr = call(t, cs, "wait_for_decision", map[string]any{"timeout_s": 20, "pass_until": "smart"})
		if isErr {
			t.Fatalf("wait_for_decision: %s", text)
		}
		out.last = text
		switch field(text, "status") {
		case "game_over":
			out.over = true
			continue
		case "decision":
		default:
			continue
		}
		pick, label := choose(text), ""
		// The agent plays on: a land, then a creature, then everything at
		// one opponent, then whatever choose answers.
		rows := moveLineRE.FindAllStringSubmatch(text, -1)
		find := func(match func(string) bool) bool {
			for _, m := range rows {
				if match(m[2]) {
					pick, _ = strconv.Atoi(m[1])
					label = m[2]
					return true
				}
			}
			return false
		}
		if !strings.Contains(text, "kind: mulligan") && !strings.Contains(text, "kind: choice") {
			_ = find(func(l string) bool { return strings.HasPrefix(l, "Play Plains") }) ||
				find(soldierCast.MatchString) ||
				find(func(l string) bool { return strings.HasPrefix(l, "Attack ") && strings.Contains(l, " with all ") })
		}
		seat, turn, step := -1, "", ""
		g.WithWriteLock(func() {
			seat = g.Turn.ActiveSeat
			out.heldLands, out.heldSoldiers = 0, 0
			for _, c := range g.Seats[agentSeat].Hand.Cards {
				if c.Name == "Plains" {
					out.heldLands++
				} else {
					out.heldSoldiers++
				}
			}
		})
		if m := activeSegment.FindStringSubmatch(text); m != nil {
			turn, step = m[1], m[2]
		}
		ack, _ := call(t, cs, "act", map[string]any{"window": field(text, "window"), "move": pick})
		if field(ack, "status") != "accepted" {
			continue
		}
		if turn != "" && seat/2 == agentSeat/2 && strings.Contains(step, "main") && !mainsSeen[turn+step] {
			mainsSeen[turn+step] = true
			out.mains++
		}
		switch {
		case strings.HasPrefix(label, "Play Plains"):
			out.lands++
		case soldierCast.MatchString(label):
			out.casts++
		case label != "":
			out.attackAlls++
		default:
			continue
		}
		if seat/2 != agentSeat/2 {
			out.offTurn = append(out.offTurn, label)
		}
	}
	return out
}

func TestE2EAnAgentPlaysATeamsTurnFromEitherSeat(t *testing.T) {
	for _, seat := range []int{1, 0} {
		t.Run(fmt.Sprintf("seat %d", seat), func(t *testing.T) {
			t.Parallel() // the bots pace themselves, so most of a game is waiting
			got := playTeamGame(t, seat)
			t.Logf("seat %d: %d own main phases, %d lands, %d creatures cast, %d attacks with all, over %v; %d lands and %d creatures held",
				seat, got.mains, got.lands, got.casts, got.attackAlls, got.over, got.heldLands, got.heldSoldiers)
			if !got.over {
				t.Errorf("the game never ended; the last window:\n%s", got.last)
			}
			// The deal is random: fewer than three lands or creatures is a
			// fault only while the agent was holding more of them.
			if got.mains < 4 || got.lands < 3 && got.heldLands > 1 || got.casts < 3 && got.heldSoldiers > 1 || got.attackAlls < 1 {
				t.Errorf("the agent did not play its team's turns: %+v", got)
			}
			if len(got.offTurn) > 0 {
				t.Errorf("played on the other team's turn: %v", got.offTurn)
			}
		})
	}
}
