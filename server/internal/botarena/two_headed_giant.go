package botarena

import (
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// setTwoHeadedGiant applies Config.TwoHeadedGiant to a game still in its
// lobby: the table option ADR 0248 adds, which Start turns into two teams
// of two by seat (teams.go). Off changes nothing. The arena sets it on
// the engine directly, past the lobby's ErrTwoHeadedGiantNotOffered, as
// it does every option it measures before the lobby offers it.
func setTwoHeadedGiant(g *game.Game, on bool) error {
	if !on {
		return nil
	}
	if len(g.Seats) == 0 {
		return errors.New("botarena: two-headed giant: no seat to set it")
	}
	if err := g.UpdateSettings(g.Seats[0].ID, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		return fmt.Errorf("botarena: two-headed giant: %w", err)
	}
	return nil
}

// setEmperor applies Config.Emperor to a new game before any seat is
// added: the table option ADR 0250 adds, which raises the seat cap to six
// and which Start turns into two teams of three by seat. Off changes
// nothing. Set on the engine directly, past the lobby's
// ErrEmperorNotOffered, as for Two-Headed Giant.
func setEmperor(g *game.Game, on bool) error {
	if !on {
		return nil
	}
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{Emperor: &on}); err != nil {
		return fmt.Errorf("botarena: emperor: %w", err)
	}
	return nil
}
