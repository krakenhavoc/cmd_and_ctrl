package lobby

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/auth"
)

// S82 GAP10 seam S10-03: while a seat's deck makes commanders secret
// (Command From the Shadows), each seat's commanders reach its own player
// alone.

func TestSecretCommandersReachOnlyTheirOwnSeat(t *testing.T) {
	game := uuid.New()
	mine, theirs := uuid.New(), uuid.New()
	user := uuid.New()
	row := func(id uuid.UUID, userID string, secret bool) SeatInfo {
		return SeatInfo{
			PlayerID:         id,
			UserID:           userID,
			CommanderCards:   []myDeckCommander{{Name: "Test Commander"}},
			ColorIdentity:    []string{"W"},
			commanders:       &seatCommanders{cards: []myDeckCommander{{Name: "Test Commander"}}, identity: []string{"W"}},
			secretCommanders: secret,
		}
	}
	meta := GameMeta{Players: []SeatInfo{row(mine, user.String(), false), row(theirs, "", true)}}

	// A player session on the table sees its own seat's and no other.
	out := withSecretCommanders(meta, auth.Principal{GameID: game, Role: auth.RolePlayer, PlayerID: mine}, game)
	if len(out.Players[0].CommanderCards) != 1 || len(out.Players[1].CommanderCards) != 0 || len(out.Players[1].ColorIdentity) != 0 {
		t.Errorf("player view: own %v, other %v / %v", out.Players[0].CommanderCards, out.Players[1].CommanderCards, out.Players[1].ColorIdentity)
	}
	// The same account signed in elsewhere sees its own seat's.
	out = withSecretCommanders(meta, auth.Principal{UserID: user}, game)
	if len(out.Players[0].CommanderCards) != 1 || len(out.Players[1].CommanderCards) != 0 {
		t.Errorf("account view: own %v, other %v", out.Players[0].CommanderCards, out.Players[1].CommanderCards)
	}
	// A spectator sees none.
	out = withSecretCommanders(meta, auth.Principal{GameID: game, Role: auth.RoleSpectator}, game)
	if len(out.Players[0].CommanderCards) != 0 || len(out.Players[1].CommanderCards) != 0 {
		t.Error("a spectator was told a secret commander")
	}
	// The caller's copy is untouched.
	if len(meta.Players[1].CommanderCards) != 1 {
		t.Error("withSecretCommanders changed the caller's seats")
	}
	// No seat makes them secret: nothing changes.
	meta.Players[1].secretCommanders = false
	out = withSecretCommanders(meta, auth.Principal{GameID: game, Role: auth.RoleSpectator}, game)
	if len(out.Players[1].CommanderCards) != 1 {
		t.Error("commanders were hidden at a table without the conspiracy")
	}
}
