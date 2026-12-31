package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// death_stops_test.go — ADR 0241's amendment of 2026-12-23 (#6610).

// Every catalogued replacement that takes another creature's death away
// declares whose (ReplacementEffect.StopsDeaths), and none declares less
// than it does. The creature is a black Zombie Knight Warlock, unenchanted, moved
// from the battlefield to its owner's graveyard, for each of the source's
// controller and an opponent, as a card and as a token.
func TestReplacementsThatStopADeathDeclareIt(t *testing.T) {
	seen := 0
	for _, spec := range effects.All() {
		for i := range spec.Replacements {
			r := &spec.Replacements[i]
			if r.AppliesTo == nil || r.FromGraveyard || r.EntryOnly || !watchesMoves(r.Watches) {
				continue
			}
			for _, mine := range []bool{true, false} {
				for _, token := range []bool{false, true} {
					stopped := stopsDeath(t, spec, r, mine, token)
					if !stopped {
						continue
					}
					seen++
					d := r.StopsDeaths
					whose := d.Whose == game.DeathStopAll || (mine && d.Whose == game.DeathStopYours) || (!mine && d.Whose == game.DeathStopOpponents)
					if !whose || (token && d.NontokenOnly) {
						t.Errorf("%s: %q stops a creature's death (its controller's: %v, token: %v) and declares %+v", spec.Name, r.Label, mine, token, d)
					}
				}
			}
		}
	}
	if seen < 40 {
		t.Errorf("saw %d stopped deaths, want the catalog's 40 or more", seen)
	}
}

func watchesMoves(kinds []game.EventKind) bool {
	for _, k := range kinds {
		if k == game.EventZoneMove {
			return true
		}
	}
	return len(kinds) == 0
}

// stopsDeath runs r on a creature's death and reports whether it still
// reaches a graveyard.
func stopsDeath(t *testing.T, spec effects.Spec, r *game.ReplacementEffect, mine, token bool) (stopped bool) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, owner := g.Seats[0], g.Seats[1]
	if mine {
		owner = me
	}
	src := effectstest.B12Push(g, me.ID, spec.Name, "Artifact", spec.OracleID, 0, 0)
	rat := game.Card{
		InstanceID: uuid.New(), Name: "Rat", TypeLine: "Creature — Zombie Knight Warlock", ManaCost: "{B}", Colors: []string{"B"},
		Power: 1, Toughness: 1, Owner: owner.ID, Controller: owner.ID,
	}
	if token {
		rat.TypeLine = "Token " + rat.TypeLine
	}
	id := effectstest.PushBattlefieldCardWithTimestamp(g, rat)
	g.WithWriteLock(func() {
		s, ok := g.LookupCardForEffect(src)
		if !ok {
			t.Fatalf("%s is not on the battlefield", spec.Name)
		}
		ev := &game.ReplacementEvent{Kind: game.RepEventMove, CardID: id, OldZone: game.ZoneBattlefield,
			NewZone: game.ZoneGraveyard, NewZoneOwner: owner.ID}
		if !r.AppliesTo(ev, g, &s) {
			return
		}
		if r.Replace != nil {
			if err := r.Replace(ev, g, &s); err != nil {
				t.Logf("%s: %v", spec.Name, err)
			}
		}
		stopped = ev.NewZone != game.ZoneGraveyard
	})
	return stopped
}

// The rows reach the wire, and go with the permanent's abilities.
func TestDeathStopsOnTheWire(t *testing.T) {
	want := map[string]*protocol.DeathStopView{
		"Rest in Peace":            {Whose: "all"},
		"Leyline of the Void":      {Whose: "opponents", NontokenOnly: true},
		"Forbidden Crypt":          {Whose: "yours", NontokenOnly: true},
		"Hushbringer":              {Whose: "all"},
		"Kalitas, Traitor of Ghet": {Whose: "opponents", NontokenOnly: true},
		"Stone of Erech":           {Whose: "opponents"},
		"Wheel of Sun and Moon":    {Whose: "all", NontokenOnly: true},
		"Necromancer's Magemark":   {Whose: "yours"},
		"Dryad Militant":           nil,
		"Torpor Orb":               nil,
	}
	for _, spec := range effects.All() {
		w, ok := want[spec.Name]
		if !ok {
			continue
		}
		delete(want, spec.Name)
		g := effectstest.NewCatalogGame(t)
		id := effectstest.B12Push(g, g.Seats[0].ID, spec.Name, "Enchantment", spec.OracleID, 0, 0)
		read := func() *protocol.DeathStopView {
			var out *protocol.DeathStopView
			for _, c := range protocol.ViewOfGame(g).Battlefield.Cards {
				for _, r := range c.AbilityRows {
					if c.InstanceID == id.String() && r.StopsDeaths != nil {
						out = r.StopsDeaths
					}
				}
			}
			return out
		}
		if got := read(); (got == nil) != (w == nil) || (got != nil && *got != *w) {
			t.Errorf("%s: stops_deaths = %+v, want %+v", spec.Name, got, w)
		}
		g.WithWriteLock(func() {
			ctx := effects.NewContext(g, &game.StackItem{Controller: g.Seats[1].ID, SourceCardID: id})
			if err := effects.UntilEndOfTurn(ctx, id, nil, "loses all abilities", game.LoseAllAbilitiesMod()); err != nil {
				t.Fatal(err)
			}
		})
		if got := read(); got != nil {
			t.Errorf("%s with no abilities still sends %+v", spec.Name, got)
		}
	}
	for name := range want {
		t.Errorf("%s is not in the catalog", name)
	}
}

