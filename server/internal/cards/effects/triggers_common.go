package effects

import (
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// triggers_common.go — constructors for the printed trigger shapes
// (#579, Discussion #558).
//
// A card file names the shape and the effect, and nothing else:
//
//	Triggered: []game.TriggeredAbility{
//	    WhenThisEnters("Adventurer's Inn — you gain 2 life", Do(GainLife{Amount: 2})),
//	    WheneverYouCast(Noncreature(), "Black Waltz No. 3 — 2 damage to each opponent",
//	        func(g *game.Game, item *game.StackItem) error { return damageToEachOpponent(g, item, 2) }),
//	    AtYourUpkeep("Awakening Zone — create an Eldrazi Spawn", Do(CreateToken{Template: EldraziSpawnToken(), N: 1})),
//	}
//
// Every constructor returns an ordinary game.TriggeredAbility —
// Watches, an AppliesTo, a Key that is the stack label, and the Effect
// DECLARED on the row (ADR 0041 P9, #1497, tier 4-2). The engine builds
// the item from the row itself (its Key and its Effect) and names the
// row on it, so a table with the trigger waiting on the
// stack is still a restore point. The S19 rules (ADR 0018) hold
// unchanged: nothing resolves before the stack says so, and the Effect
// reads the controller, source, targets and triggering event
// (item.Trigger) off the item it is handed and captures no *Card or
// *Game — and nothing that was only true when the ability triggered,
// because a restored item runs the row's Effect again.
//
// The two rules for using them:
//
//   - The label is the whole stack label, "<card> — <what happens>",
//     exactly as a hand-written NewTriggeredItem call would carry it.
//     Nothing is prefixed. A helper that counts resolutions by label
//     therefore keeps working when a card migrates.
//   - Do(...) takes primitive VALUES, so it cannot read the event or
//     the item. An effect that needs item.Targets, ev.Actor, or
//     anything else from resolution time is written as an Effect
//     closure, as before. Do is sugar for the common case, not the
//     only case.
//
// Why not derive the label from source.Name: two tallies in the
// catalog key on the exact label string, and a copied token carries
// the copied card's name, which is right for the rules but would
// silently rename the item on the stack.

// When is a trigger condition — the AppliesTo signature, named so a
// constructor can take one. Every named predicate below is a When,
// and any existing AppliesTo function or closure is one too.
type When = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool

// Effect is what a trigger does when its item resolves — the
// StackItem.Effect signature. It receives the live Game and the item;
// it must not capture a *Card or the *Game from Build (undo restores
// a cloned game and the closure has to resolve against that one).
type Effect = func(g *game.Game, item *game.StackItem) error

// Applier is any primitive value: every effects.X{…} has Apply(ctx).
type Applier interface {
	Apply(ctx *Context) error
}

// Do sequences primitive values into an Effect, applied in order
// against one Context built from the resolving item. A primitive's
// Player / Controller field left zero defaults to the item's
// controller (GainLife, DrawCards, MillCards, DiscardCards,
// CreateToken, Scry, Surveil, LookAtTop, AddMana), so the common
// "you gain 2 life" needs no ID at all.
//
// The first error stops the sequence and is reported as the item's
// effect error; the item has still resolved (CR 608.2m).
//
// A step that asks something (a scry, a CR 616 ordering prompt, a
// prevention follow-up's question) holds the steps after it until the
// answer (CR 608.2c, #4012, do_walk.go) — when the Do is the item's
// own Effect. A Do called from inside a hand-written closure runs its
// steps back to back, as before.
//
// Not inlined, so every Do closure shares one code pointer and the
// registry can recognise one (source_blind.go, #1968).
//
//go:noinline
func Do(steps ...Applier) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		if item == doStepsProbe {
			// The registry asking which primitives this is
			// (source_blind.go). Never a real item.
			return doSteps(steps)
		}
		return runDoSteps(NewContext(g, item), steps, nil, ownsItemEffect != nil && ownsItemEffect(item, steps))
	}
}

// On is the general constructor: the ability watches one event kind,
// fires when `when` says so, and goes on the stack as `label` with
// `effect`. The named constructors below are all On (or OnAny) with a
// predicate filled in; reach for On directly when the printed
// condition has no name yet, and pass any AppliesTo you would have
// written by hand.
func On(kind game.EventKind, when When, label string, effect Effect) game.TriggeredAbility {
	return OnAny([]game.EventKind{kind}, when, label, effect)
}

// OnAny is On for one printed ability with two or more trigger
// conditions — "Whenever ~ enters or attacks" is one ability watching
// two kinds, not two abilities (Sun Titan).
//
// The effect is declared on the row (ADR 0041 P9): the engine builds
// the item from the label and the effect and stamps it with the row's
// catalog name. A nil effect keeps the old hand-built item
// with no Effect, for the one card that replaces the Build afterwards
// (Forum Familiar) — a row with neither would never trigger at all.
func OnAny(kinds []game.EventKind, when When, label string, effect Effect) game.TriggeredAbility {
	t := game.TriggeredAbility{
		Watches:   kinds,
		AppliesTo: when,
		Key:       label,
		Effect:    effect,
	}
	if effect == nil {
		t.Build = func(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
			return game.NewTriggeredItem(source, label)
		}
	}
	return t
}

// TriggersOnlyOnce is "This ability triggers only once." (Acrobatic
// Cheerleader, #5245): once for the life of the object, not once each
// turn (that is TriggersOnlyOnceEachTurn). It sets
// game.TriggeredAbility.OnlyOnce, and the engine's harvester keeps the
// per-object record: the first trigger spends it whatever becomes of
// the item, a doubler adds no second instance, a new object after a
// zone change may trigger again (CR 400.7), and a restore keeps it.
func TriggersOnlyOnce(t game.TriggeredAbility) game.TriggeredAbility {
	t.OnlyOnce = true
	return t
}

// DamageToFirstTarget is "this deals N damage to any target" as a
// trigger's Effect: N damage from the item's source to its first target,
// or nothing when it has none (Omnath, Locus of Rage; Valakut).
func DamageToFirstTarget(n int) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		if len(item.Targets) == 0 {
			return nil
		}
		return DealDamage{Source: item.SourceCardID, Target: item.Targets[0].ID, Amount: n}.Apply(NewContext(g, item))
	}
}

// BuildPinnedToEventSource is a Build for a trigger whose effect acts on
// the object its event's Source names ("that creature", "that
// artifact"): the item carries that object's ObjectRef, epoch included,
// read as the trigger is put on the stack, so the effect can refuse a
// permanent that became a new object in response (CR 400.7). Gossip's
// Talent and Treasure Nabber.
func BuildPinnedToEventSource(label string) func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
	return buildPinnedTo(label, func(ev game.Event) uuid.UUID { return ev.Source })
}

// BuildPinnedToEventTarget is BuildPinnedToEventSource for the object the
// event's Target names: the creature that was dealt damage (Charisma).
func BuildPinnedToEventTarget(label string) func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
	return buildPinnedTo(label, func(ev game.Event) uuid.UUID { return ev.Target })
}

func buildPinnedTo(label string, which func(game.Event) uuid.UUID) func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		if c, ok := g.LookupCardForEffect(which(ev)); ok {
			item.Params.Object = game.ObjectRef{ID: c.InstanceID, Epoch: c.ObjectEpoch}
		}
		return item
	}
}

// Optional makes a trigger a CR 603.5 "you may": the ability goes on
// the stack like any other and `question` is asked as it resolves; a
// "No" resolves it doing nothing (#2494).
func Optional(t game.TriggeredAbility, question string) game.TriggeredAbility {
	t.OptionalPrompt = &game.TriggerOptionalPrompt{Question: question}
	return t
}

// OptionalAboutIt is Optional for a "you may" whose "that card", "that
// creature" or "it" is the object the triggering event was about — the
// card discarded, the creature that died — so the prompt shows that card
// (TriggerOptionalPrompt.ShowSubject, #4877, #7487). Several at once,
// after a discard of two or a board wipe, each name their own.
func OptionalAboutIt(t game.TriggeredAbility, question string) game.TriggeredAbility {
	t = Optional(t, question)
	t.OptionalPrompt.ShowSubject = true
	return t
}

// OptionalDraw is Optional for a "you may draw N cards": the "yes" is a
// choice to draw n cards, so a player a draw limit stops drawing that
// many isn't asked and the ability does nothing (CR 121.2b, CR 121.3,
// #4016). Apply it to a trigger whose effect is that draw, or a draw
// and what "if you do" adds to it.
func OptionalDraw(t game.TriggeredAbility, question string, n int) game.TriggeredAbility {
	return MayDraw(Optional(t, question), n)
}

// OptionalDrawThatMany is OptionalDraw for a count read as the ability
// resolves: "you may draw that many cards".
func OptionalDrawThatMany(t game.TriggeredAbility, question string, n func(g *game.Game, item *game.StackItem) int) game.TriggeredAbility {
	t = Optional(t, question)
	registerOptionalDraws(t.Key, n)
	return t
}

// MayDraw declares an optional row's "yes" a choice to draw n cards
// (OptionalDraw), for a row that builds its OptionalPrompt by hand
// because it needs a Chooser (Edric's "its controller may draw").
func MayDraw(t game.TriggeredAbility, n int) game.TriggeredAbility {
	registerOptionalDraws(t.Key, func(*game.Game, *game.StackItem) int { return n })
	return t
}

// optionalDraws is what OptionalDraw declared, by row Key. Written only
// by init() registration and read after, so it needs no lock; kept off
// the row so that nothing reachable from a Game holds the closure
// (game.CatalogOptionalDraws).
var optionalDraws = map[string]func(*game.Game, *game.StackItem) int{}

