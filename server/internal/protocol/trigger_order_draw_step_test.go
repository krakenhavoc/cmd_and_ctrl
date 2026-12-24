package protocol

import "testing"

// #7717: a card in each player's draw step is drawn by the player whose
// step it is, so the declared draw is not the trigger controller's.
func TestEachDrawStepDrawIsNotItsControllers(t *testing.T) {
	item := &StackItemView{Label: "Howling Mine"}
	if got := TriggerTraitsOf(item, &PurposeView{Fires: "each_draw_step", Draws: 1}); got.Draws {
		t.Errorf("each_draw_step: traits = %+v, want no draw for its controller", got)
	}
	if got := TriggerTraitsOf(item, &PurposeView{Fires: "your_upkeep", Draws: 1}); !got.Draws {
		t.Errorf("your_upkeep: traits = %+v, want a draw for its controller", got)
	}
}
