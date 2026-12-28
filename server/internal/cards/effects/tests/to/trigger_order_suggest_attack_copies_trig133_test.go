package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_suggest_attack_copies_trig133_test.go — #9868 (the
// trig133 audit of attack triggers). The suggested order resolved battle
// cry before myriad's copies and Shredder's copies entered attacking, so
// the copies missed the +1/+0, and Sovereign Okinec Ahau before a team
// pump, so it counted no power above base. Accepting the suggestion now
// gives the bigger board.

type trig133Card struct {
	oracle, name, typeLine, text string
	power, toughness             int
}

var (
	trig133Toucaneers = trig133Card{"36dd999e-53da-45c7-ae98-90f7aad78680", "Tabaxi Toucaneers", "Creature — Cat Ranger",
		"Flying\nMyriad (Whenever this creature attacks, for each opponent other than defending player, you may create a token copy that's tapped and attacking that player or a planeswalker they control. Exile the tokens at end of combat.)", 3, 2}
	trig133Partisan = trig133Card{"9d2bfbb2-84df-4d7c-9989-7f5577f90d97", "Loxodon Partisan", "Creature — Elephant Soldier",
		"Battle cry (Whenever this creature attacks, each other attacking creature gets +1/+0 until end of turn.)", 3, 4}
	trig133ShredderCard = trig133Card{"ee82947d-1cf0-4c53-84d4-81f81c6201ee", "Shredder, Shadow Master", "Legendary Creature — Human Ninja",
		"Whenever Shredder attacks a player, for each other opponent, create a token that's a copy of Shredder tapped and attacking that player, except it isn't legendary. Sacrifice those tokens at end of combat.\nWhenever Shredder deals combat damage to a player, that player loses half their life, rounded up.", 5, 5}
	trig133TsaganCard = trig133Card{"3194c964-1693-40b6-b4f2-64fe056e7cd9", "Tsagan, Raider Warlord", "Legendary Creature — Dinosaur Berserker",
		"Double strike\nStart your engines! (If you have no speed, it starts at 1. It increases once on each of your turns when an opponent loses life. Max speed is 4.)\nWhenever Tsagan attacks, creatures you control get +1/+0 until end of turn for each creature you control with first strike or double strike.\nMax speed — Tsagan has deathtouch and other creatures you control have first strike.", 1, 4}
	trig133AhauCard = trig133Card{"087b2490-e415-44e2-a674-3b5619a0fad5", "Sovereign Okinec Ahau", "Legendary Creature — Cat Noble",
		"Ward {2}\nWhenever Sovereign Okinec Ahau attacks, for each creature you control with power greater than that creature's base power, put a number of +1/+1 counters on that creature equal to the difference.", 3, 4}
)

// trig133Attack installs the cards' printed text (the suggestion reads
// it, as it reads the Scryfall index in production), puts them onto
// seat 0's battlefield at their printed size, and attacks seat 1 with
// them in the order given.
func trig133Attack(t *testing.T, cs ...trig133Card) (*game.Game, []uuid.UUID) {
	t.Helper()
	texts := map[string]trig133Card{}
	for _, c := range cs {
		texts[c.oracle] = c
	}
	oracletext.SetSource(func(id uuid.UUID) (oracletext.Card, bool) {
		c, ok := texts[id.String()]
		if !ok {
			return oracletext.Card{}, false
		}
		return oracletext.Card{Name: c.name, Faces: []oracletext.Face{{Name: c.name, Text: c.text}}}, true
	})
	t.Cleanup(func() { oracletext.SetSource(nil) })
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	me.TriggerOrder = game.TriggerOrderAlways
	var ids []uuid.UUID
	for _, c := range cs {
		id := effectstest.PushCatalogPermanent(g, me.ID, c.name, c.typeLine, c.oracle, false)
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness = c.power, c.toughness
			}
		}
		ids = append(ids, id)
	}
	effectstest.DeclareAttack(t, g, opp.ID, ids...)
	return g, ids
}

// trig133AcceptSuggestion answers the order prompt with its suggestion,
// accepts every "you may", and passes until the stack is empty.
func trig133AcceptSuggestion(t *testing.T, g *game.Game) []string {
	t.Helper()
	ch, names, order := trig60Suggested(t, g)
	if err := g.ResolveTriggerOrder(ch.ID, ch.Chooser, order); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 64 && !effectstest.StackFullyEmpty(g); i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			var err error
			switch c.Kind {
			case game.PendingChoiceTriggerPrompt:
				err = g.ResolveTriggerPrompt(c.ID, c.Chooser, true)
			case game.PendingChoiceConfirm:
				err = g.ResolveConfirm(c.ID, c.Chooser, true)
			default:
				t.Fatalf("a %q prompt this test cannot answer", c.Kind)
			}
			if err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	if !effectstest.StackFullyEmpty(g) {
		t.Fatal("the stack did not settle")
	}
	return names
}

