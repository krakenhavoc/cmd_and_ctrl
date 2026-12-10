package game

import "testing"

// other_rank_activation_test.go — S82 seam S10-04 (#6479): the permission to
// activate another player's rank ability (other_rank_activation.go). The
// activation itself is driven end to end by First Officer (Rank)'s card test.

func TestS1004OtherRankPermissionOpensOnlyAnotherPlayersRank(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	theirs := Card{Name: "Their Rank", TypeLine: "Rank", Owner: opp.ID, Controller: opp.ID}
	mine := Card{Name: "My Rank", TypeLine: "Rank", Owner: me.ID, Controller: me.ID}
	notRank := Card{Name: "Their Vanguard", TypeLine: "Vanguard", Owner: opp.ID, Controller: opp.ID}
	once := ActivatedAbilityShape{Label: "x", OnlyOnce: true}
	g.WithWriteLock(func() {
		if g.otherRankActivationLocked(me.ID, theirs, ZoneCommand) || g.MayActivateForEffect(me.ID, theirs, ZoneCommand, once, AbilityOrigin{}) {
			t.Fatal("another player's rank is open with no permission")
		}
		g.GrantOtherRankActivationForEffect(me.ID)
		if !g.MayActivateForEffect(me.ID, theirs, ZoneCommand, once, AbilityOrigin{}) {
			t.Error("the permission does not open another player's rank")
		}
		if g.otherRankActivationLocked(me.ID, mine, ZoneCommand) || g.otherRankActivationLocked(me.ID, notRank, ZoneCommand) ||
			g.otherRankActivationLocked(me.ID, theirs, ZoneBattlefield) {
			t.Error("the permission reaches something other than another player's rank in the command zone")
		}
		if len(g.OtherRanksForEffect(opp.ID)) != 0 {
			t.Error("a player with no permission is shown other ranks")
		}
		g.spendOtherRankActivationLocked(me.ID)
		g.spendOtherRankActivationLocked(me.ID)
		if g.OtherRankActivationsForEffect(me.ID) != 0 || g.MayActivateForEffect(me.ID, theirs, ZoneCommand, once, AbilityOrigin{}) {
			t.Error("a spent permission still opens the rank")
		}
	})
}
