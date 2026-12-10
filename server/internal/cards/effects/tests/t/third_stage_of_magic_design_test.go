package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// third_stage_of_magic_design_test.go — S82 GAP10 (#6479): Third Stage of
// Magic Design counts your nonland permanents and the nonland cards in your
// graveyard with the chosen word in their rules text or type line, and
// makes that many nameless colorless 2/2s.

const g10ThirdStage = "50294968-e03a-4e09-8a84-7fe74a5bcbd9"

func TestThirdStageOfMagicDesignIsFull(t *testing.T) {
	spec, ok := effects.Lookup(g10ThirdStage)
	if !ok || spec.Name != "Third Stage of Magic Design" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("%+v", spec)
	}
}

func TestThirdStageOfMagicDesignMakesATokenPerMatch(t *testing.T) {
	effectstest.InstallRulesTexts(t, map[string]string{
		"g10-flyer":   "Flying",
		"g10-warcry":  "Target Warrior gets +2/+0 until end of turn.",
		"g10-hall":    "{T}: Add {C}. Spend this mana only on a Warrior spell.",
		"g10-plain":   "Draw a card.",
		"g10-opp-war": "Vigilance",
	})
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	push := func(owner uuid.UUID, name, typeLine, oracle string) {
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: name, TypeLine: typeLine, OracleID: oracle,
			Power: 1, Toughness: 1, Owner: owner, Controller: owner,
		})
	}
	// Mine: a Warrior by type line (counts), a flyer (doesn't), a land
	// whose text has the word (a land: doesn't).
	push(me.ID, "Elf Warrior", "Creature — Elf Warrior", "g10-flyer")
	push(me.ID, "Bird", "Creature — Bird", "g10-flyer")
	push(me.ID, "Hall", "Land", "g10-hall")
	// An opponent's Warrior: not mine.
	push(opp.ID, "Their Warrior", "Creature — Human Warrior", "g10-opp-war")
	// My graveyard: an instant with the word in its text (counts), a land
	// with it (doesn't), a sorcery without it (doesn't).
	for _, c := range []struct{ name, typeLine, oracle string }{
		{"War Cry", "Instant", "g10-warcry"},
		{"Grave Hall", "Land", "g10-hall"},
		{"Plain", "Sorcery", "g10-plain"},
	} {
		me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: c.name, TypeLine: c.typeLine, OracleID: c.oracle, Owner: me.ID, Controller: me.ID})
	}

	effectstest.CastCatalogSpell(t, g, "Third Stage of Magic Design", "Sorcery", g10ThirdStage, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.PendingOfKind(g, game.PendingChoiceWord)
	if c == nil {
		t.Fatal("no word prompt")
	}
	// Three letters is refused; the prompt stays open.
	if err := g.ResolveWordChoice(c.ID, me.ID, "war"); err == nil {
		t.Fatal("a three-letter word was accepted")
	}
	effectstest.AnswerWord(t, g, me.ID, "warrior")

	var tokens []game.Card
	for _, p := range g.Battlefield.Cards {
		if p.IsToken() && p.Controller == me.ID {
			tokens = append(tokens, p)
		}
	}
	if len(tokens) != 2 {
		t.Fatalf("created %d tokens, want 2 (the Elf Warrior and War Cry)", len(tokens))
	}
	for _, tok := range tokens {
		eff := game.EffectiveOf(&tok)
		if tok.Name != "" || len(eff.Subtypes) != 0 || len(eff.Colors) != 0 || eff.Power != 2 || eff.Toughness != 2 || !tok.IsCreature() {
			t.Errorf("token %q: %+v", tok.Name, eff)
		}
	}
}

func TestThirdStageOfMagicDesignReadsATokensPrintedKeywords(t *testing.T) {
	tok := game.Card{Name: "Bird", TypeLine: "Token Creature — Bird", Keywords: []string{"flying"}}
	if !effects.RulesTextOrTypeLineHasWord(&tok, "Flying") || !effects.RulesTextOrTypeLineHasWord(&tok, "bird") {
		t.Error("a Bird token with flying does not read flying and Bird")
	}
	if effects.RulesTextOrTypeLineHasWord(&tok, "fly") {
		t.Error("\"fly\" matched inside \"flying\"")
	}
}
