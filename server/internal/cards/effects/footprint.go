package effects

import (
	"fmt"
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint.go — what a triggered row's effect does, as data the
// trigger-order independence check can read (#2884, ADR 0018's #2884
// amendment, game/trigger_independence.go).
//
// The registry reads the same thing source_blind.go reads: a row whose
// Effect is an effects.Do answers a probe with its steps. Each step that
// can say what it touches implements footprinter, and a row's
// game.TriggeredAbility.Footprint is the list of those answers. One step
// that cannot answer, or a row with a "you may", a mode clause
// or a clause built from the trigger, leaves the footprint nil, and the
// row's triggers keep their prompt. A row with a Build fill-in still
// gets the footprint of its declared Effect; the check accepts an item
// it built only when the item carries nothing the footprint does not
// read (game.builtItemIsPlain).
//
// Adding a primitive here needs the argument the amendment makes for
// the ones there: every object and player it touches is the item's
// controller, the item's source or the item's chosen target, its other
// fields are constants, and the game kind it declares says exactly what
// it reads and writes.

// footprinter is a primitive that can declare its step.
type footprinter interface {
	Footprint() (game.FootprintStep, bool)
}

// A negative Amount is "you lose N life" (Bitterblossom's GainLife{-1},
// #7779): ChangePlayerLifeForEffect's loss leg, declared as
// FootprintLoseLife.
func (s GainLife) Footprint() (game.FootprintStep, bool) {
	if s.Amount < 0 {
		return game.FootprintStep{Kind: game.FootprintLoseLife, N: -s.Amount}, s.Player == uuid.Nil
	}
	return game.FootprintStep{Kind: game.FootprintGainLife, N: s.Amount}, s.Player == uuid.Nil && s.Amount > 0
}

func (s DrawCards) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDraw, N: s.N}, s.Player == uuid.Nil && s.N > 0
}

func (s MillCards) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintMill, N: s.N}, s.Player == uuid.Nil && s.N > 0
}

func (s MillEachOpponent) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintMillEachOpponent, N: s.N}, s.N > 0
}

func (s Scry) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintScry, N: s.N}, s.Player == uuid.Nil && s.N > 0 && s.ThenTail.IsZero()
}

func (s Surveil) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintSurveil, N: s.N}, s.Player == uuid.Nil && s.N > 0 && s.ThenTail.IsZero()
}

func (s GetEnergy) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintEnergy, N: s.N}, s.Player == uuid.Nil && s.N > 0
}

func (s CreateToken) Footprint() (game.FootprintStep, bool) {
	return game.FootprintTokenStep(game.FootprintCreateToken, s.N, s.Template), s.Controller == uuid.Nil && s.N > 0
}

func (s GainLifeEqualToSubject) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintGainLife, AmountFromSubject: true}, s.Stat == SubjectToughness || s.Stat == SubjectPower
}

// A tapped token is the same step: entering tapped changes only the new
// token's own state and emits no event of its own, though it is not
// known to enter untapped (TokenUntapped, #8538). Counters or granted
// keywords on the token are not described, so such a spec has no
// footprint.
func (s CreateTokenAdvanced) Footprint() (game.FootprintStep, bool) {
	step := game.FootprintTokenStep(game.FootprintCreateToken, s.N, s.Spec.Template)
	if s.Spec.Tapped {
		step.TokenUntapped, step.TokenTapped = false, true
	}
	return step, s.Controller == uuid.Nil && s.N > 0 && len(s.Spec.Counters) == 0 && len(s.Spec.Keywords) == 0
}

func (s BecomeTheMonarch) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintMonarch}, s.Player == uuid.Nil
}

func (s EachOpponentLosesLife) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintLoseLifeEachOpponent, N: s.N}, s.N > 0
}

func (s CounterOnThis) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCounterOnSource, N: s.N, Counter: s.Kind}, s.N > 0 && s.Kind != ""
}

