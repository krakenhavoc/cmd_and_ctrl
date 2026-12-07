package game

import (
	"testing"

	"github.com/google/uuid"
)

// affiliations_test.go — S82 seam S8-13: guilds, plane affiliations and
// the two monarchy rules.

func TestGuildColorsNormalisesAPair(t *testing.T) {
	for in, want := range map[string]string{
		"UW": "WU", "wu": "WU", "GB": "BG", "RW": "WR", "W": "", "WUB": "", "": "", "UU": "",
	} {
		if got := GuildColors(in); got != want {
			t.Errorf("GuildColors(%q) = %q, want %q", in, got, want)
		}
	}
}

// Joining a guild answers the one left; joining the same one is no change.
func TestJoinGuildLeavesTheOldOne(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0].ID
	var left string
	var ok bool
	g.WithWriteLock(func() { left, ok = g.JoinGuildForEffect(me, "UW") })
	if !ok || left != "" || g.GuildForEffect(me) != "WU" {
		t.Fatalf("first join: left %q ok %v guild %q", left, ok, g.GuildForEffect(me))
	}
	g.WithWriteLock(func() { left, ok = g.JoinGuildForEffect(me, "WU") })
	if ok || left != "" {
		t.Errorf("rejoining the same guild changed something: left %q ok %v", left, ok)
	}
	g.WithWriteLock(func() { left, ok = g.JoinGuildForEffect(me, "BR") })
	if !ok || left != "WU" || g.GuildForEffect(me) != "BR" {
		t.Errorf("second join: left %q ok %v guild %q", left, ok, g.GuildForEffect(me))
	}
	if !g.InGuildOfColorForEffect(me, "R") || g.InGuildOfColorForEffect(me, "W") {
		t.Error("the guild's colours read wrong")
	}
	g.WithWriteLock(func() { _, ok = g.JoinGuildForEffect(me, "WUB") })
	if ok {
		t.Error("a three-colour set made a guild")
	}
}

// The guild survives a snapshot round trip and a clone.
func TestAffiliationsSurviveSnapshotAndClone(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0].ID
	g.WithWriteLock(func() { g.JoinGuildForEffect(me, "BG") })
	g2, err := throughJSON(t, g.CaptureSnapshot()).RestoreStrict()
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if got := g2.GuildForEffect(me); got != "BG" {
		t.Errorf("restored guild %q, want BG", got)
	}
	c := g.Clone()
	g.WithWriteLock(func() { g.JoinGuildForEffect(me, "WU") })
	if got := c.GuildForEffect(me); got != "BG" {
		t.Errorf("the clone shares the guild: %q", got)
	}
}

// A plane affiliation is held only while its plane object is face up,
// one per kind.
func TestPlaneAffiliationEndsWithThePlane(t *testing.T) {
	installPlanes(t, testPlanes(40))
	g := newPlanechaseGame(t, 2, 7)
	me := g.Seats[0].ID
	plane := g.PlanarFaceUpCards()[0].InstanceID
	var ok bool
	g.WithWriteLock(func() { ok = g.JoinOnPlaneForEffect(me, AffiliationClan, "Abzan", plane) })
	if !ok || g.PlaneAffiliationForEffect(me, AffiliationClan) != "Abzan" {
		t.Fatalf("join on plane: ok %v clan %q", ok, g.PlaneAffiliationForEffect(me, AffiliationClan))
	}
	g.WithWriteLock(func() { g.JoinOnPlaneForEffect(me, AffiliationClan, "Temur", plane) })
	if got := g.PlaneAffiliationForEffect(me, AffiliationClan); got != "Temur" {
		t.Errorf("a second clan did not replace the first: %q", got)
	}
	if n := len(g.LivePlaneAffiliationsForEffect(me)); n != 1 {
		t.Errorf("%d live affiliations, want one per kind", n)
	}
	g.WithWriteLock(func() { ok = g.JoinOnPlaneForEffect(me, AffiliationClan, "Mardu", uuid.New()) })
	if ok {
		t.Error("a card that is not a face-up plane gave an affiliation")
	}
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me); err != nil {
			t.Fatalf("planeswalk: %v", err)
		}
	})
	if got := g.PlaneAffiliationForEffect(me, AffiliationClan); got != "" {
		t.Errorf("the clan outlived its plane: %q", got)
	}
	if n := len(g.LivePlaneAffiliationsForEffect(me)); n != 0 {
		t.Errorf("%d live affiliations after planeswalking away", n)
	}
}

// Getting rid of the monarchy leaves nobody the monarch; a printed
// "players can't become the monarch" on the battlefield stops anyone
// becoming it while it is there.
func TestMonarchyCanBeClearedAndBarredByAPermanent(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0].ID, g.Seats[1].ID
	g.WithWriteLock(func() { g.becomeMonarchLocked(me) })
	var ok bool
	g.WithWriteLock(func() { ok = g.ClearMonarchForEffect() })
	if !ok || g.Monarch != uuid.Nil {
		t.Fatalf("clear: ok %v monarch %v", ok, g.Monarch)
	}
	g.WithWriteLock(func() { ok = g.ClearMonarchForEffect() })
	if ok {
		t.Error("clearing an empty monarchy reported a change")
	}

	prev := CatalogPlayersCantBecomeMonarch
	t.Cleanup(func() { CatalogPlayersCantBecomeMonarch = prev })
	CatalogPlayersCantBecomeMonarch = func(key string) bool { return key == "democracy-test" }
	bar := pushCreatureToBattlefield(t, g, g.Seats[0])
	c := findZoneCard(g.Battlefield, bar)
	c.OracleID = "democracy-test"
	g.WithWriteLock(func() { g.becomeMonarchLocked(opp) })
	if g.Monarch != uuid.Nil {
		t.Fatal("a player became the monarch under democracy")
	}
	g.WithWriteLock(func() {
		if _, err := g.Battlefield.Remove(bar); err != nil {
			t.Fatal(err)
		}
		g.becomeMonarchLocked(opp)
	})
	if g.Monarch != opp {
		t.Error("the bar outlived the permanent")
	}
}