func registerOptionalDraws(key string, n func(*game.Game, *game.StackItem) int) {
	if key == "" {
		panic("effects.OptionalDraw: the row needs a Key")
	}
	optionalDraws[key] = n
}

// rowOptionalDraws is game.CatalogOptionalDraws.
func rowOptionalDraws(t game.TriggeredAbility, g *game.Game, item *game.StackItem) int {
	if t.OptionalPrompt == nil {
		return 0
	}
	n := optionalDraws[t.Key]
	if n == nil {
		return 0
	}
	return n(g, item)
}

func init() { game.CatalogOptionalDraws = rowOptionalDraws }

// OncePerBatch marks a "whenever ONE OR MORE …" ability (#587): the
// engine emits one event per creature that attacks, enters or deals
// damage, and this makes the harvester fire on the FIRST event of a
// batch and decline every later event of the same batch (#829). A
// batch is every event between two points where play moves on — a
// stack item beginning to resolve, or the turn cursor entering a new
// step — stamped on Event.Batch and checked by
// oncePerBatchAllowsLocked; see docs/adding-cards.md. Matched by the
// ability's label, which the constructors stamp as its Key.
func OncePerBatch(t game.TriggeredAbility) game.TriggeredAbility {
	t.OncePerBatch = true
	return t
}

// OncePerBatchPerPlayer is OncePerBatch for a clause that names A
// PLAYER (#784, CR 603.2c): the batch collapses per player rather
// than per batch, so three creatures connecting with three opponents
// in one damage step are three triggers and two creatures hitting one
// opponent are one. Keeper of Fables' ruling (2019-10-04) states it
// for the damage wording; Horizon Explorer's and Neyali's state it
// for "attack a player".
//
// The extra dimension is PerPlayer below, appended to the ability's
// Key by the engine's own guard — one key, one guard, no second
// dedupe path.
func OncePerBatchPerPlayer(t game.TriggeredAbility) game.TriggeredAbility {
	t.OncePerBatch = true
	t.BatchKey = PerPlayer
	return t
}

// PerPlayer is the TriggeredAbility.BatchKey reading for "… to a
// player" / "… attack a player": the player the event names. That is
// the damaged player for a damage event, and the defending player an
// attack ends on for an attack declaration — read through
// b17DefendingPlayer, so an attack at that player's planeswalker or
// battle counts as the same player and not a second one.
func PerPlayer(ev game.Event, _ *game.Card, g *game.Game) string {
	if ev.Kind == game.EventAttack {
		return B17DefendingPlayer(g, ev).String()
	}
	return ev.Target.String()
}

// WheneverOneOrMoreCreaturesYouControlDealCombatDamageToAPlayer is
// the printed shape of Professional Face-Breaker, Keeper of Fables,
// Grazilaxx, Rapacious Guest, Thopter Spy Network and Olivia: one
// trigger per player the controller's creatures connect with in a
// combat damage step (CR 603.2c), whatever their number.
//
// `creature` narrows which of the controller's creatures count —
// non-Human, artifact, Faerie, outlaw — read off the damage SOURCE
// post-layer. Nil counts every creature they control.
func WheneverOneOrMoreCreaturesYouControlDealCombatDamageToAPlayer(creature CardPredicate, label string, effect Effect) game.TriggeredAbility {
	return CombatDamageOnly(OncePerBatchPerPlayer(On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if !CombatDamageToPlayerBy(ev, source.Controller, g) {
			return false
		}
		if creature == nil {
			return true
		}
		c, ok := g.LookupCardForEffect(ev.Source)
		return ok && creature(g, source.Controller, game.ThroughTextOf(source, c))
	}, label, effect)))
}

// Targeting gives a trigger a target clause (CR 603.3d — chosen as
// the ability goes on the stack, re-checked on resolution). The
// Effect reads the pick from item.Targets[0]; the constructors'
// Do(...) form cannot, so a targeted trigger takes an Effect closure.
func Targeting(t game.TriggeredAbility, spec *game.TargetSpec) game.TriggeredAbility {
	t.Targets = spec
	return t
}

// --- conditions -----------------------------------------------------

// Self — the event names the source: an ETB, an attack declaration, a
// "becomes the target" for the permanent itself.
func Self(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return ev.CardID == source.InstanceID
}

// ByYou — the event's actor is the source's controller: your upkeep,
// your end step, your draw step, a card you drew, a spell you cast.
func ByYou(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return ev.Actor == source.Controller
}

// YouCastACreatureSpell — "whenever you cast a creature spell", on an
// EventCast: your own cast, of a spell that is a creature as it sits on
// the stack (Beast Whisperer, Champions of the Perfect). A permanent's own
// cast never fires it: it is not on the battlefield yet.
func YouCastACreatureSpell(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Actor != source.Controller {
		return false
	}
	spell, ok := g.LookupCardForEffect(ev.CardID)
	return ok && spell.IsCreature()
}

// ByAnOpponent — the event's actor is an opponent of the source's
// controller: another player, and at a team table one not on their team
// (CR 102.3, ADR 0248 §6). Excludes the actor-less admin / SBA events.
func ByAnOpponent(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	return ActorIsAnOpponent(ev, source, g)
}

// ActorIsAnOpponent reports whether ev's actor is an opponent of
// source's controller (CR 102.3): another player, never a teammate at a
// Two-Headed Giant table, whose teammate's draws, casts and steps are not
// an opponent's (ADR 0248 §6). With no game it reads every other player
// as one, the free-for-all answer.
func ActorIsAnOpponent(ev game.Event, source *game.Card, g *game.Game) bool {
	if source == nil {
		return false
	}
	return PlayerIsAnOpponent(g, source.Controller, ev.Actor)
}

// PlayerIsAnOpponent reports whether pid is an opponent of you (CR
// 102.3): a player other than you, and at a Two-Headed Giant table one
// not on your team (ADR 0248 §6). uuid.Nil is nobody's opponent. With no
// game it reads every other player as one, the free-for-all answer.
// Caller must hold g's lock, as every trigger condition and effect does.
func PlayerIsAnOpponent(g *game.Game, you, pid uuid.UUID) bool {
	if pid == uuid.Nil || pid == you {
		return false
	}
	return g == nil || g.IsOpponent(you, pid)
}

// AnyPlayer — no condition beyond the event kind: "at the beginning
// of each upkeep", "whenever a player draws a card".
func AnyPlayer(game.Event, *game.Card, game.Characteristic, *game.Game) bool { return true }

// ThisDied — the source went from the battlefield to a graveyard
// (CR 700.4). A bounce or an exile is not a death.
func ThisDied(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return CardDied(ev, source)
}

// ThisAttacked — the source was declared as an attacker.
func ThisAttacked(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return AttackDeclared(ev, source)
}

// ThisBecameTapped — "whenever this creature becomes tapped" (CR
// 701.26a). Two event kinds, for the reason b11DwarfYouControlBecameTapped
// gives: the engine taps an attacker without an EventTapCard, so an
// EventAttack naming the source while it is now tapped is "became
// tapped", and a vigilance attacker did not become tapped.
//
// Watch both game.EventTapCard and game.EventAttack. Written for a
// GRANTED trigger (ADR 0093 — Dionus's "this creature"), where
// `source` is the host that has the ability.
func ThisBecameTapped(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	if ev.CardID != source.InstanceID {
		return false
	}
	switch ev.Kind {
	case game.EventTapCard:
		return true
	case game.EventAttack:
		return source.Tapped
	}
	return false
}

// ThisTappedToPayTeamwork — "whenever this creature becomes tapped to
// pay a teamwork cost" (CR 702.194a; Agent Maria Hill). Reads the cause
// the teamwork payment stamps on its EventTapCard (Event.TapCause), so
// an ordinary tap, an attack and a crew tap are all silent. Watch
// game.EventTapCard.
func ThisTappedToPayTeamwork(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return ev.Kind == game.EventTapCard && ev.CardID == source.InstanceID && ev.TapCause == game.TapCauseTeamwork
}

// AnAbilityOfAttachedPermanentIsActivated — "whenever an ability of equipped
// creature is activated" (Illusionist's Bracers, Battlemage's Bracers), "whenever
// a player activates an ability of enchanted creature" (Imprison) or "enchanted
// artifact" (Artifact Possession). `source` is the Equipment or Aura. A card that
// says "if it isn't a mana ability" watches game.EventActivateAbility, which a
// mana ability never emits; one that counts them watches
// game.EventManaAbilityActivated too.
//
// The event comes once the costs are paid (#7665), but the attachment only comes
// off with the next state-based check, so a permanent its own cost sacrificed,
// exiled or returned to hand still looks attached to here (#7883). It isn't: "At
// the time the ability is considered activated (after all costs are paid),
// Illusionist's Bracers is no longer equipped to that creature" (its
// 2013-01-24 ruling). Neither Aura has a ruling of its own; they follow this one
// by analogy, by owner decision (#7883). An attachment that was itself
// sacrificed for the cost is already gone and isn't asked.
func AnAbilityOfAttachedPermanentIsActivated(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	return source.IsAttachedTo(ev.CardID) && OnBattlefield(g, ev.CardID)
}

// EnchantedPermanentBecameTapped — "whenever enchanted land becomes
// tapped" (CR 701.26a; Contaminated Ground), for any reason: for mana,
// by an effect, or by attacking, which taps without an EventTapCard (so
// watch game.EventTapCard and game.EventAttack, as ThisBecameTapped
// does). `source` is the Aura.
func EnchantedPermanentBecameTapped(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if source.AttachedTo.Kind != game.TargetCard || ev.CardID != source.AttachedTo.ID {
		return false
	}
	switch ev.Kind {
	case game.EventTapCard:
		return true
	case game.EventAttack:
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && c.Tapped
	}
	return false
}

