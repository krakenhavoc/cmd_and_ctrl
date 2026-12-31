package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_closures_8742_library.go — the library and hand combat-damage
// closures of #8742 as Do steps that declare their footprints
// (game/library_rows_footprint.go). Each does what the closure it replaces
// did.

// LookAtTopTakeOneRestOnBottom is LookAtTopThenTakeOneRestOnBottom as a
// step: "look at the top N cards of your library. Put one of them into your
// hand and the rest on the bottom of your library in any order" (Dragonlord
// Ojutai). Its footprint is game.FootprintDigToHand.
type LookAtTopTakeOneRestOnBottom struct {
	N     int
	Label string
}

func (s LookAtTopTakeOneRestOnBottom) Apply(ctx *Context) error {
	return LookAtTopThenTakeOneRestOnBottom(s.N, s.Label)(ctx.Game, ctx.Item)
}

func (s LookAtTopTakeOneRestOnBottom) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDigToHand, N: s.N}, s.N > 0
}

// MaySearchForSubtypeToHand is "you may search your library for a <Subtype>
// card, reveal it, put it into your hand, then shuffle" (Higure, the Still
// Wind). Reason is the prompt's banner. Its footprint is
// game.FootprintMaySearchToHand.
type MaySearchForSubtypeToHand struct {
	Subtype string
	Reason  string
}

func (s MaySearchForSubtypeToHand) Apply(ctx *Context) error {
	return SearchLibrary{
		Player:    ctx.Controller(),
		Predicate: func(c game.Card) bool { return c.HasSubtypeWord(s.Subtype) },
		Dest:      game.ZoneHand,
		Limit:     1,
		Reveal:    true,
		Shuffle:   true,
		Optional:  true,
		Reason:    s.Reason,
	}.Apply(ctx)
}

func (s MaySearchForSubtypeToHand) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintMaySearchToHand}, s.Subtype != ""
}

// DamagedPlayerExilesTopPlayFree is "that player exiles the top N cards of
// their library. Until end of turn, you may play those cards without paying
// their mana costs", where that player is the one the triggering damage was
// dealt to (Fallen Shinobi). Its footprint is
// game.FootprintDamagedPlayerExilesTop.
type DamagedPlayerExilesTopPlayFree struct {
	N int
}

func (s DamagedPlayerExilesTopPlayFree) Apply(ctx *Context) error {
	if ctx.Item == nil || ctx.Item.Trigger == nil {
		return nil
	}
	return ExileTopWithPermission{
		From:    ctx.Item.Trigger.Event.Target,
		GrantTo: ctx.Controller(),
		N:       s.N,
		Free:    true,
	}.Apply(ctx)
}

func (s DamagedPlayerExilesTopPlayFree) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDamagedPlayerExilesTop, N: s.N}, s.N > 0
}

// EachPlayerExilesTopPlayOneForLife is "exile the top card of each player's
// library. Until end of turn, you may play one of those cards. If you cast a
// spell this way, pay life equal to its mana value rather than paying its
// mana cost" (Nashi, Moon Sage's Scion): one permission per card, tied into
// one budget, so playing any of them spends the rest. SourceName, AltCostKey
// and Label are the permission's. Its footprint is
// game.FootprintExileTopEachPlayer.
type EachPlayerExilesTopPlayOneForLife struct {
	SourceName, AltCostKey, Label string
}

func (s EachPlayerExilesTopPlayOneForLife) Apply(ctx *Context) error {
	perm := ExileTopWithPermission{}.Permission()
	perm.CastsLeft = 1
	perm.BudgetGroup = uuid.New()
	perm.Source = ctx.Item.SourceCardID
	perm.SourceName = s.SourceName
	perm.AltCostKey = s.AltCostKey
	perm.LifeEqualToManaValue = true
	perm.Label = s.Label
	step := game.KeyedTail{Ref: ExileTopEachStep, Source: ctx.Source(), N: 1, Permission: &perm, Player: ctx.Controller()}
	return ExileTopEachFrom(ctx.Game, step, ApnapPlayers(ctx.Game), nil)
}

func (s EachPlayerExilesTopPlayOneForLife) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintExileTopEachPlayer, N: 1}, s.AltCostKey != ""
}

// MayDrawThenDiscardUnlessEntered is "you may draw a card. If you do,
// discard a card unless this creature entered this turn" (Moon-Circuit
// Hacker). Question is the prompt's header. "Entered this turn" is read as
// the answer is applied, from the turn's entry tally. Its footprint is
// game.FootprintMayDrawDiscardUnlessEntered.
type MayDrawThenDiscardUnlessEntered struct {
	Question string
}

func (s MayDrawThenDiscardUnlessEntered) Apply(ctx *Context) error {
	return MayChoice{
		Question: s.Question,
		Draws:    1,
		YesLabel: "Draw",
		NoLabel:  "Decline",
		Then:     mayDrawThenDiscardUnlessEnteredAnswer,
	}.Apply(ctx)
}

func (s MayDrawThenDiscardUnlessEntered) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintMayDrawDiscardUnlessEntered}, s.Question != ""
}

// mayDrawThenDiscardUnlessEnteredAnswer is the yes. An on-disk key, named
// for the first card that used it.
var mayDrawThenDiscardUnlessEnteredAnswer = MayYes("confirm/moon-circuit-hacker-draw", func(ctx *Context, _ game.ConfirmAnswer) error {
	if ctx.Game.EnteredThisTurn(ctx.Source()) {
		return ctx.Game.DrawNForEffect(ctx.Controller(), 1)
	}
	return DrawThenDiscard(ctx.Game, ctx.Controller(), ctx.Source(), 1, 1, "")
})

// MaySearchBasicLandTapped is "you may search your library for a basic
// land card, put it onto the battlefield tapped, then shuffle" (Sword of
// the Animist, Bitterthorn, Nissa's Animus, #9891). Reason is the
// prompt's banner. Its footprint is game.FootprintMaySearchBasicLandTapped.
type MaySearchBasicLandTapped struct {
	Reason string
	// Asked marks a row whose "you may" was already asked as the trigger
	// was put on the stack (effects.Optional, ADR 0018: Solemn Simulacrum,
	// #10346), so the search itself doesn't offer to decline it again. A
	// search for a basic land card can still find nothing (CR 701.23b).
	Asked bool
}

func (s MaySearchBasicLandTapped) Apply(ctx *Context) error {
	return SearchLibrary{
		Player:        ctx.Controller(),
		Predicate:     IsBasicLand,
		Dest:          game.ZoneBattlefield,
		Limit:         1,
		TappedOnEntry: true,
		Optional:      !s.Asked,
		Shuffle:       true,
		Reason:        s.Reason,
	}.Apply(ctx)
}

func (s MaySearchBasicLandTapped) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintMaySearchBasicLandTapped}, true
}
