package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_spawn_test.go — #7562 (the owners' decision of 2026-12-23): on
// a generic pip an Eldrazi Spawn or Scion is sacrificed before a Treasure
// or a Gold, and #1242's order stands everywhere else.

func spawnTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	p.Hand.Cards = nil
	return g, p
}

func pushTreasure(g *Game, p *Player) uuid.UUID { return pushTreasures(g, p, 1)[0] }

// wantOnBoard checks which sacrifice sources a payment spent.
func wantOnBoard(t *testing.T, g *Game, kept, spent map[string]uuid.UUID) {
	t.Helper()
	for name, id := range kept {
		if !g.Battlefield.Contains(id) {
			t.Errorf("%s was sacrificed; it should stay", name)
		}
	}
	for name, id := range spent {
		if g.Battlefield.Contains(id) {
			t.Errorf("%s was not sacrificed", name)
		}
	}
}

func castSpawnBoard(t *testing.T, g *Game, p *Player, cost string) {
	t.Helper()
	if err := castAutoTapped(g, p, cost); err != nil {
		t.Fatalf("auto-tapped %s: %v", cost, err)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// Seed 7615304 r9: Illusionary Informant {1}{U} from an Island, a Treasure
// and an Eldrazi Spawn. Fervor {2}{R} (7615407 r6) is the same with a Gold
// and a Scion.
func TestAutoTapSacrificesASpawnBeforeATreasureForAGenericPip(t *testing.T) {
	t.Run("Illusionary Informant", func(t *testing.T) {
		g, p := spawnTable(t)
		island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")
		treasure := pushTreasure(g, p)
		spawn := pushSpawn(g, p)
		castSpawnBoard(t, g, p, "{1}{U}")
		if !tappedForTest(g, island) {
			t.Error("the Island was not tapped for the {U}")
		}
		wantOnBoard(t, g, map[string]uuid.UUID{"Treasure": treasure}, map[string]uuid.UUID{"Eldrazi Spawn": spawn})
	})
	t.Run("Fervor", func(t *testing.T) {
		g, p := spawnTable(t)
		pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
		pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
		gold := pushGold(g, p)
		scion := pushIntrinsicPermanent(g, p, "Eldrazi Scion", "Token Creature — Eldrazi Scion", spawnAbility(), nil)
		castSpawnBoard(t, g, p, "{2}{R}")
		wantOnBoard(t, g, map[string]uuid.UUID{"Gold": gold}, map[string]uuid.UUID{"Eldrazi Scion": scion})
	})
}

// Every Treasure a Spawn can stand in for is kept, and no more.
func TestAutoTapSwapsOneSpawnPerTreasure(t *testing.T) {
	g, p := spawnTable(t)
	treasures := pushTreasures(g, p, 3)
	a, b := pushSpawn(g, p), pushSpawn(g, p)
	castSpawnBoard(t, g, p, "{3}")
	wantOnBoard(t, g, nil, map[string]uuid.UUID{"first Spawn": a, "second Spawn": b})
	left := 0
	for _, id := range treasures {
		if g.Battlefield.Contains(id) {
			left++
		}
	}
	if left != 2 {
		t.Errorf("%d Treasures left, want 2", left)
	}
}

// The costed planner's plan is held to the same order: the source that
// funds a Signet's {1} is a generic pip too.
func TestAutoTapFundsASignetWithASpawnBeforeATreasure(t *testing.T) {
	g, p, ids := costedTable(t, "zz-orzhov")
	p.Hand.Cards = nil
	treasure, spawn := pushTreasure(g, p), pushSpawn(g, p)
	castSpawnBoard(t, g, p, "{W}{B}")
	if !tappedForTest(g, ids["zz-orzhov"][0]) {
		t.Error("the Signet was not tapped")
	}
	wantOnBoard(t, g, map[string]uuid.UUID{"Treasure": treasure}, map[string]uuid.UUID{"Eldrazi Spawn": spawn})
}

// The preview names the payment the cast makes.
func TestAutoTapPreviewNamesTheSpawn(t *testing.T) {
	g, p := spawnTable(t)
	pushTreasure(g, p)
	spawn := pushSpawn(g, p)
	entries, ok := g.AutoTapPlanToppingUp(p.ID, costFor(t, "{1}"), 0, ManaSpendContext{}, nil, 0)
	if !ok || len(entries) != 1 || entries[0].CardID != spawn || !entries[0].Sacrifices {
		t.Fatalf("preview = %+v ok=%v, want the Spawn sacrificed", entries, ok)
	}
}

// Guards: these pay as they did before #7562.
func TestAutoTapSpawnOrderGuards(t *testing.T) {
	creature := func(name, typeLine, produced string) func(*Game, *Player) uuid.UUID {
		return func(g *Game, p *Player) uuid.UUID {
			return pushIntrinsicPermanent(g, p, name, typeLine,
				[]ManaAbilityShape{{SacrificeCost: true, Produced: produced, Label: "Sacrifice: Add " + produced}}, nil)
		}
	}
	for _, tc := range []struct {
		name, cost string
		other      func(*Game, *Player) uuid.UUID
	}{
		{"a coloured pip", "{U}", pushSpawn},
		{"a token that makes a colour", "{1}", creature("Red Spawn", "Token Creature — Eldrazi Spawn", "{R}")},
		{"a creature card that makes {C}", "{1}", creature("Colorless Pet", "Creature — Eldrazi Scion", "{C}")},
		{"a creature card that makes {C}{C}", "{2}", creature("Generator Servant", "Creature — Elemental", "{C}{C}")},
		{"another token that makes {C}", "{1}", creature("Copied Pet", "Token Creature — Elemental", "{C}")},
		{"a Spawn with a counter", "{1}", func(g *Game, p *Player) uuid.UUID {
			id := pushSpawn(g, p)
			c, _ := g.battlefieldCardLocked(id)
			c.Counters = map[string]int{"+1/+1": 2}
			return id
		}},
		{"a Spawn with Equipment", "{1}", func(g *Game, p *Player) uuid.UUID {
			id := pushSpawn(g, p)
			c, _ := g.battlefieldCardLocked(pushBattlefieldForTest(g, p.ID, "Skullclamp", "Artifact — Equipment", ""))
			c.AttachedTo = TargetRef{Kind: TargetCard, ID: id}
			return id
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, p := spawnTable(t)
			n := 1
			if tc.cost == "{2}" {
				n = 2
			}
			treasures := pushTreasures(g, p, n)
			other := tc.other(g, p)
			castSpawnBoard(t, g, p, tc.cost)
			wantOnBoard(t, g, map[string]uuid.UUID{tc.name: other}, map[string]uuid.UUID{"Treasure": treasures[0]})
		})
	}
}

// A source that needs no sacrifice still pays before either.
func TestAutoTapTapsALandBeforeASpawnOrATreasure(t *testing.T) {
	g, p := spawnTable(t)
	treasure, spawn := pushTreasure(g, p), pushSpawn(g, p)
	forest := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
	castSpawnBoard(t, g, p, "{1}")
	if !tappedForTest(g, forest) {
		t.Error("the Forest was not tapped")
	}
	wantOnBoard(t, g, map[string]uuid.UUID{"Treasure": treasure, "Eldrazi Spawn": spawn}, nil)
}

// Another noncreature sacrifice source keeps its place on both sides: a
// colourless one pays before the Treasure, as it always has, and so
// before the Spawn.
func TestAutoTapSpendsAColorlessArtifactBeforeATreasureOrASpawn(t *testing.T) {
	g, p := spawnTable(t)
	treasure, spawn := pushTreasure(g, p), pushSpawn(g, p)
	shard := pushIntrinsicPermanent(g, p, "Colorless Petal", "Artifact",
		[]ManaAbilityShape{{TapCost: true, SacrificeCost: true, Produced: "{C}", Label: "{T}, Sacrifice: Add {C}"}}, nil)
	castSpawnBoard(t, g, p, "{1}")
	wantOnBoard(t, g, map[string]uuid.UUID{"Treasure": treasure, "Eldrazi Spawn": spawn}, map[string]uuid.UUID{"Colorless Petal": shard})
}

// A spell that asks for Treasure mana still gets it (#1212).
func TestAutoTapStillCracksAWantedTreasureBeforeASpawn(t *testing.T) {
	g, p := spawnTable(t)
	treasure := pushTreasure(g, p)
	pushSpawn(g, p)
	entries, ok := g.AutoTapPlanToppingUp(p.ID, costFor(t, "{1}"), 0, ManaSpendContext{}, nil, ManaSourceTreasure)
	if !ok || len(entries) != 1 || entries[0].CardID != treasure {
		t.Fatalf("plan = %+v ok=%v, want the Treasure", entries, ok)
	}
}

// A Spawn the player locked is not spent.
func TestAutoTapKeepsALockedSpawnBesideATreasure(t *testing.T) {
	g, p := spawnTable(t)
	treasure, spawn := pushTreasure(g, p), pushSpawn(g, p)
	entries, ok := g.AutoTapPlanToppingUp(p.ID, costFor(t, "{1}"), 0, ManaSpendContext{}, map[uuid.UUID]bool{spawn: true}, 0)
	if !ok || len(entries) != 1 || entries[0].CardID != treasure {
		t.Fatalf("plan = %+v ok=%v, want the Treasure", entries, ok)
	}
}

// The payment does not sacrifice the Spawn the spell or ability targets.
func TestAutoTapKeepsATargetedSpawnBesideATreasure(t *testing.T) {
	t.Run("spell", func(t *testing.T) {
		g, p := spawnTable(t)
		treasure, spawn := pushTreasure(g, p), pushSpawn(g, p)
		id := pushTypedCardToHandWithCost(p, "Pump", "Instant", "{1}")
		if err := g.CastSpell(p.ID, id, CastSpellParams{Strict: true, AutoTap: true,
			Targets: []TargetRef{{Kind: TargetCard, ID: spawn}}}); err != nil {
			t.Fatal(err)
		}
		wantOnBoard(t, g, map[string]uuid.UUID{"Eldrazi Spawn": spawn}, map[string]uuid.UUID{"Treasure": treasure})
	})
	t.Run("ability", func(t *testing.T) {
		g, p := spawnTable(t)
		treasure, spawn := pushTreasure(g, p), pushSpawn(g, p)
		clamp := NewCard("Test Clamp", p.ID)
		clamp.TypeLine = "Artifact"
		clamp.ActivatedAbilities = []ActivatedAbilityShape{{
			Label:   "{1}: Target creature gets +1/-1",
			Cost:    AbilityCost{Mana: "{1}"},
			Targets: &TargetSpec{Mode: "creature", Label: "target creature", Zones: []ZoneKind{ZoneBattlefield}, Min: 1, Max: 1},
			Effect:  func(*Game, *StackItem) error { return nil },
		}}
		g.Battlefield.PushTop(clamp)
		if err := g.ActivateCatalogAbility(p.ID, clamp.InstanceID, 0, ActivateAbilityParams{Strict: true, AutoTap: true,
			Targets: []TargetRef{{Kind: TargetCard, ID: spawn}}}); err != nil {
			t.Fatal(err)
		}
		wantOnBoard(t, g, map[string]uuid.UUID{"Eldrazi Spawn": spawn}, map[string]uuid.UUID{"Treasure": treasure})
	})
}

// A Spawn pays a {C} and a Treasure does not, so with Eldritch Immunity
// {C} in hand the Spawn is the one to keep (#6938).
func TestAutoTapKeepsASpawnForAHeldColorlessPip(t *testing.T) {
	g, p := spawnTable(t)
	treasure, spawn := pushTreasure(g, p), pushSpawn(g, p)
	pushHandSpell(p, "Eldritch Immunity", "Instant", "{C}")
	castSpawnBoard(t, g, p, "{1}")
	wantOnBoard(t, g, map[string]uuid.UUID{"Eldrazi Spawn": spawn}, map[string]uuid.UUID{"Treasure": treasure})
}

// The exception (autotap_blocker.go): the body stays, and the Treasure is
// cracked, while the controller needs it as a blocker.
func TestAutoTapKeepsASpawnNeededAsABlocker(t *testing.T) {
	for _, tc := range []struct {
		name              string
		life, power       int
		others            int // other untapped creatures of the payer's
		tapped, commander bool
		defender          bool
		keeps             bool
	}{
		{name: "near-lethal, one other blocker", life: 8, power: 4, others: 1, keeps: true},
		{name: "near-lethal, two other blockers", life: 8, power: 4, others: 2, keeps: true},
		{name: "near-lethal, three other blockers", life: 8, power: 4, others: 3},
		{name: "near-lethal, the Spawn is tapped", life: 8, power: 4, tapped: true},
		{name: "exactly within the margin", life: 9, power: 4, keeps: true},
		{name: "one life past the margin", life: 10, power: 4},
		{name: "a commander near the damage limit", life: 40, power: 7, commander: true, keeps: true},
		{name: "a defender threatens nothing", life: 8, power: 4, defender: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, p := spawnTable(t)
			opp := g.Seats[1]
			p.Life = tc.life
			var kws []string
			if tc.defender {
				kws = []string{"defender"}
			}
			atk := pushKeywordCreature(t, g, opp, tc.power, tc.power, kws...)
			for i := range g.Battlefield.Cards {
				if c := &g.Battlefield.Cards[i]; c.InstanceID == atk {
					c.IsCommander = tc.commander
				}
			}
			if tc.commander {
				p.CommanderDamage[atk] = 12
			}
			for range tc.others {
				pushCreatureFor(t, g, p, 1, 1)
			}
			treasure, spawn := pushTreasure(g, p), pushSpawn(g, p)
			if tc.tapped {
				setTappedForTest(g, spawn)
			}
			castSpawnBoard(t, g, p, "{1}")
			tr, sp := map[string]uuid.UUID{"the Treasure": treasure}, map[string]uuid.UUID{"the Spawn": spawn}
			if tc.keeps {
				wantOnBoard(t, g, sp, tr)
			} else {
				wantOnBoard(t, g, tr, sp)
			}
		})
	}
}

// Each body a payment spends is one blocker fewer: with four untapped
// Spawns under the same threat only one can go, and Treasures pay the rest.
func TestAutoTapKeepsThreeBlockersAcrossOnePayment(t *testing.T) {
	g, p := spawnTable(t)
	p.Life = 8
	pushCreatureFor(t, g, g.Seats[1], 4, 4)
	pushTreasures(g, p, 3)
	spawns := []uuid.UUID{pushSpawn(g, p), pushSpawn(g, p), pushSpawn(g, p), pushSpawn(g, p)}
	castSpawnBoard(t, g, p, "{3}")
	left := 0
	for _, id := range spawns {
		if g.Battlefield.Contains(id) {
			left++
		}
	}
	if left != 3 {
		t.Errorf("%d Spawns left, want 3 kept as blockers", left)
	}
}
