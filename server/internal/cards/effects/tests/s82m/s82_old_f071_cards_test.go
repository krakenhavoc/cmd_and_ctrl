package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f071_cards_test.go — gap7 batch f071 (S82, #6479). Every test plays
// the real catalog entry through the engine.

const (
	oldF071Tarelily  = "9f4cad96-079d-4791-9971-d7ebe43f5e04"
	oldF071Charm     = "315c97ee-e544-4166-8016-a5dce87adf63"
	oldF071Omenpath  = "562a338f-867c-4dda-928d-248c905385b2"
	oldF071Towels    = "a02b97ea-7bb9-45af-84d1-bbe9a62bb253"
	oldF071Moonmist  = "27acda46-4d6b-4072-9d52-380308e517f9"
	oldF071Henge     = "71a82009-e817-4cce-9b87-c8b6e15bfcab"
	oldF071HumanType = "Creature — Human Soldier"
)

func TestOldF071EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldF071Tarelily: "Tarelily, Lovestruck Archer", oldF071Charm: "Tarkir Charm",
		oldF071Omenpath: "Tarkir Omenpath", oldF071Towels: "Tarkiran Towelsbane",
		oldF071Moonmist: "That's No Moonmist", oldF071Henge: "The Alright Henge",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func oldF071Cast(t *testing.T, g *game.Game, name, typeLine, cost, oracle string, power, toughness int, params game.CastSpellParams) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{
			InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracle,
			Power: power, Toughness: toughness, Owner: me.ID, Controller: me.ID,
		})
	})
	if err := g.CastSpell(me.ID, id, params); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	return id
}

// --- The Alright Henge -----------------------------------------------------

func TestOldF071HengeTapsForTwoGreenAndBuffsNontokenCreaturesYouCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	henge := effectstest.B12Push(g, me.ID, "The Alright Henge", "Artifact", oldF071Henge, 0, 0)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateManaAbility(me.ID, henge, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("mana ability: %v", err)
	}
	if got := effectstest.PoolCount(me, "G"); got != 2 {
		t.Errorf("green mana = %d, want 2", got)
	}
	bear := oldF071Cast(t, g, "Bear", "Creature — Bear", "{1}{G}", "", 2, 2, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, bear, game.CounterPlusOne); got != 1 {
		t.Errorf("+1/+1 counters on the nontoken creature = %d, want 1", got)
	}
	theirs := effectstest.B12Push(g, opp.ID, "Their Bear", "Creature — Bear", "", 2, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, theirs, game.CounterPlusOne); got > 0 {
		t.Errorf("an opponent's creature got %d counters", got)
	}
}

func TestOldF071HengeIgnoresTokens(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "The Alright Henge", "Artifact", oldF071Henge, 0, 0)
	effectstest.AdvanceToMain(t, g)
	// Hordeling Outburst's Goblins are tokens.
	effectstest.CastCatalogSpellWithModes(t, g, "Tarkir Charm", "Sorcery", oldF071Charm, []int{1})
	effectstest.PassPriorityAroundTable(t, g)
	gob := effectstest.FindBattlefieldByName(g, "Goblin")
	if gob == uuid.Nil {
		t.Fatal("no Goblin token was made")
	}
	if got := effectstest.CounterCount(g, gob, game.CounterPlusOne); got > 0 {
		t.Errorf("a token got %d +1/+1 counters, want 0", got)
	}
}

// --- Tarkir Charm ----------------------------------------------------------

func TestOldF071CharmBatheInDragonfireDealsFour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Big Bear", "Creature — Bear", 4, 4)
	small := effectstest.B12Creature(g, opp.ID, "Small Bear", "Creature — Bear", 5, 5)
	effectstest.AdvanceToMain(t, g)
	oldF071Cast(t, g, "Tarkir Charm", "Sorcery", "{3}{R}", oldF071Charm, 0, 0,
		game.CastSpellParams{Modes: []int{0}, Targets: effectstest.CardRefs(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("a 4/4 survived 4 damage")
	}
	if !g.Battlefield.Contains(small) {
		t.Error("the other creature died")
	}
}

func TestOldF071CharmHordelingOutburstMakesThreeGoblins(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpellWithModes(t, g, "Tarkir Charm", "Sorcery", oldF071Charm, []int{1})
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Goblin" && c.IsToken() && c.Power == 1 && c.Toughness == 1 {
				n++
			}
		}
	})
	if n != 3 {
		t.Errorf("1/1 Goblin tokens = %d, want 3", n)
	}
}

