package game

import (
	"log/slog"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics"
)

// events.go holds the per-game event log that the S14+ rules engine
// reads from. Events are emitted by every rules-visible mutation
// (damage dealt, card drawn, zone move, counter placement, spell
// cast / resolved, player eliminated) and appended to Game.Events
// in-order under the write lock. Pull-based — listeners registered
// via RegisterListener see each event synchronously after the
// underlying mutation, and S19+ card-effect triggers will harvest
// matching events from the log rather than being push-fired by
// each mutation site.
//
// The log is append-only per-Game, unbounded for the game's lifetime.
// A typical 30-minute Commander game produces a few thousand events;
// cloned across the 32-frame undo stack that's ~100-150k events in
// memory worst case, well under the per-room budget. Post-game
// cleanup runs on Game.End(), so unbounded growth is a non-issue.
//
// Introduced in S14 sub-PR 1 as infrastructure with zero production
// consumers; sub-PR 3 wires the effect-resolution path to emit, and
// S19 registers the first real listener (trigger harvester).

// EventKind discriminates what the event represents. Keep the set
// tight — it's an enum on the wire (when GameView.events ships in
// sub-PR 3) so every addition is a schema change. All rules-visible
// mutation sites map onto one of these.
type EventKind string

const (
	// EventCast — a spell was cast onto the stack. CardID is the
	// spell; Actor is the caster. OldZone is the zone the card was
	// cast FROM (hand, exile, command, graveyard) and NewZone is
	// always ZoneStack — "whenever you cast a spell from exile"
	// (Appa, Steadfast Guardian) reads OldZone, and CR 601.2a is the
	// reason it has to: the card is on the stack by the time the
	// event fires and carries no memory of where it came from.
	// Added in S22 alongside StackItem.CastFromZone, which is the
	// same fact recorded on the stack item. Amount is the spell's mana
	// value as it was cast, X included (CR 202.3e); zero for a face-down
	// spell.
	EventCast EventKind = "cast"

	// EventResolve — a stack item successfully resolved. For a SPELL,
	// CardID (and Source) is the spell's card. For an ABILITY, CardID
	// is empty — the item has no card on the stack — Source is the
	// ability's source and Label the item's label; the public log
	// names the ability off those two (#1257).
	EventResolve EventKind = "resolve"

	// EventResolutionFinished — a resolution that waited on one of its
	// own prompts has finished (#3613, CR 608.2c, 608.2n). Same fields
	// as the item's EventResolve. EventResolve still fires as the item
	// begins to resolve, because card code finds "the item resolving
	// now" by scanning back to it; when the resolution then pauses, that
	// event is marked LogDeferred and the public log writes its
	// "… resolved" line here instead, after the answer. A resolution
	// that never pauses emits no EventResolutionFinished. See
	// resolution_tail.go.
	EventResolutionFinished EventKind = "resolution_finished"

	// EventFizzle — a spell or ability resolved but did nothing
	// (all targets illegal, or the effect short-circuited). CR
	// 608.2b's "countered by game rules."
	EventFizzle EventKind = "fizzle"

	// EventDealDamage — Amount damage was dealt from Source to Target.
	// Target may be a player or a card (distinguished by whether
	// Target resolves in PlayerByID vs the zone scan). To a player,
	// the life it cost is Event.DamageLifeLoss, not Amount (#2105).
	EventDealDamage EventKind = "deal_damage"

	// EventFight is one creature's participation in a successful fight.
	// Actor is its controller, Source/CardID the fighter, Target its
	// opponent. Both participants share BatchSeq (the first event's Seq),
	// distinguishing separate fights even within one resolution. Emitted
	// before damage, including zero or fully prevented damage; neither
	// event is emitted when either required creature is absent.
	EventFight EventKind = "fight"

	// EventChangeLife — a player's life total changed by Amount
	// (signed). Actor is who caused the change (uuid.Nil for admin
	// / SBA paths that have no single actor).
	EventChangeLife EventKind = "change_life"

	// EventDrawCard — Actor drew CardID. Fires per card, so "draw
	// 3" produces three events.
	EventDrawCard EventKind = "draw_card"

	// EventDiscardCard — Actor discarded CardID.
	EventDiscardCard EventKind = "discard_card"

	// EventCycle — Actor cycled CardID (CR 702.29b): they activated
	// its cycling ability and paid the cost, which discarded it.
	// Source and CardID are both the cycled card, and Amount is the
	// X the cycling cost was announced with (0 when it has none).
	//
	// Emitted AFTER the cost's EventDiscardCard, with the card
	// already in the graveyard, because that is where CR 702.29c
	// puts it for the watchers. Both events fire for one cycling and
	// that is the rule, not double-counting: a "cycles or discards"
	// clause (CR 702.29d) watches one of them, and the discard
	// payoffs in the catalog (Marauding Mako, Scrounging Skyray)
	// watch the other.
	//
	// A watcher on the BATTLEFIELD — Astral Slide, Drake Haven,
	// Fluctuator — sees this through the harvester's ordinary
	// battlefield scan. "When you cycle THIS card" (Magmakin
	// Artillerist) does not, and waits on a zone dimension for
	// triggered abilities: ADR 0062 Decision 7.
	EventCycle EventKind = "cycle"

	// EventSpecialAction — Actor took a CR 116.2 special action on
	// CardID. Label is the action as the card prints it ("Foretell
	// {2}", "Suspend 1—{R}").
	//
	// One event kind for every special action, the way the verb is
	// one verb: the rules group them because their contract is
	// identical, and a payoff that ever cares which one was taken
	// reads Label. Nothing in the catalog watches it today; it is
	// the public log's record that a card left a hand for exile
	// without being cast or discarded, which no other event says.
	//
	// That last sentence was a claim about a line that did not exist
	// until #1021: the log had no arm for this kind, so the table saw
	// the zone move and never the word "Foretell {2}". It is now
	// projected as the `special_action` entry, whose `label` is this
	// event's Label verbatim (protocol.LogSpecialAction).
	//
	// Emitted AFTER the action has been carried out, so the card is
	// already in exile when a watcher sees it. ADR 0062 Decision 4,
	// #658 / #659.
	EventSpecialAction EventKind = "special_action"

	// EventCompanionRevealed — Actor revealed CardID as their companion
	// as the game began (CR 103.2b, ADR 0172 §5). Label is the card's
	// name. One per seat with a companion, in turn order from the
	// starting player. The card stays outside the game; nothing watches
	// this event but the public log.
	EventCompanionRevealed EventKind = "companion_revealed"

	// EventBecomesPlotted — CardID, a card in exile, became plotted
	// (CR 702.170c/d). Actor is the player who plotted it: the owner
	// for the plot special action (CR 702.170a), the resolving item's
	// controller for an effect ("exile target spell. It becomes
	// plotted" — Aven Interrupter plots an OPPONENT's spell, and the
	// actor is Aven's controller, not the spell's owner). Source is
	// what did it: the card itself for the keyword, the effect's
	// source card otherwise.
	//
	// Emitted from Game.PlotExiledCardForEffect, the one function both
	// routes end in, and only once the card is in exile with its
	// permission granted — a card that never landed (a commander whose
	// owner took the CR 903.9 offer) is not plotted and fires nothing.
	// A plain exile never emits it.
	//
	// "When this card becomes plotted" (Longhorn Sharpshooter, Aloe
	// Alchemist) watches it from EXILE — #925's TriggeredAbility.Zones,
	// the zone suspend's triggers watch from — through
	// effects.WhenThisBecomesPlotted. Added for #1382 (ADR 0062
	// amendment 2026-09-24).
	EventBecomesPlotted EventKind = "becomes_plotted"

	// EventMill — Actor milled CardID from the top of their library.
	// Fires per card.
	EventMill EventKind = "mill"

	// EventZoneMove — CardID moved from OldZone to NewZone. The
	// catch-all event for card motion that doesn't fit a more
	// specific kind. Draw / mill / discard / resolve all also
	// produce ZoneMove events — consumers can pick the granularity
	// they care about.
	EventZoneMove EventKind = "zone_move"

	// EventTapCard — CardID was tapped. TapCause says why when the
	// cause is one a card can ask about (TapCauseTeamwork); it is
	// empty for every other tap.
	EventTapCard EventKind = "tap_card"

	// EventUntapCard — CardID was untapped.
	EventUntapCard EventKind = "untap_card"

	// EventAttach fires when an Equipment or Aura becomes attached
	// to a permanent or player (CR 301.5c, CR 303.4). CardID and
	// Source are the attachment; Target is the host. Emitted by
	// AttachForEffect, which is the only writer of Card.AttachedTo
	// outside the state-based action.
	//
	// Label is what the attachment is as it attaches: "Aura",
	// "Equipment" or "Fortification" (CR 303.4, 301.5, 301.6), or empty
	// for any other permanent. AlreadyAttached marks a re-attach to the
	// host it was already on, which does nothing (CR 701.3b). The public
	// log's `attach` line reads both (#4444).
	//
	// An event rather than a bare layerVersion bump because
	// attachment has more consumers than the layer engine — "becomes
	// attached" triggers read it, and the replay log and public game
	// log both want it greppable. Added in S24 (ADR 0036 decision 7).
	EventAttach EventKind = "attach"

	// EventUnattach is the other half: the link broke. Emitted by
	// UnattachForEffect and by the CR 704.5m/n state-based action,
	// in the latter case BEFORE an illegally attached Aura is routed
	// to its owner's graveyard, so a listener still sees what it was
	// attached to. Added in S24.
	EventUnattach EventKind = "unattach"

	// EventAttachSkipped — an effect tried to attach something and
	// CR 701.3b's "the attachment doesn't happen" applied: the
	// attachment is not on the battlefield (its equip was activated
	// and it was sacrificed in response), the host is not, or the two
	// are the same permanent. CardID and Source are the would-be
	// attachment, Target the would-be host, and Label says which of
	// the three it was.
	//
	// Deliberately NOT EventEffectError, for the reason
	// EventPendingChoiceDropped is not one: nothing failed. An equip
	// whose Equipment has left still RESOLVES and simply does nothing
	// (CR 608.2, CR 702.6a), and reporting that as an effect error
	// both misreads the rule and fails the catalog soak, which treats
	// any effect error as a bug. The breadcrumb stays because a
	// silent no-op is undebuggable; it produces no public log
	// entry.
	// #812.
	EventAttachSkipped EventKind = "attach_skipped"

	// EventEntryRefused — an object was about to enter the battlefield
	// and an entry restriction forbade it (#1985, entry_gate.go: "Lands
	// can't enter the battlefield", "creature cards in graveyards can't
	// enter the battlefield"), so the move did not happen (CR 101.2).
	// CardID is the object (a created token's staged ID), OldZone where
	// it stays (empty for a token, which is never created), Source the
	// permanent whose static refused it, and Label that static's clause
	// and name.
	//
	// A quiet breadcrumb, not EventEffectError, for the reason
	// EventAttachSkipped is not one: nothing failed.
	EventEntryRefused EventKind = "entry_refused"

	// EventControlChanged — CardID changed controller (CR 613.1b).
	// Actor is the player who GAINED control, Target the player who
	// LOST it; Source is the card whose effect took it, and is
	// uuid.Nil when control REVERTED because the effect ended (the
	// baseline is nobody's effect — Act of Treason's creature going
	// home at cleanup).
	//
	// Emitted from the one materialise step at the end of the layer
	// recompute (materialiseControlLocked), which is where the delta
	// is known: control is layer 2's output, so a gain, an exchange,
	// an expiry and a Mind Control being destroyed are all the same
	// event from the same place. It rides the batch that was open
	// when the pass ran, so an exchange (CR 701.12) is two events in
	// one batch. Added for #930.
	EventControlChanged EventKind = "control_changed"

	// EventSpellControlChanged — the SPELL CardID changed controller
	// on the stack (ADR 0104, #1745; CR 611.1, CR 613.1b). Actor is
	// the player who GAINED control, Target the player who LOST it,
	// Source the object whose effect did it (uuid.Nil when control
	// reverted because the effect ended — a thief leaving the game).
	//
	// Its own kind rather than EventControlChanged on purpose: every
	// watcher of that kind is about a PERMANENT ("an opponent gains
	// control of a permanent you own", "when you lose control of
	// this"), and a spell reaching them would be read as one. Emitted
	// from the stack step of the layer pass, after the store, exactly
	// as EventControlChanged is (#930).
	EventSpellControlChanged EventKind = "spell_control_changed"

	// EventCounterPlaced — a counter of Label (see CounterKind /
	// KnownCardCounters) was placed on or removed from a card.
	// TARGET names the card — not CardID, which this one leaves
	// unset — and Amount is the count of that kind on it AFTER the
	// change, so a placement and a removal are the same event with a
	// different number and neither carries the delta.
	//
	// ACTOR is the player who PUT the counters. Every placement names
	// one since #3942 (counter_placer.go): the controller of the
	// resolving spell or ability, the source's controller for a
	// CR 120.3d damage result, the proliferating player for CR 701.34,
	// the payer of a cost, the activator of a mana ability, the
	// controller of a permanent entering with counters (CR 122.6a), the
	// seat making a sandbox edit. A REMOVAL (a lower Amount) names
	// nobody, and neither does the CR 704.5q cancel. SOURCE is the card
	// whose effect or damage placed them, when known. A "whenever YOU
	// put" reader reads Actor (ADR 0056 Decision 5).
	//
	// Fires on AddCounter and on the SBA +1/+1 / -1/-1 cancel. The
	// public log narrates it as the `counters` entry, for every kind
	// but the two that are already a line somewhere else — see
	// protocol.counterKindIsNarrated (#1021).
	EventCounterPlaced EventKind = "counter_placed"

	// EventPlayerCounterPlaced — a counter of Label was placed on or
	// removed from a PLAYER. Target is the player, Actor the placer
	// (uuid.Nil when unknown), Source the card whose effect or damage
	// placed them, and Amount is THE SIGNED DELTA THAT LANDED — +3 for
	// three poison counters, -1 for one removed, and never zero,
	// because a placement that moves nothing emits nothing.
	//
	// A SEPARATE KIND from EventCounterPlaced, deliberately. The
	// card-counter trigger helpers compare ev.Target against card IDs
	// and walk the log backwards by Label to recover a delta
	// (batch33_helpers.go, batch12_helpers.go); a player UUID carrying
	// the label "poison" must never reach them, and one kind for both
	// would put it there.
	//
	// It carries the DELTA where the card event carries the new total,
	// which is the other half of the same lesson: the card event's
	// post-change total is exactly what forced three helpers to walk
	// the log backwards to find out how many counters had been placed.
	// The total is on Player.Counters for anyone who wants it.
	//
	// The layer listener bumps on it unconditionally (layer_listener.go):
	// a "corrupted" static reading an opponent's poison count, or a
	// "+1/+1 for each poison counter your opponents have", is a layer
	// input, and player counters change rarely enough that a gate would
	// save nothing measurable and go stale.
	//
	// ADR 0056 Decision 5. Its public log line — "Alice got 3 poison
	// counters (7/10)" — is Decision 6 and lands with the client PR;
	// until then it is a deliberate silence, recorded in
	// protocol.silentEventKinds.
	EventPlayerCounterPlaced EventKind = "player_counter_placed"

	// EventTokenCreated — a token was created under Actor's control.
	// CardID is the new instance.
	EventTokenCreated EventKind = "token_created"

	// EventCopyApplied — a CR 707 copy effect landed on CardID,
	// copying Source. Emitted as the permanent enters, between the
	// push and the zone-move / ETB events, so the log reads
	// "Clone entered as a copy of Llanowar Elves" in the order it
	// happened. Added in S16.5 (#159).
	EventCopyApplied EventKind = "copy_applied"

	// EventWarpExiled — a card was exiled because it was warped (CR 702.185a,
	// Frie, Displaced in Time): the delayed end-step exile of a permanent cast for
	// its warp cost, once the card has reached exile. Actor is the player who
	// warped it (the permanent's controller), CardID the exiled card. Emitted only
	// by the warp exile (alternative_cost.go warpExile), and only when the card
	// really landed in exile; the permission that lets its owner recast it has
	// been stamped by then. Added for S82 gap7 batch f058 (#6479).
	EventWarpExiled EventKind = "warp_exiled"

	// EventSpellCopied — a spell was COPIED (CR 707.10): the copy is a
	// new spell on the stack that was created, not cast, so it fires no
	// EventCast. Actor is the copy's controller, CardID is the copy and
	// Source the spell it copies. It exists for "whenever you cast OR
	// COPY an instant or sorcery spell" (magecraft, effects.Magecraft:
	// Extus, Oriq Overlord, Archmage Emeritus, Storm-Kiln Artist,
	// Sedgemoor Witch, #2090), which watches this beside EventCast. A
	// copy of a card CAST from another zone (CR 707.12) is cast and emits
	// EventCast only. A copy of an ABILITY (CR 707.10) is not a spell and
	// emits nothing here. Emitted by createSpellCopyLocked, after the
	// copy is on the stack. The log says nothing: the copy is on the
	// stack the table is looking at.
	EventSpellCopied EventKind = "spell_copied"

	// EventStorm — a storm trigger resolved and settled on its count
	// (CR 702.40a). Actor is the player who cast the storm spell,
	// Source and CardID are that spell, and Amount is how many other
	// spells were cast before it this turn — which is how many copies
	// the trigger is about to create, and is zero for the turn's
	// first spell.
	//
	// It exists because nothing else says the number. A spell COPY is
	// created and not cast, so createSpellCopyLocked deliberately
	// emits no EventCast (CR 707.10) and emits nothing else either;
	// and the ability's own EventResolve names the ability ("Grapeshot
	// — storm resolved", #1257) but not the count. The table would
	// otherwise watch N Grapeshots appear from nowhere
	// with nothing written down about why there are N. The count is
	// the card, so it gets a line — the same argument saga chapters
	// and Class levels get theirs. See ADR 0086 Decision 5.
	//
	// Emitted once per storm trigger, by StormCountForEffect
	// (storm.go), as the trigger resolves and before the first copy
	// is created. Nothing watches it.
	EventStorm EventKind = "storm"

	// EventSearchLibrary — Actor searched a library; Target names
	// WHOSE library it was. The two agree for an ordinary tutor, but
	// not for Bribery-style search of another player's library
	// (#1230) — Target is what tells "an opponent searched THEIR
	// library" (Actor == Target) apart from "an opponent searched
	// YOUR library" (Target == the watcher, Actor someone else),
	// which #1335 found EventSearchLibrary could not do at all before
	// this. Reserved for S14 catalog effects that fire
	// SearchLibrary; the log entry is the "you searched your library"
	// trigger source that S19 listens for (Panoptic Mirror,
	// Archivist of Oghma, etc.).
	EventSearchLibrary EventKind = "search_library"

	// EventLibraryShuffled — Actor's library was shuffled (#6215;
	// CR 701.24a). One event per library per shuffle, even of a library
	// of zero or one card (CR 701.24e), so simultaneous shuffles trigger
	// once each (CR 701.24f). Label is ShuffleByEffect when a spell or
	// ability caused it (a search's shuffle, "shuffle your library",
	// "can't search" with its shuffle still owed) and ShuffleByAction for
	// the sandbox's manual shuffle; the opening-hand and mulligan
	// shuffles emit none. Psychogenic Probe, Psychic Surgery and Cosi's
	// Trickster watch it.
	EventLibraryShuffled EventKind = "library_shuffled"

	// SearchShuffledLabel is the Label on an EventSearchLibrary whose
	// search also shuffled the library, so the log can say both. It is
	// not "shuffle": that label is a plain shuffle with no search, which
	// the search triggers ignore (AnOpponentSearchesTheirOwnLibrary).
	SearchShuffledLabel = "search_shuffled"

	// EventCounterSpell — a stack item was countered (spell or
	// ability). Source is the counter itself; Target is the
	// countered item's ID. Routed to owner's graveyard by default,
	// or another zone per the counter's destination.
	EventCounterSpell EventKind = "counter_spell"

	// EventConcede — Actor conceded the game. Precedes the
	// EventPlayerEliminated (Label "concede") the concession causes;
	// the public log projects only that one, so a concession is one
	// line (ADR 0057 Decision 1).
	EventConcede EventKind = "concede"

	// EventPlayerEliminated — Actor left the game. The single
	// terminating event for a player's participation in the game.
	// Label is the game.LossCause ("life", "empty_draw", "poison",
	// "commander_damage", "effect", "concede", "draw", "team"); Source
	// and CardID name the object whose effect made them lose, for an
	// "effect" loss (ADR 0057 Decisions 1 and 7). Target is, for "team",
	// the teammate whose loss took them out (#9351). Amount is their life total as the
	// turn began (#6164, LifeAsTurnBeganForEffect).
	EventPlayerEliminated EventKind = "player_eliminated"

	// EventGameOver — the game ended with a result (ADR 0057
	// Decision 5). Actor is the winner (uuid.Nil for a draw); Label is
	// the outcome cause ("last_standing", "effect", "all_lost");
	// Source and CardID name the object whose effect won the game, for
	// an "effect" win. Not emitted by Game.End(), which records no
	// result.
	EventGameOver EventKind = "game_over"

	// EventWinPrevented — an effect said Actor wins the game, and a
	// "can't win the game" gate stopped it (CR 104.2b, CR 104.3 —
	// an opponent's Platinum Angel). Source and CardID are the object
	// whose effect would have won; Target is the gate's source (a
	// permanent, or the spell that granted a "this turn" gate). The
	// game goes on, and nothing is remembered for later. Once per
	// prevented win (ADR 0057 Decision 7).
	EventWinPrevented EventKind = "win_prevented"

	// EventETB — a permanent entered the battlefield. CardID is the
	// new permanent. Distinct from ZoneMove so listeners can key
	// off of ETB specifically without pattern-matching the zone
	// fields. EnteredFrom / EnteredFromOwner name where it came from
	// ("" for a token or a spawned card), CR 603.6a, so "enters from a
	// graveyard" can be read (ADR 0113 amendment 2026-10-08).
	EventETB EventKind = "etb"

	// EventLTB — a permanent left the battlefield (any reason).
	// NewZone carries the destination zone so listeners can tell a
	// "dies" (NewZone == ZoneGraveyard) apart from a bounce
	// (ZoneHand), exile (ZoneExile), or library tuck (ZoneLibrary).
	// CR 700.4: a permanent "dies" only when it goes to the
	// graveyard from the battlefield — a dies-trigger must gate on
	// ev.NewZone == ZoneGraveyard, not merely on EventLTB. Added in
	// S19 sub-PR 4.
	EventLTB EventKind = "ltb"

	// EventScry — Actor finished a scry (CR 701.22). Emitted after
	// the cards have been put back, with Amount = how many went to
	// the bottom, so a "whenever you scry" payoff sees a completed
	// scry rather than an in-flight one. Source is the card that
	// scried. A scry of an empty library is emitted too, with both
	// counts zero (CR 701.22d: "even if some or all of those actions
	// were impossible"); a scry 0 is not (CR 701.22b).
	//
	// LookedAt is the SIZE of the scry — the "2" in "scry 2" — and
	// Amount is what moved. They are two different numbers and the
	// log says both; see the field.
	EventScry EventKind = "scry"

	// EventSurveil — Actor finished a surveil (CR 701.25). Same
	// shape as EventScry: emitted after the cards have been put
	// back, with Amount = how many went to the GRAVEYARD (not the
	// bottom — surveil has no bottom leg), so a "whenever you
	// surveil" payoff sees a completed surveil, and LookedAt = the
	// size of the surveil. Source is the card that surveilled. An
	// empty library and a surveil 0 are read as for EventScry (CR
	// 701.25c, 701.25d).
	//
	// Deliberately a distinct kind from EventScry rather than a
	// flag on it: the two are different keywords with different
	// payoffs, and a card that cares about surveil must not fire on
	// an ordinary scry. Added in S22.
	EventSurveil EventKind = "surveil"

	// EventDiscover — Actor finished a discover (CR 701.57b). Source
	// is the card that discovered, Amount is N, and CardID is the
	// discovered card (CR 701.57c), or uuid.Nil when the walk found
	// none. "Whenever you discover" (Curator of Sun's Creation) reads
	// it, and Amount is Curator's "the same value".
	//
	// Emitted when the discovered card's fate is settled, which is
	// when the process is complete (ADR 0099 §5): after it reaches a
	// hand on a decline or on the pass that closes its grant, and
	// right after the EventCast of the spell that used the grant. That
	// last one is why it is not emitted at the prompt's answer: a
	// "whenever you discover" trigger goes on the stack ABOVE the
	// discovered spell and resolves first, as in paper. A walk that
	// found nothing, and a discoverer who has left, emit it at once —
	// CR 701.57b's "even if some or all of those actions were
	// impossible".
	//
	// Its own kind rather than a flag on EventKeywordAction, for the
	// reason EventSurveil gives: a discover payoff must not fire on a
	// scry.
	EventDiscover EventKind = "discover"

	// EventManifestDread — Actor finished a manifest dread
	// (CR 701.62a, ADR 0082's 2026-10-07 amendment). Source is the
	// permanent or spell that asked. CardID is the permanent that
	// entered face down (uuid.Nil if none did) and Target is the card
	// put into Actor's graveyard "this way" (uuid.Nil if none was),
	// so "whenever you manifest dread, put a card you put into your
	// graveyard this way into your hand" (Paranormal Analyst) reads it
	// straight off the event.
	//
	// Emitted once, after both moves have settled. Not emitted when
	// the library showed no cards, because no manifest dread happened.
	//
	// Its own kind rather than a flag on an ordinary manifest: a card
	// that cares about manifest dread must not fire on a plain
	// manifest of the top card (Cloak, Manifest), which is a
	// different keyword action.
	EventManifestDread EventKind = "manifest_dread"

	// EventSacrifice — a permanent was sacrificed (CR 701.21):
	// its controller moved it to the graveyard as a cost or as
	// part of an effect's instruction. Emitted immediately BEFORE
	// the zone move, so a listener sees the permanent still on the
	// battlefield; the ordinary EventLTB (NewZone == ZoneGraveyard)
	// follows, which means a sacrificed creature fires dies-triggers
	// too. Actor is the sacrificing player (the controller), CardID
	// the permanent.
	//
	// Sacrifice is NOT destruction: it ignores indestructible
	// (CR 702.12b) and regeneration (CR 701.19a), and "if a creature
	// would die" replacements that key on destruction don't see it —
	// the exit it takes carries no Destruction flag (#667). Aristocrats payoffs ("whenever
	// you sacrifice a permanent") watch this kind; "whenever a
	// creature dies" payoffs watch EventLTB as before. Added in S21
	// sub-PR 1.
	EventSacrifice EventKind = "sacrifice"

	// EventRegenerated — a regeneration shield replaced a destruction
	// (CR 701.19a). Emitted by the engine built-in that owns the rule
	// (regeneration.go), AFTER the shield has been spent and the
	// permanent has been tapped, cleaned of damage and taken out of
	// combat, and INSTEAD of the destruction: nothing left the
	// battlefield, so there is no EventZoneMove and no EventLTB, and
	// no dies-trigger fires.
	//
	// Actor is the permanent's controller, CardID and Source the
	// permanent itself. Nothing in the catalog watches it yet — it is
	// here because a regeneration is a thing that HAPPENED and the
	// game log has to be able to say so, and because "whenever a
	// permanent is regenerated" is a printed wording.
	//
	// It is NOT emitted when a shield is created: creating one changes
	// nothing a player can observe except the shield count itself,
	// which the wire carries on the card. Added in #667.
	EventRegenerated EventKind = "regenerated"

	// EventAttack — CardID was declared as an attacker. Actor is the
	// attacking creature's controller; Target is the player it is
	// attacking. Fires once per attacking creature, the way
	// EventDrawCard fires per card: a three-creature alpha strike
	// produces three events, so "whenever a creature you control
	// attacks" (Hellrider) triggers three times rather than once with
	// a count. Cards printed as "whenever one or more creatures you
	// control attack" therefore over-fire — the same "one or more" batching
	// gap EventETB already has, and no card in the catalog has that
	// wording.
	//
	// Emitted from commitAttackDeclarationLocked — the lock-in, not
	// the click (#859). CR 508.1 makes declaring attackers ONE
	// turn-based action, so the sandbox's per-creature
	// DeclareAttacker verb only stages the attack; nothing is
	// announced until the declaration is complete, which is the first
	// priority boundary of the declare-attackers step — still inside
	// that step and still before blockers exist. A creature
	// re-pointed at a different defender before that boundary
	// therefore announces ONCE, naming the defender it ends on, and a
	// creature re-pointed after it is not announced again at all
	// (CR 508.1: a creature is declared as an attacker once).
	//
	// A permanent PUT onto the battlefield attacking (CR 506.3c —
	// Parhelion II's Angels, Adeline's Humans, Legion Loyalty's
	// myriad copies) was never declared and gets no event; see
	// CreateTokensAttackingForEffect.
	//
	// Target is the DEFENDER: a player since S22, and since S27 a
	// planeswalker or a battle too (CR 506.2, 508.1d) —
	// classifyAttackTargetLocked is what widened it. Consumers that
	// want "the defending player" behind a planeswalker or battle go
	// through DefendingPlayerForAttackForEffect.
	//
	// Combat STATE is older and separate: DeclareAttacker stamps
	// Card.AttackingTarget and ClearCombat wipes it, so a spell that
	// reads the board at resolution (Aetherize) needs no event. This
	// kind exists for triggers, which need the moment rather than the
	// state. Added in S22.
	EventAttack EventKind = "attack"

	// EventExert — a permanent was exerted (CR 701.43a, ADR 0130 §1).
	// Actor is the player who exerted it, whose next untap step it
	// won't untap during; CardID and Source are the permanent. Target
	// is the attack target when it was exerted as it attacked
	// (CR 701.43d), and uuid.Nil when it was exerted to pay a cost —
	// which is how a linked "when you do" trigger (CR 607.2h) tells
	// the two apart.
	//
	// Emitted only by exertLocked. An exert as it attacks is paid by
	// commitAttackDeclarationLocked as the declaration locks in, ahead
	// of the EventAttacks of the same declaration and in the same
	// event batch, so its triggers go on the stack with the attack
	// triggers (CR 508.1j, 508.1m).
	EventExert EventKind = "exert"

	// EventEnlist — a creature enlisted another creature (CR 702.154c,
	// #5658): the cost of its enlist ability was paid by tapping the
	// other creature. Actor is the attacking player; CardID and Source
	// are the attacker that enlisted; Target is the enlisted creature.
	//
	// Emitted only by payEnlistLocked, as the declaration locks in,
	// ahead of the EventAttacks of the same declaration and in the same
	// event batch (CR 508.1j, 508.1m). The enlisted creature's own
	// EventTapCard precedes it.
	EventEnlist EventKind = "enlist"

	// EventAttackTaxPaid — an attack declaration paid its CR 508.1h
	// cost to one taxing permanent (#5271): Propaganda's, Ghostly
	// Prison's, Windborn Muse's "can't attack you unless their
	// controller pays {2}". Actor is the player who paid, Target the
	// defending player, Source and CardID the permanent whose clause
	// charged (for a tax with a duration, attack_tax_duration.go, the
	// card that made it), and Label what that permanent charged this
	// payment, e.g. "{2}{2}" for two creatures.
	//
	// Emitted only by payAttackTaxLocked, after the payment succeeds:
	// one event per (defending player, taxing permanent) pair, so a
	// board with two taxes says both. A refused declaration paid
	// nothing and emits nothing. A log breadcrumb, watched by nothing.
	EventAttackTaxPaid EventKind = "attack_tax_paid"

	// EventForage — a player foraged (CR 701.61a, #5184): exiled three
	// cards from their graveyard or sacrificed a Food, as a cost, an
	// additional cost or an effect's "you may forage". Actor is the
	// player who foraged, Source the card whose cost or effect it paid.
	// The exiles and the sacrifice emit their own events first; this one
	// is the keyword action, which "whenever you forage" (Corpseberry
	// Cultivator) watches.
	//
	// Emitted only by noteForageLocked (forage.go).
	EventForage EventKind = "forage"

	// EventProliferate — a player proliferated (CR 701.34a, #5653): one
	// proliferate is finished, its choice made and every counter it gave
	// placed. Actor is the player who proliferated, Source the card whose
	// effect it was. One event per proliferate, so "proliferate twice"
	// raises two, each after its own counters, and also for a
	// proliferate that chose nothing or had nothing to choose: the
	// player still proliferated. Not raised for a proliferate a
	// replacement took away entirely. The counters emit their own events
	// first; this one is the keyword action, which "whenever you
	// proliferate" (Ezuri, Stalker of Spheres) watches.
	//
	// Emitted only by noteProliferateLocked (proliferate_keyed.go).
	EventProliferate EventKind = "proliferate"

	// EventCollectEvidence — a player collected evidence (CR 701.59a,
	// #5223): exiled cards from their graveyard with the total mana value
	// a collect evidence N or X asked for, as an optional additional cost
	// to cast a spell, an activated ability's cost or a resolving
	// effect's "you may collect evidence". Actor is the player, Source the
	// card whose cost or effect it was, CardIDs the exiled cards in the
	// order named, and Amount their total mana value. One event per
	// collection, also for collect evidence 0 with no card exiled
	// (Incinerator of the Guilty's ruling: "whenever you collect
	// evidence" still triggers). The exiles emit their own events first;
	// this one is the keyword action, which "whenever you collect
	// evidence" (Evidence Examiner, Surveillance Monitor) watches.
	//
	// Emitted only by noteCollectEvidenceLocked (collect_evidence.go).
	EventCollectEvidence EventKind = "collect_evidence"

	// EventWaterbend — a player waterbent (CR 701.67c, #5276): paid a
	// waterbend cost, however they paid it, as part of a spell's total
	// cost, an activated ability's cost or a resolving "unless they pay".
	// Actor is the player, Source the card whose cost it was. One event per
	// waterbend cost paid. The taps and the mana emit their own events
	// first; this one is the keyword action, which "whenever you waterbend"
	// (Avatar Aang) watches.
	//
	// Emitted only through noteBendLocked (bending.go).
	EventWaterbend EventKind = "waterbend"

	// EventEarthbend — a player earthbent (CR 701.66b, #5276): the delayed
	// "return it to the battlefield tapped" trigger of an earthbend was
	// created. Actor is the player who earthbent, Source the card whose
	// effect it was. Raised after the land is animated; the counters
	// follow. "Whenever you earthbend" (Avatar Aang) watches it.
	//
	// Emitted only through noteBendLocked (bending.go, earthbend.go).
	EventEarthbend EventKind = "earthbend"

	// EventFirebend — a player firebent (CR 702.189b, #5276): a firebending
	// ability they control resolved, whatever mana it added (none at X =
	// 0). Actor is the ability's controller, Source its source. "Whenever
	// you firebend" (Avatar Aang) watches it.
	//
	// Emitted only through noteBendLocked (bending.go), by the firebending
	// ability's own effect.
	EventFirebend EventKind = "firebend"

	// EventAirbend — a player airbent (CR 701.65b, #5276): exiled one or
	// more objects as the result of an airbend instruction. Actor is the
	// player who airbent, Source the card whose effect it was, CardIDs the
	// cards that landed in exile. One event per instruction, after the
	// exile; none when nothing was exiled. "Whenever you airbend" (Avatar
	// Aang) watches it.
	//
	// Emitted only through noteBendLocked (bending.go), by the airbend
	// primitive's continuation.
	EventAirbend EventKind = "airbend"

	// EventBecomesTarget — an object or player became the target of
	// a spell or ability (CR 115.3). Actor is the controller of the
	// spell / ability, Source is its source card, Target is the
	// thing that was targeted, and CardID repeats Target when the
	// target is a card (uuid.Nil when it is a player) so a consumer
	// can tell the two apart without a zone scan.
	//
	// Fires once per target SLOT at the moment the targets are
	// chosen (CR 601.2c for a spell, 602.2b for an activated
	// ability, 603.3d for a triggered one) — which is the moment the
	// printed clause names, and is deliberately NOT resolution:
	// "becomes the target" still fires for a spell that is later
	// countered, and the triggers it produces go on the stack ABOVE
	// that spell. That ordering is the whole point of Monk Gyatso:
	// his trigger resolves first and removes the creature, so the
	// spell that targeted it fizzles.
	//
	// A two-target spell emits two events; a spell that targets the
	// same object twice (AllowSame) likewise emits two, matching CR
	// 115.3's per-instance-of-the-word-"target" reading.
	//
	// Copies and changed targets emit this event too. Only a qualifying
	// announcement carries CrimeCommitted (CR 700.13).
	//
	// Added in S22 for Monk Gyatso; "becomes the target of a spell
	// or ability" is a common Commander clause and this is the only
	// event that can serve any of it.
	EventBecomesTarget EventKind = "becomes_target"

	// EventTrigger — a triggered ability was announced onto
	// PendingTriggers. Legacy (manual) announce goes through
	// AnnounceTrigger in S13.1; S19's auto-announce will flow
	// through here too. The event lets listeners observe trigger
	// creation without having to poll PendingTriggers.
	//
	// Two shapes, and the public log tells them apart (ADR 0119 §5).
	// A TRIGGER (queueHarvestedTriggerLocked, AnnounceTrigger) carries
	// its source in Source and its label in Label, and no CardID. An
	// ACTIVATION's breadcrumb (activated.go) carries the source in both
	// Source and CardID, and no label; it gets no `trigger` line.
	EventTrigger EventKind = "trigger"

	// EventTriggerPlaced — a triggered ability was put onto the stack
	// by the CR 603.3b drain (drainPendingTriggersAPNAPLocked). Actor is
	// the ability's controller, Source its source object, StackItemID
	// the item now on the stack and Label its label.
	//
	// EventTrigger's watchable twin (#4050, #4092). EventTrigger is the
	// "an item reached PendingTriggers" breadcrumb and the harvester
	// refuses to walk it, so nothing could trigger on a triggered
	// ability at all. This kind is emitted once per item, in placement
	// order, after the WHOLE batch is on the stack — the moment ward's
	// EventBecomesTarget is announced (announcePlacedTargetsLocked) — so
	// an ability it triggers lands on a fresh PendingTriggers and goes on
	// the stack ABOVE the ability it watched, whichever seat controls it.
	// That is the printed answer for Aboleth Spawn ("will always go on
	// the stack on top of the entering creature's triggered ability that
	// caused it to trigger", 2022-06-10 ruling).
	//
	// It cannot loop by itself: a watcher's own trigger is placed in turn
	// and emits this event, but a watcher that reads the placed item's
	// triggering event (StackItem.Trigger) finds an EventTriggerPlaced
	// there, not the event it filters on. A COPY of an ability is created
	// rather than placed (CR 707.10a, ability_copy.go) and emits nothing.
	//
	// Emitted only while a permanent on the battlefield watches it
	// (triggerPlacedWatchedLocked), so a table without one keeps the
	// event log it had before the kind existed.
	EventTriggerPlaced EventKind = "trigger_placed"

	// EventTriggersOrdered — the CR 603.3b drain put a seat's batch of
	// two or more simultaneous triggers on the stack in the order they
	// triggered without asking that seat (#6697). Actor is the seat,
	// Amount how many triggers, Call why: TriggersOrderedIndependent
	// (the order cannot change the game: identical copies, an
	// all-prowess batch, a pairwise-independent batch) or
	// TriggersOrderedNever (the seat's trigger-order mode is "never").
	// A batch the seat ordered, by hand or by a remembered order, emits
	// none. Under shared team turns a team's batch can hold its other
	// player's triggers too (CR 805.7); Target is then that player, and
	// uuid.Nil otherwise (#10041). Projected to the public log as
	// LogTriggersOrdered. It names
	// no card, so nothing on it is redacted.
	EventTriggersOrdered EventKind = "triggers_ordered"

	// EventTargetsChosen — a player chose one or more targets for a
	// spell or ability (#6228, Psychic Battle's "whenever a player
	// chooses one or more targets"). Once per choosing, not per target:
	// emitted beside the EventBecomesTarget fan-out when a cast, an
	// activation or a triggered ability's placement announces targets
	// (CR 601.2c, CR 602.2b, CR 603.3d), and when an effect changes the
	// targets of a spell or ability (CR 115.7), each slot changed being
	// one choosing. Actor is the player who chose (the item's controller
	// for an announcement, the retargeting effect's chooser for a
	// change), Source the item's source object, StackItemID the item.
	// On a change, SourceName is the name of the object whose effect
	// changed the targets, as it was then ("Changing targets this way
	// doesn't trigger abilities of permanents named Psychic Battle");
	// empty on an announcement and on a change no named object made.
	//
	// Emitted only while a permanent on the battlefield watches it
	// (battlefieldWatchesLocked), like EventTriggerPlaced, so a table
	// without one keeps the event log it had before the kind existed.
	EventTargetsChosen EventKind = "targets_chosen"

	// EventAbilityCopied — a copy of an activated or triggered ability
	// was put onto the stack (CR 707.10, createAbilityCopyLocked). Actor
	// is the copy's controller, Source the object the ability came from
	// and StackItemID the COPY now on the stack.
	//
	// The twin of EventSpellCopied for an ability, and the third way an
	// ability reaches the stack beside EventActivateAbility and
	// EventTriggerPlaced: "whenever a spell or ability is put onto the
	// stack" (Grip of Chaos, #4050) counts a copy, which is created and
	// not cast, activated or triggered (CR 707.10a), so none of the other
	// kinds fire for it. It is NOT EventTriggerPlaced on purpose: a copy
	// carries the original's triggering event (StackItem.Trigger), so a
	// watcher that filters a placed trigger by its cause (Aboleth Spawn)
	// would copy the copy forever.
	//
	// Emitted only while a permanent on the battlefield watches it
	// (battlefieldWatchesLocked), like EventTriggerPlaced, so a table
	// without one keeps the event log it had before the kind existed.
	EventAbilityCopied EventKind = "ability_copied"

	// EventActivateAbility — a player ACTIVATED an activated ability
	// (CR 602.2b), announced onto the stack. Actor is the activator,
	// Source and CardID are the permanent (or, since #660, the hand
	// card) whose ability it is, Label is the ability's printed label
	// — the same string the activation record is keyed by — and
	// Exhaust says whether the ability prints the exhaust keyword.
	//
	// A SECOND event beside the EventTrigger the announce has always
	// emitted, rather than fields bolted onto that one, and the
	// difference is the whole reason it exists (#1184): EventTrigger
	// is the "an item reached PendingTriggers" breadcrumb, shared by
	// triggered abilities, and triggerHarvester.OnEvent returns
	// immediately on it so that a trigger firing further triggers does
	// not re-enter the harvest. Nothing can watch it, by design. This
	// kind is the ANNOUNCEMENT, it carries the ability's identity, and
	// the harvester walks it like any other event.
	//
	// It is deliberately wider than the two cards that asked for it.
	// "Whenever you activate an exhaust ability" (Rangers' Refueler,
	// Afterburner Expert) reads Actor and Exhaust; the still-open
	// "whenever an OPPONENT activates an ability" watch (Harsh Mentor,
	// Runic Armasaur — docs/engine-seams.md) needs exactly this event
	// with ByAnOpponent in place of ByYou and no Exhaust test, so that
	// row closes on this shape rather than on a second one.
	//
	// CR 605's mana abilities take the other path and keep the other
	// kind: EventManaAbilityActivated carries the same Label and
	// Exhaust stamps (#1183 gave that path the same record), so a
	// watcher that means "any activated ability" watches both kinds.
	// Two kinds and not one because the two paths differ in what a
	// watcher may assume — a mana ability used no stack and granted
	// nobody priority.
	//
	// Target is the permanent's CONTROLLER, set only when somebody else
	// activated its "Any player may activate this ability" row (ADR 0106
	// §1, CR 602.2), and uuid.Nil for every ordinary activation. The
	// public log narrates the first kind ("Bob activated Alice's
	// Xantcha, Sleeper Agent") and stays quiet for the second.
	EventActivateAbility EventKind = "activate_ability"

	// EventEffectError — an effect primitive (S14 catalog) failed
	// to apply. Caller logs + keeps moving; the event is the
	// debugging breadcrumb. ErrorMsg carries the reason.
	EventEffectError EventKind = "effect_error"

	// EventPendingChoiceDropped — a choice was NOT queued (or was
	// swept from the queue) because its chooser has left the game.
	// Deliberately not EventEffectError: nothing failed — CR 800.4a
	// says the eliminated player's objects, and any decision left
	// for them, cease to exist along with them, so declining to ask
	// is the correct outcome, not a bug. Actor is the would-be
	// chooser, Source is the choice's card (when known), and Label
	// carries the PendingChoiceKind so a stall dump can tell a
	// dropped "pick_target" from a dropped "trigger_prompt". #864.
	EventPendingChoiceDropped EventKind = "pending_choice_dropped"

	// EventPendingChoiceReassigned — a choice owed by a player who has
	// left the game was handed to somebody else instead of being
	// dropped (CR 800.4g/h). Actor is the departed chooser, Target is
	// the player who inherits the prompt, Source is the choice's card
	// (when known), and Label carries the PendingChoiceKind — the same
	// three fields EventPendingChoiceDropped uses, so a stall dump can
	// read the two side by side and see which prompts moved and which
	// ended.
	//
	// The engine's event log is not on the wire (docs/protocol.md), and
	// this one is deliberately not projected into the public `log`
	// either: the reassignment is already visible to the table as the
	// prompt itself, which the next snapshot renders to its new
	// chooser. #902.
	EventPendingChoiceReassigned EventKind = "pending_choice_reassigned"

	// EventStepTransition is an engine-internal sentinel used only
	// by the S17 replacement-effect pipeline. Fired from the top of
	// runStepEntryHooksLocked so skip-step replacements (Stasis
	// cancels StepUntap) can intercept. Does NOT emit to the public
	// event log — cards read it only via ReplacementEffect.Watches.
	// Added in S17 sub-PR 2.
	EventStepTransition EventKind = "step_transition"

	// EventExtraTurnBegin is the replacement-watch key for a queued
	// extra turn about to begin (RepEventExtraTurn, CR 500.7 / 614.10,
	// #2529). An engine-internal sentinel of the EventStepTransition
	// shape: cards read it only via ReplacementEffect.Watches and
	// nothing emits it to the public log. The log's twins are
	// EventExtraTurnAdded (queued) and EventTurnBegan (began).
	EventExtraTurnBegin EventKind = "extra_turn_begin"

	// EventExtraTurnSkipped — a queued extra turn was skipped instead of
	// beginning (CR 614.10, #2529; Trouble in Pairs). Actor is the
	// player who would have taken it, Source the card whose effect
	// created it and Amount the turn's ExtraTurn.Ref. Emitted by the
	// rotation seam when the RepEventExtraTurn window cancels.
	EventExtraTurnSkipped EventKind = "extra_turn_skipped"

	// EventCountCapped — a count hit the table's ceiling and was pinned
	// to it (#3040, saturate.go). Label names the quantity ("+1/+1
	// counters", "power", "mana"), Source is the object whose count was
	// capped (uuid.Nil when there is none), Actor the player involved
	// (the mana's owner), and Amount the ceiling it was pinned to.
	// Narrated as LogCountCapped so a capped table is told it is capped.
	EventCountCapped EventKind = "count_capped"

	// EventKeywordAction is the second engine-internal sentinel of
	// the same shape, and the replacement-watch key for a KEYWORD
	// ACTION with a count: proliferate (CR 701.34), scry (CR 701.22),
	// surveil (CR 701.25). Cards read it only via
	// ReplacementEffect.Watches; nothing emits it to the public log.
	//
	// One key for all three because RepEventKeywordAction is one
	// kind: which action it is lives on the event
	// (ReplacementEvent.KeywordAction) and the card-side helper
	// narrows on it, so a "if you would scry" replacement is not
	// woken by a proliferate. Reusing EventScry and EventSurveil here
	// would key a PRE-event window on the names of two POST-event
	// facts — those fire after the player has put the cards back,
	// with the count this window settled on — and EventProliferate
	// (#5653) is the same kind of POST-event fact. #976.
	EventKeywordAction EventKind = "keyword_action"

	// EventBeginUpkeep — the active player's upkeep step began.
	// Actor is the active player (whose upkeep it is). The S19
	// harvester fans this out to "at the beginning of your upkeep"
	// triggers; a card gates AppliesTo on ev.Actor == controller for
	// "your upkeep" (vs "each upkeep"). Emitted from
	// runStepEntryHooksLocked on entering StepUpkeep. Added in S19
	// sub-PR 5. Under shared team turns it is emitted once per active
	// player, each naming that player (CR 805.4d, team_step_events.go);
	// the same holds for the draw step, precombat main and end step
	// kinds below.
	EventBeginUpkeep EventKind = "begin_upkeep"

	// EventEchoPaid — a permanent's echo cost was paid (CR 702.30a, ADR
	// 0108 §5). CardID is the permanent, Actor the player who paid, and
	// Source the permanent too. Emitted once the payment has been made
	// and before anything else the answer does, so Shah of Naar Isle's
	// "When this creature's echo cost is paid" sees it.
	EventEchoPaid EventKind = "echo_paid"

	// EventCumulativeUpkeepPaid — a permanent's cumulative upkeep was
	// paid (CR 702.24a, #6188). CardID and Source are the permanent,
	// Actor the player who paid, Amount the age counters it was paid
	// for, and SpentSymbols the mana spent on it, one entry per mana.
	// Emitted once the payment has been made, so Balduvian Fallen's
	// "Whenever this creature's cumulative upkeep is paid" and
	// Hibernation's End's "Whenever you pay" see it.
	EventCumulativeUpkeepPaid EventKind = "cumulative_upkeep_paid"
	// EventCumulativeUpkeepNotPaid — a player declined (or could not
	// make) a permanent's cumulative upkeep payment (CR 702.24a,
	// #6188). CardID and Source are the permanent, Actor the player,
	// Amount its age counters. Emitted before the permanent is
	// sacrificed, so Heart of Bogardan's "When a player doesn't pay"
	// triggers while it is still on the battlefield.
	EventCumulativeUpkeepNotPaid EventKind = "cumulative_upkeep_not_paid"

	// EventBeginEndStep — the active player's end step began. Actor
	// is the active player (whose end step it is). "At the beginning
	// of your end step" (Thassa, Y'shtola Rhul) gates AppliesTo on
	// ev.Actor == controller; "at the beginning of the end step"
	// (any player's) does not. Emitted from runStepEntryHooksLocked
	// on entering StepEnd, alongside the delayed-trigger drain —
	// both are "beginning of the end step" triggers and land on
	// PendingTriggers together. Added in S22.
	EventBeginEndStep EventKind = "begin_end_step"

	// EventBeginPrecombatMain — the active player's PRECOMBAT main
	// phase began. Actor is the active player, so "at the beginning
	// of your precombat main phase" (Hulking Raptor, Braids, Kiora)
	// gates AppliesTo on ev.Actor == controller.
	//
	// Precombat only, because that is the phase every card in the
	// family names: the printed wording is either "your precombat
	// main phase" or "your FIRST main phase", and on an ordinary turn
	// those are the same phase. Emitting on the postcombat main too
	// would fire a Raptor's ritual twice a turn. Added in S30
	// alongside ward, because a mana ritual gated on the phase was
	// the last line of Hulking Raptor standing between it and being
	// implemented as printed.
	EventBeginPrecombatMain EventKind = "begin_precombat_main"
	// EventBeginDrawStep — the active player's draw step began.
	// Actor is that player. Emitted AFTER the CR 504.1 turn-based
	// draw, which is the rules-correct order: the turn-based draw
	// does not use the stack and happens first, and "at the
	// beginning of the draw step" triggers go on the stack when a
	// player next receives priority (CR 504.2) — by which time the
	// card is already in hand.
	//
	// Not emitted on the turn-1 skipped draw step of a two-player
	// game's starting player (CR 103.8a; at three or more seats
	// CR 103.8c has nobody skip, so the draw and this event both
	// happen): that step still happens and still grants
	// priority, but this project's cursor returns before reaching
	// here. Howling Mine on turn 1 of the first player's turn is the
	// only case that notices, and it is not worth restructuring the
	// step hook for.
	//
	// Added in S22 for Howling Mine and the "each player's draw
	// step" family.
	EventBeginDrawStep EventKind = "begin_draw_step"

	// EventManaAbilityActivated — a mana-producing ability fired.
	// Actor = activator (see below), Source and CardID = the permanent that
	// produced the mana, Label = the ability's printed label and
	// Exhaust = whether it prints the exhaust keyword (#1183). S15
	// sub-PR 2.
	//
	// CardID joined Source in #1210 so the two activation kinds carry
	// the SAME stamps: a watcher that looks up the ability's source
	// object (effects.WheneverAnOpponentActivates' `of` predicate)
	// must not have to know which kind it is holding, and reading a
	// uuid.Nil CardID matched nothing at all — a silent miss rather
	// than an error. Both emit sites set it: the hand click and the
	// AUTO-TAPPER's executor, which activates the ability too
	// (CR 605.3 — a mana ability is activated like any other).
	//
	// Actor is the ACTIVATOR, who is the controller except on an "Any
	// player may activate this ability" row (Mana Cache, #1864). Target
	// is then the permanent's controller, as on EventActivateAbility, and
	// the public log narrates it as LogActivateAcross; uuid.Nil for every
	// other activation, which stays off the log (CR 605.3b).
	EventManaAbilityActivated EventKind = "mana_ability_activated"

	// EventManaAbilityResolved — a mana ability finished resolving
	// (#5644, CR 605.3b, CR 605.4a). Actor = the player who activated
	// it, or the player a triggered mana ability added its mana to;
	// Source and CardID = the object whose ability it is; Label = the
	// ability's label; Amount = how much mana that ability produced,
	// after the CR 106.12b window and not counting what another
	// ability added because of it. Amount is 0 for an ability that
	// resolved and added nothing. One event per resolution, on every
	// route: the hand click, the answered colour pick, the auto-tapper
	// and a triggered mana ability (mana_ability_resolved.go). What
	// "whenever a mana ability of this creature resolves" watches
	// (Tyvar the Bellicose), and, with TapSymbol set and an Amount, what
	// "whenever a player taps a land for mana" watches (Manabarbs).
	// Written only while a permanent on the battlefield, a face-up scheme
	// or a face-up plane has an ability watching it.
	EventManaAbilityResolved EventKind = "mana_ability_resolved"

	// EventManaAdded — one mana token landed in a player's pool.
	// Actor = pool owner, Source = the producing permanent (uuid.Nil
	// for non-card sources). Colors carries the one symbol added
	// (#763: it used to carry nothing, which is why nothing could
	// trigger off "mana of a particular color was added"); the
	// wire-side mana pool is still the canonical projection of the
	// pool itself. S15 sub-PR 2.
	EventManaAdded EventKind = "mana_added"

	// EventManaPoolEmptied — a player's mana pool was cleared at a
	// step / phase boundary (CR 106.4) or by an admin reset. Actor =
	// pool owner. Amount = number of tokens that were dropped.
	// S15 sub-PR 2.
	EventManaPoolEmptied EventKind = "mana_pool_emptied"

	// EventManaSpent — the strict-mode S15 cost gate deducted mana
	// from a caster's pool to pay for a spell. Actor = caster,
	// Source = card being cast. Permissive / forced casts emit
	// EventCostWarning instead. S15 sub-PR 3.
	//
	// #761: Amount is how many mana were spent and Colors the
	// distinct COLOURS among them, in WUBRG order — the facts
	// converge, sunburst and adamant read off the stack item, said
	// out loud in the log as well.
	EventManaSpent EventKind = "mana_spent"

	// EventCostWarning — a cast_spell action proceeded under the S15
	// permissive-default cost path OR under a strict-mode override
	// (ForceCast=true) despite the pool not covering the cost. The
	// pool still paid the share it could (#3844); a ForceCast the
	// pool covers in full is an ordinary payment and warns nothing.
	// Breadcrumb for the client's auto-toast UI and a debug signal
	// for operators that want to audit "did the caster actually pay
	// for this?" Actor = caster, Source = card being cast.
	// S15 sub-PR 3.
	EventCostWarning EventKind = "cost_warning"

	// EventSagaChapter — a lore counter advanced a Saga ONTO a
	// chapter (CR 714.2b). Target / CardID = the Saga, Actor = its
	// controller, Amount = the chapter number just reached. One
	// event per chapter crossed, in ascending order, so a Saga that
	// gains two lore counters at once triggers both chapters in the
	// printed order.
	//
	// A dedicated kind rather than a predicate over
	// EventCounterPlaced: that event is emitted for REMOVALS too and
	// carries only the post-change total, so "went from 1 to 2"
	// and "went from 3 to 2" are indistinguishable on it. A chapter
	// ability that fired when a lore counter was removed would be a
	// silent rules bug with no way for a card file to defend itself.
	// Added in S27.
	EventSagaChapter EventKind = "saga_chapter"

	// EventClassLevel — a Class permanent's level designation became
	// Amount (CR 716.2). Source / CardID / Target = the Class, Actor
	// = its controller, Amount = the new level.
	//
	// It is what "When this Class becomes level N" watches, and it is
	// also the layer-invalidation signal: a level change turns gated
	// statics on, and the layer listener bumps on this kind (ADR
	// 0071 decision 1).
	//
	// A dedicated kind rather than a predicate over
	// EventCounterPlaced, for the reason EventSagaChapter is one and
	// then some: a level is NOT a counter (CR 716.2b), so there is no
	// counter event to predicate over in the first place.
	//
	// Added in S46 (#757).
	EventClassLevel EventKind = "class_level"

	// EventCaseSolved — a Case became solved (CR 719.3). Source /
	// CardID / Target = the Case, Actor = its controller.
	//
	// Emitted once: a solved Case stays solved while it is on the
	// battlefield, and SolveCaseForEffect is idempotent, so nothing
	// watching this fires twice. Bumps the layer version for the same
	// reason EventClassLevel does.
	//
	// Added in S46 (#757).
	EventCaseSolved EventKind = "case_solved"

	// EventFullyStationed — a Spacecraft's charge counters reached its
	// highest station number (S82 GAP11 seam S11-14; Pirk, Heroic
	// Captain's "Whenever you fully station a Spacecraft": "A Spacecraft
	// is fully stationed when you unlock its highest station number", CR
	// 721.2). Target / CardID = the Spacecraft, Actor = the player who
	// put the counters that reached it (EventCounterPlaced's Actor),
	// Source = the card whose effect put them, Amount = the station
	// number. Emitted once per crossing, right after that placement's
	// EventCounterPlaced: a Spacecraft that loses counters and reaches
	// the number again is fully stationed again (station.go).
	EventFullyStationed EventKind = "fully_stationed"

	// EventDoorUnlocked — a Room was given one of its unlocked
	// designations (CR 709.5c, ADR 0103). Source / CardID / Target =
	// the Room, Actor = the player who unlocked it (the special
	// action's taker, the instructed player, or the controller as the
	// Room entered with its cast door unlocked), Amount = the door, as
	// a DoorSide (1 left, 2 right), Label = that door's name.
	//
	// What "when you unlock this door" watches — including as the
	// permanent enters (CR 709.5h), which is why the entry emits it
	// right after EventETB. Emitted only on a real change, so an
	// unlock of a door that is already unlocked says nothing. Bumps
	// the layer version: a door changes a name, a cost, colours and
	// which gated statics exist.
	EventDoorUnlocked EventKind = "door_unlocked"

	// EventDoorLocked — a Room lost one of its unlocked designations
	// (CR 709.5g). Same fields as EventDoorUnlocked. Bumps the layer
	// version for the same reason.
	EventDoorLocked EventKind = "door_locked"

	// EventRoomFullyUnlocked — a Room that had one unlocked
	// designation got the other, or had neither and got both
	// (CR 709.5i). Source / CardID / Target = the Room, Actor = the
	// player who unlocked it. Emitted right after the EventDoorUnlocked
	// that completed it. What "whenever you fully unlock a Room" (the
	// eerie cards) watches.
	EventRoomFullyUnlocked EventKind = "room_fully_unlocked"

	// EventHarnessed — a permanent became harnessed (CR 701.64).
	// Source / CardID / Target = the permanent, Actor = its
	// controller.
	//
	// Emitted once: CR 701.64b says a harnessed permanent stays
	// harnessed while it is on the battlefield, and HarnessForEffect
	// is idempotent, so nothing watching this fires twice. Bumps the
	// layer version for the reason EventClassLevel / EventCaseSolved
	// do (ADR 0071 amendment, #1321).
	EventHarnessed EventKind = "harnessed"

	// EventBecameMonstrous — a permanent became monstrous (CR 701.37,
	// ADR 0071 amendment #1700). Source / CardID / Target = the
	// permanent, Actor = its controller, Amount = the N of the
	// "Monstrosity N" instruction that made it monstrous — the X a
	// "when this creature becomes monstrous" trigger reads (CR
	// 701.37c). The ANNOUNCED N, not the number of counters that
	// landed: a Doubling Season that turns three counters into six
	// leaves Polukranos's X at three (the Theros rulings).
	//
	// Emitted once per object: MonstrosityForEffect does nothing for a
	// permanent that is already monstrous, so a second activation
	// fires no "becomes monstrous" trigger (CR 701.37c). Bumps the
	// layer version for the reason EventHarnessed does — an "as long
	// as this creature is monstrous" static switches on.
	EventBecameMonstrous EventKind = "became_monstrous"

	// EventBecameSaddled — a Mount became saddled (CR 702.171, ADR 0071
	// amendment 2026-10-08, #2695). Source / CardID / Target = the
	// Mount, Actor = its controller. Emitted only when the Mount was
	// not already saddled, so it is once per Mount per turn
	// ("for the first time each turn" is the event's own shape). Bumps
	// the layer version for EventBecameMonstrous's reason.
	EventBecameSaddled EventKind = "became_saddled"

	// EventCrewedVehicle — a creature crewed a Vehicle (CR 702.122b,
	// ADR 0186 §2, #3545). One event per creature tapped to pay a crew
	// cost, emitted straight after that creature's EventTapCard while
	// the cost is paid: CardID is the creature, Target and Source the
	// Vehicle, Actor the activator. Being emitted at payment is what
	// puts a "whenever this creature crews a Vehicle" trigger on the
	// stack above the crew ability (CR 603.3b, CR 208.3a's example), and
	// a crew ability that is countered still had its creatures crew.
	EventCrewedVehicle EventKind = "crewed_vehicle"

	// EventSaddledMount — a creature saddled a Mount (CR 702.171c).
	// Shaped exactly like EventCrewedVehicle: one per creature tapped
	// to pay a saddle cost, CardID the creature, Target and Source the
	// Mount. Distinct from EventBecameSaddled, which fires once per
	// Mount when the ability resolves.
	EventSaddledMount EventKind = "saddled_mount"

	// EventBecameCrewed — a Vehicle became crewed (CR 702.122e, #5671):
	// "Whenever [this Vehicle] becomes crewed" means "Whenever a crew
	// ability of [this Vehicle] resolves." One event per crew ability
	// that resolves while its Vehicle is still on the battlefield as
	// the object the ability came from, emitted after the ability's
	// effect: Source / CardID / Target = the Vehicle, Actor = the
	// ability's controller, Amount = how many crew abilities of that
	// object have resolved this turn, this one included, so 1 is "for
	// the first time each turn". A crew ability that was countered, or
	// whose Vehicle left, emits nothing. Distinct from
	// EventCrewedVehicle, which fires once per creature while the cost
	// is paid.
	EventBecameCrewed EventKind = "became_crewed"

	// EventFacedDilemma — a player chose one or more modes for a spell
	// or ability (#4973, Star Trek's "you face a dilemma as you choose
	// one or more modes for a spell or ability"; CR 700.2a, 700.2b).
	// Actor = the player who chose, Source / CardID = the spell, or the
	// source of the ability. Emitted where the choice is made: as a
	// modal spell is cast (just before its EventCast), as a modal
	// activated ability is put on the stack, and as a modal trigger's
	// mode_pick is answered. A copy (CR 700.2g), a mode chosen at
	// random, and a "choose up to" answered with no mode choose nothing
	// and emit nothing. Delivered to the listeners only, never appended
	// to Game.Events (emitFacedDilemmaLocked says why).
	EventFacedDilemma EventKind = "faced_dilemma"

	// EventBecameRenowned — a permanent became renowned (CR 702.112,
	// ADR 0071 amendment 2026-10-09, #2049). Source / CardID / Target =
	// the permanent, Actor = its controller, Amount = the N of the
	// renown ability that made it renowned (the announced N, not the
	// counters that landed after Hardened Scales or Doubling Season).
	//
	// Emitted once per object: a renown trigger does nothing for a
	// permanent that is already renowned (CR 603.4, 702.112c), so a
	// second instance fires no "becomes renowned" trigger (Relic
	// Seeker, Valeron Wardens). Bumps the layer version for
	// EventBecameMonstrous's reason — an "as long as this creature is
	// renowned" static switches on (Goblin Glory Chaser).
	EventBecameRenowned EventKind = "became_renowned"

	// EventEvolved — a creature evolved (CR 702.100b): one or more
	// +1/+1 counters were put on it as a result of its evolve ability
	// resolving. CardID / Target / Source = the creature, Actor = the
	// evolve ability's controller, Amount = the counters that landed
	// (after Hardened Scales and the rest of the CR 614 window).
	//
	// Emitted by resolveEvolve (evolve.go) behind the placement, and
	// only when at least one counter landed: an evolve trigger whose
	// CR 603.4 re-check failed, or whose counter was replaced away, is
	// not an evolution. "Whenever this creature evolves" (Renegade
	// Krasis, Watchful Radstag) watches it.
	//
	// A dedicated kind rather than a predicate over EventCounterPlaced:
	// that event does not say which effect put the counters, and
	// "evolves" is a fact about the effect, not the counter. Added by
	// #1805 (ADR 0106 §3).
	EventEvolved EventKind = "evolved"

	// EventTurnBegan — one real (not skipped) turn began. Actor is the
	// active player, Amount is Turn.Seq, and Label is "extra" for an
	// extra turn. Emitted after every per-turn reset and before the new
	// turn's first EventStepBegan. It is an engine boundary event, not a
	// second public-log line beside the step spine (ADR 0059).
	EventTurnBegan EventKind = "turn_began"

	// EventExtraTurnAdded — an effect gave a player an extra turn
	// (CR 500.7, ADR 0059 Decision 5). Actor is the player who will take
	// it, Source the card whose effect created it, Amount the turn's
	// ExtraTurn.Ref. One per turn: Time Stretch emits two. Emitted as the
	// turn is QUEUED; EventTurnBegan with Label "extra" follows when it
	// begins, and a queued turn of a player who leaves never does.
	EventExtraTurnAdded EventKind = "extra_turn_added"

	// EventTurnSkipAdded — an effect made a player skip their next
	// turns (CR 614.10, ADR 0188 Decision 1, #3559: Magosi, the
	// Waterveil, Lethal Vapors). Actor is the player who will skip,
	// Source the card whose effect wrote the debt, Amount how many
	// turns it adds. Emitted as the debt is RECORDED; EventTurnSkipped
	// follows once per turn actually skipped.
	EventTurnSkipAdded EventKind = "turn_skip_added"

	// EventTurnSkipped — a player's turn was skipped because they owed
	// a skip (CR 614.10a, ADR 0188 Decision 1). Actor is the player who
	// would have taken the turn, Source the card whose effect wrote the
	// debt that was spent. Label is "extra" and Amount the turn's
	// ExtraTurn.Ref when the turn skipped was an extra turn, and both
	// are empty for a normal one. Emitted by the rotation seam; no
	// EventTurnBegan follows, because the turn never began.
	EventTurnSkipped EventKind = "turn_skipped"

	// EventPlayerControlScheduled — an effect will give a player control
	// of another player during that player's next turn (CR 723.1, ADR
	// 0167 §1: Emrakul, the Promised End). Actor is the controller,
	// Target the controlled player, Source the card whose effect it is.
	EventPlayerControlScheduled EventKind = "player_control_scheduled"
	// EventPlayerControlBegan — that turn began, and the controller
	// makes the controlled player's decisions for all of it (ADR 0167
	// §2). Actor, Target and Source as above. Not emitted when the
	// controller has left the game by then (CR 800.4a).
	EventPlayerControlBegan EventKind = "player_control_began"
	// EventPlayerControlEnded — the controlled turn is over and the
	// control with it, as the next turn begins (CR 723.1). Actor,
	// Target and Source as above. Not emitted when either player had
	// already left, which ended the control then (CR 800.4a).
	EventPlayerControlEnded EventKind = "player_control_ended"

	// EventPhasesAdded — an effect added phases or a step to the
	// current turn (CR 500.8 / 500.9, ADR 0059 Decision 4). Actor is the
	// active player (whose turn gets them), Source the card whose effect
	// added them, Amount how many phases or steps. For phases, Label is
	// the kinds in the order they will occur, comma-separated
	// ("combat,main"); for a step, Step is the step added and Label its
	// name. Emitted as the plan is edited, before any of them begins.
	EventPhasesAdded EventKind = "phases_added"

	// EventTurnEnded — an effect ended the turn (CR 724.1, #2165,
	// end_turn.go): Sundial of the Infinite, Time Stop. Actor is the
	// active player, whose turn it is, Source the card whose effect
	// ended it, and Amount the turn's Seq. Emitted once, as the process
	// begins and before the stack is exiled, so the exile lines that
	// follow read as part of it. The cleanup step it skips to begins
	// with the ordinary EventStepBegan; a turn that ends normally emits
	// no EventTurnEnded.
	EventTurnEnded EventKind = "turn_ended"

	// EventGameRestarted — the game was restarted (CR 727, #3856,
	// restart.go): Karn Liberated's −14. Actor is the player who
	// restarted it and starts the new game, Source the card whose
	// ability did it (an object of the old game, so its name rides
	// Label and PublicNames), and Amount how many cards the effect left
	// in exile to put onto the battlefield. Emitted once, as the new
	// game begins and before its hands are dealt: every event after it
	// belongs to the new game, and the public log begins again here.
	EventGameRestarted EventKind = "game_restarted"

	// EventMatchGame — the next game of a match began (ADR 0222 §3,
	// match.go). Actor is the player who chose who plays first (CR
	// 103.1: the loser of the previous game), Target the starting
	// player, Amount the game's number in the match, and Label what the
	// chooser chose (MatchChosePlay or MatchChoseDraw). Emitted once,
	// as the game begins and before its hands are dealt: every event
	// after it belongs to that game, and the public log begins again
	// here, as it does for a restarted game.
	EventMatchGame EventKind = "match_game"

	// EventStepBegan — the turn cursor entered a step. Actor is the
	// active player, Step the step (typed), Amount the turn sequence,
	// Round the table-facing rotation, and Label the step name. Emitted
	// from runStepEntryHooksLocked AFTER
	// the S17 skip-step replacement window has had its say, so a step
	// that Stasis cancelled never announces, and never while the
	// mulligan window holds the cursor at Untap, so it fires exactly
	// once per step that really begins.
	//
	// It is both the public game log's spine and, since #588, the
	// trigger event for every step: "at the beginning of combat",
	// "at the beginning of your postcombat main phase", "at end of
	// combat" watch this kind with a predicate on Step
	// (effects.StepBegan). It names the active seat's player only: see
	// EventTeammateBeginCombat for their teammates. The older per-step kinds — EventBeginUpkeep,
	// EventBeginDrawStep, EventBeginPrecombatMain, EventBeginEndStep —
	// are emitted a little later in the hook, after that step's
	// turn-based action, and stay for the cards that depend on that
	// ordering (the draw-step trigger must see the card already drawn).
	//
	// Added in S31 sub-PR 0; opened to the harvester in #588.
	EventStepBegan EventKind = "step_began"
	// EventTeammateBeginCombat — under shared team turns only, the
	// beginning of combat step is a teammate's of the active seat too.
	// Actor is that teammate; one event for each active player after the
	// first, straight after the step's EventStepBegan, which names the
	// first. Never emitted at a table without shared team turns. A combat
	// trigger that refers to "that player" watches both kinds (CR 805.4d,
	// effects.AtBeginningOfThatPlayersCombat, #9037).
	EventTeammateBeginCombat EventKind = "teammate_begin_combat"

	// EventBeginGame — the game begins: every hand is final (the mulligan
	// window has closed) and the opening-hand actions have been offered,
	// just before the first turn. It is "at the beginning of the game"
	// (a vanguard's, S82 GAP7 f228): Actor is the starting player. It is
	// emitted once a game, from settleMulliganLocked, so a restart or the
	// next game of a match emits it again for the game that begins.
	EventBeginGame EventKind = "begin_game"

	// EventBlock — CardID blocks Target. Actor is the blocking
	// creature's controller, Target the attacker it is blocking. One
	// event per (blocker, attacker) pair of the FINAL block
	// declaration: this is "whenever this creature blocks"
	// (CR 509.3a) and "becomes blocked by a creature", and it is the
	// public game log's block entry.
	//
	// Emitted from commitBlockDeclarationLocked — the lock-in, not
	// the click (#830). CR 509.1 makes declaring blockers ONE
	// turn-based action, so the sandbox's per-pair DeclareBlocker
	// verb only stages the pairing; nothing is announced until the
	// declaration is complete, which is the first priority boundary
	// of the declare-blockers step. A blocker re-pointed from one
	// attacker to another before that boundary therefore announces
	// once, against the attacker it ends on, and the attacker it
	// left is never announced as blocked at all.
	//
	// Added in S31 sub-PR 0 for the public game log; moved to the
	// lock-in in #830.
	//
	// #1706: a creature that blocks several attackers gets one event
	// per attacker, and Amount is the pair's 1-based place among them
	// (1 for its first — and only, for an ordinary blocker). That is
	// CR 509.3b's "whenever this blocks A CREATURE", once per attacker.
	// CR 509.3a's plain "whenever this creature blocks" triggers once
	// however many it blocks, so it reads only Amount <= 1 (a
	// hand-built event in a test carries 0) — effects.selfBlocksOnce.
	EventBlock EventKind = "block"

	// EventBecomesBlocked — the attacker named by Source / CardID /
	// Target became a blocked creature (CR 509.1h). Actor is the
	// defending player (the controller of its blockers).
	//
	// ONE event per blocked attacker, however many creatures block
	// it: CR 506.4 says an attacking creature is blocked once, at the
	// moment the declaration is complete, so a double block is one
	// "whenever this creature becomes blocked" and one afflict
	// trigger (CR 702.130). That is the whole reason this kind is
	// separate from EventBlock, which is per BLOCKER — before #830
	// each card that wanted the per-attacker reading deduplicated by
	// walking the event log back to the attacker's EventAttack, and a
	// block that was re-pointed away still counted in that walk.
	//
	// Source / CardID / Target are all the attacker, the way
	// EventBattleDefeated names the battle three ways: Target so a
	// predicate reads "the creature that became blocked" out of the
	// same field EventBlock puts the attacker in, CardID so the
	// generic card-shaped consumers find it, Source because the
	// attacker is what the event is about.
	//
	// Emitted from commitBlockDeclarationLocked, in the same event
	// batch as the EventBlock events of the same declaration, so a
	// OncePerBatch ability sees one occurrence. Added in #830. Also
	// emitted by stampEntryBlockerLocked when a creature put onto the
	// battlefield blocking blocks an attacker that was unblocked at
	// that time (CR 509.3c, #4956), and by BecomeBlockedForEffect when an
	// effect makes an unblocked attacker blocked with no creature
	// blocking it (Fog Patch, CR 509.1h, #5839); Actor is then the
	// attacker's defending player, and no EventBlock goes with it.
	EventBecomesBlocked EventKind = "becomes_blocked"

	// EventBlockersDeclared — the defending player named by Actor has
	// COMPLETED their CR 509.1 block declaration (#1279, ADR 0045
	// Decision 38). One per defending player per combat, however many
	// creatures they blocked with — Amount is that count, and 0 is
	// "declared, none", which is the fact no other event carries: an
	// empty blocked record means the same thing before the defender
	// has acted as after they decided not to block.
	//
	// Emitted by completeBlockDeclarationLocked (block_completion.go),
	// AFTER that defender's EventBlock / EventBecomesBlocked in the same
	// batch, so the blocked record is written by the time the harvester
	// asks it. Under shared team turns both teammates' blocks, then both
	// of these, go out when the second of them completes (CR 805.10d,
	// #9085). It is the trigger point for CR 509.3's "whenever ~
	// attacks and isn't blocked": such an ability watches this kind and
	// asks whether its creature is attacking Actor and unblocked
	// (effects.attacksAndIsNotBlocked). A creature put onto the
	// battlefield attacking after the declaration never sees one, which
	// is what the rule says.
	EventBlockersDeclared EventKind = "blockers_declared"
	// EventAttacksUnblocked — one per creature a completed block
	// declaration left unblocked (CR 509.3g): the creature is attacking
	// Actor (or a planeswalker or battle Actor defends) and nothing was
	// declared blocking it. Source / CardID / Target are all the
	// creature, as for EventBecomesBlocked. Emitted by
	// completeBlockDeclarationLocked right after that defender's
	// EventBlockersDeclared, in the same batch and in battlefield order.
	//
	// It is the per-creature fan-out of EventBlockersDeclared for an
	// ability that is not the creature's own: Stinkdrinker Bandit's
	// "Whenever a Rogue you control attacks and isn't blocked, it gets
	// +2/+1" triggers once for each such Rogue and names it. A creature
	// put onto the battlefield attacking after the declaration (ninjutsu)
	// never gets one, which is what the rule says. Emitted only while a
	// battlefield permanent watches the kind (battlefieldWatchesLocked),
	// as EventTriggerPlaced is. Added in S82 (#5592).
	EventAttacksUnblocked EventKind = "attacks_unblocked"
	// EventBattleDefeated — a battle's last defense counter came off
	// (CR 310.12b). Source / Target / CardID = the battle, Actor = its
	// controller.
	//
	// Emitted once per removal, from the state-based-action pass, before
	// CR 704.5v/w is read: a Siege then stays on the battlefield until
	// its defeated trigger has left the stack, and any other battle goes
	// to the graveyard in the same pass. Added in S27.
	EventBattleDefeated EventKind = "battle_defeated"

	// EventTransform — CardID was turned over to its other face on the
	// battlefield (CR 701.27a). Actor is its controller, Amount is the
	// face index it turned TO, and Label is the name of the face it
	// turned FROM — which is the only place that name survives, since
	// the card's own Name is already the new face by the time anything
	// reads the event. Under a copy effect the permanent shows the copied
	// text both before and after, and Amount is the face of THAT text
	// (own_face.go).
	//
	// NOT a zone change and deliberately not shaped like one (CR
	// 712.18: the permanent doesn't become a new object). Nothing
	// emits EventZoneMove, EventETB or EventLTB alongside it, so a
	// back face's "when this enters" trigger does not fire off a
	// transform — correctly, because nothing entered.
	//
	// Two consumers. layerVersionBump reads it to invalidate the layer
	// engine, which is not optional: a face change is a printed-value
	// change and Effective() serves a warm cache. And it is what makes
	// "whenever this transforms" (CR 701.27e) writable — no new
	// constructor was needed, because the harvester already watches
	// any kind a TriggeredAbility names. Added in S46 (ADR 0079, #343).
	//
	// A CONVERT (CR 701.28a) is this kind too, with Event.Converted set
	// (ADR 0152 §2, owner decision 1).
	EventTransform EventKind = "transform"

	// EventFlipPermanent — CardID, a flip card on the battlefield, was
	// flipped (CR 710, ADR 0151). Actor is its controller and Label is
	// the name it flipped FROM, the only place that name survives.
	//
	// NOT "flip": rngStreamFlip and EventFlipCoin already mean a coin
	// flip, and a log reader or trigger author must not confuse the
	// two. Not a zone change and not a transform (CR 701.27 is about
	// double-faced cards; a flip card is single-faced), so "whenever
	// this transforms" never sees it.
	//
	// Two consumers. layerVersionBump invalidates the layer engine, for
	// EventTransform's reason: the printed name, type line, P/T and
	// catalog entry changed wholesale with the permanent sitting still.
	// And the log narrates it (CR 710.3: whether a permanent is flipped
	// must be clear at all times). No printed card triggers on a
	// permanent flipping, so no trigger constructor ships.
	EventFlipPermanent EventKind = "flip_permanent"

	// EventMeld — two cards were melded (CR 701.42a) and CardID is the
	// melded permanent that has just entered the battlefield. Actor is
	// its controller and Label names the two cards it was melded from
	// ("Urza, Lord Protector and The Mightstone and Weakstone"), which
	// is the only place those names survive: the permanent's own name
	// is the combined back face's.
	//
	// Emitted after the entry's own zone move and ETB, so it adds a
	// log line and nothing else: the entry already did everything a
	// permanent entering does. ADR 0145.
	EventMeld EventKind = "meld"

	// EventMutate — a mutating creature spell merged with a creature
	// (CR 702.140c, 730.2; ADR 0223). CardID is the mutated permanent
	// (the same object it was before, CR 730.2c), Source the card that
	// merged into it and Label its name, Actor the spell's controller,
	// and Amount 1 when it went under (0 on top). It is what "whenever
	// this creature mutates" reads (CR 702.140d). Not a zone move and
	// not an entry (CR 730.2b).
	EventMutate EventKind = "mutate"

	// EventAugment — an augment card was combined with a host (S7-09,
	// augment.go). CardID is the combined creature (the host's own
	// object, which neither entered nor left), Source the augment card
	// and Label its name, Actor the player who augmented. It is what
	// "whenever you augment a creature" reads. Not a zone move and not
	// an entry.
	EventAugment EventKind = "augment"

	// EventWallTimerEnded — a real-time timer a card started ran its full
	// length on the table clock (S8-20, wall_timer_end.go). CardID is the
	// card that started it (WallTimer.Source), Actor the timer's
	// controller, Source the timer's own ID. It is what "when it runs
	// out" (Noyd, Keeper of the Void) reads. Emitted once per timer, by
	// the lobby's tick (FireEndedWallTimers), never by a player's action.
	EventWallTimerEnded EventKind = "wall_timer_ended"

	// EventPhaseOut / EventPhaseIn — CardID phased out or in
	// (CR 702.26). Actor is its controller; Source, on a phase-out, is
	// the card whose effect said so (uuid.Nil for CR 502.1's
	// turn-based action, which has no source).
	//
	// NOT zone changes and deliberately not shaped like ones
	// (CR 702.26d: "Zone-change triggers don't trigger when a
	// permanent phases in or out"). Nothing emits EventZoneMove,
	// EventETB or EventLTB alongside them, which is what keeps an ETB
	// trigger silent on a phase-in and a dies trigger silent on a
	// phase-out.
	//
	// Two consumers, the same two EventTransform has. layerVersionBump
	// reads them to invalidate the layer engine, which is not optional:
	// what is ON the battlefield has just changed, so every "creatures
	// you control get +1/+1" and every AppliesTo has a new answer. And
	// they are what makes "whenever this phases in" writable with no
	// new constructor, because the harvester already watches any kind
	// a TriggeredAbility names — a phased-out permanent's own triggers
	// cannot fire, since the harvester walks the battlefield slice it
	// is no longer in, which is CR 702.26b.
	//
	// Added in S46 (ADR 0084, #1199).
	EventPhaseOut EventKind = "phase_out"
	EventPhaseIn  EventKind = "phase_in"

	// EventTurnedFaceUp — Actor turned the face-down permanent
	// CardID face up (CR 708.6, the CR 116.2g special action, or an
	// effect, CR 708.8 / CR 701.40b).
	// Source is the same card for the special action: a permanent
	// turns ITSELF face up, and there is no other object involved.
	// For an EFFECT (TurnFaceUpForEffect, ADR 0082's 2026-10-07
	// second amendment) Source is the object doing it, which is how
	// the log tells the two apart — the special action's own
	// LogSpecialAction line already narrates the first.
	//
	// A KIND OF ITS OWN, not a reuse of EventTransform or EventETB,
	// and the distinction is a rules one rather than a tidiness one.
	// Both of those mean "a different object is here now" and "an
	// object arrived"; CR 708.8 is the one transition in the game
	// that explicitly means NEITHER — the permanent does not become a
	// new object, and it does not enter anything. A card reading
	// "whenever this transforms" would fire on every morph under the
	// reuse.
	//
	// Two consumers, the same two EventTransform has. layerVersionBump
	// invalidates on it, because the permanent's printed
	// characteristics have just changed wholesale (the CR 708.2 body
	// for the real card) while it sits still. And it is what makes
	// "when this permanent is turned face up" (CR 708.8) writable,
	// with no new constructor — the harvester already watches any
	// kind a TriggeredAbility names, and by the time this is emitted
	// the permanent is face up and its catalog entry answers again.
	// Added in S43 (ADR 0082, #1194).
	//
	// Amount is the X chosen as the special action was taken, for a
	// turn-face-up cost with an {X} in it (CR 107.3d, CR 702.168e,
	// #5249): "other abilities of that permanent may also refer to X",
	// and Aurelia's Vindicator's turned-face-up trigger reads it off its
	// trigger context, as Shark Typhoon's cycle trigger reads
	// EventCycle's. Zero for a cost with no {X} and for an effect that
	// turns the permanent up, which pays nothing.
	EventTurnedFaceUp EventKind = "turned_face_up"

	// EventTurnedFaceDown — the permanent CardID was turned face down
	// by Source (CR 708.2a). Actor is the permanent's OWN controller,
	// not the effect's: it is the seat whose board just changed, and
	// Ixidron turns a whole table's creatures over in one batch.
	// Source is the object that did it, which is the only half of
	// "why" the event can carry — CR 708.7's other half, whether
	// there is a way back up, is TurnFaceUpOffer's to answer off the
	// card underneath.
	//
	// The twin of EventTurnedFaceUp, and a second kind rather than a
	// direction flag on the first, because the two are not the same
	// transition read backwards. CR 701.27b spells the distinction
	// out for transform — "abilities that trigger when a permanent is
	// turned face down won't trigger when that permanent transforms"
	// — and a card watching one direction must not fire on the other.
	//
	// Two consumers, the same two EventTurnedFaceUp has:
	// layerVersionBump invalidates on it, because the permanent's
	// printed characteristics have just been replaced wholesale by
	// the CR 708.2 body while it sits still; and a trigger on any
	// OTHER permanent can watch it with no new constructor.
	//
	// What it cannot do is carry the turned permanent's OWN "when
	// this is turned face down" trigger, because by the time it is
	// emitted that permanent has no text (CR 708.2a) and the
	// harvester reads a source's abilities through CatalogKey. That
	// is the rule's asymmetry rather than the engine's — no printed
	// card has such an ability — and it is written down in ADR 0082's
	// 2026-09-23 amendment, decision A4.
	// Added in S46 (ADR 0082 amendment, #1209).
	EventTurnedFaceDown EventKind = "turned_face_down"

	// EventRevealCards — Actor showed CardID to the whole table (CR
	// 701.20). Fires once per card, so "reveal the top five cards of
	// your library" produces five events sharing one RevealSeq; the
	// wire projection groups them back into a single announcement.
	// Source is the card whose effect revealed; OldZone is the zone
	// the card was revealed FROM (it has not moved — a reveal is not
	// a zone change); Label is the one-line reason the client shows.
	//
	// The knowledge half of a reveal is not carried by this event: it
	// is the KnownBy set, which RevealForEffect writes before
	// emitting. The event exists because knowledge alone is silent —
	// nothing tells the other seats that a reveal just happened, or
	// what it was once a shuffle has taken the knowledge away again.
	// Added in S22.
	EventRevealCards EventKind = "reveal_cards"

	// EventLoopSuspected — the CR 732 loop breaker fired: the
	// ability named by Source + Label has resolved Amount times this
	// turn with no player decision in between, and automatic passing
	// is now suspended for every seat. Actor is the ability's
	// controller — the player CR 732 would have name how many more
	// iterations to run. Emitted once per run, when Game.LoopNotice
	// is raised; the flag, not the event, is what the client reads.
	// Added for #628 (ADR 0055).
	EventLoopSuspected EventKind = "loop_suspected"

	// EventLoopRecording — a step of ADR 0193's demonstrated-loop
	// conversation (CR 732.2): a recording started, closed, was
	// discarded, proposed, accepted or shortened. Call is the phase
	// (LoopPhaseStarted, ...), Actor the player and Label the rest of
	// the public line ("started recording a loop (CR 732.2a)").
	EventLoopRecording EventKind = "loop_recording"
	// EventLoopReplayBegin opens a replay of an accepted loop. Every
	// event up to the matching EventLoopReplayed is folded out of the
	// public log, which writes the replay as one line (ADR 0193 §7).
	EventLoopReplayBegin EventKind = "loop_replay_begin"
	// EventLoopReplayed closes a replay: Actor is the proposer, Amount
	// the iterations completed and Label the rest of the one public
	// line ("repeats Basalt Monolith ×500: Luke: library -500").
	EventLoopReplayed EventKind = "loop_replayed"

	// EventRollDie and EventFlipCoin are public random outcomes. One event is
	// emitted per die/coin; BatchSeq identifies the instruction that made them.
	EventRollDie  EventKind = "roll_die"
	EventFlipCoin EventKind = "flip_coin"

	// EventOpeningRoll — the opening roll moved on (ADR 0121 §3).
	// Label is OpeningRollTie (Seats tied on Amount and roll again),
	// OpeningRollWon (Actor won with Amount and chooses who goes
	// first) or OpeningRollRolledFor (Actor, the host, or uuid.Nil for
	// the server admin, rolled for Seats). The dice themselves are
	// ordinary EventRollDie events. Public.
	EventOpeningRoll EventKind = "opening_roll"

	// EventStartingPlayer — the winner of the opening roll (Actor)
	// chose who takes the first turn (Target), CR 103.1. ADR 0121 §2.
	// Public.
	EventStartingPlayer EventKind = "starting_player"

	// EventTableRoll — a player rolled a d6 or a d20, or flipped a
	// coin, at the table, for fun (ADR 0121 §5, roll_table_die). It is
	// not a game roll: no effect instructed it (CR 706.1), so it is
	// never an EventRollDie or an EventFlipCoin and no "whenever you
	// roll" or "whenever you win a coin flip" ability can see it, and
	// no watcher matches this kind. Actor rolled; Sides is 6 or 20 with
	// Amount the result, or 0 for a coin with Label "heads" or "tails";
	// RollID names the roll across an undo, which re-emits the event
	// under a new Seq (Game.reemitTableRollsLocked). Public.
	EventTableRoll EventKind = "table_roll"

	// EventSettingsChanged — one table setting changed (ADR 0075
	// §2.3). Actor is the player who changed it (uuid.Nil for the
	// server admin), Label is the setting's key (SettingUndoLimit,
	// SettingAllowSpawn, …) and SettingOld / SettingNew are its
	// values before and after, as text, so the log can narrate
	// "set undos from 1 to 3 per turn". One event per field that
	// actually changed. Public. Added in S35 (#1032).
	EventSettingsChanged EventKind = "settings_changed"

	// EventAwaySeat — the table moved on without a player who was
	// gone (ADR 0177). Label is AwayStandIn (a bot took the seat),
	// AwayConcede (the seat was conceded for them) or AwayTakeBack
	// (the player came back and took their seat from the bot). Target
	// is the seat; Actor is who decided (uuid.Nil for the server
	// admin; the seat itself for a take-back); Amount is how many
	// whole minutes the seat had been offline. Public. Nothing in the
	// rules reads it: the concession that follows AwayConcede is an
	// ordinary EventConcede.
	EventAwaySeat EventKind = "away_seat"

	// EventTableVoteEnded — a vote somebody called at the table (the ⋯
	// menu's "Call a vote…", politics.go) was closed (#8842). Actor
	// called it, Label is the question, VoteOptions the options and
	// Ballots the votes, in seat order. Not a rules vote (CR 701.38):
	// that is EventVotesFinished, and nothing triggers on this kind.
	// Public.
	EventTableVoteEnded EventKind = "table_vote_ended"

	// EventSpawned — somebody put cards or tokens onto the table from
	// nowhere (ADR 0075 §2.4). Actor is who asked (uuid.Nil for the
	// server admin), Target the seat the cards belong to, NewZone
	// where they went, Label the card or token name and Amount how
	// many. ONE event per spawn request; the per-card EventETB and
	// EventTokenCreated events follow it.
	//
	// Public, and the reason the feature is allowed on a live table
	// at all: a spawned Treasure is indistinguishable from a real one
	// on the board, so the log is what tells the table where it came
	// from. The public projection names the zone but NOT the card for
	// a spawn into a hand or a library — see protocol.projectEvent.
	// Added in S35 (#1032).
	EventSpawned EventKind = "spawned"

	// EventConjured — a card's effect conjured a card (conjure.go, ADR
	// 0099 amendment 2026-11-24, #5948). One event per card, emitted
	// before the card lands. Actor is the player who conjured it (its
	// owner, also in Target), Source the object whose ability did it,
	// NewZone where it went, Label the card's name and Amount 1. Public;
	// the log names the zone but not the card for a conjure into a hand
	// or a library, as it does for a spawn.
	EventConjured EventKind = "conjured"

	// EventTokenCardCreated — a card's effect created a "token card" and
	// put it into a hand, a library or a graveyard (S7-11, token_card.go,
	// #6479). One event per card, emitted before the card lands. Actor is
	// the player whose effect made it, Target the player who owns it and
	// whose zone it went to, Source the object whose ability did it,
	// NewZone the zone, Label the card's name and Amount 1. Public: the
	// ability that makes it names it.
	EventTokenCardCreated EventKind = "token_card_created"

	// EventIdleClose — the server closed the table, or warned that it
	// will, because nobody used it (ADR 0211 §4, §6). Label is
	// IdleCloseLobby, IdleCloseGame or IdleCloseBots for a close, and
	// IdleCloseWarning for the warning before a started game is closed;
	// Amount is the whole hours the table had been idle (the minutes,
	// for IdleCloseBots); on a warning, Call is when the game will close
	// (RFC 3339, UTC). No Actor: nobody did it. Public. Nothing in the
	// rules reads it.
	EventIdleClose EventKind = "idle_close"
)

