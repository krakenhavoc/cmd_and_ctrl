package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g002_cards_test.go — S82 GAP8 batch g002 (#6479): Shadowheart,
// Sharran Cleric, Skanos, Dragon Vassal and Teyo, Aegis Adept. The planes and
// the phenomenon are in tests/p/planes_gap8_g002_test.go.

const (
	g002Shadowheart = "f60d6c0c-17c2-4823-8f2a-a3ac644caa14"
	g002Skanos      = "6490fca8-6362-4175-b63a-28941e79c60b"
	g002Teyo        = "9febfc66-2c2d-4a53-89eb-9650026abeed"
)

func TestG002EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		g002Shadowheart: "Shadowheart, Sharran Cleric", g002Skanos: "Skanos, Dragon Vassal", g002Teyo: "Teyo, Aegis Adept",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func g002Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

// g002Specialize activates Specialize (ability 0) on id, discarding a card of
// `color`, with plenty of mana.
func g002Specialize(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID, color string) error {
	t.Helper()
	discard := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: discard, Name: "Discard", TypeLine: "Instant", ManaCost: "{1}",
			Colors: []string{color}, Owner: me.ID, Controller: me.ID})
	})
	for i := 0; i < 6; i++ {
		me.ManaPool.AddMana(game.ManaToken{Color: "C"})
	}
	return g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{discard}})
}

