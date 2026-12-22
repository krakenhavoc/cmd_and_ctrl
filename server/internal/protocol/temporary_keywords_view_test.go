package protocol

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7243: `temporary_keywords` reaches every viewer beside `abilities`, and
// is cleared for one who cannot see the card.
func TestTemporaryKeywordsReachTheWire(t *testing.T) {
	g := buildActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	human := game.NewCard("Human", me.ID)
	human.TypeLine = "Token Creature — Human"
	g.WithWriteLock(func() {
		human.KnownBy = map[uuid.UUID]bool{me.ID: true, opp.ID: true}
		g.Battlefield.PushTop(human)
		g.RegisterScopedEffectForEffect(uuid.New(), g.PinnedObjectsLocked(human.InstanceID),
			[]game.Mod{game.AddKeywordsMod("indestructible")}, g.UntilEndOfTurnDuration(), "Localized Destruction")
	})
	g.BumpLayerVersionForTest()
	v := ViewOfGame(g)
	for _, viewer := range []string{me.ID.String(), opp.ID.String(), ""} {
		fv := FilterViewFor(v, viewer)
		found := false
		for _, c := range fv.Battlefield.Cards {
			if c.InstanceID != human.InstanceID.String() {
				continue
			}
			found = true
			if !slices.Contains(c.Abilities, "indestructible") || !slices.Equal(c.TemporaryKeywords, []string{"indestructible"}) {
				t.Errorf("viewer %q: abilities %v, temporary %v", viewer, c.Abilities, c.TemporaryKeywords)
			}
		}
		if !found {
			t.Fatalf("viewer %q: the token is missing", viewer)
		}
	}
}
