package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// freed_exiles_internal_test.go is Config.ChargeFreedExiles's price (#9468);
// its board is aiseat/edict_frees_exile_bot_test.go.
func TestFreedExilesPrice(t *testing.T) {
	me, foe := uuid.New(), uuid.New()
	const holder, held = "11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"
	price := func(owner uuid.UUID, rec protocol.DelayedTriggerView, on, exiled bool) float64 {
		v := protocol.GameView{Seats: []protocol.PlayerView{{ID: me.String(), Life: 40}, {ID: foe.String(), Life: 40}}}
		v.Battlefield.Cards = []protocol.CardView{{InstanceID: holder, Name: "Bronzebeak Foragers", TypeLine: "Creature — Dinosaur",
			Power: 3, Toughness: 4, Owner: me.String(), Controller: me.String()}}
		if exiled {
			v.Exile.Cards = []protocol.CardView{{InstanceID: held, Name: "Florian, Voldaren Scion", TypeLine: "Legendary Creature — Vampire Noble",
				ManaCost: "{1}{B}{R}", Power: 3, Toughness: 3, Owner: owner.String()}}
		}
		v.DelayedTriggers = []protocol.DelayedTriggerView{rec}
		p := NewWithConfig(DefaultConfig())
		p.cfg.ChargeFreedExiles = on
		st := p.newState(aiseat.Input{View: v, Seat: me})
		freed := st.freedExiles(p.cfg, st.bf[holder])
		if combat := st.ownHeldValue(p.cfg, st.bf[holder]); combat != freed {
			t.Errorf("its death in combat adds %.2f, want the same %.2f", combat, freed)
		}
		return freed
	}
	returns := protocol.DelayedTriggerView{Source: holder, Cards: []string{held}, Label: "Bronzebeak Foragers — returns when it leaves the battlefield"}
	labelled := func(l string) protocol.DelayedTriggerView {
		r := returns
		r.Label = l
		return r
	}
	endStep := returns
	endStep.At = "end"
	other := returns
	other.Source = held

	field := price(foe, returns, true, true)
	if field < 3 {
		t.Errorf("a 3/3 held in exile adds %.2f, want at least its power", field)
	}
	if hand := price(foe, labelled("Brain Maggot — returns to its owner's hand"), true, true); hand <= 0 || hand >= field {
		t.Errorf("a card that goes back to hand adds %.2f, want above 0 and under the battlefield's %.2f", hand, field)
	}
	for name, got := range map[string]float64{
		"the bot's own card":            price(me, returns, true, true),
		"a token that is gone for good": price(foe, returns, true, false),
		"a card bound for a graveyard":  price(foe, labelled("Idol — put into its owner's graveyard"), true, true),
		"a return at the end step":      price(foe, endStep, true, true),
		"another permanent's return":    price(foe, other, true, true),
		"switch off":                    price(foe, returns, false, true),
	} {
		if got != 0 {
			t.Errorf("%s adds %.2f, want 0", name, got)
		}
	}
}
