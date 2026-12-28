package game

import (
	"time"

	"github.com/google/uuid"
)

// StartingLife is the Commander format's starting life total, and the
// default for TableSettings.StartingLife — the value a game actually
// uses is g.Settings.StartingLife (ADR 0075).
const StartingLife = 40

// CommanderDamageLethal is the single-commander damage total that wins
// the game via the commander damage rule (CR 903.10a). It is the
// default for TableSettings.CommanderDamage; the SBA check reads
// g.Settings.CommanderDamage (ADR 0075).
const CommanderDamageLethal = 21

// MaxLifeHistoryEntries caps the per-player life-change log so a long
// game doesn't grow snapshots unboundedly. Older entries roll off
// the front when the cap is exceeded; the most recent
// MaxLifeHistoryEntries are always retained.
const MaxLifeHistoryEntries = 50

// DefaultMaxHandSize is the per-player hand-size cap enforced at
// cleanup (CR 402.2 — "the maximum hand size is normally seven").
// Cards like Reliquary Tower / Thought Vessel / Spellbook /
// Library of Leng / Null Profusion / Venser's Journal modify the
// per-player MaxHandSize via S14+ catalog cards plugged into the
// S16 layer system.
const DefaultMaxHandSize = 7

// NoMaxHandSize is the sentinel for "no maximum hand size" (the
// Reliquary Tower / Thought Vessel effect). Encoded as -1 so the
// integer field stays small and the discard-prompt logic can short-
// circuit on a single comparison.
const NoMaxHandSize = -1

// LifeChange is a single entry in a Player's life-change log. Delta
// is the change applied (positive for gain, negative for loss);
// NewTotal is the resulting life total after the change. At is the
// server timestamp of the mutation.
//
// S08 keeps the schema deliberately small. A future extension could
// carry a Reason ("commander damage", "burn spell", "manual") once
// the rules graft surfaces those distinctions; right now every
// change_life action is "manual" by definition.
//
// Seq is a per-player counter, stamped by ChangeLife, that starts at
// 1 and only ever goes up (#703). It is what the client keys the
// life-change popup on: entry COUNT is not usable for that, because
// the log is trimmed at MaxLifeHistoryEntries and stops growing, and
// At is not usable either, because it reaches the wire as RFC3339
// seconds, so two changes in the same second are indistinguishable.
// A watermark over Seq shows every delta a frame carries, not just
// the last, and keeps working past the cap.
//
// Derived from the newest surviving entry rather than from a separate
// Player counter, so it survives a snapshot restore and rewinds with
// an undo exactly like the log it lives on.
type LifeChange struct {
	Delta    int
	NewTotal int
	At       time.Time
	Seq      uint64
}

