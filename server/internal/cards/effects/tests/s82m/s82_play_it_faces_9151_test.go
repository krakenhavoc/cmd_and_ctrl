package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_play_it_faces_9151_test.go — #9151: "you may play it" over one card, by the
// cards that offered its front face only. Each offers the spell, then each
// land face (CR 712.12), while its ability resolves, and nothing later.

// playItCard is one of those cards: open runs its ability over c up to the
// first question.
type playItCard struct {
	name    string
	zone    game.ZoneKind
	keyword string
	decline string
	pay     string
	open    func(t *testing.T, played int, c game.Card) (*game.Game, *game.Player)
}

func ownedBy(c game.Card, p *game.Player) game.Card {
	c.InstanceID, c.Owner, c.Controller = playItID, p.ID, p.ID
	return c
}

var playItID = uuid.MustParse("91510000-0000-4000-8000-000000000001")

func setLandsPlayed(g *game.Game, p *game.Player, n int) {
	g.WithWriteLock(func() { g.LandsPlayedThisTurn = map[uuid.UUID]int{p.ID: n} })
}

var playItCards = []playItCard{
	{
		name: "Leaf-Crowned Elder", zone: game.ZoneLibrary, keyword: game.MayCastKeywordFreeCast, decline: "Leave it on top",
		open: func(t *testing.T, played int, c game.Card) (*game.Game, *game.Player) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			effectstest.B12Push(g, me.ID, "Leaf-Crowned Elder", "Creature — Treefolk Shaman", oldC002Leaf, 3, 5)
			// Kinship needs a shared creature type: every face is a kindred Treefolk.
			c.TypeLine = "Kindred " + c.TypeLine + " — Treefolk"
			for i := range c.Faces {
				c.Faces[i].TypeLine = "Kindred " + c.Faces[i].TypeLine + " — Treefolk"
			}
			me.Library.PushTop(ownedBy(c, me))
			effectstest.BeginUpkeep(t, g, me.ID)
			setLandsPlayed(g, me, played)
			effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.AnswerConfirmFor(t, g, me, true)
			return g, me
		},
	},
	{
		name: "Quicksilver Sea", zone: game.ZoneLibrary, keyword: game.MayCastKeywordFreeCast, decline: "Leave it on top",
		open: func(t *testing.T, played int, c game.Card) (*game.Game, *game.Player) {
			g, _ := effectstest.NewPlaneGame(t, effectstest.PlaneFixture{
				Oracle: "53517dbf-7b32-423a-af76-afd39b876a1a", Name: "Quicksilver Sea", TypeLine: "Plane — Mirrodin"})
			effectstest.AdvanceToMain(t, g)
			me := g.Seats[g.Turn.ActiveSeat]
			g.WithWriteLock(func() { me.Library.PushTop(ownedBy(c, me)) })
			setLandsPlayed(g, me, played)
			g.WithWriteLock(func() {
				g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: me.ID, Sides: 6, PlanarFace: game.PlanarFaceChaos})
			})
			g.RunStateChecksForTest()
			effectstest.PassPriorityAroundTable(t, g)
			return g, me
		},
	},
	{
		name: "Chitinous Crawler", zone: game.ZoneExile, keyword: game.MayCastKeywordPaidOrElse, decline: "Leave it in exile", pay: "UUUUUUU",
		open: func(t *testing.T, played int, c game.Card) (*game.Game, *game.Player) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me := g.Seats[g.Turn.ActiveSeat]
			crawler := effectstest.PushCatalogPermanent(g, me.ID, "Chitinous Crawler", "Creature — Insect Horror", "aa1d3608-675b-459b-a21b-7dd66ca13beb", false)
			for range 8 {
				effectstest.PushGraveyardPermanent(me, "Rock", "Artifact", "{1}")
			}
			g.WithWriteLock(func() { me.Graveyard.PushTop(ownedBy(c, me)) })
			setLandsPlayed(g, me, played)
			if err := g.ActivateCatalogAbility(me.ID, crawler, 0, game.ActivateAbilityParams{ExileIDs: []uuid.UUID{playItID}}); err != nil {
				t.Fatalf("activate: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			return g, me
		},
	},
}

// buTown is a land with an Adventure; its front face is a permanent card.
func buTown() game.Card {
	return effectstest.MdfcCard(uuid.Nil, "", "adventure",
		game.Face{Name: "Test Town", TypeLine: "Land"},
		game.Face{Name: "Test Trip", TypeLine: "Sorcery", ManaCost: "{4}{U}"})
}

