package protocol

// log.go projects the engine's internal event log (game.Event) into
// the PUBLIC game log that rides on GameView — the per-event,
// player-facing history of the table that ADR 0033 §4 calls a
// prerequisite for the bot seat.
//
// Three properties define it, in priority order:
//
//  1. **Public.** An entry may only say what a player sitting at the
//     table could have observed. Two independent mechanisms enforce
//     that. At BUILD time, an event whose card identity lives in a
//     hidden zone at both ends (library → hand, hand → library) is
//     emitted without any card reference at all, not even an instance
//     ID — the ID alone would let a client track a tutored card and
//     recognise it when it later surfaced. A reveal gets the same
//     treatment: it names the cards the table saw by printed name
//     and never by instance ID (see revealEntry). At FILTER time, every
//     surviving card reference goes through the SAME S13.5 knower
//     predicate that redacts CardViews, which is what keeps a
//     face-down Grizzly Bears anonymous to everyone but its
//     controller. Neither mechanism is redundant: the first covers
//     "the card is in a hidden zone", the second covers "the card is
//     visible but its identity is not".
//
//  2. **Bounded.** The log rides on every snapshot frame, so it is a
//     ring of PublicLogMax entries, oldest evicted. See the constant
//     for the measured wire cost.
//
//  3. **Derived, never stored.** There is no log buffer on game.Game.
//     The log is a pure projection of game.Game.Events, which
//     snapshot_drift_test.go already classifies `carried` — so the
//     history survives an undo, a restore, and a deploy for free, and
//     there is no second copy of the same facts to drift out of sync
//     with the first. The forward pass is resumable (#1401): its state
//     is memoised on the game (logFold) and each view folds only the
//     events emitted since the last one, refolding from event 0 when
//     the log is not an extension of what was folded — an undo, a new
//     *Game. The memo is not a second copy of the facts: it is the
//     same fold, stopped at a cursor, and it is thrown away rather
//     than trusted whenever the log it folded might have changed.
//     Names and text are still resolved against the current view on
//     every call, and redaction is still per viewer (FilterViewFor).
//
// Introduced in S31 sub-PR 0.

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// PublicLogMax is how many entries GameView.Log carries. Oldest
// entries fall off the front.
//
// The number is a wire-cost decision, not a UX one: the log is on
// every snapshot frame, and sub-PR 2 has a view-size budget to
// protect. TestPublicLogWireCost measures it on a saturated
// four-player board and gates on the per-entry cost; see that test's
// output for the current number.
//
// 200 entries is roughly a full turn cycle and a half of a four-player
// game, which is the window a player — or a policy — actually reasons
// over: "who wiped the board last turn", "what has attacked me twice".
// Going to a thousand would have made the log the largest single thing
// on the wire.
//
// Measured again when the `trigger` and `activate` lines landed (ADR
// 0119 §5): three four-seat heuristic games on the four curated decks
// wrote 81–89 entries per round at the median and 127–176 in the
// busiest round; the two kinds added 4–5% to the game's lines. So the ring
// holds about two and a half rounds, and at least one whole round even
// at the busiest, and the cap stayed 200.
//
// The schema below is shaped by the same constraint. Players are seat
// INDICES rather than UUIDs (the convention TurnView.ActiveSeat
// already uses) because a uuid string costs 36 bytes and a seat index
// costs one, and this struct repeats 200 times per frame; `step` rides
// only on LogStep entries, with every other entry inheriting it from
// the last one; and no field is present that the entry's kind already
// implies.
//
// The real fix is to ship only the entries a client has not seen,
// which needs a delta frame the v0 protocol does not have. Left for
// whoever grows one.
const PublicLogMax = 200

// NoSeat is the Seat value for an entry with no responsible player —
// a state-based life loss, a spell resolving with nobody to credit.
// Matches game.NoPriority's use of -1 as "no seat" on the wire.
const NoSeat = -1

// LogKind discriminates a public log entry. Deliberately coarser than
// game.EventKind: several engine events collapse into one line a
// human would read, and the engine kinds that carry no table-visible
// meaning (mana pool bookkeeping, becomes-target, effect errors)
// produce no entry at all.
//
// Which engine kinds those are is not a matter of taste any more:
// log_event_kind_gate_test.go reads every declared game.EventKind and
// fails unless projectEvent has an arm for it OR it is listed as a
// deliberate silence with a reason (#984).
type LogKind string

const (
	// LogStep — the turn cursor entered a step. The spine of the log:
	// every other entry is read relative to the last one of these.
	LogStep LogKind = "step"
	// LogCast — a spell was put on the stack.
	LogCast LogKind = "cast"
	// LogResolve — a spell or ability resolved.
	LogResolve LogKind = "resolve"
	// LogFizzle — a spell or ability was countered by game rules
	// (CR 608.2b): every target was illegal on resolution.
	LogFizzle LogKind = "fizzle"
	// LogCounter — a spell or ability was countered by another.
	LogCounter LogKind = "counter"
	// LogZone — a card changed zones. The catch-all for card motion
	// with at least one public endpoint.
	LogZone LogKind = "zone"
	// LogDraw — a player drew cards. Never names them; consecutive
	// draws by the same player in the same step collapse into one
	// entry with a count.
	LogDraw LogKind = "draw"
	// LogMill — a player milled cards from their library (CR 701.17a).
	// Names the cards, which are public once they are in a graveyard.
	// Consecutive mills by one player in one turn collapse into one
	// entry, so "mill three" reads as one line naming all three.
	LogMill LogKind = "mill"
	// LogDiscard — a player discarded a card (CR 701.9a), one line per
	// card: an effect's discard, the cleanup step's hand-size discard
	// (CR 514.1) or a cost. `card_id` is the card, `seat` the player,
	// `new_zone` where it went (the graveyard, or exile for madness,
	// CR 702.35a), `cause` why ("effect", "cleanup", "cost") and
	// `source` the card behind it. #4445: a discard had no line at all
	// since #650 split it off the zone move, whose line it had been.
	LogDiscard LogKind = "discard"
	// LogSearch — a player searched a library (CR 701.23), or shuffled
	// one (Label "shuffle"). Never names a card: what a search takes is
	// not public until it is revealed, and a search that reveals was
	// already narrated by its LogReveal line.
	LogSearch LogKind = "search"
	// LogLife — a player's life total changed. Amount is signed.
	LogLife LogKind = "life"
	// LogDamage — damage was dealt to a player or a permanent.
	LogDamage LogKind = "damage"
	// LogAttack — a creature was declared as an attacker.
	LogAttack LogKind = "attack"
	// LogBlock — a creature was declared as a blocker.
	LogBlock LogKind = "block"
	// LogNoBlocks — a defending player completed their CR 509.1 block
	// declaration with zero blockers (game.EventBlockersDeclared,
	// Amount == 0; #1279, #1500). The blocks a defender DID make are
	// already LogBlock lines above; this is the one fact those can't
	// carry — that the defender was asked and chose to take the hit,
	// rather than the silence a step with no combat at all produces.
	// Amount > 0 (the defender blocked with N creatures) is still
	// silent: those LogBlock lines already say it, and a second line
	// for the same declaration would repeat them.
	LogNoBlocks LogKind = "no_blocks"
	// LogToken — a token was created.
	LogToken LogKind = "token"
	// LogAttach — an Aura, Equipment or Fortification became attached to
	// a permanent or a player (CR 701.3a): an equip, an Aura resolving
	// onto its target or entering attached, a token created attached, an
	// effect moving one. CardID is the attachment, Target the host card
	// (TargetSeat a host player, a Curse), Seat the attachment's
	// controller, and Label what it is: "Aura", "Equipment" or
	// "Fortification" (empty for any other permanent). An attach onto the
	// host it is already on does nothing (CR 701.3b) and has no line; a
	// link breaking (unattach, the CR 704.5m/n state-based action) has
	// none either, the board shows it. #4444: the client's attach cue
	// reads it (ADR 0209 §3).
	LogAttach LogKind = "attach"
	// LogSacrifice — a permanent was sacrificed. Distinct from the
	// LogZone entry it replaces, because "sacrificed" and "destroyed"
	// are different facts to a player reading the table.
	LogSacrifice LogKind = "sacrifice"
	// LogExert — a player exerted a permanent (CR 701.43a, ADR 0130
	// §5): "<player> exerted <card>". The skipped untap it causes is on
	// the card's no_untap, so the line is the moment, not the state.
	LogExert LogKind = "exert"
	// LogEnlist — a creature enlisted another (CR 702.154c, #5658):
	// "<card> enlisted <target>". `card_id` is the attacker and
	// `target` the creature tapped to pay the cost.
	LogEnlist LogKind = "enlist"
	// LogAttackTax — an attack declaration paid a CR 508.1h attack tax
	// (#5271): "<player> paid {2} to attack <player> (Ghostly Prison)".
	// `seat` is the payer, `target_seat` the defending player, `card_id`
	// the permanent whose clause charged and `label` what it charged.
	// One line per taxing permanent, ahead of the `attack` lines of the
	// same declaration, so the player who controls the tax can see it
	// was paid.
	LogAttackTax LogKind = "attack_tax"
	// LogEliminated — a player left the game: a concession, a
	// state-based loss or an effect loss. Cause says which (ADR 0057
	// Decision 7), and the text says why.
	LogEliminated LogKind = "eliminated"
	// LogGameOver — the game ended with a result: a winner, or a draw
	// (ADR 0057 Decision 7). Seat is the winner, NoSeat for a draw;
	// Cause is "last_standing", "effect", "all_lost" or
	// "mandatory_loop"; CardID names the winning source for an effect
	// win, and the loop's repeating source for a mandatory loop's draw
	// (CR 732.4, #2506).
	LogGameOver LogKind = "game_over"
	// LogWinPrevented — an effect would have made Seat win the game
	// and a "can't win the game" gate stopped it. CardID is the
	// winning source, Target the gate's source. Once per prevented
	// win (ADR 0057 Decision 7).
	LogWinPrevented LogKind = "win_prevented"
	// LogReveal — a player revealed cards (CR 701.20). The engine
	// fires one EventRevealCards per card; every event sharing a
	// RevealSeq collapses into ONE entry, with Amount the card count
	// and OldZone the zone they were revealed from. The entry never
	// carries a card_id: see revealEntry.
	LogReveal LogKind = "reveal"
	LogRoll   LogKind = "roll"
	LogFlip   LogKind = "flip"
	// LogOpeningRoll — the opening roll moved on (ADR 0121 §3). `Label`
	// says how: "tie" (`Seats` tied on `Results[0]` and roll again),
	// "won" (`Seat` won with `Results[0]` and chooses who goes first)
	// or "rolled_for" (`Seat`, the host — NoSeat for the server admin —
	// rolled for `Seats`). Each die is its own `roll` line.
	LogOpeningRoll LogKind = "opening_roll"
	// LogStartingPlayer — the winner of the opening roll (`Seat`) chose
	// who takes the first turn (`TargetSeat`), CR 103.1. ADR 0121 §2.
	LogStartingPlayer LogKind = "starting_player"
	// LogTableRoll — a player rolled a d6 or a d20, or flipped a coin,
	// at the table, for fun (ADR 0121 §5): `Sides` 6 or 20 with
	// `Results`, or a coin with `Faces`, and `RollID`, the roll's
	// identity across an undo (which re-emits the line under a new
	// `Seq`). Not a game roll: nothing triggers on it.
	LogTableRoll LogKind = "table_roll"
	// LogChooseColor — a player answered a "choose a color" prompt
	// (CR 105.4): Coldsteel Heart as it enters, Wash Out as it
	// resolves. `Choice` is the colour LETTER and CardID the card the
	// colour was chosen for.
	LogChooseColor LogKind = "choose_color"
	// LogChooseType — a player answered a "choose a creature type"
	// prompt (CR 614.12): Cavern of Souls, Door of Destinies.
	// `Choice` is the type as the engine canonicalised it ("Elf").
	LogChooseType LogKind = "choose_type"
	// LogChooseName — a player answered an "as this enters, choose a
	// card name" prompt (CR 614.12): Pithing Needle, Phyrexian
	// Revoker, Sorcerous Spyglass. `Choice` is the name as the player
	// typed it, trimmed and otherwise untouched — CR 201.2 admits any
	// card name, so there is no canonical spelling to report (#1210).
	LogChooseName LogKind = "choose_name"
	// LogChooseOption — a player answered an "as this enters, choose
	// <A> or <B>" prompt (CR 614.12) whose options are words printed
	// on the card: a Siege's anchor word, "Khans" or "Temur" (#1572).
	// `Choice` is the word as the card prints it.
	LogChooseOption LogKind = "choose_option"
	// LogChoosePlayer — a player answered an "as this enters, choose
	// a player" prompt (CR 614.12): True-Name Nemesis. The answer is
	// a SEAT, so it rides TargetSeat like every other player
	// reference in this log and `Choice` is empty.
	LogChoosePlayer LogKind = "choose_player"
	// LogChooseController — a player chose the opponent a permanent
	// enters under the control of (ADR 0102, CR 614.12): Captive
	// Audience, Pendant of Prosperity. "Alice chose Bob to control
	// Captive Audience." The chosen seat rides TargetSeat, as in
	// LogChoosePlayer.
	LogChooseController LogKind = "choose_controller"
	// LogChooseCards — a player answered one of #1214's three
	// resolution-time picks (CR 608.2): an opponent choosing from a
	// set you revealed, somebody choosing among another player's
	// permanents, a seat choosing N of its own.
	//
	// `Amount` is how many cards were chosen and is always present;
	// `CardID` names the one card for the common single-card pick and
	// is empty for any other count, so a viewer who may not identify
	// it reads "chose a card" and one who may reads its name. `Target`
	// is the card that ASKED — the resolving spell or the permanent
	// whose ability it was — because "chose 2 cards" says nothing
	// without it.
	//
	// The line exists for the reason LogChooseColor does (#1023 /
	// #984): a decision the table watched somebody make is a decision
	// the history has to carry. Without it the only trace of Tragic
	// Arrogance is a column of sacrifices with nobody's name on them,
	// and the only trace of Gifts Ungiven is two cards appearing in a
	// graveyard.
	LogChooseCards LogKind = "choose_cards"
	// LogRingTempted — the Ring tempted a player (CR 701.54, ADR 0114
	// §9). `Seat` is the player, `Amount` how many times the Ring has
	// now tempted them, `CardID` the creature chosen as their
	// Ring-bearer (empty when they controlled none), and `Cause` is
	// "forced" when that creature was their only one and was chosen
	// for them (owner decision 2).
	LogRingTempted LogKind = "ring_tempted"
	// LogVote — a player cast a vote (CR 701.38, ADR 0146). `Seat`
	// voted, `Choice` is the option as the card prints it (a word, or
	// the name of the permanent or player voted for) and `CardID` the
	// card that called the vote. One line per vote, as it is cast, so
	// the table sees the tally move.
	LogVote LogKind = "vote"
	// LogVoteSecret — a player cast a ballot in a secret vote (ADR
	// 0180). `Seat` voted and `CardID` is the card that called the
	// vote; what they voted for is not on the entry, by design.
	LogVoteSecret LogKind = "vote_secret"
	// LogVotesRevealed — a secret vote's ballots, revealed together
	// once the last one is in (ADR 0180): ONE entry for the whole vote.
	// `Seat` is the vote's controller, `CardID` the card, and `Seats`
	// and `Votes` are parallel, one pair per vote in the order cast:
	// the voter's seat and what they voted for ("nothing" for a vote
	// for nothing).
	LogVotesRevealed LogKind = "votes_revealed"
	// LogClash — a player clashed (CR 701.30, #5424). `Seat` clashed,
	// `TargetSeat` is the player they clashed with, `CardID` the card
	// whose effect said to, and `Cause` where their revealed card went:
	// "bottom", "top", or absent when their library was empty and they
	// revealed none. One line per clashing player, once the cards have
	// moved; the reveal itself is the `reveal` line before it.
	LogClash LogKind = "clash"
	// LogClashWon — a player won a clash (CR 701.30d). `Seat` won,
	// `TargetSeat` is the player they clashed with and `CardID` the card
	// whose effect said to clash. No line for a clash nobody won.
	LogClashWon LogKind = "clash_won"
	// LogAnyPlayerPaid / LogAnyPlayerDeclined — one player's answer to
	// an "unless any player pays" offer (ADR 0150 §5). `Seat` answered,
	// `CardID` is the card whose effect it was and `Label` the payment
	// ("{2}"). One line per answer, in the order asked, so a table
	// reading back sees who paid and who let it happen.
	LogAnyPlayerPaid     LogKind = "any_player_paid"
	LogAnyPlayerDeclined LogKind = "any_player_declined"
	// LogControl — a permanent changed controller (CR 613.1b).
	// `Seat` is the player who GAINED control and `TargetSeat` the
	// one who lost it, which is one sentence for a gain, an
	// exchange (CR 701.12) and a duration expiring alike.
	LogControl LogKind = "control"
	// LogSpecialAction — a player took a CR 116.2 special action:
	// foretell, suspend. `Label` is the action as the card prints
	// it ("Foretell {2}"), and the entry is the only thing that
	// says WHICH action a card leaving a hand for exile was.
	LogSpecialAction LogKind = "special_action"
	// LogPlaneswalk — a player planeswalked (CR 901.11, ADR 0216 §5).
	// `Choice` is "from" for each plane they planeswalked away from and
	// "to" for the plane they planeswalked to, and `Label` is that
	// plane's name: a card turned face down is in no zone a view shows,
	// so the line carries it. `card_id` is the plane.
	LogPlaneswalk LogKind = "planeswalk"
	// LogChaosEnsues — a resolving spell or ability said that chaos
	// ensues (CR 311.7, #5648): "Chaos ensues (Path of the Animist)".
	// `Label` is the name of the card whose effect it was. The planar
	// die's chaos face is not this line: it is a `roll` with
	// `planar_face`.
	LogChaosEnsues LogKind = "chaos_ensues"
	// LogEncounter — a player encountered a phenomenon (CR 312.5, ADR
	// 0216 slice 5): "Alice encountered Chaotic Aether". It follows the
	// `planeswalk` "to" line for the same card. `Label` is the
	// phenomenon's name and `card_id` the phenomenon.
	LogEncounter LogKind = "encounter"
	// LogSetInMotion — the archenemy set a scheme in motion (CR 701.32,
	// ADR 0231): "Alice set I Call for Slaughter in motion". `Label` is
	// the scheme's name and `card_id` the scheme.
	LogSetInMotion LogKind = "set_in_motion"
	// LogAbandonScheme — an ongoing scheme was abandoned (CR 701.33, ADR
	// 0231): "Alice abandoned Fear My Authority". `Label` is the scheme's
	// name and `card_id` the scheme.
	LogAbandonScheme LogKind = "abandon_scheme"
	// LogSpecialize — a card specialized (S7-07, #6479; an MTG Arena
	// keyword): "Alice's Alora, Rogue Companion specialized into Alora,
	// Cheerful Thief". `card_id` is the card, which is the specialized
	// card now; `label` is the name it had before; `choice` is the color
	// letter it specialized by.
	LogSpecialize LogKind = "specialize"
	// LogUnspecialize — a card unspecialized (S7-07): "Lukamina, Bear Form
	// unspecialized into Lukamina, Moon Druid". `card_id` is the card;
	// `label` is the specialized name it had.
	LogUnspecialize LogKind = "unspecialize"
	// LogPlanarReveal — a card of the planar deck was revealed (ADR 0216
	// slice 5: Interplanar Tunnel, Spatial Merging): "Alice revealed
	// Lethe Lake from the planar deck". `Label` is the card's name,
	// because the planar deck is on nobody's wire; `card_id` the card.
	LogPlanarReveal LogKind = "planar_reveal"
	// LogCompanionRevealed — a player revealed their companion as the
	// game began (CR 103.2b, ADR 0172 §5): "Alice revealed Jegantha,
	// the Wellspring as their companion". `card_id` is the companion,
	// which is public from then on.
	LogCompanionRevealed LogKind = "companion_revealed"
	// LogActivateAcross — a player activated the "Any player may
	// activate this ability" row of a permanent ANOTHER player controls
	// (ADR 0106 §1 decision 6, CR 602.2): "Bob activated Alice's Xantcha,
	// Sleeper Agent". `target_seat` is that controller. Every other
	// activation is a LogActivate line.
	LogActivateAcross LogKind = "activate_across"
	// LogTrigger — a triggered ability triggered (CR 603.2) and was
	// queued to go on the stack the next time a player would receive
	// priority (CR 603.3): "Alice's trigger: Mulldrifter — draw two
	// cards". ADR 0119 §5. `card_id` is the SOURCE and `label` the
	// item's label, redacted together exactly as an ability's
	// LogResolve is (projectAbilityItem, #1257), so a face-down or
	// hidden source stays hidden here too. Consecutive identical lines
	// (same controller, source and label, in the same step) collapse
	// into one, with `amount` the count; `amount` is absent on a
	// trigger that happened once.
	LogTrigger LogKind = "trigger"
	// LogActivate — a player activated an ability that uses the stack
	// (CR 602.2): "Alice activated Prodigal Sorcerer — deal 1 damage to
	// any target". ADR 0119 §5. Redacted like LogTrigger. Mana
	// abilities never get one (CR 605.3b: they do not use the stack,
	// and every land tap would be a line). An activation another line
	// already tells gets none either: cycling's LogCycle (the fold
	// skips the activation that follows a cycle of the same card) and
	// LogActivateAcross.
	LogActivate LogKind = "activate"
	// LogCycle — a player cycled a card (CR 702.29b). It REPLACES
	// the LogZone line for the discard that paid the cost, which is
	// the same motion in words that do not say "cycled".
	LogCycle LogKind = "cycle"
	// LogLoop — a step of ADR 0193's demonstrated-loop conversation (a
	// recording started, closed, was discarded, proposed, accepted or
	// shortened), or a replay, which is ONE line however many
	// iterations it ran: "Luke repeats Basalt Monolith ×500: Luke:
	// library -500". `Label` is the line after the actor's name; it
	// names only public cards (CR 732.1a).
	LogLoop LogKind = "loop"
	// LogAutoAnswer — the server answered a prompt with its chooser's
	// standing answer (ADR 0127 §6): "Bob paid {1} for Rhystic Study
	// (automatic)". `Call` is the answer ("pay", "dont_pay", "yes",
	// "no", or "cant_pay" for a pay-unless declined because the player
	// couldn't pay it, #6804, or "target" for a trigger's only legal
	// target, #7492, which is `Target` or `TargetSeat`), public as the answer is in paper; `Label`
	// is the cost on a "pay" or "cant_pay", or the trigger's stack label on an optional trigger,
	// redacted with the card's name. "(automatic)" is public too: CR
	// 732.1a asks that the table understand each player's shortcut.
	LogAutoAnswer LogKind = "auto_answer"
	// LogTriggersOrdered — the game put a player's batch of
	// simultaneous triggers on the stack in the order they triggered
	// without asking them (CR 603.3b, #6697): "Alice's 3 triggers went
	// on the stack in the order they triggered: their order can't change
	// the game (automatic)". `Amount` is the count and `Call` why
	// ("independent", or "never" for a player who chose not to order
	// triggers). Names no card. Server-rendered `text`.
	LogTriggersOrdered LogKind = "triggers_ordered"
	// LogCounters — the count of one counter kind on one card
	// changed (CR 122). `Label` is the kind ("+1/+1") and `Amount`
	// the count AFTER the change, which is what the engine's event
	// carries; a placement and a removal are the same line with a
	// different number. Not every kind gets one — see
	// counterKindIsNarrated.
	LogCounters LogKind = "counters"
	// LogCountCapped — a count hit the table's ceiling and was pinned to
	// it (#3040): +1/+1 counters, power, or the mana one production
	// adds. `Label` is the quantity ("+1/+1 counters", "mana"),
	// `Amount` the ceiling it was pinned to, and `CardID` the object
	// whose count was capped or the mana's source. Narrated so a capped
	// table is told it is capped rather than left to wonder why a
	// number stopped growing.
	LogCountCapped LogKind = "count_capped"
	// LogScry / LogSurveil — a player finished a scry (CR 701.22)
	// or a surveil (CR 701.25). NEVER a card, for anyone: the cards
	// are hidden at both ends and the entry carries no card
	// reference at all. `Amount` is how many the table watched go to
	// the bottom of the library, or into the graveyard, and
	// `LookedAt` is the size of the action — "scry 2". Both halves
	// are public; neither identifies a card.
	LogScry    LogKind = "scry"
	LogSurveil LogKind = "surveil"
	// LogDiscover — a player finished a discover (CR 701.57b, ADR
	// 0099). `Amount` is the N and `CardID` the discovered card, which
	// the walk exiled face up for the whole table to see; absent when
	// the walk found nothing. The line comes when the card is settled:
	// after the cast that used the grant, or once it is in a hand.
	LogDiscover LogKind = "discover"
	// LogManifestDread — a player manifested dread (CR 701.62a, ADR
	// 0082's 2026-10-07 amendment). NEVER a card, for anyone: the
	// manifested card is face down and known only to its controller, and
	// the card that went to the graveyard is already on the table's
	// zone-move line.
	LogManifestDread LogKind = "manifest_dread"
	// LogSagaChapter — a lore counter advanced a Saga onto a chapter
	// (CR 714.2b); `Amount` is the chapter number.
	LogSagaChapter LogKind = "saga_chapter"
	// LogClassLevel — a Class permanent's level designation changed
	// (CR 716.2); `Amount` is the new level. A level is not a
	// counter, so LogCounters cannot say it.
	LogClassLevel LogKind = "class_level"
	// LogDoorUnlocked — a Room's door was unlocked (CR 709.5c, ADR
	// 0103): by the unlock special action, an instruction, or as the
	// Room entered with the door of the half that was cast. `Label`
	// is the door's name. LogDoorLocked is the reverse (CR 709.5g).
	LogDoorUnlocked LogKind = "door_unlocked"
	LogDoorLocked   LogKind = "door_locked"
	// LogRoomFullyUnlocked — a Room had one door unlocked and got the
	// other (CR 709.5i). Its own line by owner decision (ADR 0103 Q7),
	// so the eerie triggers it sets off have something to point to.
	LogRoomFullyUnlocked LogKind = "room_fully_unlocked"
	// LogSettings — a table setting changed (ADR 0075 §2.3). `Label`
	// is the setting's key ("undo_limit", "allow_spawn") and `Choice`
	// its NEW value as text; the old value is deliberately not on the
	// wire, because the sentence the table needs is "undos are 3 now",
	// not a diff.
	//
	// The one log kind that is not about the game: it is about the
	// rules the game is being played under, which is exactly why it
	// has to be written down. A budget that quietly halved mid-game is
	// the argument this line exists to prevent.
	LogSettings LogKind = "settings"
	// LogAwaySeat — the table moved on without a player who was gone
	// (ADR 0177). `Label` is "stand_in" (a bot took the seat),
	// "concede" (the seat was conceded for them) or "take_back" (the
	// player took their seat back from the bot); `TargetSeat` is the
	// seat, the actor who decided (no seat for the server admin), and
	// `Amount` the whole minutes the seat had been offline.
	LogAwaySeat LogKind = "away_seat"
	// LogTableVote — a vote somebody called at the table ended (#8842).
	// `Seat` called it, `Label` is the question and `Choice` each
	// option's count ("yes: 3, no: 0"). Not a rules vote (CR 701.38).
	LogTableVote LogKind = "table_vote"
	// LogIdleClose — the server closed the table, or warned that it
	// will, because nobody used it (ADR 0211 §4, §6). `Label` is
	// "idle_lobby", "idle_game" or "idle_bots" for a close and
	// "idle_warning" for the warning; `Amount` the hours idle (minutes
	// for "idle_bots"); on a warning, `Call` is when the game closes
	// (RFC 3339). No seat did it.
	LogIdleClose LogKind = "idle_close"
	// LogSpawn — the host or the admin put cards or tokens onto the
	// table from nowhere (ADR 0075 §2.4). `Label` is the card or
	// token name, `Amount` the count, `NewZone` where they went and
	// `TargetSeat` whose zone it was. This line is the ONLY thing
	// that tells the table a Treasure was handed out rather than
	// earned, which is the condition the feature ships under; a
	// spawn into a hidden zone names the zone and not the card.
	LogSpawn LogKind = "spawn"
	// LogConjure — a card's effect conjured a card (ADR 0099 amendment
	// 2026-11-24, #5948): a new card that was in nobody's deck. `Label`
	// is the card's name, `NewZone` where it went and `Seat` who
	// conjured (and owns) it. A conjure into a hand or a library names
	// the zone and not the card, as a spawn does.
	LogConjure LogKind = "conjure"
	// LogTokenCard — a card's effect created a "token card" and put it
	// into a hand, a library or a graveyard (S7-11, #6479). `Label` is the
	// card's name, which the ability that made it names in public,
	// `NewZone` the zone and `TargetSeat` whose zone it was.
	LogTokenCard LogKind = "token_card"
	// LogTransform — a permanent was turned over to its other face
	// (CR 701.27a). `Label` is the name of the face it turned FROM,
	// which is the only place that name survives: the card's own name
	// is already the new face by the time the entry is projected.
	//
	// Narrated rather than silent, unlike the other board-state
	// changes: a card physically turning over is the clearest case
	// there is of a thing a player announces out loud, and a reader
	// scrolling back wants to know WHEN it happened, which the board
	// alone cannot say. Added in S46 (ADR 0079, #343).
	LogTransform LogKind = "transform"
	// LogFlipPermanent — a flip card on the battlefield was flipped (CR
	// 710, ADR 0151 decision 5). `Label` is the name it flipped FROM.
	// Narrated for LogTransform's reason and CR 710.3's: whether a
	// permanent is flipped must be clear at all times. Not "flip", which
	// is LogFlip, a coin flip.
	LogFlipPermanent LogKind = "flip_permanent"
	// LogMeld — two cards were melded into one permanent (CR 701.42a).
	// `CardID` is the melded permanent and `Label` names the two cards
	// it was melded from, which no other line says: the exile and the
	// entry each name one object. Narrated for LogTransform's reason.
	// ADR 0145.
	LogMeld LogKind = "meld"
	// LogMutate — a mutating creature spell merged with a creature (CR
	// 702.140c). `CardID` is the mutated permanent (named as it is now),
	// `Label` the card that merged into it, and `Amount` 1 when it went
	// under (0 on top). No zone move or entry says it. ADR 0223.
	LogMutate LogKind = "mutate"
	// LogDayNight — the game became day or night (CR 731.1). `Label` is
	// the new designation ("day" or "night"). Narrated because the
	// untap-step check (CR 502.2) changes it with no spell or ability
	// behind it, so the table would otherwise watch every werewolf
	// turn over with nothing saying why. ADR 0132.
	LogDayNight LogKind = "day_night"
	// LogCitysBlessing — a player got the city's blessing (CR 702.131).
	// `Actor` is the player; `CardID` is the ascend permanent or spell
	// whose check granted it, when known. Narrated because the blessing
	// arrives with no spell or ability of its own (ascend is a static
	// ability or a clause of a resolving spell), so without a line the
	// marker beside the player's name would appear unexplained. #2696.
	LogCitysBlessing LogKind = "citys_blessing"
	// LogEnduringStory — a player got an enduring story (CR 702.195).
	// `Actor` is the player; `CardID` is the storied permanent whose
	// check granted it. Narrated for the city's blessing's reason: storied
	// is a static ability, so nothing else on the log says why the marker
	// appeared. #4475.
	LogEnduringStory LogKind = "enduring_story"
	// LogVenture — a player moved their venture marker into a room (CR
	// 309.4, ADR 0203). `Actor` is the player; `Label` is "<dungeon> —
	// <room>". Narrated because the marker moves in the middle of a
	// resolving venture, and the room ability it triggers is named only
	// by its own stack line.
	LogVenture LogKind = "venture"
	// LogDungeonCompleted — a player completed a dungeon (CR 309.7).
	// `Actor` is the player; `Label` is the dungeon's name. Narrated
	// because the state-based action that completes it (CR 704.5t) has
	// no spell or ability behind it.
	LogDungeonCompleted LogKind = "dungeon_completed"
	// LogMonarch — a player became the monarch (CR 725.1). `Actor` is
	// the new monarch. Narrated (#4450, ADR 0209 §3) so the client's
	// crown cue has a moment to play on; GameView.monarch still carries
	// the holder. Clearing the crown has no line.
	LogMonarch LogKind = "monarch"
	// LogHeadChef — a player became the head chef (S82 seam S9-06, Ms.
	// Bumbleflower's monarch twin). `Actor` is the new head chef;
	// PlayerView.head_chef carries the holder. Clearing it has no line.
	LogHeadChef LogKind = "head_chef"
	// LogInitiative — a player took the initiative (CR 726.2). `Actor`
	// is the new holder; `CardID` is the object whose effect gave it,
	// when there is one (#4450). Clearing the marker has no line.
	LogInitiative LogKind = "initiative"
	// LogSpeed — a player's speed changed (CR 702.179, ADR 0138).
	// `Actor` is the player and `Amount` the new speed. Narrated
	// because the start-your-engines state-based action gives a
	// player speed 1 with no spell or ability behind it, and because
	// reaching max speed switches abilities on across the board.
	LogSpeed LogKind = "speed"
	// LogPhaseOut / LogPhaseIn — a permanent phased out or in
	// (CR 702.26). #1199, ADR 0084.
	//
	// Narrated rather than silent, for LogTransform's reason and one
	// more that is stronger here. A phase-out is not a zone change
	// (CR 702.26d), so no LogZone entry says it, and the board simply
	// STOPS SHOWING the permanent — which is indistinguishable from a
	// permanent that died unless the log says which. Teferi's
	// Protection removes a whole board this way, and a reader
	// scrolling back has no other way to learn that it came back
	// rather than never left.
	LogPhaseOut LogKind = "phase_out"
	LogPhaseIn  LogKind = "phase_in"
	// LogStorm — a storm trigger settled on its count (CR 702.40a).
	// `card_id` is the storm spell and `amount` the count, which is
	// how many copies of it are about to be created and is zero for
	// the turn's first spell. #1238, ADR 0086.
	//
	// Narrated because nothing else narrates the number, and the
	// number is the card. A spell copy is created and not cast
	// (CR 707.10), so it emits no engine event and produces no line;
	// the trigger's own resolution is a LogResolve naming the ability
	// ("Grapeshot — storm resolved", #1257) and not the count. Without
	// this entry the table watches N Grapeshots appear from nowhere.
	// Same argument
	// as LogSagaChapter and LogClassLevel: a mechanic whose number is
	// otherwise unobservable gets a line.
	LogStorm LogKind = "storm"
	// LogTurnFaceDown — a permanent that was face up on the
	// battlefield was turned face down (CR 708.2a). `card_id` is the
	// permanent; `target` is the object that did it (Ixidron, Cyber
	// Conversion), which is public where the permanent's identity no
	// longer is. #1209, ADR 0082's 2026-09-23 amendment.
	//
	// Narrated for LogTransform's reason and LogPhaseOut's stronger
	// one. Turning face down is not a zone change and not a
	// transform, so no other line says it; the board simply stops
	// showing a card the table could read a second ago and starts
	// showing a nameless 2/2, which is indistinguishable from the
	// creature having been exiled and replaced unless the log says
	// which.
	//
	// IT NAMES NOBODY, and that is not this projection's decision. A
	// CR 708.2 object has no name for ANY viewer, its controller
	// included (ADR 0069 decision 6: `CardView.Name` is the effective
	// characteristic's, and CR 708.2a leaves it empty; the controller
	// gets the art through `scryfall_id` and `face_visible` instead).
	// So resolveLogNames finds no name to put on the entry, and the
	// house fallback "a card" is the honest rendering — there is
	// nothing here to leak and nothing to withhold. `card_id` is
	// still on the entry, so a client can point at the permanent on
	// the board, which is the half of the identity that IS public.
	//
	// The reverse direction is LogTurnFaceUp, below, and only for an
	// effect's turn: the CR 116.2g special action's own line already
	// carries that one.
	LogTurnFaceDown LogKind = "turn_face_down"
	// LogTurnFaceUp — a face-down permanent was turned face up by an
	// EFFECT (CR 708.8, CR 701.40b; ADR 0082's 2026-10-07 second
	// amendment, #2590): Hauntwoods Shrieker, Zimone, Staff Room.
	// `card_id` is the permanent, which is public again by the time
	// the line is written (turning it up makes every seat a knower),
	// and `target` the object that did it. The CR 116.2g special
	// action has no line of this kind: its own LogSpecialAction line
	// already names the card and the price, and the two are told
	// apart by the event's Source (the permanent itself for the
	// action, the effect's object otherwise).
	LogTurnFaceUp LogKind = "turn_face_up"
	// LogExtraTurn — an effect gave a player an extra turn (CR 500.7,
	// ADR 0059 Decision 11). `seat` is the player who will take it and
	// `card_id` the card whose effect created it; one entry per turn,
	// so Time Stretch writes two. Narrated because it changes the
	// turn's structure, which the owner's log rule for these seams
	// keeps (ADR 0059, decided question 2): the next player to act is
	// no longer the next seat, and the table needs to know why before
	// the turn bar moves.
	LogExtraTurn LogKind = "extra_turn"
	// LogExtraTurnSkipped — a queued extra turn was skipped instead of
	// beginning (CR 614.10, #2529: Trouble in Pairs). `seat` is the
	// player who would have taken it and `card_id` the card whose effect
	// created it. Narrated because the LogExtraTurn line promised a turn
	// and the turn bar will not move to it; without this line the
	// promise just vanishes.
	LogExtraTurnSkipped LogKind = "extra_turn_skipped"
	// LogTurnSkip — an effect made a player skip their next turns (CR
	// 614.10, ADR 0188 Decision 1, #3559: Magosi, the Waterveil, Lethal
	// Vapors). `seat` is the player who will skip, `card_id` the card whose
	// effect wrote the debt and `amount` how many turns it adds.
	// Narrated because it changes the turn's structure: the next seat
	// clockwise will not be the next to play, and the table needs to know
	// why before the turn bar moves.
	LogTurnSkip LogKind = "turn_skip"
	// LogTurnSkipped — a player's turn was skipped because they owed a
	// skip (CR 614.10a, ADR 0188 Decision 1). `seat` is the player who
	// would have taken it and `card_id` the card whose effect wrote the
	// debt. `label` is "extra" when the turn skipped was an extra turn.
	// Narrated because the LogTurnSkip line promised it and the turn bar
	// moves on without a turn beginning.
	LogTurnSkipped LogKind = "turn_skipped"
	// LogExtraPhase — an effect added phases or a step to the current
	// turn (CR 500.8 / 500.9, ADR 0059 Decision 11). `seat` is the
	// active player, whose turn gets them, and `card_id` the card whose
	// effect added them. `label` is what was added: the phase kinds in
	// the order they will occur, comma-separated ("combat,main"), or
	// "step:<step>" for a step ("step:end"; "step:upkeep" with an
	// `amount` of 3 is three upkeep steps, #5405). `amount` is how
	// many. Narrated for LogExtraTurn's reason: it changes the turn's
	// structure, and a player about to pass priority out of a main phase
	// has to know another combat is coming.
	LogExtraPhase LogKind = "extra_phase"
	// LogTurnEnded — an effect ended the turn (CR 724.1, #2165):
	// Sundial of the Infinite, Time Stop. `seat` is the active player,
	// whose turn it was, and `card_id` the card whose effect ended it.
	// Narrated for LogExtraTurn's reason, and more urgently: everything
	// on the stack is about to be exiled and the turn bar jumps straight
	// to cleanup, and without this line the exile lines and the jump
	// arrive unexplained. A turn that ends normally has no such line.
	LogTurnEnded LogKind = "turn_ended"
	// LogGameRestarted — the game was restarted (CR 727, #3856): Karn
	// Liberated's −14. `seat` is the player who restarted it, who takes
	// the new game's first turn, and `card_id` / `label` the card that
	// did it. `amount` is how many cards were left in exile to put onto
	// the battlefield. It is always the FIRST line of the log: the log
	// begins again at a restart, because every card of the old game is
	// a new object in the new one and the old lines could only say
	// "a card".
	LogGameRestarted LogKind = "game_restarted"
	// LogMatchGame — the next game of a match began (ADR 0222 §3).
	// `seat` is the player who chose who plays first (CR 103.1: the
	// loser of the previous game), `target_seat` the starting player,
	// `amount` the game's number in the match and `label` what the
	// chooser chose, "play" or "draw". Like a restart's line it is
	// always the FIRST line of the log: the log begins again with each
	// game of a match, and the games before it are in match.games.
	LogMatchGame LogKind = "match_game"
	// LogPlayerControlScheduled — a player will control another during
	// that player's next turn (CR 723.1, ADR 0167: Emrakul, the Promised
	// End). `seat` is the controller, `target_seat` the controlled
	// player and `card_id` the card whose effect it is. Narrated because
	// it decides who plays a turn the table has not reached yet.
	// `label` "combat" marks a control for one combat phase instead
	// (#3999, Secret of Bloodbending), on all three kinds.
	LogPlayerControlScheduled LogKind = "player_control_scheduled"
	// LogPlayerControlBegan — that turn began, and the controller makes
	// the controlled player's decisions for all of it. Fields as above.
	LogPlayerControlBegan LogKind = "player_control_began"
	// LogPlayerControlEnded — the controlled turn is over and the
	// control with it, as the next turn begins. Fields as above.
	LogPlayerControlEnded LogKind = "player_control_ended"
	// LogStickerPlaced — a player put a sticker on an object (CR 123.3,
	// ADR 0208). `card_id` is the object, `choice` what the sticker says
	// (empty for an art sticker), `label` its kind ("name", "ability",
	// "pt", "art") and `amount` the tickets it cost.
	LogStickerPlaced LogKind = "sticker_placed"
)