// A pump of the item's own source (#7817), the step prowess's body
// declares. A negative value is left undescribed: a -N toughness can
// kill the source as state-based actions follow the resolution, and its
// death triggers would land mid-batch, which the step does not emit.
func (s ThisGetsUntilEOT) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintPumpSource, N: s.Power}, s.Power >= 0 && s.Toughness >= 0 && s.Power+s.Toughness > 0
}

func (s DamageEachOpponent) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDamageEachOpponent, N: s.N}, s.N > 0
}

func (s DamageController) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDamageController, N: s.N}, s.N > 0
}

func (s DamageAttackedPlayer) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDamageAttackedPlayer, N: s.N}, s.N > 0
}

func (s DamageThePlayerWhoDrew) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDamageDrawer, N: s.N}, s.N > 0
}

func (s ThePlayerWhoDrewLosesLife) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDrawerLosesLife, N: s.N}, s.N > 0
}

func (s TheDrawStepPlayerDraws) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDrawStepPlayerDraws, N: s.N}, s.N > 0
}

func (s TheLeaverControllerDraws) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintLeaverControllerDraws, N: s.N}, s.N > 0
}

func (s TheLeaverControllerLosesLife) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintLeaverControllerLosesLife, N: s.N}, s.N > 0
}

func (s TheCasterDraws) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCasterDraws, N: s.N}, s.N > 0
}

func (s TheDamagerControllerDraws) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDamagerControllerDraws, N: s.N}, s.N > 0
}

func (s TargetPlayerLosesLife) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintTargetPlayerLosesLife, N: s.N}, s.N > 0
}

func (ExileChosenTarget) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintExileTargets}, true
}

// footprintOfRow is a row's declared footprint, or nil when the row is
// anything the check cannot describe.
//
// A plain CR 603.5 "you may" (Optional: the controller is asked as it
// resolves, and a "No" does nothing) declares the footprint of its
// "yes". The check reads it only when no other item in the batch could
// change what its controller knows when deciding (ADR 0018's amendment
// of 2026-12-24, #7821). So does a "may" another player decides
// (OptionalPrompt.Chooser): the chooser is read off the triggering event
// and stamped on the item as it is built (game.OptionalTrigger.Chooser),
// so it is fixed before the batch exists, and the check reads it there
// (ADR 0018's fifty-sixth amendment, #8298: Fecundity's "that creature's
// controller may draw a card"). A trade, or a "may" asked before the
// stack, is still undescribed.
func FootprintOfRow(t game.TriggeredAbility) []game.FootprintStep {
	if p := t.OptionalPrompt; p != nil && (p.Trade || p.BeforeStack) {
		return nil
	}
	// A TargetsFrom clause that reads only its trigger context is fixed
	// as the trigger is put on the stack, like a printed Targets clause
	// (#8536): the item's chosen targets are what the steps read. One
	// that reads the board is not.
	if t.Modes != nil || t.TargetsFromReadsBoard {
		return nil
	}
	steps, ok := DoStepsOf(t.Effect)
	if !ok || len(steps) == 0 {
		return nil
	}
	out := make([]game.FootprintStep, 0, len(steps))
	for _, s := range steps {
		more, ok := StepFootprints(s)
		if !ok {
			return nil
		}
		for _, step := range more {
			// A step that acts on the chosen target needs a declared
			// target clause to choose it from.
			if stepActsOnTarget(step) && t.Targets == nil && t.TargetsFrom == nil {
				return nil
			}
		}
		out = append(out, more...)
	}
	return out
}

// stepActsOnTarget reports a step that acts on the item's chosen target,
// an energy payment's "if you do" included (#8489).
func stepActsOnTarget(step game.FootprintStep) bool {
	switch step.Kind {
	case game.FootprintExileTargets, game.FootprintDestroyTargets, game.FootprintTargetPlayerLosesLife,
		game.FootprintDamageTargetPlayer, game.FootprintTapTargets, game.FootprintCreateTokenCopyOfTarget,
		game.FootprintSubjectDamagesTarget, game.FootprintSwitchTargetsPT, game.FootprintBasePTTargets,
		game.FootprintReturnToHandTargets, game.FootprintReturnFromGraveyard,
		game.FootprintPumpTargets, game.FootprintUntapTargets, game.FootprintTapOrUntapTargets, game.FootprintAlterTargets,
		game.FootprintGainControlTargets:
		return true
	}
	return game.FootprintTargetsAGraveyardCard(step.Kind) || slices.ContainsFunc(step.Paid, stepActsOnTarget)
}