// Event is a single entry in the per-game event log. Tagged union
// shape: Kind selects which of the payload fields are meaningful,
// the rest are zero. Chosen over per-kind interfaces so Clone is
// a simple slice value-copy and wire encoding is flat JSON.
//
// Seq is a monotonic per-Game counter stamped at emit time. First
// event has Seq == 1; zero is the un-stamped sentinel.
type Event struct {
	// CrimeCommitted marks the first qualifying target of a successful
	// cast, activation or triggered-ability placement (CR 700.13).
	// Copies and retargeting leave it false. Additive within schema v8.
	CrimeCommitted bool `json:"crime_committed,omitempty"`

	Seq uint64 `json:"seq"`

	// Batch names the EVENT BATCH this event belongs to: the run of
	// events the engine emitted as one occurrence, which is what
	// "whenever ONE OR MORE …" counts (CR 603.2c). Two events with
	// the same Batch happened at the same time as far as the rules
	// are concerned; two with different Batch values are two separate
	// occurrences, however close together they were and whatever is
	// still on the stack from the first.
	//
	// Stamped at emit time from Game.eventBatch, which advances at
	// exactly one boundary — see beginEventBatchLocked in
	// event_batch.go. Zero is the un-stamped sentinel, as with Seq.
	// Added for #829.
	Batch uint64 `json:"batch,omitempty"`

	Kind EventKind `json:"kind"`

	// BatchSeq groups per-die, per-coin and per-fighter events from one instruction. It is
	// the Seq of that instruction's first event.
	BatchSeq uint64 `json:"batch_seq,omitempty"`

	// Actor is the player responsible for the event (caster,
	// controller, drawing player, etc.). uuid.Nil for admin / SBA
	// paths that have no single actor.
	Actor uuid.UUID `json:"actor,omitempty"`

	// Source is the card whose effect produced the event
	// (Lightning Bolt that dealt the damage, Counterspell that
	// countered, the ETB creature itself). uuid.Nil when the event
	// isn't tied to a specific source card (e.g. manual ChangeLife
	// via the player header).
	Source uuid.UUID `json:"source,omitempty"`

	// EffectController is, on EventControlChanged, the controller of the
	// effect that took control (the player whose spell or ability did it);
	// zero when control reverted. A permanent a player's own effect gave
	// away is a donation by that player (Elusen, the Giving, #6479).
	// Additive within the snapshot version (#522).
	EffectController uuid.UUID `json:"effectController,omitempty"`

	// Target is the thing the event acts on: a player for life /
	// damage events, a card for zone moves / counters / tap / ETB.
	// Consumers key off of Kind to decide how to interpret.
	Target uuid.UUID `json:"target,omitempty"`

	// CardID names the card the event references. For ZoneMove /
	// DrawCard / Mill / Discard it's the moved card. For Cast /
	// Resolve it's the spell. For TokenCreated it's the new token.
	CardID uuid.UUID `json:"card_id,omitempty"`

	// StackItemID names the stack item the event is about, when the
	// event is about one. Set on EventBecomesTarget (S30, for ward).
	//
	// It is NOT the same as Source, and the difference is the whole
	// reason the field exists. For a SPELL the two coincide: the
	// StackItem's ID equals the spell card's InstanceID. For an
	// ACTIVATED or TRIGGERED ability they do not — the item carries
	// a freshly minted UUID and Source names the permanent the
	// ability came from, which stays on the battlefield. So an
	// effect that has to act on "the spell or ability that targeted
	// me" — counter it, copy it, redirect it — cannot get there from
	// Source alone, and ward is the first effect that has to.
	StackItemID uuid.UUID `json:"stack_item_id,omitempty"`

	// TargeterKind is what KIND of object did the targeting, on an
	// EventBecomesTarget: spell, activated or triggered (#3779). It is
	// read off the stack item at the moment the event is emitted, so a
	// trigger that must tell "an activated ability" from "a spell or a
	// triggered ability" (Professor Hojo) does not have to look the item
	// up on the stack itself, where it may already be gone by the time a
	// later reader asks. Empty on every other event, and on a
	// became-target event whose item was not on the stack (none today).
	TargeterKind StackItemKind `json:"targeter_kind,omitempty"`

	// TargeterKeyword names the KEYWORD ability that did the targeting,
	// on an EventBecomesTarget whose targeter is a triggered ability a
	// keyword's constructor built: "backup" (CR 702.165a) for a backup
	// ability (#5651). It is the catalog row's TriggeredAbility.Keyword,
	// read through the row the stack item names (targeterKeyword) at the
	// moment the event is emitted, for the reason TargeterKind is. A copy
	// of the ability names the same row, so it reads the same (CR 707.10).
	// Empty for a spell, an activated ability, a hand-written trigger and
	// every other event.
	TargeterKeyword string `json:"targeter_keyword,omitempty"`

	// TargeterAbility is the catalog row (ADR 0041 P9) of the backup
	// ability that did the targeting, on an EventBecomesTarget whose
	// TargeterKeyword is "backup": what the ability shares is read off the
	// row (BackupSharesOf) whether or not the item is still on the stack
	// when a watcher resolves (Huge Truck, S82 seam S11-01). Nil on every
	// other event.
	TargeterAbility *AbilityRef `json:"targeter_ability,omitempty"`

	// TargetChooser is the player who chose this target, on an
	// EventBecomesTarget a change of targets emits (CR 115.7) when that
	// player is not the spell's or ability's controller: Deflecting
	// Swat's caster turning an opponent's Terminate on a third
	// permanent. Actor stays the controller, which ward and "an
	// opponent controls" read. Nil on an announcement and on a change
	// the controller chose. The arena's pressure record credits the
	// aim to the chooser (#10113). Additive within schema v9.
	TargetChooser uuid.UUID `json:"target_chooser,omitempty"`

	// ResolvedStackItemID names the item that left the stack, on an
	// ABILITY's EventResolve / EventFizzle (ADR 0119 §3), so the public
	// log can say which item it was. A separate field from StackItemID
	// because stamping that one would change values frozen in the v7
	// snapshot fixtures. A spell's resolve and fizzle leave it unset:
	// CardID is its item ID.
	ResolvedStackItemID uuid.UUID `json:"resolved_stack_item_id,omitempty"`

	// AboutPlayer is, on an ability's EventTrigger, EventResolve,
	// EventResolutionFinished and EventFizzle, the player this instance
	// is for (TriggerContext.AboutPlayer), so the public log can tell the
	// team's instances apart (#9448). Nil otherwise.
	AboutPlayer *uuid.UUID `json:"about_player,omitempty"`

	// LogDeferred marks an EventResolve whose resolution paused on one
	// of its own prompts (#3613). The public log writes no line for it;
	// the item's EventResolutionFinished, after the answer, carries the
	// "… resolved" line instead. Set under the lock that emitted the
	// event, before anything reads it (resolution_tail.go).
	LogDeferred bool `json:"log_deferred,omitempty"`

	// Amount is the signed / count payload: damage dealt, life
	// delta, number of cards, counter count after the change.
	Amount int `json:"amount,omitempty"`

	// DamageNotLifeLoss is the part of an EventDealDamage to a PLAYER
	// that cost that player no life (#2105): all of it when the source
	// had infect, or was dealt as though it had (CR 120.3b, CR 702.90b),
	// and all of it when the player's life total can't change (CR 119.8,
	// ADR 0085). The damage is still DEALT either way, so Amount keeps
	// the damage and "whenever ~ is dealt damage" readers are unchanged;
	// a life-loss reader asks DamageLifeLoss instead.
	//
	// Stored as the part NOT lost rather than the part lost so that the
	// zero value is the ordinary case: an event written before this field
	// existed (a restore point's queued trigger, this turn's log) reads as
	// the life loss it was taken for when it was written.
	//
	// NEGATIVE when the damage cost MORE life than it dealt (ADR 0169 §4):
	// a "lose twice that much life" replacement (Bloodletter of Aclazotz)
	// turns 3 damage into 6 life lost, recorded as -3, so DamageLifeLoss
	// reads 6 with no new field and no snapshot change.
	DamageNotLifeLoss int `json:"damage_not_life_loss,omitempty"`

	// ExcessDamage is, on an EventDealDamage to a creature or planeswalker,
	// how much of Amount was excess damage (CR 120.10, the greatest of the
	// amounts for a permanent that is both), judged as the damage landed.
	// 0 for any other event. Additive (#5908): "is dealt excess damage".
	ExcessDamage int `json:"excess_damage,omitempty"`

	// Lethal is, on an EventDealDamage to a creature, whether the damage
	// was lethal damage as it landed: at least the creature's toughness
	// less the damage already marked on it (CR 120.6), any nonzero amount
	// from a source with deathtouch (CR 120.4a's reading of 702.2). False
	// for any other event. Additive (S10-20, #6479): "deals lethal damage
	// to a creature" (The Zonian Brawler).
	Lethal bool `json:"lethal,omitempty"`

	// DamageCause is, on a noncombat EventDealDamage a creature dealt to
	// another creature, the instruction that made it deal the damage:
	// DamageCauseFight or DamageCauseBite (damage_cause.go). Empty for
	// anything else. Additive (S10-20, #6479).
	DamageCause DamageCause `json:"damage_cause,omitempty"`

	// DamageInstance is the ADR 0108 damage instance an EventDealDamage
	// was dealt in (2026-10-13 amendment): every damage event one
	// instruction or one combat damage step opens shares it, which is
	// what CR 120.3 / 510.2 mean by "at the same time". A "whenever ~
	// is dealt damage" ability that reads the total (BatchTotalDamage,
	// life_batch.go) groups on (Batch, Target, DamageInstance).
	//
	// TRANSIENT, like the counter it names: never serialised, so an
	// event restored from a snapshot reads as zero and groups on the
	// batch alone — the ADR 0107 behaviour, never more than the batch.
	DamageInstance DamageInstance `json:"-"`

	// Round is the table-facing round for EventStepBegan. Amount carries
	// the turn sequence on EventStepBegan and EventTurnBegan; keeping the
	// display value separate lets same-seat and extra turns retain distinct
	// identities.
	Round int `json:"round,omitempty"`

	// LookedAt is the SIZE of a finished keyword action that looks at
	// the top of a library — the "2" in "scry 2" — on EventScry and
	// EventSurveil, and zero on every other kind.
	//
	// A second number rather than a re-purposed Amount, because the
	// two facts are both wanted at once and neither implies the
	// other: Amount is how many cards MOVED (to the bottom, to the
	// graveyard) and a scry 2 that moves one card is not a scry 1.
	// Amount is also what "whenever you scry" payoffs and the
	// surveil tests read, and #1036 was explicit that its meaning
	// must not change.
	//
	// It is the size the action ACTUALLY had, which is two
	// adjustments away from the number printed on the card: the
	// CR 614 keyword-action window may have rewritten the count
	// before the prompt was queued (Crystal Ball's "scry that many
	// plus one" — see keyword_action.go), and a library shorter than
	// the count clamps it (CR 701.22a looks at as many as there are).
	// So it is len(PendingChoice.ScryCards) at the site that answers
	// the prompt, and never the argument ScryForEffect was called
	// with. Added for #1036.
	LookedAt int `json:"looked_at,omitempty"`

	// Label is a free-text qualifier: counter kind
	// ("+1/+1", "loyalty", "poison"), trigger label, error
	// classification. Kept as a string so adding new counter kinds
	// doesn't require a schema change.
	Label string `json:"label,omitempty"`

	// Colors are the distinct colours a payment spent, in WUBRG
	// order, on EventManaSpent (#761). Colourless is not a colour
	// (CR 105.1) and never appears; Amount carries the total number
	// of mana, colourless included.
	//
	// On a payment the engine waived (permissive mode, a ForceCast),
	// the colours of the share the pool paid (#3844), and no event
	// at all when it paid none; the EventCostWarning that
	// accompanies a waived payment tells it apart from a genuinely
	// free cast, whose event is empty.
	//
	// On EventManaAdded (#763) it is the ONE symbol that token
	// carried, "C" included — one event per token, so there is never
	// more than one. Empty on every other event kind.
	Colors []string `json:"colors,omitempty"`

	// SpentSymbols are the mana spent on an EventCumulativeUpkeepPaid
	// payment, one colour symbol per mana ("B", "R", "C"), in the order
	// it was spent (#6188): Balduvian Fallen counts its {B} and {R}.
	// Empty for a payment that is not mana and on every other event.
	SpentSymbols []string `json:"spent_symbols,omitempty"`

	// Sides is the die size for EventRollDie. Call and Won describe an
	// EventFlipCoin; Won is false for a face-only flip. On an
	// EventFizzle, Call FizzleCallCondition says the item was an
	// optional trigger whose intervening "if" no longer held (#3907).
	Sides int    `json:"sides,omitempty"`
	Call  string `json:"call,omitempty"`
	Won   bool   `json:"won,omitempty"`

	// Modifier is, on an EventRollDie, what the instruction added to
	// (negative: subtracted from) the die (CR 706.2, DiceRoll.Modifier,
	// #5681). Amount stays the natural result, the number the die shows,
	// and the result of the roll is Amount + Modifier (RollResult). Zero
	// on a roll with no modifier, on a planar die and on every other
	// kind.
	Modifier int `json:"modifier,omitempty"`

	// PlanarFace is the face a planar die showed on an EventRollDie
	// (CR 901.3a, ADR 0216 §4): PlanarFaceBlank, PlanarFaceChaos or
	// PlanarFacePlaneswalk. Amount is 0 on such an event: the planar die
	// has no numerical result (CR 901.9d). Empty on every other event.
	PlanarFace string `json:"planarFace,omitempty"`

	// RollCause is, on an EventRollDie, what made the player roll: the
	// spell or ability that instructed it, or the CR 505.5 roll to visit
	// (roll_cause.go, S82 gap11 k016, Goblin Blastronauts). Nil on a roll
	// nothing instructed and on every other kind.
	RollCause *RollCause `json:"rollCause,omitempty"`
	// RollSeq is, on an EventRollToVisit and each EventVisitAttraction,
	// the Seq of the EventRollDie of that roll: the visit abilities that
	// "triggered from that roll". Zero on every other kind.
	RollSeq uint64 `json:"rollSeq,omitempty"`

	// Seats are the seat indexes an EventOpeningRoll names: the seats
	// that tied, or the seats the host rolled for (ADR 0121 §3).
	Seats []int `json:"seats,omitempty"`

	// Ballots are every vote of a finished vote, in the order cast, on
	// EventVotesFinished (ADR 0146, amendment 2026-10-13): the record
	// a "whenever players finish voting" trigger reads as it resolves,
	// who voted for which option. Each ballot's Option indexes the
	// vote's own option list, so two ballots with the same Option are
	// votes for the same choice. Copied when the event is emitted, so
	// nothing aliases the vote it came from. Also a table vote's, on
	// EventTableVoteEnded. Empty on every other kind, and on a vote
	// nobody cast a ballot in.
	Ballots []VoteBallot `json:"ballots,omitempty"`

	// VoteOptions are the labels of a secret vote's options, in printed
	// order, on EventVotesRevealed (ADR 0180), so the reveal can name
	// what each ballot was for, and a table vote's options on
	// EventTableVoteEnded. Empty on every other kind.
	VoteOptions []string `json:"vote_options,omitempty"`

	// Words are, on EventStickerPlaced, the words of every name sticker on
	// the object once this one went on, oldest first (ADR 0208). A trigger
	// that counts letters on the object's name stickers ("tap up to X
	// target creatures, X the number of u's in name stickers on this
	// enchantment") reads them from its trigger context, so the clause it
	// announces under is the same on a restored table. Empty on every
	// other kind.
	Words []string `json:"words,omitempty"`

	// RollID is an EventTableRoll's identity (ADR 0121 §5): the
	// game's tableRollNext after the roll, so 1 for the first table
	// roll of a game. It survives the re-emission an undo makes, where
	// Seq does not, and is what a client keys the roll's animation on.
	RollID uint64 `json:"roll_id,omitempty"`

	// Step is the step that began, on EventStepBegan. Typed so a
	// trigger's predicate compares a constant rather than a string
	// (Label still carries the name for the public log). Added in
	// #588.
	Step Step `json:"step,omitempty"`

	// OldZone / NewZone are the zone kinds for ZoneMove-shaped
	// events. Empty string means "not applicable."
	OldZone ZoneKind `json:"old_zone,omitempty"`
	NewZone ZoneKind `json:"new_zone,omitempty"`

	// CounteredTo is where an EventCounterSpell's card really went: its
	// owner's graveyard, or the command zone, exile, a library or a hand
	// when something sent it there instead (#10207). The log reads it to
	// say so. It is not OldZone / NewZone on purpose: the layer listener
	// and the zone-keyed watchers read those, and a counter has always
	// reached them without zones.
	CounteredTo ZoneKind `json:"countered_to,omitempty"`

	// EnteredFrom is the zone an EventETB's permanent came from, and
	// EnteredFromOwner that zone's owner (ADR 0113, amendment
	// 2026-10-08): "enters from YOUR graveyard" compares the owner to the
	// trigger's controller. Empty for a token and a spawned card. These are
	// fields of their own rather than OldZone, because OldZone makes an
	// event look like a zone move to the layer and tally listeners that key
	// on the zones an event names, and an ETB is already announced by the
	// EventZoneMove beside it.
	EnteredFrom      ZoneKind  `json:"entered_from,omitempty"`
	EnteredFromOwner uuid.UUID `json:"entered_from_owner,omitempty"`

	// Played marks a battlefield entry as a PLAY (CR 305.1) rather
	// than an effect PUTTING the permanent onto the battlefield
	// (CR 305.4: "This isn't the same as 'playing a land' and doesn't
	// count as a land played during the current turn"). Set on
	// EventZoneMove and EventTokenCreated when the entry landed —
	// never on the earlier EventCast/EventTrigger that led to it.
	//
	// It mirrors the settled entry's internal landPlay flag
	// (replacements.go), stamped by announceEntryLocked from the
	// entryLanding record every battlefield entry produces
	// (entry_choice.go) — one finisher, so the marker can never drift
	// from the land-drop tally that flag already gates. False, the
	// zero value, is correct for every "put" path (a search, a
	// reanimation, PutFromHandOntoBattlefieldForEffect, an exile or
	// graveyard return with no play permission) AND for a token,
	// which comes from no zone at all and was never played.
	//
	// Meaningful only on a land's own entry — nothing stops it being
	// read off a nonland permanent, but nothing prints a nonland
	// clause that cares. Added for #1326.
	Played bool `json:"played,omitempty"`

	// LandOrdinal is, on a Played entry, how many lands its player has
	// played this turn counting this one (#6213): 1 for the turn's first
	// land play, 2 for the second. Fastbond's "if it wasn't the first
	// land you played this turn" reads it, so the answer is the play's
	// own and not the tally as some later reader finds it. Zero on every
	// entry that is not a land play.
	LandOrdinal int `json:"land_ordinal,omitempty"`

	// BecameToken marks the EventZoneMove from no zone onto the
	// battlefield that announces the token a copy of a permanent spell
	// becomes as it resolves (CR 608.3f, CR 707.10f, #4994). That token
	// is not "created" (CR 111.13), so its arrival is not an
	// EventTokenCreated and nothing that watches creations sees it; the
	// move is what every entry reader (the layer listener, Deep Gnome
	// Terramancer, the trigger doublers) already reads. The flag is for
	// the game log, which tells this move as the token's arrival where it
	// skips a spawn's move from no zone. Additive within schema v9.
	BecameToken bool `json:"became_token,omitempty"`

	// Resolved marks the EventZoneMove that puts an instant or sorcery
	// card into its owner's graveyard from the stack as the last step of
	// its own resolution (CR 608.2n), and no other move: a spell
	// countered, or removed for want of legal targets (CR 608.2b), goes
	// to the same graveyard without it. Haunt on a spell triggers on it
	// ("When this spell is put into a graveyard during its resolution",
	// CR 702.55a, #6083). Additive within the schema version: an older
	// log has no such moves to mark. Engine-internal.
	Resolved bool `json:"resolved,omitempty"`

	// ExiledWith and ExiledWithAbility are the CR 607.2a link a card
	// PLAYED FROM EXILE had while it sat there (Card.ExiledWith and
	// Card.ExiledWithAbility): set on the EventCast of a spell cast from
	// exile and on the Played EventZoneMove of a land played from exile,
	// when the card carried a link. The move clears the card's own
	// link (CR 400.7), so the event is the only place "whenever a player
	// plays a card exiled with Prowl" (Prowl, Stoic Strategist) can read
	// it (#2651, ADR 0066's 2026-10-16 amendment). Nil on every other
	// event. Engine-internal: protocol/log.go does not project them.
	ExiledWith        *PermissionCardRef `json:"exiled_with,omitempty"`
	ExiledWithAbility *AbilityRef        `json:"exiled_with_ability,omitempty"`

	// Unpaid marks an EventCast whose caster DECLARED it cast without
	// paying its mana cost — an effect on paper (#3855, the paper
	// payment picker's free answer). The log reads it to say "<player>
	// cast <card> without paying its mana cost", so the table sees a
	// claim that dodges its Vexing Bauble. Until #3855 it marked every
	// strict-mode Cast anyway (ADR 0118 §2); a one-click Cast anyway now
	// asserts the rest was paid on paper and says so through PaperPaid.
	// False on every other kind. Added for #2188.
	Unpaid bool `json:"unpaid,omitempty"`

	// PaperPaid is the mana an EventCast's caster paid outside the
	// pool, as a cost string (#3855): the mana they declared at the
	// paper payment picker (PaperDeclared), or the shortfall a
	// one-click Cast anyway asserts was paid on paper. Empty for a
	// paid cast and for a permissive cast nobody asked about (ADR 0118
	// owner decision 2). Public, like Unpaid.
	PaperPaid     string `json:"paperPaid,omitempty"`
	PaperDeclared bool   `json:"paperDeclared,omitempty"`

	// AdditionalCostPaid marks an EventCast whose caster paid an additional
	// cost while casting it (CR 118.8, 601.2f; S9-14, Spare Changeling):
	// the spell's own mandatory additional cost, an optional additional cost
	// it or a permanent offered (kicker, buyback, gift, casualty, …),
	// splice, conspire, a Spree or escalate mode cost, or the commander tax
	// (CR 903.8 calls it an additional cost). See
	// castPaidAdditionalCostLocked. Additive within the snapshot version.
	AdditionalCostPaid bool `json:"additional_cost_paid,omitempty"`

	// TreasureManaSpent marks an EventCast that mana from a Treasure helped
	// pay for (#8896, Rain of Riches), off the spell's payment record. "The
	// first spell you cast each turn that mana from a Treasure was spent to
	// cast" counts spells that have since left the stack and taken that
	// record with them. Additive within the snapshot version.
	TreasureManaSpent bool `json:"treasure_mana_spent,omitempty"`

	// DiscardCause is why a discard happened, on EventDiscardCard: an
	// effect's instruction, a cost, or the cleanup step's turn-based
	// action (CR 701.9a, 601.2h, 514.1). Empty on every other kind.
	//
	// It is the distinction the rules draw — ADR 0013 §10a withdrew
	// the voluntary/involuntary framing — and it rides the public event
	// so the log can say why a card was pitched and a payoff that
	// cares reads it beside Source, which names the card that asked.
	// Added with #650.
	DiscardCause DiscardCause `json:"discard_cause,omitempty"`

	// FromRadiation marks an EventChangeLife caused by the rad
	// counters' inherent trigger (CR 728.1a, "life loss from
	// radiation"; rad_counters.go, #2042). False on every other event.
	FromRadiation bool `json:"from_radiation,omitempty"`

	// LifePayment marks an EventChangeLife that was life PAID as a cost
	// (CR 119.4, payLifeAsCostLocked), as against life an effect made a
	// player lose: "whenever a spell or ability you control causes you to
	// lose life" (Sahir, Visitor in Darkness, #5948) reads the second only.
	// False on every other event. Additive within the snapshot version.
	LifePayment bool `json:"life_payment,omitempty"`

	// CardIDs are the cards one keyword action moved together, on the
	// event that names the action rather than a single card: the cards
	// an EventCollectEvidence exiled, in the order named (#5223). Nil on
	// every other event. The slice is never mutated after the event is
	// emitted (the log is shared, #629). Additive within the snapshot
	// version.
	CardIDs []uuid.UUID `json:"card_ids,omitempty"`

	// Cause, CauseController and CauseItem say WHAT moved a card, on
	// the events a routed zone change emits (EventZoneMove, EventMill,
	// EventDiscardCard, EventCounterSpell and the EventLTB beside
	// them): a resolving spell or ability and its controller, a cost
	// and its payer, a special action, a rule, or a manual sandbox
	// move. Empty when nothing was recorded. "A spell or ability you
	// control exiles one or more permanents" (Ranar the Ever-Watchful)
	// reads it — see move_cause.go and ExiledBySpellOrAbilityOf.
	// Engine-internal: protocol/log.go does not project it, except that an
	// EventSacrifice paid as a cost carries Cause "cost" (#4427,
	// announceSacrificeLocked; its payer is the event's Actor), which the
	// log's `sacrifice` line says. Added with #1320.
	Cause           MoveCauseKind `json:"cause,omitempty"`
	CauseController uuid.UUID     `json:"cause_controller,omitempty"`

	// ExploreRevealed is, on EventExplored, the card the explore revealed
	// (CR 701.44a): "explores a land card" and "explores a nonland card"
	// (Nicanzil, Current Conductor) read it where it is now (hand, library
	// or graveyard). Nil when the library was empty and nothing was
	// revealed. Engine-internal, like Cause.
	ExploreRevealed uuid.UUID `json:"explore_revealed,omitempty"`
	CauseItem       uuid.UUID `json:"cause_item,omitempty"`

	// CauseSource and CauseAbility say WHICH ability put a permanent
	// onto the battlefield, on its EventETB (#3933, entry_provenance.go):
	// the resolving item's source object (StackItem.SourceObject) and its
	// catalog row (StackItem.Params.Ability). Kodama of the East Tree's
	// "if it wasn't put onto the battlefield with this ability" reads
	// them (TriggeredAbility.NotPutByThisAbility). Nil on every other
	// event, on an entry no ability made (a land played, a spell
	// resolving into a permanent, a sandbox move), and on an entry made
	// by a spell's effect, which has no catalog row of its own.
	//
	// On an EventSacrifice paid as an activated ability's cost (a mana
	// ability's included), CauseSource is that ability's source object,
	// and CauseAbility is nil (#4427): equal to CardID when a permanent
	// was sacrificed for its own ability (a fetch land, a Treasure).
	// NotPutByThisAbility reads EventETB alone, so it never sees one.
	//
	// On an EventCounterSpell, CauseSource is the card that countered
	// (#7596): the countering spell, or the source of the countering
	// ability. The log names it. Nil for a sandbox counter.
	CauseSource  *ObjectRef  `json:"cause_source,omitempty"`
	CauseAbility *AbilityRef `json:"cause_ability,omitempty"`

	// LeaveCause and LeaveSource say WHY a permanent left the battlefield
	// and which card was behind it, on the EventZoneMove of that exit
	// (#4395, ADR 0209 §3, leave_cause.go): a destroy, a state-based
	// action, a sacrifice, an exile, a bounce or something else. Separate
	// from Cause above, which says what KIND of thing moved a card (a
	// resolving item, a cost, a rule); this says which verb, and it is
	// set by the two movers that perform every battlefield exit, never
	// per card. LeaveSource is the card whose resolution is behind the
	// batch, and is a field of its own because Event.Source on a zone
	// move means something else to the trigger harvester and is left
	// alone. Empty on every other event, and on a zone move that is not
	// a battlefield exit. Additive within the snapshot version.
	LeaveCause  LeaveCause `json:"leave_cause,omitempty"`
	LeaveSource uuid.UUID  `json:"leave_source,omitempty"`
	// LeaveController is the controller of the resolving spell or ability
	// behind a battlefield exit made by an effect (#5929, Karmic Justice's
	// "a spell or ability an opponent controls destroys ..."): the player who
	// controlled the object whose resolution moved it, uuid.Nil for a cost, a
	// rule, a state-based action nobody's resolution caused, and every other
	// event. Additive within the snapshot version.
	LeaveController uuid.UUID `json:"leave_controller,omitempty"`

	// PublicNames maps a referenced token's ID to its name, captured
	// when the event was emitted so the log can still name a token that
	// has since ceased to exist (#3609, public_names.go), and likewise a
	// copy of a spell (#7596). An EventPlayerEliminated carries every
	// public card the player leaving takes with them. Only ones every
	// seat could see; never a hidden or face-down card.
	PublicNames map[uuid.UUID]string `json:"public_names,omitempty"`

	// NamesThen maps a referenced card's ID to the name it had when the
	// event was emitted, for a card whose name can change afterwards
	// (#7646, public_names.go), so its log lines keep it. Never a hidden
	// or face-down card. Additive within the snapshot version.
	NamesThen map[uuid.UUID]string `json:"names_then,omitempty"`

	// PoisonLethal is, on an EventPlayerEliminated labelled "poison", the
	// number of poison counters that lost the player the game when it was
	// not CR 704.5c's ten: a Two-Headed Giant team's fifteen (CR 704.6b,
	// #9351), or ten plus a Poison Tolerance. Zero for ten, on every other
	// event and on one written before it. Additive within the snapshot
	// version.
	PoisonLethal int `json:"poison_lethal,omitempty"`

	// FinalLife is, on an EventPlayerEliminated, the player's life total
	// as they left the game (#10167): below zero when damage or life loss
	// took them past it (CR 119.3, 704.5a), and at a Two-Headed Giant
	// table the team's shared total (CR 810.4). A pointer, since 0 is a
	// real final total; nil on every other event and on one written
	// before it. Additive within the snapshot version.
	FinalLife *int `json:"final_life,omitempty"`

	// ErrorMsg carries the failure reason on EventEffectError.
	ErrorMsg string `json:"error_msg,omitempty"`

	// AnswerKey is the standing-answer key an EventAutoAnswer answered
	// under (ADR 0127 §6). The log carries it to the chooser alone, so
	// the notice's "Ask me next time" can remove the rule. Empty on
	// every other kind.
	AnswerKey string `json:"answer_key,omitempty"`

	// RevealSeq groups the per-card EventRevealCards events of ONE
	// reveal, and is the Seq the first of them was stamped with.
	// "Reveal the top five cards of your library" is five events —
	// one per card, because CardID names exactly one — and the table
	// saw one thing, not five. protocol.publicRevealsOf keys on this
	// to put them back together.
	//
	// Deliberately an explicit key rather than inferred from
	// adjacency: two reveals in one resolution (each opponent reveals
	// their top card) are adjacent and are not the same
	// announcement. Deliberately a Seq rather than a fresh UUID so a
	// replayed game produces a byte-identical event stream.
	//
	// Zero on every other kind. Added in S22.
	RevealSeq uint64 `json:"reveal_seq,omitempty"`

	// RevealTo is set on an EventRevealCards that a library search
	// made: the zone the searcher is sending the found card to
	// ("battlefield" for a fetch, "hand" for Kodama's Reach). Empty on
	// every other reveal. The card still does not move; this says where
	// the search is taking it, so the log and banner can say "fetched"
	// instead of "revealed" when nothing was revealed. Added with #2965.
	RevealTo ZoneKind `json:"reveal_to,omitempty"`

	// Combat marks an EventDealDamage as combat damage (CR 510) —
	// dealt by an attacking or blocking creature in the combat
	// damage step, including trample overflow routed through the
	// damage-assignment prompt. False for spell / ability damage
	// (Lightning Bolt, Sulfuric Vortex). Combat-damage events also
	// carry the dealing creature's controller in Actor, captured at
	// emit time (the creature may die to simultaneous damage before
	// a downstream prompt is answered). "Whenever ~ deals combat
	// damage to a player" triggers read both. Added in S19 sub-PR 7.
	Combat bool `json:"combat,omitempty"`

	// SourceName is, on a combat EventDealDamage, the name of the dealing
	// object as it was when it dealt the damage (its layered name: a copy
	// has the copied name, CR 707.2), captured at emit time because the
	// source may since have left the game or been changed. "Each opponent
	// dealt combat damage this game by a creature named Gollum, Obsessed
	// Stalker" reads it off the append-only log. On an EventTargetsChosen
	// that a change of targets emitted, it is the name of the object whose
	// effect changed them (#6228). Empty on every other event.
	// Additive within schema v9.
	SourceName string `json:"source_name,omitempty"`

	// Exhaust marks an EventActivateAbility or
	// EventManaAbilityActivated whose ability prints the exhaust
	// keyword — "Activate each exhaust ability only once" (#1181,
	// #1183). False on every other event, and on the ordinary
	// activations that are nearly all of them.
	//
	// A bit on the event rather than a lookup a watcher does for
	// itself, because by the time a watcher runs the ability's source
	// may be gone (a SacrificeSelf cost) and its ability list may have
	// been renumbered or removed; the announcement is the only moment
	// the fact is reliably knowable. Added for #1184.
	Exhaust bool `json:"exhaust,omitempty"`

	// Boast marks an EventActivateAbility whose ability is a boast
	// ability (CR 702.142a, #2697): "Whenever you activate a boast
	// ability" (Frenzied Raider). A bit on the event for Exhaust's
	// reason — the announcement is the one moment the fact is reliably
	// knowable. False on every other event.
	Boast bool `json:"boast,omitempty"`

	// TapSymbol marks an EventActivateAbility or EventManaAbilityActivated
	// whose cost includes the {T} symbol (CR 107.5): Haunting Wind's,
	// Powerleech's and Artifact Possession's "activates an [artifact's]
	// ability without {T} in its activation cost" read its absence. Stamped at
	// the announcement for Exhaust's reason. An EventManaAbilityResolved
	// carries it too, for "whenever a player taps a land for mana"
	// (Manabarbs). False on every other event.
	// Additive within schema v9 (S82 OLD b885, b886, b887).
	TapSymbol bool `json:"tap_symbol,omitempty"`

	// PowerUp marks an EventActivateAbility whose ability is a power-up
	// ability (CR 702.193a, #4527): "whenever you activate a power-up
	// ability" (Marvel Boy, Noh-Varr). Stamped at the announcement for
	// Exhaust's reason. False on every other event. Additive within
	// schema v9.
	PowerUp bool `json:"power_up,omitempty"`

	// Loyalty marks an EventActivateAbility whose ability is a loyalty
	// ability — one with a loyalty symbol in its cost (CR 606.2),
	// printed or granted (ADR 0109 §2). "Whenever you activate a loyalty
	// ability of enchanted planeswalker" (Elspeth's Talent, Rowan's
	// Talent) reads it. A bit on the event for Exhaust's reason: by the
	// time a watcher runs, the row may have been renumbered or the grant
	// that gave it may be gone, and the announcement is the one moment
	// the fact is plainly knowable. False on every other event.
	//
	// Read only as the trigger is harvested, never at resolution, so a
	// binary that drops the key from a restored trigger's event loses
	// nothing it acts on.
	Loyalty bool `json:"loyalty,omitempty"`

	// XCost marks an EventActivateAbility whose ability has an {X} mana
	// symbol in its activation cost (CR 107.3a): "whenever you ... activate
	// an ability, if that ability's activation cost contains {X}, copy that
	// ability" (Unbound Flourishing). Only the mana component counts; an
	// ability whose cost merely says X without the symbol (a "-X" loyalty
	// cost, "remove X counters") does not. A bit on the event for Exhaust's
	// reason: the announcement is the one moment the ability's cost is
	// plainly knowable. False on every other event. Additive within
	// schema v9.
	XCost bool `json:"x_cost,omitempty"`

	// TapCost marks an EventActivateAbility whose ability has the {T}
	// symbol in its activation cost (CR 107.5): "whenever a player
	// activates an ability of enchanted creature with {T} in its
	// activation cost that isn't a mana ability" (Imprison, S82 OLD
	// batch 869). Only the tap symbol counts, not "tap an untapped
	// creature you control" and not the untap symbol. A mana ability
	// never reaches this event. False on every other event. A bit on
	// the event for Exhaust's reason: the announcement is the one moment
	// the ability's cost is plainly knowable. Additive within schema v9.
	TapCost bool `json:"tap_cost,omitempty"`

	// ActivatedFrom is, on an EventActivateAbility and an
	// EventManaAbilityActivated (#7665), the zone the ability's
	// source was in as it was activated (CR 602.2): the graveyard for an
	// unearth or a graveyard ability, the hand for cycling, the battlefield
	// for nearly every other. "Whenever you ... activate an ability of a
	// card in your graveyard" (Neerdiv, Devious Diver, S82 BNS batch 51)
	// reads it, for Exhaust's reason: a cost may already have moved the
	// source (an embalm or eternalize exiles it) by the time a watcher runs.
	// Empty for the battlefield and on every other event. Additive within the schema.
	ActivatedFrom ZoneKind `json:"activated_from,omitempty"`

	// LifePaid is, on an EventActivateAbility, the life the activator
	// paid to activate the ability: PaidCost.LifePaid as the
	// announcement finished paying, so a printed "Pay N life" component
	// (CR 119.4), the life an X or a counted life cost came to, and 2
	// for each Phyrexian mana symbol paid with life (CR 107.4f), all in
	// one total. "Whenever you activate an ability that isn't a mana
	// ability, if life was paid to activate it, you may pay that much
	// life again" (Verrak, Warped Sengir, #5662) reads it for both the
	// "if" and the amount. On the event for Exhaust's reason, and one
	// more: the ability may have left the stack by the time the trigger
	// resolves, and CR 603.4 still asks what was paid. Zero when no
	// life was paid, and on every other event. Additive within schema
	// v9.
	LifePaid int `json:"life_paid,omitempty"`

	// Converted marks an EventTransform whose turn-over was a CONVERT
	// (CR 701.28a, ADR 0152 §2, owner decision 1) rather than a
	// transform. A convert follows the rules for transforming, so every
	// reader EventTransform already has — the layer bump, a "transforms
	// into" trigger (CR 701.27e names both actions), the "as this
	// transforms" clause (CR 712.20) — sees it with no second case. A
	// plain "whenever this transforms" reader checks !Converted, and
	// the log says "converted" instead of "transformed". False on every
	// other event.
	Converted bool `json:"converted,omitempty"`

	// CombatStep names which combat damage step dealt a combat
	// EventDealDamage: CombatStepFirstStrike or CombatStepRegular
	// (CR 510.4 — when a creature has first strike or double strike
	// as combat damage begins, the phase has two combat damage steps).
	//
	// Set ONLY when the first-strike pass ran. A combat with no first
	// strike or double strike anywhere has one step, and its damage
	// stays untagged (""), so the tag's presence alone tells a
	// consumer there is something to sequence. Untagged is also what
	// an event written before the field existed decodes as, which is
	// the same answer. Never set on non-combat damage.
	//
	// Written in exactly one place, emitDealDamageLocked, from the
	// damage tail — so a paused event (a CR 616 ordering prompt, or a
	// CR 510.1c assignment prompt answered later) carries the step it
	// was created in, not the one current when it lands. Added for
	// #187 (ADR 0053 Decision 1).
	CombatStep string `json:"combat_step,omitempty"`

	// AlreadyAttached marks an EventAttach whose attachment was already
	// attached to that host (the same object, CR 400.7): by CR 701.3b the
	// effect does nothing, so the public log writes no line for it and the
	// client plays no cue (#4444). The event still fires, because
	// AttachForEffect still restamps the attachment's timestamp and the
	// layer pass has to see that. Written only by AttachForEffect; absent
	// on every other kind and on an event recorded before the field
	// existed, which reads as a real attach.
	AlreadyAttached bool `json:"already_attached,omitempty"`

	// AttackingTarget, BlockingTarget and Blocked are a leaving
	// permanent's COMBAT STATE as it last existed on the battlefield,
	// on EventLTB only (#1661, CR 603.10a): the player, planeswalker
	// or battle it was attacking (Card.AttackingTarget's domain), the
	// attacker it was blocking (Card.BlockingTarget), and whether it
	// was a blocked attacker (CR 509.1h). All zero for a permanent
	// that was not in combat, or had been removed from it (CR 506.4)
	// before it left.
	//
	// On the event because the card cannot say any more. Leaving the
	// battlefield takes a permanent out of combat, and MoveCard clears
	// both fields before the event fires — so "whenever an attacking
	// creature dies" (Kardur, Doomscourge), "whenever a blocking
	// creature dies" (Death Tyrant) and Garna's "if it was attacking"
	// read them here, as every other watcher reads Actor and NewZone.
	// Taken in battlefieldExitLocked, the one step every battlefield
	// exit runs, so combat damage, a removal spell mid-combat and a
	// sacrifice all report the same facts. Engine-internal:
	// protocol/log.go does not project them. See ADR 0027's
	// 2026-09-28 amendment.
	AttackingTarget uuid.UUID `json:"attacking_target,omitempty"`
	BlockingTarget  uuid.UUID `json:"blocking_target,omitempty"`
	Blocked         bool      `json:"blocked,omitempty"`

	// LastKnownTypes is a leaving permanent's CARD TYPES as it last
	// existed on the battlefield, on EventLTB only (#1675, CR
	// 603.10a): its post-layer Characteristic.Types ("Creature",
	// "Artifact", …), read with the card still on the battlefield.
	//
	// On the event for the same reason as the combat state above. A
	// permanent that was a creature only because of an effect — a
	// crewed Vehicle, an animated manland, a Gideon on his own turn —
	// is not one in the graveyard, where every effect that made it
	// one has stopped applying. "Whenever a creature dies" (Blood
	// Artist, Grave Pact) reads the type here, never off the card it
	// finds in the graveyard. Nil on every other kind; read it through
	// WasType, which also says whether the event carries it at all.
	// Engine-internal: protocol/log.go does not project it. See ADR
	// 0027's 2026-09-28 amendment (#1675).
	LastKnownTypes []string `json:"last_known_types,omitempty"`

	// LastKnownSubtypes / LastKnownAllCreatureTypes are the same
	// permanent's SUBTYPES as it last existed, on EventLTB only
	// (#1679, CR 603.10a): its post-layer Characteristic.Subtypes, and
	// whether it was every creature type (a changeling, or a creature
	// under Maskwood Nexus) — one flag rather than ~345 subtypes. A
	// creature that was a Zombie only through a grant is not one in
	// the graveyard, so "whenever another Zombie you control dies"
	// (Diregraf Captain) reads the subtype here. Read them through
	// WasSubtype, which answers as Card.HasSubtype did on the
	// battlefield. Engine-internal, like LastKnownTypes. See ADR
	// 0027's 2026-09-28 amendment (#1679).
	LastKnownSubtypes         []string `json:"last_known_subtypes,omitempty"`
	LastKnownAllCreatureTypes bool     `json:"last_known_all_creature_types,omitempty"`

	// LastKnownSupertypes is the same permanent's SUPERTYPES as it
	// last existed, on EventLTB only (#1682, CR 603.10a): its
	// post-layer Characteristic.Supertypes ("Legendary", "Snow", …). A
	// Clone that copied a legend was legendary on the battlefield and
	// is a plain Clone in the graveyard, so "whenever a legendary
	// creature you control dies" (Rakdos Joins Up) reads it here, via
	// WasSupertype. Engine-internal, like LastKnownTypes. See ADR
	// 0027's 2026-09-28 amendment (#1682).
	LastKnownSupertypes []string `json:"last_known_supertypes,omitempty"`

	// LastKnownController is the player who controlled the same
	// permanent as it last existed, on EventLTB only (#1682, CR
	// 603.10a). "Whenever a creature you control dies" asks about the
	// permanent, and a card in a graveyard has no controller (CR
	// 108.4); a stolen creature sacrificed by its thief died under
	// the thief's control, whoever owns the card. Read it through
	// LeftUnderControlOf, which also says whether the event carries
	// it. uuid.Nil on every other kind and on an unstamped EventLTB.
	// Engine-internal, like LastKnownTypes. See ADR 0027's 2026-09-28
	// amendment (#1682).
	LastKnownController uuid.UUID `json:"last_known_controller,omitempty"`

	// LastKnownColors is the same permanent's COLOURS as it last
	// existed, on EventLTB only (#1689, CR 603.10a): its post-layer
	// Card.EffectiveColors ("B", "U", …). A creature that was black
	// only because of an effect (Darkest Hour, a black-making static,
	// an Aura) is not one in the graveyard, so "whenever another black
	// creature you control dies" (Teysa, Orzhov Scion) reads the
	// colour here, via WasColor. Engine-internal, like LastKnownTypes.
	// See ADR 0027's 2026-09-28 amendment (#1689).
	LastKnownColors []string `json:"last_known_colors,omitempty"`

	// LastKnownKeywords is the same permanent's keyword abilities as it
	// last existed on the battlefield (#4613, CR 603.10a): the post-layer
	// ability tokens, so a keyword an effect gave it counts and one an
	// effect took away does not. Read it through WasKeyword. Engine-internal,
	// like LastKnownTypes. Additive within the snapshot schema: omitted when
	// empty.
	LastKnownKeywords []string `json:"last_known_keywords,omitempty"`

	// LastKnownFaceDown is whether the same permanent was face down as it
	// last existed (a CR 708.2 permanent state): Yarus, Roar of the Old Gods'
	// "whenever a face-down creature you control dies". Engine-internal,
	// like LastKnownTypes; additive (#4452).
	LastKnownFaceDown bool `json:"last_known_face_down,omitempty"`

	// AttackingAlone / BlockingAlone are whether the same permanent was
	// attacking alone or blocking alone as it last existed, on EventLTB
	// only (#6098, CR 506.5: "attacking but no other creatures are").
	// Judged against the whole simultaneous event: a creature that dies
	// together with the only other attacker was not attacking alone,
	// even though the other one left first (exit_alone.go). Thijarian
	// Witness's "if it was attacking or blocking alone". Engine-internal,
	// like LastKnownTypes; additive.
	AttackingAlone bool `json:"attacking_alone,omitempty"`
	BlockingAlone  bool `json:"blocking_alone,omitempty"`

	// SettingOld / SettingNew are a table setting's value before and
	// after an EventSettingsChanged, formatted as text: an int as
	// decimal ("-1" is UndoUnlimited), a bool as "true"/"false", an
	// enum as its string value. Empty on every other kind. Added in
	// S35 (#1032, ADR 0075).
	SettingOld string `json:"setting_old,omitempty"`
	SettingNew string `json:"setting_new,omitempty"`

	// TapCause is why an EventTapCard happened, when a card asks
	// (#4534): TapCauseTeamwork on a creature tapped to pay a teamwork
	// cost (CR 702.194a), which is Agent Maria Hill's "becomes tapped
	// to pay a teamwork cost". Empty on every other tap and every
	// other kind. It is an event fact, so it rides the trigger
	// context verbatim into a snapshot. Additive within the snapshot
	// schema: omitted when empty.
	TapCause string `json:"tap_cause,omitempty"`

	// TappedBy is the player whose spell or ability instructed an
	// EventTapCard's tap ("tap target creature", "tap that creature"):
	// the effect's controller. Empty for a tap a cost, the untap
	// rules or an attack made. It is what "whenever you tap an untapped
	// creature an opponent controls" reads. It is an event fact, so it
	// rides the trigger context into a snapshot. Additive within the
	// snapshot schema: omitted when empty.
	TappedBy uuid.UUID `json:"tapped_by,omitempty"`

	// UntappedBy is EventUntapCard's twin of TappedBy (S11-05, ADR 0239):
	// the player who untapped the permanent, a cost's payer, the
	// controller of the effect that untapped it, or in the untap step the
	// permanent's controller (untapCauseLocked). Empty for a sandbox
	// untap. "Whenever you untap another permanent" (Ham Sandwich) reads
	// it. Its own field rather than TappedBy, so an untap event written
	// before it reads back exactly as it was. Additive within the snapshot
	// schema.
	UntappedBy uuid.UUID `json:"untapped_by,omitempty"`

	// PutBy is the player who PUT an EventETB's permanent onto the
	// battlefield (#5746): a land play's player (CR 305.1), a resolving
	// permanent spell's controller, the resolving spell or ability's
	// controller for an effect's put (CR 608.2c), or the player an
	// instruction names (CR 110.2a) — the same reading Arboria's record
	// takes (entryPutterLocked, last_turn_actions.go). It is not always
	// the player the permanent entered under. Thelon's Chant's "whenever
	// a player puts a Swamp onto the battlefield, … deals 3 damage to that
	// player" reads it ("damages the player putting the land onto the
	// battlefield, even if they are not the controller of the land").
	// Empty on a sandbox move with no entry pipeline behind it. It is an
	// event fact, so it rides the trigger context into a snapshot.
	// Additive within the snapshot schema: omitted when empty.
	PutBy uuid.UUID `json:"put_by,omitempty"`
}

