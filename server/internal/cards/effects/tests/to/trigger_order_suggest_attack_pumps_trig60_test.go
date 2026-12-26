package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_order_suggest_attack_pumps_trig60_test.go — trig60: on an
// attack, the prompt's suggested order makes the tokens that enter
// attacking before battle cry pumps the attackers, and resolves battle cry
// and exalted before Krenko, Tin Street Kingpin counts his power. Before,
// the suggestion kept the harvest order and Krenko resolved first, one
// Goblin short.

const (
	trig60HeroOracle   = "454a8902-8120-4373-96ee-bbf352b04e8d"
	trig60KrenkoOracle = "e8065e1d-e937-4b56-8011-78f0d07328a0"
	trig60SquireOracle = "2b8ef83b-1a1d-4299-ab69-e9e296bb224d"
)

// useTrig60AttackText answers oracletext with the cards' printed text, as
// the Scryfall index does in production: the suggestion reads it.
func useTrig60AttackText(t *testing.T) {
	t.Helper()
	texts := map[string][2]string{
		trig60HeroOracle: {"Hero of Bladehold", "Battle cry (Whenever this creature attacks, each other attacking creature gets +1/+0 until end of turn.)\n" +
			"Whenever this creature attacks, create two 1/1 white Soldier creature tokens that are tapped and attacking."},
		trig60KrenkoOracle: {"Krenko, Tin Street Kingpin", "Whenever Krenko attacks, put a +1/+1 counter on it, then create a number of 1/1 red Goblin creature tokens equal to Krenko's power."},
		trig60SquireOracle: {"Akrasan Squire", "Exalted (Whenever a creature you control attacks alone, that creature gets +1/+1 until end of turn.)"},
	}
	oracletext.SetSource(func(id uuid.UUID) (oracletext.Card, bool) {
		c, ok := texts[id.String()]
		if !ok {
			return oracletext.Card{}, false
		}
		return oracletext.Card{Name: c[0], Faces: []oracletext.Face{{Name: c[0], Text: c[1]}}}, true
	})
	t.Cleanup(func() { oracletext.SetSource(nil) })
}

// trig60Suggested returns the open order prompt and its suggested
// resolution order, as labels and as ids.
func trig60Suggested(t *testing.T, g *game.Game) (*game.PendingChoice, []string, []uuid.UUID) {
	t.Helper()
	ch := effectstest.TriggerOrderPrompt(g)
	if ch == nil {
		t.Fatal("the attack triggers did not ask for an order")
	}
	v := protocol.ViewOfGame(g)
	labels := map[string]string{}
	for _, it := range v.PendingTriggers {
		if it.AbilityText == "" && it.Label != "Exalted — +1/+1 until end of turn" {
			t.Fatalf("%q carries no printed text: the test reads nothing", it.Label)
		}
		labels[it.ID] = it.Label
	}
	for _, c := range v.PendingChoices {
		if c.ID != ch.ID.String() {
			continue
		}
		var names []string
		var ids []uuid.UUID
		for _, id := range c.TriggerOrderSuggested {
			names = append(names, labels[id])
			ids = append(ids, uuid.MustParse(id))
		}
		return ch, names, ids
	}
	t.Fatal("the order prompt is not in the view")
	return nil, nil, nil
}

// trig60Resolve answers the prompt with order and passes until the
// stack is empty.
func trig60Resolve(t *testing.T, g *game.Game, ch *game.PendingChoice, order []uuid.UUID) {
	t.Helper()
	if err := g.ResolveTriggerOrder(ch.ID, ch.Chooser, order); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 32 && !effectstest.StackFullyEmpty(g); i++ {
		// Hero asks how many Soldiers attack the player she attacked:
		// both do.
		if c := trig60PayAmount(g); c != nil {
			if err := g.ResolvePayAmount(c.ID, c.Chooser, 2); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
}

func trig60PayAmount(g *game.Game) *game.PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoicePayAmount {
			return c
		}
	}
	return nil
}

func trig60Goblins(g *game.Game, me uuid.UUID) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me && c.IsToken() && c.HasSubtype("Goblin") {
			n++
		}
	}
	return n
}

