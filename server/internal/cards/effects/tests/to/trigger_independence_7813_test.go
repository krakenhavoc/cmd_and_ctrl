package teststo

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_7813_test.go — ADR 0018's amendment of 2026-12-24
// for #7813: "When this enters" on a permanent already in play doesn't
// react to a token the batch makes.

// aristocratsBoard is Zulaport Cutthroat and Pitiless Plunderer under me
// with a Bear to kill: a drain and a Treasure per death.
func aristocratsBoard(g *game.Game, me *game.Player) (bear uuid.UUID) {
	effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Pitiless Plunderer", "Creature — Human Pirate", effectstest.PitilessPlundererOracle, false)
	return effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
}

// The issue's repro, and the same with one, two and three deaths at once:
// the batch is a drain and a Treasure for each.
func TestWhenThisEntersInPlayIsNotAReactor(t *testing.T) {
	for _, w := range []struct{ name, typeLine, oracle string }{
		{"Solemn Simulacrum", "Artifact Creature — Golem", effectstest.B06SolemnSimulacrumOracle},
		{"Mulldrifter", "Creature — Elemental", effectstest.MulldrifterOracle},
	} {
		for deaths := 1; deaths <= 3; deaths++ {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			victims := []uuid.UUID{aristocratsBoard(g, me)}
			for len(victims) < deaths {
				victims = append(victims, effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false))
			}
			effectstest.PushCatalogPermanent(g, me.ID, w.name, w.typeLine, w.oracle, false)
			life, oppLife, treasures := me.Life, opp.Life, treasuresOf(g, me.ID)

			wipe(g, victims...)
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
				t.Fatalf("%s in play, %d deaths: asked for an order: %q", w.name, deaths, ch.TriggerOrderWhy)
			}
			effectstest.SettleWithoutPrompts(t, g)
			if got := treasuresOf(g, me.ID) - treasures; got != deaths {
				t.Errorf("%s, %d deaths: %d Treasures", w.name, deaths, got)
			}
			if me.Life-life != deaths || oppLife-opp.Life != deaths {
				t.Errorf("%s, %d deaths: I gained %d and the opponent lost %d", w.name, deaths, me.Life-life, oppLife-opp.Life)
			}
		}
	}
}

// Bastion of Remembrance's drain watches the same death, so it is one of
// the batch's items as well as a "When this enters" permanent in play.
func TestBastionOfRemembranceBesidePlundererDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Bastion of Remembrance", "Enchantment", effectstest.BastionOfRemembranceOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Pitiless Plunderer", "Creature — Human Pirate", effectstest.PitilessPlundererOracle, false)
	bear := effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
	wipe(g, bear)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
}

// What still reacts keeps the prompt with Solemn in play: an artifact
// entering watched by another permanent, and an effect that replaces the
// token with others. Soul Warden kept it here until #8340: it sees only
// creatures entering, and since its row declares that filter the check
// sets it aside beside a Treasure (TestSolemnInPlayBesideSoulWardenDoesNotAsk).
func TestSolemnInPlayStillAsksBesideARealReactor(t *testing.T) {
	for _, w := range []struct {
		name, typeLine, oracle string
		theirs                 bool
	}{
		// Reckless Fireweaver's fixed ping commutes with the batch (#9791);
		// Quicksmith Genius's "you may" loot doesn't.
		{"Quicksmith Genius", "Creature — Human Artificer", quicksmithGenius, false},
		{"Academy Manufactor", "Artifact Creature — Assembly-Worker", effectstest.AcademyManufactorOracle, false},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		bear := aristocratsBoard(g, me)
		effectstest.PushCatalogPermanent(g, me.ID, "Solemn Simulacrum", "Artifact Creature — Golem", effectstest.B06SolemnSimulacrumOracle, false)
		owner := me.ID
		if w.theirs {
			owner = g.Seats[1].ID
		}
		effectstest.PushCatalogPermanent(g, owner, w.name, w.typeLine, w.oracle, false)
		before := promptsByReason(t, game.TriggerOrderReasonReactor)
		wipe(g, bear)
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
			t.Errorf("%s (an opponent's: %v) must keep the prompt", w.name, w.theirs)
			continue
		}
		if got := promptsByReason(t, game.TriggerOrderReasonReactor) - before; got != 1 {
			t.Errorf("%s: counted %v under reactor, want 1", w.name, got)
		}
	}
}

