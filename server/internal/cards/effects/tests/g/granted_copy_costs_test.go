package testsg

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// granted_copy_costs_test.go — replicate and casualty a permanent gives the
// spells its controller casts (CR 702.56, CR 702.153): Djinn Illuminatus,
// Threefold Signal, Anhelo and Silverquill, cast through the engine.

const (
	gccDjinnOracle       = "d7dcf1be-2779-419d-8c90-03800f9e7ea2"
	gccSilverquillOracle = "66deb3f3-0314-427e-9cb8-6befa365ae94"
)

func gccDjinn(g *game.Game, me *game.Player) uuid.UUID {
	return effectstest.PushCatalogPermanent(g, me.ID, "Djinn Illuminatus", "Creature — Djinn", gccDjinnOracle, false)
}

// gccBolt puts a Lightning Bolt with the given mana cost in me's hand.
func gccBolt(g *game.Game, me *game.Player, cost string) uuid.UUID {
	return effectstest.TrekB39Hand(g, me, "Lightning Bolt", "Instant", cost, effectstest.LightningBoltOracle, 0, 0)
}

// gccCast casts `id` at the first opponent.
func gccCast(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID, params game.CastSpellParams) error {
	t.Helper()
	params.Strict = true
	params.Targets = []game.TargetRef{{Kind: game.TargetPlayer, ID: g.Seats[1].ID}}
	return g.CastSpell(me.ID, id, params)
}

// gccOffered is the keys of the optional costs `card` offers `me` now.
func gccOffered(g *game.Game, me *game.Player, card uuid.UUID) []string {
	var keys []string
	g.WithWriteLock(func() {
		c, _ := g.LookupCardForEffect(card)
		for _, oc := range g.OptionalCostsForCastLocked(me.ID, c) {
			keys = append(keys, oc.Key)
		}
	})
	return keys
}

// CR 118.6: a cost based on the mana cost of an object with no mana cost is
// unpayable, so a suspend card cast without paying its mana cost has Djinn
// Illuminatus's replicate and cannot pay it. It used to be free.
func TestDjinnReplicateCannotBePaidForASpellWithNoManaCost(t *testing.T) {
	for _, tc := range []struct {
		name, cost string
		want       []string
	}{
		{"no mana cost", "", nil},
		{"a mana cost of {0}", "{0}", []string{game.ReplicateKey}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.AdvanceToMain(t, g)
			gccDjinn(g, me)
			c := game.NewCard("Suspended Bolt", me.ID)
			c.TypeLine, c.OracleID, c.ManaCost, c.Layout = "Instant", effectstest.LightningBoltOracle, tc.cost, "normal"
			g.WithWriteLock(func() {
				g.Exile.PushTop(c)
				g.GrantCastPermissionOverCardForEffect(c.InstanceID, game.CastPermission{Player: me.ID, Cost: "{0}"})
			})
			if keys := gccOffered(g, me, c.InstanceID); !slices.Equal(keys, tc.want) {
				t.Errorf("offered %v, want %v", keys, tc.want)
			}
			before := opp.Life
			err := gccCast(t, g, me, c.InstanceID, game.CastSpellParams{OptionalCosts: []int{0, 0, 0}, FromZone: string(game.ZoneExile)})
			if (err == nil) != (len(tc.want) > 0) {
				effectstest.SqResolveAll(t, g, me)
				t.Fatalf("cast paying replicate three times: err %v; the opponent lost %d", err, before-opp.Life)
			}
		})
	}
}

// gccResolveAll passes until the stack is empty, ordering triggers as
// offered and sending every copy to the opponent.
func gccResolveAll(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	if effectstest.TriggerOrderPrompt(g) != nil {
		effectstest.AnswerTriggerOrderInOfferedOrder(t, g)
	}
	effectstest.SqResolveAll(t, g, me)
}

