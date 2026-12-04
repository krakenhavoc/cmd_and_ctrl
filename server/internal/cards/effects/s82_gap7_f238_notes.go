package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f238_notes.go — the Note artifact tokens of Huatli, Inventor's
// Inspiration and Saheeli, Poet's Muse (Mystery Booster playtest, S82 GAP7
// batch f238, #6479), and the two loyalty abilities that sacrifice one. The
// slugs and keys are on-disk identities: never renamed, never reused.
//
// Each Note carries its own leaves-the-battlefield trigger (ADR 0083, the
// Munitions shape): "When this token leaves the battlefield, put two
// loyalty counters on a Huatli (Saheeli) planeswalker you control." Not a
// target: the token's controller chooses one such planeswalker as the
// trigger resolves, and with none there is nothing to do.

// F238HuatliNote is Huatli's green Note for CreateToken.
func F238HuatliNote() game.Card { return TokenFromCatalog(PrintedF238HuatliNote) }

// F238SaheeliNote is Saheeli's blue Note for CreateToken.
func F238SaheeliNote() game.Card { return TokenFromCatalog(PrintedF238SaheeliNote) }

// PrintedF238HuatliNote is Huatli's Note as the card describes it.
func PrintedF238HuatliNote() TokenTemplate {
	return f238Note("note-saheeli-loyalty", "G", "Saheeli")
}

// PrintedF238SaheeliNote is Saheeli's Note as the card describes it.
func PrintedF238SaheeliNote() TokenTemplate {
	return f238Note("note-huatli-loyalty", "U", "Huatli")
}

func f238Note(slug, color, walker string) TokenTemplate {
	text := "When this token leaves the battlefield, put two loyalty counters on a " + walker + " planeswalker you control."
	return TokenTemplate{
		Slug: slug,
		Card: game.Card{Name: "Note", TypeLine: "Token Artifact — Note", Colors: []string{color}},
		Triggered: []game.TriggeredAbility{
			WhenThisLeaves("Note — put two loyalty counters on a "+walker+" planeswalker you control",
				func(g *game.Game, item *game.StackItem) error { return f238NoteLoyalty(g, item, walker) }),
		},
		Text: text,
	}
}

// f238NoteLoyalty puts two loyalty counters on one `walker` planeswalker
// the trigger's controller controls, asking which when there are several.
func f238NoteLoyalty(g *game.Game, item *game.StackItem, walker string) error {
	var walkers []uuid.UUID
	for _, c := range SubtypePermanentsYouControl(g, item.Controller, walker) {
		if c.IsPlaneswalker() {
			walkers = append(walkers, c.InstanceID)
		}
	}
	switch len(walkers) {
	case 0:
		return nil
	case 1:
		return NothingIfGone(g.AddCounterByForEffect(item.Controller, walkers[0], game.CounterLoyalty, 2))
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Note — put two loyalty counters on which " + walker + " planeswalker you control?",
		Cards:    walkers,
		Min:      1,
		Max:      1,
		LiveZone: game.ZoneBattlefield,
		ThenKey:  f238NoteLoyaltyPicked,
	})
	return nil
}

// f238NoteLoyaltyPicked puts the two counters on the chosen planeswalker.
var f238NoteLoyaltyPicked = game.RegisterChooseCardsThen("choose-cards/f238-note-loyalty", func(g *game.Game, r game.CardsChosen) error {
	for _, id := range r.Picked {
		if err := NothingIfGone(g.AddCounterByForEffect(r.Chooser, id, game.CounterLoyalty, 2)); err != nil {
			return err
		}
	}
	return nil
})

// F238SacrificeANoteThen is "Sacrifice a Note. If you do, <then>": the
// controller sacrifices one Note they control as the ability resolves
// (choosing which when there are several), and `then` runs only if one was
// sacrificed.
func F238SacrificeANoteThen(ctx *Context, label string, then game.PromptRunThen) error {
	return ctx.SacrificeThen(ctx.Controller(), SacrificeSpec("a Note", HasSubtype("Note")), label, 1, then)
}

// F238HuatliLandTail is Huatli's "If you do, search your library for a
// basic land card, put it onto the battlefield tapped, then shuffle."
var F238HuatliLandTail = RunThen("prompt-run/f238-huatli-note-land", func(ctx *Context, r game.RunDone) error {
	if r.Sacrifices().Count() == 0 {
		return nil
	}
	return SearchLibrary{
		Player:        ctx.Controller(),
		Predicate:     IsBasicLand,
		Dest:          game.ZoneBattlefield,
		Limit:         1,
		TappedOnEntry: true,
		Shuffle:       true,
		Reason:        "Huatli, Inventor's Inspiration — search your library for a basic land card",
	}.Apply(ctx)
})

// F238SaheeliDrawTail is Saheeli's "If you do, draw two cards."
var F238SaheeliDrawTail = RunThen("prompt-run/f238-saheeli-note-draw", func(ctx *Context, r game.RunDone) error {
	if r.Sacrifices().Count() == 0 {
		return nil
	}
	return DrawCards{N: 2}.Apply(ctx)
})

// F238CopyEachTokenYouControl is "For each token you control, create a
// token that's a copy of that permanent." (Huatli's −7), the copies made
// together (Second Harvest's shape).
func F238CopyEachTokenYouControl(g *game.Game, item *game.StackItem) error {
	var ids []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == item.Controller && c.IsToken() {
			ids = append(ids, c.InstanceID)
		}
	}
	return CreateTokenCopiesTogether{Controller: item.Controller, Copies: ids}.Apply(NewContext(g, item))
}
