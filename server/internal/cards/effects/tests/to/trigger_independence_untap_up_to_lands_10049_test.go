package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_untap_up_to_lands_10049_test.go — #10049 (trig193):
// Peregrine Drake's "untap up to five lands" was a closure with no
// footprint, so every batch it was in asked "The game can't yet compare
// Peregrine Drake's trigger". It is now FootprintUntapUpToLands: a pick
// made as it resolves among every tapped land at the table. Beside Soul
// Warden's gain it doesn't ask. Beside a draw it still asks, because a card
// drawn first can change which lands its controller picks (#8572's rule);
// that is the audit's own batch (154001 T7, Solemn Simulacrum's draw).

func TestUntapUpToLandsRowsDeclareTheirPick(t *testing.T) {
	for _, c := range []struct {
		name string
		n    int
	}{{"Peregrine Drake", 5}, {"Palinchron", 7}, {"Great Whale", 7}} {
		rows := game.CatalogTriggers(effectstest.OracleByName(c.name))
		if len(rows) == 0 {
			t.Errorf("%s: no rows", c.name)
			continue
		}
		fp := rows[0].Footprint
		if len(fp) != 1 || fp[0].Kind != game.FootprintUntapUpToLands || fp[0].N != c.n {
			t.Errorf("%s: footprint %+v, want one %s step of %d", c.name, fp, game.FootprintUntapUpToLands, c.n)
		}
	}
}

// t193DrakeEnters puts a Peregrine Drake token onto my battlefield beside
// the watcher, with two tapped lands of mine and one of an opponent's, and
// returns the order prompt, if any, and the lands.
func t193DrakeEnters(t *testing.T, watcher, watcherType string, power int) (*game.PendingChoice, *game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, watcher, watcherType, effectstest.OracleByName(watcher), false)
	lands := []uuid.UUID{
		effectstest.PushLand(g, me.ID, "Island A"),
		effectstest.PushLand(g, me.ID, "Island B"),
		effectstest.PushLand(g, opp.ID, "Island C"),
	}
	g.WithWriteLock(func() {
		for _, id := range lands {
			if err := g.TapTargetForEffect(id); err != nil {
				t.Fatal(err)
			}
		}
		if err := g.CreateTokenForEffect(me.ID, game.Card{Name: "Peregrine Drake", TypeLine: "Creature — Drake",
			OracleID: effectstest.OracleByName("Peregrine Drake"), Power: power, Toughness: 3}, 1); err != nil {
			t.Fatal(err)
		}
	})
	return effectstest.SettleUntilOrderPrompt(t, g), g, me, lands
}

// The Drake beside Soul Warden: the gain touches no land and shows nothing,
// so the batch settles without an order prompt. On develop it asked "can't
// yet compare Peregrine Drake's trigger". The pick still comes, and the
// lands chosen untap, an opponent's among them.
func TestPeregrineDrakeBesideSoulWardenDoesNotAsk(t *testing.T) {
	ch, g, me, lands := t193DrakeEnters(t, "Soul Warden", "Creature — Human Cleric", 2)
	if ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	for i := 0; i < 8 && effectstest.ChooseCardsChoiceFor(g, me.ID) == nil && !effectstest.StackFullyEmpty(g); i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, lands[0], lands[2])
	effectstest.SettleWithoutPrompts(t, g)
	if life := g.Seats[1].Life; me.Life != life+1 {
		t.Errorf("life %d, want Soul Warden's 1 on the starting %d", me.Life, life)
	}
	for i, want := range []bool{false, true, false} {
		if got := effectstest.TappedOnBattlefield(t, g, lands[i]); got != want {
			t.Errorf("land %d: tapped %v, want %v", i, got, want)
		}
	}
}

// Beside Garruk's Uprising's draw (a Drake with power 4) it still asks:
// draw first and I've seen a card before I pick which lands to untap.
func TestPeregrineDrakeBesideADrawStillAsks(t *testing.T) {
	ch, _, _, _ := t193DrakeEnters(t, "Garruk's Uprising", "Enchantment", 4)
	if ch == nil {
		t.Fatal("the Drake's pick beside a draw didn't ask")
	}
	if ch.TriggerOrderWhy == "" || strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("why %q, want the decision sentence", ch.TriggerOrderWhy)
	}
}