// multiFootprinter is a primitive whose footprint is several steps: an
// If, which declares its condition's read and then its guarded steps
// (footprint_if.go, #3033).
type multiFootprinter interface {
	footprints() ([]game.FootprintStep, bool)
}

// stepFootprints is one Do step's footprint, or false when it has none.
func StepFootprints(s Applier) ([]game.FootprintStep, bool) {
	switch f := s.(type) {
	case footprinter:
		step, ok := f.Footprint()
		if !ok {
			return nil, false
		}
		return []game.FootprintStep{step}, true
	case multiFootprinter:
		return f.footprints()
	}
	return nil, false
}

// classifyFootprint sets Footprint on every triggered row of a
// definition, overwriting whatever the row carried: like SourceBlind,
// the field is the registry's to set, never a card file's.
func classifyFootprint(d *game.CardDef) {
	if d == nil {
		return
	}
	for i := range d.Triggered {
		d.Triggered[i].Footprint = FootprintOfRow(d.Triggered[i])
		// A declined tax's Treasures (Smothering Tithe, #8736), as the
		// step CreateToken declares for them.
		d.Triggered[i].ManaTaxDecline = nil
		if n := d.Triggered[i].ManaTax.Treasures; n > 0 {
			d.Triggered[i].ManaTaxDecline = []game.FootprintStep{game.FootprintTokenStep(game.FootprintCreateToken, n, TreasureToken())}
		}
		if ms := d.Triggered[i].Modes; ms != nil {
			// The registry's own copy, so the card file's spec is
			// untouched (fileDef works on IdentifyCatalogRows' copy).
			cp := *ms
			cp.Options = append([]game.ModeOption(nil), ms.Options...)
			modeFootprints(d.Triggered[i], &cp)
			d.Triggered[i].Modes = &cp
		}
	}
}

// modeFootprints stamps each bullet of a modal triggered row with its
// footprint (game.ModeOption.Footprint, ADR 0018's forty-sixth amendment,
// #8381), or clears it. A bullet gets one only when the row itself does
// nothing but its bullets (its Effect is an empty Do, and it has no "you
// may" another player decides, no target clause and no built item), the
// bullet is untargeted and written with ModeSteps, and every step
// declares a footprint. Anything else stays undescribed and keeps asking.
func modeFootprints(t game.TriggeredAbility, ms *game.ModeSpec) {
	own, ok := DoStepsOf(t.Effect)
	plain := ok && len(own) == 0 && t.Targets == nil && t.Build == nil && t.TargetsFrom == nil && !t.TargetsFromReadsBoard
	if p := t.OptionalPrompt; p != nil && (p.Chooser != nil || p.Trade || p.BeforeStack) {
		plain = false
	}
	for i := range ms.Options {
		ms.Options[i].Footprint = nil
		o := ms.Options[i]
		if !plain || o.Targets != nil {
			continue
		}
		steps, ok := modeStepsOf(o.Effect)
		if !ok || len(steps) == 0 {
			continue
		}
		ms.Options[i].Footprint = bulletFootprint(steps)
	}
}

// bulletFootprint is an untargeted bullet's steps' footprints, or nil when
// a step has none or acts on a chosen target, which the bullet has none to
// choose from.
func bulletFootprint(steps []Applier) []game.FootprintStep {
	var out []game.FootprintStep
	for _, s := range steps {
		more, ok := StepFootprints(s)
		if !ok {
			return nil
		}
		for _, step := range more {
			if stepActsOnTarget(step) {
				return nil
			}
		}
		out = append(out, more...)
	}
	return out
}