// TapCauseTeamwork is Event.TapCause for a creature tapped to pay a
// teamwork cost (CR 702.194a). The string is on disk inside stack
// items' trigger contexts: never rename it, never reuse it.
const TapCauseTeamwork = "teamwork"

// DamageLifeLoss is the life an EventDealDamage cost the player it was
// dealt to (#2105, CR 119.2, CR 120.3a): its Amount less the part that
// cost no life (DamageNotLifeLoss: infect, or a life total that can't
// change), or plus the extra a life-loss replacement added (a negative
// DamageNotLifeLoss, ADR 0169). 0 for any other kind of event. Damage to a permanent is the
// caller's to rule out by checking that Target is a player, as every
// life-loss reader already does.
func (ev Event) DamageLifeLoss() int {
	if ev.Kind != EventDealDamage {
		return 0
	}
	return max(ev.Amount-ev.DamageNotLifeLoss, 0)
}

// The two values of Event.CombatStep (and DamageAssignmentFrame's
// CombatStep). Plain strings rather than a named type: they are wire
// values, copied verbatim onto protocol.LogEvent.combat_step.
const (
	// CombatStepFirstStrike is the first combat damage step: creatures
	// with first strike or double strike deal their damage (CR 510.4).
	CombatStepFirstStrike = "first_strike"
	// CombatStepRegular is the second combat damage step, run after a
	// first-strike step: creatures with double strike, and creatures
	// that had neither keyword as the first step began, deal theirs
	// (CR 510.4). The engine reads the keywords as the second pass
	// begins instead — that gap is #716, not this tag's concern.
	CombatStepRegular = "regular"
	// CombatStepLastStrike is the combat damage step after the regular
	// one (S8-17): creatures with last strike or triple strike deal
	// theirs.
	CombatStepLastStrike = "last_strike"
)

