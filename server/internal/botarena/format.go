package botarena

import (
	"errors"
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// setFormat applies Config.Format to a game still in its lobby, as a
// host's create-table form does (ADR 0222 §1). The empty format is
// Commander and changes nothing.
func setFormat(g *game.Game, f game.Format) error {
	if f == "" || f == game.FormatCommander {
		return nil
	}
	if _, ok := game.LookupFormat(f); !ok {
		return fmt.Errorf("botarena: format: unknown format %q", f)
	}
	if len(g.Seats) == 0 {
		return errors.New("botarena: format: no seat to set it")
	}
	if err := g.UpdateSettings(g.Seats[0].ID, game.SettingsPatch{Format: &f}); err != nil {
		return fmt.Errorf("botarena: format: %w", err)
	}
	return nil
}
