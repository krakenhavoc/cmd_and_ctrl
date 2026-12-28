package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 301.6: a Fortification that's also a creature can't fortify a land. An
// animated one becomes unattached and stays (CR 704.5n), and can't be
// attached again while it is a creature (CR 701.3b).
func TestAnAnimatedFortificationLetsGoOfItsLand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	land := attchkPush(g, me.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	garrison := attchkPush(g, me.ID, game.Card{
		Name: "Darksteel Garrison", TypeLine: "Artifact — Fortification", ManaCost: "{2}", OracleID: "48bf020e-45b9-4c27-82e0-80d942656a67",
	})
	attchkAttach(t, g, garrison, land)
	attchkSettle(t, g)
	if !effectstest.AttachedTo(t, g, garrison, land) {
		t.Fatal("setup: the Garrison is not on the Forest")
	}

	attchkPush(g, me.ID, game.Card{Name: "March of the Machines", TypeLine: "Enchantment", OracleID: attchkMarch})
	attchkSettle(t, g)
	if effectstest.AttachedTo(t, g, garrison, land) {
		t.Error("the creature Garrison still fortifies the Forest")
	}
	attchkAttach(t, g, garrison, land)
	if effectstest.AttachedTo(t, g, garrison, land) {
		t.Error("a creature Garrison was attached to the Forest")
	}
}

// CR 702.16d: a land with protection from artifacts can't be fortified, and
// lets go of a Fortification it already has.
func TestAProtectedLandRefusesAFortification(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	plain := attchkPush(g, me.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	protected := attchkPush(g, me.ID, game.Card{
		Name: "Protected Forest", TypeLine: "Land", Keywords: []string{"protection from artifacts"},
	})
	garrison := attchkPush(g, me.ID, game.Card{
		Name: "Darksteel Garrison", TypeLine: "Artifact — Fortification", ManaCost: "{2}", OracleID: "48bf020e-45b9-4c27-82e0-80d942656a67",
	})

	attchkAttach(t, g, garrison, protected)
	if effectstest.AttachedTo(t, g, garrison, protected) {
		t.Error("the Garrison fortified a land with protection from artifacts")
	}
	attchkAttach(t, g, garrison, plain)
	attchkAttach(t, g, garrison, protected)
	attchkSettle(t, g)
	if effectstest.AttachedTo(t, g, garrison, protected) {
		t.Error("the Garrison moved to a land with protection from artifacts and stayed")
	}
}

// A crewed Vehicle stops being a creature in the cleanup step: its Aura goes
// to the graveyard, its Equipment lets go, and Grafted Wargear's trigger is
// put on the stack in that same cleanup step (CR 514.3a).
func TestAVehicleDropsItsAttachmentsAsCrewWearsOff(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	pilot := effectstest.SeedBear(g, me.ID)
	copter := attchkPush(g, me.ID, game.Card{
		Name: "Smuggler's Copter", TypeLine: "Artifact — Vehicle", OracleID: "49136bdc-bc50-49a2-999a-1ef9c16ea130", Power: 3, Toughness: 3,
	})
	if err := g.ActivateCatalogAbility(me.ID, copter, 0, game.ActivateAbilityParams{CrewIDs: []uuid.UUID{pilot}}); err != nil {
		t.Fatalf("crew: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	wargear := attchkEquip(t, g, me.ID, "Grafted Wargear", attchkWargear, copter)
	aura := attchkAura(g, me.ID, "Pacifism", attchkPacifism, "W")
	attchkAttach(t, g, aura, copter)
	attchkSettle(t, g)
	if !effectstest.AttachedTo(t, g, wargear, copter) || !effectstest.AttachedTo(t, g, aura, copter) {
		t.Fatal("setup: the crewed Copter is not equipped and enchanted")
	}

	attchkFinishTurn(t, g)
	if !me.Graveyard.Contains(aura) {
		t.Error("Pacifism stayed on a Vehicle that isn't a creature")
	}
	if !effectstest.BattlefieldHas(g, wargear) {
		t.Error("the Wargear left the battlefield")
	}
	if effectstest.BattlefieldHas(g, copter) {
		t.Error("the Copter was not sacrificed when the Wargear came off")
	}
}

// CR 702.26i-j: an attachment that phased out on its own phases in on its
// host if that is still there, with no attach or unattach trigger, and an
// Aura whose host is gone goes to the graveyard.
func TestAttachmentsThatPhasedOutAloneComeBackToTheirHosts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	dies, lives := effectstest.SeedBear(g, opp.ID), effectstest.SeedBear(g, opp.ID)
	onDies, onLives := attchkAura(g, me.ID, "Pacifism", attchkPacifism, "W"), attchkAura(g, me.ID, "Pacifism", attchkPacifism, "W")
	attchkAttach(t, g, onDies, dies)
	attchkAttach(t, g, onLives, lives)
	wargear := attchkEquip(t, g, me.ID, "Grafted Wargear", attchkWargear, lives)
	attchkSettle(t, g)

	g.WithWriteLock(func() {
		if err := g.PhaseOutForEffect(uuid.Nil, onDies, onLives, wargear); err != nil {
			t.Fatalf("phase out: %v", err)
		}
		if err := g.DestroyPermanentForEffect(dies); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	attchkSettle(t, g)
	effectstest.AdvanceToMainOf(t, g, 1)
	effectstest.AdvanceToMainOf(t, g, 0)

	if !me.Graveyard.Contains(onDies) {
		t.Error("the Aura whose host died is not in the graveyard")
	}
	if !effectstest.BattlefieldHas(g, lives) {
		t.Fatal("phasing sacrificed the equipped creature")
	}
	if !effectstest.AttachedTo(t, g, onLives, lives) || !effectstest.AttachedTo(t, g, wargear, lives) {
		t.Error("an attachment did not come back on its host")
	}
}

// A reconfigure Equipment stops being a creature as it is attached (CR
// 702.151b), so one that was equipping it lets go and is a creature again;
// two of them never equip each other.
func TestReconfigureEquipmentDropsWhatWasEquippingIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.SeedBear(g, me.ID)
	blades := attchkPush(g, me.ID, game.Card{Name: "Lizard Blades", TypeLine: "Artifact Creature — Equipment Lizard", OracleID: "f6314e50-a610-4fff-8f60-803d23460ff0", Power: 1, Toughness: 1})
	battery := attchkPush(g, me.ID, game.Card{Name: "Rabbit Battery", TypeLine: "Artifact Creature — Equipment Rabbit", OracleID: "c739e180-2f14-41ed-8e7e-50b7df985f35", Power: 1, Toughness: 1})
	attchkAttach(t, g, battery, blades)
	attchkSettle(t, g)
	if !effectstest.AttachedTo(t, g, battery, blades) {
		t.Fatal("setup: the Battery is not on the Blades")
	}

	attchkAttach(t, g, blades, battery)
	attchkSettle(t, g)
	if effectstest.AttachedTo(t, g, blades, battery) {
		t.Error("the Blades equip the Equipment that equips them")
	}

	attchkAttach(t, g, blades, bear)
	attchkSettle(t, g)
	if !effectstest.AttachedTo(t, g, blades, bear) {
		t.Error("the Blades are not on the Bear")
	}
	if c, ok := effectstest.BattlefieldCard(g, battery); !ok || c.IsAttached() || !c.IsCreature() {
		t.Error("the Battery is not an unattached creature")
	}
}
