package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d067_helpers.go — GAP5 batch d067 (Darksteel, #5605).

// OldD067IsAKaldraName is a name Shield of Kaldra gives indestructible to:
// Sword, Shield and Helm of Kaldra.
func OldD067IsAKaldraName(name string) bool {
	switch name {
	case "Sword of Kaldra", "Shield of Kaldra", "Helm of Kaldra":
		return true
	}
	return false
}

// OldD067ReturnToHandAtEndOfCombat is "return it to its owner's hand at end of
// combat" for a creature that attacked or blocked: a delayed trigger at this
// combat's end of combat step (CR 511.2, 603.7) naming this object, which returns
// it only if it is still that object and on the battlefield (CR 400.7).
func OldD067ReturnToHandAtEndOfCombat(label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		if !OnBattlefield(g, item.SourceCardID) || SourceIsNewObject(g, item) {
			return nil
		}
		return ScheduleDelayedTrigger{
			At:     game.StepEndCombat,
			Label:  label,
			Body:   ReturnObjectToHandBody,
			Params: game.EffectParams{Object: game.ObjectRef{ID: item.SourceCardID, Epoch: g.ObjectEpochForEffect(item.SourceCardID)}},
		}.Apply(NewContext(g, item))
	}
}

// OldD067SpellbinderImprint asks for an instant card in the controller's hand and
// exiles it linked to this object (CR 607.2a), through Elite Arcanist's pick.
func OldD067SpellbinderImprint(g *game.Game, item *game.StackItem) error {
	if _, ok := g.SourceObjectForEffect(item); !ok {
		return nil
	}
	p := g.PlayerByIDForEffect(item.Controller)
	if p == nil || p.Hand == nil {
		return nil
	}
	var candidates []uuid.UUID
	for _, c := range p.Hand.Cards {
		if c.IsInstant() {
			candidates = append(candidates, c.InstanceID)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Spellbinder — you may exile an instant card from your hand",
		Cards:    candidates,
		Min:      0,
		Max:      1,
		ThenKey:  s82OldB400ArcanistImprintPick,
		LiveZone: game.ZoneHand,
		Asked:    game.NewAskedItem(item),
	})
	return nil
}
