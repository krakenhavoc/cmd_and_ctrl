package teststo

import (
	"reflect"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_enters_or_closures_trig150_test.go — the rest of
// #9970: "When(ever) this enters or …" and "When this enters and
// whenever …" rows whose condition is a closure, so the registry's
// pointer check (IsWhenThisEntersOrRow, #9969) can't read them. They now
// declare OwnEntry in their card files (effects.WithOwnEntry), or through
// the haunt helper. Once the permanent was in play, any token a batch
// made asked "X watches permanents entering the battlefield".

var trig150EntersOrRows = [][3]string{
	{"Inferno Titan", "Creature — Giant", "0ce47c8b-1e1f-463f-94f0-35ca00be89e6"},
	{"Orcish Bowmasters", "Creature — Orc Archer", "ea5103f5-27e0-4eb1-902c-7f34652d6bf3"},
	{"Patron of the Arts", "Creature — Human Noble", "47f8df80-abc9-4d46-8078-8fbc23430259"},
	{"Cryogen Relic", "Artifact", "106e9c0d-67a2-4db7-97d9-03e1ea1b40b5"},
	{"Kharis & The Beholder", "Legendary Creature — Human Beholder", "329f84dd-889c-4d03-a0bb-d96712ebcad8"},
	{"Absolver Thrull", "Creature — Thrull Cleric", "a9002245-0f33-48cb-96d3-fde884236eb5"},
}

// Each is already on the battlefield, so Beskir Shieldmate's Warrior
// can't trigger it, and the Warrior beside Blood Artist's drain gives
// the same game in every order. On develop each asked.
func TestATokenEnteringBesideAClosureEntersOrRowDoesNotAsk(t *testing.T) {
	for _, row := range trig150EntersOrRows {
		g := t75ShieldmateDies(t, row)
		me, opp := g.Seats[0], g.Seats[1]
		life, oppLife := me.Life, opp.Life
		if ch := t61Settle(t, g); ch != nil {
			t.Errorf("Beskir Shieldmate's Warrior and Blood Artist's drain beside %s asked: %q", row[0], ch.TriggerOrderWhy)
			continue
		}
		if me.Life != life+1 || opp.Life != oppLife-1 {
			t.Errorf("%s: life %d → %d and %d → %d, want +1 and -1", row[0], life, me.Life, oppLife, opp.Life)
		}
	}
}

// The token still matters to a "whenever a creature enters" watcher
// beside Inferno Titan: Soul's Attendant's "you may" sees the Warrior, so the order still
// shows.
func TestATokenEnteringBesideInfernoTitanAndSoulsAttendantStillAsks(t *testing.T) {
	g := t75ShieldmateDies(t, trig150EntersOrRows[0], [3]string{"Soul's Attendant", "Creature — Human Cleric", effectstest.OracleByName("Soul's Attendant")})
	if ch := t61Settle(t, g); ch == nil {
		t.Fatal("Beskir Shieldmate's Warrior beside Soul's Attendant and Inferno Titan did not ask")
	}
}

// trig150EntersOrExceptions are the catalog rows that watch EventETB
// beside another kind, match their own plain entry and none of the
// probe's, and yet must not declare OwnEntry, because their entry half
// sees other objects too.
//
// None is left: Projektor Inspector's "this creature or another
// Detective you control enters" now declares its subtype watch
// (trig150-2, #10025), so the scan skips it.
var trig150EntersOrExceptions = map[string]string{}

// A new "enters or …" row written as a closure fails here until it
// declares OwnEntry (effects.WithOwnEntry) or is listed above. The scan
// is the census #9970 was found with: every production row that watches
// EventETB beside another kind and declares none of Enters, OwnEntry
// and EntryWatch, whose condition matches its own plain entry and none
// of the probe entries TestEntersRowsMatchOnlyTheirOwnEntry uses. A row
// with an intervening condition the empty board fails (Redemption
// Choir's coven) is out of its sight.
func TestEntersOrClosureRowsDeclareOwnEntry(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	var others []game.Event
	for _, p := range []*game.Player{me, opp} {
		for _, typeLine := range []string{
			"Artifact", "Creature — Human Elf Zombie", "Basic Land — Forest", "Enchantment — Aura",
			"Token Creature — Soldier", "Legendary Planeswalker — Jace",
		} {
			id := effectstest.PushCatalogPermanent(g, p.ID, "Probe", typeLine, "", false)
			for _, from := range []game.ZoneKind{"", game.ZoneStack, game.ZoneGraveyard, game.ZoneExile, game.ZoneHand} {
				others = append(others, game.Event{Kind: game.EventETB, CardID: id, Actor: p.ID, EnteredFrom: from, EnteredFromOwner: p.ID})
			}
		}
	}
	seen, excepted := 0, 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			if !slices.Contains(r.Watches, game.EventETB) || len(r.Watches) < 2 || r.AppliesTo == nil {
				continue
			}
			if r.OwnEntry {
				seen++
				continue
			}
			if r.Enters || !reflect.ValueOf(r.EntryWatch).IsZero() {
				continue
			}
			src := &game.Card{InstanceID: uuid.New(), Name: key, OracleID: key, Owner: me.ID, Controller: me.ID}
			other, own := false, false
			g.WithWriteLock(func() {
				for _, o := range others {
					if r.AppliesTo(o, src, game.Characteristic{}, g) {
						other = true
						return
					}
				}
				own = r.AppliesTo(game.Event{Kind: game.EventETB, CardID: src.InstanceID, Actor: me.ID}, src, game.Characteristic{}, g)
			})
			if other || !own {
				continue
			}
			if _, ok := trig150EntersOrExceptions[r.Key]; ok {
				excepted++
				continue
			}
			t.Errorf("%s row %d (%s) watches %v and matches only its own entry, but doesn't declare OwnEntry: wrap it in effects.WithOwnEntry, or list it in trig150EntersOrExceptions with the reason", key, i, r.Key, r.Watches)
		}
	}
	if excepted != len(trig150EntersOrExceptions) {
		t.Errorf("%d of %d exceptions still found: drop the ones that no longer match", excepted, len(trig150EntersOrExceptions))
	}
	if seen < 150 {
		t.Fatalf("only %d OwnEntry rows over EventETB and another kind: the scan reads the wrong registry", seen)
	}
	t.Logf("%d OwnEntry rows over EventETB and another kind", seen)
}
