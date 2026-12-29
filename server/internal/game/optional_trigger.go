package game

import "github.com/google/uuid"

// optional_trigger.go — an optional triggered ability's "you may" is
// asked as it resolves (CR 603.5, #2494, ADR 0197).
//
// # The rule
//
// CR 603.5: an optional triggered ability goes on the stack whether or
// not its controller means to take the option, and "the choice is made
// when the ability resolves". Its modes and targets are still chosen as
// it is put on the stack (CR 603.3c, 603.3d), so a "may" whose target
// clause has nothing to point at is removed then, with no question.
//
// Before #2494 the engine asked the question as the ability triggered
// and a "No" dropped it before the stack. The player decided with less
// than the rules give them, and nobody could respond to the trigger
// before the decision. The harvest now builds the item like any other
// and stamps it Optional (stampOptionalTriggerLocked); the
// resolution asks (askOptionalTriggerLocked) and a "Yes" runs the rest
// (answerOptionalTriggerLocked).
//
// # The one "may" that stays early
//
// Miracle's "you may reveal this card as you draw it" (CR 702.94a) is a
// choice the rules make before anything triggers: the reveal is what
// makes the trigger. TriggerOptionalPrompt.BeforeStack keeps it on the
// harvest-time prompt (queueTriggerPromptLocked).
//
// # Activated abilities (ADR 0197 §10, #2731)
//
// An activated ability whose whole effect is "you may …" (Arni
// Brokenbrow's boast) is the same question at the same moment: CR 608.2d
// makes the choice as the ability resolves. Its row declares the
// question (ActivatedAbilityShape.MayQuestion), the activation stamps
// the item (stampOptionalActivated), and from there it is this file's
// path unchanged: the same prompt, the same standing answers under the
// row's own key, the same parked tail. Only an activated row can say
// when "yes" would not help (CatalogActivatedMayHelps → NoGain).
//
// # The prompt is part of the resolution
//
// The question is an ordinary trigger_prompt queued while the item
// resolves, so QueueChoiceForEffect stamps it midResolution: SBAs and
// the trigger drain wait for the answer (resolution_pause.go), and the
// item's log line and stack entry wait with it (resolution_tail.go,
// which parks the item). The prompt names the item by ID
// (PendingChoice.OptionalItem) and finds it on the parked tail, so the
// prompt is plain data: Clone and the snapshot carry it, and a restore
// into the open question still finishes the resolution.

// OptionalTrigger is the CR 603.5 "you may" an optional triggered
// ability carries on the stack: who is asked, and how. Plain data,
// stamped as the item is built and read when it resolves. An activated
// ability whose whole effect is a "you may" carries the same (ADR 0197
// §10); the name is the trigger's because it came first, and it is an
// on-disk identity.
type OptionalTrigger struct {
	// Question is the prompt's header (TriggerOptionalPrompt.Question).
	Question string `json:"question,omitempty"`
	// Chooser is the player asked when it is not the item's controller
	// (TriggerOptionalPrompt.Chooser: Edric's "that player may draw").
	// Nil means the controller, read as the item resolves.
	Chooser uuid.UUID `json:"chooser,omitempty"`
	// AnswerKey, AnswerCard and AnswerPrompt are the ADR 0127 standing
	// answer's key and its two labels (triggerPromptKey). Empty when
	// the prompt takes no standing answer.
	AnswerKey    string `json:"answerKey,omitempty"`
	AnswerCard   string `json:"answerCard,omitempty"`
	AnswerPrompt string `json:"answerPrompt,omitempty"`
	// TradeFor is the object a "yes" would trade the source for
	// (TriggerOptionalPrompt.Trade, ADR 0104: Perplexing Chimera's
	// spell), or nil.
	TradeFor uuid.UUID `json:"tradeFor,omitempty"`
	// Subject is the object the question is about, the built item's
	// Params.Object, or the triggering event's card when Build named
	// none (TriggerOptionalPrompt.ShowSubject, #4877: the card Lazav
	// would copy), or nil.
	Subject uuid.UUID `json:"subject,omitempty"`
}