// LogVoteCauseAgreement is a LogVote's Cause when the line is an answer
// to a table agreement (S7-28, #6479), not a vote: `Choice` is "Agree" or
// "Decline" and the text reads "agreed" or "declined".
const LogVoteCauseAgreement = "agreement"

// The three choose-a-value kinds are separate rather than one "chose
// something" kind with a discriminator, because the discriminator
// would BE the kind: a client tones, filters and (one day) icons a log
// line by `kind`, and "Elf" and "Katara" are not the same row to a
// reader. They share one field (`Choice`) and one sentence shape
// ("<player> chose <value> for <card>"), which is the part worth
// having in one place. #984.

// The eight kinds after them are #1021: six of the silences #984 wrote
// down read as gaps rather than decisions, and each one is now a line.
// They are eight kinds for six decisions because scry and surveil are
// two keywords with two payoffs (game.EventSurveil says why) and a
// Saga chapter is not a Class level — a client tones and filters by
// `kind`, so collapsing either pair would take a distinction away from
// the reader to save a constant.

// logRevealNamesMax bounds how many revealed card names one LogReveal
// entry's text spells out. Five is Fact or Fiction, the largest
// fixed-size reveal in the catalog; past it the text says "and N
// more". The cap is for Hermit Druid, whose whole-library reveal
// would otherwise put a decklist into one line of a 200-line log that
// rides every frame.
const logRevealNamesMax = 5

// LogEvent is one line of the public game log.
//
// The wire shape carries BOTH a rendered `text` and the structured
// fields it was rendered from. The text is what the client panel
// prints and what a policy reads cheapest; the structured fields are
// what a client needs to make an entry interactive (click a card ID
// to highlight it on the board) and what a policy needs to reason
// over card identity without parsing English.
//
// `text` is rendered per viewer: it is regenerated in FilterViewFor
// for any entry whose card identity that viewer may not see, so the
// string never says more than the fields do.
type LogEvent struct {
	// Seq is the game.Event sequence number the entry was projected
	// from — monotonic, stable across frames, and the client's key.
	// Entries that collapse several events (a multi-card draw) carry
	// the seq of the FIRST event in the run.
	Seq uint64 `json:"seq"`
	// Kind is what happened.
	Kind LogKind `json:"kind"`
	// Turn is the turn sequence the entry happened on. Carried forward
	// from the last LogStep entry rather than stamped by the engine,
	// so entries that precede the first step announcement of a game
	// (the opening draw) carry turn 0.
	Turn int `json:"turn,omitempty"`
	// Round is the table-facing rotation number. It is present on step
	// entries; Turn is the per-turn identity used for grouping.
	Round int `json:"round,omitempty"`
	// Step is the step name (game.Step) — present ONLY on LogStep
	// entries. Every other entry belongs to the step announced by the
	// most recent LogStep entry before it; a consumer that needs the
	// step on every line carries it forward, rather than the wire
	// repeating a 14-character string 200 times per frame.
	Step string `json:"step,omitempty"`
	// Batch is the engine's event batch the entry's event was emitted in
	// (game.Event.Batch, CR 603.2c, #4395): two entries with the same
	// Batch happened at the same time as far as the rules are concerned,
	// which is how a client groups a board wipe, a mass bounce or a
	// combat damage step. Monotonic across a game and never reused; the
	// absolute value means nothing, only equality does. An entry that
	// collapses several events (a run of draws, mills or identical
	// triggers) carries the batch of the FIRST of them. Absent only on an
	// entry projected from an event emitted before batches existed.
	Batch uint64 `json:"batch,omitempty"`
	// Seat is the seat index of the player responsible: the caster,
	// the controller of the attacking creature, the player whose life
	// changed. NoSeat when the event has no single actor.
	Seat int `json:"seat"`
	// TargetSeat is the seat index of the player the entry acts on —
	// who was attacked, who took the damage, and, on a trigger, resolve
	// or fizzle line, the player a team step's trigger is for (CR
	// 805.4d, #9448). Nil when the entry
	// targets a card (see Target) or nothing.
	TargetSeat *int `json:"target_seat,omitempty"`
	// LibrarySeat is the seat whose library was searched (CR 701.23a),
	// on the one entry that tells a library search (#4447, ADR 0209 §3):
	// a LogSearch that is a search (not a plain shuffle), where it
	// equals TargetSeat, or, when the search revealed what it took (a
	// fetch land, a "reveal it" tutor, Bribery), the LogReveal that
	// already told it, whose search line the fold drops. The reveal is
	// stamped with the searcher's seat as it is folded, because the
	// search line can come a frame later (a fetched shock land's entry
	// prompt in between), and the dropped line corrects it to the
	// library's owner when that is someone else (Bribery). A seat is
	// public, and the field says nothing about what was
	// found, or whether anything was (CR 701.23b), so it is not
	// redacted. Nil on every other entry. It is what lets the client's
	// library_search cue riffle the right library pile.
	LibrarySeat *int `json:"library_seat,omitempty"`
	// CardID is the card the entry is about, when the viewer is
	// entitled to know a card is involved at all. Empty for entries
	// that deliberately carry no card reference (draws; any zone
	// change with two hidden endpoints).
	CardID string `json:"card_id,omitempty"`
	// CardIDs is, on a LogMill entry, the milled cards the text names,
	// in the order they were milled (#4445, ADR 0209 §3): the first
	// logRevealNamesMax of them, so it is never longer than the list of
	// names, and Amount is still the count. A milled card is in a
	// graveyard, where its instance ID is on every viewer's ZoneView
	// already, so the list is not redacted. It is what lets the client's
	// mill cue slide the cards themselves into the graveyard. Empty on
	// every other kind.
	CardIDs []string `json:"card_ids,omitempty"`
	// StackItemID is the stack item a LogResolve, LogFizzle or LogCounter
	// entry is about, for a spell and an ability alike (ADR 0119 §3).
	// For a spell it equals its card's ID; an ability's item has an ID of
	// its own that no other field carries. The stack is public, so an item
	// ID reveals nothing the stack view does not, and redaction leaves it.
	StackItemID string `json:"stack_item_id,omitempty"`
	// Target is the CARD the entry acts on: a counterspell's victim,
	// a blocker's attacker. Player targets ride TargetSeat instead.
	Target string `json:"target,omitempty"`
	// Source is, on a LogZone entry for a permanent leaving the
	// battlefield and on a LogSacrifice entry, the card behind it: the
	// spell or ability whose resolution the entry's Batch is (game.Event.
	// LeaveSource, #4395). Every death of one Damnation, Blasphemous Act
	// or Toxic Deluge shares one Batch and one Source, and "three or more
	// permanents left in one Batch from one Source" is a board wipe.
	// Empty when nothing resolving is behind the exit (combat damage, a
	// cost, a sandbox move), except that a LogSacrifice paid as a cost of
	// the sacrificed permanent's own ability (a fetch land, a Treasure's
	// mana, a Clue; Cause "cost") names that permanent, its own CardID
	// (#4427). On a LogDiscard entry it is the card whose
	// effect or cost made the player discard, empty for the cleanup
	// step's discard (#4445). Redacted for a viewer who may not identify
	// the card, exactly as CardID is: the Batch still groups.
	Source string `json:"source,omitempty"`
	// Amount is the signed or counting payload: life delta, damage
	// dealt, cards drawn. On a LogEliminated entry it is 1 when the
	// player conceded and 0 when they lost — kept beside Cause for
	// clients that predate it. For a loss to poison it is the count that
	// applied when that was not ten (#9351).
	Amount int `json:"amount,omitempty"`
	// Delta is, on a LogCounters entry, the SIGNED change the entry
	// records (#4442, ADR 0209 §3): +2 for two counters put on, -1 for
	// one taken off. The engine's event carries only the total after
	// (Amount), so the fold reads the total before off the previous
	// counter event for the same card and kind, back to the card's
	// last zone change (CR 400.7: a new object has no counters), the
	// walk game.counterPlacedDeltaLocked makes for the triggers. It is
	// what lets the client's counter cue tell a placement from a
	// removal. Zero on every other kind, and redacted with Amount, for
	// the same reason.
	Delta int `json:"delta,omitempty"`
	// Cause is why a LogEliminated player left ("life", "empty_draw",
	// "poison", "commander_damage", "effect", "concede", "draw", "team" — the
	// engine's game.LossCause; for "team", TargetSeat is the teammate
	// whose loss it was) or how a LogGameOver game ended
	// ("last_standing", "effect", "all_lost"). ADR 0057 Decision 7.
	// On a LogZone entry for a permanent leaving the battlefield it is
	// why it left (game.LeaveCause, #4395, ADR 0209 §3): "destroy" (an
	// effect), "sba" (a state-based action: lethal damage, deathtouch,
	// zero toughness, the legend rule), "exile_effect", "bounce" or
	// "other". A sacrifice is its own LogSacrifice line, whose kind says
	// so, and the zone move after it is not repeated. The cause is the
	// instruction, not the destination: read OldZone and NewZone for
	// where the card went. On a LogDiscard entry it is why the card
	// was discarded (game.DiscardCause, #4445): "effect", "cleanup"
	// (the CR 514.1 hand-size discard) or "cost". On a LogSacrifice entry
	// it is "cost" when the permanent was sacrificed to pay a cost
	// (CR 118.1, 601.2h, 602.2b: an ability's, a mana ability's, a spell's
	// or a pay-unless), and empty for an effect's or a sandbox
	// sacrifice (#4427). Empty on every other
	// kind, and on an elimination recorded before the engine named its
	// cause.
	Cause string `json:"cause,omitempty"`
	// FinalLife is, on a LogEliminated entry, the player's life total as
	// they left the game (#10167): negative when they were taken past
	// zero, the team's shared total at a Two-Headed Giant table. Public,
	// like every life total. A pointer, since 0 is a real total; absent
	// on every other kind and on an elimination recorded before the
	// field.
	FinalLife *int `json:"final_life,omitempty"`
	// LookedAt is the SIZE of a LogScry / LogSurveil entry's keyword
	// action — the "2" in "scry 2" — where Amount is how many cards
	// the table then watched move. Zero on every other kind, and
	// zero on a scry whose event predates the field. Copied from
	// game.Event.LookedAt, which says why the two are separate
	// numbers. #1036.
	LookedAt int `json:"looked_at,omitempty"`
	// OldZone / NewZone are set on LogZone entries.
	OldZone string `json:"old_zone,omitempty"`
	NewZone string `json:"new_zone,omitempty"`
	// Combat marks a LogDamage entry as combat damage (CR 510).
	Combat bool `json:"combat,omitempty"`
	// Converted marks a LogTransform entry whose turn-over was a
	// convert (CR 701.28a, ADR 0152 §2): the line says "converted"
	// rather than "transformed". Copied from game.Event.Converted.
	Converted bool `json:"converted,omitempty"`
	// CombatStep says which combat damage step dealt a combat LogDamage
	// entry: "first_strike" or "regular" (CR 510.4). Copied from
	// game.Event.CombatStep, and set only when that combat had a
	// first-strike step — combat with no first strike or double strike
	// anywhere is untagged, so the tag's presence alone says there are
	// two beats to show. #187, ADR 0053 Decision 1.
	CombatStep string `json:"combat_step,omitempty"`
	// Unpaid marks a LogCast (or LogActivate) entry whose caster
	// declared it cast without paying its mana cost — an effect on
	// paper, the paper payment picker's free answer (#3855; until then
	// every force_cast, ADR 0118 §2). Copied from game.Event.Unpaid.
	// Public: the pool and the cost are public, so it is not redacted
	// with the card's name. #2188.
	Unpaid bool `json:"unpaid,omitempty"`
	// PaperPaid is the mana a LogCast / LogActivate entry's player paid
	// outside the pool, as a cost string (#3855): declared at the paper
	// payment picker when PaperDeclared, or the shortfall a one-click
	// Cast anyway asserts. Public for the reason Unpaid is: it is a
	// claim the table may want to dispute.
	PaperPaid     string `json:"paper_paid,omitempty"`
	PaperDeclared bool   `json:"paper_declared,omitempty"`
	// Random outcomes are public. One entry groups a whole instruction.
	Sides   int      `json:"sides,omitempty"`
	Results []int    `json:"results,omitempty"`
	Faces   []string `json:"faces,omitempty"`
	// PlanarFace is the face a planar die showed on a `roll` line
	// ("blank", "chaos" or "planeswalk", ADR 0216 §4). Such a line has
	// no sides and no results: the planar die has no number (CR 901.9d).
	PlanarFace string `json:"planar_face,omitempty"`
	Call       string `json:"call,omitempty"`
	Wins       int    `json:"wins,omitempty"`
	// Seats are the seats a LogOpeningRoll entry names: the seats that
	// tied, or the seats the host rolled for (ADR 0121 §3). On a LogStep
	// entry they are the two teammates whose shared turn it is (CR
	// 805.4a), absent at a table without shared team turns.
	Seats []int `json:"seats,omitempty"`
	// Votes are what each seat in Seats voted for, on a LogVotesRevealed
	// entry (ADR 0180): a word, or the name of a permanent or player.
	Votes []string `json:"votes,omitempty"`
	// RollID identifies a LogTableRoll entry across an undo (ADR 0121
	// §5): an undo re-emits a table roll's line under a new Seq, and a
	// client keys the roll's animation on this, so it plays once.
	RollID uint64 `json:"roll_id,omitempty"`
	// Choice is the VALUE a player named at a "choose a ..." prompt:
	// the colour letter on a LogChooseColor entry ("G"), the
	// canonical creature type on a LogChooseType one ("Elf"). A
	// chosen PLAYER rides TargetSeat instead, for the reason every
	// other player in this struct does — a seat index costs one byte
	// and GameView.Seats already names it.
	//
	// Redacted with the card's name. CR 105.4 makes the answer public
	// at the table, but the answer also IDENTIFIES the card that asked
	// ("Elf" names Cavern of Souls as loudly as loyalty says
	// "planeswalker"), which is why #781 strips CardView.ChosenColor /
	// NamedTribe from a non-knower — so redactLogForViewer clears this
	// alongside the name rather than leaving the same fact on the wire
	// under a line that no longer says it.
	Choice string `json:"choice,omitempty"`
	// Label is the PRINTED NAME of the thing an entry is about, when
	// the kind needs one that is not a card: the special action as
	// the card prints it ("Foretell {2}") on a LogSpecialAction
	// entry, the counter kind ("+1/+1") on a LogCounters one, what the
	// attachment is ("Aura", "Equipment") on a LogAttach one (#4444).
	//
	// Redacted with the card's name, exactly as Choice is and for the
	// same reason (#781, #1021). "Foretell {2}" prices a card the
	// viewer may not identify — redactCardForViewer already strips
	// alternative_costs from a face-down card for precisely that leak
	// — and redactCardForViewer strips `counters` too, so a line
	// saying "+1/+1" under a card it no longer names would put back
	// what the CardView filter took away.
	Label string `json:"label,omitempty"`
	// ActorIsHost marks an entry whose actor held the table (ADR
	// 0075 §2.1) when they took it. Set only on the kinds where the
	// authority is the point — today LogSpawn, where "who put this
	// Treasure here" and "were they allowed to" are the same
	// question.
	//
	// Stamped by the ROOM, not by the projection: the host is a
	// property of the room, not of the engine, so publicLogOf cannot
	// know it. See StampHostOnLog, which the room calls on the same
	// view it stamps PlayerView.IsHost on. An entry from a table with
	// no host, or from a spawner who is not the host (the dev route
	// lets anyone at a preview table spawn), is left false — which is
	// the honest answer, not a missing one.
	ActorIsHost bool `json:"actor_is_host,omitempty"`
	// AutoAnswerKey is, on a LogAutoAnswer entry, the standing-answer
	// key the server answered under (ADR 0127 §6). The chooser's alone:
	// FilterViewFor clears it for every other viewer. The client's
	// notice uses it for "Ask me next time".
	AutoAnswerKey string `json:"auto_answer_key,omitempty"`
	// Text is the rendered, human-readable line. Always present.
	Text string `json:"text"`

	// --- unexported render inputs, dropped by encoding/json ---

	// cardName / cardKnowers mirror CardView.Name and CardView.knowers
	// for CardID. FilterViewFor runs the same knower predicate it runs
	// on every CardView; when the viewer is not a knower the name is
	// dropped and Text re-rendered without it.
	cardName    string
	cardKnowers map[string]bool
	// targetName / targetKnowers are the same for Target.
	targetName    string
	targetKnowers map[string]bool
	// sourceKnowers is the same for Source (#4395): redactLogForViewer
	// drops Source from a viewer who is not one of them.
	sourceKnowers map[string]bool
	// actorName / targetSeatName are player display names — public,
	// never redacted, and not on the wire because the seat index plus
	// GameView.Seats already carries them.
	actorName      string
	targetSeatName string
	// seatNames are the display names of Seats, in order (ADR 0121).
	seatNames []string
	// revealSeq / revealIDs / revealNames are LogReveal's render
	// inputs. The instance IDs exist only between projection and name
	// resolution — resolveLogNames swaps them for printed names and
	// drops them — so the exported half of the entry never holds a
	// handle to a card revealed out of a hidden zone.
	revealSeq   uint64
	revealIDs   []string
	revealNames []string
	// revealTo is the zone a library search is sending the cards to
	// (game.Event.RevealTo), "" for a reveal that is not a search.
	revealTo string
	batchSeq uint64
	// ability marks a LogResolve / LogFizzle entry about a triggered
	// or activated ABILITY rather than a spell (#1257), and every
	// LogTrigger / LogActivate entry (ADR 0119 §5). Its CardID is
	// then the ability's SOURCE and its Label the stack item's label,
	// and redactLogForViewer drops the two together when the viewer
	// may not identify the source. Unexported because the wire already
	// says it: only the ability path puts a label on these kinds.
	ability bool
	// cardHint / targetHint are the public names the engine captured on
	// the event (game.Event.PublicNames, #3609): tokens and spell copies
	// every seat could see. resolveLogNames falls back to them only when the view has no
	// such card, which is exactly one that has ceased to exist, or one
	// whose owner has left the game (logFold.departed). revealHints are
	// the same for revealIDs, by instance ID.
	cardHint    string
	targetHint  string
	revealHints map[string]string
	// cardThen / targetThen are the names the engine captured for cards
	// whose name can change (game.Event.NamesThen, #7646). They stand in
	// for the name the card has now, never for a card the view has not
	// got: see logNameAtEvent.
	cardThen   string
	targetThen string
	// cardFound says resolveLogNames found CardID in the view, which is
	// what separates "the viewer may not identify this card" from "the
	// card has ceased to exist" when cardKnowers is empty. Read only
	// for ability entries; see redactLogForViewer.
	cardFound bool
}

