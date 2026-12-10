package testsms

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// niv_mizzets_diary_test.go — Niv-Mizzet's Diary (S82 GAP10 seam S10-16,
// owner answer Q27, #6479).

const (
	nivDiaryOracle    = "25b8f23b-9bea-4912-bd0a-88a1f8390bf4"
	nivDiaryTimeWalk  = "d0209d3f-3f7e-4fd5-bce5-10bce6f29c86"
	nivDiaryFiremind  = "959acb66-84ca-4535-bca2-ad591895735e"
	nivDiaryTimeWalkN = "Time Walk"
)

func TestNivMizzetsDiaryIsRegisteredFullWithItsReading(t *testing.T) {
	spec, ok := effects.Lookup(nivDiaryOracle)
	if !ok || spec.Name != "Niv-Mizzet's Diary" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 1 {
		t.Fatalf("spec = %+v, %v; want Full with the one Q27 reading caveat", spec, ok)
	}
}

// Any player's instant is exiled as it resolves, linked to the Diary.
func TestNivMizzetsDiaryImprintsAnOpponentsInstant(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	diary := effectstest.PushCatalogPermanent(g, opp.ID, "Niv-Mizzet's Diary", "Artifact — Book", nivDiaryOracle, false)
	spell := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, effectstest.B16TargetPlayer(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.Cmdr2S41InExile(g, spell)
	if c == nil || c.ExiledWith.ID != diary {
		t.Fatalf("the resolved instant was not exiled linked to the Diary (%+v)", c)
	}
	if effectstest.InGraveyard(me, spell) {
		t.Error("the spell is also in the graveyard")
	}
}

// nivDiaryLinked exiles n copies of Time Walk of `p`'s linked to the Diary.
func nivDiaryLinked(t *testing.T, g *game.Game, p *game.Player, diary uuid.UUID, n int) []uuid.UUID {
	t.Helper()
	var ids []uuid.UUID
	g.WithWriteLock(func() {
		var epoch int
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == diary {
				epoch = c.ObjectEpoch
			}
		}
		for i := 0; i < n; i++ {
			c := game.NewCard(nivDiaryTimeWalk, p.ID)
			c.Name, c.TypeLine, c.ManaCost, c.OracleID = nivDiaryTimeWalkN, "Sorcery", "{1}{U}", nivDiaryTimeWalk
			p.Graveyard.PushTop(c)
			if err := g.ExileLinkedForEffect(game.ObjectRef{ID: diary, Epoch: epoch}, c.InstanceID); err != nil {
				t.Fatalf("exile: %v", err)
			}
			ids = append(ids, c.InstanceID)
		}
	})
	return ids
}

// nivDiaryUpkeepPick plays to the controller's upkeep and resolves the
// trigger up to its pick.
func nivDiaryUpkeepPick(t *testing.T, g *game.Game, me *game.Player, seat int) *game.PendingChoice {
	t.Helper()
	effectstest.AdvanceToUpkeepOfSeat(t, g, seat)
	for i := 0; i < 8 && effectstest.LatestChooseCardsFor(g, me.ID) == nil; i++ {
		if err := g.PassPriority(); err != nil {
			break
		}
	}
	c := effectstest.LatestChooseCardsFor(g, me.ID)
	if c == nil {
		t.Fatal("the upkeep trigger did not ask for an imprinted card")
	}
	return c
}

// nivDiaryPool is a catalog pool holding Niv-Mizzet, the Firemind.
type nivDiaryPool struct{}

func (nivDiaryPool) firemind() game.Card {
	return game.Card{OracleID: nivDiaryFiremind, Name: "Niv-Mizzet, the Firemind", TypeLine: "Legendary Creature — Dragon Wizard", ManaCost: "{2}{U}{U}{R}{R}", Power: 4, Toughness: 4}
}

func (p nivDiaryPool) CatalogCardFacts() []game.CatalogCardFacts {
	return []game.CatalogCardFacts{game.FactsOfCatalogCard(p.firemind())}
}

func (p nivDiaryPool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	if oracleID == nivDiaryFiremind {
		return p.firemind(), true
	}
	return game.Card{}, false
}

func nivDiaryInstallPool(t *testing.T) {
	prev := game.CatalogCardPool
	game.CatalogCardPool = nivDiaryPool{}
	t.Cleanup(func() { game.CatalogCardPool = prev })
}

func nivDiaryFiremindTokens(g *game.Game, owner uuid.UUID) int {
	n := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Controller == owner && c.OracleID == nivDiaryFiremind {
				n++
			}
		}
	})
	return n
}

// With two imprinted cards: the copy of Time Walk is cast free and resolves,
// gives its caster no extra turn, and the Diary stays.
func TestNivMizzetsDiaryCopyCantGiveAnExtraTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	diary := effectstest.PushCatalogPermanent(g, me.ID, "Niv-Mizzet's Diary", "Artifact — Book", nivDiaryOracle, false)
	ids := nivDiaryLinked(t, g, me, diary, 2)
	pick := nivDiaryUpkeepPick(t, g, me, seat)
	effectstest.AnswerChooseCards(t, g, me.ID, ids[0])
	offer := effectstest.ResolutionCastOfferFor(g, me.ID)
	if offer == nil {
		t.Fatalf("no free cast of the copy was offered (pick %v)", pick.ID)
	}
	effectstest.AnswerKeywordCast(t, g, offer, true)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(g.ExtraTurnsQueued()); n != 0 {
		t.Errorf("%d extra turns queued, want none from the Diary's copy", n)
	}
	if !g.Battlefield.Contains(diary) {
		t.Error("the Diary was sacrificed with two cards imprinted")
	}
	if !effectstest.InExile(g, ids[0]) {
		t.Error("the copied card left exile")
	}
}

// The same Time Walk cast as an ordinary spell still gives an extra turn:
// the bar is the copy's alone.
func TestNivMizzetsDiaryLeavesAnOrdinaryTimeWalkAlone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.CastCatalogSpell(t, g, nivDiaryTimeWalkN, "Sorcery", nivDiaryTimeWalk, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(g.ExtraTurnsQueued()); n != 1 {
		t.Errorf("%d extra turns queued, want Time Walk's one", n)
	}
}

// With three imprinted cards: declining the copy still sacrifices the Diary
// and makes a token copy of Niv-Mizzet, the Firemind.
func TestNivMizzetsDiaryWithThreeImprintedBecomesNivMizzet(t *testing.T) {
	nivDiaryInstallPool(t)
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	diary := effectstest.PushCatalogPermanent(g, me.ID, "Niv-Mizzet's Diary", "Artifact — Book", nivDiaryOracle, false)
	nivDiaryLinked(t, g, me, diary, 3)
	nivDiaryUpkeepPick(t, g, me, seat)
	effectstest.AnswerChooseCards(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(diary) {
		t.Error("the Diary was not sacrificed with three cards imprinted")
	}
	if n := nivDiaryFiremindTokens(g, me.ID); n != 1 {
		t.Errorf("%d Niv-Mizzet, the Firemind tokens, want 1", n)
	}
}
