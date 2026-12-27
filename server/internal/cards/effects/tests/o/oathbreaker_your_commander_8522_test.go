package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// oathbreaker_your_commander_8522_test.go: Oathbreaker rule 906.14, "If
// another rule or effect refers to your commander, it instead refers to
// your Oathbreaker" (owner decision on #8522, 2026-12-26; ADR 0249). The
// catalog's "your commander" rows read the Oathbreaker and never the
// signature spell.

const oath8522InsigniaOracle = "979a5d92-1c67-4fa4-b932-638b0cc1adcd"

// oath8522CommandZone puts an Oathbreaker (a free green planeswalker) and a
// signature spell (a free red instant) into p's command zone. The red is a
// sandbox deck's: the deck check keeps the spell inside the Oathbreaker's
// identity, but here it shows whether an identity read counts the spell.
func oath8522CommandZone(p *game.Player) (ob, sig uuid.UUID) {
	ob, sig = uuid.New(), uuid.New()
	p.Command.PushTop(game.Card{
		InstanceID: ob, Name: "Test Oathbreaker", TypeLine: "Legendary Planeswalker — Test",
		StartingLoyalty: 3, ColorIdentity: []string{"G"},
		Owner: p.ID, Controller: p.ID, IsCommander: true,
	})
	p.Command.PushTop(game.Card{
		InstanceID: sig, Name: "Test Signature Spell", TypeLine: "Instant",
		ColorIdentity: []string{"R"},
		Owner:         p.ID, Controller: p.ID, IsCommander: true, IsSignatureSpell: true,
	})
	return ob, sig
}

// Commander's Insignia: "for each time you've cast your commander from the
// command zone this game" counts the Oathbreaker's cast, not the
// signature spell's.
func TestOath8522CommandersInsigniaCountsTheOathbreakerOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.AuraBear(g, me.ID)
	effectstest.PushCatalogPermanent(g, me.ID, "Commander's Insignia", "Enchantment", oath8522InsigniaOracle, false)
	ob, sig := oath8522CommandZone(me)
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, ob, game.CastSpellParams{FromZone: "command"}); err != nil {
		t.Fatalf("Oathbreaker cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(ob) {
		t.Fatal("the Oathbreaker did not resolve")
	}
	if p := effectstest.EffectivePower(t, g, bear); p != 3 {
		t.Fatalf("after the Oathbreaker's cast the Bear has power %d, want 3", p)
	}
	if err := g.CastSpell(me.ID, sig, game.CastSpellParams{FromZone: "command"}); err != nil {
		t.Fatalf("signature spell cast: %v", err)
	}
	if p := effectstest.EffectivePower(t, g, bear); p != 3 {
		t.Errorf("with the signature spell on the stack the Bear has power %d, want 3", p)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.EffectivePower(t, g, bear); p != 3 {
		t.Errorf("after the signature spell resolved the Bear has power %d, want 3", p)
	}
	if me.CommanderCasts[sig] != 1 {
		t.Errorf("the signature spell's own tax count = %d, want 1", me.CommanderCasts[sig])
	}
}

// Command Beacon: "Put your commander into your hand from the command
// zone" takes the Oathbreaker, and leaves the signature spell where it is.
func TestOath8522CommandBeaconNeverTakesTheSignatureSpell(t *testing.T) {
	for _, tc := range []struct {
		name         string
		oathOnField  bool
		wantInHandOb bool
	}{
		{"both in the command zone", false, true},
		{"only the signature spell there", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			beacon := effectstest.SeedPermanentWithOracle(g, me.ID, "Command Beacon", "Land", effectstest.CommandBeaconOracle)
			ob, sig := oath8522CommandZone(me)
			if tc.oathOnField {
				g.WithWriteLock(func() {
					if _, err := game.MoveCard(me.Command, g.Battlefield, ob); err != nil {
						t.Fatal(err)
					}
				})
			}
			if err := g.ActivateCatalogAbility(me.ID, beacon, 0, game.ActivateAbilityParams{}); err != nil {
				t.Fatalf("ActivateCatalogAbility: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if q := effectstest.LatestChoiceOfKind(g, game.PendingChoiceChooseCards); q != nil {
				t.Fatalf("Command Beacon asked which commander: %s", q.Reason)
			}
			if offer := effectstest.LatestChoiceOfKind(g, game.PendingChoiceOptionalReplacement); offer != nil {
				if err := g.ResolveOptionalReplacement(offer.ID, me.ID, false); err != nil {
					t.Fatalf("ResolveOptionalReplacement: %v", err)
				}
			}
			if !me.Command.Contains(sig) || me.Hand.Contains(sig) {
				t.Error("Command Beacon moved the signature spell")
			}
			if got := me.Hand.Contains(ob); got != tc.wantInHandOb {
				t.Errorf("Oathbreaker in hand = %v, want %v", got, tc.wantInHandOb)
			}
		})
	}
}

// Commander's Plate: "protection from each color that's not in your
// commander's color identity" reads the Oathbreaker's identity (green),
// so a red signature spell does not lift protection from red.
func TestOath8522CommandersPlateReadsTheOathbreakersIdentity(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	oath8522CommandZone(me)
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.SeedBear(g, me.ID)
	plate := effectstest.SeedEquipment(g, me.ID, "Commander's Plate", effectstest.CommandersPlateOracle)
	effectstest.EquipTo(t, g, me.ID, plate, bear)
	for _, colour := range []string{"white", "blue", "black", "red"} {
		if !effectstest.HasEffectiveKeyword(t, g, bear, "protection from "+colour) {
			t.Errorf("missing protection from %s", colour)
		}
	}
	if effectstest.HasEffectiveKeyword(t, g, bear, "protection from green") {
		t.Error("protection from green, the Oathbreaker's own colour")
	}
}
