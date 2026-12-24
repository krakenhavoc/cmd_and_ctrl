package ws

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// The names an account deletion has to get right in a game's own words
// (#7969): what is said about the person changes, and what is said about
// anyone or anything else does not.

const deleted = "Deleted player"

type scrubTable struct {
	gone, kept string // names; the person is seat 0
	cards      []string
	log        []protocol.LogEvent
	extra      map[string]any // more of the view
}

func (d scrubTable) scrub(t *testing.T, former ...string) (map[string]any, []protocol.LogEvent) {
	t.Helper()
	goneID, keptID := uuid.New(), uuid.New()
	var cards []any
	for _, c := range d.cards {
		cards = append(cards, map[string]any{"instance_id": uuid.NewString(), "name": c, "type_line": "Creature — Angel", "oracle_text": "Angel Al Island a"})
	}
	view := map[string]any{
		"seats":       []any{map[string]any{"id": goneID.String(), "name": d.gone, "game_name": "xx"}, map[string]any{"id": keptID.String(), "name": d.kept}},
		"battlefield": map[string]any{"cards": cards},
		"log":         d.log,
	}
	for k, v := range d.extra {
		view[k] = v
	}
	raw, err := json.Marshal(map[string]any{"seq": 1, "game": view})
	if err != nil {
		t.Fatal(err)
	}
	s := newScrubber([]uuid.UUID{goneID}, deleted, former...)
	out, _, err := s.line(raw)
	if err != nil {
		t.Fatal(err)
	}
	again, changed, err := s.line(out)
	if err != nil || changed {
		t.Errorf("a second scrub changed it again (%v): %s", err, again)
	}
	var back struct {
		Game struct {
			Log []protocol.LogEvent `json:"log"`
		} `json:"game"`
	}
	var doc map[string]any
	if err := json.Unmarshal(out, &back); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	return doc["game"].(map[string]any), back.Game.Log
}

func TestScrubLogLines(t *testing.T) {
	seat := func(i int) *int { return &i }
	type entry = protocol.LogEvent
	for name, c := range map[string]struct {
		gone, kept string
		cards      []string
		in         entry
		want       string
	}{
		"the actor": {"Persephone", "Bo", nil,
			entry{Kind: protocol.LogDraw, Seat: 0, Amount: 1, Text: "Persephone drew a card"}, "Deleted player drew a card"},
		"the target": {"Persephone", "Bo", nil,
			entry{Kind: protocol.LogAttack, Seat: 1, TargetSeat: seat(0), CardID: "c", Text: "Grizzly Bears attacks Persephone"}, "Grizzly Bears attacks Deleted player"},
		"part of the other player's name": {"Al", "Al Bundt", nil,
			entry{Kind: protocol.LogActivateAcross, Seat: 1, TargetSeat: seat(0), CardID: "c", Text: "Al Bundt activated Al's Mox"}, "Al Bundt activated Deleted player's Mox"},
		"the other player, whose name holds theirs": {"Al", "Al Bundt", nil,
			entry{Kind: protocol.LogDraw, Seat: 1, Amount: 1, Text: "Al Bundt drew a card"}, "Al Bundt drew a card"},
		"part of a card's name": {"Serra", "Bo", []string{"Serra Angel"},
			entry{Kind: protocol.LogCast, Seat: 0, CardID: "c", Text: "Serra cast Serra Angel"}, "Deleted player cast Serra Angel"},
		"a card's whole name": {"Island", "Bo", []string{"Island"},
			entry{Kind: protocol.LogDiscard, Seat: 0, CardID: "c", Text: "Island discarded Island"}, "Deleted player discarded Island"},
		"the card alone": {"Island", "Bo", []string{"Island"},
			entry{Kind: protocol.LogZone, Seat: 1, CardID: "c", NewZone: "exile", Text: "Island was exiled"}, "Island was exiled"},
		"one letter": {"a", "Bo", nil,
			entry{Kind: protocol.LogDraw, Seat: 0, Amount: 1, Text: "a drew a card"}, "Deleted player drew a card"},
		"quotes and accents": {`Zoë "Z" O'Dell`, "Bo", nil,
			entry{Kind: protocol.LogLife, Seat: 0, Amount: 2, Text: `Zoë "Z" O'Dell gained 2 life`}, "Deleted player gained 2 life"},
		"two seats called the same, this one": {"Sam", "Sam", nil,
			entry{Kind: protocol.LogClashWon, Seat: 0, TargetSeat: seat(1), CardID: "c", Text: "Sam won the clash with Sam (Lash Out)"}, "Deleted player won the clash with Sam (Lash Out)"},
		"two seats called the same, the other one": {"Sam", "Sam", nil,
			entry{Kind: protocol.LogDraw, Seat: 1, Amount: 1, Text: "Sam drew a card"}, "Sam drew a card"},
		"in the words of a loop": {"Persephone", "Bo", nil,
			entry{Kind: protocol.LogLoop, Seat: 1, Label: "proposed. Persephone: library -3; Bo: life +1", Text: "Bo proposed. Persephone: library -3; Bo: life +1"},
			"Bo proposed. Deleted player: library -3; Bo: life +1"},
		"in a vote, by a name two seats have": {"Sam", "Sam", nil,
			entry{Kind: protocol.LogVote, Seat: 1, CardID: "c", Choice: "Sam", Text: "Sam voted for Sam (Mob Verdict)"}, "Sam voted for a player (Mob Verdict)"},
		"in the votes": {"Persephone", "Bo", nil,
			entry{Kind: protocol.LogVotesRevealed, Seat: -1, CardID: "c", Seats: []int{0, 1}, Votes: []string{"Bo", "Persephone"}, Text: "Votes revealed (Mob Verdict): Persephone for Bo, Bo for Persephone"},
			"Votes revealed (Mob Verdict): Deleted player for Bo, Bo for Deleted player"},
		"an older server's words, about them": {"Persephone", "Bo", nil,
			entry{Kind: protocol.LogDraw, Seat: 0, Amount: 1, Text: "Persephone takes 1 card"}, "Deleted player takes 1 card"},
		"an older server's words, unclear": {"Persephone", "Bo", nil,
			entry{Kind: protocol.LogDraw, Seat: 1, Amount: 1, Text: "Bo looks at Persephone"}, lineNotShown},
		"a card nobody can vouch for": {"Serra", "Bo", nil,
			entry{Kind: protocol.LogCast, Seat: 1, CardID: "c", Text: "Bo cast Serra Paragon"}, lineNotShown},
	} {
		t.Run(name, func(t *testing.T) {
			c.in.Seq = 7
			_, log := scrubTable{gone: c.gone, kept: c.kept, cards: c.cards, log: []entry{c.in}}.scrub(t)
			if len(log) != 1 || log[0].Text != c.want {
				t.Errorf("%q\n became %q\n    want %q", c.in.Text, log[0].Text, c.want)
			}
		})
	}
}

