package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/deckprofile"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/model"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/suite"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"
)

// suite_own_deck_9999_test.go: a position that carries its seat's own
// decklist (own_deck, #8457) is rendered and asked with that list, not
// with the --deck profile (#9999). The fixture is the suite's esper-control
// window holding Diabolic Tutor.

const ownDeckDir = "../../internal/aiseat/suite/testdata/owndeck"

func loadOwnDeckPosition(t *testing.T) suite.Position {
	t.Helper()
	ps, err := suite.Load(ownDeckDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range ps {
		if len(p.OwnDeck) > 0 {
			return p
		}
	}
	t.Fatalf("no position in %s carries own_deck", ownDeckDir)
	return suite.Position{}
}

// profileOnly are the --deck profile's cards that the position's own
// list does not hold: none of them may reach a prompt about it.
func profileOnly(t *testing.T, p suite.Position, deck string) []string {
	t.Helper()
	d, ok := decks.Lookup(deck)
	if !ok {
		t.Fatalf("no deck %s", deck)
	}
	own := map[string]bool{}
	for _, c := range p.OwnDeck {
		own[c.Name] = true
	}
	var out []string
	for _, c := range d.Cards() {
		if !own[c.Name] && !strings.Contains(c.Name, "Mountain") {
			out = append(out, c.Name)
		}
	}
	if len(out) == 0 {
		t.Fatalf("%s shares every card with the position's list", deck)
	}
	return out
}

func TestSuiteRenderShowsThePositionsOwnDeck(t *testing.T) {
	p := loadOwnDeckPosition(t)
	cfg := model.DefaultConfig()
	cfg.Deck = renderProfile(nil, p, "mono-red-aggro")
	var b bytes.Buffer
	if err := suite.Render(&b, p, cfg); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if !strings.Contains(out, "YOUR DECK: "+deckprofile.OwnDeckName) {
		t.Errorf("the deck block does not name the seat's own list:\n%s", out)
	}
	for _, c := range p.OwnDeck {
		line := "- " + c.Name
		if c.Count > 1 {
			line = "- " + strconv.Itoa(c.Count) + "× " + c.Name
		}
		if !strings.Contains(out, line) {
			t.Errorf("own_deck card %q is not in the deck block as %q", c.Name, line)
		}
	}
	for _, name := range profileOnly(t, p, "mono-red-aggro") {
		if strings.Contains(out, "- "+name+"\n") || strings.Contains(out, "- "+name+" ") {
			t.Errorf("the --deck profile's %q is in the deck block of a position with its own list", name)
		}
	}

	// Without own_deck the render is the --deck profile, as before.
	p.OwnDeck = nil
	if got := renderProfile(nil, p, "mono-red-aggro"); got.Name == deckprofile.OwnDeckName || len(got.Cards) == 0 {
		t.Errorf("a position without own_deck renders %q, want the --deck profile", got.Name)
	}
}

// A model tier asks the position with its own list in the prompt's deck
// block (suite.RunOptions.PolicyFor), not the --deck profile's.
func TestSuiteRunAsksAModelTierWithThePositionsOwnDeck(t *testing.T) {
	t.Setenv("CMDCTRL_BOT_MAX_THINK", "")
	t.Setenv("CMDCTRL_OPENAI_ENDPOINT", "http://review.invalid")
	t.Setenv("CMDCTRL_BOT_MODEL", "review-model")
	t.Setenv("CMDCTRL_SCRYFALL_DUMP", "")
	var (
		mu     sync.Mutex
		bodies []string
	)
	previous := http.DefaultTransport
	http.DefaultTransport = deadlineCaptureTransport(func(r *http.Request) (*http.Response, error) {
		blob, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, string(blob))
		mu.Unlock()
		return &http.Response{
			StatusCode: 200,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"0"},"finish_reason":"stop"}]}`)),
		}, nil
	})
	t.Cleanup(func() { http.DefaultTransport = previous })

	opts, err := parseSuiteRun([]string{"--policy", "strong", "--deck", "mono-red-aggro"})
	if err != nil {
		t.Fatal(err)
	}
	policy, _, policyFor, err := buildSuitePolicyFor(os.Stdout, opts)
	if err != nil {
		t.Fatal(err)
	}
	if policyFor == nil {
		t.Fatal("a model tier has no PolicyFor")
	}
	p := loadOwnDeckPosition(t)
	suite.Run(context.Background(), []suite.Position{p}, policy, suite.RunOptions{MaxThink: opts.MaxThink, PolicyFor: policyFor})
	mu.Lock()
	defer mu.Unlock()
	if len(bodies) == 0 {
		t.Fatal("the model was never asked the position")
	}
	for _, body := range bodies {
		if !strings.Contains(body, deckprofile.OwnDeckName) {
			t.Errorf("the prompt's deck block is not the seat's own list")
		}
		for _, name := range profileOnly(t, p, "mono-red-aggro") {
			if strings.Contains(body, "- "+name) {
				t.Errorf("the prompt holds the --deck profile's %q", name)
			}
		}
	}

	// Not a model tier: nothing to swap.
	hopts, _ := parseSuiteRun([]string{"--policy", "heuristic"})
	if _, _, f, err := buildSuitePolicyFor(os.Stdout, hopts); err != nil || f != nil {
		t.Errorf("heuristic: PolicyFor %v, err %v; want nil, nil", f != nil, err)
	}
}
