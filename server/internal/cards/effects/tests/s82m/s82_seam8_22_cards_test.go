package testss82m

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_22_cards_test.go — S82 seam S8-22 (#6479): Ignacio of Myra's
// Marvels and Assembled Ensemble read the Scryfall Tagger art tags,
// driven through the engine.

const (
	s822Ignacio   = "45945f99-b5a0-48b6-8a99-a3e0b97a27a6"
	s822Ensemble  = "6c3caa64-ff51-4adb-9c9f-06b80a28d169"
	s822IgnacioTL = "Legendary Creature — Lizard Performer"
)

func TestS822CardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{s822Ignacio: "Ignacio of Myra's Marvels", s822Ensemble: "Assembled Ensemble"} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
}

func s822Table(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat]
}

func s822Art(tags ...string) *game.PrintedFacts {
	return &game.PrintedFacts{IllustrationID: "11111111-1111-4111-8111-111111111111", ArtTagged: true, ArtTags: tags}
}

func s822EnterIgnacio(t *testing.T, word string) (*game.Game, *game.Player) {
	t.Helper()
	g, me := s822Table(t)
	id := effectstest.CastCatalogSpell(t, g, "Ignacio of Myra's Marvels", s822IgnacioTL, s822Ignacio, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerAnchorWord(t, g, me.ID, word)
	if got := g.ChosenOptionOf(id); got != word {
		t.Fatalf("chose %q, want %q", got, word)
	}
	return g, me
}

func s822CastAndResolve(t *testing.T, g *game.Game, c game.Card, params game.CastSpellParams) {
	t.Helper()
	effectstest.CastFromHand(t, g, c, params)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
}

func TestS822IgnacioOffersTheTenObjects(t *testing.T) {
	g, _ := s822Table(t)
	effectstest.CastCatalogSpell(t, g, "Ignacio of Myra's Marvels", s822IgnacioTL, s822Ignacio, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.PendingOfKind(g, game.PendingChoiceOptionPick)
	if c == nil {
		t.Fatal("no as-enters choice")
	}
	got := effectstest.OptionWords(c)
	want := []string{"armor", "blood", "book", "bottle", "fang", "fire", "scroll", "spear", "sword", "water"}
	if len(got) != len(want) {
		t.Fatalf("options %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("options %v, want %v", got, want)
		}
	}
}

func TestS822IgnacioMakesTwoTreasuresForTheChosenObject(t *testing.T) {
	for _, tc := range []struct {
		name    string
		word    string
		printed *game.PrintedFacts
		want    int
	}{
		{"chosen object in the art", "fire", s822Art("fang", "fire"), 2},
		{"another object", "sword", s822Art("fang", "fire"), 0},
		{"tagged art showing none", "water", s822Art(), 0},
		{"untagged art", "fire", &game.PrintedFacts{IllustrationID: "22222222-2222-4222-8222-222222222222"}, 0},
		{"no printing", "fire", nil, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me := s822EnterIgnacio(t, tc.word)
			s822CastAndResolve(t, g, game.Card{Name: "Spell", TypeLine: "Artifact", Printed: tc.printed}, game.CastSpellParams{})
			if n, _ := effectstest.CountTokensNamed(g, me.ID, "Treasure"); n != tc.want {
				t.Errorf("%d Treasures, want %d", n, tc.want)
			}
		})
	}
}

// The back face of a modal double-faced card is judged by its own art.
func TestS822IgnacioReadsTheFaceCast(t *testing.T) {
	for face, want := range map[int]int{0: 0, 1: 2} {
		g, me := s822EnterIgnacio(t, "water")
		c := effectstest.MdfcCard(me.ID, "", game.LayoutModalDFC,
			game.Face{Name: "Dry Front", TypeLine: "Sorcery", ManaCost: "{0}"},
			game.Face{Name: "Wet Back", TypeLine: "Artifact", ManaCost: "{0}"})
		c.Printed = &game.PrintedFacts{FaceArt: []game.FaceArtFacts{
			{IllustrationID: "33333333-3333-4333-8333-333333333333", ArtTagged: true},
			{IllustrationID: "44444444-4444-4444-8444-444444444444", ArtTagged: true, ArtTags: []string{"water"}},
		}}
		me.Hand.PushTop(c)
		if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{Face: face}); err != nil {
			t.Fatalf("cast face %d: %v", face, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		if n, _ := effectstest.CountTokensNamed(g, me.ID, "Treasure"); n != want {
			t.Errorf("face %d: %d Treasures, want %d", face, n, want)
		}
	}
}

func TestS822EnsemblePowerCountsRobots(t *testing.T) {
	g, me := s822Table(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	id := effectstest.PushCatalogPermanent(g, me.ID, "Assembled Ensemble", "Artifact Creature — Clown Robot Bard", s822Ensemble, false)
	if got := effectstest.EffectivePower(t, g, id); got != 1 {
		t.Fatalf("alone: power %d, want 1", got)
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Robo", "Artifact Creature — Robot", "", false)
	effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
	effectstest.PushCatalogPermanent(g, opp.ID, "Their Robot", "Artifact Creature — Robot", "", false)
	if got := effectstest.EffectivePower(t, g, id); got != 2 {
		t.Errorf("with another Robot: power %d, want 2", got)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, id, "vigilance") {
		t.Error("no vigilance")
	}
}

func TestS822EnsembleMakesAClownRobotForARobotOrConstruct(t *testing.T) {
	for _, tc := range []struct {
		name    string
		printed *game.PrintedFacts
		want    int
	}{
		{"robot", s822Art("robot"), 1},
		{"construct", s822Art("construct"), 1},
		{"both", s822Art("construct", "robot"), 1},
		{"neither", s822Art("sword"), 0},
		{"untagged art", &game.PrintedFacts{IllustrationID: "22222222-2222-4222-8222-222222222222"}, 0},
		{"no printing", nil, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me := s822Table(t)
			effectstest.PushCatalogPermanent(g, me.ID, "Assembled Ensemble", "Artifact Creature — Clown Robot Bard", s822Ensemble, false)
			s822CastAndResolve(t, g, game.Card{Name: "Spell", TypeLine: "Sorcery", Printed: tc.printed}, game.CastSpellParams{})
			n, _ := effectstest.CountTokensNamed(g, me.ID, "Clown Robot")
			if n != tc.want {
				t.Fatalf("%d Clown Robots, want %d", n, tc.want)
			}
			if n == 0 {
				return
			}
			for _, c := range g.Battlefield.Cards {
				if c.Name == "Clown Robot" {
					e := c.Effective()
					if e.Power != 1 || e.Toughness != 1 || !c.IsArtifact() || !c.IsCreature() || !c.HasSubtype("Clown") || !c.HasSubtype("Robot") {
						t.Errorf("token %+v", e)
					}
				}
			}
		})
	}
}
