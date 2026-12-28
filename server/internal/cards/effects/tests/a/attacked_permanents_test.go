package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// attacked_permanents_test.go — CR 508.6: a player is being attacked only by
// a creature attacking that player. One attacking a planeswalker they
// control or a battle they protect attacks that permanent instead.

const (
	atkPermLiara      = "fcc7ed01-ff64-4ffe-9b83-daa4132fd92d"
	atkPermApothecary = "7bf8bb41-6f46-492c-b6cf-5cfb29f973a4"
	atkPermPackAttack = "84b385cd-9dfd-4513-af3c-20fc1cc8fea0"
	atkPermMastiff    = "6d00e24f-c89f-49fa-869e-d788021aa084"
	atkPermAmber      = "d1435f7b-a694-4c7f-a0f2-34c4c646e04b"
	atkPermAstral     = "80788ac7-19d6-42d2-9f6e-676d7b5c912e"
	atkPermPhoenix    = "bd0dcb8c-d550-4034-8597-0aba6f6e3b3f"
	atkPermSkyguard   = "06c47664-2b4b-468e-a38d-04b62e6edd67"
)

// atkPermTable is a table on the active player's main phase where `walker`
// is a planeswalker of the second opponent's and `battle` a Siege the third
// opponent protects.
type atkPermTable struct {
	g              *game.Game
	s              [4]*game.Player
	walker, battle uuid.UUID
}

func newAtkPermTable(t *testing.T) atkPermTable {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	s := effectstest.PlayersFromActive(g)
	effectstest.AdvanceToMain(t, g)
	walker := effectstest.PushWalkerForTest(g, s[2].ID, "Walker", "", 5)
	battle := effectstest.B12Permanent(g, s[0].ID, "Siege", "Battle — Siege")
	effectstest.SetCounters(g, battle, map[string]int{game.CounterDefense: 5})
	effectstest.SetProtectorForTest(g, battle, s[3].ID)
	return atkPermTable{g, s, walker, battle}
}

func (tb atkPermTable) bear(p int) uuid.UUID {
	return effectstest.B12Creature(tb.g, tb.s[p].ID, "Bear", "Creature — Bear", 2, 2)
}

// attack declares each attack and lets the attack triggers resolve.
func (tb atkPermTable) attack(t *testing.T, attacks map[uuid.UUID]uuid.UUID) {
	t.Helper()
	effectstest.AttackInDeclareAttackers(t, tb.g, attacks)
	effectstest.LockInAttacks(t, tb.g)
	effectstest.PassPriorityAroundTable(t, tb.g)
}

// declare has `lead` attack the first opponent, one Bear the planeswalker
// and one the battle, and stays in the declare attackers step.
func (tb atkPermTable) declare(t *testing.T, lead uuid.UUID) {
	t.Helper()
	effectstest.AttackInDeclareAttackers(t, tb.g, map[uuid.UUID]uuid.UUID{lead: tb.s[1].ID, tb.bear(0): tb.walker, tb.bear(0): tb.battle})
}

// attackAll has `lead` attack the first opponent, one Bear the planeswalker
// and one the battle: one player is being attacked.
func (tb atkPermTable) attackAll(t *testing.T, lead uuid.UUID) {
	t.Helper()
	tb.declare(t, lead)
	effectstest.LockInAttacks(t, tb.g)
	effectstest.PassPriorityAroundTable(t, tb.g)
}

func TestAttackedPermanentsApothecaryWhiteMakesOneFood(t *testing.T) {
	tb := newAtkPermTable(t)
	tb.attackAll(t, effectstest.PushCatalogPermanent(tb.g, tb.s[0].ID, "Apothecary White", "Legendary Creature — Human Cleric", atkPermApothecary, false))
	if n := effectstest.CountOnBattlefield(tb.g, "Food", tb.s[0].ID); n != 1 {
		t.Errorf("%d Foods, want 1: only one player is being attacked", n)
	}
}

// Ruling: "If you attack a planeswalker but don't also attack that
// planeswalker's controller, that player won't count toward the value of X."
func TestAttackedPermanentsCommanderLiaraPortyrExilesOneCard(t *testing.T) {
	tb := newAtkPermTable(t)
	liara := effectstest.PushCatalogPermanent(tb.g, tb.s[0].ID, "Commander Liara Portyr", "Legendary Creature — Human Soldier", atkPermLiara, false)
	for range 5 {
		tb.s[0].Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", Owner: tb.s[0].ID, Controller: tb.s[0].ID})
	}
	before := tb.g.Exile.Size()
	tb.attackAll(t, liara)
	if n := tb.g.Exile.Size() - before; n != 1 {
		t.Errorf("%d cards exiled, want 1", n)
	}
}

