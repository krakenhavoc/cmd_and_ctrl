package teststo

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_land_play_trig154_test.go — trig154's audit: Horn
// of Greed's "whenever a player plays a land" watches zone moves, so a
// batch with Valakut Exploration's exile of its top card asked "Horn of
// Greed watches cards changing zones" (seed 154405, turns 10 and 12, 6
// prompts). No described step plays a land, so the order can't matter.
// The rows that see only land plays declare ZoneMoveWatch.LandPlaysOnly.

const (
	hornOfGreedOracleTrig154        = "b8181d53-1954-4f46-8670-8696440208e8"
	valakutExplorationOracleTrig154 = "d6861319-ae16-4e6c-af87-a264f667d694"
)

// landPlayProbeTrig154 is what row r matched among land entries: played
// ones and every other zone move of the same lands.
type landPlayProbeTrig154 struct{ played, other bool }

// probeLandPlaysTrig154 drives row r with a land of its controller's and
// one of an opponent's, each played from the hand, the library, exile and
// the graveyard, and each moved there the same ways without being played,
// plus exiles, a bounce, a mill and a token's entry.
func probeLandPlaysTrig154(t *testing.T, key string, r game.TriggeredAbility) (out landPlayProbeTrig154) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.PushCatalogPermanent(g, me.ID, "Probe Forest", "Basic Land — Forest", "", false)
	theirs := effectstest.PushCatalogPermanent(g, opp.ID, "Probe Island", "Basic Land — Island", "", false)
	// A land with two card types, for a row that sees only those played
	// (Rendmaw, Creaking Nest, #8680).
	myArbor := effectstest.PushCatalogPermanent(g, me.ID, "Probe Arbor", "Land Creature — Forest Dryad", "", false)
	src := effectstest.PushCatalogPermanent(g, me.ID, key, "Artifact Creature — Golem", key, false)
	card, _ := g.LookupCardForEffect(src)
	// A nonland card of each player's, moved every way a spell or a
	// permanent card moves and never played.
	myBear := effectstest.PushCatalogPermanent(g, me.ID, "Probe Bear", "Creature — Bear", "", false)
	theirBear := effectstest.PushCatalogPermanent(g, opp.ID, "Probe Bear", "Creature — Bear", "", false)
	for _, b := range []struct{ id, actor uuid.UUID }{{myBear, me.ID}, {theirBear, opp.ID}} {
		for _, m := range [][2]game.ZoneKind{
			{game.ZoneHand, game.ZoneStack}, {game.ZoneExile, game.ZoneStack}, {game.ZoneGraveyard, game.ZoneStack},
			{game.ZoneLibrary, game.ZoneStack}, {game.ZoneStack, game.ZoneBattlefield}, {game.ZoneExile, game.ZoneBattlefield},
			{game.ZoneGraveyard, game.ZoneBattlefield}, {game.ZoneLibrary, game.ZoneExile}, {game.ZoneBattlefield, game.ZoneGraveyard},
		} {
			ev := game.Event{Kind: game.EventZoneMove, CardID: b.id, Actor: b.actor, OldZone: m[0], NewZone: m[1]}
			if probeAppliesTrig154(g, r, ev, &card) {
				out.other = true
			}
		}
	}
	for _, l := range []struct{ id, actor uuid.UUID }{{mine, me.ID}, {theirs, opp.ID}, {myArbor, me.ID}} {
		for _, m := range []struct {
			from, to game.ZoneKind
			canPlay  bool
		}{
			{game.ZoneHand, game.ZoneBattlefield, true},
			{game.ZoneLibrary, game.ZoneBattlefield, true},
			{game.ZoneExile, game.ZoneBattlefield, true},
			{game.ZoneGraveyard, game.ZoneBattlefield, true},
			{"", game.ZoneBattlefield, false},
			{game.ZoneLibrary, game.ZoneExile, false},
			{game.ZoneBattlefield, game.ZoneExile, false},
			{game.ZoneBattlefield, game.ZoneHand, false},
			{game.ZoneLibrary, game.ZoneGraveyard, false},
			{game.ZoneLibrary, game.ZoneHand, false},
		} {
			for _, played := range []bool{false, true} {
				if played && !m.canPlay {
					continue
				}
				ev := game.Event{Kind: game.EventZoneMove, CardID: l.id, Actor: l.actor, OldZone: m.from, NewZone: m.to, Played: played}
				matched := probeAppliesTrig154(g, r, ev, &card)
				if matched && played {
					out.played = true
				}
				if matched && !played {
					out.other = true
				}
			}
		}
	}
	return out
}

// probeAppliesTrig154 is r's AppliesTo on ev, false if it panics on the
// probe's thin board.
func probeAppliesTrig154(g *game.Game, r game.TriggeredAbility, ev game.Event, card *game.Card) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	g.WithWriteLock(func() {
		ok = r.AppliesTo(ev, card, game.Characteristic{}, g)
	})
	return ok
}