// CounterOnThis is "put N <kind> counters on this permanent" in a
// triggered ability's effect: the item's source, and only while it is
// still on the battlefield. A source that has left gets nothing (there
// is no permanent to put them on), and a source that left and came
// back is a new object that is not "this" (CR 400.7, AddCounter's own
// guard).
// MillEachOpponent is "each opponent mills N cards" (Ruin Crab, Manic
// Scribe, #8159): each opponent's mill in turn, in APNAP order, through
// the keyed mill, so a CR 616 prompt on one library is a restore point
// (MillEachPlayerInTurn, #4266).
type MillEachOpponent struct {
	N int
}

func (s MillEachOpponent) Apply(ctx *Context) error {
	if s.N <= 0 {
		return nil
	}
	return MillEachPlayerInTurn(ctx, ctx.Opponents(), ConstantMill(s.N), game.KeyedTail{})
}

type CounterOnThis struct {
	Kind string
	N    int
}

func (s CounterOnThis) Apply(ctx *Context) error {
	src := ctx.Source()
	if !OnBattlefield(ctx.Game, src) {
		return nil
	}
	return AddCounter{Target: src, Kind: s.Kind, N: s.N}.Apply(ctx)
}

// SubjectStat names the characteristic of a trigger's subject an amount
// is read from.
type SubjectStat string

// SubjectToughness is the subject's toughness, counters and continuous
// effects included.
const SubjectToughness SubjectStat = "toughness"

// SubjectPower is the subject's power, read the same way (Conclave Mentor:
// "gain life equal to its power").
const SubjectPower SubjectStat = "power"

// GainLifeEqualToSubject is "you gain life equal to its toughness" in a
// triggered ability's effect, where "it" is the object the triggering
// event names: the creature that entered, for Wolverine Riders. The
// amount is read as the ability resolves (CR 608.2h), through
// ctx.TriggeringPermanent: the permanent as it is now while that object
// is on the battlefield, so a pump in response counts, and as it last
// existed there once it has left. A zero or negative amount gains
// nothing.
//
// An item a binary from before #3013 queued for one of these rows
// carries the toughness at trigger time in Params.Amount (the old
// Build's fallback); it is used only when the subject has no record at
// all. Such an item is never plain, so its batch keeps the prompt.
type GainLifeEqualToSubject struct {
	Stat SubjectStat
}

func (s GainLifeEqualToSubject) Apply(ctx *Context) error {
	n := 0
	if info, ok := ctx.TriggeringPermanent(); ok {
		switch s.Stat {
		case SubjectToughness:
			n = info.Toughness
		case SubjectPower:
			n = info.Power
		default:
			return fmt.Errorf("GainLifeEqualToSubject: unknown stat %q", s.Stat)
		}
	} else if ctx.Item != nil {
		n = ctx.Item.Params.Amount
	}
	if n <= 0 {
		return nil
	}
	return GainLife{Amount: n}.Apply(ctx)
}

// EachOpponentLosesLife is "each opponent loses N life": the drain's
// first half (follow it with GainLife for "and you gain N life").
// Every opponent still in the game loses the life in seat order, as a
// life change that names the item's source and no damage, so no
// prevention or damage replacement sees it.
type EachOpponentLosesLife struct {
	N int
}

func (s EachOpponentLosesLife) Apply(ctx *Context) error {
	return EachOpponentLosesLifeNow(ctx.Game, ctx.Item, s.N)
}

// DamageEachOpponent is "<this> deals N damage to each opponent": one
// damage event from the item's source to every opponent of its
// controller still in the game.
type DamageEachOpponent struct {
	N int
}

func (s DamageEachOpponent) Apply(ctx *Context) error {
	return DamageToEachOpponent(ctx.Game, ctx.Item, s.N)
}

// DamageController is "<this> deals N damage to you": one damage event
// from the item's source to the item's controller (City of Brass,
// Midnight Reaper). A source that has left the battlefield deals it as it
// last existed there (CR 608.2h), as every effect damage does.
type DamageController struct {
	N int
}