// CR 702.56a: replicate's trigger functions while the spell with replicate
// is on the stack, so it is the spell's. Djinn Illuminatus sacrificed to pay
// another cost of the same spell has already given it replicate, and the
// copies are made (Silverquill's casualty already worked that way).
func TestGrantedReplicateCopiesTheSpellAfterTheDjinnIsSacrificedForIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	djinn := gccDjinn(g, me)
	effectstest.PushCatalogPermanent(g, me.ID, "Silverquill, the Disputant", "Legendary Creature — Elder Dragon", gccSilverquillOracle, false)
	bolt := gccBolt(g, me, "{R}")
	before := opp.Life
	effectstest.FloatMana(t, g, me, "{R}{R}{R}")
	if err := gccCast(t, g, me, bolt, game.CastSpellParams{OptionalCosts: []int{0, 0, 1}, SacrificeIDs: []uuid.UUID{djinn}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if g.Battlefield.Contains(djinn) {
		t.Fatal("the Djinn was not sacrificed")
	}
	g = effectstest.RestoreThroughJSON(t, g)
	me, opp = g.Seats[0], g.Seats[1]
	gccResolveAll(t, g, me)
	if lost := before - opp.Life; lost != 12 {
		t.Errorf("the opponent lost %d, want 12: the spell, two replicate copies and a casualty copy", lost)
	}
}

// Veyran, Voice of Duality doubles a triggered ability of a PERMANENT. The
// replicate Djinn Illuminatus gives a spell is the spell's own ability, so
// it triggers once.
func TestVeyranDoesNotDoubleTheReplicateASpellWasGiven(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	gccDjinn(g, me)
	effectstest.PushCatalogPermanent(g, me.ID, "Veyran, Voice of Duality", "Legendary Creature — Efreet Wizard", "d57a6b19-bd06-4b07-8ee1-0b45612ba9e4", false)
	bolt := gccBolt(g, me, "{R}")
	before := opp.Life
	effectstest.FloatMana(t, g, me, "{R}{R}")
	if err := gccCast(t, g, me, bolt, game.CastSpellParams{OptionalCosts: []int{0}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	gccResolveAll(t, g, me)
	if lost := before - opp.Life; lost != 6 {
		t.Errorf("the opponent lost %d, want 6: the spell and one copy", lost)
	}
}

// The rows the granting permanents used to copy with stay on the cards, at
// the same place and under the same key, because a game saved with that
// trigger on the stack names the row (ADR 0041 P9). They never trigger, and
// a trigger restored from one still copies the spell.
func TestRetiredGrantedReplicateRowsStayForOldSaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	djinn := gccDjinn(g, me)
	bolt := gccBolt(g, me, "{R}")
	before := opp.Life
	effectstest.FloatMana(t, g, me, "{R}")
	if err := gccCast(t, g, me, bolt, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	for _, old := range []struct {
		oracle, key string
		at          int
	}{
		{"6227fb65-d7ef-4bc6-a076-9aa10941632c", "Hatchery Sliver — replicate: copy the Sliver spell", 1},
		{"9964f2fe-b7f4-40f5-8e71-948756d27f0a", "Hugh, First of Many — replicate: copy the artifact spell", 0},
		{"32c9ce8c-a19d-49e4-bc6d-c7182fa00b51", "Ian Chesterton — replicate: copy the Saga spell", 0},
		{"bc48da27-77e0-440f-b47b-4bdea3c3cc5e", "Threefold Signal — replicate: copy the three-color spell", 1},
		{gccDjinnOracle, "Djinn Illuminatus — replicate: copy the instant or sorcery spell", 0},
	} {
		spec, _ := effects.Lookup(old.oracle)
		if len(spec.Triggered) <= old.at || spec.Triggered[old.at].Key != old.key {
			t.Errorf("%s: no row %d keyed %q", spec.Name, old.at, old.key)
			continue
		}
		row := spec.Triggered[old.at]
		g.WithWriteLock(func() {
			src := effectstest.FindBattlefieldCardForTest(g, djinn)
			if row.AppliesTo(game.Event{Kind: game.EventCast, Actor: me.ID, CardID: bolt}, src, game.Characteristic{}, g) {
				t.Errorf("%s: the retired row triggered", spec.Name)
			}
			if old.oracle != gccDjinnOracle {
				return
			}
			item := game.NewTriggeredItem(src, old.key)
			item.Params.Object, item.Params.Amount = game.ObjectRef{ID: bolt}, 2
			if err := row.Effect(g, item); err != nil {
				t.Errorf("%s: the restored trigger: %v", spec.Name, err)
			}
		})
	}
	gccResolveAll(t, g, me)
	if lost := before - opp.Life; lost != 9 {
		t.Errorf("the opponent lost %d, want 9: the spell and the two copies of the restored trigger", lost)
	}
}

// gccTriggers puts the waiting triggers on the stack and counts the ones
// whose label ends in `suffix`.
func gccTriggers(t *testing.T, g *game.Game, suffix string) int {
	t.Helper()
	if effectstest.TriggerOrderPrompt(g) != nil {
		effectstest.AnswerTriggerOrderInOfferedOrder(t, g)
	}
	n := 0
	for _, it := range g.StackMeta {
		if it.Kind == game.StackItemTriggered && strings.HasSuffix(it.Label, suffix) {
			n++
		}
	}
	return n
}

// CR 702.56b, and Djinn Illuminatus's ruling: "If you cast a spell that
// already has replicate while you have this creature on the battlefield, the
// spell will have two replicate abilities […] You may use either ability, or
// both abilities, to replicate the spell."
func TestAPrintedReplicateStandsBesideTheDjinns(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	gccDjinn(g, me)
	pyro := effectstest.TrekB39Hand(g, me, "Pyromatics", "Instant", "{1}{R}", "9c01e2a6-61e7-455c-b09f-8c0de2266782", 0, 0)
	if keys := gccOffered(g, me, pyro); !slices.Equal(keys, []string{game.ReplicateKey, game.ReplicateKey}) {
		t.Fatalf("Pyromatics under the Djinn is offered %v, want two replicate costs", keys)
	}
	before := opp.Life
	effectstest.FloatMana(t, g, me, "{R}{R}{R}{R}{R}{R}{R}{R}")
	if err := gccCast(t, g, me, pyro, game.CastSpellParams{OptionalCosts: []int{0, 1, 1}}); err != nil {
		t.Fatalf("cast paying both replicate costs: %v", err)
	}
	if n := gccTriggers(t, g, "— replicate") + gccTriggers(t, g, "— replicate: copy it"); n != 2 {
		t.Errorf("%d replicate triggers, want 2", n)
	}
	gccResolveAll(t, g, me)
	if lost := before - opp.Life; lost != 4 {
		t.Errorf("the opponent lost %d, want 4: the spell and three copies", lost)
	}
}

// CR 702.153b: "If a spell has multiple instances of casualty, each is paid
// separately and triggers based on the payments made for it, not any other
// instance of casualty." Light 'Em Up prints casualty 2 and Silverquill
// gives it casualty 1.
func TestAPrintedCasualtyStandsBesideSilverquills(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Silverquill, the Disputant", "Legendary Creature — Elder Dragon", gccSilverquillOracle, false)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	elf := effectstest.PushVanillaCreature(g, me.ID, "Elf", 1, 1)
	wall := effectstest.PushVanillaCreature(g, opp.ID, "Wall", 0, 6)
	spell := effectstest.TrekB39Hand(g, me, "Light 'Em Up", "Sorcery", "{1}{R}", "c6932bcf-d66b-42c1-8ca4-6a4573e0f6bf", 0, 0)
	if keys := gccOffered(g, me, spell); !slices.Equal(keys, []string{game.CasualtyKey, game.CasualtyKey}) {
		t.Fatalf("Light 'Em Up under Silverquill is offered %v, want two casualty costs", keys)
	}
	cast := func(sacrifice ...uuid.UUID) error {
		effectstest.FloatMana(t, g, me, "{R}{R}")
		return g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, OptionalCosts: []int{0, 1}, SacrificeIDs: sacrifice,
			Targets: []game.TargetRef{{Kind: game.TargetCard, ID: wall}}})
	}
	if err := cast(bear); err == nil {
		t.Fatal("one creature paid both casualty costs")
	}
	if err := cast(elf, bear); err == nil {
		t.Fatal("a 1/1 paid the printed casualty 2")
	}
	if err := cast(bear, elf); err != nil {
		t.Fatalf("cast paying both casualty costs: %v", err)
	}
	if n := gccTriggers(t, g, "— casualty: copy it"); n != 2 {
		t.Errorf("%d casualty triggers, want 2", n)
	}
}
