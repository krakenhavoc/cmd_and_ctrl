package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_damage_test.go is Config.PriceTriggerDamage (#9418) on the window
// of arena seed 9410020, turn 9: Boros Reckoner was dealt 2, and Nissa, Who
// Shakes the World is on 1 loyalty. The recorded prompt carried no amount,
// so the one the view now sends is added.

const reckonerWindow = "testdata/9418-reckoner-two.json.gz"

func TestReckonerFinishesThePlaneswalker(t *testing.T) {
	in := loadTestdataInput(t, reckonerWindow)
	in.View.PendingChoices[0].TriggerDamage = 2
	if got := windowPick(t, in, func(c *Config) { c.PriceTriggerDamage = false }); !strings.HasSuffix(got, "targeting Brightcap Badger") {
		t.Errorf("with the switch off chose %q; the test shows no difference", got)
	}
	if got := windowPick(t, in, nil); !strings.HasSuffix(got, "targeting Nissa, Who Shakes the World") {
		t.Errorf("chose %q; 2 damage kills Nissa and not the 3/4", got)
	}
}

// Without an amount on the prompt the pick is priced as before.
func TestAPromptWithNoAmountIsPricedAsBefore(t *testing.T) {
	in := loadTestdataInput(t, reckonerWindow)
	if got := windowPick(t, in, nil); !strings.HasSuffix(got, "targeting Brightcap Badger") {
		t.Errorf("chose %q, want the recorded pick", got)
	}
}

// The amount decides: enough damage ends the opponent on 18, and does so
// from the graveyard too, with the row's reflected-damage guess unused.
func TestReckonerDamageIsReadExactly(t *testing.T) {
	in := loadTestdataInput(t, reckonerWindow)
	ch := &in.View.PendingChoices[0]
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	badger := []targetRef{{Kind: "card", ID: bfCard(t, in, "Brightcap Badger").InstanceID}}
	price := func(n int, ts []targetRef) float64 {
		t.Helper()
		ch.TriggerDamage = n
		v, ok := p.triggerDamageValue(st, ch, ts)
		if !ok {
			t.Fatalf("%d damage is not priced", n)
		}
		return v
	}
	if chip, kill := price(3, badger), price(4, badger); chip >= kill/2 {
		t.Errorf("3 damage at a 3/4 is worth %.2f and 4 damage %.2f, want a chip and a kill", chip, kill)
	}
	for _, s := range in.View.Seats {
		if s.ID == st.me || s.Life <= 0 {
			continue
		}
		seat := []targetRef{{Kind: "player", ID: s.ID}}
		if v := price(s.Life, seat); v < p.cfg.LethalBonus {
			t.Errorf("%d damage at %s on %d is worth %.2f, want a kill", s.Life, s.Name, s.Life, v)
		}
		if v := price(s.Life-1, seat); v >= p.cfg.LethalBonus {
			t.Errorf("%d damage at %s on %d is worth %.2f, a kill it is not", s.Life-1, s.Name, s.Life, v)
		}
	}
	// It is not the bot's own trigger: no opinion.
	src := bfCard(t, in, "Boros Reckoner")
	src.Controller = in.View.Seats[0].ID
	if src.Controller == st.me {
		t.Fatal("seat 0 is the bot")
	}
	other := p.newState(in)
	if _, ok := p.triggerDamageValue(other, &protocol.PendingChoiceView{Source: src.InstanceID, TriggerDamage: 4}, badger); ok {
		t.Error("priced another player's trigger as the bot's own")
	}
}

func TestTriggerDamageSwitchesAreOffInTheBaseline(t *testing.T) {
	if c := DefaultConfig(); !c.PriceTriggerDamage || !c.DeclaredThreatensAreBrief {
		t.Error("want both on in DefaultConfig")
	}
	if c := BaselineConfig(); c.PriceTriggerDamage || c.DeclaredThreatensAreBrief {
		t.Error("want both off in BaselineConfig")
	}
}
