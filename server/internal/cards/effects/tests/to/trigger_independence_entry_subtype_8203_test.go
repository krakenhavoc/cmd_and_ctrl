package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_entry_subtype_8203_test.go — #8203: an entry
// watcher that only sees permanents of some subtypes (Sword of the
// Squeak's "a Hamster, Mouse, Rat, or Squirrel you control", Dragon's
// Hoard's "a Dragon you control", Puresteel Paladin's "an Equipment you
// control") declares them, and the order check doesn't read it as
// reacting to a token with none of them.

const (
	swordOfTheSqueakOracle = "6ede28a7-57ea-47d6-a5fb-b0f061da2689"
	dragonsHoardOracle     = "8cf77dc4-763b-41b7-a5da-0ef2734f08e6"
)

// The audit's batch: a creature dies under Zulaport Cutthroat and
// Pitiless Plunderer, so a drain and a Treasure, beside my Sword of the
// Squeak or Dragon's Hoard. Neither can see a Treasure enter.
func TestASubtypeEntryWatcherIsNotAReactorToATreasure(t *testing.T) {
	for _, w := range []struct{ name, typeLine, oracle string }{
		{"Sword of the Squeak", "Artifact — Equipment", swordOfTheSqueakOracle},
		{"Dragon's Hoard", "Artifact", dragonsHoardOracle},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.PushCatalogPermanent(g, me.ID, w.name, w.typeLine, w.oracle, false)
		effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
		effectstest.PushCatalogPermanent(g, me.ID, "Pitiless Plunderer", "Creature — Human Pirate", effectstest.PitilessPlundererOracle, false)
		bear := effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
		oppLife := opp.Life
		wipe(g, bear)
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
			t.Fatalf("%s: asked for an order: %q", w.name, ch.TriggerOrderWhy)
		}
		effectstest.SettleWithoutPrompts(t, g)
		if opp.Life != oppLife-1 {
			t.Errorf("%s: opponent life %d → %d, want -1", w.name, oppLife, opp.Life)
		}
		treasures := 0
		for _, c := range g.Battlefield.Cards {
			if c.Controller == me.ID && c.HasSubtype("Treasure") {
				treasures++
			}
		}
		if treasures != 1 {
			t.Errorf("%s: %d Treasures, want 1", w.name, treasures)
		}
	}
}

// Beside a watcher of every artifact entering under its controller
// (Quicksmith Genius, whose "you may" loot keeps the order showing; #9791
// reads Reckless Fireweaver's fixed ping as commuting) the same batch still asks: the filter only sets
// aside the row that declares it, and the Treasure is an artifact. Soul
// Warden, which sees only creatures, no longer keeps it (#8340).
func TestATreasureBatchStillAsksBesideAnArtifactEntryWatcher(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Sword of the Squeak", "Artifact — Equipment", swordOfTheSqueakOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Pitiless Plunderer", "Creature — Human Pirate", effectstest.PitilessPlundererOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Quicksmith Genius", "Creature — Human Artificer", quicksmithGenius, false)
	bear := effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
	wipe(g, bear)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("Quicksmith Genius's controller wasn't asked: an artifact watcher sees the Treasure")
	}
}

// #8340: Soul Warden beside the same batch doesn't ask. It watches
// creatures entering, and the Treasure isn't one.
func TestATreasureBatchDoesNotAskBesideSoulWarden(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Pitiless Plunderer", "Creature — Human Pirate", effectstest.PitilessPlundererOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle, false)
	bear := effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
	wipe(g, bear)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("Soul Warden sees no Treasure entering, yet the batch asked: %q", ch.TriggerOrderWhy)
	}
}

// The order check sets an EntryWatch.Subtypes row aside on the strength
// of the declaration alone, which is sound only if its AppliesTo matches
// no permanent entering without one of its subtypes, and, for "you
// control", none of an opponent's. Every catalog row that declares one is
// probed.
func TestEntryWatchSubtypeRowsMatchOnlyTheirFilter(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	others := map[string]uuid.UUID{
		"a Treasure":      effectstest.PushCatalogPermanent(g, me.ID, "Treasure", "Token Artifact — Treasure", "", false),
		"a Vampire Demon": effectstest.B21Push(g, me.ID, "Vampire Demon", "Token Creature — Vampire Demon", "", 4, 3),
		"a land":          effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false),
	}
	seen := 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			subs := r.EntryWatch.Subtypes
			if len(subs) == 0 {
				continue
			}
			seen++
			if r.AppliesTo == nil {
				t.Errorf("%s row %d: an entry watch with no AppliesTo matches everything", key, i)
				continue
			}
			src := &game.Card{InstanceID: uuid.New(), Name: key, Owner: me.ID, Controller: me.ID}
			applies := func(id uuid.UUID) (out bool) {
				g.WithWriteLock(func() {
					out = r.AppliesTo(game.Event{Kind: game.EventETB, CardID: id}, src, game.Characteristic{}, g)
				})
				return out
			}
			for name, id := range others {
				c, _ := g.LookupCardForEffect(id)
				has := false
				for _, s := range subs {
					has = has || c.HasSubtype(s)
				}
				if !has && applies(id) {
					t.Errorf("%s row %d declares subtypes %v but matches %s entering", key, i, subs, name)
				}
			}
			matched := false
			w := r.EntryWatch
			for _, s := range subs {
				typeLine := "Artifact — " + s
				switch {
				case game.IsCreatureType(s):
					typeLine = "Creature — " + s
				case game.IsLandType(s):
					// #9829: Koth's "a Plains you control" reads a land.
					typeLine = "Land — " + s
				}
				push := func(owner uuid.UUID, typeLine string, kw bool) uuid.UUID {
					id := effectstest.B21Push(g, owner, s, typeLine, "", 1, 1)
					if kw && w.Keyword != "" {
						for j := range g.Battlefield.Cards {
							if g.Battlefield.Cards[j].InstanceID == id {
								g.Battlefield.Cards[j].Keywords = []string{w.Keyword}
							}
						}
					}
					return id
				}
				mine := push(me.ID, typeLine, true)
				theirs := push(opp.ID, typeLine, true)
				// Thranduil's "a legendary Elf" (#9829) reads a legendary one.
				if applies(mine) || applies(push(me.ID, "Legendary "+typeLine, true)) {
					matched = true
				}
				if w.YourControl && applies(theirs) {
					t.Errorf("%s row %d declares \"you control\" but matches an opponent's %s entering", key, i, s)
				}
				// #9829: the filters declared beside the subtypes.
				if w.Keyword != "" && applies(push(me.ID, typeLine, false)) {
					t.Errorf("%s row %d declares keyword %q but matches a %s without it entering", key, i, w.Keyword, s)
				}
				if w.Nontoken && applies(push(me.ID, "Token "+typeLine, true)) {
					t.Errorf("%s row %d declares \"nontoken\" but matches a %s token entering", key, i, s)
				}
				if w.Creature && game.IsCreatureType(s) && applies(push(me.ID, "Artifact — "+s, true)) {
					t.Errorf("%s row %d declares a creature watch but matches a noncreature %s entering", key, i, s)
				}
			}
			if !matched {
				t.Errorf("%s row %d matches none of its own subtypes %v entering: the probe's events are wrong", key, i, subs)
			}
		}
	}
	if seen == 0 {
		t.Fatal("no subtype entry watch in the catalog: the probe reads the wrong registry")
	}
}