// emitBecameTargetLocked fans one EventBecomesTarget out per object or
// player in `targets`: a slot that names one already named is folded
// into it (#9959, below). Called from every site that finishes choosing
// targets for a spell or ability: the cast path, the catalog
// activation (activated.go), the manual sandbox activation
// (mutations.go), a copy's creation (spell_copy.go, ability_copy.go),
// a change of targets (retarget.go), and — for every triggered
// ability, harvested or manually announced — the CR 603.3b drain that
// places it (announcePlacedTargetsLocked, mutations.go, #1539). A
// trigger's targets are chosen as it is put on the stack, and what
// that sets off waits for the whole batch to be placed, so its event
// is owed (StackItem.TargetsAnnouncePending) until the drain places
// it rather than emitted when its target prompt closes. One helper,
// so a card watching for
// "becomes the target" cannot see a different board depending on
// which verb announced (#968 was the sandbox activation missing).
//
// `actor` is the controller of the spell or ability, `source` is its
// source card and `itemID` is its stack item. TargetSelf /
// TargetNone slots are skipped — neither names an object anyone else
// chose.
//
// `source` and `itemID` are equal for a cast spell and differ for an
// ability; see Event.StackItemID for why both are carried. Every
// caller names an item: ward reads StackItemID to counter the object
// that targeted, and Source would be the permanent the ability came
// from.
//
// Emitted AFTER the item exists, so a trigger harvested off this
// event lands on PendingTriggers above the thing that targeted.
// Caller must hold g.mu.
func (g *Game) emitBecameTargetLocked(actor, source, itemID uuid.UUID, targets []TargetRef, announcedCrimeSlot ...int) {
	g.emitBecameTargetChosenByLocked(actor, uuid.Nil, source, itemID, targets, announcedCrimeSlot...)
}

