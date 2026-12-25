package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8010: a permanent that an untap-step permission untaps during every
// other player's untap step (Endbringer's own) is stamped
// untaps_on_others_turns; one that untaps only in its controller's step
// is not.
func TestUntapsOnOthersTurnsStampsAnEndbringer(t *testing.T) {
	g := buildActiveGame(t)
	owner := g.Seats[0]
	selfID, plainID := uuid.New(), uuid.New()
	prev := game.CatalogUntapStepPermissions
	game.CatalogUntapStepPermissions = func(key string) []game.UntapStepPermission {
		if key != "untaps-itself" {
			return nil
		}
		return []game.UntapStepPermission{{
			AppliesTo: func(_ *game.Game, source *game.Card, active uuid.UUID) bool { return active != source.Controller },
			Untaps:    func(_ *game.Game, source, target *game.Card) bool { return target.InstanceID == source.InstanceID },
		}}
	}
	t.Cleanup(func() { game.CatalogUntapStepPermissions = prev })
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(game.Card{
			InstanceID: selfID, Name: "Endbringer", OracleID: "untaps-itself",
			Owner: owner.ID, Controller: owner.ID, Tapped: true,
		})
		g.Battlefield.PushTop(game.Card{
			InstanceID: plainID, Name: "Grizzly Bears", Owner: owner.ID, Controller: owner.ID, Tapped: true,
		})
	})
	v := ViewOfGameFor(g, owner.ID.String())
	got := map[string]bool{}
	for _, c := range v.Battlefield.Cards {
		got[c.InstanceID] = c.UntapsOnOthersTurns
	}
	if !got[selfID.String()] {
		t.Error("the permanent that untaps in every other player's untap step is not stamped")
	}
	if got[plainID.String()] {
		t.Error("a permanent with no permission is stamped")
	}
}