// Player is a seat at the table. Each player owns a set of private
// zones (library, hand, graveyard, command zone) and tracks their own
// life, poison, energy, and commander-damage bookkeeping.
//
// NOTE on commander damage: S25 (#77) rekeyed CommanderDamage from
// the opponent *player ID* to the commander *instance ID*. S02 chose
// the player key and every sprint since carried a note saying it was
// wrong; CR 903.10a is explicitly per-commander ("damage dealt to a
// player by ONE commander"), so a partner pair sharing a seat was
// pooling two commanders' damage into one 21-point clock and killing
// its controller early.
//
// The client had already been written against the correct shape:
// HoverZoomOverlay reads `commander_damage[instance_id]` off each
// seat to draw the per-commander bars, which meant every row read 0
// against the player-keyed map the server was actually sending. The
// rekey is what makes that UX display real numbers.
type Player struct {
	ID   uuid.UUID
	Name string
	Seat int // 0..MaxPlayers-1, assigned at AddPlayer time

	// StartingDeckSize is how many cards the player's deck held when it was
	// seated: the library plus the commanders, never a companion or a
	// sideboard card (CR 100.2a, 903.5a). "If you had 200 or more cards in
	// your starting deck" (Whtz, the Bibliophile) reads it. Set by AddPlayer
	// and ReplaceDeck; it never changes once the game starts.
	StartingDeckSize int
	// SeatedCommanders is the commanders the player's deck was seated
	// with, in the deck's order (seated_commanders.go), written once as
	// the game begins. The lobby's seat line reads it after a restart. Nil
	// before that, for a deck with none, at a table that keeps commanders
	// secret, and on a player restored from a snapshot written before the
	// field.
	SeatedCommanders []SeatedCommander

	// StartingLife is the player's own starting life total (CR 103.4), set
	// as the game begins (beginPregameLocked): the table's (or the
	// archenemy's) total as a rank, a commander's start-of-game rule and a
	// vanguard modify it (S8-14, #6479). Zero for a player that has not
	// begun a game; StartingLifeOf reads the table's total then.
	StartingLife int

	// TypeEquivalences are the player's "treat those two types like
	// they're the same among your creatures and creature cards
	// everywhere" records (S82 seam S10-02, type_equivalence.go), made as
	// the game begins and kept for the rest of it.
	TypeEquivalences []TypeEquivalence

	// DeclinedTokenTreatments are the token treatments the player has
	// switched off (S82 GAP12, token_treatment.go): Bin Chicken's "you
	// may treat Food tokens as though they were Junk tokens and vice
	// versa", one "food|junk" entry per pair, sorted. Empty is every
	// treatment on, its default.
	DeclinedTokenTreatments []string

	// Life, starting at StartingLife. Can go negative — death-by-life
	// is a state-based action evaluated in S13+ rules work.
	Life int

	// Poison counters (10 = loss) and energy counters, mirrored from
	// Counters["poison"] / Counters["energy"], which are the source of
	// truth (ADR 0008 §2). Energy is spent by "Pay {E}" costs
	// (CR 107.14, ADR 0129), paid through payEnergyLocked.
	Poison int
	Energy int

	// Speed is the player's speed (CR 702.179, ADR 0138): 0 for none,
	// then 1 to MaxSpeed. Not a counter. Written only by
	// setSpeedLocked (speed.go): the start-your-engines state-based
	// action and the inherent once-per-turn trigger.
	Speed int

	// Coolness is the player's coolness, a percentage (Rainbow Dash, S82
	// #5458: "you get 20% cooler", "If you're at least 100% cool ... reset
	// your coolness"; "You start at 0% coolness"). Not a counter (CR
	// 122.1 names counters as markers; this is not one), so nothing that
	// moves, doubles or removes counters touches it. Written only by
	// coolness.go.
	Coolness int

	// Affiliations is the player's guild and the clans, colleges and
	// roles a face-up plane gave them (S82 seam S8-13, affiliations.go).
	// Nil until the first one. Written only by affiliations.go.
	Affiliations *Affiliations
	// MaxLife is the player's maximum life total, 0 for none (You
	// Compleat Me, a Mystery Booster 2 playtest card: "For the rest of
	// the game, your maximum life total is 10"). A life gain raises the
	// total only up to it, and a gain at or above it gains nothing
	// (max_life.go). Written only by LimitMaxLifeTotalForEffect, which
	// keeps the lowest cap; it lasts for the rest of the game.
	MaxLife int

	// BuddyList is the creature types written on the player's buddy list
	// (Champion of the Hareish, a Mystery Booster 2 playtest card, #5465),
	// in the order written, each once. Written only by
	// WriteOnBuddyListForEffect (buddy_list.go); a list belongs to the
	// player for the rest of the game.
	BuddyList []string

	// Favorites is the card names on the player's favorites list (The
	// Keeper of Favorite Cards, S82 seam S10-20, #6479), in the order
	// added, each once. Written only by AddFavoriteForEffect
	// (favorites.go); it belongs to the player for the rest of the game.
	Favorites []string

	// PsychicDamage is the psychic damage the player has been dealt this
	// game (The Countering Runner, S82 seam S10-20, psychic_damage.go):
	// "Psychic damage doesn't cause loss of life, but a player who's been
	// dealt 20 psychic damage loses the game."
	PsychicDamage int

	// Private zones.
	Library   *Zone
	Hand      *Zone
	Graveyard *Zone
	Command   *Zone

	// Emblems is the OTHER half of this player's command zone: the
	// emblems they have been given (CR 114.2), as objects with a
	// synthetic catalog key. See emblem.go and ADR 0064.
	//
	// It is a second slice rather than more cards in Command because
	// every reader of Command.Cards means "commander card" — the cast
	// enumerator offers them, the tax counts them, the admin move verb
	// moves them, ReplaceDeck truncates them, and the CR 704.5d token
	// sweep would delete one. ZoneRef is {Kind, Owner} with no
	// discriminator, so nothing that resolves a zone by reference can
	// reach this slice, which is how CR 114's "an emblem can't be
	// moved, cast or targeted" is enforced: by the container, not by a
	// check somebody has to remember.
	//
	// Kind is ZoneCommand because it IS the command zone. Added in
	// S40 (#623).
	//
	// It also holds this player's conspiracy cards (CR 315, #6102, ADR
	// 0227), for the same reasons: they are in the command zone, they
	// are not commanders, and nothing may move, cast or target them
	// (CR 315.3). IsConspiracy tells the two apart; EmblemsForPlayer
	// skips conspiracies and ConspiraciesOf reads only them.
	Emblems *Zone

	// Companion holds the companion this player revealed (CR 702.139a,
	// 103.2b), zero or one card, outside the game: kind ZoneOutside
	// (ADR 0172 §4). Built the way Emblems is, and for the same
	// reason: no ZoneRef resolves to it and the card index does not
	// cover it, so no effect, move verb or admin tool can reach the
	// card (CR 400.11c). The companion special action (companion.go)
	// is the only way out, and nothing puts a card back, so an empty
	// container is "no companion, or already taken" — CR 116.2g's
	// once per game, with no separate flag. Nil until a deck with a
	// companion is seated (seatDeckCard), and nil again after a restore
	// of a seat with none: every reader asks CompanionCard, which
	// answers both the same way.
	Companion *Zone

	// Sideboard holds the cards this player's deck owns outside the
	// game (ADR 0191): kind ZoneOutside, a second container beside
	// Companion and for the same reason, so no ZoneRef resolves to it
	// and the card index does not cover it (CR 400.11c). Only an
	// effect that brings a card in from outside the game reads it
	// (sideboard.go), and a card that leaves it never comes back. Nil
	// until a deck with a sideboard is seated, and nil again after a
	// restore of a seat with none: every reader asks SideboardCards.
	Sideboard *Zone

	// AttractionDeck is this player's supplementary Attraction deck
	// (CR 717.2, ADR 0207 §1): face down, shuffled before the game
	// begins, in the command zone. Kind ZoneCommand, built the way
	// Emblems is and for the same reason: every reader of Command.Cards
	// means "commander card", no ZoneRef resolves to it and the card
	// index does not cover it, so nothing but opening an Attraction
	// (CR 701.51, OpenAttractionsForEffect) takes a card out. Nil
	// for a deck with no Attractions; every reader asks
	// AttractionDeckCards.
	AttractionDeck *Zone

	// Junkyard is the face-up pile of this player's Astrotorium-backed
	// cards the CR 717.6 replacement put into the command zone (CR
	// 717.6a: "not its own zone"). Kind ZoneCommand, unreachable by any
	// ZoneRef or the card index, like AttractionDeck. Nothing takes a
	// card out of it. Nil until the first card arrives.
	Junkyard *Zone

	// Archenemy marks this player as the archenemy of an Archenemy game
	// (CR 904.2a, ADR 0231 §2): set at Start from TableSettings.Archenemy.
	// Plain data, carried by Clone and the snapshot.
	Archenemy bool

	// Team is the player's team at a Two-Headed Giant table (CR 810.1,
	// ADR 0248 §2): 1 or 2, set at Start from the seat; 0 at a table
	// without teams. Plain data, carried by Clone and the snapshot.
	Team int

	// SchemeDeck is the archenemy's scheme deck (CR 904.3, ADR 0231 §4):
	// face down in the command zone, bottom first and top last, outside
	// the card index like AttractionDeck, so nothing but archenemy.go
	// moves a scheme (CR 314.2). A face-up scheme is in Emblems
	// (IsScheme). Nil for every other player.
	SchemeDeck *Zone

	// SchemesInMotionInstead is the archenemy's pending "the next time
	// you would set a scheme in motion, set N schemes in motion instead"
	// replacements (Plots That Span Centuries; GAP7 seam S7-23,
	// archenemy_cross_mode.go), N each, oldest first. Each is used up
	// by the first set in motion it replaces (CR 614.5). Plain data.
	SchemesInMotionInstead []int

	// ContraptionDeck is this player's supplementary Contraption deck
	// (contraptions.go): face down, shuffled before the game begins, in
	// the command zone, built exactly as AttractionDeck is (no ZoneRef
	// resolves to it and the card index does not cover it), so nothing
	// but assembling a Contraption (AssembleContraptionsForEffect) takes
	// a card out. Nil for a deck with no Contraptions; every reader asks
	// ContraptionDeckCards.
	ContraptionDeck *Zone

	// Scrapheap is the face-up pile of this player's Contraption cards
	// the scrapheap replacement put into the command zone instead of a
	// graveyard, hand or library. Kind ZoneCommand, unreachable like
	// Junkyard. Nothing takes a card out of it. Nil until the first card
	// arrives.
	Scrapheap *Zone

	// CrankSprocket is the sprocket (1, 2 or 3) this player's crank
	// counter is on, 0 before it has first moved. It moves to the next
	// sprocket as each of their precombat main phases begins
	// (crankContraptionsForActiveSeatLocked).
	CrankSprocket int

	// StickerSheetPool is every sticker sheet this player's deck revealed
	// (CR 123.2a, ADR 0208 §2): plain data, not cards, in no zone.
	// StickerSheets are the three of them chosen at random as the game
	// began (CR 103.2d): the stickers the player has access to (CR
	// 123.2c). Both nil for a deck with no sheets.
	StickerSheetPool []StickerSheet
	StickerSheets    []StickerSheet

	// HasSideboard is whether this player's deck SEATED a sideboard,
	// which makes the sideboard their pool of cards outside the game
	// (ADR 0191). False means the pool is the card database (ADR 0198):
	// a card brought in is chosen from OutsideCollection and minted.
	// It is a fact about the deck, not the container, so a sideboard
	// emptied by wishes is still the pool, and a card minted from the
	// collection into the container does not make one.
	HasSideboard bool

	// CardPoolOutsideAtStart is Worldknit's question asked as the game
	// began (ADR 0227's 2026-11-30 amendment): some card of the deck the
	// player submitted, which is their card pool on a C2 table, started
	// the game somewhere other than their library or the command zone (a
	// sideboard card that is not a conspiracy, a companion, an Attraction
	// or a sticker sheet). Set as the deal begins
	// (noteCardPoolAtStartLocked) and never again.
	CardPoolOutsideAtStart bool

	// StartingDeckSet says this game's starting deck was set as the deal
	// began (S7-06, starting_deck.go): the cards outside the game were
	// marked Card.NotFromStartingDeck and the "start the game with this
	// in your opening hand" questions were asked. False for a game begun
	// before the stamp, whose provenance is read from the older marks.
	StartingDeckSet bool

	// OpeningHandStarts are the cards the player chose to start the game
	// with in their opening hand (Rift), waiting for the deal; the deal
	// puts them in the hand and draws that many fewer, then clears it.
	OpeningHandStarts []uuid.UUID
	// BeginInGraveyardAsked says this player has been asked, this game,
	// about every card of their deck that may begin the game in their
	// graveyard (Buried Ogre; un_one_offs.go, S7-12). Set as the deal
	// begins, so a deal that waits and comes back does not ask again.
	BeginInGraveyardAsked bool

	// Draft is what this player brings from the draft their deck was
	// drafted in (CR 905.2b, draft_record.go): their draft seat and the
	// values they noted. Nil for a deck that was not drafted, which
	// noted nothing. Set by SetDraftRecord before the game starts.
	Draft *DraftRecord

	// CommanderDamage maps commander INSTANCE ID → total damage that
	// one commander has dealt to this player across the game
	// (CR 903.10a). See the note above the struct.
	//
	// The key is an instance ID, and the total belongs to the
	// commander CARD across every zone change (CR 903.3: the
	// designation "is an attribute of the card itself"; CR 903.10a
	// counts damage "by the same commander"). MoveCard keeps the ID,
	// so a commander that dies, returns to the command zone and is
	// recast keeps accruing toward the same 21. A commander exiled and
	// returned as a new object (CR 400.7) gets a new ID, and
	// resetAsNewObjectLocked moves this entry to it
	// (rekeyCommanderTalliesLocked, ADR 0115 decision 6), so a blink
	// does not start a fresh clock. CommanderCasts is re-keyed with it.
	CommanderDamage map[uuid.UUID]int

	// LifeHistory is the rolling log of every change to Life. Bounded
	// at MaxLifeHistoryEntries; older entries fall off the front. The
	// log is public — life is visible to all opponents in MTG, and the
	// history is a UX affordance, not hidden information.
	LifeHistory []LifeChange

	// TurnsBegun counts the turns this seat has begun — and the turns
	// it WOULD have begun after leaving the game, because the
	// rotation bumps it for every eliminated seat it steps over
	// (CR 800.4k / CR 800.4m).
	//
	// It is the counter an "until your next turn" continuous effect
	// ends on (ADR 0063 Decision 3, #755): `Turn.Round` counts
	// ROUNDS, so all four seats in a Commander game share one number
	// and "your next turn" cannot be expressed with it. Defined by
	// ADR 0059 Decision 1, which reserves the rest of that decision
	// (`Turn.Seq`, `Round`, extra turns) for #753.
	//
	// The starting seat's first turn is stamped by `Start`, because
	// it is the one turn that does not come through the rotation
	// seam.
	TurnsBegun int

	// ExtraTurnsBegun counts the EXTRA turns (CR 500.7) this player has
	// begun this game (#4973, H.M.S. Bounty's "haven't begun an extra
	// turn this game"). Unlike TurnsBegun it counts only turns that
	// really began: a skipped extra turn (CR 614.10a) and a seat stepped
	// over after leaving the game began nothing.
	ExtraTurnsBegun int

	// LifeGainedThisGame is the total life this player has gained over the
	// whole game (CR 119.3): every positive change of their life total,
	// summed by the turn-tally listener as it happens. Flourishing Forces'
	// "for every 3 life you gained this game" (S82 GAP7 f095, #6479). Never
	// reset; additive in the snapshot.
	LifeGainedThisGame int

	// LifeAsTurnBegan is this player's life total as the current turn
	// began (#6164, Sengir, the Dark Baron's "that player's life total as
	// the turn began"), and LifeAsTurnBeganSeq the Turn.Seq it was taken
	// on. Stamped for every player in the game when a turn begins
	// (startTurnLocked); read through LifeAsTurnBeganForEffect, which
	// falls back to the current life when the stamp is not this turn's
	// (a game restored from a file written before the field).
	LifeAsTurnBegan    int
	LifeAsTurnBeganSeq int

	// UntappedLandsAsTurnBegan is how many untapped lands this player
	// controlled as the current turn began, before the untap step (S82 OLD
	// b900, Power Surge's "the number of untapped lands they controlled at
	// the beginning of this turn"), and UntappedLandsAsTurnBeganSeq the
	// Turn.Seq it was taken on. Stamped with LifeAsTurnBegan; read through
	// UntappedLandsAsTurnBeganForEffect.
	UntappedLandsAsTurnBegan    int
	UntappedLandsAsTurnBeganSeq int

	// ManaCounterPoolSpent is how much of The Snapstone Wielder's pool
	// (mana_counter_pool.go, S82 GAP12) this player has spent in the turn
	// whose Turn.Seq is ManaCounterPoolSpentSeq. Another turn's stamp is a
	// pool untouched this turn, so nothing resets it.
	ManaCounterPoolSpent    int
	ManaCounterPoolSpentSeq int

	// UpkeepsBegun counts the upkeep steps this player has begun
	// (ADR 0108 §5, #1888). It goes up by one as the step begins,
	// before any "at the beginning of your upkeep" trigger is checked,
	// so a trigger that reads it during its own upkeep reads the
	// upkeep it is in. A skipped upkeep is never begun and is not
	// counted (CR 702.30a's "your last upkeep" is the last one you
	// had). Card.ControlledSinceUpkeep is stamped from it.
	UpkeepsBegun int

	// EndStepTurn is the value of TurnsBegun at which this player's most
	// recent END STEP began (#2385). A turn that is ended (CR 724.1)
	// skips its end step, so it never stamps this: "until your next end
	// step" (UntilYourNextEndStep) reads it to tell a turn that reached
	// its end step from one that did not, and the window then lasts to
	// the player's next real end step (CR 611.2b: it ends as that step
	// BEGINS, and an ended turn's end step never begins, CR 724.1d).
	EndStepTurn int

	// LastTurnAttacks is every attack this player's creatures declared
	// during the last turn this player took (ADR 0108 §6, #1882, CR
	// 508.1): "if it attacked during your last turn" (Goblin Rock Sled,
	// Giant Turtle, Tangle Kelp), "if a player attacked you during
	// their last turn" (Avenge, O-Kagachi). It is TurnTally.Attacks of
	// that turn, copied here as the turn ended and kept until this
	// player's next turn ends, so it survives the tally's reset. Empty
	// is a real answer: the last turn had no attacks. Read through
	// AttackedDuringControllersLastTurn and AttackedYouDuringTheirLastTurn.
	LastTurnAttacks []AttackRecord

	// CombatAttacks and LastCombatAttacks are what this player's
	// creatures declared as attackers in the combat phase in progress and
	// in the combat phase before it (last_combat_attacks.go, Territorial
	// Hellkite's "didn't attack during your last combat"). The first
	// becomes the second as each of the player's combat phases begins.
	// Read through PlayersAttackedDuringLastCombatForEffect.
	CombatAttacks     []AttackRecord
	LastCombatAttacks []AttackRecord

	// CombatModes and LastCombatModes are the options each ability with
	// "choose one that wasn't chosen during your last combat" chose in
	// this player's combat phase in progress and in the one before it
	// (ModeMemoryLastCombat, S8-27), keyed by ObjectTallyKey. They rotate
	// with CombatAttacks as each of the player's combat phases begins.
	CombatModes     map[string][]int
	LastCombatModes map[string][]int

	// LastTurnCastOrPut is whether this player cast a spell or put a
	// nontoken permanent onto the battlefield during the last turn they
	// took (#1997, last_turn_actions.go): Arboria's "unless that player
	// cast a spell or put a nontoken permanent onto the battlefield
	// during their last turn". Written as each of their turns ends, from
	// that turn's CastTally and PlayerTurnTally.NontokenPermanentsPut,
	// and kept until their next turn ends. False before their first
	// turn. Read through CastOrPutDuringLastTurnForEffect.
	LastTurnCastOrPut bool

	// DrewLastTurn is whether this player drew a card during the last
	// turn taken, whoever's turn it was (Mine Is the Only Truth's "if
	// you drew a card last turn", archenemy_sources_f215.go). Written for
	// every seat as each turn ends, from that turn's DrawnThisTurn. Read
	// through DrewACardLastTurnForEffect.
	DrewLastTurn bool

	// LastTurnLandsEntered and LastTurnCardsDrawn are how many lands entered
	// the battlefield under this player's control and how many cards they
	// drew during the last turn THEY took (Simic, Value Engine's "than an
	// opponent had enter during their last turn" and "than an opponent drew
	// on their last turn", S8-30, last_turn_lands_draws.go). Written as each
	// of their turns ends, from that turn's PlayerTurnTally, and kept until
	// their next turn ends. Zero before their first turn; TurnsBegun tells
	// that apart.
	LastTurnLandsEntered int
	LastTurnCardsDrawn   int

	// CombatDamagedSinceLastTurn is whether this player has been dealt
	// combat damage since the last turn they took ended (#5652,
	// since_last_turn.go): Marchesa, Resolute Monarch's "if you haven't
	// been dealt combat damage since your last turn". Set as combat
	// damage is dealt to them, cleared as each of their turns ends.
	// Read through DealtCombatDamageSinceLastTurnForEffect.
	CombatDamagedSinceLastTurn bool
	// LifeLostSinceTurnOf maps a player's ID to the life this player has
	// lost since that player's last turn ended (#7943,
	// since_last_turn.go): the sum the per-turn tally's LifeLost counts,
	// kept across turns. A player's entry is dropped from every seat as
	// each of their turns ends; before their first turn it counts from
	// the start of the game. So every seat's entry for one player covers
	// the same span, that player's "this round", and the heuristic bot
	// reads its own entry on each opponent to spread its attacks
	// (Config.SpreadAttacks).
	LifeLostSinceTurnOf map[uuid.UUID]int

	// Eliminated is set when the player leaves the game: a concession,
	// a state-based loss or an effect loss (ADR 0057, game_end.go). An
	// eliminated player still occupies their seat for spectating. The
	// game ends when one non-eliminated seat or none remains — or when
	// an effect wins it (CR 104.2b), which eliminates nobody.
	Eliminated bool

	// LossCause is why the player left (#4879): the LossCause
	// leaveGameLocked was given, written once with Eliminated and never
	// cleared. Empty while they play, and on a player restored from a
	// snapshot written before the field (they left for a reason no one
	// recorded). The seat view forwards it, so a client can tell a
	// player who was decked (LossEmptyDraw) from one who lost to life
	// on any frame, a reload included.
	LossCause LossCause

	// FinalBoard is what the player had when they left the game (#4912,
	// final_board.go): their battlefield, hand, graveyard, exile and
	// command zone as plain data, written once by leaveGameLocked before
	// CR 800.4a takes their objects out of the game, and never changed.
	// Nil while they play. The seat view sends it to everyone.
	FinalBoard *FinalBoard

	// DepartedPermanents is what the player controlled on the battlefield
	// when they left the game (#6123, departed_permanents.go): each
	// permanent as a token copy would copy it (CR 707.2, its copiable
	// values then) and the card types it had (CR 608.2h, last-known
	// information), written once by leaveGameLocked before CR 800.4a takes
	// their objects out of the game, and never changed. Leaving the game is
	// not a zone change, so no last-known record of the battlefield object
	// survives it; this is the one record of "each artifact and creature
	// they controlled" (Miss Highwater). Nil while they play.
	DepartedPermanents []DepartedPermanent

	// Removed is set when an admin removed this seat from a game that
	// had started (#3093, ADR 0060's 2026-10-12 amendment). The player
	// left through Concede, so Eliminated is true as well; Removed is
	// what tells the lobby that the SEAT was taken away rather than
	// given up, which is the difference between a conceded player who
	// may keep spectating their own table and one whose session is
	// refused. Never cleared. It does not ride the wire.
	Removed bool

	// HandKept is true once the player has committed to their opening
	// hand. False during the mulligan-decision window between Start
	// and the first turn-1 action. Mulligan resets it to false (the
	// player must commit again after redrawing); KeepHand sets it to
	// true. Game.MulligansOpen flips false once every seated player
	// has KeptHand. Added in S08.
	HandKept bool

	// MulliganDecided is true once this seat has answered keep or
	// mulligan in the current round of the opening-hand decisions
	// (CR 103.5, #2237). Cleared for the seats that mulliganed when a
	// round ends; see mulligan_order.go.
	MulliganDecided bool

	// TriggerOrder is this seat's trigger-order preference (#1968,
	// replacing #1530's always-ask flag; ADR 0018's #1968 amendment):
	// when_it_matters (the zero value) lets seatNeedsTriggerOrder skip
	// the CR 603.3b prompt for a batch whose order cannot change the
	// game, always asks for every batch of two or more, and never asks,
	// putting the batch on the stack in the order it was collected.
	// Server-held so the skip decision, which only the server makes, can
	// read it; the client re-sends its local setting whenever the seat's
	// view disagrees. Survives undo (RestoreFrom carries it forward) and
	// the snapshot. A bot seat never sets it.
	TriggerOrder TriggerOrderMode

	// AutoAnswers is this seat's standing answers to repeated prompts
	// (ADR 0127 §3), by key (PendingChoice.AutoAnswerKey). Ask is the
	// absence of a key. Set only by set_auto_answers, which replaces
	// the whole map and mints no undo entry; RestoreFrom carries it
	// across an undo, like TriggerOrder. Always empty for a bot
	// seat. Server-held so the server can answer while the player's
	// browser is closed.
	AutoAnswers map[string]AutoAnswer

	// TriggerOrderMemory is this seat's remembered trigger orders (ADR
	// 0018's eighth amendment, #3016): a ranking of rows per batch,
	// filed under the trigger-order prompt's AutoAnswerKey, at most
	// MaxTriggerOrderMemory of them. Unlike AutoAnswers it is game
	// state, not a setting: it is written by the commit that answered
	// the prompt, so undoing that commit takes it back, and RestoreFrom
	// does not carry it. Always empty for a bot seat.
	TriggerOrderMemory map[string]RememberedTriggerOrder

	// MulligansTaken is the count of Mulligan calls this player has
	// made in the current opening-hand window. Reset at Start. The UI
	// shows it, and it is what the London mulligan's bottom count is
	// read from (MulliganBottomCountLocked, ADR 0168).
	MulligansTaken int

	// mulliganBottoming is true from this player's keep until the cards
	// the London mulligan owes are on the bottom of its library (ADR
	// 0168 decision 4): the window does not close while it is set. Written
	// to a restore point (playerSnapshot.MulliganBottoming, #4301): the
	// bottoming prompts are keyed, so a table waiting on them is one.
	mulliganBottoming bool

	// DeckImported is true once the player has had a real deck
	// installed via ReplaceDeck. False after AddPlayer (which only
	// installs a 1-card placeholder commander so the seat is real).
	// The in-game deck-import modal in Game.svelte (S08.5 wave 1)
	// uses this to distinguish "fresh invitee with placeholder" from
	// "imported and ready to play" — a card-count check is unreliable
	// because the placeholder also produces non-zero library counts.
	DeckImported bool

	// UndosRemaining is how many undos this player can still spend in
	// the current turn. Refreshed to Game.Settings.UndoLimit on entering this
	// player's untap step. Decremented per successful undo. Added in
	// S11 alongside the per-caller undo gate.
	UndosRemaining int

	// Discord identity metadata (S12.5). Populated on AddPlayer when
	// the seat is claimed via the OAuth flow; zero values for seats
	// claimed via the manual-name form. Exposed through PlayerView so
	// the client can render the avatar + display name without holding
	// the lobby SeatInfo.
	DiscordID         string
	DiscordAvatarHash string
	DisplayName       string

	// IsBot marks a seat driven by an aiseat runner rather than a
	// WebSocket client; BotTier names its policy tier ("random",
	// "heuristic", …) and BotDeck the curated deck it was seated
	// with (empty for a raw decklist). Set by Game.SetBot at seat
	// time and exposed through PlayerView so the client can render
	// the BOT chip. Carried in the snapshot, which is what makes a
	// bot seat survive a deploy: the lobby's restore path reads
	// these back and relaunches the runner. Added in S31 sub-PR 4.
	IsBot   bool
	BotTier string
	BotDeck string

	// Agent marks a seat played by an AI agent through an MCP client
	// on someone's own machine (ADR 0122 §7): a guest seat whose
	// client declared itself at join. AgentClient is the MCP client's
	// name as declared ("claude-code", "codex", or "unknown"). Set by
	// Game.SetAgent when the seat is claimed, before anyone can see
	// it, and NEVER cleared: no route, action, setting, reclaim or
	// restore writes false here, so a seat that joined as an agent
	// cannot later pass as a person. TestAgentBadgeHasNoClearingWriter
	// holds every writer to that. Carried in the snapshot and exposed
	// through PlayerView. A seat is a bot, an agent or neither, never
	// both.
	Agent       bool
	AgentClient string

	// AttemptedEmptyDraw records the one fact CR 704.5b reads: this
	// player has attempted to draw a card from an empty library since
	// the last state-based-action check. The SBA loop eliminates a
	// player with it set unless a "can't lose the game" gate stops
	// the loss. Set by actuallyDrawCardLocked (every draw path: the
	// draw step, the DrawCard action, draw effects) when PopTop
	// returns ErrZoneEmpty, and that is its only writer. A mill, an
	// "exile the top N" or any other run off the bottom of the
	// library never sets it (CR 701.17b, #767).
	//
	// CLEARED ON EVERY SBA PASS, gated or not (ADR 0057 Decision 2):
	// CR 704.5b reads only draws "since the last time state-based
	// actions were checked", so a flag left set under a Platinum
	// Angel would kill the player the moment the Angel left, long
	// after the draw.
	//
	// Named LosesAtNextSBA until ADR 0057 sub-PR 1; the JSON tag
	// keeps the old name so snapshots need no schema bump. Added in
	// S13.1.
	AttemptedEmptyDraw bool

	// CommanderCasts tracks the per-commander cast count from the
	// command zone for the Commander tax (CR 903.8 — each cast costs
	// {2} more for every previous cast). Keyed by the commander's
	// instance ID so partner-pair players get independent counters
	// (the pre-S13.1 per-opponent CommanderDamage map collapsed
	// partners; this fixes that for the cast-tax half — the damage
	// half is sub-PR-deferred until the partner-pair playtest demands
	// it). A blink's new instance ID inherits the count
	// (rekeyCommanderTalliesLocked, ADR 0115 decision 6, CR 903.3).
	// Surfaced on the wire so clients can render "+0 / +2 / +4"
	// next to the commander tile. Sandbox: the engine doesn't enforce
	// the mana cost — players track mana on paper / in their head.
	// Added in S13.1.
	CommanderCasts map[uuid.UUID]int

	// SignatureSpellOathbreakers pairs a partner Oathbreaker deck's
	// signature spells with their Oathbreakers (#8561, ADR 0249 §8):
	// spell instance ID to Oathbreaker instance ID. Nil for a player with
	// one Oathbreaker, and at every other table. Written as the game
	// begins (pairSignatureSpellsLocked), re-keyed with CommanderCasts
	// when either card becomes a new object, and read by the signature
	// spell's cast gate.
	SignatureSpellOathbreakers map[uuid.UUID]uuid.UUID

	// FirstSpellCast is the first spell this player cast this game, as
	// the object it was on the stack (CR 400.7): First Contact's "if
	// this spell is the first spell you've cast this game". Stamped once
	// in CastSpell, as the cast completes (CR 601.2i); a copy is not
	// cast (CR 707.10) and never stamps it. The zero ref is "no spell
	// cast yet". Additive within the snapshot version (#4973).
	FirstSpellCast ObjectRef

	// NonDeckSpellsCast is how many spells this player has
	// cast this game that were not from their starting deck (S82 GAP7
	// batch f191, #6479; Echogoyfs' actualize: "the number of spells
	// you've cast this game that weren't from your starting deck").
	// Counted once as each cast completes (CR 601.2i), by the
	// provenance of S7-06 (FromStartingDeckOf): a conjured card, a card
	// brought in from outside the game and another player's card
	// count; a copy is not cast (CR 707.10). It only climbs.
	// Additive within the snapshot version.
	NonDeckSpellsCast int

	// Counters is the per-player named counter map (S13.2 — poison,
	// energy, experience, rad, plus any homebrew). Distinct from the
	// per-card Card.Counters map. The legacy single-int Player.Poison
	// and Player.Energy fields are kept in sync via SetPoison /
	// SetEnergy / AddPlayerCounter so the older actions and the SBA
	// loop see consistent values; new code should prefer Counters.
	// Zero-valued entries are removed to keep the map sparse on the
	// wire.
	Counters map[string]int

	// MaxHandSize is the player's own maximum-hand-size GRANT
	// (CR 402.2): DefaultMaxHandSize (7) for none; NoMaxHandSize (-1)
	// for "you have no maximum hand size for the rest of the game"
	// (Finale of Revelation), or a number the sandbox
	// set_max_hand_size action wrote. Permanents' statics are never
	// written here; EffectiveMaxHandSizeLocked folds them with this
	// grant in timestamp order (max_hand_size.go). Added in S13.4.
	MaxHandSize int

	// MaxHandSizeAt is the grant's CR 613.7b timestamp: when the spell
	// or action that wrote MaxHandSize did so, from the clock that
	// stamps battlefield entries (ADR 0113 §3 decision 3). Zero on a
	// grant restored from a file written before the field existed,
	// which sorts it first.
	MaxHandSizeAt int64

	// LandDropsPerTurn is the player's BASE land-play allowance
	// (CR 305.2). DefaultLandDropsPerTurn (1) on every freshly seated
	// player. Permanents that grant additional land plays are NOT
	// written here — they are derived from the battlefield, so two of
	// them compose and one leaving doesn't strand the other's grant;
	// see land_drops.go. Added in #500.
	//
	// A pre-#500 snapshot has no value for this, and 0 would restore
	// a table where nobody may ever play a land, so restorePlayer
	// treats a non-positive restored value as the default.
	LandDropsPerTurn int

	// ManaPool holds the player's currently-floating mana tokens.
	// Slice (not multiset) to preserve insertion order for the S15
	// auto-tapper preview + S17+ filter-land sub-payment routing.
	// Cleared at every step boundary by the step-change hook
	// (CR 106.4). Added in S15 sub-PR 2.
	ManaPool ManaPool

	// CastPermissions are the granted cast and play permissions this
	// player currently holds — "you may cast that card", flashback
	// given to one card by Snapcaster, a set of cards locked by Past
	// in Flames (ADR 0066, cast_permission.go).
	//
	// Per PLAYER rather than per card, because a permission names a
	// player who is often not the card's owner and, for a standing
	// rule, names no fixed card at all. STANDING permissions
	// (Underworld Breach, Bolas's Citadel) are NOT here: they are
	// derived from the battlefield on every query, so two sources
	// compose and one leaving cannot revoke the other's grant — the
	// same argument land_drops.go makes about Exploration.
	//
	// Swept at the cleanup step and at the beginning of a turn, for
	// hygiene only (sweepCastPermissionsLocked): a permission whose
	// CR 611.2 duration has run out, or whose named objects have
	// moved on, is already refused by CastPermissionActiveForEffect
	// and NamesCard.
	CastPermissions []CastPermission

	// Statics are the abilities this PLAYER has that were GRANTED
	// for a duration — "you gain protection from everything until
	// your next turn" (Teferi's Protection, The One Ring). CR 702.16i
	// and CR 702.11d; ADR 0072's 2026-09-22 amendment, #1197.
	//
	// The ability slice docs/engine-seams.md said a Player did not
	// carry, and modelled on CastPermissions directly above: plain
	// data with no closure, carrying a CR 611.2 Duration, swept
	// through the same durationExpiredLocked, cloned by value and
	// mirrored into the snapshot rather than rebuilt.
	//
	// DERIVED abilities are NOT here. A permanent's printed "you have
	// hexproof" (Leyline of Sanctity, Aegis of the Gods) is read off
	// the battlefield on every query, so two of them compose and one
	// leaving cannot revoke the other's grant — the same argument
	// CastPermissions makes about STANDING permissions, and
	// land_drops.go about Exploration.
	//
	// Swept at the cleanup step and at the beginning of a turn for
	// hygiene only (sweepPlayerStaticsLocked): an entry whose
	// duration has run out is already refused by the reader.
	// See player_statics.go.
	Statics []PlayerStatic

	// CitysBlessing is the city's blessing (CR 702.131c): a player
	// designation, earned by ascend and kept for the rest of the game.
	// Nothing clears it; not the ascend permanent leaving, not the
	// permanent count falling below ten. Written only by
	// grantCitysBlessingLocked (citys_blessing.go, ADR 0096's 2026-10-08
	// amendment, #2696). Carried by Clone, the snapshot and undo, and
	// public on the wire.
	CitysBlessing bool

	// EnduringStory is the enduring story (CR 702.195b): a player
	// designation, earned by storied and kept for the rest of the game,
	// exactly as the city's blessing above is. Written only by
	// grantEnduringStoryLocked (enduring_story.go, ADR 0096's 2026-10-29
	// amendment, #4475). Carried by Clone, the snapshot and undo, and
	// public on the wire.
	EnduringStory bool

	// TokensAreCards is Claire D'Loon's "for the rest of the game, tokens you
	// own become cards that are still tokens" (token_card_owner.go, S82 GAP7
	// f177, #6479). A token this player owns that is in a zone other than the
	// battlefield is then made a token card instead of ceasing to exist
	// (CR 704.5d). Carried by Clone, the snapshot and undo.
	TokensAreCards bool

	// Dungeon is the dungeon card this player owns in the command zone
	// and the room their venture marker is in (CR 309.4), nil when they
	// own none. Written only by dungeon.go (enterDungeonLocked,
	// moveVentureMarkerLocked, completeDungeonLocked). Public: a dungeon
	// card and its marker are face up in the command zone. ADR 0203.
	Dungeon *DungeonState

	// CompletedDungeons are the dungeons this player has completed this
	// game (CR 309.7), by key, in the order completed. "If you've
	// completed a dungeon" reads its length; "if you haven't completed
	// Tomb of Annihilation" reads its keys. Written only by
	// completeDungeonLocked. ADR 0203.
	CompletedDungeons []string

	// LostToSinceLastWin is C2's own game history for this seat's person
	// as the table started (S7-30, owner answer Q14 (a), prior_games.go):
	// for each opponent at this table, by player ID, how many games this
	// person lost to that opponent's person since they last won a game
	// against them. Written only by SetPriorGames, before Start; nil for a
	// guest, a bot or a table with no history. Plain data.
	LostToSinceLastWin map[uuid.UUID]int

	// GamesWonOn is the rest of that history (S8-33, Q14 (a),
	// prior_games.go): by UTC calendar day ("2006-01-02"), how many
	// games this seat's person had won that day when the table started.
	// Written only by SetGamesWonOn, before Start; nil for a guest, a
	// bot or a table with no history. Plain data.
	GamesWonOn map[string]int
}

