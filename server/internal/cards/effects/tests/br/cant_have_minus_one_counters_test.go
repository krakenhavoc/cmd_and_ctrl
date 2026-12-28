package testsbr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "Creatures you control can't have -1/-1 counters put on them" is a
// prohibition (CR 101.2), so a cost that puts one there can't be paid.
// Devoted Druid's ruling (2018-12-07): "If you can't put -1/-1 counters on
// Devoted Druid (due to an effect such as that of Solemnity), you can't
// activate its second ability. If you can put counters on it, but that is
// modified by an effect (such as that of Vizier of Remedies), you can".

const cantMinusDruidOracle = "cb814e16-acf7-41d5-a357-1323dcc369f3"

func cantMinusPush(g *game.Game, who uuid.UUID, name, typeLine, oracle string, tapped bool) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: typeLine, OracleID: oracle,
		Power: 2, Toughness: 2, Owner: who, Controller: who, Tapped: tapped,
	})
}

func TestDevotedDruidCantUntapItselfWhenItCantHaveMinusOneCounters(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine, oracle string
		theirs, want           bool // want: the Druid untaps
	}{
		{name: "Melira, Sylvok Outcast", typeLine: "Legendary Creature — Human Scout", oracle: "a6f72f15-d103-49fb-a808-054b278d00a8"},
		{name: "Darksteel Angel", typeLine: "Artifact Creature — Angel", oracle: "d0259f7d-9bd7-4722-8fb9-439768308516"},
		{name: "Melira, Sylvok Outcast", typeLine: "Legendary Creature — Human Scout", oracle: "a6f72f15-d103-49fb-a808-054b278d00a8", theirs: true, want: true},
		{name: "Vizier of Remedies", typeLine: "Creature — Human Cleric", oracle: "79770e65-740a-44c7-bea2-a24e6a722c22", want: true},
	} {
		g := effectstest.NewCatalogGame(t)
		me, other := g.Seats[0].ID, g.Seats[0].ID
		if tc.theirs {
			other = g.Seats[1].ID
		}
		cantMinusPush(g, other, tc.name, tc.typeLine, tc.oracle, false)
		druid := cantMinusPush(g, me, "Devoted Druid", "Creature — Elf Druid", cantMinusDruidOracle, true)
		err := g.ActivateCatalogAbility(me, druid, 0, game.ActivateAbilityParams{})
		if (err == nil) != tc.want {
			t.Errorf("%s (theirs %v): activating Devoted Druid's untap gave error %v, want it payable: %v", tc.name, tc.theirs, err, tc.want)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if c, _ := g.LookupCardForEffect(druid); c.Tapped == tc.want {
			t.Errorf("%s (theirs %v): the Druid is tapped %v, want %v", tc.name, tc.theirs, c.Tapped, !tc.want)
		}
	}
}

// Blight puts -1/-1 counters on a creature, so one that can't have them
// can't be chosen for it.
func TestACreatureThatCantHaveMinusOneCountersCantBeBlighted(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0].ID
	cantMinusPush(g, me, "Bear", "Creature — Bear", "", false)
	if n := len(g.BlightOptionsForEffect(me)); n != 1 {
		t.Fatalf("setup: %d creatures to blight, want 1", n)
	}
	cantMinusPush(g, me, "Melira, Sylvok Outcast", "Legendary Creature — Human Scout", "a6f72f15-d103-49fb-a808-054b278d00a8", false)
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	if n := len(g.BlightOptionsForEffect(me)); n != 0 {
		t.Errorf("%d creatures can be blighted beside Melira, want none", n)
	}
}
