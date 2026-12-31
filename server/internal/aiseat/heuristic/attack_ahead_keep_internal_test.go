package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// aetherizeAheadWindow is look51's seed 510002003, round 11, seq 2106
// (#10413): esper-control on 5 life, no creatures, 5 mana open, Aetherize,
// Murder and Swords to Plowshares in hand, in heuristic0's precombat main
// with heuristic0's six untapped Cat Warriors and Bloodghast. On the
// stack, heuristic0's Assassin's Trophy at dimir-ninjas' Mist-Syndicate
// Naga and dimir's An Offer You Can't Refuse at the Trophy.
func aetherizeAheadWindow(t *testing.T) aiseat.Input {
	t.Helper()
	in := loadWindow(t, "look51-aetherize-murder")
	if len(in.View.StackItems) != 2 || in.View.Turn.Step != "precombat_main" {
		t.Fatalf("window: step %q, stack %d", in.View.Turn.Step, len(in.View.StackItems))
	}
	return in
}

// On develop Murder went at the Naga and left Aetherize uncastable; the
// attack that followed killed the bot.
func TestALethalAttackAheadKeepsAetherizesMana(t *testing.T) {
	got := decideLabel(t, DefaultConfig(), aetherizeAheadWindow(t))
	if strings.HasPrefix(got, "Cast Murder") {
		t.Errorf("chose %q, want Aetherize's mana kept for heuristic0's attack", got)
	}
	off := DefaultConfig()
	off.AttackKeepsShield = false
	if got := decideLabel(t, off, aetherizeAheadWindow(t)); !strings.HasPrefix(got, "Cast Murder") {
		t.Errorf("switch off: chose %q, want Murder as before", got)
	}
}

// A take at the active player's own creature shrinks the attack, so it is
// not held back; nor is anything once that player's attackers can't reach
// the bot's life.
func TestALethalAttackAheadLetsATakeAtTheAttackerGo(t *testing.T) {
	in := aetherizeAheadWindow(t)
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	if !p.lethalAttackAhead(st) {
		t.Fatal("want the Cats' attack read as lethal")
	}
	for i, m := range in.Moves {
		if strings.HasPrefix(m.Label, "Cast Murder targeting Cat Warrior") {
			if p.takeStrandsShield(st, in.Moves, i, 2.43) {
				t.Errorf("%q held back, want it free to go", m.Label)
			}
		}
		if m.Label == "Cast Murder targeting Mist-Syndicate Naga" && !p.takeStrandsShield(st, in.Moves, i, 3.52) {
			t.Errorf("%q not held back, want it waiting", m.Label)
		}
	}

	in = aetherizeAheadWindow(t)
	act := in.View.Turn.ActiveSeat
	actID := in.View.Seats[act].ID
	cards := in.View.Battlefield.Cards[:0]
	for _, c := range in.View.Battlefield.Cards {
		if c.Controller == actID && c.Name == "Cat Warrior" {
			continue
		}
		cards = append(cards, c)
	}
	in.View.Battlefield.Cards = cards
	if got := decideLabel(t, DefaultConfig(), in); !strings.HasPrefix(got, "Cast Murder") {
		t.Errorf("no Cats: chose %q, want Murder as before", got)
	}
}
