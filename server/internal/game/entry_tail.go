package game

import (
	"errors"

	"github.com/google/uuid"
)

// entry_tail.go — the ENTRY half of what zone_route.go is for exits
// (#478).
//
// Why it exists. A battlefield entry runs the CR 614 pipeline before
// the card leaves its old zone, and that pipeline can PAUSE: a CR 616
// ordering prompt between two enters-tapped replacements, a shockland's
// "you may pay 2 life", Clone's "choose what to copy", a
// "may" replacement. Two entry sites — the land play and stack resolution — carried
// `entryResumable` and were finished from
// executeEntryToBattlefieldLocked when the answer arrived. Every OTHER
// entry site dropped the move on a pause, and said so in a comment.
//
// The comment's reasoning was right about the cost and wrong about the
// conclusion. Resuming an entry generically would finish the MOVE while
// skipping what the effect that started it still owed — the library
// shuffle and EventSearchLibrary for a search, the caller's `Then`, and
// the new object identity (CR 400.7) an exile return mints. So the
// answer is not "don't resume"; it is to carry those duties across the
// pause the way a paused EXIT already carries its destination, its
// to-the-bottom instruction and its continuation on zoneRoute.
//
// That is this file. `entryTail` rides on the ReplacementEvent, inside
// the same `replacementResume` frame every other paused event uses, and
// the SAME resume finishes it: applyResolvedReplacementEventLocked's
// entry branch → executeEntryToBattlefieldLocked. There is no second
// entry resume, and the inline path goes through the same finisher, so
// a fetched permanent cannot enter differently depending on whether
// anybody happened to be asked a question.
//
// What a paused entry costs the table is one action, exactly as a
// paused exit does: the library is shuffled, the search event fires and
// the caller's continuation runs when the prompt is answered rather
// than on the line after the fetch.

// entryTail is what the effect that asked for a battlefield ENTRY still
// owes once the CR 614 pipeline settles — the entry-side twin of
// zoneRoute's per-destination bookkeeping and `then`.
//
// Unexported engine plumbing; the catalog never sets or reads one.
type entryTail struct {
	// newObject mints a fresh InstanceID and strips the old object's
	// battlefield state on arrival. CR 400.7: a card that changes
	// zones becomes a NEW OBJECT with no memory of the old one, and
	// the exile return is the entry where that is observable — it is
	// what makes a blink a removal answer (counters fall off, a
	// stolen creature goes home) as well as an ETB engine.
	//
	// Only the exile return sets it. Every other entry keeps the
	// instance ID the card had in its source zone, which is what
	// callers holding that ID expect.
	newObject bool

	// craftedWith is CR 702.167c's link (ADR 0137), stamped onto the
	// entering permanent as Card.CraftedWith by the finisher, after the
	// newObject reset and before EventETB, so the crafted permanent's
	// own enters trigger can read its materials. Set only by
	// ReturnCraftedFromExileForEffect. Never written after the tail is
	// built, so an undo snapshot's copy of the tail may share it.
	craftedWith []ObjectRef

	// Every continuation below is data, run once the entry reaches a
	// TERMINAL outcome: it entered, the window cancelled or redirected
	// it, it was refused, or its prompt was taken away. A PAUSE is not
	// terminal: the resume reaches the tail later, through
	// executeEntryToBattlefieldLocked. The permanent entered is told as
	// the NEW ID when newObject minted it, and as nothing when nothing
	// entered: a caller sequencing a batch through here has to be told
	// even when the answer is "nothing happened", or it waits forever.
	// Each is cleared THROUGH the pointer as it runs
	// (runEntryTailLocked), which is why cloneReplacementResume gives an
	// undo snapshot its own copy of the tail. #4361 S12 deleted the
	// closure form, `then`, whose last writer was the one-token-at-a-time
	// closure batch of a token creation.

	// batch is the simultaneous entry this event is one card of
	// (entry_batch.go, #1322), and batchIndex the card's place in it.
	// When set, a settled window does NOT land the card: the resume
	// hands the settled event back to the batch, which walks on to the
	// next card's window and lands them all together once the last one
	// settles. Detached through the pointer as it is used
	// (ReplacementEvent.takeEntryBatch), so exactly one path can hand
	// the event back; cloneReplacementResume gives an undo snapshot its
	// own copy of the batch.
	//
	// Never set together with another continuation: a batch's
	// continuation is the batch's own, run once for the whole entry.
	batch      *entryBatch
	batchIndex int

	// search is a library search's remaining work as data (#4253 slice
	// 3) for a battlefield search, run by runSearchEntryStepLocked.
	// Cleared through the pointer as it runs. Never set together with
	// `batch`.
	search *searchEntryRun

	// tokens is a token batch's remaining entries as data (#4253 slice
	// 3), run by runTokenEntryStepLocked. Cleared through the pointer
	// as it runs.
	tokens *tokenEntryRun

	// keyed is the caller's "then" as data (#4253 slice 6): a registered
	// tail (RegisterTail) told the entering permanent as TailOutcome.IDs
	// (empty when nothing entered), for the graveyard, exile and hand
	// returns of a single permanent. Cleared through the pointer as it
	// runs.
	keyed KeyedTail
}