// EnchantedPermanentsControllerLosesLife is "its controller loses N
// life", said of the permanent whose event fired the trigger
// (Contaminated Ground's enchanted land): the controller it has as the
// trigger resolves. A loss of life, not damage (CR 119.3).
func EnchantedPermanentsControllerLosesLife(n int) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		if item.Trigger == nil {
			return nil
		}
		c, ok := g.LookupCardForEffect(item.Trigger.Event.CardID)
		if !ok {
			return nil
		}
		if p := g.PlayerByIDForEffect(c.Controller); p == nil || p.Eliminated {
			return nil
		}
		return g.ChangePlayerLifeForEffect(item.SourceCardID, c.Controller, -n)
	}
}

// YouCastYourSecondSpellEachTurn — "Whenever you cast your second
// spell each turn" (Breeches, the Blastmaker; Avatar Yangchen). The
// cast path bumps the per-turn tally BEFORE it emits EventCast, so a
// total of exactly two means "this is the second" — the same clock
// Maelstrom Nexus reads for "first".
func YouCastYourSecondSpellEachTurn(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventCast || ev.Actor != source.Controller {
		return false
	}
	return g.CastTallyFor(ev.Actor).Total == 2
}

// YouCast — you cast a spell matching `spell` (nil for any spell).
// The predicate is the same CardPredicate the target clauses use, so
// "whenever you cast a noncreature spell" is YouCast(Noncreature()).
func YouCast(spell CardPredicate) When {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if ev.Kind != game.EventCast || ev.Actor != source.Controller {
			return false
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		// The spell's colour or type is a word of the source's text
		// (CR 612.2): "whenever you cast a blue spell" under a Sleight
		// of Mind is "a red spell".
		return ok && (spell == nil || spell(g, source.Controller, game.ThroughTextOf(source, c)))
	}
}

// AnOpponentSearchesTheirOwnLibrary — "Whenever an opponent searches
// THEIR library" (Archivist of Oghma, Wan Shi Tong, Librarian). Watch
// game.EventSearchLibrary.
//
// Two things this rules out, both load-bearing: a plain shuffle
// (Label == "shuffle") is not a search, so a fetchland doesn't
// double-trigger it; and Target — #1335's library-owner field — must
// equal Actor, so Bribery-style search of a DIFFERENT player's
// library (Actor searching, Target's library) does not read as "the
// searcher's own", which is stronger than printed.
func AnOpponentSearchesTheirOwnLibrary(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Label == "shuffle" {
		return false
	}
	return ActorIsAnOpponent(ev, source, g) && ev.Actor == ev.Target
}

// AnOpponentCast — an opponent cast a spell matching `spell` (nil
// for any spell).
func AnOpponentCast(spell CardPredicate) When {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if ev.Kind != game.EventCast || !ActorIsAnOpponent(ev, source, g) {
			return false
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && (spell == nil || spell(g, ev.Actor, game.ThroughTextOf(source, c)))
	}
}

// LandEnteredUnderYourControl — landfall.
func LandEnteredUnderYourControl(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	c, ok := EnteredUnderYourControl(ev, source, g, false)
	return ok && c.IsLand()
}

// AnotherCreatureEntered is a creature entering under any player's
// control, other than the source itself.
func AnotherCreatureEntered(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.CardID == source.InstanceID {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsCreature()
}

// CreatureEnteredUnderYourControl — "whenever a creature you control
// enters", the source itself included (Impact Tremors).
func CreatureEnteredUnderYourControl(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	c, ok := EnteredUnderYourControl(ev, source, g, false)
	return ok && c.IsCreature()
}

// AnotherCreatureEnteredUnderYourControl — the same with "another".
func AnotherCreatureEnteredUnderYourControl(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	c, ok := EnteredUnderYourControl(ev, source, g, true)
	return ok && c.IsCreature()
}

// ArtifactEnteredUnderYourControl — "whenever an artifact you control
// enters", the source itself included (Quicksmith Genius).
func ArtifactEnteredUnderYourControl(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	c, ok := EnteredUnderYourControl(ev, source, g, false)
	return ok && c.IsArtifact()
}

// CreatureActionByYou is an event whose actor is you and whose card is
// a creature: sacrificing a creature and exerting a creature share this
// condition. The row declares which action it watches.
func CreatureActionByYou(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Actor != source.Controller {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsCreature()
}

// ACreatureYouControlDied — a creature you controlled went to the
// graveyard, the source included (Zulaport Cutthroat).
func ACreatureYouControlDied(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	dead, ok := DiedCreature(ev, g)
	return ok && LeftUnderControlOf(ev, dead) == source.Controller
}

// AnotherCreatureDied — any other creature, anyone's, died (Blood
// Artist's "whenever ~ or another creature dies" is OnAny of this and
// ThisDied — or just diedCreature with no exclusion).
func AnotherCreatureDied(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.CardID == source.InstanceID {
		return false
	}
	_, ok := DiedCreature(ev, g)
	return ok
}

// ThisDealtCombatDamageToAPlayer — the source dealt combat damage to
// a player.
func ThisDealtCombatDamageToAPlayer(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	return ev.Source == source.InstanceID && CombatDamageToPlayerBy(ev, source.Controller, g)
}

// YouGainedLife — your life total went up (an EventChangeLife with a
// positive amount). Fires once per life-gain event, as printed.
func YouGainedLife(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return ev.Kind == game.EventChangeLife && ev.Target == source.Controller && ev.Amount > 0
}

// DamageToYouPrevented — "whenever damage that would be dealt to you is
// prevented" (Selfless Squire; CR 615.13, #2047). The engine emits one
// EventDamagePrevented per application of one prevention effect to one
// damage instance, per recipient, and only when it prevented something,
// with Amount the damage prevented ("that many"). Any prevention effect
// counts, whoever controls it, protection included; damage that can't be
// prevented emits nothing.
func DamageToYouPrevented(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return ev.Kind == game.EventDamagePrevented && ev.Target == source.Controller && ev.Amount > 0
}

// WheneverDamageToYouIsPrevented is the row for DamageToYouPrevented.
func WheneverDamageToYouIsPrevented(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventDamagePrevented, DamageToYouPrevented, label, effect)
}

// ThisChangedController — the source permanent changed controller
// (EventControlChanged, #930). ev.Target is the player who lost it
// and ev.Actor the player who gained it; the engine emits the event
// only on a real delta, so those two are never the same player.
func ThisChangedController(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return ev.Kind == game.EventControlChanged && ev.CardID == source.InstanceID &&
		ev.Target != uuid.Nil && ev.Actor != uuid.Nil
}

// AnOpponentGainedControlOfAPermanentYouOwn — some permanent you OWN
// (CR 108.3 — ownership does not move) came under an opponent's
// control. The source is the watcher, not the permanent, so this
// reads the event's card rather than the source's instance ID.
func AnOpponentGainedControlOfAPermanentYouOwn(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventControlChanged || !ActorIsAnOpponent(ev, source, g) {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.Owner == source.Controller
}

// StepBegan — the named step began (EventStepBegan, #588). With
// yours set, only on the source's controller's turn. This is the
// condition for every step the older per-step kinds do not cover:
// beginning of combat, postcombat main, end of combat, declare
// attackers / blockers.
func StepBegan(step game.Step, yours bool) When {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if ev.Kind != game.EventStepBegan || ev.Step != step {
			return false
		}
		if !yours || ev.Actor == source.Controller {
			return true
		}
		// CR 805.4 (ADR 0248 §7, slice 2c): under shared team turns the
		// team's turn is each of its players' turn, so a teammate's "at
		// the beginning of combat on your turn" triggers in the step the
		// active seat's event announces. The step is begun once for the
		// team, so this matches once, on that one event.
		return g != nil && source != nil && g.IsActiveTeamPlayerLocked(ev.Actor) &&
			g.IsActiveTeamPlayerLocked(source.Controller)
	}
}

// AllOf — every condition holds.
func AllOf(conds ...When) When {
	return func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		for _, c := range conds {
			if !c(ev, source, lki, g) {
				return false
			}
		}
		return true
	}
}

// EnteredFromAGraveyard — the ETB came out of a graveyard, any player's
// (CR 603.6a; ADR 0113 amendment 2026-10-08): a creature returned by
// undying, persist or reanimation. A cast spell that resolves enters from
// the stack, and a token from nowhere, so neither matches.
func EnteredFromAGraveyard(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return ev.Kind == game.EventETB && ev.EnteredFrom == game.ZoneGraveyard
}

// EnteredFromYourGraveyard — EnteredFromAGraveyard, and the graveyard was
// the source's controller's own.
func EnteredFromYourGraveyard(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
	return EnteredFromAGraveyard(ev, source, lki, g) && ev.EnteredFromOwner == source.Controller
}

// --- the printed shapes ---------------------------------------------

// WhenThisEnters — "When ~ enters".
func WhenThisEnters(label string, effect Effect) game.TriggeredAbility {
	t := On(game.EventETB, Self, label, effect)
	t.Enters = true
	return t
}

// WhenThisDies — "When ~ dies" (graveyard only).
func WhenThisDies(label string, effect Effect) game.TriggeredAbility {
	t := On(game.EventLTB, ThisDied, label, effect)
	t.Dies = true
	return t
}

// WhenThisEntersOrAttacks — "Whenever ~ enters or attacks": one
// ability, two conditions (Sun Titan).
func WhenThisEntersOrAttacks(label string, effect Effect) game.TriggeredAbility {
	t := OnAny([]game.EventKind{game.EventETB, game.EventAttack}, Self, label, effect)
	t.OwnEntry = true // #8498
	return t
}

