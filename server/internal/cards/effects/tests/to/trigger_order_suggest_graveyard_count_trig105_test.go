package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_order_suggest_graveyard_count_trig105_test.go — the trig105
// audit of death triggers. A sweeper over Skyfisher Spider and a creature
// that returns itself from the graveyard (undying, persist, Enduring
// Curiosity, Otherworldly Escort, Ashcloud Phoenix) suggested the return
// first. The Spider's "gain 1 life for each creature card in your
// graveyard" is counted as it resolves (CR 608.2h), so it then counted one
// card fewer.

const (
	t105SkyfisherSpider = "67158085-4807-4f0e-8599-c55ec7ec252e"
)

var t105SelfReturners = []struct {
	name, typeLine, oracle string
	p, t                   int
}{
	{"Persistent Constrictor", "Creature — Zombie Snake", "bf0ee9da-6071-440c-9149-d441f730fcfb", 5, 3},
	{"Gleeful Arsonist", "Creature — Human Wizard", "9025b3ce-f6ae-431d-9eb5-02d713b8c9b8", 1, 2},
	{"Enduring Curiosity", "Enchantment Creature — Cat Glimmer", "9d2460c3-8eeb-4f35-b6f6-748c478664c7", 4, 3},
	{"Otherworldly Escort", "Creature — Human Detective", "c0ebc1df-51ea-413b-bb88-7666a53ad783", 4, 3},
	{"Ashcloud Phoenix", "Creature — Phoenix", "fb2d7c3d-b68f-410e-9a73-cfcbfe702ade", 4, 1},
}

func t105Creature(g *game.Game, owner uuid.UUID, name, typeLine, oracle string, p, tough int) uuid.UUID {
	id := effectstest.PushCatalogPermanent(g, owner, name, typeLine, oracle, false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness = p, tough
			}
		}
	})
	return id
}

// Wrath of God over Skyfisher Spider, a creature that comes back by
// itself and a Bear: the suggestion resolves the Spider's count first,
// while all three creature cards are in the graveyard.
func TestSuggestedOrderCountsTheGraveyardBeforeADyingCreatureReturnsItself(t *testing.T) {
	for _, r := range t105SelfReturners {
		t.Run(r.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			for _, p := range g.Seats {
				p.TriggerOrder = game.TriggerOrderAlways
			}
			spider := t105Creature(g, me.ID, "Skyfisher Spider", "Creature — Spider", t105SkyfisherSpider, 3, 3)
			t105Creature(g, me.ID, r.name, r.typeLine, r.oracle, r.p, r.t)
			effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
			effectstest.CastCatalogSpell(t, g, "Wrath of God", "Sorcery", effectstest.WrathOfGodOracle, nil)
			var ch *game.PendingChoice
			for i := 0; i < 16 && ch == nil; i++ {
				if ch = effectstest.TriggerOrderPrompt(g); ch == nil {
					if err := g.PassPriority(); err != nil {
						t.Fatalf("pass: %v", err)
					}
				}
			}
			if ch == nil {
				t.Fatal("the sweeper opened no trigger-order prompt")
			}
			if len(ch.TriggerOrderIDs) != 2 {
				t.Fatalf("%d triggers, want the Spider's and the return", len(ch.TriggerOrderIDs))
			}
			sugg := protocol.SuggestedTriggerOrder(g, ch.ID)
			if len(sugg) != 2 {
				t.Fatalf("suggested %v", sugg)
			}
			first := t105ItemSource(g, sugg[0])
			if first != spider {
				t.Fatalf("suggested %s's trigger first, want Skyfisher Spider's count before %s returns", effectstest.CardByID(g, first).Name, r.name)
			}
			life := me.Life
			if err := g.ResolveTriggerOrder(ch.ID, ch.Chooser, sugg); err != nil {
				t.Fatalf("ResolveTriggerOrder: %v", err)
			}
			t8616Settle(t, g)
			// Spider, the returner and the Bear: 3 life.
			if got := me.Life - life; got != 3 {
				t.Errorf("Skyfisher Spider gained %d life, want 3", got)
			}
			if !effectstest.OnBattlefieldByName(g, r.name) {
				t.Errorf("%s did not return", r.name)
			}
		})
	}
}

func t105ItemSource(g *game.Game, id uuid.UUID) uuid.UUID {
	var src uuid.UUID
	g.ReadSnapshot(func() {
		for _, it := range g.PendingTriggers {
			if it != nil && it.ID == id {
				src = it.SourceCardID
			}
		}
	})
	return src
}

// Chimil, the Inner Sun's end-step discover 5 beside Murmuration's "for
// each spell you've cast this turn": the suggestion discovers first, so
// the spell it casts is counted and a Storm Crow is made.
func TestSuggestedOrderDiscoversBeforeMurmurationCountsYourSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderAlways
		effectstest.AuraSeedLibrary(p, 10)
	}
	chimil := effectstest.PushCatalogPermanent(g, me.ID, "Chimil, the Inner Sun", "Legendary Artifact", "119d9671-61ba-4629-89b1-f94bdec5cb74", false)
	effectstest.PushCatalogPermanent(g, me.ID, "Murmuration", "Enchantment", "84e7be36-b8cd-4111-a91b-3628f421d5d5", false)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	ch := effectstest.TriggerOrderPrompt(g)
	if ch == nil {
		t.Fatal("the end step opened no trigger-order prompt")
	}
	sugg := protocol.SuggestedTriggerOrder(g, ch.ID)
	if len(sugg) != 2 || t105ItemSource(g, sugg[0]) != chimil {
		t.Fatalf("suggested %v, want Chimil's discover first", sugg)
	}
	if err := g.ResolveTriggerOrder(ch.ID, ch.Chooser, sugg); err != nil {
		t.Fatalf("ResolveTriggerOrder: %v", err)
	}
	t105SettleAnswering(t, g)
	if !effectstest.OnBattlefieldByName(g, "Storm Crow") {
		t.Error("Murmuration made no Storm Crow for the discovered spell")
	}
}

// t105SettleAnswering is t8616Settle answering any other prompt with its
// first legal move.
func t105SettleAnswering(t *testing.T, g *game.Game) {
	t.Helper()
	for i := 0; i < 128; i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				if err := g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs); err != nil {
					t.Fatalf("order: %v", err)
				}
			case game.PendingChoiceTriggerPrompt:
				if err := g.ResolveTriggerPrompt(c.ID, c.Chooser, true); err != nil {
					t.Fatalf("prompt: %v", err)
				}
			default:
				moves := legal.EnumerateFor(g, c.Chooser)
				done := false
				for _, mv := range moves {
					if mv.Type == string(actions.TypePassPriority) {
						continue
					}
					if actions.Dispatch(g, actions.Action{Type: actions.Type(mv.Type), Player: mv.Player, Caller: c.Chooser, Params: mv.Params}) == nil {
						done = true
						break
					}
				}
				if !done {
					t.Fatalf("no answer to a %q prompt", c.Kind)
				}
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	t.Fatal("the stack did not settle")
}