// cloneOptionalTrigger copies o for Clone and the snapshot.
func cloneOptionalTrigger(o *OptionalTrigger) *OptionalTrigger {
	if o == nil {
		return nil
	}
	out := *o
	return &out
}

// stampOptionalTriggerLocked marks a freshly built item as an optional
// trigger when its row declares a CR 603.5 "you may" asked at
// resolution. Caller must hold g.mu.
func (g *Game) stampOptionalTriggerLocked(item *StackItem, t TriggeredAbility, ev Event, source Card) {
	p := t.OptionalPrompt
	if item == nil || p == nil || p.BeforeStack {
		return
	}
	o := &OptionalTrigger{Question: p.Question}
	if p.Chooser != nil {
		if who := p.Chooser(ev, &source, g); who != uuid.Nil && who != item.Controller {
			o.Chooser = who
		}
	}
	if key := triggerPromptKey(source, t); key != "" {
		o.AnswerKey, o.AnswerCard, o.AnswerPrompt = key, source.Name, p.Question
		if o.AnswerPrompt == "" {
			o.AnswerPrompt = t.Key
		}
	}
	if p.Trade {
		o.TradeFor = ev.CardID
	}
	if p.ShowSubject {
		o.Subject = item.Params.Object.ID
		if o.Subject == uuid.Nil {
			o.Subject = ev.CardID
		}
	}
	item.Optional = o
}

// stampOptionalActivated marks a freshly announced activated ability
// whose row declares a resolution-time "you may" as its whole effect
// (ActivatedAbilityShape.MayQuestion, ADR 0197 §10, #2731). The
// activator is asked (CR 109.5: "you" is the ability's controller), and
// the standing answer is keyed by the row (activatedPromptKey). card
// and faceDown are the source's name and face as it was activated.
func stampOptionalActivated(item *StackItem, ab ActivatedAbilityShape, ref *AbilityRef, card string, faceDown bool) {
	if item == nil || ab.MayQuestion == "" {
		return
	}
	o := &OptionalTrigger{Question: ab.MayQuestion}
	if key := activatedPromptKey(ref, ab, faceDown); key != "" {
		o.AnswerKey, o.AnswerCard, o.AnswerPrompt = key, card, ab.MayQuestion
	}
	item.Optional = o
}

// activatedPromptKey is the ADR 0127 key of an activated ability's
// resolution-time "you may": `<catalog key>|activated|<row label>`, or
// "" when the row is not a catalog row, the source is face down, the
// key would be too long to store, or the row has a target or mode
// clause (the coverage rule triggerPromptCovered applies to triggers).
func activatedPromptKey(ref *AbilityRef, ab ActivatedAbilityShape, faceDown bool) string {
	if ref == nil || ref.Key == "" || ref.Name == "" || faceDown || ab.Targets != nil || ab.Modes != nil {
		return ""
	}
	key := ref.Key + "|" + AbilitySlotActivated + "|" + ref.Name
	if len(key) > MaxAutoAnswerKeyLen {
		return ""
	}
	return key
}

// optionalNoGainLocked is the NoGain warning a resolution-time "you
// may" carries: its activated row declares when "yes" helps
// (CatalogActivatedMayHelps) and, on the board it resolves on, it does
// not. Rows that declare nothing, and items whose row cannot be found,
// carry no warning. Caller must hold g.mu.
func (g *Game) optionalNoGainLocked(item *StackItem) bool {
	if CatalogActivatedMayHelps == nil || item.Kind != StackItemActivated || item.Params.Ability == nil {
		return false
	}
	helps := CatalogActivatedMayHelps(*item.Params.Ability)
	return helps != nil && !helps(g, item)
}

// optionalChooser is who answers item's "you may".
func optionalChooser(item *StackItem) uuid.UUID {
	if item.Optional != nil && item.Optional.Chooser != uuid.Nil {
		return item.Optional.Chooser
	}
	return item.Controller
}

