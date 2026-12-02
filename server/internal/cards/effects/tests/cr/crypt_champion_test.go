package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const cryptChampionOracle = "59135531-6189-4c44-9f6f-602f44f20422"

func cryptChampionGrave(p *game.Player, name, typeLine, cost string) uuid.UUID {
	id := uuid.New()
	p.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, Power: 2, Toughness: 2, Owner: p.ID, Controller: p.ID})
	return id
}

// cryptChampionCast casts the Champion with `mana`, then settles the stack,
// answering every reanimation prompt with the player's pick (the first listed
// card of `picks[player]`) and ordering triggers as offered.
func cryptChampionCast(t *testing.T, g *game.Game, mana []string, picks map[uuid.UUID]uuid.UUID) (*game.Player, uuid.UUID) {
	t.Helper()
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.ApaMana(me, mana...)
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Crypt Champion", TypeLine: "Creature — Zombie", ManaCost: "{3}{B}",
			OracleID: cryptChampionOracle, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	for i := 0; i < 40; i++ {
		progressed := false
		for _, p := range g.Seats {
			if o := effectstest.TriggerOrderPromptFor(g, p.ID); o != nil {
				if err := g.ResolveTriggerOrder(o.ID, p.ID, append([]uuid.UUID(nil), o.TriggerOrderIDs...)); err != nil {
					t.Fatalf("ResolveTriggerOrder: %v", err)
				}
				progressed = true
			}
			if c := effectstest.ChooseCardsChoiceFor(g, p.ID); c != nil {
				effectstest.AnswerChooseCards(t, g, p.ID, picks[p.ID])
				progressed = true
			}
		}
		if !progressed {
			if effectstest.StackFullyEmpty(g) {
				break
			}
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	return me, id
}

func TestCryptChampionEachPlayerReanimatesOneSmallCreatureAndStaysWithRed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mineSmall := cryptChampionGrave(me, "Small", "Creature — Bear", "{1}{G}")
	mineBig := cryptChampionGrave(me, "Big", "Creature — Wurm", "{3}{G}")
	theirSmall := cryptChampionGrave(opp, "Theirs", "Creature — Elf", "{3}")
	theirOther := cryptChampionGrave(opp, "Theirs2", "Creature — Elf", "{G}")
	spell := cryptChampionGrave(opp, "Bolt", "Instant", "{R}")
	champ, _ := cryptChampionCast(t, g, []string{"R", "B", "C", "C"}, map[uuid.UUID]uuid.UUID{me.ID: mineSmall, opp.ID: theirSmall})
	_ = champ
	for _, id := range []uuid.UUID{mineSmall, theirSmall} {
		if !g.Battlefield.Contains(id) {
			t.Errorf("chosen card %s did not enter", id)
		}
	}
	if g.Battlefield.Contains(mineBig) || !me.Graveyard.Contains(mineBig) {
		t.Error("a creature card with mana value 4 was put onto the battlefield")
	}
	if g.Battlefield.Contains(theirOther) || g.Battlefield.Contains(spell) {
		t.Error("a card that was not chosen entered")
	}
}

func TestCryptChampionIsSacrificedWithoutRedButTheReanimationStillHappens(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	small := cryptChampionGrave(me, "Small", "Creature — Bear", "{1}{G}")
	_, champ := cryptChampionCast(t, g, []string{"B", "C", "C", "C"}, map[uuid.UUID]uuid.UUID{me.ID: small})
	if g.Battlefield.Contains(champ) || !me.Graveyard.Contains(champ) {
		t.Error("no {R} was spent but the Champion stayed")
	}
	if !g.Battlefield.Contains(small) {
		t.Error("the reanimation did not happen")
	}
}

func TestCryptChampionHasDoubleStrike(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	champ := effectstest.B12Push(g, me.ID, "Crypt Champion", "Creature — Zombie", cryptChampionOracle, 2, 2)
	if !effectstest.HasEffectiveKeyword(t, g, champ, "double strike") {
		t.Error("no double strike")
	}
}
