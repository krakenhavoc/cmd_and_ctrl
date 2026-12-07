package testsg

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Haakon, Stromgald Scourge Avatar (S82 gap8 g053, S8-32, #6479).

const haakonOracle = "3f8db031-27c8-4051-a221-3c7d20695ce6"

func TestHaakonCastsFromTheGraveyardAsABlackZombieKnightThatIsExiledOnDeath(t *testing.T) {
	if spec, ok := effects.Lookup(haakonOracle); !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatal("Haakon is not registered Full with no caveats")
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	haakon := effectstest.GiveVanguard(t, g, me, haakonOracle, 0, 0)
	elf := game.Card{InstanceID: uuid.New(), Name: "Green Elf", TypeLine: "Creature — Elf Warrior", Colors: []string{"G"},
		Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID}
	g.WithWriteLock(func() { me.Graveyard.PushTop(elf) })

	if err := g.CastSpell(me.ID, elf.InstanceID, game.CastSpellParams{FromZone: "graveyard"}); err == nil {
		t.Fatal("cast from the graveyard without the permission")
	}
	life := me.Life
	if err := g.ActivateCatalogAbility(me.ID, haakon, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: elf.InstanceID}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-1 {
		t.Errorf("life %d, want %d after paying 1", me.Life, life-1)
	}
	if err := g.CastSpell(me.ID, elf.InstanceID, game.CastSpellParams{FromZone: "graveyard"}); err != nil {
		t.Fatalf("cast from the graveyard: %v", err)
	}
	effectstest.ResolveTopOfStack(t, g) // the trigger
	if !g.Stack.Contains(elf.InstanceID) {
		t.Fatal("the spell is not on the stack after the trigger resolved")
	}
	if spell, _ := g.LookupCardForEffect(elf.InstanceID); !spell.HasSubtype("Zombie") || spell.HasSubtype("Elf") || !slices.Equal(spell.EffectiveColors(), []string{"B"}) {
		t.Errorf("on the stack the spell is %v %v, want a black Zombie Knight", spell.EffectiveColors(), spell.Effective().Subtypes)
	}
	effectstest.PassPriorityAroundTable(t, g) // the spell
	if !g.Battlefield.Contains(elf.InstanceID) {
		t.Fatal("the creature is not on the battlefield")
	}
	c := effectstest.TmtB1Card(t, g, elf.InstanceID)
	if cols := c.EffectiveColors(); !slices.Equal(cols, []string{"B"}) {
		t.Errorf("colours %v, want only black", cols)
	}
	if !c.HasSubtype("Zombie") || !c.HasSubtype("Knight") || c.HasSubtype("Elf") || c.HasSubtype("Warrior") {
		t.Errorf("subtypes %v, want only Zombie Knight", c.Effective().Subtypes)
	}
	// It stays a black Zombie Knight next turn: no duration.
	effectstest.ToNextUpkeep(t, g)
	if c := effectstest.TmtB1Card(t, g, elf.InstanceID); !c.HasSubtype("Zombie") {
		t.Error("the change ended with the turn")
	}
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(elf.InstanceID); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	if !g.Exile.Contains(elf.InstanceID) || me.Graveyard.Contains(elf.InstanceID) {
		t.Error("the Zombie Knight was not exiled instead of going to the graveyard")
	}
}

func TestHaakonLeavesAHandCastCreatureAndOtherDeathsAlone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.GiveVanguard(t, g, me, haakonOracle, 0, 0)
	id := effectstest.CastFromHandForTest(t, g, me, "Green Elf", "Creature — Elf", "", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.TmtB1Card(t, g, id)
	if c.HasSubtype("Zombie") {
		t.Error("a creature cast from hand became a Zombie")
	}
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(id) })
	if !me.Graveyard.Contains(id) {
		t.Error("a creature that is not a Zombie Knight did not go to the graveyard")
	}
}