// Every catalog row that watches zone moves and matches a land being
// played, and no other zone move of the same lands, declares
// LandPlaysOnly; every row that declares it matches no other move.
func TestLandPlaysOnlyRowsMatchOnlyLandPlays(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	var missing, wrong []string
	declared := 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			watchesMoves := false
			for _, k := range r.Watches {
				watchesMoves = watchesMoves || k == game.EventZoneMove
			}
			if r.AppliesTo == nil || !watchesMoves {
				if r.ZoneMoveWatch.LandPlaysOnly {
					wrong = append(wrong, fmt.Sprintf("%s row %d %q (no zone-move AppliesTo)", key, i, r.Key))
				}
				continue
			}
			p := probeLandPlaysTrig154(t, key, r)
			if r.ZoneMoveWatch.LandPlaysOnly {
				declared++
				if p.other || !p.played {
					wrong = append(wrong, fmt.Sprintf("%s row %d %q (played %v, other %v)", key, i, r.Key, p.played, p.other))
				}
				continue
			}
			if p.played && !p.other {
				missing = append(missing, fmt.Sprintf("%s row %d %q", key, i, r.Key))
			}
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("%d rows see only land plays but don't declare effects.LandPlaysOnly:\n  %s", len(missing), strings.Join(missing, "\n  "))
	}
	sort.Strings(wrong)
	if len(wrong) > 0 {
		t.Errorf("%d rows declare LandPlaysOnly but match another zone move or no land play:\n  %s", len(wrong), strings.Join(wrong, "\n  "))
	}
	if declared < 2 {
		t.Fatalf("%d LandPlaysOnly rows, want at least Horn of Greed and Burgeoning", declared)
	}
}

// gainOnLandfallTrig154 is a probe: "whenever a land you control enters,
// you gain 1 life", a second landfall item beside Valakut Exploration's.
const gainOnLandfallTrig154 = "test-trig154-landfall-gain"

// Valakut Exploration's landfall exile beside a landfall life gain, an
// opponent's Horn of Greed on the table: the exile isn't a land play, so
// the batch doesn't ask, and both resolve. On the base it asked "Horn of
// Greed watches cards changing zones." The Horn's own draw for the land
// play is its controller's item, not part of the batch.
func TestHornOfGreedBesideAnExileDoesNotAskTrig154(t *testing.T) {
	g, me := hornBatchTrig154(t, true)
	life := me.Life
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if me.Life != life+1 {
		t.Errorf("life %d → %d, want +1", life, me.Life)
	}
}

// A zone-move watcher that sees every zone move still asks beside the
// same batch: the exile is one of its moves (counted under reactor).
func TestAnyZoneMoveWatcherBesideAnExileStillAsksTrig154(t *testing.T) {
	g, _ := hornBatchTrig154(t, false)
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("a zone-move watcher beside Valakut Exploration's exile did not ask")
	}
	if !strings.Contains(ch.TriggerOrderWhy, "changing zones") {
		t.Errorf("asked %q, want the zone-move watcher's reason", ch.TriggerOrderWhy)
	}
}

// anyZoneMoveWatcherTrig154 is a probe: "whenever a card changes zones,
// you gain 1 life".
const anyZoneMoveWatcherTrig154 = "test-trig154-any-zone-move"

func hornBatchTrig154(t *testing.T, horn bool) (*game.Game, *game.Player) {
	t.Helper()
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: gainOnLandfallTrig154, Name: "Landfall Gain Probe",
		Triggered: []game.TriggeredAbility{
			effects.Landfall("Landfall Gain Probe — gain 1 life", effects.Do(effects.GainLife{Amount: 1})),
		},
	})
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: anyZoneMoveWatcherTrig154, Name: "Zone Move Probe",
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventZoneMove, func(game.Event, *game.Card, game.Characteristic, *game.Game) bool { return true },
				"Zone Move Probe — gain 1 life", effects.Do(effects.GainLife{Amount: 1})),
		},
	})
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < 3; i++ {
		effectstest.B02TopOfLibrary(me, "Library Card", "Creature — Bear")
	}
	if horn {
		effectstest.PushCatalogPermanent(g, opp.ID, "Horn of Greed", "Artifact", hornOfGreedOracleTrig154, false)
	} else {
		effectstest.PushCatalogPermanent(g, opp.ID, "Zone Move Probe", "Enchantment", anyZoneMoveWatcherTrig154, false)
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Valakut Exploration", "Enchantment", valakutExplorationOracleTrig154, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Landfall Gain Probe", "Enchantment", gainOnLandfallTrig154, false)
	effectstest.PlayLandFromHand(t, g, "Forest", "")
	return g, me
}