// askOptionalTriggerLocked asks an optional item's "you may" as it
// resolves, after the CR 608.2b target check. A chooser who has left
// the game cannot take the option: QueueChoiceForEffect drops the
// prompt, nothing waits, and the item resolves doing nothing. Nor can a
// chooser take a "yes" that is a choice to draw cards a draw limit
// stops them drawing (optionalDrawRefusedLocked): nothing is asked, and
// the item resolves the same way.
//
// Caller must hold g.mu in write mode, inside the resolution function.
func (g *Game) askOptionalTriggerLocked(item *StackItem) {
	o := item.Optional
	if g.optionalDrawRefusedLocked(item) {
		return
	}
	g.QueueChoiceForEffect(PendingChoice{
		Kind:             PendingChoiceTriggerPrompt,
		Chooser:          optionalChooser(item),
		Count:            1,
		Source:           item.SourceCardID,
		Reason:           o.Question,
		NoLegalTarget:    g.optionalTriggerHasNoTargetLocked(item),
		NoGain:           g.optionalNoGainLocked(item),
		AcceptDraws:      g.optionalDrawsLocked(item),
		AcceptMills:      g.optionalMillsLocked(item),
		AutoAnswerKey:    o.AnswerKey,
		AutoAnswerCard:   o.AnswerCard,
		AutoAnswerPrompt: o.AnswerPrompt,
		OptionalItem:     item.ID,
		OptionalTradeFor: o.TradeFor,
		OptionalSubject:  o.Subject,
	})
}

// optionalDrawRefusedLocked reports whether an optional item's row
// declares its "yes" a choice to draw (CatalogOptionalDraws) that its
// chooser can't make on this board: a draw limit stops them drawing that
// many more cards this turn (CR 121.2b, CR 121.3, #4016). An item with
// no catalog row, or a row that declares nothing, is asked as usual.
// Caller must hold g.mu.
func (g *Game) optionalDrawRefusedLocked(item *StackItem) bool {
	n := g.optionalDrawsLocked(item)
	return n > 0 && !g.CanChooseToDrawForEffect(optionalChooser(item), n)
}

// optionalDrawsLocked is how many cards an optional item's row declares
// its "yes" draws (CatalogOptionalDraws), zero for an item with no
// catalog row or a row that declares none. The prompt carries it on the
// wire (PendingChoice.AcceptDraws, #6920). Caller must hold g.mu.
func (g *Game) optionalDrawsLocked(item *StackItem) int {
	if CatalogOptionalDraws == nil || item.Params.Ability == nil {
		return 0
	}
	row, _, outcome := resolveTriggeredAbilityRef(*item.Params.Ability)
	if outcome == abilityRefLost || row.OptionalPrompt == nil {
		return 0
	}
	return max(CatalogOptionalDraws(row, g, item), 0)
}

// optionalMillsLocked is how many cards an optional item's row declares
// its "yes" mills from its controller's library (Purpose.SelfMills:
// Titania, Nature's Force's "you may mill three cards"), zero for an item
// with no catalog row or a row that declares none. The prompt carries it
// on the wire (PendingChoice.AcceptMills, #7175), as a "you may mill"
// confirm already does, so a policy can refuse a mill its library can't
// spare. It changes nothing the answer does. Caller must hold g.mu.
func (g *Game) optionalMillsLocked(item *StackItem) int {
	if item.Params.Ability == nil {
		return 0
	}
	row, _, outcome := resolveTriggeredAbilityRef(*item.Params.Ability)
	if outcome == abilityRefLost || row.OptionalPrompt == nil {
		return 0
	}
	return max(row.Purpose.SelfMills, 0)
}

// FizzleCallCondition is Event.Call on the EventFizzle of an optional
// trigger whose intervening "if" no longer held as it resolved (CR
// 603.4, #3907): it did nothing and asked nothing.
const FizzleCallCondition = "condition"