func (s DamageController) Apply(ctx *Context) error {
	if s.N <= 0 {
		return nil
	}
	return ctx.Game.DealDamageToPlayerForEffect(ctx.Source(), ctx.Controller(), s.N)
}

// DamageAttackedPlayer is an attack trigger's "<this> deals N damage to the
// player or planeswalker it's attacking" (Hellrider, Scorch Spitter), or,
// with ToDefendingPlayer, "to defending player" as it resolves (Commander
// Mustard's Soldiers, #7754): one damage event from the item's source to what the triggering
// attack is at, read off the item's Trigger.Event as the ability resolves,
// so a restored item hits the same player. "Defending player" of an attack
// at a planeswalker or battle is read as B17DefendingPlayer reads it. An
// item with no attack event deals nothing.
//
// Its footprint (game.FootprintDamageAttackedPlayer) is read only while
// the attack is at a player: then both shapes damage that player. An
// attack at a permanent keeps the prompt.
type DamageAttackedPlayer struct {
	N                 int
	ToDefendingPlayer bool
}

func (s DamageAttackedPlayer) Apply(ctx *Context) error {
	item := ctx.Item
	if s.N <= 0 || item == nil || item.Trigger == nil || item.Trigger.Event.Kind != game.EventAttack {
		return nil
	}
	target := item.Trigger.Event.Target
	if s.ToDefendingPlayer {
		target = B17DefendingPlayer(ctx.Game, item.Trigger.Event)
		if ctx.Game.PlayerByIDForEffect(target) == nil {
			return nil
		}
	}
	if target == uuid.Nil {
		return nil
	}
	return DealDamage{Source: item.SourceCardID, Target: target, Amount: s.N}.Apply(ctx)
}

// thePlayerWhoDrew is the player whose draw triggered the item: the one
// a Build copied into Params.Player on an item made before #7824 (a
// restored item resolves on the player it named), else the triggering
// draw event's Actor. uuid.Nil when neither names one.
func thePlayerWhoDrew(item *game.StackItem) uuid.UUID {
	if item == nil {
		return uuid.Nil
	}
	if item.Params.Player != uuid.Nil {
		return item.Params.Player
	}
	if item.Trigger == nil || item.Trigger.Event.Kind != game.EventDrawCard {
		return uuid.Nil
	}
	return item.Trigger.Event.Actor
}

// DamageThePlayerWhoDrew is "<this> deals N damage to that player" on a
// "whenever an opponent draws a card" row (Underworld Dreams, Fate
// Unraveler, Nekusar, #7824): the item's source deals N damage to the
// player who drew, if they are still in the game. A source that has left
// deals it as it last existed (CR 608.2h), as every effect damage does.
type DamageThePlayerWhoDrew struct {
	N int
}

func (s DamageThePlayerWhoDrew) Apply(ctx *Context) error {
	drawer := thePlayerWhoDrew(ctx.Item)
	if s.N <= 0 || drawer == uuid.Nil || ctx.Game.PlayerByIDForEffect(drawer) == nil {
		return nil
	}
	return DealDamage{Source: ctx.Item.SourceCardID, Target: drawer, Amount: s.N}.Apply(ctx)
}

// ThePlayerWhoDrewLosesLife is "that player loses N life" on a "whenever
// an opponent draws a card" row (Sheoldred, the Apocalypse, Scrawling
// Crawler, #7824), as a life change that names the item's source and no
// damage.
type ThePlayerWhoDrewLosesLife struct {
	N int
}

func (s ThePlayerWhoDrewLosesLife) Apply(ctx *Context) error {
	drawer := thePlayerWhoDrew(ctx.Item)
	if s.N <= 0 || drawer == uuid.Nil || ctx.Game.PlayerByIDForEffect(drawer) == nil {
		return nil
	}
	return ctx.Game.ChangePlayerLifeForEffect(ctx.Item.SourceCardID, drawer, -s.N)
}