// permanentSpellLand has a permanent spell on its front, so Chitinous Crawler
// can exile it.
func permanentSpellLand() game.Card {
	return effectstest.MdfcCard(uuid.Nil, "", game.LayoutModalDFC,
		game.Face{Name: "Test Golem", TypeLine: "Artifact", ManaCost: "{4}"},
		game.Face{Name: "Test Shore", TypeLine: "Land"})
}

func (p playItCard) landOffer(t *testing.T, g *game.Game, me *game.Player, land, decline string) *game.PendingChoice {
	t.Helper()
	c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceMayCast, me.ID)
	if c == nil || c.Reason != p.name+" — play "+land+"?" || c.DeclineLabel != decline || !g.ResolutionPaused() {
		t.Fatalf("land offer = %+v, want %s", c, land)
	}
	return c
}

func (p playItCard) answer(t *testing.T, g *game.Game, me *game.Player, c *game.PendingChoice, yes bool) (*game.Game, *game.Player) {
	t.Helper()
	g = effectstest.RestoreRoundTrip(t, g, true)
	me = g.PlayerByIDForEffect(me.ID)
	if err := g.ResolveMayCast(c.ID, me.ID, yes); err != nil {
		t.Fatalf("answer: %v", err)
	}
	return g, me
}

func onFieldAs(t *testing.T, g *game.Game, face int) {
	t.Helper()
	land, ok := effectstest.CardOnBattlefield(g, playItID)
	if !ok || !land.IsLand() || land.ActiveFace != face {
		t.Fatalf("on the battlefield %v: %+v, want land face %d", ok, land, face)
	}
}

func TestYouMayPlayItOffersEitherLandFace(t *testing.T) {
	for _, p := range playItCards {
		for _, tc := range []struct {
			name           string
			declines, face int
		}{{"front", 0, 0}, {"back", 1, 1}, {"neither", 2, -1}} {
			t.Run(p.name+", "+tc.name, func(t *testing.T) {
				g, me := p.open(t, 0, buPathway())
				c := p.landOffer(t, g, me, "Test Branch", "Not this side")
				g, me = p.answer(t, g, me, c, tc.declines == 0)
				if tc.declines > 0 {
					c = p.landOffer(t, g, me, "Test Boulder", p.decline)
					g, me = p.answer(t, g, me, c, tc.declines == 1)
				}
				if tc.face < 0 {
					noLaterPlay(t, g, me, p.zone, playItID)
					return
				}
				onFieldAs(t, g, tc.face)
			})
		}
	}
}

func TestYouMayPlayItOffersASpellAndLandCardAsBoth(t *testing.T) {
	for _, p := range playItCards {
		for _, tc := range []struct {
			name                string
			card                func() game.Card
			spellFace, landFace int
			landName            string
		}{
			{"spell with a land back", permanentSpellLand, 0, 1, "Test Shore"},
			{"land with an Adventure", buTown, 1, 0, "Test Town"},
		} {
			t.Run(p.name+", "+tc.name, func(t *testing.T) {
				g, me := p.open(t, 0, tc.card())
				effectstest.MustResolutionCastOffer(t, g, me.ID, p.keyword, playItID)
				if p.pay != "" {
					effectstest.FloatForTest(g, me, p.pay)
				}
				if err := effectstest.CastThroughResolutionCast(t, g, me.ID, playItID, game.CastSpellParams{Face: tc.spellFace}); err != nil {
					t.Fatalf("cast: %v", err)
				}
				if spell, ok := effectstest.StackCardOf(g, playItID); !ok || spell.IsLand() || len(g.PendingChoices) != 0 {
					t.Fatalf("stack %v %+v, choices %+v", ok, spell, g.PendingChoices)
				}

				for _, play := range []bool{true, false} {
					g, me = p.open(t, 0, tc.card())
					g = effectstest.RestoreRoundTrip(t, g, true)
					me = g.PlayerByIDForEffect(me.ID)
					effectstest.DeclineResolutionCast(t, g, me.ID)
					c := p.landOffer(t, g, me, tc.landName, p.decline)
					g, me = p.answer(t, g, me, c, play)
					if play {
						onFieldAs(t, g, tc.landFace)
					} else {
						noLaterPlay(t, g, me, p.zone, playItID)
					}
				}

				g, me = p.open(t, 1, tc.card()) // no land drop left
				effectstest.DeclineResolutionCast(t, g, me.ID)
				noLaterPlay(t, g, me, p.zone, playItID)
			})
		}
	}
}

func TestYouMayPlayItAsksNothingAboutALandWithNoLandDropLeft(t *testing.T) {
	for _, p := range playItCards {
		t.Run(p.name, func(t *testing.T) {
			g, me := p.open(t, 1, buPathway())
			noLaterPlay(t, g, me, p.zone, playItID)
		})
	}
}