func TestAttackedPermanentsPackAttackPumpsByOne(t *testing.T) {
	tb := newAtkPermTable(t)
	lead := tb.bear(0)
	tb.declare(t, lead)
	id := effectstest.HandCardFull(tb.s[0], "Pack Attack", "Instant", "{2}{R}", atkPermPackAttack, []string{"R"})
	if err := tb.g.CastSpell(tb.s[0].ID, id, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, tb.g)
	if p := effectstest.EffectivePower(t, tb.g, lead); p != 3 {
		t.Errorf("attacker's power %d, want 2+1", p)
	}
}

// With no player being attacked there is no roll and no result.
func TestAttackedPermanentsIronMastiffAtABattleRollsNothing(t *testing.T) {
	tb := newAtkPermTable(t)
	mastiff := effectstest.B12Push(tb.g, tb.s[0].ID, "Iron Mastiff", "Artifact Creature — Dog", atkPermMastiff, 4, 4)
	tb.attack(t, map[uuid.UUID]uuid.UUID{mastiff: tb.battle})
	if n := atkPermDiceRolled(tb.g); n != 0 {
		t.Errorf("%d d20s rolled, want none", n)
	}
	for i, p := range tb.s {
		if p.Life != 40 {
			t.Errorf("player %d is at %d life, want no damage", i, p.Life)
		}
	}
}

func atkPermDiceRolled(g *game.Game) int { return len(effectstest.EventsOfKind(g, game.EventRollDie)) }

func TestAttackedPermanentsAmberGristleDrawsOne(t *testing.T) {
	tb := newAtkPermTable(t)
	amber := effectstest.B12Push(tb.g, tb.s[0].ID, "Amber Gristle O'Maul", "Legendary Creature — Dwarf Cleric", atkPermAmber, 3, 3)
	effectstest.HandSorcery(tb.s[0], "Card", "{R}")
	tb.attackAll(t, amber)
	effectstest.AnswerConfirmFor(t, tb.g, tb.s[0], true)
	effectstest.PassPriorityAroundTable(t, tb.g)
	if n := tb.s[0].Hand.Size(); n != 1 {
		t.Errorf("hand of %d after discarding it, want 1 drawn", n)
	}
}

func TestAttackedPermanentsAstralConfrontationIsReducedByOne(t *testing.T) {
	tb := newAtkPermTable(t)
	me := tb.s[0]
	lead := tb.bear(0)
	tb.declare(t, lead)
	id := effectstest.HandCardFull(me, "Astral Confrontation", "Instant", "{4}{W}", atkPermAstral, []string{"W"})
	cast := func(mana string) error {
		if err := tb.g.AddManaForEffect(me.ID, uuid.Nil, mana); err != nil {
			t.Fatalf("mana: %v", err)
		}
		return tb.g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(lead)})
	}
	if cast("{W}{G}{G}") == nil {
		t.Fatal("cast for three mana while attacking one opponent")
	}
	if err := cast("{G}"); err != nil {
		t.Errorf("cast for {3}{W} while attacking one opponent: %v", err)
	}
}

func TestAttackedPermanentsNemesisPhoenixStaysInTheGraveyard(t *testing.T) {
	tb := newAtkPermTable(t)
	me := tb.s[0]
	phoenix := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: phoenix, Name: "Nemesis Phoenix", TypeLine: "Creature — Phoenix", OracleID: atkPermPhoenix, Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID})
	tb.declare(t, tb.bear(0))
	effectstest.B06AddMana(me, "R", "R", "R")
	if err := tb.g.ActivateCatalogAbility(me.ID, phoenix, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("activated while attacking only one opponent")
	}
}

// Ruling: "It doesn't matter if that player is also attacking any
// planeswalkers those opponents control or battles they protect."
func TestAttackedPermanentsSuppressorSkyguardStillShields(t *testing.T) {
	tb := newAtkPermTable(t)
	effectstest.PushCatalogPermanent(tb.g, tb.s[1].ID, "Suppressor Skyguard", "Creature — Human Knight", atkPermSkyguard, false)
	tb.attackAll(t, tb.bear(0))
	if n := effectstest.Pr7bSourceShields(tb.g); n != 1 {
		t.Errorf("%d shields, want 1: two opponents are not being attacked", n)
	}
}

func TestAttackedPermanentsUndercellarSweepNeedsThePlayerAttacked(t *testing.T) {
	tb := newAtkPermTable(t)
	effectstest.PushCatalogPermanent(tb.g, tb.s[0].ID, "Undercellar Sweep", "Enchantment", "2a747cdb-afbe-451d-8b1b-9458401a5419", false)
	if err := tb.g.SetInitiative(tb.s[3].ID); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, tb.g)
	effectstest.TakeSearchPrompts(t, tb.g)
	effectstest.AttackInDeclareAttackers(t, tb.g, map[uuid.UUID]uuid.UUID{tb.bear(0): tb.battle})
	effectstest.LockInAttacks(t, tb.g)
	effectstest.PassAndSettleAttackSplit(t, tb.g, tb.s[0].ID)
	if n := effectstest.CountOnBattlefield(tb.g, "Soldier", tb.s[0].ID); n != 0 {
		t.Errorf("%d Soldiers for attacking a battle the player with the initiative protects", n)
	}
}