// projectAbilityItem fills a LogResolve / LogFizzle entry for an
// ABILITY item (#1257). resolveTopAbilityLocked emits the event with
// the item's source in Source, its label in Label and no CardID — an
// ability has no card on the stack — while the spell branch sets
// CardID and no Label. So a Label with no CardID is exactly "this was
// an ability".
//
// The SOURCE goes in CardID for two reasons, and the second is the one
// that matters. It makes the source nameable ("Viscera Seer — Sacrifice
// a creature: scry 1 resolved", for an activation whose label does not
// say the card), and it gives the entry a knower set. The label names
// the card as loudly as the card's own name does ("Grapeshot —
// storm"), and redactLogForViewer can only take it away from a viewer
// who may not identify the source if the entry says which card the
// source is. Without the ID, a face-down or hidden source's label
// would ride to every seat.
func projectAbilityItem(base *LogEvent, ev game.Event) {
	if ev.CardID != uuid.Nil || ev.Label == "" {
		return
	}
	base.ability = true
	base.CardID = uuidStringOrEmpty(ev.Source)
	base.Label = ev.Label
}

// setAboutPlayer puts the player a team step's trigger is for in
// TargetSeat (game.Event.AboutPlayer, #9448).
func (e *LogEvent) setAboutPlayer(ev game.Event, seatOf func(uuid.UUID) int) {
	if ev.AboutPlayer == nil {
		return
	}
	if seat := seatOf(*ev.AboutPlayer); seat != NoSeat {
		e.TargetSeat = &seat
	}
}

// sameSeat reports whether two optional seats are the same.
func sameSeat(a, b *int) bool {
	return a == b || a != nil && b != nil && *a == *b
}

// stackItemOf is the stack item a resolve or fizzle event is about: the
// ability path stamps StackItemID, and a spell's item ID is its card's.
func stackItemOf(ev game.Event) string {
	if ev.ResolvedStackItemID != uuid.Nil {
		return ev.ResolvedStackItemID.String()
	}
	return uuidStringOrEmpty(ev.CardID)
}

// hiddenZone reports whether a zone's contents are hidden from the
// table at large. Mirrors the wholesale-hide rule FilterViewFor
// applies to opponents' hands and libraries.
func hiddenZone(z game.ZoneKind) bool {
	return z == game.ZoneHand || z == game.ZoneLibrary || z == game.ZoneOutside
}

// publicLogOf projects g.Events into the bounded public log, using v
// (the already-assembled view) to resolve card names and knower sets.
//
// The projection is split in two, and only the first half is cached
// (#1401). The FOLD — projectEvent over every event, the ring and its
// collapses — depends on nothing but the events and the seat order, so
// its state is kept on the game (logFold, in g.LogProjectionCache) and
// resumed from where the last view stopped: a view pays for the events
// emitted since the previous one, not for the whole game. The FINISH —
// names, knower sets, text — depends on the current board, so it runs
// on a copy of the ring's entries every time, exactly as before.
//
// #3823: and most frames do not need the finish either. A bot's priority
// pass adds no line, and three frames in four of a bot table's leave the
// ring exactly as the frame before found it. When the ring is the one
// the last finished log was drained from, unchanged since, and every
// name and knower set its entries resolve to in THIS view is the one
// they resolved to then, the last finished log is this frame's, and it
// is returned as it is: no copy of the ring and no text rendered. The
// returned log is shared with the earlier frame and is read-only, as
// every view's is (StampHostOnLog copies before it writes).
//
// Caller must hold the read lock ViewOfGame already holds.
func publicLogOf(g *game.Game, v *GameView) []LogEvent {
	seatIDs := seatIDsOf(v)
	var out, reused []LogEvent
	var ring *logRing
	var version uint64
	g.LogProjectionCache().Do(func(slot *any) {
		c, _ := (*slot).(*logCache)
		if c == nil {
			c = &logCache{}
			*slot = c
		}
		if !c.fold.extends(g, seatIDs) {
			c.fold = newLogFold(seatIDs, g.EventLogGeneration())
		}
		c.folded += c.fold.feed(g.Events)
		ring, version = c.fold.ring, c.fold.ring.version
		if c.finishedRing == ring && c.finishedVersion == version && logStillResolves(ring, c.finished, v) {
			reused = c.finished
			c.reused++
			return
		}
		out = c.fold.entries()
	})
	if reused != nil {
		return reused
	}
	out = finishLog(out, v)
	g.LogProjectionCache().Do(func(slot *any) {
		// Kept only while it still describes the ring: another view may
		// have fed the fold between the two locks, and its own finish
		// is the one to keep.
		if c, _ := (*slot).(*logCache); c != nil && c.fold != nil && c.fold.ring == ring && ring.version == version {
			c.finished, c.finishedRing, c.finishedVersion = out, ring, version
		}
	})
	return out
}

// logCache is what publicLogOf and publicRevealsOf keep in the game's
// projection slot: the current fold, and how many events every fold of this game has
// projected. The count outlives a refold, which is what lets the cost
// test see one (TestPublicLogViewFoldsOnlyNewEvents); production never
// reads it.
type logCache struct {
	fold   *logFold
	folded int
	// finished is the last log publicLogOf finished, read-only, and
	// finishedRing / finishedVersion the ring and the ring version it
	// was drained at (#3823). reused counts the frames that returned it
	// unchanged, for the cost test; production never reads it.
	finished        []LogEvent
	finishedRing    *logRing
	finishedVersion uint64
	reused          int
	// reveals is the reveal window's grouping fold (#3131), kept in the
	// same slot because it is valid under the same conditions.
	reveals *revealFold
}

// finishLog resolves names and knower sets out of v and renders every
// entry's text. entries must be the caller's own copy: both passes
// write into it.
func finishLog(out []LogEvent, v *GameView) []LogEvent {
	if len(out) == 0 {
		return nil
	}
	resolveLogNames(out, v)
	for i := range out {
		out[i].Text = renderLogTextOf(&out[i], out[i].cardName, out[i].targetName)
	}
	return out
}

// logFold is the public log's forward fold over g.Events, stopped at
// `cursor` and resumable from there (#1401).
//
// Everything the loop in feed carries from one event to the next is a
// field here, and nothing else is: that is what makes "fold 0..N, stop,
// fold N..M" produce exactly what "fold 0..M" does.
// TestPublicLogCacheMatchesAFreshFold is the property test that holds
// it to that.
//
// A fold is valid for a game only while the game's log EXTENDS the log
// it folded — see extends for the checks and why each is there.
type logFold struct {
	// gen is g.EventLogGeneration() when the fold began. RestoreFrom
	// bumps it, which is the only way to tell an undone-and-regrown log
	// from a grown one: eventSeq rewinds with the undo, so the regrown
	// events carry the same Seq values as the ones they replaced.
	gen uint64
	// seatIDs is the seat order the fold's seat indices were computed
	// against. A projected entry carries seat INDICES, so a different
	// order would make every cached entry name the wrong player.
	seatIDs []uuid.UUID
	seatOf  func(uuid.UUID) int
	// cursor is how many events have been folded; lastSeq is the Seq
	// of the last of them, a cheap second witness that Events[:cursor]
	// is still the list that was folded.
	cursor  int
	lastSeq uint64

	// The loop state, exactly as the pre-#1401 publicLogOf kept it in
	// locals.
	ring *logRing
	turn int
	step string
	// sacrificed remembers the card of the EventSacrifice we just
	// emitted. game.EventSacrifice fires immediately before the
	// battlefield → graveyard move it causes, so the very next zone
	// move for that card is the same fact told twice.
	sacrificed uuid.UUID
	// revealAt maps a RevealSeq to the ring push that opened its
	// entry. Keyed rather than adjacency-based for the reason
	// game.Event.RevealSeq gives: two back-to-back reveals are two
	// announcements, and a listener may emit between the per-card
	// events of one. randomAt is the same for a roll / flip BatchSeq.
	// Neither is pruned when its entry is evicted: a key still present
	// is what stops the tail of an evicted reveal from reopening a new
	// line (see feed).
	revealAt map[uint64]int
	randomAt map[uint64]int
	// cycled is the card of the LogCycle entry just pushed, until the
	// next activation consumes it. A cycling's cost emits EventCycle
	// and the activation's EventActivateAbility follows it, possibly
	// after the lines of what the cycle or the discard triggered; the
	// cycle line already told that activation (ADR 0119 §5), the way
	// `sacrificed` keeps a sacrifice from being told twice.
	cycled string
	// revealedSearch is set by a reveal that a library search made
	// (revealTo set), and cleared by the search's own LogSearch line,
	// which the fold then drops: the reveal already said it. The seat is
	// the searcher, so a search by someone else is still its own line.
	// revealedSearchSeq is that reveal's RevealSeq, which revealAt maps
	// to its entry: the dropped search line's LibrarySeat goes there
	// (#4447).
	revealedSearch     bool
	revealedSearchSeat int
	revealedSearchSeq  uint64
	// replaying is set from a loop replay's EventLoopReplayBegin to its
	// EventLoopReplayed: every event between is folded out, and the
	// replay is the one line EventLoopReplayed writes (ADR 0193 §7).
	replaying bool
	// counts is the count of each counter kind on each card as of the
	// last EventCounterPlaced the fold saw for it (#4442), so a
	// LogCounters entry can carry its Delta. A card's row goes when it
	// moves anywhere but onto the battlefield (CR 400.7: the object it
	// becomes has no counters). Not when it arrives: a permanent's
	// "enters with" counters land before its own zone move and EventETB
	// are emitted (entry_counters.go), so forgetting there would forget
	// them. Kept through a loop replay, whose events write no line but
	// still move the counts.
	counts map[uuid.UUID]map[string]int
	// departed is the public name, by instance ID, of every card that has
	// left the game with its owner (CR 800.4a), as their
	// EventPlayerEliminated captured it. The lines already in the ring are
	// given their names as it is folded, and each later line as it is
	// pushed.
	departed map[string]string
	// stats is FullLogOf's StatsLog (ADR 0217 §1): the loop breaker's
	// event gets a line, and a loop replay's line says it is one. Never
	// set on a fold whose entries go on the wire.
	stats bool
}

func newLogFold(seatIDs []uuid.UUID, gen uint64) *logFold {
	return &logFold{
		gen:      gen,
		seatIDs:  seatIDs,
		seatOf:   seatIndexerOf(seatIDs),
		ring:     newLogRing(PublicLogMax),
		revealAt: make(map[uint64]int),
		randomAt: make(map[uint64]int),
		counts:   make(map[uuid.UUID]map[string]int),
	}
}

// countDelta records a counter event's total and returns the signed
// change from the total before it (#4442). A move off to any zone but
// the battlefield forgets the card's counts (see logFold.counts) and
// returns zero, as every other event does.
func (f *logFold) countDelta(ev game.Event) int {
	switch ev.Kind {
	case game.EventCounterPlaced:
		if ev.Target == uuid.Nil {
			return 0
		}
		m := f.counts[ev.Target]
		if m == nil {
			m = make(map[string]int)
			f.counts[ev.Target] = m
		}
		before := m[ev.Label]
		after := max(ev.Amount, 0)
		m[ev.Label] = after
		return after - before
	case game.EventZoneMove:
		if ev.NewZone != game.ZoneBattlefield && ev.CardID != uuid.Nil {
			delete(f.counts, ev.CardID)
		}
	}
	return 0
}

// statsEntry is the stats-only log's change to one projected entry
// (FullLogOf's StatsLog): the loop breaker firing, which the public log
// leaves out, becomes a LogLoop line with Call LoopCallSuspected, and a
// loop replay's line is marked LoopCallReplayed.
func (f *logFold) statsEntry(ev game.Event, e LogEvent, ok bool) (LogEvent, bool) {
	switch ev.Kind {
	case game.EventLoopSuspected:
		return LogEvent{
			Seq:    ev.Seq,
			Batch:  ev.Batch,
			Kind:   LogLoop,
			Seat:   f.seatOf(ev.Actor),
			CardID: uuidStringOrEmpty(ev.Source),
			Label:  ev.Label,
			Amount: ev.Amount,
			Call:   LoopCallSuspected,
		}, true
	case game.EventLoopReplayed:
		if ok {
			e.Call = LoopCallReplayed
		}
	}
	return e, ok
}

// extends reports whether g's event log is the log f folded, possibly
// grown since, under the same seat order. A nil fold extends nothing.
//
// The generation is the load-bearing check; the length and Seq checks
// are cheap witnesses that catch a replacement the generation was not
// told about (a list shorter than the cursor, or a different event
// where the last folded one was). Neither witness alone is enough — an
// undo followed by the same number of new events passes both, because
// eventSeq rewinds with the undo — which is why RestoreFrom bumps the
// generation.
func (f *logFold) extends(g *game.Game, seatIDs []uuid.UUID) bool {
	if f == nil || f.gen != g.EventLogGeneration() || len(g.Events) < f.cursor {
		return false
	}
	if f.cursor > 0 && g.Events[f.cursor-1].Seq != f.lastSeq {
		return false
	}
	if len(seatIDs) != len(f.seatIDs) {
		return false
	}
	for i := range seatIDs {
		if seatIDs[i] != f.seatIDs[i] {
			return false
		}
	}
	return true
}

// feed folds events[f.cursor:] into the ring and reports how many it
// folded. events must extend the list folded so far (see extends).
func (f *logFold) feed(events []game.Event) int {
	ring := f.ring
	start := f.cursor
	for i := start; i < len(events); i++ {
		// #4442: every counter event moves the counts, a replayed one
		// and an unnarrated kind included, so the next line's Delta is
		// measured from the count the card really had.
		delta := f.countDelta(events[i])
		// ADR 0193 §7: a loop replay's own events still fire (triggers
		// and tallies see every iteration), but the log tells the replay
		// as one line.
		switch events[i].Kind {
		case game.EventLoopReplayBegin:
			f.replaying = true
			continue
		case game.EventLoopReplayed:
			f.replaying = false
		case game.EventGameRestarted, game.EventMatchGame:
			// ADR 0222 §3: and with each game of a match.
			// CR 727 (#3856): the log begins again with the new game.
			// Its restart line is the first entry, and nothing the
			// fold remembers about the old game's lines carries over.
			ring.reset()
			f.turn, f.step = 0, ""
			f.sacrificed = uuid.Nil
			f.cycled = ""
			f.revealedSearch = false
			f.replaying = false
			clear(f.counts)
			f.departed = nil
		default:
			if f.replaying {
				continue
			}
		}
		e, ok := projectEvent(events[i], f.seatOf, &f.turn, &f.step, &f.sacrificed)
		if f.stats {
			e, ok = f.statsEntry(events[i], e, ok)
		}
		if !ok {
			continue
		}
		if names := events[i].PublicNames; len(names) > 0 {
			// #3609: the names the engine captured while the objects
			// could still be found, keyed by the IDs the entry carries.
			e.cardHint = publicNameFor(names, e.CardID)
			e.targetHint = publicNameFor(names, e.Target)
		}
		if events[i].Kind == game.EventPlayerEliminated {
			f.nameDeparted(events[i].PublicNames)
		}
		e.hintDeparted(f.departed)
		if names := events[i].NamesThen; len(names) > 0 {
			e.cardThen = publicNameFor(names, e.CardID)
			e.targetThen = publicNameFor(names, e.Target)
		}
		e.Turn = f.turn
		if e.Kind == LogStep {
			e.Step = f.step
		}
		if e.Kind == LogCounters {
			e.Delta = delta
		}
		switch e.Kind {
		case LogCycle:
			f.cycled = e.CardID
		case LogActivate, LogActivateAcross:
			// The first activation after a cycle is the cycling's own
			// (it is emitted inside the same activation), so the
			// marker is spent on it either way.
			cycled := f.cycled
			f.cycled = ""
			if e.Kind == LogActivate && cycled != "" && cycled == e.CardID {
				continue
			}
		}
		// ADR 0119 §5: the same trigger firing several times in a row
		// (a trigger doubled under CR 603.2d, or one watching events
		// that write no line of their own) is one line with a count,
		// as a run of draws is. Adjacent in the ring means the same
		// step: a new step always pushes its own line.
		if prev := ring.last(); prev != nil && e.Kind == LogTrigger && prev.Kind == LogTrigger &&
			prev.Seat == e.Seat && prev.Turn == e.Turn && prev.CardID == e.CardID && prev.Label == e.Label &&
			sameSeat(prev.TargetSeat, e.TargetSeat) {
			prev.Amount = max(prev.Amount, 1) + 1
			continue
		}
		if (e.Kind == LogRoll || e.Kind == LogFlip) && e.batchSeq != 0 {
			if at, seen := f.randomAt[e.batchSeq]; seen {
				if prev := ring.pushed(at); prev != nil {
					prev.Results = append(prev.Results, e.Results...)
					prev.Faces = append(prev.Faces, e.Faces...)
					prev.Wins += e.Wins
				}
				continue
			}
			f.randomAt[e.batchSeq] = ring.total
		}
		if e.Kind == LogReveal && e.revealTo != "" {
			// The search this reveal belongs to comes after it; see the
			// LogSearch case below.
			f.revealedSearch, f.revealedSearchSeat = true, e.Seat
			f.revealedSearchSeq = e.revealSeq
			// #4447: a search made this reveal, so it tells the search,
			// and says so now: the search line can come a frame later,
			// after a prompt the found card's entry asks (a fetched
			// shock land's "pay 2 life?"). Until that line names whose
			// library it was, it is the searcher's own, which it is for
			// every search but one of another player's library.
			if e.Seat != NoSeat {
				lib := e.Seat
				e.LibrarySeat = &lib
			}
		}
		if e.Kind == LogReveal && e.revealSeq != 0 {
			if at, seen := f.revealAt[e.revealSeq]; seen {
				if prev := ring.pushed(at); prev != nil {
					prev.Amount += e.Amount
					// Only the IDs the text can name are kept; Amount
					// carries the true count.
					if len(prev.revealIDs) < logRevealNamesMax {
						prev.revealIDs = append(prev.revealIDs, e.revealIDs...)
					}
				}
				// An opening entry already evicted from the ring is
				// not re-opened: the tail of a reveal whose head fell
				// off the log is not worth a line of its own.
				continue
			}
			f.revealAt[e.revealSeq] = ring.total
		}
		// Collapse a run of single-card draws by one player into one
		// "drew N cards" line. Draw is the only event the engine
		// fires per card that a player reads as one action.
		if prev := ring.last(); prev != nil && e.Kind == LogDraw && prev.Kind == LogDraw &&
			prev.Seat == e.Seat && prev.Turn == e.Turn {
			prev.Amount += e.Amount
			continue
		}
		// One mill instruction is one EventMill per card, back to back;
		// the line names them all. Adjacency is the grouping, the way a
		// draw run is: a different ability's resolution pushes its own
		// line between two mills, so they stay two lines.
		if prev := ring.last(); prev != nil && e.Kind == LogMill && prev.Kind == LogMill &&
			prev.Seat == e.Seat && prev.Turn == e.Turn {
			prev.Amount++
			if len(prev.revealIDs) < logRevealNamesMax {
				prev.revealIDs = append(prev.revealIDs, e.revealIDs...)
			}
			if len(prev.CardIDs) < logRevealNamesMax {
				prev.CardIDs = append(prev.CardIDs, e.CardIDs...)
			}
			continue
		}
		// A search that fetched a card, or revealed one on its way to
		// hand, has already been told by the reveal line the engine emits
		// before it (the move and the other lines it causes come in
		// between, so this is a flag, not the last line). Saying
		// "searched their library" again would say the same thing twice.
		if e.Kind == LogSearch && e.Label != "shuffle" && f.revealedSearch && f.revealedSearchSeat == e.Seat {
			f.revealedSearch = false
			// #4447: the reveal line tells the search too, so it carries
			// whose library it was, which this line now says for certain
			// (Bribery's is an opponent's). Its entry may already have
			// fallen off the ring, and then there is nothing to mark.
			if at, seen := f.revealAt[f.revealedSearchSeq]; seen && e.LibrarySeat != nil {
				if prev := ring.pushed(at); prev != nil && prev.Kind == LogReveal {
					prev.LibrarySeat = e.LibrarySeat
				}
			}
			continue
		}
		// CR 702.29b: a cycling's cost DISCARDED the card, and the
		// LogZone line that motion already produced is the same fact
		// this entry names with the word a player uses. Replace it
		// in place — EventCycle is emitted immediately after the cost
		// is paid, so the zone line is the last one pushed — and keep
		// the zone line's seq, the convention a collapsed run follows
		// everywhere else in this function. #4445: the line is the
		// cost's LogDiscard now, and the cycling keeps where the card
		// went, so the client's discard cue reads a cycling as the
		// discard it is.
		if prev := ring.last(); prev != nil && e.Kind == LogCycle &&
			(prev.Kind == LogZone || prev.Kind == LogDiscard) &&
			prev.CardID == e.CardID && game.ZoneKind(prev.NewZone) == game.ZoneGraveyard {
			e.Seq = prev.Seq
			e.OldZone, e.NewZone = prev.OldZone, prev.NewZone
			*prev = e
			continue
		}
		// The mulligan window re-runs the untap hook once per keep,
		// so the same step can announce several times. Say it once.
		if prev := ring.last(); prev != nil && e.Kind == LogStep && prev.Kind == LogStep &&
			prev.Turn == e.Turn && prev.Step == e.Step && prev.Seat == e.Seat {
			continue
		}
		ring.push(e)
	}
	if len(events) > start {
		f.cursor = len(events)
		f.lastSeq = events[len(events)-1].Seq
	}
	return len(events) - start
}

