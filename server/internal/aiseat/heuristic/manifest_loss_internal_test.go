package heuristic

import (
	"math"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// The price of a manifest from hand (manifestLoss) is what the answer the
// pick takes gives up (valueKeptInHand), for one card and for two.
func TestManifestLossIsWhatThePickGivesUp(t *testing.T) {
	cfg := DefaultConfig()
	card := func(id, name, typeLine, cost string, size int) protocol.CardView {
		return protocol.CardView{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, Power: size, Toughness: size}
	}
	hand := []protocol.CardView{
		card("dragon", "Dragon", "Creature — Dragon", "{4}{R}{R}", 6),
		card("bear", "Bear", "Creature — Bear", "{1}{G}", 2),
		card("bolt", "Bolt", "Instant", "{R}", 0),
		card("wind", "Wind", "Sorcery", "{7}{B}{B}", 0),
		card("land", "Forest", "Basic Land — Forest", "", 0),
	}
	for drop := range len(hand) + 1 {
		held := append([]protocol.CardView(nil), hand...)
		if drop < len(hand) {
			held = append(held[:drop], held[drop+1:]...)
		}
		view := &protocol.GameView{Seats: []protocol.PlayerView{{ID: "me", Life: 40}}}
		view.Seats[0].Hand.Cards = held
		st := &state{me: "me", w: cfg.Weights, view: view, seat: &view.Seats[0], bf: map[string]*protocol.CardView{}}
		ch := &protocol.PendingChoiceView{FromPlayer: "me", ChooseDestination: chooseManifest, Options: held}
		none, ok := st.valueKeptInHand(cfg, ch, nil)
		if !ok {
			t.Fatal("the pick has no opinion about the bot's own hand")
		}
		best := map[int]float64{1: math.Inf(-1), 2: math.Inf(-1)}
		for i := range held {
			v, _ := st.valueKeptInHand(cfg, ch, []string{held[i].InstanceID})
			best[1] = max(best[1], v)
			for j := range i {
				v, _ := st.valueKeptInHand(cfg, ch, []string{held[i].InstanceID, held[j].InstanceID})
				best[2] = max(best[2], v)
			}
		}
		for n, kept := range best {
			got, loss := st.manifestLoss(cfg, n, nil)
			if got != n || math.Abs(loss-(none-kept)) > 1e-9 {
				t.Errorf("hand %d, %d cards: price %d at %.3f, the pick gives up %.3f", drop, n, got, loss, none-kept)
			}
		}
	}
}
