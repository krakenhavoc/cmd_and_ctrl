package botarena

import (
	"errors"
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// setPlanechase applies Config.Planechase to a game still in its lobby:
// the table option a host turns on in the create-table form (ADR 0216).
// Off changes nothing.
func setPlanechase(g *game.Game, on bool) error {
	if !on {
		return nil
	}
	if len(g.Seats) == 0 {
		return errors.New("botarena: planechase: no seat to set it")
	}
	if err := g.UpdateSettings(g.Seats[0].ID, game.SettingsPatch{Planechase: &on}); err != nil {
		return fmt.Errorf("botarena: planechase: %w", err)
	}
	return nil
}