// entries returns the ring's entries oldest-first as the caller's own
// copy. The slices a later feed can append to in place — a roll batch's
// Results and Faces, a reveal's IDs — are copied too, so a view already
// handed out never shares a backing array with the fold that goes on
// growing. TargetSeat is shared: nothing writes through it.
func (f *logFold) entries() []LogEvent {
	out := f.ring.drain()
	for i := range out {
		e := &out[i]
		if e.Results != nil {
			e.Results = append([]int(nil), e.Results...)
		}
		if e.Faces != nil {
			e.Faces = append([]string(nil), e.Faces...)
		}
		if e.revealIDs != nil {
			e.revealIDs = append([]string(nil), e.revealIDs...)
		}
		if e.CardIDs != nil {
			e.CardIDs = append([]string(nil), e.CardIDs...)
		}
	}
	return out
}

// projectEvent maps one engine event onto a log entry, or reports
// ok=false when the event produces no line. turn / step / sacrificed
// are the running projection state and may be updated.
//
// Every `return LogEvent{}, false` here is a deliberate scoping
// decision, not an oversight: the engine emits far more than a table
// log should show.
//
// game.Event.Batch (#829) is forwarded as LogEvent.Batch (#4395). It
// used to be left off on purpose: the log already collapsed adjacent
// lines by the rules the table cares about (LogReveal's RevealSeq, the
// draw / step runs in projectEvents), so a second grouping key was a
// second thing to keep consistent for no rendering gain. That reason
// stopped holding when the client began to play a cue for a board wipe
// (ADR 0209 §3): "which permanents left at the same time" is not
// derivable from adjacency (a sweep and the trigger it causes are
// adjacent, and so are two separate removal spells), and the engine's
// batch is the one definition of "at once" the rules use (CR 603.2c).
// RevealSeq and the collapsed runs are unchanged; Batch is the
// grouping for everything else, and an entry that folds several events
// carries the first one's.
// publicNameFor reads an event's captured public name for a log ID.
func publicNameFor(names map[uuid.UUID]string, id string) string {
	if id == "" {
		return ""
	}
	u, err := uuid.Parse(id)
	if err != nil {
		return ""
	}
	return names[u]
}

// nameDeparted records the names of the cards a player leaving the game
// takes with them, and gives them to the lines already in the ring.
func (f *logFold) nameDeparted(names map[uuid.UUID]string) {
	if len(names) == 0 {
		return
	}
	if f.departed == nil {
		f.departed = make(map[string]string, len(names))
	}
	for id, name := range names {
		f.departed[id.String()] = name
	}
	for ord := f.ring.total - f.ring.n; ord < f.ring.total; ord++ {
		f.ring.pushed(ord).hintDeparted(f.departed)
	}
}

// hintDeparted gives the entry the names of the cards it mentions that have
// left the game with their owner. A name the entry has already is kept.
func (e *LogEvent) hintDeparted(departed map[string]string) {
	if len(departed) == 0 {
		return
	}
	if e.cardHint == "" {
		e.cardHint = departed[e.CardID]
	}
	if e.targetHint == "" {
		e.targetHint = departed[e.Target]
	}
	for _, id := range e.revealIDs {
		if departed[id] != "" {
			e.revealHints = departed
			break
		}
	}
}