// newPlayer constructs a player with empty zones and their starting
// life total. The library is populated and shuffled by the Game when
// the game starts.
func newPlayer(name string, seat int) *Player {
	return newPlayerWithID(uuid.New(), name, seat)
}

// newPlayerWithID is newPlayer for a player whose ID is already fixed:
// the same player beginning a restarted game (CR 727, restart.go).
func newPlayerWithID(id uuid.UUID, name string, seat int) *Player {
	p := &Player{
		ID:               id,
		Name:             name,
		Seat:             seat,
		Life:             StartingLife,
		CommanderDamage:  make(map[uuid.UUID]int),
		CommanderCasts:   make(map[uuid.UUID]int),
		MaxHandSize:      DefaultMaxHandSize,
		LandDropsPerTurn: DefaultLandDropsPerTurn,
	}
	p.Library = newZone(ZoneLibrary, id)
	p.Hand = newZone(ZoneHand, id)
	p.Graveyard = newZone(ZoneGraveyard, id)
	p.Command = newZone(ZoneCommand, id)
	p.Emblems = newZone(ZoneCommand, id)
	return p
}

// ChangeLife mutates life total by delta (positive for gain, negative
// for loss), records a LifeHistory entry stamped at time.Now().UTC()
// and with the next per-player Seq, and returns the new total. A delta
// of 0 is a no-op — no history entry is recorded so the log isn't
// polluted by accidental clicks.
func (p *Player) ChangeLife(delta int) int {
	if delta == 0 {
		return p.Life
	}
	p.Life += delta
	p.LifeHistory = append(p.LifeHistory, LifeChange{
		Delta:    delta,
		NewTotal: p.Life,
		At:       time.Now().UTC(),
		Seq:      p.nextLifeSeq(),
	})
	if len(p.LifeHistory) > MaxLifeHistoryEntries {
		// Trim by copying the tail forward so the underlying array
		// doesn't grow without bound across a long game.
		dropped := len(p.LifeHistory) - MaxLifeHistoryEntries
		p.LifeHistory = append(p.LifeHistory[:0], p.LifeHistory[dropped:]...)
	}
	return p.Life
}