// TheDrawStepPlayerDraws is "that player draws N additional cards" on an
// "at the beginning of each player's draw step" row (Howling Mine, Rites
// of Flourishing, Dictate of Kruphix, #7984): the player whose draw step
// triggered the item, the event's Actor, draws N cards if they are still
// in the game.
type TheDrawStepPlayerDraws struct {
	N int
}

func (s TheDrawStepPlayerDraws) Apply(ctx *Context) error {
	item := ctx.Item
	if s.N <= 0 || item == nil || item.Trigger == nil || item.Trigger.Event.Kind != game.EventBeginDrawStep {
		return nil
	}
	drawer := item.Trigger.Event.Actor
	if drawer == uuid.Nil || ctx.Game.PlayerByIDForEffect(drawer) == nil {
		return nil
	}
	return ctx.Game.DrawNForEffect(drawer, s.N)
}

// TheDamagerControllerDraws is "the controller of those creatures draws
// N cards" on a combat-damage row (Nelly Borca, Impulsive Accuser,
// #8577): the player whose creatures dealt the damage, the triggering
// EventDealDamage's Actor, draws N cards if they are still in the game.
type TheDamagerControllerDraws struct {
	N int
}

func (s TheDamagerControllerDraws) Apply(ctx *Context) error {
	item := ctx.Item
	if s.N <= 0 || item == nil || item.Trigger == nil || item.Trigger.Event.Kind != game.EventDealDamage {
		return nil
	}
	drawer := item.Trigger.Event.Actor
	if drawer == uuid.Nil || ctx.Game.PlayerByIDForEffect(drawer) == nil {
		return nil
	}
	return ctx.Game.DrawNForEffect(drawer, s.N)
}

// TheCasterDraws is "that player draws N cards" on a "whenever a player
// casts" row (Coal Hill School, #8089): the player who cast the spell,
// the triggering EventCast's Actor, draws N cards if they are still in
// the game.
type TheCasterDraws struct {
	N int
}

func (s TheCasterDraws) Apply(ctx *Context) error {
	item := ctx.Item
	if s.N <= 0 || item == nil || item.Trigger == nil || item.Trigger.Event.Kind != game.EventCast {
		return nil
	}
	caster := item.Trigger.Event.Actor
	if caster == uuid.Nil || ctx.Game.PlayerByIDForEffect(caster) == nil {
		return nil
	}
	return ctx.Game.DrawNForEffect(caster, s.N)
}

// TheLeaverControllerDraws is "its controller draws N cards" on a
// "whenever a creature leaves the battlefield" row (Takenuma, #8089): the
// player who controlled the permanent as it last existed on the
// battlefield (CR 603.10a), the triggering EventLTB's stamp, draws N if
// they are still in the game. An exit logged with no stamp falls back to
// the card's controller as it sits now, as LeftUnderControlOf does; the
// check reads only a stamped one.
type TheLeaverControllerDraws struct {
	N int
}

func (s TheLeaverControllerDraws) Apply(ctx *Context) error {
	item := ctx.Item
	if s.N <= 0 || item == nil || item.Trigger == nil || item.Trigger.Event.Kind != game.EventLTB {
		return nil
	}
	ev := item.Trigger.Event
	drawer, known := ev.LeftUnderControlOf()
	if !known {
		c, ok := ctx.Game.LookupCardForEffect(ev.CardID)
		if !ok {
			return nil
		}
		drawer = c.Controller
	}
	if drawer == uuid.Nil || ctx.Game.PlayerByIDForEffect(drawer) == nil {
		return nil
	}
	return ctx.Game.DrawNForEffect(drawer, s.N)
}

// TheUpkeepPlayerLosesLife is "they lose N life" on an "at the beginning
// of each opponent's upkeep" row (Persistent Constrictor, #8536): the
// player whose upkeep triggered the item, the event's Actor, loses N life
// if they are still in the game, as a life change that names the item's
// source and no damage.
type TheUpkeepPlayerLosesLife struct {
	N int
}