// A sentence in a prompt or on the stack does not say which words are a
// name, so there the name is looked for as a whole word.
func TestScrubSentences(t *testing.T) {
	for _, c := range []struct{ gone, kept, key, in, want string }{
		{"Persephone", "Bo", "reason", "Persephone asks you to help pay for Opt", "Deleted player asks you to help pay for Opt"},
		{"Persephone", "Bo", "label", "Attack Persephone", "Attack Deleted player"},
		{"Persephone", "Bo", "label", "Persephone", "Deleted player"},
		{"Persephone", "Bo", "host_name", "Persephone", "Deleted player"},
		{"Persephone", "Bo", "net", "Persephone's life", "Deleted player's life"},
		{"Al", "Alan", "label", "Attack Alan", "Attack Alan"},
		{"Al", "Al Bundt", "label", "Al Bundt or Al", "Al Bundt or Deleted player"},
		{"Serra", "Bo", "label", "Serra Angel — flying", "Serra Angel — flying"},
		{"Sam", "Sam", "label", "Attack Sam", "Attack a player"},
		{"A", "Bo", "label", "Choose A creature", lineNotShown},
		// Not words: an identifier and card data that happen to match.
		{"damage", "Bo", "kind", "damage", "damage"},
		{"Angel", "Bo", "type_line", "Creature — Angel", "Creature — Angel"},
		{"Angel", "Bo", "subtypes", "Angel", "Angel"},
	} {
		view, _ := scrubTable{gone: c.gone, kept: c.kept, cards: []string{"Serra Angel"}, extra: map[string]any{"prompt": map[string]any{c.key: c.in}}}.scrub(t)
		if got := view["prompt"].(map[string]any)[c.key]; got != c.want {
			t.Errorf("%s, %s: %q became %q, want %q", c.gone, c.key, c.in, got, c.want)
		}
		seats := view["seats"].([]any)
		if g := seats[0].(map[string]any); g["name"] != deleted || g["game_name"] != nil {
			t.Errorf("the person's seat = %v", g)
		}
		if k := seats[1].(map[string]any)["name"]; k != c.kept {
			t.Errorf("the other seat became %q", k)
		}
	}
}

// A name that changed during the game: a line is written with the name the
// seat had on that frame, and the engine's words with the one before it.
func TestScrubReachesANameFromBeforeAChange(t *testing.T) {
	gone := uuid.New()
	frame := func(name, text string) string {
		b, _ := json.Marshal(map[string]any{"game": map[string]any{
			"seats": []any{map[string]any{"id": gone.String(), "name": name}},
			"log":   []any{map[string]any{"seq": 1, "kind": "loop", "seat": 0, "label": "met Persephone", "text": text}},
		}})
		return string(b)
	}
	s := newScrubber([]uuid.UUID{gone}, deleted)
	var out strings.Builder
	in := frame("Persephone", "Persephone met Persephone") + "\n" + frame("Kore", "Kore met Persephone") + "\n" + frame(deleted, deleted+" met Persephone") + "\n"
	if _, err := s.lines(&out, strings.NewReader(in), false); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); strings.Contains(got, "Persephone") || strings.Contains(got, "Kore") || strings.Count(got, `"text":"Deleted player met Deleted player"`) != 3 {
		t.Errorf("got %s", got)
	}
}