// entryThen is the continuation a single-permanent entry door takes: a
// registered tail (#4253 slice 6). Its closure form, which no door set,
// was deleted in #4361 S10.
type entryThen struct {
	keyed KeyedTail
}

// isZero reports whether no continuation is recorded.
func (t entryThen) isZero() bool { return t.keyed.IsZero() }

// run runs the continuation at once, told the permanent that entered
// (uuid.Nil for none): for a door whose entry never began.
//
// Caller must hold g.mu.
func (t entryThen) run(g *Game, entered uuid.UUID) error {
	return g.runKeyedTailLocked(t.keyed, entryTailIDs(entered), 0)
}

// entryTailIDs is the outcome a single-permanent entry tells a keyed
// tail: the permanent that entered, or nothing.
func entryTailIDs(entered uuid.UUID) []uuid.UUID {
	if entered == uuid.Nil {
		return nil
	}
	return []uuid.UUID{entered}
}

// runEntryTailLocked runs a settled entry's continuation exactly once.
// The continuation is cleared before it runs, so a tail that re-enters
// the pipeline on the same event cannot run itself twice.
//
// For one card of a simultaneous entry (entryTail.batch) the
// "continuation" is the rest of the batch. This function is reached
// only on a terminal outcome where nothing entered — a cancel, a
// dropped or pruned prompt — because a settled entry of a batch card
// is intercepted before it can land (applyResolvedReplacementEventLocked),
// so the batch is told this card is not part of the entry and walks on.
//
// Caller must hold g.mu.
func (g *Game) runEntryTailLocked(ev *ReplacementEvent, entered uuid.UUID) error {
	if b, i, ok := ev.takeEntryBatch(); ok {
		return g.resumeEntryBatchLocked(b, i, nil)
	}
	if ev == nil || ev.entryTail == nil {
		return nil
	}
	if r := ev.entryTail.search; r != nil {
		ev.entryTail.search = nil
		return g.runSearchEntryStepLocked(r, entered)
	}
	if r := ev.entryTail.tokens; r != nil {
		ev.entryTail.tokens = nil
		return g.runTokenEntryStepLocked(r, entered)
	}
	if k := ev.entryTail.keyed; !k.IsZero() {
		ev.entryTail.keyed = KeyedTail{}
		return g.runKeyedTailLocked(k, entryTailIDs(entered), 0)
	}
	return nil
}