// optionalTriggerConditionFailsLocked reports whether an optional item's
// row declares an intervening "if" (CatalogTriggerInterveningIf) that
// no longer holds. CR 603.4 removes such an ability as it resolves, so
// its "you may" is never asked (#3907). An item with no catalog row (a
// delayed or reflexive trigger) declares none. Caller must hold g.mu.
func (g *Game) optionalTriggerConditionFailsLocked(item *StackItem) bool {
	if CatalogTriggerInterveningIf == nil || item.Params.Ability == nil {
		return false
	}
	row, _, outcome := resolveTriggeredAbilityRef(*item.Params.Ability)
	if outcome == abilityRefLost {
		return false
	}
	cond := CatalogTriggerInterveningIf(row)
	return cond != nil && !cond(g, item)
}

// optionalTriggerHasNoTargetLocked is the warning a resolution-time
// prompt carries when its row's HasLegalTarget says "Yes" would do
// nothing. Rows that declare no predicate, and items whose row or
// source cannot be found, carry no warning. Caller must hold g.mu.
func (g *Game) optionalTriggerHasNoTargetLocked(item *StackItem) bool {
	if item.Params.Ability == nil || item.Trigger == nil {
		return false
	}
	row, _, outcome := resolveTriggeredAbilityRef(*item.Params.Ability)
	if outcome == abilityRefLost || row.HasLegalTarget == nil {
		return false
	}
	card := g.findCardByIDLocked(item.SourceCardID)
	if card == nil {
		return false
	}
	return !row.HasLegalTarget(item.Trigger.Event, card, card.Effective(), g)
}

// answerOptionalTriggerLocked applies the answer to a resolution-time
// "you may": "Yes" runs the item's effect and its chosen modes as the
// rest of its resolution; "No" runs nothing. Either way the resolution
// then finishes at the boundary (its log line, CR 704.3).
//
// Caller must hold g.mu.
func (g *Game) answerOptionalTriggerLocked(idx int, choice *PendingChoice, apply, auto bool) {
	itemID := choice.OptionalItem
	g.answerChoiceLocked(idx, auto)
	if apply {
		if item := g.optionalResolvingItemLocked(itemID); item != nil {
			g.runOptionalTriggerEffectLocked(item)
		}
	}
	g.runStateChecksLocked()
}

// optionalResolvingItemLocked is the parked resolution's item when it
// is the one with id, or nil. Caller must hold g.mu.
func (g *Game) optionalResolvingItemLocked(id uuid.UUID) *StackItem {
	t := g.pausedResolutionTail
	if id == uuid.Nil || t == nil || t.item == nil || t.item.ID != id {
		return nil
	}
	return t.item
}

// runOptionalTriggerEffectLocked is the part of resolveTopAbilityLocked
// an optional item skipped while it asked: the effect, then the chosen
// bullets (CR 608.2c), back inside the resolution so a prompt either of
// them asks is part of it. Caller must hold g.mu.
func (g *Game) runOptionalTriggerEffectLocked(item *StackItem) {
	if g.State != StateActive {
		return
	}
	g.beginResolutionLocked()
	defer g.endResolutionLocked()
	if item.Effect != nil {
		if err := item.Effect(g, item); err != nil {
			g.EmitEvent(Event{
				Kind:     EventEffectError,
				Actor:    item.Controller,
				Source:   item.SourceCardID,
				ErrorMsg: err.Error(),
			})
		}
	}
	g.runChosenModeEffectsLocked(item, item.modeSpec, "")
}

// optionalStandingDeclineLocked reports whether item is an optional
// trigger its chooser has a standing "No" for (ADR 0127), so it will
// resolve doing nothing: the CR 603.3b order check reads it as touching
// nothing. The same conditions as the automatic answer itself, except
// that a loop notice, which only asks by hand, cannot make "No" do
// anything. Caller must hold g.mu.
func (g *Game) optionalStandingDeclineLocked(item *StackItem) bool {
	if item == nil || item.Optional == nil || item.Optional.AnswerKey == "" {
		return false
	}
	chooser := optionalChooser(item)
	p := g.playerByIDLocked(chooser)
	if p == nil || p.Eliminated || p.IsBot || g.ControllerOfPlayerLocked(chooser) != chooser {
		return false
	}
	return p.AutoAnswers[item.Optional.AnswerKey] == AutoAnswerNever
}