func projectEvent(ev game.Event, seatOf func(uuid.UUID) int, turn *int, step *string, sacrificed *uuid.UUID) (LogEvent, bool) {
	base := LogEvent{Seq: ev.Seq, Batch: ev.Batch, Seat: seatOf(ev.Actor)}
	// Anything but the zone move that follows a sacrifice clears the
	// pending marker — the suppression is only ever for the adjacent
	// pair.
	pendingSacrifice := *sacrificed
	if ev.Kind != game.EventSacrifice {
		*sacrificed = uuid.Nil
	}

	switch ev.Kind {
	case game.EventRollDie, game.EventFlipCoin:
		base.CardID = uuidStringOrEmpty(ev.Source)
		base.batchSeq = ev.BatchSeq
		if ev.Kind == game.EventRollDie && ev.PlanarFace != "" {
			// ADR 0216 §4: the planar die shows a face, not a number.
			base.Kind = LogRoll
			base.PlanarFace = ev.PlanarFace
		} else if ev.Kind == game.EventRollDie {
			base.Kind = LogRoll
			base.Sides = ev.Sides
			base.Results = []int{ev.Amount}
		} else {
			base.Kind = LogFlip
			base.Faces = []string{ev.Label}
			base.Call = ev.Call
			if ev.Won {
				base.Wins = 1
			}
		}
		return base, true

	case game.EventOpeningRoll:
		// ADR 0121 §3: a round ended (a tie, or a winner) or the host
		// rolled for the seats that had not.
		base.Kind = LogOpeningRoll
		base.Label = ev.Label
		base.Seats = append([]int(nil), ev.Seats...)
		if ev.Amount > 0 {
			base.Results = []int{ev.Amount}
		}
		return base, true

	case game.EventTableRoll:
		// ADR 0121 §5: a die or a coin at the table, for fun. Never
		// folded into a batch: each roll is its own line.
		base.Kind = LogTableRoll
		base.RollID = ev.RollID
		if ev.Sides > 0 {
			base.Sides = ev.Sides
			base.Results = []int{ev.Amount}
		} else {
			base.Faces = []string{ev.Label}
		}
		return base, true

	case game.EventStartingPlayer:
		// ADR 0121 §2, CR 103.1: who takes the first turn, and who
		// chose it.
		base.Kind = LogStartingPlayer
		if seat := seatOf(ev.Target); seat != NoSeat {
			base.TargetSeat = &seat
		}
		return base, true

	case game.EventStepBegan:
		*turn = ev.Amount
		*step = ev.Label
		base.Kind = LogStep
		base.Round = ev.Round
		return base, true

	case game.EventCast:
		base.Kind = LogCast
		base.CardID = uuidStringOrEmpty(ev.CardID)
		// The destination is always the stack, so only a non-default
		// ORIGIN is worth wire bytes — and it is the one a card can
		// care about ("whenever you cast a spell from exile").
		if ev.OldZone != game.ZoneHand {
			base.OldZone = string(ev.OldZone)
		}
		base.Unpaid = ev.Unpaid
		base.PaperPaid = ev.PaperPaid
		base.PaperDeclared = ev.PaperDeclared
		return base, true

	case game.EventResolve, game.EventResolutionFinished:
		// #3613: a resolution that paused on its own prompt writes its
		// "resolved" line when it finishes, after the answer, not when
		// it began (game/resolution_tail.go).
		if ev.LogDeferred {
			return base, false
		}
		base.Kind = LogResolve
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.StackItemID = stackItemOf(ev)
		projectAbilityItem(&base, ev)
		base.setAboutPlayer(ev, seatOf)
		return base, true

	case game.EventFizzle:
		base.Kind = LogFizzle
		// #3907: "condition" marks a CR 603.4 removal, not a CR
		// 608.2b one, for the line's reason.
		base.Call = ev.Call
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.StackItemID = stackItemOf(ev)
		projectAbilityItem(&base, ev)
		base.setAboutPlayer(ev, seatOf)
		return base, true

	case game.EventCounterSpell:
		base.Kind = LogCounter
		// Source is the counter; Target the countered item.
		base.CardID = uuidStringOrEmpty(ev.Source)
		switch {
		case ev.Source != uuid.Nil:
		case ev.CauseSource != nil:
			// #7596: the countering spell, or the source of the
			// countering ability.
			base.CardID = uuidStringOrEmpty(ev.CauseSource.ID)
		case ev.Label == "" && ev.Cause == game.MoveCauseEffect:
			// #3609: an event from before CauseSource was stamped. For a
			// resolving SPELL the cause item is the spell's own card ID.
			// An ability's names no card, so that line stays "a card".
			base.CardID = uuidStringOrEmpty(ev.CauseItem)
		}
		base.Target = uuidStringOrEmpty(ev.Target)
		// Target is the countered item's ID for a spell and an ability
		// both, before the ability case below clears it from Target.
		base.StackItemID = uuidStringOrEmpty(ev.Target)
		// #1211, CR 701.6a: a countered ABILITY has no card of its
		// own — its id names a StackMeta entry the client cannot look
		// up, and its source permanent is still standing on the
		// battlefield. So the item's label goes where the target name
		// would have, which is what the stack overlay prints for the
		// same item. Only the ability path sets Label, which is what
		// tells the two apart here.
		if ev.Label != "" {
			base.Target = ""
			base.Label = ev.Label
		}
		// #10207: a countered spell that did not go to a graveyard says
		// where it went; a graveyard counter reads as it always has.
		if ev.Label == "" && ev.CounteredTo != "" && ev.CounteredTo != game.ZoneGraveyard {
			base.OldZone = string(game.ZoneStack)
			base.NewZone = string(ev.CounteredTo)
		}
		return base, true

	case game.EventZoneMove:
		if pendingSacrifice != uuid.Nil && pendingSacrifice == ev.CardID &&
			ev.OldZone == game.ZoneBattlefield && ev.NewZone == game.ZoneGraveyard {
			// Already told as "X sacrificed Y".
			return LogEvent{}, false
		}
		// Both ends hidden: the table learns only that a hand or a
		// library changed size, which the zone counts already say.
		// Emitting the instance ID here would be the leak — it would
		// let a client follow a tutored card to the battlefield.
		if hiddenZone(ev.OldZone) && hiddenZone(ev.NewZone) {
			return LogEvent{}, false
		}
		// A cast already announced this motion.
		if ev.NewZone == game.ZoneStack {
			return LogEvent{}, false
		}
		// #4994: the token a copy of a permanent spell becomes also
		// arrives from no zone, because it is not "created" (CR 111.13),
		// and nothing else announces it. The table reads it as a token
		// arriving, which is what the `token` line says.
		if ev.BecameToken && ev.NewZone == game.ZoneBattlefield {
			base.Kind = LogToken
			base.CardID = uuidStringOrEmpty(ev.CardID)
			return base, true
		}
		// A permanent spawned onto the battlefield comes from no zone
		// (#4763), and EventSpawned already announced it.
		if ev.OldZone == "" && ev.NewZone == game.ZoneBattlefield {
			return LogEvent{}, false
		}
		// A spell going to the graveyard off the stack is the tail of
		// "resolved" / "was countered", not a separate fact.
		if ev.OldZone == game.ZoneStack && ev.NewZone == game.ZoneGraveyard {
			return LogEvent{}, false
		}
		base.Kind = LogZone
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.OldZone = string(ev.OldZone)
		base.NewZone = string(ev.NewZone)
		// #4395: a battlefield exit says why it happened and whose
		// resolution it was part of.
		base.Cause = string(ev.LeaveCause)
		base.Source = uuidStringOrEmpty(ev.LeaveSource)
		return base, true

	case game.EventSacrifice:
		*sacrificed = ev.CardID
		base.Kind = LogSacrifice
		base.CardID = uuidStringOrEmpty(ev.CardID)
		// The card that asked for the sacrifice when the engine knew it,
		// else the card behind the batch (#4395).
		base.Source = uuidStringOrEmpty(cmp.Or(ev.Source, ev.LeaveSource))
		// #4427: a sacrifice paid as a cost says so, and one paid for the
		// sacrificed permanent's own ability (a fetch land, a Treasure's
		// mana, a Clue) names the permanent itself as its source. A cost
		// names no other source: it is paid as the ability is activated
		// (CR 602.2b), not by anything resolving, so a creature sacrificed
		// to Viscera Seer is no batch's resolution, and three of them must
		// not read as a board wipe.
		if ev.Cause == game.MoveCauseCost {
			base.Cause = string(game.MoveCauseCost)
			if ev.CauseSource != nil && ev.CauseSource.ID == ev.CardID {
				base.Source = base.CardID
			}
		}
		return base, true

	case game.EventExert:
		base.Kind = LogExert
		base.CardID = uuidStringOrEmpty(ev.CardID)
		return base, true

	case game.EventEnlist:
		base.Kind = LogEnlist
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.setTarget(ev.Target, seatOf)
		return base, true

	case game.EventAttackTaxPaid:
		base.Kind = LogAttackTax
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Label = ev.Label
		base.setTarget(ev.Target, seatOf)
		return base, true

	case game.EventDrawCard:
		// Never the card — a drawn card is hidden, and the owner's
		// own hand already shows it. One entry per card, collapsed by
		// the caller.
		base.Kind = LogDraw
		base.Amount = 1
		return base, true

	case game.EventChangeLife:
		if ev.Amount == 0 {
			return LogEvent{}, false
		}
		base.Kind = LogLife
		// ChangeLife carries the player on Target, not Actor.
		base.Seat = seatOf(ev.Target)
		base.Amount = ev.Amount
		base.CardID = uuidStringOrEmpty(ev.Source)
		return base, true

	case game.EventDealDamage:
		if ev.Amount <= 0 {
			return LogEvent{}, false
		}
		base.Kind = LogDamage
		base.CardID = uuidStringOrEmpty(ev.Source)
		base.Amount = ev.Amount
		base.Combat = ev.Combat
		base.CombatStep = ev.CombatStep
		// Damage lands on a player or a permanent; the seat lookup is
		// what tells the two apart.
		base.setTarget(ev.Target, seatOf)
		return base, true

	case game.EventAttack:
		base.Kind = LogAttack
		base.CardID = uuidStringOrEmpty(ev.CardID)
		// DeclareAttacker validates its target against the seats, so
		// this is always a player today — setTarget keeps the entry
		// honest if planeswalker defenders ever widen it.
		base.setTarget(ev.Target, seatOf)
		return base, true

	case game.EventBlock:
		base.Kind = LogBlock
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Target = uuidStringOrEmpty(ev.Target)
		return base, true

	case game.EventBlockersDeclared:
		// Amount > 0 is already said: every blocker that defender
		// declared produced its own LogBlock line above, and repeating
		// the count here would say the same combat twice. Amount == 0
		// is the one fact no other line carries — the defender was
		// asked and chose to take it (#1279, #1500).
		if ev.Amount != 0 {
			return LogEvent{}, false
		}
		base.Kind = LogNoBlocks
		return base, true

	case game.EventTokenCreated:
		base.Kind = LogToken
		base.CardID = uuidStringOrEmpty(ev.CardID)
		return base, true

	case game.EventAttach:
		// #4444. A re-attach to the same host did nothing (CR 701.3b).
		if ev.AlreadyAttached {
			return LogEvent{}, false
		}
		base.Kind = LogAttach
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Label = ev.Label
		// A card host rides Target, a player host (a Curse) TargetSeat.
		base.setTarget(ev.Target, seatOf)
		return base, true

	case game.EventPlayerEliminated:
		// ADR 0057 Decision 7: the one line a departure writes, with
		// its cause. A concession is this line too (EventConcede is
		// silent), so one concession logs once.
		base.Kind = LogEliminated
		base.Cause = ev.Label
		if ev.Label == string(game.LossConcede) {
			base.Amount = 1 // conceded, rather than lost
		}
		if ev.PoisonLethal != 0 {
			base.Amount = ev.PoisonLethal
		}
		if ev.FinalLife != nil {
			life := *ev.FinalLife
			base.FinalLife = &life
		}
		base.setTarget(ev.Target, seatOf)
		base.CardID = uuidStringOrEmpty(ev.CardID)
		return base, true

	case game.EventGameOver:
		base.Kind = LogGameOver
		base.Cause = ev.Label
		base.CardID = uuidStringOrEmpty(ev.CardID)
		// S8-16: the seats of a game several players won at once.
		base.Seats = append([]int(nil), ev.Seats...)
		// #9378: who conceded a match between its games.
		base.setTarget(ev.Target, seatOf)
		return base, true

	case game.EventWinPrevented:
		base.Kind = LogWinPrevented
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.setTarget(ev.Target, seatOf)
		return base, true

	case game.EventRevealCards:
		return revealEntry(base, ev, seatOf), true

	case game.EventMill:
		// The engine emits one EventMill per card (routeCardToZone), so
		// each card is one entry here and the feed folds a run of them.
		// A milled card is public: it is in a graveyard. Its name rides
		// revealIDs, which resolveLogNames looks up in every zone with
		// no knower check, as it does for a reveal.
		base.Kind = LogMill
		base.Amount = 1
		if ev.CardID != uuid.Nil {
			base.revealIDs = []string{ev.CardID.String()}
			base.CardIDs = []string{ev.CardID.String()}
		}
		return base, true

	case game.EventDiscardCard:
		// #4445: CR 701.9a, one line per card. The discard is the move
		// out of the hand; NewZone is where the card really went (madness
		// exiles it, CR 702.35a). A discarded commander goes to the
		// graveyard like any card, and its owner's CR 903.9a choice is a
		// zone line of its own after this one.
		base.Kind = LogDiscard
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.OldZone = string(ev.OldZone)
		base.NewZone = string(ev.NewZone)
		base.Cause = string(cmp.Or(ev.DiscardCause, game.DiscardCauseEffect))
		base.Source = uuidStringOrEmpty(ev.Source)
		return base, true

	case game.EventSearchLibrary:
		// A library search, or a plain shuffle (Label "shuffle"). The
		// searcher is the actor; Target names whose library it was, which
		// is the searcher's own unless it is another player's (#1335).
		base.Kind = LogSearch
		base.Label = ev.Label
		if ev.Target != uuid.Nil {
			if seat := seatOf(ev.Target); seat != NoSeat {
				base.TargetSeat = &seat
				// #4447: a search, not a plain shuffle, names whose
				// library it was where the client's search cue reads it.
				if ev.Label != "shuffle" {
					lib := seat
					base.LibrarySeat = &lib
				}
			}
		}
		return base, true

	case game.EventStickerPlaced:
		// ADR 0208: the sticker goes on in front of the table (CR
		// 123.3), and the ticket cost with it.
		base.Kind = LogStickerPlaced
		base.CardID = uuidStringOrEmpty(ev.CardID)
		kind, text := game.StickerEventKindText(ev)
		base.Label = string(kind)
		base.Choice = text
		base.Amount = ev.Amount
		return base, true

	case game.EventColorChosen:
		// CR 105.4: the choice is made at the table and heard by
		// everyone. #983 put it on the card; this puts it in the
		// history, which is the only place that says WHEN it was made
		// and by whom (#984).
		base.Kind = LogChooseColor
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Choice = ev.Label
		return base, true

	case game.EventCreatureTypeChosen:
		base.Kind = LogChooseType
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Choice = ev.Label
		return base, true

	case game.EventCardNameChosen:
		base.Kind = LogChooseName
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Choice = ev.Label
		return base, true

	case game.EventOptionChosen, game.EventWordChosen:
		// S8-35: a chosen artist or word reads as any other named choice
		// ("chose Rebecca Guay for Drawn Together").
		base.Kind = LogChooseOption
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Choice = ev.Label
		return base, true

	case game.EventPlayerChosen:
		base.Kind = LogChoosePlayer
		base.CardID = uuidStringOrEmpty(ev.CardID)
		// Deliberately NOT setTarget: the answer is always a seat, and
		// setTarget's card fallback would put a raw player UUID on the
		// wire as `target` for a seat the view no longer carries. An
		// unseatable answer leaves the entry with no target at all,
		// which renders as "a player".
		if seat := seatOf(ev.Target); seat != NoSeat {
			base.TargetSeat = &seat
		}
		return base, true

	case game.EventEntryControllerChosen:
		// ADR 0102. Actor chose, Target is the seat the permanent enters
		// under, CardID the permanent. Not setTarget, for
		// EventPlayerChosen's reason: the answer is always a seat.
		base.Kind = LogChooseController
		base.CardID = uuidStringOrEmpty(ev.CardID)
		if seat := seatOf(ev.Target); seat != NoSeat {
			base.TargetSeat = &seat
		}
		return base, true

	case game.EventCardsChosen:
		// #1214, CR 608.2. Actor chose, Source asked, CardID is the one
		// card when there was one. The asking card rides `Target` so
		// it goes through resolveLogNames' redaction like any other
		// card reference — it is usually a spell on the stack, which
		// is public, but a face-down or already-gone source should not
		// be named out of this line either.
		base.Kind = LogChooseCards
		base.Amount = ev.Amount
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Target = uuidStringOrEmpty(ev.Source)
		return base, true

	case game.EventRingTempted:
		// ADR 0114 §9. One line per temptation, with or without a
		// Ring-bearer (CR 701.54d).
		base.Kind = LogRingTempted
		base.Amount = ev.Amount
		base.CardID = uuidStringOrEmpty(ev.CardID)
		if ev.Label == game.RingTemptedForced {
			base.Cause = game.RingTemptedForced
		}
		return base, true

	case game.EventAnyPlayerPaid, game.EventAnyPlayerDeclined:
		// ADR 0150 §5. Actor answered, Source is the card whose effect
		// was offered, Label the payment's printed words.
		base.Kind = LogAnyPlayerDeclined
		if ev.Kind == game.EventAnyPlayerPaid {
			base.Kind = LogAnyPlayerPaid
		}
		base.CardID = uuidStringOrEmpty(ev.Source)
		base.Label = ev.Label
		return base, true

	case game.EventClashed, game.EventClashWon:
		// #5424, CR 701.30. Actor clashed (or won), Target is the other
		// clasher, Source the card whose effect said to clash. Not
		// setTarget, for EventPlayerChosen's reason: the other clasher is
		// always a seat. Label says where the revealed card went.
		base.Kind = LogClash
		if ev.Kind == game.EventClashWon {
			base.Kind = LogClashWon
		}
		base.CardID = uuidStringOrEmpty(ev.Source)
		base.Cause = ev.Label
		if seat := seatOf(ev.Target); seat != NoSeat {
			base.TargetSeat = &seat
		}
		return base, true

	case game.EventVoteCast:
		// ADR 0146. Actor voted, Source called the vote, Label is the
		// option. The option's label is public: a word printed on the
		// card, or the name of a permanent or player on the table.
		base.Kind = LogVote
		base.CardID = uuidStringOrEmpty(ev.Source)
		base.Choice = ev.Label
		return base, true

	case game.EventAgreementAnswered:
		// S7-28 (#6479): Actor agreed or declined to what Source asked.
		// A vote line with Cause "agreement", so it reads "agreed" or
		// "declined" and never "voted for".
		base.Kind = LogVote
		base.CardID = uuidStringOrEmpty(ev.Source)
		base.Choice = ev.Label
		base.Cause = LogVoteCauseAgreement
		return base, true

	case game.EventSecretVoteCast:
		// ADR 0180. Actor voted in secret; the event carries no option,
		// and neither does the line.
		base.Kind = LogVoteSecret
		base.CardID = uuidStringOrEmpty(ev.Source)
		if ev.Label == game.SecretChoiceLabel {
			// #5948: a secret choice, not a vote.
			base.Cause = game.SecretChoiceLabel
		}
		return base, true

	case game.EventVotesRevealed:
		// ADR 0180: the whole secret vote on one line, once the last
		// ballot is in. Option -1 is a vote for nothing.
		base.Kind = LogVotesRevealed
		base.CardID = uuidStringOrEmpty(ev.Source)
		if ev.Label == game.SecretChoiceLabel {
			base.Cause = game.SecretChoiceLabel
		}
		for _, b := range ev.Ballots {
			base.Seats = append(base.Seats, seatOf(b.Voter))
			label := "nothing"
			if b.Option >= 0 && b.Option < len(ev.VoteOptions) {
				label = ev.VoteOptions[b.Option]
			}
			base.Votes = append(base.Votes, label)
		}
		return base, true

	case game.EventControlChanged:
		// CR 613.1b, #930 / #1008. "Ian gained control of Grizzly
		// Bears" is a thing a player says out loud, and until #1021
		// the log said nothing: the card simply appeared under a
		// different controller on the next frame.
		//
		// Actor GAINED control and Target LOST it, which is the one
		// shape materialiseControlLocked emits for a gain, an
		// exchange (CR 701.12) and an expiry alike — Act of Treason's
		// creature going home at cleanup is this entry with the two
		// seats the other way round.
		base.Kind = LogControl
		base.CardID = uuidStringOrEmpty(ev.CardID)
		if seat := seatOf(ev.Target); seat != NoSeat {
			base.TargetSeat = &seat
		}
		return base, true

	case game.EventSpellControlChanged:
		// ADR 0104: "Bob gained control of Alice's Lightning Bolt" — the
		// same sentence as a permanent's control change, about a SPELL.
		// Its own event kind in the engine (so no permanent's
		// "gains control" trigger can see a spell), one line here,
		// because to the table it is the same thing said out loud. The
		// card name goes the usual way for a face-down spell the viewer
		// may not look at (redactLogForViewer).
		base.Kind = LogControl
		base.CardID = uuidStringOrEmpty(ev.CardID)
		if seat := seatOf(ev.Target); seat != NoSeat {
			base.TargetSeat = &seat
		}
		return base, true

	case game.EventSettingsChanged:
		// ADR 0075 §2.3: every change is logged, because the settings
		// are the rules the table agreed to play under and a change to
		// them is a thing announced out loud. One event per field that
		// actually moved, so one line per field.
		//
		// Actor is uuid.Nil for the server admin — Seat is NoSeat and
		// the sentence says "The admin" rather than naming a seat.
		base.Kind = LogSettings
		base.Label = ev.Label
		base.Choice = ev.SettingNew
		return base, true

	case game.EventSpecialAction:
		// CR 116.2. The card's motion out of a hand is told by its
		// LogZone line — and that line cannot say WHICH action it was,
		// because a foretell, a suspend and a discard all read as "a
		// card left a hand". The Label is the word, as the card prints
		// it ("Foretell {2}"), which is also what the player said out
		// loud when they paid for it.
		base.Kind = LogSpecialAction
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Label = ev.Label
		return base, true

	case game.EventPlaneswalkFrom, game.EventPlaneswalkTo:
		base.Kind = LogPlaneswalk
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Label = ev.PublicNames[ev.CardID]
		base.Choice = "to"
		if ev.Kind == game.EventPlaneswalkFrom {
			base.Choice = "from"
		}
		return base, true

	case game.EventPlanarReveal:
		base.Kind = LogPlanarReveal
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Label = ev.PublicNames[ev.CardID]
		return base, true

	case game.EventEncounter:
		base.Kind = LogEncounter
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Label = ev.PublicNames[ev.CardID]
		return base, true

	case game.EventSetInMotion, game.EventAbandonScheme:
		base.Kind = LogSetInMotion
		if ev.Kind == game.EventAbandonScheme {
			base.Kind = LogAbandonScheme
		}
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Label = ev.PublicNames[ev.CardID]
		return base, true

	case game.EventSpecialize, game.EventUnspecialize:
		base.Kind = LogSpecialize
		if ev.Kind == game.EventUnspecialize {
			base.Kind = LogUnspecialize
		}
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Label = ev.Label
		if len(ev.Colors) == 1 {
			base.Choice = ev.Colors[0]
		}
		return base, true

	case game.EventChaosEnsues:
		base.Kind = LogChaosEnsues
		base.Label = ev.PublicNames[ev.Source]
		return base, true

	case game.EventCompanionRevealed:
		// ADR 0172 §5. The card is public, so the line names it.
		base.Kind = LogCompanionRevealed
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Label = ev.Label
		return base, true

	case game.EventIdleClose:
		base.Kind = LogIdleClose
		base.Label = ev.Label
		base.Amount = ev.Amount
		base.Call = ev.Call
		return base, true

	case game.EventTableVoteEnded:
		base.Kind = LogTableVote
		base.Label = ev.Label
		base.Choice = tableVoteTally(ev)
		return base, true

	case game.EventAwaySeat:
		base.Kind = LogAwaySeat
		base.Label = ev.Label
		base.Amount = ev.Amount
		base.setTarget(ev.Target, seatOf)
		return base, true

	case game.EventConjured:
		base.Kind = LogConjure
		base.Amount = ev.Amount
		base.NewZone = string(ev.NewZone)
		// The name of a card conjured into a hidden zone is hidden
		// information, dropped here for everyone, as for a spawn.
		if !hiddenZone(ev.NewZone) {
			base.Label = ev.Label
		}
		return base, true

	case game.EventTokenCardCreated:
		base.Kind = LogTokenCard
		base.Amount = ev.Amount
		base.NewZone = string(ev.NewZone)
		base.Label = ev.Label
		if seat := seatOf(ev.Target); seat != NoSeat {
			base.TargetSeat = &seat
		}
		return base, true

	case game.EventSpawned:
		// ADR 0075 §2.4. The whole justification for allowing a
		// production spawn is that the table can see it happen: a
		// spawned Treasure is indistinguishable from an earned one on
		// the board, and this line is the difference.
		base.Kind = LogSpawn
		base.Amount = ev.Amount
		base.NewZone = string(ev.NewZone)
		if seat := seatOf(ev.Target); seat != NoSeat {
			base.TargetSeat = &seat
		}
		// A spawn into a hand or a library names the ZONE and not the
		// card, for the same reason a hand → library move carries no
		// card reference at all: the name is hidden information about
		// a hidden zone, and the entry redaction downstream cannot
		// reach it — this entry has no CardID for the knower
		// predicate to key on. Dropped here, at build time, so it is
		// dropped for everyone including the spawner.
		if !hiddenZone(ev.NewZone) {
			base.Label = ev.Label
		}
		return base, true

	case game.EventActivateAbility:
		// ADR 0106 §1 decision 6. The event carries the permanent's
		// controller in Target only when somebody else activated its
		// "Any player may activate this ability" row. Every other
		// activation is a LogActivate line (ADR 0119 §5), named and
		// redacted like the ability's own resolve line. A mana
		// ability never reaches this arm: it emits
		// EventManaAbilityActivated instead (CR 605.3b).
		if ev.Target == uuid.Nil {
			base.Kind = LogActivate
			base.ability = true
			base.CardID = uuidStringOrEmpty(ev.CardID)
			base.Label = ev.Label
			// #3855: a declared payment is said out loud.
			base.Unpaid = ev.Unpaid
			base.PaperPaid = ev.PaperPaid
			base.PaperDeclared = ev.PaperDeclared
			return base, true
		}
		base.Kind = LogActivateAcross
		base.CardID = uuidStringOrEmpty(ev.CardID)
		if seat := seatOf(ev.Target); seat != NoSeat {
			base.TargetSeat = &seat
		}
		return base, true

	case game.EventManaAbilityActivated:
		// #1864: a mana ability gets no line (CR 605.3b), except the
		// one LogActivateAcross tells: somebody activated the "Any
		// player may activate this ability" mana row of a permanent
		// another player controls (Mana Cache). The event carries that
		// controller in Target only then.
		if ev.Target == uuid.Nil {
			return base, false
		}
		base.Kind = LogActivateAcross
		base.CardID = uuidStringOrEmpty(ev.CardID)
		if seat := seatOf(ev.Target); seat != NoSeat {
			base.TargetSeat = &seat
		}
		return base, true

	case game.EventTrigger:
		// ADR 0119 §5. Every activation also emits EventTrigger, as a
		// breadcrumb naming its source in CardID as well as Source
		// (game/activated.go); the two trigger emits (the harvested
		// queue and the manual announce) never set CardID. So a CardID
		// is an activation, which its own EventActivateAbility tells,
		// and gets no line here. The discriminator is the engine's
		// existing shape on purpose: stamping a new field on these
		// events would change the value of `stack_item_id` on events
		// the snapshot corpus has frozen, which is a schema bump.
		//
		// The line is written as the ability triggers, which is the
		// frame it reaches the stack unless its controller is ordering
		// several (CR 603.3b).
		if ev.CardID != uuid.Nil {
			return LogEvent{}, false
		}
		base.Kind = LogTrigger
		base.ability = true
		base.CardID = uuidStringOrEmpty(ev.Source)
		base.Label = ev.Label
		base.setAboutPlayer(ev, seatOf)
		return base, true

	case game.EventLoopRecording, game.EventLoopReplayed:
		// ADR 0193 §7: the loop conversation, and a replay's one line.
		// The engine writes the whole line after the actor's name.
		base.Kind = LogLoop
		base.Label = ev.Label
		base.Amount = ev.Amount
		return base, true

	case game.EventAutoAnswer:
		// ADR 0127 §6. Every automatic answer is a line for the whole
		// table: the answer, the card, and that it was a standing one.
		base.Kind = LogAutoAnswer
		base.CardID = uuidStringOrEmpty(ev.Source)
		base.Call = ev.Call
		base.Label = ev.Label
		base.AutoAnswerKey = ev.AnswerKey
		// An optional trigger's label names the card the way a
		// LogTrigger's does, and is redacted off the source's knower set
		// the same way (#1257).
		base.ability = ev.Call == game.AutoAnswerCallYes || ev.Call == game.AutoAnswerCallNo
		if ev.Call == game.AutoAnswerCallTarget {
			// #7492: the target picked. The card is the trigger's source,
			// so it is redacted as an ability's is.
			base.ability = true
			base.setTarget(ev.Target, seatOf)
		}
		return base, true

	case game.EventTriggersOrdered:
		// #6697: CR 732.1a, the table sees the shortcut the game took.
		base.Kind = LogTriggersOrdered
		base.Amount = ev.Amount
		base.Call = ev.Call
		// #10041: a Two-Headed Giant team's batch names its other player.
		base.setTarget(ev.Target, seatOf)
		return base, true

	case game.EventCycle:
		// CR 702.29b. The cost's discard already produced a LogZone
		// line for the same motion; publicLogOf REPLACES it with this
		// one rather than printing both, the way the sacrifice pair is
		// one line. Without it a Drake Haven table cannot read why a
		// token appeared.
		base.Kind = LogCycle
		base.CardID = uuidStringOrEmpty(ev.CardID)
		return base, true

	case game.EventCounterPlaced:
		// The loudest kind the engine emits — a Commander turn moves
		// dozens — so the log narrates the changes that are not
		// already a line somewhere else. counterKindIsNarrated is that
		// rule, in one place.
		if !counterKindIsNarrated(ev.Label) {
			return LogEvent{}, false
		}
		base.Kind = LogCounters
		// applyCounterLocked names the card on Target and carries NO
		// actor: a counter arrives from a resolved spell, a paid cost,
		// a trigger and the CR 704.5q cancel, and "who did it" is not
		// a fact those four share. The entry is card-shaped for the
		// same reason LogResolve is.
		base.CardID = uuidStringOrEmpty(ev.Target)
		base.Label = ev.Label
		// Amount is the count AFTER the change, which is what the
		// event carries; zero or less means the last one came off.
		base.Amount = ev.Amount
		return base, true

	case game.EventCountCapped:
		base.Kind = LogCountCapped
		base.CardID = uuidStringOrEmpty(ev.Source)
		base.Label = ev.Label
		base.Amount = ev.Amount
		return base, true

	case game.EventScry, game.EventSurveil:
		// CR 701.22 / CR 701.25, and the one arm in this switch that
		// deliberately names NO card, for anyone — not the cards that
		// were looked at (hidden at both ends, so the build-time rule
		// at the top of this file applies) and not the spell that
		// scried either, which the LogCast / LogResolve line above
		// already named. An entry that carries no card reference
		// cannot leak one.
		//
		// Two counts, and the line says both (#1036). Amount is the
		// MOTION the table watched — how many cards went to the
		// bottom of the library, or into the graveyard. LookedAt is
		// the SIZE of the action, the "scry 2" a player announces out
		// loud; #1021 shipped without it because it was on no event,
		// and it is on the event now.
		//
		// Neither of them names a card, which is the reason the size
		// is safe to say: "scry 2" tells the table how big the look
		// was, not what was in it.
		base.Kind = LogScry
		if ev.Kind == game.EventSurveil {
			base.Kind = LogSurveil
		}
		base.Amount = ev.Amount
		base.LookedAt = ev.LookedAt
		return base, true

	case game.EventDiscover:
		// CR 701.57b. The discovered card was exiled face up, so its
		// name is public as the line is written; the per-viewer
		// redaction still applies to a card that has since gone into a
		// hand, the way it does to every other card-shaped line.
		base.Kind = LogDiscover
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Amount = ev.Amount
		return base, true

	case game.EventManifestDread:
		// CR 701.62a. Carries no card reference on purpose: the
		// manifested card is hidden from every seat but its controller
		// (CR 708.5) and the line must not be the leak.
		base.Kind = LogManifestDread
		return base, true

	case game.EventSagaChapter:
		// CR 714.2b. A chapter firing is a beat of the turn, and until
		// #1021 only the chapter ability's own resolve line marked it
		// — a line that names the Saga and not the chapter.
		base.Kind = LogSagaChapter
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Amount = ev.Amount
		return base, true

	case game.EventClassLevel:
		// CR 716.2. A level is not a counter (CR 716.2b), so there is
		// no counter line for this one to be implied by.
		base.Kind = LogClassLevel
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Amount = ev.Amount
		return base, true

	case game.EventDoorUnlocked, game.EventDoorLocked:
		// CR 709.5c / 709.5g, ADR 0103. A door is not a counter and not
		// a zone move, so no other line says it.
		base.Kind = LogDoorUnlocked
		if ev.Kind == game.EventDoorLocked {
			base.Kind = LogDoorLocked
		}
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Label = ev.Label
		return base, true

	case game.EventRoomFullyUnlocked:
		// CR 709.5i, ADR 0103 owner decision 7: its own line.
		base.Kind = LogRoomFullyUnlocked
		base.CardID = uuidStringOrEmpty(ev.CardID)
		return base, true

	case game.EventPhaseOut, game.EventPhaseIn:
		// CR 702.26. Not a zone move (CR 702.26d), so no LogZone entry
		// says it — this is the only line the table gets, and without
		// it a permanent silently vanishes from the board and is read
		// as dead.
		base.Kind = LogPhaseOut
		if ev.Kind == game.EventPhaseIn {
			base.Kind = LogPhaseIn
		}
		base.CardID = uuidStringOrEmpty(ev.CardID)
		return base, true

	case game.EventTurnedFaceDown:
		// CR 708.2a, #1209. Not a zone move and not a transform
		// (CR 701.27b is explicit that the two are different game
		// actions), so no other entry says it.
		//
		// The card reference is the permanent and is redacted for
		// every seat but its controller, which is the rule (CR 708.5)
		// arriving through the ordinary knower predicate. The SOURCE
		// goes in Target instead of in Label, so that it is redacted
		// on its own terms rather than travelling with the name it is
		// not: Ixidron is a public permanent and stays named in a
		// line that has stopped naming what it hit.
		base.Kind = LogTurnFaceDown
		base.CardID = uuidStringOrEmpty(ev.CardID)
		if ev.Source != ev.CardID {
			base.Target = uuidStringOrEmpty(ev.Source)
		}
		return base, true

	case game.EventTurnedFaceUp:
		// CR 708.8, #2590. The special action narrates itself; only
		// an effect's turn lands here, and it is told apart by the
		// event's Source, which is the permanent for the action and
		// the effect's object otherwise.
		if ev.Source == ev.CardID {
			return LogEvent{}, false
		}
		base.Kind = LogTurnFaceUp
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Target = uuidStringOrEmpty(ev.Source)
		return base, true

	case game.EventTransform:
		// CR 701.27a. Not a zone move (CR 712.18), so no LogZone entry
		// says it — this is the only line the table gets, and without
		// it a permanent silently becomes a different card.
		base.Kind = LogTransform
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Label = ev.Label
		base.Converted = ev.Converted
		return base, true

	case game.EventFlipPermanent:
		// CR 710, ADR 0151. Not a zone move and not a transform, so this
		// is the only line that says the permanent is now its other half.
		base.Kind = LogFlipPermanent
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Label = ev.Label
		return base, true

	case game.EventMutate:
		// CR 702.140c. Not a zone move and not an entry (CR 730.2b), so
		// this is the only line that says the creature mutated.
		base.Kind = LogMutate
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Label = ev.Label
		base.Amount = ev.Amount
		return base, true

	case game.EventMeld:
		// CR 701.42a. The entry already logged the permanent arriving;
		// this is the line that says it is two cards.
		base.Kind = LogMeld
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Label = ev.Label
		return base, true

	case game.EventDayNightChanged:
		// CR 731.1. Not tied to a card: the untap-step check and a
		// daybound permanent arriving both change it with no source.
		base.Kind = LogDayNight
		base.Label = ev.Label
		return base, true

	case game.EventVentureRoom:
		// ADR 0203. A dungeon card and its marker are public.
		base.Kind = LogVenture
		base.Label = ventureRoomName(ev.Label)
		return base, true

	case game.EventMonarchChanged:
		// #4450. A cleared crown (no new monarch) is a correction, not
		// a moment.
		if ev.Actor == uuid.Nil {
			return LogEvent{}, false
		}
		base.Kind = LogMonarch
		return base, true

	case game.EventHeadChefChanged:
		if ev.Actor == uuid.Nil {
			return LogEvent{}, false
		}
		base.Kind = LogHeadChef
		return base, true

	case game.EventInitiativeTaken:
		if ev.Actor == uuid.Nil {
			return LogEvent{}, false
		}
		base.Kind = LogInitiative
		base.CardID = uuidStringOrEmpty(ev.Source)
		return base, true

	case game.EventDungeonCompleted:
		base.Kind = LogDungeonCompleted
		base.Label = dungeonName(ev.Label)
		return base, true

	case game.EventCitysBlessing:
		// CR 702.131. The granting object is a public permanent or the
		// resolving spell, so the card reference is safe on the wire.
		base.Kind = LogCitysBlessing
		base.CardID = uuidStringOrEmpty(ev.Source)
		return base, true

	case game.EventEnduringStory:
		// CR 702.195. The storied permanent is public.
		base.Kind = LogEnduringStory
		base.CardID = uuidStringOrEmpty(ev.Source)
		return base, true

	case game.EventSpeedChanged:
		// CR 702.179, ADR 0138. Not tied to a card: the state-based
		// action and the inherent trigger have no source.
		base.Kind = LogSpeed
		base.Amount = ev.Amount
		return base, true

	case game.EventStorm:
		// CR 702.40a, #1238. The count is the card, and nothing else
		// says it: a spell copy emits no event (CR 707.10 — it is
		// created, not cast) and the trigger's LogResolve names the
		// ability but not the number, so N copies would otherwise
		// arrive unexplained.
		// Entered even at zero — "storm count 0" is the turn's first
		// spell, and a reader counting copies wants to see that the
		// trigger resolved and found nothing to copy rather than
		// wonder whether it fired.
		base.Kind = LogStorm
		base.CardID = uuidStringOrEmpty(ev.CardID)
		base.Amount = ev.Amount
		return base, true

	case game.EventExtraTurnAdded:
		base.Kind = LogExtraTurn
		base.CardID = uuidStringOrEmpty(ev.Source)
		return base, true

	case game.EventExtraTurnSkipped:
		base.Kind = LogExtraTurnSkipped
		base.CardID = uuidStringOrEmpty(ev.Source)
		return base, true

	case game.EventTurnSkipAdded:
		// ADR 0188 Decision 1. Amount is how many turns the debt adds.
		base.Kind = LogTurnSkip
		base.CardID = uuidStringOrEmpty(ev.Source)
		base.Amount = ev.Amount
		return base, true

	case game.EventTurnSkipped:
		// Label "extra" marks a skipped extra turn; Amount is then its
		// ExtraTurn.Ref, which a reader has no use for, so it is not
		// carried onto the line.
		base.Kind = LogTurnSkipped
		base.CardID = uuidStringOrEmpty(ev.Source)
		base.Label = ev.Label
		return base, true

	case game.EventPlayerControlScheduled, game.EventPlayerControlBegan, game.EventPlayerControlEnded:
		// ADR 0167. Actor controls Target. Not setTarget, for
		// EventPlayerChosen's reason: the controlled player is a seat.
		switch ev.Kind {
		case game.EventPlayerControlScheduled:
			base.Kind = LogPlayerControlScheduled
		case game.EventPlayerControlBegan:
			base.Kind = LogPlayerControlBegan
		default:
			base.Kind = LogPlayerControlEnded
		}
		base.CardID = uuidStringOrEmpty(ev.Source)
		// #3999: "combat" marks a control for one combat phase.
		base.Label = ev.Label
		if seat := seatOf(ev.Target); seat != NoSeat {
			base.TargetSeat = &seat
		}
		return base, true

	case game.EventTurnEnded:
		base.Kind = LogTurnEnded
		base.CardID = uuidStringOrEmpty(ev.Source)
		return base, true

	case game.EventMatchGame:
		base.Kind = LogMatchGame
		if seat := seatOf(ev.Target); seat != NoSeat {
			base.TargetSeat = &seat
		}
		base.Label = ev.Label
		base.Amount = ev.Amount
		return base, true

	case game.EventGameRestarted:
		base.Kind = LogGameRestarted
		base.CardID = uuidStringOrEmpty(ev.Source)
		base.Label = ev.Label
		base.Amount = ev.Amount
		return base, true

	case game.EventPhasesAdded:
		base.Kind = LogExtraPhase
		base.CardID = uuidStringOrEmpty(ev.Source)
		base.Amount = ev.Amount
		if ev.Step != "" {
			base.Label = "step:" + string(ev.Step)
		} else {
			base.Label = ev.Label
		}
		return base, true

	default:
		return LogEvent{}, false
	}
}

// counterKindIsNarrated is the RULE #1021 asked for before
// EventCounterPlaced could have an arm: WHICH counter changes are
// worth a line.
//
// Every kind is narrated except the two whose changes the log already
// tells somewhere else. That direction — an allowlist of silences
// rather than of lines — is deliberate: a homebrew or a newly printed
// counter kind is a thing a player would announce ("it has two stun
// counters now"), and the failure mode of the other direction is the
// one #984 was filed about, a fact nothing says.
//
//   - loyalty (CR 606.5): it moves on every activation and on every
//     point of damage a planeswalker takes, and BOTH of those are
//     already lines — the resolve of the ability, the LogDamage entry
//     — while the walker's CardView carries the total. A Commander
//     turn would otherwise spend a dozen log lines counting loyalty.
//   - lore (CR 714.2b): the LogSagaChapter line below says the same
//     advance, in the words the card prints. One fact, one line — the
//     rule the sacrifice pair follows.
//
// A lore counter that crosses NO chapter (a Saga past its final
// chapter gaining another) is therefore silent in both places, which
// is the right answer: nothing happened that a chapter ability or a
// reader cares about.
func counterKindIsNarrated(kind string) bool {
	switch kind {
	case game.CounterLoyalty, game.CounterLore:
		return false
	}
	return true
}

// revealEntry projects one EventRevealCards. The caller collapses a
// run sharing a RevealSeq into the first entry.
//
// No card_id, for anyone, whatever zone the card was revealed from.
// A reveal is almost always out of a hand or a library, and the build-
// time rule at the top of this file applies unchanged: the instance
// ID of a card in a hidden zone is a handle that outlives the moment
// (Dark Confidant's card goes to hand, Fact or Fiction's go to hand
// and graveyard, a tutor's goes back to be shuffled). The per-viewer
// knower filter cannot stand in for that rule, because a reveal makes
// every seat a knower. The reveal frame reached the same answer; see
// reveal_frame.go.
//
// A reveal the whole table saw is logged with the printed names,
// resolved from revealIDs and never gated on knowers, for the reason
// publicRevealsOf gives: the table saw the cards, and a later shuffle
// clearing KnownBy must not blank the history.
//
// A reveal with a player Target is one only that player saw ("reveal
// it to target opponent", the #170 "Show to <player>" verb). It is
// logged for everyone, with TargetSeat set and no identity at all, so
// the line never says more than the viewer saw. The engine has no
// producer for it yet; the log fails closed ahead of it.
func revealEntry(base LogEvent, ev game.Event, seatOf func(uuid.UUID) int) LogEvent {
	base.Kind = LogReveal
	base.Amount = 1
	base.OldZone = string(ev.OldZone)
	base.revealSeq = ev.RevealSeq
	base.revealTo = string(ev.RevealTo)
	if ev.Target != uuid.Nil {
		if seat := seatOf(ev.Target); seat != NoSeat {
			base.TargetSeat = &seat
		}
		return base
	}
	if ev.CardID != uuid.Nil {
		base.revealIDs = []string{ev.CardID.String()}
	}
	return base
}

// resolveLogNames fills the unexported name / knower fields on every
// entry from the already-built view. The view is the single source of
// truth for both — resolving names from anywhere else would be a
// second visibility model to keep in sync with FilterViewFor's.
//
// A card the view cannot account for, and whose name no event captured,
// resolves to no name, and renders as "a card". Fail closed.
func resolveLogNames(entries []LogEvent, v *GameView) {
	if v == nil {
		return
	}
	wanted := make(map[string]bool, len(entries))
	for i := range entries {
		addLogWanted(wanted, &entries[i])
	}
	r := newLogNameResolver(v, wanted)
	for i := range entries {
		r.resolve(&entries[i])
	}
}

// addLogWanted adds the IDs an entry names to the set the resolver
// indexes.
func addLogWanted(wanted map[string]bool, e *LogEvent) {
	if e.CardID != "" {
		wanted[e.CardID] = true
	}
	if e.Target != "" {
		wanted[e.Target] = true
	}
	if e.Source != "" {
		wanted[e.Source] = true
	}
	for i, id := range e.revealIDs {
		if i >= logRevealNamesMax {
			break
		}
		wanted[id] = true
	}
}

// logNameResolver is resolveLogNames' lookup over one view: the seats'
// names, and the view's cards that some entry names.
type logNameResolver struct {
	v *GameView
	// turnSeats are the seats that take each seat's turns, in seat order,
	// under shared team turns (CR 805.4a); nil at any other table.
	turnSeats [][]int
	seatNames []string
	cards     map[string]*CardView
}

func newLogNameResolver(v *GameView, wanted map[string]bool) logNameResolver {
	seatNames := make([]string, len(v.Seats))
	for i, s := range v.Seats {
		seatNames[i] = s.Name
	}
	// Pointers into the view's own zones, not copies: a CardView is
	// large, and the lookups below ran once or twice per entry per
	// frame (#3131). Nothing here writes through them.
	cards := make(map[string]*CardView, len(wanted))
	if len(wanted) > 0 {
		indexCardPtrsInto(cards, wanted, v.Battlefield, v.Stack, v.Exile)
		for _, s := range v.Seats {
			indexCardPtrsInto(cards, wanted, s.Hand, s.Library, s.Graveyard, s.Command)
			// ADR 0172: a companion still outside the game is in no
			// zone, and its reveal line names it.
			if c := s.Companion; c != nil && wanted[c.InstanceID] {
				cards[c.InstanceID] = c
			}
		}
	}
	return logNameResolver{v: v, turnSeats: turnSeatsOf(v), seatNames: seatNames, cards: cards}
}