func (s TheUpkeepPlayerLosesLife) Apply(ctx *Context) error {
	item := ctx.Item
	if s.N <= 0 || item == nil || item.Trigger == nil || item.Trigger.Event.Kind != game.EventBeginUpkeep {
		return nil
	}
	player := item.Trigger.Event.Actor
	if player == uuid.Nil || ctx.Game.PlayerByIDForEffect(player) == nil {
		return nil
	}
	return ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), player, -s.N)
}

func (s TheUpkeepPlayerLosesLife) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintUpkeepPlayerLosesLife, N: s.N}, s.N > 0
}

// TheLeaverControllerLosesLife is "that player loses N life" or "its
// controller loses N life" on a "whenever a creature an opponent
// controls dies" row (Massacre Wurm, Archfiend of the Dross, #8295): the
// player who controlled the creature as it last existed on the
// battlefield (CR 603.10a), the triggering EventLTB's stamp, loses N
// life if they are still in the game, as a life change that names the
// item's source and no damage. An exit logged with no stamp falls back
// to the card's controller as it sits now, as LeftUnderControlOf does;
// the check reads only a stamped one.
type TheLeaverControllerLosesLife struct {
	N int
}

func (s TheLeaverControllerLosesLife) Apply(ctx *Context) error {
	item := ctx.Item
	if s.N <= 0 || item == nil || item.Trigger == nil || item.Trigger.Event.Kind != game.EventLTB {
		return nil
	}
	ev := item.Trigger.Event
	loser, known := ev.LeftUnderControlOf()
	if !known {
		c, ok := ctx.Game.LookupCardForEffect(ev.CardID)
		if !ok {
			return nil
		}
		loser = c.Controller
	}
	if loser == uuid.Nil || ctx.Game.PlayerByIDForEffect(loser) == nil {
		return nil
	}
	return ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), loser, -s.N)
}

// TargetPlayerLosesLife is "target player loses N life": the first player
// among the item's targets that is still legal as it resolves (CR
// 608.2b), as a life change that names the item's source and no damage.
// The drain is Do(TargetPlayerLosesLife{N: 1}, GainLife{Amount: 1})
// (Blood Artist, Falkenrath Noble).
type TargetPlayerLosesLife struct {
	N int
}

func (s TargetPlayerLosesLife) Apply(ctx *Context) error {
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetPlayer {
			continue
		}
		return ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), t.ID, -s.N)
	}
	return nil
}

// ExileChosenTarget is "exile [the] target <whatever>": the first card
// among the item's targets that is still legal as it resolves (CR
// 608.2b), or nothing.
type ExileChosenTarget struct{}

func (ExileChosenTarget) Apply(ctx *Context) error {
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		return ExileTarget{Target: t.ID}.Apply(ctx)
	}
	return nil
}

// "Add one mana of any color" in a triggered ability that uses the stack
// (Lotus Cobra's landfall, CR 605.1b, #8463): mana for its controller's
// pool, declared as game.FootprintAddMana. Only the plain printed form:
// no other player, no count form, no spend restriction and no rider
// (a rider is a spend trigger the step does not describe). ManaPick is
// set when a slot offers more than one colour, picked as the item
// resolves.
func (s AddMana) Footprint() (game.FootprintStep, bool) {
	if s.Player != uuid.Nil || len(s.Amount.Options) > 0 || len(s.Restrictions) > 0 || len(s.Riders) > 0 || s.Produced == "" {
		return game.FootprintStep{}, false
	}
	slots, err := game.ParseProducedMana(s.Produced)
	if err != nil || len(slots) == 0 {
		return game.FootprintStep{}, false
	}
	step := game.FootprintStep{Kind: game.FootprintAddMana}
	for _, slot := range slots {
		if slot.Distinct > 0 || len(slot.Amounts) > 0 || len(slot.Options) == 0 {
			return game.FootprintStep{}, false
		}
		step.N++
		step.ManaPick = step.ManaPick || len(slot.Options) > 1
	}
	return step, true
}