// WhenThisEntersOrDies — "When ~ enters or dies": one ability, two
// conditions (Mogg War Marshal, Hunting Moa).
func WhenThisEntersOrDies(label string, effect Effect) game.TriggeredAbility {
	t := OnAny([]game.EventKind{game.EventETB, game.EventLTB}, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return B22SelfEnteredOrDied(ev, source)
	}, label, effect)
	t.Dies = true
	t.OwnEntry = true // #8498
	return t
}

// WhenThisEntersOrLeaves — "When ~ enters or leaves the battlefield":
// one ability, two conditions; leaving is any exit, not only dying
// (Subterranean Shambler).
func WhenThisEntersOrLeaves(label string, effect Effect) game.TriggeredAbility {
	t := OnAny([]game.EventKind{game.EventETB, game.EventLTB}, Self, label, effect)
	t.OwnEntry = true // #8498
	return t
}

// WithOwnEntry declares that t's entry condition is its own object
// entering alone (game.TriggeredAbility.OwnEntry, #8498): a row that
// watches EventETB beside other kinds and spells "when(ever) ~ enters
// or …" or "when ~ enters and whenever …" as a closure, which
// IsWhenThisEntersOrRow can't read (#9970). TestEntersRowsMatchOnlyTheirOwnEntry
// probes every row that sets it.
func WithOwnEntry(t game.TriggeredAbility) game.TriggeredAbility {
	t.OwnEntry = true
	return t
}

// WhenThisLeaves — "When ~ leaves the battlefield": any exit, not only
// dying (Firemaw Kavu).
func WhenThisLeaves(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventLTB, Self, label, effect)
}

// WheneverThisAttacks — "Whenever ~ attacks".
func WheneverThisAttacks(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventAttack, ThisAttacked, label, effect)
}

// AtYourUpkeep — "At the beginning of your upkeep".
func AtYourUpkeep(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventBeginUpkeep, ByYou, label, effect)
}

// AtEachUpkeep — "At the beginning of each upkeep" / "each player's
// upkeep".
func AtEachUpkeep(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventBeginUpkeep, AnyPlayer, label, effect)
}

// AtYourEndStep — "At the beginning of your end step".
func AtYourEndStep(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventBeginEndStep, ByYou, label, effect)
}

// AtYourPrecombatMain — "At the beginning of your precombat main
// phase" / "your first main phase".
func AtYourPrecombatMain(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventBeginPrecombatMain, ByYou, label, effect)
}

// WheneverYouCast — "Whenever you cast a <spell> spell"; nil matches
// every spell.
func WheneverYouCast(spell CardPredicate, label string, effect Effect) game.TriggeredAbility {
	return On(game.EventCast, YouCast(spell), label, effect)
}

// WheneverYouDraw — "Whenever you draw a card" (once per card).
func WheneverYouDraw(label string, effect Effect) game.TriggeredAbility {
	return WhenYouDrawOnly(On(game.EventDrawCard, ByYou, label, effect))
}

// WheneverAnOpponentDraws — "Whenever an opponent draws a card".
func WheneverAnOpponentDraws(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventDrawCard, ByAnOpponent, label, effect)
}

// Landfall — "Whenever a land you control enters" / landfall.
//
// It declares its filter as data (game.EntryWatch, #3556): the
// trigger-order check reads that a landfall row does not react to a batch
// whose footprints put no land onto the battlefield under its controller.
func Landfall(label string, effect Effect) game.TriggeredAbility {
	t := On(game.EventETB, LandEnteredUnderYourControl, label, effect)
	t.EntryWatch = game.EntryWatch{Land: true, YourControl: true}
	return t
}

// WithEntrySubtypes declares t's entry filter as data (game.EntryWatch,
// #8203): t triggers only as a permanent with at least one of subtypes
// enters, under its controller's control when yourControl is set
// ("whenever a Dragon you control enters"). The trigger-order check then
// reads that t does not react to a batch whose footprints put no such
// permanent onto the battlefield. TestEntryWatchRowsMatchOnlyTheirFilter
// holds every declared row to it.
func WithEntrySubtypes(t game.TriggeredAbility, yourControl bool, subtypes ...string) game.TriggeredAbility {
	t.EntryWatch.YourControl = yourControl
	t.EntryWatch.Subtypes = append([]string(nil), subtypes...)
	return t
}

// WithEntryCreature declares t's entry filter as data (game.EntryWatch,
// #8452): t triggers only as a creature enters, under its controller's
// control when yourControl is set ("whenever another creature you
// control with power 2 or less enters"). It is for a row whose condition
// is its own closure, which #8340's registry (entry_watch_rows.go) can't
// read. The filter may be wider than the closure, never narrower:
// TestEntryWatchRowsMatchOnlyTheirFilter holds every declared row to it.
func WithEntryCreature(t game.TriggeredAbility, yourControl bool) game.TriggeredAbility {
	t.EntryWatch.Creature = true
	t.EntryWatch.YourControl = yourControl
	return t
}

// WithEntryArtifact declares t's entry filter as data (game.EntryWatch.
// Artifact, trig154): t triggers only as an artifact enters, under its
// controller's control when yourControl is set ("whenever another
// artifact you control enters", Tezzeret, Cruel Captain; "whenever an
// Equipment you control enters"). It is for a row whose condition is its
// own closure. The filter may be wider than the closure, never narrower:
// TestEntryWatchRowsMatchOnlyTheirFilter holds every declared row to it,
// and TestArtifactOnlyEntryRowsDeclareTheirFilterTrig154 finds a closure
// row that sees only artifacts and declares nothing.
func WithEntryArtifact(t game.TriggeredAbility, yourControl bool) game.TriggeredAbility {
	t.EntryWatch.Artifact = true
	t.EntryWatch.YourControl = yourControl
	return t
}

// WithEntryNontoken declares that t sees only a nontoken permanent
// entering (game.EntryWatch.Nontoken, #8494): "whenever a nontoken
// creature you control enters" (Guardian Project). The probe in
// TestEntryWatchRowsMatchOnlyTheirFilter holds every declared row to it.
func WithEntryNontoken(t game.TriggeredAbility) game.TriggeredAbility {
	t.EntryWatch.Nontoken = true
	return t
}

// WithEntryMinPower declares that t sees only a creature with power n or
// greater entering (game.EntryWatch.MinPower, #8494): "whenever a
// creature with power 4 or greater you control enters" (Garruk's
// Uprising). It is read beside WithEntryCreature's filter. The probe in
// TestEntryWatchRowsMatchOnlyTheirFilter holds every declared row to it.
func WithEntryMinPower(t game.TriggeredAbility, n int) game.TriggeredAbility {
	t.EntryWatch.MinPower = n
	return t
}

// WithEntryKeyword declares that t sees only a permanent with keyword kw
// entering (game.EntryWatch.Keyword, #8990): Swooping Pteranodon's
// "another Dinosaur you control with flying" (#9829). kw is a canonical
// lowercase token. The probe in TestEntryWatchSubtypeRowsMatchOnlyTheirFilter
// holds a row declared beside Subtypes to it.
func WithEntryKeyword(t game.TriggeredAbility, kw string) game.TriggeredAbility {
	t.EntryWatch.Keyword = kw
	return t
}

// WheneverAnotherCreatureEntersUnderYourControl — "Whenever another
// creature you control enters".
func WheneverAnotherCreatureEntersUnderYourControl(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventETB, AnotherCreatureEnteredUnderYourControl, label, effect)
}

// AnotherLegendaryCreatureYouControlDied is "whenever another legendary
// creature you control dies" (Ratadrabik of Urborg, Barce, Friend Finder):
// another creature that was legendary and under the trigger's
// controller's control as it last existed on the battlefield went to a
// graveyard (CR 603.10a).
func AnotherLegendaryCreatureYouControlDied(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventLTB || ev.NewZone != game.ZoneGraveyard || ev.CardID == uuid.Nil || ev.CardID == source.InstanceID {
		return false
	}
	dead, ok := g.LookupCardForEffect(ev.CardID)
	return ok && LeftAsType(ev, dead, "Creature") && LeftAsSupertype(ev, dead, "Legendary") &&
		LeftUnderControlOf(ev, dead) == source.Controller
}

// WheneverACreatureYouControlDies — "Whenever a creature you control
// dies".
func WheneverACreatureYouControlDies(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventLTB, ACreatureYouControlDied, label, effect)
}

// WheneverThisDealsCombatDamageToAPlayer — "Whenever ~ deals combat
// damage to a player".
func WheneverThisDealsCombatDamageToAPlayer(label string, effect Effect) game.TriggeredAbility {
	return CombatDamageOnly(On(game.EventDealDamage, ThisDealtCombatDamageToAPlayer, label, effect))
}

// WheneverThisDealsDamageToAnOpponent — "Whenever ~ deals damage to an
// opponent" (Looter il-Kor, Thieving Otter).
func WheneverThisDealsDamageToAnOpponent(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventDealDamage, ThisDealtDamageToAnOpponent, label, effect)
}

// AtYourStep — "At the beginning of your <step>" for any step. The
// upkeep, draw, precombat-main and end-step shapes above use the
// older per-step event kinds, which fire after that step's turn-based
// action; this one fires as the step begins.
func AtYourStep(step game.Step, label string, effect Effect) game.TriggeredAbility {
	return On(game.EventStepBegan, StepBegan(step, true), label, effect)
}

// AtEachStep — "At the beginning of each <step>" / "each player's".
func AtEachStep(step game.Step, label string, effect Effect) game.TriggeredAbility {
	return On(game.EventStepBegan, StepBegan(step, false), label, effect)
}

// AtBeginningOfYourCombat — "At the beginning of combat on your turn".
func AtBeginningOfYourCombat(label string, effect Effect) game.TriggeredAbility {
	return AtYourStep(game.StepBeginCombat, label, effect)
}