func TestG002SpecializeCardsBecomeTheirColoredForms(t *testing.T) {
	for _, f := range []struct {
		oracle, name, typeLine string
		forms                  map[string]string
	}{
		{g002Shadowheart, "Shadowheart, Sharran Cleric", "Legendary Creature — Human Elf Cleric", map[string]string{
			"W": "Shadowheart, Cleric of Order", "U": "Shadowheart, Cleric of Trickery", "B": "Shadowheart, Cleric of Graves",
			"R": "Shadowheart, Cleric of War", "G": "Shadowheart, Cleric of Twilight"}},
		{g002Skanos, "Skanos, Dragon Vassal", "Legendary Creature — Dragon Ranger", map[string]string{
			"W": "Skanos, White Dragon Vassal", "U": "Skanos, Blue Dragon Vassal", "B": "Skanos, Black Dragon Vassal",
			"R": "Skanos, Red Dragon Vassal", "G": "Skanos, Green Dragon Vassal"}},
	} {
		for color, want := range f.forms {
			g, me, opp := g002Table(t)
			id := effectstest.B12Push(g, me.ID, f.name, f.typeLine, f.oracle, 2, 2)
			opp.Life = 10 // Shadowheart's activation needs a player at 13 or less
			if err := g002Specialize(t, g, me, id, color); err != nil {
				t.Fatalf("%s %s: %v", f.name, color, err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if got := effectstest.LayeredCard(t, g, id).Name; got != want {
				t.Errorf("%s by %s is %q, want %q", f.name, color, got, want)
			}
		}
	}
}

// Shadowheart: "Activate only if a player has 13 or less life."
func TestG002ShadowheartSpecializesOnlyWhileAPlayerIsAtThirteenOrLess(t *testing.T) {
	g, me, opp := g002Table(t)
	id := effectstest.B12Push(g, me.ID, "Shadowheart, Sharran Cleric", "Legendary Creature — Human Elf Cleric", g002Shadowheart, 2, 2)
	for _, p := range g.Seats {
		p.Life = 40
	}
	if err := g002Specialize(t, g, me, id, "R"); err == nil {
		t.Fatal("specialized with every player above 13 life")
	}
	opp.Life = 13
	if err := g002Specialize(t, g, me, id, "R"); err != nil {
		t.Fatalf("a player is at 13 life: %v", err)
	}
}

// Shadowheart: at the beginning of your end step, 1 damage to each player.
func TestG002ShadowheartPingsEachPlayerAtYourEndStep(t *testing.T) {
	g, me, _ := g002Table(t)
	effectstest.B12Push(g, me.ID, "Shadowheart, Sharran Cleric", "Legendary Creature — Human Elf Cleric", g002Shadowheart, 2, 2)
	life := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		life[p.ID] = p.Life
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if p.Life != life[p.ID]-1 {
			t.Errorf("%s life %d -> %d, want 1 damage", p.Name, life[p.ID], p.Life)
		}
	}
}

// Skanos: another target attacking creature gets +X/+0, X = Skanos's power.
func TestG002SkanosPumpsAnotherAttackerByItsPower(t *testing.T) {
	g, me, opp := g002Table(t)
	skanos := effectstest.B12Push(g, me.ID, "Skanos, Dragon Vassal", "Legendary Creature — Dragon Ranger", g002Skanos, 4, 4)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range []uuid.UUID{skanos, bear} {
		if err := g.DeclareAttacker(id, opp.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LayeredCard(t, g, bear); c.CurrentPower() != 6 {
		t.Errorf("the Bear's power is %d, want 6", c.CurrentPower())
	}
	if c := effectstest.LayeredCard(t, g, skanos); c.CurrentPower() != 4 {
		t.Errorf("Skanos's power is %d, want 4 (it targets another creature)", c.CurrentPower())
	}
}

func g002Teyo4(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	g, me, _ := g002Table(t)
	id := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Teyo, Aegis Adept", "Legendary Planeswalker — Teyo", g002Teyo, 4)
	return g, me, id
}

// +1: base power becomes toughness, perpetually, and the creature can attack
// as though it didn't have defender.
func TestG002TeyoPlusOneSetsBasePowerToToughnessAndWaivesDefender(t *testing.T) {
	g, me, teyo := g002Teyo4(t)
	wall := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Wall", TypeLine: "Creature — Wall",
		Power: 0, Toughness: 5, Keywords: []string{"defender"}, Owner: me.ID, Controller: me.ID})
	if err := g.ActivateCatalogAbility(me.ID, teyo, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: wall}}}); err != nil {
		t.Fatalf("+1: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, wall)
	if c.CurrentPower() != 5 || c.CurrentToughness() != 5 {
		t.Errorf("the Wall is %d/%d, want 5/5", c.CurrentPower(), c.CurrentToughness())
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(wall, g.Seats[1].ID); err != nil {
		t.Errorf("the Wall can't attack although it perpetually gained 'can attack as though it didn't have defender': %v", err)
	}
	if loyalty := effectstest.CounterCount(g, teyo, game.CounterLoyalty); loyalty != 5 {
		t.Errorf("loyalty %d, want 5", loyalty)
	}
}

// −2: conjure Lumbering Lightshield onto the battlefield.
func TestG002TeyoMinusTwoConjuresLumberingLightshield(t *testing.T) {
	g, me, teyo := g002Teyo4(t)
	if err := g.ActivateCatalogAbility(me.ID, teyo, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("−2: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Lumbering Lightshield"); n != 1 {
		t.Errorf("Lumbering Lightshield on the battlefield: %d, want 1", n)
	}
}

// −6: the emblem returns a white creature card each end step and gains life
// equal to its toughness.
func TestG002TeyoEmblemReturnsAWhiteCreatureAndGainsLife(t *testing.T) {
	g, me, teyo := g002Teyo4(t)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == teyo {
				g.Battlefield.Cards[i].Counters[game.CounterLoyalty] = 6
			}
		}
	})
	if err := g.ActivateCatalogAbility(me.ID, teyo, 2, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("−6: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Emblems == nil || len(me.Emblems.Cards) != 1 {
		t.Fatalf("emblems: %v", me.Emblems)
	}
	white := uuid.New()
	other := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: white, Name: "White Knight", TypeLine: "Creature — Knight", Colors: []string{"W"}, Power: 2, Toughness: 3, Owner: me.ID, Controller: me.ID})
		me.Graveyard.PushTop(game.Card{InstanceID: other, Name: "Green Bear", TypeLine: "Creature — Bear", Colors: []string{"G"}, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	})
	life := me.Life
	effectstest.AdvanceToEndStep(t, g)
	effectstest.AnswerPickTarget(t, g, white)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "White Knight"); n != 1 {
		t.Fatalf("White Knight on the battlefield: %d, want 1", n)
	}
	if me.Life != life+3 {
		t.Errorf("life %d -> %d, want +3 (its toughness)", life, me.Life)
	}
}
