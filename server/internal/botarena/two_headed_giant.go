package botarena

import (
	"errors"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// setTwoHeadedGiant applies Config.TwoHeadedGiant to a game still in its
// lobby (ADR 0248). Off changes nothing.
//
// STUB until var2hg1's engine option lands (#8521): it refuses.
func setTwoHeadedGiant(_ *game.Game, on bool) error {
	if !on {
		return nil
	}
	return errors.New("botarena: two-headed giant: this engine has no Two-Headed Giant option yet")
}