// AtBeginningOfEachCombat — "At the beginning of each combat".
func AtBeginningOfEachCombat(label string, effect Effect) game.TriggeredAbility {
	return AtEachStep(game.StepBeginCombat, label, effect)
}

// AtBeginningOfThatPlayersCombat — "At the beginning of combat on each
// player's (each opponent's) turn, … that player …". It triggers once for
// each active player (CR 805.4d): EventStepBegan names the first and
// EventTeammateBeginCombat the rest, and the event's Actor is "that player".
// `whose` filters the Actor: ByAnOpponent, or AnyPlayer.
//
// Only for an ability that refers to that player, by any words ("they",
// "them"). Every match is then a trigger of its own, so the engine's echo
// filter (team_step_events.go) isn't needed. Any other ability triggers once
// for the step: AtBeginningOfEachCombat.
func AtBeginningOfThatPlayersCombat(whose When, label string, effect Effect) game.TriggeredAbility {
	step := StepBegan(game.StepBeginCombat, false)
	began := func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return ev.Kind == game.EventTeammateBeginCombat || step(ev, source, lki, g)
	}
	return OnAny([]game.EventKind{game.EventStepBegan, game.EventTeammateBeginCombat}, AllOf(began, whose), label, effect)
}

// YourSecondMainPhaseBegan — the step that just began is the second main
// phase of this turn, on the source controller's turn (CR 505.1b). It is
// the postcombat main phase counted by the turn's main-phase ordinal, so
// an added combat phase's extra main phase (Relentless Assault) is the
// third and does not match, and a turn whose combat was skipped still
// reaches its second main phase.
func YourSecondMainPhaseBegan(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventStepBegan || ev.Step != game.StepPostcombatMain || ev.Actor != source.Controller {
		return false
	}
	return g.Turn.Phase == game.PhasePostcombatMain && g.Turn.PhaseOrdinal == 2
}

// AtYourSecondMainPhase — "At the beginning of your second main phase".
// Unlike AtYourPostcombatMain it does not fire in an added third main
// phase.
func AtYourSecondMainPhase(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventStepBegan, YourSecondMainPhaseBegan, label, effect)
}

// AtYourPostcombatMain — "At the beginning of your postcombat main
// phase" / "your second main phase".
func AtYourPostcombatMain(label string, effect Effect) game.TriggeredAbility {
	return AtYourStep(game.StepPostcombatMain, label, effect)
}

// AtEndOfYourCombat — "At end of combat on your turn" (CR 511).
func AtEndOfYourCombat(label string, effect Effect) game.TriggeredAbility {
	return AtYourStep(game.StepEndCombat, label, effect)
}

// WheneverYouGainLife — "Whenever you gain life".
func WheneverYouGainLife(label string, effect Effect) game.TriggeredAbility {
	return WhenYouGainLifeOnly(On(game.EventChangeLife, YouGainedLife, label, effect))
}

// WhenYouGainLifeOnly declares, as data the trigger-order check reads
// (game.LifeWatch, #7820), that the row matches no change of a life total
// but its controller gaining life. For a row whose AppliesTo asks
// YouGainedLife of every EventChangeLife, with or without more; never one
// that also fires on losing life.
func WhenYouGainLifeOnly(t game.TriggeredAbility) game.TriggeredAbility {
	t.LifeWatch.YouGain = true
	return t
}

// LandPlaysOnly declares that the zone moves the row t sees are only
// lands being played (game.ZoneMoveWatch.LandPlaysOnly, trig154): its
// AppliesTo matches no EventZoneMove without Played set, as B20LandPlayed
// reads it. The trigger-order check then sets the row aside for a batch,
// whose described steps never play a land.
// TestLandPlaysOnlyRowsMatchOnlyLandPlays probes every catalog row that
// declares it.
func LandPlaysOnly(t game.TriggeredAbility) game.TriggeredAbility {
	t.ZoneMoveWatch.LandPlaysOnly = true
	return t
}

// WhenYouDrawOnly declares, as data the trigger-order check reads
// (game.DrawWatch, trig161), that the row matches no card drawn but one
// its controller draws: "whenever you draw a card", "whenever you draw
// your second card each turn". Never for a row that also sees another
// player's draw. TestDrawWatchRowsMatchOnlyTheirControllersDraws holds
// every row that declares it.
func WhenYouDrawOnly(t game.TriggeredAbility) game.TriggeredAbility {
	t.DrawWatch.YouDraw = true
	return t
}

// CombatDamageOnly declares that the row t sees only combat damage
// (game.DamageWatch.CombatOnly, #8177): its AppliesTo matches no
// EventDealDamage without Combat set, as CombatDamageToPlayerBy and every
// "deals combat damage" condition read it. The trigger-order check then
// sets the row aside for a batch, whose items never deal combat damage
// (CR 510.2). TestDamageWatchRowsMatchOnlyCombatDamage probes every
// catalog row that declares it.
func CombatDamageOnly(t game.TriggeredAbility) game.TriggeredAbility {
	t.DamageWatch.CombatOnly = true
	return t
}

// OnCombatDamage is On(game.EventDealDamage, when, …) for a when that
// matches only combat damage (a "deals combat damage" condition), with
// the filter declared (CombatDamageOnly, #8529): Kaust, Eyes of the Glade
// and the rest of the catalog's bare combat-damage rows asked for an
// order beside two pings, whose noncombat damage they never see.
func OnCombatDamage(when When, label string, effect Effect) game.TriggeredAbility {
	return CombatDamageOnly(On(game.EventDealDamage, when, label, effect))
}

// AnExhaustAbility — the activation event is of an ability that
// prints the exhaust keyword. Reads the bit the announcement stamped
// (game.Event.Exhaust) rather than going back to the source's ability
// list, because a SacrificeSelf or DiscardSelf cost has already ended
// the object by the time a watcher runs (#1184).
func AnExhaustAbility(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return ev.Exhaust
}

// theTwoActivationKinds is every event kind that says "somebody
// activated an activated ability": the CR 602 announcement, and CR
// 605's mana abilities, which never touch the stack and so have their
// own kind. A card that says "an ability" means both.
var TheTwoActivationKinds = []game.EventKind{
	game.EventActivateAbility,
	game.EventManaAbilityActivated,
}

// WheneverYouActivateAnExhaustAbility — "Whenever you activate an
// exhaust ability" (Rangers' Refueler, Afterburner Expert, #1184).
//
// Watches BOTH activation kinds, because a mana ability is an
// activated ability (CR 605.1a) and Loot, the Pathfinder prints an
// exhaust one; the exhaust bit and the ability's label ride both
// events, stamped at the announcement.
//
// "You" is the source's controller — or, under InGraveyard, its owner
// (CR 108.4), which is how Afterburner Expert reads its own clause
// from the graveyard. The trigger fires for the source's OWN exhaust
// ability too: "an exhaust ability" does not say "another".
func WheneverYouActivateAnExhaustAbility(label string, effect Effect) game.TriggeredAbility {
	return OnAny(TheTwoActivationKinds, AllOf(ByYou, AnExhaustAbility), label, effect)
}

// WheneverAnOpponentActivates — "Whenever an opponent activates an
// ability of <thing> [that isn't a mana ability], …" (#1210,
// ADR 0018's note of 2026-09-22): Harsh Mentor, Runic Armasaur.
//
// ONE declaration shape for the whole clause family, and the three
// arguments are the three ways printed cards differ.
//
//   - WHOSE. Always ByAnOpponent, on Event.Actor — the ACTIVATOR, not
//     the source's controller, because that is what the cards print
//     and the two differ exactly where it matters (an ability
//     activated from a permanent somebody else controls).
//   - WHICH ABILITIES. `includeMana` picks the watched KINDS:
//     EventActivateAbility alone, or both it and
//     EventManaAbilityActivated. "…if it isn't a mana ability" is
//     therefore not a predicate a card file writes and can forget —
//     it is the absence of a kind from Watches, decided at the only
//     place that knows (CR 605.1a: a mana ability never reaches the
//     stack and carries its own event kind precisely so a watcher can
//     tell the difference).
//   - OF WHAT. `of` runs against the ability's SOURCE permanent: "an
//     ability of an artifact, creature, or land on the battlefield"
//     (Harsh Mentor), "of a creature or land" (Runic Armasaur). Nil is
//     "any source", the plain "whenever an opponent activates an
//     ability" clause. A source that left to pay its own cost counts,
//     as it last existed on the battlefield (ActivationSourceMatches,
//     #7665).
//
// `build` receives the ACTIVATOR (Event.Actor) and returns the
// effect: "this creature deals 2 damage to THAT PLAYER". It does not
// target — the clause says "that player", so hexproof and "can't be
// the target of" do nothing about it and CR 608.2b re-checks nothing.
// The activator is read at RESOLUTION off the item's triggering event
// (item.Trigger, #1223), not captured when the ability triggers, so the
// row is declarative and a restored item finds the same player
// (ADR 0041 P9).
//
// Compose Optional() over the result for a "you may" (Runic
// Armasaur), exactly as with any other trigger.
func WheneverAnOpponentActivates(label string, of ActivationSourceClause, includeMana bool, build func(activator uuid.UUID) Effect) game.TriggeredAbility {
	return WheneverAnOpponentActivatesDo(label, of, includeMana, func(g *game.Game, item *game.StackItem) error {
		return build(TriggeringActor(item))(g, item)
	})
}

