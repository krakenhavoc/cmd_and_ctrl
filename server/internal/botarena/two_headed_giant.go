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
	// Every arena seat is a bot, and at a team table the wire says so,
	// as the lobby's bot seats do (PlayerView.IsBot): a bot counts on a
	// teammate to join its plan only when that teammate is a bot too
	// (#8521, heuristic team_race.go). Free-for-all tables are left as
	// they were, so their measurements do not move.
	for _, p := range g.Seats {
		if err := g.SetBot(p.ID, arenaBotTier, ""); err != nil {
			return fmt.Errorf("botarena: two-headed giant: mark %s a bot: %w", p.Name, err)
		}
	}
	return nil
}

// arenaBotTier is the policy tier an arena seat is marked with where the
// wire must say it is a bot (setTwoHeadedGiant).
const arenaBotTier = "arena"

// setEmperor applies Config.Emperor to a new game before any seat is
// added: the table option ADR 0250 adds, which raises the seat cap to six
// and which Start turns into two teams of three by seat. Off changes
// nothing. Set on the engine directly, past the lobby's
// ErrEmperorNotOffered, as for Two-Headed Giant.
func setEmperor(g *game.Game, on bool, size, teams int) error {
	if !on {
		return nil
	}
	patch := game.SettingsPatch{Emperor: &on}
	// ADR 0250 §12: a larger layout is a Casual table's only. The option
	// changes only the deck check, which the arena doesn't run.
	if size != 0 || teams != 0 {
		patch.Casual = &on
	}
	if size != 0 {
		patch.EmperorTeamSize = &size
	}
	if teams != 0 {
		patch.EmperorTeams = &teams
	}
	if err := g.UpdateSettings(uuid.Nil, patch); err != nil {
		return fmt.Errorf("botarena: emperor: %w", err)
	}
	return nil
}
