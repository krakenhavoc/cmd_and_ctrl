package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// goad_teammate.go is #8731 (judged108): at a Two-Headed Giant table a
// goad or suspect pick went at the teammate's biggest creature. Hot
// Pursuit goaded the teammate's Don Andres (seed 10800000, round 7), and
// Nelly Borca suspected the teammate's Blaster Hulk (10800001, round 7)
// and Redemption Choir (10800403, round 8). goadTargetsValue priced every
// creature the bot doesn't control by its whole body, as the attack the
// goad turns away from the bot. A teammate's creature never attacks the
// bot (CR 102.3), so the goad turns nothing away; it only makes the team's
// creature attack each combat, and a suspected one can't block for the
// team (CR 701.60c).

// goadSparesMate reports whether c is the teammate's creature, priced by
// targetsValue as the bot's own permanent is (cardTargetValue's team
// branch) instead of by its body.
func (st *state) goadSparesMate(cfg Config, c *protocol.CardView) bool {
	return cfg.GoadSparesTeammate && st.mateCard(c)
}
