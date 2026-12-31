package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_own_death_8572_test.go — #8572's last reader row.
// After #8635, 3 of Uro's 30 replayed pairs still asked because Wurmcoil
// Engine was in play: its "When this dies" row was read as watching
// Uro's sacrifice. It fires only on its own death, and nothing in Uro's
// pair touches it, so the pair no longer asks. Blood Artist, which sees
// any creature die, still makes it ask
// (TestAnEscapedUrosPairDoesNotAskBesideADeathWatcher).

func TestUrosPairDoesNotAskBesideAnotherCreaturesDiesRow(t *testing.T) {
	parallelUnlessRace(t)
	forest := []t8572Land{{"Forest", "Basic Land — Forest"}}
	wurmcoil := func(g *game.Game, me *game.Player) {
		effectstest.PushCatalogPermanent(g, me.ID, "Wurmcoil Engine", "Artifact Creature — Phyrexian Wurm", effectstest.OracleByName("Wurmcoil Engine"), false)
	}
	a, b := uroOrdersAgree(t, "Forest", forest, nil, wurmcoil)
	if a != b {
		t.Fatalf("the order shows:\n%s\n%s", a, b)
	}
	if !strings.Contains(a, "Wurmcoil Engine/") {
		t.Fatalf("Wurmcoil Engine left the battlefield: %s", a)
	}
	asked, got := t8572Uro(t, game.TriggerOrderWhenItMatters, false, "Forest", forest, nil, wurmcoil)
	if asked != 0 {
		t.Errorf("Uro's pair beside Wurmcoil Engine asked %d times", asked)
	}
	if got != a {
		t.Errorf("the unasked game differs:\n%s\n%s", got, a)
	}
}

// TestOwnDeathRowsWatchOnlyTheirOwnObject holds every row marked
// TriggeredAbility.Dies, which the trigger-order check sets aside when no
// item touches its object (ownDeathSetAsideLocked), to firing on nothing but
// its own object's death.
func TestOwnDeathRowsWatchOnlyTheirOwnObject(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	rows, matchedSelf := 0, 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for _, r := range d.Triggered {
			if !r.Dies {
				continue
			}
			rows++
			for _, k := range r.Watches {
				if k != game.EventLTB && k != game.EventETB {
					t.Errorf("%s: a Dies row watches %q", key, k)
				}
			}
			if r.AppliesTo == nil {
				t.Errorf("%s: a Dies row with no AppliesTo matches everything", key)
				continue
			}
			self := game.Card{InstanceID: uuid.New(), Name: key, TypeLine: "Creature", Owner: me.ID, Controller: me.ID}
			lki := game.Characteristic{Types: []string{"Creature"}}
			for _, zone := range []game.ZoneKind{game.ZoneGraveyard, game.ZoneExile, game.ZoneHand} {
				applies := func(on uuid.UUID) (out bool) {
					g.WithWriteLock(func() {
						out = r.AppliesTo(game.Event{Kind: game.EventLTB, CardID: on, Actor: me.ID, OldZone: game.ZoneBattlefield, NewZone: zone, Seq: 1 << 40}, &self, lki, g)
					})
					return out
				}
				if applies(uuid.New()) {
					t.Errorf("%s declares Dies but matches another object leaving for %v", key, zone)
				}
				if applies(self.InstanceID) {
					if zone != game.ZoneGraveyard {
						t.Errorf("%s declares Dies but matches its own move to %v", key, zone)
					}
					matchedSelf++
				}
			}
		}
	}
	if rows == 0 || matchedSelf == 0 {
		t.Fatalf("%d Dies rows, %d matched their own death: the probe reads the wrong registry", rows, matchedSelf)
	}
}