// WheneverAnOpponentActivatesDo is WheneverAnOpponentActivates for an
// effect that doesn't name the activator (Runic Armasaur's "you may draw
// a card"). The row's Effect is `effect` itself, so a Do declares its
// footprint (#9070).
func WheneverAnOpponentActivatesDo(label string, of ActivationSourceClause, includeMana bool, effect Effect) game.TriggeredAbility {
	kinds := []game.EventKind{game.EventActivateAbility}
	if includeMana {
		kinds = TheTwoActivationKinds
	}
	return game.TriggeredAbility{
		Watches: kinds,
		Key:     label,
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
			if !ActorIsAnOpponent(ev, source, g) {
				return false
			}
			return ActivationSourceMatches(g, ev, of)
		},
		Effect: effect,
	}
}

// triggeringActor is the Actor of the event that put a triggered item
// on the stack — the player who activated, cast, drew or attacked — or
// uuid.Nil for an item that carries no triggering event.
func TriggeringActor(item *game.StackItem) uuid.UUID {
	if item == nil || item.Trigger == nil {
		return uuid.Nil
	}
	return item.Trigger.Event.Actor
}

// ActivationSource is what an "ability of a …" clause may ask of the
// permanent whose ability was activated. It is a closed list and not a
// Card on purpose: every field is one the last-known record holds too, so
// a clause cannot read something that is silently blank for a source its
// own cost has taken away.
type ActivationSource struct {
	// Controller is who controls the permanent.
	Controller uuid.UUID
	// Types are its card types after continuous effects.
	Types []string
}

// ActivationSourceClause is the "of a …" half of an activation watch.
type ActivationSourceClause func(ActivationSource) bool

// SourceOfType is "of an artifact, creature, or land": the source has at
// least one of the card types, named as they print ("Artifact").
func SourceOfType(types ...string) ActivationSourceClause {
	return func(src ActivationSource) bool {
		return slices.ContainsFunc(types, func(t string) bool {
			return slices.ContainsFunc(src.Types, func(have string) bool { return strings.EqualFold(have, t) })
		})
	}
}

// SourceIsAPermanent is "of a permanent": any source that was on the
// battlefield as its ability was activated.
func SourceIsAPermanent(ActivationSource) bool { return true }

// ActivationSourceMatches runs `of` against the permanent whose ability
// was activated.
//
// The event is emitted once the costs are paid (#7665), so a source its
// own cost sacrificed, exiled or returned to hand is already gone: a
// fetchland, a Wayfarer's Bauble, a Treasure. It was on the battlefield as
// the ability was activated, so it is read as it last existed there
// (CR 113.7a). Harsh Mentor's "on the battlefield" is about where the
// ability was activated from, and it counts there too.
//
// An ability activated from any other zone (cycling, an embalm, a Spirit
// Guide's mana) matches nothing: Event.ActivatedFrom says so. That is what
// keeps a creature that died earlier this turn, and still has a record,
// from answering for its graveyard ability. An ability on the stack names
// its source object as well, and only that object's record answers.
//
// A nil clause skips the lookup entirely: "whenever an opponent
// activates an ability" asks nothing about the source and must not
// start caring whether it is still there.
func ActivationSourceMatches(g *game.Game, ev game.Event, of ActivationSourceClause) bool {
	if of == nil {
		return true
	}
	if g == nil || g.Battlefield == nil || ev.ActivatedFrom != "" {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.InstanceID == ev.CardID {
			return of(ActivationSource{Controller: c.Controller, Types: c.Effective().Types})
		}
	}
	info, ok := g.LastKnownPermanentForEffect(ev.CardID)
	if !ok {
		return false
	}
	if ev.Kind == game.EventActivateAbility {
		item := g.StackItemForEffect(ev.StackItemID)
		if item == nil || item.SourceObject.ID != ev.CardID || item.SourceObject.Epoch != info.Epoch {
			return false
		}
	}
	return of(ActivationSource{Controller: info.Controller, Types: info.Characteristic.Types})
}

// --- where the ability watches from (CR 113.6, #925) ----------------

// InGraveyard makes a trigger watch from its owner's GRAVEYARD
// instead of from the battlefield — "when you cycle this card"
// (CR 702.29c, the card is already in the graveyard when the ability
// triggers), Bloodghast's landfall, Narcomoeba's arrival.
//
// It replaces the zone list rather than adding to it, which is the
// rule and not a shortcut: an ability printed to work from the
// graveyard does not also work from play, and a permanent with a
// graveyard trigger firing on the battlefield is the bug this
// wrapper exists to make impossible to write.
//
// "You" inside the trigger is the card's OWNER while it sits there
// (CR 108.4): the harvest hands the predicate a source whose
// Controller is its Owner, so ByYou, Self and Landfall all read the
// way the card prints them.
func InGraveyard(t game.TriggeredAbility) game.TriggeredAbility {
	t.Zones = []game.ZoneKind{game.ZoneGraveyard}
	return t
}

// InExile is InGraveyard for exile — suspend's "at the beginning of
// your upkeep, remove a time counter from this card" and "when the
// last is removed, cast it" (CR 702.62b/c, #659).
func InExile(t game.TriggeredAbility) game.TriggeredAbility {
	t.Zones = []game.ZoneKind{game.ZoneExile}
	return t
}

// EminenceTrigger is an eminence trigger (#2802, ADR 0140 amendment):
// "Whenever …, if [this] is in the command zone or on the battlefield,
// …". The ability watches from both zones, so a commander that has not
// been cast yet triggers from its owner's command zone, and "you" there
// is that owner (CR 108.4, the declared-zone harvest's rule). The
// intervening "if" (CR 603.4) holds when it triggers, because those are
// the only two zones it watches from, and is checked again on
// resolution: a source that has since left both — cast in response, so
// it is on the stack — does nothing, and neither does one that moved from
// one to the other, which is a new object (CR 400.7): a commander that
// dies in response and goes back to the command zone.
//
// The wrapped ability must declare its Effect (On / OnAny with a
// non-nil effect): the resolution check wraps it.
//
// An Effect that is a Do (Edgar Markov's Vampire) is wrapped as
// InterveningIf(CondEminence{}, t), so the row keeps its steps' footprint
// behind a read of its source and the trigger-order check can compare it
// (#8032). A hand-written Effect (Inalla, Sidar Jabari, Sahir, Arahbo)
// keeps the closure below and declares nothing, as before.
func EminenceTrigger(t game.TriggeredAbility) game.TriggeredAbility {
	if t.Effect == nil {
		panic("effects.EminenceTrigger: the trigger declares no Effect to check on resolution")
	}
	t.Zones = []game.ZoneKind{game.ZoneBattlefield, game.ZoneCommand}
	if _, ok := DoStepsOf(t.Effect); ok {
		return InterveningIf(CondEminence{}, t)
	}
	inner := t.Effect
	t.Effect = func(g *game.Game, item *game.StackItem) error {
		if !eminenceSourceFunctions(g, item) {
			return nil
		}
		return inner(g, item)
	}
	return t
}

// CondEminence is an eminence trigger's intervening "if [this] is in the
// command zone or on the battlefield" (CR 603.4), checked as the item
// resolves (#8032).
//
// It reads one fact about the item's source, the zone it is in, so it
// declares a FootprintCondSource read: the check counts the source as
// read, and only another item that writes that object (moves, removes or
// changes it) can change the answer. From the command zone no footprinted
// step writes it: none moves a card out of a command zone.
type CondEminence struct{}

func (CondEminence) Holds(ctx *Context) bool {
	return eminenceSourceFunctions(ctx.Game, ctx.Item)
}

func (CondEminence) Condition() (game.FootprintStep, bool) {
	return CondStep(game.FootprintCondSource, 0), true
}

// eminenceSourceFunctions is the intervening "if [this] is in the
// command zone or on the battlefield" as an eminence item resolves: the
// source is in one of the two, and it is the same object the ability
// triggered from (StackItem.SourceObject). An item with no stamp,
// restored from a snapshot older than #1418, is asked about the zone only.
func eminenceSourceFunctions(g *game.Game, item *game.StackItem) bool {
	z := g.FindCardZoneForEffect(item.SourceCardID)
	if z == nil || (z.Kind != game.ZoneBattlefield && z.Kind != game.ZoneCommand) {
		return false
	}
	if item.SourceObject.ID != item.SourceCardID {
		return true
	}
	return g.ObjectEpochForEffect(item.SourceCardID) == item.SourceObject.Epoch
}

// WhenThisBecomesPlotted — "When this card becomes plotted, …"
// (CR 702.170c/d; Longhorn Sharpshooter, Aloe Alchemist; #1382).
//
// A card becomes plotted in exile, so the ability watches from exile —
// the plot special action from hand and an "it becomes plotted" effect
// (Aven Interrupter) both end in Game.PlotExiledCardForEffect, which is
// the one emitter of EventBecomesPlotted. A plain exile emits nothing,
// so an exiled-but-not-plotted card does not trigger. The trigger's
// controller is the card's owner (CR 108.4 — the harvest makes the
// exiled source's Controller its Owner), even when an opponent's Aven
// Interrupter did the plotting.
func WhenThisBecomesPlotted(label string, effect Effect) game.TriggeredAbility {
	return InExile(On(game.EventBecomesPlotted, Self, label, effect))
}

// ThisWasPutIntoYourGraveyardFromYourLibrary — "when this card is put
// into your graveyard from your library" (Narcomoeba, the dredge and
// mill recursion family).
//
// Watches both kinds the route emits: EventMill for a mill proper
// (CR 701.17a) and EventZoneMove for every other library-to-graveyard
// move, which is one ability with two conditions rather than two
// abilities — the card prints one sentence. The zone pair is read off
// the event rather than assumed, so a card milled from an OPPONENT's
// library does not trigger their copy.
func ThisWasPutIntoYourGraveyardFromYourLibrary(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return ev.CardID == source.InstanceID &&
		ev.OldZone == game.ZoneLibrary &&
		ev.NewZone == game.ZoneGraveyard
}

