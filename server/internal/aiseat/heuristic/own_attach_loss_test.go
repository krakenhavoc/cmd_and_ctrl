package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_attach_loss_test.go is Config.OwnAttachLossAtCard (#10391): seed
// 19511003, round 3, seq 378 in small. The bot's Martial Impetus is on an
// opponent's Goldvein Hydra, and its Seal of Cleansing is the only other
// thing it can use, with the stack empty in its postcombat main phase.

func impetusOn(host string) protocol.CardView {
	a := protocol.CardView{InstanceID: cardID(2), Name: "Martial Impetus", TypeLine: "Enchantment — Aura", ManaCost: "{2}{W}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		AttachedTo:  &protocol.TargetRefView{Kind: "card", ID: host},
		AbilityRows: []protocol.AbilityRowView{{Kind: "static", Label: "Enchanted creature gets +1/+1 and is goaded."}}}
	return a
}

func TestASealDoesNotDestroyTheBotsAuraOnAnOpponentsCreature(t *testing.T) {
	seal := sealOfCleansing(cardID(1))
	hydra := creature(cardID(3), 1, "Goldvein Hydra", 3, 3)
	aura := impetusOn(hydra.InstanceID)
	in := input(0, newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
		withBattlefield(seal, aura, hydra, land(cardID(4), 0)),
		withTurn(3, 0, "postcombat_main")),
		passMove(0),
		sealMove(t, seal.InstanceID, aura.InstanceID, "Martial Impetus"),
	)
	off := withConfig(func(c *heuristic.Config) { c.OwnAttachLossAtCard = false })
	if got := chose(t, in, decide(t, off, in)); got == "Pass priority" {
		t.Fatalf("with OwnAttachLossAtCard off the heuristic passed too; the test shows nothing")
	}
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Pass priority" {
		t.Errorf("chose %q (%s), want the Seal and the Aura kept", chose(t, in, d), d.Reason)
	}
}

func TestOwnAttachLossAtCardIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().OwnAttachLossAtCard || heuristic.BaselineConfig().OwnAttachLossAtCard {
		t.Error("OwnAttachLossAtCard: want on in DefaultConfig and off in BaselineConfig")
	}
}