// turnSeatsOf is logNameResolver.turnSeats: every seat's team, at a table
// whose teams share their turns (GameView.teams is set only there).
func turnSeatsOf(v *GameView) [][]int {
	if len(v.Teams) == 0 {
		return nil
	}
	byTeam := map[int][]int{}
	for i, s := range v.Seats {
		if s.Team != 0 {
			byTeam[s.Team] = append(byTeam[s.Team], i)
		}
	}
	out := make([][]int, len(v.Seats))
	for i, s := range v.Seats {
		out[i] = byTeam[s.Team]
	}
	return out
}

func (r *logNameResolver) nameOfSeat(i int) string {
	if i < 0 || i >= len(r.seatNames) {
		return ""
	}
	return r.seatNames[i]
}

// resolve fills one entry's resolved fields: the ones sameLogResolution
// compares. A field added here must be added there, or a reused log
// keeps the old value (TestLogResolutionFieldsAreAllCompared).
func (r *logNameResolver) resolve(e *LogEvent) {
	e.actorName = r.nameOfSeat(e.Seat)
	if e.TargetSeat != nil {
		e.targetSeatName = r.nameOfSeat(*e.TargetSeat)
	}
	// #9322: a step of a team's shared turn belongs to both teammates.
	if e.Kind == LogStep && e.Seat >= 0 && e.Seat < len(r.turnSeats) {
		e.Seats = r.turnSeats[e.Seat]
	}
	if len(e.Seats) > 0 {
		e.seatNames = make([]string, len(e.Seats))
		for j, s := range e.Seats {
			e.seatNames[j] = r.nameOfSeat(s)
		}
	}
	if c, ok := r.cards[e.CardID]; ok {
		e.cardName = logNameAtEvent(c, e.cardThen)
		e.cardKnowers = c.knowers
		e.cardFound = true
	} else if e.cardHint != "" {
		e.cardName, e.cardKnowers = nameOr(e.cardThen, e.cardHint), allSeatKnowers(r.v)
	}
	if c, ok := r.cards[e.Target]; ok {
		e.targetName = logNameAtEvent(c, e.targetThen)
		e.targetKnowers = c.knowers
	} else if e.targetHint != "" {
		e.targetName, e.targetKnowers = nameOr(e.targetThen, e.targetHint), allSeatKnowers(r.v)
	}
	// #4395: only the knower set of the source; it is never named in text.
	// A permanent sacrificed for its own ability is its own source
	// (#4427), and is known exactly as its card is, a token that has
	// since ceased to exist included.
	if c, ok := r.cards[e.Source]; ok {
		e.sourceKnowers = c.knowers
	} else if e.Source != "" && e.Source == e.CardID {
		e.sourceKnowers = e.cardKnowers
	}
	// Revealed cards are looked up in every zone, hands and
	// libraries included, without a knower check: see
	// revealEntry. A card that has since left every tracked zone
	// renders as "a card", unless it left with its owner (revealHints).
	if len(e.revealIDs) > 0 {
		e.revealNames = make([]string, 0, min(len(e.revealIDs), logRevealNamesMax))
		for j, id := range e.revealIDs {
			if j >= logRevealNamesMax {
				break
			}
			name := e.revealHints[id]
			if c, ok := r.cards[id]; ok {
				name = revealedNameOf(c)
			}
			e.revealNames = append(e.revealNames, name)
		}
		e.revealIDs = nil
	}
}

// logStillResolves reports whether `finished`, the log finishLog made
// from the ring's current entries against an earlier view, is exactly
// what it would make of them against v (#3823). The entries are the
// same (the caller checked the ring's version), and an entry's text is
// a function of the entry and its resolved fields, so the log is the
// same when every entry resolves the same in v: the same seat names,
// the same card names and the same knower sets. A knower set compares
// by content, never by identity, so a card revealed to one more seat,
// or put back where nobody knows it, refinishes the log.
func logStillResolves(ring *logRing, finished []LogEvent, v *GameView) bool {
	if v == nil || ring == nil || len(finished) == 0 || len(finished) != ring.n {
		return false
	}
	wanted := make(map[string]bool)
	for i := 0; i < ring.n; i++ {
		addLogWanted(wanted, ring.at(i))
	}
	r := newLogNameResolver(v, wanted)
	for i := 0; i < ring.n; i++ {
		e := *ring.at(i)
		r.resolve(&e)
		if !sameLogResolution(&e, &finished[i]) {
			return false
		}
	}
	return true
}

// sameLogResolution compares the fields logNameResolver.resolve fills.
func sameLogResolution(a, b *LogEvent) bool {
	return a.actorName == b.actorName &&
		a.targetSeatName == b.targetSeatName &&
		slices.Equal(a.Seats, b.Seats) &&
		slices.Equal(a.seatNames, b.seatNames) &&
		a.cardName == b.cardName &&
		a.cardFound == b.cardFound &&
		sameKnowers(a.cardKnowers, b.cardKnowers) &&
		a.targetName == b.targetName &&
		sameKnowers(a.targetKnowers, b.targetKnowers) &&
		sameKnowers(a.sourceKnowers, b.sourceKnowers) &&
		slices.Equal(a.revealNames, b.revealNames) &&
		slices.Equal(a.revealIDs, b.revealIDs)
}