// nextLifeSeq is the Seq the next LifeHistory entry gets: one past the
// newest entry still in the log. Trimming only ever drops from the
// FRONT, so the newest entry is always present and the counter keeps
// climbing after the log stops growing. An empty log starts at 1; zero
// is the un-stamped sentinel, which is also what a pre-#703 snapshot's
// entries decode as (they then all read as "older than anything new",
// which is exactly right).
func (p *Player) nextLifeSeq() uint64 {
	if n := len(p.LifeHistory); n > 0 {
		return p.LifeHistory[n-1].Seq + 1
	}
	return 1
}

// RecordCommanderDamage adds damage dealt to this player by one
// commander, identified by its card INSTANCE ID. Cumulative across
// the game; returns the new running total for that commander.
func (p *Player) RecordCommanderDamage(fromCommander uuid.UUID, amount int) int {
	if amount < 0 {
		amount = 0
	}
	p.CommanderDamage[fromCommander] += amount
	return p.CommanderDamage[fromCommander]
}

// IsDeadByCommanderDamage reports whether any SINGLE commander has
// dealt `lethal` or more damage to this player (CR 903.10a; 21 by
// default, the table's Settings.CommanderDamage in a game). Totals are
// never summed across commanders — two partners at 15 apiece is 30
// damage and not a loss.
func (p *Player) IsDeadByCommanderDamage(lethal int) bool {
	for _, d := range p.CommanderDamage {
		if d >= lethal {
			return true
		}
	}
	return false
}