// Hero of Bladehold and Krenko attack together. Hero's Soldiers enter
// attacking before her battle cry, so they get +1/+0, and the battle cry
// resolves before Krenko counts his power: a +1/+1 counter and the +1/+0
// on a 1/1 Krenko make three Goblins.
func TestTheSuggestionPutsBattleCryAfterItsTokensAndBeforeKrenko(t *testing.T) {
	for _, attackers := range []string{"Hero first", "Krenko first"} {
		t.Run(attackers, func(t *testing.T) {
			useTrig60AttackText(t)
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			hero := effectstest.PushCatalogPermanent(g, me.ID, "Hero of Bladehold", "Creature — Human Knight", trig60HeroOracle, false)
			krenko := effectstest.PushCatalogPermanent(g, me.ID, "Krenko, Tin Street Kingpin", "Legendary Creature — Goblin Warrior", trig60KrenkoOracle, false)
			ids := []uuid.UUID{hero, krenko}
			if attackers == "Krenko first" {
				ids = []uuid.UUID{krenko, hero}
			}
			effectstest.DeclareAttack(t, g, opp.ID, ids...)
			ch, names, order := trig60Suggested(t, g)
			want := []string{
				"Hero of Bladehold — two tapped and attacking 1/1 Soldiers",
				"Hero of Bladehold — battle cry: each other attacking creature gets +1/+0",
				"Krenko, Tin Street Kingpin — +1/+1 counter, then Goblins",
			}
			if len(names) != len(want) {
				t.Fatalf("suggested %q, want %q", names, want)
			}
			for i := range want {
				if names[i] != want[i] {
					t.Fatalf("suggested %q, want %q", names, want)
				}
			}
			trig60Resolve(t, g, ch, order)
			if n := trig60Goblins(g, me.ID); n != 3 {
				t.Errorf("%d Goblins, want 3 (Krenko 1/1, his counter and the battle cry)", n)
			}
			for _, c := range g.Battlefield.Cards {
				if c.Controller == me.ID && c.IsToken() && c.HasSubtype("Soldier") && effectstest.EffectivePower(t, g, c.InstanceID) != 2 {
					t.Errorf("a Soldier has power %d, want 2 with the battle cry", effectstest.EffectivePower(t, g, c.InstanceID))
				}
			}
		})
	}
}

// The order the suggestion replaces: Krenko resolving first counts his
// power before the battle cry, one Goblin short.
func TestKrenkoBeforeTheBattleCryMakesOneGoblinFewer(t *testing.T) {
	useTrig60AttackText(t)
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	hero := effectstest.PushCatalogPermanent(g, me.ID, "Hero of Bladehold", "Creature — Human Knight", trig60HeroOracle, false)
	krenko := effectstest.PushCatalogPermanent(g, me.ID, "Krenko, Tin Street Kingpin", "Legendary Creature — Goblin Warrior", trig60KrenkoOracle, false)
	effectstest.DeclareAttack(t, g, opp.ID, hero, krenko)
	ch, _, order := trig60Suggested(t, g)
	reversed := []uuid.UUID{order[2], order[1], order[0]}
	trig60Resolve(t, g, ch, reversed)
	if n := trig60Goblins(g, me.ID); n != 2 {
		t.Errorf("%d Goblins, want 2", n)
	}
}

// Krenko attacks alone beside Akrasan Squire: exalted's +1/+1 on him
// resolves first, so he makes three Goblins.
func TestTheSuggestionResolvesExaltedBeforeKrenkoCountsHisPower(t *testing.T) {
	useTrig60AttackText(t)
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Akrasan Squire", "Creature — Human Soldier", trig60SquireOracle, false)
	krenko := effectstest.PushCatalogPermanent(g, me.ID, "Krenko, Tin Street Kingpin", "Legendary Creature — Goblin Warrior", trig60KrenkoOracle, false)
	effectstest.DeclareAttack(t, g, opp.ID, krenko)
	ch, names, order := trig60Suggested(t, g)
	if len(names) != 2 || names[0] != "Exalted — +1/+1 until end of turn" {
		t.Fatalf("suggested %q, want exalted first", names)
	}
	trig60Resolve(t, g, ch, order)
	if n := trig60Goblins(g, me.ID); n != 3 {
		t.Errorf("%d Goblins, want 3 (Krenko 1/1, his counter and exalted)", n)
	}
}
