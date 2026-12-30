package protocol

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// signature_for_view_test.go: #10199 (ADR 0249 §8). A partner Oathbreaker
// deck's two signature spells each name their own Oathbreaker on the
// wire, so the board can pair them; a one-Oathbreaker deck's spell names
// none.

func signatureForTestDeck(prefix string, partner bool) []game.Card {
	card := func(name, typeLine, colour string) game.Card {
		c := game.NewCommander(prefix+name, uuid.Nil)
		c.TypeLine = typeLine
		c.ManaCost = "{1}"
		c.ColorIdentity = []string{colour}
		if typeLine != "Instant" {
			c.StartingLoyalty = 3
		}
		return c
	}
	deck := []game.Card{
		card("Will Kenrith", "Legendary Planeswalker — Will", "U"),
		card("Lightning Bolt", "Instant", "R"),
	}
	if partner {
		// Listed blue walker, red spell, red walker, blue spell: the
		// pairing comes from colour identity, not from the order.
		deck = append(deck,
			card("Rowan Kenrith", "Legendary Planeswalker — Rowan", "R"),
			card("Brainstorm", "Instant", "U"))
	} else {
		deck[1].ColorIdentity = []string{"U"}
	}
	for i := len(deck); i < game.OathbreakerDeckSize; i++ {
		deck = append(deck, game.NewCard(fmt.Sprintf("%sFiller %d", prefix, i), uuid.Nil))
	}
	return deck
}

func TestPartnerSignatureSpellsNameTheirOwnOathbreaker(t *testing.T) {
	g := game.NewGame()
	f := game.FormatOathbreaker
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{Format: &f}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	me, err := g.AddPlayer("P1", signatureForTestDeck("", true))
	if err != nil {
		t.Fatalf("AddPlayer: %v", err)
	}
	them, err := g.AddPlayer("P2", signatureForTestDeck("Their ", false))
	if err != nil {
		t.Fatalf("AddPlayer: %v", err)
	}
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatalf("Start: %v", err)
	}

	byName := func(v GameView, seat, name string) CardView {
		t.Helper()
		for _, s := range v.Seats {
			if s.ID != seat {
				continue
			}
			for _, c := range s.Command.Cards {
				if c.Name == name {
					return c
				}
			}
		}
		t.Fatalf("no %s in %s's command zone", name, seat)
		return CardView{}
	}
	// The owner, the opponent and a spectator all see the pairing: the
	// command zone is public.
	for _, viewer := range []string{me.ID.String(), them.ID.String(), SpectatorViewerID} {
		v := ViewOfGameFor(g, viewer)
		will := byName(v, me.ID.String(), "Will Kenrith")
		rowan := byName(v, me.ID.String(), "Rowan Kenrith")
		bolt := byName(v, me.ID.String(), "Lightning Bolt")
		storm := byName(v, me.ID.String(), "Brainstorm")
		if !bolt.IsSignatureSpell || !storm.IsSignatureSpell {
			t.Fatalf("viewer %s: the spells aren't marked signature spells", viewer)
		}
		if bolt.SignatureFor != rowan.InstanceID {
			t.Errorf("viewer %s: Lightning Bolt names %q, want Rowan %q", viewer, bolt.SignatureFor, rowan.InstanceID)
		}
		if storm.SignatureFor != will.InstanceID {
			t.Errorf("viewer %s: Brainstorm names %q, want Will %q", viewer, storm.SignatureFor, will.InstanceID)
		}
		if bolt.SignatureForName != "Rowan Kenrith" || storm.SignatureForName != "Will Kenrith" {
			t.Errorf("viewer %s: the spells name %q and %q, want Rowan Kenrith and Will Kenrith", viewer, bolt.SignatureForName, storm.SignatureForName)
		}
		if will.SignatureFor != "" || rowan.SignatureFor != "" {
			t.Errorf("viewer %s: an Oathbreaker names a signature: %q %q", viewer, will.SignatureFor, rowan.SignatureFor)
		}
		// One Oathbreaker: nothing to pair.
		if got := byName(v, them.ID.String(), "Their Lightning Bolt").SignatureFor; got != "" {
			t.Errorf("viewer %s: a one-Oathbreaker deck's spell names %q", viewer, got)
		}
	}
}
