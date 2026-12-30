package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_keyword_attacker_pump_8852_test.go — #8852's last
// rows: Kangee, Sky Warden's "attacking creatures with flying get +2/+0"
// and Telim'Tor's "all attacking creatures with flanking get +1/+1" were
// a Do(BoostUntilEOT{Match: …}) with no footprint, so each asked "The game
// can't yet compare X's trigger with the others" beside every other
// trigger in its batch. Each now declares FootprintPumpEachCreature with
// Attacking and WithKeyword. The step reads a keyword, so a keyword grant
// beside it, a static that could change a keyword, and a token that joins
// the attackers still make the batch ask.

const (
	k8852Kangee     = "6a344d2e-fbd7-4ff9-9e2a-97ae69d60c66"
	k8852TelimTor   = "b13a723d-80a9-4116-9857-baf3b373f87a"
	k8852Levitation = "94b703c4-5584-4913-8365-7e9f2f535c2d"
)

func (b *e8489Board) kangee() uuid.UUID {
	return b.push("Kangee, Sky Warden", "Legendary Creature — Bird Wizard", k8852Kangee, 3, 3, "flying", "vigilance")
}

func (b *e8489Board) telimTor() uuid.UUID {
	return b.push("Telim'Tor", "Legendary Creature — Human Knight", k8852TelimTor, 2, 2, game.KeywordFlanking)
}

func TestKeywordAttackerPumpRowsDeclareTheirSet(t *testing.T) {
	for _, c := range []struct{ name, oracle, keyword string }{
		{"Kangee, Sky Warden", k8852Kangee, "flying"},
		{"Telim'Tor", k8852TelimTor, game.KeywordFlanking},
	} {
		found := false
		for _, r := range game.CatalogTriggers(c.oracle) {
			for _, s := range r.Footprint {
				if s.Kind == game.FootprintPumpEachCreature && s.Attacking && s.WithKeyword == c.keyword {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("%s: no row declares FootprintPumpEachCreature{Attacking, WithKeyword: %q}", c.name, c.keyword)
		}
	}
}

// Kangee, Telim'Tor and Iroh attack together: three pumps that lower
// nothing add the same in either order, and each keyword set is read as
// its trigger resolves.
func TestKangeeBesideTelimTorAndIrohDoesNotAsk(t *testing.T) {
	b := e8489New(t, 0)
	kangee, telim, iroh := b.kangee(), b.telimTor(), b.iroh()
	if c := b.attack(t, nil, kangee, telim, iroh); c != nil {
		t.Fatalf("Kangee beside Telim'Tor and Iroh asked: %q", c.TriggerOrderWhy)
	}
	b.settle(t)
	for _, w := range []struct {
		name string
		id   uuid.UUID
		want int
	}{
		{"Kangee", kangee, 6},   // 3, +2 for flying, +1 Iroh
		{"Telim'Tor", telim, 4}, // 2, +1 for flanking, +1 Iroh
		{"Iroh", iroh, 3},       // 2, +1 Iroh
	} {
		if p := n8852Power(t, b, w.id); p != w.want {
			t.Errorf("%s's power is %d, want %d", w.name, p, w.want)
		}
	}
}

// Satya's token copy of Kangee enters tapped and attacking, with flying:
// Kangee's set grows by it only if Satya resolves first, so the batch
// still asks, and not as an undescribed row.
func TestKangeeBesideSatyasCopyStillAsks(t *testing.T) {
	b := e8489New(t, 0)
	kangee := b.kangee()
	satya := b.satya()
	c := b.attack(t, []uuid.UUID{kangee}, kangee, satya)
	if c == nil {
		t.Fatal("Kangee beside Satya's attacking token copy of it did not ask")
	}
	if strings.Contains(c.TriggerOrderWhy, "can't yet compare") && strings.Contains(c.TriggerOrderWhy, "Kangee") {
		t.Errorf("asked as undescribed: %q", c.TriggerOrderWhy)
	}
}

// Salvation Colossus gives the other attackers indestructible: a keyword
// grant beside a step that reads which attackers have flying still asks.
func TestKangeeBesideAKeywordGrantStillAsks(t *testing.T) {
	b := e8489New(t, 0)
	kangee, col := b.kangee(), b.colossus()
	if c := b.attack(t, nil, kangee, col); c == nil {
		t.Fatal("Kangee beside Salvation Colossus's keyword grant did not ask")
	}
}

// Levitation's "creatures you control have flying" is a static that could
// change which attackers have flying partway through the batch, so
// Kangee's step is refused and the batch asks, naming Kangee.
func TestKangeeUnderAKeywordStaticStillAsks(t *testing.T) {
	b := e8489New(t, 0)
	effectstest.M3cb1Push(b.g, b.me.ID, game.Card{Name: "Levitation", TypeLine: "Enchantment", OracleID: k8852Levitation})
	kangee, iroh := b.kangee(), b.iroh()
	c := b.attack(t, nil, kangee, iroh)
	if c == nil {
		t.Fatal("Kangee beside Iroh under Levitation did not ask")
	}
	if !strings.Contains(c.TriggerOrderWhy, "Kangee") {
		t.Errorf("the prompt doesn't name Kangee: %q", c.TriggerOrderWhy)
	}
}
