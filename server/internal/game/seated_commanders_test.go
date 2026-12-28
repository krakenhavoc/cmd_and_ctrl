package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/google/uuid"
)

// seated_commanders_test.go is #9751: a restored game still says which
// commanders each deck was seated with, wherever the cards have gone.

// partnersTable starts a game of n seats, each with a partner pair, on
// printings of their own.
func partnersTable(t *testing.T, n int, settings func(*Game)) *Game {
	t.Helper()
	g := NewGame()
	if settings != nil {
		settings(g)
	}
	for i := range n {
		name := string(rune('A' + i))
		var deck []Card
		for _, half := range []string{" First", " Second"} {
			c := NewCommander(name+half, uuid.Nil)
			c.TypeLine = "Legendary Creature — Human"
			c.Power, c.Toughness = 2, 2
			c.ScryfallID = uuid.NewString()
			deck = append(deck, c)
		}
		for range 20 {
			deck = append(deck, NewCard("Filler", uuid.Nil))
		}
		if _, err := g.AddPlayer(name, deck); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.StartWithSource(rand.NewPCG(97, 51)); err != nil {
		t.Fatal(err)
	}
	return g
}

// restored is g written to disk and read back.
func restored(t *testing.T, g *Game) *Game {
	t.Helper()
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var s GameSnapshot
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	r, err := s.Restore()
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func checkSeated(t *testing.T, g *Game, want map[uuid.UUID][]SeatedCommander) {
	t.Helper()
	for id, w := range want {
		var got []SeatedCommander
		for _, c := range g.CommandersOf(id) {
			if !c.CommanderForEffect() {
				t.Errorf("%s is not marked a commander", c.Name)
			}
			got = append(got, SeatedCommander{Name: c.Name, ScryfallID: c.ScryfallID})
		}
		if !slices.Equal(got, w) {
			t.Errorf("commanders %+v, want %+v", got, w)
		}
	}
}

// seatedNow is what CommandersOf says as the game begins, checked to be
// each deck's pair in order.
func seatedNow(t *testing.T, g *Game) map[uuid.UUID][]SeatedCommander {
	t.Helper()
	out := map[uuid.UUID][]SeatedCommander{}
	for _, p := range g.Seats {
		cards := g.CommandersOf(p.ID)
		if len(cards) != 2 || cards[0].Name != p.Name+" First" || cards[1].Name != p.Name+" Second" || cards[0].ScryfallID == "" {
			t.Fatalf("%s starts with %+v", p.Name, cards)
		}
		for _, c := range cards {
			out[p.ID] = append(out[p.ID], SeatedCommander{Name: c.Name, ScryfallID: c.ScryfallID})
		}
	}
	return out
}

func TestCommandersOfAPlayerWhoLeftComeBackWithTheGame(t *testing.T) {
	for name, tc := range map[string]struct {
		seats    int
		settings func(*Game)
	}{
		"free for all": {4, nil},
		"emperor":      {6, func(g *Game) { g.Settings.Emperor = true }},
		"two-headed":   {4, func(g *Game) { g.Settings.TwoHeadedGiant = true }},
	} {
		t.Run(name, func(t *testing.T) {
			g := partnersTable(t, tc.seats, tc.settings)
			want := seatedNow(t, g)
			if err := g.Concede(g.Seats[0].ID); err != nil {
				t.Fatal(err)
			}
			if !g.Seats[0].Eliminated {
				t.Fatal("the player is still in")
			}
			checkSeated(t, restored(t, g), want)
			// And once more, from the game that came back.
			checkSeated(t, restored(t, restored(t, g)), want)
		})
	}
}

func TestCommandersOfAPhasedOutCommanderComeBackWithTheGame(t *testing.T) {
	for name, settings := range map[string]func(*Game){
		"free for all": nil,
		"two-headed":   func(g *Game) { g.Settings.TwoHeadedGiant = true },
	} {
		t.Run(name, func(t *testing.T) {
			g := partnersTable(t, 4, settings)
			want := seatedNow(t, g)
			p := g.Seats[0]
			phaseOutFirstCommander(t, g, p)
			r := restored(t, g)
			if r.PhasedOut.Size() != 1 {
				t.Fatal("nothing is phased out in the restored game")
			}
			checkSeated(t, r, want)

			// Read from the cards, as a file from before the field is.
			p = r.playerByIDLocked(p.ID)
			p.SeatedCommanders = nil
			var names []string
			for _, c := range r.CommandersOf(p.ID) {
				names = append(names, c.Name)
			}
			slices.Sort(names)
			if !slices.Equal(names, []string{"A First", "A Second"}) {
				t.Errorf("read from the cards: %q", names)
			}
			// Only one every player knows.
			r.PhasedOut.Cards[0].KnownBy = map[uuid.UUID]bool{p.ID: true}
			if got := r.CommandersOf(p.ID); len(got) != 1 || got[0].Name != "A Second" {
				t.Errorf("a phased-out card not every player knows was named: %+v", got)
			}
		})
	}
}

// phaseOutFirstCommander puts p's first commander onto the battlefield and
// phases it out.
func phaseOutFirstCommander(t *testing.T, g *Game, p *Player) {
	t.Helper()
	id := p.Command.Cards[0].InstanceID
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneCommand, Owner: p.ID}, ZoneRef{Kind: ZoneBattlefield}, id); err != nil {
		t.Fatal(err)
	}
	g.WithWriteLock(func() {
		if err := g.PhaseOutForEffect(uuid.Nil, id); err != nil {
			t.Error(err)
		}
	})
}

// An Oathbreaker's signature spell is not a commander (#8972).
func TestSeatedCommandersLeaveOutASignatureSpell(t *testing.T) {
	g := newOathbreakerTable(t)
	p := g.Seats[1]
	ob, _ := commandCards(t, p)
	want := map[uuid.UUID][]SeatedCommander{p.ID: {{Name: ob.Name, ScryfallID: ob.ScryfallID}}}
	checkSeated(t, g, want)
	if err := g.Concede(p.ID); err != nil {
		t.Fatal(err)
	}
	checkSeated(t, restored(t, g), want)
}

// A table that keeps commanders secret has none written down.
func TestSeatedCommandersAreOnlyPublicOnes(t *testing.T) {
	prev := CatalogSecretCommanders
	CatalogSecretCommanders = func(key string) bool { return key == "keeps-them-secret" }
	t.Cleanup(func() { CatalogSecretCommanders = prev })
	g := NewGame()
	for _, name := range []string{"A", "B", "C"} {
		deck := []Card{NewCommander(name+"'s Commander", uuid.Nil)}
		for range 20 {
			deck = append(deck, NewCard("Filler", uuid.Nil))
		}
		if name == "A" {
			deck = append(deck, Card{InstanceID: uuid.New(), Name: "Conspiracy", TypeLine: "Conspiracy", OracleID: "keeps-them-secret", IsSideboard: true})
		}
		if _, err := g.AddPlayer(name, deck); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.StartWithSource(rand.NewPCG(97, 51)); err != nil {
		t.Fatal(err)
	}
	b := g.Seats[1].ID
	if got := g.CommandersOf(b); len(got) != 1 {
		t.Errorf("read from the cards: %+v", got)
	}
	if err := g.Concede(b); err != nil {
		t.Fatal(err)
	}
	r := restored(t, g)
	for _, p := range r.Seats {
		if p.SeatedCommanders != nil {
			t.Errorf("%s: %+v written down", p.Name, p.SeatedCommanders)
		}
	}
	if got := r.CommandersOf(b); got != nil {
		t.Errorf("a player who left is said to have had %+v", got)
	}
}
