package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_enters_tapped_8538_test.go — #8538: Amulet of
// Vigor ("whenever a permanent you control enters tapped, untap it") had
// no entry filter and a closure for its untap, so it asked beside batches
// whose tokens all enter untapped ("Amulet of Vigor watches permanents
// entering the battlefield"), and its own trigger asked beside anything
// ("The game can't yet compare Amulet of Vigor's trigger with the
// others").

const (
	t82AmuletOracle   = "dba16032-66c1-4ccb-9d65-d41ac550d182"
	t82BasilicaOracle = "aa00ae0b-7c0f-427e-8102-ce0e2a6af5df"
)

func t82AmuletBoard(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Amulet of Vigor", "Artifact", t82AmuletOracle, false)
	return g, me
}

// Murmuring Mystic's Bird and Third Path Iconoclast's Soldier enter
// untapped, so Amulet can't trigger on either.
func TestAmuletBesideUntappedTokensDoesNotAsk(t *testing.T) {
	g, me := t82AmuletBoard(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Murmuring Mystic", "Creature — Human Wizard", t65MysticOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Third Path Iconoclast", "Creature — Human Monk", t65IconoclastOracle, false)
	effectstest.ToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
	if ch := t61Settle(t, g); ch != nil {
		t.Fatalf("two untapped tokens under Amulet of Vigor asked: %q", ch.TriggerOrderWhy)
	}
}

// Temple of Silence enters tapped: Amulet's untap of it and the Temple's
// scry touch nothing in common, and the Temple ends untapped.
func TestAmuletsUntapBesideAnUnrelatedTriggerDoesNotAsk(t *testing.T) {
	g, me := t82AmuletBoard(t)
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	temple := effectstest.PlayLandFromHand(t, g, "Temple of Silence", effectstest.TempleOfSilenceOracle)
	if ch := t82AmuletFirstPrompt(t, g); ch != nil {
		t.Fatalf("Amulet's untap beside the Temple's scry asked: %q", ch.TriggerOrderWhy)
	}
	for range 4 {
		effectstest.AnswerScryIfAsked(t, g, me)
		effectstest.PassPriorityAroundTable(t, g)
	}
	if c, ok := effectstest.BattlefieldCard(g, temple); !ok || c.Tapped {
		t.Errorf("Temple of Silence tapped=%v on the battlefield=%v, want untapped by Amulet", c.Tapped, ok)
	}
}

// The bounce land's return is ordered on purpose (#6966): untapping it
// first lets its mana be used before it goes back.
func TestAmuletBesideABounceLandStillAsks(t *testing.T) {
	g, me := t82AmuletBoard(t)
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	effectstest.PushCatalogPermanent(g, me.ID, "Plains", "Basic Land — Plains", "", false)
	effectstest.PlayLandFromHand(t, g, "Orzhov Basilica", t82BasilicaOracle)
	if ch := t82AmuletFirstPrompt(t, g); ch == nil {
		t.Fatal("Amulet beside Orzhov Basilica's return did not ask")
	}
}

// t82AmuletFirstPrompt passes priority until the first prompt, and
// returns it if it is a trigger-order prompt.
func t82AmuletFirstPrompt(t *testing.T, g *game.Game) *game.PendingChoice {
	t.Helper()
	for i := 0; i < 32; i++ {
		for _, c := range g.PendingChoices {
			if c == nil {
				continue
			}
			if c.Kind == game.PendingChoiceTriggerOrder {
				return c
			}
			return nil
		}
		if effectstest.StackFullyEmpty(g) {
			return nil
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	return nil
}
