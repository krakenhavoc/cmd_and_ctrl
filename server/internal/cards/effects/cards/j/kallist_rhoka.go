package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kallist Rhoka — {3}{U}{B} Legendary Creature — Human Wizard, 2/2 (Unknown
// Event playtest):
//
//	"Prowess, deathtouch
//	 When you cast Kallist Rhoka, you may choose a creature or planeswalker
//	 on the battlefield. Kallist Rhoka becomes a copy of that creature or
//	 planeswalker, and that creature or planeswalker becomes a copy of
//	 Kallist Rhoka."
//
// Seam S11-02 (ADR 0238). The cast trigger resolves above the spell. As it
// resolves its controller may choose a creature or planeswalker (a choice,
// not a target). Both copiable values are read first (CR 707.2), so the
// exchange is simultaneous: the spell becomes a copy of the permanent where
// it is on the stack (game.SpellBecomesCopyForEffect) and enters as that
// copy (CR 400.7a); the permanent becomes an indefinite copy of Kallist
// Rhoka. If the spell has left the stack, its last-known values are used
// (CR 608.2h) and only the permanent changes.
//
// No simplifications.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ff7f4b1c-792f-483d-881c-eabc2cba9408",
		Name:            "Kallist Rhoka",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"prowess", "deathtouch"},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouCastThisSpell("Kallist Rhoka — you may choose a creature or planeswalker on the battlefield to exchange copies with", kallistRhokaChoose),
		},
	})
}

func kallistRhokaChoose(g *game.Game, item *game.StackItem) error {
	var ids []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.IsCreature() || c.IsPlaneswalker() {
			ids = append(ids, c.InstanceID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Kallist Rhoka — you may choose a creature or planeswalker; Kallist Rhoka and it each become a copy of the other",
		Cards:    ids,
		Min:      0,
		Max:      1,
		LiveZone: game.ZoneBattlefield,
		AnyOwner: true,
		ThenKey:  kallistRhokaExchange,
	})
	return nil
}

// kallistRhokaExchange is the chosen permanent's exchange with the Kallist
// Rhoka spell, the prompt's source. An on-disk key: never renamed, never
// reused.
var kallistRhokaExchange = game.RegisterChooseCardsThen("choose-cards/kallist-rhoka-exchange", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	spell, other := r.Source, r.Picked[0]
	perm, ok := g.LookupCardForEffect(other)
	if z := g.FindCardZoneForEffect(other); !ok || z == nil || z.Kind != game.ZoneBattlefield {
		return nil
	}
	kallist, okK := g.CopiableValuesOfSpellForEffect(spell)
	theirs, okT := g.CopiableValuesForEffect(other)
	if !okT {
		return nil
	}
	g.SpellBecomesCopyForEffect(spell, theirs, perm)
	if okK {
		g.BecomeCopyForEffect(spell, spell, []uuid.UUID{other}, kallist, game.IndefiniteDuration(), "Kallist Rhoka")
	}
	return nil
})
