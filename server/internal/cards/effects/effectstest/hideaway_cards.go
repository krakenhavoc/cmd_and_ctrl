package effectstest

import (
	"fmt"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// hideaway_cards_test.go — ADR 0091 (#1331) through the catalog: the
// Hideaway trigger's look-and-choose, and the four proof cards' linked
// free play. The engine half (the FaceDownHidden viewer rule, the link,
// playing a face-down card out of exile) is game/hideaway_test.go.

// stackTopLibrary pushes named cards onto the TOP of p's library, the
// first name ending up on top. Returns their IDs in that order.
func StackTopLibrary(p *game.Player, names ...string) []uuid.UUID {
	ids := make([]uuid.UUID, len(names))
	for i := len(names) - 1; i >= 0; i-- {
		c := game.NewCard(names[i], p.ID)
		c.TypeLine = "Sorcery"
		c.ManaCost = "{3}{R}"
		ids[i] = c.InstanceID
		p.Library.PushTop(c)
	}
	return ids
}

func HiddenCardsIn(g *game.Game) []game.Card {
	var out []game.Card
	for _, c := range g.Exile.Cards {
		if c.FaceDownKind == game.FaceDownHidden {
			out = append(out, c)
		}
	}
	return out
}

// PlayHiddenGrant is the free-cast permission over a hidden card, or nil.
// It is only ever open together with the offer that asks for the cast
// (ADR 0091's 2026-12-27 amendment, #9082), so one without the other is a
// permission that outlived its prompt, or a prompt nobody can take, and
// panics.
func PlayHiddenGrant(g *game.Game, id uuid.UUID) *game.CastPermission {
	var perm *game.CastPermission
	g.ReadSnapshot(func() { perm = g.CastPermissionOnCardByIDForEffect(id) })
	if offer := HiddenCastOffer(g, id); (offer != nil) != (perm != nil) {
		panic(fmt.Sprintf("hidden card %s: offer %+v, permission %+v: want both or neither", id, offer, perm))
	}
	return perm
}

// HiddenCastOffer is the open resolution_cast prompt over a hidden card, or
// nil.
func HiddenCastOffer(g *game.Game, id uuid.UUID) *game.PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceResolutionCast && slices.Contains(c.DiscardOptions, id) {
			return c
		}
	}
	return nil
}

// enterWithHideaway puts a hideaway card onto the battlefield from
// seat 0's hand through the real entry — cast, or a land play — lets
// the hideaway trigger resolve, and answers its pick with `pick`.
func EnterWithHideaway(t *testing.T, g *game.Game, c game.Card, pick uuid.UUID) {
	t.Helper()
	me := g.Seats[0]
	me.Hand.PushTop(c)
	if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast / play %s: %v", c.Name, err)
	}
	PassPriorityAroundTable(t, g)
	AnswerChooseCards(t, g, me.ID, pick)
	PassPriorityAroundTable(t, g)
}

func CardOnBattlefield(g *game.Game, id uuid.UUID) (game.Card, bool) {
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == id {
			return c, true
		}
	}
	return game.Card{}, false
}