func TestOldF071CharmSarkhansTriumphFetchesADragonCreatureOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	dragon, bear, dragonSpell := uuid.New(), uuid.New(), uuid.New()
	g.WithWriteLock(func() {
		me.Library.PushTop(game.Card{InstanceID: dragon, Name: "Test Dragon", TypeLine: "Creature — Dragon", Owner: me.ID, Controller: me.ID})
		me.Library.PushTop(game.Card{InstanceID: bear, Name: "Test Bear", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
		me.Library.PushTop(game.Card{InstanceID: dragonSpell, Name: "Dragon Spell", TypeLine: "Instant — Dragon", Owner: me.ID, Controller: me.ID})
	})
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpellWithModes(t, g, "Tarkir Charm", "Sorcery", oldF071Charm, []int{2})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt")
	}
	if effectstest.SearchOptionNamed(g, c, "Test Bear") != uuid.Nil || effectstest.SearchOptionNamed(g, c, "Dragon Spell") != uuid.Nil {
		t.Error("the search offered something that is not a Dragon creature card")
	}
	effectstest.AnswerSearchByID(t, g, me.ID, dragon)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(dragon) {
		t.Error("the Dragon is not in hand")
	}
}

// --- Tarkir Omenpath -------------------------------------------------------

func TestOldF071OmenpathMakesColourlessAnyColourForOmensAndAnyColourForOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	spec, _ := effects.Lookup(oldF071Omenpath)
	if got := spec.ManaAbilities[1].Restrictions; len(got) != 2 || got[0] != game.ManaRestrictCast || got[1] != game.ManaRestrictSubtype("Omen") {
		t.Errorf("the restricted ability's restrictions = %v, want cast Omen spells only", got)
	}
	if len(spec.ManaAbilities[0].Restrictions) != 0 || len(spec.ManaAbilities[2].Restrictions) != 0 {
		t.Error("the plain abilities are restricted")
	}
	land := effectstest.PushLandFor(g, me.ID, "Tarkir Omenpath", "Land")
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == land {
				g.Battlefield.Cards[i].OracleID = oldF071Omenpath
			}
		}
	})
	if err := g.ActivateManaAbility(me.ID, land, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("{T}: Add {C}: %v", err)
	}
	if got := effectstest.PoolCount(me, "C"); got != 1 {
		t.Errorf("colourless mana = %d, want 1", got)
	}
	if err := g.ActivateManaAbility(me.ID, land, 0, game.ManaAbilityParams{}); err == nil {
		t.Error("a tapped Omenpath made mana again")
	}
}

// --- Tarkiran Towelsbane ---------------------------------------------------

func TestOldF071TowelsbaneMakesFiveHumanRebelsAndGainsLifeWhenRebelsConnect(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	oldF071Cast(t, g, "Tarkiran Towelsbane", "Legendary Creature — Shark Rebel", "{5}{R}{W}", oldF071Towels, 2, 2, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	var rebels []uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Human Rebel" && c.IsToken() && c.Power == 1 && c.Toughness == 1 && len(c.Colors) == 1 && c.Colors[0] == "R" {
				rebels = append(rebels, c.InstanceID)
			}
		}
	})
	if len(rebels) != 5 {
		t.Fatalf("1/1 red Human Rebel tokens = %d, want 5", len(rebels))
	}
	life := effectstest.LifeOf(g, me.ID)
	effectstest.DealCombatDamageToPlayer(g, rebels[0], opp.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, me.ID) - life; got != 2 {
		t.Errorf("life gained = %d, want 2", got)
	}
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	life = effectstest.LifeOf(g, me.ID)
	effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, me.ID) - life; got != 0 {
		t.Errorf("a non-Rebel's damage gained %d life, want 0", got)
	}
}

// --- Tarelily, Lovestruck Archer -------------------------------------------

func oldF071Pair(t *testing.T, partnerType string) (*game.Game, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	partner := effectstest.B12Creature(g, me.ID, "Partner", partnerType, 2, 2)
	effectstest.AdvanceToMain(t, g)
	tarelily := effectstest.SbondPairCard(t, g, me, "Tarelily, Lovestruck Archer", "Legendary Creature — Elf Archer", oldF071Tarelily, 2, 3, partner)
	g.BumpLayerVersionForTest()
	return g, tarelily, partner
}