// enterBattlefieldThroughPipelineLocked is the ONE effect-side entry
// primitive: it opens the CR 614 window for a move of ev.CardID onto
// the battlefield and, once the pipeline settles, performs the move
// through executeEntryToBattlefieldLocked.
//
// routeCardToZoneLocked's shape, and deliberately so — this is the
// entry half of the same contract:
//
//   - When the pipeline queues a player prompt NOTHING has moved: the
//     card is still in its old zone, no event has been emitted, and the
//     entry completes from applyResolvedReplacementEventLocked when the
//     player answers. `entered` is uuid.Nil until then.
//   - A caller with something to do AFTER the entry hands it over on
//     ev.entryTail (a keyed tail) rather than writing it on the next line: the
//     continuation runs from the landing either way, inline when
//     nothing paused and from the resume when something did.
//   - Every exit of this function but the PAUSE is terminal for the
//     entry, so the tail runs from all of them.
//
// `entered` is the permanent's ID, uuid.Nil when nothing entered. The
// exit primitive returns its `paused` bool because one caller
// (ExileTopFaceDownForEffect) must not re-read the top of a library it
// did not move; no entry caller has that hazard, so the pause is not
// reported separately from "nothing entered".
//
// The event must be built by the caller (it is the caller that knows
// the actor, the source zone and the effect's own "enters tapped"
// clause) with entryResumable set — an entry that reaches here can
// pause, and an event that pauses with no resume is the bug this
// closes.
//
// Caller must hold g.mu.
func (g *Game) enterBattlefieldThroughPipelineLocked(ev *ReplacementEvent) (entered uuid.UUID, err error) {
	// #1997: who puts it, stamped before any pause.
	g.stampPutByEnteringLocked(ev)
	paused := false
	defer func() {
		if paused {
			return
		}
		// The landing path has already run the tail through this same
		// pointer by the time this fires, and runEntryTailLocked clears
		// the continuation as it runs, so it cannot run twice.
		if tailErr := g.runEntryTailLocked(ev, uuid.Nil); tailErr != nil && err == nil {
			err = tailErr
		}
	}()
	if g.staysOffBattlefieldLocked(ev) {
		return uuid.Nil, nil
	}
	out, err := g.applyReplacementsLocked(ev)
	if errors.Is(err, errReplacementPending) {
		// A prompt is queued and the resume owns the entry now. The
		// event's tracking map entry deliberately survives: the resume
		// re-enters the apply-loop with the same ev.ID.
		paused = true
		return uuid.Nil, nil
	}
	if err != nil && !errors.Is(err, ErrReplacementIterationExceeded) {
		g.clearReplacementEventLocked(ev.ID)
		return uuid.Nil, err
	}
	defer g.clearReplacementEventLocked(ev.ID)
	if out == nil || out.Canceled {
		g.restoreEntryControllerLocked(ev)
		// CR 614.10 with a null replacement. The caller's continuation
		// still runs — see runEntryTailLocked.
		return uuid.Nil, nil
	}
	// A replacement that sent the card somewhere else (Mox Diamond's
	// graveyard) is finished there by the same finisher, which moves
	// it through moveRedirectedEntryLocked (ADR 0098 Decision 4). It
	// used to be treated as a cancel, leaving the card where it was.
	return g.executeEntryToBattlefieldLocked(out)
}

// staysOffBattlefieldLocked is CR 304.4, CR 307.4 and CR 400.4a: an
// instant or sorcery card an effect would put onto the battlefield remains
// in its previous zone. A manifested or cloaked one that is blinked
// (Cloudshift), or dies and is returned (Supernatural Stamina), is how one
// gets here. Entering face down it is a 2/2 creature instead (CR 708.2a),
// and enters. A sandbox move is not an effect and does not ask.
//
// Caller must hold g.mu.
func (g *Game) staysOffBattlefieldLocked(ev *ReplacementEvent) bool {
	if ev.FaceDown != FaceDownNone || ev.OldZone == "" {
		return false
	}
	c, ok := g.cardInZoneLocked(g.findCardZoneLocked(ev.CardID), ev.CardID)
	return ok && (c.IsInstant() || c.IsSorcery())
}

