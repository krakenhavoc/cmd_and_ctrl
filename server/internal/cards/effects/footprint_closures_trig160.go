package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// footprint_closures_trig160.go — closures left asking by trig158's
// trigger-order audit (#10099), as Do steps that declare their footprints.
// Each does what the closure it replaces did.

// ReturnTargetWithACounter is "return target creature card from your
// graveyard to the battlefield with a <Counter> counter on it" (Mirko,
// Obsessive Theorist's finality counter): the item's first target, if it
// is still a legal target in a graveyard, enters under the item's
// controller's control with one counter of that kind. The target is
// chosen from the controller's own graveyard, so that player is its owner.
//
// Its footprint is game.FootprintReturnFromGraveyard with the counter,
// which refuses a card that does anything as it enters.
type ReturnTargetWithACounter struct {
	Counter string
}

func (s ReturnTargetWithACounter) Apply(ctx *Context) error {
	legal := ctx.LegalTargets()
	if len(legal) == 0 {
		return nil
	}
	id := legal[0].ID
	if z := ctx.Game.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	return ctx.Game.ReturnFromGraveyardWithCountersKeyedForEffect(id, ctx.Item.Controller, false,
		map[string]int{s.Counter: 1}, game.KeyedTail{})
}

func (s ReturnTargetWithACounter) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintReturnFromGraveyard, Counter: s.Counter}, s.Counter != ""
}

// TappedAttackingTokensExiledAtEndOfCombat is an attack trigger's "create N
// <token>s that are tapped and attacking. Exile them at end of combat"
// (Kari Zev, Skyship Raider's Ragavan): the tokens enter tapped and
// attacking what their controller chooses (CR 508.4), what the triggering
// creature attacked offered first (CreateTokensAttackingYourChoice), and
// Exile, the card's registered tail (AttackingTokensThen), schedules the
// delayed trigger that exiles exactly the tokens that landed at the
// beginning of this combat's end of combat step. Exile must do that and
// nothing else: the footprint says so.
//
// Its footprint is a game.FootprintCreateToken with TokenAttackPick, and a
// game.FootprintScheduleForObject for the delayed exile, which is ordered
// on its own when it triggers.
type TappedAttackingTokensExiledAtEndOfCombat struct {
	Template game.Card
	N        int
	// Label names the card in the questions.
	Label string
	Exile game.TailRef
}

func (s TappedAttackingTokensExiledAtEndOfCombat) Apply(ctx *Context) error {
	return CreateTokensAttackingYourChoice{
		Controller: ctx.Item.Controller,
		Template:   s.Template,
		N:          s.N,
		Tapped:     true,
		Prefer:     TriggerAttackTarget(ctx.Item),
		Label:      s.Label,
		Tail:       game.KeyedTail{Ref: s.Exile},
	}.Apply(ctx)
}

func (s TappedAttackingTokensExiledAtEndOfCombat) footprints() ([]game.FootprintStep, bool) {
	if s.N <= 0 || s.Exile == (game.TailRef{}) {
		return nil, false
	}
	tmpl := s.Template
	tmpl.Tapped = true
	step := game.FootprintTokenStep(game.FootprintCreateToken, s.N, tmpl)
	step.TokenAttackPick = true
	return []game.FootprintStep{step, {Kind: game.FootprintScheduleForObject}}, true
}

// MayRemoveAPlusOneCounterToSearchBasicLand is "you may remove a +1/+1
// counter from it. If you do, search your library for a basic land card,
// put it onto the battlefield tapped, then shuffle" (Purestrain
// Genestealer's Vanguard Species). The counter is removed on the yes, as the
// cost of "if you do"; a source that has lost its counters, or left the
// battlefield (CR 400.7), is not offered the choice and does nothing.
//
// Its footprint is game.FootprintRemoveCounterFromSource of one +1/+1
// counter, then game.FootprintMaySearchBasicLandTapped, both as if the yes
// is given.
type MayRemoveAPlusOneCounterToSearchBasicLand struct{}

// plusOneCounterOnThis reports whether "it" still has a +1/+1 counter to
// remove: one that left and came back is another object (CR 400.7).
func plusOneCounterOnThis(ctx *Context) bool {
	id := ctx.Source()
	c, ok := ctx.Game.LookupCardForEffect(id)
	return ok && !ctx.IsNewSourceObject(id) && OnBattlefield(ctx.Game, id) && c.Counters[game.CounterPlusOne] > 0
}

func (MayRemoveAPlusOneCounterToSearchBasicLand) Apply(ctx *Context) error {
	if !plusOneCounterOnThis(ctx) {
		return nil
	}
	return MayChoice{
		Question: "Purestrain Genestealer — remove a +1/+1 counter to search for a basic land?",
		YesLabel: "Remove a counter",
		NoLabel:  "Do not",
		Then:     mayRemoveAPlusOneCounterToSearchBasicLandAnswer,
	}.Apply(ctx)
}

func (MayRemoveAPlusOneCounterToSearchBasicLand) footprints() ([]game.FootprintStep, bool) {
	return []game.FootprintStep{
		{Kind: game.FootprintRemoveCounterFromSource, Counter: game.CounterPlusOne, N: 1},
		{Kind: game.FootprintMaySearchBasicLandTapped},
	}, true
}

// mayRemoveAPlusOneCounterToSearchBasicLandAnswer is the yes. An on-disk key,
// named for the card that used it first.
var mayRemoveAPlusOneCounterToSearchBasicLandAnswer = MayYes("confirm/purestrain-genestealer-remove-counter", func(ctx *Context, _ game.ConfirmAnswer) error {
	id := ctx.Source()
	if !plusOneCounterOnThis(ctx) {
		return nil
	}
	if err := ctx.Game.AddCounterForEffect(id, game.CounterPlusOne, -1); err != nil {
		return err
	}
	return SearchLibrary{
		Player:        ctx.Controller(),
		Predicate:     IsBasicLand,
		Dest:          game.ZoneBattlefield,
		Limit:         1,
		Shuffle:       true,
		TappedOnEntry: true,
		Source:        id,
		Reason:        "Purestrain Genestealer — search for a basic land card",
	}.Apply(ctx)
})