// trig133TokenPowers is the power of each token copy named name.
func trig133TokenPowers(t *testing.T, g *game.Game, name string) []int {
	t.Helper()
	var out []int
	for _, c := range g.Battlefield.Cards {
		if c.Name == name && c.IsToken() {
			out = append(out, effectstest.CurrentPower(t, g, c.InstanceID))
		}
	}
	return out
}

// Myriad's copies (its current reminder text) and Shredder's copies enter
// attacking the two other opponents before battle cry resolves, so each
// gets +1/+0.
func TestTheSuggestionMakesAttackingCopiesBeforeBattleCry(t *testing.T) {
	for _, tc := range []struct {
		maker trig133Card
		power int
	}{
		{trig133Toucaneers, 4},
		{trig133ShredderCard, 6},
	} {
		for _, makerFirst := range []bool{true, false} {
			name := tc.maker.name + "/declared second"
			cs := []trig133Card{trig133Partisan, tc.maker}
			if makerFirst {
				name = tc.maker.name + "/declared first"
				cs = []trig133Card{tc.maker, trig133Partisan}
			}
			t.Run(name, func(t *testing.T) {
				g, _ := trig133Attack(t, cs...)
				names := trig133AcceptSuggestion(t, g)
				if len(names) != 2 || names[1] != "Loxodon Partisan — battle cry: each other attacking creature gets +1/+0 until end of turn" {
					t.Fatalf("suggested %q, want battle cry last", names)
				}
				powers := trig133TokenPowers(t, g, tc.maker.name)
				if len(powers) != 2 {
					t.Fatalf("%d copies, want one for each other opponent", len(powers))
				}
				for _, p := range powers {
					if p != tc.power {
						t.Errorf("a copy has power %d, want %d (pumped by battle cry)", p, tc.power)
					}
				}
			})
		}
	}
}

// Tsagan's pump resolves first, so Okinec Ahau sees each creature one
// power above its base and puts a +1/+1 counter on it.
func TestTheSuggestionPumpsBeforeOkinecAhauCountsPower(t *testing.T) {
	for _, cs := range [][]trig133Card{{trig133TsaganCard, trig133AhauCard}, {trig133AhauCard, trig133TsaganCard}} {
		t.Run(cs[0].name+" declared first", func(t *testing.T) {
			g, ids := trig133Attack(t, cs...)
			names := trig133AcceptSuggestion(t, g)
			if len(names) != 2 || names[1] != "Sovereign Okinec Ahau — +1/+1 counters equal to each creature's power above its base power" {
				t.Fatalf("suggested %q, want Okinec Ahau last", names)
			}
			for _, id := range ids {
				if n := effectstest.CardByID(g, id).Counters["+1/+1"]; n != 1 {
					t.Errorf("%s has %d +1/+1 counters, want 1", effectstest.CardByID(g, id).Name, n)
				}
			}
		})
	}
}

var (
	trig133Evangelist = trig133Card{"13c81fc5-dd35-481d-8e32-4d404fb0e4ac", "Conclave Evangelist", "Creature — Elephant Cleric",
		"Myriad (Whenever this creature attacks, for each opponent other than defending player, you may create a token copy that's tapped and attacking that player or a planeswalker they control. Exile the tokens at end of combat.)\nWhenever this creature deals combat damage to a player, create a token that's a copy of this creature.", 4, 4}
	trig133ApothecaryCard = trig133Card{"7bf8bb41-6f46-492c-b6cf-5cfb29f973a4", "Apothecary White", "Legendary Creature — Human Cleric",
		"Vigilance\nWhenever you attack, you create a Food token for each player being attacked. (It's an artifact with \"{2}, {T}, Sacrifice this token: You gain 3 life.\")\n{W}, {T}, Tap X untapped Foods you control: Create X 1/1 white Human creature tokens.", 3, 4}
)

// Myriad's copies attack the two other opponents before Apothecary White
// counts the players being attacked: three Food, not one.
func TestTheSuggestionMakesMyriadCopiesBeforeACountOfPlayersAttacked(t *testing.T) {
	for _, cs := range [][]trig133Card{{trig133Evangelist, trig133ApothecaryCard}, {trig133ApothecaryCard, trig133Evangelist}} {
		t.Run(cs[0].name+" declared first", func(t *testing.T) {
			g, _ := trig133Attack(t, cs...)
			names := trig133AcceptSuggestion(t, g)
			if len(names) != 2 || names[1] != "Apothecary White — create a Food for each player being attacked" {
				t.Fatalf("suggested %q, want Apothecary White last", names)
			}
			food := 0
			for _, c := range g.Battlefield.Cards {
				if c.Controller == g.Seats[0].ID && c.IsToken() && c.HasSubtype("Food") {
					food++
				}
			}
			if food != 3 {
				t.Errorf("%d Food, want 3: one for each player being attacked", food)
			}
		})
	}
}