// sameKnowers compares two knower sets by content. Nil and empty are
// different sets: nil is "no knower set" (a public card).
func sameKnowers(a, b map[string]bool) bool {
	if (a == nil) != (b == nil) || len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

// allSeatKnowers is the knower set of a captured public name: every
// seat. The capture only ever names an object all seats knew, so
// redactLogForViewer keeps the name for every seated viewer, exactly as
// it would have for the token while it was on the board.
func allSeatKnowers(v *GameView) map[string]bool {
	k := make(map[string]bool, len(v.Seats))
	for _, s := range v.Seats {
		k[s.ID] = true
	}
	return k
}

// seatIndexer returns a player-UUID → seat-index lookup over the
// view's seats, answering NoSeat for uuid.Nil and for anything not
// seated. g.Seats is a handful of entries, so a linear scan is
// cheaper than a map.
func seatIndexer(v *GameView) func(uuid.UUID) int {
	return seatIndexerOf(seatIDsOf(v))
}

// seatIDsOf parses the view's seat IDs, in seat order.
//
// Parsed once, compared as UUIDs (#1261). The fold asks the indexer
// about every event it projects, and formatting the event's actor as a
// string to compare it was ~8% of a bot table's CPU. PlayerView.ID is
// always a UUID's canonical String(), so the parsed comparison answers
// exactly what the string one did; a seat ID that somehow did not
// parse stays uuid.Nil, which nothing can match because of the early
// return in seatIndexerOf.
func seatIDsOf(v *GameView) []uuid.UUID {
	if v == nil {
		return nil
	}
	ids := make([]uuid.UUID, len(v.Seats))
	for i, s := range v.Seats {
		if parsed, err := uuid.Parse(s.ID); err == nil {
			ids[i] = parsed
		}
	}
	return ids
}

// seatIndexerOf is seatIndexer over already-parsed seat IDs.
func seatIndexerOf(ids []uuid.UUID) func(uuid.UUID) int {
	return func(id uuid.UUID) int {
		if id == uuid.Nil {
			return NoSeat
		}
		for i, seatID := range ids {
			if seatID == id {
				return i
			}
		}
		return NoSeat
	}
}

// amountNamesTheCard reports whether this entry's Amount is a
// CHARACTERISTIC of the card it names rather than a public quantity.
//
// Damage, life and a draw count are public whoever the card is; a
// counter total, a Saga's chapter and a Class's level are all read off
// the permanent, and redactCardForViewer strips every one of them from
// a viewer who may not identify it (`counters` directly, the rest with
// the type line and the abilities). So on a redacted entry they travel
// with the name — see redactLogForViewer.
func (e LogEvent) amountNamesTheCard() bool {
	switch e.Kind {
	case LogCounters, LogSagaChapter, LogClassLevel:
		return true
	}
	return false
}

// renderEliminatedText is a LogEliminated line's sentence: who left
// and why (ADR 0057 Decision 7). An entry with no cause predates the
// field and keeps its old wording.
func renderEliminatedText(e LogEvent, actor, cardName string) string {
	if e.Cause == string(game.LossConcede) || (e.Cause == "" && e.Amount == 1) {
		return fmt.Sprintf("%s conceded", actor)
	}
	if e.Cause == string(game.LeftInADraw) {
		return fmt.Sprintf("%s left the game in a draw (%s)", actor, nameOr(cardName, "an effect"))
	}
	if e.Cause == string(game.LossTeam) {
		return fmt.Sprintf("%s lost the game with their team", actor)
	}
	why := ""
	switch game.LossCause(e.Cause) {
	case game.LossLife:
		// #10167: the life they ended on, when the entry recorded it.
		if e.FinalLife != nil {
			return fmt.Sprintf("%s lost the game at %s life", actor, signedLife(*e.FinalLife))
		}
		why = "0 or less life"
	case game.LossEmptyDraw:
		why = "drew from an empty library"
	case game.LossPoison:
		// #9351: Amount is the count that applied when it was not ten.
		why = fmt.Sprintf("%d poison counters", cmp.Or(e.Amount, game.PoisonLethal))
	case game.LossCommanderDamage:
		why = "commander damage"
	case game.LossEffect:
		why = nameOr(cardName, "an effect")
	default:
		return fmt.Sprintf("%s was eliminated", actor)
	}
	return fmt.Sprintf("%s lost the game (%s)", actor, why)
}

// setTarget routes an event's Target onto the right field: a seated
// player becomes TargetSeat, anything else is treated as a card.
func (e *LogEvent) setTarget(id uuid.UUID, seatOf func(uuid.UUID) int) {
	if id == uuid.Nil {
		return
	}
	if seat := seatOf(id); seat != NoSeat {
		e.TargetSeat = &seat
		return
	}
	e.Target = id.String()
}

// indexCardPtrsInto is indexCardsInto without the copies: it records a
// pointer to each wanted card in the view's own zone slice.
func indexCardPtrsInto(dst map[string]*CardView, wanted map[string]bool, zones ...ZoneView) {
	for _, z := range zones {
		for i := range z.Cards {
			c := &z.Cards[i]
			if wanted[c.InstanceID] {
				dst[c.InstanceID] = c
			}
		}
	}
}

// indexCardsInto adds every card of the given zones whose ID is in
// `wanted` to `dst`.
func indexCardsInto(dst map[string]CardView, wanted map[string]bool, zones ...ZoneView) {
	for _, z := range zones {
		for _, c := range z.Cards {
			if wanted[c.InstanceID] {
				dst[c.InstanceID] = c
			}
		}
	}
}

// redactLogForViewer projects the public log through the viewer's
// knower predicate — the SAME closure FilterViewFor runs over every
// CardView — and re-renders the text of any entry whose card identity
// the viewer may not see.
//
// knowers are cleared on the output, exactly as redactCardForViewer
// clears them, so a second pass over an already-filtered log redacts
// rather than re-revealing.
func redactLogForViewer(src []LogEvent, isKnower func(CardView) bool) []LogEvent {
	if len(src) == 0 {
		return nil
	}
	out := make([]LogEvent, len(src))
	for i, e := range src {
		cardName, targetName := e.cardName, e.targetName
		abilityHidden, counterHidden := false, false
		if e.CardID != "" && !isKnower(CardView{knowers: e.cardKnowers}) {
			cardName = ""
			abilityHidden = e.ability
			counterHidden = e.Kind == LogCounter
		}
		if e.Target != "" && !isKnower(CardView{knowers: e.targetKnowers}) {
			targetName = ""
		}
		// #4395: a source the viewer may not identify is dropped, as the
		// card it is would be. The batch is a number and stays.
		if e.Source != "" && !isKnower(CardView{knowers: e.sourceKnowers}) {
			e.Source = ""
		}
		e.cardKnowers, e.targetKnowers, e.sourceKnowers = nil, nil, nil
		if cardName != e.cardName || targetName != e.targetName {
			e.cardName, e.targetName = cardName, targetName
			// The chosen value goes with the name it identifies. The
			// guard is on the DROP (the name was there and is not any
			// more), not on "no name": a card the view can no longer
			// account for was never redacted, and "P1 chose green for
			// a card" is the honest line for it.
			if cardName == "" {
				e.Choice = ""
				// #1021: and so does the printed label, for the same
				// reason — "Foretell {2}" prices the card the line no
				// longer names, which is the leak redactCardForViewer
				// clears alternative_costs to close. A counter line's
				// label names the ability that was countered, not this
				// card, so it stays.
				if e.Kind != LogCounter {
					e.Label = ""
				}
				if e.amountNamesTheCard() {
					// And the number with it: redactCardForViewer
					// strips CardView.counters from a non-knower, so a
					// count under a line that says "a card" would hand
					// back exactly what the card filter took away. The
					// change (#4442) goes too: it is half the count.
					e.Amount = 0
					e.Delta = 0
				}
			}
			e.Text = renderLogText(e, cardName, targetName)
		}
		// #1257: an ABILITY entry is redacted off the source's knower
		// set directly, not off a dropped name. The name-drop test
		// above cannot see the case that matters most: a face-down
		// permanent's name is "" on every view (CR 708.2 — the 2/2 has
		// no name), so nothing drops, while the label ("Secret Sphinx —
		// draw a card") names the card outright. And the ID goes with
		// the label, because a source in a hidden zone (a hand, a
		// library) has an instance ID the zone filter never hands a
		// non-knower. A source the view cannot account for at all is a
		// token or a copy that has ceased to exist — public objects —
		// and keeps its line.
		if abilityHidden && e.cardFound {
			e.Label, e.CardID, e.cardName = "", "", ""
			e.Text = renderLogText(e, "", e.targetName)
		}
		// #7596: and so does the ID of a counter's source, which can sit
		// in a hand or a library by now. The rest of the line is about
		// the countered item and stays.
		if counterHidden && e.cardFound {
			e.CardID, e.cardName = "", ""
			e.Text = renderLogText(e, "", e.targetName)
		}
		out[i] = e
	}
	return out
}

// --- rendering ---

// abilityName is how a line names a triggered or activated ability
// (#1257): its stack label — what the stack overlay printed for the
// same item — prefixed with the source's name when the label does not
// already start with it. Trigger labels mostly do ("Grapeshot —
// storm"); activation labels mostly do not ("Sacrifice a creature:
// scry 1"), and those were the anonymous ones.
//
// A redacted entry has lost both halves together and says only that
// an ability resolved, which the stack view already showed the whole
// table.
//
// A label that starts with the name's short form also names the card
// (ADR 0119 §5): "Tatyova — gain 1 life and draw a card" is Tatyova,
// Benthic Druid's, and "Tatyova, Benthic Druid — Tatyova — …" says it
// twice.
func abilityName(label, cardName string) string {
	switch {
	case label == "" && cardName == "":
		return "an ability"
	case label == "":
		return cardName + "'s ability"
	case cardName == "" || strings.HasPrefix(label, cardName) || strings.HasPrefix(label, shortCardName(cardName)+" "):
		return label
	}
	return cardName + " — " + label
}

// abilityNameFor is abilityName and, for a trigger a team's step made
// once for each of its players, which player this one is for (#9448).
func abilityNameFor(e *LogEvent, cardName string) string {
	name := abilityName(e.Label, cardName)
	if e.TargetSeat != nil && e.targetSeatName != "" {
		name += " (for " + e.targetSeatName + ")"
	}
	return name
}

// shortCardName is a legendary name's short form, the part before its
// first comma ("Tatyova" of "Tatyova, Benthic Druid"), or the whole
// name when it has no comma.
func shortCardName(name string) string {
	if i := strings.Index(name, ", "); i > 0 {
		return name[:i]
	}
	return name
}

// votesRevealedText is a secret vote's reveal (ADR 0180): "Votes
// revealed (Mob Verdict): Alice for Bob, Bob for Carol". A vote nobody
// cast a ballot in says so.
func votesRevealedText(e *LogEvent, card string) string {
	if e.Cause == game.SecretChoiceLabel {
		return choicesRevealedText(e, card)
	}
	if len(e.Votes) == 0 {
		return fmt.Sprintf("Votes revealed (%s): nobody voted", card)
	}
	parts := make([]string, len(e.Votes))
	for i, choice := range e.Votes {
		who := "someone"
		if i < len(e.seatNames) {
			who = nameOr(e.seatNames[i], who)
		}
		parts[i] = who + " for " + choice
	}
	return fmt.Sprintf("Votes revealed (%s): %s", card, strings.Join(parts, ", "))
}

// choicesRevealedText is a secret choice's reveal (#5948): "Choices
// revealed (Call to the Void): Alice chose Grizzly Bears, Bob chose 3".
func choicesRevealedText(e *LogEvent, card string) string {
	if len(e.Votes) == 0 {
		return fmt.Sprintf("Choices revealed (%s): nobody chose", card)
	}
	parts := make([]string, len(e.Votes))
	for i, choice := range e.Votes {
		who := "someone"
		if i < len(e.seatNames) {
			who = nameOr(e.seatNames[i], who)
		}
		parts[i] = who + " chose " + choice
	}
	return fmt.Sprintf("Choices revealed (%s): %s", card, strings.Join(parts, ", "))
}

// renderLogText writes the human-readable line. cardName / targetName
// are passed in rather than read off e so the same function serves
// both the unredacted build and the per-viewer re-render.
//
// An unknown card renders as "a card" — the entry still says that
// SOMETHING moved, which is public, without saying what.
func renderLogText(e LogEvent, cardName, targetName string) string {
	return renderLogTextOf(&e, cardName, targetName)
}

// renderLogTextOf is renderLogText over a pointer: finishLog renders every
// entry of the ring on every frame, and a LogEvent is large enough that
// copying it per entry showed up in the profile (#3131). Nothing here
// writes through e.
func renderLogTextOf(e *LogEvent, cardName, targetName string) string {
	card := nameOr(cardName, "a card")
	actor := nameOr(e.actorName, "someone")
	// A target is either a seated player or a card; exactly one of the
	// two fields is set, and the player half is never redacted.
	target := nameOr(targetName, "a card")
	if e.TargetSeat != nil {
		target = nameOr(e.targetSeatName, "a player")
	}

	switch e.Kind {
	case LogRoll, LogFlip:
		return renderRandomLogText(*e, actor, card)
	case LogOpeningRoll, LogStartingPlayer:
		return renderOpeningRollLogText(*e, actor, target)
	case LogTableRoll:
		return renderTableRollLogText(*e, actor)
	case LogStep:
		// #9322: under shared team turns the turn is both teammates' (CR
		// 805.4a), named as the board's turn line names them.
		if len(e.seatNames) > 1 {
			actor = strings.Join(e.seatNames, " & ")
		}
		// "Turn" counts turns and the round rides beside it, the same
		// two numbers in the same words as the agent's board header,
		// "TURN 3 (round 2)" (#2790). Printing the round as "Turn 2"
		// put two different counts under one name in the same prompt.
		if e.Round == 0 || e.Turn == 0 {
			// Backward-compatible rendering for persisted pre-ADR-0059
			// EventStepBegan entries, which carry only Amount.
			return "Turn " + strconv.Itoa(e.Turn) + " — " + actor + " · " + prettyStep(e.Step)
		}
		return "Turn " + strconv.Itoa(e.Turn) + " (round " + strconv.Itoa(e.Round) + ") — " + actor + " · " + prettyStep(e.Step)
	case LogCast:
		// ADR 0118 owner decision 4: an unpaid cast says so, in these
		// words, after the zone. #3855: a cast declared free is the
		// unpaid one now, and a payment made outside the pool names
		// its mana.
		unpaid := paperPaidSuffix(*e)
		if e.OldZone != "" {
			return fmt.Sprintf("%s cast %s from %s%s", actor, card, prettyZone(e.OldZone), unpaid)
		}
		return fmt.Sprintf("%s cast %s%s", actor, card, unpaid)
	case LogResolve:
		if e.ability {
			return fmt.Sprintf("%s resolved", abilityNameFor(e, cardName))
		}
		return fmt.Sprintf("%s resolved", card)
	case LogFizzle:
		if e.Call == game.FizzleCallCondition {
			name := card
			if e.ability {
				name = abilityNameFor(e, cardName)
			}
			return fmt.Sprintf("%s did nothing: its condition no longer held (CR 603.4)", name)
		}
		if e.ability {
			return fmt.Sprintf("%s was countered by game rules (no legal targets)", abilityNameFor(e, cardName))
		}
		return fmt.Sprintf("%s was countered by game rules (no legal targets)", card)
	case LogCounter:
		if e.Target == "" && e.Label != "" {
			// #1211: a countered ABILITY, named by its label — it has
			// no card of its own for targetName to resolve.
			return fmt.Sprintf("%s countered %s", card, e.Label)
		}
		if where := counteredDestinationText(e.NewZone); where != "" {
			return fmt.Sprintf("%s countered %s; it %s", card, target, where)
		}
		return fmt.Sprintf("%s countered %s", card, target)
	case LogZone:
		return renderZoneText(*e, card)
	case LogSacrifice:
		return fmt.Sprintf("%s sacrificed %s", actor, card)
	case LogExert:
		return fmt.Sprintf("%s exerted %s", actor, card)
	case LogEnlist:
		return fmt.Sprintf("%s enlisted %s", card, target)
	case LogAttackTax:
		// The price rides Label, which is redacted with the card's
		// name; a line that lost it still says a tax was paid.
		if e.Label == "" {
			return fmt.Sprintf("%s paid to attack %s (%s)", actor, target, card)
		}
		return fmt.Sprintf("%s paid %s to attack %s (%s)", actor, e.Label, target, card)
	case LogDraw:
		if e.Amount == 1 {
			return fmt.Sprintf("%s drew a card", actor)
		}
		return fmt.Sprintf("%s drew %d cards", actor, e.Amount)
	case LogMill:
		return renderMillText(*e, actor)
	case LogDiscard:
		return renderDiscardText(*e, actor, card)
	case LogSearch:
		return renderSearchText(*e, actor)
	case LogLife:
		if e.Amount > 0 {
			return fmt.Sprintf("%s gained %d life", actor, e.Amount)
		}
		return fmt.Sprintf("%s lost %d life", actor, -e.Amount)
	case LogDamage:
		kind := "damage"
		if e.Combat {
			kind = "combat damage"
		}
		return fmt.Sprintf("%s dealt %d %s to %s%s", card, e.Amount, kind, target, combatStepSuffix(e.CombatStep))
	case LogAttack:
		return fmt.Sprintf("%s attacks %s", card, target)
	case LogBlock:
		return fmt.Sprintf("%s blocks %s", card, target)
	case LogNoBlocks:
		return fmt.Sprintf("%s declares no blockers", actor)
	case LogToken:
		return fmt.Sprintf("%s created %s", actor, card)
	case LogAttach:
		// #4444: the verb the rules give each (CR 301.5a, 303.4b,
		// 301.6). `target` is the host card, or the seat for a Curse.
		switch e.Label {
		case "Equipment":
			return fmt.Sprintf("%s equips %s", card, target)
		case "Aura":
			return fmt.Sprintf("%s enchants %s", card, target)
		case "Fortification":
			return fmt.Sprintf("%s fortifies %s", card, target)
		}
		return fmt.Sprintf("%s is attached to %s", card, target)
	case LogEliminated:
		return renderEliminatedText(*e, actor, cardName)
	case LogGameOver:
		switch e.Cause {
		case game.OutcomeCauseAllLost:
			return "The game is a draw"
		case game.OutcomeCauseMandatoryLoop:
			if cardName != "" {
				return fmt.Sprintf("The game is a draw: %s's loop repeats with no way to stop (CR 732.4)", cardName)
			}
			return "The game is a draw: a loop repeats with no way to stop (CR 732.4)"
		case game.OutcomeCauseDrawEffect:
			// #6198, CR 104.4c: an effect stated that the game is a draw.
			if cardName != "" {
				return fmt.Sprintf("The game is a draw (%s)", cardName)
			}
			return "The game is a draw"
		case game.OutcomeCauseEffect:
			// S8-16: several players won at once.
			if len(e.seatNames) > 1 {
				who := naturalList(e.seatNames)
				if cardName != "" {
					return fmt.Sprintf("%s won the game (%s)", who, cardName)
				}
				return fmt.Sprintf("%s won the game", who)
			}
			if cardName != "" {
				return fmt.Sprintf("%s won the game (%s)", actor, cardName)
			}
			return fmt.Sprintf("%s won the game", actor)
		case game.OutcomeCauseMatchConceded:
			// #9378: no game was in play. A log from before the entry
			// named the conceder has no target.
			if e.TargetSeat != nil {
				return fmt.Sprintf("%s won the match: %s conceded it", actor, target)
			}
			return fmt.Sprintf("%s won the match: their opponent conceded it", actor)
		}
		if e.Cause == game.OutcomeCauseStarEnemiesOut {
			// ADR 0252 §3: both of the winner's enemies have left.
			if len(e.seatNames) > 1 {
				return fmt.Sprintf("%s won the game: both of their enemies are out", naturalList(e.seatNames))
			}
			return fmt.Sprintf("%s won the game: both of their enemies are out", actor)
		}
		// #9351: the last team standing wins together (CR 104.2c).
		if len(e.seatNames) > 1 {
			return fmt.Sprintf("%s won the game: last team standing", naturalList(e.seatNames))
		}
		return fmt.Sprintf("%s won the game: last player standing", actor)
	case LogWinPrevented:
		return fmt.Sprintf("%s would have won the game (%s), but can't (%s)",
			actor, nameOr(cardName, "an effect"), nameOr(targetName, "an effect"))
	case LogReveal:
		return renderRevealText(*e, actor)
	case LogChooseColor:
		color := game.ColorName(e.Choice)
		if len(e.Choice) > 1 {
			// #6146: "the color or colors of your choice" logs its set
			// ("WU" → "white and blue").
			color = game.ColorSetName(e.Choice)
		}
		return fmt.Sprintf("%s chose %s for %s", actor, nameOr(color, "a color"), card)
	case LogChooseType:
		return fmt.Sprintf("%s chose %s for %s", actor, nameOr(e.Choice, "a creature type"), card)
	case LogChooseName:
		return fmt.Sprintf("%s named %s for %s", actor, nameOr(e.Choice, "a card"), card)
	case LogChooseOption:
		return fmt.Sprintf("%s chose %s for %s", actor, nameOr(e.Choice, "an option"), card)
	case LogStickerPlaced:
		return renderStickerPlacedText(*e, actor, card)
	case LogChoosePlayer:
		// `target` is already the seat name here (or "a player"): a
		// chosen player never rides Target, so the card branch above
		// cannot have claimed it.
		if e.TargetSeat == nil {
			return fmt.Sprintf("%s chose a player for %s", actor, card)
		}
		return fmt.Sprintf("%s chose %s for %s", actor, target, card)
	case LogChooseController:
		// ADR 0102. `target` is the seat name (or "a player").
		if e.TargetSeat == nil {
			return fmt.Sprintf("%s chose a player to control %s", actor, card)
		}
		return fmt.Sprintf("%s chose %s to control %s", actor, target, card)
	case LogChooseCards:
		// #1214. `card` is the one card chosen (or "a card" for a
		// viewer who may not identify it), `target` the card that
		// asked. A count other than one names no card at all, so the
		// line says how many rather than guessing which.
		switch {
		case e.Amount == 0:
			return fmt.Sprintf("%s chose nothing for %s", actor, target)
		case e.Amount == 1 && e.CardID != "":
			return fmt.Sprintf("%s chose %s for %s", actor, card, target)
		case e.Amount == 1:
			return fmt.Sprintf("%s chose a card for %s", actor, target)
		default:
			return fmt.Sprintf("%s chose %d cards for %s", actor, e.Amount, target)
		}
	case LogClash:
		// #5424. `target` is the seat name (or "a player"). The revealed
		// card is not named: the `reveal` line before this one did.
		switch e.Cause {
		case game.ClashPutOnBottom:
			return fmt.Sprintf("%s clashed with %s and put the revealed card on the bottom of their library (%s)", actor, target, card)
		case game.ClashKeptOnTop:
			return fmt.Sprintf("%s clashed with %s and left the revealed card on top of their library (%s)", actor, target, card)
		default:
			return fmt.Sprintf("%s clashed with %s and had no card to reveal (%s)", actor, target, card)
		}
	case LogClashWon:
		return fmt.Sprintf("%s won the clash with %s (%s)", actor, target, card)
	case LogVote:
		if e.Cause == LogVoteCauseAgreement {
			if e.Choice == game.AgreeLabel {
				return fmt.Sprintf("%s agreed (%s)", actor, card)
			}
			return fmt.Sprintf("%s declined (%s)", actor, card)
		}
		return fmt.Sprintf("%s voted for %s (%s)", actor, nameOr(e.Choice, "an option"), card)
	case LogVoteSecret:
		if e.Cause == game.SecretChoiceLabel {
			return fmt.Sprintf("%s chose in secret (%s)", actor, card)
		}
		return fmt.Sprintf("%s cast a secret vote (%s)", actor, card)
	case LogVotesRevealed:
		return votesRevealedText(e, card)
	case LogAnyPlayerPaid, LogAnyPlayerDeclined:
		return anyPlayerAnswerText(e.Kind == LogAnyPlayerPaid, actor, e.Label, card)
	case LogRingTempted:
		// ADR 0114 §9 and owner decision 2: "The Ring tempts Alice (2)
		// — Alice chooses Nazgûl as their Ring-bearer". The engine
		// does not know a player's pronoun, so it is "their".
		head := fmt.Sprintf("The Ring tempts %s (%d)", actor, e.Amount)
		switch {
		case e.CardID == "":
			return fmt.Sprintf("%s — %s controls no creature", head, actor)
		case e.Cause == game.RingTemptedForced:
			return fmt.Sprintf("%s — %s's only creature, %s, becomes their Ring-bearer", head, actor, card)
		default:
			return fmt.Sprintf("%s — %s chooses %s as their Ring-bearer", head, actor, card)
		}
	case LogControl:
		// `target` is the seat that lost control, for the same reason.
		if e.TargetSeat == nil {
			return fmt.Sprintf("%s gained control of %s", actor, card)
		}
		return fmt.Sprintf("%s gained control of %s from %s", actor, card, target)
	case LogSpecialAction:
		// An empty label is a redacted one (see redactLogForViewer) or
		// a special action a card declared without printing a name for;
		// the line still says a special action happened, which is what
		// the zone move on its own cannot.
		if e.Label == "" {
			return fmt.Sprintf("%s took a special action on %s", actor, card)
		}
		if e.CardID == "" {
			// ADR 0216 §4: the planar die is taken on no card.
			return fmt.Sprintf("%s used %s", actor, e.Label)
		}
		return fmt.Sprintf("%s used %s on %s", actor, e.Label, card)
	case LogPlaneswalk:
		plane := nameOr(e.Label, "a plane")
		if e.Choice == "from" {
			return fmt.Sprintf("%s planeswalked away from %s", actor, plane)
		}
		return fmt.Sprintf("%s planeswalked to %s", actor, plane)
	case LogPlanarReveal:
		return fmt.Sprintf("%s revealed %s from the planar deck", actor, nameOr(e.Label, "a planar card"))
	case LogEncounter:
		return fmt.Sprintf("%s encountered %s", actor, nameOr(e.Label, "a phenomenon"))
	case LogSetInMotion:
		return fmt.Sprintf("%s set %s in motion", actor, nameOr(e.Label, "a scheme"))
	case LogAbandonScheme:
		return fmt.Sprintf("%s abandoned %s", actor, nameOr(e.Label, "a scheme"))
	case LogSpecialize:
		if e.Label == "" {
			return fmt.Sprintf("%s specialized %s", actor, card)
		}
		return fmt.Sprintf("%s specialized %s into %s", actor, e.Label, card)
	case LogUnspecialize:
		if e.Label == "" {
			return fmt.Sprintf("%s unspecialized", card)
		}
		return fmt.Sprintf("%s unspecialized into %s", e.Label, card)
	case LogChaosEnsues:
		if e.Label == "" {
			return "Chaos ensues"
		}
		return fmt.Sprintf("Chaos ensues (%s)", e.Label)
	case LogCompanionRevealed:
		// The view always holds a revealed companion, outside the game
		// or later in play, so the name comes from the card; the label
		// is the name as it was revealed, for a card the view no longer
		// holds (a seat that left).
		name := cardName
		if name == "" {
			name = nameOr(e.Label, "a card")
		}
		return fmt.Sprintf("%s revealed %s as their companion", actor, name)
	case LogActivateAcross:
		// "Bob activated Alice's Xantcha, Sleeper Agent". `target` is
		// the controller's seat name (or "a player").
		if e.TargetSeat == nil {
			return fmt.Sprintf("%s activated %s", actor, card)
		}
		return fmt.Sprintf("%s activated %s's %s", actor, target, card)
	case LogCycle:
		return fmt.Sprintf("%s cycled %s", actor, card)
	case LogLoop:
		return actor + " " + e.Label
	case LogAutoAnswer:
		return renderAutoAnswerText(*e, actor, cardName, targetName)
	case LogTriggersOrdered:
		return renderTriggersOrderedText(*e, actor)
	case LogTrigger:
		line := fmt.Sprintf("%s's trigger: %s", actor, abilityNameFor(e, cardName))
		if e.Label == "" && cardName == "" {
			// Redacted: the source and the label went together.
			line = fmt.Sprintf("%s's ability triggered", actor)
		}
		if e.Amount > 1 {
			line += fmt.Sprintf(" ×%d", e.Amount)
		}
		return line
	case LogActivate:
		return fmt.Sprintf("%s activated %s%s", actor, abilityName(e.Label, cardName), paperPaidSuffix(*e))
	case LogCounters:
		return renderCountersText(*e, card)
	case LogCountCapped:
		if e.CardID == "" {
			return fmt.Sprintf("%s capped at %d", e.Label, e.Amount)
		}
		return fmt.Sprintf("%s: %s capped at %d", card, e.Label, e.Amount)
	case LogScry, LogSurveil:
		return renderLookText(*e, actor)
	case LogDiscover:
		if e.CardID == "" {
			return fmt.Sprintf("%s discovered %d and found nothing", actor, e.Amount)
		}
		return fmt.Sprintf("%s discovered %d — %s", actor, e.Amount, card)
	case LogManifestDread:
		return fmt.Sprintf("%s manifested dread", actor)
	case LogSagaChapter:
		if e.Amount <= 0 {
			return fmt.Sprintf("%s advanced a chapter", card)
		}
		return fmt.Sprintf("%s reached chapter %d", card, e.Amount)
	case LogClassLevel:
		if e.Amount <= 0 {
			return fmt.Sprintf("%s gained a level", card)
		}
		return fmt.Sprintf("%s became level %d", card, e.Amount)
	case LogDoorUnlocked, LogDoorLocked:
		verb := "unlocked"
		if e.Kind == LogDoorLocked {
			verb = "locked"
		}
		if e.Label == "" {
			return fmt.Sprintf("%s %s a door of %s", actor, verb, card)
		}
		return fmt.Sprintf("%s %s %s (%s)", actor, verb, e.Label, card)
	case LogRoomFullyUnlocked:
		return fmt.Sprintf("%s is fully unlocked", card)
	case LogSettings:
		return renderSettingsText(*e)
	case LogAwaySeat:
		return renderAwaySeatText(*e, actor, target)
	case LogTableVote:
		return fmt.Sprintf("%s's vote ended. %s %s", actor, e.Label, e.Choice)
	case LogIdleClose:
		return renderIdleCloseText(*e)
	case LogSpawn:
		return renderSpawnText(*e, target)
	case LogConjure:
		return renderConjureText(*e, actor)
	case LogTokenCard:
		return renderTokenCardText(*e, actor, target)
	case LogStorm:
		// "Grapeshot — storm count 3". The em dash is the separator
		// every storm-shaped stack label in the catalog already uses,
		// so the log line and the stack overlay read the same way. A
		// viewer who may not identify the card still gets the number:
		// the count is public (it is a fact about the turn's casts,
		// which every seat watched) and only the name is redacted.
		return fmt.Sprintf("%s — storm count %d", card, e.Amount)
	case LogTurnFaceDown:
		// `card` is "a card" for everyone, because the permanent has
		// stopped having a name (see LogTurnFaceDown's comment); it
		// is still resolved through the ordinary path so the line
		// improves on its own if that ever changes. `target` is the
		// object that did it — public, and the half of this line that
		// carries the information.
		if e.Target == "" {
			return fmt.Sprintf("%s was turned face down", card)
		}
		return fmt.Sprintf("%s turned %s face down", target, card)
	case LogTurnFaceUp:
		if e.Target == "" {
			return fmt.Sprintf("%s was turned face up", card)
		}
		return fmt.Sprintf("%s turned %s face up", target, card)
	case LogExtraTurn:
		if e.CardID == "" {
			return fmt.Sprintf("%s will take an extra turn", actor)
		}
		return fmt.Sprintf("%s will take an extra turn (%s)", actor, card)
	case LogExtraTurnSkipped:
		if e.CardID == "" {
			return fmt.Sprintf("%s skips their extra turn", actor)
		}
		return fmt.Sprintf("%s skips their extra turn (%s)", actor, card)
	case LogTurnSkip:
		turns := "turn"
		if e.Amount > 1 {
			turns = fmt.Sprintf("%d turns", e.Amount)
		}
		if e.CardID == "" {
			return fmt.Sprintf("%s will skip their next %s", actor, turns)
		}
		return fmt.Sprintf("%s will skip their next %s (%s)", actor, turns, card)
	case LogTurnSkipped:
		turn := "turn"
		if e.Label == "extra" {
			turn = "extra turn"
		}
		if e.CardID == "" {
			return fmt.Sprintf("%s skips their %s", actor, turn)
		}
		return fmt.Sprintf("%s skips their %s (%s)", actor, turn, card)
	case LogTurnEnded:
		if e.CardID == "" {
			return fmt.Sprintf("%s's turn ends", actor)
		}
		return fmt.Sprintf("%s's turn ends (%s)", actor, card)
	case LogMatchGame:
		// ADR 0222 §3, CR 103.1.
		if e.Label == game.MatchChoseDraw {
			return fmt.Sprintf("Game %d. %s chose to draw, so %s plays first", e.Amount, actor, target)
		}
		return fmt.Sprintf("Game %d. %s chose to play first", e.Amount, actor)
	case LogGameRestarted:
		line := fmt.Sprintf("%s restarted the game and goes first", actor)
		if cardName != "" {
			line = fmt.Sprintf("%s restarted the game (%s) and goes first", actor, cardName)
		}
		switch {
		case e.Amount == 1:
			line += "; 1 exiled card will enter the battlefield under their control"
		case e.Amount > 1:
			line += fmt.Sprintf("; %d exiled cards will enter the battlefield under their control", e.Amount)
		}
		return line
	case LogPlayerControlScheduled, LogPlayerControlBegan, LogPlayerControlEnded:
		// `target` is the controlled player's seat name (or "a
		// player"), as in LogChoosePlayer.
		// `label` "combat" is a control for one combat phase (#3999).
		var line string
		combat := e.Label == string(game.ControlUntilCombat)
		switch {
		case e.Kind == LogPlayerControlScheduled && combat:
			line = fmt.Sprintf("%s will control %s during %s's next combat phase", actor, target, target)
		case e.Kind == LogPlayerControlScheduled:
			line = fmt.Sprintf("%s will control %s during %s's next turn", actor, target, target)
		case e.Kind == LogPlayerControlBegan && combat:
			line = fmt.Sprintf("%s controls %s this combat", actor, target)
		case e.Kind == LogPlayerControlBegan:
			line = fmt.Sprintf("%s controls %s this turn", actor, target)
		default:
			line = fmt.Sprintf("%s no longer controls %s", actor, target)
		}
		if e.CardID == "" {
			return line
		}
		return fmt.Sprintf("%s (%s)", line, card)
	case LogExtraPhase:
		what := describeAddedPhases(e.Label, e.Amount)
		if e.CardID == "" {
			return fmt.Sprintf("%s's turn gets %s", actor, what)
		}
		return fmt.Sprintf("%s's turn gets %s (%s)", actor, what, card)
	case LogPhaseOut:
		return fmt.Sprintf("%s phased out", card)
	case LogPhaseIn:
		return fmt.Sprintf("%s phased in", card)
	case LogDayNight:
		return fmt.Sprintf("It becomes %s", e.Label)
	case LogCitysBlessing:
		return fmt.Sprintf("%s gets the city's blessing", actor)
	case LogEnduringStory:
		return fmt.Sprintf("%s has an enduring story", actor)
	case LogVenture:
		return fmt.Sprintf("%s ventures into %s", actor, e.Label)
	case LogDungeonCompleted:
		return fmt.Sprintf("%s completes %s", actor, e.Label)
	case LogMonarch:
		return fmt.Sprintf("%s becomes the monarch", actor)
	case LogHeadChef:
		return fmt.Sprintf("%s becomes the head chef", actor)
	case LogInitiative:
		return fmt.Sprintf("%s takes the initiative", actor)
	case LogSpeed:
		if e.Amount >= game.MaxSpeed {
			return fmt.Sprintf("%s has max speed", actor)
		}
		return fmt.Sprintf("%s's speed is now %d", actor, e.Amount)
	case LogMutate:
		merged := nameOr(e.Label, "a card")
		if e.Amount == 1 {
			return fmt.Sprintf("%s mutated: %s went under it", card, merged)
		}
		return fmt.Sprintf("%s mutated: %s went on top", card, merged)
	case LogMeld:
		if e.Label == "" {
			return fmt.Sprintf("%s was melded", card)
		}
		return fmt.Sprintf("%s melded into %s", e.Label, card)
	case LogFlipPermanent:
		// The card name is the half it flipped INTO; Label is the one
		// it flipped from, cleared on a redacted entry.
		if e.Label == "" {
			return fmt.Sprintf("%s flipped", card)
		}
		return fmt.Sprintf("%s flipped into %s", e.Label, card)
	case LogTransform:
		// The card name is the face it turned INTO — viewOfCard reads
		// the active face — and Label is the one it turned from. Label
		// is cleared with the name on a redacted entry, so the fallback
		// is the line a viewer who may not identify the card reads.
		// A convert (CR 701.28a, ADR 0152 §2) says so: the cards print
		// "convert", and the action is not called transforming.
		verb := "transformed"
		if e.Converted {
			verb = "converted"
		}
		if e.Label == "" {
			return fmt.Sprintf("%s %s", card, verb)
		}
		return fmt.Sprintf("%s %s into %s", e.Label, verb, card)
	default:
		return card
	}
}

// renderSettingsText words a table-settings change the way the host
// would say it out loud (ADR 0075 §2.3): "Luke (host) set undos to 3
// per turn", "Luke (host) allowed spawning".
//
// The "(host)" is not read off the view — the log is projected inside
// ViewOfGame, before Room.stampHostLocked decides which seat wears the
// crown, so it is not available here. It is instead true BY
// CONSTRUCTION: the only two paths to EventSettingsChanged are the
// PATCH route and the set_table_settings action, and both refuse
// anyone who is not the host or the admin. An admin change has no seat
// at all (Actor is uuid.Nil), and says so.
//
// A key the table does not know about renders generically rather than
// being dropped: a setting nobody can name still changed, and a line
// that says so is better than a silence. The default arm is what a
// future field gets for free until someone gives it a sentence.
func renderSettingsText(e LogEvent) string {
	who := nameOr(e.actorName, "someone")
	if e.Seat == NoSeat {
		who = "The admin"
	} else {
		who += " (host)"
	}
	switch e.Label {
	case game.SettingUndoLimit:
		switch e.Choice {
		case strconv.Itoa(game.UndoUnlimited):
			return fmt.Sprintf("%s made undos unlimited", who)
		case "0":
			return fmt.Sprintf("%s turned undos off", who)
		case "1":
			return fmt.Sprintf("%s set undos to 1 per turn", who)
		}
		return fmt.Sprintf("%s set undos to %s per turn", who, e.Choice)
	case game.SettingUndoScope:
		if e.Choice == string(game.UndoScopeHostAny) {
			return fmt.Sprintf("%s may now undo anyone's action", who)
		}
		return fmt.Sprintf("%s limited undo to each player's own actions", who)
	case game.SettingStartingLife:
		return fmt.Sprintf("%s set starting life to %s", who, e.Choice)
	case game.SettingCommanderDamage:
		return fmt.Sprintf("%s set lethal commander damage to %s", who, e.Choice)
	case game.SettingBotPace:
		return fmt.Sprintf("%s set the bots' pace to %s", who, e.Choice)
	case game.SettingAllowSpawn:
		if e.Choice == "true" {
			return fmt.Sprintf("%s allowed spawning", who)
		}
		return fmt.Sprintf("%s disallowed spawning", who)
	case game.SettingFreeMulligans:
		switch e.Choice {
		case strconv.Itoa(game.FreeMulligansUnlimited):
			return fmt.Sprintf("%s made every mulligan free", who)
		case "0":
			return fmt.Sprintf("%s set mulligans to follow the rules", who)
		case "1":
			return fmt.Sprintf("%s made the first mulligan free", who)
		}
		return fmt.Sprintf("%s made the first %s mulligans free", who, e.Choice)
	case game.SettingAwayAfter:
		// ADR 0177 §7.
		switch e.Choice {
		case "0":
			return fmt.Sprintf("%s turned off moving on without an away player", who)
		case "1":
			return fmt.Sprintf("%s set the away time to 1 minute", who)
		}
		return fmt.Sprintf("%s set the away time to %s minutes", who, e.Choice)
	case game.SettingPlanechase:
		// ADR 0216 §1.
		if e.Choice == "true" {
			return fmt.Sprintf("%s turned on Planechase", who)
		}
		return fmt.Sprintf("%s turned off Planechase", who)
	case game.SettingTwoHeadedGiant:
		// ADR 0248 §1.
		if e.Choice == "true" {
			return fmt.Sprintf("%s turned on Two-Headed Giant", who)
		}
		return fmt.Sprintf("%s turned off Two-Headed Giant", who)
	case game.SettingEmperor:
		// ADR 0250 §1.
		if e.Choice == "true" {
			return fmt.Sprintf("%s turned on Emperor", who)
		}
		return fmt.Sprintf("%s turned off Emperor", who)
	case game.SettingArchenemy:
		// ADR 0231 §1.
		switch e.Choice {
		case "0":
			return fmt.Sprintf("%s turned off Archenemy", who)
		case strconv.Itoa(game.ArchenemyRandom):
			return fmt.Sprintf("%s turned on Archenemy, with the archenemy chosen at random", who)
		}
		return fmt.Sprintf("%s turned on Archenemy, with seat %s as the archenemy", who, e.Choice)
	case game.SettingStar:
		// ADR 0252 §1.
		if e.Choice == "true" {
			return fmt.Sprintf("%s turned on Star", who)
		}
		return fmt.Sprintf("%s turned off Star", who)
	case game.SettingVanguard:
		// ADR 0232 §1.
		if e.Choice == "true" {
			return fmt.Sprintf("%s turned on Vanguard", who)
		}
		return fmt.Sprintf("%s turned off Vanguard", who)
	case game.SettingRanks:
		// S7-21.
		if e.Choice == "true" {
			return fmt.Sprintf("%s turned on Rank cards", who)
		}
		return fmt.Sprintf("%s turned off Rank cards", who)
	case game.SettingCasual:
		// Seam S7-32.
		if e.Choice == "true" {
			return fmt.Sprintf("%s made the table Casual: any card", who)
		}
		return fmt.Sprintf("%s turned off Casual: any card", who)
	case game.SettingFormat:
		// ADR 0222 §1.
		return fmt.Sprintf("%s set the format to %s", who, game.Format(e.Choice).Spec().Name)
	case game.SettingBestOf:
		// ADR 0222 §3.
		if e.Choice == "3" {
			return fmt.Sprintf("%s made the match best-of-three", who)
		}
		return fmt.Sprintf("%s made the match best-of-one", who)
	}
	if e.Label == "" {
		return fmt.Sprintf("%s changed a table setting", who)
	}
	return fmt.Sprintf("%s set %s to %s", who, e.Label, nameOr(e.Choice, "its default"))
}

// renderAwaySeatText words ADR 0177's three lines: "Ana handed Bo's
// seat to a bot (offline 3m)", "Ana conceded for Bo (offline 3m)" and
// "Bo took their seat back". An actor with no seat is the server admin.
func renderAwaySeatText(e LogEvent, actor, target string) string {
	if e.Seat == NoSeat {
		actor = "The admin"
	}
	away := ""
	if e.Amount > 0 {
		away = fmt.Sprintf(" (offline %dm)", e.Amount)
	}
	switch e.Label {
	case game.AwayStandIn:
		return fmt.Sprintf("%s handed %s's seat to a bot%s", actor, target, away)
	case game.AwayConcede:
		return fmt.Sprintf("%s conceded for %s%s", actor, target, away)
	case game.AwayTakeBack:
		return fmt.Sprintf("%s took their seat back", target)
	}
	return fmt.Sprintf("%s moved %s's seat on", actor, target)
}

// tableVoteTally words a table vote's count (#8842): "yes: 3, no: 0".
func tableVoteTally(ev game.Event) string {
	counts := make([]int, len(ev.VoteOptions))
	for _, b := range ev.Ballots {
		if b.Option >= 0 && b.Option < len(counts) {
			counts[b.Option]++
		}
	}
	parts := make([]string, len(counts))
	for i, n := range counts {
		parts[i] = fmt.Sprintf("%s: %d", ev.VoteOptions[i], n)
	}
	return strings.Join(parts, ", ")
}

// renderIdleCloseText words an idle close or its warning (ADR 0211
// §4, §6): "Closed: no moves for 48 hours." The closing time of a
// warning is in UTC, the one zone every reader of a replay shares.
func renderIdleCloseText(e LogEvent) string {
	switch e.Label {
	case game.IdleCloseLobby:
		return fmt.Sprintf("Closed: no activity for %s.", idleHours(e.Amount))
	case game.IdleCloseGame:
		return fmt.Sprintf("Closed: no moves for %s.", idleHours(e.Amount))
	case game.IdleCloseBots:
		if e.Amount == 60 {
			return "Closed: only bots left for an hour."
		}
		return fmt.Sprintf("Closed: only bots left for %d minutes.", e.Amount)
	case game.IdleCloseWarning:
		when := "soon"
		if at, err := time.Parse(time.RFC3339, e.Call); err == nil {
			when = at.UTC().Format("at 15:04 UTC on Monday")
		}
		return fmt.Sprintf("No one has moved for %s. This game closes %s unless someone makes a move.", idleHours(e.Amount), when)
	}
	return "Closed: nobody was using the table."
}

// idleHours words a whole number of hours: "1 hour", "36 hours".
func idleHours(n int) string {
	if n == 1 {
		return "1 hour"
	}
	return fmt.Sprintf("%d hours", n)
}

// renderSpawnText words a spawn (ADR 0075 §2.4): who did it, under
// what authority, what arrived, how many, and whose zone it landed
// in — "Luke (host) spawned 2 × Treasure onto Ana's battlefield."
//
// An empty Label is a spawn into a hidden zone, which names the zone
// and not the card by construction (see projectEvent). An unseated
// actor is the server admin: a spawn has exactly two authorised
// callers on a production table, so "someone" — renderLogText's
// fallback for an actorless entry — would be a worse answer than the
// one we have.
func renderSpawnText(e LogEvent, target string) string {
	who := e.actorName
	switch {
	case who == "":
		who = "The admin"
	case e.ActorIsHost:
		who += " (host)"
	}

	what := "a card"
	switch {
	case e.Label != "" && e.Amount > 1:
		what = fmt.Sprintf("%d × %s", e.Amount, e.Label)
	case e.Label != "":
		what = e.Label
	case e.Amount > 1:
		what = fmt.Sprintf("%d cards", e.Amount)
	}

	switch game.ZoneKind(e.NewZone) {
	case game.ZoneBattlefield:
		return fmt.Sprintf("%s spawned %s onto %s's battlefield", who, what, target)
	case game.ZoneExile:
		// Exile is shared (ZoneRef.Owner is nil for it), so there is
		// no "whose" to name.
		return fmt.Sprintf("%s spawned %s into exile", who, what)
	default:
		return fmt.Sprintf("%s spawned %s into %s's %s", who, what, target, spawnZoneWord(e.NewZone))
	}
}

// renderConjureText is a LogConjure line: "Ana conjured Mox Jet into
// their hand", "Ana conjured a card into their library", "Ana conjured
// Blood Artist onto the battlefield".
func renderConjureText(e LogEvent, actor string) string {
	what := "a card"
	if e.Label != "" {
		what = e.Label
	}
	if game.ZoneKind(e.NewZone) == game.ZoneBattlefield {
		return fmt.Sprintf("%s conjured %s onto the battlefield", actor, what)
	}
	return fmt.Sprintf("%s conjured %s into their %s", actor, what, spawnZoneWord(e.NewZone))
}

// renderTokenCardText is a LogTokenCard line: "Ana created a Gunk token
// card in Bea's library", "Ana created a Leeches token card in their
// hand".
func renderTokenCardText(e LogEvent, actor, target string) string {
	what := "a token card"
	if e.Label != "" {
		what = "a " + e.Label + " token card"
	}
	whose := "their"
	if e.TargetSeat != nil && e.Seat != *e.TargetSeat {
		whose = target + "'s"
	}
	return fmt.Sprintf("%s created %s in %s %s", actor, what, whose, spawnZoneWord(e.NewZone))
}

// spawnZoneWord is prettyZone without the article, because a spawn
// line puts a possessive in front of it ("Ana's graveyard", not
// "Ana's the graveyard").
func spawnZoneWord(z string) string {
	switch game.ZoneKind(z) {
	case game.ZoneHand:
		return "hand"
	case game.ZoneGraveyard:
		return "graveyard"
	case game.ZoneLibrary:
		return "library"
	case game.ZoneCommand:
		return "command zone"
	default:
		return "zone"
	}
}

// StampHostOnLog marks the log entries whose actor is the seat this
// view flags as host, and re-renders their text.
//
// It is a second pass rather than part of publicLogOf because the
// host lives on the ROOM (ws/host.go) and the projection only has the
// engine. ws.Room.stampHostLocked calls it immediately after it
// stamps PlayerView.IsHost, on the same view, so the two can never
// disagree about who held the table.
//
// Only LogSpawn entries are touched: the marker is there to say a
// spawn was authorised, and putting "(host)" on every line a host
// happened to produce would make it noise rather than a signal.
func StampHostOnLog(v *GameView) {
	if v == nil {
		return
	}
	host := NoSeat
	for i, s := range v.Seats {
		if s.IsHost {
			host = i
			break
		}
	}
	if host == NoSeat {
		return
	}
	copied := false
	for i := range v.Log {
		if v.Log[i].Kind != LogSpawn || v.Log[i].Seat != host {
			continue
		}
		if !copied {
			// #3823: the log may be an earlier frame's, shared and
			// read-only (publicLogOf), so the stamp goes on a copy.
			v.Log = slices.Clone(v.Log)
			copied = true
		}
		e := &v.Log[i]
		e.ActorIsHost = true
		e.Text = renderLogText(*e, e.cardName, e.targetName)
	}
}

// renderCountersText words a counter change the way a player reads the
// card: the kind, and the count that is on it NOW. A placement and a
// removal are the same sentence with a different number, because the
// engine's event carries the post-change total and nothing else — see
// game.EventCounterPlaced, and game.EventSagaChapter for what a rule
// that needed the delta had to do instead.
//
// An empty kind is a redacted one (redactLogForViewer clears it with
// the card's name), and the count goes with it, so the line says only
// that something changed.
func renderCountersText(e LogEvent, card string) string {
	if e.Label == "" {
		return fmt.Sprintf("%s's counters changed", card)
	}
	if e.Amount <= 0 {
		return fmt.Sprintf("%s has no %s counters left", card, e.Label)
	}
	if e.Amount == 1 {
		return fmt.Sprintf("%s now has 1 %s counter", card, e.Label)
	}
	return fmt.Sprintf("%s now has %d %s counters", card, e.Amount, e.Label)
}

// renderLookText words a finished scry or surveil. It says the keyword
// and two COUNTS and never a card — see the arm in projectEvent.
//
// The size (`LookedAt`) is the number the player announced: "scry 2".
// The motion (`Amount`) is what the table then watched happen — cards
// going to the bottom of the library (CR 701.22b), or into the
// graveyard (CR 701.25a). A scry that moved nothing still happened and
// still says so, because "they kept what was on top" is the half of
// the decision an opponent gets to read.
//
// A size of zero drops the number rather than printing "scried 0":
// that is what an EventScry recorded before #1036 decodes as, and what
// a hand-built event in a test carries, and "P1 scried and put 1 card
// on the bottom" is the honest line for an event that does not know
// how big the look was.
func renderLookText(e LogEvent, actor string) string {
	verb, where := "scried", "on the bottom"
	if e.Kind == LogSurveil {
		verb, where = "surveilled", "into their graveyard"
	}
	if e.LookedAt > 0 {
		verb = fmt.Sprintf("%s %d", verb, e.LookedAt)
	}
	if e.Amount <= 0 {
		return fmt.Sprintf("%s %s and kept every card on top", actor, verb)
	}
	if e.Amount == 1 {
		return fmt.Sprintf("%s %s and put 1 card %s", actor, verb, where)
	}
	return fmt.Sprintf("%s %s and put %d cards %s", actor, verb, e.Amount, where)
}

// combatStepSuffix is the tail a tagged combat LogDamage line gets, so
// the log panel, bug reports and the model-backed bot tiers all see
// which combat damage step dealt it without reading combat_step
// themselves ("Fencing Ace dealt 1 combat damage to Grizzly Bears
// (first strike)"). Untagged damage — every non-combat line, and
// combat with no first-strike step — gets nothing. An unknown value
// also gets nothing rather than being printed raw.
func combatStepSuffix(step string) string {
	switch step {
	case game.CombatStepFirstStrike:
		return " (first strike)"
	case game.CombatStepRegular:
		return " (regular damage)"
	case game.CombatStepLastStrike:
		// S8-17: the step after regular damage.
		return " (last strike)"
	}
	return ""
}

// counteredDestinationText words where a countered spell went when that
// was not its owner's graveyard (#10207): the command zone (a signature
// spell or an Oathbreaker, rule 906.10), exile (flashback, CR 702.34a), a
// library or a hand. A graveyard, or no destination, gives "" and the
// line stays "X countered Y".
func counteredDestinationText(zone string) string {
	switch game.ZoneKind(zone) {
	case game.ZoneCommand:
		return "was put into the command zone"
	case game.ZoneExile:
		return "was exiled"
	case game.ZoneLibrary:
		return "was put into a library"
	case game.ZoneHand:
		return "was returned to hand"
	}
	// A counter onto the battlefield (Desertion, #5931) gets its own
	// entry line from the entry pipeline.
	return ""
}

// renderZoneText words a zone change the way a player would say it.
// The destination carries the sentence; the origin is added only when
// it is public AND not already implied.
func renderZoneText(e LogEvent, card string) string {
	switch game.ZoneKind(e.NewZone) {
	case game.ZoneBattlefield:
		return fmt.Sprintf("%s entered the battlefield", card)
	case game.ZoneGraveyard:
		if game.ZoneKind(e.OldZone) == game.ZoneBattlefield {
			return fmt.Sprintf("%s was put into the graveyard from the battlefield", card)
		}
		return fmt.Sprintf("%s was put into the graveyard", card)
	case game.ZoneExile:
		return fmt.Sprintf("%s was exiled", card)
	case game.ZoneHand:
		return fmt.Sprintf("%s was returned to hand from %s", card, prettyZone(e.OldZone))
	case game.ZoneLibrary:
		return fmt.Sprintf("%s was put into a library from %s", card, prettyZone(e.OldZone))
	case game.ZoneCommand:
		return fmt.Sprintf("%s was put into the command zone", card)
	case "":
		// An EventZoneMove with no destination is an object ceasing to
		// exist (CR 111.7 / CR 704.5d): a token that left the
		// battlefield, or a spell copy. "Moved to elsewhere" read as if
		// it had gone somewhere.
		return fmt.Sprintf("%s ceased to exist", card)
	default:
		return fmt.Sprintf("%s moved from %s to %s", card, prettyZone(e.OldZone), prettyZone(e.NewZone))
	}
}

// renderRevealText words a LogReveal entry: "P1 revealed Island from
// their library", "P1 revealed 5 cards from their library: A, B, C,
// D, E", or, for a reveal to one player, "P1 revealed a card from
// their hand to P2" with no names for anyone. A library search that
// puts the card onto the battlefield (a fetchland) is "P1 fetched
// Steam Vents from their library onto the battlefield": nothing was
// revealed to anyone but the search's own announcement.
func renderRevealText(e LogEvent, actor string) string {
	from := ""
	switch game.ZoneKind(e.OldZone) {
	case "":
	case game.ZoneHand, game.ZoneLibrary:
		from = " from their " + e.OldZone
	default:
		from = " from " + prettyZone(e.OldZone)
	}
	what := "a card"
	if e.Amount > 1 {
		what = fmt.Sprintf("%d cards", e.Amount)
	}
	verb, onto := "revealed", ""
	if e.revealTo == string(game.ZoneBattlefield) && e.TargetSeat == nil {
		verb, onto = "fetched", " onto the battlefield"
	}
	if e.TargetSeat != nil {
		return fmt.Sprintf("%s revealed %s%s to %s", actor, what, from, nameOr(e.targetSeatName, "a player"))
	}
	if len(e.revealNames) == 0 {
		return fmt.Sprintf("%s %s %s%s%s", actor, verb, what, from, onto)
	}
	names := make([]string, len(e.revealNames))
	for i, n := range e.revealNames {
		names[i] = nameOr(n, "a card")
	}
	if e.Amount <= 1 {
		return fmt.Sprintf("%s %s %s%s%s", actor, verb, names[0], from, onto)
	}
	list := strings.Join(names, ", ")
	if more := e.Amount - len(names); more > 0 {
		list += fmt.Sprintf(" and %d more", more)
	}
	return fmt.Sprintf("%s %s %s%s%s: %s", actor, verb, what, from, onto, list)
}

// renderMillText words a LogMill run: "P1 milled Swamp, Terramorphic
// Expanse and Sanguine Bond", with "and N more" past the names kept
// (logRevealNamesMax) and "a card" for a name the view cannot find.
func renderMillText(e LogEvent, actor string) string {
	if len(e.revealNames) == 0 {
		if e.Amount <= 1 {
			return fmt.Sprintf("%s milled a card", actor)
		}
		return fmt.Sprintf("%s milled %d cards", actor, e.Amount)
	}
	names := make([]string, len(e.revealNames))
	for i, n := range e.revealNames {
		names[i] = nameOr(n, "a card")
	}
	list := naturalList(names)
	if more := e.Amount - len(names); more > 0 {
		list += fmt.Sprintf(" and %d more", more)
	}
	return fmt.Sprintf("%s milled %s", actor, list)
}

// renderDiscardText words a LogDiscard (#4445): "P1 discarded Swamp",
// "… to hand size" for the cleanup step's discard (CR 514.1), and where
// the card went when it was not the graveyard ("… into exile" for
// madness).
func renderDiscardText(e LogEvent, actor, card string) string {
	suffix := ""
	switch game.ZoneKind(e.NewZone) {
	case game.ZoneGraveyard, "":
	case game.ZoneLibrary:
		suffix = " onto their library"
	default:
		suffix = " into " + prettyZone(e.NewZone)
	}
	if e.Cause == string(game.DiscardCauseCleanup) {
		suffix += " to hand size"
	}
	return fmt.Sprintf("%s discarded %s%s", actor, card, suffix)
}

// renderSearchText words a LogSearch:"P1 searched their library",
// "P1 searched P2's library and shuffled it" (a search that shuffled),
// or "P1 shuffled their library" for a plain shuffle (Label "shuffle").
// It never names a card.
func renderSearchText(e LogEvent, actor string) string {
	owner := "their"
	if e.TargetSeat != nil && *e.TargetSeat != e.Seat {
		owner = nameOr(e.targetSeatName, "a player") + "'s"
	}
	switch e.Label {
	case "shuffle":
		return fmt.Sprintf("%s shuffled %s library", actor, owner)
	case game.SearchShuffledLabel:
		return fmt.Sprintf("%s searched %s library and shuffled it", actor, owner)
	}
	return fmt.Sprintf("%s searched %s library", actor, owner)
}

// naturalList joins names as English does: "A", "A and B", "A, B and C".
func naturalList(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

func nameOr(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

// prettyStep turns "precombat_main" into "precombat main".
func prettyStep(s string) string {
	if s == "" {
		return "start of game"
	}
	return strings.ReplaceAll(s, "_", " ")
}

// prettyZone words a zone the way the log's sentences need it.
func prettyZone(z string) string {
	switch game.ZoneKind(z) {
	case game.ZoneBattlefield:
		return "the battlefield"
	case game.ZoneGraveyard:
		return "the graveyard"
	case game.ZoneExile:
		return "exile"
	case game.ZoneCommand:
		return "the command zone"
	case game.ZoneStack:
		return "the stack"
	case game.ZoneHand:
		return "hand"
	case game.ZoneLibrary:
		return "a library"
	default:
		return "elsewhere"
	}
}

// --- ring ---

// logRing is a fixed-capacity FIFO of log entries. A plain slice with
// re-slicing would either grow without bound or copy the whole buffer
// on every eviction, and the fold pushes every event of the game
// through it (once each since #1401, but every one) — so the eviction
// has to be O(1).
type logRing struct {
	buf   []LogEvent
	start int
	n     int
	// total counts every push ever made, evicted or not, so a caller
	// can name an entry by its push ordinal and ask for it back.
	total int
	// version moves on every push and every handout of a pointer an
	// entry can be written through (pushed, last), so an unchanged
	// version is an unchanged ring (#3823).
	version uint64
}

func newLogRing(capacity int) *logRing {
	return &logRing{buf: make([]LogEvent, capacity)}
}

// pushed returns a pointer to the entry made by push number `ord`
// (the value of total just before that push), or nil when it has been
// evicted or never happened.
func (r *logRing) pushed(ord int) *LogEvent {
	if ord < r.total-r.n || ord >= r.total {
		return nil
	}
	r.version++
	return &r.buf[(r.start+r.n-(r.total-ord))%len(r.buf)]
}

// at returns the i-th oldest entry, for reading only. Caller keeps i
// within [0, n).
func (r *logRing) at(i int) *LogEvent {
	return &r.buf[(r.start+i)%len(r.buf)]
}

func (r *logRing) push(e LogEvent) {
	r.version++
	r.total++
	if r.n < len(r.buf) {
		r.buf[(r.start+r.n)%len(r.buf)] = e
		r.n++
		return
	}
	r.buf[r.start] = e
	r.start = (r.start + 1) % len(r.buf)
}

// reset evicts every entry, as if each had fallen off the end: total
// keeps counting, so an ordinal taken before the reset names nothing.
func (r *logRing) reset() {
	r.version++
	r.start = (r.start + r.n) % len(r.buf)
	r.n = 0
}

// last returns a pointer to the most recently pushed entry, for the
// in-place collapse of consecutive draws, or nil when empty.
func (r *logRing) last() *LogEvent {
	if r.n == 0 {
		return nil
	}
	r.version++
	return &r.buf[(r.start+r.n-1)%len(r.buf)]
}

// drain returns the entries oldest-first in a fresh slice.
func (r *logRing) drain() []LogEvent {
	if r.n == 0 {
		return nil
	}
	out := make([]LogEvent, r.n)
	for i := 0; i < r.n; i++ {
		out[i] = r.buf[(r.start+i)%len(r.buf)]
	}
	return out
}

// describeAddedPhases renders an extra_phase entry's label as the
// thing the turn gets: "step:end" is "an additional end step",
// "combat,main" is "an additional combat phase and an additional main
// phase", and a run of the same kind is counted ("combat,combat" is
// "two additional combat phases"). A step label with an amount above
// one is counted too: "step:upkeep" for 3 is "three additional upkeep
// steps".
func describeAddedPhases(label string, amount int) string {
	if step, ok := strings.CutPrefix(label, "step:"); ok {
		name := strings.ReplaceAll(step, "_", " ")
		if amount > 1 {
			// #5405: "you get that many additional upkeep steps after
			// this phase" (Obeka, Splitter of Seconds) adds several.
			return countWord(amount) + " additional " + name + " steps"
		}
		return "an additional " + name + " step"
	}
	if label == "" {
		return "an additional phase"
	}
	kinds := strings.Split(label, ",")
	var parts []string
	for i := 0; i < len(kinds); {
		j := i
		for j < len(kinds) && kinds[j] == kinds[i] {
			j++
		}
		if n := j - i; n == 1 {
			parts = append(parts, "an additional "+kinds[i]+" phase")
		} else {
			parts = append(parts, countWord(n)+" additional "+kinds[i]+" phases")
		}
		i = j
	}
	switch len(parts) {
	case 1:
		return parts[0]
	case 2:
		return parts[0] + " and " + parts[1]
	}
	return strings.Join(parts[:len(parts)-1], ", ") + " and " + parts[len(parts)-1]
}

// countWord spells a small count the way the cards print it.
func countWord(n int) string {
	words := []string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten"}
	if n >= 0 && n < len(words) {
		return words[n]
	}
	return strconv.Itoa(n)
}

// logNameAtEvent is the name a line prints for a card the view holds: the
// one the engine captured on the line's event, so a card that has turned
// over since keeps the name it had (#7646), or the one it has now. Only
// the name: who may read it is still the knower set the card has now. A
// card that is face down or nameless now is not named by the capture.
func logNameAtEvent(c *CardView, then string) string {
	if now := logNameOf(c); then == "" || now == "" || c.FaceDown {
		return now
	}
	return then
}

// revealedNameOf is the name a reveal or a mill line prints: the card was
// in a hand or a library, where only its front face is up (CR 712.8a), so
// one that has turned over since is still named by that face (#7646).
func revealedNameOf(c *CardView) string {
	if c.ActiveFace > 0 && len(c.Faces) > 0 && c.Layout != game.LayoutSplit && !c.FaceDown {
		return c.Faces[0].Name
	}
	return c.Name
}

// logNameOf is the name a log line prints for a card: its own, or for
// a Room with both doors locked — which has no name (CR 709.5, ADR
// 0103) — its printed halves joined, because a log line is display
// and the card's identity is public.
func logNameOf(c *CardView) string {
	if c.Name != "" || c.Layout != game.LayoutSplit || len(c.Faces) < 2 {
		return c.Name
	}
	return c.Faces[0].Name + " // " + c.Faces[1].Name
}

// renderTriggersOrderedText writes a LogTriggersOrdered line (#6697):
//
//	Alice's 2 triggers went on the stack in the order they triggered: their order can't change the game (automatic)
//	Alice's 2 triggers went on the stack in the order they triggered: Alice chose not to order triggers (automatic)
//	Alice and Bob's 2 triggers went on the stack in the order they triggered: their order can't change the game (automatic)
//
// The last is a Two-Headed Giant team's batch, which holds both
// teammates' triggers (CR 805.7, #10041). "Chose not to order" stays the
// player who was asked.
func renderTriggersOrderedText(e LogEvent, actor string) string {
	why := "their order can't change the game"
	if e.Call == game.TriggersOrderedNever {
		why = actor + " chose not to order triggers"
	}
	whose := actor
	if e.TargetSeat != nil && e.targetSeatName != "" {
		whose = actor + " and " + e.targetSeatName
	}
	return fmt.Sprintf("%s's %d triggers went on the stack in the order they triggered: %s (automatic)", whose, e.Amount, why)
}

// renderAutoAnswerText writes a LogAutoAnswer line (ADR 0127 §6, owner
// decision 11): the answer, what it was about, and "(automatic)".
//
//	Bob paid {1} for Rhystic Study (automatic)
//	Bob didn't pay for Rhystic Study (automatic)
//	Bob couldn't pay {1} for Rhystic Study (automatic)
//	Bob chose Grizzly Bears as the target for Ravenous Chupacabra (automatic)
//	Alice answered Yes to Consecrated Sphinx — draw two cards (automatic)
//	Luke ordered Pitiless Plunderer — create a Treasure, then Falkenrath Noble — drain 1 (automatic)
//
// A redacted entry has lost the card's name and the label with it, and
// says only that a standing answer was given.
func renderAutoAnswerText(e LogEvent, actor, cardName, targetName string) string {
	card := nameOr(cardName, "a card")
	switch e.Call {
	case game.AutoAnswerCallPay:
		if e.Label == "" {
			return fmt.Sprintf("%s paid for %s (automatic)", actor, card)
		}
		return fmt.Sprintf("%s paid %s for %s (automatic)", actor, e.Label, card)
	case game.AutoAnswerCallDontPay:
		return fmt.Sprintf("%s didn't pay for %s (automatic)", actor, card)
	case game.AutoAnswerCallCantPay:
		// #6804: declined because the player couldn't pay.
		if e.Label == "" {
			return fmt.Sprintf("%s couldn't pay for %s (automatic)", actor, card)
		}
		return fmt.Sprintf("%s couldn't pay %s for %s (automatic)", actor, e.Label, card)
	case game.AutoAnswerCallTarget:
		// #7492: the target has no name when it is a face-down card, one
		// this viewer may not identify, or an ability on the stack.
		if e.TargetSeat != nil {
			targetName = e.targetSeatName
		}
		if targetName == "" {
			return fmt.Sprintf("%s chose the only legal target for %s (automatic)", actor, card)
		}
		return fmt.Sprintf("%s chose %s as the target for %s (automatic)", actor, targetName, card)
	case game.AutoAnswerCallOrder:
		// ADR 0018's eighth amendment: a remembered trigger order. Label
		// is the rows' stack labels in resolution order, which the stack
		// shows the table anyway.
		return fmt.Sprintf("%s ordered %s (automatic)", actor, nameOr(e.Label, "their triggers"))
	}
	// ADR 0188 Decision 12: the which-skip question. Yes spent the
	// player's own skip; No let the other effect (Label) take the turn.
	if e.AutoAnswerKey == game.TurnSkipOrderAutoAnswerKey {
		if e.Call == game.AutoAnswerCallYes {
			return fmt.Sprintf("%s used their own skip (%s) on their extra turn (automatic)", actor, card)
		}
		return fmt.Sprintf("%s let %s skip their extra turn (automatic)", actor, nameOr(e.Label, "another effect"))
	}
	answer := "No"
	if e.Call == game.AutoAnswerCallYes {
		answer = "Yes"
	}
	subject := card
	if e.Label != "" {
		subject = abilityName(e.Label, cardName)
	}
	return fmt.Sprintf("%s answered %s to %s (automatic)", actor, answer, subject)
}

// anyPlayerAnswerText is one answer to an any-player offer (ADR 0150
// §5), worded for its payment: "Alice paid {2} for Rhystic Tutor",
// "Alice paid 5 life for Dash Hopes", "Alice took 6 damage from Book
// Burning", "Alice chose to sacrifice a land for Argothian Wurm", and
// "Alice said yes to Distant Memories" for an offer that costs
// nothing, and "Alice paid for Worms of the Earth (sacrifice two lands
// or take 5 damage)" for an either payment. A decline is the same
// sentence negated.
func anyPlayerAnswerText(paid bool, actor, label, card string) string {
	switch {
	case label == "":
		if paid {
			return fmt.Sprintf("%s said yes to %s", actor, card)
		}
		return fmt.Sprintf("%s said no to %s", actor, card)
	case strings.Contains(label, " or "):
		// ADR 0187 §5: an either payment ("sacrifice two lands or take
		// 5 damage"). The offer's words name both ways to pay; which one
		// was taken is the sacrifice or the damage line that follows.
		if paid {
			return fmt.Sprintf("%s paid for %s (%s)", actor, card, label)
		}
		return fmt.Sprintf("%s didn't pay for %s (%s)", actor, card, label)
	case strings.HasSuffix(label, " damage"):
		if paid {
			return fmt.Sprintf("%s took %s from %s", actor, label, card)
		}
		return fmt.Sprintf("%s didn't take %s from %s", actor, label, card)
	case label[0] >= 'a' && label[0] <= 'z':
		// A verb: "sacrifice a land", "discard three cards".
		if paid {
			return fmt.Sprintf("%s chose to %s for %s", actor, label, card)
		}
		return fmt.Sprintf("%s chose not to %s for %s", actor, label, card)
	}
	if paid {
		return fmt.Sprintf("%s paid %s for %s", actor, label, card)
	}
	return fmt.Sprintf("%s didn't pay %s for %s", actor, label, card)
}

// paperPaidSuffix is what a cast or activation line says about a
// payment made outside the mana pool (#3855): "without paying its mana
// cost" for one declared free, ", declaring {C}{R} paid on paper" for a
// declared payment, ", paying {4}{G}{G} on paper" for a one-click Cast
// anyway's shortfall. Empty for an ordinary payment.
func paperPaidSuffix(e LogEvent) string {
	switch {
	case e.Unpaid:
		return " without paying its mana cost"
	case e.PaperPaid != "" && e.PaperDeclared:
		return ", declaring " + e.PaperPaid + " paid on paper"
	case e.PaperPaid != "":
		return ", paying " + e.PaperPaid + " on paper"
	}
	return ""
}

// dungeonName is a dungeon's printed name from its key, the key itself
// when this binary does not register it.
func dungeonName(key string) string {
	if d := game.DungeonByKey(key); d != nil {
		return d.Name
	}
	return key
}

// ventureRoomName renders an EventVentureRoom label ("undercity/forge")
// as "Undercity — Forge".
func ventureRoomName(label string) string {
	dungeon, room := game.SplitVentureRoomLabel(label)
	d := game.DungeonByKey(dungeon)
	if d == nil {
		return label
	}
	if r := d.Room(room); r != nil {
		return d.Name + " — " + r.Name
	}
	return d.Name
}

// renderStickerPlacedText is LogStickerPlaced's sentence: "Ian put the
// Menace sticker on Bear (2 tickets)".
func renderStickerPlacedText(e LogEvent, actor, card string) string {
	var what string
	switch game.StickerKind(e.Label) {
	case game.StickerName:
		what = "the name sticker “" + e.Choice + "”"
	case game.StickerAbility, game.StickerPT:
		what = "the " + e.Choice + " sticker"
	default:
		what = "an art sticker"
	}
	out := fmt.Sprintf("%s put %s on %s", actor, what, card)
	switch {
	case e.Amount == 1:
		out += " (1 ticket)"
	case e.Amount > 1:
		out += fmt.Sprintf(" (%d tickets)", e.Amount)
	}
	return out
}

// signedLife writes a life total for a player to read: a negative one
// with a true minus sign (U+2212), "−7", as the client draws it (#10167).
func signedLife(n int) string {
	if n < 0 {
		return "\u2212" + strconv.Itoa(-n)
	}
	return strconv.Itoa(n)
}