// emitBecameTargetChosenByLocked is emitBecameTargetLocked for a change
// of targets: `chooser`, when it is not uuid.Nil or `actor`, rides on
// each event as TargetChooser. Caller must hold g.mu.
func (g *Game) emitBecameTargetChosenByLocked(actor, chooser, source, itemID uuid.UUID, targets []TargetRef, announcedCrimeSlot ...int) {
	if chooser == actor {
		chooser = uuid.Nil
	}
	g.recordTargetObjectsLocked(itemID, targets)
	crimeSlot := -1
	if len(announcedCrimeSlot) > 0 {
		crimeSlot = announcedCrimeSlot[0]
	}
	// #3779: what kind of object is doing the targeting, taken once for
	// the whole fan-out. Every caller creates its item before it emits
	// (the doc above), so the stack answers; a missing item reads empty.
	var kind StackItemKind
	var keyword string
	var ability *AbilityRef
	if item := g.StackMeta[itemID]; item != nil {
		kind = item.Kind
		keyword = targeterKeyword(item)
		if keyword == KeywordBackup {
			ref := *item.Params.Ability
			ability = &ref
		}
	}
	// #9959: an object or player becomes the target of one spell or
	// ability once, however many of its instances of the word "target"
	// name it ("the chosen objects and/or players each become a target of
	// that spell", CR 601.2c). That is one trigger event, and an ability
	// triggers once for it (CR 603.2c), ward's "becomes the target of a
	// spell or ability" (CR 702.21a) included: an Eldrazi Confluence copy
	// with three +3/-3 modes at one warded creature triggers its ward
	// once, not three times. Each distinct object still gets its own event. A crime
	// announced on a repeated slot rides on that object's one event.
	type targeted struct {
		kind TargetRefKind
		id   uuid.UUID
	}
	first := make(map[targeted]int, len(targets))
	crimeOn := -1
	for i, t := range targets {
		k := targeted{t.Kind, t.ID}
		j, seen := first[k]
		if !seen {
			first[k] = i
			j = i
		}
		if i == crimeSlot {
			crimeOn = j
		}
	}
	for i, t := range targets {
		if first[targeted{t.Kind, t.ID}] != i {
			continue
		}
		switch t.Kind {
		case TargetCard:
			g.EmitEvent(Event{
				Kind:            EventBecomesTarget,
				Actor:           actor,
				Source:          source,
				StackItemID:     itemID,
				TargeterKind:    kind,
				TargeterKeyword: keyword,
				TargeterAbility: ability,
				Target:          t.ID,
				CardID:          t.ID,
				CrimeCommitted:  i == crimeOn,
				TargetChooser:   chooser,
			})
		case TargetPlayer:
			g.EmitEvent(Event{
				Kind:            EventBecomesTarget,
				Actor:           actor,
				Source:          source,
				StackItemID:     itemID,
				TargeterKind:    kind,
				TargeterKeyword: keyword,
				Target:          t.ID,
				CrimeCommitted:  i == crimeOn,
				TargetChooser:   chooser,
			})
		}
	}
}

