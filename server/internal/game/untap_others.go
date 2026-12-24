package game

import "github.com/google/uuid"

// untap_others.go: whether a permanent untaps on other players' turns
// (#8010). Endbringer's "Untap this creature during each other player's
// untap step", Seedborn Muse's "Untap all permanents you control during
// each other player's untap step" and the rest of the UntapStepPermission
// family (CR 502.3) untap a permanent before the next player's turn, so
// tapping it on any turn costs it no block on the next one. The view
// stamps it (CardView.untaps_on_others_turns) for the bot seat.

// OtherUntapStepCheckerLocked reports, for many permanents at one instant,
// whether a live untap-step permission untaps each one during the untap
// step of every live player other than its controller. Restrictions and
// skips are left to CardView.no_untap. Caller holds g.mu; it does not
// recompute layers.
func (g *Game) OtherUntapStepCheckerLocked() func(c *Card) bool {
	perms := map[uuid.UUID][]boundUntapPermission{}
	live := false
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		bound := g.activeUntapStepPermissionsLocked(p.ID)
		perms[p.ID] = bound
		live = live || len(bound) > 0
	}
	return func(c *Card) bool {
		if !live || c == nil {
			return false
		}
		others := 0
		for id, bound := range perms {
			if id == c.Controller {
				continue
			}
			others++
			untaps := false
			for _, bp := range bound {
				if bp.permission.Untaps(g, bp.source, c) {
					untaps = true
					break
				}
			}
			if !untaps {
				return false
			}
		}
		return others > 0
	}
}
