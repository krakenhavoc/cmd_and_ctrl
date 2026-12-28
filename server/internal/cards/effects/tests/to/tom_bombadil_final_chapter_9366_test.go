package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	cardskr "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/kr"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// tom_bombadil_final_chapter_9366_test.go: "whenever the final chapter
// ability of a Saga you control resolves" (Narci, Tom Bombadil) reads the
// Saga as it last existed once it has left the battlefield (CR 608.2h,
// #9366): a copy, a token that has ceased to exist, and a Saga its own
// chapter turned into something else.

const (
	narci9366Oracle           = "61bbf710-4eb4-4e11-be6e-700a0c6a41ee"
	copyEnchantment9366Oracle = "87bc0b1f-49ef-4c06-9049-2c148b467882"
)

func narci9366Push(g *game.Game, p *game.Player) {
	effectstest.ApaPush(g, p.ID, p.ID, game.Card{Name: "Narci, Fable Singer", OracleID: narci9366Oracle,
		TypeLine: "Legendary Creature — Human Bard", ManaCost: "{1}{W}{B}{G}", Power: 3, Toughness: 3})
}

func lives9366(g *game.Game) map[uuid.UUID]int {
	out := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		out[p.ID] = p.Life
	}
	return out
}

func wantDrain9366(t *testing.T, g *game.Game, me *game.Player, before map[uuid.UUID]int, x int) {
	t.Helper()
	for _, p := range g.Seats {
		want := before[p.ID] - x
		if p.ID == me.ID {
			want = before[p.ID] + x
		}
		if p.Life != want {
			t.Errorf("%s: life %d, want %d", p.Name, p.Life, want)
		}
	}
}

// finalChapterTable is a game with Narci or Tom on the active player's
// battlefield, and a Saga card for Tom to find.
func finalChapterTable(t *testing.T, narci bool) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	if !narci {
		g, me, _, tom := tomTable(t)
		tomLibrary(g, me, tomTestSaga(me, "Revealed Saga"))
		return g, me, tom
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMainForCost(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	narci9366Push(g, me)
	return g, me, uuid.Nil
}

// eachWatcher runs body with Narci on the table, and again with Tom. body
// returns the life totals from before the final chapter and the Saga's mana
// value.
func eachWatcher(t *testing.T, body func(t *testing.T, g *game.Game, me *game.Player) (map[uuid.UUID]int, int)) {
	t.Run("Narci", func(t *testing.T) {
		g, me, _ := finalChapterTable(t, true)
		before, mv := body(t, g, me)
		effectstest.PassPriorityAroundTable(t, g)
		wantDrain9366(t, g, me, before, mv)
	})
	t.Run("Tom Bombadil", func(t *testing.T) {
		g, me, tom := finalChapterTable(t, false)
		body(t, g, me)
		if got := tomTriggered(g, tom); got != 1 {
			t.Errorf("Tom triggered %d times, want 1", got)
		}
	})
}

// A token copy of History of Benalia is destroyed with its last chapter on
// the stack. It is in no zone when the chapter resolves.
func TestFinalChapterOfADepartedSagaToken(t *testing.T) {
	eachWatcher(t, func(t *testing.T, g *game.Game, me *game.Player) (map[uuid.UUID]int, int) {
		card := tomBenalia(g, me, 0)
		g.WithWriteLock(func() {
			ctx := effects.NewContext(g, &game.StackItem{ID: uuid.New(), Controller: me.ID, SourceCardID: card})
			if err := (effects.CreateTokenCopy{Controller: me.ID, Copy: card, N: 1}).Apply(ctx); err != nil {
				t.Fatal(err)
			}
		})
		var token uuid.UUID
		for _, c := range g.Battlefield.Cards {
			if c.IsToken() && c.Name == "History of Benalia" {
				token = c.InstanceID
			}
		}
		effectstest.PassPriorityAroundTable(t, g) // chapter I
		tomAdvance(t, g, token)                   // chapter II
		before := lives9366(g)
		destroyInResponseToFinalChapter(t, g, token)
		if _, ok := g.LookupCardForEffect(token); ok {
			t.Fatal("the token has not ceased to exist")
		}
		return before, 3
	})
}

// Copy Enchantment as History of Benalia is Copy Enchantment again in the
// graveyard.
func TestFinalChapterOfADepartedCopyOfASaga(t *testing.T) {
	eachWatcher(t, func(t *testing.T, g *game.Game, me *game.Player) (map[uuid.UUID]int, int) {
		original := tomBenalia(g, me, 0)
		id := effectstest.CastCatalogSpell(t, g, "Copy Enchantment", "Enchantment", copyEnchantment9366Oracle, nil)
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.CopyPrompt(g) == nil {
			t.Fatal("no copy prompt")
		}
		effectstest.ResolveWithCopyChoice(t, g, original)
		effectstest.PassPriorityAroundTable(t, g) // chapter I
		tomAdvance(t, g, id)                      // chapter II
		before := lives9366(g)
		destroyInResponseToFinalChapter(t, g, id)
		return before, 3
	})
}

// destroyInResponseToFinalChapter puts the last lore counter on the Saga,
// destroys it with the chapter on the stack and lets the chapter resolve.
func destroyInResponseToFinalChapter(t *testing.T, g *game.Game, saga uuid.UUID) {
	t.Helper()
	if err := g.AddCounter(saga, game.CounterLore, 1); err != nil {
		t.Fatal(err)
	}
	g.RunStateChecksForTest()
	if effectstest.TriggerOnStack(g, saga) == nil {
		t.Fatal("the final chapter is not on the stack")
	}
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(saga); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
}

// Kumano Faces Kakkazan's last chapter exiles it and returns it transformed,
// so the card is no Saga when the ability has resolved.
func TestFinalChapterThatTransformsItsSaga(t *testing.T) {
	eachWatcher(t, func(t *testing.T, g *game.Game, me *game.Player) (map[uuid.UUID]int, int) {
		id := effectstest.ImportAndCast(t, g, effectstest.TransformRow(cardskr.KumanoFacesKakkazanOracleID, "Kumano Faces Kakkazan", "Enchantment — Saga", "{R}",
			"Etching of Kumano", "Enchantment Creature — Human Shaman", "2", "2", []string{"R"}), me)
		effectstest.MonSettle(t, g) // chapter I
		tomAdvance(t, g, id)        // chapter II
		before := lives9366(g)
		tomAdvance(t, g, id)
		effectstest.MonSettle(t, g)
		back := false
		for _, c := range g.Battlefield.Cards {
			back = back || c.Name == "Etching of Kumano"
		}
		if !back {
			t.Fatal("the Saga did not come back transformed")
		}
		return before, 1
	})
}
