package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// urSphinxTop puts c on top of p's library.
func urSphinxTop(p *game.Player, c game.Card) uuid.UUID {
	c.InstanceID, c.Owner, c.Controller = uuid.New(), p.ID, p.ID
	p.Library.PushTop(c)
	return c.InstanceID
}

// "For each player, you may cast a card that player milled this way without
// paying its mana cost" prints no window, so the casts are made while the
// trigger resolves (CR 608.2g): one card from each player's pile, whatever
// its type, in the declare attackers step, and a card passed over is not
// castable afterwards.
func TestUrSphinxCastsOneMilledCardFromEachPlayerAsItResolves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ur := effectstest.PushCatalogPermanent(g, me.ID, "The Ur-Sphinx", "Legendary Creature — Sphinx Avatar", effectstest.UrSphinxOracle, false)
	mine := urSphinxTop(me, game.Card{Name: "My Creature", TypeLine: "Creature — Bear", ManaCost: "{5}{G}", Power: 5, Toughness: 5})
	theirs := urSphinxTop(opp, game.Card{Name: "Their Sorcery", TypeLine: "Sorcery", ManaCost: "{5}{U}"})
	effectstest.DeclareAttack(t, g, opp.ID, ur)
	effectstest.PassPriorityAroundTable(t, g)

	effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordFreeCast, mine)
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, mine, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast my milled creature: %v", err)
	}
	effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordFreeCast, theirs)
	effectstest.DeclineResolutionCast(t, g, me.ID)
	for i := 0; i < game.MaxPlayers && effectstest.ResolutionCastOfferFor(g, me.ID) != nil; i++ {
		effectstest.DeclineResolutionCast(t, g, me.ID)
	}
	effectstest.CastInsideTheResolution(t, g, mine)
	if err := g.CastSpell(me.ID, theirs, game.CastSpellParams{FromZone: string(game.ZoneGraveyard), Strict: true}); err == nil {
		t.Error("a card that was not cast while the trigger resolved was cast afterwards")
	}
}