// WhenThisIsPutIntoYourGraveyardFromYourLibrary is the printed shape
// over that condition, already scoped to the graveyard — the zone the
// card is in when it triggers.
func WhenThisIsPutIntoYourGraveyardFromYourLibrary(label string, effect Effect) game.TriggeredAbility {
	t := InGraveyard(OnAny([]game.EventKind{game.EventMill, game.EventZoneMove},
		ThisWasPutIntoYourGraveyardFromYourLibrary, label, effect))
	// #9054: it fires on the card's own arrival, not while it is there.
	t.OwnArrival = true
	return t
}

// --- control changes (#930, CR 613.1b) ------------------------------
//
// One event, emitted from the one materialise step at the end of the
// layer pass, covers every way control moves: a spell or ability
// taking a permanent, an Aura's static, an exchange (CR 701.12), and
// the permanent going home when the effect ends. So a card that
// triggers on losing control fires on the revert as well as on the
// theft, with nothing written per card.

// WhenYouLoseControlOfThis — "When you lose control of ~" (Khârn the
// Betrayer's Sigil of Corruption, Coffin Queen, Gustha's Scepter).
//
// "You" is the player who LOST control, and that is the one printed
// shape whose ability is not controlled by the source's current
// controller: by the time the event is emitted the permanent is
// already the other player's, so an item built the ordinary way would
// hand the thief the trigger. The item is built for ev.Target instead
// — the only reading under which "you lose control of ~" can be true
// of its own controller.
//
// The Build here only fills in the controller (ADR 0041 P9): it leaves
// item.Effect nil and the engine installs the declared effect.
func WhenYouLoseControlOfThis(label string, effect Effect) game.TriggeredAbility {
	t := On(game.EventControlChanged, ThisChangedController, label, effect)
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Controller, item.Owner = ev.Target, ev.Target
		return item
	}
	return t
}

// WhenYouGainControlOfThis — "When you gain control of ~ from another
// player" (Risky Move). The gaining player is the permanent's
// controller by the time the event lands, so the ordinary item is
// already theirs.
func WhenYouGainControlOfThis(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventControlChanged, ThisChangedController, label, effect)
}

// WheneverAnOpponentGainsControlOfAPermanentYouOwn — the Zedruu
// shape: the watcher is one permanent and the permanent that moved is
// another, matched by OWNERSHIP (CR 108.3), which no zone change or
// theft alters. Fires once per permanent, as printed; two permanents
// donated by one resolution are two triggers.
func WheneverAnOpponentGainsControlOfAPermanentYouOwn(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventControlChanged, AnOpponentGainedControlOfAPermanentYouOwn, label, effect)
}

// selfEnteredUntapped — "when this land enters untapped" (Gingerbread
// Cabin, Idyllic Grange, Mystic Sanctuary). The `When` form of
// b27SelfEnteredUntapped, which takes only the event and the source:
// the harvester runs with the source already on the battlefield and
// its enters-tapped replacement applied, so the tapped flag is the
// answer.
func SelfEnteredUntapped(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return B27SelfEnteredUntapped(ev, source)
}

// SelfTargetedByASpell — "when this creature becomes the target of a
// SPELL" (Departed Deckhand, Spiketail Drakeling's cousins).
//
// Not the same condition as `Self` on EventBecomesTarget, which is
// "a spell or ability": the event is emitted for both and carries no
// discriminator, so the spell half is read off the stack the way
// Gargos reads it. Firing on abilities too would make a card with
// this printed DRAWBACK strictly worse than printed, which is the
// same #259 rule pointed the other way.
func SelfTargetedByASpell(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventBecomesTarget || ev.CardID != source.InstanceID {
		return false
	}
	return B40TargetedByASpell(ev, g)
}

// DealAmountFromParamsToFirstTarget is the Effect body for "…deals
// that much damage to target X", where the amount was computed once
// at trigger time and carried on item.Params.Amount by a fill-in
// Build — Kaervek the Merciless's spell mana value, All Will Be One's
// counters placed — rather than baked into a per-instance closure. A
// target that left in response (CR 608.2b) leaves the ability to do
// nothing rather than error.
func DealAmountFromParamsToFirstTarget(g *game.Game, item *game.StackItem) error {
	if len(item.Targets) == 0 {
		return nil
	}
	return DealDamage{Source: item.SourceCardID, Target: item.Targets[0].ID, Amount: item.Params.Amount}.Apply(NewContext(g, item))
}

// PutChosenTargetOnTopOfLibrary is the Effect body behind "put target
// <card> from your graveyard on top of your library" — Mystic
// Sanctuary's instant or sorcery, Mortuary Mire's creature. It tucks
// the chosen target to the top of its owner's library through the
// shared exit primitive, so a commander card gets the CR 903.9 offer
// on the way. A target that left in response (CR 608.2b) is skipped
// rather than errored.
func PutChosenTargetOnTopOfLibrary(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		return g.TuckToLibraryForEffect(t.ID, false)
	}
	return nil
}

// WheneverEnchantedCreatureAttacks — "Whenever enchanted creature
// attacks" (also equipped: the attachment relation is the same). The
// trigger belongs to the ATTACHMENT, so "you" is the Aura's
// controller (CR 109.5), however the creature is controlled.
func WheneverEnchantedCreatureAttacks(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return AttachedCreatureAttacked(ev, source)
	}, label, effect)
}

// WhenEnchantedCreatureDies — "When enchanted creature dies" (also
// equipped). It is harvested while the attachment is still attached —
// the dies event is emitted before the state-based action that puts a
// fallen-off Aura into the graveyard — and reads the trigger off
// item.Trigger.Event.CardID, the creature that died.
func WhenEnchantedCreatureDies(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return EquippedCreatureDied(ev, source)
	}, label, effect)
}

// AnotherNontokenCreatureOfTypeEnteredUnderYourControl — "whenever
// another nontoken <type> you control enters" (Lathliss, Miirym). A
// changeling counts as every type, and a token of the type does not
// trigger it.
func AnotherNontokenCreatureOfTypeEnteredUnderYourControl(subtype string) When {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		c, ok := EnteredUnderYourControl(ev, source, g, true)
		// The type is a word of the source's text (CR 612.2, #3984).
		return ok && !c.IsToken() && c.HasSubtype(source.TextSubtype(subtype))
	}
}

// AnotherCreatureOrArtifactYouControlWasPutIntoAGraveyard — "whenever
// another creature or artifact you control is put into a graveyard
// from the battlefield" (Marionette Apprentice). Read from the
// departure (CR 603.10a): the permanent's types and controller are
// the ones it had on the battlefield, so a crewed Vehicle counts as a
// creature and a stolen creature counts for whoever controlled it as
// it died. A token counts; it is put into a graveyard before it
// ceases to exist.
func AnotherCreatureOrArtifactYouControlWasPutIntoAGraveyard(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	return ev.CardID != source.InstanceID && PermanentYouControlWasPutIntoAGraveyard(ev, source, g, "creature", "artifact")
}

// AnArtifactYouControlWasPutIntoAGraveyard — "whenever an artifact you
// control is put into a graveyard from the battlefield" (Marionette
// Master), the source itself included if it is one.
func AnArtifactYouControlWasPutIntoAGraveyard(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	return PermanentYouControlWasPutIntoAGraveyard(ev, source, g, "artifact")
}

// APermanentYouControlWasPutIntoAGraveyard — "whenever a permanent you
// control is put into a graveyard" (Aetherworks Marvel): any permanent,
// whatever its types, the source itself included.
func APermanentYouControlWasPutIntoAGraveyard(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	return PermanentYouControlWasPutIntoAGraveyard(ev, source, g)
}

// permanentYouControlWasPutIntoAGraveyard is the shared test: a move
// from the battlefield to a graveyard of a permanent that had any of
// `cardTypes` (any permanent, with none given) and was under the
// source's controller's control.
func PermanentYouControlWasPutIntoAGraveyard(ev game.Event, source *game.Card, g *game.Game, cardTypes ...string) bool {
	if ev.Kind != game.EventLTB || ev.NewZone != game.ZoneGraveyard {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	if !ok || LeftUnderControlOf(ev, c) != source.Controller {
		return false
	}
	if len(cardTypes) == 0 {
		return true
	}
	for _, t := range cardTypes {
		if LeftAsType(ev, c, t) {
			return true
		}
	}
	return false
}

// ThisDealtDamageToAnOpponent — the source dealt damage, combat or
// not, to one of its controller's opponents (Thalakos Dreamsower,
// Looter il-Kor's wording).
func ThisDealtDamageToAnOpponent(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventDealDamage || ev.Source != source.InstanceID || ev.Amount <= 0 {
		return false
	}
	p := g.PlayerByIDForEffect(ev.Target)
	return p != nil && PlayerIsAnOpponent(g, source.Controller, p.ID)
}

// AnOpponentCastTheirFirstNoncreatureSpellThisTurn — "Whenever an
// opponent casts their first noncreature spell each turn" (Esper
// Sentinel, Shadow in the Warp). The per-player cast tally is bumped
// before EventCast fires, so the spell that makes the count one is the
// first; spells cast before the source arrived still count.
func AnOpponentCastTheirFirstNoncreatureSpellThisTurn(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventCast || !ActorIsAnOpponent(ev, source, g) {
		return false
	}
	spell, ok := g.LookupCardForEffect(ev.CardID)
	if !ok || spell.IsCreature() {
		return false
	}
	return g.CastTallyFor(ev.Actor).Noncreature == 1
}

// YouCastYourFirstNoncreatureSpellThisTurn — "Whenever you cast your
// first noncreature spell each turn" (Plan for All Outcomes, ADR 0139).
// AnOpponentCastTheirFirstNoncreatureSpellThisTurn with the caster
// being the source's controller; the same tally, bumped before
// EventCast fires.
func YouCastYourFirstNoncreatureSpellThisTurn(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventCast || ev.Actor != source.Controller {
		return false
	}
	spell, ok := g.LookupCardForEffect(ev.CardID)
	if !ok || spell.IsCreature() {
		return false
	}
	return g.CastTallyFor(ev.Actor).Noncreature == 1
}

// YouPlayedACard — "whenever you play a card" (Null Profusion,
// Recycle): you played a land (b20LandPlayed: a land put onto the
// battlefield as a play, Event.Played) or cast a spell (EventCast). A
// copy of a spell is never cast in this engine (CR 707.10: it is put
// on the stack, and the one EventCast site is the cast path), so the
// 2007 ruling's "won't trigger when you play a copy of a card" holds.
func YouPlayedACard(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Actor != source.Controller {
		return false
	}
	return ev.Kind == game.EventCast || B20LandPlayed(ev, g)
}

// WheneverYouPlayACard — "Whenever you play a card".
func WheneverYouPlayACard(label string, effect Effect) game.TriggeredAbility {
	// Its zone moves are lands being played (trig154).
	return LandPlaysOnly(OnAny([]game.EventKind{game.EventCast, game.EventZoneMove}, YouPlayedACard, label, effect))
}

// AtEachOpponentsUpkeep — "At the beginning of each opponent's
// upkeep": the upkeep's player is an opponent of the source's
// controller. The player is read off the trigger's event Actor
// (Viseling, Iron Maiden, Dark Suspicions).
func AtEachOpponentsUpkeep(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventBeginUpkeep, ByAnOpponent, label, effect)
}