// moveRedirectedEntryLocked finishes an entry whose CR 614 window
// settled somewhere other than the battlefield — "If you don't, put it
// into its owner's graveyard" (Mox Diamond, Heart of Yavimaya, Lotus
// Vale), and whatever a later replacement then did to that modified
// event (CR 616.2: Rest in Peace's "exile it instead", CR 903.9).
//
// ADR 0098 Decision 4. Before it, three entry finishers treated such a
// redirect as a CANCEL (the card stayed where it was — for a resolving
// permanent spell, on the stack with its record already gone), and the
// stack-resolution and land-play sites did not check at all and put the
// card onto the battlefield anyway.
//
// The settled entry is turned into a settled EXIT and moved by
// executeZoneRouteLocked, the mover every routed exit uses, from
// whichever zone the card is in. It does NOT open a second window: the
// replacements that apply to the move already applied to this event
// while it was being replaced, and running them again would, for one,
// ask a commander's owner CR 903.9's question twice.
//
//   - A created token (not in any zone yet) simply ceases to be: a
//     token in a zone other than the battlefield ceases to exist
//     (CR 111.7).
//   - A card that has left the zone the window opened over is left
//     alone, as landEntryLocked leaves it.
//   - A destination that is the zone the card is already in (a Mox
//     Diamond reanimated with no land to discard) is nothing to do —
//     the sandbox mover's reading of the same case.
//   - A land PLAY that is redirected still spends the land drop
//     (CR 116.2a, 305.2; ADR 0098 owner decision 7): the play is the
//     special action, and it was taken.
//
// The caller runs the entry tail, with uuid.Nil.
//
// Caller must hold g.mu.
func (g *Game) moveRedirectedEntryLocked(ev *ReplacementEvent) error {
	src := g.findCardZoneLocked(ev.CardID)
	if src == nil {
		// A conjured CARD staged like a token (conjure.go) is a card, so
		// a redirected entry puts it where the replacement said rather
		// than ending it: only a token ceases to exist outside the
		// battlefield (CR 111.7).
		if c, staged := g.takeEnteringTokenLocked(ev.CardID); staged && !c.IsToken() {
			g.restoreEntryControllerLocked(ev)
			c.Controller = c.Owner
			if dst, _, err := g.routeDestinationLocked(uuid.Nil, ev.NewZone, c.Owner); err == nil && dst != nil {
				dst.PushTop(c)
				g.EmitEvent(Event{Kind: EventZoneMove, Actor: ev.Actor, CardID: c.InstanceID, NewZone: ev.NewZone})
			}
		}
		return nil
	}
	if src.Kind != ev.OldZone || src.Kind == ZoneBattlefield {
		return nil
	}
	// ADR 0102: the land drop is the player's who played it, and an
	// entry-controller effect's re-stamp does not follow the card
	// anywhere but the battlefield.
	landPlayer := ev.landPlayer
	if landPlayer == uuid.Nil {
		landPlayer = ev.Actor
	}
	if ev.landPlay && landPlayer != uuid.Nil {
		if g.LandsPlayedThisTurn == nil {
			g.LandsPlayedThisTurn = make(map[uuid.UUID]int)
		}
		g.LandsPlayedThisTurn[landPlayer]++
	}
	g.restoreEntryControllerLocked(ev)
	dst, _, err := g.routeDestinationLocked(ev.CardID, ev.NewZone, ev.NewZoneOwner)
	if err != nil {
		return err
	}
	if dst == src {
		return nil
	}
	ev.zoneRoute = &zoneRoute{
		CardID:   ev.CardID,
		Dst:      ev.NewZone,
		DstOwner: ev.NewZoneOwner,
		Actor:    ev.Actor,
		Cause:    g.resolutionCauseLocked(),
	}
	return g.executeZoneRouteLocked(ev)
}