// Doubling Season only doubles the Treasure each death makes, which it
// does the same way in either order, so it is no reactor (#8095, ADR
// 0018's twenty-first amendment). It was one in the list above until then.
func TestDoublingSeasonBesideTheAristocratsDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := aristocratsBoard(g, me)
	effectstest.PushCatalogPermanent(g, me.ID, "Solemn Simulacrum", "Artifact Creature — Golem", effectstest.B06SolemnSimulacrumOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Doubling Season", "Enchantment", effectstest.DoublingSeasonOracle, false)
	oppLife, treasures := opp.Life, treasuresOf(g, me.ID)
	wipe(g, bear)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := treasuresOf(g, me.ID) - treasures; got != 2 {
		t.Errorf("%d Treasures, want 2", got)
	}
	if oppLife-opp.Life != 1 {
		t.Errorf("the opponent lost %d, want 1", oppLife-opp.Life)
	}
}

// The order check sets an Enters row aside on the strength of the
// declaration alone, which is sound only if the row watches nothing but
// permanents entering and matches no other object's entry. Every catalog
// row that sets it is probed with an artifact, a creature, a land, an
// enchantment and a token entering, under its controller and under an
// opponent, from the stack, the graveyard, exile and nowhere.
func TestEntersRowsMatchOnlyTheirOwnEntry(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	type entry struct {
		what string
		ev   game.Event
	}
	var others []entry
	for _, p := range []*game.Player{me, opp} {
		for _, typeLine := range []string{
			"Artifact", "Creature — Human Elf Zombie", "Basic Land — Forest", "Enchantment — Aura",
			"Token Creature — Soldier", "Legendary Planeswalker — Jace",
		} {
			id := effectstest.PushCatalogPermanent(g, p.ID, "Probe", typeLine, "", false)
			for _, from := range []game.ZoneKind{"", game.ZoneStack, game.ZoneGraveyard, game.ZoneExile, game.ZoneHand} {
				others = append(others, entry{typeLine + " from " + string(from), game.Event{
					Kind: game.EventETB, CardID: id, Actor: p.ID, EnteredFrom: from, EnteredFromOwner: p.ID,
				}})
			}
		}
	}
	seen, own := 0, 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			if !r.Enters && !r.OwnEntry {
				continue
			}
			seen++
			// #8498: an OwnEntry row watches more than EventETB, and only
			// its entry condition is probed here.
			if r.OwnEntry && !slices.Contains(r.Watches, game.EventETB) {
				t.Errorf("%s row %d (%s) sets OwnEntry but watches %v", key, i, r.Key, r.Watches)
			}
			if r.Enters && !slices.Equal(r.Watches, []game.EventKind{game.EventETB}) {
				t.Errorf("%s row %d (%s) sets Enters but watches %v", key, i, r.Key, r.Watches)
			}
			if r.AppliesTo == nil {
				t.Errorf("%s row %d (%s) sets Enters with no AppliesTo", key, i, r.Key)
				continue
			}
			src := &game.Card{InstanceID: uuid.New(), Name: key, OracleID: key, Owner: me.ID, Controller: me.ID}
			g.WithWriteLock(func() {
				for _, o := range others {
					if r.AppliesTo(o.ev, src, game.Characteristic{}, g) {
						t.Errorf("%s row %d (%s) sets Enters but matches another object entering: %s", key, i, r.Key, o.what)
						break
					}
				}
				if r.AppliesTo(game.Event{Kind: game.EventETB, CardID: src.InstanceID, Actor: me.ID}, src, game.Characteristic{}, g) {
					own++
				}
			})
		}
	}
	if seen < 1000 || own < seen/2 {
		t.Fatalf("%d Enters rows, %d matching their own entry: the probe reads the wrong registry or its events are wrong", seen, own)
	}
	t.Logf("%d Enters rows probed, %d match a plain entry of their own", seen, own)
}

// #8340: Soul Warden, whoever controls it, watches creatures entering,
// and the batch's only entry is Plunderer's Treasure.
func TestSolemnInPlayBesideSoulWardenDoesNotAsk(t *testing.T) {
	for _, theirs := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		bear := aristocratsBoard(g, me)
		effectstest.PushCatalogPermanent(g, me.ID, "Solemn Simulacrum", "Artifact Creature — Golem", effectstest.B06SolemnSimulacrumOracle, false)
		owner := me.ID
		if theirs {
			owner = g.Seats[1].ID
		}
		effectstest.PushCatalogPermanent(g, owner, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle, false)
		wipe(g, bear)
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
			t.Errorf("Soul Warden (an opponent's: %v) beside a Treasure asked: %q", theirs, ch.TriggerOrderWhy)
		}
	}
}