// ThisDealtDamageToAPlayer — the source dealt damage, combat or not,
// to any player, its controller included (Entropic Specter's "deals
// damage to a player"). The sibling of ThisDealtDamageToAnOpponent.
func ThisDealtDamageToAPlayer(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventDealDamage || ev.Source != source.InstanceID || ev.Amount <= 0 {
		return false
	}
	return g.PlayerByIDForEffect(ev.Target) != nil
}

// WheneverOneOrMoreOpponentsEachLoseExactly is "Whenever one or more
// opponents each lose exactly N life" (Ob Nixilis, Captive Kingpin;
// #2183, CR 603.2c, CR 120.3a). It reads the TOTAL each opponent lost
// in one simultaneous event batch, not the amount of any one event:
// two creatures dealing 1 combat damage each to one opponent are a
// loss of 2 and do not trigger, while one drain of 1 to each of two
// opponents is one trigger. Damage, life loss and life paid all count
// (they are all CR 119.4 losses), after every replacement: a damage
// doubler turns 1 into 2. The ability fires at most once per batch,
// at the point play moves on, so two separate resolutions are two
// occurrences. See game/life_batch.go.
//
// The per-event condition is only a pre-filter ("an opponent lost
// life"); the exact-N test is the engine's AtBatchEnd condition on the totals.
func WheneverOneOrMoreOpponentsEachLoseExactly(n int, label string, effect Effect) game.TriggeredAbility {
	t := OnAny([]game.EventKind{game.EventChangeLife, game.EventDealDamage},
		func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
			if !PlayerIsAnOpponent(g, source.Controller, ev.Target) {
				return false
			}
			if ev.Kind == game.EventChangeLife && ev.Amount >= 0 {
				return false
			}
			if ev.Kind == game.EventDealDamage && ev.DamageLifeLoss() <= 0 {
				return false
			}
			p := g.PlayerByIDForEffect(ev.Target)
			return p != nil && !p.Eliminated
		}, label, effect)
	t.OncePerBatch = true
	t.AtBatchEnd = &game.BatchEndCondition{OpponentLostExactly: n}
	return t
}

// modifiedCreatureDealtCombatDamageToPlayer is the shared trigger test
// for "whenever a modified creature you control deals combat damage to a
// player".
func ModifiedCreatureDealtCombatDamageToPlayer(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if !CombatDamageToPlayerBy(ev, source.Controller, g) {
		return false
	}
	dealer, ok := g.LookupCardForEffect(ev.Source)
	return ok && B07IsModified(g, dealer)
}

// AnotherCreatureWithPower2OrLessEnteredUnderYourControl is "whenever
// another creature you control with power 2 or less enters" (Marketwatch
// Phantom, Neighborhood Guardian; Mentor of the Meek's condition). The
// power is the entering creature's as it enters, so a face-down 2/2
// counts whatever its front face's power is (CR 708.2a).
func AnotherCreatureWithPower2OrLessEnteredUnderYourControl(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	c, ok := EnteredUnderYourControl(ev, source, g, true)
	return ok && c.IsCreature() && c.CurrentPower() <= 2
}

// ACreatureYouControlWasTurnedFaceUp is "whenever this creature or
// another creature you control is turned face up" (Pyrotechnic
// Performer). The permanent is face up by the time the event is emitted
// (CR 708.8), so its type is its front face's.
func ACreatureYouControlWasTurnedFaceUp(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.Controller == source.Controller && c.IsCreature()
}

// ThisAttackedAlone is "whenever this creature attacks alone" (Intrepid
// Trufflesnout): the source was declared as an attacker and is the only
// creature declared as one (CR 506.5), read through game.AttackedAlone as
// the attack trigger is harvested, after the whole declaration.
func ThisAttackedAlone(ev game.Event, source *game.Card, c game.Characteristic, g *game.Game) bool {
	return ThisAttacked(ev, source, c, g) && game.AttackedAlone(g)
}

// ASourceYouControlDealtNoncombatDamageToAnOpponent — "Whenever a source
// you control deals noncombat damage to an opponent" (Thor, Guardian of
// Midgard; Niv-Mizzet, Visionary). One trigger per damage event; "a source
// you control" is read off the event (b34DamageSourceController: a
// permanent, or the spell still on the stack), and the amount is the
// event's.
func ASourceYouControlDealtNoncombatDamageToAnOpponent(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Combat || ev.Amount <= 0 || !PlayerIsAnOpponent(g, source.Controller, ev.Target) || g.PlayerByIDForEffect(ev.Target) == nil {
		return false
	}
	controller, ok := B34DamageSourceController(ev, g)
	return ok && controller == source.Controller
}

// ADetectiveEnteredOrWasTurnedFaceUp is "whenever [this creature or]
// another Detective you control enters and whenever a Detective you
// control is turned face up" (Perimeter Enforcer, Projektor Inspector),
// one ability on two event kinds (OnAny over EventETB and
// EventTurnedFaceUp). `self` admits this permanent's own entry, whatever
// its types ("this creature or another Detective"). A face-down permanent
// has no creature types (CR 708.2a), so a disguised Detective entering
// does not count and turning it face up does: the permanent is face up
// by the time that event is emitted (CR 708.8). "Detective" is a word of
// the source's text (CR 612.2).
func ADetectiveEnteredOrWasTurnedFaceUp(self bool) When {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		var (
			c  game.Card
			ok bool
		)
		switch ev.Kind {
		case game.EventETB:
			if ev.CardID == source.InstanceID {
				return self
			}
			c, ok = EnteredUnderYourControl(ev, source, g, true)
		case game.EventTurnedFaceUp:
			c, ok = g.LookupCardForEffect(ev.CardID)
			ok = ok && c.Controller == source.Controller
		}
		return ok && c.HasSubtype(source.TextSubtype("Detective"))
	}
}

// YouTappedAnOpponentsCreature is the When for "whenever you tap an untapped
// creature an opponent controls" (Sharae of Numbing Depths, Hylda of the
// Icy Crown, Icewrought Sentry): the EventTapCard of a spell or ability YOU control telling a
// creature of an opponent's to tap (Event.TappedBy, stamped by
// game.TapTargetForEffectBy, emitted only when the creature was untapped,
// CR 701.26a). A tap you cause by cost, attack or mana ability names no
// TappedBy, and a tap an opponent's effect tells them to make of their own
// creature names them, so neither counts, as the printed rulings say.
// Watch game.EventTapCard.
func YouTappedAnOpponentsCreature(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventTapCard || ev.TappedBy == uuid.Nil || ev.TappedBy != source.Controller {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsCreature() && PlayerIsAnOpponent(g, source.Controller, c.Controller)
}

// YouPayLife — "Whenever you pay life" (Font of Agonies, #6234; CR
// 119.4). Watch game.EventChangeLife. True for life the source's
// controller PAID as a cost, whatever paid it (a spell's or ability's
// cost, Phyrexian mana, ward, a "pay N life" choice); never for damage
// or an effect's life loss. "That many" is -ev.Amount, the life that
// actually moved.
func YouPayLife(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return ev.Kind == game.EventChangeLife && ev.LifePayment && ev.Amount < 0 && ev.Target == source.Controller
}

// AnOpponentShufflesTheirLibrary — "Whenever an opponent shuffles their
// library" (Psychic Surgery, Cosi's Trickster; #6215). Watch
// game.EventLibraryShuffled. Every shuffle counts, a search's included,
// and a library of zero or one card too (CR 701.24e).
func AnOpponentShufflesTheirLibrary(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	return ev.Kind == game.EventLibraryShuffled && ActorIsAnOpponent(ev, source, g)
}

// ASpellOrAbilityShufflesALibrary — "Whenever a spell or ability causes
// a player to shuffle their library" (Psychogenic Probe; #6215). Watch
// game.EventLibraryShuffled; "that player" is ev.Actor. The sandbox's
// manual shuffle (game.ShuffleByAction) is no spell or ability, and the
// opening and mulligan shuffles emit no event.
func ASpellOrAbilityShufflesALibrary(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return ev.Kind == game.EventLibraryShuffled && ev.Label == game.ShuffleByEffect && ev.Actor != uuid.Nil
}