// resetAsNewObjectLocked gives the battlefield card `oldID` a fresh
// instance ID and clears every scrap of the old object's battlefield
// state — CR 400.7's "a card that changes zones becomes a new object".
//
// The exile return is the one entry that does this, and it is here
// rather than inline in that entry point because the entry now settles
// in the shared finisher, on both the inline and the resumed path.
//
// The random-source ordinal is carried over deliberately: a blink is a
// new object but not a new die (see sourceOrdinals).
//
// Returns the new ID, or uuid.Nil when the card is not on the
// battlefield.
//
// Caller must hold g.mu.
func (g *Game) resetAsNewObjectLocked(oldID uuid.UUID) uuid.UUID {
	newID := uuid.New()
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.InstanceID != oldID {
			continue
		}
		if ordinal, ok := g.sourceOrdinals[oldID]; ok {
			g.sourceOrdinals[newID] = ordinal
		}
		c.InstanceID = newID
		c.Tapped = false
		c.Unearthed = false
		c.NextUntapSkips = nil
		c.Counters = nil
		c.CounterStampedAt = nil
		c.LostLastCounter = false
		c.KnownBy = nil
		c.DamageMarked = 0
		clearMarkedDamageSources(c)
		c.MarkedLethalByDeathtouch = false
		c.RegenerationShields = 0
		c.RegenerationCounterShields = 0
		c.RegenerationDrawers = nil
		c.AttackingTarget = uuid.Nil
		c.ExertOnAttack = false
		c.EnlistOnAttack = uuid.Nil
		c.clearBlocking()
		c.Goads = nil
		c.ClearFaceDown()
		c.BattleX = 0
		c.BattleY = 0
		c.EnteredBattlefieldAt = 0
		c.EntryOrdinal = 0
		c.FaceTurnedAt = 0
		c.UntappedAsTurnBeganSeq = 0
		c.SummonedThisTurn = false
		c.NamedTribe = ""
		c.TextBox = nil
		c.ChosenColor = ""
		c.ChosenPlayer = uuid.Nil
		c.ChosenSecondPlayer = uuid.Nil
		c.ChosenName = ""
		c.ChosenSecondName = ""
		c.ChosenOption = ""
		c.SecretChoice, c.SecretChoiceBy = "", uuid.Nil
		c.ChosenNumber = 0
		c.TimesAttacked = 0
		c.ChosenPermanent = ObjectRef{}
		c.LinkedPermanent = ObjectRef{}
		c.ChosenCard = ObjectRef{}
		c.Notes = nil
		c.Hosted = nil
		c.PlayerNotes = nil
		c.StoredDice = nil
		c.Devoured = 0
		c.DevouredTally = 0
		c.TributePaid = false
		c.ModesChosen = nil
		c.Provenance = CastProvenance{}
		c.CraftedWith = nil
		c.ClassLevel = 0
		c.Solved = false
		c.Harnessed = false
		c.Monstrous = false
		c.Renowned = false
		c.DealtCombatDamage = false
		c.DealtDamage = false
		c.Bestowed = false
		c.EnchantSwapped = false
		c.EnchantReturned = ObjectRef{}
		c.ReturnedAura = false
		c.AuraFormEndBy = uuid.Nil
		c.AuraFormEndCost = ""
		c.Saddled = false
		c.SaddledBy = nil
		c.PrintingOverride = nil
		c.Suspected = false
		c.SuspectedAt = 0
		c.PairedWith = uuid.Nil
		c.RingBearer = false
		// ADR 0103 / CR 400.7: a new object has neither door unlocked.
		c.Unlocked = 0
		c.Prepared = false
		c.effective = nil
		if c.IsCommander {
			g.rekeyCommanderTalliesLocked(oldID, newID)
		}
		return newID
	}
	return uuid.Nil
}

// rekeyCommanderTalliesLocked moves a commander's CR 903.8 tax tally
// and its CR 903.10a damage totals from the instance ID it had to the
// one it has just been given (ADR 0115 decision 6).
//
// CR 903.3: the commander designation "is an attribute of the card
// itself" and "the card retains this designation even when it changes
// zones". Both numbers count what "the same commander" did, which is
// the card, so neither may reset when the card becomes a new object
// (CR 400.7). They are keyed by instance ID, and this is the one place
// that mints a new ID for a card that already has one, so re-keying
// here is enough: a commander blinked by Cloudshift keeps paying its
// tax and keeps its place on every opponent's 21-damage clock.
//
// Every player's maps are re-keyed, not only the owner's: CR 903.8
// counts the casts of "the player casting it", and the cast path
// (CastSpell) bumps the caster's map.
//
// Caller must hold g.mu.
func (g *Game) rekeyCommanderTalliesLocked(oldID, newID uuid.UUID) {
	for _, p := range g.Seats {
		if n, ok := p.CommanderCasts[oldID]; ok {
			delete(p.CommanderCasts, oldID)
			p.CommanderCasts[newID] = n
		}
		if n, ok := p.CommanderDamage[oldID]; ok {
			delete(p.CommanderDamage, oldID)
			p.CommanderDamage[newID] = n
		}
	}
	// #8561: a partner Oathbreaker's signature spell follows it.
	g.rekeySignatureSpellPairsLocked(oldID, newID)
}