func TestOldF071TarelilyPairedWithANonDwarfGivesReachOnly(t *testing.T) {
	g, tarelily, partner := oldF071Pair(t, "Creature — Bear")
	for _, id := range []uuid.UUID{tarelily, partner} {
		if !effectstest.HasEffectiveKeyword(t, g, id, "reach") {
			t.Error("a paired creature has no reach")
		}
		if effectstest.HasEffectiveKeyword(t, g, id, "lifelink") {
			t.Error("lifelink with a non-Dwarf partner")
		}
	}
}

func TestOldF071TarelilyPairedWithADwarfGivesReachAndLifelink(t *testing.T) {
	g, tarelily, partner := oldF071Pair(t, "Creature — Dwarf Warrior")
	for _, id := range []uuid.UUID{tarelily, partner} {
		if !effectstest.HasEffectiveKeyword(t, g, id, "reach") || !effectstest.HasEffectiveKeyword(t, g, id, "lifelink") {
			t.Error("a creature paired with a Dwarf lacks reach or lifelink")
		}
	}
}

func TestOldF071TarelilyMakesElfAndDwarfSpellsCostOneLess(t *testing.T) {
	for _, tc := range []struct {
		typeLine string
		wantOK   bool
	}{
		{"Creature — Elf Druid", true},
		{"Creature — Dwarf Warrior", true},
		{"Creature — Bear", false},
	} {
		t.Run(tc.typeLine, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			effectstest.B12Push(g, me.ID, "Tarelily, Lovestruck Archer", "Legendary Creature — Elf Archer", oldF071Tarelily, 2, 3)
			effectstest.AdvanceToMain(t, g)
			effectstest.FloatForTest(g, me, "G")
			id := uuid.New()
			g.WithWriteLock(func() {
				me.Hand.PushTop(game.Card{InstanceID: id, Name: "Spell", TypeLine: tc.typeLine, ManaCost: "{1}{G}", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
			})
			err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true})
			if (err == nil) != tc.wantOK {
				t.Errorf("%s spell for {G}: error %v, want ok=%v", tc.typeLine, err, tc.wantOK)
			}
		})
	}
}

// --- That's No Moonmist ----------------------------------------------------

func oldF071DFC(g *game.Game, owner uuid.UUID, name, frontType string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: frontType, Power: 2, Toughness: 2, Owner: owner, Controller: owner,
		Layout: "transform",
		Faces: []game.Face{
			{Name: name, TypeLine: frontType, Power: 2, Toughness: 2},
			{Name: name + " Back", TypeLine: "Creature — Horror", Power: 3, Toughness: 3},
		},
	})
}

func TestOldF071NoMoonmistTransformsFrontFaceArtifactsAndPhyrexiansAndShieldsOthers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	artifact := oldF071DFC(g, me.ID, "Clockwork", "Artifact Creature — Construct")
	phyrexian := oldF071DFC(g, opp.ID, "Phyrexian Thing", "Creature — Phyrexian Horror")
	human := oldF071DFC(g, me.ID, "Human Thing", "Creature — Human Soldier")
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "That's No Moonmist", "Instant", oldF071Moonmist, nil)
	effectstest.PassPriorityAroundTable(t, g)
	face := func(id uuid.UUID) int {
		c, _ := g.LookupCardForEffect(id)
		return c.ActiveFace
	}
	if face(artifact) != 1 || face(phyrexian) != 1 {
		t.Errorf("faces after the spell: artifact %d, Phyrexian %d, want both 1", face(artifact), face(phyrexian))
	}
	if face(human) != 0 {
		t.Errorf("a Human DFC transformed (face %d)", face(human))
	}
}

func TestOldF071NoMoonmistLeavesABackFaceAlone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	artifact := oldF071DFC(g, me.ID, "Clockwork", "Artifact Creature — Construct")
	g.WithWriteLock(func() {
		if err := g.TransformPermanentForEffect(artifact); err != nil {
			t.Fatalf("transform: %v", err)
		}
	})
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "That's No Moonmist", "Instant", oldF071Moonmist, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := g.LookupCardForEffect(artifact); c.ActiveFace != 1 {
		t.Errorf("a back-face permanent turned over again (face %d)", c.ActiveFace)
	}
}
