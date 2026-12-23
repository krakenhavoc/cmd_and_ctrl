package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// untap_payment_test.go covers Config.IdleUntapPayments (#7425,
// tapaudit18's seed 103300, round 7): Mana Vault's upkeep "you may pay
// {4}. If you do, untap this artifact." asked with the Vault untapped.
// The board is that upkeep's: Coldsteel Heart, Snow-Covered Plains and
// two Snow-Covered Swamps, with Paladin en-Vec, Harmless Assault and
// Orzhov Guildmage in hand.

func manaVaultUpkeep(t *testing.T, tapped bool) aiseat.Input {
	t.Helper()
	const choiceID = "choice-mana-vault"
	vault := rock(cardID(40), 0, "Mana Vault", "{1}", protocol.ManaAbilityView{TapCost: true, Produced: "{C}{C}{C}"})
	vault.Tapped = tapped
	vault.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Pay {4} to untap"}, {Kind: "triggered", Label: "Deal 1 damage"}}
	heart := rock(cardID(41), 0, "Coldsteel Heart", "{2}", protocol.ManaAbilityView{TapCost: true, Produced: "{W}"})
	paladin := creature(cardID(1), 0, "Paladin en-Vec", 2, 2)
	paladin.ManaCost = "{1}{W}{W}"
	guildmage := creature(cardID(3), 0, "Orzhov Guildmage", 2, 2)
	guildmage.ManaCost = "{W/B}{W/B}"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(paladin, spell(cardID(2), 0, "Harmless Assault", "{2}{W}{W}"), guildmage)), newSeat(1), newSeat(2), newSeat(3)},
		withTurn(25, 0, "upkeep"),
		withBattlefield(vault, heart, land(cardID(100), 0), land(cardID(101), 0), land(cardID(102), 0)),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "pay_unless", Chooser: seatID(0).String(),
			Source: cardID(40), Reason: "Mana Vault — pay {4} to untap it?", PayCost: "{4}",
		}))
	yes, no := true, false
	return input(0, v,
		choiceMove(t, 0, choiceID, "pay", map[string]any{"apply": yes}),
		choiceMove(t, 0, choiceID, "decline", map[string]any{"apply": no}))
}

func TestManaVaultUpkeepIsDeclinedWhileTheVaultIsUntapped(t *testing.T) {
	in := manaVaultUpkeep(t, false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "decline" {
		t.Errorf("chose %q (%s): the Vault is untapped, so {4} untaps nothing (#7425)", got, decide(t, heuristic.New(), in).Reason)
	}
	off := heuristic.DefaultConfig()
	off.IdleUntapPayments = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "pay" {
		t.Errorf("IdleUntapPayments off chose %q, want the old payment; the switch is not what declines it", got)
	}
}

// A tapped Vault is answered as before: the switch reads only an
// untapped source.
func TestATappedManaVaultIsAnsweredAsBefore(t *testing.T) {
	in := manaVaultUpkeep(t, true)
	off := heuristic.DefaultConfig()
	off.IdleUntapPayments = false
	want := chose(t, in, decide(t, heuristic.NewWithConfig(off), in))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != want {
		t.Errorf("a tapped Vault chose %q, want %q as with the switch off", got, want)
	}
}

func TestIdleUntapPaymentsIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().IdleUntapPayments {
		t.Error("DefaultConfig: IdleUntapPayments off")
	}
	if heuristic.BaselineConfig().IdleUntapPayments {
		t.Error("BaselineConfig: IdleUntapPayments on")
	}
}