// TestDiesOnlyReplacementsSeeOnlyDeaths holds every replacement that
// declares ReplacementEffect.DiesOnly (#10346) to it: a creature card or
// token of either player's moving between any two zones but the
// battlefield and a graveyard never matches, and neither does a damage
// event. At least one matches a death, so the probe's events are real.
func TestDiesOnlyReplacementsSeeOnlyDeaths(t *testing.T) {
	seen, died := 0, 0
	moves := [][2]game.ZoneKind{
		{game.ZoneBattlefield, game.ZoneExile}, {game.ZoneBattlefield, game.ZoneHand}, {game.ZoneBattlefield, game.ZoneLibrary},
		{game.ZoneLibrary, game.ZoneGraveyard}, {game.ZoneHand, game.ZoneGraveyard}, {game.ZoneStack, game.ZoneGraveyard},
		{game.ZoneGraveyard, game.ZoneExile}, {game.ZoneLibrary, game.ZoneExile},
	}
	for _, spec := range effects.All() {
		for i := range spec.Replacements {
			r := &spec.Replacements[i]
			if !r.DiesOnly {
				continue
			}
			seen++
			if r.AppliesTo == nil {
				t.Errorf("%s: %q declares DiesOnly with no AppliesTo", spec.Name, r.Label)
				continue
			}
			for _, mine := range []bool{true, false} {
				for _, token := range []bool{false, true} {
					if stopsDeath(t, spec, r, mine, token) {
						died++
					}
					for _, m := range moves {
						if diesOnlyApplies(t, spec, r, mine, token, &game.ReplacementEvent{Kind: game.RepEventMove, OldZone: m[0], NewZone: m[1]}) {
							t.Errorf("%s: %q declares DiesOnly but applies to a move from %s to %s (its controller's: %v, token: %v)", spec.Name, r.Label, m[0], m[1], mine, token)
						}
					}
					if diesOnlyApplies(t, spec, r, mine, token, &game.ReplacementEvent{Kind: game.RepEventDamage, DamageAmount: 3}) {
						t.Errorf("%s: %q declares DiesOnly but applies to damage", spec.Name, r.Label)
					}
				}
			}
		}
	}
	if seen == 0 {
		t.Fatal("no replacement declares DiesOnly, want Liesa, Forgotten Archangel's")
	}
	if died == 0 {
		t.Fatal("no DiesOnly replacement applied to a death: the probe's events are wrong")
	}
}

// diesOnlyApplies asks r about ev for a Rat card or token of mine or an
// opponent's, put in ev.OldZone (or on the battlefield for an event with no
// zones).
func diesOnlyApplies(t *testing.T, spec effects.Spec, r *game.ReplacementEffect, mine, token bool, ev *game.ReplacementEvent) (applies bool) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, owner := g.Seats[0], g.Seats[1]
	if mine {
		owner = me
	}
	src := effectstest.B12Push(g, me.ID, spec.Name, "Artifact", spec.OracleID, 0, 0)
	rat := game.Card{
		InstanceID: uuid.New(), Name: "Rat", TypeLine: "Creature — Zombie Knight Warlock", ManaCost: "{B}", Colors: []string{"B"},
		Power: 1, Toughness: 1, Owner: owner.ID, Controller: owner.ID,
	}
	if token {
		rat.TypeLine = "Token " + rat.TypeLine
	}
	var id uuid.UUID
	switch ev.OldZone {
	case game.ZoneLibrary:
		owner.Library.PushTop(rat)
		id = rat.InstanceID
	case game.ZoneHand:
		owner.Hand.PushTop(rat)
		id = rat.InstanceID
	case game.ZoneGraveyard:
		owner.Graveyard.PushTop(rat)
		id = rat.InstanceID
	default:
		id = effectstest.PushBattlefieldCardWithTimestamp(g, rat)
	}
	ev.CardID, ev.NewZoneOwner = id, owner.ID
	if ev.Kind == game.RepEventDamage {
		ev.CardID, ev.DamageTarget = uuid.Nil, id
	}
	g.WithWriteLock(func() {
		s, ok := g.LookupCardForEffect(src)
		if !ok {
			t.Fatalf("%s is not on the battlefield", spec.Name)
		}
		applies = r.AppliesTo(ev, g, &s)
	})
	return applies
}