// EmitEvent appends ev to the game's event log under the existing
// write lock. Caller MUST hold g.mu — the emit is a mutation and
// participates in the same atomic write as the action that produced
// it. Stamps Seq monotonically; dispatches to registered listeners
// synchronously before returning, so a listener that wants to
// trigger a follow-on event sees state consistent with the event
// it's reacting to.
func (g *Game) EmitEvent(ev Event) {
	// ADR 0057 Decision 3: ErrStopResolution is a clean stop — the
	// game ended, or the resolving item's controller left the game —
	// not a failure. Every site that turns a catalog callback's error
	// into an EventEffectError reaches here, so the one filter covers
	// all of them (the 2026-09-24 amendment: there are dozens now, not
	// the six the ADR listed).
	if ev.Kind == EventEffectError && strings.Contains(ev.ErrorMsg, ErrStopResolution.Error()) {
		return
	}
	if ev.Kind == EventTokenCreated {
		g.noteCreatedSourceLocked(ev.CardID)
	}
	// #6219: Illusionary Mask's "would become tapped — instead it's
	// turned face up and becomes tapped" (illusionary_mask.go). Every
	// tap but an attack's emits this event, so it is the one place to
	// turn a masked permanent up before anything sees it tapped.
	if ev.Kind == EventTapCard && unmaskOnTap != nil {
		unmaskOnTap(g, ev.CardID)
	}
	g.eventSeq++
	ev.Seq = g.eventSeq
	// #829: every event carries the batch that was open when it was
	// emitted. Stamped here rather than derived later so the log, an
	// undo and every consumer see the same grouping the trigger
	// harvester saw.
	ev.Batch = g.currentEventBatchLocked()
	g.stampPublicNamesLocked(&ev)
	g.stampCombatSourceNameLocked(&ev)
	g.Events = append(g.Events, ev)
	// S17 sub-PR 6 diagnostic: effect-error events are otherwise
	// silent (no client toast yet). Surfacing them in the server log
	// so manual-test regressions have a visible breadcrumb. Keep
	// until the client learns to render effect_error as a toast.
	if ev.Kind == EventEffectError && !g.simulating {
		// ADR 0123 §3: every effect error the engine survives reaches
		// this one line, so this is where cmdctrl_effect_errors_total
		// counts them, after the clean-stop filter above.
		metrics.EffectError()
		slog.Warn("effect error",
			"seq", ev.Seq,
			"game", g.ID.String(),
			"source", ev.Source.String(),
			"error", ev.ErrorMsg,
		)
	}
	// Temporal Aperture's "for as long as that card remains on top"
	// ends the moment it stops being true (CR 611.2b); every library
	// mutation announces itself, so this is where it is noticed.
	g.lapseOffTopLibraryPermissionsLocked(uuid.Nil)
	g.notifyListenersLocked(ev)
}
