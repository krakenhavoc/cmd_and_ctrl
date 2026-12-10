package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam11_10_magar_test.go — Magar of the Magic Strings (S82 GAP11 seam
// S11-10, #6479): a face-down body listed with abilities and a noted name.

const (
	s1110MagarOracle = "f6fee76b-5c34-4e95-962d-d2b38fcef540"
	s1110BoltOracle  = "4457ed35-7c10-48c8-9776-456485fdf070"
)

func TestS1110MagarIsRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, s1110MagarOracle, "Magar of the Magic Strings")
}

type s1110Pool struct{ cards []game.Card }

func (p s1110Pool) CatalogCardFacts() []game.CatalogCardFacts {
	var out []game.CatalogCardFacts
	for _, c := range p.cards {
		out = append(out, game.FactsOfCatalogCard(c))
	}
	return out
}

func (p s1110Pool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

func s1110InstallPool(t *testing.T, cards ...game.Card) {
	t.Helper()
	prev := game.CatalogCardPool
	game.CatalogCardPool = s1110Pool{cards: cards}
	t.Cleanup(func() { game.CatalogCardPool = prev })
}

func s1110Bolt() game.Card {
	return game.Card{OracleID: s1110BoltOracle, Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}"}
}

// s1110MagarTable puts Magar on the battlefield and Lightning Bolt in its
// controller's graveyard, and activates Magar at the Bolt.
func s1110MagarTable(t *testing.T) (g *game.Game, me, opp *game.Player, body uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	magar := effectstest.BfCardWithOracle(g, me, "Magar of the Magic Strings", "Legendary Creature — Minotaur Performer", s1110MagarOracle)
	bolt := effectstest.GraveyardCardOf(g, me, "Lightning Bolt", "Instant", "{R}", s1110BoltOracle)
	if err := g.ActivateCatalogAbility(me.ID, magar, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bolt}}}); err == nil {
		t.Fatal("Magar's ability was activated without {1}{B}{R}")
	}
	effectstest.FloatForTest(g, me, "CBR")
	if err := g.ActivateCatalogAbility(me.ID, magar, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bolt}}}); err != nil {
		t.Fatalf("activate Magar: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, opp, bolt
}

func s1110OnBattlefield(g *game.Game, id uuid.UUID) (game.Card, bool) {
	var out game.Card
	found := false
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				out, found = c, true
			}
		}
	})
	return out, found
}

func TestS1110MagarPutsTheCardFaceDownAsANoted3x3(t *testing.T) {
	g, me, _, body := s1110MagarTable(t)
	c, ok := s1110OnBattlefield(g, body)
	if !ok {
		t.Fatal("the Bolt is not on the battlefield")
	}
	if !c.FaceDown || c.Controller != me.ID {
		t.Fatalf("face down %v, controller %v", c.FaceDown, c.Controller)
	}
	eff := c.Effective()
	if eff.Name != "" || !slices.Equal(eff.Types, []string{"Creature"}) || len(eff.Subtypes) != 0 || eff.Power != 3 || eff.Toughness != 3 {
		t.Errorf("body %q %v %v %d/%d, want a nameless 3/3 creature", eff.Name, eff.Types, eff.Subtypes, eff.Power, eff.Toughness)
	}
	if got := game.NotedNameOf(&c); got != "Lightning Bolt" {
		t.Errorf("noted name %q, want Lightning Bolt", got)
	}
	if game.CanTurnFaceUpForEffect(c) && len(game.TurnFaceUpOffers(c)) != 0 {
		t.Error("the instant can be turned face up by a special action")
	}
	if me.Graveyard.Contains(body) {
		t.Error("the card is still in the graveyard")
	}
}

// "Whenever this creature deals combat damage to a player, you may create a
// copy of the card with the noted name. You may cast the copy without paying
// its mana cost."
func TestS1110MagarsBodyCastsACopyOfTheNotedCardForFree(t *testing.T) {
	s1110InstallPool(t, s1110Bolt())
	g, me, opp, body := s1110MagarTable(t)
	effectstest.DealCombatDamageToPlayer(g, body, opp.ID, 3)
	for i := 0; i < 8 && effectstest.ResolutionCastOfferFor(g, me.ID) == nil; i++ {
		answered := false
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceTriggerPrompt && c.Chooser == me.ID {
				if err := g.ResolveTriggerPrompt(c.ID, me.ID, true); err != nil {
					t.Fatalf("ResolveTriggerPrompt: %v", err)
				}
				answered = true
				break
			}
		}
		if !answered {
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	offer := effectstest.ResolutionCastOfferFor(g, me.ID)
	if offer == nil || len(offer.DiscardOptions) != 1 {
		t.Fatalf("no free-cast offer of the copy: %+v", offer)
	}
	card, zone, ok := g.ResolutionCastCandidateLocked(me.ID, offer.DiscardOptions[0])
	if !ok || zone != game.ZoneOutside || !card.CardCopy || card.Name != "Lightning Bolt" {
		t.Fatalf("offered %q in %q (copy %v), want a copy of Lightning Bolt outside the game", card.Name, zone, card.CardCopy)
	}
	life := opp.Life
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, offer.DiscardOptions[0], game.CastSpellParams{
		Strict:   true,
		FromZone: string(game.ZoneOutside),
		Targets:  []game.TargetRef{effectstest.PlayerRef(opp.ID)},
	}); err != nil {
		t.Fatalf("cast the copy for free: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("opponent life %d, want %d", opp.Life, life-3)
	}
	if _, ok := s1110OnBattlefield(g, body); !ok {
		t.Error("the face-down creature left the battlefield")
	}
}

// Declining "you may" makes no copy.
func TestS1110MagarsBodyMayDeclineTheCopy(t *testing.T) {
	s1110InstallPool(t, s1110Bolt())
	g, me, opp, body := s1110MagarTable(t)
	effectstest.DealCombatDamageToPlayer(g, body, opp.ID, 3)
	declined := false
	for i := 0; i < 8 && !declined; i++ {
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceTriggerPrompt && c.Chooser == me.ID {
				if err := g.ResolveTriggerPrompt(c.ID, me.ID, false); err != nil {
					t.Fatalf("ResolveTriggerPrompt: %v", err)
				}
				declined = true
				break
			}
		}
		if !declined {
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	if !declined {
		t.Fatal("no \"you may\" prompt for the combat-damage trigger")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ResolutionCastOfferFor(g, me.ID) != nil || len(me.SideboardCards()) != 0 {
		t.Error("a declined trigger still made a copy")
	}
}

// "If this creature would leave the battlefield, exile it instead of
// putting it anywhere else." — destroyed, the card goes to exile, not the
// graveyard, and Magar himself is not affected.
func TestS1110MagarsBodyIsExiledInsteadOfLeaving(t *testing.T) {
	g, me, _, body := s1110MagarTable(t)
	effectstest.DestroyNow(t, g, body)
	if me.Graveyard.Contains(body) {
		t.Fatal("the face-down creature went to the graveyard")
	}
	if !g.Exile.Contains(body) {
		t.Fatal("the face-down creature was not exiled")
	}
}

// A creature with no listing is not touched by the body's replacement: a
// Bear dies normally beside it.
func TestS1110MagarsReplacementIsOnlyTheBodys(t *testing.T) {
	g, me, _, _ := s1110MagarTable(t)
	bear := effectstest.BfCardWithOracle(g, me, "Bear", "Creature — Bear", "")
	effectstest.DestroyNow(t, g, bear)
	if !me.Graveyard.Contains(bear) {
		t.Error("another creature was not put into the graveyard")
	}
}
