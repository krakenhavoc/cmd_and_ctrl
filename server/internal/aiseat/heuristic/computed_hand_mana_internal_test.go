package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// computed_hand_mana_internal_test.go is judged84's
// Config.LandDropReadsComputedMana (judged-fc548a60-744-s2, seed 8484304,
// round 5): five lands out, Omo's everything counters had made Command
// Tower and an Island an Urza's Tower and an Urza's Power-Plant, and the
// hand held Urza's Mine, a Forest and Benthic Anomaly {6}{U}. The server
// stamps the hand Mine's produces_now ("{C}{C}"); read as its produced,
// the Mine is the drop that pays for the Anomaly this turn, and the
// Forest is not. Off, the Mine's computed row reads as one mana, like the
// Forest, and neither unlocks anything.
func TestAHandTronPieceUnlocksWhatItsComputedManaPays(t *testing.T) {
	me := uuid.New()
	var bf []protocol.CardView
	for range 5 {
		bf = append(bf, planLand("{U}"))
	}
	v := planSeatView(me, bf)
	mine := protocol.CardView{
		InstanceID: uuid.NewString(), Name: "Urza's Mine", TypeLine: "Land — Urza's Mine",
		Purpose: &protocol.PurposeView{LandEntry: "untapped"},
		ManaAbilities: []protocol.ManaAbilityView{{
			TapCost:     true,
			Label:       "Add {C}, or {C}{C} with an Urza's Power-Plant and an Urza's Tower",
			ProducesNow: "{C}{C}",
		}},
	}
	forest := protocol.CardView{
		InstanceID: uuid.NewString(), Name: "Forest", TypeLine: "Basic Land — Forest",
		ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, Produced: "{G}"}},
	}
	anomaly := protocol.CardView{
		InstanceID: uuid.NewString(), Name: "Benthic Anomaly", TypeLine: "Creature — Eldrazi Serpent", ManaCost: "{6}{U}",
	}
	v.Seats[0].Hand = protocol.ZoneView{Kind: "hand", Count: 3, Cards: []protocol.CardView{mine, forest, anomaly}}
	unlocks := func(cfg Config, card protocol.CardView) bool {
		p := NewWithConfig(cfg)
		st := p.newState(aiseat.Input{Seat: me, View: v})
		for i := range st.seat.Hand.Cards {
			if st.seat.Hand.Cards[i].InstanceID == card.InstanceID {
				return p.landUnlocksSpell(st, &st.seat.Hand.Cards[i])
			}
		}
		t.Fatalf("%s not in the state's hand", card.Name)
		return false
	}
	on := DefaultConfig()
	if !unlocks(on, mine) {
		t.Errorf("switch on: the hand Mine's {C}{C} does not unlock Benthic Anomaly")
	}
	if unlocks(on, forest) {
		t.Errorf("switch on: the Forest unlocks Benthic Anomaly with six mana")
	}
	off := DefaultConfig()
	off.LandDropReadsComputedMana = false
	if unlocks(off, mine) {
		t.Errorf("switch off: the hand Mine unlocks Benthic Anomaly, but its row should read as one mana")
	}
	if got := v.Seats[0].Hand.Cards[0].ManaAbilities[0].Produced; got != "" {
		t.Errorf("the policy wrote produced %q into the caller's hand", got)
	}
}
