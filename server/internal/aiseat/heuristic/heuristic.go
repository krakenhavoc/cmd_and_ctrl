// Package heuristic is the rule-based aiseat.Policy: ADR 0033's
// Layer B, the `heuristic` tier on its own, and the fallback under
// every model failure the later tiers can produce. It has to stand
// alone, so it does: no network, no model, no randomness, no state
// carried between games.
//
// # The type gate
//
// This package must never import internal/game, and neither must any
// other policy package under aiseat/. That is ADR 0033 §3's hidden-
// information guarantee, and it is structural rather than a matter of
// discipline: a policy that has no handle on the engine physically
// cannot read an opponent's hand. Everything here reads
// protocol.GameView — the seat's own filtered projection, byte-
// identical to what a human client in this seat receives — and
// []legal.Move, the closed list of things the seat may do. The ban is
// enforced by TestPolicyPackagesDoNotImportGame in imports_test.go,
// which walks every package under aiseat/ and fails the build on a
// direct internal/game import.
//
// # What it is for
//
// The bar is Forge's, stated in ADR 0033 and the S31 issue: makes
// legal moves, makes locally-sensible decisions, doesn't deadlock,
// uses removal on threats. It is not tournament strength and is not
// trying to be. Play quality here is capped by catalog coverage, not
// by the policy.
//
// # Shape of a decision
//
//	Decide
//	 ├─ nothing to decide (0 or 1 moves)            → take it
//	 ├─ mulligan window                             → keep on a
//	 │                                                castable hand
//	 ├─ a pending choice is owed                    → choices.go
//	 ├─ blocks are on offer                         → combat.go
//	 ├─ attacks are on offer                        → combat.go
//	 └─ otherwise                                   → price every move
//	                                                  against passing
package heuristic

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// Config tunes the policy on top of the evaluation Weights. The zero
// value is not usable; DefaultConfig is, and New uses it.
type Config struct {
	// OrderLandDrops prefers a land that unlocks a printed mana cost,
	// and puts a bounce land last when no other land can return (#4317).
	OrderLandDrops bool
	// LandDropByTurnMana prices the land drop against this turn's mana
	// (#6625, land_tempo.go): a land that gives no mana this turn (a
	// tapland, a declined shockland, Evolving Wilds) goes first when the
	// untapped one would unlock nothing, and a bounce land waits for the
	// casts that need the land it would return. Off in BaselineConfig and
	// the arena's `heuristic-nolandtempo`.
	LandDropByTurnMana bool
	// LandDropColours breaks the tie between land drops by the colours
	// the hand and commander ask for (#6654, land_order.go): the land
	// that makes a colour still short first, a coloured land over a
	// colourless one, a land whose mana costs no life over one whose
	// does. A tie-break under the sequencing prices, needing
	// OrderLandDrops. Off in BaselineConfig and the arena's
	// `heuristic-nolandcolours`.
	LandDropColours bool
	// LandDropReadsText prices a land drop by what its rows' labels say
	// it does (#6900, land_text.go): Exotic Orchard's colours from the
	// opponents' lands, City of Brass's and a painland's damage like a
	// life cost, and Bojuka Bog by the graveyard it exiles. Needs
	// LandDropColours. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-nolandtext`.
	LandDropReadsText bool
	// HoldExileLand (#8031, exile_land_hold.go) keeps a land whose entry
	// exiles a target player's graveyard (Bojuka Bog) in hand while an
	// opponent shows a reanimation engine, another land is in hand and no
	// opposing graveyard is worth exiling yet: the drop pays
	// exileLandHoldCost. Needs LandDropReadsText. Off (the
	// baseline) Bog is priced as any tapped land and was played on turn 1
	// into four empty graveyards.
	HoldExileLand bool
	// CheckLandEntry reads a checkland's "enters tapped unless you
	// control an Island or a Swamp" (purpose land_entry_unless_land_types,
	// #6775) as untapped while the bot controls a land of one of those
	// types and tapped otherwise, and a slowland's "unless you control
	// two or more other lands" (land_entry_other_lands_at_least) by the
	// bot's land count, needing LandDropColours. Off, the
	// entry was unknown, so the land order took Drowned Catacomb over an
	// Island on the colour tie-break and it entered tapped. Off is the
	// arena's `heuristic-nocheckland`.
	CheckLandEntry bool
	// IdleTaplandBeforeShock plays a land that only ever enters tapped
	// before a shockland on a turn whose mana buys nothing (#6776,
	// land_tempo.go's shockOverTapland), needing LandDropByTurnMana.
	// Off is the arena's `heuristic-shockfirst`: the shockland went in
	// tapped on the colour tie-break, and the tapland cost next turn's
	// mana.
	IdleTaplandBeforeShock bool
	// LandDropBySpend prices a land drop by the castable plays it leaves
	// this turn (#6765, land_spend.go): an untapped land that lets more
	// mana value be cast together counts as unlocking a cast, a tapland
	// is played as idle only when no untapped land on offer buys a play,
	// and a fetch whose land enters tapped is the slow alternative an
	// unlocking land goes before. Needs LandDropByTurnMana. Off is the
	// arena's `heuristic-landspendoff`.
	LandDropBySpend bool
	// LandDropTwoTurns plays a tapped land now, over an untapped land
	// that buys a play, when the tapped land now and the untapped one
	// next turn spend as much mana value over the two turns as the other
	// order and cast the commander a turn earlier (land_two_turns.go,
	// #6765): Myriad Landscape on turn 2 puts Adeline on curve on turn 3. Off (BaselineConfig and
	// the arena's `heuristic-landoneturn`) prices this turn alone.
	LandDropTwoTurns bool
	// LandTwoTurnsOneMana keeps LandDropTwoTurns' tapped land for later
	// when, at the same mana value over the two turns, it would cost this
	// turn's casts more than the one mana a tapped land costs
	// (land_two_turns.go, #6765). Off (the baseline) the commander a turn
	// earlier outweighs any smaller spend this turn.
	LandTwoTurnsOneMana bool
	// PainlessLandBeforeShock plays an untapped land that buys a play this
	// turn before a shockland on offer whose mana, its life paid, spends
	// no more, when a tapped shockland would cost the turn more than one
	// mana (land_shock_life.go, #6765). Off (the baseline) the two tie and
	// the shockland's second colour decides.
	PainlessLandBeforeShock bool
	// LandSpendRocks counts, in the land drop's spend search
	// (land_spend.go, land_two_turns.go), a mana permanent cast this turn
	// as a source for the spells after it (castAddsMana: a Signet, a
	// Talisman, Arcane Signet), and a land's declared trigger_adds mana
	// (Wolfwillow Haven's extra {G}), #7050. Bello's deck on turn 3 played
	// Temple of Abandon because the Forest beside it "bought nothing",
	// while Forest, Gruul Signet and Bello off the Signet was the line.
	// Off, the arena's `heuristic-nolandspendrocks`, the search reads
	// only the mana on the battlefield, as before. On in DefaultConfig;
	// off in BaselineConfig.
	LandSpendRocks bool
	// BattleLandEntry reads a battle land's "enters tapped unless you
	// control two or more basic lands" (purpose
	// land_entry_basics_at_least, #6765) by the bot's basics, needing
	// LandDropColours. Off, the entry was unknown and Prairie Stream
	// went in tapped beside one basic over the basic that cast a
	// five-drop. Off (with LandSpellNeedsTarget) is the arena's
	// `heuristic-nolandfacts`.
	BattleLandEntry bool
	// LandSpellNeedsTarget leaves out of the land drop's pricing a hand
	// spell whose every target clause has no legal target now (#6625,
	// legal_targets empty): an Infernal Grasp with no creature on the
	// table buys no play, so the untapped Swamp is not played over
	// Bojuka Bog for it. A counterspell's empty stack is not that: it
	// is held up for a spell to come. Off (with BattleLandEntry) is
	// the arena's `heuristic-nolandfacts`.
	LandSpellNeedsTarget bool

	Weights Weights

	// PassThreshold is how much better than passing a move has to
	// be before the bot takes it in its own main phase. Small and
	// positive: the bot should act, but not for nothing.
	PassThreshold float64
	// InstantThreshold is the same bar outside a sorcery-speed
	// window. Higher, because holding an instant is a real option
	// and a bot that fires its removal at the first legal moment is
	// the classic rule-based-AI tell.
	InstantThreshold float64

	// LeftoverWindows turns on ADR 0126 §5's two windows: the bot's
	// own last main phase and the end step of the seat whose turn
	// comes just before the bot's, each with an empty stack. Mana
	// empties between steps and a tapped permanent untaps in its
	// controller's untap step, so in those windows a move that costs
	// only mana and taps spends nothing the bot would otherwise keep,
	// and it needs to clear only LeftoverThreshold. Off (the zero
	// value) is the pre-S66 heuristic.
	LeftoverWindows bool
	// LeftoverThreshold is the bar a mana-and-taps move clears in one
	// of the two windows (ADR 0126 §5), in place of PassThreshold or
	// InstantThreshold. A move that also costs life, a sacrifice, a
	// discard, another card or a counter keeps the normal bar. Read
	// only while LeftoverWindows is on, and only when it is LOWER than
	// the normal bar.
	LeftoverThreshold float64
	// SpellFloor is the least an untargeted instant or sorcery is worth
	// once it resolves (ADR 0126 §5): a spell whose effect the wire does
	// not carry is priced as a card that replaces itself and does a
	// little more. Just above Weights.Hand, so the cast clears
	// LeftoverThreshold and stays below PassThreshold: cheap spells fill
	// the leftover windows and never crowd out development in the first
	// main phase. A targeted spell is priced by its targets instead
	// (InstantThreshold's "hold it" is unchanged outside the windows,
	// ADR 0126 Out of scope), and an unimplemented card gets no floor.
	// Zero is off, the pre-S66 heuristic.
	SpellFloor float64
	// TapByTiming prices tapping one of the bot's untapped creatures by
	// when it happens (ADR 0126 §5): nothing in the end step just before
	// the bot's turn, because the creature untaps before any opponent
	// attacks; the blocker plus the attack it gives up in the bot's own
	// first main phase, for a creature that could attack, priced as
	// station already prices it; and the flat blocker price elsewhere.
	// Off (the zero value) is the pre-S66 flat price everywhere.
	TapByTiming bool
	// WaitForMain holds an instant-speed cast in the bot's own upkeep and
	// draw step, with an empty stack, for its first main phase (ADR 0126's
	// amendment of 2026-10-12, the owner's gate on #2457, waitmain.go).
	// Mana tapped there is the mana the main phases would have had, and
	// the same cast is still on offer in the main phase, beside every
	// sorcery-speed use of that mana. Off (the zero value) casts it there
	// whenever it clears InstantThreshold.
	WaitForMain bool
	// ActivationsWaitForMain extends WaitForMain to an activated ability
	// that costs mana (waitmain.go, #6700): Treasure Vault and Academy
	// Ruins in the bot's own upkeep spent the main phase's mana. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-upkeepactivations`.
	ActivationsWaitForMain bool
	// WaitForMainFromHand extends WaitForMain to the plays from hand that
	// cost mana and that it did not see (waitmain_hand.go, #6700): a cast
	// another permanent lets the bot make at instant speed, and cycling
	// or channel. It also lets go of a miracle cast and an upkeep-only
	// activation, which the main phase would not offer. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:WaitForMainFromHand`.
	WaitForMainFromHand bool
	// CountActivationsWaitForMain extends WaitForMain to a free activation
	// whose count reads a creature subtype the bot controls (Krenko, Mob
	// Boss's `tokens_per_controlled`): in the upkeep, before the draw, and
	// while the hand holds a creature card of it the bot can cast this
	// turn (waitmain_count.go, #8067). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:CountActivationsWaitForMain`.
	CountActivationsWaitForMain bool
	// WaitPastTriggers holds WaitForMain's casts and activations in the
	// bot's own upkeep and draw step when the stack holds only triggered
	// abilities that target nothing, as with an empty stack (waitmain.go,
	// #6719). Off (BaselineConfig and the arena's
	// `heuristic-answerstriggers`) such a stack is a window to cast in, as
	// before.
	WaitPastTriggers bool
	// WaitPastGoadEnds reads the legacy "goad — the goad ends" trigger
	// (goad_ends.go, #7535) as a trigger that targets nothing for
	// WaitPastTriggers (waitmain.go, #8147): it does nothing, and the
	// creatures it lists are no targets (CR 115.1). Laser Screwdriver
	// paid {3} to goad in the bot's own upkeep above two of them and
	// stranded Gisela in the main phase. On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:WaitPastGoadEnds`.
	WaitPastGoadEnds bool
	// PunisherPickAtBest moves #6626's upkeep removal of a draw punisher
	// to the same card's best pick when that pick is priced more than
	// HeldPickMargin above the punisher's plus the life the draw step
	// would cost the bot (punisher_pick.go, #7828): Stroke of Midnight at
	// Scrawling Crawler to save 1 life at 26, with Avenger of Zendikar on
	// the table. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-without:PunisherPickAtBest`.
	PunisherPickAtBest bool
	// HoldInstantRemoval keeps an instant that removes an opposing
	// creature for an opponent's turn when casting it now clears no
	// blocker for this turn's attack (hold_removal.go, #6596): it waits
	// for the end step before the bot's turn, an attack at the bot, or
	// something on the stack. On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-noholdremoval`.
	HoldInstantRemoval bool
	// OnceOfferedCastsSkipHolds keeps every hold rule (held removal,
	// draws, flash, Ninjas, the main-phase and own-stack waits) off a cast
	// the window offers once: a resolution_cast prompt's cast (suspend,
	// discover, Finale of Promise) or an exile play that closes on pass
	// (once_offered.go, #7269: Suspended Sentence declined off suspend).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-holdsonceoffered`.
	OnceOfferedCastsSkipHolds bool
	// HoldOpensAttackMin is what the attack a held removal's pick opens
	// must gain for the bot to cast it in its own main phase anyway
	// (hold_removal.go, #6719). DefaultConfig's 1.50 is five damage at
	// DamageToOpponent, and any kill clears it (LethalBonus). Zero (the
	// baseline and the arena's `heuristic-chipopenings`) uses
	// PassThreshold, as #6596 did.
	HoldOpensAttackMin float64
	// OpensAttackBarExact keeps a rounding error from carrying an opened
	// attack worth exactly HoldOpensAttackMin past it (hold_removal.go,
	// #7631). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:OpensAttackBarExact`.
	OpensAttackBarExact bool
	// OwnRemovalKeepsNoProxy prices a spell whose every pick is removal at
	// the bot's own permanent without the mana-value proxy (own_removal.go,
	// #7631: Commit at its own Arcane Signet, +3.80). On in DefaultConfig;
	// off in BaselineConfig and the arena's
	// `heuristic-without:OwnRemovalKeepsNoProxy`.
	OwnRemovalKeepsNoProxy bool
	// LeftoverKeepsAnswers keeps a cast that aims removal at an opposing
	// permanent off the leftover-mana bar (leftover_answers.go, #6696):
	// the mana empties, the card keeps. Not while an opponent's item is on
	// the stack or the pick is in combat with the bot. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-leftoveranswers`.
	LeftoverKeepsAnswers bool
	// HoldRemovalThroughStack keeps held instant removal held through an
	// opponent's spell or ability on the stack unless that item targets
	// the removal's pick (stack_hold.go, #6691). Off releases it for
	// anything of an opponent's on the stack, as #6596 did. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-removalonstack`.
	HoldRemovalThroughStack bool
	// HoldThroughEquip keeps it held through an opponent's Equip at its
	// pick as well, unless the Equipment shields the pick or has a
	// triggered ability a death could set off (pick_by_outcome.go, #6719).
	// Off (the zero value) every Equip at the pick releases it.
	HoldThroughEquip bool
	// OpensAttackOnEmptyStack lets held instant removal go for the attack
	// its pick opens only with the stack empty (hold_removal.go, #6767):
	// with anything on the stack, priority comes back in the same main
	// phase once it resolves, and the attack is weighed on the board it
	// leaves. Off, the attack releases the cast in response to the bot's
	// own spell, as before. On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-opensonstack`.
	OpensAttackOnEmptyStack bool
	// KeepAnswers keeps the only instant answers in hand for a real
	// threat (keep_answers.go, #6626): an instant that removes an opposing
	// permanent priced below KeepAnswerThreat, shared among the instant
	// answers held, waits like held removal. WaitForMain also lets the
	// bot's upkeep kill a permanent whose row fires on its draw
	// (Sheoldred) before the draw step. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nokeepanswers`.
	KeepAnswers bool
	// KeepAnswerThreat is the removal price a target needs for the bot's
	// only instant answer (keep_answers.go).
	KeepAnswerThreat float64
	// PriceShieldSaves prices a spell that shields the bot's whole side
	// (Teferi's Protection) by what it saves from the stack or from
	// combat damage (shield_save.go, #6596). Off prices it by its mana
	// value. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noholdup`.
	PriceShieldSaves bool
	// ShieldsWithExtras prices a spell that declares `prevent` and
	// ShieldsController as a shield against the combat damage coming at
	// the bot, whatever else it declares (shield_save.go, #7169): Take the
	// Bait's `combat_grant`, Druid's Deliverance's `makes_blocker`, Peel
	// Out's token. Off, the arena's `heuristic-pureshields`, only a spell
	// that declares nothing but defensive answers is a shield, and Take
	// the Bait was held through the attack that killed the bot. On in
	// DefaultConfig; off in BaselineConfig.
	ShieldsWithExtras bool
	// ShieldSkipsExile prices a shield spell that declares `survive` and
	// not `protect` (Flawless Maneuver's indestructible) at nothing for a
	// creature the stack takes by something other than destroy or damage
	// (threats.beyondDestroy: an exile, a bounce, −N/−N), as
	// answerSaveOthers already does (shield_save.go, #8046). Off, the
	// arena's `heuristic-without:ShieldSkipsExile`, a free Flawless
	// Maneuver was cast against Utter End and Path to Exile. On in
	// DefaultConfig; off in BaselineConfig.
	ShieldSkipsExile bool
	// XSearchWaits holds, in the bot's own turn, an X spell that searches
	// the library for a card of mana value X or less (Green Sun's Zenith,
	// Finale of Devastation) while next turn's X is at least twice this
	// one plus three (x_tutor_wait.go, #8076). Off, the arena's
	// `heuristic-without:XSearchWaits`, Finale was cast for X=1 on 22
	// permanents and found Stitcher's Supplier. On in DefaultConfig; off
	// in BaselineConfig.
	XSearchWaits bool
	// FogSavesHalfLife casts such a fog against an attack that isn't lethal
	// and costs the bot half its life, and keeps its mana for one, also when
	// the card can't be cast in the bot's own main phase (half_life_fog.go,
	// #6770, the owner's decision of 2026-12-24). On in DefaultConfig; off in
	// BaselineConfig.
	FogSavesHalfLife bool
	// HalfLifePlainFogs extends FogSavesHalfLife to a plain fog, one that
	// declares `prevent` and nothing beside its defensive answers (Fog,
	// Holy Day, Moment's Peace, Riot Control; half_life_fog.go's plainFog,
	// #8145). Off, the arena's `heuristic-without:HalfLifePlainFogs`, only
	// a fog that declares ShieldsController got the half-life price, and
	// Riot Control was held through 18 damage at 26 life. On in
	// DefaultConfig; off in BaselineConfig.
	HalfLifePlainFogs bool
	// HoldUpMana keeps mana open in the bot's own main phase for an
	// instant in hand when what that instant is expected to be worth on
	// the opponents' turns beats what the mana would develop now
	// (holdup.go, #6596). On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-noholdup`.
	HoldUpMana bool
	// ShieldSpendTieBreak charges a shield spell's cast a small tie-break
	// for what it spends (shield_spend.go, #8047): ShieldManaTieBreak a
	// mana it pays and ShieldBreadthTieBreak each defensive answer it
	// declares past the first. Off, the arena's
	// `heuristic-without:ShieldSpendTieBreak`, equal saves tied and the
	// first in the move list won: Teferi's Protection, then a hard-cast
	// Flawless Maneuver, over a free Flawless Maneuver. On in
	// DefaultConfig; off in BaselineConfig.
	ShieldSpendTieBreak bool
	// HoldDrawsForEndStep casts an instant that draws in the end step
	// before the bot's turn: its main phase holds one that is the
	// turn's only cast and taps it out, and the other instant-speed
	// windows hold it with nothing of an opponent's on the stack
	// (eot_draws.go, #6593). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-noeotdraws`.
	HoldDrawsForEndStep bool
	// DrawFindsLandDrop casts a draw instant in the bot's own first main
	// phase while the land drop is open with no land in hand: it goes
	// before another cast worth no more, and HoldUpMana does not hold it
	// instead, unless it is an answer too (land_draw.go, #7598). On in
	// DefaultConfig; off in BaselineConfig.
	DrawFindsLandDrop bool
	// EndStepDrawLadder makes the main-phase hold of an X draw (Pull
	// from Tomorrow) weigh each X it could be held at beside the best
	// development the rest of the mana casts, and develop first when
	// that is worth more than the draw at its largest X alone
	// (eot_draws.go, #6770). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-nodrawladder`.
	EndStepDrawLadder bool
	// EndStepDrawRoom prices a draw instant the main phase holds for
	// the end step before the bot's turn (HoldUpMana's draw hold, the
	// ladder above) by the room its hand has through the bot's next
	// turn, not this turn's cleanup (draw_value.go, #6770). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noeotdrawroom`.
	EndStepDrawRoom bool
	// HoldAttackBounce makes an instant that sweeps only the attacking
	// creatures (Aetherize) a hold card for HoldUpMana while an opponent
	// can attack for the bot's life (attack_bounce_hold.go, #6770). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noattackbouncehold`.
	HoldAttackBounce bool
	// AttackBounceSweepsBoard also holds that sweep for the creature
	// tokens it ends when an opponent attacks with them, at any seat,
	// with no lethal attack needed (attack_bounce_hold.go, #6770): Aetherize kept up over Fact
	// or Fiction against twenty tokens. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-attackbouncelethal`.
	AttackBounceSweepsBoard bool
	// CounterGuardsKill holds a counterspell at KillGuardValue, at the
	// chance an opponent facing its death casts an answer, while the
	// bot's next swing already kills the one opponent left
	// (kill_guard.go, #6770): Swan Song kept up over Courser of Kruphix.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nokillguard`.
	CounterGuardsKill bool
	// KillGuardValue is what a counterspell guarding that kill is worth
	// when it is cast (CounterGuardsKill).
	KillGuardValue float64
	// CounterGuardsLife holds a counterspell at KillGuardValue while an
	// opponent with cards in hand has creature-enter payoffs (Impact
	// Tremors, Purphoros) that deal at least the bot's life, at the
	// chance that opponent casts a creature (life_guard.go, #6770): Arcane
	// Denial kept up over an equip at 1 life. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nolifeguard`.
	CounterGuardsLife bool
	// PriceEdictEngines prices a counter at an opponent's permanent
	// spell whose triggered rows make the bot sacrifice a creature for
	// each death on its caster's side (Grave Pact, Dictate of Erebos) by
	// the creatures those edicts take from the bot (edict_engine.go,
	// #6696). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noedictengines`.
	PriceEdictEngines bool
	// CounterTeamPumps prices a counter at an opponent's team-pump spell
	// (Overrun, Craterhoof Behemoth), cast by the active player before
	// its attack, by what the pump adds to that player's swing at the
	// bot: the added damage on the life curve, shared among the caster's
	// opponents, or the whole loss and CrackBackDeath when the pumped
	// swing kills the bot (counter_puts.go, #7203). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-pumpcountersflat`.
	CounterTeamPumps bool
	// CounterReanimations prices a counter at an opponent's spell with a
	// declared reanimation (Dread Return, Reanimate) at no less than the
	// body it returns, times the leader boost (counter_puts.go, #7203).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-pumpcountersflat`.
	CounterReanimations bool
	// SalvageDoomedOwn prices removal with a declared return (Pongify,
	// Beast Within) at the bot's own permanent that an opponent's item
	// on the stack already removes at the return alone: the permanent is
	// lost either way, and resolving first leaves the bot the token and
	// the opponent's spell without its target (net_removal.go, #7206).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nosalvage`.
	SalvageDoomedOwn bool
	// SalvageYieldsToOwnAnswer keeps SalvageDoomedOwn's price off the
	// bot's own commander while the bot itself can cast a counter at the
	// removal that dooms it: the counter keeps the commander, the salvage
	// turns it into a token and a tax step (salvage_answer.go, #7324). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-salvageoveranswer`.
	SalvageYieldsToOwnAnswer bool
	// SalvageNetsDoomReturn prices SalvageDoomedOwn's salvage at its
	// return less what the dooming spell on the stack would give the bot
	// back: Pongify under Generous Gift swaps an Elephant for an Ape
	// (salvage_doom_return.go, data86). On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:SalvageNetsDoomReturn`.
	SalvageNetsDoomReturn bool
	// OwnLossUntapped charges removal at the bot's own tapped land or rock
	// (a harmful pick, or one with a declared return) what the permanent is
	// worth untapped, since it untaps in the bot's next untap step and the
	// removal takes it for good: Beast Within at its own tapped Forest is
	// not half a land (net_removal.go, #7749). On in DefaultConfig; off in BaselineConfig
	// and `heuristic-without:OwnLossUntapped`.
	OwnLossUntapped bool
	// OpposingLossUntapped prices removal at an opponent's tapped land or
	// mana rock at what it is worth untapped (opposing_loss_untapped.go,
	// data70): it untaps in its controller's next untap step and the
	// removal takes it for good, so a tapped Sol Ring is not worth less
	// than a Wayfarer's Bauble. On in DefaultConfig; off in BaselineConfig
	// and `heuristic-without:OpposingLossUntapped`.
	OpposingLossUntapped bool
	// HoldSelectionForEndStep extends HoldDrawsForEndStep to an instant
	// that puts chosen cards into the bot's hand (a declared Tutors: Dig
	// Through Time, Mystical Teachings), delve paid or not (eot_draws.go,
	// #6593 round 13). On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-noselection`.
	HoldSelectionForEndStep bool
	// EndStepDrawEdge is the share of a draw instant's cast price that
	// holding it for the end step before the bot's turn adds, when
	// HoldUpMana weighs keeping its mana open against this turn's
	// development (holdup.go, #6593's last slice). Cast there, the draw
	// sees the opponents' turns before it chooses and its open mana
	// threatens an answer through them; priced at exactly its main-phase
	// cast, the hold lost every tie to a land-drop turn's creature, and
	// Fact or Fiction and Pull from Tomorrow were cast in under half of
	// their games. 0 prices the hold at the cast, as before; 0 in
	// BaselineConfig and the arena's `heuristic-noeotedge`.
	EndStepDrawEdge float64
	// PricePileHalf prices the pile the bot keeps of an opponent's split
	// of n cards (Fact or Fiction) at n/2 cards: it takes the pile worth
	// more, so it keeps at least half of what the cards are worth. Off,
	// it is (n−1)/2 (draw_value.go, #6593 round 13). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-noselection`.
	PricePileHalf bool
	// HoldFlashCreatures casts a creature with flash, or an instant that
	// makes creature tokens, in the end step before the bot's turn or as a
	// blocker when an opponent attacks it, not in its own main phase
	// (flash_hold.go, #6680). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-noflashhold`.
	HoldFlashCreatures bool
	// FlashHoldCastsTheRest casts the best other sorcery-speed cast on
	// offer, priced above PassThreshold, in place of the pass
	// HoldFlashCreatures makes of the bot's own main phase: the held card
	// keeps, the sorcery-speed casts don't (flash_hold_rest.go, #7733).
	// On in DefaultConfig; off in BaselineConfig.
	FlashHoldCastsTheRest bool
	// HoldModalInstants holds a modal instant whose chosen modes only hit
	// players (Kolaghan's Command's discard and 2 damage to a player) in
	// the bot's own main phase when it is the line's only cast, for the
	// opponents' turns (modal_hold.go, #7718). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:HoldModalInstants`.
	HoldModalInstants bool
	// FlashReleaseNeedsABlock lets an opponent's attack release a flash
	// creature HoldFlashCreatures holds only when the creature can block
	// an attacker at the bot and kill it or survive it, or when the
	// attack would kill the bot (flash_block_release.go, #7791). Off,
	// any attack at the bot released it, and a Faerie Mastermind that
	// could only chump a 4/4 flier came down a postcombat main phase
	// early and blocked nothing. On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:FlashReleaseNeedsABlock`.
	FlashReleaseNeedsABlock bool
	// SinkWaitsForStack holds an untargeted mana sink while anything is
	// on the stack and nothing there threatens the bot's permanents
	// (sink_stack.go, #6692). Off takes it whenever nothing else clears
	// the bar, as #4559 did. On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-sinkonstack`.
	SinkWaitsForStack bool
	// PriceCountedLifeLoss prices a target's life loss counted from the
	// bot's board (TargetPurpose.LifeLossPerControlled, Ishkanah's 1 for
	// each Spider) as that much life (counted_life_loss.go, #7584). Off, the pick
	// keeps the generic target price. On in DefaultConfig; off in
	// BaselineConfig.
	PriceCountedLifeLoss bool
	// SinkKeepsHeldMana leaves a mana sink unpaid when its mana is what a
	// card held for a later window still needs: instant removal held for
	// an opponent's turn, a draw held for the end step before the bot's
	// turn, a held flash creature (sink_hold.go, #6770). Off, the sink
	// spends what nothing else wanted this window, as #4559 did. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-sinkspendsheld`.
	SinkKeepsHeldMana bool
	// HoldUpChargesRows charges an activation with no stamped cost its
	// row's mana in holdUp's line, and keeps a held shield's or
	// counterspell's mana from a cheaper mana sink (held_spend.go, #7083).
	// Off, such an activation is free to holdUp and the sink guard keeps
	// only #6770's held cards. On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-freerowsinks`.
	HoldUpChargesRows bool
	// LaterActivationsKeepAnswer makes an instant-speed mana sink, and an
	// equip after combat, leave a held counterspell's or shield's mana in
	// the bot's own main phase: each can be made later (later_answer.go,
	// #6770). On in DefaultConfig; off in BaselineConfig.
	LaterActivationsKeepAnswer bool
	// LaterCardFlowKeepsAnswer extends that to an activation that taps its
	// source and only scries, surveils, draws or returns a card, which the
	// end step before the bot's turn makes as well (later_answer.go, #6770).
	// On in DefaultConfig; off in BaselineConfig.
	LaterCardFlowKeepsAnswer bool
	// InstantKeepsHeldMana makes an instant-speed cast or activation,
	// and an opponent's mana tax on its own turn, wait or decline when it
	// would leave held instant removal uncastable that is worth more
	// (held_spend.go, #7084). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-instantspendsheld`.
	InstantKeepsHeldMana bool
	// InstantKeepsHeldX makes an instant-speed cast, activation or mana
	// sink wait when it would shrink the X of a draw held for the end step
	// before the bot's turn (Pull from Tomorrow) by more than it is worth
	// (held_xdraw.go, #6770). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-instantshrinksx`.
	InstantKeepsHeldX bool
	// ActivationsKeepAnswer makes an activated ability wait when its mana
	// is what a held counterspell or shield still needs and that hold is
	// worth more, or when the end step before the bot's turn makes the same
	// activation at no loss (activation_answer.go, #6770). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:ActivationsKeepAnswer`.
	ActivationsKeepAnswer bool
	// HoldUpChargesSpecials charges a CR 116.2 special action (foretell, turn
	// face up) its mana in holdUp's line and against held removal. Off, a
	// special action taps out under a held answer (hold_specials.go, #7115).
	// On in DefaultConfig; off in BaselineConfig and the arena's `heuristic-
	// freespecials`.
	HoldUpChargesSpecials bool
	// HoldCommanderShields holds a shield against an opposing commander one
	// hit from lethal commander damage, and counts a flash permanent that
	// declares prevent or survive as a shield. Off, a shield is held against
	// lethal life damage alone, and only an instant is one
	// (commander_shield.go, #7116). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-shieldlifeonly`.
	HoldCommanderShields bool
	// MillsKeepLibrary refuses an optional mill of the bot's own library, a
	// "you may mill" confirm (PendingChoiceView.AcceptMills) or a row whose
	// effect mills it (Purpose.SelfMills), that would leave the library
	// under the floor a mill cost keeps. Off, both are taken whatever the
	// library holds (self_mill.go, #7175). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-millsfree`.
	MillsKeepLibrary bool
	// DuelFaceBurnReach prices a burn spell that could hit a creature at
	// nothing for its picks when they are all the one live opponent's face
	// and the damage neither kills nor brings that opponent within the
	// bot's board's combat power. Off, the face is priced at
	// DamageToOpponent a point however far from dead it is (duel_burn.go,
	// #7186). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-earlyfaceburn`.
	DuelFaceBurnReach bool
	// DuelOpeningDorkKill prices removal at the one live opponent's mana
	// creature, while that opponent has at most duelOpeningSources mana
	// sources, with the land drop's worth of tempo the creature adds on
	// top of its body (duel_dork_kill.go, #8055). On in DefaultConfig;
	// off in BaselineConfig and the arena's
	// `heuristic-without:DuelOpeningDorkKill`.
	DuelOpeningDorkKill bool
	// ReleaseBeforeOutgrow casts held damage removal while it still kills
	// its pick: when the pick's controller has a land drop to come for a
	// landfall row that grows it, or an opposing team pump on the stack
	// reaches it, and the damage would not kill it after
	// (outgrow_hold.go, #8065). On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:ReleaseBeforeOutgrow`.
	ReleaseBeforeOutgrow bool
	// DeclaredRowsPayLife charges the life an activated row costs when the
	// row's purpose already prices what it does, at the life the opposing
	// board leaves. Off, the LifePayoff proxy is added on top of a declared
	// draw (declared_life.go, #7117). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-lifeproxystack`.
	DeclaredRowsPayLife bool
	// RiderRowsPayLife counts an activated row whose purpose declares a
	// rider (scry, populate, proliferate, ...) and nothing else priced as
	// declared for DeclaredRowsPayLife: the rider is what the life buys, so
	// the life is a cost, not the LifePayoff proxy (#7187, declared_life.go).
	// Staff of Compleation's "{T}, Pay 3 life: Proliferate." with no counter
	// on the table was +1.19, all of it the proxy for the life. Needs
	// DeclaredRowsPayLife and PriceRiders. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-riderlifeproxy`.
	RiderRowsPayLife bool
	// ReadLifeGainLock reads "you can't gain life" on the bot's seat
	// (gain_lock.go, #7626): a Food given up for something else costs next
	// to nothing, and it is not eaten. On in DefaultConfig; off in BaselineConfig.
	ReadLifeGainLock bool
	// ShieldCommanderAfterCombat lets a shield Equipment (Lightning
	// Greaves, Swiftfoot Boots) move in the second main phase onto the
	// bot's commander, by what the shield is worth there
	// (shield_commander.go, #7626). Off, it moves only to a better body. On
	// in DefaultConfig; off in BaselineConfig.
	ShieldCommanderAfterCombat bool
	// EquipSplitsKill judges a precombat move of an Equipment between two
	// of the bot's creatures by the seats its planned attack kills and the
	// damage it lands, when it kills one (equip_split.go, #7150). Off, it
	// moves only to a better body. On in DefaultConfig; off in
	// BaselineConfig.
	EquipSplitsKill bool
	// PriceCounterMoves prices "{T}, Remove a +1/+1 counter from this
	// creature: Put a +1/+1 counter on another target creature you control"
	// by the counters its target ends up with (counter_move.go, #7150). Off,
	// the row keeps ActivateBase. On in DefaultConfig; off in BaselineConfig.
	PriceCounterMoves bool
	// TrimCountsLethalCombat counts the damage the declared attackers
	// already deal a seat as the kill check does (lethalCombat: double
	// strike twice, protection, attack triggers), so TrimLethalPush stops
	// once they kill it (lethal_push.go, #7150). Needs SearchLethal. Off, a
	// double striker counted once and the rest of the team piled on. On in
	// DefaultConfig; off in BaselineConfig.
	TrimCountsLethalCombat bool
	// MarginReadsAnswerMana leaves out of MarginAtAnswerableKill a defender
	// whose untapped permanents make a single colourless mana at most
	// (answerMana, lethal_push.go, #7150). On in DefaultConfig; off in
	// BaselineConfig.
	MarginReadsAnswerMana bool
	// PriceThreatens prices a clause that gains control of its pick until end
	// of turn, untaps it and gives it haste by the swing the pick adds to the
	// bot this turn, not as removal (#7118) (threaten.go, #7025). On in
	// DefaultConfig; off in BaselineConfig and the arena's `heuristic-
	// threatenremoval`.
	PriceThreatens bool
	// ThreatenBoardOutlets has PriceThreatens look for a free sacrifice
	// outlet among the permanents the bot controls, not in its hand
	// (threaten.go, #7712). On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:ThreatenBoardOutlets`.
	ThreatenBoardOutlets bool
	// PriceReplacedValue prices an offer against what it replaces: a free cast
	// at X=0 against the card in hand, a dredge for lands against the draw
	// with the hand full of them, a new imprint against the old one
	// (replaced_value.go, #7119). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-blindswap`.
	PriceReplacedValue bool
	// PriceFreeActivations prices a tap row in the last window before the bot
	// untaps by the counters it puts, and a sacrifice whose creature comes
	// back at the end step without the body (free_activation.go, #7120). On in
	// DefaultConfig; off in BaselineConfig and the arena's `heuristic-
	// idlefree`.
	PriceFreeActivations bool
	// PriceClampDraws prices an equip that kills its new host by the cards
	// the Equipment's death trigger draws, less the creature
	// (clamp_draws.go, #3615 judged19: Skullclamp). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-noclampdraws`.
	PriceClampDraws bool
	// SacrificedRockUntaps charges a tapped mana rock that a row
	// sacrifices for its own effect its untapped value: the tapped
	// discount is for this turn only (sacrificed_rock.go, #7149:
	// Commander's Sphere's draw). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-tappedrocksac`.
	SacrificedRockUntaps bool
	// ClampKillsFirst prices a clamp's equip onto a creature it does not
	// kill just under the best equip of it that kills one for a price
	// over the bar (clamp_draws.go, #7146: Skullclamp on a 4/2 over a
	// 1/1 elf). Needs PriceClampDraws. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-clampanyhost`.
	ClampKillsFirst bool
	// ClampKeepsEquipment charges the creature a clamp kills without the
	// power, toughness and keywords its own attached Equipment grants:
	// the Equipment stays on the battlefield (clamp_equipment.go, #7243:
	// Swiftfoot Boots' hexproof and haste on a Birds of Paradise). Needs
	// PriceClampDraws. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-clampequipped`.
	ClampKeepsEquipment bool
	// ClampCountsHostDraws prices a clamp's killing equip by the death
	// draws of every other Equipment the bot already has on that host
	// too (clamp_host_draws.go, #8007): a second Skullclamp onto a
	// creature the first one holds draws four, not two. Needs
	// PriceClampDraws. Off (the baseline and
	// `heuristic-without:ClampCountsHostDraws`) it priced that equip onto
	// Ukkima, Stalking Shadow at -0.40 and clamped a creature it did not
	// kill instead.
	ClampCountsHostDraws bool
	// PricePlayerPickGains prices a player pick by who gains from it:
	// Oblivion Sower at the opponent with lands in exile, a mill at the
	// bot itself when its graveyard pays (player_picks.go, #7148). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-playerpickharm`.
	PricePlayerPickGains bool
	// PricePlayerDrawPicks reads an undeclared "target player draws N
	// cards" pick (Dire Undercurrents, Bloodgift Demon) as the bot's own
	// card draw: its own pick is worth the cards, less the life the clause
	// costs, an opponent's a little below nothing, and an opponent the
	// draw or the loss kills is the pick (draw_pick.go, #7472). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-drawpickharm`.
	PricePlayerDrawPicks bool
	// PriceDepartedSources prices the pick of a trigger whose source has
	// left the battlefield by what it does: the declared rows of the bot's
	// commander in the command zone, and a plain "N damage to any target"
	// (departed_source.go, #7629). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:PriceDepartedSources`.
	PriceDepartedSources bool
	// AimEdictsByLoss prices a "target opponent sacrifices a creature" pick
	// by the permanent that player gives up (edict_aim.go, #7629). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:AimEdictsByLoss`.
	AimEdictsByLoss bool
	// ProliferateAgesTheirs has a proliferate name an opponent's permanent
	// whose only counters are age counters (proliferate_age.go, #7629). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:ProliferateAgesTheirs`.
	ProliferateAgesTheirs bool
	// OwnSpellTakesPick prices a removal spell's pick of an opposing
	// permanent at nothing while the bot's own spell on the stack already
	// targets it (own_spell_pick.go, #7629). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:OwnSpellTakesPick`.
	OwnSpellTakesPick bool
	// CounterOpposingShields prices a counter at the spell that saves an
	// opposing permanent from the bot's own spell by that permanent
	// (counter_shield.go, #7629). On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:CounterOpposingShields`.
	CounterOpposingShields bool
	// ChargeIdleReturns charges a permanent's cast for its enters trigger
	// that returns a card from the bot's graveyard when no card there is
	// of its kind: Eternal Witness with an empty graveyard
	// (idle_return.go, #6655). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-without:ChargeIdleReturns`.
	ChargeIdleReturns bool
	// DamageFeedsPayoffs prices damage that does not kill an opposing
	// creature as a loss when that creature pays its controller for being
	// dealt damage (damaged_payoff.go, #7099: 1 damage at Boros
	// Reckoner). On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-without:DamageFeedsPayoffs`.
	DamageFeedsPayoffs bool
	// ChargeIdleEnters charges a permanent's cast for an enters effect
	// that does nothing now and would later: Garruk's Uprising with no
	// creature of power 4 or greater, an {X} permanent at X=0. A mana
	// rock on offer goes before such a cast (idle_enters.go, #6655). On
	// in DefaultConfig; off in BaselineConfig.
	ChargeIdleEnters bool
	// PriceCountedTreasures prices an enters trigger that makes a
	// Treasure for each permanent of a kind the opponents control by that
	// count: Dockside Extortionist (counted_treasures.go, #6655). On in
	// DefaultConfig; off in BaselineConfig.
	PriceCountedTreasures bool
	// StealLeavesWithOwner prices a steal of a permanent whose owner the
	// attack kills this turn at nothing (owner_leaves.go, #7022). On in
	// DefaultConfig; off in BaselineConfig and the arena's `heuristic-
	// stealsdoomed`.
	StealLeavesWithOwner bool
	// StealOwnDeclined declines a cast that declares Steals and no other
	// answer when every target is a permanent the bot already controls:
	// taking control of its own creature does nothing (own_steal.go,
	// #7782: Connive at its own Mirko). On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:StealOwnDeclined`.
	StealOwnDeclined bool
	// ChargeOwnCastLife charges a cast the life the bot's own Teval takes
	// for it (own_cast_life.go, #7061). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-owncastlifefree`.
	ChargeOwnCastLife bool
	// PricePreconRows prices "exile enchanted creature" by the creature an
	// Aura is on, and a land put onto the battlefield from the hand only when
	// the hand holds one to spare (precon_rows.go, #7081). On in
	// DefaultConfig; off in BaselineConfig and the arena's `heuristic-
	// preconrowsflat`.
	PricePreconRows bool
	// DamagePicksReadCombat prices a trigger's or a copy's target by the
	// damage that lands beside it: a point at a seat the swing kills with none
	// to spare is worth its margin, and a copy counts the copies still to be
	// aimed
	// (combat_picks.go, #7099). On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-blindpicks`.
	DamagePicksReadCombat bool
	// PickByOutcome prices a target prompt of the bot's own trigger by
	// what it does to the pick in three more cases (pick_by_outcome.go,
	// #6719): a removal that opens this turn's killing attack, damage
	// equal to the entering creature's power, and a -1/-1 counter on a
	// creature the bot has goaded. Off (the zero value) prices each by the
	// creature's size alone.
	PickByOutcome bool
	// PriceLandAuras prices an Aura on its controller's own land as the
	// enchantment it is when it is a removal target (pick_by_outcome.go,
	// #6719). Off (the zero value) it is worth Weights.AttachedAura.
	PriceLandAuras bool
	// BounceIgnoresIndestructible reads a spell that returns its target to its
	// owner's hand (RemovesByBounce) as one indestructible does not answer: no
	// discount on the target it picks, and no indestructible save against one
	// on the stack (wasted_targets.go, #7088). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-bounceasdestroy`.
	BounceIgnoresIndestructible bool
	// PriceUnusedRows prices the activated rows that put a card onto the
	// battlefield, play one free from exile, drain each opponent as a mode or
	// pay for a spell with life (unused_rows.go, #6665). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-unusedrows`.
	PriceUnusedRows bool
	// PriceFreeCastTopCount prices, with PriceUnusedRows, a row that looks
	// at a fixed number of top cards and casts one free
	// (Purpose.FreeCastTopCount, unused_rows.go, #7941, #3615 judged62):
	// Aetherworks Marvel was activated in 0 of 34 offers, at −1.30. Off
	// (the baseline and the arena's
	// `heuristic-without:PriceFreeCastTopCount`) it keeps the flat price.
	PriceFreeCastTopCount bool
	// FreeArtifactTeamCounters extends PriceFreeActivations' free tap to
	// a row that puts a +1/+1 counter on each artifact creature the bot
	// controls, its source included (free_activation.go, #7150: Steel
	// Overseer untapped at an opponent's end step). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-idlefreevalue`.
	FreeArtifactTeamCounters bool
	// EquipHasteToFresh prices an equip of the bot's haste Equipment
	// (Lightning Greaves) onto a summoning-sick creature of its own, in
	// its precombat main phase, by the attack the creature then makes
	// (equip_haste.go, #7150: Greaves left on Ureni while Teval sat out).
	// Off, equip_move.go prices it by the two bodies only. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-idlefreevalue`.
	EquipHasteToFresh bool
	// SacrificesRecur prices a free sacrifice outlet's activation whose
	// creature the bot's own end step returns (Meren of Clan Nel Toth,
	// Mirko, Obsessive Theorist) by what is left once it is back
	// (recurred_sacrifice.go, #7150: Viscera Seer kept a summoning-sick
	// Elvish Mystic). It extends PriceFreeActivations: off, only a tapped
	// creature given to an outlet that grows is priced so. On in
	// DefaultConfig; off in BaselineConfig.
	SacrificesRecur bool
	// ReturnsPayEnters adds the bot's own creature-enter payoffs to a
	// graveyard row that returns its creature (graveyard_return.go,
	// #7150: Molten Gatekeeper's unearth with Purphoros out). On in
	// DefaultConfig; off in BaselineConfig.
	ReturnsPayEnters bool
	// RefundedDrawNow casts a draw instant in the bot's own main phase
	// when the lands it untaps give back at least its cost and leave mana
	// for what it finds, and credits it with the bot's own cast triggers
	// (refunded_draw.go, #7150: Frantic Search with Talrand out). On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:RefundedDrawNow`.
	RefundedDrawNow bool
	// FetchForEndStepDraw prices a fetch cracked in the end step before the
	// bot's turn at the held draw its untapped land pays for
	// (fetch_for_draw.go, #7150: Flooded Strand for Fact or Fiction). On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:FetchForEndStepDraw`.
	FetchForEndStepDraw bool
	// BlockKeepsWalkerAlive prices a block that keeps the bot's planeswalker
	// alive, where the attackers at it would otherwise kill it, at the
	// walker's board value with the loyalty it is left on (block_walker.go,
	// #7139). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-walkershareonly`.
	BlockKeepsWalkerAlive bool
	// BlockKeepsWalkerAtCost prices the planeswalker a block keeps with
	// ADR 0126 §3's mana-value floor under its flat part: the larger of
	// Permanent and PermanentPerMana per point of its mana value
	// (block_walker_cost.go, #7913). Off (the baseline and the arena's
	// `heuristic-without:BlockKeepsWalkerAtCost`) every walker's flat part
	// is Permanent, and the bot let Ugin, the Spirit Dragon on 6 (6.60)
	// die rather than chump with an animated Forest (6.45).
	BlockKeepsWalkerAtCost bool
	// ImpulsePickPlayable prices the card a "you may play it this turn"
	// pick exiles (Florian, Voldaren Scion) by whether the bot can play it
	// before the turn ends (impulse_pick.go, #7294). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-impulsepickraw`.
	ImpulsePickPlayable bool
	// PriceSwitchPicks prices a power and toughness switch's targets by
	// what the switch does to each (switch_pick.go, #7295). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-switchpickflat`.
	PriceSwitchPicks bool
	// DamageKillsWalker prices damage that kills an opponent's
	// planeswalker at the whole walker, a commander's included, rather
	// than at what a commander's return leaves (target_purpose.go's
	// damageCardValue, #7296). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-walkerkillnet`.
	DamageKillsWalker bool
	// EquipStaysOnAttacker declines an optional trigger that would move
	// the bot's own Equipment onto a creature that just entered (Sword of
	// the Squeak, Inventor's Goggles, Hero's Blade) while it is on the
	// bot's creature that can still attack this turn, before attackers,
	// unless the Equipment grants haste (equip_reattach.go, #7301: Sword
	// of the Squeak moved off a hasty 10/9 onto a summoning-sick Squirrel
	// token). Off, the may keeps its default yes. On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-equipfollowsentry`.
	EquipStaysOnAttacker bool
	// DoomedTapRows lets an activated row that taps a permanent the bot is
	// losing anyway (a sweep on the stack, removal aimed at it) be used in
	// response instead of waiting for the stack (doomed_tap.go, #7303:
	// Leyline Dowser left unused under the bot's own Nevinyrral's Disk).
	// Needs PriceAnswers. Off, ADR 0142's declared `value` row waits for
	// the stack whatever it taps. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-doomedtapwaits`.
	DoomedTapRows bool
	// BlockPricesDeathTokens takes the creature tokens an attacker's own dies
	// trigger makes off what a block gains by killing it (Wurmcoil Engine's
	// two 3/3 Wurms) (block_kill_tokens.go, #7140). On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-deathtokensfree`.
	BlockPricesDeathTokens bool
	// BlockReadsClampDeaths counts the cards a clamped blocker's death draws
	// (Skullclamp), and the life opposing draw punishers take for them out of
	// what the combat leaves (block_clamp_deaths.go, #7140). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-clampdeathblind`.
	BlockReadsClampDeaths bool
	// BlockBeforeOwnSweep discounts, in a block, the creatures a sweeper in
	// the bot's hand takes on its next turn, both the blocker it spends and
	// the attacker it kills (block_own_sweep.go, #7140). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-blocksweepblind`.
	BlockBeforeOwnSweep bool
	// BlockSweepPaysDeaths discounts what a blocker's death pays the bot by
	// the same share when that sweeper kills it anyway
	// (block_sweep_deaths.go, #7639). On in DefaultConfig; off in
	// BaselineConfig.
	BlockSweepPaysDeaths bool
	// BlockReadsDeathDrains calls a combat desperate when one death on the
	// board of the opponent with the biggest death drain would take what it
	// leaves to BlockChumpLife (block_death_drains.go, #7639). On in
	// DefaultConfig; off in BaselineConfig.
	BlockReadsDeathDrains bool
	// BlockDeadEitherWay lets a creature card chump, not only a token, when
	// the attacking player's next swing kills the bot whether it chumps now or
	// not (block_next_attack.go, #6791). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-lostkeepscards`.
	BlockDeadEitherWay bool
	// BlockDeathTriggers counts, before a block calls a combat survivable,
	// the life the combat's own deaths cost the bot through the opposing
	// seats' declared death triggers: drains, life gained into life-gain
	// drains, and counters a first-strike death puts on attackers still to
	// hit (block_death_triggers.go, #6791). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-deathtriggerblind`.
	BlockDeathTriggers bool
	// BlockChumpNow lets a creature card chump, with one opponent left, when
	// it would have to chump that opponent's next swing anyway and saves more
	// life now (block_next_attack.go, #6791). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-chumpnextturn`.
	BlockChumpNow bool
	// BlockEvasiveSwing reads the next swing's evasion before a creature card
	// is kept home from a chump: a body that can't block a flier does not stop
	// one (block_evasive_swing.go, #6791). On in DefaultConfig; off in
	// BaselineConfig.
	BlockEvasiveSwing bool
	// BlockSpareToken lets a spare creature token chump an attacker whose hit
	// kills the bot in three, by life or by commander damage
	// (block_spare_token.go, #6791). On in DefaultConfig; off in
	// BaselineConfig.
	BlockSpareToken bool
	// PriceDeclineDraws adds the cards a "no" draws to an offer to put a card
	// from hand onto the battlefield (PendingChoiceView.DeclineDraws: Kynaios
	// and Tiro of Meletis, Hakbal of the Surging Soul), charged as any draw is
	// (puts.go, #6764). On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-declinedrawsfree`.
	PriceDeclineDraws bool
	// PriceLandingAbility adds to a planeswalker's cast the best removal it
	// can use the turn it lands (landing_ability.go, #6715). On in
	// DefaultConfig; off in BaselineConfig and the arena's `heuristic-
	// walkerlandsflat`.
	PriceLandingAbility bool
	// PriceLandingSweep lets that ability be a sweep the walker survives
	// (landing_sweep.go, #7633). Needs PriceLandingAbility. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:PriceLandingSweep`.
	PriceLandingSweep bool
	// ClampDropsTemporary prices the creature a clamp kills without the
	// keywords an effect gave it until end of turn (clamp_loss.go, #7243). On
	// in DefaultConfig; off in BaselineConfig and the arena's `heuristic-
	// clamptempkept`.
	ClampDropsTemporary bool
	// ClampReplacementLoss charges the creature a clamp kills at most what it
	// costs to have the same body again, a card and its mana, plus its ability
	// rows (clamp_loss.go, #7146). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-clampwholeloss`.
	ClampReplacementLoss bool
	// CreditClampDeaths credits a creature that wears a clamp with the cards
	// it draws when the bot sacrifices it, and moves the clamp after combat
	// onto the creature the bot's own sacrifice trigger takes
	// next (clamp_loss.go, #7146). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-clampdeathsfree`.
	CreditClampDeaths bool
	// ImpulseNeedsMana prices an impulse the bot has no mana to cast as the
	// chance that it is a land (impulse.go, #7146). On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-impulsenomana`.
	ImpulseNeedsMana bool
	// LibraryPicksByHand prices a card taken from a library look into hand as
	// a card in hand (library_pick.go, #7147). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-librarypickflat`.
	LibraryPicksByHand bool
	// TutorPicksByHand prices the pick of a tutor that puts the card it
	// finds into the bot's hand or on top of its library (Demonic,
	// Vampiric, Mystical Tutor, transmute) as LibraryPicksByHand prices a
	// look into hand, not by cardValue (tutor_hand.go, #8068). Needs
	// LibraryPicksByHand. Off, the arena's
	// `heuristic-without:TutorPicksByHand`, Personal Tutor took a
	// seven-mana Kindred Dominance on turn 1 on one land. On in
	// DefaultConfig; off in BaselineConfig.
	TutorPicksByHand bool
	// LookPicksPriceAnswers prices creature removal taken from a look into
	// hand at what it would remove, not by its mana value
	// (library_pick_answer.go, #7623). Needs LibraryPicksByHand. On in
	// DefaultConfig; off in BaselineConfig.
	LookPicksPriceAnswers bool
	// LookPickFarDiscount discounts a card taken from a look into hand by
	// DistanceDiscount for each mana it is short past lookPickNearShort,
	// on top of libraryPickValue's one step (library_pick.go, #7623). Off
	// (the baseline and `heuristic-without:LookPickFarDiscount`) a card
	// seven mana short lost one step, as one two short does, and Professor
	// Onyx's +1 took an 11-mana Worldspine Wurm at four lands over a
	// castable Nightmare Shepherd (bot48, seed 7880005).
	LookPickFarDiscount bool
	// LookWantsAnswer prices a removal spell taken from a library look into
	// hand by the best permanent it could remove, while the hand holds no
	// removal for it (look_answer.go, #7147). On in DefaultConfig; off in
	// BaselineConfig.
	LookWantsAnswer bool
	// TutorReadsBoard prices a card named out of a library look or search
	// by what the board needs: removal with nothing to hit and spare ramp
	// are discounted, a removal's returned body is charged, and an X drain
	// that kills a seat is credited (tutor_board.go, #7411). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-tutorflat`.
	TutorReadsBoard bool
	// TutorSeesWipeKills (#6610, tutor_wipe_kill.go) credits a wipe named out
	// of a library look or search with each seat its deaths kill through the
	// bot's own death drains, once the bot can pay for it. It needs
	// TutorReadsBoard. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-tutorwipeblind`.
	TutorSeesWipeKills bool
	// SacrificeKills (#6610, sac_kill.go) makes death_drain.go's drain kill
	// count the creature tokens its deaths make (Elenda, the Dusk Rose), and
	// refuses it where the drains don't reach a seat, the creatures would not
	// die, or the deaths would kill the bot. DrainWinsNow is the kill of
	// every opponent left, in any window. It
	// needs SearchLethal and DeathDrains. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nosacrificekills`.
	SacrificeKills bool
	// TutorIdleRemovalShare, TutorSpareRampShare and TutorLethalShare are
	// TutorReadsBoard's shares: of an idle removal's price, of a spare mana
	// source's price, and of LethalBonus per seat a tutored drain kills.
	TutorIdleRemovalShare float64
	TutorSpareRampShare   float64
	TutorLethalShare      float64
	// ReadLookPurposes reads what a card offered by a look at the library
	// declares it does (its purpose and ability rows), as the bot reads a
	// hand card's (look_purposes.go, #7411). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-lookpurposeflat`.
	ReadLookPurposes bool
	// PriceGraveyardSearch prices a search into the graveyard by what the card
	// does there (library_pick.go, #7147). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-entombbest`.
	PriceGraveyardSearch bool
	// GraveyardPickByUse prices a card a search puts into the graveyard
	// by its graveyard plans: a reanimation target by how soon it returns,
	// a card that works from there, and Syr Konrad's payoff for a creature
	// card (graveyard_pick.go, #7566). It needs PriceGraveyardSearch. On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-entombhand`.
	GraveyardPickByUse bool
	// GraveyardPickReturnedWorth prices a creature card GraveyardPickByUse
	// puts into the graveyard, and the best one already there, as the
	// reanimation that returns it will: its enters effect, static sweep,
	// engine and drain, not its body alone (graveyard_pick_worth.go). On in
	// DefaultConfig; off in BaselineConfig.
	GraveyardPickReturnedWorth bool
	// LookBinsByUse prices a look that puts one card into the hand and
	// the rest into the graveyard (Forbidden Alchemy, Professor Onyx's
	// +1) by what the binned cards do there too, with GraveyardPickByUse's
	// price (look_bin.go, #7643's audit). On in DefaultConfig; off in
	// BaselineConfig.
	LookBinsByUse bool
	// GraveyardLeaversWorthless gives a card that leaves the graveyard as
	// soon as it is put there (CardView.LeavesGraveyard: Worldspine Wurm,
	// Kozilek) no reanimation or graveyard-use price in a search or look
	// into the graveyard (graveyard_pick.go, #7643's audit). On in
	// DefaultConfig; off in BaselineConfig.
	GraveyardLeaversWorthless bool
	// FuelKeepsReanimationTargets prices a creature card in the bot's own
	// graveyard, spent to escape, delve or another exile cost, by what its
	// reanimation plans lose (reanimation_fuel.go, #7899), so Woe Strider
	// exiles a spent sorcery before a reanimation target. On in
	// DefaultConfig; off in BaselineConfig.
	FuelKeepsReanimationTargets bool
	// SearchBounceLand credits a searched land that returns a land with the
	// land drop it gives back (library_pick.go, #7147). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-bouncelandflat`.
	SearchBounceLand bool
	// ManifestKeepsCreature keeps part of a creature card manifested from
	// hand, which can be turned face up (library_pick.go, #7147). On in
	// DefaultConfig; off in BaselineConfig and the arena's `heuristic-
	// manifestdiscards`.
	ManifestKeepsCreature bool
	// PriceReturnedCards prices a graveyard card that one of the bot's spells
	// or abilities returns, or lets it cast, by what the card does when it
	// comes back: its body, enters effect and engine on the battlefield, its
	// cast less the turns its mana is short in hand, and the spell's own
	// effect for a free cast. Off, a return is the body or the mana value
	// (returned_card.go, #6699). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-noreturnedcards`.
	PriceReturnedCards bool
	// PriceEachPlayerReanimation prices a spell or an enters trigger that
	// has each player return a creature card from their own graveyard
	// (EachPlayerReanimates: Exhume, Crypt Champion) by the best creature
	// each seat gets back, and Exhume in the bot's graveyard, picked to
	// return to its hand, by the same (each_reanimates.go, #7579). Off,
	// Exhume is priced by its mana value. On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:PriceEachPlayerReanimation`.
	PriceEachPlayerReanimation bool
	// ReturnRowSkipsCastable ranks below the pass an activation that does
	// nothing but return the bot's graveyard cards to its hand when it can
	// already cast each of them from the graveyard: Phyrexian Reclamation
	// at a creature Muldrotha lets it cast (castable_return_row.go,
	// #7579). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:ReturnRowSkipsCastable`.
	ReturnRowSkipsCastable bool
	// ReturnReadsHandRoom ranks below the pass, on the bot's own turn, an
	// activation that does nothing but return the bot's graveyard cards to
	// its hand when the hand has no room for them through the cleanup:
	// Phyrexian Reclamation paid with the turn's last mana into a hand of
	// seven (return_hand_room.go, #8136). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:ReturnReadsHandRoom`.
	ReturnReadsHandRoom bool
	// PriceGraveyardCopyCasts adds to an instant or sorcery's cast the
	// free copy its own GraveyardCopy cast payoff casts (Arcane
	// Bombardment's first instant or sorcery each turn): the mean
	// free-cast price of the graveyard's instants and sorceries
	// (graveyard_copy_payoff.go, #7895, judged-de7e1a83-1994-s3). On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:PriceGraveyardCopyCasts`.
	PriceGraveyardCopyCasts bool
	// SelfExilePickSkipsSource prices the source of the bot's own trigger
	// at nothing as its pick when the trigger exiles that source from the
	// graveyard before it returns the pick: Greenwarden of Murasa's dies
	// trigger aimed at itself returns nothing (self_exile_pick.go, #7577).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:SelfExilePickSkipsSource`.
	SelfExilePickSkipsSource bool
	// RegrowthSkipsCastable prices the return of one of the bot's graveyard
	// cards to its hand at 1 − FuelRecast of the card when the bot can
	// already cast it from the graveyard (escape, flashback, Muldrotha's or
	// Karador's permission): Woe Strider is not taken back over Exhume
	// (castable_regrowth.go, #7579). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:RegrowthSkipsCastable`.
	RegrowthSkipsCastable bool
	// PriceCommanderClock prices an opposing commander's removal, and what
	// shields it, by the hits it needs to kill the bot by commander damage
	// (commander_clock.go, #6719). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-clockflat`.
	PriceCommanderClock bool
	// PriceLethalTokenEngine prices an opposing token maker whose next
	// activation kills the bot through creature-enter damage as what kills it
	// (token_engine_lethal.go, #6719). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-tokenengineflat`.
	PriceLethalTokenEngine bool
	// PriceLethalDrawPunisher prices an opposing permanent that makes the
	// bot lose life for each card it draws by how soon the draws it can't
	// decline kill it (draw_punisher_lethal.go, #7633). On in DefaultConfig;
	// off in BaselineConfig and the arena's
	// `heuristic-without:PriceLethalDrawPunisher`.
	PriceLethalDrawPunisher bool
	// AnswerGraveyardKill prices an opposing permanent that kills the bot as
	// the stack exiles its controller's graveyard (Syr Konrad under a Bojuka
	// Bog trigger) as what kills the bot, and does not hold instant removal
	// at it (stack_graveyard_kill.go, #6767). On in DefaultConfig; off in
	// BaselineConfig.
	AnswerGraveyardKill bool
	// ExilesSetOffNoDeaths prices the pick of a spell declared to remove by
	// exile as no death: it is charged no death drain and no "when this dies"
	// (kill_drains.go, #6767). On in DefaultConfig; off in BaselineConfig.
	ExilesSetOffNoDeaths bool
	// PlanSweepBeforeLoot orders a plan's draw that also discards after a
	// declared sweep the same mana pays for, when the discard may take the
	// sweep (plan_sweep.go, #6767). On in DefaultConfig; off in
	// BaselineConfig.
	PlanSweepBeforeLoot bool
	// PriceCopiedLand prices a "enter as a copy of" pick among lands as the
	// bot's own land: the mana it would make (a Tron piece beside the bot's
	// own), the colours the hand and commander need, and its useful ability
	// rows (copy_land.go, #7260). Off, every land is worth the same and the
	// first offered is copied. On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-copylandflat`.
	PriceCopiedLand bool
	// PriceOpponentGifts prices a "target opponent" pick that hands the
	// opponent something (a card, a token, life) as the gift it is, so it goes
	// to the seat it helps least, not as harm to the seat the bot fears most
	// (opponent_gifts.go, #7148). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-giftatthreat`.
	PriceOpponentGifts bool
	// PriceSylvanPick prices Sylvan Library's pick by what each card is
	// worth to put back or buy at 4 life, a land past this turn's land drops
	// at half, and declines to pay for such a land (sylvan_pick.go, #7302).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-sylvanflat`.
	PriceSylvanPick bool
	// CreditAttackerRemoval credits removal at an attacker with
	// shieldLethalSave when the combat damage coming at the bot kills it
	// and, without that attacker, no longer does (attacker_save.go,
	// #7089). Off, the pick is priced by the attacker's body alone. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noattackersave`.
	CreditAttackerRemoval bool
	// FogBeforeRemoval credits a creature's own Fog (Spore Frog's
	// "Sacrifice this creature: Prevent all combat damage that would be
	// dealt this turn") with shieldLethalSave on an opponent's turn before
	// its combat damage when the combat damage coming at the bot kills it
	// once blocks are known, or when an opponent's item on the stack would
	// remove the creature first and the attack that opponent can make
	// this turn kills the bot (fog_removal.go, #7172). Off, the row is
	// held as a defensive answer with nothing to answer. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nofogsave`.
	FogBeforeRemoval bool
	// EvasiveAttackSave reads the combat damage coming at the bot in an
	// opponent's declare attackers step when the bot's untapped
	// creatures can block none of the attackers (fliers against a
	// ground team), for CreditAttackerRemoval and DrawSavesFromLethal
	// (attacker_save.go, #7089). Off, an untapped creature of any kind
	// leaves that step unread. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noevasivesave`.
	EvasiveAttackSave bool
	// DrawSavesFromLethal releases a draw instant held for the end step
	// when its declared X life gain (Purpose.GainLifeX, Sphinx's
	// Revelation) keeps the bot alive through the combat damage coming
	// at it, and credits that cast with shieldLethalSave
	// (attacker_save.go, #7087). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nolifesave`.
	DrawSavesFromLethal bool
	// LifeSaveReadsStack adds the damage and life loss opponents' items
	// on the stack declare at the bot (a burn spell, a targeted drain) to
	// the loss DrawSavesFromLethal's life gain must outlive
	// (stack_life_save.go, #7087). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nostacklifesave`.
	LifeSaveReadsStack bool
	// CastWaitsForOwnStack holds a cast while the stack holds only the
	// bot's own items (cast_own_stack.go, #6696): priority comes back
	// once they resolve, with what they add. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-castonownstack`.
	CastWaitsForOwnStack bool
	// CastWaitsForOwnLandSearch widens CastWaitsForOwnStack to the bot's
	// own ability that searches for a land and puts it onto the
	// battlefield, a fetch land cracked before the casts (#7015,
	// cast_own_stack.go). On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-castonownfetch`.
	CastWaitsForOwnLandSearch bool
	// CastWaitsForOwnManaSpell widens CastWaitsForOwnStack to the bot's
	// own permanent spell with a mana ability, a rock or a dork cast
	// first (#8035, own_mana_spell.go). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:CastWaitsForOwnManaSpell`.
	CastWaitsForOwnManaSpell bool
	// PriceIdleCrew prices crewing a Vehicle below passing when the crew
	// can pay off nothing this turn: the Vehicle is already a creature,
	// or no attack (the bot's turn) or block (an opponent's) is left
	// before cleanup ends it (idle_crew.go, #6615). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-noidlecrew`.
	PriceIdleCrew bool
	// PriceCrewAttacks prices a crew of the bot's own Vehicle in its own
	// precombat main phase and beginning of combat by the attack the
	// crewed Vehicle makes, in place of ActivateBase (crew_attack.go). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nocrewattacks`.
	PriceCrewAttacks bool
	// LoyaltyInEndStep lets a plus loyalty ability that costs nothing else
	// clear LeftoverThreshold in an end step with an empty stack, where
	// the turn's activation is otherwise lost (loyalty_eot.go, #6681).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noloyaltyeot`.
	LoyaltyInEndStep bool
	// PriceTeamBaseX prices a row that sets the bot's creatures to base
	// X/X until end of turn (Mirror Entity, Purpose.TeamBaseX) by the
	// combat it changes after blocks, creature by creature
	// (team_base_x.go, #6693). Off prices it by the {X} proxy. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nobasex`.
	PriceTeamBaseX bool
	// PriceTeamBaseXHand extends PriceTeamBaseX to a row whose X is the
	// cards in the bot's hand (Purpose.TeamBaseXHand: Jolrael, Mwonvuli
	// Recluse, #6665). Off (the zero value) such a row keeps the flat
	// ActivateBase. On in DefaultConfig; the arena's
	// `heuristic-nohandx` turns it off.
	PriceTeamBaseXHand bool

	// LandValue prices the once-a-turn land drop. Above every
	// ordinary cast on purpose — land first, then spend.
	LandValue float64
	// SpellPerMana is the value-per-mana proxy for a non-permanent
	// spell whose text the wire does not carry.
	SpellPerMana float64
	// CommanderBonus is the extra value of casting the commander:
	// it is the deck's best card and it comes back when it dies.
	CommanderBonus float64
	// CommanderFirstCastBonus is added to CommanderBonus while the
	// bot's commander has never been cast (#3615, fuel.go). In the
	// curated-deck baseline the commander went uncast in a fifth of
	// seat-games and waited a turn or more in another third, outbid
	// every main phase by cheaper cards. A recast pays tax and keeps
	// CommanderBonus alone. Zero (the arena's
	// `heuristic-nocommanderfirst`) prices a first cast like a recast.
	CommanderFirstCastBonus float64
	// PriceCommandZoneRows reads the ability rows and purpose the
	// command zone carries (#6659), so a commander's cast is priced by
	// what it declares, as a hand card's is: Tatyova's landfall,
	// Adeline's Humans, Teysa's doubled death triggers. Off (the arena's
	// `heuristic-nocommanderrows`) the bot reads its commander as the
	// bare body it saw before the wire sent them.
	PriceCommandZoneRows bool
	// PriceGodDevotion prices the cast of a God whose devotion gate is
	// not met as the enchantment it enters as, not the creature its
	// printed type line names (#6659, god_devotion.go): Heliod,
	// Sun-Crowned with three white pips out is no 5/5. Off (the arena's
	// `heuristic-nogoddevotion`) the printed body is priced.
	PriceGodDevotion bool
	// ActivateBase is the flat value of using an activated ability.
	ActivateBase float64

	// SacrificeDyingAnyway prices a permanent sacrificed to pay a cost
	// by the chance the bot would have kept it (ADR 0126 §7,
	// sacrifice.go): a target of an opponent's spell or ability on the
	// stack is kept with 1 − RemovalConfidence, one a declared sweep on
	// the stack would remove is not kept, and so is a creature losing
	// its combat once blockers are declared. A move whose only non-mana
	// cost is such a sacrifice clears LeftoverThreshold, because it
	// spends nothing the bot would otherwise keep. Off (the zero value)
	// charges the whole board value, the pre-S66 price.
	SacrificeDyingAnyway bool
	// DeclaredRemovalDooms reads a creature that an opponent's spell
	// declaring `remove` targets (no modes, no bounce, no benefit for that
	// target) as lost for certain in dyingAnyway, not at
	// RemovalConfidence (declared_removal_dooms.go, #8054). Off, the
	// arena's `heuristic-without:DeclaredRemovalDooms`, a sacrifice of
	// the target still paid a fifth of its price, and Village Rites
	// passed under Go for the Throat at the creature. On in
	// DefaultConfig; off in BaselineConfig.
	DeclaredRemovalDooms bool
	// BlockerShieldsOthers keeps a blocker off dyingAnyway's "losing its
	// combat" read when, with it gone, the attacker's damage kills more of
	// the blockers beside it (blocker_frees_damage.go, #8114). Off, the
	// arena's `heuristic-without:BlockerShieldsOthers`, Whisperwood
	// Elemental was sacrificed out of Yuma's block at +0.20 and three
	// more blockers died. On in DefaultConfig; off in BaselineConfig.
	BlockerShieldsOthers bool
	// ActivationReturnsTokenCost charges an activated ability's
	// return-a-permanent cost the whole value of a token it returns, as a
	// cast's return cost already is (selfReturnCost, #5247): a token put
	// into a hand ceases to exist (CR 111.7). Off, the arena's
	// `heuristic-without:ActivationReturnsTokenCost`, the return was free,
	// so Wonderscape Sage's seven "(returning X)" variants tied and it
	// bounced the Forest Dryad token (activation_return_cost.go, #8069).
	// On in DefaultConfig; off in BaselineConfig.
	ActivationReturnsTokenCost bool
	// SweepOnlyKeyword reads a sweep's declared OnlyKeyword
	// (only_keyword_sweep.go, #8100): Whiptongue Hydra's "destroy all
	// creatures with flying" removes no creature without flying, and
	// takes every creature with it whole, not at the Partial share. Off,
	// the arena's `heuristic-without:SweepOnlyKeyword`, the sweep reads
	// as Partial alone, and Walking Ballista fired its counters into the
	// Hydra as dying anyway. On in DefaultConfig; off in BaselineConfig.
	SweepOnlyKeyword bool
	// DoomedLifeOutlets lets a sacrifice whose only other cost is a
	// little life (Warren Soultrader's "Pay 1 life, Sacrifice another
	// creature") take SacrificeDyingAnyway's bar, as a free outlet's
	// does, while the life it leaves is comfortable
	// (doomed_life_outlet.go). The life is still priced. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nodoomedlife`.
	DoomedLifeOutlets bool
	// DoomedAtFirstSight gives SacrificeDyingAnyway's bar only to a
	// permanent the bot already controlled when the opponent's item that
	// dooms it was first seen on the stack (doomed_first_sight.go,
	// #7372). A token made in response is not one the bot was
	// about to lose: Chatterfang's Squirrel from each Pitiless Plunderer
	// Treasure fed Woe Strider 118 times under Calamity of Cinders, and
	// the table ran out its wall clock. Off (BaselineConfig and the
	// arena's `heuristic-doomedreborn`) every doomed permanent takes the
	// bar.
	DoomedAtFirstSight bool
	// DoomedCounters charges counters a cost removes from a permanent
	// the bot is about to lose only for the share it would keep, and
	// gives such a move the dying-anyway bar (doomed_counters.go, #6682):
	// Walking Ballista fires its counters at removal. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-keepdoomedcounters`.
	DoomedCounters bool
	// DoomedCounterBar is the bar a move that fires those counters at
	// nothing of the bot's own clears: below LeftoverThreshold, because
	// the counters are otherwise lost for nothing (doomed_counters.go).
	DoomedCounterBar float64
	// SacrificeExiledAnyway prices sacrificing a permanent an opponent's
	// item on the stack is about to exile (RemovesByExile) at nothing, and
	// credits its own death triggers at DeathPayoff; a mana ability that
	// sacrifices it (Ashnod's Altar) is priced as that sacrifice, and
	// Layer A lets such a window through (sacrifice_exiled.go, #6850).
	// Off (the baseline and the arena's `heuristic-noexiledsacrifice`)
	// an exile is read as any removal.
	SacrificeExiledAnyway bool
	// SacrificeExiledTriggers reads a triggered item on the stack for
	// SacrificeExiledAnyway by its source's row: Oblivion Ring's exile,
	// Agent of Treachery's steal (sacrifice_exiled.go, #6850). Off (the
	// baseline and the arena's `heuristic-noexiledtriggers`) only spells
	// and activations count.
	SacrificeExiledTriggers bool
	// FuelOrderSeesDoom orders the permanents a cost may sacrifice (the
	// enumerator's OrderCostFuel) by the share of them the bot keeps,
	// as sacrificeCost prices them: a creature an opponent's removal is
	// taking ranks with the cheapest, so an outlet whose candidates pass
	// the per-source cap still offers it (doomed_fuel.go, #8143, bot106).
	// Off (the baseline and `heuristic-without:FuelOrderSeesDoom`) it is
	// ordered by its whole board value and can fall past the cap.
	FuelOrderSeesDoom bool
	// DeathPayoff is what each `death_payoff` row on a permanent the bot
	// controls (Blood Artist, Zulaport Cutthroat, Bastion of
	// Remembrance) adds to every creature it sacrifices (ADR 0126 §7).
	// Zero is the pre-S66 price.
	DeathPayoff float64
	// CastDeathDrainByLife prices what the declared death drains take when
	// a cast's cost sacrifices a creature (Deadly Dispute beside Cauldron
	// of Essence) at the life each seat is on, when that is more than the
	// flat DeathPayoff (#7634, cast_death_drain.go). Off (the baseline) a
	// drain is worth DeathPayoff with the opponent at 40 or at 5.
	CastDeathDrainByLife bool
	// PriceAnswers reads the answers an activated row declares (ADR
	// 0142 decision 6, answers.go). In a window with something on the
	// stack, an untargeted protect, pump or prevent row on a creature
	// an item there would remove is priced by what it saves, and a row
	// declared `value` waits for the stack to resolve. A purpose-priced
	// row that sacrifices its own source, or exiles a creature for a
	// `sac_outlet` row, pays for it by the chance the bot would have
	// kept it (sacrifice.go's dying anyway). It also switches on Layer
	// A's value-only rule for the tier (rules.Options). Off (the zero
	// value) is the heuristic before ADR 0142.
	PriceAnswers bool
	// PriceAnswerOnlyRows holds purely defensive rows with nothing on
	// the stack to answer, and charges their self-sacrifice in response
	// (#4318). Needs PriceAnswers. Off preserves the pre-fix prices.
	PriceAnswerOnlyRows bool
	// PriceRepeatedPumps prices a declared `pump` row that needs more
	// than one activation to keep a creature alive (#2939 gap 2,
	// answers.go): Evernight Shade's {B}: +1/+1 against a Bolt for 3.
	// The bot works out how many activations the threat takes, counts
	// those already on the stack and those its mana can still pay, and
	// prices each step by what the creature is worth, less a flat
	// ActivateBase for every step still to come. Needs PriceAnswers.
	// Off (the zero value) prices a pump only when one activation
	// covers the damage.
	PriceRepeatedPumps bool
	// PriceSaveOthers prices a declared `survive` or `protect` row that
	// covers other permanents of the bot's (#2939 gap 3, answers.go):
	// Selfless Spirit's "creatures you control gain indestructible" in
	// answer to a Wrath of God, or to a Murder aimed at a creature worth
	// more than the Spirit. The row declares what it covers
	// (`purpose.saves`); the price is the covered permanents the stack
	// would remove, by their value, less the row's own source when it is
	// sacrificed to pay. Needs PriceAnswers. Off (the zero value) prices
	// a row only on the creature it saves.
	PriceSaveOthers bool

	// RampPerMana is the cast-time premium per mana a new repeatable
	// mana source closes of the bot's mana deficit (ADR 0126 §2,
	// rampPremium): large while the bot cannot cast what it holds, and
	// nothing once it can, so the premium fades as the game goes on
	// without a turn counter. Zero is the pre-S66 price, and
	// BaselineConfig zeroes it.
	RampPerMana float64
	// RampWantCap caps the mana the deficit aims at: past seven mana,
	// one more source is not what stands between a Commander deck and
	// its hand.
	RampWantCap int
	// PriceRampCurve prices the lands a row that sacrifices its own
	// source puts onto the battlefield (Burnished Hart, Sakura-Tribe
	// Elder) by the turn as well as the hand (#5084, ramp_curve.go):
	// while the round is below RampWantCap, each land is ramp up to the
	// mana a deck on curve wants RampCurveLead turns from now, and the
	// flat tapped-blocker charge the row's creature already paid for in
	// its sacrifice is not charged again. Off (the zero value,
	// DefaultConfig and BaselineConfig) prices those lands by the hand's
	// deficit alone: in #5084's thopter-battle arena the seats with the
	// curve won no more, so it ships off and the arena's
	// `heuristic-rampcurve` turns it on (docs/bot-testing.md).
	PriceRampCurve bool
	// RampCurveLead is how many turns ahead of the round the curve's
	// mana is wanted: round 4 wants six mana at a lead of two.
	RampCurveLead int

	// PricePurposes turns on ADR 0126 §6's prices (purpose.go): a
	// spell, mode, alternative cost or own activated row that declares
	// what it does is priced by that, in place of the mana-value proxy
	// or ActivateBase, and a permanent's declared enters effect is added
	// to its body. Off (the zero value) is the pre-S66 heuristic.
	PricePurposes bool
	// NetLandSwaps prices a cast that sacrifices the bot's own lands
	// and puts more lands onto the battlefield than it sacrifices
	// (Harrow) by what it nets (#2469, land_swap.go): the lands it
	// sacrifices are replaced one for one, untapped, and only the
	// lands it adds are ramp, with SpellFloor under the net rather
	// than under the gross. Off (the zero value) prices every land the
	// purpose declares as ramp and floors before the sacrifice.
	NetLandSwaps bool
	// PriceTargetPurposes prices a target a declared purpose describes
	// by what happens to it (ADR 0126's amendment of 2026-10-08, A1 and
	// B1; target_purpose.go): a draw, a discard, a token or a life
	// change given to the bot is worth what the same amounts are worth
	// untargeted, and given to an opponent it is that seat's strength
	// change, priced through ScoreEval's opposition weights as §4 prices
	// a sweep. A cast or row whose targets are so priced drops the
	// mana-value proxy and ActivateBase. Off (the zero value) prices
	// every player target as an attack and every permanent as removal,
	// whatever the spell does to it.
	PriceTargetPurposes bool
	// DamageByLethality prices a declared damage entry by what the
	// damage does (ADR 0126's amendment of 2026-10-08, C1 and D1;
	// target_purpose.go). At a creature: removal if it dies (CR 120.6,
	// 702.2b, 702.12b, 702.16e), DamageChip of removal if it survives,
	// since marked damage goes in cleanup (CR 514.2). At a planeswalker:
	// the share of its loyalty removed (CR 120.3c, 704.5i). At a player:
	// DamageToOpponent per point through the opposition weights, with
	// LethalBonus when it reaches their life (CR 704.5a). It needs
	// PriceTargetPurposes. Off (the zero value) prices a damage entry as
	// targetsValue does: every creature as removed, every player as hit.
	DamageByLethality bool
	// SweepFinishesDamage counts a -N/-N or damage sweep already on the
	// stack toward a declared damage pick's kill, after the +1/+1 counters
	// the triggers above it put on the creature first (sweep_finish.go,
	// judged58): Walking Ballista's last ping at Valgavoth, an 8/8 by the
	// time Toxic Deluge's -7/-7 resolves, is the kill a 1/1 left over
	// makes it. Off (the baseline) the ping is chip damage at a 7/7, and
	// what the sweep already kills is priced as if it lived.
	SweepFinishesDamage bool
	// DamageChip is the share of a creature's removal value that damage
	// which does not kill it is worth (owner answer 3: none).
	DamageChip float64
	// NetRemoval prices removal net of what its target's controller
	// gets back (#2679, net_removal.go). An opposing commander is priced
	// at the tax and one turn of its body, never more than its value,
	// because it returns from the command zone (CR 903.8, 903.9a,
	// 903.9b). A target entry's declared `returns` (a creature token,
	// life equal to the target's power, a land) is valued as its
	// controller would value it and taken off the removal's price, on
	// the removal's own scale. Own targets with returns pay for the
	// permanent lost; token bodies replace noncommander creatures only (#4319).
	// Off (the zero value) prices opposing targets as plain
	// removal.
	NetRemoval bool
	// TutorWeight is a card searched out to hand or the top of the
	// library, in cards drawn: above one, because the bot picks it.
	// 1.50 since #3615's pass 5: at 1.00 a tutor was worth exactly the
	// card it costs, Diabolic Tutor priced at +0.10 and was cast in none
	// of the six curated-deck seat-games it was offered in, and Dig
	// Through Time priced at nothing. The arena's
	// `heuristic-tutorweight1` seats the old 1.00.
	TutorWeight float64
	// SelfMillWeight is a card searched out into the graveyard (Entomb),
	// in cards drawn: below one, because only a graveyard plan the
	// policy cannot see makes it a card.
	SelfMillWeight float64
	// DiscardWeight is one card discarded on resolution (a loot's
	// second half). Below Weights.Hand: the bot discards its worst card.
	DiscardWeight float64
	// TokenWeight is one token the purpose makes (a Treasure, a Clue).
	TokenWeight float64
	// AwakenLandShare is the share of a hasty N/N creature an awaken
	// cast's land is worth (ADR 0135 §3, owner decision 6): below one,
	// because the body is a land, and creature removal that answers it
	// also takes a mana source. Zero (the baseline) prices awaken at
	// nothing, so the bot casts an awaken spell for its mana cost.
	AwakenLandShare float64
	// BestowShare prices a bestowed cast (ADR 0141, #2862): the share of
	// the card's own body added for surviving its host as a creature
	// (CR 702.103f), on top of the card's value without the
	// summoning-sick discount when the host can attack now. A bestowed
	// cast onto an opponent's creature hands them the bonus and is priced
	// below nothing. Zero (the baseline) prices the bestowed target as
	// any other pick, an opponent's creature as removal.
	BestowShare float64
	// PriceAuraPurpose prices an Aura's host by what the Aura does to it
	// (#3309, aura_host.go): a card that declares itself a buff goes on
	// the bot's own permanent and never an opponent's, and one that
	// declares itself a curse is never put on the bot's own. Off (the
	// baseline) prices every Aura's host as a target to hit.
	PriceAuraPurpose bool
	// ShareAuraBenefit prices a buff Aura on the bot's own creature at
	// auraBenefitShare of the host's worth, not all of it (aura_host.go,
	// #6612): +1/+1 on a creature does not add a second creature. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-fullaurahost`.
	ShareAuraBenefit bool
	// WholeLandAuraBenefit prices a buff Aura on the bot's own
	// noncreature permanent (Wild Growth or Utopia Sprawl on a Forest,
	// Wolfwillow Haven, Weirding Wood) at the host's whole worth, as
	// before ShareAuraBenefit. The share is for a creature host, whose
	// Aura's own card value carries what it adds; nothing else prices a
	// land Aura's mana, so at a quarter of a Forest (+0.20) it fell under
	// the cast floor and was never cast (#7137, 52114 A turn 2).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-landaurashare`.
	WholeLandAuraBenefit bool
	// HoldFlashSacrifice holds an instant-speed cast of a card that
	// prints the "flash, but sacrificed at cleanup" rider (Necromancy,
	// Lightning Reflexes; #3712, flash_sacrifice.go) for the bot's own
	// main phase unless it earns its keep before cleanup. Off (the
	// baseline) prices it like any other cast.
	HoldFlashSacrifice bool
	// PriceTemporaryBodies prices a creature cast for evoke, warp, dash
	// or blitz as the body that leaves this turn (#3802,
	// temporary_body.go): no lasting board value, its enters effect and
	// any haste attack this turn still counted, blitz's card and the card
	// dash and warp keep added back. Off (the baseline) prices it like a
	// creature that stays.
	PriceTemporaryBodies bool
	// PriceFaceUpPump prices the one-turn pump a turn-face-up trigger
	// gives its source (Unstable Hulk's +6/+6 and trample, #3776,
	// face_up_pump.go) by the attack it enables this turn, so a flip for
	// lethal is taken. Off (the baseline) prices the flip without it.
	PriceFaceUpPump bool
	// PriceReconfigure applies the equip host comparison to reconfigure
	// attaches and holds unattach rows whose benefit is not modelled (#4321).
	// Off preserves the flat activation price for arena comparisons.
	PriceReconfigure bool
	// FirstEquipAtRest ranks, under PriceAttachHosts, the first equip of an
	// Equipment against the best host the #2449 move rule would leave it
	// on (attach_host.go's attachRestShortfall, #7864), and charges a host
	// the move rule would take it off again a little more. Off, the first
	// equip and the move rule could pick different hosts, and the bot paid
	// the equip twice in one main phase.
	FirstEquipAtRest bool
	// PriceAttachHosts prices the first equip of an Equipment and the
	// cast of a buff Aura at one of the bot's creatures by what the
	// attachment's static grant adds to that creature against the best
	// one it may go on (attach_host.go, #7205): this turn's attack, the
	// lasting body with keywords it already has counting for nothing, and
	// a first shield. The best host keeps the old price. An attachment's
	// own "attach it to target creature you control" trigger is priced
	// the same way (attach_pick.go), and a move that gives the new host
	// only what it has already is not made. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-flatattachhosts`.
	PriceAttachHosts bool
	// PriceCounterHosts puts a free +1/+1 counter on the bot's creature
	// it does the most on (counter_hosts.go, #7618): the growth, counted
	// less on a creature blockers stop and more on a lifelinker, and what
	// the creature's own triggers do with counters. It reads a trigger's
	// target pick and an own_permanents gift, whose price it leaves as it
	// was. Off, a gift goes on the first creature listed and a pick on the
	// biggest body. On in DefaultConfig; off in BaselineConfig.
	PriceCounterHosts bool
	// PriceDoubleCounterPicks prices a pick whose clause doubles the
	// counters on its targets (Strixhaven Rivalry's chaos, Deepglow Skate)
	// by what doubling adds on each: +1/+1 counters on the bot's creature at
	// counterHostGain, other counters at a flat unit, the other way round on
	// an opponent's (double_counter_pick.go, #8113). Off
	// (`heuristic-without:PriceDoubleCounterPicks`), every target is the
	// flat pick and the first set offered wins. On in DefaultConfig; off in
	// BaselineConfig.
	PriceDoubleCounterPicks bool
	// PriceHostTriggers adds an Equipment's "whenever equipped creature
	// attacks" and "deals combat damage" triggers to what PriceAttachHosts
	// ranks its hosts by (attach_host_triggers.go, #7669): a host that can
	// attack this turn, or that gets past the blockers, is worth more. The
	// best host keeps the old price, so whether to equip is unchanged.
	// Nothing without PriceAttachHosts. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:PriceHostTriggers`.
	PriceHostTriggers bool
	// AttachHostsLastTheTurn prices, under PriceAttachHosts, a host that
	// is a creature only until this turn ends (CardView's
	// creature_this_turn_only, #7833: Bello, Bard of the Brambles'
	// "during your turn" 4/4s, a manland animated until end of turn) as
	// one that keeps the attachment for this turn's attack only: the
	// Equipment falls off at the end of the turn (CR 301.5c) and the
	// Aura is put into the graveyard (CR 704.5m), so neither the lasting
	// body nor a shield is credited. A move of an Equipment off a creature
	// that keeps it onto such a host is idle (equip_move.go). Off prices
	// such a host as any other.
	AttachHostsLastTheTurn bool
	// PriceTemporaryEffects prices a pick whose declared target entry
	// says the change ends with the turn (TargetPurpose.UntilEndOfTurn,
	// #4302, temporary_effect.go): a benefit aimed at an opponent's
	// permanent, or a harm at the bot's own, costs that permanent's
	// value; a benefit on the bot's own creature is worth the attack it
	// adds this turn, plus CombatGrant while that creature is in combat;
	// a harm that kills its pick is removal and one that does not is
	// worth CombatGrant on a creature in combat and nothing elsewhere.
	// Such a move with spare mana in combat clears LeftoverThreshold.
	// Off (the baseline) prices every opposing pick as removal and the
	// bot's own as OwnPermanentTarget.
	PriceTemporaryEffects bool
	// CombatGrant is what a change until end of turn is worth on a
	// creature that is attacking or blocking, before combat damage, on
	// top of the attack it adds (PriceTemporaryEffects).
	CombatGrant float64
	// PriceGrantSaves prices a benefit until end of turn aimed at the
	// bot's own permanent that the stack would remove, when the grant
	// keeps it (#4312, grant_save.go): hexproof, shroud or protection
	// against what targets it, indestructible against destroy and
	// damage, toughness against damage it outgrows. Worth what
	// answerSave pays an untargeted row: the permanent's value times the
	// chance it is lost. Such a save costing only mana and taps, with
	// mana to spare, clears LeftoverThreshold. Off prices the grant by
	// the attack it adds, as #4302 did. Read only with
	// PriceTemporaryEffects and PriceAnswers on.
	PriceGrantSaves bool
	// PriceEvasionGrants prices the evasion a benefit until end of turn
	// gives an attacker before blockers (#4312, face_up_pump.go): a
	// declared "can't be blocked this turn" as the restriction it puts on
	// the creature, and a trample grant by the damage it puts over the
	// defender's biggest blocker. Off, neither adds to the attack.
	PriceEvasionGrants bool
	// PriceCantBlock prices a declared "can't block this turn" on an
	// opponent's creature (Pump.CantBlock, #4977, cant_block.go) by the
	// attack it opens: on the bot's own turn before blockers, the swing
	// at that creature's controller with the move's can't-block picks
	// unable to block, less the swing with them able, plus LethalBonus
	// when they turn the all-in swing into a kill; after blockers and on
	// another seat's turn nothing. Off (the zero value, DefaultConfig
	// and BaselineConfig) prices each such pick as the removal a harm
	// with no printed amount is, so Daring Discovery is three removal
	// spells: in #4977's arena the price lost head-to-head, so it ships
	// off and the arena's `heuristic-cantblock` turns it on
	// (docs/bot-testing.md). Read only with PriceTemporaryEffects on.
	PriceCantBlock bool
	// PriceHasteTapRows prices haste granted until end of turn to the
	// bot's summoning-sick creature by the {T} ability it can then
	// activate (#4324, haste_tap.go; CR 302.6, 702.10c): the best row
	// costing only the tap and mana the bot still has after the grant,
	// at its declared purpose or ActivateBase, less the tapped blocker,
	// when that beats the attack the grant adds. Off, haste is worth
	// only the attack. Read only with PriceTemporaryEffects on.
	PriceHasteTapRows bool
	// PriceReanimation prices a graveyard target a spell declares it
	// reanimates (TargetPurpose.Reanimates, #3161) as the permanent it
	// becomes, whoever owns the graveyard: the creature's value, with no
	// "can't cast it for a while" discount, where cardValue discounts an
	// expensive one and an opponent's graveyard is worth a cheap
	// OwnPermanentTarget. Needs PriceTargetPurposes. Off (the baseline)
	// prices the pick as cardTargetValue always did.
	PriceReanimation bool
	// ReanimateBlocksLethal adds LethalClockFloor to a declared
	// reanimation's price when the card would be the bot's only
	// creature that can block an opposing commander one hit from lethal
	// (reanimate_blocker.go, #7071): Lyra back from an opponent's
	// graveyard in front of Aurelia at 18 commander damage, over a
	// bigger Arvinox that cannot block a flier. On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-noreanimateblocker`.
	ReanimateBlocksLethal bool
	// PriceReanimatingEngines prices Whip of Erebos (reanimate_engine.go,
	// #7901): a one-turn return (TargetPurpose.ReanimatesForTurn) by the
	// creature it is for the turn, as unearth is, and the cast of a
	// permanent with a declared reanimating activated row by
	// reanimateEngineShare of the best creature card in the bot's
	// graveyard, plus what its static keyword grants
	// (AbilityRow.GrantsKeywords) add to the bot's creatures. On in
	// DefaultConfig; off in BaselineConfig.
	PriceReanimatingEngines bool
	// ReanimateLeavesWithOwner prices a reanimation pick owned by an
	// opponent the bot's swing kills this turn at nothing: the card
	// leaves the game with its owner (CR 800.4a; owner_leaves.go,
	// #7022). On in DefaultConfig.
	ReanimateLeavesWithOwner bool
	// PriceGraveyardToHand prices a graveyard pick whose clause puts the
	// card, or a duplicate of it, into the bot's hand
	// (TargetPurpose.ToHand, #7071, graveyard_to_hand.go) at what the
	// card is worth in hand, whoever owns the graveyard. Off, an
	// opponent's card keeps the flat OwnPermanentTarget. On in
	// DefaultConfig.
	PriceGraveyardToHand bool
	// CastSeesOpponentCards finds the card a cast names in an opponent's
	// hand or library when the view shows it, so a free cast of an
	// opponent's card (Silent-Blade Oni, Extract Brain) is priced as that
	// card under the bot's control, not as an unknown card at −1.20
	// (opponent_cards.go, #7270). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-blindtheircards`.
	CastSeesOpponentCards bool
	// CastPickNeedsMana holds a permanent whose triggered row lets the
	// bot cast an opponent's instant or sorcery card this turn
	// (TargetPurpose.CastsThisTurn: Dire Fleet Daredevil) while the best
	// such spell would be stranded: payable on a turn the bot casts the
	// permanent with its whole mana, not with what is left now
	// (cast_pick.go, #7322). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-strandpick`.
	CastPickNeedsMana bool
	// PriceGraveyardExile prices a graveyard target a row or spell
	// declares it exiles (TargetPurpose.Exiles, #4559, mana_sink.go) by
	// what the exile takes away, plus the +1/+1 counter ExileGrows puts on
	// the source: a card of the bot's own costs what a cost that exiled it
	// would (fuelValue), an opponent's denies FuelIdle (FuelFloor for a
	// land), the unseen recursion it could feed. Needs PriceTargetPurposes.
	// Off (the baseline) prices the pick as cardTargetValue always did:
	// the bot's own card as one it could use, an opponent's at
	// OwnPermanentTarget.
	PriceGraveyardExile bool
	// SinkManaLast spends a repeatable mana sink last (#4559,
	// mana_sink.go): an activation of the bot's own permanent whose only
	// cost is mana is taken only when no other move clears its bar, and
	// the turn plan is weighed against the best move that is not one. Off
	// lets it outbid the turn's spells one window at a time, as before.
	SinkManaLast bool
	// PriceSweeps turns on ADR 0126 §4: a declared sweep is priced as
	// the change in ScoreEval with the permanents it removes taken off
	// the board (sweepValue), so the bot stops casting a wipe onto its
	// own winning board. Off (the zero value) is the pre-S66 proxy.
	PriceSweeps bool
	// DiscardCostByCard turns on the discard half of ADR 0126 §7: a
	// card discarded to pay a spell's additional cost costs what it is
	// worth to the bot (cardValue), not a flat Weights.Hand. Off (the
	// zero value) is the pre-S66 flat price.
	DiscardCostByCard bool
	// AltDiscardByCard prices a land an alternative cost discards from
	// hand (jump-start, retrace, Snag's Forest) as DiscardCostByCard
	// prices an additional cost's discard (alt_cost_discard.go, #7983).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:AltDiscardByCard`, where it is fuelValue, a card
	// in hand on top.
	AltDiscardByCard bool
	// LastLandDiscard is what discarding the last land in hand costs on
	// top of its cardValue while the bot is short of LandsWanted: the
	// land drop it may miss (discardCost).
	LastLandDiscard float64
	// DiscardCountsAllSources prices a discarded card against the mana
	// sources the bot controls, tapped or not (manaSources), rather than
	// the mana it has untapped right now (discard_cost_sources.go, #7814). A
	// bot that tapped out in its main phase keeps its lands tapped
	// through every opponent's turn, so read off the untapped count a
	// ninth land is "wanted" and the last land in hand pays
	// LastLandDiscard: Thrill of Possibility pitching a spare Swamp with
	// eight lands out was priced −1.30. On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:DiscardCountsAllSources`.
	DiscardCountsAllSources bool
	// PriceDiscardPayoffs turns on ADR 0126's amendment of 2026-10-06:
	// discarding a card that one of the bot's own triggered rows
	// declares a discard_payoff for (Mary Read's Treasure for an
	// Island, Marauding Mako's counter for any card) costs what that
	// payoff pays less (discard_payoff.go). Off (the zero value) prices
	// a discard by the card alone.
	PriceDiscardPayoffs bool
	// SelfReplacingDiscards turns on ADR 0126's amendment of 2026-10-12
	// (#2457, self_replacing.go): discarding a nonland card whose hand row
	// turns it into a card (cycling's declared draw, typecycling's or
	// transmute's tutor) costs SpellPerMana per mana of that row less, the
	// mana a discard spares cycling it, and never less than the card
	// cycling would find. Off (the zero value) prices it by the card alone.
	SelfReplacingDiscards bool
	// PriceImpulse prices a declared `impulse` (#2480, impulse.go): a
	// card exiled that the bot may play this turn is worth Weights.Hand
	// in its own main phase with an empty stack, when it has a land drop
	// or two mana left to play it, and nothing elsewhere. Off (the zero
	// value) leaves such a row at ActivateBase, as before.
	PriceImpulse bool
	// OneShotManaAsToken prices a token that makes mana only by
	// sacrificing itself (a Treasure), given up to pay a cost, at
	// TokenWeight, what making one is worth, rather than at a repeatable
	// mana source's board value (#2480, impulse.go). Off (the zero
	// value) charges its board value.
	OneShotManaAsToken bool
	// PriceExert turns on ADR 0130 §9 (owner decision 4): the twin
	// attack move that exerts its attacker is priced by what the
	// exert's rows declare against what the creature gives up by
	// staying tapped (exert.go), and taken when it is worth more than
	// the plain attack. Off (the zero value) never exerts.
	PriceExert bool
	// PriceMillCost prices a "Mill N cards" cost (#3870,
	// legal.MoveCost.Mill; mill_cost.go): each milled card at what a
	// dredge already pays for one (millValue, the graveyard's fuel
	// read, less the Library weight), and a move that would leave the
	// library under DredgeLibraryFloor declined. Off (the zero value)
	// reads the mill as free, as before.
	PriceMillCost bool
	// PriceLibraryExileCost prices an "Exile the top N cards of your
	// library" cost (#3966, legal.MoveCost.LibraryExile;
	// library_exile_cost.go) as a mill without the graveyard fuel: each
	// card at the Library weight it was, and a move that would leave the
	// library under DredgeLibraryFloor declined. Off (the zero value)
	// reads the exile as free, as before.
	PriceLibraryExileCost bool
	// ExertCostWeight scales an exert's cost: the creature's next-turn
	// attack value plus its blocking value across the opponents' turns.
	ExertCostWeight float64

	// LandColorNeed breaks a land search's ties by colour (#2677,
	// card_choices.go): a land is worth this much more per colour it
	// makes that the hand or commander asks for, scaled down by the
	// sources of that colour the bot already has, and a little for a
	// colour nothing asks for, so a dual beats a basic. Zero (the
	// baseline) takes the first land offered, every land being one flat
	// cardValue.
	LandColorNeed float64
	// SearchUntappedLands charges a searched land that enters tapped by
	// its own text the gap between an untapped and a tapped mana source,
	// and gives one that enters untapped and makes a card in hand
	// castable landUnlockBonus (search_entry.go, #6634). Off (the
	// zero value, the baseline and the arena's `heuristic-tappedfetch`)
	// prices both alike.
	SearchUntappedLands bool
	// SearchLandFit (#7184, search_entry.go) refines SearchUntappedLands
	// for two more shapes: a searched land that asks for life to enter
	// untapped (a shockland's land_entry "pay_life") costs the cheaper of
	// that life and the tapped gap, so Underground Sea is taken over
	// Watery Grave; and a land's unlock bonus also counts what it makes
	// castable at the bot's next main phase (every source untapped, the
	// commander included), so a basic for a colour this turn's tapped
	// lands lack no longer beats the one the hand still needs. Off (the
	// baseline and the arena's `heuristic-searchlandflat`) prices both as
	// before.
	SearchLandFit bool
	// SearchColorsAhead (#7184, search_colors.go) reads a land search's
	// colour need further ahead than LandColorNeed's hand and command
	// zone: a commander already on the battlefield still asks for its
	// colours (they stand for the library's cards), and each land in the
	// bot's hand counts as a source of the colours it makes. A Jund deck
	// with Lord Windgrace out and one red source takes the Mountain, not
	// a third black source or a Forest beside two more in hand. Off (the
	// baseline and the arena's `heuristic-searchcolorsnow`) reads the
	// hand, the command zone and the battlefield's sources only.
	SearchColorsAhead bool
	// SearchFillsShortColor (#7343, search_short_color.go) prices a
	// searched land by its best colour rather than the sum of its
	// colours, adds searchShortColorBonus for each colour it makes that
	// a card the bot needs has more pips of than the bot has sources,
	// and adds what a landfall row that pays only for a land subtype
	// (Titania, Nature's Force's Forest) pays for a land that has it.
	// Overgrown Tomb beats Canopy Vista for Yawgmoth's {B}{B}, Sacred
	// Foundry beats Raffine's Tower in a deck short of red, and a Forest
	// beats a second Island beside Titania. Off (the baseline and the
	// arena's `heuristic-searchcolorsum`) prices it as SearchColorsAhead
	// does.
	SearchFillsShortColor bool
	// PriceLandWorth (#7612, land_worth.go) reads what a land is worth to
	// the bot the same way wherever it picks one or gives one up: the
	// commander's hybrid colours and {C} pips count as needed; a Tron
	// piece counts what it taps for on every prompt, and restricted mana
	// (Shrine of the Forsaken Gods) when a held spell may spend it; a land
	// headed for the hand enters as the board and the hand let it; off the
	// bot's turn a land unlocks only instants and flash; a mana rock given
	// up is priced by its colours, as a land is; and a hideaway hides the
	// land whose colours the hand asks for. Off (the baseline) each prompt
	// keeps its own partial reading.
	PriceLandWorth bool
	// SearchNextTurnAnyEntry (#7184, search_entry.go) gives SearchLandFit's
	// next-turn unlock bonus to a searched land whatever way it enters: a
	// tapped land, a shockland let in tapped, or a land a search puts
	// tapped is untapped at the bot's next main phase too. Off (the
	// baseline and the arena's `heuristic-searchnextuntapped`) gives it
	// only to a land that enters untapped, so a basic beat a dual that
	// unlocks the same card and makes one more colour.
	SearchNextTurnAnyEntry bool
	// SearchReadsDest (#7184, search_entry.go) reads where a land search
	// puts the land (the prompt's search_dest and search_enters_tapped).
	// A land headed for the hand after the turn's land drops are spent
	// makes nothing castable this turn, so only its next-turn unlock
	// counts; a land the search itself puts onto the battlefield tapped
	// (Cultivate's first land) unlocks nothing this turn either, and its
	// own enters-tapped clause costs it nothing more. Off (the baseline
	// and the arena's `heuristic-searchdestblind`) prices every searched
	// land as if it entered the battlefield as its own text says.
	SearchReadsDest bool
	// NextTurnHandLand (#7184, search_entry.go) counts next turn's land
	// drop in a searched land's next-turn unlock: one land from the hand
	// that can enter untapped is played beside the bot's permanents, with
	// and without the searched land. A card that hand land casts anyway is
	// no unlock, so a Plains no longer "unlocks" Atraxa next to a Godless
	// Shrine in hand. Off (the baseline and the arena's
	// `heuristic-searchnodrop`) reads the battlefield and the searched
	// land alone.
	NextTurnHandLand bool
	// ReadComputedMana (#7249, computed_mana.go) reads a mana row's
	// `produces_now` as its `produced` when the row's output is computed
	// (the Tron lands, Gaea's Cradle, Cabal Coffers), on the battlefield
	// and on a search's options. A search then prices Urza's Tower beside
	// a Mine and a Power-Plant as the three mana it adds, and
	// manaSources counts an assembled Tron as seven. Off (the baseline
	// and the arena's `heuristic-computedmanablind`) such a row reads as
	// one mana of no colour.
	ReadComputedMana bool
	// LandGiveUpColors (#7258, land_give_up.go) prices a land the bot
	// gives up (a sacrifice for a payoff such as Yuma's draw, an
	// Annihilator or karoo pick among its own permanents, and since #7496
	// an effect's sacrifice_choice such as Custody Battle's) by the colours
	// it makes as well: the last source of a colour the hand or
	// commander needs is kept, a redundant basic goes. Off (the baseline
	// and the arena's `heuristic-landgiveupflat`) every land of one mana
	// is priced alike and the first offered goes.
	LandGiveUpColors bool
	// LandGiveUpKeepsEntry adds to a land given up the entry it gives a
	// land in hand (land_give_up_entry.go, #7911, judged61): a battle
	// land's basics, a checkland's types, a slowland's count. Needs
	// LandGiveUpColors. Off (the baseline and the arena's
	// `heuristic-without:LandGiveUpKeepsEntry`) Yuma sacrificed a Forest
	// beside two duals and Command Tower, and the Canopy Vista in hand
	// entered tapped.
	LandGiveUpKeepsEntry bool
	// CostSacrificeLandColors (bot52, cost_land_colors.go) adds
	// landGiveUpColors to a land a cast's or an activation's cost
	// sacrifices (Harrow, Deadly Dispute, Crop Rotation), so the cost
	// gives up a redundant basic before Command Tower or a dual. Off (the
	// baseline and the arena's `heuristic-without:CostSacrificeLandColors`)
	// every land of one mana costs alike and the first offered goes.
	CostSacrificeLandColors bool
	// PriceControlTax (#7496, control_tax.go) weighs "an opponent gains
	// control of this creature unless you sacrifice a land" (Custody
	// Battle): the creature against the land and the next upkeep's. Off
	// (the baseline and the arena's `heuristic-controltaxpaid`) a land
	// goes every upkeep.
	PriceControlTax bool
	// SearchEntryByBoard (#7266, search_entry_board.go) reads a searched
	// land's entry with landEntry, the land drop's resolver, so a battle
	// land with fewer than two basics out, a check land without its type
	// and a slow land early pay the tapped gap. Off (the baseline and the
	// arena's `heuristic-searchentryraw`) reads the land's own land_entry
	// only, so such a land is priced as if it entered untapped.
	SearchEntryByBoard bool
	// SearchLaterLandfall (#7224, search_landfall.go) adds to a searched
	// land what the bot's landfall payoffs will pay for a land it brings
	// after itself: the one a fetch land fetches, less the life that
	// costs, or the one a bounce land returns for this turn's land drop.
	// Off (the baseline and the arena's `heuristic-searchlandfallblind`)
	// neither landfall is counted, and a fetch is a colourless land.
	SearchLaterLandfall bool
	// DiscardByDistance prices a card the bot discards from its own
	// hand by how far it is from castable (#2691, card_choices.go
	// handKeepValue): DistanceDiscount per mana it is short, counting
	// lands in hand and colours, with spells at DiscardSpellPerMana so
	// spells and permanents share a scale, and a land at what it brings
	// the rest of the hand closer to castable. Off (the zero value) is
	// cardValue's flat x0.6, which keeps a 7-drop on two lands and
	// pitches the cheap spell.
	DiscardByDistance bool
	// DeadWipeKeepShare is the share of its keep value a wipe in hand
	// (a card whose purpose declares a sweep) keeps in a discard while
	// the sweep would cost the bot more than its opponents on today's
	// board (card_choices.go deadWipeShare, #6636). Zero (the
	// baseline and the arena's `heuristic-keepwipes`) keeps it at its
	// mana value like any other spell.
	DeadWipeKeepShare float64
	// PriceOwnUpkeep weighs a mana "unless you pay" that the bot's own
	// permanent asks in the bot's own upkeep (cumulative upkeep, echo)
	// against the casts the mana buys this turn, and declines when they
	// are worth more than the permanent (upkeep_cost.go, #6635).
	// Off (the zero value, the baseline and the arena's
	// `heuristic-paysupkeep`) pays every such cost it can.
	PriceOwnUpkeep bool
	// DistanceDiscount is the factor a discard candidate is multiplied
	// by for each mana it is short of castable.
	DistanceDiscount float64
	// DiscardSpellPerMana is an instant's or a sorcery's worth per mana
	// value in a discard: about what a creature's body prices per mana,
	// where SpellPerMana is the cast-time proxy.
	DiscardSpellPerMana float64
	// DiscardLandFloor is the least a land in hand is worth in such a
	// discard while the bot has fewer than RampWantCap mana sources: the
	// land drop it will want later, whatever the hand holds now. At the
	// default it keeps the pre-#2691 order between a land and a spell,
	// with both on the new scale: a land beats a two-mana spell and loses
	// to a three-mana one (1.5 against 0.6 per mana before, 2.5 against
	// 1.0 now).
	DiscardLandFloor float64
	// LandFloorCountsHand gives a land in hand DiscardLandFloor only while
	// the bot's sources and the other lands in its hand stay below
	// RampWantCap without it (surplus_land.go, #6768). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-landfloorall`, which give every land the floor below
	// seven sources.
	LandFloorCountsHand bool
	// RockCoversLand counts a mana rock in hand that the bot's sources
	// already cast toward LandFloorCountsHand's RampWantCap, as a land in
	// hand counts (surplus_land.go, #6768): at six lands with Talisman of
	// Creativity in hand, a Mountain is a surplus land, not the seventh
	// source. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-rocksnoland`.
	RockCoversLand bool
	// PricePutsFromHand prices a choose_cards prompt that puts the card
	// it names from the bot's hand onto the battlefield (#2680,
	// puts.go): Uro's land, Eureka Moment, Growth Spiral, the
	// `choose_destination` the prompt carries. The named card is worth
	// what it keeps in hand plus what it adds on the battlefield, so a
	// land is put while lands are wanted (and still put after). Off
	// (the zero value) prices the prompt as a discard of the named card.
	PricePutsFromHand bool
	// PriceOwnPermanentPicks scores a fixed-count own_permanents pick
	// (a karoo's "return a land you control", Lotus Field's sacrifice)
	// by what each named permanent is worth to keep (#2680, puts.go):
	// the cheapest goes, a land priced by the mana it makes. Off (the
	// zero value) scores every answer 0 and the enumerator's order
	// decides.
	PriceOwnPermanentPicks bool
	// PriceModePicks scores a mode_pick answer (a modal trigger's "choose
	// one" or "choose up to N") by what its bullets do for the bot (#4674,
	// mode_pick.go): each bullet's declared purpose and its best legal
	// target, so an "up to" prompt takes the bullets that help and none
	// when every bullet hurts. Off (the zero value) scores every answer 0
	// and the enumerator's first, on an "up to" prompt none, is taken.
	PriceModePicks bool
	// PriceExtraLandDrops prices a declared extra land drop (#2678,
	// puts.go): one more land this turn while the bot holds a land it
	// could not otherwise play, at ManaSource plus the ramp premium,
	// and ExtraLandDropRecurring per drop for a permanent while the
	// bot has fewer than RampWantCap mana sources. Off (the zero value)
	// prices Oracle of Mul Daya and Exploration by their bodies alone.
	PriceExtraLandDrops bool
	// PriceEntryCounters uses reliable fixed/X own-entry counters to price
	// the resolved creature body (#4322). Other replacements are not modelled.
	PriceEntryCounters bool
	// ExtraLandDropRecurring is what one extra land drop on each later
	// turn adds to a permanent's cast price.
	ExtraLandDropRecurring float64
	// PriceLandfallPayoffs adds, to every land the bot prices putting
	// onto the battlefield, what its own declared landfall payoffs pay
	// for it (#3072, landfall.go): a declared purpose's Lands (Burnished
	// Hart, Harrow), an extra land drop's lands this turn, and a land put
	// from hand. Off (the zero value) prices those lands as mana alone.
	PriceLandfallPayoffs bool
	// PriceLandfallDoublers multiplies the bot's landfall payoffs by the
	// doublers it controls (#3146, landfall.go): Ancient Greenwarden's
	// `landfall_extra_triggers` 1 makes each land pay twice. Off (the
	// zero value) prices each payoff once.
	PriceLandfallDoublers bool
	// PriceLandfallCasts adds, to the cast price of a permanent with a
	// landfall payoff or a landfall doubler, what it adds to the bot's
	// landfall over the lands it expects to put down in its next turns
	// (#3146, landfall.go): Tireless Tracker's Clues, Greenwarden's
	// doubling of a Tatyova already out. Off (the zero value) prices
	// the cast by its body alone.
	PriceLandfallCasts bool
	// LandfallPayoffKinds reads a landfall row's `doubles_counters`
	// (Mossborn Hydra), `cost` (Seer's Sundial's {2}) and `land_subtype`
	// (Titania, Nature's Force's Forest): the payoff is priced by them,
	// and goes before the land drop only when that land and the mana left
	// make it pay. Off, a row declaring any of them is read as no landfall
	// row (landfall_kinds.go, #7135). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-landfallplain`.
	LandfallPayoffKinds bool
	// LandfallQuestCounters reads a landfall row's `quest_counters` and
	// `quest_threshold` (Earthbender Ascension, #8005): the row is a
	// landfall payoff, so the card goes before the land drop, and each
	// land is priced as a share of the +1/+1 counter the threshold pays,
	// or the whole counter once the source is one land short of it. Off,
	// a row declaring them is read as no landfall row (landfall_quest.go).
	// On in DefaultConfig; off in BaselineConfig.
	LandfallQuestCounters bool
	// PriceFetchLandfall adds, to a fetch land's activation (a land
	// that sacrifices itself to put `lands` onto the battlefield), what
	// the bot's landfall payoffs pay for each land it puts down, and
	// prices lands beyond the one it replaces as ramp (#3146,
	// landfall.go). The flat ActivateBase stays under it, so a fetch is
	// cracked as before when no payoff is out. Off (the zero value)
	// prices the activation at the flat ActivateBase.
	PriceFetchLandfall bool
	// PriceTokenPayoffs adds, to every creature token a declared purpose
	// makes, what the bot's own creature-enter payoffs pay for it
	// (#3165, token_payoff.go): Purphoros's 2 damage, Impact Tremors's 1.
	// It also prices a token maker whose count is read from the board
	// (Krenko, Mob Boss: X Goblins) at TokenWeight per token. Off (the
	// zero value) prices a token by TokenWeight alone, and Krenko's
	// activation at the flat ActivateBase.
	PriceTokenPayoffs bool
	// PriceCastEnterPayoffs adds, to a creature cast, what the bot's own
	// declared creature-enter rows pay as the creature enters: Purphoros's
	// damage, Guardian Project's card, Tribute to the World Tree's card or
	// counters (cast_enter_payoff.go, #7317's first step). Off (the
	// baseline and the arena's `heuristic-castenterflat`) a creature spell
	// is priced by its own body and rows alone.
	PriceCastEnterPayoffs bool
	// SearchEnterPayoffs adds, to a card searched for, what the bot's own
	// declared creature-enter rows pay for its entry and for the creature
	// tokens it declares, when it comes soon (search_enter_payoff.go,
	// #7317): Siege-Gang Commander's four bodies under Purphoros. The
	// entry is read by PriceCastEnterPayoffs and the tokens by
	// PriceTokenPayoffs. Off (the baseline and the arena's
	// `heuristic-without:SearchEnterPayoffs`) the search reads neither.
	SearchEnterPayoffs bool
	// PriceLifeGainPayoffs adds, to a lifelink grant on the bot's
	// creature in combat made with spare mana, what its own declared
	// lifegain payoffs pay for the life-gain event that creature's damage
	// makes (#4979, lifegain_payoff.go): Heliod, Sun-Crowned's and Ajani's
	// Pridemate's +1/+1 counter. Off (the zero value) prices the grant by
	// its life alone.
	PriceLifeGainPayoffs bool
	// AttackPunishers prices the attacker that brings the bot's attack
	// to an opponent's declared attack-count trigger (#6922,
	// attack_punisher.go): Aurelia, the Law Above's 3 damage at five
	// attackers. It is never sent when the damage kills the bot, nor as
	// a spare attacker in a kill already made, nor when its attack is
	// worth less than the trigger costs. Off (the zero value) reads such
	// a permanent as its body.
	AttackPunishers bool
	// PunisherKill makes an all-in kill with attackers that stay under
	// an opponent's attack-count trigger when such a kill exists (#6922,
	// attack_punisher_kill.go): four 3/3s at a seat on 9, not a 1/1
	// first and a fifth attacker that sets off Aurelia, the Law Above.
	// Needs AttackPunishers. Off (the zero value) declares the kill's
	// attackers in the push's own order.
	PunisherKill bool
	// PricePickedRemoval prices a cast whose card declares an
	// untargeted pick (Purpose.PickedRemoval, #6921, picked_removal.go)
	// as removal of the best permanent it may pick, and scores an object
	// vote by the same removal price: Council's Judgment. Off (the zero
	// value) leaves such a cast at the cast floor and votes by the
	// permanent's board value.
	PricePickedRemoval bool
	// PriceSacrificePayoffs prices an optional "you may sacrifice X.
	// When you do, <payoff>" prompt whose trigger row declares the payoff
	// (Purpose.SacrificePayoff, #6984, sacrifice_payoff.go) as the payoff
	// less X's sacrifice cost: Ziatora, Skyfisher Spider, Chitterspitter,
	// Promise of Aclazotz. Off (the zero value) leaves every answer at 0,
	// so "choose nothing" wins.
	PriceSacrificePayoffs bool
	// PriceNamedSacrificePayoffs also prices the payoffs #7668 declares
	// (named_sacrifice_payoff.go): fixed damage, damage only a creature
	// or only an opponent or planeswalker can take, "destroy target
	// creature", +1/+1 counters on the source. It also leaves out of
	// every sacrifice payoff a permanent that can't be its target
	// (hexproof, shroud, protection). Needs PriceSacrificePayoffs. Off
	// (BaselineConfig and the arena's
	// `heuristic-without:PriceNamedSacrificePayoffs`) such a payoff is
	// worth nothing, so Bolg of the North's prompt is declined. On in
	// DefaultConfig.
	PriceNamedSacrificePayoffs bool
	// SacrificeReturnsTarget prices a declared sacrifice payoff that
	// returns the row's own graveyard target to the battlefield
	// (SacrificePayoff.ReturnsTarget, data50, sacrifice_return.go) at
	// what the returned permanent is worth: Spirit-Sister's Call. Off
	// (the zero value) leaves that payoff at 0, so "choose nothing"
	// wins, as before; the arena's `heuristic-sisterreturnfree`.
	SacrificeReturnsTarget bool
	// SacrificePickReadsPayoff adds, to each answer of a sacrifice_choice
	// that the bot's own triggered row asks, the payoff that row declares
	// (Purpose.SacrificePayoff) for the permanent named, and prices
	// SacrificePayoff.DrawsAtPower at the sacrificed creature's power in
	// cards (#7804, sacrifice_power_payoff.go): Altar of the Wretched gives
	// up a 2-power creature, not a 0-power one. Off (the zero value)
	// prices the pick as the sacrifice alone, as before.
	SacrificePickReadsPayoff bool
	// DiscardSeesGraveyard prices a discard the bot picks by what the
	// card still does (#7242, discard_graveyard.go): a hand card with
	// flashback the bot can pay (CardView.FlashbackCost, FlashbackLife)
	// keeps 1 − FuelRecast of its keep value, since it is cast again
	// from the graveyard, and a spell whose own declared life loss
	// (Purpose.DamagesController: Anguished Unmaking's 3) is at least the
	// bot's life is a dead card, kept at nothing. It also stops a hand
	// cast crediting a flashback whose life the bot can't pay. Off (the
	// zero value) prices both by mana value, and a flashback that pays
	// life is not credited at all.
	DiscardSeesGraveyard bool
	// DiscardSeesUncastable prices a card the bot weighs in hand by two
	// more ways it can't be cast to any use (#7242,
	// discard_uncastable.go): a {C} pip counts toward the mana it is short
	// (CR 107.4c), so Eldrazi Confluence on Islands and Swamps is two
	// short, and an instant or sorcery whose own draw is more cards than
	// the bot's library holds keeps nothing (CR 704.5b). Off (the zero
	// value) prices {C} as generic mana and never counts the library.
	DiscardSeesUncastable bool
	// DiscardKeepsAnswers charges answerInHandKeep more for discarding a
	// card that declares it removes something or counters a spell (#7242,
	// discard_answers.go), discounted for the mana the bot is short of it.
	// Off (the zero value) prices it by mana value or body alone.
	DiscardKeepsAnswers bool
	// DiscardSeesReturn credits FuelRecast of a card's keep value to its
	// discard when it declares that it returns itself from the graveyard
	// (Purpose.SelfReturn) for a price the bot can pay (#7242,
	// discard_return.go): Bloodghast, Master of Death. Off (the zero
	// value) charges the whole card.
	DiscardSeesReturn bool
	// SacrificeSeesReturn charges a sacrifice of a nontoken permanent the
	// bot owns, whose row returns it from the graveyard for a price the
	// bot can pay, 1 − FuelRecast of its price, as DiscardSeesReturn
	// credits its discard: an edict's pick, a sacrifice choice and an
	// outlet's payment (sacrifice_self_return.go, #8144, bot106). Off
	// (the baseline and `heuristic-without:SacrificeSeesReturn`)
	// Bloodghast costs its whole body.
	SacrificeSeesReturn bool
	// DiscardKeepsEntryPayoffs, DiscardKeepsVehicles and
	// DiscardKeepsScarceColor read the bot's board in a hand card's keep
	// value (discard_board.go, #7615): a creature card adds the
	// creature-enter payoffs the bot controls (Purphoros), a Vehicle is
	// worth at least half its crewed body while the bot has a creature,
	// and between two lands of one price the colour with fewer sources is
	// kept. Off (the baseline) a card is kept at its body or mana value,
	// and equal lands in hand order.
	DiscardKeepsEntryPayoffs bool
	DiscardKeepsVehicles     bool
	DiscardKeepsScarceColor  bool
	// ShortPaysPipsOnce counts how far a hand card is from its coloured
	// pips with each source paying at most the mana it makes, so one {R/W}
	// land does not cover {R}{W} (color_short.go, #7615). Off (the
	// baseline), a source counts once for every colour it can make.
	ShortPaysPipsOnce bool
	// DiscardKeepsLastLand keeps the only land in hand at LastLandDiscard
	// more while the bot has fewer than LandsWanted sources, in a discard
	// it is told to make as in one that pays a cost (color_short.go,
	// #7615). Off (the baseline), only the cost charges it.
	DiscardKeepsLastLand bool
	// DiscardSeesDeadCards prices four more cards the bot has no use for
	// (#7242, discard_dead_cards.go). A spell whose cast an opponent's
	// punisher (TargetPurpose.DamageIsCastMV: Kaervek the Merciless) turns
	// into lethal damage, and one that adds mana for each of something
	// nobody has (Purpose.ManaCounted: Brightstone Ritual), keep nothing.
	// A spell that only fetches lands is spare once the bot wants no more
	// mana, kept just over a surplus land. A land behind the ones the bot
	// plays by the end of its next turn loses DiscardLandFloor when those
	// cast everything it holds. Off (the zero value) reads none of them.
	DiscardSeesDeadCards bool
	// DiscardSeesGains prices a discard the bot picks by what it gets
	// (#7242, discard_gains.go): the extra card Lord Windgrace's +2 draws
	// for a land, a land it can still play or return from its graveyard,
	// and the creature a reanimation it can use would bring back. It also
	// declines to exile that creature (Currency Converter). Off (the zero
	// value) prices a discard by what the card is worth in hand.
	DiscardSeesGains bool
	// DiscardSeesCheapFlashback adds to the flashback DiscardSeesGraveyard
	// credits the mana it saves over the hand cast, less the life it pays
	// (#6768, discard_graveyard.go): at seven sources Deep Analysis
	// ({3}{U}, flashback {1}{U} and 3 life) goes before Rapid
	// Hybridization. Off (the zero value) credits every flashback the
	// same share of its card.
	DiscardSeesCheapFlashback bool
	// SacrificeSurplusLands prices a land given up for a declared
	// sacrifice payoff (Yuma, Proud Protector's draw, #6984) at a
	// surplus land's keep value (landWantedValue past LandsWanted) once
	// the bot's other mana sources and the lands in its hand reach
	// RampWantCap and nothing it holds needs more mana. Off (the zero
	// value) charges the land its board value and the card, so a land
	// never went for a card.
	SacrificeSurplusLands bool
	// PriceSelfEvasion prices an untargeted row that makes its own
	// source unblockable this turn (Purpose.Pump with CantBeBlocked:
	// Ghostly Pilferer's discard, #6809, self_evasion.go) by the attack
	// it opens (pumpAttackGain), in place of ActivateBase or the answer
	// price of a combat grant with nothing to answer. Off (the zero
	// value) keeps those.
	PriceSelfEvasion bool
	// PriceAnimateAttacks prices a row of the bot's own whose target
	// entry declares Animates (Llanowar Loamspeaker's land made a 3/3
	// haste creature, #6665, animate_attack.go) by the attack the
	// animated permanent makes this turn, in place of ActivateBase. Off
	// (the zero value, and the arena's `heuristic-noanimateattacks`)
	// keeps ActivateBase.
	PriceAnimateAttacks bool
	// PriceExiledCopyTokens prices a row of the bot's own that makes a
	// token copy of a creature card exiled with its source (Mimic Vat,
	// Soul Foundry) by that copy: a hasty copy exiled at the next end step
	// by its attack this turn and its enters effect, as an unearth; a
	// lasting one as the permanent (exiled_copy_token.go, #8194). Off (the
	// baseline and the arena's `heuristic-without:PriceExiledCopyTokens`)
	// the row kept the flat token price whatever was exiled.
	PriceExiledCopyTokens bool
	// DelveSavesMana pays a delve spell the bot has decided to cast with as
	// many graveyard cards as its cost takes, when nothing the bot can see of
	// its own uses its graveyard and the mana saved has a use this turn
	// (delve_saves.go, #7318). Off in BaselineConfig and the arena's
	// `heuristic-delveflat`.
	DelveSavesMana bool
	// PricePlusMinusX prices a row that gives its target "+X/-X until end
	// of turn" with X announced (Chatterfang, Squirrel General, #6809,
	// plus_minus_x.go) pick by pick: an opposing creature it kills at its
	// removal price, the bot's own it kills at what it is worth, a
	// survivor at nothing. Off (the zero value) keeps the declared
	// benefit's price, which reads an opposing pick as a gift.
	PricePlusMinusX bool
	// PayoffManaEngines charges a sacrifice payoff's fodder for the mana
	// its tap makes past the first (ManaSource each), as
	// ownPermanentKeep counts a karoo: the board value counts a mana
	// creature as one source, so Jegantha's five mana read as cheaper fodder for
	// Ziatora's fling than a 4/4 that could not attack
	// (judged-2a7bade5-1417-s0, #6724, sacrifice_payoff.go). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nopayoffmana`.
	PayoffManaEngines bool
	// RemovalSeesAttackGrowth prices removing an opponent's creature
	// whose own attack trigger doubles its +1/+1 counters (Kalonian
	// Hydra, Purpose.DoublesTeamCounters on a self_attacks row) at the
	// size its next attack makes it (#6921, picked_removal.go). Off (the
	// zero value) prices it at its size now.
	RemovalSeesAttackGrowth bool
	// PriceDrawPunishers charges each card a move draws for the bot the
	// life its opponents' declared per-draw punishers make it lose
	// (#6920, draw_punisher.go): Sheoldred, the Apocalypse's 2. Off (the
	// zero value) prices a draw by its cards alone.
	PriceDrawPunishers bool
	// PriceSacrificePunishers charges each permanent a move sacrifices
	// (Treasures its payment cracks included) the poison its opponents'
	// declared per-sacrifice punishers give the bot, and refuses a move
	// that reaches ten counters (#7023, sacrifice_punisher.go): Bloodroot
	// Apothecary's 2 for a noncreature token. Off (the zero value) prices
	// a sacrifice by the permanent alone.
	PriceSacrificePunishers bool
	// LifelinkTeamDrain prices a lifelink grant on the bot's attackers
	// once they are declared by the damage each deals (blocked or not),
	// as life at the bot's life price, plus what the bot's declared
	// "whenever you gain life, target opponent loses that much life"
	// rows turn that life into, counted toward the kill (#6919,
	// lifelink_drain.go): Vito, Thorn of the Dusk Rose's team grant.
	// Off (the zero value) prices a keyword-only grant after blocks by
	// the power it adds, which is none.
	LifelinkTeamDrain bool
	// PriceSpareTokens prices a spare creature token sacrificed to pay a
	// cost at the blocker it is rather than its body (#4991,
	// spare_token.go): a token is spare when the bot still controls
	// SpareTokenKeep other tokens with the same body after the payment.
	// So Sai, Master Thopterist trades two of its Thopters for a card
	// once it has four. Off (the zero value, DefaultConfig and
	// BaselineConfig) prices every sacrificed token at its board value:
	// in #4991's arena the price lost head-to-head, so it ships off and
	// the arena's `heuristic-sparetokens` turns it on (docs/bot-testing.md).
	PriceSpareTokens bool
	// SpareTokenKeep is how many copies of a token body the bot keeps
	// at their full price under PriceSpareTokens.
	SpareTokenKeep int
	// PriceSourceCounters prices the +1/+1 counters an activated row of
	// the bot's own declares it puts on its own source
	// (Purpose.SourceCounters, #5083, source_counter.go) at Weights.Power
	// plus Weights.Toughness each, in place of the flat ActivateBase. So
	// Hangarback Walker grows in the bot's own main phase with spare
	// mana. Off (the zero value, DefaultConfig and BaselineConfig) prices
	// the row at ActivateBase, so the Walker grows in the end step before
	// the bot's untap, where the tap costs nothing: in #5083's arena the
	// price lost head-to-head, so it ships off and the arena's
	// `heuristic-sourcecounters` turns it on (docs/bot-testing.md).
	PriceSourceCounters bool
	// PriceUntappedSourceCounters prices those counters for a row whose
	// cost does not tap its source, whatever PriceSourceCounters says,
	// and charges such a row no flat blocker (#6809, source_counter.go):
	// Bristling Hydra's energy was never spent in 320 games. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nofreecounters`.
	PriceUntappedSourceCounters bool
	// SourceCounterSkipsSacrificedSource prices no counter for a
	// "put a +1/+1 counter on this creature" row whose move sacrifices
	// that creature (#7837, sacrificed_source_counter.go): Carrion
	// Feeder no longer sacrifices itself for a counter that goes
	// nowhere. Off (the zero value) prices the counter as if the source
	// stayed, as before.
	SourceCounterSkipsSacrificedSource bool
	// PurposedRowsKeepBlocker charges a priced row of a creature's own
	// whose cost does not tap it no flat blocker in the bot's own main
	// phase (#7008, moves.go): the creature stays untapped, so it
	// blocks as before. Outside a sorcery-speed window the charge stays
	// beside the instant bar (a judged hold, Lion Sash in an opponent's
	// main phase, crossed it by 0.02 without the charge). Ant Queen's
	// token row priced 0.50 less the flat 0.30 and sat under the pass
	// bar in every window of 228 precon games. A row with no priced
	// purpose keeps the flat charge (ADR 0126 owner decision 6). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-rowblocker`.
	PurposedRowsKeepBlocker bool
	// PriceTokenBodies prices each creature token a purpose declares
	// with its body (CreatureTokenPower/CreatureTokenToughness and
	// CreatureTokenKeywords) as the board prices a creature of that body,
	// summoning-sick, times TokenBodyShare, never below TokenWeight
	// (#7011, token_body.go). Off (BaselineConfig and the arena's
	// `heuristic-flattokens`) prices it at the flat TokenWeight.
	PriceTokenBodies bool
	// PriceHandAnthems prices the cast of a permanent with a declared
	// anthem (CardView.Anthems on a hand card: the creatures it would
	// reach now) by what it adds to them: each creature's value pumped
	// less its value now, the bot's own counted up and an opponent's
	// down (hand_anthem.go, #8173, bot111: Glorious Anthem was +0.80
	// beside 0 or 8 creatures, Legion Lieutenant +1.86 beside 10 Vampire
	// tokens). Off (the baseline and `heuristic-without:PriceHandAnthems`)
	// the cast keeps its flat price.
	PriceHandAnthems bool
	// PriceFaceDownBodies prices each face-down 2/2 a purpose declares
	// its row puts onto the battlefield under the bot's control
	// (Purpose.FaceDown: Mastery of the Unseen's and Scroll of Fate's
	// manifest) as a declared 2/2 creature token's body is priced, never
	// below TokenWeight (#7916, face_down_body.go). Before it the row
	// declared nothing and kept the flat activation price (+0.50):
	// Mastery's manifest was taken in 0 of 67 offers in data72's games.
	// On in DefaultConfig; off in BaselineConfig, where the row keeps
	// that flat price.
	PriceFaceDownBodies bool
	// TokenBodyShare is the share of a creature's value a token of the
	// same body is worth (#7011): it dies to the same removal and a
	// bounce ends it (CR 111.7), and it has no card behind it.
	TokenBodyShare float64
	// PriceSorcerySourceCounters prices those counters for a row that
	// may be activated only as a sorcery, whatever PriceSourceCounters
	// says (#6665, source_counter.go): outlast (Abzan Falconer) was never
	// used. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noengines7`.
	PriceSorcerySourceCounters bool
	// PriceGraveyardLands prices a row that returns every land card from
	// the bot's graveyard (Purpose.LandsFromGraveyard, #6809,
	// graveyard_lands.go) as that many lands put onto the battlefield
	// tapped, and below passing with none. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noengines7`.
	PriceGraveyardLands bool
	// LandReturnPayoffs adds to that price the landfall rows the returned
	// lands are known to trigger and the death payoffs of the creature
	// sacrificed, charges its source without the rows it has used, and
	// makes the return before the turn's land drop (land_return.go, #7150:
	// Aftermath Analyst beside Titania, Nature's Force). Needs
	// PriceGraveyardLands. On in DefaultConfig; off in BaselineConfig.
	LandReturnPayoffs bool
	// PriceOpponentDiscards prices a row whose opponents each discard
	// (Purpose.EachOpponentDiscards) by what the discards take from each
	// opponent with a card in hand (#6665, opponent_discard.go). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noengines8`.
	PriceOpponentDiscards bool
	// PriceNextSpellLife prices a row that lets the bot pay life rather
	// than the mana cost of its next spell this turn
	// (`next_spell_for_life`, #6665, next_spell_life.go: Marshland
	// Bloodcaster) by the best card in hand it lets the bot cast now and
	// could not otherwise, at NextSpellLifeShare of its worth, less the
	// life. Off, the arena's `heuristic-nonextlife`, the row keeps the
	// flat ActivateBase.
	PriceNextSpellLife bool
	// PriceNextSpellReductions prices an activated row that makes the
	// bot's next spell this turn cheaper (`next_spell_reduces`, Kaza, Roil
	// Chaser; next_spell_cheaper.go, #7896) by the best card in hand it
	// lets the bot cast in this window and could not otherwise, at
	// nextSpellCheaperShare of its worth, and below passing when there is
	// none. Off, the row keeps the flat ActivateBase. On in DefaultConfig;
	// off in BaselineConfig.
	PriceNextSpellReductions bool
	// PriceBattlefieldTutors adds BattlefieldTutorWeight hands for each
	// card a purpose searches out onto the battlefield rather than into
	// the hand (`tutors_onto_battlefield`, #6665: Kuldotha Forgemaster),
	// the cast it skips. Off, the arena's `heuristic-nofieldtutors`, such
	// a card is priced as a tutor to hand.
	PriceBattlefieldTutors bool
	// BattlefieldTutorWeight is that extra, in hands (purpose.go).
	BattlefieldTutorWeight float64
	// NextSpellLifeShare is the share of a card's worth that casting it
	// this turn, for life, is worth (next_spell_life.go).
	NextSpellLifeShare float64
	// PriceTeamPumps prices an activated row of the bot's own that
	// declares a team pump until end of turn (Purpose.TeamPump, #4320,
	// team_pump.go): Purphoros, God of the Forge's "{2}{R}: Creatures you
	// control get +1/+0 until end of turn." It is worth the attack the
	// pump adds to each of the bot's creatures this turn
	// (pumpAttackGain) and to each of its blocks (the attacker a blocker
	// now kills, the blocker that now survives), plus CombatGrant once
	// when that is something and a creature is in combat before damage,
	// in place of the flat ActivateBase: nothing in a main phase with no
	// creature to attack, nothing after combat damage, and nothing for a
	// chump block it does not change. In combat with mana the turn's
	// later casts do not need, it clears LeftoverThreshold. Off
	// (BaselineConfig and the arena's `heuristic-noteampumps`) keeps
	// ActivateBase in every window.
	PriceTeamPumps bool
	// PumpUnblockedAttackers lets an untargeted self power pump on the
	// bot's own attacker that no creature blocks, after blocks, clear
	// the spare-mana-in-combat bar as a targeted pump does (#7797,
	// unblocked_pump.go): Shivan Dragon's firebreathing was never used
	// in 197 windows of data65's Standard games. When the pumps the
	// bot's mana pays make the attack lethal, mana kept for a later cast
	// doesn't hold it back. On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-without:PumpUnblockedAttackers`.
	PumpUnblockedAttackers bool
	// PriceFinishers prices a cast whose card declares a team pump
	// (Overrun, Craterhoof Behemoth's enters effect) by the attack it
	// makes this turn and by LethalBonus when the whole team pumped makes
	// an all-in swing lethal, and an X drain (Exsanguinate) by the life
	// it drains and LethalBonus for each seat it kills (finisher.go,
	// #6594). Off, Overrun and Exsanguinate were the mana-value proxy and
	// Craterhoof a 5/5 body. On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-nofinishers`.
	PriceFinishers bool
	// FinishersCountPayment prices a team pump cast once it is paid for
	// (#7697, finisher_payment.go): the mana creatures that must tap to
	// pay it, when the other untapped sources can't, are left out of the
	// attack it adds and of its lethal check, and a team-pump instant or
	// sorcery declaring nothing else whose pump adds no attack and no kill
	// is worth nothing in place of the mana-value proxy. Overrun was cast with no attack
	// after it in 7 of 29 casts in data59's Standard games. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:FinishersCountPayment`.
	FinishersCountPayment bool
	// PriceKickedDamage prices a kicked cast's pick by the damage its
	// target entry declares for the kicker (#7780, kicked_damage.go):
	// Burst Lightning kicked deals 4, so its kicker is paid for a pick
	// that needs the 4. Off, a kicked cast is priced at the unkicked
	// damage and the kicker is never worth its mana. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:PriceKickedDamage`.
	PriceKickedDamage bool
	// PriceModeTeamPumps prices a cast whose announced modes declare a
	// team pump and nothing else priced (Return of the Wildspeaker's
	// +3/+3 to non-Humans, Purpose.TeamPump on the mode, #7155,
	// mode_team_pump.go) as an activated team pump is priced
	// (team_pump.go), in place of the mana-value proxy: nothing with no
	// creature it reaches that can attack or block this turn. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-modepumpflat`.
	PriceModeTeamPumps bool
	// CombineModeTeamPumps lets PriceModeTeamPumps price a cast that
	// announces several modes that each declare a team pump and nothing
	// else priced (Akroma's Will's two bullets, chosen together while the
	// bot controls a commander, #7786, mode_team_pump.go) as one team
	// pump: the modes' power and toughness summed and their keywords
	// joined. Off, such a cast kept the mana-value proxy, the same +1.20
	// on every board and in every step. On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:CombineModeTeamPumps`.
	CombineModeTeamPumps bool
	// DevotionDrains counts a permanent's enters drain by devotion
	// (Purpose.DevotionDrain, Gray Merchant of Asphodel)
	// at the bot's devotion with the card on the battlefield, in the
	// kill search and in the drain's price (devotion_drain.go, #6724).
	// Off (the baseline and the arena's `heuristic-nodevotiondrains`)
	// the drain is not seen, as before.
	DevotionDrains bool
	// SearchLethal looks, in the bot's own main phase before combat (or
	// after it, for burn alone), for a set of its castable spells whose
	// burn, drains, cast triggers and team pumps kill an opponent this
	// turn together with an all-in attack, within its mana, and casts
	// that line's first spell; and sends the spare attackers at a seat
	// already dead when the swing kills every opponent left
	// (lethal_search.go, #6610). Combat counts double strike and
	// protection from a blocker's colours. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nolethalsearch`.
	SearchLethal bool
	// KillPaysAttackTax counts, in an all-in swing at a seat with an
	// attack tax (Propaganda, Ghostly Prison, Sphere of Safety), only the
	// attackers the bot's mana pays the tax for: lethalPush and the kill
	// search's swing, which counts the mana its line leaves (kill_tax.go,
	// #7121). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-killfreetax`.
	KillPaysAttackTax bool
	// PingKills counts the bot's free ping rows (Walking Ballista's
	// counters, a tap pinger, an outlet that pings) as damage toward a
	// kill: it pings an opponent its pings finish now, the kill search
	// counts them for the seat closest to dead, and a drain line counts
	// a pinging outlet's damage per sacrifice (pinger.go, #6610). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nopings`.
	PingKills bool
	// PingsKeepTheBody holds a ping at a player paid with the +1/+1
	// counters of the bot's own creature unless it is part of a kill
	// (PingKills' pingFinish) or the creature is dying anyway
	// (DoomedCounters): Walking Ballista's seven counters are not fired
	// at a seat on 8 (ping_body.go, #7362). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-pingsspendbody`.
	PingsKeepTheBody bool
	// PriceEdictPicks prices a choose_cards pick the engine tags as a
	// sacrifice (game.ChooseSacrifice: an "each player sacrifices"
	// edict's leg, #3664, and since #7551 every effects.SacrificeChoice,
	// such as Rootcast Apprenticeship's "target opponent sacrifices a
	// nontoken artifact of their choice") as the permanents it gives up,
	// so the least is sacrificed. Off (the arena's
	// `heuristic-edictpickflat`) every such pick keeps the enumerator's
	// order, as a pick no rule reads does. On in DefaultConfig and in
	// BaselineConfig, which had #3664's price before the switch existed.
	PriceEdictPicks bool
	// LifelinkBlocks counts, in every check that asks whether a swing
	// kills a seat, the life that seat's untapped lifelink creatures
	// gain by blocking (lifelink_blocks.go, #6727). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-nolifelinkblocks`.
	LifelinkBlocks bool
	// DamageAmplifiers counts a damage amplifier's declared bonus
	// (Purpose.DamageBonus: Torbran's +2 for a red source, Fiery
	// Emancipation's triple) in every check that asks what a swing or a
	// kill line deals, and prices its cast by the bot's damage sources it
	// adds to (damage_bonus.go, #6638). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noamplifiers`, where the
	// bonus is unseen as before.
	DamageAmplifiers bool
	// CantBlockSpells makes a spell that leaves the opponents no blockers
	// this turn (Purpose.OpponentsCantBlock: Taunt from the Rampart) a
	// piece of the kill search, its line's attack meeting no blocks
	// (lethal_search.go, #6610). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nocantblock`.
	CantBlockSpells bool
	// KillRemovesBlockers makes a cast that removes an opposing
	// creature (removalPick: damage that kills it, an exile, a declared
	// removal; never an indestructible one) a piece of the kill search
	// before combat: the line's attack meets the defender's blockers
	// without it (lethal_search.go, #6699: Withering Torment on
	// Trostani leaves one blocker against a lethal swing). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noblockerremoval`.
	KillRemovesBlockers bool
	// KillCountsRemovalLife adds the life a blocker's removal hands its
	// controller (Swords to Plowshares: life equal to the creature's
	// power) to what the kill search's line must deal that seat
	// (lethal_search.go, #7059, #7062). On in DefaultConfig; off in
	// BaselineConfig.
	KillCountsRemovalLife bool
	// KillEquipsHaste lets the kill search give haste from an Equipment
	// (Swiftfoot Boots, Lightning Greaves): cast from hand and equipped,
	// or equipped from the battlefield, onto a creature that cannot
	// attack yet, which then joins the line's attack at the size its
	// entry counters make it (lethal_equip_haste.go, #7736,
	// judged-bbcc57bb-1742-s3). On in DefaultConfig; off in
	// BaselineConfig.
	KillEquipsHaste bool
	// KillCountsFaceDown keeps a blocker in the kill search's count when
	// its removal hands its controller a face-down 2/2 (Returns.FaceDown:
	// Reality Shift's manifest, Unwanted Remake's manifest dread), as
	// Pongify's Ape already is (lethal_search.go, #6724,
	// judged-554ab998-1244-s0). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nofacedownblocker`.
	KillCountsFaceDown bool
	// RemovalNetsFaceDown prices removal net of the face-down 2/2 it
	// hands its target's controller (Returns.FaceDown: Reality Shift,
	// Unwanted Remake), as a creature token's return already is
	// (face_down_return.go, #7894, judged-9255e5cd-239-s2). On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:RemovalNetsFaceDown`.
	RemovalNetsFaceDown bool
	// SweepAfterKill keeps a sweep for the second main phase when the
	// bot's all-in swing already kills a seat this turn and the sweep's
	// line kills no more (sweep_after_kill.go, #6724). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-sweepfirst`.
	SweepAfterKill bool
	// SweepAfterKillTokens has SweepAfterKill's after-the-sweep swing
	// meet the creature tokens the sweep's deaths make for each defender
	// (a Hangarback Walker's Thopters, Wurmcoil's Wurms) as blockers
	// (sweep_after_kill.go, #7738). On in DefaultConfig; off in
	// BaselineConfig and as the arena's
	// `heuristic-without:SweepAfterKillTokens`.
	SweepAfterKillTokens bool
	// OpensCommanderTrack has a removal or can't-block pick that leaves
	// the bot's commander with no blocker at a seat open the hit a chump
	// would have stopped, priced on the commander-damage track
	// (cmdr_track_opened.go, #7715). On in DefaultConfig; off in
	// BaselineConfig and as the arena's
	// `heuristic-without:OpensCommanderTrack`.
	OpensCommanderTrack bool
	// SweepSeesFreeSaves prices a destroy or damage sweep the bot casts
	// without the opponents' permanents their controller saves for free:
	// Selfless Spirit's indestructible, a declared `survive` row with a
	// Saves class and no mana cost (sweep_saves.go, #7123). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-sweepsfreesaves`.
	SweepSeesFreeSaves bool
	// KillWipeLast casts a kill line's sweep of the bot's own creatures
	// after its other spells, and counts no cast payoff of a creature it
	// removes for a spell after it (lethal_search.go, #6610: closeout1's
	// seed 124402, "Damnation, then Austere Command" counted Y'shtola's
	// trigger for both, and Damnation killed Y'shtola first). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-killwipefirst`.
	KillWipeLast bool
	// ForcedDrawKills counts, in a kill line, the life the draw punishers
	// on the battlefield take from an opponent a cast makes draw
	// (forced_draw_kill.go, #6610: Blood Pact at 4 life under Spiteful
	// Visions). On in DefaultConfig; off in BaselineConfig.
	ForcedDrawKills bool
	// SpellKillFirst ranks, among kill lines that kill as many seats, one
	// whose cards kill without the attack above one that needs it
	// (forced_draw_kill.go, #6610). On in DefaultConfig; off in
	// BaselineConfig.
	SpellKillFirst bool
	// ReflectedDamageKills counts, in what the bot's swing deals, the
	// damage its blocked creatures are dealt and deal on (Wrathful
	// Raptors), and aims it at the seat it finishes (reflected_damage.go,
	// #6610). On in DefaultConfig; off in BaselineConfig.
	ReflectedDamageKills bool
	// PunisherKillsSeat sends no attacker at a seat an attack-count
	// trigger (Aurelia, the Law Above) kills before blocks, when the
	// attack reaches the trigger's count without it
	// (attack_punisher_seat.go, #6610). On in DefaultConfig; off in
	// BaselineConfig.
	PunisherKillsSeat bool
	// KillKeepsSpareInstants leaves an instant the kill does not need out
	// of a kill line (lethal_spare.go, #7631: Boros Charm at the face of a
	// seat Akroma's Will already kills). On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:KillKeepsSpareInstants`.
	KillKeepsSpareInstants bool
	// DevelopAfterKill keeps a cast that is no piece of any kill line
	// (killPieceOf nil: a creature without haste, a draw or ramp spell)
	// for the second main phase when the bot's all-in swing already
	// kills a seat this turn (develop_after_kill.go, #6724). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nokillorder`.
	DevelopAfterKill bool
	// DeferCastsKillPiece makes, when DevelopAfterKill defers the
	// window's cast, the best other cast on offer that is a piece of a
	// kill line (killPieceOf: a haste body, burn, a pump) instead of the
	// land or the pass, when the deferred card can still be paid for
	// after it (kill_piece_first.go, #7576: Thundermaw Hellkite waited
	// behind Disrupt Decorum). On in DefaultConfig; off in BaselineConfig
	// (`heuristic-without:DeferCastsKillPiece`).
	DeferCastsKillPiece bool
	// KillCountsEnterTokens counts a cast's creature tokens against the
	// bot's own creature-enter damage payoffs (Purphoros, Impact
	// Tremors) in the kill search, each token as a creature cast's body
	// is counted, and makes such a cast a kill piece (lethal_search.go,
	// #7576: Krenko's Command under Purphoros). On in DefaultConfig; off
	// in BaselineConfig (`heuristic-without:KillCountsEnterTokens`).
	KillCountsEnterTokens bool
	// HoldTaxedKillMana keeps, in the bot's precombat main phase, a cast
	// or activation whose mana would leave too little to pay the attack
	// tax of a swing that kills the taxed seat this turn
	// (taxed_kill_hold.go, #7210). Needs KillPaysAttackTax. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-spendsbeforetax`.
	HoldTaxedKillMana bool
	// HoldTaxedSwingMana keeps, in the bot's precombat main phase, a cast
	// or activation whose mana pays the attack tax of the last opponent
	// left, when attacking first and casting with what is left is worth
	// more than spending first, though the swing does not kill
	// (taxed_swing_hold.go, #7210). Needs KillPaysAttackTax. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-spendsbeforeswing`.
	HoldTaxedSwingMana bool
	// LandBeforeKill plays the turn's untapped land drop before a kill
	// line's cast (develop_after_kill.go, #6724): the line made its
	// first move before any land-drop rule ran. On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-nokillorder`.
	LandBeforeKill bool
	// MoveHasteByPlan lets an equip move a haste Equipment (Lightning
	// Greaves, Swiftfoot Boots) from one of the bot's creatures onto a
	// summoning-sick one before combat when the bot's own attack planner,
	// run on the board after the move, sends the new host and more damage
	// (haste_equip_move.go, #7207). It replaces EquipHasteToFresh's price
	// of such a move (a first equip keeps it) and needs that switch on:
	// with EquipHasteToFresh off no haste move is priced by its attack.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-hastestays`, which then price the move by
	// EquipHasteToFresh as before.
	MoveHasteByPlan bool
	// HasteMoveGuardsCommander prices the shield a haste Equipment's move
	// takes off the bot's commander at commanderShieldShare of its worth,
	// not attachShieldShare (haste_equip_move.go, #7283): a commander
	// removed costs {2} more each time it is cast again (CR 903.8), and
	// its deck is built around it. Read only with MoveHasteByPlan. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-hastecommanderflat`.
	HasteMoveGuardsCommander bool
	// HasteMovePaysMana takes the mana an equip costs off what moving a
	// haste Equipment onto a summoning-sick creature is worth, at
	// AttackTaxPenalty a mana (haste_equip_move.go, #7283): Swiftfoot
	// Boots' {1} no longer leaves a 3/3 for a 2/2's attack. Read only with
	// MoveHasteByPlan. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-hastemovefree`.
	HasteMovePaysMana bool
	// DeadAnywayAttacks sends every attacker with power at the last
	// opponent when the crack-back kills the bot whatever it keeps home
	// and the swing could kill unblocked (dead_anyway.go, #6724, #6791).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nodeadanyway`.
	DeadAnywayAttacks bool
	// MenaceBlocks makes the combat block model (matchBlocks) read
	// menace: an attacker with menace that fewer than two of the
	// defender's blockers could block goes through (CR 702.111b). Before,
	// one blocker was counted as stopping it, so a menace attacker at a
	// seat with one blocker was not a kill (judged-2f7be6bc-1300-s2,
	// #6610). Two blockers on one menace attacker are still not charged,
	// so the model keeps erring toward "not lethal". On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-nomenaceblocks`.
	MenaceBlocks bool
	// OwnAttackPumps counts the bot's own "whenever this attacks" team
	// pumps (Purpose.Fires self_attacks with a TeamPump: Goreclaw's
	// +1/+1 and trample for power 4 or greater) in every check that asks
	// what its swing deals, while that swing is still to be declared
	// (own_attack_pumps.go, #6724). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noattackpumps`.
	OwnAttackPumps bool
	// ActivatedPumpsInKill counts the bot's own repeatable activated
	// team pump (Purphoros, God of the Forge's {2}{R}: +1/+0), as many
	// times as its untapped mana pays for it, in the all-in kill check
	// and the declared attackers' kill, from the beginning of combat to
	// the declare-blockers step (activated_pumps_kill.go, #7058). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noactivatedpumps`.
	ActivatedPumpsInKill bool
	// PriceClassLevels prices a Class's "{cost}: Level N" row by what
	// the level adds (the row's level_adds, read as an engine's yield)
	// in place of the flat ActivateBase, never below it
	// (class_level.go, #7080). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-flatclasslevels`.
	PriceClassLevels bool
	// PriceClassLevelEffects adds to a level-up's price what
	// PriceClassLevels' yield leaves out: a "becomes level N" trigger's
	// one firing (Fires becomes_level) and a repeating row's +1/+1
	// counters on each of the bot's creatures (class_level.go, #7080).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noclasseffects`.
	PriceClassLevelEffects bool
	// PriceClassLevelCasts adds to a level-up's price a level row that
	// fires on each spell the bot casts (Fires you_cast: Stormchaser's
	// Talent 3's Otters, Sorcerer Class 3's damage, Leader's Talent 3's
	// team counters, Bard Class 3's impulse), once per qualifying spell
	// in hand over engineTurns (class_level_casts.go, #7080). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noclasscasts`.
	PriceClassLevelCasts bool
	// LifeGainReadsLock prices a life-gain payoff (Fires life_gain) as
	// never firing while the bot's seat can't gain life
	// (PlayerView.CantGainLife, CR 119.7: The Lord of Pain), and a Class
	// level that adds only such payoffs below the flat ActivateBase
	// (life_gain_lock.go, #7708). On in DefaultConfig; off in
	// BaselineConfig.
	LifeGainReadsLock bool
	// OwnReturnReadsGraveyard prices a spell that returns every card of
	// a class from the bot's own graveyard (Purpose.ReturnsOwnGraveyard:
	// Redress Fate) below passing, and declines its miracle reveal, when
	// that graveyard holds no such card (own_graveyard_return.go,
	// #7709). On in DefaultConfig; off in BaselineConfig.
	OwnReturnReadsGraveyard bool

	// OwnReturnPricesCreatures adds to a spell that returns every
	// creature card from the bot's own graveyard (Purpose.
	// ReturnsOwnGraveyard "creatures": Storm of Souls) what the returns
	// add to its board, each at the declared size with its own abilities
	// (own_return_value.go, #8012). Off, `heuristic-without:
	// OwnReturnPricesCreatures`, it keeps the flat cast price. On in
	// DefaultConfig; off in BaselineConfig.
	OwnReturnPricesCreatures bool
	// PriceClassLevelBoard prices the level-ups whose worth is counted
	// from the bot's board, hand and graveyard (class_level_board.go,
	// #7080): Alchemist's Talent 3 by the spells its Treasures will pay
	// for, Wizard Class 3 by its draw steps, a gated anthem by the
	// creatures it reaches, a graveyard return by the best card there. On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:PriceClassLevelBoard`.
	PriceClassLevelBoard bool
	// ClassLevelsNotSinks keeps a Class's level-up row whose level_adds
	// declare what it buys from being taken last as SinkManaLast takes
	// a mana sink (class_level.go, classLevelOneShot): each level is
	// gained once, so it competes with the turn's casts on its price,
	// as OneShotCountersNotSinks lets monstrosity. It still waits for
	// the main phase and the stack as a sink does (#7080). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noclasseffects`.
	ClassLevelsNotSinks bool
	// AttackPings counts the damage the bot's "whenever a creature you
	// control attacks" rows deal (Purpose.Fires creature_attacks with
	// DamageDefender: Hellrider's 1 for each attacker) in every check
	// that asks what its swing deals, while that swing is still to be
	// declared (attack_pings.go, #6724). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noattackpings`.
	AttackPings bool
	// SelfAttackDamage counts the damage each opponent takes from an
	// attacker's own "whenever this creature attacks" row (Purpose.Fires
	// self_attacks with DamageEachOpponent: Tectonic Giant's 3) in every
	// check that asks what its swing deals, while that swing is still to
	// be declared (attack_pings.go, #6610). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noselfattackdamage`.
	SelfAttackDamage bool
	// CounterAnthems counts the anthem a "whenever a creature you control
	// attacks" row switches on by its counters (Purpose.CounterAnthem:
	// Beastmaster Ascension's seventh quest counter, +5/+5) in every
	// check that asks what its swing deals, when the attackers it
	// declares bring the source to the threshold, while that swing is
	// still to be declared (counter_anthem.go, #6724). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nocounteranthems`.
	CounterAnthems bool
	// FirstStrikeHitCounters counts, in every check that asks what the
	// bot's swing deals, the +1/+1 counters a first striker's hit puts
	// on each attacker before the regular damage step (Purpose.
	// AttackerCounters: Drana, Liberator of Malakir), when no blocker
	// can stop that hit, while the swing is still to be declared
	// (first_strike_counters.go, #6724). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nofirststrikecounters`.
	FirstStrikeHitCounters bool
	// PriceAttackPings adds the pings AttackPings counts to the price of a
	// swing that does not kill: wideValue's damage and attackValue's, at
	// the rate and threat scale of combat damage (attack_ping_price.go,
	// #6868). Off (the baseline and the arena's `heuristic-nopingprice`)
	// the pings count toward a kill only.
	PriceAttackPings bool
	// ReadLockedLife reads a seat's locked life total (PlayerView
	// LifeTotalLocked) as one that can't lose to life, and its
	// protection from everything as no damage at all, so the bot does
	// not attack it (locked_life.go, #6762). Off, the bot swung all-in
	// at a player under Teferi's Protection. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-attacklocked`.
	ReadLockedLife bool
	// KillTracksNow counts a kill this turn by commander damage or
	// poison in the all-in push, the trim and the winning swing
	// (kill_tracks.go, #6728). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nokilltracks`.
	KillTracksNow bool
	// AttackTokensInKill counts the creature tokens a "whenever you
	// attack" row makes attacking each opponent (Adeline's) in the
	// all-in kill check (attack_tokens.go, #6723). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-noattacktokens`.
	AttackTokensInKill bool
	// SelfAttackTokensInKill counts the creature tokens a creature's own
	// attack makes attacking each opponent (Fires "self_attacks" with
	// CreatureTokens and PerOpponent: Ainok Strike Leader's Goblins) in
	// the all-in kill check, when that creature is in the swing
	// (self_attack_tokens.go, #7205). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noselfattacktokens`.
	SelfAttackTokensInKill bool
	// PushByKill prices an attacker at a seat in the all-in push by
	// LethalBonus and the damage it adds past the seat's blocks, not by
	// what blocking it saves a seat that dies anyway (push_value.go,
	// #6726). On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-nopushbykill`.
	PushByKill bool
	// FirstStrikeTeam credits a first-strike blocker with holding a
	// trampler in full, in the trample bound of a kill check, only when
	// the first strikers that could block it can kill it together
	// (trample.go, #6729). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-nofirststriketeam`.
	FirstStrikeTeam bool
	// KeepBestPick casts a removal card whose best pick is held for an
	// opponent's turn (hold_removal.go, keep_answers.go) at that pick,
	// not at one worth HeldPickMargin less, when the card is spent now
	// (held_pick.go, #6767). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nobestpick`.
	KeepBestPick bool
	// BestPickInCombat extends KeepBestPick to a pick released because it
	// attacks the bot: the card goes at its best held pick when that pick
	// is worth more than HeldPickMargin above the attacker's price plus
	// the life its damage costs this combat (held_pick.go, #6767). Off,
	// an attacker at the bot is always answered, as #6800 had it. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-attackerpick`.
	BestPickInCombat bool
	// HoldThroughChip keeps held instant removal through an attack at the
	// bot that costs it no more than PassThreshold on the life curve
	// (hold_chip_attack.go, #7608). Off, any attacker at the bot lets the
	// removal go. On in DefaultConfig; off in BaselineConfig.
	HoldThroughChip bool
	// BestPickBlockers extends BestPickInCombat to a pick released
	// because it blocks one of the bot's attackers: the blocker is priced
	// with what removing it saves this combat (the attacker it would
	// help kill, a trampler's damage it soaks), and the card goes at its
	// best held pick when that is worth more (held_pick.go, #6767). Off,
	// a blocker is always answered. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-blockerpick`.
	BestPickBlockers bool
	// BestPickAtWalkers extends BestPickInCombat to a pick released because
	// it attacks the bot's planeswalker: the attacker is priced with what
	// the planeswalker loses to it (held_pick.go, #6767). Off, such an
	// attacker is always answered. On in DefaultConfig; off in
	// BaselineConfig.
	BestPickAtWalkers bool
	// RemovalByThreat prices a removal pick by the threat its controller
	// poses to the bot (removal_threat.go, #6719, #6660): LeaderBoost
	// goes to the table threat model's leader, and an opposing commander
	// whose next hit kills the bot by commander damage loses #2679's cap
	// and is worth at least LethalClockFloor. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noremovalthreat`.
	RemovalByThreat bool
	// GradeLeaderBoost grades RemovalByThreat's LeaderBoost by how far
	// the leader's threat Score leads the second opponent's
	// (removal_threat.go, #7213): toward 1 below LeaderTieRatio, toward
	// LeaderBoostMax from LeaderRunawayRatio up, LeaderBoost between. A
	// duel keeps LeaderBoost. Off, the arena's `heuristic-flatleaderboost`,
	// the leader gets LeaderBoost however small or large its lead, as
	// before. On in DefaultConfig; off in BaselineConfig.
	GradeLeaderBoost bool
	// LeaderTieRatio is the leader's Score over the second opponent's
	// below which GradeLeaderBoost counts the seats near-tied. 1 or less
	// turns that half off.
	LeaderTieRatio float64
	// PriceCastMVDamage prices a trigger's target whose damage is the cast
	// spell's mana value (Kaervek the Merciless, cast_mv_damage.go, #7213)
	// as that much damage, so only what it kills is priced as removed. Off
	// (the baseline and the arena's `heuristic-castmvflat`) the pick keeps
	// the generic target price.
	PriceCastMVDamage bool
	// EnterDoomSkipsClock drops the commander-lethal removal floor while
	// an opponent's creature spell on the stack sets off creature-enter
	// damage of at least the bot's life (cast_mv_damage.go, #7213): the
	// commander's next hit comes too late. Off (the baseline and the
	// arena's `heuristic-castmvflat`) the floor holds.
	EnterDoomSkipsClock bool
	// LeaderRunawayRatio is the ratio from which GradeLeaderBoost counts
	// the leader running away; the boost reaches LeaderBoostMax at twice
	// it.
	LeaderRunawayRatio float64
	// LeaderBoostMax caps GradeLeaderBoost's boost for a runaway leader.
	// At LeaderBoost that half is off.
	LeaderBoostMax float64
	// PriceLordAnthems adds to removal at an opposing permanent what its
	// declared anthems give the creatures they reach (lord_anthem.go,
	// #7214, CardView.Anthems): Chief of the Foundry is worth its body
	// and the +1/+1 of every Thopter beside it. Off, the arena's
	// `heuristic-nolordanthems`, a lord is priced as its body, as
	// before. On in DefaultConfig; off in BaselineConfig.
	PriceLordAnthems bool
	// LethalHitByLife counts an opposing commander whose combat power
	// reaches the bot's life total as one hit from lethal, as
	// RemovalByThreat counts commander damage (removal_threat.go,
	// #6771). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nolifelethal`.
	LethalHitByLife bool
	// CommanderSwingLethal counts an opposing commander as one hit from
	// lethal when its controller's next all-in swing at the bot (every
	// creature it has and its declared attack tokens, against the bot's
	// blockers, crackBackPower) reaches the bot's life with the
	// commander and not without it:
	// Adeline, 19/4 beside fifteen Humans at a bot on 32
	// (judged-c3ad5edc-1189-s2, removal_threat.go, #6660). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noswinglethal`.
	CommanderSwingLethal bool
	// CommanderReadsTeamGrowth adds, to an opposing commander's power in
	// the "next hit is lethal" read, the growth its controller's own
	// activated team rows (TeamCounters, TeamPump) can pay for on that
	// seat's next turn (team_growth_lethal.go, #7546): Olivia,
	// Opulent Outlaw's Treasure counters. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noteamgrowth`.
	CommanderReadsTeamGrowth bool
	// LethalClockFloor is the least a removal pick of an opposing
	// commander one hit from lethal commander damage is worth
	// (RemovalByThreat).
	LethalClockFloor float64
	// ReleaseMarkedKills casts instant damage now, not held for an
	// opponent's turn, when it kills its pick only with the damage
	// already marked on it, which cleanup removes (marked_damage.go,
	// #6771). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-holdmarked`.
	ReleaseMarkedKills bool
	// HoldRemovalMana makes held instant removal (hold_removal.go) a hold
	// card for HoldUpMana (holdup.go, #6770): in its own main phase the
	// bot weighs keeping the removal's mana open against the development
	// that spends it, instead of tapping out around an answer it then
	// cannot cast. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-noremovalmana`.
	HoldRemovalMana bool
	// HoldRemovalEveryPick gives held removal with several picks (Curtains'
	// Call: destroy two target creatures) the hold card HoldRemovalMana
	// gives a one-pick cast (hold_removal_picks.go, #8045), so the plan no
	// longer taps out around it. On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-without:HoldRemovalEveryPick`.
	HoldRemovalEveryPick bool
	// DeathDrains counts the bot's death drains (Zulaport Cutthroat,
	// Blood Artist: a death_payoff row that declares what one death
	// drains, doubled by Teysa Karlov's death_extra_triggers) in the
	// kill search when it has, or casts, a free sacrifice outlet; makes
	// the outlet's sacrifices once the board alone drains a seat out,
	// fodder first; aims a drain trigger's target at the opponent
	// closest to dead; and prices a drain permanent's cast, and
	// Sanguine Bond's, by the deaths it expects over its next turns
	// (death_drain.go, #6610, #6595). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nodeathdrains`.
	DeathDrains bool
	// PriceStackDoom prices removal at a permanent the stack already
	// removes at nothing, and counts damage already on its way toward a
	// damage pick's kill (stack_doom.go, #3615): the second Lightning
	// Bolt at a Bear another seat has just Bolted. On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-nostackdoom`.
	PriceStackDoom bool
	// PriceStackSweeps scales removal at a permanent by what a declared
	// sweep already on the stack leaves of it, from either side, and
	// prices one the sweep takes whole at nothing (stack_sweep.go,
	// #7070): Mortify at a creature under the bot's own Wrath of God.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nostacksweeps`.
	PriceStackSweeps bool
	// PriceOpponentAmps adds to the removal price of an opponent's
	// damage amplifier (Torbran) the extra damage it makes that seat's
	// attackers and pingers deal the bot next turn, at LifeCostValue
	// (opponent_amps.go, #7073). Needs DamageAmplifiers. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noopponentamps`.
	PriceOpponentAmps bool
	// PriceIdlePumps prices a self pump that only adds toughness (Basalt
	// Gargoyle's "{R}: +0/+1 until end of turn") at valueInResponse
	// outside combat when nothing on the stack threatens its source
	// (idle_pump.go, #3615), where it was the flat ActivateBase and the
	// bot spent its spare mana on it every turn. On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-noidlepumps`.
	PriceIdlePumps bool
	// PriceUtilityBodies prices casting a creature with ability rows at
	// no less than the same card would be worth as a noncreature
	// permanent (Weights.utilityPermanentValue): Blood Artist's 0/1,
	// Thermo-Alchemist's 0/3 and Master of Etherium's */* priced their
	// body alone and sat below holding the card, so the curated decks
	// never cast their engines (#3615, utility_body.go). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noutilitybodies`.
	PriceUtilityBodies bool
	// CreatureBeforeEquip casts a creature from hand before the first
	// equip of an Equipment that only adds power and toughness, when the
	// mana does not pay for both (creature_before_equip.go, #7635: Mother
	// of Runes waited for Bonesplitter). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:CreatureBeforeEquip`.
	CreatureBeforeEquip bool
	// OneShotCastYields casts another permanent before a one-shot one
	// (PriceOneShotCasts) when the mana does not pay for both and the
	// other is worth more with the card charged to each
	// (one_shot_yields.go, #7635: Lonis, Cryptozoologist waited for Soul
	// Snare). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:OneShotCastYields`.
	OneShotCastYields bool
	// TrimLethalPush aims an all-in swing at one seat and stops adding
	// attackers once the ones declared at it kill it on their own
	// (lethal_push.go, #3615): the bot sent its whole team at a seat
	// its fliers already killed, and died to the crack-back. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nolethaltrim`.
	TrimLethalPush bool
	// PushLeastPower credits an attacker in the push only with the
	// damage the seat still needs, less PushOverkill per point past it,
	// and gives it no focus bonus, so the smallest attacker that makes
	// the kill goes and the bigger ones are left for a second kill this
	// turn (push_least.go, #6773). Needs PushByKill. Off sent a 15/13 at
	// a seat on 2 that a 2/2 killed, and the open seat on 24 the rest
	// would have killed lived. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-pushbiggest`.
	PushLeastPower bool
	// PushOverkill is what PushLeastPower charges per point of an
	// attacker's damage past what the seat still needs.
	PushOverkill float64
	// PushOverkillCapped caps PushLeastPower's overkill charge at half of
	// LethalBonus (push_value.go, #3615 judged38), so an attacker that
	// makes the kill is still priced well above passing however far past
	// the kill it hits. Uncapped, a 1535/1535 trample menace Mossborn
	// Hydra, the only attacker that got through a seat's four blockers on
	// 26, was charged 1509 points × 0.05 and priced below passing, and
	// the bot declared three non-trample attackers into the blockers and
	// kept the Hydra home. On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-overkilluncapped`.
	PushOverkillCapped bool
	// PriceCounterRelevance prices countering an opponent's spell at
	// nothing when a counter from another seat already targets it, or
	// when its every target belongs to a seat that is neither the bot
	// nor its caster (counter_relevance.go, #3615): Mana Drain and then
	// Counterspell on one Anguished Unmaking at a third seat's creature.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nocounterrelevance`.
	PriceCounterRelevance bool
	// KeepWipeReserve is what casting a declared sweep spends of the
	// wipe kept for later (wipe_reserve.go, #6658), times the live
	// opponents' mean hand size over four (capped at one). Zero (the
	// baseline and the arena's `heuristic-nowipereserve`) prices a wipe
	// by what it removes now only.
	KeepWipeReserve float64
	// WipeReserveUnderPressure scales KeepWipeReserve by how much of the
	// bot's life the opposing creatures a cast sweep removes could swing
	// for (wipe_reserve_pressure.go, #8130): min(1, 2·(1 − their power over
	// its life)), floored at zero. Off, the arena's
	// `heuristic-without:WipeReserveUnderPressure`, the reserve is whole,
	// and at 16 life Deadly Tempest on five opposing creatures (14 power)
	// was −0.37 beside Necromancy. On in DefaultConfig; off in
	// BaselineConfig.
	WipeReserveUnderPressure bool
	// PriceCounterThreat prices a counter on an opponent's spell by what
	// the spell would do to the bot (counter_threat.go, #6657): a sweep by
	// what it removes from each seat, a spell at the bot's permanents by
	// what it removes, a permanent by its body, anything else by its size,
	// instead of the flat CounterValue; and keeps a counter for a spell
	// priced at KeepCounterThreat or more, shared among the counters the
	// bot can point at it. On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-nocounterthreat`.
	PriceCounterThreat bool
	// CounterPricesAuraGrant prices countering an opponent's Aura spell
	// cast on its own creature by what the Aura gives that creature
	// (double strike, a power bonus, evasion) when the creature can then
	// attack the bot with no creature of the bot's able to block it
	// (aura_grant.go, #7072): Battle Mastery on Aurelia. Needs
	// PriceCounterThreat. On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-auraasbody`.
	CounterPricesAuraGrant bool
	// KeepCounterThreat is the price a spell needs for the bot's only
	// counter (counter_threat.go).
	KeepCounterThreat float64
	// PriceCounterSaves prices a counter by what it saves (#6717,
	// counter_saves.go): a target of the bot's that another opponent's
	// pending removal takes anyway is saved by nothing; a mana rock for a
	// caster who already has the mana it wants is priced at the ramp a
	// late rock is; the kept counter's reserve still applies when the
	// opponents' hands are empty, at the share their next draws are; and
	// a pay-unless counter (Purpose.CounterUnlessPays) is not kept while
	// its target's controller cannot pay. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-flatcounters`.
	PriceCounterSaves bool
	// CounterPaysBack takes off a counter's price what it hands the
	// countered spell's controller (counter_pays_back.go, #7977): Swan
	// Song's 2/2 Bird, Arcane Denial's two cards, An Offer You Can't
	// Refuse's two Treasures, declared as the spell target's `returns`.
	// Off (the baseline and `heuristic-without:CounterPaysBack`) Swan
	// Song countered a Lightning Bolt at the bot's face at 28 life.
	CounterPaysBack bool
	// PriceUncounterable prices a counter at a spell or ability that
	// can't be countered (cant_be_countered on its stack item) at
	// nothing, and declines a cast whose every pick is one
	// (uncounterable.go, #7027). On in DefaultConfig.
	PriceUncounterable bool
	// VoteByResult prices the last ballot of an open vote over
	// permanents (Council's Judgment) by what the result removes: every
	// option with the most votes or tied for most, the bot's own counted
	// against it (vote_result.go, #7026). On in DefaultConfig.
	VoteByResult bool
	// VotePlayersByThreat breaks a tie between the options of a ballot
	// over players (Mob Verdict) towards the opponent the threat model
	// reads as closest to winning, below any difference the card's hints
	// make (vote_players.go, #7774). On in DefaultConfig.
	VotePlayersByThreat bool
	// CounterBarAtMe lets a counter whose every target is an opponent's
	// spell aimed at the bot (a sweep that costs it, a spell at it or its
	// permanents or spells) clear PassThreshold instead of
	// InstantThreshold (counter_bar.go, #6657): that spell has no later
	// window, and keepsCounter already prices the wait for a bigger
	// threat. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-instantcounterbar`.
	CounterBarAtMe bool
	// OrderTriggers orders the bot's own simultaneous triggers (CR
	// 603.3b) so what makes tokens, counters, cards or life resolves
	// before what reads them (trigger_order.go, #6676). Off (the
	// baseline and the arena's `heuristic-notriggerorder`) takes the
	// declared order, as before.
	OrderTriggers bool
	// PriceTriggerTargets prices the target of one of the bot's own
	// triggers by what the trigger's row declares it does to the pick,
	// as a cast's is (trigger_targets.go, #6679): Niv-Mizzet's 1 damage
	// at a creature it does not kill is no longer a removal. Off (the
	// baseline and the arena's `heuristic-notriggertargets`) prices it as
	// targetsValue does, every opposing permanent removed.
	PriceTriggerTargets bool
	// PriceSweepDrains charges a sweep the life the opponents' declared
	// death drains take from the bot when the creatures it kills die,
	// and refuses one whose drains would kill it (sweep_drains.go,
	// #6712). Off (the baseline and the arena's
	// `heuristic-nosweepdrains`) a sweep is priced without them.
	PriceSweepDrains bool
	// DrainLoopLethal reads an opponent holding both halves of a life
	// drain loop (Sanguine Bond and Exquisite Blood, drain_loop.go,
	// #8011): a sweep whose deaths make anyone but that seat lose life
	// is refused, and removal at a half, or a counter at the second, is
	// priced at least LethalClockFloor. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:DrainLoopLethal`.
	DrainLoopLethal bool
	// PlanKeepsSweeps keeps a declared sweep whole in the turn plan
	// (plan_sweep.go, #6710): a creature the sweep would remove is cast
	// after it, not before (Mulldrifter, then Damnation, killed the bot's
	// own Mulldrifter), and the two-turn rock comparison never puts a
	// sweep off to next turn, whose board it cannot price. Off (the
	// baseline and the arena's `heuristic-nosweepplan`) orders the plan
	// as before.
	PlanKeepsSweeps bool
	// PlanSweepsPaidFirst casts the bot's own sweep before a body it
	// would remove even when the body adds mana, when the mana on hand
	// pays the sweep without it (plan_sweep.go, #6722): Kynaios and
	// Tiro, whose end-step land read as ramp, went before Blasphemous
	// Act and died to it. Off (the baseline and the arena's
	// `heuristic-rampbeforesweep`) a mana source keeps its place.
	PlanSweepsPaidFirst bool
	// FullestTargetSets asks the enumerator to offer a multi-target
	// clause's fullest set on each side of the table, ranked by
	// TargetOrder, ahead of its per-source cap (#6716,
	// legal.Options.FullestTargetSets): Lord Windgrace's −11 names six
	// opposing permanents, not one. Off (the baseline and the arena's
	// `heuristic-singletargets`) the clause is offered as before.
	FullestTargetSets bool
	// PriceXLifeSweeps charges a sweep whose X is paid in life (Toxic
	// Deluge) the life it pays, and refuses one that would leave the bot
	// below LifeFloor (xlife_sweep.go, #6711). Off (the baseline and the
	// arena's `heuristic-freexlife`) the X life is free, as before.
	PriceXLifeSweeps bool
	// PriceLifeBuys prices life the bot pays by what it buys on this
	// board (life_buys.go, #6713): an untap of its lands by the mana its
	// hand then spends, a card kept at a life price by the room in its
	// hand, and a spell's own life loss (Feed the Swarm) as a price,
	// refused below LifeFloor. Off (the baseline and the arena's
	// `heuristic-freelife`) each is priced as before.
	PriceLifeBuys bool
	// PriceResolutionLife charges a cast the life its own resolution
	// takes from the bot (resolution_life.go, #7056, #7057): a
	// reanimated card's mana value read from the graveyard (Reanimate), a
	// declared DamagesController (Ashes to Ashes), and the damage a
	// removal's gifted creature token sets off as it enters under its
	// new controller's payoffs (Rapid Hybridization under Purphoros);
	// refused below LifeFloor. Off (the baseline and the arena's
	// `heuristic-freeresolutionlife`) each is free, as before.
	PriceResolutionLife bool
	// FreeBeforeHold activates a loyalty ability that charges no mana,
	// priced above PassThreshold, before a hold turns the bot's own main
	// phase into a pass (free_before_hold.go, #7060): the hold keeps its
	// mana and the walker is not skipped for the turn. Off (the baseline
	// and the arena's `heuristic-nofreebeforehold`) the pass stands.
	FreeBeforeHold bool
	// RollDieBeforeHold rolls the free ({0}) planar die before a hold
	// turns the bot's own main phase into a pass (planar_die_hold.go,
	// #8102): the roll spends none of the held mana, and the turn's free
	// roll is not thrown away. On in DefaultConfig; off in BaselineConfig.
	RollDieBeforeHold bool
	// LoyaltyBeforeCast activates the best free plus loyalty ability
	// before an instant or a sorcery that declares no sweep in the bot's
	// own sorcery-speed window (loyalty_before_cast.go, #7088): Elspeth's
	// +1 before Despark. On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-loyaltyaftercast`.
	LoyaltyBeforeCast bool
	// BeforeCastYieldsToOwnLoyalty keeps LoyaltyBeforeCast from firing a
	// plus ability when another loyalty ability of the same planeswalker
	// is priced higher (loyalty_before_cast.go, #8186): the plus spends
	// the walker's one activation this turn, and Grist's +1 Insect
	// (+1.44) went before a sorcery over its own −2 kill (+5.31). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:BeforeCastYieldsToOwnLoyalty`.
	BeforeCastYieldsToOwnLoyalty bool
	// PriceEnterRemoval prices a creature whose enters trigger removes a
	// creature an opponent controls (Ravenous Chupacabra, Lamentation)
	// with that removal, on a cast and on an encore or unearth
	// (enter_removal.go, #7040). Off (the baseline and the arena's
	// `heuristic-noenterremoval`) it is left out, as before.
	PriceEnterRemoval bool
	// PriceEnterEdicts prices a creature whose enters trigger makes each
	// player or each opponent sacrifice a creature (Merciless Executioner)
	// with what the opponents lose, less what the bot does (enter_edict.go,
	// #7653). Off (the baseline and the arena's
	// `heuristic-without:PriceEnterEdicts`) it is left out.
	PriceEnterEdicts bool
	// PriceCountedBodies prices the cast of a creature whose size is a
	// count (Pyrogoyf, Lumra) at that count (cast_size.go, #7653). Off (the
	// baseline and the arena's `heuristic-without:PriceCountedBodies`) it
	// is a 0/0, as its card in hand reads.
	PriceCountedBodies bool
	// PriceOffspring prices a cast that pays an offspring cost with the 1/1
	// token copy it makes (offspring.go, #7653). Off (the baseline and the
	// arena's `heuristic-without:PriceOffspring`) the paid cast prices as
	// the plain one.
	PriceOffspring bool
	// ExtraBodiesBlock prices the creatures a creature cast brings with it
	// (an offspring copy, tokens with a declared body) as blockers at
	// Weights.DangerLife or less (extra_blockers.go, #7653). Off (the
	// baseline and the arena's `heuristic-without:ExtraBodiesBlock`) they
	// are worth their bodies at any life.
	ExtraBodiesBlock bool
	// PriceAttackDoubling prices the cast of a creature whose own attack
	// doubles the +1/+1 counters on the bot's creatures (Kalonian Hydra)
	// with half of one such attack (attack_doubling.go, #7653). Off (the
	// baseline and the arena's `heuristic-without:PriceAttackDoubling`) the
	// row is worth what any triggered row is.
	PriceAttackDoubling bool
	// PriceEnterDestroys prices a permanent whose enters trigger destroys
	// a target artifact or enchantment (Purpose.EntersDestroys) with the
	// best opposing pick it has (enter_destroy.go, #7716). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:PriceEnterDestroys`.
	PriceEnterDestroys bool
	// PriceEnterSteals prices a permanent whose enters trigger takes control
	// of a target permanent (Purpose.EntersSteals; Thieving Skydiver when
	// kicked) with the best opposing pick, as removed and as the bot's own
	// (enter_steal.go, #7654). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-without:PriceEnterSteals`.
	PriceEnterSteals bool
	// PriceFirstMainRows reads a row that fires at the beginning of its
	// controller's first main phase (Black Market Connections) as an engine
	// row, less the life it costs (first_main_rows.go, #7654). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:PriceFirstMainRows`.
	PriceFirstMainRows bool
	// PriceUpkeepLifeRows reads a your_upkeep row that costs its
	// controller life (Phyrexian Arena) as an engine row, less that life
	// over the window, as PriceFirstMainRows does a first-main row
	// (upkeep_row_life.go, #8168). Off, such a row yields nothing. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:PriceUpkeepLifeRows`.
	PriceUpkeepLifeRows bool
	// PriceTokenDoublers prices a card that doubles its controller's tokens
	// (Parallel Lives) by the tokens the bot expects to make
	// (token_doubling.go, #7654). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:PriceTokenDoublers`.
	PriceTokenDoublers bool
	// PriceEnterExileEach prices a permanent whose enters trigger exiles
	// up to one nonland permanent of each opponent
	// (Purpose.EntersExilesEachOpponent) with each opponent's best pick
	// (enter_exile_each.go, #7986). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:PriceEnterExileEach`.
	PriceEnterExileEach bool
	// PriceCrownCasts prices a permanent whose enters row makes the bot
	// the monarch (Purpose.BecomesMonarch, crown_cast.go, #8104) at
	// CrownCards cards, the crown #7225's attacks are priced by, while
	// the bot is not the monarch. Off, the arena's
	// `heuristic-without:PriceCrownCasts`, Court of Locthwain was a flat
	// +2.00 and never cast. On in DefaultConfig; off in BaselineConfig.
	PriceCrownCasts bool
	// PriceSagaChapterSweep prices the cast of a noncreature Saga whose
	// chapter I row declares a sweep (The Night of the Doctor's "Destroy
	// all creatures") with that sweep, which triggers as the Saga enters
	// (saga_chapter_sweep.go, #8140). Off, the arena's
	// `heuristic-without:PriceSagaChapterSweep`, the Saga was priced as
	// its enchantment body alone. On in DefaultConfig; off in
	// BaselineConfig.
	PriceSagaChapterSweep bool
	// PriceEnterDamage prices a permanent whose enters trigger deals
	// damage to a creature an opponent controls (Purpose.EntersDamagesCreature)
	// by the best opposing creature that damage kills (enter_damage.go,
	// #8051: Skysovereign, Consul Flagship). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:PriceEnterDamage`.
	PriceEnterDamage bool
	// PriceEnterReanimation prices a creature whose enters trigger returns
	// a card from the bot's graveyard to the battlefield
	// (Purpose.EntersReanimates: Phyrexian Delver, Metamorphosis Fanatic)
	// with the best return there, less the life it costs
	// (enter_reanimate.go, #7900). On in DefaultConfig; off in
	// BaselineConfig.
	PriceEnterReanimation bool
	// PriceOwnDrawPunishers adds to an each-player draw (Folio of
	// Fancies) the life the bot's own per-draw punishers take from each
	// opponent (Scrawling Crawler, a row declaring Fires opponent_draw
	// with DrawerLosesLife), at DamageToOpponent and LethalBonus for each
	// seat it kills (symmetric_draw.go, #6724). Off (the baseline and the
	// arena's `heuristic-blindpunishers`) Folio for X=1 into a seat on 1
	// under the bot's Crawler priced as a gift and was passed.
	PriceOwnDrawPunishers bool
	// PriceSymmetricDamage refuses the cast of a symmetric upkeep damage
	// engine (Descent into Avernus, symmetric_damage.go, #6793) that
	// kills the bot no later than it kills every live opponent. Off (the
	// baseline and the arena's `heuristic-freedamage`) it is priced as
	// the Treasures it makes, as before.
	PriceSymmetricDamage bool
	// PriceEngineGrowth prices an opposing engine that grows its
	// controller's board a land at a time (Avenger of Zendikar's +1/+1
	// counter on each Plant, engine_growth.go, #6658, #6719) with the
	// growth a wipe or a removal of it denies over growthLands lands. Off
	// (the baseline and the arena's `heuristic-nogrowth`) the board is
	// priced as it stands, as before.
	PriceEngineGrowth bool
	// PriceOpposingYield prices an opposing engine, as a removal target,
	// with what its declared firing rows (ADR 0241's `fires`: Smothering
	// Tithe, Rhystic Study, Sheoldred, the Apocalypse) will yield its
	// controller over engineTurns turns (opposing_yield.go, #6719). Off
	// (the baseline and the arena's `heuristic-noopposingyield`) it is
	// priced as its body, as before.
	PriceOpposingYield bool
	// BlockKillsYield adds to the attacker a block kills what its
	// declared firing rows would yield its controller (opposing_yield.go,
	// read as a removal target reads it), so a trade with an engine is
	// worth more than its body (#7141: Eternal Witness trading with Esper
	// Sentinel, judged24). Off (the baseline and
	// `heuristic-blockkillbody`) the kill is the attacker's board value.
	BlockKillsYield bool
	// BlockPricesManaCreatures adds to a blocker the bot loses the mana
	// it makes each turn, priced as KillPricesManaCreatures prices an
	// opposing mana creature's kill (block_mana_creature.go, #7732: Gyre
	// Engineer chumping a 5/9 at 40 life). Off (the baseline and
	// `heuristic-without:BlockPricesManaCreatures`) a mana creature in a
	// block is its body and rows alone.
	BlockPricesManaCreatures bool
	// BlockDeathSurplus lets a creature token's death in a block pay
	// what the bot's death payoffs return beyond the token's own worth
	// (block_death_surplus.go, #7723: a Vampire token chumping under the
	// bot's Butcher of Malakir). Off (the baseline and
	// `heuristic-without:BlockDeathSurplus`) a payoff can only make the
	// death free.
	BlockDeathSurplus bool
	// PriceDrawEngines counts what a card-draw engine yields that the
	// rows above leave out (draw_engines.go, #6719): an `opponent_cast`
	// row (Rhystic Study) for the bot's own cast and as an opponent's
	// removal target, and an opponent's `creature_enters` row that draws
	// only for a big creature (Elemental Bond's draws_at_power). Off (the
	// baseline and the arena's `heuristic-nodrawengines`) neither is
	// counted, as before.
	PriceDrawEngines bool
	// AnswerSymmetricDamage prices removing a symmetric upkeep damage
	// engine already on the table (Descent into Avernus,
	// symmetric_damage.go, #6793) by the race it would win against the
	// bot: when its growing damage kills the bot no later than some live
	// opponent, taking it off is worth what saving the game is. Off (the
	// baseline and the arena's `heuristic-keepdescent`) it is priced as
	// any enchantment, as before.
	AnswerSymmetricDamage bool
	// ProtectionEvasion reads an attacker's protection as evasion
	// (protection_evasion.go, #6723): a creature with protection from a
	// colour can't be blocked by creatures of that colour (CR 702.16f),
	// so the attack and kill checks leave those blockers out, and a grant
	// of protection from the colour of the bot's choice (Mother of Runes)
	// made before attackers is priced by the attack it opens at the seat
	// whose blockers all share a colour. The all-in kill check also
	// grows an attacker whose power counts its controller's creatures
	// (Adeline) by the tokens the attack makes. Off (the baseline and the
	// arena's `heuristic-noprotectionevasion`) protection is priced as
	// before, against damage only, and Adeline's power as it stands.
	ProtectionEvasion bool
	// PriceLibraryClock prices the bot's own draws against its library
	// (library_clock.go, #6790): a draw past the last card is refused,
	// and a card drawn under a floor of two turns of the table's clock
	// is worth nothing; the dredge, mill-cost and exile-cost floors rise
	// to it. Off (the baseline and the arena's
	// `heuristic-nolibraryclock`) the draws are priced as before.
	PriceLibraryClock bool
	// AttackDrawsCheckLibrary keeps home an attacker whose own
	// mandatory attack trigger (a declared self_attacks row's Draws)
	// draws the bot more cards than its library holds
	// (attack_deck_out.go, #7563; CR 704.5b): Ambling Stormshell from a
	// library of two. On in DefaultConfig; off in BaselineConfig.
	AttackDrawsCheckLibrary bool
	// DrawsKeepNextTurn refuses a draw the bot chooses that leaves its
	// library fewer cards than the next turn of the library clock
	// (library_next_turn.go, #7174), as a draw past the last
	// card is. Needs PriceLibraryClock. Off (the baseline and
	// the arena's `heuristic-drawspastnextturn`) such a draw is priced at
	// nothing for the cards under the floor, as before.
	DrawsKeepNextTurn bool
	// PriceAttackerSweeps reads an "attacking creatures" sweep
	// (Aetherize) as the creatures attacking now, which is none outside
	// combat (#3615). Off, the arena's `heuristic-noattackersweeps`, it
	// is read as the catalog declared it before: every opposing
	// creature, partially, so the bot cast Aetherize in its own main
	// phase. On in DefaultConfig; off in BaselineConfig.
	PriceAttackerSweeps bool
	// PricePowerSweeps reads a "power 4 or greater" sweep (Elspeth,
	// Sun's Champion's −3) as the creatures with power 4 or more now
	// (#6788). Off, the arena's `heuristic-nopowersweeps`, it is
	// read as the catalog declared it before: every creature, partially,
	// so the bot spent the −3 on a board with nothing in range. On in
	// DefaultConfig; off in BaselineConfig.
	PricePowerSweeps bool
	// PriceColoredSweeps prices a sweep of the colored permanents with
	// mana value X or less (Ugin, the Spirit Dragon's −X, #7789) by what
	// each X takes from each seat (colored_sweep.go). Off (the baseline
	// and `heuristic-without:PriceColoredSweeps`) the class is read as no
	// sweep, and the −X keeps the flat activate price that grows with X.
	PriceColoredSweeps bool
	// SweepXFloor reads a sweep's declared X floor (#8025, data78,
	// sweep_x_floor.go): Martial Coup's "If X is 5 or more, destroy all
	// other creatures" takes nothing at X = 3 and every creature at X = 5.
	// Off (the baseline and `heuristic-without:SweepXFloor`) the sweep is
	// read at every X, partially, as it was declared before.
	SweepXFloor bool
	// SweepStopsNextKill gives a cast sweep LethalBonus at
	// Weights.DangerLife or less when the creatures it removes are what
	// makes the next opponent's lethal attack lethal (sweep_stops_kill.go,
	// #8077, bot88). Off (the baseline and
	// `heuristic-without:SweepStopsNextKill`) a wipe at low life is priced
	// by the board it takes, as at any life.
	SweepStopsNextKill bool
	// HeldSweepChargesBody charges a permanent cast in the bot's own main
	// phase the share of its body that a sweep in hand would remove, when
	// that sweep is payable now but not beside the body and is worth
	// casting on today's board (held_sweep_body.go, #8078, bot88). Off (the
	// baseline and `heuristic-without:HeldSweepChargesBody`) the body is
	// priced alone, and the bot can cast its commander into its own wipe.
	HeldSweepChargesBody bool
	// CastBeforeLoot charges an activation that discards on resolution
	// (Lord Windgrace's +2) what each card it must discard is worth to
	// keep, when the window also offers that card's cast
	// (cast_before_loot.go, #6788). Off, the arena's
	// `heuristic-walkermisuse`, the discard is the flat DiscardWeight and
	// the loot can throw away the creature the bot could have cast first.
	// On in DefaultConfig; off in BaselineConfig.
	CastBeforeLoot bool
	// PlanHandDiscardsLast puts a spell that discards the bot's whole hand
	// (Purpose.DiscardsHand: Windfall) after the other casts of a turn
	// plan (plan_hand_discard.go, #7634). On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:PlanHandDiscardsLast`.
	PlanHandDiscardsLast bool
	// PriceMayRummage prices a "you may discard N. If you do, draw M"
	// (Purpose.DrawsIfDiscards, #8026, data78, may_rummage.go) as the
	// draws less the discards when the hand left after the cast holds N
	// cards, and as nothing drawn when it doesn't: Thrilling Discovery.
	// Off (the baseline and `heuristic-without:PriceMayRummage`) such a
	// purpose is not priced, as before it was declared.
	PriceMayRummage bool
	// DiscardKeepsHeldPick charges a spell's additional-cost discard of
	// an instant removal card the window holds for an opponent's turn
	// what its best held cast is worth, not its flat card value
	// (discard_held.go, #7177). On in DefaultConfig (it needs
	// KeepBestPick, which notes the held casts); off in BaselineConfig
	// and the arena's `heuristic-discardsheld`.
	DiscardKeepsHeldPick bool
	// VoidSelfTargetSacrifice prices an activation whose cost sacrifices
	// its source, with that source as its only pick, at minus the
	// source: the ability cannot resolve (self_target_sacrifice.go,
	// #7182). On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-selftargetsac`.
	VoidSelfTargetSacrifice bool
	// PricePhaseOut prices a pick a row phases out (TargetPurpose.
	// PhasesOut: Teferi, Master of Time's −3) as the turns it is gone,
	// not as removal (phase_out.go, #6788). Off, the arena's
	// `heuristic-walkermisuse`, the pick of an opposing creature is
	// priced as removed for good, so Teferi on 3 loyalty spent itself to
	// phase out a creature for a turn. On in DefaultConfig; off in
	// BaselineConfig.
	PricePhaseOut bool
	// PriceCopies prices a pick a row copies (TargetPurpose.Copies:
	// Stella Lee, Twincast, Strionic Resonator) by what the copy does
	// (copy_value.go, #6758, #6667). Off, the arena's
	// `heuristic-nocopies`, the bot's own spell is priced as countered
	// and an ability on the stack at nothing, so neither copy is made. On
	// in DefaultConfig; off in BaselineConfig.
	PriceCopies bool
	// PriceCopiedTeamCounters prices a copy of the bot's own triggered
	// row that declares team counters (Hakbal of the Surging Soul's
	// explore on each Merfolk, #6809, copy_value.go) by the counters it
	// puts. Off (the zero value) such a row's purpose prices nothing, so
	// its copy keeps the flat ActivateBase and is never made.
	PriceCopiedTeamCounters bool
	// SurviveSavesByThreat prices a `survive` row on the bot's own
	// creature by the threat it answers (survive_save.go, #6789):
	// nothing against an exile or sacrifice sweep or a declared targeted
	// exile, or for a keyword counter whose keyword is already on; and a
	// shield's gift-only survive (Dawn's Truce) only with the gift. Off
	// (the baseline and the arena's
	// `heuristic-fullsurvive`) it saves the whole creature, as before.
	SurviveSavesByThreat bool
	// PriceNinjutsu prices a ninjutsu or commander ninjutsu row by the
	// swap it makes (ninjutsu.go, #6808): the Ninja's body, its damage
	// and hit triggers before combat damage, the returned attacker and
	// the mana saved over a cast. Off (the baseline and the arena's
	// `heuristic-noninjutsu`) it is a flat ActivateBase, as before.
	PriceNinjutsu bool
	// PriceGraveyardReturns prices a graveyard row that declares
	// returns_source (encore, unearth, Skeleton Crew) by the creature it
	// gets back, in place of the flat ActivateBase (#7009,
	// graveyard_return.go). Off (BaselineConfig and the arena's
	// `heuristic-flatgraveyard`) leaves it at ActivateBase.
	PriceGraveyardReturns bool
	// HoldNinjas keeps a Ninja in hand in the bot's first main phase when
	// this turn's attack can bring it in by ninjutsu for less: an
	// attacker some opponent cannot block, and the mana for the row
	// (ninja_hold.go, #6879). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-castninjas`.
	HoldNinjas bool
	// NinjutsuKeepsMana extends HoldNinjas to the mana: in the window
	// where a Ninja's cast is held, another cast that leaves too little
	// for its ninjutsu waits for after combat (ninja_hold.go, #8146).
	// Forger's Foundry and Slither Blade left two of six mana beside
	// Orochi Soul-Reaver's {3}{B} and an unblocked Thieving Skydiver. On
	// in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:NinjutsuKeepsMana`.
	NinjutsuKeepsMana bool
	// NinjutsuPassBar lets a ninjutsu before combat damage clear
	// PassThreshold instead of InstantThreshold (ninjutsu.go, #6879):
	// the swap has no later window. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-ninjutsubar`.
	NinjutsuPassBar bool
	// PriceWastedTargets prices an instant's or a sorcery's pick of an
	// indestructible opposing permanent at a quarter of its removal
	// price, and a second pick of the same opposing permanent or spell
	// at nothing (wasted_targets.go, #3615): Krosan Grip at Purphoros,
	// and Mystic Confluence returning one creature three times. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nowastedtargets`.
	PriceWastedTargets bool
	// EmptyEdictBullets prices a modal cast's edict bullet ("Target
	// player sacrifices an enchantment of their choice.", read off the
	// bullet's label) at nothing when the player it targets controls no
	// permanent it could sacrifice (edict_bullets.go, data35: Dromoka's
	// Command's sacrifice at a player with no enchantment beat its
	// +1/+1 counter). On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-emptyedicts`.
	EmptyEdictBullets bool
	// ExileIgnoresIndestructible keeps PriceWastedTargets' whole removal
	// price on a pick of an indestructible opposing permanent by a cast
	// whose purpose declares RemovesByExile (wasted_targets.go, #7088):
	// Anguished Unmaking at Purphoros removes it, Withering Torment does
	// not. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noexileindestructible`.
	ExileIgnoresIndestructible bool
	// BounceModesIgnoreIndestructible does the same for a pick of a
	// chosen mode whose own purpose declares RemovesByBounce
	// (wasted_targets.go, #7088): Cryptic Command's or Mystic
	// Confluence's bounce at an indestructible Purphoros, where the
	// card's other modes (Crosis's Charm's destroys) still take the
	// discount. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-nobouncemodes`.
	BounceModesIgnoreIndestructible bool
	// StackShrinkPicks sums the toughness that several picks of one move
	// take from the same opposing creature until end of turn, and prices
	// the creature once, as removed when the sum kills it
	// (stacked_shrinks.go, #7086): Eldrazi Confluence's +3/-3 three times
	// on one creature. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-nostackshrinks`.
	StackShrinkPicks bool
	// ShrinksAreDeaths reads a pick whose declared -N/-N kills an opposing
	// creature as a death (kill_drains.go, #7086), on its own or summed
	// with the move's other shrinks of the same creature (the sum only
	// with StackShrinkPicks on): it pays the death drains it sets off
	// (PriceKillDrains), is worth less by what the victim's own death
	// makes (PriceVictimDies), and takes an attacker out of combat
	// (CreditAttackerRemoval). A creature several picks kill dies once.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noshrinkdeaths`.
	ShrinksAreDeaths bool
	// PriceFlickers prices an opposing pick a clause exiles and returns to
	// the battlefield (TargetPurpose.Flickers, Eldrazi Confluence) as
	// removal only on a token, and at nothing otherwise (flicker_picks.go,
	// #7086). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noflickers`.
	PriceFlickers bool
	// PriceDelayedFlickers prices an opposing pick a clause exiles and
	// returns at a later step (TargetPurpose.FlickersLater, The Eternal
	// Wanderer's +1) as phaseOutShare of removal, and a token as removal
	// (flicker_later.go, #7877). Off, the pick is priced as removed for
	// good. On in DefaultConfig; off in BaselineConfig.
	PriceDelayedFlickers bool
	// FlickerSparesEntersPicks prices a declared flicker, at once or
	// later, of an opponent's nontoken permanent with a "when this
	// enters" row at no more than taking it out of combat: it comes back
	// and its enters trigger fires again for its controller
	// (flicker_enters_pick.go, #8028). Off (the baseline and
	// `heuristic-without:FlickerSparesEntersPicks`) a delayed flicker's
	// pick keeps phaseOutShare of its removal price, and Roon's exile of
	// Avenger of Zendikar is still among the bot's best moves.
	FlickerSparesEntersPicks bool
	// PriceForeignPermanentPicks keeps an own_permanents pick of a
	// permanent the bot does not control from PriceOwnPermanentPicks'
	// give-up price, and prices a prompt that copies what it names by what
	// the named permanents are worth (foreign_picks.go, #7085): Benthic
	// Anomaly copies Omo, not Anger. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noforeignpicks`.
	PriceForeignPermanentPicks bool
	// PriceActivatedSweepDrains charges an activated sweep (a
	// planeswalker's minus: Elspeth, Sun's Champion's −3) the death drains
	// it sets off, and refuses one whose drains kill the bot, as
	// PriceSweepDrains charges a cast one (sweep_drains.go, #7090). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noactivatedsweepdrains`.
	PriceActivatedSweepDrains bool
	// PriceSweepAftermath gives a sweep's price back the creature tokens
	// its victims' own death rows make, and charges every seat the
	// creatures it sacrifices to the edicts their deaths set off (Dictate
	// of Erebos), each times the dying creatures' controller's
	// death_extra_triggers (sweep_aftermath.go, #7090). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nosweepaftermath`.
	PriceSweepAftermath bool
	// PriceOwnRemoval prices a pick of the bot's own permanent by a spell
	// that declares it removes ("remove" in its answers) and nothing that
	// helps (protect, survive, pump) at what losing the permanent costs,
	// not at the flat OwnPermanentTarget (own_removal.go, #6566): Go for
	// the Throat at its own Consecrated Sphinx when no opponent had a
	// creature. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noownremoval`.
	PriceOwnRemoval bool
	// OwnSeatLast ranks the bot's own seat after every opponent in
	// TargetOrder, so a capped multi-clause enumeration extends each
	// first pick with an opponent, and the kill search drops a card's
	// option that damages the bot's own face when another reaches as far
	// without it (target_order.go, lethal_search.go, #6848): Arc Trail at a
	// creature and the bot itself. Off (the baseline and the arena's
	// `heuristic-ownseatfirst`) the bot's seat is ranked by its threat.
	OwnSeatLast bool
	// RemovalOrdersOwnLast ranks the bot's own permanents after every
	// opponent's in the target order of a cast that declares removal, so
	// the enumerator's cap keeps opponents' picks (target_order.go,
	// #7781: Decimate's land was always its own). On in DefaultConfig;
	// off in BaselineConfig and `heuristic-without:RemovalOrdersOwnLast`.
	RemovalOrdersOwnLast bool
	// GraveyardTargetOrder (#8024, graveyard_target_order.go) ranks a
	// card in a graveyard in TargetOrder by its mana value, creature
	// cards first among equals and lands last, so the enumerator's cap
	// keeps the biggest reanimation targets: Scavenging Ooze is offered
	// Sheoldred, Whispering One in a forty-card set of graveyards. Off
	// (the baseline) a graveyard card scores zero and the cap keeps the
	// engine's order, the first seat's graveyard oldest first.
	GraveyardTargetOrder bool
	// BeneficialOrdersOwnFirst ranks the bot's own permanents and its own
	// seat before every opponent's in the target order of a clause the
	// card declares Beneficial, so the enumerator's cap keeps the picks
	// that help the bot (target_order.go, #7854: every offer of Rootcast
	// Apprenticeship's counters was at an opponent's creature). On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:BeneficialOrdersOwnFirst`.
	BeneficialOrdersOwnFirst bool
	// BareModesRemove reads a chosen mode that declares no purpose of its
	// own with the card's purpose when PriceOwnRemoval asks whether a pick
	// of the bot's own permanent removes it (own_removal.go, #6849):
	// Abrade's "Destroy target artifact." at its own Sol Ring. A bullet
	// that aims at "you control" is left alone. Off (the baseline and the
	// arena's `heuristic-baremodes`) such a mode keeps the flat
	// OwnPermanentTarget.
	BareModesRemove bool
	// BeneficialClauseKeeps leaves a pick of the bot's own permanent in a
	// cast's clause the card declares Beneficial out of PriceOwnRemoval's
	// removal reading (beneficial_clause.go, #7818): Ruinous Intrusion's
	// "put X +1/+1 counters on target creature you control" read as exiling
	// its own Pantlaza, so its counters went on a 0/2 defender. Off (the
	// baseline and the arena's `heuristic-without:BeneficialClauseKeeps`)
	// such a pick is priced as removal when the card's purpose removes.
	BeneficialClauseKeeps bool
	// TokenRemovalShare is the share of its removal price an opposing
	// token keeps when it is the only pick of a spell that declares it
	// removes (token_removal.go, #6568): Mortify at a 1/1 Thopter while
	// the opposing commander was a target. 1 prices a token as any other
	// permanent, as before. DefaultConfig 0.5; BaselineConfig and the
	// arena's `heuristic-notokenremoval` 1.
	TokenRemovalShare float64
	// PriceBeneficialPicks prices a trigger's pick_target that declares
	// it helps what it picks (LegalTargetsView.Beneficial, #6572) by
	// whose permanent it is: the bot's own first, an opponent's below
	// nothing (beneficial_pick.go). Off, the arena's
	// `heuristic-nobeneficialpicks`, the pick is priced as any other and
	// an opponent's creature wins as a removal target. On in
	// DefaultConfig; off in BaselineConfig.
	PriceBeneficialPicks bool
	// StopOptionalLoops declines a "you may" trigger prompt the bot has
	// already answered yes optionalLoopCap times this turn, read by the
	// prompt's words so a loop of new objects counts as one ability
	// (optional_loop.go). Ondu Spiritdancer under Secret Arcade copies
	// itself, each copy triggers on its own entry with a fresh "once each
	// turn", and a bot that always says yes never ends the turn: CR
	// 732.2a leaves stopping an optional loop to its controller, and the
	// engine's breaker never sees it (every yes is a decision and every
	// token a new source). It also declines a "you may pay" of the
	// bot's own trigger once the stack holds optionalStackCap objects
	// (#7049: Ulalek, Fused Atrocity's copies double the stack with
	// each payment). On in DefaultConfig; off in BaselineConfig.
	StopOptionalLoops bool
	// StopTargetLoops prices a target pick of the bot's own below every
	// other once the bot has picked that target for the same prompt
	// optionalLoopCap times this turn, read by the prompt's words
	// (target_loop.go). A token copy of an opponent's Venser, Fervent
	// Forger copies that Venser again with each enter trigger, and the
	// trigger is not a "you may", so StopOptionalLoops never sees it
	// (data42, cube deal 1042215). Off, the arena's
	// `heuristic-targetloops`. On in DefaultConfig; off in BaselineConfig.
	StopTargetLoops bool
	// DrainOthersOnly reads a death_payoff row declared
	// death_payoff_others_only ("whenever another creature dies": Syr
	// Konrad, #6918) as not seeing its own source's death: the drain
	// kill search does not count it, sacrifices such a payoff last and
	// never feeds the last drain to the outlet, and a sweep's drain
	// loss leaves it out. Off, the arena's `heuristic-noothersonly`,
	// every payoff counts its own death, as before. On in DefaultConfig;
	// off in BaselineConfig.
	DrainOthersOnly bool
	// DrainBeforeSwing starts a drain kill from the fodder's deaths
	// alone (creatures with no drain row, not the commander) when it
	// kills at least one seat and as many as the all-in swing alone,
	// rather than only when it kills more (death_drain.go,
	// fodderDrainKill, #6724). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-swingbeforedrain`.
	DrainBeforeSwing bool
	// DrainWinsNow sacrifices to a free outlet at any priority window,
	// not only in the bot's empty-stack main phase, when the deaths
	// drain out every opponent left, counting the creature tokens those
	// deaths make and the counters they add (Elenda, the Dusk Rose:
	// drain_win.go, #6610). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-without:DrainWinsNow`.
	DrainWinsNow bool
	// DrainCountsSacrificeGain makes the drain kill count what each
	// opponent gains back for each sacrifice (an opponent_sacrifice row's
	// LifeGain: Carmen, Cruel Skymarcher), and lets a creature outlet die
	// to another outlet that stays (sacrifice_gain.go, #6724). Off, the
	// arena's `heuristic-blindsacgain`, the count ignores the gain and
	// never sacrifices an outlet, as before. On in DefaultConfig; off in
	// BaselineConfig.
	DrainCountsSacrificeGain bool
	// DrainCountsReturns lets the drain count bring back the creature
	// cards a dying body's leave trigger returns from the graveyard
	// (Reveillark), each card once, after their returner dies
	// (drain_returns.go, #7737, judged-ef0fdf40-1387-s3). On in
	// DefaultConfig; off in BaselineConfig.
	DrainCountsReturns bool
	// PriceOwnPickGain prices a trigger's pick among the bot's own
	// creatures by what the effect adds to each (own_pick_gain.go,
	// #6895): nothing on a Saga creature past its last chapter, for a
	// keyword it has or for growth on a creature already lethal; a
	// shield by what losing the creature costs. It also sets
	// PriceBeneficialPicks' tiebreak. Off, the arena's
	// `heuristic-flatownpicks`, every own creature is priced the same
	// and the first listed wins. On in DefaultConfig; off in
	// BaselineConfig.
	PriceOwnPickGain bool
	// PriceUndeclaredCounterPicks prices a trigger's pick_target whose
	// clause is declared neither Beneficial nor Harmful, and whose
	// wording only puts +1/+1 counters on target creature (Tenured
	// Inkcaster, Obsessive Skinner), as a Beneficial pick
	// (counter_picks.go, #7098): the bot's own creature first. Off, the
	// arena's `heuristic-undeclaredcounters`, the counter is priced as
	// removal and goes on an opponent's biggest creature, as before. On
	// in DefaultConfig; off in BaselineConfig.
	PriceUndeclaredCounterPicks bool
	// BeneficialLandsSkipCreatures ranks the bot's own land that is also
	// a creature (Forest Dryad, Dryad Arbor) below its other lands on a
	// Beneficial pick whose clause picks a land and no creature (Omo,
	// Queen of Vesuva's everything counter, #7098): the counter is lost
	// when the creature dies. Off, the arena's `heuristic-landpickcreatures`,
	// a creature land's creature value breaks the tie in its favour, as
	// before. On in DefaultConfig; off in BaselineConfig.
	BeneficialLandsSkipCreatures bool
	// BeneficialSkipsHeldCounters ranks the bot's own permanent that
	// already has what a beneficial pick's counter grants (an everything
	// counter, or the keyword of a keyword counter, ADR 0101) below its
	// other permanents (held_counter_pick.go, #7536): Omo, Queen of
	// Vesuva's second everything counter on the same land adds nothing.
	// Off (the baseline and the arena's `heuristic-heldcounterblind`) the
	// first land offered wins the tie, marked or not.
	BeneficialSkipsHeldCounters bool
	// StunSkipsStunned prices a trigger of the bot's own that taps or
	// stuns its pick (Fear of Sleep Paralysis) at nothing on an opposing
	// creature already tapped with a stun counter (stun_picks.go,
	// #7099). Off, the arena's `heuristic-restun`, the pick is priced as
	// removal of the creature, as before. On in DefaultConfig; off in
	// BaselineConfig.
	StunSkipsStunned bool
	// StunSparesOwn prices a stun-only pick of the bot's own trigger
	// (Fear of Sleep Paralysis) at the bot's own creature as a loss: the
	// creature is tapped and misses its next untap (CR 122.1d), and the
	// bot's own stun lock does not keep it locked. Off, the arena's
	// `heuristic-without:StunSparesOwn`, the own creature fell through to
	// the plain target price, +0.40, above an opposing creature already
	// stunned (data55, 7700200 T10: Aminatou stunned under its own Fear).
	// On in DefaultConfig; off in BaselineConfig.
	StunSparesOwn bool
	// PriceCopyRetargets prices the bot's new target for a copy of a
	// spell that harms its pick (copy_retarget.go, #7099): its own
	// permanent at what losing it costs, and an opposing creature or
	// planeswalker the copy damages only where the stack's damage plus
	// the copy's kills it. Off, the arena's `heuristic-nocopyretargets`,
	// the pick is priced as a plain target, as before. On in
	// DefaultConfig; off in BaselineConfig.
	PriceCopyRetargets bool
	// PriceCombatDoom prices a removal or damage pick at an opposing
	// creature that this combat's damage still to come from the bot's
	// creatures already kills at nothing (combat_doom.go, #7099): Boros
	// Reckoner's damage at the Kellogg that Ainok Survivalist's regular
	// damage is about to kill. Off, the arena's `heuristic-nocombatdoom`,
	// the pick is priced as removal of the creature, as before. On in
	// DefaultConfig; off in BaselineConfig.
	PriceCombatDoom bool
	// CombatDoomFreesAttackers keeps PriceCombatDoom off a blocker of
	// the bot's attacker whose removal saves that attacker (a deathtouch
	// blocker it would trade with) or puts a trampler's lethal damage
	// through to its defender (combat_doom.go's combatDoomedAtNothing,
	// #6767): that pick is priced as before #7099. On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-doomblockers`.
	CombatDoomFreesAttackers bool
	// PriceSagaChapters prices removal at an opposing noncreature Saga by
	// the share of its chapters still to come (saga_chapters.go, #6719):
	// The Mending of Dominaria at lore 1 of 3 at two thirds. Off, the
	// arena's `heuristic-wholesagas`, it is priced as a whole permanent,
	// as before. On in DefaultConfig; off in BaselineConfig.
	PriceSagaChapters bool
	// PriceOpposingPayoffs adds to PriceOpposingYield an opposing
	// permanent's creature-enter and cast payoff rows, which say what
	// they pay but not how often (opposing_payoffs.go, #7211): Purphoros,
	// God of the Forge's 2 damage to each opponent per creature, and
	// Guttersnipe's per instant or sorcery. Off, the arena's
	// `heuristic-nopayoffengines`, they are priced as the body, as before.
	// On in DefaultConfig; off in BaselineConfig.
	PriceOpposingPayoffs bool
	// CommanderCapYield adds one turn of an opposing commander's declared
	// engine yield (PriceOpposingYield's rows, PriceOpposingPayoffs's
	// included) to #2679's cap on removal at it (net_removal.go,
	// commander_engine.go, #7212): the cap is its tax and one turn of
	// what it does, and for Purphoros, God of the Forge that turn is its
	// damage, not its noncreature body. Off, the arena's
	// `heuristic-commandercap`, the turn is its combat power alone, as
	// before. On in DefaultConfig; off in BaselineConfig.
	CommanderCapYield bool
	// PriceUnpaidWard prices a trigger's pick of an opponent's permanent
	// whose ward the bot cannot pay now (mana, life or a card) as no pick
	// (ward_targets.go, #6896): ward counters the ability (CR 702.21a).
	// It also prices a suspect or goad by the whole body of the creature
	// it turns away, untapped and with no commander discount. Off, the
	// arena's `heuristic-ignoreward`, both are priced as removal. On in
	// DefaultConfig; off in BaselineConfig.
	PriceUnpaidWard bool
	// WardPaysToSurvive pays a ward's life (Valgavoth's "pay 2 life")
	// below the life floor when the bot's own removal is aimed at an
	// opponent's creature attacking it, the combat damage coming at it
	// kills it if that creature stays, and it lives through the rest
	// after paying (ward_survive.go, #7168). Off, the arena's
	// `heuristic-wardfloor`, the floor declines it and the bot dies. On
	// in DefaultConfig; off in BaselineConfig.
	WardPaysToSurvive bool
	// WardPaysForRemoval prices paying a ward that guards the pick of the
	// bot's own removal, already on the stack, as the removal resolving:
	// the pick's value against the cost's (ward_own_removal.go, #7830,
	// data68). Off, the arena's `heuristic-without:WardPaysForRemoval`,
	// the cost is priced against nothing, so below about ten life the
	// bot declined Valgavoth's 2 life and lost the Commit or Infernal
	// Grasp it had just cast. Its last life is still refused. On in
	// DefaultConfig; off in BaselineConfig.
	WardPaysForRemoval bool
	// FaceDownWard reads the ward {2} a face-down disguised or cloaked
	// permanent has (CR 702.168a, CR 701.58a) in PriceUnpaidWard's
	// test (ward_targets.go, #7099): its view shows no ward row, so a
	// stun at a cloaked 2/2 with every land tapped read as payable. On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-blindfacedownward`.
	FaceDownWard bool
	// AttackUltimates attacks an opponent's planeswalker one or two
	// turns from its ultimate, when the attack puts the ultimate back,
	// before the race and attrition plans (attack_ultimate.go, #6897).
	// UntaxedFocus withholds the focus bonus from an attack that pays a
	// tax when the same attacker has an untaxed seat to hit. Off, the
	// arena's `heuristic-flatdefenders`, both are as before. On in
	// DefaultConfig; off in BaselineConfig.
	AttackUltimates bool
	UntaxedFocus    bool
	// SacrificeDiesCredit prices a sacrificed creature with a dies row
	// at its body less what the row pays, and a land at a mana source
	// more while the hand or command zone waits on mana
	// (sacrifice_dies.go, #6901): Solemn Simulacrum over a land for
	// Korvold. DamageByKills prices a
	// combat damage assignment by what each blocker it kills is worth,
	// an anthem lord with the bonus it gives (damage_kills.go).
	// FoodByLife answers "a Food or a Treasure" by the life the Food
	// buys against the mana the Treasure adds (food_treasure.go). Off,
	// the arena's `heuristic-flatchoices`, all three are as before. On
	// in DefaultConfig; off in BaselineConfig.
	SacrificeDiesCredit bool
	DamageByKills       bool
	FoodByLife          bool
	// DamageLordShrink counts, in DamageByKills's price, a blocker that
	// dies only because the same division kills the anthem lord it
	// shares a controller and a type with: its damage reaches its
	// toughness less the lord's bonus (damage_lord_shrink.go, #8073).
	// Off, the arena's `heuristic-without:DamageLordShrink`, 4 to
	// Squirrel Mob beat 2 to Squirrel Sovereign and 3 to Mob, which
	// kills both. On in DefaultConfig; off in BaselineConfig.
	DamageLordShrink bool
	// BlockLordShrink lets a block's losses kill an anthem lord among the
	// blockers first, then the blockers its death shrinks into lethal:
	// each one's lethal damage less the toughness that lord gives it
	// (block_lord_shrink.go, #8167). Off, the arena's
	// `heuristic-without:BlockLordShrink`, Master of the Pearl Trident and
	// a 4/5 Svyelun in front of a 6/6 read as losing one of them. On in
	// DefaultConfig; off in BaselineConfig.
	BlockLordShrink bool
	// FoodReadsThreat prices FoodByLife's Food at the life the bot would
	// be on after the biggest opposing board's next swing, not at its
	// life now (food_treasure.go, #7475). Needs FoodByLife. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-foodlifenow`.
	FoodReadsThreat bool
	// BlockLossPaysBack prices a blocker the bot loses less what its own
	// death gives back: the permanent it returns as (Enduring Curiosity),
	// or a clause that works from the graveyard (Brawn). Tokens are
	// BlockOwnDeathTokens. #7141, block_dies_rows.go. Off in
	// BaselineConfig.
	BlockLossPaysBack bool
	// BlockKillPaysBack prices an attacker a block kills less both the
	// cards and the tokens its dies row declares (Clavileño's), and
	// charges the life its own death drain takes (Flaming Tyrannosaurus).
	// #7141, block_dies_rows.go. Off (the baseline) a row that does both
	// pays for one and the drain is not read.
	BlockKillPaysBack bool
	// BlockSurvivorOverChump drops a chump when this combat does not kill
	// the bot and the same creatures can stop another attacker and live,
	// unless only the chump keeps the bot alive through an opponent's
	// next swing. #7141, block_survivor.go. Off (the baseline) the extra
	// damage a chump stops is priced above the creature.
	BlockSurvivorOverChump bool
	// BlockReadsFlanking reads each blocker of a flanking attacker at the
	// -1/-1 flanking gives it: what it kills, whether it lives, and that
	// a 1/1 dies before damage (block_flanking.go, #7141). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:BlockReadsFlanking`.
	BlockReadsFlanking bool
	// ActBeforeLockedTurn does not hold an instant for an opponent's turn
	// the bot can't cast in ("your opponents can't cast spells during
	// your turn", Dragonlord Dromoka) when it removes the creature that
	// makes that opponent's next swing lethal (locked_turn.go, #6696),
	// and prices that creature's removal at LethalClockFloor or more. On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:ActBeforeLockedTurn`.
	ActBeforeLockedTurn bool
	// CopyPaymentReadsTargets declines a may-pay of the bot's own that
	// makes its source a copy of another creature it controls (Aurora
	// Shifter's {E}{E}) when no candidate is worth more than the source
	// as it stands; a legendary one adds nothing (become_copy_payment.go,
	// #7532). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-copypaysblind`.
	CopyPaymentReadsTargets bool
	// WardCostReadsRow reads a ward's cost from its "Ward {N}" row when the
	// view's Abilities list carries the bare "ward" keyword, which it
	// does in a game (ward_targets.go, #7534). Off, the bare keyword
	// reads as a ward with no cost, so every ward counts as payable, as
	// before. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-wardkeywordonly`.
	WardCostReadsRow bool
	// SuspectSkipsSuspected prices a suspect pick (Nelly Borca) at an
	// opposing creature that is already suspected at nothing: it can't
	// become suspected again (CR 701.60d) (ward_targets.go, #7534). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-resuspects`.
	SuspectSkipsSuspected bool
	// RowCounterPicksBeneficial is PriceUndeclaredCounterPicks for the
	// bot's own activated rows (row_counter_pick.go, #7561): a row whose
	// effect puts +1/+1 counters on "target creature" and whose clause
	// declares neither Beneficial nor Harmful (Shambling Shell's
	// "Sacrifice this creature: Put a +1/+1 counter on target creature")
	// is priced as a Beneficial row under PriceBeneficialRows, so an
	// opponent's creature is no longer its removal target. On in
	// DefaultConfig; off in BaselineConfig.
	RowCounterPicksBeneficial bool
	// FlashBeforeSearch casts a flash permanent that pays out whenever an
	// opponent searches their library (Archivist of Oghma) in response to
	// an opponent's search on the stack, priced with what it gives, rather
	// than holding it (flash_before_search.go, #6696). On in DefaultConfig;
	// off in BaselineConfig.
	FlashBeforeSearch bool
	// PriceCastEngines credits a cast with the bot's own "whenever you
	// cast a <kind> spell" rows it sets off (Sai), and the turn plan casts
	// a permanent with such a row (Vedalken Archmage) before the spells it
	// fires on and counts what it gives for them (cast_engines.go, #6696).
	// On in DefaultConfig; off in BaselineConfig.
	PriceCastEngines bool
	// CommanderKillByRecast prices an opposing commander that a division
	// of the bot's combat damage kills by what the death costs its owner:
	// the mana of its next cast, its counters and a turn of it
	// (commander_kill.go, #7316). Off (the baseline and the arena's
	// `heuristic-commanderkillcap`) it keeps the cap a removal spell's
	// target has, its tax and a turn, and two small blockers outrank it.
	CommanderKillByRecast bool
	// KillReadsAbilityThreat adds, to a blocker a division of the bot's
	// combat damage kills, part of the best permanent of the bot's its own
	// activated ability could destroy (kill_ability_threat.go, #7641). Off
	// (the baseline) Cathar Commando is worth no more than another 3/1.
	KillReadsAbilityThreat bool
	// ProtectionReadsCombat names a protection colour for the bot's
	// creature in combat by the opponent it is fighting: what is aimed at
	// it, that seat's blockers or attacker, and the open mana
	// (protection_combat_color.go, #7641). Off (the baseline) the biggest
	// opposing permanent on the table names it.
	ProtectionReadsCombat bool
	// CommanderPickByRecast prices an opposing commander the same way when
	// the bot answers a target prompt of its own effect, a trigger that is
	// already happening (commander_pick.go, #6719). Off (the baseline and
	// the arena's `heuristic-without:CommanderPickByRecast`) it keeps #2679's cap, and
	// the trigger takes a mana creature over the commander. A spell or an
	// activation being weighed keeps the cap either way.
	CommanderPickByRecast bool

	// LandTypePickCountsOwn (land_type_pick.go, #7442) answers an own
	// "choose a nonbasic land type" option pick (March from Velis Vel) by
	// the type the most of the bot's lands have. Off (the baseline and the
	// arena's `heuristic-landtypefirst`) the first type offered is taken.
	LandTypePickCountsOwn bool
	// PriceDestroyIndestructible prices the pick of an opposing
	// indestructible permanent by the bot's own trigger or activated row
	// whose text only destroys its target at nothing (destroy_targets.go,
	// #6699): Acidic Slime at Purphoros. Off, the arena's
	// `heuristic-nodestroyindestructible`, the pick is priced as removal.
	// On in DefaultConfig; off in BaselineConfig.
	PriceDestroyIndestructible bool
	// PriceKillDrains charges a kill of one opposing creature (a removal
	// or damage pick, a fight, a trigger's ping) what the opponents'
	// declared death drains take from the bot when it dies, and refuses
	// the pick when that is the bot's life (kill_drains.go, #6917): #6712's
	// sweep price for one death. Off, the arena's `heuristic-nokilldrains`,
	// a kill is priced as before. On in DefaultConfig; off in
	// BaselineConfig.
	PriceKillDrains bool
	// PriceEvenSplitDamage reads a target entry's DamageDividedEvenly
	// (Fireball's "X damage divided evenly, rounded down, among any
	// number of targets") as X divided by the move's picks, and declines a
	// split that deals each pick nothing (even_split_damage.go, #7960).
	// Off, `heuristic-without:PriceEvenSplitDamage`, the entry is hidden
	// and each pick is priced as an undeclared one. On in DefaultConfig;
	// off in BaselineConfig.
	PriceEvenSplitDamage bool
	// PriceVictimDies prices a kill of one opposing creature less the
	// creature tokens its own declared self_dies rows make for its
	// controller (victim_dies.go, #6917): Wurmcoil Engine's two 3/3s,
	// Hangarback Walker's Thopters, Elenda's Vampires. Off, the arena's
	// `heuristic-novictimdies`, a kill is priced as the body gone. On in
	// DefaultConfig; off in BaselineConfig.
	PriceVictimDies bool
	// PriceVictimSteals prices a kill of one opposing creature less the
	// creature its own declared self_dies steal takes for its controller
	// (victim_steals.go, #7810): Keiga, the Tide Star's "when Keiga
	// dies, gain control of target creature", at the best creature that
	// seat doesn't control. Off, `heuristic-without:PriceVictimSteals`,
	// the steal costs nothing. On in DefaultConfig; off in BaselineConfig.
	PriceVictimSteals bool
	// PriceTargetDrawsX reads a target entry's DrawsIsX ("target player
	// draws X cards": Blue Sun's Zenith, Braingeyser) as a draw of the X
	// the move announces (target_draws_x.go, #7959), so the bot aims it
	// at itself. Off, `heuristic-without:PriceTargetDrawsX`, no amount
	// reads the entry and the target is priced as an undeclared one. On
	// in DefaultConfig; off in BaselineConfig.
	PriceTargetDrawsX bool
	// PriceCountedTokens prices an activated row of the bot's own whose
	// creature tokens its source's state counts (Twitching Doll's Spider
	// per counter, #6665) by each token's declared size
	// (victim_dies.go). Off, the arena's `heuristic-novictimdies`, the
	// row keeps the flat activation price. On in DefaultConfig; off in
	// BaselineConfig.
	PriceCountedTokens bool
	// PriceLandCountedTokens prices an activated row that creates a
	// creature token for each land its controller controls (Garruk,
	// Primal Hunter's −6 Wurms, TokensCounted "lands_you_control",
	// land_counted_tokens.go, #7912) by each token's declared size, the
	// lands counted on the battlefield. Off, `heuristic-without:
	// PriceLandCountedTokens`, the row keeps the flat activation price.
	// On in DefaultConfig; off in BaselineConfig.
	PriceLandCountedTokens bool
	// PriceEntersLandTokens prices a permanent whose enters effect makes
	// a creature token for each land its controller controls (Avenger of
	// Zendikar's 0/1 Plants, the card's TokensCounted
	// "lands_you_control", enters_land_tokens.go, #8079) by those tokens,
	// the lands counted on the bot's battlefield: on the cast, and on a
	// search pick that puts it onto the battlefield or into a hand that
	// casts it soon. Off, `heuristic-without:PriceEntersLandTokens`, it
	// is priced by its body alone. On in DefaultConfig; off in
	// BaselineConfig.
	PriceEntersLandTokens bool
	// SearchPricesEnters adds to a search pick that puts a permanent onto
	// the battlefield, or into a hand that casts it by its next main, the
	// card's declared enters purposes, priced as the cast prices them
	// (search_enters_purpose.go, #8111): Old One Eye's 5/5 Tyranid, Hornet
	// Queen's four Insects. Off, `heuristic-without:SearchPricesEnters`,
	// the pick reads the card's body alone. On in DefaultConfig; off in
	// BaselineConfig.
	SearchPricesEnters bool

	// SacrificeReadsCountedTokens charges a sacrifice paid to another
	// source's cost the creature tokens the sacrificed permanent's own
	// counted-token activated row has banked (counted_tokens_bank.go,
	// #8006): Crowded Crypt's Zombie per corpse counter, not sold to
	// Trading Post for a card. Off, `heuristic-without:
	// SacrificeReadsCountedTokens`, it costs its board value. On in
	// DefaultConfig; off in BaselineConfig.
	SacrificeReadsCountedTokens bool
	// PriceFreeChoiceValue answers three prompts by what they give the
	// bot (free_value.go, #6764): "you may put two +1/+1 counters on a
	// creature you control" by the counters, explore's "put it into your
	// graveyard?" as a scry of the revealed card, and the card a put-back
	// (Brainstorm) leaves on top by drawValue. Off, the arena's
	// `heuristic-nofreechoicevalue`, they are answered as before. On in
	// DefaultConfig; off in BaselineConfig.
	PriceFreeChoiceValue bool
	// TopCardsFeedRevealDrain prices what the bot leaves on top of its own
	// library by the drain of a trigger of its own that reveals the top
	// card and makes each opponent lose its mana value
	// (Purpose.RevealsTopDrains, Yuriko; reveal_drain_top.go, #7953), when
	// a Ninja of its own is likely to connect. Off (the baseline and the
	// arena's `heuristic-without:TopCardsFeedRevealDrain`), the put-back
	// keeps what it least wants to hold.
	TopCardsFeedRevealDrain bool
	// CounterOfferBarsAttacks charges an opponent's counter offer whose
	// rider bars the accepting player's attacks at that opponent (Orzhov
	// Advokist, Noble Heritage) the attacks it gives up: one hit of each
	// creature that could attack that seat, divided among the live
	// opponents (counter_offer_bar.go, #7208). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-counteroffersfree`.
	CounterOfferBarsAttacks bool
	// GrantsNeedAnAttack prices a pump or evasion grant until end of turn
	// only at the seats its creature can still attack once the grant is
	// paid for: not a creature the grant's own {T} taps, not a seat the
	// creature is barred from, not a seat whose attack tax the mana left
	// cannot pay (grant_reach.go, #7209). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-grantsanywhere`.
	GrantsNeedAnAttack bool
	// PriceFreeFaceUp prices a free "you may turn a permanent you control
	// face up" prompt (Zimone, Bustle, Ugin's Mastery) as the turn-face-up
	// special action without its mana (free_face_up.go, #6764): every
	// answer scored the same, so Zimone chose nothing 8 of 8 times. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nofreefaceup`.
	PriceFreeFaceUp bool
	// PriceRedirectChoices prices a "retarget" prompt (Deflecting Swat's
	// new target for an opponent's spell) by what the item does to the
	// target it ends with, and a "tap or untap that permanent" pick
	// (Merrow Reejerey) by whose permanent it is (redirect_choices.go,
	// #6764): every answer scored the same, so the Swat left the target
	// unchanged and the Reejerey always tapped. On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-flatredirects`.
	PriceRedirectChoices bool
	// PricePlayFreePicks prices a choose_cards pick that plays the named
	// card for free (`choose_destination: "play_free_exile"`, Evercoat
	// Ursine's hidden cards) by what the play is worth
	// (free_play_pick.go, #6764). Off (the baseline and the arena's
	// `heuristic-noplayfree`) every answer keeps choose_cards' flat
	// price, and the empty answer, offered first, wins.
	PricePlayFreePicks bool
	// PriceHideawayPicks prices a hideaway's face-down exile (Evercoat
	// Ursine, Windbrisk Heights) by the free play the hidden card will
	// be: a nonland card at what it resolves into plus SpellPerMana per
	// mana it saves, a land at the take floor (hideaway_pick.go,
	// #7147). Off (the baseline and the arena's
	// `heuristic-hideawaysearch`) the pick keeps the library tutor price,
	// which hid a Mountain over Kalonian Hydra.
	PriceHideawayPicks bool
	// RefuseEmptyActivations prices below the pass an activation whose
	// only result on this board is a loss (empty_activations.go, #7183):
	// an undeclared row that gives up its source and removes X counters
	// it holds none of (Hourglass of the Lost at X = 0), and a creature
	// token whose declared toughness the bot's own entering damage
	// reaches (Glass-Cast Heart's Vampire under Marauding Raptor), worth
	// nothing. Off (the baseline and the arena's
	// `heuristic-emptyactivations`) both keep their old prices.
	RefuseEmptyActivations bool
	// RefuseEmptyCopyRows prices below the pass a row that copies a card
	// exiled with its source while none is (empty_copy_rows.go, #7439):
	// Mimic Vat with nothing imprinted makes no token. So does a row that
	// declares it only moves such cards (Currency Converter, #7459). Off (the baseline
	// and the arena's `heuristic-copyemptyvat`) it keeps the price of
	// what it declares.
	RefuseEmptyCopyRows bool
	// RefuseEmptyWhen prices below the pass a row on the board where it
	// declares it does nothing (empty_when.go, #7613): an animated land
	// that can't fight this turn, a self-copy under an earlier one on the
	// stack, +1/+1 counters on a noncreature, a loot with no hand. Off
	// (the baseline) such a row keeps its price.
	RefuseEmptyWhen bool
	// MillNeedsPlan prices below the pass mana spent milling an opponent
	// (mill_plan.go, #7613) while no card of the bot's wants it and the
	// library is far from empty. Off (the baseline) it is priced as harm
	// to the target.
	MillNeedsPlan bool
	// PriceDeckingMills prices a mill of each opponent that takes an
	// opponent's last card as the kill it is at that player's next draw
	// (decking_mill.go, #7655). A mill that leaves a library a card adds
	// nothing. Off in BaselineConfig.
	PriceDeckingMills bool
	// DeckingMillBeforeMain lets such an activation go in the bot's own
	// upkeep or draw step, past ActivationsWaitForMain (decking_mill.go,
	// #7655). Needs PriceDeckingMills. Off in BaselineConfig.
	DeckingMillBeforeMain bool
	// PriceSweepOpponentDamage prices the damage a sweep declares it deals
	// each opponent too (Chandra's Ignition) as declared damage to them,
	// and counts it in the kill search (sweep_opponent_damage.go, #7655).
	// Off in BaselineConfig.
	PriceSweepOpponentDamage bool
	// PriceExilePuts prices a pick that puts one of the bot's own exiled
	// cards onto the battlefield (Winter, Cynical Opportunist) by the
	// card's cardValue, and a 0/0 with an {X} cost, which enters dead, at
	// the floor (exile_put.go, #3615 judged21). Off (the baseline and the
	// arena's `heuristic-exileputflat`) the pick keeps choose_cards' flat
	// price and the enumerator's order chooses.
	PriceExilePuts bool
	// ExileKeepsNextPut credits an answer to Winter's exile pick with what
	// the same trigger puts next turn out of the cards it leaves
	// (exile_next_put.go, #7625). Off (the baseline) each card exiled costs
	// a flat exiledYardCost and the best permanent is worth the whole
	// graveyard.
	ExileKeepsNextPut bool
	// GraveyardLandsByHand prices a land taken from the bot's graveyard
	// into its hand by the lands and sources it has, and at nothing when
	// it would be discarded at cleanup (graveyard_land_take.go, #7625).
	// Off (the baseline) it is priced by the bot's untapped mana.
	GraveyardLandsByHand bool
	// PriceForeignExilePuts lets PriceExilePuts price a put from exile
	// whose cards another player owns when the put is under the bot's
	// control (Oblivion Sower's lands, exile_put.go, #6764 judged22).
	// Off (the baseline and the arena's `heuristic-foreignexileflat`)
	// such a pick keeps choose_cards' flat price and the bot takes
	// nothing.
	PriceForeignExilePuts bool
	// ExilePutsByBoard prices the card such a put chooses by the
	// permanent it becomes, not by when the bot could cast it, and in
	// Winter's exile pick adds the creature its enters trigger returns
	// from what is left of the graveyard (exile_put_board.go, #7643).
	// Needs PriceExilePuts. On in DefaultConfig; off in BaselineConfig.
	ExilePutsByBoard bool
	// PriceCastLockout charges a cast that bars the bot's other spells
	// this turn (Conduit of Worlds' graveyard cast) the best spell from
	// its hand or command zone it could pay for instead (cast_lockout.go,
	// #7643). On in DefaultConfig; off in BaselineConfig.
	PriceCastLockout bool
	// PriceConvertPicks prices a choose_cards pick that sends an exiled
	// card to its owner's graveyard for a token (Currency Converter's
	// Treasure or 2/2 Rogue) by the token it makes (convert_pick.go,
	// #6764 judged22). Off (the baseline and the arena's
	// `heuristic-convertflat`) every answer keeps choose_cards' flat
	// price and the bot chooses nothing after paying the activation.
	PriceConvertPicks bool
	// PriceTokenCopyPicks prices a trigger's pick among the bot's own
	// permanents for a token copy (Satya, Aetherflux Genius; Hazel of the
	// Rootbloom) by the copies it makes: the permanent's body without its
	// counters, twice for "or two if it's a <subtype>" (copy_pick.go,
	// #3615 judged22). Off (the baseline and the arena's
	// `heuristic-copypickflat`) every candidate keeps the flat
	// OwnPermanentTarget and the enumerator's first offer wins.
	PriceTokenCopyPicks bool
	// PriceOpposingCopyPicks prices a pick a token copies among other
	// players' permanents (Venser, Fervent Forger's "Create two tokens
	// that are copies of target permanent an opponent controls") by the
	// copies the bot keeps, and a legendary one by the legend rule: one
	// copy, or none when the bot already controls that permanent
	// (copy_opposing_pick.go, #7256). Off (the baseline and the arena's
	// `heuristic-copyasremoval`) the pick is priced as if it removed the
	// permanent, and a Venser copying a Venser never stops.
	PriceOpposingCopyPicks bool
	// CastCopiesReadLegends prices a cast's pick that makes a token copy
	// of a legend the bot already controls (Stolen Identity and its cipher
	// copies) by what the legend rule leaves: a better body, and enters
	// and dies effects, or nothing (copy_held_legend.go, #7575). Needs
	// PriceTargetPurposes. Off (the baseline) the pick is priced as
	// removal, and every other pick of the cast is the same either way.
	CastCopiesReadLegends bool
	// LookBeforeDraw takes a "{T}: Scry N." or "{T}: Surveil N." row of a
	// noncreature permanent that makes no mana in the bot's upkeep, before
	// its draw, at PassThreshold (look_before_draw.go, #7647: The Grim
	// Captain's Locker). On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-without:LookBeforeDraw`, where it waits for
	// the main phase.
	LookBeforeDraw bool
	// ActivationsWaitOffTurn holds, in the bot's own main phase, an
	// instant-speed activation that costs no mana and gives nothing usable
	// this turn: a card-flow row (scry, surveil, draw) with no mana or land
	// to use the card on, or whose sacrifice is an untapped creature, and
	// a fetch whose land's mana unlocks no card and feeds no landfall
	// payoff. A waiting fetch is cracked in the end step before the bot's
	// turn (activation_wait.go, #7217). Off (the baseline and the arena's
	// `heuristic-activatenow`) they are taken when they clear the bar.
	ActivationsWaitOffTurn bool
	// RampCreatureWaits extends ActivationsWaitOffTurn to a creature's
	// free row that sacrifices it for lands entering tapped (Sakura-Tribe
	// Elder, ramp_creature_wait.go, bot52): in the bot's own main phase it
	// waits while the creature is untapped and no landfall payoff is out
	// or on offer, since the land is tapped either way and the creature
	// can block first. It is sacrificed in the end step before the bot's
	// turn, or in a block or in response, as before. Off (BaselineConfig
	// and the arena's `heuristic-without:RampCreatureWaits`) it is taken
	// at once.
	RampCreatureWaits bool
	// ModeBulletsReadText prices a modal trigger's bullet that declares
	// no purpose and no target by its printed text when every sentence is
	// a plain one: a Treasure, a draw, a creature token of a printed
	// size, "you gain/lose N life" (mode_bullet_text.go, #7306): Black
	// Market Connections' card and 3/2. Off (BaselineConfig and the
	// arena's `heuristic-modebulletsblind`) such a bullet is worth
	// nothing and the enumerator's first answer wins.
	ModeBulletsReadText bool
	// DestroyAnotherOnly reads "destroy another target" as a destroy and
	// nothing else (destroy_targets.go, #3615 judged23), so
	// PriceDestroyIndestructible drops an indestructible pick of Noxious
	// Gearhulk's enters trigger as it does Acidic Slime's: Gearhulk went
	// to Heliod, Sun-Crowned. Off (the baseline and the arena's
	// `heuristic-destroyanotherflat`) only "destroy target" and "destroy
	// up to one target" are read that way.
	DestroyAnotherOnly bool
	// SacrificePickPayoffs credits a sacrifice the bot chooses among its
	// own creatures (an edict, Fleshbag Marauder) with the death_payoff
	// rows it keeps, as sacrificeCost does for a sacrifice paid as a
	// cost (sacrifice_pick.go, #7241, #3615 judged24): its own Fleshbag
	// Marauder took Vindictive Vampire over the spent Marauder. Off (the
	// baseline and the arena's `heuristic-sacpickflat`) a pick is
	// sacrificeLoss alone.
	SacrificePickPayoffs bool
	// SacrificeKeepsEngines prices a keep pick ("choose a creature you
	// control to keep; you sacrifice the rest", Promise of Loyalty) by
	// what it sacrifices, and adds to a sacrifice of the bot's own
	// permanent what its declared anthems, landfall rows and yield make
	// (sacrifice_engine.go, #7401, #3615 judged37): it kept a Bird token
	// over Emeria Angel and gave The Eldest Reborn its Stridehangar
	// Automaton over the Thopter it pumps. Off (the baseline and the
	// arena's `heuristic-sacengineflat`) a keep pick is priced as a
	// give-up and a sacrifice by sacrificeLoss alone.
	SacrificeKeepsEngines bool
	// SacrificePicksReadBoard prices an edict's pick (a choose_cards
	// prompt that sacrifices) from the battlefield's copy of each
	// permanent, its landfall payoffs and yield included, as a
	// sacrifice_choice is priced (sacrifice_board.go, #7615). Off (the baseline), the prompt's own
	// copy is priced, which carries no ability rows, anthems or grants, so
	// an engine costs its body alone.
	SacrificePicksReadBoard bool
	// DeathsReadReturns credits a dies trigger that returns a card from the
	// graveyard (graveyard_return on a self_dies row: Undead Butler) with
	// what it would return now, nothing when there is nothing, and credits
	// a sacrifice pick that gives such a trigger its first card
	// (dies_returns.go, #7615). Off (the baseline), the row pays
	// DeathPayoff whatever the graveyard holds.
	DeathsReadReturns bool
	// LeftoverKeepsTreasures keeps a move out of the leftover window when
	// its mana is more than the bot's untapped repeatable sources make,
	// so paying it cracks a Treasure, a Gold or a Lotus Petal that would
	// keep to the next turn (leftover_treasure.go, #3615 judged24): three
	// Treasures went to Tocasia's Dig Site's surveil 1 in the end step
	// before the bot's turn. Off (the baseline and the arena's
	// `heuristic-leftovertreasures`) such a move is leftover too.
	LeftoverKeepsTreasures bool
	// EquipKeepsAttachedTreasure prices an equip as idle when its mana is
	// more than the bot's untapped repeatable sources and unattached
	// one-shot sources make, so paying it cracks a Treasure that is itself
	// attached to one of the bot's creatures, or the equip's own source
	// (equip_payment_attached.go, #7938, #3615 judged62). Gemcutter
	// Buccaneer's equip Pirate {1} moved a tapped Treasure onto Admiral
	// Brass by sacrificing the Treasure already on it. Off (the baseline
	// and the arena's `heuristic-without:EquipKeepsAttachedTreasure`) such
	// an equip keeps its price.
	EquipKeepsAttachedTreasure bool
	// EquipKeepsTreasureEquipment extends it after combat on the bot's own
	// turn: an unattached one-shot source that is itself an Equipment
	// (every Treasure under Gemcutter Buccaneer) is not spare mana either,
	// since the attach waits for the next combat, when a land pays it
	// (equip_payment_attached.go, #8115). Off (the baseline and the
	// arena's `heuristic-without:EquipKeepsTreasureEquipment`) such an
	// equip keeps its price.
	EquipKeepsTreasureEquipment bool
	// PaymentKeepsTarget prices below the pass a cast or activation whose
	// every target is the bot's own self-sacrificing mana source (an
	// Eldrazi Spawn, a Treasure) when its mana can only be paid by
	// sacrificing those targets, so it would be countered for want of a
	// target (payment_target.go, #3615 judged26): Skullclamp was equipped
	// to the only Eldrazi Spawn, which paid the {1} and took the equip
	// with it. Off (the baseline and the arena's
	// `heuristic-paysfromtarget`) such a move is priced as usual.
	PaymentKeepsTarget bool
	// SpareRockFullWant reads a mana rock as spare (spare_mana.go) only
	// when the bot's other sources cover the dearest card in its hand or
	// command zone, not that card's cost capped at RampWantCap
	// (spare_rock_want.go, #3615 judged26): Commander's Sphere was
	// cashed in for a card with seven lands and Zacama, Primal Calamity
	// (9) in hand. Off (the baseline and the arena's
	// `heuristic-sparerockcapped`) the want is capped at RampWantCap.
	SpareRockFullWant bool
	// RemovalRowsHarmOwn prices an activated row that destroys or exiles
	// its pick, and declares no purpose for it (Seal of Cleansing), at a
	// pick of the bot's own permanent by what losing that permanent
	// costs (own_removal_row.go, #7274, #3615 judged27). Off (the
	// baseline and the arena's `heuristic-ownremovalflat`) such a pick
	// keeps the flat OwnPermanentTarget, so the row is spent on the
	// bot's own Arcane Signet as a mana sink.
	RemovalRowsHarmOwn bool
	// CastReadsWard declines a cast whose pick is an opponent's
	// permanent with a ward the bot cannot pay once the spell is paid
	// for, since the ward counters it (ward_cast.go, #7275, #3615
	// judged27). Off (the baseline and the arena's `heuristic-castignoresward`)
	// only a trigger's pick reads ward (PriceUnpaidWard), and Pongify is
	// cast at Hulking Raptor's ward {2} with one mana left.
	CastReadsWard bool
	// ActivateReadsWard declines an activated ability of the bot's whose
	// pick is an opponent's permanent with a ward the bot cannot pay once
	// the ability's own mana is paid, as CastReadsWard does a cast: the
	// ward counters it (CR 702.21a) and its cost is gone (ward_activate.go,
	// #7829, data68: Walking Ballista pinged Winged Boots' Pteramander
	// three times with every land tapped). WardReadsAttached reads a ward
	// an Equipment or Aura grants from the attachment's "Ward {N}" row,
	// where the engine puts it (ward_targets.go). On in DefaultConfig;
	// off in BaselineConfig and the arena's
	// `heuristic-without:ActivateReadsWard` and
	// `heuristic-without:WardReadsAttached`.
	ActivateReadsWard bool
	WardReadsAttached bool
	// ReserveCountsBlockers counts the bot's untapped creatures that can
	// block toward the attack reserve (AttackReserve below ReserveLife,
	// attack_reserve.go, #3615 judged28), not only the creatures offered
	// an attack: a summoning-sick creature cannot attack but blocks the
	// crack-back. At 13 life with Kamber and Laurine summoning sick,
	// Olivia, Opulent Outlaw was the reserve and never attacked into a
	// table with no untapped flyer. Off (the baseline and the arena's
	// `heuristic-reservebyattackers`) only the creatures offered an attack
	// count.
	ReserveCountsBlockers bool
	// ReserveYieldsToWalkerKill lets the attack reserve's last body attack
	// an opponent's planeswalker it certainly kills
	// (attack_reserve_walker.go, #7284, #3615 judged32): its power is the
	// planeswalker's whole loyalty, nothing untapped there could block it,
	// and no opponent comes close to killing the bot without it at home.
	// Needs AttackKeepsBlockers. At 11 life Malcolm, the bot's only
	// creature, left Elspeth, Sun's Champion alive on 1 loyalty behind a
	// tapped board. Off (the baseline and the arena's
	// `heuristic-reserveoverwalkerkill`) the reserve comes first.
	ReserveYieldsToWalkerKill bool
	// WalkerKillBeforeAttrition sends an attacker that certainly kills an
	// opponent's planeswalker (its power is the loyalty left, and nothing
	// untapped there can block it) before an attrition plan is made
	// (attack_walker_sure.go, #7611). The plan prices only seats. Off (the
	// baseline) the plan comes first.
	WalkerKillBeforeAttrition bool
	// RaceSpareKillsWalker lets a committed race or attrition plan, once
	// its swing is declared, send an attacker outside it that certainly
	// kills an opponent's planeswalker (sureWalkerKill), while no
	// crack-back kills the bot with nothing home (race_walker_extra.go,
	// #8017, judged67: Marauding Raptor kept home beside Ugin on 1
	// loyalty). Off (the baseline) every creature outside the swing stays
	// home unless raceFreeExtra sends it.
	RaceSpareKillsWalker bool
	// WalkerBounceOff prices a vigilant attack at an opponent's
	// planeswalker that bounces off its controller's blockers as
	// AttackBounceOff prices one at a player, plus the share of loyalty it
	// takes when it is not blocked, and lets it be sent as an attack with
	// nothing to lose (attack_walker_bounce.go, #7611,
	// judged-41b97135-1738-s3). Needs AttackBounceOff. Off (the baseline)
	// such an attack is worth nothing and the bounce-off goes at a player.
	WalkerBounceOff bool
	// WideKeepsOpenSeats holds the swing of several attackers
	// (attack_wide.go) to AttackOpenSeats' rule: an attacker with a seat
	// where nothing can block it does not join a swing at a seat that can
	// (#7611). Off (the baseline) the swing reads only its own price.
	WideKeepsOpenSeats bool
	// AttackGangFullWorth has the defender's gang block weigh its losses
	// against all the attacker is worth, its engine and its commander tax
	// included, as the rest of the attack price does (#7611). Off (the
	// baseline) it weighs them against the attacker's body alone.
	AttackGangFullWorth bool
	// ReserveYieldsToCrackBack lets the attack reserve's last body attack
	// while the bot would live through every opponent swinging everything
	// at it before it untaps, with nothing at home and half again the
	// damage (attack_reserve.go, #7284, #3615 judged28). What the attacker
	// is worth at home is then the priced crack-back's to say, so it needs
	// AttackKeepsBlockers. At 17 life Shredder, Shadow Master stayed home
	// from 9 power on three boards. Off (the baseline) the reserve holds
	// whatever the boards show.
	ReserveYieldsToCrackBack bool
	// FightRowsHarmOwn prices an activated fight row whose fight is
	// between two of the bot's own creatures (Wayta, Trainer Prodigy,
	// Ulvenwald Tracker) by what it does to them, below passing, unless
	// a permanent of the bot's pays for its creatures being dealt damage
	// (own_fight_row.go, #7274, #3615 judged27). Off (the baseline and
	// the arena's `heuristic-ownfightflat`) both picks keep the flat
	// OwnPermanentTarget and the row keeps ActivateBase.
	FightRowsHarmOwn bool
	// FightRowsReadEnrage (own_fight_row.go, #3615 data41) reads a
	// keyword-labelled enrage row ("Enrage: draw a card", Ripjaw Raptor)
	// as FightRowsHarmOwn's damage payoff, and with a payoff on the board
	// charges a fight between the bot's own creatures the creature it
	// kills, so Wayta fights the enrage creature without losing another.
	// Off (the baseline and the arena's `heuristic-enrageunread`) only a
	// row that says "is dealt damage" is a payoff, and with one every
	// such fight keeps the flat price.
	FightRowsReadEnrage bool
	// FightRowsReadOutcome prices an activated fight row whose victim is
	// an opponent's creature (Wayta, Trainer Prodigy; Domri, Anarch of
	// Bolas's -2) by what the fight does, fightValue, in place of the
	// victim's removal (own_fight_row.go, #7694, #3615 bot41): a fight
	// that kills nothing and loses the fighter is below passing. A board
	// with a damage payoff, or a fighter whose death pays, keeps the old
	// price. Off (the baseline and `heuristic-without:FightRowsReadOutcome`)
	// the victim is priced as removed whatever the powers.
	FightRowsReadOutcome bool
	// FightReflectsDamage prices an activated fight row whose fighter is
	// the bot's own creature with a damaged_payoff row that deals "that
	// much damage" (Brash Taunter, #7892, #3615 data71): the damage the
	// victim's power deals the fighter comes back at the opponent it
	// hurts most, whoever controls the victim (fight_reflect.go). Off
	// (the baseline and `heuristic-without:FightReflectsDamage`) a fight
	// at the bot's own creature is one with no payoff, and a fight at an
	// opponent's is priced by its kills alone.
	FightReflectsDamage bool
	// OwnFlickersPriced prices a declared flicker of the bot's own
	// permanent (TargetPurpose.Flickers, Eldrazi Confluence's second
	// mode) by what it does to it: a token is gone, and a nontoken
	// permanent with no enters trigger, out of combat and with nothing
	// on the stack at it, gains nothing (flicker_picks.go, #7274). Off
	// (the baseline and `heuristic-ownflickerflat`) such a pick keeps
	// the flat OwnPermanentTarget.
	OwnFlickersPriced bool
	// IdleKeywordGrants holds a self grant of a combat keyword until end
	// of turn (Boros Reckoner's first strike) in the bot's own turn after
	// combat, with nothing on the stack threatening the source, for the
	// stack, as an idle toughness pump waits (idle_keyword_grant.go,
	// #7274). Off (the baseline and `heuristic-idlekeywordgrant`) it
	// keeps the flat ActivateBase there.
	IdleKeywordGrants bool
	// IdleCombatRows holds, with nothing of an opponent's on the stack,
	// a self pump of power alone or a self grant of combat or evasion
	// keywords (landwalk included) in a postcombat main or end step of
	// any turn, and a row that declares it reads only the attacking
	// creatures (NeedsAttackers, Tidal Flats) while none is in combat, for
	// the stack, as IdleKeywordGrants does (idle_combat_rows.go, #7573).
	// Off (the baseline and `heuristic-without:IdleCombatRows`) they keep
	// the flat ActivateBase there: Immolating Souleater paid 26 life after
	// combat.
	IdleCombatRows bool
	// CombatGrantWindows prices a change until end of turn on the bot's
	// own creature in combat below passing when all it grants is past its
	// window: haste or vigilance on a creature already attacking, reach in
	// combat, evasion on a blocker or once blockers are declared
	// (combat_grant_window.go, #7761). Off (the baseline and
	// `heuristic-without:CombatGrantWindows`) it is worth CombatGrant:
	// Otepec Huntmaster tapped to give an attacker haste.
	CombatGrantWindows bool
	// PriceKeywordChoices prices "gains your choice of reach, trample, or
	// haste until end of turn" (Shifting Ceratops) by what the best of the
	// keywords does now, nothing when none does anything, and answers the
	// question with that keyword (keyword_choice.go, #7554). Off (the
	// baseline and `heuristic-keywordchoiceflat`) the row keeps the flat
	// ActivateBase and the first keyword is taken.
	PriceKeywordChoices bool
	// PriceNamedOptions answers "as this enters, choose Believe or Doubt"
	// with the word whose declared abilities are worth more on the board,
	// and returns a permanent of the bot's to its hand for a card when the
	// card is worth more than replaying it (named_option.go, #7952). A
	// prompt with a word it can't price keeps the first. Off (the baseline
	// and `heuristic-without:PriceNamedOptions`) the first word is always
	// taken and nothing is returned.
	PriceNamedOptions bool
	// PriceKeywordCounters answers "put your choice of a first strike,
	// vigilance, or lifelink counter on it" (The Night of the Doctor,
	// Aragorn, Company Leader) by the keyword that stays: never one the
	// creature already has while another option adds one, and otherwise
	// the keyword worth most now, with a floor for one it lacks
	// (keyword_counter_pick.go, #7834). It needs PriceKeywordChoices. Off
	// (the baseline) the options are not priced and the first is taken.
	PriceKeywordCounters bool
	// HasteNeedsOpenAttack prices haste for a summoning-sick creature at
	// nothing once the bot has declared an attacker: the pass that lets the
	// haste resolve ends the declaration (haste_window.go, #7150). Off (the
	// baseline) it is worth the attack until blockers are declared.
	HasteNeedsOpenAttack bool
	// SpareRockHandNeed reads a mana rock as spare (spare_mana.go) only
	// when the bot's other sources cover the two dearest cards in its
	// hand or command zone together, and never while a mana permanent in
	// hand is castable in this window (spare_rock_hand.go, #7276, #3615
	// judged27): Mind Stone was cashed in for a card beside five lands
	// and three four-drops in hand. Off (the baseline and the arena's
	// `heuristic-sparerockdearest`) only the dearest card is counted.
	SpareRockHandNeed bool
	// HandRockMatchesMana counts a castable mana rock in hand against a
	// rock a cost gives up (SpareRockHandNeed) only when it makes at
	// least as much mana a turn, so it can take that rock's place
	// (spare_rock_hand.go, #7412). Off (the baseline and the arena's
	// `heuristic-handrockanycast`) any castable rock holds the draw:
	// Dreamstone Hedron's three cards waited for a Commander's Sphere.
	HandRockMatchesMana bool
	// HandRockNextTurn also holds a spare mana rock for a rock in hand
	// the bot's other sources could cast next turn, and lets idleRock
	// cast the one the draw waits for past a row that only feeds the
	// table (hand_rock_next.go, #7276): Commander's Sphere was cashed in
	// with Mind Stone in hand and the turn's mana spent. Off (the
	// baseline and the arena's `heuristic-without:HandRockNextTurn`) only a
	// rock castable in the window holds the draw.
	HandRockNextTurn bool
	// ManaSourceWaitsForUse holds a mana source's own free, instant-speed
	// "sacrifice this: draw a card" or "return a card from your graveyard
	// to your hand" while the bot has no mana or land drop to use the card
	// with, unless the source is dying anyway (mana_source_wait.go,
	// #7624). Off (the baseline and the arena's
	// `heuristic-without:ManaSourceWaitsForUse`) the row is taken whenever
	// it clears the bar, with the turn's mana spent too.
	ManaSourceWaitsForUse bool
	// SpareRockHoldsInstants keeps a mana rock from being spare while the
	// mana open covers the instants in hand together only with it
	// (spare_rock_instants.go, #7276): Mind Stone was cashed in with
	// Heroic Intervention and Fog in hand and three sources open. Off
	// (the baseline and the arena's `heuristic-without:SpareRockHoldsInstants`)
	// only next turn's sources are counted.
	SpareRockHoldsInstants bool
	// LandfallTeamCounters prices the bot's own landfall rows that put
	// +1/+1 counters on a team (landfall_team.go, #7276): Avenger of
	// Zendikar's on each Plant. Off (the baseline and the arena's
	// `heuristic-without:LandfallTeamCounters`) such a row pays nothing.
	LandfallTeamCounters bool
	// OneShotAnswersWait keeps a one-shot permanent whose
	// sacrifice-itself row targets an opponent's permanent (Seal of
	// Cleansing) at its board value in a leftover window, instead of
	// cracking it free as a Wayfarer's Bauble is (one_shot.go, #6719).
	// Off (the baseline and the arena's `heuristic-crackanswers`) the
	// Seal went at a Talisman on turn 2.
	OneShotAnswersWait bool
	// ShieldsMakeBlockers reads a spell whose declared answers are
	// `prevent` with `makes_blocker` (Arachnogenesis, Druid's
	// Deliverance, Inkshield, Galadhrim Ambush) as a shield, so it is
	// held up and priced by what it saves like a plain Fog
	// (shield_save.go, #6770). Off (the baseline and the arena's
	// `heuristic-noblockershields`) the blocker answer kept it out of
	// the shields, and Temple Bell tapped the Arachnogenesis mana at 2
	// life facing a lethal board.
	ShieldsMakeBlockers bool
	// CopyPickSeesToughness prices a copy of a creature whose toughness
	// is all counters (Walking Ballista) at nothing: it enters as a 0/0
	// and dies (copy_pick.go, #7286). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-copyzerobody`.
	CopyPickSeesToughness bool
	// CastNeedsLandTypes declines a cast whose purpose declares
	// `needs_land_types` while the bot controls no land with one of them,
	// since the spell then does nothing (cast_land_types.go, #7442). Off
	// (the baseline and the arena's `heuristic-landlesscasts`) March from
	// Velis Vel was cast with two Islands and a Forest.
	CastNeedsLandTypes bool
	// LeftoverTreasureBuysMana lets LeftoverKeepsTreasures' leftover
	// move crack a Treasure when the move is a cast that makes at least
	// that much mana every turn after: a mana rock (Arcane Signet,
	// Perception Bobblehead) or a spell that puts lands onto the
	// battlefield (Rampant Growth). The one-shot mana becomes a
	// repeatable source, so nothing keeps to the next turn that the cast
	// does not replace (leftover_treasure.go, #7360). Off (the
	// baseline and the arena's `heuristic-treasurekeptfromramp`) every
	// move that cracks a Treasure keeps the normal threshold.
	LeftoverTreasureBuysMana bool
	// LeftoverRampSparesCreatures narrows LeftoverTreasureBuysMana: the
	// mana past the bot's repeatable sources must come from one-shot
	// sources that are not creatures (a Treasure, a Gold, Lotus Petal).
	// A cast that would sacrifice an Eldrazi Scion or Spawn, a body and
	// a sacrifice outlet's fuel, keeps the normal threshold
	// (leftover_treasure.go, #7443, #3615 data47). Off (the baseline and
	// the arena's `heuristic-rampsacscreatures`) any self-sacrificing
	// source pays.
	LeftoverRampSparesCreatures bool
	// PriceMassReturns prices a spell that returns every player's
	// graveyard creatures (ReturnsGraveyardCreatures: Living Death) by
	// each seat's returned board and the damage the opponents' declared
	// creature_enters payoffs deal the bot as they come back, refusing
	// the cast when that is the bot's life (mass_return.go, #6923). Off,
	// the arena's `heuristic-nomassreturns`, the returns are priced at
	// nothing. On in DefaultConfig; off in BaselineConfig.
	PriceMassReturns bool
	// RememberEnterPayoffs reads a returning graveyard creature's
	// declared creature_enters damage (Witty Roastmaster, #6923) from
	// the rows the policy saw on a card of the same name earlier in the
	// game, on the battlefield, in a hand or on the stack. Since
	// #6699 a face-up graveyard card carries its own rows, read first. Read only with
	// PriceMassReturns. Off (the zero value) counts only the payoffs
	// that survive on the battlefield (Purphoros).
	RememberEnterPayoffs bool
	// PriceTargetOutcomes prices the pick of the bot's own trigger by
	// what its label says happens to the pick, for five texts no row
	// declares (target_outcomes.go, #6763): a fight by whether the bot's
	// creature kills and survives, a plain "N damage to any target" as
	// its damage, Terastodon's Elephant as given to the permanent's
	// controller, Druid Class's animated land by whether it can attack,
	// and Bojuka Bog by the graveyard's contents; and an activated
	// "+X/+X or -X/-X" (Liliana of the Dark Realms) as removal only where
	// -X/-X kills. It also gives declared damage at an opponent at or
	// under DangerLife the danger premium an undeclared pick gets. Off,
	// the arena's `heuristic-notargetoutcomes`, the picks are priced as
	// before. On in DefaultConfig; off in BaselineConfig.
	PriceTargetOutcomes bool
	// KillPricesManaCreatures adds a mana creature's mana to the price
	// of killing it in a fight (kill_mana_creature.go,
	// #6763): a fight took a tapped 1/1 Thopter over Palladium Myr. On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nokillmana`.
	KillPricesManaCreatures bool
	// PriceAttackTaxRelief adds to the removal price of an opponent's
	// fixed attack tax (Propaganda, Ghostly Prison) the attacks it stops
	// the bot's creatures making, one combat's worth
	// (attack_tax_relief.go, #6767): Ugin exiled a 2/1 Ninja over
	// Propaganda. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-notaxrelief`.
	PriceAttackTaxRelief bool
	// SurplusRocks caps a mana rock's keep value in the bot's own
	// discard below a surplus land's once its sources reach RampWantCap
	// (surplus_rock.go, #6764): the cleanup discard threw away Exotic
	// Orchard and kept Fellwar Stone at nine sources. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nosurplusrocks`.
	SurplusRocks bool
	// IdleEquipmentKeep is the share of its keep value an Equipment in
	// hand keeps in the bot's own discard while the bot's noncreature
	// Equipment on the battlefield is at least as many as its creatures
	// (idle_equipment.go, #6768): the cleanup discard threw away Swords
	// to Plowshares and kept a Lightning Greaves with Swiftfoot Boots out
	// and no creature to wear either. 0.5 in DefaultConfig; 0 (off) in
	// BaselineConfig and the arena's `heuristic-noidleequipment`.
	IdleEquipmentKeep float64
	// PriceEnteredCounters prices an activated row that puts a +1/+1
	// counter on each creature that entered this turn by the creatures
	// it counts (entered_counters.go, #6715): Oran-Rief, the Vastwood
	// was tapped with nothing entered. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noenteredcounters`.
	PriceEnteredCounters bool
	// PriceShrinkPicks prices a Harmful pick of the bot's own creature
	// whose label puts -1/-1 counters on it (Plague Belcher) by what the
	// counters cost: the creature when they kill it, else the power and
	// toughness they take (shrink_picks.go, #6699). Off, the arena's
	// `heuristic-noshrinkpicks`, the cheapest creature is given up. On in
	// DefaultConfig; off in BaselineConfig.
	PriceShrinkPicks bool
	// ShrinkPicksCreditDeaths credits a creature PriceShrinkPicks' counters
	// kill with its own "when this dies" row and the death payoffs the bot
	// keeps, as a sacrifice of it is credited (shrink_credit.go, #7615).
	// Off (the baseline), the kill costs the creature's whole worth.
	ShrinkPicksCreditDeaths bool
	// PriceTapPicks prices the pick of an ability of the bot's own whose
	// text only taps its target (Drowner of Hope's "Sacrifice an Eldrazi
	// Scion: Tap target creature.") by what the tap stops: a blocker
	// before the bot's own blocks, an attacker before its controller's
	// attack, nothing on a creature already tapped (tap_targets.go,
	// #6968). Off, the arena's `heuristic-notappicks`, an opposing pick is
	// priced as removal. On in DefaultConfig; off in BaselineConfig.
	PriceTapPicks bool
	// TapStopsAttackers charges a tap-only row's own {T} (TapKeepsBlockers)
	// with the opposing attacker its pick stops left out of the
	// crack-back, and refuses a tap-only pick of the bot's own permanent
	// (tap_stops.go, #7319): Giant Killer taps Goldspan Dragon at its
	// controller's beginning of combat. Off (BaselineConfig and the
	// arena's `heuristic-tapkeepsattacker`) the tapper is charged as the
	// blocker for the attacker it taps, and an own pick keeps the flat
	// price.
	TapStopsAttackers bool
	// PriceForcedAttacks prices a row that makes the opponents' creatures
	// attack this turn if able (Purpose.ForcesOpponentsAttack, Bident of
	// Thassa, #7041, forced_attack.go): below passing on the bot's own
	// turn, after attackers are declared, with nothing to force or when
	// the forced attack could kill the bot; else each non-vigilant
	// attacker of the active opponent's priced as a tap pick, the blocker
	// it leaves tapped for the bot's turn. Off, the arena's
	// `heuristic-noforcedattacks`, the row keeps the flat ActivateBase. On
	// in DefaultConfig; off in BaselineConfig.
	PriceForcedAttacks bool
	// HoldForcedAttackMana makes such a row a hold card for HoldUpMana
	// (forced_attack_hold.go, #7164): the bot keeps its mana open through
	// its own turn when the first opponent's forced attack worth making
	// before it untaps is worth more than what the mana develops. It also
	// adds to that price what the attack does to the bot: the attackers
	// its blockers kill, less the life the unblocked ones take. Needs
	// PriceForcedAttacks. Off, the arena's `heuristic-without:HoldForcedAttackMana`, the
	// mana is spent on the bot's own turn. On in DefaultConfig; off in
	// BaselineConfig.
	HoldForcedAttackMana bool
	// PriceMassGoad prices a spell that goads every opposing creature
	// (Purpose.GoadsOpponents: Disrupt Decorum, Fast Forward, Taunt from
	// the Rampart; #7154, mass_goad.go) by the attacks it turns away:
	// each goaded creature's tap share, as a forced attack's, plus the
	// same again while its controller has another player to attack.
	// Off, the arena's `heuristic-nomassgoad`, the cast keeps the flat
	// proxy. On in DefaultConfig; off in BaselineConfig.
	PriceMassGoad bool
	// GoadedReturnNeedsTwo declines a spell that returns an opponent's
	// creature to them goaded and unable to attack the bot
	// (Purpose.ReturnsGoadedToOpponent, Immortal Obligation) when only one
	// opponent is left (goaded_return.go, #7939, #3615 judged62): the
	// creature can attack nobody, so the cast hands that opponent a free
	// creature. Off (the baseline and the arena's
	// `heuristic-without:GoadedReturnNeedsTwo`) it keeps the flat +0.40.
	GoadedReturnNeedsTwo bool
	// ReleaseBeforeCleanup casts, in the bot's own end step, a held
	// instant (removal, a flash creature) that the cleanup's discard to
	// hand size would throw away, at LeftoverThreshold
	// (cleanup_release.go, #6969). Off, the arena's
	// `heuristic-holdthroughcleanup`, it is held and discarded. On in
	// DefaultConfig; off in BaselineConfig.
	ReleaseBeforeCleanup bool
	// CleanupKeepsAnswer holds instant removal ReleaseBeforeCleanup would
	// cast when the hand is one card over its maximum and another card's
	// keep price is under InstantThreshold: the cleanup discards that card
	// (cleanup_keeps_answer.go, #7608). Off, the removal is cast. On in
	// DefaultConfig; off in BaselineConfig.
	CleanupKeepsAnswer bool
	// MarginAtAnswerableKill sends the spare attackers of a swing at the
	// seat it already kills, for margin, when that seat has open mana and
	// a card in hand and less damage to spare than one attacker carries
	// (lethal_push.go, #6970). Off, the arena's `heuristic-nokillmargin`,
	// they are priced on their own and may go at another seat. On in
	// DefaultConfig; off in BaselineConfig.
	MarginAtAnswerableKill bool
	// PriceBeneficialRows extends PriceBeneficialPicks to the bot's own
	// activations (#6715, beneficial_pick.go): a pick of an activated
	// row's Beneficial clause that helps an opponent, a permanent or a
	// player (Qarsi Revenant's Renew, Fertilid), is priced below nothing.
	// It also answers an option pick of "+X/+X or -X/-X" by whose
	// creature its subject is (pump_sign.go). Off, the arena's
	// `heuristic-nobeneficialrows`, both are priced as before. On in
	// DefaultConfig; off in BaselineConfig.
	PriceBeneficialRows bool
	// BeneficialSelfPick prices an activated row's Beneficial player pick
	// of the bot itself as beneficialPickValue does, +OwnPermanentTarget,
	// rather than with targetsValue's SelfTargetPenalty (#7898, #3615
	// data71, beneficial_pick.go): Fertilid's land search at itself was
	// priced 1.10 below the same search for an opponent, and never made.
	// Off (the baseline and `heuristic-without:BeneficialSelfPick`) the
	// pick pays the penalty.
	BeneficialSelfPick bool
	// PriceRummageDraws credits a discard prompt that pays for draws
	// ("you may discard two cards. If you do, draw three cards",
	// "discard up to two cards, then draw that many") with the cards it
	// draws, at Weights.Unknown each (rummage.go, #7074). Off, the
	// arena's `heuristic-norummagedraws`, the prompt is scored by the
	// cards kept alone and an optional rummage is always declined. On in
	// DefaultConfig; off in BaselineConfig.
	PriceRummageDraws bool
	// PricePassingControl prices a removal pick of a permanent of the
	// bot's whose control passes to the next player each upkeep
	// (ControlPassesEachUpkeep: Alexios, Deimos of Kosmos) as a pick of
	// the opponent's threat it becomes (passing_control.go, #6924). Off,
	// the arena's `heuristic-nopassingcontrol`, it is priced as the
	// bot's own, as before. On in DefaultConfig; off in BaselineConfig.
	PricePassingControl bool
	// SweepPassingControl charges a sweep's loss of such a permanent the
	// bot holds to the opponent who takes it at the next upkeep, not to
	// the bot (passing_control.go, #6924): Kindred Dominance is not the
	// dead wipe to discard while the bot holds Alexios. Needs
	// PricePassingControl. Off, the arena's `heuristic-nosweeppassing`, it
	// is the bot's loss, as before. On in DefaultConfig; off in
	// BaselineConfig.
	SweepPassingControl bool
	// KeepAnswerForPassing keeps an answer in hand that can remove such a
	// permanent the bot holds at the damage it will deal the bot over the
	// opponents' next turns, or at the removal price of the opponent's
	// threat it becomes, whichever is more (passing_damage.go, #6924):
	// the cleanup discard gives up another card before Deadly Rollick
	// while the bot holds Alexios. Needs PricePassingControl. Off, the
	// arena's `heuristic-nopassingkeep`, the answer is kept by its mana
	// value, as before. On in DefaultConfig; off in BaselineConfig.
	KeepAnswerForPassing bool
	// PassingControlSparesOwner leaves a permanent the bot owns out of
	// PricePassingControl, SweepPassingControl and KeepAnswerForPassing
	// (passing_control.go, #7840): Alexios can't attack its owner, so an
	// Alexios of the bot's own that passes on is an attacker at the
	// opponents, never at the bot, and Path to Exile at it removes the
	// bot's own creature. Off, the arena's
	// `heuristic-without:PassingControlSparesOwner`, it is priced as the
	// opponent's threat whoever owns it, as before. On in DefaultConfig;
	// off in BaselineConfig.
	PassingControlSparesOwner bool
	// PriceAdapt prices an adapt row of the bot's own creature by the
	// +1/+1 counters it puts, read off its "Adapt N" label, and below
	// passing once the creature has a +1/+1 counter (adapt.go, #6665):
	// Incubation Druid. Off, the arena's `heuristic-noadapt`, the row
	// keeps the flat activation price. On in DefaultConfig; off in
	// BaselineConfig.
	PriceAdapt bool
	// AdaptReadsCostClause reads an adapt row by its declared
	// Purpose.Adapt (adapt.go, #8001): Pteramander's and Etherium
	// Pteramander's rows, whose labels go on after "Adapt 4." with a cost
	// reduction. Off, `adaptRe` misses them, so the
	// row is priced by its declared source counters even with the
	// counters already on, and taken last as a mana sink. On in
	// DefaultConfig; off in BaselineConfig.
	AdaptReadsCostClause bool
	// PriceMonstrosityX prices a "Monstrosity X." row of the bot's own
	// creature by the X counters the move announces, as a declared
	// Monstrosity N is priced (source_counter.go, #7010): Hydra
	// Broodmaster's {X}{X}{G}. Off, the arena's `heuristic-flatprecons3`,
	// the row keeps the flat activation price. On in DefaultConfig; off
	// in BaselineConfig.
	PriceMonstrosityX bool
	// PriceEdictRows prices an activated row of the bot's own whose
	// effect is "Each opponent sacrifices a creature", read off its label,
	// by what each opponent loses (edict_row.go,
	// #3615): Professor Onyx's −3. Off, the arena's
	// `heuristic-flatprecons3`, the row keeps the flat activation price.
	// On in DefaultConfig; off in BaselineConfig.
	PriceEdictRows bool
	// PriceGreatestPowerEdict prices an edict row whose victim is "a
	// creature with the greatest power among creatures that player
	// controls" by that creature, not by each opponent's least valuable
	// one (edict_row.go, #8187): Professor Onyx's −3 priced +0.15 against
	// a lone 16/16 Bird. Needs PriceEdictRows. On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:PriceGreatestPowerEdict`.
	PriceGreatestPowerEdict bool
	// ChargeGrantedSacrifice charges an unpriced, untargeted row that
	// another permanent grants, and that sacrifices its nontoken source,
	// for the source, as a priced row is charged (granted_sacrifice.go,
	// #7079): Gourmand's Talent's Food row no longer trades Sol Ring for 3
	// life. Off, the arena's `heuristic-freegrantedsacrifice`, the row
	// keeps the flat ActivateBase with its source free. On in
	// DefaultConfig; off in BaselineConfig.
	ChargeGrantedSacrifice bool
	// PriceRowSacrificePayoffs prices an activated row of the bot's own
	// that declares a SacrificePayoff ("you may sacrifice a creature.
	// When you do, …") at the best creature to give up for it, and
	// answers the prompt it asks as a triggered row's is answered
	// (row_sacrifice_payoff.go, #7081): Grist, the Hunger Tide's −2.
	// Off, the arena's `heuristic-norowsacpayoffs`, the row keeps the
	// flat activation price and its prompt is declined. On in
	// DefaultConfig; off in BaselineConfig.
	PriceRowSacrificePayoffs bool
	// SacrificePayoffReadsLeftSource answers a "you may sacrifice …
	// When you do, …" prompt whose source has left the battlefield
	// before its own ability resolved from that source's last known
	// information: the bot's graveyard or exile view of it, while its
	// ability from it is on the stack (left_source_payoff.go, #7771).
	// Grist, the Hunger Tide's −2 from 2 loyalty. Off, every answer is
	// "unrecognised choice" and "choose nothing" wins. On in
	// DefaultConfig; off in BaselineConfig.
	SacrificePayoffReadsLeftSource bool
	// OneShotCountersNotSinks keeps a monstrosity or adapt row from being
	// taken last, after every cast, as SinkManaLast takes a mana sink
	// (mana_sink.go, oneShotCounters): it puts its counters once, so it
	// competes with the turn's casts on its price. It still waits for the
	// main phase and for the stack as a sink does.
	// Off, the arena's `heuristic-flatprecons3`, it is a sink as before.
	// On in DefaultConfig; off in BaselineConfig.
	OneShotCountersNotSinks bool
	// PriceStackRemoval extends PriceStackDoom to undeclared removal: a
	// pending instant or sorcery that declares it removes
	// (AnswerRemove) and declares nothing else for its pick takes that
	// permanent (stack_doom.go, #3615), so the bot adds no Doom Blade
	// to its own Anguished Unmaking. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nostackremoval`.
	PriceStackRemoval bool
	// AbilitiesOnStack reads what an activated ability already on the
	// stack does to its pick (own_stack.go, #6750): a graveyard exile at a
	// card the bot's own stack item already targets is worth nothing, and
	// stack_doom.go counts a pending activation's declared damage or
	// exile as it counts a spell's. Off stacked Scavenging Ooze's exile
	// at one card 27 times in one upkeep and four Walking Ballista pings
	// at a 2/1. A Ninja's ninjutsu is not activated again while its
	// first activation is on the stack (#6998). On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-restack`.
	AbilitiesOnStack bool
	// GrantsOnStack prices a second activation of a row with no picks that
	// declares only a combat grant (Aethersphere Harvester's "Pay {E}: This
	// Vehicle gains lifelink until end of turn") below a pass while the
	// bot's own activation of it is still on the stack (own_stack.go,
	// #7353, data36): the keyword does not stack. Off, the row went 26 times in
	// one declare-attackers step and the CR 732 breaker stopped the table.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-restackgrants`.
	GrantsOnStack bool
	// SpreadTriggerPicks keeps a trigger of the bot's own off a pick one
	// of its other items, on the stack or announced in the same batch,
	// already takes (#7025, spread_triggers.go): a second bounce or steal
	// of one permanent, a ping at a planeswalker the pending damage
	// already kills. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-nospreadtriggers`.
	SpreadTriggerPicks bool
	// StackDestroyRows extends PriceStackDoom's read of the stack to two
	// destroys it missed (stack_destroy_rows.go, #7831): an opponent's
	// activated row that declares destroys_target (Ugin, the Ineffable's
	// −3) and an enters trigger whose source declares
	// enters_removes_creature or enters_destroys (Lamentation). Pongify
	// went at a creature Lamentation's trigger was already destroying.
	// Needs PriceStackRemoval and AbilitiesOnStack. On in DefaultConfig;
	// off in BaselineConfig and the arena's
	// `heuristic-without:StackDestroyRows`.
	StackDestroyRows bool
	// StackSelfSacrifice extends PriceStackDoom's read of the stack to a
	// permanent's own trigger that sacrifices it because its controller
	// can't pay (self_sacrifice_doom.go, #7963): Eldrazi Monument's
	// upkeep "sacrifice a creature. If you can't, sacrifice this
	// artifact" with no creature on its side, or Fading with no fade
	// counter left. Assassin's Trophy went at such a Monument. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:StackSelfSacrifice`.
	StackSelfSacrifice bool
	// PriceUntapPicks prices a free untap pick ("untap up to five
	// lands", Peregrine Drake) by the lands it untaps: the bot's own are
	// worth taking, another seat's are not (untap_pick.go, #3615).
	// Before, the prompt kept the enumerator's first answer, "choose
	// nothing". On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-nountappicks`.
	PriceUntapPicks bool
	// PriceLandUntaps prices an activation whose whole text untaps target
	// lands (Magus of the Candelabra, Ley Druid) by the mana it nets:
	// below passing when it nets none, the flat ActivateBase otherwise,
	// never its land picks as removal (untap_lands.go, #7134). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-landuntapsasremoval`.
	PriceLandUntaps bool
	// UntapPickByMana orders the picks of an activation that untaps the
	// land it targets (Nissa, Who Shakes the World's +1, #8008) by the
	// mana that land's next tap makes, `trigger_adds` included, and above
	// all by whether that mana casts a card in hand (untap_land_pick.go).
	// Off, every land pick is priced the same and the first listed wins.
	// On in DefaultConfig; off in BaselineConfig.
	UntapPickByMana bool
	// SelfUntapReadsTapped refuses a self-untap row (`untap_self`,
	// #2500) at a source that is already untapped, which does nothing
	// whatever the row nets (untap_untapped.go, #7772): Sage of the Maze
	// tapped a Gate to untap an untapped Sage. Off, only #2500's net-mana
	// rule applies. On in DefaultConfig; off in BaselineConfig.
	SelfUntapReadsTapped bool
	// PricePiles prices a pile split and the pick of a pile (Fact or
	// Fiction) by what the piles' cards are worth to who gets them
	// (piles.go, #3615). Before, both prompts kept the enumerator's first
	// answer: an opponent split five cards into nothing and five, and
	// the caster took the empty pile. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nopiles`.
	PricePiles bool
	// PriceSurveil prices a surveil as a scry into the graveyard
	// (surveil.go, #3615). Before, it had no rule and kept every card on
	// top. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nosurveil`.
	PriceSurveil bool
	// PriceSacrificeLoss prices a permanent the bot must sacrifice by
	// what losing it for good costs: no discount for being tapped or
	// summoning sick this turn, a card more than a token, and its own
	// commander's recast (sacrifice_loss.go, #3615). Off, it is the board
	// value, and the bot gave up a commander or a creature it had just
	// cast to keep a token. On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-nosacrificeloss`.
	PriceSacrificeLoss bool
	// ScryBySources prices a card a scry or a surveil leaves on top by
	// the bot's mana sources, tapped or not, rather than its untapped
	// mana (scry_value.go, #3615): a scry after tapping out bottomed
	// two-mana removal and kept every land. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noscrysources`.
	ScryBySources bool
	// DrawFitsMana has that price read the lands in hand and what the bot
	// can reach (draw_fit.go, #7331): a land past what the hand needs, a
	// card three or more mana out of reach and a rock on enough sources
	// are worth a late land. A surveil kept all of them on top. Needs
	// ScryBySources. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-drawfitflat`.
	DrawFitsMana bool
	// DrawKeepsInstants has that price give an instant the bot can cast at
	// least a card (Weights.Hand), as a card picked into hand has
	// (libraryPickValue, #7331): a one-mana Swords to Plowshares was worth
	// 0.6, less than an unknown card, and a surveil binned it. Needs
	// ScryBySources. On in DefaultConfig; off in BaselineConfig and as
	// `heuristic-without:DrawKeepsInstants`.
	DrawKeepsInstants bool
	// BinnedCardsReturn credits a creature card a surveil or explore puts
	// into the graveyard with its body on the battlefield when a free
	// return the bot already has brings it back: an end-step row (Mirko,
	// Meren) or the surveilling spell's own next clause (Charnel
	// Serenade) (binned_returns.go, #7331). On in DefaultConfig; off in
	// BaselineConfig and as `heuristic-without:BinnedCardsReturn`.
	BinnedCardsReturn bool
	// BinnedCardReturnsItself credits a nonland card a surveil puts into
	// the graveyard with FuelRecast of its worth as the next draw when it
	// returns itself from there (Purpose.SelfReturn) for a price the bot
	// can pay (binned_self_return.go, #7331): Reassembling Skeleton. On in
	// DefaultConfig; off in BaselineConfig and as
	// `heuristic-without:BinnedCardReturnsItself`.
	BinnedCardReturnsItself bool
	// RareCastEngines prices a noncreature "whenever you cast a <kind>
	// spell" permanent a surveil looks at by what its trigger is expected
	// to give, when the bot's own cards are seldom of the kind
	// (rare_cast_engine.go, #7331): Ugin's Mastery. On in DefaultConfig;
	// off in BaselineConfig and as `heuristic-without:RareCastEngines`.
	RareCastEngines bool
	// PriceTaxBeforeMain weighs an opponent's mana tax asked in the bot's
	// own upkeep or draw step (Smothering Tithe) against the casts the
	// mana buys this turn (tax_before_main.go, #3615). Off, every such
	// tax it could pay was paid. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-notaxbeforemain`.
	PriceTaxBeforeMain bool
	// PriceDrawTax weighs a "you may draw" whose source declares that
	// its yes makes the chooser's spells cost {N} more this turn
	// (YesSpellTax: Academy Loremaster) against what this turn's casts
	// lose to the increase, and declines when they lose more than the
	// cards drawn are worth (draw_tax.go, #7574). Off (the baseline and
	// `heuristic-without:PriceDrawTax`) the draw is taken at the flat
	// yes, as before.
	PriceDrawTax bool
	// TaxReadsMainPhase weighs that tax against the main phase as it
	// will be (tax_main_phase.go, #7501): Carpet of Flowers' mana counts,
	// and a card is credited at what its cast is worth, in the best set
	// the turn plan's search finds. Off, every card the mana cast counted
	// at its card price, and a Tithe was declined for a Seize the Spoils
	// the bot then did not cast. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-taxflat`.
	TaxReadsMainPhase bool
	// PriceGifts charges a cast that promises a gift (CR 702.174) what
	// the gift gives its recipient, so the bot promises one only when
	// the promise buys more, and gives it to the opponent it helps least
	// (gift_price.go, #3615). Off, a gift was free and went to the first
	// opponent listed. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-nogiftprice`.
	PriceGifts bool
	// PricePlayerChoices answers a "choose a player / an opponent" whose
	// card says what it does to the seat chosen (control_purpose): a
	// harm goes to the opponent closest to winning, a benefit to the bot
	// or the opponent furthest from it (choose_player.go, #3615). Off,
	// every seat scored the same and the first offered was chosen. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noplayerchoices`.
	PricePlayerChoices bool
	// PriceCountedDraws prices a draw the catalog declares as the
	// announced X, a count taken at resolution or Fact or Fiction's pile
	// split by the cards it puts into the hand on this board
	// (draw_value.go, #6593). Off, such a spell keeps the mana-value
	// proxy it had when it declared nothing. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nodrawcount`.
	PriceCountedDraws bool
	// PriceSymmetricDraws prices a draw each player gets (Folio of
	// Fancies, symmetric_draw.go, #6714): the bot's X by what its hand
	// can use, each opponent's X as a gift at the opposition weights.
	// Off (the baseline and the arena's `heuristic-freedraws`) the row
	// keeps the flat activation price, as before.
	PriceSymmetricDraws bool
	// PriceFixedSymmetricDraws prices a printed number of cards each
	// player draws (Purpose.EachPlayerDraws: Temple Bell, Vision Skeins)
	// as PriceSymmetricDraws prices Folio's X (symmetric_draw.go, #7764).
	// Off (the baseline and `heuristic-without:PriceFixedSymmetricDraws`)
	// it keeps the flat activation or spell price: Temple Bell tapped at
	// 3 life with three opponents.
	PriceFixedSymmetricDraws bool
	// PriceHalfXDraws prices the draw Hydroid Krasis's cast trigger
	// declares, half the announced X rounded down (Purpose.HalvesX,
	// draw_value.go, #7138), so its cards meet the hand room and the
	// library horizon. Off (BaselineConfig and the arena's
	// `heuristic-krasisbody`) the cast is priced by its body alone, as
	// before the draw was declared.
	PriceHalfXDraws bool
	// PriceXTokens prices the creature tokens a spell makes X of
	// (Purpose.TokensCounted "x", x_tokens.go, #8015): X tokens of the
	// declared body at the X the cast names. March of the Canonized was
	// +0.00 at every X and never cast. Off (BaselineConfig and
	// `heuristic-without:PriceXTokens`) the cast is priced as before the
	// tokens were declared.
	PriceXTokens bool
	// PriceDrawRoom prices a card drawn past the hand the bot can hold
	// through its next cleanup at a quarter of a card (draw_value.go,
	// #6593). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nodrawcount`.
	PriceDrawRoom bool
	// CountSweeps prices a sweep whose amount the catalog declares as a
	// count (Olivia's Wrath's Vampires, Showstopping Surprise's target's
	// power) by that count on this board (sweep_count.go, #6703). Off,
	// such a sweep reads the X the move announces, which is none, and
	// removes nothing. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-nosweepcounts`.
	CountSweeps bool
	// LeftoverDiscardCasts lets a cast whose only cost besides mana is a
	// discard take LeftoverThreshold in a leftover window (ADR 0126 §5)
	// when DiscardCostByCard already charges the discarded card in its
	// price (#6756): Thrill of Possibility in the end step before the
	// bot's turn, discarding a spare land. Off is the arena's
	// `heuristic-noleftoverdiscards`.
	LeftoverDiscardCasts bool
	// ShieldsStand stops a "survive" answer (a regeneration shield) from
	// being made again while one made after the threats arrived still
	// stands (answers.go shieldsStand, #6757): Mortivore regenerated 25
	// times in one step. Off is the arena's `heuristic-reshield`.
	ShieldsStand bool
	// BenefitsNoThreat stops an opponent's spell or ability aimed at the
	// bot's creature from reading as removal when its declared entry for
	// that target is a benefit, until end of turn or lasting (answers.go
	// declaredBenefit, #6757): Omo, Queen of Vesuva's everything counter
	// had Mortivore regenerate in answer. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-benefitthreats`.
	BenefitsNoThreat bool
	// GoadEndsNoThreat stops an opponent's legacy "goad — the goad ends"
	// delayed trigger from reading as removal aimed at the creatures it
	// lists (goad_ends.go, #7535): it ends nothing, and its payload is no
	// target (CR 115.1), yet Walking Ballista fired its last counter at a
	// player as "counters dying anyway". On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:GoadEndsNoThreat`.
	GoadEndsNoThreat bool
	// DoomSkipsCounteredSpells leaves out of the doom read (dyingAnyway,
	// itemDooms) a spell that a pending trigger above it will counter
	// (its counters_spell names it: Chalice of the Void, #7855), unless
	// the spell can't be countered. Off (the baseline and
	// `heuristic-without:DoomSkipsCounteredSpells`) Swords to Plowshares
	// under a Chalice trigger dooms its target, and the bot sacrificed
	// Drowner of Hope "dying anyway" to a Swords the Chalice countered.
	DoomSkipsCounteredSpells bool
	// AltCostSacrificeLoss prices a permanent an alternative cost
	// sacrifices (Flare of Denial's nontoken blue creature) as the
	// sacrifice it is (alt_cost_sacrifice.go, #7976): sacrificeLoss, not
	// its board price, less the chance it dies anyway; a counter credits
	// no save of a permanent its own cost sacrifices; and keepsCounter
	// counts that permanent as a second card spent, as Force of
	// Negation's pitched card. Off (the baseline and
	// `heuristic-without:AltCostSacrificeLoss`) the bot sacrificed
	// Faerie Mastermind to counter the Infernal Grasp aimed at it, and
	// its tapped commander Dragonlord Ojutai to counter an Imperiosaur.
	AltCostSacrificeLoss bool
	// PriceBites prices a cast whose target entry declares a biter
	// (bites.go, #6700): the other pick takes damage equal to the
	// biter's power from the biter, so a recipient with protection from
	// creatures takes nothing, and the biter itself is not removed. On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nobites`.
	PriceBites bool
	// LandfallKeepsLibrary prices a land drop whose declared landfall
	// draws and mills reach the cards left in the bot's library as a
	// loss (landfall_library.go, #6696): Tatyova's draw and Icetill
	// Explorer's mill took the last two cards. On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-landfalldecks`.
	LandfallKeepsLibrary bool
	// DrawsKeepHorizon prices a card the bot draws past its hand room as
	// a card of its library, not a quarter of a card, once the library
	// left would last fewer than libraryHorizonTurns turns of the
	// library clock; a land it puts onto the battlefield is charged the
	// same for its declared landfall draws (library_horizon.go, #7124:
	// Shamanic Revelation for 20 into a 56-card library, Tatyova's draws
	// on every extra land). Needs PriceLibraryClock and PriceDrawRoom.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-drawspasthorizon`.
	DrawsKeepHorizon bool
	// HorizonKeepsPlayableExile counts a landfall row's cards declared
	// mills_playable (Valakut Exploration's exile, which the bot may play
	// and which is damage to each opponent if it does not) as cards kept
	// under DrawsKeepHorizon, as a card drawn into room in hand is, not
	// as cards lost (library_horizon.go, #7367: jund-landfall passed
	// with seven lands in hand on 9 and 18 cards). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-exileplaysflat`.
	HorizonKeepsPlayableExile bool
	// PriceFightPrompts answers a "you may have it fight <creature>"
	// trigger prompt of the bot's own creature by what the fight does
	// (fightValue), declining a fight that only loses the creature
	// (fight_prompt.go, #6763: Valgavoth into Grothama's 10/8). Off, the
	// prompt is taken as free value. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-freefights`.
	PriceFightPrompts bool
	// DeclineOwnLoss declines a "you may destroy target …" of the bot's own
	// aimed at its own permanent when the loss is more than the life it
	// gains (own_loss_prompt.go, #7617).
	DeclineOwnLoss bool
	// PriceTapOffers answers an opponent's "tap it, or I create a token"
	// by what the tap costs against the token (tap_offer.go, #7617).
	PriceTapOffers bool
	// PriceUpkeepDraws weighs the bot's own "pay {2} to draw a card?"
	// before its main phase against the casts the mana makes, the commander
	// included (may_pay_draw.go, #7617). Off, it is read as an upkeep cost.
	PriceUpkeepDraws bool
	// TaxKeepsRemoval declines an opponent's card tax on the bot's own turn
	// that would leave its instant removal uncastable
	// (tax_held_removal.go, #7617).
	TaxKeepsRemoval bool
	// AttackTaxKeepsRemoval charges a taxed attack that is not an all-in
	// kill the held instant removal its tax leaves uncastable
	// (attack_tax_held.go, #8101).
	AttackTaxKeepsRemoval bool
	// GiftDrawPayoffs charges a card given to an opponent what that
	// opponent's own draw triggers and hand-sized creatures make of it
	// (gift_draw_payoffs.go, #7617).
	GiftDrawPayoffs bool
	// UnsupportedCasts prices no body for a creature that its own "when
	// you control no <permanents>, sacrifice this" takes as it lands
	// (doomed_creatures.go, #7617).
	UnsupportedCasts bool
	// PriceUpkeepEdicts charges a creature cast what an opponent's upkeep
	// edict takes from the bot because of it (doomed_creatures.go, #7617).
	PriceUpkeepEdicts bool
	// All four are on in DefaultConfig and off in BaselineConfig.
	// PriceExileTokenCounter adds the +1/+1 counter a graveyard exile
	// puts on its token for a pick of at least TargetPurpose.ExileCounterAt
	// mana value (mana_sink.go, #6763: Summoner's Sending's Spirit). Needs
	// PriceGraveyardExile. On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-freefights`.
	PriceExileTokenCounter bool
	// SearchKeepsLibrary prices a cast or activation that puts lands
	// from the library onto the battlefield as a loss when the cards it
	// searches out, plus the bot's own declared landfall draws and mills
	// for each of those lands, reach the cards left in its library
	// (landfall_library.go, #6696): Kodama's Reach or Evolving Wilds
	// with two cards left under Tatyova and Icetill Explorer. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-searchdecks`.
	SearchKeepsLibrary bool
	// EarlyDeathGrowth keeps a blocker's sacrifice before combat damage
	// off sacrifice.go's "dying anyway" bar when an opposing team-counter
	// death payoff (Cordial Vampire) would grow the unblocked attackers
	// at the bot first (early_death_growth.go, #6700). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-earlydeaths`.
	EarlyDeathGrowth bool
	// PricePlaneswalkerLoyalty prices a planeswalker's cast with its
	// printed loyalty as counters, as the board prices it once it
	// resolves (engine_value.go, #6595). Off, the card in hand had no
	// loyalty. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noengines`.
	PricePlaneswalkerLoyalty bool
	// PriceExposedLoyalty charges a minus loyalty ability for the
	// planeswalker it leaves within one opposing attacker's reach, where
	// its loyalty now is out of that reach (exposed_loyalty.go, #7720).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:PriceExposedLoyalty`.
	PriceExposedLoyalty bool
	// PriceSacOutlets prices a permanent whose only mana abilities
	// sacrifice another permanent (Ashnod's Altar) as a utility permanent
	// and a sacrifice outlet for the bot's death payoffs, not as a mana
	// source (engine_value.go, #6595). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noengines`.
	PriceSacOutlets bool
	// PriceEngineYield prices an engine permanent's cast by what its
	// declared rows yield over the bot's next turns: a row's `fires`
	// times what one firing does, a +1/+1 counter doubler and a riot
	// grant by the counters the bot expects to put (engine_yield.go,
	// #6595). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noyield`.
	PriceEngineYield bool
	// PriceEndStepTokens prices a triggered row that fires at the
	// beginning of its controller's end step and declares creature tokens
	// (no targets) over PriceEngineYield's window, as a `your_upkeep` row
	// is, each token at its declared body (end_step_tokens.go, #8070).
	// Off, the arena's `heuristic-without:PriceEndStepTokens`, such a row
	// yielded nothing and Demonic Covenant's 5/5 flier each turn was a
	// bare +3.00 permanent, never cast in 22 offers. On in DefaultConfig;
	// off in BaselineConfig.
	PriceEndStepTokens bool
	// PriceTeamCounters prices a row that doubles the +1/+1 counters on
	// each of the bot's creatures (Bristly Bill, Spine Sower) by the
	// counters it puts (team_counters.go, #6595), in place of the flat
	// ActivateBase. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-noengines6`.
	PriceTeamCounters bool
	// DeathsAnyCreature counts, for a death payoff that also fires on
	// another player's creature's death (Blood Artist, Falkenrath Noble,
	// Syr Konrad), the opponents' creatures the bot expects to die over
	// its next turns in that payoff's yield and in Sanguine Bond's
	// (death_drain.go, #6595). Needs DeathDrains. On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-noengines6`.
	DeathsAnyCreature bool
	// OrderDiscards prices the hand for the cleanup discard to hand size
	// (aiseat.DiscardPricer, discard_order.go, #6592), so the enumerator's
	// twelve subsets start with the cards the bot would miss least. Off,
	// the subsets came in hand order and a discard of three from ten held
	// the hand's first two cards whatever they were. On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-nodiscardorder`.
	OrderDiscards bool
	// KeepManaSources prices the bot's untapped mana sources for each
	// cast's payment (aiseat.ManaKeeper, keep_mana.go, #6677, #6678): a
	// held instant's colours, the next spell's in its own main phase, a
	// mana creature and a utility land are locked out of the auto-tapper
	// while the cast stays payable without them. Off, the auto-tapper
	// chose from every source and spent Counterspell's Islands on a
	// Murder, and tapped Kessig Wolf Run with a Forest beside it. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nokeepmana`.
	KeepManaSources bool
	// RockKeepsRampTarget reserves, under KeepManaSources, the sources the
	// card a mana rock ramps into needs while the rock is paid for in the
	// bot's own main phase (keep_mana_rock.go, #8120): the costliest
	// sorcery-speed card in hand or commander in the command zone the
	// sources left and the rock's own mana pay, ahead of every other
	// reserve. Off, the reserve read the hand only, held instants and
	// then the cheapest cards first, and could not count the rock's mana:
	// Mind Stone was paid with the only Mountain before Bello. On in
	// DefaultConfig; off in BaselineConfig.
	RockKeepsRampTarget bool
	// HoldKeepsColours reads holdUp's "this turn's line leaves the held
	// card payable" check with the held card's coloured symbols kept out
	// of the line's payment, as KeepManaSources and the auto-tapper pay
	// it, and the mana a rock in the line makes once it resolves
	// (hold_keeps_colours.go, #7061). Off, the arena's
	// `heuristic-holdspendscolours`, the line is walked assuming the
	// worst tap, and Sol Ring was held in hand beside Mortify and
	// discarded at cleanup. On in DefaultConfig; off in BaselineConfig.
	HoldKeepsColours bool
	// RockBeforeAnyHold extends HoldKeepsColours' rockBeforeHold past
	// the cleanup discard: a hold's pass in the turn's last main phase
	// casts first a late mana rock whose own mana keeps the held card
	// payable, whether or not the cleanup would discard it
	// (hold_keeps_colours.go, #7061; judged17's Talisman of Indulgence
	// beside a held Ulamog's Nullifier). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-rockwaitsforhold`.
	RockBeforeAnyHold bool
	// RampRockBeforeHold extends RockBeforeAnyHold to a rock with a ramp
	// premium, one the bot needs with its mana deficit open, under the
	// same checks (ramp_rock_hold.go, #8009): Fellwar Stone kept in hand
	// on two lands beside a held Swords to Plowshares. On in
	// DefaultConfig; off in BaselineConfig.
	RampRockBeforeHold bool
	// WaryOfOpenCounters plays around an opponent's open counter mana
	// with a key spell, the commander or a costly spell priced high: a
	// per-opponent estimate from its untapped blue sources, its hand and
	// the counters it has cast this game, and with the risk high another
	// cast first or a later turn (counter_wary.go, ADR 0246, #7978). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:WaryOfOpenCounters`.
	WaryOfOpenCounters bool
	// BaitPassesWaitTest skips a bait that is itself a key spell (the
	// commander, or a costly spell priced high) when ADR 0246's wait test
	// would hold it at the table's risk (counter_wary_bait.go, #8142).
	// Off (the baseline and the arena's
	// `heuristic-without:BaitPassesWaitTest`) any cheaper cast is bait,
	// and the commander was cast into 79% counter risk.
	BaitPassesWaitTest bool
	// RockTieColours breaks a tie between mana rocks of one price by the
	// colours each makes that the hand or commander asks for, scored as
	// landColorFit scores a land and scaled far below RampPerMana
	// (rock_tie_colours.go, #8048): Everflowing Chalice kicked once was
	// cast over an on-colour Talisman because it came first in move
	// order. On in DefaultConfig; off in BaselineConfig.
	RockTieColours bool
	// RockKeepsHoldColours makes RockBeforeAnyHold's check that the
	// rock keeps the hold read colours: the rock is paid, its mana
	// added, and every held card payable before must still be payable
	// through the plan's colour model (rock_hold_colours.go). The
	// count alone cast Azorius Signet beside a held Go for the Throat
	// on Swamp, Mountain and Tropical Island (data25's 52106 B). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-rockholdcount`.
	RockKeepsHoldColours bool
	// DiscardBySources prices a land the bot might discard (the cleanup
	// discard, a loot, a rummage) by its mana sources, tapped or not,
	// rather than its untapped mana (card_choices.go, #3615): tapped out
	// at the end of its turn, it discarded Swan Song to keep a 25th land.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nodiscardsources`.
	DiscardBySources bool
	// LandBeforeHold plays a land drop priced above the bar before a
	// pass in the turn's last main phase (land_hold.go, #6787): a hold
	// for the end step (a flash creature, a plan's held members) passed
	// the turn with the land in hand, and a land can't wait. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-holdland`.
	LandBeforeHold bool
	// The four switches of #7616 (main_phase_casts.go), each a cast the
	// bot's holds put off for nothing. On in DefaultConfig; off in
	// BaselineConfig.
	//
	// HoldOnLastingMana holds a card only on mana that outlasts the step:
	// the mana pool pays for nothing on an opponent's turn, and a hold's
	// pass that would empty it plays the land drop first.
	HoldOnLastingMana bool
	// RemovalPastCounter casts held removal while its pick's controller
	// can't pay for a counter ability it has on the battlefield.
	RemovalPastCounter bool
	// FreeCastFirst casts a permanent spell that costs no mana before an
	// activation or a pass, above LeftoverThreshold.
	FreeCastFirst bool
	// DelveIsLeftover gives a cast whose only cost besides mana is delve
	// the leftover window's bar (windows.go).
	DelveIsLeftover bool
	// FlashForSecondDraws casts a flash creature that pays out on an
	// opponent's second card in a turn before the opponents' draw steps,
	// when the board has each player draw an additional card there
	// (flash_second_draw.go, #7974). On in DefaultConfig; off in
	// BaselineConfig, as are the next two.
	FlashForSecondDraws bool
	// FreeHandCastFirst casts a spell that lets the bot cast another card
	// from its hand free before that card (free_hand_cast_first.go).
	FreeHandCastFirst bool
	// CommanderFreesHolds keeps no mana open for a spell that a commander
	// the bot controls or is casting makes free (free_with_commander.go).
	CommanderFreesHolds bool
	// FetchBeforeCasts cracks a fetch land whose land enters untapped
	// before a cast in the bot's own main phase (fetch_first.go, #6903),
	// so the next window counts its mana and offers what it unlocks. On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-castbeforefetch`.
	FetchBeforeCasts bool
	// LandBeforeX plays an untapped land drop priced above the bar before
	// a cast with X in the bot's own main phase, so X counts the land's
	// mana (land_hold.go, #6902). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-xbeforeland`.
	LandBeforeX bool
	// RampFirstEarly casts a mana rock or a ramp spell before a small
	// creature, or removal aimed only at small creatures, on the bot's
	// own turns 2 and 3 (ramp_first.go; the owner's decision of
	// 2026-12-21 on #6655 and #6625, ADR 0126 §2). A real threat is
	// still answered. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-norampfirst`.
	RampFirstEarly bool
	// RampFirstMinor widens RampFirstEarly to what is worth no more than
	// a small creature: a Vehicle the bot has no creature to crew, and
	// removal at a trinket (a Clue, a Food); and counts a permanent that
	// sacrifices itself for a land (Wayfarer's Bauble) as ramp
	// (ramp_first_minor.go, #6655). On in DefaultConfig; off in
	// BaselineConfig.
	RampFirstMinor bool
	// RampFirstRoundOne starts RampFirstEarly's rounds at the bot's own
	// turn 1, where a rock and a small creature are both on offer only
	// beside a turn-1 Sol Ring (ramp_first_round_one.go, #8049): Walking
	// Ballista for X=1 was cast over Mind Stone. On in DefaultConfig;
	// off in BaselineConfig.
	RampFirstRoundOne bool
	// LandfallPayoffFirst casts a permanent with a declared landfall row
	// before the turn's land drop, when it is on offer above the bar and
	// its mana does not crowd out the turn's biggest other cast, so the
	// land triggers it (landfall_first.go, #6765). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-landbeforepayoff`.
	LandfallPayoffFirst bool
	// LandfallPayoffBeforeRamp casts a permanent with a declared landfall
	// row before the bot's own spell that puts lands onto the battlefield
	// (Three Visits before Tatyova, Benthic Druid), when the turn's mana
	// still pays for that spell after it (landfall_first.go, #6765). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-oldpayofforder`.
	LandfallPayoffBeforeRamp bool
	// DrawForLandFirst casts a draw spell before the turn's single cast
	// when a land drop is left, no land is in hand and the mana pays for
	// both only with a land the draw finds (draw_for_land.go, #7654). Off
	// (the baseline) the higher-priced cast goes first: Bristly Bill,
	// Spine Sower, with Night's Whisper stranded beside one land.
	DrawForLandFirst bool
	// LandfallPayoffBySpend lets LandfallPayoffFirst cast the payoff
	// before the land drop whenever the turn still casts as much mana
	// value after it, by the land drop's spend search, in place of asking
	// that the mana left pay for the biggest other card the turn could
	// cast (landfall_first.go, #6765). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-oldpayofforder`.
	LandfallPayoffBySpend bool
	// LandfallPayoffBestCast lets LandfallPayoffFirst cast the payoff
	// before the land drop when it is the best-priced cast on offer and
	// the land makes no hand card payable that is not payable now, even
	// when the spend search prefers other cards (#7379): the bot casts
	// it this turn either way, and the land's mana joins what is left.
	// Zimone, Mystery Unraveler then manifests dread off the Island. On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-landbeforebestpayoff`.
	LandfallPayoffBestCast bool
	// LandfallPayoffMostSpend lets LandfallPayoffFirst cast, of the
	// payoffs that may go before the land drop, the one whose first cast
	// spends the most this turn, its own landfall mana counted, over the
	// highest-priced one (landfall_first.go, #7995): Nissa, Resurgent
	// Animist before Bristly Bill and Courser of Kruphix, so the Forest's
	// mana pays for the third. Off (BaselineConfig and
	// `heuristic-without:LandfallPayoffMostSpend`) the price decides.
	LandfallPayoffMostSpend bool
	// PowerUnlockPicks puts a trigger's +1/+1 counter on the bot's
	// creature it takes to the power the same trigger then checks
	// (Purpose.UnlocksAtPower, power_unlock.go, #7380): Fight Rigging's
	// counter on the 6/6, which turns the hidden card on, not on a 4/4.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-powerunlockflat`.
	PowerUnlockPicks bool
	// OpeningBottom prices the London mulligan's bottom pick (CR 103.5)
	// by the hand it keeps as a whole: the lands it wants, the colours
	// its spells need, and its ramp kept as a land drop
	// (opening_bottom.go). Off, each card keeps the discard's price, and
	// the bot put its mana rocks and land searches on the bottom. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-oldbottoms`.
	OpeningBottom bool
	// OpeningBottomSpells changes two of OpeningBottom's prices so a
	// keep after a mulligan holds spells (opening_bottom.go, #3615
	// mull1): a land past the wanted count keeps nothing beside fewer
	// than two spells, with no discount for bottomed lands once the
	// wanted ones are kept (seeds 155006 and 160005 kept five lands and
	// one spell in six cards, 155019 four and one in five); and a colour
	// the kept spells need that nothing kept makes costs the colour
	// cover, where before each covered colour earned it (160008 kept an
	// off-colour seven-drop over Talisman of Hierarchy). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-floodbottoms`.
	OpeningBottomSpells bool
	// OpeningRampCoversLand counts the ramp a keep of six or more holds
	// (a mana rock or land search its lands cast early) as the last of
	// its wanted lands, so a fourth land beside Sol Ring is a surplus
	// land, not a land drop (opening_bottom.go, #6768): seed 123048
	// bottoms a Mountain, not Swords to Plowshares. On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-rampnocover`.
	OpeningRampCoversLand bool
	// OpeningRampByMana prices kept ramp in the London mulligan's bottom
	// pick by the mana it makes each turn (opening_ramp_mana.go, #3615
	// bot28): Sol Ring keeps two land drops' price where a Talisman keeps
	// one, and the piece that makes the most keeps the full price. Off,
	// every rock kept the same floor, and seed 7561006 (simic-ramp)
	// bottomed Sol Ring to keep Talisman of Curiosity on a tie. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-rampflatfloor`.
	OpeningRampByMana bool
	// CrackOneShots charges nothing for a permanent whose only use is a
	// row that sacrifices it (Wayfarer's Bauble, a Clue) when that row
	// is made in a leftover window, where its mana would otherwise go
	// unused (one_shot.go, #6759). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-keeponeshots`.
	CrackOneShots bool
	// CashSpareDrawLands charges a surplus land's keep value, not a whole
	// land, for a land that sacrifices itself to draw a card (Silent
	// Clearing) once the bot's other sources cover RampWantCap and
	// everything it holds, in a leftover window and after every other
	// move; and plays such a land before one like it (cash_draw_land.go,
	// #6765). Off (the baseline) the land costs its board value and its
	// draw is never made.
	CashSpareDrawLands bool
	// PriceOneShotCasts does not charge the cast of a one-shot permanent
	// (Lotus Petal, Lion's Eye Diamond, Wayfarer's Bauble: every row
	// sacrifices it, no other row) the card it spends (one_shot_cast.go,
	// #6666): in hand it does nothing, and cast it keeps its use. Off, the
	// arena's `heuristic-nooneshotcasts`, Lotus Petal's cast is below a
	// pass. On in DefaultConfig; off in BaselineConfig.
	PriceOneShotCasts bool
	// ThreatWeightedAttacks prices an ordinary attack's damage by the
	// defender's part of the opponents' total threat (table_threat.go,
	// #3615): a point at the leader is worth up to 2 of the flat
	// DamageToOpponent, a point at a seat that threatens nobody as
	// little as a quarter (#8030), so free damage at the weakest board no longer
	// outbids pressure on the seat running away with the game. A kill
	// is not scaled. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-nothreatdamage`.
	ThreatWeightedAttacks bool
	// AttackStrikeOrder reads each blocker an attack could meet the way
	// combat damage is dealt, first strike, double strike and deathtouch
	// included (strike_order.go, #3615), where attackValue read power
	// against toughness as though both struck at once. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nostrikeorder`.
	AttackStrikeOrder bool
	// PriceResolutionMana prices an activation of a row of the bot's own
	// that declares the mana it adds on one numbered resolution this turn
	// (Purpose.ResolutionMana, #4980, resolution_mana.go): Soulbright
	// Seeker's third. In the bot's own main phase, an activation on a
	// reachable run to that resolution that nets mana its hand can spend
	// is worth SpellPerMana per mana the hand can spend after the run, in
	// place of the row's grant price. Off (the zero value, BaselineConfig) prices the row as
	// any other grant until end of turn. On in DefaultConfig; the arena's
	// `heuristic-noresolutionmana` turns it off.
	PriceResolutionMana bool
	// PriceSpareManaSources prices a spare mana rock sacrificed to pay a
	// cost at SpareManaSourceCost rather than its board value as a mana
	// source (#5085, spare_mana.go): a rock is spare when the bot's other
	// sources still make the mana its hand and commander want, and at
	// least SpareManaKeep. So Mind Stone's "{1}, {T}, Sacrifice: Draw a
	// card" is cashed in late, with mana to spare, and kept early. Off
	// (the zero value, BaselineConfig and the arena's
	// `heuristic-nosparemana`) charges the rock's whole board value (1.00
	// untapped), and a card (1.20) never cleared PassThreshold beside it.
	PriceSpareManaSources bool
	// IdleRockPastWaits lets a move that cannot be made in that window
	// stop vetoing the idle rock (idle_rock_waits.go, #6754): one that
	// waits for the end step (an instant, an activation with no
	// sorcery-speed clause) only keeps its mana, and one that is not made
	// this turn at all is ignored. Off, Syr Konrad's +0.20 mill or
	// Trostani's populate kept Arcane Signet in hand with the mana for
	// both open. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-rockvetoed`.
	IdleRockPastWaits bool
	// IdleRockFirstMain makes the turn's first main phase an idle-rock
	// window too (idle_rock_first_main.go, #6835), the rock leaving the
	// mana for every instant and flash card in hand. On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-lateidlerock`.
	IdleRockFirstMain bool
	// IdleRockKeepsPayable keeps mana from that rock only for the held
	// instants this turn's mana could pay for (idle_rock_payable.go,
	// #7632). Off (the baseline and the arena's
	// `heuristic-without:IdleRockKeepsPayable`) every instant in hand keeps
	// its cost, castable or not.
	IdleRockKeepsPayable bool
	// IdleRockSurvivesEntry keeps a mana creature that dies as it enters
	// (Llanowar Elves under an opponent's Elesh Norn, Grand Cenobite) from
	// being cast as an idle rock (idle_rock_doomed.go, #7632). Off (the
	// baseline and the arena's `heuristic-without:IdleRockSurvivesEntry`)
	// it is cast with idle mana.
	IdleRockSurvivesEntry bool
	// AnimateNeedsUntapped declines an ability that makes its own mana
	// source a creature until end of turn when the source is tapped or has
	// to tap to pay for it (animate_self_paid.go, #7632). Off (the baseline
	// and the arena's `heuristic-without:AnimateNeedsUntapped`) the row
	// keeps ActivateBase.
	AnimateNeedsUntapped bool
	// PriceSearchedLandDrop prices the land a land spell puts into the hand
	// (Cultivate's second, Sylvan Scrying's) as this turn's land drop when
	// the bot has no other (searched_land_drop.go, #7632). Off (the baseline and the
	// arena's `heuristic-without:PriceSearchedLandDrop`) it is a tutored
	// card and no more.
	PriceSearchedLandDrop bool
	// PlanSearchedLandMana counts, in the turn plan, the mana of the land a
	// declared land-only tutor (Sylvan Scrying) puts into the hand, when it
	// is this turn's land drop (searched_land_drop.go, #7632). Off (the
	// baseline and the arena's `heuristic-without:PlanSearchedLandMana`)
	// the tutor's cost is mana gone. It does nothing without
	// PriceSearchedLandDrop.
	PlanSearchedLandMana bool
	// PriceRevealedLands prices a "reveal the top N, lands to your hand"
	// spell (Mulch) at the lands it is expected to find, and the first as
	// this turn's land drop at the chance it finds one (revealed_lands.go,
	// #8056). Off (the baseline and the arena's
	// `heuristic-without:PriceRevealedLands`) it keeps its proxy price.
	PriceRevealedLands bool
	// IncarnationDiscardKill discards an incarnation in hand (Brawn) through
	// an outlet on the bot's board when the keyword it gives from the
	// graveyard makes this turn's attack lethal, and keeps it at nothing in
	// that discard (incarnation_discard.go, #8057). Off (the baseline and
	// the arena's `heuristic-without:IncarnationDiscardKill`) it is cast and
	// kept as any creature.
	IncarnationDiscardKill bool
	// SpareManaKeep is the least mana a turn the bot's other sources must
	// still make for a rock to be spare under PriceSpareManaSources.
	SpareManaKeep int
	// SpareManaSourceCost is what a spare rock costs when it is given up.
	SpareManaSourceCost float64
	// PriceXPumps reads a benefit until end of turn whose power or
	// toughness is the announced X (TargetPurpose.PumpPowerIsX and
	// PumpToughnessIsX, #4976, pump_x.go) at the move's X: Tyvar's Stand
	// at X=3 on an attacker is priced as the +3/+3 it gives, through
	// PriceTemporaryEffects. A cast whose X is also life paid (Hatred) is
	// charged that life. Off (the zero value, DefaultConfig and
	// BaselineConfig) prices such a pump as a benefit with no amount: its
	// keywords, and CombatGrant once the creature is in combat. In
	// #4976's arena the price did not win head-to-head and moved the
	// pumps from combat to the first main phase, so it ships off and the
	// arena's `heuristic-xpumps` turns it on (docs/bot-testing.md).
	PriceXPumps bool
	// OfferXLifeSteps asks the enumerator to announce a sweep whose X is
	// paid in life (Toxic Deluge) at each creature toughness on the board
	// as well as the largest X (xlife_offer.go, aiseat.XOfferer, #6711),
	// so the move price can pick the smallest X that does the job. Off
	// (the baseline and the arena's `heuristic-maxxlife`) only the
	// largest X is offered, as before.
	OfferXLifeSteps bool
	// PlanTurnMana turns on ADR 0136's turn plan: in its own main phase
	// with an empty stack, the bot picks the set of casts this turn's
	// mana buys the most with, and makes that set's first move. Off (the
	// zero value, BaselineConfig, and the arena's `heuristic-noplan`)
	// decides one move at a time. See plan.go.
	PlanTurnMana bool
	// PlanMaxCards is how many cards the plan considers: the ones whose
	// best single cast prices highest (ADR 0136 §1). Ten, so at most
	// 1,024 sets. Zero or less considers every card on offer.
	PlanMaxCards int
	// PlanLandDropsAsRamp orders a permanent that declares extra land
	// drops (purpose.extra_land_drops) with the plan's mana members,
	// ahead of its draws, so a land a draw finds can still be played
	// this turn (ADR 0136 §4, the amendment of 2026-10-08). Off (the
	// zero value) orders it with the rest, as PR 4 shipped.
	PlanLandDropsAsRamp bool
	// PlanFilterLands makes a filter land (Flooded Grove's "{G/U}, {T}:
	// Add {G}{G}, {G}{U}, or {U}{U}") a filter in the plan's mana model,
	// as ADR 0136 §2 describes one, its input paid with the colours it
	// names, instead of the plain {C} row that nets as much. Off (the
	// zero value) models the land as its {C} row, as PR 4 shipped.
	PlanFilterLands bool
	// PlanRestrictedMana counts a mana ability whose mana may be spent
	// only on some spells (Cavern of Souls' chosen type, Delighted
	// Halfling's legendary spells) toward the casts its restriction
	// admits, and never toward the rest, as auto-pay plans it (ADR 0136's
	// amendment of 2026-10-16, #3976). Off (the zero value) leaves such a
	// row out of the plan's mana model, as ADR 0136 §2 shipped.
	PlanRestrictedMana bool
	// PlanTriggerMana counts, on each source the plan's mana model reads,
	// the mana a tap would add through triggered mana abilities, as the
	// view's trigger_adds names it (#4770, ADR 0074's amendment of
	// 2026-10-30, owner decision 2): a Swamp under Crypt Ghast makes
	// {B}{B}, a Forest under Mirari's Wake {G}{G}. Off (the zero value,
	// DefaultConfig and BaselineConfig) counts only `produced`, which CR
	// 106.7 keeps the trigger's mana out of: in #4770's arena the count
	// did not win more games and its plan misses rose (Crypt Ghast's
	// extort spends mana the plan does not budget), so it ships off and
	// the arena's `heuristic-triggermana` turns it on (docs/bot-testing.md).
	PlanTriggerMana bool
	// PlanLandRefunds counts the lands a spell untaps as it resolves
	// ("untap up to three lands", Frantic Search's refunds_lands) as mana
	// back for the plan's members after it, limited by the lands that are
	// tapped by then and what they make, and pays such a spell with lands
	// rather than rocks where they can (plan_land_refunds.go, #6767). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nolandrefunds`.
	PlanLandRefunds bool
	// PlanOneShotRefunds lets the turn plan pay for such a spell with
	// one-shot mana (a Treasure) when nothing else pays for the set and
	// the lands sure to untap are at least its whole cost
	// (plan_oneshot_refunds.go, #7628). It needs PlanLandRefunds. On in
	// DefaultConfig; off in BaselineConfig.
	PlanOneShotRefunds bool
	// UntapForHand picks the lands an "untap up to N lands" untaps by the
	// colours the hand needs, and lets the turn plan count on that pick
	// (untap_for_hand.go, #7634). Off (the baseline) any N of the bot's
	// lands are as good, and the plan takes the worst N to come back.
	UntapForHand bool
	// SearchOrderByPick ranks a library search's candidates by the price
	// the bot gives one take of each, so a search the enumerator caps at
	// twelve picks offers the bot's twelve best (search_order.go, #8154).
	// Off (the baseline) the picks are the first twelve in library order.
	SearchOrderByPick bool
	// PlanRockTwoTurns weighs a mana source against the turn's chosen
	// line over two turns when this turn's mana pays for one or the
	// other, not both (ADR 0136's amendment of 2026-10-09, rocknow.go):
	// the source now and what next turn's mana then buys with it,
	// against the line now and what next turn's mana buys without it.
	// Off (the zero value) takes the line, as PR 4b shipped.
	PlanRockTwoTurns bool
	// PlanNextTurnDiscount is what next turn's casts are worth, per
	// point, against this turn's in that comparison.
	PlanNextTurnDiscount float64
	// PlanCommanderEngine is the share of its own price the commander
	// adds again in that comparison, wherever a line casts it
	// (rocknow.go, #6655). The commander is the engine the deck is built
	// around, so each turn earlier it lands is worth more than a body's
	// turn: the commander on curve beats a rock and a two-drop, and a
	// rock that puts it on the battlefield a turn early beats a
	// two-drop. Zero (BaselineConfig and the arena's
	// `heuristic-nocommanderengine`) prices it like any other card.
	PlanCommanderEngine float64
	// PlanCountedDrawsLast orders a turn-plan member whose draw is
	// counted over the bot's creatures after the creature members that
	// add to the count (plan_counted_draw.go, #6655): Armorcraft Judge
	// after the dorks Grumgully puts a counter on, Shamanic Revelation
	// after the creatures. It also counts a creature whose counted draw
	// reads its own +1/+1 counter. Off (BaselineConfig and the arena's
	// `heuristic-nocounteddrawslast`) orders the plan as before.
	PlanCountedDrawsLast bool
	// PlanCastPayoffsFirst orders a turn-plan permanent that pays
	// whenever the bot casts a spell before the members it pays on
	// (plan_cast_payoff.go, #7622): Guttersnipe before Faithless
	// Looting, Sunbird's Invocation before Karn and Jace. On in
	// DefaultConfig; off in BaselineConfig.
	PlanCastPayoffsFirst bool
	// RockFundsActivation casts a mana rock before an activation when
	// the mana pays for both in that order only
	// (rock_funds_activation.go, #7622): Arcane Signet off Sol Ring, then
	// Ransom Note off a Mountain and the Signet. On in DefaultConfig;
	// off in BaselineConfig.
	RockFundsActivation bool
	// RockFundsPastUnpayableInstants lets RockFundsActivation's held
	// instant rule count only the instant and flash cards the mana left
	// after the activation alone could pay for (#8066): Beast Within at
	// {2}{G} no longer keeps Talisman of Dominance back from Skullclamp's
	// equip {1} off two mana. On in DefaultConfig; off in BaselineConfig.
	RockFundsPastUnpayableInstants bool
	// PlanEnterPayoffsFirst orders, in the turn plan, a permanent with a
	// declared creature-enter payoff (Impact Tremors, Purphoros) before
	// the creatures and creature tokens it pays on (plan_enter_payoff.go,
	// #7589: Goblin Rabblemaster went before Impact Tremors). On in
	// DefaultConfig; off in BaselineConfig
	// (`heuristic-without:PlanEnterPayoffsFirst`).
	PlanEnterPayoffsFirst bool
	// IdleLateRocks casts a mana source with no open deficit in the
	// turn's last main-phase window when nothing else on offer is priced
	// above LeftoverThreshold, so its mana is not left unused (ADR 0126
	// §2's amendment of 2026-10-09, rocknow.go). Off (the zero value)
	// leaves it at its §2 price, below the bar.
	IdleLateRocks bool
	// PlanWeighTaxes weighs an opponent's optional mana tax (Rhystic
	// Study's "pay {1}?", Smothering Tithe's "pay {2}?") against the
	// turn plan's next member when paying would leave that member
	// unpayable this turn, and declines when the member is worth more
	// than what the tax prevents (ADR 0136's amendment of 2026-10-09,
	// tax.go). Off (the zero value) pays every tax it can, as before.
	PlanWeighTaxes bool
	// TaxManaPerCard is the most mana the bot pays per card an
	// opponent's tax would otherwise draw them (#6713, tax.go): Mystic
	// Remora's {4} is declined, Rhystic Study's {1} paid. Read only
	// when the tax's source declares draws and no tokens. Zero (the
	// zero value) pays as before; the arena's `heuristic-nocardtax`.
	TaxManaPerCard float64
	// ReadPromptLife prices a "pay {1} and 3 life" pay_unless, whose
	// life half rides only its question (Ripples of Undeath), as a
	// life payment: declined below the Phyrexian life floor (#6713).
	// Off in BaselineConfig and the arena's `heuristic-nocardtax`.
	ReadPromptLife bool
	// PlanHoldInstants holds the turn plan's instant-speed members for
	// the end step before the bot's turn, unless a later member needs
	// their mana or they draw with mana left after them (ADR 0136 §5,
	// owner answer 6, #2668, holdinstants.go). A held member keeps its
	// mana reserved in the plan; when every member left is held the bot
	// passes, and ADR 0126 §5 casts it in that end step. It also lets a
	// land swap that nets lands (Harrow) be a plan member. Off (the zero
	// value) casts instants like sorceries, as PR 4 shipped.
	PlanHoldInstants bool
	// PlanPhyrexianLife lets the turn plan take a Phyrexian card's
	// all-life cast in place of its mana one (plan_phyrexian.go, #7495):
	// the plan searches again with it, and keeps the set when the spell
	// the saved mana casts is worth more than the life. Only while the
	// life leaves the seat at or above phyrexianLifeFloor. Off (the
	// baseline and `heuristic-without:PlanPhyrexianLife`) a cast that
	// pays life is never a plan member, and mana pays whenever it can.
	PlanPhyrexianLife bool

	// FuelFloor is what a LAND in a graveyard or in exile is worth to
	// its owner (#1013, fuel.go). The bottom of the scale: a land card
	// in a graveyard does nothing at all without a Crucible, which is
	// why it is the first thing an escape eats. Small and positive,
	// not zero — a floor of zero would make it free rather than
	// cheapest, and free is what "eat it before anything else" already
	// means.
	FuelFloor float64
	// FuelIdle is what any OTHER card in a graveyard or exile is worth
	// when the seat cannot cast it from there. Above FuelFloor, and
	// that gap is the whole of "eat the lands, not the spells": it
	// stands for the graveyard synergies the policy cannot see —
	// delve, a flashback granted later, a Snapcaster target — which
	// want a spell far more often than they want a land.
	FuelIdle float64
	// FuelRecast discounts a graveyard or exile card the seat CAN
	// still cast — escape, flashback, a granted impulse — against the
	// same card in hand. Below one, and that gap is the whole
	// behaviour: an escaping Uro eats the lands rather than the
	// Snapcaster target, and it eats a second Uro last of all. It is a
	// real card and it is not a card in hand: it needs its own cost,
	// its own window, and it can be exiled out from under the plan.
	FuelRecast float64
	// PriceHandFlashback credits a cast from hand with what its
	// graveyard cast keeps when the card has flashback (#6639,
	// hand_flashback.go): the card leaves the hand, not the game.
	// Off charged the whole hand card, so Strike It Rich on turn 1 was
	// priced below passing. Off is the arena's
	// `heuristic-nohandflashback`.
	PriceHandFlashback bool
	// PriceHandRecastDiscard is PriceHandFlashback for jump-start and
	// retrace (#6639): a cast from hand is credited FuelRecast of what
	// the spell does, not of the card, because the graveyard cast
	// discards another card. Off is the arena's
	// `heuristic-nohandrecast`.
	PriceHandRecastDiscard bool
	// ExileReadsDredge prices a graveyard's dredge cards (CardView.Dredge,
	// #6900) when the bot exiles that graveyard: a Bojuka Bog drop
	// (land_text.go) and the graveyard a hate effect targets
	// (graveyardHateValue). Off read reanimation targets alone, so a
	// Stinkweed Imp in an opposing graveyard was worth nothing to the
	// Bog. Off is the arena's `heuristic-nobogdredge`.
	ExileReadsDredge bool
	// LifePayoff is the value proxy for one point of life a move's
	// cost charges — the life-cost twin of SpellPerMana, and there
	// for the same reason. No oracle text reaches a policy, so what
	// an ability DOES is unreadable and the only evidence of how
	// much it does is what it asks for. An ability that charges
	// seven life is presumed to buy about seven life's worth.
	//
	// Above Weights.Life on purpose, and that gap is the whole
	// behaviour: while the bot is comfortable, paying life is a
	// small profit, and as the total falls the quadratic danger
	// term in LifeCostValue overwhelms a linear payoff and the same
	// ability stops being worth it. Griselbrand at 40 draws seven;
	// Griselbrand at 12 does not.
	LifePayoff float64
	// LifeFloor is the life total a move's cost may never take the
	// bot below. One: the seat may spend itself to 1 if the
	// arithmetic really says so, and may never spend itself to 0,
	// because 0 is not a bad position — it is the end of the game
	// (CR 704.5a) and no payoff on the wire can be worth it.
	LifeFloor int
	// ManaFloat prices a bare mana-ability activation. Negative:
	// casts auto-tap, so floating mana is waste.
	ManaFloat float64

	// SpecialActionValue prices a CR 116.2 special action —
	// foretelling a card, suspending one. Positive and modest: both
	// keywords trade this turn's mana for a cheaper or free cast
	// later, which is real value a seat should take when it has
	// nothing better to do with the mana, and never a reason to skip
	// casting the spell outright (a cast is priced by what it does,
	// and is usually worth more). It is the one price that makes
	// Lotus Bloom and Ancestral Vision playable at all: a card with
	// no mana cost can never be cast from hand (CR 118.6), so
	// suspending it is the only move it will ever have.
	SpecialActionValue float64

	// RemovalConfidence discounts the assumption that a spell which
	// may legally target an opponent's permanent is removal. It is
	// not always true (an unrestricted "target creature gets +3/+3"
	// may target theirs), and this is the number that says so.
	RemovalConfidence float64
	// LeaderBoost multiplies a payoff aimed at the table's biggest
	// threat.
	LeaderBoost float64
	// DamageToPlayer prices a target pointed at an opponent.
	DamageToPlayer float64
	// SelfTargetPenalty prices a target pointed at the bot itself.
	SelfTargetPenalty float64
	// OwnPermanentTarget prices a target pointed at the bot's own
	// permanent — presumed a pump or a protection.
	OwnPermanentTarget float64
	// CounterValue prices countering a spell on the stack.
	CounterValue float64
	// ScryKeep is the indifference point for scry: a card the bot
	// values below this is worth bottoming.
	ScryKeep float64

	// PriceRiders prices the riders a purpose declares beside its main
	// effect (#4978, riders.go): scry, learn, discover, amass and the
	// Ring tempting the bot, at the weights below. Off (the zero value,
	// BaselineConfig, and the arena's `heuristic-noriders`) prices them
	// at nothing, as before: Preordain is Opt's draw and no more.
	PriceRiders bool
	// PricePopulateProliferate prices a declared populate and proliferate
	// rider (#7041, populate_proliferate.go): the best creature token the
	// bot controls, and the counters the engine's suggested proliferate
	// adds. A modal activated row whose own purpose prices nothing adds
	// its best bullet's riders to ActivateBase (Cayth, Famed Mechanist).
	// Needs PriceRiders. On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-nopopulate`.
	PricePopulateProliferate bool
	// PopulateMakesNewToken prices a populate by the token it makes
	// (populate_new_token.go, #7150): without the original's counters,
	// nothing for a legendary one, summoning-sick before the bot's attack.
	// It names that token when asked, prices a row that only populates
	// below passing with none worth copying, and charges the counter such a
	// row removes to pay. Off (the baseline) the copy is the best token as
	// it stands and the first one listed is named.
	PopulateMakesNewToken bool
	// ScryWeight is one card scried, in cards in hand (Weights.Hand),
	// up to ScryCap cards: a look that fixes the next draws.
	ScryWeight float64
	ScryCap    int
	// LearnWeight is one learn, in cards in hand: the rummage it may
	// make, or a Lesson from outside the game.
	LearnWeight float64
	// DiscoverPerMana is what each point of a discover's N adds to the
	// card it finds (one Weights.Hand): the spell it casts for free.
	DiscoverPerMana float64
	// RingTempt is one tempting by the Ring while the bot controls a
	// creature to bear it; half of it with none, for the Ring's level.
	RingTempt float64

	// DredgePlaySoon is what a dredged card is worth on top of its
	// cardValue when the bot could play it this turn or next (#2390,
	// dredge.go). A dredge trades an unknown card for a known one, and
	// a known card the bot can play at once is the trade at its best.
	DredgePlaySoon float64
	// DredgeLibraryFloor is the fewest cards a dredge may leave in the
	// bot's library. A dredge that would mill it below this is
	// declined whatever it returns: mill N with a few cards left puts
	// the CR 704.5b decking loss on a timer. A "Mill N cards" cost is
	// held to the same floor under PriceMillCost (#3870), and an
	// "Exile the top N cards of your library" cost under
	// PriceLibraryExileCost (#3966).
	DredgeLibraryFloor int

	// DevourCommander is what eating the bot's own commander costs on
	// top of its board value (#2419, devour.go): a commander is the
	// win condition and a recurring cast, never fodder.
	DevourCommander float64
	// DevourPermanent is the flat premium on eating a nontoken
	// creature, over and above its stats: a card on the board is an
	// ability the stat line does not show, where a token is just a body.
	DevourPermanent float64

	// DamageToOpponent prices one point of damage the bot DEALS.
	DamageToOpponent float64
	// DesperateDamage replaces DamageValue once a hit would put the
	// bot at or below BlockChumpLife: this is what buys chump blocks.
	DesperateDamage float64
	// BlockLifeCurve prices a desperate block's saved damage at no less
	// than its worth on the life curve at the total the combat leaves
	// (desperateSaved, #6570), so a chump keeps the most life it can
	// rather than the cheapest point. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noblockcurve`.
	BlockLifeCurve bool
	// FocusBonus is the extra value of attacking the seat the
	// aggression rotation has settled on, so the bot applies
	// sustained pressure instead of poking whoever is momentarily
	// cheapest.
	FocusBonus float64
	// FocusByDamage sizes FocusBonus by the attacker's damage: the whole
	// bonus from FocusFullPower up, a share of it below
	// (attack_focus.go, #6608). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-flatfocus`.
	FocusByDamage bool
	// FocusFullPower is the damage that earns the whole FocusBonus.
	FocusFullPower float64
	// FocusNeedsValue adds FocusBonus only to an attack whose own value
	// is positive (#2675), so pressure on the focus seat never sends a
	// creature that deals no damage, or one the defender blocks at a
	// profit, into combat. It also stops an attacker with no power from
	// counting as a blocker the defender has to spend, since nothing
	// needs to block it. Off (the zero value) adds the bonus to every
	// attack on the focus seat, and a 0/1 token attacks at +1.00.
	FocusNeedsValue bool
	// RaceNeedsPower keeps an attacker with no combat power out of the
	// two-turn race and attrition plans (raceSwing, race_power.go,
	// #7064), as FocusNeedsValue does for the focus bonus: Birds of
	// Paradise sorted first as an evasive attacker that deals nothing.
	// An attacker the attack itself rewards (an attack trigger, exert)
	// or a swing with an attack-trigger team pump keeps it. On in
	// DefaultConfig; off in BaselineConfig.
	RaceNeedsPower bool
	// GangAwareAttacks prices an attack against every way the defender
	// can block it, not only the best single block (#2690): any group of
	// its free blockers that kills the attacker (gangJoin, #1548). A
	// commander attacker that dies also costs CommanderTax, the next
	// cast's surcharge. And tapping a creature that could attack, in the
	// bot's own first main phase, costs the attack it gives up priced by
	// attackValue, the same number the attack would be declared at,
	// rather than Weights.Power per point. Off (the zero value) checks
	// single blocks only and prices a given-up attack by power.
	GangAwareAttacks bool
	// PriceOutnumberLoss keeps the best single-block loss price for a
	// late attacker that a blocker kills without dying (#4316), even
	// when earlier declarations outnumber blockers. The exact lethal
	// push still overrides that price. Off restores the free-damage price.
	PriceOutnumberLoss bool
	// AttackOutnumberTrades extends PriceOutnumberLoss to a blocker that
	// kills the attacker and dies, when the trade costs the bot more than
	// the blocker costs its controller, and takes off a blocker's loss,
	// in the single-attacker and the wide-swing prices, what its own
	// death pays its controller back (deathPayback: Wurmcoil Engine's
	// Wurms) (attack_outnumber_trade.go, #7851). Off (the baseline and
	// `heuristic-without:AttackOutnumberTrades`) only a free kill exposes
	// an outnumbering attacker, and a blocker is lost at its body.
	AttackOutnumberTrades bool
	// RaceEndsSoonest changes which swing the two-turn race and the
	// attrition horizon send among the ones that qualify (#2400). Off
	// (the zero value) sends the smallest: the shortest prefix of the
	// race's attack order that qualifies. On tries every prefix and
	// sends the one that ends the game soonest — the fewest turns to
	// the kill the model sees, then the most damage the defender
	// cannot avoid (the least of what it takes blocking to survive and
	// what gets past its free blocks), then the smallest.
	RaceEndsSoonest bool
	// RaceRefusesFreeKills turns down a two-turn race or attrition
	// swing that does not kill now and sends a new attacker into a block
	// that kills it for free (givesFreeKill, #6569): the
	// attacker deals nothing and is lost, and the ordinary attack price
	// decides instead. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-racefreekills`.
	RaceRefusesFreeKills bool
	// RaceSparesFreeKills ranks the swings Config.RaceEndsSoonest
	// chooses between by the attackers each hands the defender as free
	// kills, after the turns to the kill and before the damage now
	// (swingKey, #6597): the race stops adding attackers once it
	// qualifies, rather than sending small creatures into blockers that
	// kill them and live. On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-racespendsfree`.
	RaceSparesFreeKills bool
	// RaceSpendsSpareReserve makes a committed race, when no crack-back
	// could kill the bot with nothing at home, prefer of the swings that
	// end the game as soon the one whose next-turn kill survives the loss
	// of any one attacker, and count two blockers for a menace attacker
	// (race_spare_reserve.go, #7413: Rendmaw and Bolg kept home beside a
	// goaded Bird at a seat on 3, crack-back 6 against 33). Off, the
	// fewest free kills and then the smaller swing decide, and one
	// blocker stops a menace attacker. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-raceholdsreserve`.
	RaceSpendsSpareReserve bool
	// RaceDefenderTrades has the race's and the attrition search's model
	// of the defender (blockToSurvive) trade a cheaper spare blocker for
	// a commander of the bot's it kills alone, as decideBlock does
	// (race_trade.go, #7544: Tower Winder, 1/1 deathtouch, for Olivia).
	// Another attacker's trade is RaceDefenderTradesSpares's. Off, it only
	// blocks to live, chumps to survive and joins a block to kill. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-racenotrades`.
	RaceDefenderTrades bool
	// RaceDefenderTradesSpares has that model trade a cheaper spare blocker
	// for any other attacker too, where decideBlock would
	// (race_trade_spare.go, #7544: a 2/2 token for Captivating Crew). Off,
	// only the commander is traded for. On in DefaultConfig; off in
	// BaselineConfig.
	RaceDefenderTradesSpares bool
	// AttritionPricesCommander refuses an attrition exchange that loses
	// the bot's commander to blockers worth less than it with its tax
	// (race_trade.go, #7544); commander for commander (#2474) stands.
	// Off, a commander that is cast again costs an exchange nothing. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-attritionfreecommander`.
	AttritionPricesCommander bool
	// RaceFindsGangKill has the race's and the attrition search's model
	// of the defender (blockToSurvive) look for a gang that kills the
	// attacker worth the most, its commander tax included, before it
	// spends its blockers elsewhere (race_gang.go, #7545: Tarmogoyf and a
	// 1/1 Human on Satya). Off, blockers go first where they live, and a
	// gang only joins a block already made. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-racegangblind`.
	RaceFindsGangKill bool
	// RaceFirstStrikeGang lets RaceFindsGangKill's gang be first strikers
	// that destroy the attacker together before it deals damage, none of
	// which lives through blocking it alone (race_first_strike_gang.go,
	// #3615 bot62: Knight of the White Orchid and Thalia, Heretic Cathar
	// on Annoyed Altisaur). Off (the baseline and the arena's
	// `heuristic-without:RaceFirstStrikeGang`) every gang has a blocker that
	// survives alone.
	RaceFirstStrikeGang bool
	// HoldTeamPumps keeps a team pump that grants no haste or evasion
	// for after blockers are declared (pump_timing.go, #6598): before
	// attackers it is worth only the kill it makes, in the declare
	// attackers step nothing while a block is still possible, and in the
	// declare blockers step what it changes in the blocks on the table.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-pumpsearly`.
	HoldTeamPumps bool
	// HoldInstantPumps keeps a cast of an instant that pumps one of the
	// bot's own creatures until end of turn, granting no haste, evasion or
	// protection, for after blockers are declared (instant_pump_timing.go,
	// #7698), as HoldTeamPumps holds a team pump. On in DefaultConfig; off
	// in BaselineConfig and `heuristic-without:HoldInstantPumps`.
	HoldInstantPumps bool
	// AttackOpenSeats sends an attacker that has a legal seat with
	// nothing able to block it only at such a seat, unless the whole
	// swing kills the other seat this turn, and points an attack a
	// requirement owes at the seat it does most against
	// (attack_open_seat.go, #6609). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-attackblocked`.
	AttackOpenSeats bool
	// OwedJoinsKill sends an attacker a requirement forces into combat
	// (Goblin Rabblemaster's Goblins) at a seat the bot has already
	// declared a killing swing at, before the seat its ordinary price
	// prefers (attack_open_seat.go's killUnderway, #7176). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-owedelsewhere`.
	OwedJoinsKill bool
	// AttackKeepsBlockers charges an attacker without vigilance what it
	// is worth on defence until the bot's next untap (crack_back.go,
	// #6608): the crack-back's cost on the life curve with it tapped
	// less the cost with it home, plus CrackBackDeath where its absence
	// makes the crack-back lethal. An attacker the defender's block
	// kills is lost at its board value. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noblockersathome`.
	AttackKeepsBlockers bool
	// AttackKeepsCastMana charges an attack with an untapped mana
	// creature without vigilance the casts its mana pays for this turn
	// (attack_cast_mana.go, #7191): what the bot's hand casts with the
	// mana it can make now (and a land drop still to come) less what it
	// casts with the attackers' mana gone. Llanowar Elves swung for 1
	// and the Chromatic Lantern in hand lost its third mana. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-dorksattack`.
	AttackKeepsCastMana bool
	// AttackKeepsSavers keeps home an untapped creature without
	// vigilance whose {T} activation saves a creature (protection,
	// hexproof, shroud or indestructible on a target, or a declared
	// protect or survive answer), unless an all-in swing kills a seat
	// that it no longer kills with that creature home
	// (attack_keeps_savers.go, #7538). Mother of Runes swung for 1 and
	// her protection was gone for the turn cycle. On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-saversattack`.
	AttackKeepsSavers bool
	// PriceStunRows prices the pick of an ability that taps its target and
	// puts stun counters on it by the untaps it misses, not as removal for
	// good (stun_rows.go, #7620). On in DefaultConfig; off in
	// BaselineConfig.
	PriceStunRows bool
	// LifeLossDrawsAfterCombat prices "draw a card for each opponent who
	// lost life this turn" by those opponents, and holds that
	// planeswalker's activation for the second main phase when the bot's
	// attack will add to them (after_combat_rows.go, #7620). On in
	// DefaultConfig; off in BaselineConfig.
	LifeLossDrawsAfterCombat bool
	// SpendDoomedLoyalty gives a minus ability back the share of its
	// loyalty cost that the opponents' next swing would take with the game
	// (doomed_loyalty.go, #7620). On in DefaultConfig; off in
	// BaselineConfig.
	SpendDoomedLoyalty bool
	// AttackReadsMenace prices an attacker with menace as unblocked where
	// fewer than two of the defender's untapped creatures could block it
	// (attack_menace.go, #7630). A 3/3 with menace stayed home from a seat
	// whose only creature was an 8/8. An attack at a planeswalker is not
	// changed.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:AttackReadsMenace`, where the best single blocker
	// is taken to stop it.
	AttackReadsMenace bool
	// AttackKeepsHomeJobs charges an attacker without vigilance for the
	// planeswalker it keeps alive, the poison it stops and the {T}
	// ability the bot would use before it untaps, when one of them is worth more
	// than the life AttackKeepsBlockers charges it (attack_home_jobs.go,
	// #7644). Needs AttackKeepsBlockers. On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:AttackKeepsHomeJobs`.
	AttackKeepsHomeJobs bool
	// PriceFaceUpTapper prices "{T}: Turn target face-down attacking
	// creature you control face up." (Kaust) as a free turn-up made after
	// blocks, adds it to a face-down creature's attack that connects, and
	// charges its source for it when the source attacks instead
	// (face_up_tapper.go, #7644). The charge needs AttackKeepsHomeJobs. On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:PriceFaceUpTapper`.
	PriceFaceUpTapper bool
	// AttackPlaneswalkers prices an attack at an opponent's planeswalker
	// by the share of its loyalty the attacker removes, as burn at a
	// planeswalker is priced, less the controller's best block
	// (attack_walker.go, #6633). Off (the zero value) skips every
	// attack at a planeswalker. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nowalkerattacks`.
	AttackPlaneswalkers bool
	// AttackWalkerGangs prices attackers at one opposing planeswalker
	// together against the blockers its controller has to spare: the
	// defender blocks the hardest hitters, and the power left over that
	// reaches the loyalty kills it, so an attacker that completes such a
	// kill, or starts one other offered attackers can finish, is priced
	// at its share, and such a gang goes before an attrition plan
	// (attack_walker_gang.go, #7332: two attackers at Elspeth, Storm
	// Slayer on 3 behind one Atraxa). Needs AttackPlaneswalkers. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-walkersolo`.
	AttackWalkerGangs bool
	// AttackPricesHitTriggers adds, to an attack at a player that
	// connects (no blocker can profit from it), what the attacker's own
	// "deals combat damage to a player" triggers are worth: a row that
	// declares fires combat_damage_to_player at one firing's value, and
	// a Ninja's other triggered rows (ninjutsu.go's hitTriggers) at a
	// card each (attack_hit_triggers.go, #7351). Off (the zero value)
	// prices the attack by its damage alone, so an attack at a
	// planeswalker beat Yuriko's reveal and drain on an open seat. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-hitblind`.
	AttackPricesHitTriggers bool
	// AttackWide sends a swing of several attackers at a seat with fewer
	// blockers when no one attacker is worth sending alone, priced by
	// what connects after the defender's best blocks, less the blocks'
	// kills and the defence the swing takes away (attack_wide.go,
	// #6640). Off (the zero value, the baseline and the arena's
	// `heuristic-nowide`) prices attackers one at a time only.
	AttackWide bool
	// WideFindsGangKill lets AttackWide's model of the defender block an
	// attacker it leaves unblocked with a gang of the blockers still free
	// that kills it, as RaceFindsGangKill's does (attack_wide_gang.go):
	// two first-strike Golems that kill Yuma, Proud Protector for nothing.
	// On in DefaultConfig; off (the baseline and
	// `heuristic-without:WideFindsGangKill`) one blocker answers one
	// attacker.
	WideFindsGangKill bool
	// AttackOpenFree sends the best attack at a seat with nothing that
	// can block it whenever its whole price, what the attacker is worth
	// at home included, is above zero, though it is under
	// PassThreshold (attack_open_free.go, #6795): free damage is not
	// passed. An attacker with a {T} ability is left out. Off (the
	// baseline and the arena's `heuristic-noopenfree`) such an attack
	// needs PassThreshold like any other.
	AttackOpenFree bool
	// AttackBounceOff prices an attack that bounces off a blocker (one
	// survives it without killing the attacker, and none kills it alone
	// or in a double block) by the attack triggers it sets off, and a
	// vigilant one with no downside (no attack cost, punisher or forced
	// sacrifice) at a small positive value; the best such attack above
	// zero is sent when no attack clears PassThreshold
	// (attack_bounce_off.go, #6795, the owner's decision of
	// 2026-12-21). Off (the baseline and the arena's
	// `heuristic-nobounceoff`) AttackFreeBlocks prices it at nothing.
	AttackBounceOff bool
	// AttackCountedTokens adds to AttackBounceOff's attack triggers the
	// creature tokens a row counts off its source as it fires
	// (Purpose.TokensCounted on a self_attacks row, #7381): Jacked
	// Rabbit's 1/1 Rabbits, one per point of its power, make its attack
	// at a seat whose blockers can't kill it worth sending. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-attacktokensflat`.
	AttackCountedTokens bool
	// AttackCopyKill sends a creature whose attack trigger makes a token
	// copy (Satya, Aetherflux Genius) when the copy's entry deals its power
	// to any target and that kills an opponent (Pyrogoyf's 6 at a seat on
	// 3): attack_copy_kill.go, #7381. Off in BaselineConfig.
	AttackCopyKill bool
	// PriceEntryPowerDamage prices the target of the bot's own "whenever a
	// creature you control enters, it deals damage equal to its power to
	// any target" (Pyrogoyf, Terror of the Peaks, Warstorm Surge) by that
	// damage, not as removal of whatever it is aimed at:
	// entry_power_damage.go, #7381. Off in BaselineConfig.
	PriceEntryPowerDamage bool
	// AttackForCrown prices an attack at the opponent holding the
	// monarch or the initiative that is expected to connect (no
	// blocker can take it, or the attackers outnumber the blockers) by
	// the crown its combat damage takes, CrownCards cards for each, once
	// per combat (crown_attack.go, #7225; CR 725.2, CR 726.3a). Off
	// (the baseline and the arena's `heuristic-crownblind`) a seat's
	// crown is not read.
	AttackForCrown bool
	// CrownCards is what a crown changing hands is worth, in cards
	// (Weights.Hand each): the draw (or venture) the holder loses and
	// the one the taker gains (#7225).
	CrownCards float64
	// PriceSaddleAttacks prices a saddle of the bot's own Mount in its
	// precombat main phase or beginning of combat by one firing of the
	// Mount's "saddled_attacks" rows, when the Mount's attack with that
	// payoff is worth sending, in place of ActivateBase (saddle_attack.go,
	// #6851): Autarch Mammoth's Saddle 5 for a 3/3 Elephant. Off (the
	// baseline and the arena's `heuristic-nosaddleattacks`) a saddle keeps
	// the flat activation price.
	PriceSaddleAttacks bool
	// AttackFreeBlocks prices the damage a blocker that survives the
	// block saves the defender at what the attack would have earned, so
	// an attack a blocker stops for free is worth nothing
	// (attack_blocks.go, #6609). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nofreeblocks`.
	AttackFreeBlocks bool
	// AttackDeathTriggers takes what the bot's death_payoff rows pay for
	// an attacker's death (cards drawn, drains, and an edict at each
	// opponent's cheapest creatures), times its death-trigger doublers,
	// off what the defender gains by killing it (attack_blocks.go,
	// #6609). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nodeathattacks`.
	AttackDeathTriggers bool
	// AttackTokenTrades prices a token the defender blocks with, and
	// loses, at TokenLossShare of its body, as BlockTradesByCard prices
	// the bot's own (attack_blocks.go, #6609). On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-notokentrades`.
	AttackTokenTrades bool
	// AttritionOpenSeats has the attrition plan try the seats where
	// nothing can block its attackers first, the focus first among them
	// (attack_open_seat.go, #6609). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-attritionfocus`.
	AttritionOpenSeats bool
	// PressRunawayLeader (#6985, attack_runaway.go): with two or more
	// opponents, one whose board power is at least RunawayLeaderPower
	// and at least max(2×, +8) the next opponent's, with an attacker that
	// would survive any one of its blockers, is pressed: that attacker's
	// attack there is priced even while another seat is open, the
	// attrition plan goes nowhere else, and of two races that end as
	// soon the one at it is sent. Off (the zero value) chooses seats as
	// before.
	PressRunawayLeader bool
	// RunawayLeaderPower is the least board power a runaway leader has.
	RunawayLeaderPower int
	// AttackTowardKill adds NextKillBonus, shared by the gap each
	// attacker closes, to an attack nothing at its seat can block when
	// the attacks on offer bring that seat within what the bot can deal
	// it on its next turn, by life, poison or one commander's damage
	// (attack_next_kill.go, #6609). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nonextkill`.
	AttackTowardKill bool
	// NextKillBonus is what setting up next turn's kill is worth.
	NextKillBonus float64
	// RaceBestSeat weighs every seat's two-turn race and sends the one
	// that ends soonest by swingKey, the focus first on a tie, in place
	// of the first seat in focus order that races (race.go, #6609).
	// Needs RaceEndsSoonest. On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-racefocusfirst`.
	RaceBestSeat bool
	// CrackBackDeath is what a lethal crack-back costs over its life.
	CrackBackDeath float64
	// CrackBackAttackPumps reads each opponent's attack-trigger team
	// pumps (a triggered row that fires as its source attacks and
	// declares a TeamPump: Goreclaw, Terror of Qal Sisma) into the
	// crack-back AttackKeepsBlockers prices (crack_back.go, #6608). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noattackpumps`.
	CrackBackAttackPumps bool
	// CrackBackTrample lets a blocker the bot keeps home soak up what it
	// absorbs of a trampler in that crack-back, in place of counting the
	// trampler through in full unless one blocker holds all of it
	// (crackThrough, #6608). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-crackbacktrample`.
	CrackBackTrample bool
	// CrackBackFocus weighs each opponent in that crack-back by the
	// chance it swings at the bot, raised when the bot is the lowest
	// living seat and when the bot is attacking that opponent this
	// combat, in place of 1/len(opps) (crack_focus.go, #8135). On in
	// DefaultConfig; off in BaselineConfig.
	CrackBackFocus bool
	// CrackBackReadsGoad reads goad into that crack-back (goad_crack.go,
	// #7170): a creature of the bot's that owes an attack this combat
	// (MustAttack) is not a blocker at home, and an opponent's creature
	// the bot goaded, whose controller has another player to attack, does
	// not attack the bot. On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-blindgoad`.
	CrackBackReadsGoad bool
	// CrackBackTeamGrowth reads each opponent's attackers in the
	// crack-back as big as its own activated team rows (TeamCounters,
	// TeamPump) can make them on its next turn, with the mana and the
	// sacrifices it can pay (crack_back_growth.go, #7546): Olivia, Opulent
	// Outlaw's Treasure counters, Purphoros's {2}{R}. On in DefaultConfig;
	// off in BaselineConfig.
	CrackBackTeamGrowth bool
	// CrackBackCombatCounters reads those attackers with the +1/+1
	// counters their controller's own beginning-of-combat rows (Fires
	// your_combat) put on them first, through the counter doublers beside
	// them (crack_back_combat.go, #7692): Ouroboroid, Hakbal of the
	// Surging Soul. On in DefaultConfig; off in BaselineConfig.
	CrackBackCombatCounters bool
	// BorrowedCreaturesAttack reads a creature the bot controls until end
	// of turn as neither a blocker at home nor an attacker next turn, and
	// sends it when the planner leaves it out (home_worth.go, #7640). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:BorrowedCreaturesAttack`.
	BorrowedCreaturesAttack bool
	// DoomedKeepsNothing charges an attacker nothing for leaving home,
	// and holds no reserve, when the last opponent's next swing kills the
	// bot through every blocker it could have (home_worth.go, #7640). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:DoomedKeepsNothing`.
	DoomedKeepsNothing bool
	// ReserveReadsGoad holds no reserve when the bot goaded every creature
	// that could otherwise attack it (home_worth.go, #7640). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:ReserveReadsGoad`.
	ReserveReadsGoad bool
	// SwingAtLethalBurn swings at an opponent whose token makers and
	// creature-enter damage kill the bot next turn, when the swing kills
	// that opponent or makes it block with the creatures the tokens are
	// counted by (attack_enter_burn.go, #7640). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:SwingAtLethalBurn`.
	SwingAtLethalBurn bool
	// GoadSkipsGoaded prices a goad at a creature the bot has already
	// goaded at nothing: the second goad ends when the first does and
	// adds no attack (goad_regoad.go, #7253, #3615 judged25). Laurine
	// paid {2} and a sacrifice to goad Nelly Borca again. Off (the
	// baseline and the arena's `heuristic-regoad`) the pick keeps its
	// body price.
	GoadSkipsGoaded bool
	// BlockTradesByCard prices a block by what its cards are worth
	// (block_value.go, #6611): the attacker it kills at the larger of
	// its body and its board value, a nontoken blocker lost the same
	// way, a token blocker at TokenLossShare of its body, and a blocker
	// whose death triggers a drawn card less. On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-blockbodies`.
	BlockTradesByCard bool
	// TokenLossShare is the share of its body a creature token costs
	// when it dies in a block under BlockTradesByCard.
	TokenLossShare float64
	// FreeTrampleOverflow lets a trampler's overflow past a free block
	// through in the race's free answer (#2400, CR 702.19b): a
	// commander chumping a Wurm still lets the Wurm's power less the
	// commander's toughness through. Off (the zero value) holds a
	// trampler a free block stops in full.
	FreeTrampleOverflow bool
	// FreeCommanderNeedsTax counts the defender's commander as a free
	// blocker only while its controller's mana sources can pay to cast
	// it again: its mana value plus {2} for each earlier cast from the
	// command zone (#2400, CR 903.8). Off (the zero value) counts a
	// commander as free whatever the tax.
	FreeCommanderNeedsTax bool
	// RecastChumpForNext counts a commander that dies blocking under
	// the race's blockToSurvive answer as back to block next turn and
	// out of the crack-back unless it has haste, as the free answer
	// already does (#2400, CR 903.9a). Off (the zero value) counts it
	// dead for both.
	RecastChumpForNext bool
	// HorizonRecastsCommander lets the attrition horizon trade my
	// commander (#2474, CR 903.9a, 903.8) when it finds no line
	// without: a second pass, with a budget of its own, in which one
	// of mine that dies in an exchange is not counted lost while my
	// mana sources pay its tax, and is back on the next board,
	// summoning sick. The line may then spend a turn waiting for it,
	// when the crack-back on that turn is less than my life. Off (the
	// zero value) has no second pass, so it counts dead for good.
	HorizonRecastsCommander bool
	// HorizonRecastsSameTurn has the attrition horizon cast that
	// commander again in the same turn's second main phase (#3080),
	// when the mana sources of mine still untapped at the attack pay
	// its tax (every source of mine, on a later turn the line plays
	// forward). It is then ready to attack on my next turn, as in a
	// real game, and the line does not wait a turn for it. Off (the
	// zero value) has it back summoning sick on the next board.
	HorizonRecastsSameTurn bool
	// HorizonPlaysFreeAnswer is which answer the attrition horizon
	// plays forward where blockToSurvive's model only guessed at the
	// defender's blocks (#2474): the free answer, when the defender
	// survives it. Off (the zero value) plays the guess, which counts
	// every attacker of mine dead and nothing of theirs, so no such
	// exchange is ever acceptable.
	HorizonPlaysFreeAnswer bool
	// BlockSetSurvives checks the defender's blocks as a whole set
	// against lethal damage (#3066, blockset.go): life, poison and 21
	// from one commander. When finishing the declaration now would
	// kill the bot, a block is chosen only among those after which some
	// way of spending its free creatures survives, by the usual score,
	// whenever one exists. Off (the zero value) scores each block on
	// its own, so a set of good blocks can let lethal damage through.
	BlockSetSurvives bool
	// BlockPairKills prices a one-creature block that does not kill the
	// attacker as the first half of the best double block that does
	// (block_pair.go, #6701). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-nopairblocks`.
	BlockPairKills bool
	// BlockGangPairKills extends BlockPairKills to an attacker something
	// already blocks: a one-creature addition that does not complete the
	// kill is priced as the first of two offered additions that do, less
	// what the two add to the block's losses (block_pair.go, #7729:
	// Vizier of the Anointed and Blistercoil Weird beside Yargle on a
	// 6/6). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:BlockGangPairKills`.
	BlockGangPairKills bool
	// CounterDamageDoublers reads a DamageBonus whose sources are
	// creatures with a +1/+1 counter (PlusOneCounterSources, Uncivil
	// Unrest): such an attacker's damage is changed in the attack's
	// lethal count and in what it deals the bot's blockers and the bot
	// (damage_bonus.go, block_own_amps.go, #7729). Off, every reader
	// skips such a bonus, as no reader sees its source. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:CounterDamageDoublers`.
	CounterDamageDoublers bool
	// OwnTurnLifeDoublers reads a DamageBonus on the life opponents lose
	// during its controller's turn (OpponentsLifeOnOwnTurn, Bloodletter
	// of Aclazotz, #7841): in that player's turn its attackers' damage to
	// a player, their pings and the kill search's burn count it, and
	// damage to a permanent never does (life_amps.go). Off, every reader
	// skips such a bonus, as before it was declared. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:OwnTurnLifeDoublers`.
	OwnTurnLifeDoublers bool
	// BlockDeathPunish charges a block that kills the attacker for the
	// attacking player's death triggers: its edicts (Grave Pact) and
	// drains, doubled by Teysa Karlov (block_punish.go, #6701). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noblockpunish`.
	BlockDeathPunish bool
	// BlockDeathGrowth charges a block for the +1/+1 counters its
	// deaths put on an opposing team through a declared death_payoff
	// row (Cordial Vampire; block_growth.go, #6899). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noblockgrowth`.
	BlockDeathGrowth bool
	// BlockLifeGainDrains counts, before a block calls a combat
	// survivable, the life the attacking seats' declared "whenever you
	// gain life, each opponent loses N" rows (Marauding Blight-Priest)
	// take from the bot as their lifelink attackers deal damage
	// (block_drains.go, #6791). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noblockdrains`.
	BlockLifeGainDrains bool
	// BlockTargetDrains adds, to BlockLifeGainDrains' count, the
	// attacking seat's "target opponent loses that much life" rows
	// (Vito, Sanguine Bond) when the bot is that seat's only live
	// opponent or the drain would kill it (block_drains.go, #6791). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noblocktargetdrains`.
	BlockTargetDrains bool
	// BlockTradeCosts prices what a block costs beyond the bodies at a
	// total that does not need it (block_trade.go, #6797): a token
	// attacker killed at TokenLossShare, an attacker's own dies row, a
	// creature card traded above BlockCardTradeLife, and a blocker a
	// pump would kill. On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-noblockcosts`.
	BlockTradeCosts bool
	// BlockCardTradeLife is the life total above which a creature card
	// lost in a block costs BlockCardTradeCost more under
	// BlockTradeCosts.
	BlockCardTradeLife int
	// BlockCardTradeCost is that extra cost, per card.
	BlockCardTradeCost float64
	// BlockTrickShare is the share of a blocker's value a block risks
	// when the blocker lives by one point of toughness or less against
	// an attacking player with mana open and a card in hand.
	BlockTrickShare float64
	// BlockDeathCredits takes off a blocker's loss what the bot's own
	// death payoffs pay for its death, and doubles its own dies row by
	// Teysa (block_credits.go, #6796). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noblockcredits`.
	BlockDeathCredits bool
	// BlockCommanderDamage prices the damage a block saves from an
	// attacking commander on its commander-damage track too
	// (block_credits.go, #6796). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noblockcredits`.
	BlockCommanderDamage bool
	// CrackBackCommanderDamage counts an opposing commander whose next
	// unblocked hit takes the bot's commander damage from it to the
	// lethal setting as a lethal crack-back: in crackBackThreat (the
	// needed-at-home price), the two-turn race and the attrition
	// exchanges (cmdr_crack.go, #7055). On in DefaultConfig; off in
	// BaselineConfig.
	CrackBackCommanderDamage bool
	// CrackBackAnswered counts an opponent whose swing kills the bot once
	// an activated ability on its own board takes one blocker away as an
	// opponent who could kill it: in the needed-at-home price, and in the
	// race and the attrition exchanges when the swing is what opens it
	// (crack_answered.go, #6791). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:CrackBackAnswered`.
	CrackBackAnswered bool
	// BlockNextAttack prices the damage a block of spare creature tokens
	// saves at the desperate rate when the life this combat leaves is no
	// more than the power attacking the bot (block_next_attack.go,
	// #6791). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nonextattack`.
	BlockNextAttack bool
	// BlockHalvingHits counts the half of the bot's life an attacker's
	// "deals combat damage to a player, that player loses half their
	// life" row takes (Purpose.HalvesLife: Shredder, Shadow Master) in
	// what the combat leaves, and in what a block that stops that
	// attacker saves (block_halving.go, #6791). On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-nohalvinghits`.
	BlockHalvingHits bool
	// TapKeepsBlockers charges an activation that taps the bot's
	// creatures what the crack-back costs with them tapped, as an
	// attacker is charged (tap_keep.go, #6791), and a creature tapped in
	// the beginning of combat on the bot's turn its attack. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-notapkeep`.
	TapKeepsBlockers bool
	// TapKeepCountsTokens leaves the creature tokens an activation makes
	// at home beside the blockers TapKeepsBlockers takes away
	// (tap_keep_tokens.go, #7935): Krenko, Mob Boss tapped for three
	// Goblins at 7 life was priced −25 as a lost blocker, though it left
	// three blockers for the one it tapped. Off (BaselineConfig and the
	// arena's `heuristic-without:TapKeepCountsTokens`) a token maker's
	// tap is charged as any other.
	TapKeepCountsTokens bool
	// TapUntapsOnOthersTurns charges no lost block for tapping, or
	// attacking with, a creature the view stamps untaps_on_others_turns
	// (Endbringer) on the bot's own turn or after an opponent's blocks
	// (untap_others.go, #8010). Off (the baseline and
	// `heuristic-without:TapUntapsOnOthersTurns`) Endbringer's ping was
	// charged about -20 as a lost blocker and never used.
	TapUntapsOnOthersTurns bool
	// IdleRestrictRows prices a row whose whole purpose is "target
	// creature can't attack or block this turn" below passing once this
	// turn's blockers are declared (idle_restrict.go, #8010). Off (the
	// baseline and `heuristic-without:IdleRestrictRows`) Endbringer's row
	// was priced as removal at the bot's own end step.
	IdleRestrictRows bool
	// StationStopsWhenFull drops station's payoff on a permanent whose
	// charge counters already reach its highest station number
	// (station_full.go, #7819): Exploration Broodship at 11 charge
	// counters, past its 8+, tapped Evercoat Ursine for nothing. Off (the
	// baseline and the arena's `heuristic-without:StationStopsWhenFull`)
	// every station keeps stationPowerPayoff per point of power.
	StationStopsWhenFull bool
	// GrantCombatSaves prices a protection, indestructible or toughness
	// grant on the bot's creature by the lethal combat damage it saves,
	// and a block by the grant the bot holds (combat_grant.go, #6637).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nocombatgrants`.
	GrantCombatSaves bool
	// BlockSavesWalkers prices the damage a block stops on an attacker
	// aimed at the bot's own planeswalker by the share of the walker it
	// keeps, not by life (block_walker.go, #6899). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-noblockpick`.
	BlockSavesWalkers bool
	// BlockPairLeadsBest breaks a tie between the two halves of one
	// double block by each blocker's own single block on that attacker
	// (#6899): the blocker that does better alone is declared first, so
	// a pair left half-built is the better half. On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-noblockpick`.
	BlockPairLeadsBest bool
	// BlockKillSaves caps what killing an attacker in a block is worth
	// at what saving it costs its controller, when that player controls
	// a row that makes it indestructible (or protects it) for no mana
	// and no tap: Selfless Spirit's sacrifice (block_saves.go, #6701).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noblocksaves`.
	BlockKillSaves bool
	// BlockHeldFog prices a block at no life saved when the damage the
	// declaration lets through is lethal and the bot holds a shield that
	// declares `prevent` (Riot Control, Holy Day) it can cast now, which
	// shieldSave then casts; a block that would end the lethal is not
	// taken (block_fog.go, #3615 blocks1). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-chumpunderfog`.
	BlockHeldFog bool
	// BlockReadsPlayerShields reads GameView.PlayerShields in a block: a
	// shield already up that prevents all (combat) damage to the bot
	// this turn leaves no life to block for, unless damage can't be
	// prevented (block_player_shield.go, #7728: Selfless Squire chumping
	// Titania under its own shield). Off (the baseline and
	// `heuristic-without:BlockReadsPlayerShields`) the damage counts.
	BlockReadsPlayerShields bool
	// HeldFogReadsCantCast leaves a held Fog stamped `cant_cast` out of
	// BlockHeldFog's test (block_fog.go, #3615 judged25): under an
	// opponent's "your opponents can't cast spells during your turn"
	// (Dragonlord Dromoka, Grand Abolisher) the Fog never comes, so the
	// bot blocked nothing and took 33 at 26 life. Off (the baseline and
	// the arena's `heuristic-fogignorescantcast`) the stamp is not read.
	HeldFogReadsCantCast bool
	// HeldFogPaysColors counts a held Fog for BlockHeldFog only when the
	// bot's open mana pays its cost colour by colour (block_fog.go, #3615
	// data66): with one untapped Clifftop Retreat and Fog ({G}) in hand,
	// the bot declared no block at 6 life facing 8 in the air and died,
	// where Faerie Mastermind's chump left it on 3. Off (the baseline and
	// the arena's `heuristic-without:HeldFogPaysColors`) only the mana
	// value is compared with the open mana.
	HeldFogPaysColors bool
	// SplitHalfCasts reads a cast of a split card's front half as that
	// half's name, types and cost, not both halves joined (split_half.go,
	// #7879): Commit // Memory's Commit was priced as a ten-mana spell and
	// costs four. A fused cast stays both halves. On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-without:SplitHalfCasts`.
	SplitHalfCasts bool
	// FaceCastReadsPurpose prices a cast of a card's other face by that
	// face's own declared purpose (CardFaceView.Purpose), where the face
	// had none (#8034, face_purpose.go): Earth, Heaven // Earth's aftermath
	// half, is the sweep it declares. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:FaceCastReadsPurpose`.
	FaceCastReadsPurpose bool
	// BlockDoubleStrike counts a double striker's two hits in the damage
	// a block reads as coming at the bot and as saved (block_double_strike.go,
	// #3615 blocks1). On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-blockonehit`.
	BlockDoubleStrike bool
	// BlockFirstStrikeTramples reads a first-strike blocker on a trampler
	// it can't kill first as absorbing its toughness, not the trampler's
	// whole power, in what a block saves (block_first_strike_trample.go,
	// #3615 bot62): on 26 facing 24, Thalia (2/1) chumped Rampaging
	// Baloths, read as holding 7, and held 1. Off (the baseline and the
	// arena's `heuristic-without:BlockFirstStrikeTramples`) the attacker's
	// optimistic credit stands.
	BlockFirstStrikeTramples bool
	// BlockToxicPoison prices the poison counters a block keeps off the
	// bot (toxic, and infect's damage, which takes no life) on the
	// poison track, from the bot's counters plus the other attackers'
	// (block_poison.go, #7142). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-blockignorespoison`.
	BlockToxicPoison bool
	// BlockForCrown credits a block that stops an attacker at the bot
	// while it holds the monarch or the initiative with the crown it
	// keeps, CrownCards cards for each, when every other attacker that
	// would connect can still be stopped by a blocker of its own
	// (crown_block.go, #7226; CR 725.2, CR 726.3a). Off (the baseline and
	// the arena's `heuristic-crownunguarded`) a block is priced without it.
	BlockForCrown bool
	// BlockSpareKill adds a blocker to a gang that kills its attacker
	// with under two toughness to spare when the attacker's controller
	// has mana open and a card in hand (block_poison.go, #7142). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-blockexactkills`.
	BlockSpareKill bool
	// BlockSpendsCheapest has the attacker's damage kill the blockers
	// that cost the bot most (blockerLoss, the price a block is charged)
	// and charges a chump the damage its creatures would stop elsewhere
	// and live (block_spend.go, #7140). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-blockspendsany`.
	BlockSpendsCheapest bool
	// BlockFreeSurvivors spares a free block (a lone blocker that lives,
	// nothing of the bot's lost, life or commander damage saved) the
	// trick risk unless the attacker has prowess (block_free.go, #7235). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-blocktrickanyway`.
	BlockFreeSurvivors bool
	// BlockSpendsSaves prices a lost blocker by what the bot cannot keep
	// of it: its own free sacrifice row (Sakura-Tribe Elder), or an
	// instant in hand that saves it in a block that kills the attacker
	// (block_salvage.go, #7235). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:BlockSpendsSaves+BlockStopsHits`.
	BlockSpendsSaves bool
	// BlockStopsHits counts the attacker's combat damage triggers a block
	// stops, unless the block is a chump (block_salvage.go, #7235). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:BlockSpendsSaves+BlockStopsHits`.
	BlockStopsHits bool
	// BlockOwnDamageBonus has a block read the bot's own damage bonuses
	// (Purpose.DamageBonus) on its blockers' damage, and its halving
	// (DamageBonus.HalvesTaken, Gisela) on the damage the attackers at
	// it deal (block_own_amps.go, #7141). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-blockownamps`.
	BlockOwnDamageBonus bool
	// BlockFreeGangKills credits each step of a gang block with the
	// attacker's kill when every blocker in it dies for free under the
	// bot's own death payoffs and the free blockers on offer complete
	// the kill (block_free_gang.go, #7141). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-blockfreegang`.
	BlockFreeGangKills bool
	// BlockEarthbendReturns charges a blocker the bot owns that an
	// earthbend's return names (DelayedTriggerView.Returns) its body less
	// one land's landfall, not its worth as a card, and prices a landfall
	// row's TargetCounters (Bristly Bill) as counters (block_earthbend.go,
	// #7724). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:BlockEarthbendReturns`.
	BlockEarthbendReturns bool
	// BlockSourceGrowth reads a death_payoff row's SourceCounters (Elenda,
	// the Dusk Rose: a +1/+1 counter on herself for each other creature
	// that dies): a block is charged the counters its deaths put on an
	// opposing such source (block_growth.go), and one firing of the bot's
	// own is priced by its counters (deathRowValue), #7141. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nosourcegrowth`.
	BlockSourceGrowth bool
	// BlockSelfSaves extends BlockKillSaves to the attacker's own free
	// save (#7477): a `survive` row on the attacker with no mana, no tap
	// and at most a sacrifice of another permanent its controller has
	// (Yahenni's "Sacrifice another creature: indestructible") caps the
	// kill at the cheapest sacrifice (block_saves.go). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-blockignoresselfsave`.
	BlockSelfSaves bool
	// BlockEarlyGrowth prices a block against an attacker with the +1/+1
	// counters that the deaths in the first-strike damage step put on it
	// before regular damage (#7477, block_early_growth.go): Yahenni,
	// Undying Partisan grows when the Saproling chumping a first striker
	// dies. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:BlockEarlyGrowth`.
	BlockEarlyGrowth bool
	// LethalBonus is the value of a line that would finish a seat
	// outright — an alpha strike the defender cannot absorb, or a
	// spell pointed at a player already inside FinishLife.
	LethalBonus float64
	// FinishLife is the life total at or below which the bot treats
	// "point something at that player" as a kill attempt.
	FinishLife int

	// LandsWanted is how many mana sources the bot wants before it
	// stops valuing lands highly (for mulligans, scry and discard).
	LandsWanted int
	// KeepMinLands / KeepMaxLands bound a keepable opening hand.
	KeepMinLands int
	KeepMaxLands int
	// KeepNeedsCast checks a hand at the KeepMinLands floor for a spell
	// it can cast soon (#2693, mulligan.go): one whose mana value is at
	// most the lands in hand plus KeepCastReach, with its coloured pips
	// covered by those lands. A hand without one is mulliganed when the
	// mulligan is free (the first one), and kept as before when
	// it would cost a card. Off (the zero value) counts lands only, and
	// a two-land hand of five-drops is kept.
	KeepNeedsCast bool
	// KeepCastReach is how far past the lands in hand a spell may cost
	// and still count as castable soon: the land drops the hand is
	// relying on drawing.
	KeepCastReach int
	// KeepFloodNeedsCast checks a hand at the KeepMaxLands ceiling for a
	// spell its lands cast by turn four (#7480, mulligan.go). A hand
	// without one (five Forests, a five-drop and a seven-drop) is
	// mulliganed when the mulligan is free, and kept as before when it
	// would cost a card. Off keeps it on its land count. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-keepflood`.
	KeepFloodNeedsCast bool
	// KeepNeedsColour mulligans a hand in the land range whose lands
	// cannot pay the coloured pips of any spell in it (#6653,
	// mulligan.go), when the mulligan leads to six cards or more, free
	// or not. Off, such a hand was mulliganed only when the mulligan
	// was free and the hand sat at the land floor (KeepNeedsCast).
	// Off is the arena's `heuristic-keepscrewed`.
	KeepNeedsColour bool
	// KeepCountsManaLands counts, for the land floor and the colour and
	// cast checks, only the lands that make mana by themselves (#6702,
	// mulligan.go's makesManaAlone): Cabal Coffers and a filter land do
	// not. Off counts every land, as before.
	KeepCountsManaLands bool
	// KeepCountsFilterLands counts, under KeepCountsManaLands, a filter
	// land ("{1}, {T}: Add {G}{W}", mana in, more mana out) as a land
	// that makes mana once the hand holds a land that makes mana alone
	// to pay it (filter_lands.go, #7344): Plains, Forest and
	// Sungrass Prairie are three lands' mana, not two. Off counts only
	// the lands that make mana alone, as #6702 did; the arena's
	// `heuristic-filterlandsnone`.
	KeepCountsFilterLands bool
	// MulliganNoLandTo mulligans a hand with no land that makes mana
	// while the hand the mulligan leads to holds at least this many
	// cards, past MaxMulligans and the stop at six (#6702): a seven
	// with no land casts nothing, and any five is better. 0 keeps such
	// a hand by those stops, as before.
	MulliganNoLandTo int
	// MulliganOneLandTo mulligans a hand with exactly one land that
	// makes mana while the hand the mulligan leads to holds at least
	// this many cards, past MaxMulligans (the free mulligan counts
	// toward it) and the stop at six (#6702): a six-card keep with one land casts one-drops and waits
	// on the draws, and a five is better (round 11's wide-table losses,
	// judged-d9da91c1-6-s2 and judged-db20d5e1-6-s2). 0 keeps it by the
	// stop at six, as before; off is the arena's `heuristic-keeponeland`.
	MulliganOneLandTo int
	// KeepTwoLandsNeedRamp ships, on a free mulligan, a hand at the
	// KeepMinLands floor with no ramp its lands can cast (a rock, a
	// dork or a land search; mulligan.go's hasRamp), whatever else it
	// can cast (#6702's third bullet). Off is the default: see
	// docs/bot-testing.md for the measurement.
	KeepTwoLandsNeedRamp bool
	// KeepCountsFastMana counts, once a mulligan costs a card, a one-land
	// hand's Sol Ring (a rock of mana value one or less that nets two)
	// as its second land when the hand also holds a second mana source
	// those two cast by turn two (mulligan_fast_mana.go, #3615 bot28):
	// seeds 7557000, 7560000 and 7556009 shipped Forest, Sol Ring and
	// Arcane Signet and kept six or five cards. The free mulligan is
	// unchanged. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-shipfastmana`.
	KeepCountsFastMana bool
	// MaxMulligans caps how far the bot will dig. London mulligans
	// cost a card each; three is already a losing hand.
	MaxMulligans int

	// BlockChumpLife is the life total at or below which the bot
	// will chump-block to survive, throwing away creatures it would
	// otherwise keep.
	BlockChumpLife int
	// ScaleLifeToStart reads BlockChumpLife, BlockCardTradeLife,
	// Weights.DangerLife (and with it the life curve) and the floors
	// pegged to it as shares of the table's starting life over
	// StartingLife (start_life.go, #7192): a 20-life duel chumps at 4
	// and feels danger under 5, a 40-life Commander table keeps 8 and
	// 10. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-fixedlife`.
	ScaleLifeToStart bool
	// AttackReserve is how many untapped creatures the bot keeps
	// home as blockers when an opponent's board threatens it, and
	// ReserveLife is the life total below which it starts doing so.
	// Above ReserveLife the bot swings freely: at 40 life the
	// crack-back is not what kills you, and a Commander bot that
	// never commits never wins.
	AttackReserve int
	ReserveLife   int
	// ScaleReserveLife reads ReserveLife as a share of the table's
	// starting life under ScaleLifeToStart (start_life.go, #7192): a
	// 20-life duel keeps a body home under 13, not from its first turn.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-fixedreserve`.
	ScaleReserveLife bool

	// AttackTaxPenalty is what one point of CR 508.1h attack tax costs
	// an attack's value (ADR 0080, #1063) — Propaganda's {2} is worth
	// 2 × this. ADR 0221 prices a CR 509.1d block tax (Archangel of
	// Tithes) with the same weight: one mana is one mana. It is a MANA price rather than a life or card price,
	// so it is tuned against DamageToOpponent: at the default, {2}
	// cancels roughly a 6-power swing, which is the right shape for
	// "a 1/1 into Ghostly Prison is not worth the turn's mana, a Wurm
	// usually is".
	//
	// Deliberately a flat generic count rather than a colour-aware
	// price: what else the mana could have bought is the fuel pricer's
	// question, not a combat term's, and LethalBonus dwarfs this
	// anyway so a lethal swing still happens at any price the seat can
	// pay.
	AttackTaxPenalty float64

	// Concede enables the concede heuristic. On by default and
	// deliberately conservative — see concede.go.
	Concede bool
	// ConcedeLife and ConcedeTurns are the trigger: at or below
	// ConcedeLife, with no board and no hand, for ConcedeTurns
	// consecutive turns.
	ConcedeLife  int
	ConcedeTurns int

	// Lookahead plays the LookaheadWidth best main-phase casts by
	// today's price one turn cycle forward in the heuristic's own board
	// model (the crack-back and the bot's next swing) and re-ranks those
	// the forecast models against today's best cast (lookahead.go,
	// #6642). Off in DefaultConfig; on in the arena's
	// `heuristic-lookahead`.
	Lookahead bool
	// LookaheadWidth is how many candidates are played forward.
	LookaheadWidth int
	// LookaheadWeight scales the forecast's difference.
	LookaheadWeight float64
	// LookaheadNextTurn discounts the bot's next swing for what the
	// opponents do before it.
	LookaheadNextTurn float64
	// LookaheadSurvival adds, across every kind of cast, CrackBackDeath
	// for each lethal crack-back a modelled cast stops (lookahead.go).
	LookaheadSurvival bool
	// LookaheadMaxCards skips the lookahead on a bigger battlefield,
	// the deterministic time budget (0: no cap).
	LookaheadMaxCards int
	// LookaheadChannels has the forecast read the mana, cards and drain
	// channels of the next turn cycle as well as board combat, so ramp,
	// draw and drain casts are compared with bodies and removal instead
	// of being left out (lookahead.go, #6642). Off reads combat only,
	// round 11's like-for-like version.
	LookaheadChannels bool
	// FuelReadsAltCosts prices a card in hand that a cost would spend
	// (a pitch, a discard) at the best of its own purpose and each
	// alternative cost's declared purpose: Cyclonic Rift by its overload
	// (fuel.go, #7204). Off (the baseline and the arena's
	// `heuristic-fuelprintedonly`) it is priced by its own purpose alone.
	FuelReadsAltCosts bool
	// OpponentTopWorst charges an ordered placement on top of an
	// opponent's library (Portent) for the card it leaves on top, a tenth
	// of what that card is worth to its owner (opp_library_top.go, #3615
	// judged38): every order tied at zero and "leave the order alone"
	// left Flaming Tyrannosaurus on top over a Mountain. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-opptopflat`.
	OpponentTopWorst bool
	// KeepOrderedTop answers a "may shuffle" that follows an order the bot
	// has just set on a library's top (Portent, Ponder) by the card it left
	// there: kept when that beats a random card of the library, shuffled
	// away when it is worse (ordered_top_shuffle.go, #7410). Off, the offer
	// is always taken and the order is lost. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:KeepOrderedTop`.
	KeepOrderedTop bool
	// PriceLookAtTop prices a look_at_top prompt ("look at the top N
	// cards of your library, then put them back in any order": Ponder,
	// Index, Sensei's Divining Top, Spy Network) by the card each answer
	// leaves on top, a tenth of its drawValue (look_at_top.go, #3615
	// data52): no branch read the kind, so "leave the order alone" always
	// won. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-lookattopflat`.
	PriceLookAtTop bool
	// CounterPickReadsSummary reads #7098's undeclared +1/+1 counter pick
	// from a trigger summary that names the counter without "put"
	// (Heliod, Sun-Crowned's "— a +1/+1 counter on target creature or
	// enchantment"), so the pick is priced by what the counter adds and
	// a non-creature permanent gains nothing (counter_picks.go, #3615
	// judged31). Off (the baseline and the arena's
	// `heuristic-countersummaryblind`) only the "put" wording is read, and
	// Heliod's counter went on Heliod while it was not a creature.
	CounterPickReadsSummary bool
	// CounterPickReadsEachOf reads #7098's undeclared +1/+1 counter pick
	// in its "each of up to N" form too: Rishkar, Peema Renegade's,
	// Weftblade Enhancer's and Miles Morales' "put a +1/+1 counter on
	// each of up to two target creatures" (counter_picks.go, #7431). Off
	// (the baseline and the arena's `heuristic-countereachblind`) that
	// wording is not read, and the pick is priced as removal: a counter
	// goes on an opponent's biggest creature.
	CounterPickReadsEachOf bool
	// PriceBecomeCopyPicks prices a pick among the bot's own permanents
	// whose source becomes a copy of the pick (Sunfrill Imitator's "becomes
	// a copy of another target Dinosaur you control") as
	// PriceTokenCopyPicks prices a token copy: by the picked body without
	// its counters, nothing for a legendary one (copy_pick.go, #7315, #3615
	// judged31). Off (the baseline and the arena's
	// `heuristic-becomecopyflat`) every candidate keeps the flat
	// OwnPermanentTarget, and the Imitator copied Ripjaw Raptor over a 7/7.
	PriceBecomeCopyPicks bool
	// PriceBecomeCopyRows prices an activated row of the bot's own whose
	// source becomes a copy of its pick until end of turn (Mirage Mirror,
	// Mirror of the Forebears) by the body it becomes for the combat left
	// this turn, never at a legend the bot controls and never twice in one
	// window (become_copy_row.go, #8087). Off (BaselineConfig and the
	// arena's `heuristic-without:PriceBecomeCopyRows`) its pick is priced
	// as an undeclared pick: an opponent's permanent as removed.
	PriceBecomeCopyRows bool
	// CopyPickReadsSetSize prices a token copy that has the total size of
	// the creatures on offer (Benthic Anomaly) at that size, whichever one
	// it copies (copy_set_size.go, #7621). Off (the baseline) each
	// candidate is priced at its own size, so the biggest original wins
	// whatever its copy would keep.
	CopyPickReadsSetSize bool
	// ChosenCopyIsNewToken prices the token an own_permanents pick copies
	// (Benthic Anomaly, a populate) as a new one: without the original's
	// counters or the keywords its attachments give it, summoning-sick on
	// the bot's own turn unless it has haste, and by the legend rule when
	// the bot already controls that legend (chosen_copy_token.go, #7621).
	// Off (the baseline) it is as fit to attack as the original, and a
	// second copy of a legend is worth its whole body.
	ChosenCopyIsNewToken bool
	// CopyPickSeesEnterTrigger adds to a token copy's price what its
	// original did as it entered, read from the game log: a team pump by
	// the attack it adds now, a declared purpose by that, anything else as
	// two cards (copy_enter_trigger.go, #7621). Off (the baseline) a copy
	// is priced by its body and rows alone.
	CopyPickSeesEnterTrigger bool
	// PriceManaValueAnimate prices the pick of the bot's own ability that
	// makes a noncreature artifact a creature with power and toughness
	// equal to its mana value (Karn, the Great Creator's +1) by what that
	// does: an opponent's artifact of mana value 0 dies as a 0/0 and keeps
	// the removal price; any other opponent's pick is a body handed to them,
	// priced below no pick (mv_animate.go, judged32). Off (the baseline and
	// the arena's `heuristic-mvanimateflat`) it is priced as removal.
	PriceManaValueAnimate bool
	// FaceDownKeepsFlip adds a small premium to a face-down cast whose
	// offer lists something of an opponent's for the card's turned-face-up
	// trigger to target (AlternativeCostView.TurnedUpTargets), since the
	// face-up cast gives that trigger up (face_down_flip.go, #7585,
	// judged50: Ainok Survivalist face up for {1}{G} with three lands
	// open). Off (the baseline and `heuristic-without:FaceDownKeepsFlip`)
	// the two casts price alike and the cheaper, listed first, wins.
	FaceDownKeepsFlip bool
	// PriceTurnedUpCounters prices the body of a face-down cast whose card
	// gets +1/+1 counters as it is turned face up (purpose.turned_face_up's
	// entry_counters: Hooded Hydra, Bubble Smuggler) with those counters on
	// it, when the bot can pay to turn it up within two turns, and as the
	// 2/2 it is otherwise (face_down_counters.go, #7635). Off (the baseline
	// and `heuristic-without:PriceTurnedUpCounters`) it is priced as the
	// card cast face up, a 0/0 for the Hydra.
	PriceTurnedUpCounters bool
	// PriceLastingMarks prices a pick whose clause declares a lasting
	// change (TargetPurpose.Lasting) as one that removes nothing: a harm
	// (Bounty Board's bounty counter) at an opponent's permanent is worth
	// a little and costs that at the bot's own; a benefit (Butch DeLoria's
	// menace counter) at an opponent's is a gift
	// (lasting_marks.go, #7635). Off (the baseline and
	// `heuristic-without:PriceLastingMarks`) every opposing pick is priced
	// as removal.
	PriceLastingMarks bool
	// AnswerWaitsForOwnCopy holds a targeted activation while only the
	// bot's own items are on the stack and one is a permanent spell with
	// the same ability at another cost (answer_own_stack.go, #7587,
	// judged50: Steelbane Hydra's {2}{G} destroy with Wickerbough Elder's
	// {G} one about to arrive). Off (the baseline and
	// `heuristic-without:AnswerWaitsForOwnCopy`) it is activated at once.
	AnswerWaitsForOwnCopy bool
	// ManaValueAnimateSparesOwn extends PriceManaValueAnimate to the bot's
	// own pick: its noncreature artifact of mana value 0 dies as a 0/0
	// too, so the pick is priced as that permanent lost, below no pick
	// (mv_animate_own.go, #7583, judged50: Karn's +1 killed the bot's own
	// Treasure). Off (the baseline and
	// `heuristic-without:ManaValueAnimateSparesOwn`) an own pick keeps the
	// ordinary price.
	ManaValueAnimateSparesOwn bool
	// ManaValueAnimateTappedOwn extends it to the bot's own tapped pick
	// (mv_animate_tapped.go, #8037, data78): a tapped Sol Ring made a 1/1
	// can't attack this turn or block until it untaps, so the pick only
	// exposes it to removal and wipes, priced below no pick. Off (the
	// baseline and `heuristic-without:ManaValueAnimateTappedOwn`) it keeps
	// the ordinary price.
	ManaValueAnimateTappedOwn bool
	// SinkWaitsOnOwnStack extends SinkWaitsForStack to a targeted mana
	// sink while every item on the stack is the bot's own: nothing there
	// for it to answer, and priority comes back with the same sink once
	// the items resolve (sink_own_stack.go, #7584, judged50: Ishkanah's
	// {6}{B} for 1 life with the bot's own Temple scry on the stack, its
	// sorceries not on offer). Off (the baseline and
	// `heuristic-without:SinkWaitsOnOwnStack`) a targeted sink never waits.
	SinkWaitsOnOwnStack bool
	// PutSeesZeroBody prices a creature card put from hand onto the
	// battlefield whose body is all X counters (Walking Ballista) as the
	// card lost, since it enters as a 0/0 and dies (puts.go, judged32:
	// Kodama of the East Tree put a Ballista over a land). Off (the
	// baseline and the arena's `heuristic-putzerobody`) it is priced as
	// its cast at X=0.
	PutSeesZeroBody bool
	// RemovalBeforeShroud lets an instant-speed move aimed at an
	// opponent's creature that an equip on the stack is about to give
	// shroud or hexproof (Lightning Greaves, Swiftfoot Boots) clear
	// PassThreshold instead of InstantThreshold (shroud_window.go,
	// #3615 judged33): it is the last window to target that creature.
	// Off (the baseline and the arena's `heuristic-noshroudwindow`) it
	// keeps the instant bar.
	RemovalBeforeShroud bool
	// EquipKeepsFreshHaste reads a move of a haste Equipment off a
	// creature that entered this turn, before the bot's attack, onto one
	// that did not as idle (equip_move.go's hostNeedsHaste, #3615
	// judged33): the host needs the haste to attack. Off (the baseline
	// and the arena's `heuristic-equipleavesfresh`) the #2449 value
	// comparison alone decides, and with #7150's haste rule the bot
	// could move the Equipment back and forth.
	EquipKeepsFreshHaste bool
	// PriceLeavingHosts prices an Equipment or a buff Aura on a creature
	// of the bot's that a delayed trigger removes this turn by this turn's
	// attack alone (host_leaves.go, #7865). Off (the baseline) such a host
	// is priced as one that stays.
	PriceLeavingHosts bool
	// HoldNinjasPastBlockers widens HoldNinjas' attacker that gets
	// through (ninja_hold.go, #7352): an attacker every one of some
	// opponent's untapped creatures able to block it would die blocking,
	// without killing it, counts as well as one that opponent cannot
	// block at all. Off (the baseline and the arena's
	// `heuristic-ninjaholdopen`) only an unblockable attacker holds the
	// Ninja.
	HoldNinjasPastBlockers bool
	// DestroyLabelSkipsCost reads a row's "destroy target" text for
	// PriceDestroyIndestructible without its cost, the words before the
	// first ": " (destroy_targets.go, #3615 judged42). Off (the baseline
	// and the arena's `heuristic-destroyreadscost`) a cost that sacrifices,
	// taps or exiles counts as something the row does to its pick, so Seal
	// of Cleansing's "Sacrifice this enchantment: Destroy target artifact
	// or enchantment." was aimed at an indestructible Thassa, God of the
	// Sea at +10.84.
	DestroyLabelSkipsCost bool
	// ChargeCreatureSelfSacrifice charges an unpriced, untargeted row of a
	// nontoken creature's own that sacrifices it for the creature, scaled by
	// the chance it is dying anyway (creature_self_sacrifice.go, #3615
	// judged42). Off (the baseline and the arena's
	// `heuristic-freecreaturesac`) such a row keeps the flat activation price
	// with the creature free, and Whisperwood Elemental was sacrificed with
	// no sweep in sight.
	ChargeCreatureSelfSacrifice bool
	// PreventShieldsHelpPick reads an activated row whose whole text is a
	// prevention shield for its target ("Prevent the next 1 damage that
	// would be dealt to any target this turn", Elvish Healer) as helping
	// what it picks (prevent_shield_pick.go, #7448): an opponent's pick,
	// or an opponent, is priced below nothing, as a Beneficial clause's
	// is. Off (the baseline and the arena's `heuristic-preventshieldharm`)
	// the undeclared pick is priced as harm, by the target's threat.
	PreventShieldsHelpPick bool
	// PriceCasualtyCopy prices a cast that pays casualty with the copy it
	// makes, aimed at the best other pick the spell could take
	// (casualty_copy.go, #7719). Off (the baseline and the arena's
	// `heuristic-casualtynocopy`) the cast counts only the creature it
	// sacrifices, and Go for the Throat was held with Questing Beast,
	// Titania and Goreclaw in reach.
	PriceCasualtyCopy bool
	// TrinketSkipsSpentRows reads the view's spent mark on triggered rows
	// (ramp_first_minor.go's trinket, #7711): a spent row (rowSpent) on a
	// noncreature permanent does not make it an engine, so removal at a
	// Clue whose enters trigger has fired waits behind ramp on turns 2 and
	// 3. Off (the baseline and the arena's
	// `heuristic-without:TrinketSkipsSpentRows`) every triggered row makes
	// an engine.
	TrinketSkipsSpentRows bool
	// ChargeExileSelf charges a row of the bot's own that exiles its
	// source from the battlefield as a cost for that source, as a
	// sacrifice of it is charged (exile_self_cost.go, #3615 judged44). Off
	// (the baseline and the arena's `heuristic-freeexileself`) an
	// undeclared exile-self row keeps the flat activation price with its
	// source free, and Enhanced Surveillance was exiled to shuffle three
	// cards back into a 72-card library.
	ChargeExileSelf bool
	// LoneAttackGrants counts what attacking alone adds to one attacker
	// (lone_attack.go, #7450): each exalted permanent's +1/+1 and a
	// triggered row's "the lone attacker gains double strike" (Squall,
	// SeeD Mercenary). A creature that kills a seat alone, past its
	// blockers, is declared, and nothing joins it. Off (the baseline and
	// `heuristic-without:LoneAttackGrants`) every attacker is priced at
	// its printed power.
	LoneAttackGrants bool
	// AmassedArmyDamagePicks reads a pick of the bot's own amass spell's
	// reflexive "damage equal to the amassed Army's power" (Foray of
	// Orcs) as that much damage (army_damage_pick.go, #7449): a creature
	// it can't kill is a chip, not removal. Off (the baseline and
	// `heuristic-without:AmassedArmyDamagePicks`) the pick is priced by
	// the target's value, as if it killed.
	AmassedArmyDamagePicks bool
	// CounterBulletIsGift prices a chosen mode's "put a +1/+1 counter
	// (or N +1/+1 counters) on target creature" bullet by whose creature
	// it picks (counter_bullets.go, #7347): at an opponent's creature it
	// is the counters given away, not removal; at the bot's own, the
	// counters it gains. Off (the baseline and the arena's
	// `heuristic-counterbulletflat`) such a pick is priced as any pick.
	CounterBulletIsGift bool
	// ClampCapsTokens charges a token a clamp kills at most what a one-mana
	// creature card costs to have again (Weights.Hand plus one
	// PermanentPerMana), as ClampReplacementLoss caps a card (clamp_loss.go,
	// #7364). Off (the baseline and the arena's `heuristic-clamptokenbody`)
	// a token's whole body is charged: a 1/1 flying Thopter at 2.95 against
	// Skullclamp's two cards at 2.40.
	ClampCapsTokens bool
	// ClampBodyBySize charges a creature card a clamp kills for the mana its
	// power is worth, not its mana value (clamp_loss.go, #7146). Off (the
	// baseline) Cloud of Faeries costs two mana's worth.
	ClampBodyBySize bool
	// ClampHostByGain prices a clamp's equip onto a creature it does not kill
	// by what it adds, this turn's attack and the host's nearness to dying,
	// less what the host it leaves had; always under a killing equip that
	// clears the bar, and below passing when that adds nothing or when it
	// spends a held instant's mana for no lethal attack (clamp_host.go,
	// #7619). Off
	// (the baseline) every such host is the flat price.
	ClampHostByGain bool
	// ClampDropsSpentRows charges a clamp nothing for a trigger the creature
	// it kills has used (AbilityRowView.Spent: cast, enters, turned face up),
	// and caps the body of such a creature as a token's (clamp_loss.go,
	// #7619: Cloud of Faeries). Off (the baseline) the row is charged like
	// one that lasts.
	ClampDropsSpentRows bool
	// ClampFodderReturns charges a clamp half the body, and no ability row,
	// of an X/1 that returns itself from the graveyard to the battlefield
	// (clamp_host.go, #7619: Bloodghast). Off (the baseline) it is charged
	// as a creature gone for good.
	ClampFodderReturns bool
	// ClampKeepsUseful charges a clamp for an X/1 whose block keeps an opponent's
	// next swing from killing the bot, and a little more for one that makes
	// mana (clamp_host.go, #7619). Off (the baseline) only its body and rows
	// count.
	ClampKeepsUseful bool
	// SacrificeReadsClamps credits a sacrifice paid as a cost with the cards
	// a clamped creature draws, and charges a clamp given up the cards its
	// next kill would draw while the bot has a creature for it
	// (clamp_host.go, #7619). Off (the baseline) both are board value.
	SacrificeReadsClamps bool
	// PlayerBulletHelpsPick prices a chosen mode's player pick that the
	// bullet helps (declared Beneficial, or "target player gains N life")
	// by the help (player_bullets.go, #7451): at the bot, the life it
	// gains; at another player, the same as a cost. Off (the baseline and
	// the arena's `heuristic-playerbulletdamage`) such a pick is priced as
	// damage at that player.
	PlayerBulletHelpsPick bool
	// PriceTapXHits prices Myr Battlesphere's "tap X untapped Myr you
	// control" attack pick by the damage and power each tapped Myr adds,
	// less the blocker it costs (tap_x_hit.go, #7365). Off (the baseline and
	// the arena's `heuristic-tapxflat`) every answer is the flat 0.50 and
	// the bot taps none.
	PriceTapXHits bool
	// ShockPayNeedsTarget leaves out of a shockland's "pay 2 life so it
	// enters untapped?" a hand card whose spell needs a target it has none
	// of now (handCardHasNoTarget, as LandSpellNeedsTarget reads the land
	// drop, #6625) (replacement.go's untappedManaBuysSomething, #3615
	// judged36): on turn 1 Hallowed Fountain paid 2 life for Path to Exile
	// with no creature on the table, and the mana went unused. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-shockpaysblind`.
	ShockPayNeedsTarget bool
	// OrderDamageReplacements answers a CR 616.1 replacement-order prompt
	// whose options all modify damage (double, triple, prevent half,
	// prevent N, prevent all) with the order that leaves the least damage
	// (replacement_order.go, #7460): the affected player, the bot, is the
	// one dealt it. Off (the baseline and the arena's
	// `heuristic-replacementlisted`) the listed order is taken.
	OrderDamageReplacements bool
	// PriceKeepOneOfEach prices a sweep that leaves each affected player
	// one permanent of each type (Liliana, Dreadhorde General's −9,
	// game.Sweep.KeepsOneOfEachType) by what it takes: every permanent
	// but each player's best of each type they control (keep_one.go,
	// #3615 judged37). Off (the baseline and the arena's
	// `heuristic-keeponeflat`) it is priced as any partial sweep, half
	// of every permanent its class holds.
	PriceKeepOneOfEach bool
	// IdleEquipWhileCreature prices an equip of an Equipment that is
	// itself a creature, without reconfigure, below passing: it becomes
	// unattached as soon as it attaches (CR 301.5c, CR 704.5n), so the
	// activation buys nothing and repeats (equip_creature.go, #3615
	// judged37: an animated Skullclamp equipped onto Ledger Shredder
	// again and again). Off (the baseline and the arena's
	// `heuristic-equipascreature`) it keeps the equip's ordinary price.
	IdleEquipWhileCreature bool
	// FreeEquipAfterHostLeaves lets a free equip (Lightning Greaves'
	// Equip {0}) be made again in the same turn once the creature the bot
	// last equipped with it has left the battlefield (free_repeat.go,
	// #2777's once-a-turn cap). The cap read the second equip as a repeat
	// of the first, so Greaves fell off a commander that died in combat
	// and stayed unattached through every opponent's turn. Off
	// (the baseline and `heuristic-without:FreeEquipAfterHostLeaves`) the
	// second free equip of a turn is priced below passing.
	FreeEquipAfterHostLeaves bool
	// RaceSendsFreeExtras lets a committed race or attrition plan, once
	// its swing is declared, still send an attacker that can't block or
	// has vigilance when no creature at the defending seat can block it
	// (race_free_extra.go, #3615 judged40): it is no part of the reserve
	// the crack-back check counted on. Off (the baseline and the arena's
	// `heuristic-racekeepsextras`) every creature outside the swing stays
	// home.
	RaceSendsFreeExtras bool
	// ZeroXDamageIsEmpty prices an activated row of the bot's own that
	// only deals X damage, with X paid by removing counters its source
	// holds none of, as an empty activation (empty_activations.go,
	// #3615 judged40: Arcbound Javelineer with no counter left). Off (the
	// baseline and the arena's `heuristic-zeroxdamage`) it is priced as
	// its targets, as before.
	ZeroXDamageIsEmpty bool
	// IdleUntapPicks prices an activation of the bot's own row whose whole
	// text untaps one target permanent ("{T}: Untap another target
	// permanent.", Kiora's Follower) below passing when every pick is
	// already untapped: it nets nothing (untap_permanents.go, #3615
	// judged39). Off (the baseline and the arena's
	// `heuristic-untapuntapped`) such a pick of the bot's own permanent
	// keeps the flat activation price, and Kiora's Follower untapped an
	// untapped Chasm Skulker over cracking a Clue.
	IdleUntapPicks bool
	// UntapPicksSkipUntapped prices a row that declares UntapsTargets
	// (Tezzeret the Seeker's "+1: Untap up to two target artifacts",
	// Tyvar, Jubilant Brawler's "+1: Untap up to one target creature")
	// without the picks that are already untapped: untapping them does
	// nothing, so a tapped pick, or no pick, wins (untap_up_to.go, #7627).
	// Off (the baseline and `heuristic-without:UntapPicksSkipUntapped`)
	// each pick of the bot's own adds OwnPermanentTarget whatever its
	// state, and the walkers untapped untapped permanents in 83 of 92
	// activations (bot68, data69).
	UntapPicksSkipUntapped bool
	// UntapSwapIsIdle prices a "{T}: Untap another target permanent." row
	// aimed at another of the bot's tapped untappers, no bigger than the
	// source, below passing: one of the two stays tapped, so it nets
	// nothing (untap_swap.go, #8081). Off, it keeps the flat price, and two
	// Kiora's Followers untapped each other forever.
	UntapSwapIsIdle bool
	// PickCountsTargetsPermanents sends a "target opponent" pick whose X
	// is "the number of <subtype>s target opponent controls" to the
	// opponent with the most of them (counted_pick.go, #3615 judged41):
	// Carpet of Flowers at the seat with the Islands. Off (the baseline
	// and the arena's `heuristic-countpickflat`) the pick keeps the
	// ordinary target price.
	PickCountsTargetsPermanents bool
	// UndeclaredModePicks prices a pick of another player by a bullet that
	// declares nothing, on a modal row declared `value`, at nothing, and charges
	// such a bullet that sacrifices its own source in its words for the source
	// (mode_player_pick.go, #7421). Off (the baseline and the arena's
	// `heuristic-modepickdamage`) the pick is priced as damage at that player, and
	// Survivor's Med Kit's RadAway was sacrificed at the leader over a Stimpak
	// draw with no rad counter anywhere.
	UndeclaredModePicks bool
	// IdleUntapPayments declines a "you may pay … to untap it?" of the bot's
	// own permanent while that permanent is already untapped: the payment buys
	// nothing (untap_payment.go, #7425). Off (the baseline and the arena's
	// `heuristic-payuntapped`) the bot paid Mana Vault's upkeep {4} with the
	// Vault untapped, tapping four lands for nothing.
	IdleUntapPayments bool
	// CompanionWaits takes the companion (ADR 0172 §7) only with mana
	// nothing else wants and into a hand with room for it: its {3} counts
	// against a held answer's mana, it is priced below a cast it can't be
	// paid beside, and it waits while the cleanup would discard for it
	// (companion_waits.go, #6768). Off (the baseline and the arena's
	// `heuristic-without:CompanionWaits`) it keeps its flat price, and the bot
	// took Jegantha into a full hand on turn 3 and discarded Path to Exile.
	CompanionWaits bool
	// PriceFightBullets prices a chosen mode's "Target creature you
	// control fights target creature you don't control" bullet as the
	// fight it is (fight_bullets.go, #7456, CR 701.14a): the kill when
	// the bot's fighter's power kills the other creature, less the
	// fighter when the other's power kills it back, after any +1/+1
	// counter bullet the cast puts on either first. Off (the baseline
	// and the arena's `heuristic-fightbulletflat`) the fighter keeps the
	// flat own-permanent price and the other pick is priced as removed,
	// whatever the powers.
	PriceFightBullets bool
	// PriceHandSwaps answers a "you may exile your hand and draw N"
	// prompt (Wheel of Potential, Herigast, Erupting Nullkite) by
	// weighing the hand it gives up against the draw (hand_swap.go,
	// #7530). Off (the baseline and the arena's
	// `heuristic-handswapblind`) the accept branch wins at its flat
	// price, whatever the hand holds.
	PriceHandSwaps bool
	// CounterReadsYield adds, to what countering a spell is worth, what
	// the declared rows (ADR 0241's `fires`, ADR 0243) of the permanent at
	// stake will yield its controller: the bot's own engine a removal
	// spell is aimed at, or the engine an opponent is casting
	// (counter_threat.go, opposing_yield.go's yieldFor, #7204). Off (the
	// baseline and the arena's `heuristic-counterbodyonly`) each is its
	// board value alone, and Consecrated Sphinx was a 4/6 flier not worth
	// a pitched Force of Negation.
	CounterReadsYield bool
	// CounterPricesLifeLoss adds, to what countering an opponent's spell
	// is worth, the life it declares the bot loses (damage or life loss
	// to each opponent or at the bot, at its X) on the life curve, and
	// CrackBackDeath when that loss kills the bot; such a counter is never
	// kept (counter_life_loss.go, #8141). Off (the baseline and the
	// arena's `heuristic-without:CounterPricesLifeLoss`) Exsanguinate for
	// more than the bot's life was a sorcery priced by its mana value.
	CounterPricesLifeLoss bool
	// FoodFeedsLifePayoffs counts each Food the bot controls as a
	// life-gain event it can make, one a turn, for a level or a permanent
	// that pays off life gain (Gourmand's Talent's level 2), and prices
	// eating one by what that event pays now (food_life.go, #7080). Off
	// (the baseline and the arena's `heuristic-foodlifeblind`) a Food
	// feeds nothing and eating it is the flat ActivateBase.
	FoodFeedsLifePayoffs bool
	// BlockCalmTrade drops a chump when this combat does not kill the bot
	// and the same creature can kill another attacker, unless the life
	// the chump saves is needed against an opponent's next swing
	// (block_calm_trade.go, #7502). Off (the baseline and the arena's
	// `heuristic-chumpovertrade`) a combat that leaves BlockChumpLife or
	// less prices the extra damage above the kill.
	BlockCalmTrade bool
	// BlockOwnDeathTokens takes the creature tokens a blocker's own dies
	// row makes off what losing it costs, when they are worth more than
	// the flat card, and doubles a clamped blocker's draws by the bot's
	// death_extra_triggers (block_own_death.go, #7636). On in
	// DefaultConfig; off in BaselineConfig.
	BlockOwnDeathTokens bool
	// BlockOwnDeathTokensFull counts those tokens at their full worth,
	// as deathPayback already counts the tokens an attacker's death
	// leaves its controller, instead of at TokenLossShare
	// (block_own_death.go, #7850). Off (the baseline and
	// `heuristic-without:BlockOwnDeathTokensFull`) the bot's own are
	// counted at the share.
	BlockOwnDeathTokensFull bool
	// BlockCashesCards lets a creature card chump before a lethal next
	// attack as a spare token does (BlockNextAttack), when its own death
	// pays back enough that losing it costs no more than a token of its
	// body (block_own_death.go, #7636). On in DefaultConfig; off in
	// BaselineConfig.
	BlockCashesCards bool
	// BlockDropsSpentEnters leaves an enters trigger out of what a
	// creature in a block is worth, on both sides
	// (block_spent_enters.go, #7637). Off (the baseline) the spent
	// trigger is priced as a row that still works.
	BlockDropsSpentEnters bool
	// BlockCountsEnterBurn counts the damage opposing token makers deal
	// next turn through creature-enter payoffs when a block asks whether
	// the life it saves is needed (block_enter_burn.go, #7637). Off (the
	// baseline) only attackers threaten the life this combat leaves.
	BlockCountsEnterBurn bool
	// BlockKillReturns makes killing an attacker that returns from the
	// graveyard on its own trigger worth nothing (block_returns.go,
	// #7637). Off (the baseline) it is a card gone for good.
	BlockKillReturns bool
	// SacrificeKeepsGrants charges a creature the bot gives up for the
	// keywords and anthems it gives the bot's other creatures, from the
	// creatures the view says each static reaches (sacrifice_grant.go,
	// #7498). Off (the baseline and the arena's
	// `heuristic-sacgrantblind`) a lost keyword is not counted, and an
	// edict asked as a choose_cards prompt counts the creature's own body
	// and rows alone.
	SacrificeKeepsGrants bool
	// AttackCountsOwnSweep takes the creatures an attacker's own declared
	// attack trigger kills at the seat it attacks out of that seat's
	// blockers, and adds what they are worth (attack_sweep.go, #7499).
	// Off (the baseline and the arena's `heuristic-attackersweepblind`)
	// every untapped creature there may still block.
	AttackCountsOwnSweep bool
	// AttackPricesOwnPumps prices an attack with the team pump its own
	// declared attack trigger gives (attack_own_pump.go, #7638): the
	// attacker and a wide swing block and hit as pumped, an attacker
	// already declared that nothing can block deals the extra damage, and
	// a pumping attacker a race left home joins its swing when it is
	// worth sending and no block kills it. Off
	// (the baseline and the arena's `heuristic-without:AttackPricesOwnPumps`)
	// only the kill checks count it (OwnAttackPumps).
	AttackPricesOwnPumps bool
	// SweepPicksSeat takes an attacker out of a wide swing under way when
	// the creatures its own attack trigger kills at another seat make that
	// attack worth more than the whole swing (attack_sweep_seat.go,
	// #7638). Off (the baseline and the arena's
	// `heuristic-without:SweepPicksSeat`) a swing under way is finished
	// first.
	SweepPicksSeat bool
	// AttackRowConditions reads the bot's "whenever you attack a player"
	// rows (Purpose.Fires you_attack_player, once for each player
	// attacked) and the power an attacker needs to fire a row
	// (AttackerMinPower: Bitter Work's 4) into the price of an attack and
	// of the permanent's cast (attack_row_conditions.go, #7638). Off (the
	// baseline and the arena's `heuristic-without:AttackRowConditions`)
	// such a row is worth nothing.
	AttackRowConditions bool
	// AttackCountedDamage counts the damage an attacker's own attack
	// trigger deals to each opponent when its power or a count of
	// permanents sets it (DamageEachOpponentPower: Giggling
	// Skitterspike; DamageEachOpponentPerType: Dáin of the Ancient
	// Halls) in the attack's price and in the kill checks
	// (attack_counted_damage.go, #7638). Off (the baseline and the
	// arena's `heuristic-without:AttackCountedDamage`) it is worth
	// nothing.
	AttackCountedDamage bool
	// LowLifePicks makes the bot's own trigger, at Weights.DangerLife or
	// less, charge a target whose ward is paid by sacrificing a creature
	// for the life the opponents' death drains then take, and prefer the
	// creature whose attack is the next one that kills the bot
	// (low_life_picks.go, #7500). Off (the baseline and the arena's
	// `heuristic-lowlifepickblind`) the pick reads the target's body
	// alone.
	LowLifePicks bool
	// PutSeesLandSubtype prices a land put from hand by the landfall rows
	// that land triggers: a row that pays only for a land subtype pays in
	// full for a land with it and nothing for one without (put_landfall.go,
	// #6764). Off (the baseline and the arena's `heuristic-putlandshare`)
	// every land offered earns the row's average over the bot's lands.
	PutSeesLandSubtype bool
	// LandOnTopOfUncastable puts a land over a card the bot's mana can't
	// cast yet when it orders its own library's top and holds no other
	// land (top_order.go, #6764). Off (the baseline and the arena's
	// `heuristic-topuncastable`) the better card goes on top whether or
	// not it can be cast.
	LandOnTopOfUncastable bool
	// IdleManaNow makes ADR 0126 §5's premise a test of the mana, not only
	// of the window (idle_mana.go, #7150): mana no card in hand and no
	// other ability of the bot's could spend before its untap step cracks a
	// one-shot source (a Clue) in any opponent's end step, and a
	// sorcery-speed one (a Map) in the first main phase; and mana floating
	// in the pool is not a Treasure kept for later. Off (the baseline and
	// the arena's `heuristic-idlecostskept`) they wait for the leftover
	// windows.
	IdleManaNow bool
	// CopyIdleTriggers copies the bot's own trigger that makes a creature
	// token or destroys an opponent's creature, when the mana is idle
	// (idle_mana.go, #7150): a copy is made while the trigger is on the
	// stack or not at all. Off (the baseline and the arena's
	// `heuristic-idlecostskept`) a trigger that declares no purpose
	// is copied only above the instant-speed bar, which its flat price
	// never reaches.
	CopyIdleTriggers bool
	// IdleEnergyFree charges nothing for the energy a sorcery-speed row
	// spends when nothing else of the bot's uses energy (idle_mana.go,
	// #7150). Off (the baseline and the arena's `heuristic-idlecostskept`)
	// each counter costs Weights.Energy, and Stone Idol Generator's 6/12
	// stayed unmade.
	IdleEnergyFree bool
	// SurveilGrowsBoard adds to an instant that surveils the counters the
	// bot's own "whenever you surveil" rows put down, in its main phase with
	// mana nothing else can use (surveil_growth.go, #7150). Off (the
	// baseline) Mission Briefing is held with Mirko and Dimir Spybug out.
	SurveilGrowsBoard bool
	// DiscardLandBeforeDrop makes a free loyalty ability that discards a
	// card and draws before the land drop, when the land is the discard
	// and the bot plays lands from its graveyard (discard_land_first.go,
	// #6765: Lord Windgrace's +2 with Icetill Explorer). It also prices such a replayable land as the
	// discard. Off in BaselineConfig and the arena's
	// `heuristic-landbeforediscard`.
	DiscardLandBeforeDrop bool
	// LandDropXSinks counts one more mana for an X ability on offer as a
	// play an untapped land buys (land_choice.go, #6765). This switch and
	// the five after it are off in BaselineConfig and the arena's
	// `heuristic-oldlandchoice`.
	LandDropXSinks bool
	// LandDropUnlockFirst plays an untapped land that buys a play before
	// an untapped land that buys none (land_choice.go, #6765).
	LandDropUnlockFirst bool
	// LandDropSubtypePays adds to a land drop what a landfall row that
	// asks for the land's subtype pays (land_choice.go, #6765).
	LandDropSubtypePays bool
	// IdleBounceLand plays a bounce land that can return a tapped land on
	// a turn no other land buys a play (land_choice.go, #6765).
	IdleBounceLand bool
	// LandDropSpareAbility prefers a land with an activated ability once
	// the bot has the mana it wants (land_choice.go, #6765).
	LandDropSpareAbility bool
	// LibraryTopLandFirst plays a land offered from the top of the bot's
	// library (Oracle of Mul Daya, Courser of Kruphix) before a land in
	// its hand, which stays for a later drop (land_library_top.go, #7989).
	// Off (BaselineConfig and `heuristic-without:LibraryTopLandFirst`)
	// the hand land's tie-breaks choose.
	LibraryTopLandFirst bool
	// LandTwoTurnsMore lets LandDropTwoTurns play the tapped land now when
	// that order spends more over the two turns, not only as much, and
	// casts the commander a turn earlier (land_two_turns.go, #6765).
	LandTwoTurnsMore bool
	// DrainGainsLife counts the life a devotion drain (Gray Merchant)
	// gains the bot, over its own life curve, beside the life the
	// opponents lose (return_aftermath.go, #6699). Off (the baseline and
	// the arena's `heuristic-nodraingain`) only their loss is counted.
	DrainGainsLife bool
	// PriceReturnLifeLoss charges a trigger's graveyard pick the life the
	// trigger takes for its mana value (Phyrexian Delver), and refuses one
	// below LifeFloor (return_aftermath.go, #6699). Off (the baseline and
	// the arena's `heuristic-freereturnlife`) the life is free.
	PriceReturnLifeLoss bool
	// KeepReanimationTarget charges a creature card returned to hand what
	// it was worth as the target of a reanimation spell the bot already
	// holds (return_aftermath.go, #6699). Off (the baseline and the
	// arena's `heuristic-takesreanimationtarget`) the return ignores the
	// spell.
	KeepReanimationTarget bool
	// DrainCountsOutletDeath lets a drain kill end with a creature
	// outlet sacrificed to itself (outlet_last_death.go, #6724): Carrion
	// Feeder, which can pay its own "sacrifice a creature", as the last
	// death a payoff sees. Off (the baseline and the arena's
	// `heuristic-without:DrainCountsOutletDeath`) the count always keeps the last outlet
	// back, and the bot passed with exactly that kill on board.
	DrainCountsOutletDeath bool
	// KillCountsStandingGrants makes a permanent whose static row pumps
	// the bot's team a piece of the kill search (standing_grants.go,
	// #6724): Echoing Assault's "Creature tokens you control have
	// menace", Archetype of Imagination, an anthem. Off (the baseline)
	// only a declared team pump (Overrun, Craterhoof) is read.
	KillCountsStandingGrants bool
	// MenaceNeedsTwo charges the defender two blockers for each menace
	// attacker in the kill count (menace_two.go, #6724). It refines
	// MenaceBlocks and does nothing without it. Off (the baseline) one
	// blocker stops a menace attacker that two could block.
	MenaceNeedsTwo bool
	// KillLineTracks lets the kill search count a kill by poison or
	// commander damage (kill_line_tracks.go, #6724): Overrun on an infect
	// creature at an open seat. Off (the baseline) only a life total
	// brought to zero is a kill there.
	KillLineTracks bool
	// RaceSturdySeat sends, of two seats' races that end as soon, the one
	// that survives the loss of the bot's biggest attacker
	// (race_sturdy.go, #6724). Off (the baseline) a race with nothing to
	// spare is sent when it deals more now.
	RaceSturdySeat bool
	// RaceBeforeUltimate sends a sturdy race at the last opponent before
	// an attack that delays its planeswalker's ultimate, when that
	// ultimate cannot be used on the turn between (race_sturdy.go,
	// #6724). Off (the baseline) the planeswalker comes first.
	RaceBeforeUltimate bool
	// LeaveForRecursion charges a creature card picked from the graveyard
	// for the bot's hand what leaving it is worth when a permanent of the
	// bot's can return it to the battlefield (Meren, within its
	// experience) (return_aftermath.go, #6699).
	LeaveForRecursion bool
	// ReturnBounceLand prices a bounce land put back from the graveyard by
	// the tapped land it returns to hand (return_aftermath.go, #6699).
	ReturnBounceLand bool
	// ReturnRemovalToHand prices a removal spell returned from the
	// graveyard to hand by the creature it kills (returned_card.go, #6699).
	ReturnRemovalToHand bool
	// PriceCastTriggerPicks prices the target of a cast trigger (Artisan
	// of Kozilek) by its declared row, its source still on the stack
	// (trigger_targets.go, #6699).
	PriceCastTriggerPicks bool
	// OwnSweepDrains adds to a sweep's cast what the bot's own death
	// drains make of the creatures it kills (own_sweep_drains.go, #6699).
	OwnSweepDrains bool
	// HeldSweepFeedsDrains counts the deaths of a sweep the bot holds and
	// wants to cast in the yield of a death drain put down before it
	// (own_sweep_drains.go, #6699).
	HeldSweepFeedsDrains bool
	// OutletFeedsPayoffs prices a permanent that is the bot's first free
	// sacrifice outlet by the death payoffs it feeds (outlet_payoffs.go,
	// #6699).
	OutletFeedsPayoffs bool
	// ShrinkTheFodder puts -1/-1 counters on the creature the bot is
	// about to sacrifice (shrink_picks.go, #6699).
	ShrinkTheFodder bool
	// OpposingEntryCounters prices an opposing permanent that gives each
	// creature its controller casts a +1/+1 counter by those counters
	// (opposing_yield.go, #6699).
	OpposingEntryCounters bool
	// ManaDenialByHand halves what destroying a land or a mana rock is
	// worth when its controller is flooded, with a card in hand at most
	// (mana_denial.go, #6699).
	ManaDenialByHand bool
	// RemovalPricesRockTurns prices a removal pick at an opposing pure
	// mana rock by its mana over the rounds before round 8, SpellPerMana a
	// mana a round, and charges the bot's own Auras on a pick
	// (rock_removal_turns.go, #8103). Off (the baseline and the arena's
	// `heuristic-without:RemovalPricesRockTurns`) a rock is about one
	// turn's mana, and Summon: Yojimbo exiled a 2/2 over Sol Ring.
	RemovalPricesRockTurns bool
	// SpecialYieldsToRamp prices a special action that costs mana (suspend,
	// foretell, plot) just below a mana source cast on offer that the
	// turn's mana cannot pay beside it (special_yield.go, #3615 judged46).
	// Off (the baseline and the arena's `heuristic-specialoverramp`) the
	// action keeps its flat SpecialActionValue, and Watcher of Hours was
	// suspended on turn 2 over Arcane Signet with two lands.
	SpecialYieldsToRamp bool
	// PriceColorKeep prices a benefit colour prompt from a resolving
	// partial exile or destroy sweep of all permanents (Selective
	// Obliteration) by the board value of the bot's own permanents that
	// are only that colour (color_keep.go, data57, #7696). Off
	// (`heuristic-without:PriceColorKeep`), the benefit arm's hand need
	// leads and a mono-coloured board is exiled for the hand's colour.
	// On in DefaultConfig; off in BaselineConfig.
	PriceColorKeep bool
	// PriceClashKeep prices the bot's own clash question, "where do you
	// put it?", as a scry of the revealed card (clash_value.go, data51):
	// the bottom is ScryKeep less the card's drawValue. Off, the arena's
	// `heuristic-clashtop`, every answer is unrecognised and the card is
	// always left on top. On in DefaultConfig; off in BaselineConfig.
	PriceClashKeep bool
	// PriceDiceIgnore answers the roller's own "choose one of those rolls
	// to ignore" (Probability Flux, Ichor Elixir) by ignoring the worst
	// roll: a numbered die's lowest, and on the planar die anything before
	// a chaos (dice_ignore.go, #8112). Off
	// (`heuristic-without:PriceDiceIgnore`), every answer is unrecognised
	// and die 1 is always ignored. On in DefaultConfig; off in
	// BaselineConfig.
	PriceDiceIgnore bool
	// DestroyRestKeepsBest prices the bot's own "choose up to one
	// creature; destroy the rest" (Duneblast) by what each answer spares
	// (destroy_rest.go, data51): its own creature at sacrificeLoss, an
	// opponent's below nothing. Off, the arena's `heuristic-destroyrestnone`,
	// every answer is unrecognised and "choose nothing" destroys the bot's
	// whole board. On in DefaultConfig; off in BaselineConfig.
	DestroyRestKeepsBest bool
	// PriceLegendKeep prices the legend rule's "keep one" prompt
	// (CR 704.5j) by what the permanents that go are worth at
	// sacrificeLoss, so the card stays over its token and an untapped
	// copy over a tapped one (legend_keep.go, #7594). Off, the arena's
	// `heuristic-without:PriceLegendKeep`, the first listed is kept, as
	// before. On in DefaultConfig; off in BaselineConfig.
	PriceLegendKeep bool
	// PlanRockFundsSet prices a mana rock below zero (a late rock, no
	// open deficit) at fundingRockPrice inside a turn-plan set whose
	// other members spend its mana this turn (plan_rock_funds.go,
	// #7484). Off (the baseline and the arena's
	// `heuristic-rockfundsnothing`) its late price counts in the set,
	// so Vihaan, Goldwaker alone (+4.15) beat Arcane Signet then Vihaan
	// (+3.95) and the Signet was stranded with one Swamp left.
	PlanRockFundsSet bool
	// PlanCostCuts lets the turn plan pay for a set with its cost
	// reducers first and the later members at the price they leave, when
	// the set can't be paid at today's prices (plan_cost_cuts.go, #7614):
	// Goreclaw, Terror of Qal Sisma, then Polukranos for {G}{G}. On in
	// DefaultConfig; off in BaselineConfig.
	PlanCostCuts bool
	// PlanDiscountTwoTurns has the two-turn comparison weigh a permanent
	// that makes a card the bot holds cheaper, next turn's casts charged
	// less under it: Goreclaw, Terror of Qal Sisma now and Phyrexian Hydra
	// for {2} less next turn (plan_early.go, #6659). Off in BaselineConfig.
	PlanDiscountTwoTurns bool
	// PlanLandfallTwoTurns weighs a permanent with a landfall payoff
	// against the turn's line over two turns while a land drop is left,
	// less this turn's trigger when it waits: Tatyova, Benthic Druid
	// before Wurmcoil Engine (plan_early.go, #6659). Off in
	// BaselineConfig.
	PlanLandfallTwoTurns bool
	// RaceSendsForcingExtras lets a committed race or attrition plan, once
	// its swing is declared, also send an attacker at the plan's seat when
	// the swing's damage plus that attacker's kills the seat unless it
	// blocks the attacker, and no creature there can kill it in a block
	// (race_forcing_extra.go, #7413, judged47). The bot's life must stay
	// above the plan's crack-back plus the biggest opposing creature's
	// power, the block the attacker no longer makes at home. Off (the
	// baseline and the arena's `heuristic-racekeepsforcers`) Fire-Field
	// Ogre (4/2 first strike) stayed home while Seacoast Drake raced a
	// seat on 2 whose only blocker was Ancient Hydra 5/1.
	RaceSendsForcingExtras bool
	// ReadBlockerBars reads an attacker's "can't be blocked by creatures
	// with power 2 or less" and the other comparisons of power off the view
	// (blocker_bars.go, #7550), so couldBlock leaves the barred creatures
	// out. Off (the baseline and the arena's `heuristic-blockbarsblind`)
	// any untapped creature may block it, and Questing Beast was priced as
	// chumped by a 1/1.
	ReadBlockerBars bool
	// CombatReadsPrevention reads CardView.CombatDamageLimit in who dies
	// in combat (damage_limit.go, #7610): a creature a standing prevention
	// covers takes no more than the limit from each source. Off (the
	// baseline) a 4/4 was credited with killing a Dinosaur beside Temple
	// Altisaur, and any big enough creature with killing Cho-Manno.
	CombatReadsPrevention bool
	// DoomedCastBodies prices a nontoken creature cast whose toughness the
	// bot's own declared entering damage reaches (Marauding Raptor's 2)
	// without its lasting body, keeping its enters effect
	// (doomed_cast_body.go, #7461, #3615 judged44). Off (the baseline and
	// the arena's `heuristic-doomedcastbody`) the body is priced as if it
	// stays, and Malcolm (2/2) is cast into the bot's own Raptor over a
	// Pitiless Plunderer (1/4).
	DoomedCastBodies bool
	// DuplicateLegendCasts prices a legendary permanent spell whose name
	// a legendary permanent the bot controls already has without a
	// lasting body, as DoomedCastBodies does, since the legend rule takes
	// one of the two (legend_duplicate_cast.go, #7936): a second Krenko,
	// Mob Boss cast beside an untapped one for 4 mana. Off (BaselineConfig
	// and the arena's `heuristic-without:DuplicateLegendCasts`) it is
	// priced as the only one.
	DuplicateLegendCasts bool
	// PriceEntryAttacks prices "what does it attack?" for a creature put
	// onto the battlefield attacking as the attack it is, blockers, kills
	// and planeswalkers included (entry_attack.go, #7552: Arthur,
	// Marigold Knight; Kira Nerys, Firebrand). Off (the baseline) an
	// option pick goes at the first defender offered, and an
	// entry_attack_target at the opponent with the least life.
	PriceEntryAttacks bool
	// PriceDefensePicks answers "secretly choose an opponent" on a card
	// that then answers that player's attack (Stalking Leonin, Guardian
	// Archon) with the biggest attacker the threat model reads
	// (defense_pick.go, #7553). Off (the baseline) the first opponent
	// offered is named.
	PriceDefensePicks bool
	// PriceExileLends adds to a graveyard exile that declares ExileLends
	// what the pick's activated abilities are worth on the bot's permanents
	// that gain them (exile_lends.go, #7588: Hazel's Brewmaster's Foods).
	// Off, the pick is graveyard hate alone. Needs PriceGraveyardExile. On
	// in DefaultConfig; off in BaselineConfig.
	PriceExileLends bool
	// StunReadsModeBullet prices the target of a modal trigger's stun as a
	// stun's target, reading the chosen bullet (stun_mode_bullet.go,
	// #7627). Off (the baseline) the target of Constable Odo's stun is
	// priced as removal.
	StunReadsModeBullet bool
	// PickSkipsLeavingOwner prices a trigger's target at nothing when its
	// owner dies to the attackers the bot has declared
	// (leaving_picks.go, #7627). Off (the baseline) it keeps its price.
	PickSkipsLeavingOwner bool
	// StripAttackerShield adds a share of a hexproof attacker to the
	// Equipment that gives it hexproof, for a trigger's target, while the
	// bot holds an instant-speed play (attacker_shield.go, #7627). Off
	// (the baseline) every Equipment on it is priced by its mana.
	StripAttackerShield bool
	// PriceGoadRows prices an activated ability that only goads its target
	// by the blocker it taps and the attack it turns away (goad_rows.go,
	// #7627). Off (the baseline) it is priced as removal of the creature.
	PriceGoadRows bool
	// DiscountReleasesRemoval lets HoldInstantRemoval's hold go when the
	// removal costs at least {2} less at its pick because the pick is
	// attacking (discounted_removal.go, #7627: Ephara's Dispersal). Off
	// (the baseline) it is held while the pick attacks another player.
	DiscountReleasesRemoval bool
	// CreditLandLoot credits a land answer with the extra card when the
	// discard prompt's source draws "an additional card" for a land (Lord
	// Windgrace's +2; land_loot.go, #7652). Off (the baseline) the land
	// and a spell are weighed as if both drew one card.
	CreditLandLoot bool
	// LandLootBeforeDrop activates such a loot, when it costs no mana,
	// before a land drop the bot does not need (land_loot.go, #7652). Off
	// (the baseline) the land is played first and the loot then has no
	// land to throw.
	LandLootBeforeDrop bool
	// LandLootAwaitsFetch casts a spell that searches a land into the
	// hand (Cultivate) before such a loot when the hand holds no land
	// the loot would throw (land_fetch_loot.go, #7888). Off (the
	// baseline) the loot goes first and throws a spell.
	LandLootAwaitsFetch bool
	// PriceLandingSacrifice adds to a planeswalker's cast the "you may
	// sacrifice a creature. When you do, …" ability it can use the turn it
	// lands (Grist, the Hunger Tide's −2; landing_sacrifice.go, #7652).
	// Off (the baseline) such a walker is cast at its body alone.
	PriceLandingSacrifice bool
	// DeclinePutForSpareDrop gives a land put from the hand no gain when
	// declining the put draws a card and this turn's land drops still play
	// every land in hand (put_spare_drop.go, #7656). Off, Hakbal's attack
	// put the bot's only land with its drop unused. Needs
	// PriceDeclineDraws. On in DefaultConfig; off in BaselineConfig.
	DeclinePutForSpareDrop bool
	// TokenRowsPayLife counts an activated row that declares makes_blocker
	// as declared for DeclaredRowsPayLife: the life buys that body, so it
	// is a cost, not the LifePayoff proxy (token_row_life.go, #7656). Off,
	// Trading Post's Goat was worth more for costing 1 life. On in
	// DefaultConfig; off in BaselineConfig.
	TokenRowsPayLife bool
	// StoredCountersMakeTokens lets a row that makes a token for its own
	// source's counters go at PassThreshold in the bot's own end step and
	// the one before its turn, the counters free, when nothing else uses
	// them or the mana (spent_counters.go, #7150: Spawning Pit). On in
	// DefaultConfig; off in BaselineConfig.
	StoredCountersMakeTokens bool
	// DredgeCountsReturnedLands adds the land cards a dredged spell takes
	// back to hand to its price (Purpose.ReturnsLandsToHand, Life from the
	// Loam, dredge.go, #6764). Off (the baseline) it is a sorcery of its
	// mana value.
	DredgeCountsReturnedLands bool
	// CastPickCountsLandDrop counts the land the bot can still play this
	// turn in the mana for a graveyard card a trigger lets it cast this
	// turn (Dire Fleet Daredevil, returned_card.go, #6764). Off (the
	// baseline) only the open mana counts, and with every source tapped the
	// pick is the first card listed.
	CastPickCountsLandDrop bool
	// PriceCopyPicks prices each player's leg of a pick that copies one of
	// the permanents it names (choose_destination "copy", Benthic Anomaly,
	// foreign_picks.go, #6764) by what is named. Off (the baseline) the
	// first creature listed is named.
	PriceCopyPicks bool
	// PriceTypedEnterTriggers adds, to a creature cast, the bot's own
	// creature-enter rows that need a creature subtype the card has: their
	// printed amounts, and the best steal of one that threatens its target
	// (typed_enter_triggers.go, #7317). PriceCastEnterPayoffs prices the
	// rows any creature fires. Off (the baseline and
	// `heuristic-without:PriceTypedEnterTriggers`) Gemcutter Buccaneer
	// beside Coercive Recruiter is a 1/3.
	PriceTypedEnterTriggers bool
	// HelpfulCastSparesOpponents prices a spell's pick of another
	// player's creature through a statement that only helps it (a pump
	// or a survive shield, no remove) as a gift rather than removal, and
	// credits a cast whose every pick is another player's permanent,
	// that way or through a buff Aura, none of the card's own value
	// (helpful_cast_pick.go, #7713, judged52: Presumed Dead at an
	// opponent's creature in 24 of 24 casts, Gigantiform on an
	// opponent's Delighted Halfling). Off (the baseline and the arena's
	// `heuristic-without:HelpfulCastSparesOpponents`) Presumed Dead is
	// priced as removal at its pick.
	HelpfulCastSparesOpponents bool
	// GiftPicksSaveNothing takes CreditAttackerRemoval's lethal-attack
	// credit back from a cast's picks that only help an opponent's
	// creature: a +1/+1 counter bullet (CounterBulletIsGift), a helpful
	// statement's pick (HelpfulCastSparesOpponents) or a pick in a clause
	// the card declares Beneficial (gift_attacker_save.go, #7973, data74:
	// Inscription of Abundance's two counters on an opponent's attacking
	// Hakbal at +17.54 at 12 life). Off (the baseline and
	// `heuristic-without:GiftPicksSaveNothing`) such a pick is credited
	// as if it removed the attacker.
	GiftPicksSaveNothing bool
	// PriceFaceUpReturns prices the turn_face_up special action of a
	// permanent whose Purpose.FaceUp declares a graveyard return to hand
	// by what the bot's graveyard holds of that kind, at Weights.Hand a
	// card (face_up_return.go, #7975, data74: a face-down Den Protector
	// was offered its megamorph flip in 42 windows and taken in none,
	// +1.10 under the "nothing worth doing" bar with eight idle mana and
	// five spells in the graveyard). Off (the baseline and
	// `heuristic-without:PriceFaceUpReturns`) the return is unpriced.
	PriceFaceUpReturns bool
	// ChosenTypeKeepsMost answers the creature-type prompt of the bot's
	// own sweep that spares the chosen type (Kindred Dominance,
	// game.Sweep.SparesChosenType) with the type that keeps the most:
	// the bot's own creatures of it at what losing them costs, an
	// opponent's at minus their value (chosen_type_keep.go, #7756,
	// judged54: two Ornithopters kept and the commander destroyed). Off
	// (the baseline and the arena's
	// `heuristic-without:ChosenTypeKeepsMost`) the first type offered,
	// the bot's most common, is named.
	ChosenTypeKeepsMost bool
	// PriceVoteSweeps prices a sweep the votes decide (Mob Verdict,
	// game.Sweep.ByVote) by the votes it expects: each opponent's chance
	// of each number of votes, the creatures and the life that many
	// strikes take, and the caster's draws (vote_sweep.go, #7777: 3 casts
	// in 150 windows at the flat price). Off (the baseline and the arena's
	// `heuristic-without:PriceVoteSweeps`) it is priced as any other
	// Partial sweep.
	PriceVoteSweeps bool
	// CreditOwnDrawTriggers adds what the bot's own triggers on an
	// opponent's draw give it (Consecrated Sphinx, Smothering Tithe) to the
	// price of a card it hands an opponent (own_draw_triggers.go, #7681).
	// Off (the baseline) the card is only a loss.
	CreditOwnDrawTriggers bool
	// PriceKeepLegs prices each leg of The Eternal Wanderer's "choose
	// the creature that player keeps" by what is kept: an opponent's at
	// minus its value, the bot's own at what losing it would cost
	// (keep_leg.go, #7768, judged54: Mondrak and Purphoros kept over 1/1
	// tokens). Off (the baseline and the arena's
	// `heuristic-without:PriceKeepLegs`) the first listed is named.
	PriceKeepLegs bool
	// PriceSweepReturns counts what a sweep gives the players whose
	// permanents it takes (SweepView.Returns: Oversimplify's Fractals,
	// sweep_returns.go, #7682). Off (the baseline) it is a clean wipe.
	PriceSweepReturns bool
	// PriceLandfallTokenBodies prices a landfall row's token with a
	// declared body (LandfallPayoffView.TokenPower and TokenToughness) at
	// tokenBodyValue (token_body.go, #7684: Omnath, Locus of Rage's 5/5).
	// Off (the baseline) every landfall token is worth TokenWeight.
	PriceLandfallTokenBodies bool
	// LandBeforeXPricesX keeps LandBeforeX from playing the land first when
	// the X the land's mana pays for is priced lower than the X on offer
	// (land_hold.go, #7684: a wipe that would then kill the bot's own
	// creature). Off (the baseline) the bigger X is taken to be better.
	LandBeforeXPricesX bool
	// PriceExiledCardTokens prices a row that trades a card exiled with its
	// source for a token by the best token on offer (Currency Converter,
	// PurposeView.ExiledCardForToken, exiled_card_tokens.go, #6665). Off
	// (the baseline) the row is the flat ActivateBase.
	PriceExiledCardTokens bool
	// DeclineUpToPicks prices the no-target answer to a trigger's "up to
	// one target" at nothing, so the bot takes it when every candidate is
	// priced below nothing (decline_up_to.go, #7651). Off (the baseline
	// and the arena's `heuristic-without:DeclineUpToPicks`) the answer is
	// never taken and the bot picks the least bad candidate, as when the
	// move list did not offer it.
	DeclineUpToPicks bool
	// ActivationWaitsForOwnStack holds, on the bot's own turn with only
	// its own items on the stack, an activation costing mana that targets
	// cards in its own graveyard, or makes creature tokens while an
	// item adds mana or cards (activation_own_stack.go, #7671).
	ActivationWaitsForOwnStack bool
	// PriceCombatCounterCasts adds to a creature cast before combat the
	// +1/+1 counters the bot's own declared your_combat rows put on it
	// this turn (combat_counters_cast.go, #7671).
	PriceCombatCounterCasts bool
	// LastManaTapKept charges a row that sacrifices its own source the
	// mana ability of the bot's it leaves with nothing to tap
	// (last_mana_tap.go, #7671).
	LastManaTapKept bool
	// BlockPricesSizeGrowth charges a blocker the bot loses whose size is a
	// count (Purpose.SizeCounts: Old Stickfingers' creature cards in its
	// graveyard, Lumra's lands) as the body it grows to over the next
	// sizeGrowthTurns turns, one more of what it counts each turn
	// (size_growth.go, #7730). Off (the baseline) it is charged at
	// today's size, so a 1/1 Stickfingers is spent before a vanilla 2/2.
	BlockPricesSizeGrowth bool
	// BlockChargesWither charges a blocker the bot keeps what the -1/-1
	// counters cost it that a wither or infect attacker's damage leaves on
	// it (CR 702.80a, 702.90b; size_growth.go, #7726). Off (the baseline)
	// a blocker that survives costs nothing, and Valgavoth (8/6) blocks a
	// 5/5 wither attacker and is a 3/1 for good.
	BlockChargesWither bool
	// CommanderAwaitsReturn answers CR 903.9a's "put it into the command
	// zone?" no when the commander is owed a return to the battlefield: a
	// delayed end-step return (Disorder in the Court) or a waiting dies
	// trigger that returns it (Supernatural Stamina, undying), read from
	// delayed_triggers and pending_triggers (commander_return_owed.go,
	// #7784). Off (the baseline) it goes home and the return is lost.
	CommanderAwaitsReturn bool
	// StackTriggerSweeps reads a triggered stack item's declared sweep
	// (aiseat.TriggeredItemSweep: its row's, or its source's card-level
	// sweep when that is its only triggered row) wherever a spell's is
	// read: the "dying anyway" share of a sacrifice (stackSweepShare)
	// and the doom a permanent is first seen under (itemDooms). Off (the
	// baseline) only a spell's sweep counts, and the bot let Bane of
	// Progress's trigger take the Forger's Foundry it could have
	// sacrificed to Lobelia's drain (trigger_sweep.go, #7803, judged56).
	StackTriggerSweeps bool
	// PlanEnterTreasures lets the Treasures a permanent makes as it enters
	// (the row's enters_treasures) pay for the turn plan's later casts,
	// when nothing else pays for the set (plan_treasures.go, #7871):
	// Prosperous Innkeeper, then Twinblade Assassins off four lands and
	// the Treasure. Off (the baseline) the plan counts no such mana, and
	// the bot cast the dearer creature and stranded the Innkeeper.
	PlanEnterTreasures bool
	// WantedRockCostsMana charges a mana rock given up to any cost its
	// untapped value and RampPerMana for each mana it makes that the
	// bot's other sources are then short of what it wants
	// (wanted_rock.go, #7872). Off (the baseline) it costs its board
	// value, 0.55 once tapped, and Bartolomé del Presidio ate Fellwar
	// Stone for a +1/+1 counter with a commander still to cast.
	WantedRockCostsMana bool
	// RockCountsCastCounters (#7811, cast_counter_mana.go) prices the cast
	// of a mana permanent whose computed row reads the charge counters its
	// cast puts on it (Everflowing Chalice's per kick, Astral Cornucopia's
	// X) at the mana those counters make. An unkicked Chalice makes none
	// and is no mana source. Off (the baseline) the card in hand reads as
	// one mana however it is cast, and the unkicked cast, the cheapest of
	// equal prices, is the one taken.
	RockCountsCastCounters bool
	// IdleRockPaysKicker (#8016, idle_rock_kicker.go) lets idleRock take
	// a mana rock cast with a kicker that costs only mana: Everflowing
	// Chalice kicked with mana that would otherwise go unused. Off (the
	// baseline) a kicked cast's optional_costs read as a non-mana cost,
	// so Chalice, which makes no mana unkicked, is never an idle rock.
	IdleRockPaysKicker bool
	// PriceKickedEach (#7823, kicked_each.go) reads a multikicker card's
	// kicked_each purpose: Wolfbriar Elemental's Wolf and Marshal's
	// Anthem's graveyard return, once for each paid kick. Off (the
	// baseline) the view loses it, and every kick count of the card is
	// priced the same, so the unkicked cast is the one taken.
	PriceKickedEach bool
	// OutletSacrificesLast prices an outlet's sacrifice of itself, in a
	// dying-anyway window where the same row offers other doomed
	// sacrifices, just under the cheapest of them, so the outlet goes
	// last. Off (the baseline) Viscera Seer scried off itself under its
	// own wipe while Skeleton Pirate and Cordial Vampire died for nothing
	// (outlet_last.go, #7853, judged59).
	OutletSacrificesLast bool
	// StackExileIgnoresIndestructible reads a removal spell on the stack
	// that declares RemovesByExile as taking an indestructible permanent
	// too (stack_doom.go, data70): Anguished Unmaking exiles Thassa, God
	// of the Sea, so the bot does not spend Endbringer's "can't attack or
	// block" on the god its own spell is already exiling. A destroy still
	// leaves an indestructible permanent where it is. On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:StackExileIgnoresIndestructible`.
	StackExileIgnoresIndestructible bool
	// StopCastLoops stops a loop of the bot's own casts: past
	// castLoopCap casts of the same move in one turn it no longer offers
	// itself that cast (cast_loop.go, data70: Oathsworn Vampire into
	// Marauding Raptor and Pitiless Plunderer ran out the arena's wall).
	// On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:StopCastLoops`.
	StopCastLoops bool
	// OwnFlickerSaves prices a declared flicker of the bot's own
	// nontoken permanent that a targeted opposing item on the stack
	// would remove as the save it is: the permanent comes back as a new
	// object (CR 400.7), so the item's target is gone (CR 608.2b)
	// (flicker_picks.go, #8027). Off (the baseline and
	// `heuristic-without:OwnFlickerSaves`) Ephemerate under Path to
	// Exile keeps the flat own-permanent price and is never cast.
	OwnFlickerSaves bool
	// OwnFlickerRepeatsEnters prices a declared flicker of the bot's own
	// nontoken permanent with an enters trigger by what that trigger
	// does again (entersValue of its declared purpose), so Ghostly
	// Flicker picks Cloudblazer over a Forest (flicker_picks.go, #8029).
	// Off (the baseline and `heuristic-without:OwnFlickerRepeatsEnters`)
	// such a pick keeps the flat own-permanent price.
	OwnFlickerRepeatsEnters bool
}

// DefaultConfig is the shipped tuning.
func DefaultConfig() Config {
	return Config{
		OrderLandDrops:     true,
		LandDropByTurnMana: true,
		LandDropColours:    true,
		LandDropReadsText:  true,
		// #8031: Bojuka Bog kept until a graveyard is worth it.
		HoldExileLand: true,
		// #6775: a checkland's entry read off the board.
		CheckLandEntry: true,
		// #6776: Bojuka Bog before Hallowed Fountain on an idle turn.
		IdleTaplandBeforeShock: true,
		// #6765: the land drop priced by the plays it leaves this turn.
		LandDropBySpend:  true,
		LandDropTwoTurns: true,
		// #6765: at most the one mana a tapped land costs.
		LandTwoTurnsOneMana: true,
		// #6765: the same turn without paying 2 life.
		PainlessLandBeforeShock: true,
		// #7050: a rock cast this turn pays for the spells after it.
		LandSpendRocks: true,
		// #6765: a battle land's entry read off the bot's basics.
		BattleLandEntry: true,
		// #6625: a spell with no target buys the land drop nothing.
		LandSpellNeedsTarget: true,
		Weights:              DefaultWeights(),

		PassThreshold:    0.25,
		InstantThreshold: 1.50,

		LeftoverWindows:   true,
		LeftoverThreshold: 0.00,
		SpellFloor:        1.30,
		TapByTiming:       true,
		WaitForMain:       true,

		LandValue:      8.00,
		SpellPerMana:   0.60,
		CommanderBonus: 1.50,
		// #3615: the first cast is worth more than a recast.
		CommanderFirstCastBonus: 1.50,
		PriceCommandZoneRows:    true,
		PriceGodDevotion:        true,
		ActivateBase:            0.50,
		RampPerMana:             1.00,
		RampWantCap:             7,
		// #5084: the curve for a self-sacrificing land search stays off
		// (it won no more in the arena); two turns' lead when it is on.
		RampCurveLead: 2,

		PricePurposes:       true,
		NetLandSwaps:        true,
		PriceTargetPurposes: true,
		PriceAuraPurpose:    true,
		HoldFlashSacrifice:  true,
		PriceReanimation:    true,
		DamageByLethality:   true,
		SweepFinishesDamage: true,
		DamageChip:          0.00,
		NetRemoval:          true,
		TutorWeight:         1.50,
		SelfMillWeight:      0.50,
		DiscardWeight:       0.60,
		TokenWeight:         0.50,
		AwakenLandShare:     0.75,
		BestowShare:         0.25,
		PriceSweeps:         true,
		DiscardCostByCard:   true,
		LastLandDiscard:     1.00,
		// #7983: and an alternative cost's discard alike.
		AltDiscardByCard: true,
		// #7814: a discard is priced against every source, tapped or not.
		DiscardCountsAllSources: true,

		// #3802, #3776: a body that leaves this turn, and a flip that wins.
		PriceTemporaryBodies: true,
		PriceFaceUpPump:      true,
		// #4302: a change until end of turn, priced by what it does now.
		PriceTemporaryEffects: true,
		PriceReconfigure:      true,
		// #7864: a first equip onto a host the move rule leaves it on.
		FirstEquipAtRest: true,
		// #7205: an attachment's host by what its grant adds there.
		PriceAttachHosts: true,
		// #7618: a free +1/+1 counter where it does the most.
		PriceCounterHosts: true,
		// #8113: a counter-doubling pick goes where the counters are.
		PriceDoubleCounterPicks: true,
		// #7669: and by the triggers its host's combat fires.
		PriceHostTriggers: true,
		// #7833: a host that is a creature this turn only keeps it this turn.
		AttachHostsLastTheTurn: true,
		// #4559: a mana sink spent last, an exile priced by what it takes.
		PriceGraveyardExile: true,
		SinkManaLast:        true,
		CombatGrant:         0.50,
		// #4312: a grant that saves a permanent, and evasion before
		// blockers.
		PriceGrantSaves:    true,
		PriceEvasionGrants: true,
		// #4324: haste priced by the {T} ability it unlocks.
		PriceHasteTapRows: true,
		// #4977: PriceCantBlock stays off (the price lost in the
		// arena); `heuristic-cantblock` turns it on.

		PriceDiscardPayoffs:   true,
		SelfReplacingDiscards: true,

		// #2480: Professional Face-Breaker's impulse for a Treasure.
		PriceImpulse:       true,
		OneShotManaAsToken: true,

		PriceExert:      true,
		ExertCostWeight: 1.00,

		// #3870: a mill cost priced like the dredge's mill.
		PriceMillCost: true,
		// #3966: a library exile cost priced like a mill, without the fuel.
		PriceLibraryExileCost: true,

		LandColorNeed:       0.30,
		SearchUntappedLands: true,
		DiscardByDistance:   true,
		DistanceDiscount:    0.60,
		DiscardSpellPerMana: 1.00,
		DeadWipeKeepShare:   0.25,
		PriceOwnUpkeep:      true,
		DiscardLandFloor:    2.50,
		// #6768: a surplus land is not kept over a spell.
		LandFloorCountsHand: true,
		// #6768: a castable rock in hand is a source toward the cap.
		RockCoversLand:      true,
		PlanTurnMana:        true,
		PlanMaxCards:        10,
		PlanLandDropsAsRamp: true,
		PlanFilterLands:     true,
		PlanRestrictedMana:  true,
		// #6767: Frantic Search's three lands pay for the next spell.
		PlanLandRefunds: true,
		// #7628: and a Treasure may start it when they all come back.
		PlanOneShotRefunds: true,
		// #7634: and the three the next spell's colours need.
		UntapForHand: true,
		// #8154: and a capped search offers the cards it wants most.
		SearchOrderByPick: true,
		// #4770: PlanTriggerMana stays off (no gain in the arena);
		// `heuristic-triggermana` turns it on.
		// A quarter off next turn: see ADR 0136's amendment of
		// 2026-10-09 for the reason.
		PlanRockTwoTurns:     true,
		PlanNextTurnDiscount: 0.75,
		PlanCommanderEngine:  0.50,
		PlanCountedDrawsLast: true,
		// #7622: Guttersnipe before the spells that trigger it.
		PlanCastPayoffsFirst: true,
		// #7622: Arcane Signet before the Clue its mana helps crack.
		RockFundsActivation: true,
		// #8066: an instant the activation strands anyway keeps no rock back.
		RockFundsPastUnpayableInstants: true,
		// #7589: Impact Tremors before the Goblins it pays on.
		PlanEnterPayoffsFirst: true,
		IdleLateRocks:         true,
		// #6920: a card drawn under Sheoldred costs 2 life.
		PriceDrawPunishers: true,
		// #7023: a token sacrificed under Bloodroot Apothecary costs 2 poison.
		PriceSacrificePunishers: true,
		PlanWeighTaxes:          true,
		PlanHoldInstants:        true,
		// #7495: a Phyrexian symbol's life against what its mana casts.
		PlanPhyrexianLife: true,
		// #6713: a card for an opponent is not worth Mystic Remora's {4},
		// and Ripples of Undeath's 3 life is read from its question.
		TaxManaPerCard: taxManaPerCard,
		ReadPromptLife: true,

		PricePutsFromHand:      true,
		PriceOwnPermanentPicks: true,
		PriceModePicks:         true,
		PriceExtraLandDrops:    true,
		PriceEntryCounters:     true,
		ExtraLandDropRecurring: 0.50,
		PriceLandfallPayoffs:   true,
		PriceLandfallDoublers:  true,
		PriceLandfallCasts:     true,
		LandfallPayoffKinds:    true,
		LandfallQuestCounters:  true,
		PriceFetchLandfall:     true,
		PriceTokenPayoffs:      true,
		PriceCastEnterPayoffs:  true,
		SearchEnterPayoffs:     true,
		PriceLifeGainPayoffs:   true,
		// #6922: Aurelia's five-attacker trigger.
		AttackPunishers: true,
		PunisherKill:    true,
		// #6921: Council's Judgment is removal at its best pick.
		PricePickedRemoval:      true,
		RemovalSeesAttackGrowth: true,
		// #6984: an optional sacrifice is worth its payoff.
		PriceSacrificePayoffs: true,
		// #7668: Bolg of the North, Cavalier of Night, Cornered Crook.
		PriceNamedSacrificePayoffs: true,
		SacrificeSurplusLands:      true,
		// data50: Spirit-Sister's Call's sacrifice buys its target back.
		SacrificeReturnsTarget: true,
		// #7804: Altar of the Wretched's pick reads its draw.
		SacrificePickReadsPayoff: true,
		// #7242: a discard sees flashback and a lethal life loss.
		DiscardSeesGraveyard: true,
		// #7242: and a {C} cost, and a draw that would deck the bot.
		DiscardSeesUncastable: true,
		// #7242: and removal or a counter is worth more than its size.
		DiscardKeepsAnswers: true,
		// #7242: and a card that returns itself costs little.
		DiscardSeesReturn: true,
		// #8144: and so does sacrificing it.
		SacrificeSeesReturn: true,
		// #7615: and what the bot's own board makes of the card.
		DiscardKeepsEntryPayoffs: true,
		DiscardKeepsVehicles:     true,
		DiscardKeepsScarceColor:  true,
		// #7615: one source, one pip; and the last land in hand.
		ShortPaysPipsOnce:    true,
		DiscardKeepsLastLand: true,
		// #7242: and a dead spell, spare ramp and a land with no drop.
		DiscardSeesDeadCards: true,
		// #6768: a flashback cheaper than the hand cast saves its mana.
		DiscardSeesCheapFlashback: true,
		PriceSelfEvasion:          true,
		PriceAnimateAttacks:       true,
		// #8194: and a copy of the card exiled with Mimic Vat.
		PriceExiledCopyTokens: true,
		// #7242: and what the discard gets.
		DiscardSeesGains: true,
		// #7318: Treasure Cruise delves seven when the hand can use the mana.
		DelveSavesMana:  true,
		PricePlusMinusX: true,
		// #6809: a copy of Hakbal's explore is worth its counters.
		PriceCopiedTeamCounters: true,
		// #6724: a mana engine is dear fodder for a payoff.
		PayoffManaEngines: true,
		// #6919: Vito's team lifelink is the damage it gains and drains.
		LifelinkTeamDrain: true,
		// #4991: spare tokens stay at their board value (the price lost
		// in the arena); two copies kept when it is turned on.
		SpareTokenKeep: 2,
		// #5083: PriceSourceCounters stays off (the price lost in the
		// arena); `heuristic-sourcecounters` turns it on.
		// #6809: a row that does not tap its source is priced by its
		// counter anyway.
		PriceUntappedSourceCounters: true,
		// #7008: nor is any other priced row that leaves its creature
		// untapped.
		PurposedRowsKeepBlocker: true,
		// #7837: Carrion Feeder's counter isn't priced when it sacrifices itself.
		SourceCounterSkipsSacrificedSource: true,
		// #7011: a creature token priced by its declared body.
		PriceTokenBodies: true,
		// #8173: an anthem in hand by the creatures it would pump.
		PriceHandAnthems: true,
		TokenBodyShare:   0.80,
		// #7916: and a face-down 2/2 a row declares it puts down.
		PriceFaceDownBodies: true,
		// #6665: so is a sorcery-speed row (outlast), which has no end
		// step to wait for.
		PriceSorcerySourceCounters: true,
		// #6809: Aftermath Analyst's lands, counted in the graveyard.
		PriceGraveyardLands: true,
		LandReturnPayoffs:   true,
		// #6665: Tinybones' discard.
		PriceOpponentDiscards: true,
		PriceNextSpellLife:    true,
		// #7896: Kaza's cheaper next spell.
		PriceNextSpellReductions: true,
		PriceBattlefieldTutors:   true,
		BattlefieldTutorWeight:   1.0,
		NextSpellLifeShare:       0.5,
		// #4320: a team pump priced by the attack it adds this turn.
		PriceTeamPumps: true,
		// #7797: firebreathing on an unblocked attacker.
		PumpUnblockedAttackers: true,
		// #6594: Overrun and Craterhoof are priced by the kill they make.
		PriceFinishers: true,
		// #7697: a team pump is priced once it is paid for.
		FinishersCountPayment: true,
		PriceKickedDamage:     true,
		// #7155: Return of the Wildspeaker's pump mode as a team pump.
		PriceModeTeamPumps: true,
		// #7786: and Akroma's Will's two pump modes together.
		CombineModeTeamPumps: true,
		// #6724: Gray Merchant's drain is a kill on board.
		DevotionDrains: true,
		// #6610: a kill this turn across several cards and combat.
		SearchLethal: true,
		// #7121: the swing at a taxed seat is what the mana pays for.
		KillPaysAttackTax: true,
		PingKills:         true,
		// #7362: no counter pings at a player short of a kill.
		PingsKeepTheBody: true,
		PriceEdictPicks:  true,
		// #6762: a locked life total and protection from everything.
		ReadLockedLife: true,
		// #6727: a lifelink blocker's gain counts against a kill.
		LifelinkBlocks: true,
		// #6638: Torbran's bonus counts in the swing and the kill.
		DamageAmplifiers: true,
		// #6610: Taunt from the Rampart opens a kill.
		CantBlockSpells: true,
		// #6699: removing a blocker opens a kill.
		KillRemovesBlockers:   true,
		KillCountsRemovalLife: true,
		// #7736: Swiftfoot Boots hastes the Kami that makes the kill.
		KillEquipsHaste: true,
		// #6724: Reality Shift's manifest blocks in its place.
		KillCountsFaceDown: true,
		// #7894: and its removal price nets that 2/2.
		RemovalNetsFaceDown: true,
		// #6724: the swing that kills goes before a sweep.
		SweepAfterKill: true,
		// #7738: a Hangarback's Thopters block the swing the sweep left.
		SweepAfterKillTokens: true,
		// #7715: removing Aurelia opens Valgavoth's commander hit.
		OpensCommanderTrack: true,
		// #7123: Selfless Spirit keeps its controller's board through
		// the bot's wipe.
		SweepSeesFreeSaves: true,
		// #6610: a kill line's own wipe goes last.
		KillWipeLast: true,
		// #6610: a forced draw's punishers, a blocked team's reflected
		// damage, and the seat an attack-count trigger kills.
		ForcedDrawKills:      true,
		SpellKillFirst:       true,
		ReflectedDamageKills: true,
		PunisherKillsSeat:    true,
		// #7631: an instant past the kill stays in hand.
		KillKeepsSpareInstants: true,
		// #6724: so does a cast that adds nothing to it.
		DevelopAfterKill: true,
		// #7576: but a kill piece on offer is cast before combat.
		DeferCastsKillPiece: true,
		// #7576: tokens entering under Purphoros count toward the kill.
		KillCountsEnterTokens: true,
		// #7210: and so does a spend that leaves the attack tax unpaid.
		HoldTaxedKillMana: true,
		// #7210: heads-up, though the swing does not kill, when it is
		// worth more than the spend.
		HoldTaxedSwingMana: true,
		// #6724: and the land drop goes before a kill line's cast.
		LandBeforeKill: true,
		// #7207: Greaves follows the creature the planner would send.
		MoveHasteByPlan: true,
		// #7283: and does not leave the commander bare for a small attack.
		HasteMoveGuardsCommander: true,
		// #7283: an equip that moves haste pays for its mana.
		HasteMovePaysMana: true,
		// #6724, #6791: dead to the crack-back anyway, swing.
		DeadAnywayAttacks: true,
		// #6610: one blocker cannot stop a menace attacker.
		MenaceBlocks: true,
		// #6724: Goreclaw's attack pump counts in the bot's own swing.
		OwnAttackPumps: true,
		// #7058: and its activated team pumps its open mana pays for.
		ActivatedPumpsInKill: true,
		// #7080: a Class's level is priced by what it adds.
		PriceClassLevels:       true,
		PriceClassLevelEffects: true,
		PriceClassLevelCasts:   true,
		PriceClassLevelBoard:   true,
		ClassLevelsNotSinks:    true,
		// #7708: a life-gain payoff under a lock never fires.
		LifeGainReadsLock: true,
		// #7709: a graveyard return with nothing to return is not cast.
		OwnReturnReadsGraveyard: true,

		// #8012: and Storm of Souls by the creatures it returns.
		OwnReturnPricesCreatures: true,
		// #6724: Hellrider's pings count in the bot's own swing.
		AttackPings: true,
		// #6610: and Tectonic Giant's 3 to each opponent as it attacks.
		SelfAttackDamage: true,
		// #6724: Beastmaster Ascension's anthem counts in the bot's own
		// swing.
		CounterAnthems: true,
		// #6724: Drana's first-strike hit grows the rest of the swing.
		FirstStrikeHitCounters: true,
		// #6868: and in the price of a swing that does not kill.
		PriceAttackPings: true,
		// #6728, #6726: the all-in push.
		KillTracksNow: true,
		// #6723: Adeline's Humans count toward an all-in kill.
		AttackTokensInKill: true,
		// #7205: and so do an attacker's own.
		SelfAttackTokensInKill: true,
		PushByKill:             true,
		DeathDrains:            true,
		PriceStackDoom:         true,
		// #6729: a first striker holds a trampler only if they can kill it.
		FirstStrikeTeam: true,
		// #6767: one removal card, its best pick held, is not spent on a
		// weaker one now.
		KeepBestPick: true,
		// #6767: an attacker's release is weighed against the best pick.
		BestPickInCombat: true,
		// #7608: a 1/1's attack at 40 life lets no held removal go.
		HoldThroughChip: true,
		// #6767: so is a blocker's.
		BestPickBlockers: true,
		// #6767: and an attacker's at the bot's planeswalker.
		BestPickAtWalkers: true,
		// #6719, #6660: removal priced by the threat to the bot.
		RemovalByThreat:  true,
		LethalClockFloor: lethalClockFloor,
		// #7213: the leader's boost grows with its lead.
		GradeLeaderBoost:   true,
		LeaderTieRatio:     1.1,
		LeaderRunawayRatio: 2.0,
		LeaderBoostMax:     2.0,
		// #7214: a lord is worth what its anthem gives.
		PriceLordAnthems: true,
		// #7213: Kaervek's damage is the cast spell's mana value.
		PriceCastMVDamage:   true,
		EnterDoomSkipsClock: true,
		// #6771: a commander whose hit takes the bot's last life.
		LethalHitByLife: true,
		// #6660: a commander that makes its seat's swing lethal.
		CommanderSwingLethal: true,
		// #7546: and counts the team growth its seat can pay for.
		CommanderReadsTeamGrowth: true,
		// #6771: a kill that needs this turn's marked damage is not held.
		ReleaseMarkedKills: true,
		// #6770: held removal keeps its mana when that is worth more.
		HoldRemovalMana: true,
		// #8045: and so does held removal with several picks.
		HoldRemovalEveryPick: true,
		// #3615: a toughness pump with nothing to stop waits.
		PriceIdlePumps: true,
		// #3615: a utility creature is worth its rows.
		PriceUtilityBodies: true,
		// #7635: and is cast before a plain equip.
		CreatureBeforeEquip: true,
		// #7635: a card that loses nothing by waiting waits.
		OneShotCastYields: true,
		// #6773: the least power that makes the kill.
		PushLeastPower: true,
		PushOverkill:   0.05,
		// judged38: the overkill charge never sinks a kill below a pass.
		PushOverkillCapped: true,
		// #3615: one all-in kill at a time, and no overkill.
		TrimLethalPush: true,
		// #3615: no counter for a spell that spares the bot.
		PriceCounterRelevance: true,
		KeepWipeReserve:       keepWipeReserve,
		// #8130: the wipe reserve shrinks with the threat it takes.
		WipeReserveUnderPressure: true,
		PriceCounterThreat:       true,
		KeepCounterThreat:        keepCounterThreat,
		// #6717: a counter by what it saves.
		PriceCounterSaves: true,
		// #7977: a counter's payment to the countered player.
		CounterPaysBack: true,
		// #7027: no counter at a spell that can't be countered.
		PriceUncounterable: true,
		// #7026: the last vote by the permanents its result removes.
		VoteByResult: true,
		// #7774: a tied player ballot at the opponent closest to winning.
		VotePlayersByThreat: true,
		// #6657: a counter at a spell aimed at the bot takes the pass bar.
		CounterBarAtMe: true,
		// #6676: producers before what reads them.
		OrderTriggers: true,
		// #6679: a trigger's target by what its row declares.
		PriceTriggerTargets: true,
		// #6712: a wipe into Syr Konrad or Cruel Celebrant pays the drains.
		PriceSweepDrains: true,
		// #8011: an assembled Sanguine Bond loop is the game.
		DrainLoopLethal: true,
		// #6710: a wipe before the bot's own bodies, and never deferred.
		PlanKeepsSweeps: true,
		// #6722: and before a ramp body it would kill, when it is paid without it.
		PlanSweepsPaidFirst: true,
		// #6716: an "up to six targets" clause is offered its six.
		FullestTargetSets: true,
		// #6711: Toxic Deluge's life is a price.
		PriceXLifeSweeps: true,
		// #6713: life is priced by what it buys.
		PriceLifeBuys: true,
		// #7056, #7057: and the life a spell's resolution takes.
		PriceResolutionLife: true,
		// #7060: a loyalty ability is not skipped for a hold.
		FreeBeforeHold: true,
		// #8102: and the free planar die is rolled before a hold.
		RollDieBeforeHold: true,
		// #7088: a free plus ability before a cast.
		LoyaltyBeforeCast: true,
		// #8186: but not over the same walker's dearer ability.
		BeforeCastYieldsToOwnLoyalty: true,
		// #7040: and a creature's enters removal is priced.
		PriceEnterRemoval: true,
		// #7653: and its edict, its counted size, its offspring copy and the
		// counters its own attack doubles.
		PriceEnterEdicts:    true,
		PriceCountedBodies:  true,
		PriceOffspring:      true,
		ExtraBodiesBlock:    true,
		PriceAttackDoubling: true,
		// #7716: and Loran's artifact or enchantment.
		PriceEnterDestroys: true,
		// #7654: enters steals, first-main rows and token doublers.
		PriceEnterSteals:   true,
		PriceFirstMainRows: true,
		PriceTokenDoublers: true,
		// #8168: and an upkeep row's life (upkeep_row_life.go).
		PriceUpkeepLifeRows: true,
		// #7986: and a per-opponent enters exile (enter_exile_each.go).
		PriceEnterExileEach: true,
		// #8104: a cast that takes the crown.
		PriceCrownCasts: true,
		// #8140: a Saga whose chapter I is a wipe.
		PriceSagaChapterSweep: true,
		// #8051: and one that damages an opposing creature.
		PriceEnterDamage: true,
		// #7900: an enters trigger's reanimation is priced with its return.
		PriceEnterReanimation: true,
		// #6724: Folio of Fancies under the bot's own Scrawling Crawler.
		PriceOwnDrawPunishers: true,
		// #6793: a symmetric damage engine is a race the bot must win.
		PriceSymmetricDamage: true,
		// #6658, #6719: an engine is priced with the board it grows.
		PriceEngineGrowth: true,
		// #6719: and an opposing engine's yield.
		PriceOpposingYield: true,
		BlockKillsYield:    true,
		// #7732: and a blocker's mana.
		BlockPricesManaCreatures: true,
		// #7723: and what a token's death pays beyond the token.
		BlockDeathSurplus: true,
		// #6719: and a draw engine's opponent_cast and draws_at_power rows.
		PriceDrawEngines: true,
		// #6793: a Descent that kills the bot first is worth answering.
		AnswerSymmetricDamage: true,
		// #6723: protection from a colour shuts out its blockers.
		ProtectionEvasion: true,
		// #6790: the library is a clock.
		PriceLibraryClock: true,
		DrawsKeepNextTurn: true,
		// #7563: no attack whose own trigger decks the bot.
		AttackDrawsCheckLibrary: true,
		// #3615: Aetherize answers an attack, not a board.
		PriceAttackerSweeps: true,
		PricePowerSweeps:    true,
		PriceColoredSweeps:  true,
		SweepXFloor:         true,
		// #8077: at low life, the wipe that stops the next lethal attack.
		SweepStopsNextKill: true,
		// #8078: a body cast in place of its own castable wipe pays for it.
		HeldSweepChargesBody: true,
		SurviveSavesByThreat: true,
		PriceNinjutsu:        true,
		// #7009: encore, unearth and Skeleton Crew by what they return.
		PriceGraveyardReturns: true,
		// #6879: a Ninja waits in hand for this turn's ninjutsu.
		HoldNinjas: true,
		// #8146: and the mana its ninjutsu needs.
		NinjutsuKeepsMana: true,
		// #6788: cast before a loot, and a phase-out is not removal.
		CastBeforeLoot: true,
		// #7634: the rest of the hand before Windfall.
		PlanHandDiscardsLast: true,
		PriceMayRummage:      true,
		// #7177: a held removal card is no free discard.
		DiscardKeepsHeldPick: true,
		// #7182: Seal of Cleansing is not sacrificed at itself.
		VoidSelfTargetSacrifice: true,
		PricePhaseOut:           true,
		// #6758, #6667: a copy is priced by what it does.
		PriceCopies: true,
		// #6879: a swap before damage has no later window.
		NinjutsuPassBar: true,
		// #3615: no removal at what it cannot remove.
		PriceWastedTargets: true,
		// data35: no edict at a player with nothing to sacrifice.
		EmptyEdictBullets: true,
		// #7088: exile answers an indestructible permanent.
		ExileIgnoresIndestructible: true,
		// #7088: so does a bounce.
		BounceIgnoresIndestructible: true,
		// #7088: and a modal spell's bounce mode.
		BounceModesIgnoreIndestructible: true,
		// #7086: shrinks on one creature add up.
		StackShrinkPicks: true,
		// #7086: and a creature a shrink kills has died.
		ShrinksAreDeaths: true,
		// #7086: a flicker removes only a token.
		PriceFlickers: true,
		// #7085: what the bot does not control is not its to give up.
		PriceForeignPermanentPicks: true,
		// #7090: an activated sweep pays its death drains.
		PriceActivatedSweepDrains: true,
		// #7090: a sweep's deaths make tokens and edicts.
		PriceSweepAftermath: true,
		// #6566: no removal at its own permanent.
		PriceOwnRemoval: true,
		// #6848: the bot's own seat is no later pick's first choice.
		OwnSeatLast: true,
		// #7781: a removal cast's own picks come after opponents'.
		RemovalOrdersOwnLast: true,
		// #8024: the cap keeps a graveyard's biggest cards.
		GraveyardTargetOrder: true,
		// #7854: a clause that helps its pick offers the bot's own first.
		BeneficialOrdersOwnFirst: true,
		// #6849: and a bare modal mode reads the card's "remove".
		BareModesRemove: true,
		// #7818: a Beneficial clause's own pick is not removal.
		BeneficialClauseKeeps: true,
		// #6568: one-for-one removal at a token keeps half its price.
		TokenRemovalShare: 0.5,
		// #6572: a +1/+1 counter trigger goes on its own creature.
		PriceBeneficialPicks: true,
		// A "you may" loop of its own is stopped (optional_loop.go).
		StopOptionalLoops: true,
		// A loop of its own through a target pick is stopped
		// (target_loop.go).
		StopTargetLoops: true,
		// #6918: Syr Konrad does not see his own death.
		DrainOthersOnly: true,
		// #6724: a fodder drain kill comes before the swing.
		DrainBeforeSwing: true,
		// #6610: a drain that wins the game starts at any window.
		DrainWinsNow: true,
		// #6724: Carmen's gain per sacrifice is in the drain count.
		DrainCountsSacrificeGain: true,
		// #7737: Reveillark's returns drain too.
		DrainCountsReturns: true,
		// #6895: and to the creature it helps most.
		PriceOwnPickGain: true,
		// #7098: an undeclared +1/+1 counter pick goes to its own.
		PriceUndeclaredCounterPicks: true,
		// #7098: a land pick goes to a land that is not also a creature.
		BeneficialLandsSkipCreatures: true,
		// #7536: a second everything counter goes to an unmarked land.
		BeneficialSkipsHeldCounters: true,
		// #7099: no second stun on a creature already stunned.
		StunSkipsStunned: true,
		// data55: and no stun on the bot's own creature.
		StunSparesOwn: true,
		// #7099: a copy's new target by what the copy does.
		PriceCopyRetargets: true,
		// #7099: and no pick at what this combat already kills.
		PriceCombatDoom: true,
		// #6767: except at a blocker whose removal frees the attacker.
		CombatDoomFreesAttackers: true,
		// #6719: a Saga is worth the chapters it has left.
		PriceSagaChapters: true,
		// #7211: an opposing damage payoff, Purphoros, is an engine.
		PriceOpposingPayoffs: true,
		// #7212: an engine commander's cap counts a turn of its engine.
		CommanderCapYield: true,
		// #6896: no trigger at a ward it cannot pay.
		PriceUnpaidWard: true,
		// survive1: a ward's life paid when the removal it guards is
		// what keeps the bot alive.
		WardPaysToSurvive: true,
		// #7830 (ward_own_removal.go).
		WardPaysForRemoval: true,
		// #7099: a face-down disguised or cloaked permanent has ward {2}.
		FaceDownWard: true,
		// #6897: a planeswalker near its ultimate, and no focus bonus
		// for a tax.
		AttackUltimates: true,
		UntaxedFocus:    true,
		// #6901: Solemn's draw, the lord's kill, Food at low life.
		SacrificeDiesCredit: true,
		DamageByKills:       true,
		// #8073: a lord's death shrinks a damaged blocker into lethal.
		DamageLordShrink: true,
		// #8167: and a block reads a lord's death shrinking its partner.
		BlockLordShrink: true,
		// #7316: a commander killed by the damage division.
		CommanderKillByRecast: true,
		// #7641: combat choices read the opposing board.
		KillReadsAbilityThreat: true,
		ProtectionReadsCombat:  true,
		// #6719: a commander picked by the bot's own trigger.
		CommanderPickByRecast: true,
		FoodByLife:            true,
		// #7475: the Food's life after the next swing.
		FoodReadsThreat: true,
		// #7141: flanking shrinks the bot's blockers.
		BlockReadsFlanking: true,
		// #7141: what a death in a block pays, on either side, and a
		// block the creature lives through before a chump.
		BlockLossPaysBack:      true,
		BlockKillPaysBack:      true,
		BlockSurvivorOverChump: true,
		// #6696: removal before a turn the bot can't cast in.
		ActBeforeLockedTurn: true,
		// #6696: Archivist of Oghma in response to a search.
		FlashBeforeSearch: true,
		// #6696: Vedalken Archmage before the artifacts it draws for.
		PriceCastEngines: true,
		// #7442: March from Velis Vel names the type of the most lands.
		LandTypePickCountsOwn: true,
		// #7532: no copy payment with nothing worth copying.
		CopyPaymentReadsTargets: true,
		// #7534: a ward's cost from its row, not the bare keyword.
		WardCostReadsRow: true,
		// #7534: no suspect at a creature already suspected.
		SuspectSkipsSuspected: true,
		// #7561: an undeclared +1/+1 counter row's pick.
		RowCounterPicksBeneficial: true,
		// #6699: no destroy at an indestructible permanent.
		PriceDestroyIndestructible: true,
		// #6917: a kill pays the death drains it sets off.
		PriceKillDrains: true,
		// #7960: Fireball's X is shared among its targets.
		PriceEvenSplitDamage: true,
		// #6917: and less what its own death makes.
		PriceVictimDies: true,
		// #7810: and less the creature its death steals.
		PriceVictimSteals: true,
		// #7959: Blue Sun's Zenith draws the bot its X.
		PriceTargetDrawsX: true,
		// #6665: Twitching Doll's Spiders by their size.
		PriceCountedTokens: true,
		// #7912: and Garruk's Wurms, a token for each land.
		PriceLandCountedTokens: true,
		// #8079: and Avenger of Zendikar's enters Plants.
		PriceEntersLandTokens: true,
		// #8111: and a search pick its found card's enters purposes.
		SearchPricesEnters: true,

		// #8006: and a sacrifice to another cost pays for those tokens.
		SacrificeReadsCountedTokens: true,
		// #6764: counters, explore and Brainstorm's top card.
		PriceFreeChoiceValue: true,
		// #7953: Yuriko's reveal drains by the card left second.
		TopCardsFeedRevealDrain: true,
		CounterOfferBarsAttacks: true,
		GrantsNeedAnAttack:      true,
		// #6764: a free turn face up is taken.
		PriceFreeFaceUp: true,
		// #6764: Deflecting Swat's new target, Merrow Reejerey's tap.
		PriceRedirectChoices: true,
		// #6764: Evercoat Ursine's free play.
		PricePlayFreePicks: true,
		// #7147: a hideaway hides its best free play.
		PriceHideawayPicks: true,
		// #7184: a searched shockland pays for its life, and a searched
		// basic counts next turn's casts.
		SearchLandFit: true,
		// #7183: an activation that only costs the bot is not made.
		RefuseEmptyActivations: true,
		// #7439: no copy of a card exiled with nothing.
		RefuseEmptyCopyRows: true,
		// #7625: Winter exiles a set that leaves another put.
		ExileKeepsNextPut: true,
		// #7625: a land out of the graveyard, by the hand it joins.
		GraveyardLandsByHand: true,
		// #7613: no activation that does nothing on this board, and no
		// mana for a mill without a plan.
		RefuseEmptyWhen: true,
		MillNeedsPlan:   true,
		// #7655: a mill that takes an opponent's last card is a kill, in any
		// window, and a sweep's damage to each opponent is damage.
		PriceDeckingMills:        true,
		DeckingMillBeforeMain:    true,
		PriceSweepOpponentDamage: true,

		PriceExilePuts: true,
		// #7643: an exiled card put in is the permanent it becomes.
		ExilePutsByBoard: true,
		// #7643: a cast that is the turn's last costs the best it bars.
		PriceCastLockout: true,
		// #7256: a token copy of another player's permanent.
		PriceOpposingCopyPicks: true,
		// #7575: nor a cast's copy of a legend it already has.
		CastCopiesReadLegends: true,
		// #7217: free activations wait for a later window.
		ActivationsWaitOffTurn: true,
		RampCreatureWaits:      true,
		// #7647: a free scry or surveil before the draw.
		LookBeforeDraw: true,
		// #7306: an undeclared mode bullet read from its text.
		ModeBulletsReadText: true,
		DestroyAnotherOnly:  true,
		// #7184: and reads the commander's colours and the lands in hand.
		SearchColorsAhead: true,
		// #7343: and fills the colour a card is short of first.
		SearchFillsShortColor: true,
		// #7612: one price for a land, wherever one is picked or given up.
		PriceLandWorth: true,
		// #7184: and next turn's unlock counts for a tapped entry too.
		SearchNextTurnAnyEntry: true,
		// #7249: a computed mana row reads as what it adds now.
		ReadComputedMana: true,
		// #7258: a land given up by the colours it makes.
		LandGiveUpColors:        true,
		CostSacrificeLandColors: true,
		// judged61: keep the basics a battle land in hand needs.
		LandGiveUpKeepsEntry: true,
		// #7496: a creature an opponent takes unless a land goes.
		PriceControlTax: true,
		// #6764: Oblivion Sower's lands from an opponent's exile.
		PriceForeignExilePuts: true,
		// #6764: Currency Converter's pick by the token it makes.
		PriceConvertPicks:        true,
		PriceTokenCopyPicks:      true,
		SacrificePickPayoffs:     true,
		LeftoverKeepsTreasures:   true,
		LeftoverTreasureBuysMana: true,
		// judged62: an equip paid with the Treasure it replaces.
		EquipKeepsAttachedTreasure: true,
		// #8115: nor, after combat, one that is itself an Equipment.
		EquipKeepsTreasureEquipment: true,
		// #7401: a keep pick and an engine's sacrifice.
		SacrificeKeepsEngines: true,
		// #7615: an edict's pick reads the battlefield.
		SacrificePicksReadBoard: true,
		// #7615: and Undead Butler's death by what it would return.
		DeathsReadReturns: true,
		// #7443: not by sacrificing an Eldrazi Scion.
		LeftoverRampSparesCreatures: true,
		// #7184: and reads where the search puts the land.
		SearchReadsDest: true,
		// #7184: and counts next turn's land drop from the hand.
		NextTurnHandLand:   true,
		PaymentKeepsTarget: true,
		SpareRockFullWant:  true,
		RemovalRowsHarmOwn: true,
		CastReadsWard:      true,
		// #7829 (ward_activate.go, ward_targets.go).
		ActivateReadsWard: true,
		WardReadsAttached: true,
		// #7266: and reads a conditional land's entry off the board.
		SearchEntryByBoard: true,
		// #7224: a searched fetch or bounce land is one more landfall.
		SearchLaterLandfall:   true,
		ReserveCountsBlockers: true,
		// #7284: but not over a certain planeswalker kill.
		ReserveYieldsToWalkerKill: true,
		// #7611: attacks that can't go wrong, at the right target.
		WalkerKillBeforeAttrition: true,
		// #8017: a race's leftover attacker kills a planeswalker.
		RaceSpareKillsWalker: true,
		WideKeepsOpenSeats:   true,
		AttackGangFullWorth:  true,
		// #7611: a vigilant bounce-off goes at the planeswalker.
		WalkerBounceOff: true,
		// #7284: and yields while no crack-back comes near a kill.
		ReserveYieldsToCrackBack: true,
		FightRowsHarmOwn:         true,
		FightRowsReadEnrage:      true,
		FightRowsReadOutcome:     true,
		FightReflectsDamage:      true,
		OwnFlickersPriced:        true,
		IdleKeywordGrants:        true,
		IdleCombatRows:           true,
		CombatGrantWindows:       true,
		PriceKeywordChoices:      true,
		PriceKeywordCounters:     true,
		PriceNamedOptions:        true,
		HasteNeedsOpenAttack:     true,
		SpareRockHandNeed:        true,
		HandRockMatchesMana:      true,
		HandRockNextTurn:         true,
		ManaSourceWaitsForUse:    true,
		SpareRockHoldsInstants:   true,
		LandfallTeamCounters:     true,
		// #6719: Seal of Cleansing waits for a threat.
		OneShotAnswersWait: true,
		// #6770: Arachnogenesis is a shield.
		ShieldsMakeBlockers: true,
		// #7286: a copy that enters as a 0/0 adds nothing.
		CopyPickSeesToughness: true,
		// #7442: March from Velis Vel needs a land with a nonbasic type.
		CastNeedsLandTypes: true,
		// #6923: Living Death by whose creatures come back.
		PriceMassReturns:     true,
		RememberEnterPayoffs: true,
		// #6763: fights, pings, Terastodon, Druid Class and Bojuka Bog.
		PriceTargetOutcomes: true,
		// #6763: a kill takes a mana creature's mana too.
		KillPricesManaCreatures: true,
		// #6767: an attack tax is priced with the attacks it stops.
		PriceAttackTaxRelief: true,
		// #7070: removal skips what a sweep on the stack already takes.
		PriceStackSweeps: true,
		// #7073: an opponent's damage amplifier is priced by its damage.
		PriceOpponentAmps: true,
		// #7071: a reanimated blocker in front of a lethal commander.
		ReanimateBlocksLethal: true,
		// #7901: Whip of Erebos's return and its team lifelink.
		PriceReanimatingEngines: true,
		// #7072: an Aura spell is countered by what it gives its host.
		CounterPricesAuraGrant: true,
		// #6764: a rock is no keeper past the mana wanted.
		SurplusRocks: true,
		// #6768: an Equipment with no creature to go on is no keeper.
		IdleEquipmentKeep: 0.5,
		// #6715: Oran-Rief by what entered this turn.
		PriceEnteredCounters: true,
		// #6699: -1/-1 counters on the creature they cost least.
		PriceShrinkPicks: true,
		// #7615: and a creature they kill pays its death rows.
		ShrinkPicksCreditDeaths: true,
		// #6968: a tap is worth what it stops.
		PriceTapPicks: true,
		// #7319: a tapper stops the attacker it taps.
		TapStopsAttackers: true,
		// #7137: a land Aura's mana is priced at its whole host.
		WholeLandAuraBenefit: true,
		// #7041: Bident of Thassa's forced attack.
		PriceForcedAttacks: true,
		// #7164: and its mana kept for an opponent's turn.
		HoldForcedAttackMana: true,
		// #7154 (mass_goad.go).
		PriceMassGoad: true,
		// judged62: Immortal Obligation heads-up is a gift.
		GoadedReturnNeedsTwo: true,
		// #6969: no instant held into the cleanup's discard.
		ReleaseBeforeCleanup: true,
		// #7608: a spare card is discarded before held removal.
		CleanupKeepsAnswer: true,
		// #6970: an answerable kill keeps its spare attackers.
		MarginAtAnswerableKill: true,
		// #6715: and an activation's, and Liliana's sign.
		PriceBeneficialRows: true,
		BeneficialSelfPick:  true,
		// #7074: a rummage's discard buys its draws.
		PriceRummageDraws: true,
		// #6924: Alexios is the opponents' even while the bot holds it.
		PricePassingControl: true,
		// #6924: and a sweep that takes it is the opponents' loss.
		SweepPassingControl: true,
		// #6924: an answer kept for the Alexios the bot holds.
		KeepAnswerForPassing: true,
		// #7840: but not for one the bot owns, which can't attack it.
		PassingControlSparesOwner: true,
		// #6665: adapt by its counters.
		PriceAdapt: true,
		// #8001: and an adapt row with a cost clause after it.
		AdaptReadsCostClause: true,
		// #7010: Monstrosity X by its announced X.
		PriceMonstrosityX: true,
		// #3615: an edict row by what the opponents sacrifice.
		PriceEdictRows: true,
		// #8187: and a greatest-power edict by the creature it takes.
		PriceGreatestPowerEdict: true,
		// #7079: a granted row pays for the card it sacrifices.
		ChargeGrantedSacrifice: true,
		// #7081: Grist's −2 by what it destroys less what it sacrifices.
		PriceRowSacrificePayoffs: true,
		// #7771: its prompt after Grist has left the battlefield.
		SacrificePayoffReadsLeftSource: true,
		// #3615: monstrosity and adapt are not repeatable sinks.
		OneShotCountersNotSinks: true,
		// #6750: an activation is not stacked on one that already takes
		// its pick.
		AbilitiesOnStack: true,
		GrantsOnStack:    true,
		// #7025: a trigger does not repeat a pick its batch-mate takes.
		SpreadTriggerPicks: true,
		// #7831: a loyalty destroy and an enters destroy on the stack.
		StackDestroyRows: true,
		// #7963: a permanent its own upkeep trigger sacrifices.
		StackSelfSacrifice: true,
		// #3615: undeclared removal on the stack counts.
		PriceStackRemoval: true,
		// #3615: Peregrine Drake untaps the bot's own lands.
		PriceUntapPicks: true,
		// #7134: Magus of the Candelabra untaps for the mana it nets.
		PriceLandUntaps: true,
		UntapPickByMana: true,
		// #7772: no untap of an untapped source.
		SelfUntapReadsTapped: true,
		// #3615: Fact or Fiction's piles, split and picked.
		PricePiles: true,
		// #3615: a surveil bins what a scry would bottom.
		PriceSurveil: true,
		// #3615: a sacrifice gives up the token, not the commander.
		PriceSacrificeLoss: true,
		// #3615: a scry reads the mana the bot will have when it draws.
		ScryBySources: true,
		// #7331: the next draw reads the lands in hand and the reach.
		DrawFitsMana: true,
		// #7331: an instant it can cast is worth a card.
		DrawKeepsInstants: true,
		// #7331: a creature a free return brings back is not lost.
		BinnedCardsReturn: true,
		// #7331: nor is a card that returns itself.
		BinnedCardReturnsItself: true,
		// #7331: nor is an engine nothing fires worth a draw.
		RareCastEngines: true,
		// #3615: Smothering Tithe is not paid out of this turn's casts.
		PriceTaxBeforeMain: true,
		// #7501: against the casts the main phase makes, with its mana.
		TaxReadsMainPhase: true,
		// #7574: Academy Loremaster's draw against its spell tax.
		PriceDrawTax: true,
		// #3615: a promised gift costs what it gives, and goes to the
		// opponent it helps least.
		PriceGifts: true,
		// #3615: a harm goes to the leader, a benefit to the weakest.
		PricePlayerChoices: true,
		// #6593: a draw of X, of a count or of a pile is priced by its
		// cards, and a card past the hand-size room by a quarter.
		PriceCountedDraws: true,
		PriceDrawRoom:     true,
		// #6714: a symmetric draw gives the opponents their cards too.
		PriceSymmetricDraws:      true,
		PriceFixedSymmetricDraws: true,
		// #7138: Hydroid Krasis's half-X draw.
		PriceHalfXDraws: true,
		// #8015: "create X tokens" by its X.
		PriceXTokens: true,
		// #6703: a counted sweep is priced by its count.
		CountSweeps: true,
		// #6756.
		LeftoverDiscardCasts: true,
		// #6757.
		ShieldsStand: true,
		// #6757: a benefit aimed at the bot's creature is no threat.
		BenefitsNoThreat: true,
		// #7535: "the goad ends" is no threat.
		GoadEndsNoThreat: true,
		// #7855: a spell a Chalice trigger counters dooms nothing.
		DoomSkipsCounteredSpells: true,
		// #7976: an alternative cost's sacrifice is a sacrifice.
		AltCostSacrificeLoss: true,
		// #6700: a bite's damage comes from the biter.
		PriceBites: true,
		// #6696: a land drop that decks the bot.
		LandfallKeepsLibrary: true,
		// #7124: a draw past the hand under the library horizon.
		DrawsKeepHorizon: true,
		// #7367: Valakut Exploration's card is kept under the horizon.
		HorizonKeepsPlayableExile: true,
		// #6763: a fight prompt and Summoner's Sending's counter.
		PriceFightPrompts: true,
		// #7617: a yes is priced by what it costs the bot.
		DeclineOwnLoss:   true,
		PriceTapOffers:   true,
		PriceUpkeepDraws: true,
		TaxKeepsRemoval:  true,
		// #8101: nor from an attack tax.
		AttackTaxKeepsRemoval:  true,
		GiftDrawPayoffs:        true,
		UnsupportedCasts:       true,
		PriceUpkeepEdicts:      true,
		PriceExileTokenCounter: true,
		// #7588: what an exiled card lends the bot's permanents.
		PriceExileLends: true,
		// #6696: a search for lands that decks the bot.
		SearchKeepsLibrary: true,
		// #6700: a blocker sacrificed before damage pumps the attackers.
		EarlyDeathGrowth: true,
		// #6595: a planeswalker's loyalty and an Altar's outlet.
		PricePlaneswalkerLoyalty: true,
		PriceSacOutlets:          true,
		PriceEngineYield:         true,
		// #8070: an end-step token maker's yield.
		PriceEndStepTokens: true,
		// #7720: a minus ability that leaves the walker in reach.
		PriceExposedLoyalty: true,
		// #6595, round 6: Bristly Bill's doubling and the deaths of the
		// opponents' creatures for Blood Artist-style drains.
		PriceTeamCounters: true,
		DeathsAnyCreature: true,
		// #6596: instant removal waits for an opponent's turn.
		HoldInstantRemoval: true,
		// #7269: a cast offered once is never held.
		OnceOfferedCastsSkipHolds: true,
		// #6719: a chip attack does not spend held removal.
		HoldOpensAttackMin: 1.50,
		// #7631: nor does one worth exactly the bar, and removal at the
		// bot's own permanent buys nothing.
		OpensAttackBarExact:    true,
		OwnRemovalKeepsNoProxy: true,
		// #6696: leftover mana does not spend a removal card.
		LeftoverKeepsAnswers: true,
		// #6691: an opponent's stack item releases it only when the item
		// targets its pick.
		HoldRemovalThroughStack: true,
		// #6719: nor does an Equip that does not shield it.
		HoldThroughEquip: true,
		// #6767: an opened attack releases removal at sorcery speed only.
		OpensAttackOnEmptyStack: true,
		KeepAnswers:             true,
		KeepAnswerThreat:        keepAnswerThreat,
		// #6596: a shield is priced by its save, and the main phase keeps
		// mana open for an instant worth more on the opponents' turns.
		PriceShieldSaves: true,
		// #7169: a fog that does something else too.
		ShieldsWithExtras: true,
		// #8046: and not against an exile when it only grants indestructible.
		ShieldSkipsExile: true,
		// #8076: a Zenith waits for a much bigger X.
		XSearchWaits: true,
		// #6770: and against half the bot's life, not only all of it.
		FogSavesHalfLife: true,
		// #8145: and a plain fog.
		HalfLifePlainFogs: true,
		HoldUpMana:        true,
		// #8047: and the cheapest, narrowest of equal shields first.
		ShieldSpendTieBreak: true,
		// #6593: a draw instant is cast in the end step before the bot's
		// turn.
		HoldDrawsForEndStep: true,
		// #7598: unless it may find this turn's land drop.
		DrawFindsLandDrop: true,
		// #6770: the held draw's X leaves room for development.
		EndStepDrawLadder: true,
		// #6593: the end step's cast of a held draw is worth more than
		// the main phase's.
		EndStepDrawEdge: 1.0,
		EndStepDrawRoom: true,
		// #6770: Aetherize is held against a lethal attack.
		HoldAttackBounce:        true,
		AttackBounceSweepsBoard: true,
		// #6770: a counterspell guards a kill set up for next turn.
		CounterGuardsKill: true,
		KillGuardValue:    8.0,
		// #6770: and against a creature whose enter payoffs kill it.
		CounterGuardsLife: true,
		// #6696: a counter at Grave Pact by the creatures it takes.
		PriceEdictEngines: true,
		// #7203: a counter at Overrun by the swing it makes, at Dread
		// Return by the body it returns.
		CounterTeamPumps:    true,
		CounterReanimations: true,
		// #7206: Pongify at its own creature the stack already takes.
		SalvageDoomedOwn: true,
		// data31: not while its own counter keeps the permanent.
		SalvageYieldsToOwnAnswer: true,
		// data86: and not under a removal that gives as much back.
		SalvageNetsDoomReturn: true,
		// #7749: a tapped land it destroys is lost untapped.
		OwnLossUntapped: true,
		// data70: an opponent's tapped rock is removed untapped too.
		OpposingLossUntapped: true,
		// #6593 round 13: card selection waits for the end step too, and
		// Fact or Fiction's kept pile is half of what it reveals.
		HoldSelectionForEndStep: true,
		PricePileHalf:           true,
		// #6680: a flash creature waits for the opponents' turns.
		HoldFlashCreatures: true,
		// #7733: and its pass keeps the sorcery-speed casts.
		FlashHoldCastsTheRest: true,
		// #7718: and a modal instant fired at players.
		HoldModalInstants: true,
		// #7791: an attack releases it only for a block worth making.
		FlashReleaseNeedsABlock: true,
		// #6692: a mana sink waits for the stack to resolve.
		SinkWaitsForStack: true,
		// #7584: a drain counted from the board is worth what it takes.
		PriceCountedLifeLoss: true,
		// #6770: a sink does not spend a held answer's mana.
		SinkKeepsHeldMana: true,
		// #7083: holdUp charges a row's cost; the sink keeps a shield's.
		HoldUpChargesRows: true,
		// #6770: what the bot can activate later leaves a held answer's mana.
		LaterActivationsKeepAnswer: true,
		// #6770: nor does a tapped surveil the end step makes as well.
		LaterCardFlowKeepsAnswer: true,
		// #7084: an instant-speed spend keeps a held card's mana.
		InstantKeepsHeldMana: true,
		// #6770: an instant-speed spend keeps a held X draw's X.
		InstantKeepsHeldX: true,
		// #6770: an activation leaves a held counterspell's mana.
		ActivationsKeepAnswer: true,
		// #7115: a special action does not spend a held answer's mana.
		HoldUpChargesSpecials: true,
		// #7116: a shield is held against commander damage, and may be a flash
		// creature.
		HoldCommanderShields: true,
		// #7175: an optional self-mill keeps the library's floor.
		MillsKeepLibrary: true,
		// #7186: a duel's face burn waits for reach.
		DuelFaceBurnReach: true,
		// #8055: and its opening removal takes the mana creature.
		DuelOpeningDorkKill: true,
		// #8065: and a held kill is cast before its pick outgrows it.
		ReleaseBeforeOutgrow: true,
		// #7117: a declared row's life is a cost, not a second payoff.
		DeclaredRowsPayLife: true,
		// #7187: so is a rider row's.
		RiderRowsPayLife: true,
		// #7626: a Food nobody can eat is cheap, and the Greaves go back to
		// the commander after combat.
		ReadLifeGainLock:           true,
		ShieldCommanderAfterCombat: true,
		// #7150: an equip that frees an attacker from a kill, and a counter
		// moved to where it grows.
		EquipSplitsKill:   true,
		PriceCounterMoves: true,
		// #7150: a double striker's kill is counted when the push is trimmed.
		TrimCountsLethalCombat: true,
		// #7150: one colourless mana answers no kill.
		MarginReadsAnswerMana: true,
		// #7025: a threatened creature is worth its attack this turn, not its
		// removal.
		PriceThreatens: true,
		// #7712: its sacrifice outlet is on the battlefield.
		ThreatenBoardOutlets: true,
		// #7119: an offer is weighed against what it replaces.
		PriceReplacedValue: true,
		// #7120: an activation that costs nothing is taken.
		PriceFreeActivations: true,
		// #3615 judged19: Skullclamp's equip is priced by its draws.
		PriceClampDraws: true,
		// #7149: a sacrificed rock costs its untapped value.
		SacrificedRockUntaps: true,
		// #7146: a clamp goes on the creature it kills first.
		ClampKillsFirst: true,
		// #8007: a clamp's kill draws for every clamp on the host.
		ClampCountsHostDraws: true,
		// #7243: a clamped creature's Equipment stays.
		ClampKeepsEquipment: true,
		// #7148: a player pick goes where it gains the most.
		PricePlayerPickGains: true,
		// #7472: a "target player draws" pick is our own draw.
		PricePlayerDrawPicks: true,
		// #7629: a dead creature's trigger is priced by what it does.
		PriceDepartedSources: true,
		// #7629: an edict goes where it takes the most.
		AimEdictsByLoss: true,
		// #7629: a mana creature is not the first body given up.
		// #7629: a proliferate ages an opponent's cumulative upkeep.
		ProliferateAgesTheirs: true,
		// #7629: no removal at what the bot's own spell already takes.
		OwnSpellTakesPick: true,
		// #7629: a counter keeps the bot's own spell doing its work.
		CounterOpposingShields: true,
		// #6655: an enters trigger with nothing to return.
		ChargeIdleReturns: true,
		// #7099: a ping that only feeds an enrage creature is a loss.
		DamageFeedsPayoffs: true,
		// #6655: an enters effect that does nothing now.
		ChargeIdleEnters: true,
		// #6655: Dockside Extortionist's Treasures.
		PriceCountedTreasures: true,
		// #7022: a stolen permanent leaves with its owner.
		StealLeavesWithOwner: true,
		// #7782: a steal at its own permanent does nothing.
		StealOwnDeclined: true,
		// #7061: its own Teval's life is part of a cast's price.
		ChargeOwnCastLife: true,
		// #7081: an Aura exiles its host for what that is worth, and a hand land
		// needs a land in hand.
		PricePreconRows: true,
		// #7099: a pick in combat reads the damage already coming.
		DamagePicksReadCombat: true,
		// #6719: a pick by what the trigger does, and an Aura on a land.
		PickByOutcome:  true,
		PriceLandAuras: true,
		// #6665: a row that cheats a card out is worth the card.
		PriceUnusedRows: true,
		// judged62: Aetherworks Marvel's free cast off the top six.
		PriceFreeCastTopCount: true,
		// #7150: Steel Overseer's free tap and a haste equip.
		FreeArtifactTeamCounters: true,
		EquipHasteToFresh:        true,
		// #7150: a sacrifice the end step brings back, and what a returned
		// creature's entry pays.
		SacrificesRecur:  true,
		ReturnsPayEnters: true,
		// #7150: a draw that untaps the lands it costs, and a fetch for the
		// end step's draw.
		RefundedDrawNow:     true,
		FetchForEndStepDraw: true,
		// #7139: a planeswalker a block keeps alive is worth its board value at
		// the loyalty left.
		BlockKeepsWalkerAlive: true,
		// #7913: and is worth at least what it cost.
		BlockKeepsWalkerAtCost: true,
		// #7294: an impulse pick takes a card the bot can play this turn.
		ImpulsePickPlayable: true,
		// #7295: a switch is priced by what it does to each creature.
		PriceSwitchPicks: true,
		// #7296: damage that kills an opposing walker is worth the walker.
		DamageKillsWalker:    true,
		EquipStaysOnAttacker: true,
		DoomedTapRows:        true,
		// #7140: an attacker that dies into tokens is worth less to kill.
		BlockPricesDeathTokens: true,
		// #7140: a clamped blocker's death draws, into the opponents' punishers.
		BlockReadsClampDeaths: true,
		// #7140: bodies my sweeper takes next turn are nearly spent already.
		BlockBeforeOwnSweep: true,
		// #7639: that sweeper pays my death payoffs too.
		BlockSweepPaysDeaths: true,
		// #7639: an opponent's death drains are life I don't have to spend.
		BlockReadsDeathDrains: true,
		// #6791: a creature card chumps when the next swing kills either way.
		BlockDeadEitherWay: true,
		// #6791: the attackers' death triggers in what a combat takes.
		BlockDeathTriggers: true,
		// #6791: a card that must chump next turn chumps now for more.
		BlockChumpNow: true,
		// #6791: ground bodies do not stop the next swing's fliers.
		BlockEvasiveSwing: true,
		// #6791: a spare token chumps a hit that kills in three.
		BlockSpareToken: true,
		// #6764: a declined put that draws is worth the card.
		PriceDeclineDraws: true,
		// #6715: a walker's cast counts the removal it lands with.
		PriceLandingAbility: true,
		// #7633: or the sweep.
		PriceLandingSweep: true,
		// #7243: a clamped creature is not charged for keywords that end this
		// turn.
		ClampDropsTemporary: true,
		// #7146: an X/1 costs at most a card and its mana to clamp.
		ClampReplacementLoss: true,
		// #7146: a clamped creature given to a sacrifice draws.
		CreditClampDeaths: true,
		// #7146: an impulse with no mana left plays only a land.
		ImpulseNeedsMana: true,
		// #7147: a pick into hand is priced as a card in hand.
		LibraryPicksByHand: true,
		// #8068: and a tutor's pick to hand or top.
		TutorPicksByHand: true,
		// #7623: removal picked into hand is worth what it removes.
		LookPicksPriceAnswers: true,
		// #7623: a look's pick far from castable is discounted per mana.
		LookPickFarDiscount: true,
		// #7147: a looked-at removal is worth what it would remove.
		LookWantsAnswer: true,
		// #7411: a tutor's pick reads the board.
		TutorReadsBoard: true,
		// #6610: and a wipe that kills through the bot's death drains.
		TutorSeesWipeKills:    true,
		SacrificeKills:        true,
		TutorIdleRemovalShare: tutorIdleRemovalShare,
		TutorSpareRampShare:   tutorSpareRampShare,
		TutorLethalShare:      tutorLethalShare,
		// #7411: a looked-at card says what it does.
		ReadLookPurposes: true,
		// #7147: a search into the graveyard is priced by what the card does
		// there.
		PriceGraveyardSearch: true,
		// #7566: and by its graveyard plans.
		GraveyardPickByUse: true,
		// bot108: and a creature is priced as its reanimation will price it.
		GraveyardPickReturnedWorth: true,
		// #7643's audit: and so are the cards a look bins.
		LookBinsByUse: true,
		// #7643's audit: Worldspine Wurm doesn't stay there.
		GraveyardLeaversWorthless: true,
		// #7899: and an escape keeps the creature cards it can bring back.
		FuelKeepsReanimationTargets: true,
		// #7147: a searched bounce land gives back a land drop.
		SearchBounceLand: true,
		// #7147: a manifested creature card can be turned face up.
		ManifestKeepsCreature: true,
		// #6699: a graveyard return is priced by what the card does.
		PriceReturnedCards: true,
		// #7579: Exhume by the creatures it returns, and no mana paid to
		// return a card castable from the graveyard.
		PriceEachPlayerReanimation: true,
		ReturnRowSkipsCastable:     true,
		// #8136: no regrowth into a hand the cleanup trims.
		ReturnReadsHandRoom: true,
		// #7895: Arcane Bombardment's free copy.
		PriceGraveyardCopyCasts: true,
		// #7577: a self-exiling trigger is not aimed at its own source.
		SelfExilePickSkipsSource: true,
		// #7579: a card castable from the graveyard gains less from a regrowth.
		RegrowthSkipsCastable: true,
		// #6719: a commander two or three hits from killing the bot is priced
		// nearer its full value.
		PriceCommanderClock: true,
		// #6719: Krenko beside Purphoros at 6 life is priced at LethalClockFloor
		// or more.
		PriceLethalTokenEngine: true,
		// #7633: so is Scrawling Crawler when the next draws kill the bot.
		PriceLethalDrawPunisher: true,
		// #6767: Syr Konrad under a Bojuka Bog trigger at 1 life is answered.
		AnswerGraveyardKill: true,
		// #6767: Utter End at a Blood Artist sets off no death drain.
		ExilesSetOffNoDeaths: true,
		// #6767: Damnation before the Faithless Looting that may discard it.
		PlanSweepBeforeLoot: true,
		// #7260: Copy Land takes the blue source, not a fifth Forest.
		PriceCopiedLand: true,
		// #7148: a gift to a chosen opponent goes where it helps the bot's rivals
		// least and pays the bot most.
		PriceOpponentGifts: true,
		// #7302: Sylvan Library names the spare lands, not the spell.
		PriceSylvanPick: true,
		// #7089: removal at an attacker is credited with the kill it stops.
		CreditAttackerRemoval: true,
		EvasiveAttackSave:     true,
		// #7172: a Fog creature is sacrificed under removal before a
		// lethal attack.
		FogBeforeRemoval: true,
		// #7087: a held draw's life gain is cast against lethal combat.
		DrawSavesFromLethal: true,
		// #7087: and against a burn spell or drain on the stack.
		LifeSaveReadsStack: true,
		// #6696: a cast waits for the bot's own stack items.
		CastWaitsForOwnStack: true,
		// #7015: and for its own land search, a fetch land cracked first.
		CastWaitsForOwnLandSearch: true,
		// #8035: and for its own mana rock or dork spell.
		CastWaitsForOwnManaSpell: true,
		// #6700: an activation that costs mana waits for the main phase.
		ActivationsWaitForMain: true,
		// #6700: so do cycling and a cast another permanent gives flash.
		WaitForMainFromHand: true,
		// #8067: and Krenko waits for the Goblin in hand.
		CountActivationsWaitForMain: true,
		// #6719: untargeted triggers on the stack leave nothing to answer.
		WaitPastTriggers: true,
		// #8147: and so does "the goad ends", which does nothing.
		WaitPastGoadEnds: true,
		// #7828: the upkeep's punisher cast goes at a far better pick.
		PunisherPickAtBest: true,
		// #6615: a crew that can neither attack nor block is not taken.
		PriceIdleCrew: true,
		// #6642: the lookahead's shape, used only with Lookahead on.
		LookaheadWidth:    3,
		LookaheadWeight:   1.0,
		LookaheadNextTurn: 0.5,
		LookaheadMaxCards: 200,
		// A crew before attackers is priced by the Vehicle's attack.
		PriceCrewAttacks: true,
		// #6681: a plus loyalty ability is used in the end step.
		LoyaltyInEndStep: true,
		// #6693: Mirror Entity's X/X is priced after blocks.
		PriceTeamBaseX: true,
		// #6665: so is Jolrael's, X the cards in hand.
		PriceTeamBaseXHand: true,
		// #6592: the cleanup discard is offered cheapest-to-keep first.
		OrderDiscards: true,
		// #6677, #6678: a cast is paid from the sources least worth keeping.
		KeepManaSources: true,
		// #8120: and a rock's payment keeps the card it ramps into.
		RockKeepsRampTarget: true,
		// #7061: a rock beside a held instant, its colours kept.
		HoldKeepsColours: true,
		// #7061: and a rock whose mana keeps the hold payable is cast.
		RockBeforeAnyHold: true,
		// #8009: a rock the bot needs, too.
		RampRockBeforeHold: true,
		// #7978: a key spell plays around open counter mana.
		WaryOfOpenCounters: true,
		// #8142: and a key spell is no bait the wait rule would hold.
		BaitPassesWaitTest: true,
		// #8048: and between rocks of one price, the one that makes the colours the hand needs.
		RockTieColours: true,
		// data25: and only when the rock keeps the held card's colours.
		RockKeepsHoldColours: true,
		// #6612: a buff Aura is worth a share of its host.
		ShareAuraBenefit: true,
		// #6787: the land drop before a hold.
		LandBeforeHold: true,
		// #7616: casts the holds above put off for nothing.
		HoldOnLastingMana:  true,
		RemovalPastCounter: true,
		FreeCastFirst:      true,
		DelveIsLeftover:    true,
		// #7974.
		FlashForSecondDraws: true,
		FreeHandCastFirst:   true,
		CommanderFreesHolds: true,
		// #6903: the fetch before the casts.
		FetchBeforeCasts: true,
		// #6902: the land drop before an X spell.
		LandBeforeX:   true,
		CrackOneShots: true,
		// #6765: Silent Clearing's draw once its mana is spare.
		CashSpareDrawLands: true,
		// #6655, #6625: ramp first on turns 2 and 3.
		RampFirstEarly: true,
		// #6655: and before a crewless Vehicle or removal at a trinket.
		RampFirstMinor: true,
		// #8049: and on turn 1, beside a turn-1 Sol Ring.
		RampFirstRoundOne: true,
		// #6765: a landfall payoff before the land drop.
		LandfallPayoffFirst:      true,
		LandfallPayoffBeforeRamp: true,
		// #7654: a draw for the land drop that pays for the other cast.
		DrawForLandFirst:      true,
		LandfallPayoffBySpend: true,
		// #7379: the best-priced cast goes before the land it pays on.
		LandfallPayoffBestCast: true,
		// #7995: the payoff whose landfall mana spends the most goes first.
		LandfallPayoffMostSpend: true,
		// #7380: the counter goes where the power check turns on.
		PowerUnlockPicks: true,
		// The London mulligan's bottom keeps the opening's ramp.
		OpeningBottom:         true,
		OpeningBottomSpells:   true,
		OpeningRampCoversLand: true,
		// bot28: Sol Ring over a Talisman in the bottom pick.
		OpeningRampByMana: true,
		// #6666: a one-shot permanent's cast keeps its card.
		PriceOneShotCasts: true,
		// #3615: a dead extra land is discarded before a spell.
		DiscardBySources: true,
		// #3615: damage at the leader is worth more than at the weakest.
		ThreatWeightedAttacks: true,
		// #3615: an attack meets its blockers in damage-step order.
		AttackStrikeOrder: true,
		// #4980: Soulbright Seeker's third resolution, priced by the
		// mana it returns when the hand can spend it.
		PriceResolutionMana: true,
		// #6754: a move that waits for the end step keeps its mana and
		// no more.
		IdleRockPastWaits: true,
		// #6835: and in the first main phase too.
		IdleRockFirstMain: true,
		// #7632: ramp is not held for mana the turn can't use.
		IdleRockKeepsPayable:   true,
		IdleRockSurvivesEntry:  true,
		AnimateNeedsUntapped:   true,
		PriceSearchedLandDrop:  true,
		PlanSearchedLandMana:   true,
		PriceRevealedLands:     true,
		IncarnationDiscardKill: true,
		// #5085: a spare mana rock costs what is left of it, so Mind
		// Stone is cashed in for a card late and kept early.
		PriceSpareManaSources: true,
		SpareManaKeep:         5,
		SpareManaSourceCost:   0.50,
		// #4976: PriceXPumps stays off (no gain in the arena);
		// `heuristic-xpumps` turns it on.
		// #6711: a sweep whose X is paid in life is offered at each
		// toughness on the board.
		OfferXLifeSteps: true,

		FuelFloor:  0.05,
		FuelIdle:   0.30,
		FuelRecast: 0.55,
		// #6639: a flashback card cast from hand keeps its second cast.
		PriceHandFlashback: true,
		// #6639: and a jump-start or retrace card keeps its spell.
		PriceHandRecastDiscard: true,
		// #6900: Bojuka Bog reads a dredge engine.
		ExileReadsDredge: true,
		LifePayoff:       0.35,
		LifeFloor:        1,
		ManaFloat:        -0.50,

		SpecialActionValue: 1.00,

		RemovalConfidence:  0.80,
		LeaderBoost:        1.50,
		DamageToPlayer:     1.20,
		SelfTargetPenalty:  1.50,
		OwnPermanentTarget: 0.40,
		CounterValue:       3.00,
		ScryKeep:           1.00,
		// #4978: the riders.
		PriceRiders:     true,
		ScryWeight:      0.25,
		ScryCap:         3,
		LearnWeight:     0.30,
		DiscoverPerMana: 0.30,
		RingTempt:       0.80,
		// #7041: populate and proliferate.
		PricePopulateProliferate: true,
		PopulateMakesNewToken:    true,

		DredgePlaySoon:     0.50,
		DredgeLibraryFloor: 10,
		DevourCommander:    10.0,
		DevourPermanent:    0.25,

		SacrificeDyingAnyway: true,
		// #8054: a declared removal spell's target is lost for certain.
		DeclaredRemovalDooms: true,
		// #8114: a blocker that soaks damage for the others is kept.
		BlockerShieldsOthers: true,
		// #8069: a token returned to pay an activation is lost.
		ActivationReturnsTokenCost: true,
		// #8100: "destroy all creatures with flying" spares the rest.
		SweepOnlyKeyword: true,
		// The mixed-table study (#3615): Warren Soultrader's 1 life.
		DoomedLifeOutlets: true,
		// #7372: no dying-anyway bar for a token made in response.
		DoomedAtFirstSight: true,
		DoomedCounters:     true,
		DoomedCounterBar:   -1.00,
		// #6850: and certainly when an exile is taking it.
		SacrificeExiledAnyway: true,
		// #6850: Oblivion Ring's trigger too.
		SacrificeExiledTriggers: true,
		// #8143: and the outlet offers that payment on a wide board.
		FuelOrderSeesDoom: true,
		DeathPayoff:       0.60,
		// #7634: a drain from a cast's sacrifice, by the life it leaves.
		CastDeathDrainByLife: true,

		PriceAnswers:        true,
		PriceAnswerOnlyRows: true,
		PriceRepeatedPumps:  true,
		PriceSaveOthers:     true,

		DamageToOpponent: 0.30,
		DesperateDamage:  2.00,
		FocusBonus:       1.00,
		// #6608: sized by the damage the attack does.
		FocusByDamage:      true,
		FocusFullPower:     4,
		FocusNeedsValue:    true,
		RaceNeedsPower:     true,
		GangAwareAttacks:   true,
		PriceOutnumberLoss: true,
		// #7851: and a trade the defender takes.
		AttackOutnumberTrades: true,
		RaceEndsSoonest:       true,
		// #6569: no race swing hands the defender a free kill.
		RaceRefusesFreeKills: true,
		// #6597: of the swings that end the game as soon, the one that
		// gives away the fewest free kills.
		RaceSparesFreeKills: true,
		// #7413: a spare reserve goes when a race's kill rests on one
		// attacker.
		RaceSpendsSpareReserve: true,
		// #7544: the race's defender trades with the bot's commander, and an
		// exchange counts its death.
		RaceDefenderTrades:       true,
		RaceDefenderTradesSpares: true,
		AttritionPricesCommander: true,
		// #7545: and gangs up on the attacker worth the most.
		RaceFindsGangKill: true,
		// bot62: first strikers that kill it together, none alone.
		RaceFirstStrikeGang: true,
		// #6598: a team pump waits for the blocks.
		HoldTeamPumps: true,
		// #7698: an instant pump of one creature waits for them too.
		HoldInstantPumps: true,
		// #6609: an attacker goes at a seat it connects with.
		AttackOpenSeats: true,
		OwedJoinsKill:   true,
		// #6608: an attacker is worth what it blocks next turn.
		AttackKeepsBlockers: true,
		// #7191: a mana creature's attack costs the casts its mana pays for.
		AttackKeepsCastMana: true,
		// #7538: a creature whose tap saves one stays home but for a kill.
		AttackKeepsSavers: true,
		// #7620: a stun is not removal, a life-loss draw waits for combat,
		// and loyalty is spent before a swing that ends the game.
		PriceStunRows:            true,
		LifeLossDrawsAfterCombat: true,
		SpendDoomedLoyalty:       true,
		// #7630: one creature cannot block a menace attacker.
		AttackReadsMenace: true,
		// #7644: a guard for a planeswalker or against poison, or a tap
		// ability the turn has a use for, is worth more than 1 damage.
		AttackKeepsHomeJobs: true,
		// #7644: Kaust turns a face-down attacker up after blocks.
		PriceFaceUpTapper: true,
		// #6633: a planeswalker is a target, priced by its loyalty.
		AttackPlaneswalkers:     true,
		AttackPricesHitTriggers: true,
		// #7332: attackers at a planeswalker past its blockers.
		AttackWalkerGangs: true,
		// #6640: a swing wider than the defender's blockers.
		AttackWide: true,
		// attack_wide_gang.go: and the defender's gang blocks.
		WideFindsGangKill: true,
		// #6795: free damage at a seat that cannot block is not passed.
		AttackOpenFree: true,
		// #6795: a vigilant attack that bounces off a blocker, or one
		// whose attack triggers pay, is not passed.
		AttackBounceOff: true,
		// #7381: the tokens an attack trigger counts off its source.
		AttackCountedTokens: true,
		// #7381: an attack trigger's token copy whose entry kills a seat.
		AttackCopyKill: true,
		// #7381: an entering creature's power, as the damage it is.
		PriceEntryPowerDamage: true,
		// #7225: an attack that connects on the monarch takes the crown.
		AttackForCrown: true,
		CrownCards:     2,
		// #6851: a saddle is worth what the saddled attack pays.
		PriceSaddleAttacks: true,
		// #6609: a free block stops the attack, a dying attacker pays
		// its death triggers, and the attrition plan goes at an open
		// seat.
		AttackFreeBlocks:    true,
		AttackDeathTriggers: true,
		AttackTokenTrades:   true,
		AttritionOpenSeats:  true,
		CrackBackDeath:      8.0,
		// #6608: the crack-back sees attack-trigger pumps and the
		// trample a chump blocker soaks up.
		CrackBackAttackPumps: true,
		CrackBackTrample:     true,
		CrackBackFocus:       true,
		// #7170 (goad_crack.go).
		CrackBackReadsGoad: true,
		// #7546 (crack_back_growth.go).
		CrackBackTeamGrowth: true,
		// #7692 (crack_back_combat.go).
		CrackBackCombatCounters: true,
		// #7640: a creature kept home that protects nothing attacks.
		BorrowedCreaturesAttack: true,
		DoomedKeepsNothing:      true,
		ReserveReadsGoad:        true,
		SwingAtLethalBurn:       true,
		// #7253: no second goad by the bot on one creature.
		GoadSkipsGoaded: true,
		// #6609: damage that sets up next turn's kill.
		AttackTowardKill: true,
		NextKillBonus:    3.0,
		RaceBestSeat:     true,
		// #6985: a runaway leader is attacked, not ignored.
		PressRunawayLeader: true,
		RunawayLeaderPower: 10,
		// #6611: a token trades up, an engine is worth killing.
		BlockTradesByCard: true,
		TokenLossShare:    0.6,
		// #2400: trample overflow and the recast chump measured no
		// better under RaceEndsSoonest, so they stay off.
		FreeCommanderNeedsTax: true,
		// #2474: the attrition horizon trades commanders.
		HorizonRecastsCommander: true,
		HorizonPlaysFreeAnswer:  true,
		// #3080: and casts mine again after combat, in main phase 2.
		HorizonRecastsSameTurn: true,
		// #3066: the defender's blocks survive as a set.
		BlockSetSurvives: true,
		// #6701: a double block that kills what neither kills alone.
		BlockPairKills: true,
		// #7729: and two that join a block and complete its kill.
		BlockGangPairKills: true,
		// #7729: Uncivil Unrest doubles a countered creature's damage.
		CounterDamageDoublers: true,
		// #7841: Bloodletter doubles the life opponents lose in its turn.
		OwnTurnLifeDoublers: true,
		// #6701: a kill that sets off the attacker's Grave Pact.
		BlockDeathPunish: true,
		BlockDeathGrowth: true,
		// #6791: lifelink drains count toward a lethal combat.
		BlockLifeGainDrains: true,
		BlockTargetDrains:   true,
		// #6797: trades at a comfortable total.
		BlockTradeCosts:    true,
		BlockCardTradeLife: 20,
		BlockCardTradeCost: 1.20,
		BlockTrickShare:    0.25,
		// #6796: commander damage and the blocker's own death value.
		BlockDeathCredits:        true,
		BlockCommanderDamage:     true,
		CrackBackCommanderDamage: true,
		// #6791: a lone blocker their board can answer.
		CrackBackAnswered: true,
		// #6791: spare tokens chump inside the next attack.
		BlockNextAttack: true,
		// #6791: Shredder's halving counts in a block.
		BlockHalvingHits: true,
		// #6637: Mother of Runes saves a blocker.
		GrantCombatSaves: true,
		// #7819: no station past the highest station number.
		StationStopsWhenFull: true,
		// #8010: a creature that untaps on others' turns loses no block.
		TapUntapsOnOthersTurns: true,
		// #8010: a combat restriction after the turn's blocks does nothing.
		IdleRestrictRows: true,
		// #6791: a tap cost pays for the blockers it taps.
		TapKeepsBlockers:    true,
		TapKeepCountsTokens: true,
		LethalBonus:         25.00,
		FinishLife:          3,
		// #6899: a block that keeps the bot's planeswalker, and a
		// double block led by its better half.
		BlockSavesWalkers:  true,
		BlockPairLeadsBest: true,
		// #6701: a kill its controller can undo for free.
		BlockKillSaves: true,
		// blocks1: no chump under a held Fog.
		BlockHeldFog: true,
		// #7728: a shield already up.
		BlockReadsPlayerShields: true,
		// judged25: a Fog the table stops casting is no Fog.
		HeldFogReadsCantCast: true,
		// data66: a Fog the open mana's colours can't pay is no Fog.
		HeldFogPaysColors: true,
		// #7879: a split card's front half is cast as that half.
		SplitHalfCasts: true,
		// #8034: a face cast is priced by the face's own purpose.
		FaceCastReadsPurpose: true,
		// blocks1: a double striker's second hit in a block.
		BlockDoubleStrike: true,
		// bot62: a first striker that can't kill a trampler holds its toughness.
		BlockFirstStrikeTramples: true,
		// #7142: toxic poison, and a kill with damage to spare.
		BlockToxicPoison: true,
		BlockSpareKill:   true,
		// #7140: the cheaper creature spent.
		BlockSpendsCheapest: true,
		// #7226: a block that keeps the monarch.
		BlockForCrown: true,
		// #7235: a free block is taken.
		BlockFreeSurvivors: true,
		BlockSpendsSaves:   true,
		BlockStopsHits:     true,
		// #7141: Gisela's doubling and halving in a block.
		BlockOwnDamageBonus: true,
		// #7141: a gang of free deaths built up to a kill.
		BlockFreeGangKills: true,
		// #7724: an earthbent land that dies in a block comes back.
		BlockEarthbendReturns: true,
		// #7141: Elenda's growth on each death.
		BlockSourceGrowth: true,
		BlockSelfSaves:    true,
		BlockEarlyGrowth:  true,

		LandsWanted:  5,
		KeepMinLands: 2,
		KeepMaxLands: 5,
		MaxMulligans: 2,
		// The lands in hand only: a two-land hand keeps a two-drop.
		KeepNeedsCast: true,
		KeepCastReach: 0,
		// #7480: and five lands keep only beside a spell for turn four.
		KeepFloodNeedsCast: true,
		// #6653: and a hand whose lands cast nothing is mulliganed.
		KeepNeedsColour: true,
		// #6702: a land that makes no mana alone is no land drop, and a
		// hand with none is mulliganed down to five.
		KeepCountsManaLands: true,
		// #7344: a filter land beside a land that pays it is a land.
		KeepCountsFilterLands: true,
		MulliganNoLandTo:      5,
		// #6702: a one-land six is mulliganed to five.
		MulliganOneLandTo: 5,
		// bot28: one land, Sol Ring and a Signet is a keep at six.
		KeepCountsFastMana: true,

		BlockChumpLife: 8,
		// #7192 (start_life.go).
		ScaleLifeToStart: true,
		AttackReserve:    1,
		ReserveLife:      25,
		// #7192 (start_life.go).
		ScaleReserveLife: true,
		// #6570: a desperate block's points priced on the life curve.
		BlockLifeCurve: true,
		// One point of tax ≈ one point of power through: at
		// DamageToOpponent 0.30 a {2} tax cancels a 2-power attacker
		// outright and leaves a 7/7 trampler comfortably worth it.
		AttackTaxPenalty: 0.30,

		Concede:      true,
		ConcedeLife:  3,
		ConcedeTurns: 3,

		// #7022: not a card that leaves with the owner the bot kills.
		ReanimateLeavesWithOwner: true,
		// #7071: an opponent's graveyard card coming to the bot's hand.
		PriceGraveyardToHand: true,
		// #7322: Dire Fleet Daredevil waits for the mana for its spell.
		CastPickNeedsMana: true,
		// #7204: a held card's fuel price reads its alternative costs.
		FuelReadsAltCosts: true,
		// judged38: an opponent's library top is its weakest card.
		OpponentTopWorst: true,
		// #7410: a good order is not shuffled away.
		KeepOrderedTop: true,
		// #3615 data52: a look_at_top order puts the best draw on top.
		PriceLookAtTop: true,
		// #7270: a free cast of an opponent's card is priced as the card.
		CastSeesOpponentCards: true,
		// #3615 judged31: a counter pick named by its trigger summary.
		CounterPickReadsSummary: true,
		// #7431: a counter pick on "each of up to two target creatures".
		CounterPickReadsEachOf: true,
		// #7315: a "becomes a copy of" pick by the body it copies.
		PriceBecomeCopyPicks: true,
		// #8087: Mirage Mirror by the body it becomes for the turn.
		PriceBecomeCopyRows: true,
		// #7621: a copy with the total size has it whichever it copies.
		CopyPickReadsSetSize: true,
		// #7621: and a chosen copy is a new token, legend rule and all.
		ChosenCopyIsNewToken: true,
		// #7621: a token copy enters, and does what its original did then.
		CopyPickSeesEnterTrigger: true,
		// judged32: Karn's +1 kills only a 0 (mv_animate.go).
		PriceManaValueAnimate: true,
		// #7583: Karn's +1 spares the bot's own mana value 0 artifact.
		ManaValueAnimateSparesOwn: true,
		ManaValueAnimateTappedOwn: true,
		// #7584: a targeted mana sink waits for the bot's own stack too.
		SinkWaitsOnOwnStack: true,
		// judged32: a Ballista put from hand dies as a 0/0 (puts.go).
		PutSeesZeroBody: true,
		// judged33: removal before an equip gives its target shroud.
		RemovalBeforeShroud: true,
		// judged33: a haste Equipment stays on the fresh creature it hastes.
		EquipKeepsFreshHaste: true,
		// #7865: an attachment does not outlast a host that leaves.
		PriceLeavingHosts: true,
		// #7352: a Ninja waits for an attacker no blocker can profit from.
		HoldNinjasPastBlockers: true,
		// judged42: a destroy row's cost is not what it does to its pick.
		DestroyLabelSkipsCost: true,
		// judged42: a creature's own undeclared sacrifice row pays for it.
		ChargeCreatureSelfSacrifice: true,
		// #7448: a prevention shield helps what it picks.
		PreventShieldsHelpPick: true,
		// #7719: casualty's copy is priced.
		PriceCasualtyCopy: true,
		// #7711: a spent enters row does not make an engine.
		TrinketSkipsSpentRows: true,
		// judged44: a row that exiles its own source pays for it.
		ChargeExileSelf: true,
		// #7450: a lone attacker's exalted and double strike in the kill.
		LoneAttackGrants: true,
		// #7449: Foray of Orcs' reflexive damage is the Army's power.
		AmassedArmyDamagePicks: true,
		// #7347: a modal +1/+1 counter bullet is priced by whose creature.
		CounterBulletIsGift: true,
		// #7364: a token a clamp kills costs at most a one-mana card.
		ClampCapsTokens: true,
		// #7146: an X/1 a clamp kills costs its size, not its mana value.
		ClampBodyBySize: true,
		// #7619: which creature a clamp goes on, kills, or is given up for.
		ClampHostByGain:      true,
		ClampDropsSpentRows:  true,
		ClampFodderReturns:   true,
		ClampKeepsUseful:     true,
		SacrificeReadsClamps: true,
		// #7451: a modal bullet's helping player pick is priced as help.
		PlayerBulletHelpsPick: true,
		// #7365: Myr Battlesphere taps its Myr for the damage.
		PriceTapXHits: true,
		// judged36: a shockland's life buys only a spell that can be cast.
		ShockPayNeedsTarget: true,
		// #7460: damage replacements in the order that leaves the least.
		OrderDamageReplacements: true,
		// #7585: a face-down cast keeps the turned-face-up trigger.
		FaceDownKeepsFlip: true,
		// #7635: a face-down body's turned-up counters, and a lasting mark
		// that removes nothing.
		PriceTurnedUpCounters: true,
		PriceLastingMarks:     true,
		// #7587: an activation waits for the bot's own cheaper copy of it.
		AnswerWaitsForOwnCopy: true,
		// judged37: a keep-one-of-each sweep takes all but the kept set.
		PriceKeepOneOfEach: true,
		// judged37: an animated Equipment's equip does nothing.
		IdleEquipWhileCreature: true,
		// A free equip again once its last host has left.
		FreeEquipAfterHostLeaves: true,
		// judged40: a race still sends a free attacker that is no reserve.
		RaceSendsFreeExtras: true,
		// judged40: an X-damage row with no counters to pay X deals 0.
		ZeroXDamageIsEmpty: true,
		// judged39: an untap of an untapped permanent nets nothing.
		IdleUntapPicks: true,
		// #7627: an untap row's already-untapped pick adds nothing.
		UntapPicksSkipUntapped: true,
		// #8081: two untappers untapping each other net nothing.
		UntapSwapIsIdle: true,
		// judged41: Carpet of Flowers at the seat with the Islands.
		PickCountsTargetsPermanents: true,
		// #7421: an undeclared bullet's player pick on a `value` row is no damage.
		UndeclaredModePicks: true,
		// #7425: no untap paid for a permanent already untapped.
		IdleUntapPayments: true,
		// #6768: the companion waits for spare mana and hand room.
		CompanionWaits: true,
		// #7456: a modal fight bullet is priced by who survives.
		PriceFightBullets: true,
		// #7530: a hand is kept when it is worth more than the draw.
		PriceHandSwaps: true,
		// #7204: a counter saves an engine's yield, not its body alone.
		CounterReadsYield: true,
		// #8141: and the life a spell takes from the bot.
		CounterPricesLifeLoss: true,
		// #7080: a Food is a life-gain event for what pays one off.
		FoodFeedsLifePayoffs: true,
		// #7502: a trade before a chump whose life is not needed.
		BlockCalmTrade: true,
		// #7636: Wurmcoil Engine's own Wurms, and Common Crook's Treasure.
		BlockOwnDeathTokens: true,
		// #7850: at full worth, as an attacker's are.
		BlockOwnDeathTokensFull: true,
		BlockCashesCards:        true,
		// #7637: a spent enters trigger, next turn's token burn, and a
		// kill that comes back.
		BlockDropsSpentEnters: true,
		BlockCountsEnterBurn:  true,
		BlockKillReturns:      true,
		// #7498: a sacrifice keeps the creature that gives the others
		// first strike.
		SacrificeKeepsGrants: true,
		// #7499: Scalding Salamander's trigger kills the X/1s before they
		// block.
		AttackCountsOwnSweep: true,
		AttackPricesOwnPumps: true,
		SweepPicksSeat:       true,
		// #7638: Bitter Work's card for each player a 4-power creature
		// attacks, and Giggling Skitterspike's ping.
		AttackRowConditions: true,
		AttackCountedDamage: true,
		// #7500: at 2 life the stun goes to the flier attacking next, not
		// to a ward that drains 2.
		LowLifePicks: true,
		// #6764: a put land by the subtype payoffs it triggers.
		PutSeesLandSubtype: true,
		// #6764: the next draw is a land drop over a card it can't cast.
		LandOnTopOfUncastable: true,
		// #7150: a cost nothing else can use is no cost.
		IdleManaNow:      true,
		CopyIdleTriggers: true,
		IdleEnergyFree:   true,
		// #7150: what a surveil grows.
		SurveilGrowsBoard: true,
		// #6765: a spare land is discarded to Lord Windgrace, not played.
		DiscardLandBeforeDrop: true,
		// #6765: which land (land_choice.go).
		LandDropXSinks:       true,
		LandDropUnlockFirst:  true,
		LandDropSubtypePays:  true,
		IdleBounceLand:       true,
		LandDropSpareAbility: true,
		// #7989: the land on top of the library before the one in hand.
		LibraryTopLandFirst: true,
		LandTwoTurnsMore:    true,
		// #6699: what a graveyard return does besides the card.
		DrainGainsLife:        true,
		PriceReturnLifeLoss:   true,
		KeepReanimationTarget: true,
		// #6724: the outlet's own death ends a drain kill.
		DrainCountsOutletDeath: true,
		// #6724: an enchantment that gives the team menace makes the kill.
		KillCountsStandingGrants: true,
		// #6724: four blockers stop two menace attackers.
		MenaceNeedsTwo: true,
		// #6724: Overrun on an infect creature is a kill.
		KillLineTracks: true,
		// #6724: a race with 20 to spare before one with 2.
		RaceSturdySeat: true,
		// #6724: the last opponent dies before Tezzeret's emblem matters.
		RaceBeforeUltimate: true,
		// #6699: the second pass.
		LeaveForRecursion:     true,
		ReturnBounceLand:      true,
		PriceCastTriggerPicks: true,
		ReturnRemovalToHand:   true,
		OwnSweepDrains:        true,
		HeldSweepFeedsDrains:  true,
		OutletFeedsPayoffs:    true,
		ShrinkTheFodder:       true,
		OpposingEntryCounters: true,
		ManaDenialByHand:      true,
		// #8103: an opposing rock's mana over the rounds left.
		RemovalPricesRockTurns: true,
		// judged46: a suspend waits for the mana rock it can't be paid beside.
		SpecialYieldsToRamp: true,
		// data57: Selective Obliteration names the colour that keeps the most.
		PriceColorKeep: true,
		// data51: a clash's "where do you put it?" is priced as a scry.
		PriceClashKeep: true,
		// #8112: the roller ignores its worst die.
		PriceDiceIgnore: true,
		// data51: Duneblast keeps the bot's best creature.
		DestroyRestKeepsBest: true,
		// #7594: the legend rule keeps the one worth the most.
		PriceLegendKeep: true,
		// #7484: a late rock whose mana pays this turn's other cast.
		PlanRockFundsSet: true,
		// #7614: the card that makes the next one cheaper goes first.
		PlanCostCuts: true,
		// #6659: casts that are worth more the earlier they go.
		PlanDiscountTwoTurns: true,
		PlanLandfallTwoTurns: true,
		// judged47: a race sends an attacker that forces a block it survives.
		RaceSendsForcingExtras: true,
		// #7550: a 1/1 can't block Questing Beast.
		ReadBlockerBars: true,
		// #7610: Temple Altisaur's Dinosaurs take 1 from a blocker.
		CombatReadsPrevention: true,
		// judged44: a creature its own Raptor kills as it enters keeps no body.
		DoomedCastBodies: true,
		// #7936: a second copy of a legend it controls keeps no body.
		DuplicateLegendCasts: true,
		// #7552: a creature put in attacking goes where its attack is
		// worth the most.
		PriceEntryAttacks: true,
		// #7553: Stalking Leonin names the biggest attacker.
		PriceDefensePicks: true,
		// #7627: a stun, goad, suspect or bounce where it does
		// something.
		StunReadsModeBullet:   true,
		PickSkipsLeavingOwner: true,
		StripAttackerShield:   true,
		PriceGoadRows:         true,
		// #7627: removal while its pick makes it cheap.
		DiscountReleasesRemoval: true,
		// #7652: a spare land goes to the loot that draws two for it.
		CreditLandLoot:     true,
		LandLootBeforeDrop: true,
		// #7888: Cultivate before Windgrace's +2.
		LandLootAwaitsFetch: true,
		// #7652: a walker's removal behind a sacrifice counts at its cast.
		PriceLandingSacrifice: true,
		// #7656: draw, then play the land as the turn's drop.
		DeclinePutForSpareDrop: true,
		// #7656: the life a token-making row costs is only a cost.
		TokenRowsPayLife:         true,
		StoredCountersMakeTokens: true,
		// #6764: a dredged Life from the Loam brings lands back.
		DredgeCountsReturnedLands: true,
		// #6764: the land drop still to come pays for a card cast this turn.
		CastPickCountsLandDrop: true,
		// #6764: each player's leg of a copy pick names its best.
		PriceCopyPicks: true,
		// #7317: a Pirate cast fires the bot's own "another Pirate" rows.
		PriceTypedEnterTriggers: true,
		// judged52: a pump or a buff Aura is not cast at an opponent's
		// creature.
		HelpfulCastSparesOpponents: true,
		// #7973: counters on an opponent's attacker don't stop its damage.
		GiftPicksSaveNothing: true,
		// #7975: Den Protector's flip is priced by the card it returns.
		PriceFaceUpReturns: true,
		// judged54: Kindred Dominance names the type that keeps the most.
		ChosenTypeKeepsMost: true,
		// #7777: Mob Verdict is priced by the votes it expects.
		PriceVoteSweeps: true,
		// #7681: an opponent's draw sets off the bot's own triggers.
		CreditOwnDrawTriggers: true,
		// judged54: The Eternal Wanderer's keep legs keep the opponents' least.
		PriceKeepLegs: true,
		// #7682: a sweep is priced net of what it gives back.
		PriceSweepReturns: true,
		// #7684: Omnath, Locus of Rage's landfall makes a 5/5.
		PriceLandfallTokenBodies: true,
		// #7684: the land does not grow a wipe into the bot's own creature.
		LandBeforeXPricesX: true,
		// #6665: a card exiled with its source, traded for a token.
		PriceExiledCardTokens: true,
		// #7651: "up to one target" is declined when every pick hurts.
		DeclineUpToPicks: true,
		// #7671: weak activations made too early or at too high a price.
		ActivationWaitsForOwnStack: true,
		PriceCombatCounterCasts:    true,
		LastManaTapKept:            true,
		// #7730: a blocker whose size is a count is charged its growth.
		BlockPricesSizeGrowth: true,
		// #7726: and a surviving blocker its wither and infect counters.
		BlockChargesWither: true,
		// #7784: a commander owed a return to the battlefield waits for it.
		CommanderAwaitsReturn: true,
		// #7803: a triggered sweep dooms what it takes.
		StackTriggerSweeps: true,
		// #7871: Prosperous Innkeeper's Treasure pays for the next cast.
		PlanEnterTreasures: true,
		// #7872: a rock the hand wants costs the mana it makes.
		WantedRockCostsMana: true,
		// #7811: a Chalice makes the mana its kicks put on it.
		RockCountsCastCounters: true,
		// #8016: an idle Chalice is cast with its kicks.
		IdleRockPaysKicker: true,
		// #7823: a multikicker's payoff once for each kick.
		PriceKickedEach: true,
		// #7853: under a wipe, an outlet sacrifices itself last.
		OutletSacrificesLast: true,
		// #8028: a flicker that hands its pick's enters trigger back is no
		// removal.
		FlickerSparesEntersPicks: true,
		// data70: an exile on the stack takes an indestructible pick.
		StackExileIgnoresIndestructible: true,
		// data70: a loop of its own casts stops at castLoopCap.
		StopCastLoops: true,
		// #7877: a flicker that returns later is not removal for good.
		PriceDelayedFlickers: true,
		// #8027: a flicker of its own creature saves it from removal.
		OwnFlickerSaves: true,
		// #8029: and repeats its enters trigger.
		OwnFlickerRepeatsEnters: true,
	}
}

// BaselineConfig is the heuristic as it priced cards before S66: the
// frozen reference the arena's `heuristic-baseline` contestant plays
// (ADR 0126 §1 and §9).
//
// ADR 0126 adds its new pricing terms as Config and Weights fields
// whose zero value is the old behaviour. This returns DefaultConfig
// with every one of them zeroed, so a run of `heuristic` against
// `heuristic-baseline` measures exactly what those terms changed.
// Each PR that adds a term zeroes it here in the same change.
//
// TestBaselineConfigRanksTheSuiteAsBefore (aiseat/suite) holds it to
// the rankings the policy gave every suite position before S66,
// whatever DefaultConfig becomes.
func BaselineConfig() Config {
	c := DefaultConfig()
	c.OrderLandDrops = false
	c.LandDropByTurnMana = false
	c.LandDropColours = false
	c.LandDropReadsText = false
	c.HoldExileLand = false
	c.CheckLandEntry = false
	c.IdleTaplandBeforeShock = false
	c.LandDropBySpend = false
	c.LandDropTwoTurns = false
	c.LandTwoTurnsOneMana = false
	c.PainlessLandBeforeShock = false
	c.LandSpendRocks = false
	c.BattleLandEntry = false
	c.LandSpellNeedsTarget = false
	c.PriceHandFlashback = false
	c.PriceHandRecastDiscard = false
	c.ExileReadsDredge = false
	c.CommanderFirstCastBonus = 0
	c.PriceCommandZoneRows = false
	c.PriceGodDevotion = false
	// §2, mana sources (PR 3).
	c.Weights.ManaPerExtra = 0
	c.RampPerMana = 0
	c.RampWantCap = 0
	// #5084: the hand's deficit alone priced a land search.
	c.PriceRampCurve = false
	c.RampCurveLead = 0
	// §3, permanents by what they do (PR 4).
	c.Weights.PermanentPerMana = 0
	c.Weights.RowTriggered = 0
	c.Weights.RowStatic = 0
	c.Weights.RowActivated = 0
	c.Weights.RowCap = 0
	// §5, the two windows (PR 5).
	c.LeftoverWindows = false
	c.LeftoverThreshold = 0
	c.SpellFloor = 0
	c.TapByTiming = false
	// ADR 0126's amendment of 2026-10-12 (#2457): wait for the main phase.
	c.WaitForMain = false
	// §4, §6's prices and §7's discard half (PR 7).
	c.PricePurposes = false
	// #2469: a land swap priced by what it nets.
	c.NetLandSwaps = false
	// ADR 0126's amendment of 2026-10-08: a target priced by what the
	// purpose does to it.
	c.PriceTargetPurposes = false
	// #3309: an Aura's host priced by what the Aura does to it.
	c.PriceAuraPurpose = false
	c.ShareAuraBenefit = false
	// #3712: a flash-with-cleanup-sacrifice card held for the main phase.
	c.HoldFlashSacrifice = false
	c.PriceTemporaryBodies = false
	c.PriceFaceUpPump = false
	// #4302: a change until end of turn priced as an ordinary target.
	c.PriceTemporaryEffects = false
	c.PriceReconfigure = false
	c.FirstEquipAtRest = false
	// #7205: the first equip was flat on every host.
	c.PriceAttachHosts = false
	// #7618: a gift of counters goes on the first creature listed.
	c.PriceCounterHosts = false
	c.PriceDoubleCounterPicks = false
	c.PriceHostTriggers = false
	c.AttachHostsLastTheTurn = false
	c.PriceGraveyardExile = false
	c.SinkManaLast = false
	c.CombatGrant = 0
	c.PriceGrantSaves = false
	c.PriceEvasionGrants = false
	c.PriceHasteTapRows = false
	// #4977: "can't block" was removal.
	c.PriceCantBlock = false
	// #3161: a reanimation target priced as the permanent it becomes.
	c.PriceReanimation = false
	c.ReanimateLeavesWithOwner = false
	c.PriceGraveyardToHand = false
	c.CastSeesOpponentCards = false
	c.CastPickNeedsMana = false
	c.DamageByLethality = false
	c.SweepFinishesDamage = false
	c.DamageChip = 0
	// #2679: removal net of what its target's controller gets back.
	c.NetRemoval = false
	c.TutorWeight = 0
	c.SelfMillWeight = 0
	c.DiscardWeight = 0
	c.TokenWeight = 0
	// ADR 0135 §3: awaken, priced at nothing before it.
	c.AwakenLandShare = 0
	// ADR 0141: bestow, priced as any other cast before it.
	c.BestowShare = 0
	// ADR 0129 §7: energy, priced at nothing before it.
	c.Weights.Energy = 0
	// ADR 0188 Decision 10: extra and skipped turns, priced at nothing.
	c.Weights.Turn = 0
	c.PriceSweeps = false
	c.DiscardCostByCard = false
	c.AltDiscardByCard = false
	c.LastLandDiscard = 0
	c.DiscardCountsAllSources = false
	// §7, sacrifice outlets (PR 8).
	c.SacrificeDyingAnyway = false
	c.DeclaredRemovalDooms = false
	c.BlockerShieldsOthers = false
	c.ActivationReturnsTokenCost = false
	c.SweepOnlyKeyword = false
	c.DoomedLifeOutlets = false
	c.DoomedAtFirstSight = false
	c.DoomedCounters = false
	c.SacrificeExiledAnyway = false
	c.SacrificeExiledTriggers = false
	c.FuelOrderSeesDoom = false
	c.DeathPayoff = 0
	c.CastDeathDrainByLife = false
	// ADR 0142 decision 6: declared answers.
	c.PriceAnswers = false
	c.PriceAnswerOnlyRows = false
	// #2939 gap 2: a pump that takes several activations.
	c.PriceRepeatedPumps = false
	// #2939 gap 3: a row that saves the bot's other permanents.
	c.PriceSaveOthers = false
	// ADR 0126's amendment of 2026-10-06: discard payoffs.
	c.PriceDiscardPayoffs = false
	// ADR 0126's amendment of 2026-10-12 (#2457): self-replacing discards.
	c.SelfReplacingDiscards = false
	// #2480: an impulse priced, and a Treasure given up priced as a token.
	c.PriceImpulse = false
	c.OneShotManaAsToken = false
	// ADR 0130 §9: exert, never taken before it.
	c.PriceExert = false
	c.ExertCostWeight = 0
	// #3870: a mill cost, read as free before it.
	c.PriceMillCost = false
	// #3966: a library exile cost, read as free before it.
	c.PriceLibraryExileCost = false
	// #2675, #2690, #2676, #4316: combat priced by what combat does.
	c.FocusNeedsValue = false
	c.RaceNeedsPower = false
	c.GangAwareAttacks = false
	c.PriceOutnumberLoss = false
	c.AttackOutnumberTrades = false
	c.Weights.BlockOnlyBody = 0
	// #6665: every loyalty counter was worth the same.
	c.Weights.SpareLoyalty = 0
	// #2400: the race and the attrition horizon sent the smallest swing
	// that qualifies, and counted the free answer the #2310 way.
	c.RaceEndsSoonest = false
	c.RaceRefusesFreeKills = false
	c.RaceSparesFreeKills = false
	c.RaceSpendsSpareReserve = false
	c.RaceDefenderTrades = false
	c.RaceDefenderTradesSpares = false
	c.AttritionPricesCommander = false
	c.RaceFindsGangKill = false
	c.RaceFirstStrikeGang = false
	c.HoldTeamPumps = false
	c.HoldInstantPumps = false
	c.AttackOpenSeats = false
	c.OwedJoinsKill = false
	c.AttackKeepsBlockers = false
	c.AttackKeepsCastMana = false
	c.AttackKeepsSavers = false
	c.AttackReadsMenace = false
	c.AttackKeepsHomeJobs = false
	c.PriceFaceUpTapper = false
	c.AttackPlaneswalkers = false
	// #7620: stuns, life-loss draws and doomed loyalty as before.
	c.PriceStunRows = false
	c.LifeLossDrawsAfterCombat = false
	c.SpendDoomedLoyalty = false
	c.AttackWalkerGangs = false
	c.AttackPricesHitTriggers = false
	c.AttackWide = false
	c.WideFindsGangKill = false
	c.AttackOpenFree = false
	c.AttackBounceOff = false
	c.AttackCountedTokens = false
	c.AttackCopyKill = false
	c.PriceEntryPowerDamage = false
	c.AttackForCrown = false
	c.PriceSaddleAttacks = false
	c.AttackFreeBlocks = false
	c.AttackDeathTriggers = false
	c.AttackTokenTrades = false
	c.FocusByDamage = false
	c.AttritionOpenSeats = false
	c.PressRunawayLeader = false
	c.CrackBackAttackPumps = false
	c.CrackBackTrample = false
	c.CrackBackFocus = false
	c.CrackBackReadsGoad = false
	c.CrackBackTeamGrowth = false
	c.CrackBackCombatCounters = false
	c.BorrowedCreaturesAttack = false
	c.DoomedKeepsNothing = false
	c.ReserveReadsGoad = false
	c.SwingAtLethalBurn = false
	c.GoadSkipsGoaded = false
	c.AttackTowardKill = false
	c.RaceBestSeat = false
	c.BlockTradesByCard = false
	c.BlockLifeCurve = false
	c.FreeTrampleOverflow = false
	c.FreeCommanderNeedsTax = false
	c.RecastChumpForNext = false
	// #2474: the attrition horizon never traded my commander.
	c.HorizonRecastsCommander = false
	c.HorizonPlaysFreeAnswer = false
	// #3080: a commander of mine cast again waited a turn.
	c.HorizonRecastsSameTurn = false
	// #3066: each block was scored on its own.
	c.BlockSetSurvives = false
	c.BlockPairKills = false
	c.BlockGangPairKills = false
	c.CounterDamageDoublers = false
	c.OwnTurnLifeDoublers = false
	c.BlockDeathPunish = false
	c.BlockDeathGrowth = false
	c.BlockLifeGainDrains = false
	c.BlockTargetDrains = false
	c.BlockTradeCosts = false
	c.BlockDeathCredits = false
	c.BlockCommanderDamage = false
	c.CrackBackCommanderDamage = false
	c.CrackBackAnswered = false
	c.BlockNextAttack = false
	c.BlockHalvingHits = false
	c.GrantCombatSaves = false
	c.BlockSavesWalkers = false
	c.BlockPairLeadsBest = false
	c.BlockKillSaves = false
	c.BlockHeldFog = false
	c.BlockReadsPlayerShields = false
	c.HeldFogReadsCantCast = false
	c.HeldFogPaysColors = false
	c.SplitHalfCasts = false
	c.FaceCastReadsPurpose = false
	c.BlockDoubleStrike = false
	c.BlockFirstStrikeTramples = false
	c.BlockToxicPoison = false
	c.BlockForCrown = false
	c.BlockSpareKill = false
	c.BlockSpendsCheapest = false
	c.BlockFreeSurvivors = false
	c.BlockSpendsSaves = false
	c.BlockStopsHits = false
	c.BlockOwnDamageBonus = false
	c.BlockFreeGangKills = false
	c.BlockEarthbendReturns = false
	c.BlockSourceGrowth = false
	c.BlockSelfSaves = false
	c.BlockEarlyGrowth = false
	c.ScaleLifeToStart = false
	c.ScaleReserveLife = false
	c.TapKeepsBlockers = false
	c.TapKeepCountsTokens = false
	c.TapUntapsOnOthersTurns = false
	c.IdleRestrictRows = false
	c.StationStopsWhenFull = false
	// #2677 and #2691: land searches by colour, discards by distance.
	c.LandColorNeed = 0
	c.SearchUntappedLands = false
	c.DiscardByDistance = false
	c.DeadWipeKeepShare = 0
	c.PriceOwnUpkeep = false
	c.DistanceDiscount = 0
	c.DiscardSpellPerMana = 0
	c.DiscardLandFloor = 0
	// ADR 0136: the turn plan, which the pre-S66 heuristic never had.
	c.PlanTurnMana = false
	c.PlanMaxCards = 0
	c.PlanLandDropsAsRamp = false
	c.PlanFilterLands = false
	c.PlanRestrictedMana = false
	// #4770: trigger mana uncounted.
	c.PlanTriggerMana = false
	c.PlanLandRefunds = false
	c.PlanOneShotRefunds = false
	c.UntapForHand = false
	c.SearchOrderByPick = false
	c.PlanRockTwoTurns = false
	c.PlanCommanderEngine = 0
	c.PlanCountedDrawsLast = false
	c.PlanCastPayoffsFirst = false
	c.RockFundsActivation = false
	c.RockFundsPastUnpayableInstants = false
	c.PlanEnterPayoffsFirst = false
	c.PlanNextTurnDiscount = 0
	// ADR 0126 §2's amendment of 2026-10-09: an idle late rock.
	c.IdleLateRocks = false
	c.PlanWeighTaxes = false
	c.TaxManaPerCard = 0
	c.ReadPromptLife = false
	c.PlanHoldInstants = false
	c.PlanPhyrexianLife = false
	c.PriceDrawPunishers = false
	c.PriceSacrificePunishers = false
	// #2680 and #2678: puts from hand, own-permanent picks and extra
	// land drops.
	c.PricePutsFromHand = false
	c.PriceOwnPermanentPicks = false
	// #4674: mode_pick answers.
	c.PriceModePicks = false
	c.PriceExtraLandDrops = false
	c.PriceEntryCounters = false
	c.ExtraLandDropRecurring = 0
	// #3072: landfall payoffs.
	c.PriceLandfallPayoffs = false
	// #3146: landfall doublers, payoff casts and fetch lands.
	c.PriceLandfallDoublers = false
	c.PriceLandfallCasts = false
	c.LandfallPayoffKinds = false
	c.LandfallQuestCounters = false
	c.PriceFetchLandfall = false
	// #3165: creature-enter payoffs on tokens.
	c.PriceTokenPayoffs = false
	// #7317: and on creature spells.
	c.PriceCastEnterPayoffs = false
	c.SearchEnterPayoffs = false
	// #4979: lifegain payoffs on a lifelink attack.
	c.PriceLifeGainPayoffs = false
	c.AttackPunishers = false
	c.PunisherKill = false
	c.PricePickedRemoval = false
	c.PriceSacrificePayoffs = false
	c.PriceNamedSacrificePayoffs = false
	c.SacrificeSurplusLands = false
	c.SacrificeReturnsTarget = false
	c.SacrificePickReadsPayoff = false
	c.DiscardSeesGraveyard = false
	c.DiscardSeesUncastable = false
	c.DiscardKeepsAnswers = false
	c.DiscardSeesReturn = false
	c.SacrificeSeesReturn = false
	c.DiscardKeepsEntryPayoffs = false
	c.DiscardKeepsVehicles = false
	c.DiscardKeepsScarceColor = false
	c.ShortPaysPipsOnce = false
	c.DiscardKeepsLastLand = false
	c.DiscardSeesDeadCards = false
	c.DiscardSeesGains = false
	c.DiscardSeesCheapFlashback = false
	c.PriceSelfEvasion = false
	c.PriceAnimateAttacks = false
	c.PriceExiledCopyTokens = false
	c.DelveSavesMana = false
	c.PricePlusMinusX = false
	c.PriceCopiedTeamCounters = false
	c.PayoffManaEngines = false
	c.RemovalSeesAttackGrowth = false
	c.LifelinkTeamDrain = false
	// #4991: every sacrificed token cost its board value.
	c.PriceSpareTokens = false
	c.SpareTokenKeep = 0
	// #5083: a row's counter on its own source was the flat ActivateBase.
	c.PriceSourceCounters = false
	c.PriceUntappedSourceCounters = false
	c.SourceCounterSkipsSacrificedSource = false
	c.PurposedRowsKeepBlocker = false
	c.PriceTokenBodies = false
	c.PriceHandAnthems = false
	c.TokenBodyShare = 0
	c.PriceFaceDownBodies = false
	c.PriceSorcerySourceCounters = false
	c.PriceGraveyardLands = false
	c.LandReturnPayoffs = false
	c.PriceOpponentDiscards = false
	c.PriceNextSpellLife = false
	c.PriceNextSpellReductions = false
	c.PriceBattlefieldTutors = false
	c.BattlefieldTutorWeight = 0
	c.NextSpellLifeShare = 0
	// #4320: a team pump was the flat ActivateBase in every window.
	c.PriceTeamPumps = false
	c.PumpUnblockedAttackers = false
	c.PriceFinishers = false
	// #7697: a team pump counted the creatures that paid for it.
	c.FinishersCountPayment = false
	c.PriceKickedDamage = false
	// #7155: a mode's team pump was the mana-value proxy.
	c.PriceModeTeamPumps = false
	// #7786: two pump modes announced together kept the proxy.
	c.CombineModeTeamPumps = false
	c.DevotionDrains = false
	c.SearchLethal = false
	c.KillPaysAttackTax = false
	c.PingKills = false
	c.PingsKeepTheBody = false
	c.LifelinkBlocks = false
	c.DamageAmplifiers = false
	c.CantBlockSpells = false
	c.KillRemovesBlockers = false
	c.KillCountsRemovalLife = false
	c.KillEquipsHaste = false
	c.KillCountsFaceDown = false
	c.RemovalNetsFaceDown = false
	c.SweepAfterKill = false
	c.SweepAfterKillTokens = false
	c.OpensCommanderTrack = false
	c.SweepSeesFreeSaves = false
	c.KillWipeLast = false
	c.ForcedDrawKills = false
	c.SpellKillFirst = false
	c.ReflectedDamageKills = false
	c.PunisherKillsSeat = false
	c.KillKeepsSpareInstants = false
	c.DevelopAfterKill = false
	c.DeferCastsKillPiece = false
	c.KillCountsEnterTokens = false
	c.HoldTaxedKillMana = false
	c.HoldTaxedSwingMana = false
	c.LandBeforeKill = false
	c.MoveHasteByPlan = false
	c.HasteMoveGuardsCommander = false
	c.HasteMovePaysMana = false
	c.DeadAnywayAttacks = false
	c.MenaceBlocks = false
	c.OwnAttackPumps = false
	c.ActivatedPumpsInKill = false
	c.PriceClassLevels = false
	c.PriceClassLevelEffects = false
	c.PriceClassLevelCasts = false
	c.LifeGainReadsLock = false
	c.OwnReturnReadsGraveyard = false
	c.OwnReturnPricesCreatures = false
	c.PriceClassLevelBoard = false
	c.ClassLevelsNotSinks = false
	c.AttackPings = false
	c.SelfAttackDamage = false
	c.CounterAnthems = false
	c.FirstStrikeHitCounters = false
	c.PriceAttackPings = false
	c.ReadLockedLife = false
	c.KillTracksNow = false
	c.AttackTokensInKill = false
	c.SelfAttackTokensInKill = false
	c.PushByKill = false
	c.FirstStrikeTeam = false
	c.KeepBestPick = false
	c.BestPickInCombat = false
	c.HoldThroughChip = false
	c.BestPickBlockers = false
	c.BestPickAtWalkers = false
	c.RemovalByThreat = false
	c.GradeLeaderBoost = false
	c.PriceLordAnthems = false
	c.PriceCastMVDamage = false
	c.EnterDoomSkipsClock = false
	c.LethalHitByLife = false
	c.CommanderSwingLethal = false
	c.CommanderReadsTeamGrowth = false
	c.ReleaseMarkedKills = false
	c.HoldRemovalMana = false
	c.HoldRemovalEveryPick = false
	c.LandFloorCountsHand = false
	c.RockCoversLand = false
	c.DeathDrains = false
	c.PriceStackDoom = false
	c.PriceIdlePumps = false
	c.PriceUtilityBodies = false
	c.CreatureBeforeEquip = false
	c.OneShotCastYields = false
	c.TrimLethalPush = false
	c.PushLeastPower = false
	c.PushOverkill = 0
	c.PushOverkillCapped = false
	c.PriceCounterRelevance = false
	c.KeepWipeReserve = 0
	c.WipeReserveUnderPressure = false
	c.PriceCounterThreat = false
	c.PriceCounterSaves = false
	c.CounterPaysBack = false
	c.PriceUncounterable = false
	c.VoteByResult = false
	c.VotePlayersByThreat = false
	c.CounterBarAtMe = false
	c.OrderTriggers = false
	c.PriceTriggerTargets = false
	c.PriceSweepDrains = false
	c.DrainLoopLethal = false
	c.PlanKeepsSweeps = false
	c.PlanSweepsPaidFirst = false
	c.FullestTargetSets = false
	c.PriceXLifeSweeps = false
	c.PriceLifeBuys = false
	c.PriceResolutionLife = false
	c.FreeBeforeHold = false
	c.RollDieBeforeHold = false
	c.LoyaltyBeforeCast = false
	c.BeforeCastYieldsToOwnLoyalty = false
	c.PriceEnterRemoval = false
	c.PriceEnterEdicts = false
	c.PriceCountedBodies = false
	c.PriceOffspring = false
	c.ExtraBodiesBlock = false
	c.PriceAttackDoubling = false
	c.PriceEnterDestroys = false
	c.PriceEnterSteals = false
	c.PriceFirstMainRows = false
	c.PriceUpkeepLifeRows = false
	c.PriceTokenDoublers = false
	c.PriceEnterExileEach = false
	c.PriceCrownCasts = false
	c.PriceSagaChapterSweep = false
	c.PriceEnterDamage = false
	c.PriceEnterReanimation = false
	c.PriceOwnDrawPunishers = false
	c.PriceSymmetricDamage = false
	c.PriceEngineGrowth = false
	c.PriceOpposingYield = false
	c.BlockKillsYield = false
	c.BlockPricesManaCreatures = false
	c.BlockDeathSurplus = false
	c.PriceDrawEngines = false
	c.AnswerSymmetricDamage = false
	c.ProtectionEvasion = false
	c.PriceLibraryClock = false
	c.AttackDrawsCheckLibrary = false
	c.DrawsKeepNextTurn = false
	c.PriceAttackerSweeps = false
	c.PricePowerSweeps = false
	c.PriceColoredSweeps = false
	c.SweepXFloor = false
	c.SweepStopsNextKill = false
	c.HeldSweepChargesBody = false
	c.CastBeforeLoot = false
	c.PlanHandDiscardsLast = false
	c.PriceMayRummage = false
	c.DiscardKeepsHeldPick = false
	c.VoidSelfTargetSacrifice = false
	c.PricePhaseOut = false
	c.PriceCopies = false
	c.SurviveSavesByThreat = false
	c.PriceNinjutsu = false
	c.PriceGraveyardReturns = false
	c.HoldNinjas = false
	c.NinjutsuKeepsMana = false
	c.NinjutsuPassBar = false
	c.PriceWastedTargets = false
	c.EmptyEdictBullets = false
	c.ExileIgnoresIndestructible = false
	c.BounceIgnoresIndestructible = false
	c.BounceModesIgnoreIndestructible = false
	c.StackShrinkPicks = false
	c.ShrinksAreDeaths = false
	c.PriceFlickers = false
	c.PriceForeignPermanentPicks = false
	c.PriceActivatedSweepDrains = false
	c.PriceSweepAftermath = false
	c.PriceOwnRemoval = false
	c.OwnSeatLast = false
	c.RemovalOrdersOwnLast = false
	c.GraveyardTargetOrder = false
	c.BeneficialOrdersOwnFirst = false
	c.BareModesRemove = false
	c.BeneficialClauseKeeps = false
	c.TokenRemovalShare = 1
	c.PriceBeneficialPicks = false
	c.StopOptionalLoops = false
	c.StopTargetLoops = false
	c.DrainOthersOnly = false
	c.DrainBeforeSwing = false
	c.DrainWinsNow = false
	c.DrainCountsSacrificeGain = false
	c.DrainCountsReturns = false
	c.PriceOwnPickGain = false
	c.PriceUndeclaredCounterPicks = false
	c.BeneficialLandsSkipCreatures = false
	c.BeneficialSkipsHeldCounters = false
	c.StunSkipsStunned = false
	c.StunSparesOwn = false
	c.PriceCopyRetargets = false
	c.PriceCombatDoom = false
	c.CombatDoomFreesAttackers = false
	c.PriceSagaChapters = false
	c.PriceOpposingPayoffs = false
	c.CommanderCapYield = false
	c.PriceUnpaidWard = false
	c.WardPaysToSurvive = false
	c.WardPaysForRemoval = false
	c.FaceDownWard = false
	c.AttackUltimates = false
	c.UntaxedFocus = false
	c.SacrificeDiesCredit = false
	c.DamageByKills = false
	c.DamageLordShrink = false
	c.BlockLordShrink = false
	c.CommanderKillByRecast = false
	c.KillReadsAbilityThreat = false
	c.ProtectionReadsCombat = false
	c.CommanderPickByRecast = false
	c.FoodByLife = false
	c.FoodReadsThreat = false
	c.BlockReadsFlanking = false
	c.BlockLossPaysBack = false
	c.BlockKillPaysBack = false
	c.BlockSurvivorOverChump = false
	c.ActBeforeLockedTurn = false
	c.FlashBeforeSearch = false
	c.PriceCastEngines = false
	c.LandTypePickCountsOwn = false
	c.CopyPaymentReadsTargets = false
	c.WardCostReadsRow = false
	c.SuspectSkipsSuspected = false
	c.RowCounterPicksBeneficial = false
	c.PriceDestroyIndestructible = false
	c.PriceKillDrains = false
	c.PriceEvenSplitDamage = false
	c.PriceVictimDies = false
	c.PriceVictimSteals = false
	c.PriceTargetDrawsX = false
	c.PriceCountedTokens = false
	c.PriceLandCountedTokens = false
	c.PriceEntersLandTokens = false
	c.SearchPricesEnters = false
	c.SacrificeReadsCountedTokens = false
	c.PriceFreeChoiceValue = false
	c.TopCardsFeedRevealDrain = false
	c.CounterOfferBarsAttacks = false
	c.GrantsNeedAnAttack = false
	c.PriceFreeFaceUp = false
	c.PriceRedirectChoices = false
	c.PricePlayFreePicks = false
	c.PriceHideawayPicks = false
	c.SearchLandFit = false
	c.RefuseEmptyActivations = false
	c.RefuseEmptyCopyRows = false
	c.RefuseEmptyWhen = false
	c.MillNeedsPlan = false
	c.PriceDeckingMills = false
	c.DeckingMillBeforeMain = false
	c.PriceSweepOpponentDamage = false
	c.PriceExilePuts = false
	c.ExileKeepsNextPut = false
	c.GraveyardLandsByHand = false
	c.ExilePutsByBoard = false
	c.PriceCastLockout = false
	c.PriceForeignExilePuts = false
	c.PriceConvertPicks = false
	c.PriceTokenCopyPicks = false
	c.PriceOpposingCopyPicks = false
	c.CastCopiesReadLegends = false
	c.TapStopsAttackers = false
	c.ActivationsWaitOffTurn = false
	c.RampCreatureWaits = false
	c.LookBeforeDraw = false
	c.ModeBulletsReadText = false
	c.DestroyAnotherOnly = false
	c.SearchColorsAhead = false
	c.SearchFillsShortColor = false
	c.PriceLandWorth = false
	c.SearchNextTurnAnyEntry = false
	c.ReadComputedMana = false
	c.LandGiveUpColors = false
	c.LandGiveUpKeepsEntry = false
	c.CostSacrificeLandColors = false
	c.PriceControlTax = false
	c.SacrificePickPayoffs = false
	c.SacrificeKeepsEngines = false
	c.SacrificePicksReadBoard = false
	c.DeathsReadReturns = false
	c.LeftoverKeepsTreasures = false
	c.LeftoverTreasureBuysMana = false
	c.EquipKeepsAttachedTreasure = false
	c.EquipKeepsTreasureEquipment = false
	c.LeftoverRampSparesCreatures = false
	c.SearchReadsDest = false
	c.NextTurnHandLand = false
	c.PaymentKeepsTarget = false
	c.SpareRockFullWant = false
	c.RemovalRowsHarmOwn = false
	c.CastReadsWard = false
	c.ActivateReadsWard = false
	c.WardReadsAttached = false
	c.SearchEntryByBoard = false
	c.SearchLaterLandfall = false
	c.ReserveCountsBlockers = false
	c.ReserveYieldsToWalkerKill = false
	c.WalkerKillBeforeAttrition = false
	c.RaceSpareKillsWalker = false
	c.WalkerBounceOff = false
	c.WideKeepsOpenSeats = false
	c.AttackGangFullWorth = false
	c.ReserveYieldsToCrackBack = false
	c.FightRowsHarmOwn = false
	c.FightRowsReadEnrage = false
	c.FightRowsReadOutcome = false
	c.FightReflectsDamage = false
	c.OwnFlickersPriced = false
	c.IdleKeywordGrants = false
	c.IdleCombatRows = false
	c.CombatGrantWindows = false
	c.PriceKeywordChoices = false
	c.PriceKeywordCounters = false
	c.PriceNamedOptions = false
	c.HasteNeedsOpenAttack = false
	c.SpareRockHandNeed = false
	c.HandRockMatchesMana = false
	c.HandRockNextTurn = false
	c.ManaSourceWaitsForUse = false
	c.SpareRockHoldsInstants = false
	c.LandfallTeamCounters = false
	c.OneShotAnswersWait = false
	c.ShieldsMakeBlockers = false
	c.CopyPickSeesToughness = false
	c.CastNeedsLandTypes = false
	c.PriceMassReturns = false
	c.RememberEnterPayoffs = false
	c.PriceTargetOutcomes = false
	c.KillPricesManaCreatures = false
	c.PriceAttackTaxRelief = false
	c.PriceStackSweeps = false
	c.PriceOpponentAmps = false
	c.ReanimateBlocksLethal = false
	c.PriceReanimatingEngines = false
	c.CounterPricesAuraGrant = false
	c.SurplusRocks = false
	c.IdleEquipmentKeep = 0
	c.PriceEnteredCounters = false
	c.PriceShrinkPicks = false
	c.ShrinkPicksCreditDeaths = false
	c.PriceTapPicks = false
	c.WholeLandAuraBenefit = false
	c.PriceForcedAttacks = false
	c.HoldForcedAttackMana = false
	c.PriceMassGoad = false
	c.GoadedReturnNeedsTwo = false
	c.ReleaseBeforeCleanup = false
	c.CleanupKeepsAnswer = false
	c.MarginAtAnswerableKill = false
	c.PriceBeneficialRows = false
	c.BeneficialSelfPick = false
	c.PriceRummageDraws = false
	c.PricePassingControl = false
	c.SweepPassingControl = false
	c.KeepAnswerForPassing = false
	c.PassingControlSparesOwner = false
	c.PriceAdapt = false
	c.AdaptReadsCostClause = false
	c.PriceMonstrosityX = false
	c.PriceEdictRows = false
	c.PriceGreatestPowerEdict = false
	c.ChargeGrantedSacrifice = false
	c.PriceRowSacrificePayoffs = false
	c.SacrificePayoffReadsLeftSource = false
	c.OneShotCountersNotSinks = false
	c.PriceStackRemoval = false
	c.AbilitiesOnStack = false
	c.GrantsOnStack = false
	c.SpreadTriggerPicks = false
	c.StackDestroyRows = false
	c.StackSelfSacrifice = false
	c.PriceUntapPicks = false
	c.PriceLandUntaps = false
	c.UntapPickByMana = false
	c.SelfUntapReadsTapped = false
	c.PricePiles = false
	c.PriceSurveil = false
	c.PriceSacrificeLoss = false
	c.ScryBySources = false
	c.DrawFitsMana = false
	c.DrawKeepsInstants = false
	c.BinnedCardsReturn = false
	c.BinnedCardReturnsItself = false
	c.RareCastEngines = false
	c.PriceTaxBeforeMain = false
	c.TaxReadsMainPhase = false
	c.PriceDrawTax = false
	c.PriceGifts = false
	c.PricePlayerChoices = false
	c.PriceCountedDraws = false
	c.PriceSymmetricDraws = false
	c.PriceFixedSymmetricDraws = false
	c.PriceHalfXDraws = false
	c.PriceXTokens = false
	c.PriceDrawRoom = false
	c.CountSweeps = false
	c.LeftoverDiscardCasts = false
	c.ShieldsStand = false
	c.BenefitsNoThreat = false
	c.GoadEndsNoThreat = false
	c.DoomSkipsCounteredSpells = false
	c.AltCostSacrificeLoss = false
	c.PriceBites = false
	c.LandfallKeepsLibrary = false
	c.DrawsKeepHorizon = false
	c.HorizonKeepsPlayableExile = false
	c.PriceFightPrompts = false
	c.DeclineOwnLoss = false
	c.PriceTapOffers = false
	c.PriceUpkeepDraws = false
	c.TaxKeepsRemoval = false
	c.AttackTaxKeepsRemoval = false
	c.GiftDrawPayoffs = false
	c.UnsupportedCasts = false
	c.PriceUpkeepEdicts = false
	c.PriceExileTokenCounter = false
	c.PriceExileLends = false
	c.SearchKeepsLibrary = false
	c.EarlyDeathGrowth = false
	c.PricePlaneswalkerLoyalty = false
	c.PriceExposedLoyalty = false
	c.PriceSacOutlets = false
	c.PriceEngineYield = false
	c.PriceEndStepTokens = false
	c.PriceTeamCounters = false
	c.DeathsAnyCreature = false
	c.HoldInstantRemoval = false
	c.OnceOfferedCastsSkipHolds = false
	c.HoldOpensAttackMin = 0
	c.OpensAttackBarExact = false
	c.OwnRemovalKeepsNoProxy = false
	c.LeftoverKeepsAnswers = false
	c.HoldRemovalThroughStack = false
	c.HoldThroughEquip = false
	c.OpensAttackOnEmptyStack = false
	c.KeepAnswers = false
	c.PriceShieldSaves = false
	c.ShieldsWithExtras = false
	c.ShieldSkipsExile = false
	c.XSearchWaits = false
	c.FogSavesHalfLife = false
	c.HalfLifePlainFogs = false
	c.HoldUpMana = false
	c.ShieldSpendTieBreak = false
	c.HoldDrawsForEndStep = false
	c.DrawFindsLandDrop = false
	c.EndStepDrawLadder = false
	c.EndStepDrawRoom = false
	c.HoldAttackBounce = false
	c.AttackBounceSweepsBoard = false
	c.CounterGuardsKill = false
	c.CounterGuardsLife = false
	c.PriceEdictEngines = false
	c.CounterTeamPumps = false
	c.CounterReanimations = false
	c.SalvageDoomedOwn = false
	c.SalvageYieldsToOwnAnswer = false
	c.SalvageNetsDoomReturn = false
	c.OwnLossUntapped = false
	c.OpposingLossUntapped = false
	c.HoldSelectionForEndStep = false
	c.EndStepDrawEdge = 0
	c.PricePileHalf = false
	c.HoldFlashCreatures = false
	c.FlashHoldCastsTheRest = false
	c.HoldModalInstants = false
	c.FlashReleaseNeedsABlock = false
	c.SinkWaitsForStack = false
	c.PriceCountedLifeLoss = false
	c.SinkKeepsHeldMana = false
	c.HoldUpChargesRows = false
	c.LaterActivationsKeepAnswer = false
	c.LaterCardFlowKeepsAnswer = false
	c.InstantKeepsHeldMana = false
	c.InstantKeepsHeldX = false
	c.ActivationsKeepAnswer = false
	c.HoldUpChargesSpecials = false
	c.HoldCommanderShields = false
	c.MillsKeepLibrary = false
	c.DuelFaceBurnReach = false
	c.DuelOpeningDorkKill = false
	c.ReleaseBeforeOutgrow = false
	c.DeclaredRowsPayLife = false
	c.RiderRowsPayLife = false
	c.ReadLifeGainLock = false
	c.ShieldCommanderAfterCombat = false
	c.EquipSplitsKill = false
	c.PriceCounterMoves = false
	c.TrimCountsLethalCombat = false
	c.MarginReadsAnswerMana = false
	c.PriceThreatens = false
	c.ThreatenBoardOutlets = false
	c.PriceReplacedValue = false
	c.PriceFreeActivations = false
	c.PriceClampDraws = false
	c.SacrificedRockUntaps = false
	c.ClampKillsFirst = false
	c.ClampCountsHostDraws = false
	c.ClampKeepsEquipment = false
	c.PricePlayerPickGains = false
	c.PricePlayerDrawPicks = false
	c.PriceDepartedSources = false
	c.AimEdictsByLoss = false
	c.ProliferateAgesTheirs = false
	c.OwnSpellTakesPick = false
	c.CounterOpposingShields = false
	c.ChargeIdleReturns = false
	c.DamageFeedsPayoffs = false
	c.ChargeIdleEnters = false
	c.PriceCountedTreasures = false
	c.StealLeavesWithOwner = false
	c.StealOwnDeclined = false
	c.ChargeOwnCastLife = false
	c.PricePreconRows = false
	c.DamagePicksReadCombat = false
	c.PickByOutcome = false
	c.PriceLandAuras = false
	c.PriceUnusedRows = false
	c.PriceFreeCastTopCount = false
	c.FreeArtifactTeamCounters = false
	c.EquipHasteToFresh = false
	c.SacrificesRecur = false
	c.ReturnsPayEnters = false
	c.RefundedDrawNow = false
	c.FetchForEndStepDraw = false
	c.BlockKeepsWalkerAlive = false
	c.BlockKeepsWalkerAtCost = false
	c.ImpulsePickPlayable = false
	c.PriceSwitchPicks = false
	c.DamageKillsWalker = false
	c.EquipStaysOnAttacker = false
	c.DoomedTapRows = false
	c.BlockPricesDeathTokens = false
	c.BlockReadsClampDeaths = false
	c.BlockBeforeOwnSweep = false
	c.BlockSweepPaysDeaths = false
	c.BlockReadsDeathDrains = false
	c.BlockDeadEitherWay = false
	c.BlockDeathTriggers = false
	c.BlockChumpNow = false
	c.BlockEvasiveSwing = false
	c.BlockSpareToken = false
	c.PriceDeclineDraws = false
	c.PriceLandingAbility = false
	c.PriceLandingSweep = false
	c.ClampDropsTemporary = false
	c.ClampReplacementLoss = false
	c.CreditClampDeaths = false
	c.ImpulseNeedsMana = false
	c.LibraryPicksByHand = false
	c.TutorPicksByHand = false
	c.LookPicksPriceAnswers = false
	c.LookPickFarDiscount = false
	c.LookWantsAnswer = false
	c.TutorReadsBoard = false
	c.TutorSeesWipeKills = false
	c.SacrificeKills = false
	c.ReadLookPurposes = false
	c.PriceGraveyardSearch = false
	c.GraveyardPickByUse = false
	c.GraveyardPickReturnedWorth = false
	c.LookBinsByUse = false
	c.GraveyardLeaversWorthless = false
	c.FuelKeepsReanimationTargets = false
	c.SearchBounceLand = false
	c.ManifestKeepsCreature = false
	c.PriceReturnedCards = false
	c.PriceEachPlayerReanimation = false
	c.ReturnRowSkipsCastable = false
	c.ReturnReadsHandRoom = false
	c.PriceGraveyardCopyCasts = false
	c.SelfExilePickSkipsSource = false
	c.RegrowthSkipsCastable = false
	c.PriceCommanderClock = false
	c.PriceLethalTokenEngine = false
	c.PriceLethalDrawPunisher = false
	c.AnswerGraveyardKill = false
	c.ExilesSetOffNoDeaths = false
	c.PlanSweepBeforeLoot = false
	c.PriceCopiedLand = false
	c.PriceOpponentGifts = false
	c.PriceSylvanPick = false
	c.CreditAttackerRemoval = false
	c.FogBeforeRemoval = false
	c.EvasiveAttackSave = false
	c.DrawSavesFromLethal = false
	c.LifeSaveReadsStack = false
	c.CastWaitsForOwnStack = false
	c.CastWaitsForOwnLandSearch = false
	c.CastWaitsForOwnManaSpell = false
	c.ActivationsWaitForMain = false
	c.WaitForMainFromHand = false
	c.CountActivationsWaitForMain = false
	c.WaitPastTriggers = false
	c.WaitPastGoadEnds = false
	c.PunisherPickAtBest = false
	c.PriceIdleCrew = false
	c.PriceCrewAttacks = false
	c.LoyaltyInEndStep = false
	c.PriceTeamBaseX = false
	c.PriceTeamBaseXHand = false
	c.OrderDiscards = false
	c.KeepManaSources = false
	c.RockKeepsRampTarget = false
	c.HoldKeepsColours = false
	c.RockBeforeAnyHold = false
	c.RampRockBeforeHold = false
	c.WaryOfOpenCounters = false
	c.BaitPassesWaitTest = false
	c.RockTieColours = false
	c.RockKeepsHoldColours = false
	c.DiscardBySources = false
	c.LandBeforeHold = false
	c.HoldOnLastingMana = false
	c.RemovalPastCounter = false
	c.FreeCastFirst = false
	c.FlashForSecondDraws = false
	c.FreeHandCastFirst = false
	c.CommanderFreesHolds = false
	c.DelveIsLeftover = false
	c.FetchBeforeCasts = false
	c.LandBeforeX = false
	c.RampFirstEarly = false
	c.RampFirstMinor = false
	c.RampFirstRoundOne = false
	c.LandfallPayoffFirst = false
	c.LandfallPayoffBeforeRamp = false
	c.DrawForLandFirst = false
	c.LandfallPayoffBySpend = false
	c.LandfallPayoffBestCast = false
	c.LandfallPayoffMostSpend = false
	c.PowerUnlockPicks = false
	c.OpeningBottom = false
	c.OpeningBottomSpells = false
	c.OpeningRampCoversLand = false
	c.OpeningRampByMana = false
	c.CrackOneShots = false
	c.CashSpareDrawLands = false
	c.PriceOneShotCasts = false
	c.ThreatWeightedAttacks = false
	c.AttackStrikeOrder = false
	// #4980: a row's mana on its nth resolution was not priced.
	c.PriceResolutionMana = false
	// #5085: every sacrificed mana rock cost its board value.
	c.PriceSpareManaSources = false
	c.IdleRockPastWaits = false
	c.IdleRockFirstMain = false
	c.IdleRockKeepsPayable = false
	c.IdleRockSurvivesEntry = false
	c.AnimateNeedsUntapped = false
	c.PriceSearchedLandDrop = false
	c.PlanSearchedLandMana = false
	c.PriceRevealedLands = false
	c.IncarnationDiscardKill = false
	c.SpareManaKeep = 0
	c.SpareManaSourceCost = 0
	// #4976: a pump of the announced X was a benefit with no amount.
	c.PriceXPumps = false
	c.OfferXLifeSteps = false
	// #4978: riders priced at nothing.
	c.PriceRiders = false
	c.PricePopulateProliferate = false
	c.PopulateMakesNewToken = false
	// #2693: the mulligan counted lands only.
	c.KeepNeedsCast = false
	c.KeepCastReach = 0
	// #7480: five lands were kept whatever the spells cost.
	c.KeepFloodNeedsCast = false
	// #6653: a colour-screwed hand was kept when its mulligan cost a card.
	c.KeepNeedsColour = false
	// #6702: every land counted, and a no-land hand kept at six.
	c.KeepCountsManaLands = false
	c.KeepCountsFilterLands = false
	c.MulliganNoLandTo = 0
	c.MulliganOneLandTo = 0
	c.KeepCountsFastMana = false
	c.FuelReadsAltCosts = false
	c.OpponentTopWorst = false
	c.KeepOrderedTop = false
	c.PriceLookAtTop = false
	c.CounterPickReadsSummary = false
	c.CounterPickReadsEachOf = false
	c.PriceBecomeCopyPicks = false
	c.PriceBecomeCopyRows = false
	c.CopyPickReadsSetSize = false
	c.ChosenCopyIsNewToken = false
	c.CopyPickSeesEnterTrigger = false
	c.PriceManaValueAnimate = false
	c.ManaValueAnimateSparesOwn = false
	c.ManaValueAnimateTappedOwn = false
	c.SinkWaitsOnOwnStack = false
	c.PutSeesZeroBody = false
	c.RemovalBeforeShroud = false
	c.EquipKeepsFreshHaste = false
	c.PriceLeavingHosts = false
	c.HoldNinjasPastBlockers = false
	c.DestroyLabelSkipsCost = false
	c.ChargeCreatureSelfSacrifice = false
	c.PreventShieldsHelpPick = false
	c.PriceCasualtyCopy = false
	c.TrinketSkipsSpentRows = false
	c.ChargeExileSelf = false
	c.LoneAttackGrants = false
	c.AmassedArmyDamagePicks = false
	c.CounterBulletIsGift = false
	c.ClampCapsTokens = false
	c.ClampBodyBySize = false
	c.ClampHostByGain = false
	c.ClampDropsSpentRows = false
	c.ClampFodderReturns = false
	c.ClampKeepsUseful = false
	c.SacrificeReadsClamps = false
	c.PlayerBulletHelpsPick = false
	c.PriceTapXHits = false
	c.ShockPayNeedsTarget = false
	c.OrderDamageReplacements = false
	c.FaceDownKeepsFlip = false
	c.PriceTurnedUpCounters = false
	c.PriceLastingMarks = false
	c.AnswerWaitsForOwnCopy = false
	c.PriceKeepOneOfEach = false
	c.IdleEquipWhileCreature = false
	c.FreeEquipAfterHostLeaves = false
	c.RaceSendsFreeExtras = false
	c.ZeroXDamageIsEmpty = false
	c.IdleUntapPicks = false
	c.UntapPicksSkipUntapped = false
	c.PickCountsTargetsPermanents = false
	c.UndeclaredModePicks = false
	c.IdleUntapPayments = false
	c.CompanionWaits = false
	c.PriceFightBullets = false
	c.PriceHandSwaps = false
	c.CounterReadsYield = false
	c.CounterPricesLifeLoss = false
	c.FoodFeedsLifePayoffs = false
	c.BlockCalmTrade = false
	c.BlockOwnDeathTokens = false
	c.BlockOwnDeathTokensFull = false
	c.BlockCashesCards = false
	c.BlockDropsSpentEnters = false
	c.BlockCountsEnterBurn = false
	c.BlockKillReturns = false
	c.SacrificeKeepsGrants = false
	c.AttackCountsOwnSweep = false
	c.AttackPricesOwnPumps = false
	c.SweepPicksSeat = false
	c.AttackRowConditions = false
	c.AttackCountedDamage = false
	c.LowLifePicks = false
	c.PutSeesLandSubtype = false
	c.LandOnTopOfUncastable = false
	c.IdleManaNow = false
	c.CopyIdleTriggers = false
	c.IdleEnergyFree = false
	c.SurveilGrowsBoard = false
	c.DiscardLandBeforeDrop = false
	c.LandDropXSinks = false
	c.LandDropUnlockFirst = false
	c.LandDropSubtypePays = false
	c.IdleBounceLand = false
	c.LandDropSpareAbility = false
	c.LibraryTopLandFirst = false
	c.LandTwoTurnsMore = false
	c.DrainGainsLife = false
	c.PriceReturnLifeLoss = false
	c.KeepReanimationTarget = false
	c.DrainCountsOutletDeath = false
	c.KillCountsStandingGrants = false
	c.MenaceNeedsTwo = false
	c.KillLineTracks = false
	c.RaceSturdySeat = false
	c.RaceBeforeUltimate = false
	c.LeaveForRecursion = false
	c.ReturnBounceLand = false
	c.PriceCastTriggerPicks = false
	c.ReturnRemovalToHand = false
	c.OwnSweepDrains = false
	c.HeldSweepFeedsDrains = false
	c.OutletFeedsPayoffs = false
	c.ShrinkTheFodder = false
	c.OpposingEntryCounters = false
	c.ManaDenialByHand = false
	c.RemovalPricesRockTurns = false
	c.SpecialYieldsToRamp = false
	c.PriceColorKeep = false
	c.PriceClashKeep = false
	c.PriceDiceIgnore = false
	c.DestroyRestKeepsBest = false
	c.PriceLegendKeep = false
	c.PlanRockFundsSet = false
	c.PlanCostCuts = false
	c.PlanDiscountTwoTurns = false
	c.PlanLandfallTwoTurns = false
	c.RaceSendsForcingExtras = false
	c.ReadBlockerBars = false
	c.CombatReadsPrevention = false
	c.DoomedCastBodies = false
	c.DuplicateLegendCasts = false
	c.PriceEntryAttacks = false
	c.PriceDefensePicks = false
	c.StunReadsModeBullet = false
	c.PickSkipsLeavingOwner = false
	c.StripAttackerShield = false
	c.PriceGoadRows = false
	c.DiscountReleasesRemoval = false
	c.CreditLandLoot = false
	c.LandLootBeforeDrop = false
	c.LandLootAwaitsFetch = false
	c.PriceLandingSacrifice = false
	c.DeclinePutForSpareDrop = false
	c.TokenRowsPayLife = false
	c.StoredCountersMakeTokens = false
	c.DredgeCountsReturnedLands = false
	c.CastPickCountsLandDrop = false
	c.PriceCopyPicks = false
	c.PriceTypedEnterTriggers = false
	c.HelpfulCastSparesOpponents = false
	c.GiftPicksSaveNothing = false
	c.PriceFaceUpReturns = false
	c.ChosenTypeKeepsMost = false
	c.PriceVoteSweeps = false
	c.CreditOwnDrawTriggers = false
	c.PriceKeepLegs = false
	c.PriceSweepReturns = false
	c.PriceLandfallTokenBodies = false
	c.LandBeforeXPricesX = false
	c.PriceExiledCardTokens = false
	c.DeclineUpToPicks = false
	c.ActivationWaitsForOwnStack = false
	c.PriceCombatCounterCasts = false
	c.LastManaTapKept = false
	c.BlockPricesSizeGrowth = false
	c.BlockChargesWither = false
	c.CommanderAwaitsReturn = false
	c.StackTriggerSweeps = false
	c.PlanEnterTreasures = false
	c.WantedRockCostsMana = false
	c.RockCountsCastCounters = false
	c.IdleRockPaysKicker = false
	c.PriceKickedEach = false
	c.OutletSacrificesLast = false
	c.FlickerSparesEntersPicks = false
	c.StackExileIgnoresIndestructible = false
	c.StopCastLoops = false
	c.PriceDelayedFlickers = false
	c.OwnFlickerSaves = false
	c.OwnFlickerRepeatsEnters = false
	return c
}

// Policy is the heuristic aiseat.Policy. Construct one per bot seat:
// it carries the aggression rotation and the concede counter, which
// are per-seat, per-game state. Decide is safe to call from one
// goroutine at a time, which is the Policy contract; the mutex is
// there so ShouldConcede and Decide can be called from the runner
// without a race.
type Policy struct {
	cfg Config

	// computedMana is withComputedMana's battlefield copy of the last
	// view (perf9, computed_mana.go).
	computedMana computedManaMemo

	mu sync.Mutex
	// agg is the aggression rotation (threat.go).
	agg aggression
	// hopelessTurns counts consecutive turns the position has been
	// judged lost; hopelessTurn is the turn the last one was
	// counted on, so one turn cannot count twice.
	hopelessTurns int
	hopelessTurn  int
	// tail is the turn plan the last sorcery-speed window chose, kept
	// for an opponent's tax prompt before the plan's next cast
	// (Config.PlanWeighTaxes, tax.go).
	tail *planTail
	// held is the cards decideGeneral last held for a later window, kept
	// for an opponent's tax prompt (Config.InstantKeepsHeldMana,
	// held_spend.go).
	held *heldMemo
	// heldThisTurn is the cards a plan chosen earlier this turn held for
	// the end step before the bot's next one (Config.PlanHoldInstants,
	// holdinstants.go).
	heldThisTurn *turnHolds
	// cleanupKept is the removal held in this turn's end step that the
	// cleanup's discard keeps (Config.CleanupKeepsAnswer,
	// cleanup_keeps_answer.go).
	cleanupKept *keptAnswer
	// freeThisTurn is the free activations the policy chose this turn
	// (#2777, free_repeat.go).
	freeThisTurn *turnFreeActivations
	// grantsThisTurn is the changes until end of turn with no amount the
	// policy chose this turn, per row and target (#4302,
	// temporary_effect.go).
	grantsThisTurn *turnFreeActivations
	// hasteMoves is the haste Equipment equipped in the bot's own
	// precombat main phase this turn (#7207, haste_equip_move.go).
	hasteMoves *turnEquipMoves
	// splitMoves is the Equipment equip_split.go moved this turn (#7150).
	splitMoves *turnEquipMoves
	// hasteRuns is the dry runs Rank and decide share within one
	// DecideTraced call (#7962, haste_share.go); nil outside one.
	hasteRuns *hasteShare
	// benefitsThisTurn is how often each trigger source gave its
	// beneficial pick to each target this turn (#6572,
	// beneficial_pick.go).
	benefitsThisTurn *turnPickCounts
	// mayYesThisTurn is how often the policy answered yes to each "you
	// may" trigger prompt this turn, by its words (optional_loop.go).
	mayYesThisTurn *turnPickCounts
	// loopPicksThisTurn is how often the policy picked each target of
	// each pick_target prompt of its own this turn, by the prompt's words
	// (target_loop.go).
	loopPicksThisTurn *turnPickCounts
	// castsThisTurn is how often the policy cast each move this turn, by
	// its label, for Config.StopCastLoops (cast_loop.go).
	castsThisTurn *turnPickCounts
	// orderedTop is the card the policy last left on top of a library it
	// put in order (Config.KeepOrderedTop, ordered_top_shuffle.go).
	orderedTop *orderedTopMemo
	// libMarks is the bot's library count at its last few turns, the
	// library clock (#6790, library_clock.go).
	libMarks []libraryMark
	libGame  string
	// enterSeen is the creature_enters damage each card name declared
	// when the policy last saw its rows this game, and enterGame the
	// game and seat it is for (#6923, mass_return.go). Copied on write:
	// a state built from it may outlive the lock.
	enterSeen map[string]int
	enterGame string
	// doomWitness is, per seat and stack item, the permanents the seat
	// controlled when the policy first saw the item
	// (Config.DoomedAtFirstSight, doomed_first_sight.go).
	doomWitness map[string]map[string]bool
	// drainWinLast is the last sacrifice the policy made for a drain win
	// (Config.DrainWinsNow, drain_win.go).
	drainWinLast *drainWinMemo
	// counterSeen is the counters each seat has cast this game, and the
	// turns a key spell waited on them (Config.WaryOfOpenCounters,
	// counter_wary.go).
	counterSeen *counterMemo
}

// New returns a heuristic policy with the default tuning.
func New() *Policy { return NewWithConfig(DefaultConfig()) }

// NewWithConfig returns a heuristic policy with explicit tuning. A
// zero Weights inside cfg is filled in with DefaultWeights.
func NewWithConfig(cfg Config) *Policy {
	if cfg.Weights == (Weights{}) {
		cfg.Weights = DefaultWeights()
	}
	return &Policy{cfg: cfg}
}

// Name is the tier name (ADR 0033 §6).
func (p *Policy) Name() string { return "heuristic" }

// Config returns the policy's tuning.
func (p *Policy) Config() Config { return p.cfg }

// Reset drops the per-game state. Policies are stateless between
// games by design (ADR 0033: no learning, no opponent modelling);
// this exists for tests that reuse one policy across tables.
func (p *Policy) Reset() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.agg.reset()
	p.hopelessTurns, p.hopelessTurn = 0, 0
	p.tail = nil
	p.heldThisTurn = nil
	p.cleanupKept = nil
	p.freeThisTurn = nil
	p.grantsThisTurn = nil
	p.benefitsThisTurn = nil
	p.loopPicksThisTurn = nil
	p.castsThisTurn = nil
	p.drainWinLast = nil
	p.orderedTop = nil
	p.libMarks, p.libGame = nil, ""
	p.enterSeen, p.enterGame = nil, ""
	p.doomWitness = nil
	p.counterSeen = nil
}

// state is everything one decision needs, computed once. Building it
// is two passes over the battlefield and one over the seats — well
// under a millisecond on a four-player board, which is what keeps
// the policy inside MaxThink with room to spare.
type state struct {
	// choiceWindow is set while decideChoice prices the answers to a
	// pending choice, whose every answer is a pick: no hold is on offer
	// (rock_removal_turns.go, #8103).
	choiceWindow bool
	// enterSeen is Policy.enterSeen as this decision began: the
	// creature_enters damage a card name's rows declared when last seen
	// this game (#6923, mass_return.go). Read only.
	enterSeen map[string]int
	// menaceBlocks is Config.MenaceBlocks, for matchBlocks (#6610).
	menaceBlocks bool
	// sweepOnlyKeyword is Config.SweepOnlyKeyword, for sweepRemoves and
	// sweepShare (only_keyword_sweep.go, #8100).
	sweepOnlyKeyword bool
	// menaceTwo is Config.MenaceNeedsTwo, for lethalCombatWith (#6724).
	menaceTwo bool
	// trimLethal is Config.TrimCountsLethalCombat under SearchLethal,
	// for committedPower.
	trimLethal bool
	// drawsPerTurn is nextTurnCards, the cards the bot draws a turn
	// (#7633, draw_punisher_lethal.go).
	drawsPerTurn float64
	// castsTheirCards is Config.CastSeesOpponentCards (#7270).
	castsTheirCards bool
	// splitHalfCasts is Config.SplitHalfCasts (#7879, split_half.go).
	splitHalfCasts bool
	// faceCastPurpose is Config.FaceCastReadsPurpose (#8034, face_purpose.go).
	faceCastPurpose bool
	// wardReadsRow is Config.WardCostReadsRow (#7534, ward_targets.go).
	wardReadsRow bool
	// cleanupKept is the card this turn's cleanup discard keeps, or ""
	// (cleanup_keeps_answer.go, #7608).
	cleanupKept string
	// wardReadsAttached is Config.WardReadsAttached (#7829).
	wardReadsAttached bool
	// landChoices are the legal drops whose sequencing can differ (#4317).
	landChoices []legal.Move
	// heldSweepCasts memoizes heldSweepCast: a held sweep's best cast on
	// offer this decision, by its instance (#8078, held_sweep_body.go).
	heldSweepCasts map[string]heldSweepCastOffer
	landUnlocks    map[string]bool
	// landSpend caches landRaisesSpend by land instance (#6765).
	landSpend map[string]bool
	// landTwoTurns caches taplandNowOverTwoTurns by "slow/fast" land
	// instances (#6765).
	landTwoTurns map[string]bool
	w            Weights
	me           string
	view         *protocol.GameView
	evals        map[string]*SeatEval
	// order is the seat-order list of player IDs: the deterministic
	// iteration order for anything a decision depends on.
	order []string
	// opps is the live opposition, threat-ranked, highest first.
	opps []*SeatEval
	// leader is the highest-threat opponent, or "" when there is
	// none left.
	leader string
	// threat is the shared multiplayer threat model, built on first
	// use by table() (table_threat.go).
	threat *TableThreat
	// leaderMemo is runawayLeader's answer for this decision (#6985).
	leaderMemo *string
	// attackOffers is, in a window that offers attacks, the creatures
	// each seat may be attacked by, from the moves (kill_tax.go, #7121).
	// Nil outside such a window.
	attackOffers map[string]map[string]bool
	// grantPay is the cost of the activation whose picks are being
	// priced (grant_reach.go). Nil outside that pricing.
	grantPay *grantPay
	// moveDraws is the cards the cast or activation whose picks are being
	// priced draws the bot (own_draw_triggers.go). Zero outside that pricing.
	moveDraws int
	// altPaid is the bot's permanents that the cast whose picks are being
	// priced sacrifices for its alternative cost (alt_cost_sacrifice.go,
	// #7976). Nil outside that pricing.
	altPaid map[string]bool

	// bf, mine, stack, graveyard, exile index the view by instance ID.
	// `mine` is the bot's own hand and command zone — the only
	// hidden zone it is entitled to read.
	bf        map[string]*protocol.CardView
	mine      map[string]*protocol.CardView
	stack     map[string]*protocol.CardView
	graveyard map[string]*protocol.CardView
	// exile is the shared exile pile, which since #673 is a cast
	// surface the bot is offered moves out of (an impulse grant, a
	// foretold card, a warped creature coming back).
	exile   map[string]*protocol.CardView
	choices map[string]*protocol.PendingChoiceView
	// attach resolves the battlefield's attachment relation, so that
	// "what is this permanent worth" answers the same way here as it
	// does inside Evaluate (#727).
	attach attachIndex

	seat   *protocol.PlayerView
	myEval *SeatEval
	// blockSweep is the sweeps of the sweeper the bot casts on its next
	// turn, set while it declares blocks (block_own_sweep.go).
	blockSweep   []protocol.SweepView
	myMana       int
	turn         int
	step         string
	myTurn       bool
	sorcerySpeed bool
	// generalVals is decideGeneral's price of each move in this window,
	// for HoldUpMana (holdup.go).
	generalVals []float64
	// heldPickBest is, per removal card, its best-priced cast this window
	// holds for an opponent's turn (held_pick.go).
	heldPickBest map[string]heldPickAt
	// punisherCardBest is, per removal card with an upkeep cast at a
	// draw punisher this window, the best price of any of its casts
	// (punisher_pick.go).
	punisherCardBest map[string]heldPickAt
	// drawAtEndStep prices a draw's cards as drawn in the end step
	// before the bot's turn while a held draw is priced
	// (Config.EndStepDrawRoom, draw_value.go).
	drawAtEndStep bool
	// pricedAfterCombat prices a life-loss draw as it stands once this
	// turn's attack is over (after_combat_rows.go).
	pricedAfterCombat bool
	// beforeMyUntap is the end step of a turn after which the bot's
	// own turn comes next (ADR 0126 §5): the last window before every
	// permanent the bot controls untaps. Stack or no stack.
	beforeMyUntap bool
	// leftover is ADR 0126 §5's window: the bot's own last main phase
	// or beforeMyUntap, with an empty stack. Computed whatever the
	// Config says; Config.LeftoverWindows decides whether it is read.
	leftover bool
	// hasteBase is the attack plannedAttack makes from the board as it
	// stands, computed once a decision (#7207, haste_equip_move.go).
	hasteBase     map[string]string
	hasteBaseDone bool
	// equipSplits is judgeEquipSplit's answer by Equipment and new host
	// (equip_split.go).
	equipSplits map[string]equipSplit
	// hasteRuns is the DecideTraced call's shared dry runs, when this
	// is the state Rank or decide built (#7962, haste_share.go);
	// hasteRunsOwner and hasteRunsView are the state and view it was
	// attached to, so a copy or a swapped view does not read it.
	hasteRuns      *hasteShare
	hasteRunsOwner *state
	hasteRunsView  *protocol.GameView
	// beforeMyMain is the bot's own upkeep or draw step with an empty
	// stack and a main phase still to come this turn: a window before
	// its main phase, where the mana it
	// spends is the mana its main phases would have (#2457, waitmain.go).
	beforeMyMain bool
	// pastTriggers is the same step with only untargeted triggered
	// abilities on the stack (waitmain.go, Config.WaitPastTriggers).
	pastTriggers bool
	// dying caches dyingAnyway per permanent for this decision (ADR
	// 0126 §7, sacrifice.go).
	dying map[string]float64
	// laterTurn marks a board the attrition horizon plays forward to
	// the start of a later turn of mine (afterExchange, afterWait):
	// every permanent of mine has untapped, whatever its Tapped says.
	laterTurn bool
	// noTrades has the race's defender make no trade and look for no gang
	// (#7544), for plainAnswer.
	noTrades bool
	// noSpareTrades has it make no trade for an ordinary attacker.
	noSpareTrades bool
	// noGang has it look for no gang (race_trade_spare.go).
	noGang bool
	// restrictClasses numbers the restricted mana rows the turn plan
	// counts in this decision (manaClasses), made on first use.
	restrictClasses *manaClasses
	// noBlock is the creatures couldBlock treats as unable to block
	// while cantBlockValue prices a "can't block this turn" (#4977,
	// cant_block.go). Nil everywhere else.
	noBlock map[string]bool
	// crackMemory is answeredCrackKills' memory (#7962,
	// crack_answered.go's crackMemoState).
	crackMemory *crackMemoState
	// protectionEvades is Config.ProtectionEvasion (#6723): couldBlock
	// reads an attacker's protection as the blockers it shuts out.
	protectionEvades bool
	// blockerBars is Config.ReadBlockerBars (#7550) for couldBlock.
	blockerBars bool
	// lifelinkBlocks is Config.LifelinkBlocks for the free functions
	// that ask whether a swing kills a seat (lifelink_blocks.go).
	lifelinkBlocks bool
	// blockBase is, inside decideBlock under Config.BlockOwnDamageBonus,
	// the board's own card for each creature whose damage the block's
	// copy of the board changed (block_own_amps.go, #7141). Nil
	// elsewhere.
	blockBase map[string]*protocol.CardView
	// blockFlanks is, inside decideBlock under Config.BlockReadsFlanking,
	// set while a flanking creature attacks: groups in front of it are
	// read shrunk (block_flanking.go, #7141).
	blockFlanks bool
	// ungrown is, inside decideBlock under Config.BlockEarlyGrowth, each
	// attacker the first-strike step grows as it is before that step's
	// counters (beforeGrowth).
	ungrown map[string]*protocol.CardView
	// damageAmps is Config.DamageAmplifiers for the free functions
	// (damage_bonus.go, #6638).
	damageAmps bool
	// counterAmps is Config.CounterDamageDoublers for the same
	// (ampDamageOf, #7729).
	counterAmps bool
	// lifeAmps is Config.OwnTurnLifeDoublers for the same (life_amps.go,
	// #7841).
	lifeAmps bool
	// exileRemovalKnown is Config.SurviveSavesByThreat for threatsTo: a
	// targeted spell that declares RemovesByExile is no destroy (#6789).
	exileRemovalKnown bool
	// bounceRemovalKnown is Config.BounceIgnoresIndestructible for
	// threatsTo: nor is one that declares RemovesByBounce (#7088).
	bounceRemovalKnown bool
	// stackExileKnown is Config.StackExileIgnoresIndestructible for
	// stackHarmToBesides (stack_doom.go, data70).
	stackExileKnown bool
	// sacExiledTriggers is Config.SacrificeExiledTriggers for
	// itemRemovesByExile (sacrifice_exiled.go, #6850).
	sacExiledTriggers bool
	// firstStrikeTeam is Config.FirstStrikeTeam for trampleBound
	// (trample.go, #6729).
	firstStrikeTeam bool
	// benefitsNoThreat is Config.BenefitsNoThreat for threatsTo
	// (answers.go, #6757).
	benefitsNoThreat bool
	// triggerSweeps is Config.StackTriggerSweeps for stackSweepShare
	// and itemDooms (trigger_sweep.go, #7803).
	triggerSweeps bool
	// goadEndsNoThreat is Config.GoadEndsNoThreat for opposingThreat
	// (goad_ends.go, #7535).
	goadEndsNoThreat bool
	// doomSkipsCountered is Config.DoomSkipsCounteredSpells
	// (doom_countered.go, #7855).
	doomSkipsCountered bool
	// passingControl is Config.PricePassingControl (passing_control.go,
	// #6924).
	passingControl bool
	// passingSparesOwner is Config.PassingControlSparesOwner
	// (passing_control.go, #7840).
	passingSparesOwner bool
	// countersAt counts the cards the bot can cast at each opponent's
	// spell on the stack in this window (counter_threat.go).
	countersAt map[string]int
	// ownAttackPumps is Config.OwnAttackPumps for lethalCombatWith
	// (own_attack_pumps.go, #6724).
	ownAttackPumps bool
	// activatedPumpsInKill is Config.ActivatedPumpsInKill
	// (activated_pumps_kill.go, #7058).
	activatedPumpsInKill bool
	// raceNeedsPower is Config.RaceNeedsPower for raceSwing (#7064).
	raceNeedsPower bool
	// crackCmdr is Config.CrackBackCommanderDamage for raceAfter (#7055).
	crackCmdr bool
	// crackAnswered is Config.CrackBackAnswered for raceAfter (#6791).
	crackAnswered bool
	// readGoad is Config.CrackBackReadsGoad (goad_crack.go, #7170).
	readGoad bool
	// crackGrowth is Config.CrackBackTeamGrowth (crack_back_growth.go, #7546).
	crackGrowth bool
	// crackCombat is Config.CrackBackCombatCounters (crack_back_combat.go, #7692).
	crackCombat bool
	// borrowed is the bot's creatures that go back to their owner at end
	// of turn (home_worth.go, #7640). Nil with
	// Config.BorrowedCreaturesAttack off.
	borrowed map[string]bool
	// attackPings is Config.AttackPings for lethalCombatWith
	// (attack_pings.go, #6724).
	attackPings bool
	// selfAttackDamage is Config.SelfAttackDamage for lethalCombatWith
	// (attack_pings.go, #6610).
	selfAttackDamage bool
	// attackCountedDamage is Config.AttackCountedDamage for
	// selfAttackDamage (attack_counted_damage.go, #7638).
	attackCountedDamage bool
	// reflectedDamage is Config.ReflectedDamageKills for lethalCombatWith
	// and unblockedPower (reflected_damage.go, #6610).
	reflectedDamage bool
	// counterAnthems is Config.CounterAnthems for lethalCombatWith
	// (counter_anthem.go, #6724).
	counterAnthems bool
	// firstStrikeHitCounters is Config.FirstStrikeHitCounters for
	// lethalCombatWith (first_strike_counters.go, #6724).
	firstStrikeHitCounters bool
	// startLife is the table's starting life when Config.ScaleLifeToStart
	// is on and the view names one; 0 leaves the life bars as configured
	// (start_life.go, #7192).
	startLife int
	// pendingBatch is Config.SpreadTriggerPicks for stackHarmTo: the
	// announced triggers waiting in pending_triggers count as the stack
	// (spread_triggers.go, #7025).
	pendingBatch bool
	// stackDestroyRows is Config.StackDestroyRows for stackHarmTo
	// (stack_destroy_rows.go, #7831).
	stackDestroyRows bool
	// stackSelfSacrifice is Config.StackSelfSacrifice for stackHarmTo
	// (self_sacrifice_doom.go, #7963).
	stackSelfSacrifice bool
}

func (p *Policy) newState(in aiseat.Input) *state {
	if p.cfg.ReadComputedMana {
		// #7249: a computed mana row reads as what it adds now.
		in.View = withComputedMana(in.View, &p.computedMana)
	}
	if !p.cfg.CombatReadsPrevention {
		in.View = withoutDamageLimits(in.View)
	}
	if !p.cfg.PriceKickedEach {
		// #7823: a multikicker's payoff reads as it did before.
		in.View = withoutKickedEach(in.View)
	}
	v := &in.View
	st := &state{
		landChoices:      in.Moves,
		menaceBlocks:     p.cfg.MenaceBlocks,
		sweepOnlyKeyword: p.cfg.SweepOnlyKeyword,
		menaceTwo:        p.cfg.MenaceNeedsTwo,
		// #7150
		trimLethal:   p.cfg.SearchLethal && p.cfg.TrimCountsLethalCombat,
		pendingBatch: p.cfg.SpreadTriggerPicks,
		w:            p.cfg.Weights,
		me:           in.Seat.String(),
		view:         v,
		bf:           make(map[string]*protocol.CardView, len(v.Battlefield.Cards)),
		mine:         map[string]*protocol.CardView{},
		stack:        make(map[string]*protocol.CardView, len(v.Stack.Cards)),
		graveyard:    map[string]*protocol.CardView{},
		turn:         v.Turn.Seq,
		step:         v.Turn.Step,
		// #6727 (lifelink_blocks.go).
		lifelinkBlocks: p.cfg.LifelinkBlocks,
		// #6638 (damage_bonus.go).
		damageAmps:  p.cfg.DamageAmplifiers,
		counterAmps: p.cfg.CounterDamageDoublers,
		// #7841 (life_amps.go).
		lifeAmps: p.cfg.OwnTurnLifeDoublers,
		// #6770 (shield_save.go).
		// #6789 (answers.go): a declared exile is no destroy.
		exileRemovalKnown:  p.cfg.SurviveSavesByThreat,
		bounceRemovalKnown: p.cfg.BounceIgnoresIndestructible,
		// data70 (stack_doom.go): an exile on the stack ignores indestructible.
		stackExileKnown: p.cfg.StackExileIgnoresIndestructible,
		// #6850 (sacrifice_exiled.go).
		sacExiledTriggers: p.cfg.SacrificeExiledTriggers,
		// #6729 (trample.go).
		firstStrikeTeam:  p.cfg.FirstStrikeTeam,
		benefitsNoThreat: p.cfg.BenefitsNoThreat,
		triggerSweeps:    p.cfg.StackTriggerSweeps,
		goadEndsNoThreat: p.cfg.GoadEndsNoThreat,
		// #7855 (doom_countered.go).
		doomSkipsCountered: p.cfg.DoomSkipsCounteredSpells,
		// #6724 (own_attack_pumps.go).
		ownAttackPumps: p.cfg.OwnAttackPumps,
		// #7058 (activated_pumps_kill.go).
		activatedPumpsInKill: p.cfg.ActivatedPumpsInKill,
		raceNeedsPower:       p.cfg.RaceNeedsPower,
		crackCmdr:            p.cfg.CrackBackCommanderDamage,
		crackAnswered:        p.cfg.CrackBackAnswered,
		readGoad:             p.cfg.CrackBackReadsGoad,
		crackGrowth:          p.cfg.CrackBackTeamGrowth,
		crackCombat:          p.cfg.CrackBackCombatCounters,
		// #6724 (attack_pings.go).
		attackPings: p.cfg.AttackPings,
		// #6610 (attack_pings.go).
		selfAttackDamage: p.cfg.SelfAttackDamage,
		// #7638 (attack_counted_damage.go).
		attackCountedDamage: p.cfg.AttackCountedDamage,
		reflectedDamage:     p.cfg.ReflectedDamageKills,
		passingControl:      p.cfg.PricePassingControl,
		// #7840 (passing_control.go).
		passingSparesOwner: p.cfg.PassingControlSparesOwner,
		// #6724 (counter_anthem.go).
		counterAnthems: p.cfg.CounterAnthems,
		// #6724 (first_strike_counters.go).
		firstStrikeHitCounters: p.cfg.FirstStrikeHitCounters,
		// #6723 (protection_evasion.go).
		protectionEvades: p.cfg.ProtectionEvasion,
		// #7550 (blocker_bars.go).
		blockerBars: p.cfg.ReadBlockerBars,
		// #7270 (opponent_cards.go).
		castsTheirCards:   p.cfg.CastSeesOpponentCards,
		wardReadsRow:      p.cfg.WardCostReadsRow,
		wardReadsAttached: p.cfg.WardReadsAttached,
		// #7879 (split_half.go).
		splitHalfCasts:  p.cfg.SplitHalfCasts,
		faceCastPurpose: p.cfg.FaceCastReadsPurpose,
	}
	st.cleanupKept = p.keptAtCleanup(st)
	p.scaleLifeToStart(st)
	st.evals = st.w.Evaluate(*v)
	p.markLockedSeats(st)
	st.attach = newAttachIndex(v.Battlefield.Cards)
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		st.bf[c.InstanceID] = c
	}
	for i := range v.Stack.Cards {
		c := &v.Stack.Cards[i]
		st.stack[c.InstanceID] = c
	}
	for i := range v.Exile.Cards {
		c := &v.Exile.Cards[i]
		if st.exile == nil {
			st.exile = make(map[string]*protocol.CardView, len(v.Exile.Cards))
		}
		st.exile[c.InstanceID] = c
	}
	for i := range v.Seats {
		s := &v.Seats[i]
		st.order = append(st.order, s.ID)
		for j := range s.Graveyard.Cards {
			c := &s.Graveyard.Cards[j]
			st.graveyard[c.InstanceID] = c
		}
		if s.ID != st.me {
			continue
		}
		if !p.cfg.PriceCommandZoneRows {
			s = withoutCommandZoneRows(s)
		}
		st.seat = s
		for j := range s.Hand.Cards {
			c := &s.Hand.Cards[j]
			st.mine[c.InstanceID] = c
		}
		for j := range s.Command.Cards {
			c := &s.Command.Cards[j]
			st.mine[c.InstanceID] = c
		}
	}
	for i := range v.PendingChoices {
		c := &v.PendingChoices[i]
		if !p.cfg.ReadLookPurposes {
			c = withoutLookPurposes(c)
		}
		if st.choices == nil {
			st.choices = make(map[string]*protocol.PendingChoiceView, len(v.PendingChoices))
		}
		st.choices[c.ID] = c
	}
	st.countersAt = countersAt(in, st.stack, st.me)
	st.myEval = st.evals[st.me]
	if st.myEval != nil {
		st.myMana = st.myEval.UntappedMana
	}
	st.opps = st.w.rankOpponents(st.evals, st.me, st.order)
	if len(st.opps) > 0 {
		st.leader = st.opps[0].ID
	}
	as := v.Turn.ActiveSeat
	st.myTurn = as >= 0 && as < len(v.Seats) && v.Seats[as].ID == st.me
	if st.myTurn && p.cfg.BorrowedCreaturesAttack {
		// #7640 (home_worth.go). On another's turn it can still block.
		st.borrowed = st.borrowedCreatures()
	}
	// CR 307.1's empty stack, read off the wire: an activated or
	// triggered ability has no card in stack.cards and shows up only
	// in stack_items (#1352).
	st.sorcerySpeed = st.myTurn && len(v.Stack.Cards) == 0 && len(v.StackItems) == 0 &&
		(st.step == "precombat_main" || st.step == "postcombat_main")
	stackEmpty := len(v.Stack.Cards) == 0 && len(v.StackItems) == 0
	st.stackDestroyRows = p.cfg.StackDestroyRows
	st.stackSelfSacrifice = p.cfg.StackSelfSacrifice
	st.beforeMyUntap = st.step == "end" && nextTurnSeat(v) >= 0 && v.Seats[nextTurnSeat(v)].ID == st.me
	st.leftover = stackEmpty &&
		(st.beforeMyUntap || (st.myTurn && st.step == "postcombat_main" && !mainPhaseUpcoming(v)))
	// #5405: an upkeep an effect added after a phase (Obeka, Splitter of
	// Seconds) is a beginning phase of its own, and the turn's plan says
	// whether a main phase still follows it. With none left the wait
	// would carry the mana past the turn's last window. A view with no
	// plan at all (an older server, a hand-built test view) is the
	// template's beginning phase, which a main phase always follows: a
	// live upkeep or draw step always has steps still to come.
	st.beforeMyMain = stackEmpty && st.myTurn && (st.step == "upkeep" || st.step == "draw") &&
		(len(v.Turn.Upcoming) == 0 || mainPhaseUpcoming(v))
	st.pastTriggers = pastTriggers(v, st.myTurn, st.step, p.cfg.WaitPastGoadEnds)
	p.noteLibrary(st)
	st.drawsPerTurn = p.nextTurnCards(st)
	p.noteEnterPayoffs(st)
	return st
}

// nextTurnSeat is the index into v.Seats of the player whose turn comes
// after this one. It reads TurnView.NextSeat, the engine's own answer
// (ADR 0188 Decision 9, #3566): the queued extra turns, a skip charge,
// a departed seat, and rotation from the seat whose normal turn this
// follows. Only a view that does not carry it (an older server, a
// hand-built test view) falls back to walking the view: the first
// queued extra turn, else the next live seat after the ACTIVE one. That
// walk is wrong during an extra turn (seat 2's extra turn after seat
// 0's names seat 3, not seat 1), which is why it is the fallback.
// -1 when the view cannot say.
func nextTurnSeat(v *protocol.GameView) int {
	if ns := v.Turn.NextSeat; ns != nil {
		if *ns >= 0 && *ns < len(v.Seats) {
			return *ns
		}
		return -1
	}
	if len(v.Turn.ExtraTurns) > 0 {
		if i := v.Turn.ExtraTurns[0]; i >= 0 && i < len(v.Seats) {
			return i
		}
		return -1
	}
	n, as := len(v.Seats), v.Turn.ActiveSeat
	if as < 0 || as >= n {
		return -1
	}
	for k := 1; k <= n; k++ {
		if i := (as + k) % n; !v.Seats[i].Eliminated {
			return i
		}
	}
	return -1
}

// mainPhaseUpcoming reports whether this turn's plan still holds a main
// phase — an extra combat's postcombat main (CR 505.1a) — so the current
// one is not the turn's last sorcery-speed window.
func mainPhaseUpcoming(v *protocol.GameView) bool {
	for _, u := range v.Turn.Upcoming {
		if u.Step == "precombat_main" || u.Step == "postcombat_main" {
			return true
		}
	}
	return false
}

// permanentValue is boardValue against this decision's battlefield:
// the one pricing of a permanent the whole policy uses, with an
// attached permanent priced by its role rather than on its own line
// (#727). A card that is not on the battlefield — one in hand, one in
// a graveyard — is attached to nothing and prices exactly as it always
// did.
func (st *state) permanentValue(c *protocol.CardView) float64 {
	return st.w.boardValue(c, st.attach)
}

// Decide is the aiseat.Policy entry point.
func (p *Policy) Decide(ctx context.Context, in aiseat.Input) (aiseat.Decision, error) {
	d, _, err := p.decideCapped(ctx, in)
	return d, err
}

// decide is Decide with the turn plan it chose, if any (ADR 0136 §7),
// which DecideTraced records.
func (p *Policy) decide(ctx context.Context, in aiseat.Input) (aiseat.Decision, []aiseat.PlanMember, error) {
	if len(in.Moves) == 0 {
		return aiseat.Decision{}, nil, aiseat.ErrNoMoves
	}
	if len(in.Moves) == 1 {
		return aiseat.Decision{Index: 0, Reason: "only legal move"}, nil, nil
	}
	// ADR 0121 §4: the opening roll. Roll, or take the first turn —
	// the same answer Layer A gives, from the same function.
	if i, why := aiseat.OpeningRollIndex(in); i >= 0 {
		return aiseat.Decision{Index: i, Reason: why}, nil, nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()

	st := p.newState(in)
	p.shareHasteRuns(st, in.Seat)
	p.noteDoomWitness(st)
	p.noteCounters(st)

	// Windows where the enumerator offers one family of moves and
	// nothing else. Each is answered on its own terms.
	switch {
	case allKind(in.Moves, legal.KindMulligan):
		return p.decideMulligan(st, in.Moves), nil, nil
	case allKind(in.Moves, legal.KindChoice):
		d := p.decideChoice(ctx, st, in.Moves)
		p.noteBeneficialPick(st, in.Moves, d)
		p.noteMayYes(st, in.Moves, d)
		p.noteLoopPick(st, in.Moves, d)
		p.noteOrderedTop(st, in.Moves, d)
		return d, nil, nil
	}

	// #6610: sacrifices whose drains end the game go before anything,
	// combat too (drain_win.go).
	if d, ok := p.drainWin(st, in.Moves); ok {
		return d, nil, nil
	}

	// Combat first: a block that saves eight damage beats any cast on
	// offer in the same window, and an attack is the only way the bot
	// ever wins.
	if anyKind(in.Moves, legal.KindBlock) {
		if d, ok := p.decideBlock(st, in.Moves); ok {
			return d, nil, nil
		}
	}
	if anyKind(in.Moves, legal.KindAttack) {
		// #6723: Mother of Runes before attackers, when her protection
		// opens a kill (protection_evasion.go).
		if d, ok := p.protectionOpensKill(st, in.Moves); ok {
			return d, nil, nil
		}
		// #7538: a creature whose {T} saves one stays home unless its
		// damage completes a kill (attack_keeps_savers.go).
		am, back := p.keepSaversHome(st, in.Moves)
		d, ok := p.decideAttack(st, am)
		// #6610: the seat an attack-count trigger kills needs no attacker
		// (attack_punisher_seat.go).
		if d2, ok := p.punisherSeatPick(st, am, d, ok); ok {
			return back(d2), nil, nil
		}
		if !ok {
			// #7640: a creature the bot has only this turn (home_worth.go).
			d, ok = p.borrowedAttack(st, am)
		}
		if ok {
			// #6922: the kill made under an opponent's attack-count
			// trigger when it can be (attack_punisher_kill.go).
			if d2, ok := p.punisherKillPick(st, am, d); ok {
				return back(d2), nil, nil
			}
			// #6922: not the attacker that sets off an opponent's
			// attack-count trigger for nothing (attack_punisher.go).
			if d2, stop := p.attackPunisherGate(st, am, d); stop {
				return back(d2), nil, nil
			}
			// #7563: not an attacker whose own attack trigger draws the
			// bot out (attack_deck_out.go).
			if d2, ok := p.attackDeckOutGate(st, am, d); ok {
				return back(d2), nil, nil
			}
			return back(d), nil, nil
		}
	}

	// #6610: pings that finish an opponent now (pinger.go).
	if d, ok := p.pingFinish(st, in.Moves); ok {
		return d, nil, nil
	}

	// #6610: a kill this turn across several cards and the attack is
	// cast before anything the ordinary scoring prefers
	// (lethal_search.go).
	if d, ok := p.lethalLine(st, in.Moves); ok {
		// #6724 (develop_after_kill.go): the turn's untapped land first.
		if d2, ok := p.landBeforeKill(st, in.Moves, d); ok {
			return d2, nil, nil
		}
		return d, nil, nil
	}
	// #8057 (incarnation_discard.go): an incarnation whose keyword makes
	// the attack lethal is discarded through an outlet, not cast.
	if d, ok := p.incarnationOutlet(st, in.Moves); ok {
		return d, nil, nil
	}

	d, plan := p.decideGeneral(ctx, st, in.Moves)
	if d2, ok := p.mainPhaseCast(st, in.Moves, d); ok {
		// #7616 (main_phase_casts.go): waiting gains nothing here.
		d, plan = d2, nil
	}
	if p.cfg.HoldRemovalMana {
		// #6770: the hold below weighs held removal's mana against the
		// line the decision starts, so that line casts a removal card at
		// its best pick first (held_pick.go), as it will below.
		d, plan = p.atBestPick(st, in.Moves, d, plan)
	}
	if d2, ok := p.drawForLand(st, in.Moves, d, plan); ok {
		// #7598 (land_draw.go): the draw that may find this turn's land
		// before a cast worth no more. The holds below weigh it.
		d, plan = d2, nil
	}
	if d2, ok := p.holdUp(ctx, st, in.Moves, d, plan); ok {
		// #6596 (holdup.go): the mana is kept open for an instant worth
		// more on the opponents' turns than what it develops now.
		d, plan = d2, nil
	} else if d2, ok := p.endStepDraw(ctx, st, in.Moves, d, plan); ok {
		// #6593 (eot_draws.go): a draw instant that would tap the bot
		// out waits for the end step before its turn.
		d, plan = d2, nil
	} else if d2, ok := p.flashToEndStep(st, in.Moves, d, plan); ok {
		// #6680 (flash_hold.go): so does a flash creature.
		if d3, ok := p.castBeforeFlashHold(st, in.Moves, d, d2); ok {
			// #7733 (flash_hold_rest.go): after what can only be cast now.
			d2 = d3
		}
		d, plan = d2, nil
	} else if d2, ok := p.modalToEndStep(st, in.Moves, d, plan); ok {
		// #7718 (modal_hold.go): and a modal instant fired at players.
		d, plan = d2, nil
	}
	if d2, ok := p.counterWary(st, in.Moves, d); ok {
		// #7978 (counter_wary.go): a key spell waits out likely counter
		// mana, behind a bait or for a later turn.
		d, plan = d2, nil
	}
	d, plan = p.atBestPick(st, in.Moves, d, plan)
	// #7828 (punisher_pick.go): nor at a draw punisher in the upkeep.
	d, plan = p.atPunisherBest(st, in.Moves, d, plan)
	if d2, ok := p.rampFirst(st, in.Moves, d); ok {
		// The owner's decision of 2026-12-21 (ramp_first.go): a rock or
		// a ramp spell before a small creature on turns 2 and 3.
		d, plan = d2, nil
	} else if d2, ok := p.rockBeforeIdleEnters(st, in.Moves, d); ok {
		// #6655 (idle_enters.go): a rock before an enters effect that
		// does nothing yet.
		d, plan = d2, nil
	}
	if d2, ok := p.creatureBeforeEquip(st, in.Moves, d); ok {
		// #7635 (creature_before_equip.go): a creature before the first
		// equip of a plain pump.
		d, plan = d2, nil
	} else if d2, ok := p.oneShotYields(st, in.Moves, d, plan); ok {
		// #7635 (one_shot_yields.go): Soul Snare waits for Lonis.
		d, plan = d2, nil
	}
	if d2, ok := p.sweepAfterKill(st, in.Moves, d); ok {
		// #6724 (sweep_after_kill.go): the swing that kills goes first.
		d, plan = d2, nil
	} else if d2, ok := p.developAfterKill(st, in.Moves, d); ok {
		// #6724 (develop_after_kill.go): before a cast that adds nothing
		// to it, too.
		d, plan = d2, nil
	} else if d2, ok := p.holdTaxedKillMana(st, in.Moves, d); ok {
		// #7210 (taxed_kill_hold.go): and before a spend that leaves the
		// killing swing's attack tax unpaid.
		d, plan = d2, nil
	} else if d2, ok := p.holdTaxedSwingMana(ctx, st, in.Moves, d, plan); ok {
		// #7210 (taxed_swing_hold.go): or, heads-up, one worth less than
		// the taxed attack it prevents.
		d, plan = d2, nil
	}
	if d2, ok := p.landBeforeHold(st, in.Moves, d); ok {
		// #6787 (land_hold.go): the turn's land drop is not held.
		d, plan = d2, nil
	} else if d2, ok := p.rockBeforeHold(st, in.Moves, d); ok {
		// #7061 (hold_keeps_colours.go): nor a rock the cleanup discards.
		d, plan = d2, nil
	} else if d2, ok := p.landBeforeX(st, in.Moves, d); ok {
		// #6902 (land_hold.go): an X spell's X counts the land drop.
		d, plan = d2, nil
	} else if d2, ok := p.fetchBeforeCast(st, in.Moves, d); ok {
		// #6903 (fetch_first.go): the fetched land's mana is on offer.
		d, plan = d2, nil
	} else if d2, ok := p.landfallPayoffFirst(st, in.Moves, d); ok {
		// #6765 (landfall_first.go): the land triggers the payoff.
		d, plan = d2, nil
	} else if d2, ok := p.landfallPayoffBeforeRamp(st, in.Moves, d); ok {
		// #6765 (landfall_first.go): so does a land spell's land.
		d, plan = d2, nil
	} else if d2, ok := p.landReturnFirst(st, in.Moves, d); ok {
		// #7150 (land_return.go): the graveyard's lands come back first.
		d, plan = d2, nil
	} else if d2, ok := p.landLootFirst(st, in.Moves, d); ok {
		// #7652 (land_loot.go): a spare land is thrown for two cards.
		d, plan = d2, nil
	} else if d2, ok := p.landFetchBeforeLoot(st, in.Moves, d); ok {
		// #7888 (land_fetch_loot.go): and Cultivate gives it one.
		d, plan = d2, nil
	} else if d2, ok := p.drawForLandFirst(st, in.Moves, d, plan); ok {
		// #7654 (draw_for_land.go): a land it finds pays for the cast.
		d, plan = d2, nil
	}
	if d2, ok := p.freeHandCastFirst(st, in.Moves, d, plan); ok {
		// #7974 (free_hand_cast_first.go): it casts the decision's card
		// free.
		d, plan = d2, nil
	}
	if d2, ok := p.discardLandBeforeDrop(st, in.Moves, d); ok {
		// #6765 (discard_land_first.go): the land is worth more discarded.
		d, plan = d2, nil
	}
	if d2, ok := p.freeBeforeHold(st, in.Moves, d); ok {
		// #7060 (free_before_hold.go): a loyalty ability spends none of
		// the held mana, so it is made before the hold's pass.
		d, plan = d2, nil
	} else if d2, ok := p.rollDieBeforeHold(st, in.Moves, d); ok {
		// #8102 (planar_die_hold.go): and so does the free planar die.
		d, plan = d2, nil
	} else if d2, ok := p.loyaltyBeforeCast(st, in.Moves, d); ok {
		// #7088 (loyalty_before_cast.go): a free plus ability before a
		// cast, which the next window offers again.
		d, plan = d2, nil
	}
	if d2, ok := p.freeCastFirst(st, in.Moves, d); ok {
		// #7616 (main_phase_casts.go): it spends no mana.
		d, plan = d2, nil
	}
	if d2, ok := p.rockFundsActivation(st, in.Moves, d); ok {
		// #7622 (rock_funds_activation.go): the rock an activation would
		// strand, when its mana pays for the activation too.
		d, plan = d2, nil
	}
	// #7318 (delve_saves.go): paid with graveyard cards nothing uses.
	d, plan = p.delveSaves(st, in.Moves, d, plan)
	p.notePlan(st, in.Moves, plan)
	p.noteHolds(st, in.Moves, plan)
	p.noteCleanupKeep(st, in.Moves, d)
	p.noteFreeActivation(st, in.Moves, d)
	p.noteTemporaryGrant(st, in.Moves, d)
	p.noteHasteMove(st, in.Moves, d)
	p.noteSplitMove(st, in.Moves, d)
	return d, plan, nil
}

// decideGeneral prices every move against passing and takes the best
// one that clears the bar. It is the only loop long enough to care
// about ctx, and it returns best-so-far the moment the deadline
// lands rather than blowing through it (ADR 0033 §10 — the table
// never waits on a bot).
//
// With Config.PlanTurnMana on, in the bot's own main phase with an
// empty stack, it then asks ADR 0136's turn plan (plan.go) whether a set
// of casts is worth more than the best single move, and if so makes the
// plan's first move. It returns that plan, nil when none was chosen.
func (p *Policy) decideGeneral(ctx context.Context, st *state, moves []legal.Move) (aiseat.Decision, []aiseat.PlanMember) {
	threshold := p.cfg.PassThreshold
	if !st.sorcerySpeed {
		threshold = p.cfg.InstantThreshold
	}
	leftover := p.cfg.LeftoverWindows && st.leftover && p.cfg.LeftoverThreshold < threshold
	// best is the highest-priced move, the fallback when no pass is on
	// offer. take is the highest-priced move that clears its OWN bar:
	// with every bar equal (no leftover window) the two are one move
	// whenever take exists, which is the pre-S66 rule exactly.
	best, bestVal, bestReason := -1, 0.0, ""
	take, takeVal, takeReason := -1, 0.0, ""
	// waited is the best cast held for the main phase (waitmain.go).
	waited, waitedVal, waitedReason := -1, 0.0, ""
	// heldRem is the best instant removal held for an opponent's turn
	// (hold_removal.go).
	heldRem, heldRemVal := -1, 0.0
	// heldDraw is the best draw instant held for the end step before the
	// bot's turn (eot_draws.go).
	heldDraw, heldDrawVal := -1, 0.0
	// heldFlash is the best flash creature held for the opponents' turns
	// (flash_hold.go).
	heldFlash, heldFlashVal := -1, 0.0
	// heldNinja is the best Ninja cast kept for this turn's ninjutsu
	// (ninja_hold.go).
	heldNinja, heldNinjaVal := -1, 0.0
	// heldAct is the best free activation waiting for a later window
	// (activation_wait.go).
	heldAct, heldActVal := -1, 0.0
	// waitAct is the best activation the end step before the bot's turn
	// makes instead, for a counterspell or shield in answers
	// (activation_answer.go).
	waitAct, waitActVal := -1, 0.0
	answers := p.reactiveHolds(st, moves)
	// #4559 (mana_sink.go): sink is the best mana sink that clears its
	// bar, taken only when nothing else does. A sink is left out of best,
	// so the turn plan is weighed against the best development move.
	sink, sinkVal, sinkReason := -1, 0.0, ""
	anySink, anySinkVal, anySinkReason := -1, 0.0, ""
	// heldSink is the best mana sink waiting for the stack to resolve
	// (sink_stack.go).
	heldSink, heldSinkVal := -1, 0.0
	vals := make([]float64, len(moves))
	st.generalVals = vals
	pre := p.noteHeldPicks(st, moves)
	p.notePunisherPicks(st, moves)
	// laterAct is the best activation that waits for laterFor's mana
	// (later_answer.go).
	later := p.laterHolds(st, moves)
	laterAct, laterActVal, laterFor := -1, 0.0, (*holdCard)(nil)
	// #6642 (lookahead.go): the best modelled casts, re-ranked by what
	// they leave a turn later.
	ahead := p.lookaheadPrices(ctx, st, moves, threshold, pre)
	for i := range moves {
		if i%16 == 0 && ctx.Err() != nil {
			break
		}
		if moves[i].Kind == legal.KindPass || moves[i].Kind == legal.KindFinishBlocks {
			continue
		}
		var v float64
		var reason string
		if pv, ok := pre[i]; ok {
			v, reason = pv.value, pv.reason
		} else {
			v, reason = p.valueOf(st, moves[i])
		}
		// judged46 (special_yield.go): a special action waits for the
		// mana source it can't be paid beside.
		if y, why, ok := p.specialYield(st, moves, i, v, threshold); ok {
			v, reason = y, reason+why
		}
		// #7853 (outlet_last.go): under a wipe, an outlet sacrifices
		// itself after the rest of the doomed fodder.
		if y, why, ok := p.outletLast(st, moves, i, v); ok {
			v, reason = y, reason+why
		}
		if w, why, ok := p.companionWait(st, moves, i, v, threshold); ok {
			// #6768 (companion_waits.go): the companion can be taken on
			// any later turn.
			v, reason = w, reason+why
		}
		if w, why, ok := p.fetchForDraw(st, moves, i, v); ok {
			// #7150 (fetch_for_draw.go): the end-step draw its land pays for.
			v, reason = w, reason+why
		}
		if d, ok := ahead[i]; ok {
			v += d
			reason += fmt.Sprintf(" (lookahead %+.2f)", d)
		}
		vals[i] = v
		isSink := p.cfg.SinkManaLast && (p.manaSink(st, moves[i]) || p.oneShotCrack(st, moves[i]))
		// #7269 (once_offered.go): a cast offered once has no later
		// window, so no hold below sets it aside.
		// #6767 (stack_graveyard_kill.go): nor has an answer to what kills
		// the bot as the stack resolves.
		once := p.castOfferedOnce(st, moves[i]) || p.answersGraveyardKill(st, moves[i])
		if !once && (p.holdsRemoval(st, moves[i]) || p.holdsThroughChip(st, moves[i], v)) {
			// #6596 (hold_removal.go): instant removal that clears no
			// blocker now waits for an opponent's turn. It is not this
			// window's best move either, so no plan is weighed against it.
			if v > threshold && (heldRem < 0 || v > heldRemVal) {
				heldRem, heldRemVal = i, v
			}
			continue
		}
		if !once && p.holdsDraw(st, moves[i]) {
			// #6593 (eot_draws.go): a draw instant waits for the end
			// step before the bot's turn, its mana kept open.
			if v > threshold && (heldDraw < 0 || v > heldDrawVal) {
				heldDraw, heldDrawVal = i, v
			}
			continue
		}
		if !once && p.holdsNinja(st, moves[i]) {
			// #6879 (ninja_hold.go): a Ninja waits in hand for this
			// turn's ninjutsu.
			if v > threshold && (heldNinja < 0 || v > heldNinjaVal) {
				heldNinja, heldNinjaVal = i, v
			}
			continue
		}
		if !once && p.holdsFlash(st, moves[i]) {
			// #6680 (flash_hold.go): a flash creature waits for the end
			// step before the bot's turn, or a blocker's window.
			if v > threshold && (heldFlash < 0 || v > heldFlashVal) {
				heldFlash, heldFlashVal = i, v
			}
			continue
		}
		if p.waitsOffTurn(st, moves, moves[i]) || p.manaSourceWaits(st, moves, moves[i]) ||
			p.activationWaitsForOwnStack(st, moves[i]) || p.faceUpTapWaits(st, moves[i]) {
			// #7217 (activation_wait.go): a free instant-speed activation
			// that gives nothing usable this turn waits. #7624
			// (mana_source_wait.go): so does one that spends a mana source.
			// #7671 (activation_own_stack.go): and one the bot's own items
			// on the stack can only make better. #7644 (face_up_tapper.go):
			// a face-down attacker is turned up after blocks.
			if v > threshold && (heldAct < 0 || v > heldActVal) {
				heldAct, heldActVal = i, v
			}
			continue
		}
		if waits, free := p.activationWaits(st, moves, i, v, answers); waits {
			// #6770 (activation_answer.go): its mana is a held
			// counterspell's or shield's.
			if v > threshold && (heldAct < 0 || v > heldActVal) {
				heldAct, heldActVal = i, v
			}
			if free && v > threshold && (waitAct < 0 || v > waitActVal) {
				waitAct, waitActVal = i, v
			}
			continue
		}
		if h := p.laterKeepsAnswer(st, moves[i], v, later); h != nil {
			// #6770 (later_answer.go): a held answer needs its mana, and
			// it can be made later.
			if v > threshold && (laterAct < 0 || v > laterActVal) {
				laterAct, laterActVal, laterFor = i, v, h
			}
			continue
		}
		if p.waitsForCombat(st, moves, moves[i], v) {
			// #7620 (after_combat_rows.go): the planeswalker's activation
			// waits for the second main phase. Priced at nothing in vals,
			// so no later rewrite makes it now.
			vals[i] = 0
			if v > threshold && (heldAct < 0 || v > heldActVal) {
				heldAct, heldActVal = i, v
			}
			continue
		}
		if (!isSink || p.oneShotCounters(st, moves[i]) || p.classLevelOneShot(st, moves[i])) && (best < 0 || v > bestVal) {
			best, bestVal, bestReason = i, v, reason
		}
		if isSink && p.beforeMain(st) {
			// #4559: the bot's own upkeep and draw step are not a spend
			// window for a sink either (waitmain.go's premise): the same
			// activation is on offer in the main phase, where it goes after
			// the spells that want the mana.
			if v > threshold && (waited < 0 || v > waitedVal) {
				waited, waitedVal, waitedReason = i, v, reason
			}
			continue
		}
		if !once && p.castWaitsForOwnStack(st, moves[i]) {
			// #6696 (cast_own_stack.go): only the bot's own items are on
			// the stack; priority comes back once they resolve.
			if heldSink < 0 || v > heldSinkVal {
				heldSink, heldSinkVal = i, v
			}
			continue
		}
		if p.answerWaitsForOwnCopy(st, moves[i]) {
			// #7587 (answer_own_stack.go): the bot's own permanent on the
			// stack brings the same ability; both are on offer once it
			// resolves.
			if heldSink < 0 || v > heldSinkVal {
				heldSink, heldSinkVal = i, v
			}
			continue
		}
		if isSink && p.sinkWaitsForStack(st, moves[i]) {
			// #6692 (sink_stack.go): priority comes back once the stack
			// resolves, with the same sink on offer.
			if heldSink < 0 || v > heldSinkVal {
				heldSink, heldSinkVal = i, v
			}
			if anySink < 0 || v > anySinkVal {
				anySink, anySinkVal, anySinkReason = i, v, reason
			}
			continue
		}
		if !once && p.waitsForMain(st, moves[i]) {
			if v > threshold && (waited < 0 || v > waitedVal) {
				waited, waitedVal, waitedReason = i, v, reason
			}
			continue
		}
		bar := threshold
		if leftover && v <= threshold && p.leftoverEligible(st, moves[i]) {
			bar = p.cfg.LeftoverThreshold
			reason += ", leftover mana"
		} else if v <= threshold && v > p.cfg.DoomedCounterBar && p.doomedFire(st, moves[i]) {
			// #6682 (doomed_counters.go): counters the removal on the
			// stack would take with their permanent.
			bar = p.cfg.DoomedCounterBar
			reason += ", counters dying anyway"
		} else if p.cfg.LeftoverThreshold < threshold && v <= threshold && p.dyingAnywayEligible(st, moves[i]) {
			// ADR 0126 §7: a sacrifice of what the bot is about to lose
			// spends nothing it would keep, §5's premise, in any window.
			bar = p.cfg.LeftoverThreshold
			reason += ", dying anyway"
		} else if p.cfg.LeftoverThreshold < threshold && v <= threshold && p.untappedTapMove(st, moves[i]) {
			// #8010 (untap_others.go): a tap of a creature that untaps in
			// the next player's untap step spends nothing it keeps.
			bar = p.cfg.LeftoverThreshold
			reason += ", untaps before the next turn"
		} else if p.cfg.LeftoverThreshold < threshold && v <= threshold && p.doomedTapMove(st, moves[i]) {
			// #7303 (doomed_tap.go): a tap of what the stack is about to
			// destroy spends nothing the bot keeps.
			bar = p.cfg.LeftoverThreshold
			reason += ", taps what it loses anyway"
		} else if p.cfg.LeftoverThreshold < threshold && v <= threshold && p.discardedAtCleanup(st, moves[i]) {
			// #6969 (cleanup_release.go): the cleanup discards it
			// otherwise, so the cast spends no card the bot keeps.
			bar = p.cfg.LeftoverThreshold
			reason += ", discarded at cleanup otherwise"
		} else if p.cfg.LeftoverThreshold < threshold && v <= threshold && p.loyaltyUseOrLose(st, moves[i]) {
			// #6681 (loyalty_eot.go): the turn's loyalty activation is
			// lost at cleanup, and a plus ability spends nothing.
			bar = p.cfg.LeftoverThreshold
			reason += ", loyalty activation this turn"
		} else if p.cfg.LeftoverThreshold < threshold && v <= threshold && p.copyUseOrLose(st, moves[i]) {
			// #6758 (copy_value.go): a copy is made while its pick is on
			// the stack or not at all.
			bar = p.cfg.LeftoverThreshold
			reason += ", a copy now or never"
		} else if p.cfg.LeftoverThreshold < threshold && v <= threshold && p.copiesIdleTrigger(st, moves[i]) {
			// #7150 (idle_mana.go): the same for the bot's own trigger
			// that declares nothing, with mana nothing else can use.
			bar = p.cfg.LeftoverThreshold
			reason += ", a copy now or never with idle mana"
		} else if p.cfg.LeftoverThreshold < threshold && v <= threshold && !st.leftover && p.oneShotCrack(st, moves[i]) {
			// #7150 (idle_mana.go): nothing else can use the mana. A
			// leftover window keeps its own test (leftoverEligible).
			bar = p.cfg.LeftoverThreshold
			reason += ", idle mana"
		} else if p.cfg.LeftoverThreshold < threshold && v <= threshold && p.spareCombatGrant(st, moves[i]) {
			// #4302: a change until end of turn on a creature in combat,
			// with mana the rest of the turn does not need.
			bar = p.cfg.LeftoverThreshold
			reason += ", spare mana in combat"
		} else if p.cfg.PassThreshold < threshold && v <= threshold && p.ninjutsuNow(st, moves[i]) {
			// #6879 (ninjutsu.go): the swap is offered once, before
			// combat damage, and never again this combat.
			bar = p.cfg.PassThreshold
			reason += ", ninjutsu has no later window"
		} else if p.cfg.PassThreshold < threshold && v <= threshold && p.faceUpTapMove(st, moves[i]) {
			// #7644 (face_up_tapper.go): only this combat has a target.
			bar = p.cfg.PassThreshold
			reason += ", only this combat"
		} else if p.cfg.PassThreshold < threshold && v <= threshold && p.crackBeforeMyTurn(st, moves[i]) {
			// #7217 (activation_wait.go): a fetch that waited is cracked
			// before the bot's turn.
			bar = p.cfg.PassThreshold
			reason += ", fetch before my turn"
		} else if p.cfg.PassThreshold < threshold && v <= threshold && p.storedCountersNow(st, moves, moves[i]) {
			// #7150 (spent_counters.go): a token for counters and mana
			// nothing else uses.
			bar = p.cfg.PassThreshold
			reason += ", stored counters"
		} else if p.cfg.PassThreshold < threshold && v <= threshold && p.looksBeforeDraw(st, moves[i]) {
			// #7647 (look_before_draw.go): the draw step is next, and the
			// look can no longer choose that card once it is drawn.
			bar = p.cfg.PassThreshold
			reason += ", a look before the draw"
		} else if p.cfg.PassThreshold < threshold && v <= threshold && p.counterAtMe(st, moves[i]) {
			// #6657 (counter_bar.go): a counter at a spell aimed at the
			// bot has no later window for that spell.
			bar = p.cfg.PassThreshold
			reason += ", counter at a spell aimed at the bot"
		} else if p.cfg.PassThreshold < threshold && v <= threshold && p.beforeShroud(st, moves[i]) {
			// judged33 (shroud_window.go): the last window before an
			// equip gives the target shroud or hexproof.
			bar = p.cfg.PassThreshold
			reason += ", last window before shroud"
		} else if p.cfg.LeftoverThreshold < threshold && v <= threshold && p.spareGrantSave(st, moves[i]) {
			// #4312: a grant that keeps a permanent the stack would
			// remove, with mana the rest of the turn does not need.
			bar = p.cfg.LeftoverThreshold
			reason += ", spare mana for a save"
		}
		// #3615: monstrosity and adapt wait as sinks do, but are not
		// taken last (mana_sink.go, oneShotCounters).
		if isSink && !p.oneShotCounters(st, moves[i]) && !p.classLevelOneShot(st, moves[i]) {
			if anySink < 0 || v > anySinkVal {
				anySink, anySinkVal, anySinkReason = i, v, reason
			}
			if v > bar && (sink < 0 || v > sinkVal) {
				sink, sinkVal, sinkReason = i, v, reason
			}
			continue
		}
		if v > bar && (take < 0 || v > takeVal) {
			take, takeVal, takeReason = i, v, reason
		}
	}
	passIdx := indexOfKind(moves, legal.KindPass)
	if passIdx < 0 {
		// #1501: a defender declaring blockers holds no priority, and
		// its "nothing worth doing" is finishing the declaration —
		// the pass it stands in for.
		passIdx = indexOfKind(moves, legal.KindFinishBlocks)
	}
	d, plan, pl, searched, chosen := p.decidePlan(ctx, st, moves, vals, best, bestVal, threshold, leftover)
	if searched {
		// ADR 0136's amendment of 2026-10-09: a mana source the turn's
		// mana cannot pay for beside the chosen line, weighed against it
		// over two turns (rocknow.go).
		var line []int
		lineVal := takeVal
		switch {
		case chosen:
			for _, c := range pl.members {
				line = append(line, c.index)
			}
			lineVal = pl.value
		case take >= 0:
			line = []int{take}
		}
		if d2, plan2, ok := p.decideRockNow(ctx, st, moves, vals, pl, line, lineVal, threshold, leftover); ok {
			return d2, plan2
		}
	}
	if chosen {
		return d, plan
	}
	if p.holdRemainder(st, moves, vals, take) {
		// ADR 0136 §5 and the owner's decision of 2026-10-09: what is
		// left of this turn's plan is a member it held. It waits for
		// the end step before the bot's turn, its mana kept up.
		return holdDecision(moves, take, takeVal)
	}
	if take < 0 {
		// ADR 0126 §2's amendment of 2026-10-09: a late mana source is
		// cast with mana that would otherwise go unused.
		if i := p.idleRock(st, moves, vals); i >= 0 {
			return aiseat.Decision{Index: i, Reason: fmt.Sprintf("cast idle mana source, leftover mana (+%.2f)", p.cfg.LeftoverThreshold)}, nil
		}
	}
	// #7084: held removal only. A held draw or flash creature is priced
	// at its whole cast, which the next window still makes.
	heldIdx := []int{heldRem}
	heldVals := []float64{heldRemVal}
	p.noteHeld(st, moves, heldIdx, heldVals)
	if p.takeSpendsHeld(st, moves, take, takeVal, heldIdx, heldVals) {
		// #7084 (held_spend.go): at instant speed the take waits while
		// it would leave a held card worth more uncastable.
		take = -1
	}
	if p.takeSpendsWaiting(st, moves, take, takeVal, waitAct, waitActVal) {
		// #6770 (activation_answer.go): the take is worth less than the
		// activation whose mana it spends.
		take = -1
	}
	xNote := ""
	if why, ok := p.takeShrinksHeldX(st, moves, take, takeVal, heldDraw); ok {
		// #6770 (held_xdraw.go): the take costs a held X draw more
		// cards than it is worth.
		take, xNote = -1, why
	}
	if take < 0 && sink >= 0 {
		if why, ok := p.takeShrinksHeldX(st, moves, sink, sinkVal, heldDraw); ok {
			sink, xNote = -1, why
		}
	}
	if take < 0 && sink >= 0 && p.sinkSpendsHeld(st, moves, sink, heldRem, heldDraw, heldFlash) {
		// #6770 (sink_hold.go): the sink's mana is a held card's.
		sink = -1
	}
	if take < 0 && sink >= 0 && p.sinkSpendsReserve(st, moves, sink, sinkVal) {
		// #7083 (held_spend.go): or a held shield's or counterspell's.
		sink = -1
	}
	if take < 0 && sink >= 0 {
		// #4559: the sink spends what nothing else wanted.
		take, takeVal, takeReason = sink, sinkVal, sinkReason+", mana sink last"
	}
	if take >= 0 {
		return aiseat.Decision{Index: take, Reason: fmt.Sprintf("%s (+%.2f)", takeReason, takeVal)}, nil
	}
	if passIdx >= 0 && heldRem >= 0 {
		return aiseat.Decision{Index: passIdx, Reason: fmt.Sprintf("hold for an opponent's turn: %s (+%.2f)", moves[heldRem].Label, heldRemVal)}, nil
	}
	if passIdx >= 0 && heldDraw >= 0 {
		return aiseat.Decision{Index: passIdx, Reason: fmt.Sprintf("hold for the end step before my turn: %s (+%.2f)%s", moves[heldDraw].Label, heldDrawVal, xNote)}, nil
	}
	if passIdx >= 0 && laterAct >= 0 {
		return aiseat.Decision{Index: passIdx, Reason: fmt.Sprintf("hold up: %d mana for %s (+%.2f) over %s (+%.2f)", laterFor.cost.total(), laterFor.card.Name, laterFor.chance*laterFor.value, moves[laterAct].Label, laterActVal)}, nil
	}
	if passIdx >= 0 && heldAct >= 0 {
		return aiseat.Decision{Index: passIdx, Reason: fmt.Sprintf("hold for a later window: %s (+%.2f)", moves[heldAct].Label, heldActVal)}, nil
	}
	if passIdx >= 0 && heldNinja >= 0 {
		return aiseat.Decision{Index: passIdx, Reason: fmt.Sprintf("hold for ninjutsu this combat: %s (+%.2f)", moves[heldNinja].Label, heldNinjaVal)}, nil
	}
	if passIdx >= 0 && heldFlash >= 0 {
		return aiseat.Decision{Index: passIdx, Reason: fmt.Sprintf("hold for an opponent's turn: %s (+%.2f)", moves[heldFlash].Label, heldFlashVal)}, nil
	}
	if passIdx >= 0 && heldSink >= 0 && heldSinkVal > 0 {
		return aiseat.Decision{Index: passIdx, Reason: fmt.Sprintf("wait for the stack to resolve: %s (+%.2f)", moves[heldSink].Label, heldSinkVal)}, nil
	}
	if passIdx >= 0 && waited >= 0 {
		return aiseat.Decision{Index: passIdx, Reason: fmt.Sprintf("wait for the main phase: %s %s (+%.2f)", waitedReason, moves[waited].Label, waitedVal)}, nil
	}
	if passIdx >= 0 {
		return aiseat.Decision{Index: passIdx, Reason: "nothing worth doing"}, nil
	}
	if best >= 0 && bestVal > 0 {
		return aiseat.Decision{Index: best, Reason: bestReason + " (no pass on offer)"}, nil
	}
	if anySink >= 0 && anySinkVal > 0 {
		return aiseat.Decision{Index: anySink, Reason: anySinkReason + " (no pass on offer)"}, nil
	}
	// #1571: no pass, but an answer the enumerator marks always-legal
	// — the attack a CR 508.1d requirement owes while the active
	// player's pass is withheld. This seat holds priority, so a
	// decline would stall the table; take the owed answer.
	if si := p.owedAttack(st, moves); si >= 0 {
		return aiseat.Decision{Index: si, Reason: "owed: " + moves[si].Label + " (at the seat it does most against)"}, nil
	}
	if si := aiseat.SafeIndex(moves); si >= 0 {
		return aiseat.Decision{Index: si, Reason: "owed: " + moves[si].Label}, nil
	}
	// No pass means this seat does not hold priority — a combat
	// declaration window, most likely. Declining is safe there and
	// the runner turns a decline into a pass whenever one exists.
	return aiseat.Decision{Index: aiseat.Decline, Reason: "nothing worth doing"}, nil
}

// decideMulligan keeps a hand that has the lands to function. Two to
// five lands in seven is the standard keepable range; below the floor
// the hand cannot function and above the ceiling it is all lands. With
// KeepNeedsCast, a hand at the floor must also hold a spell it can cast
// soon, or it takes the free mulligan (#2693, mulligan.go). With
// KeepFloodNeedsCast, a hand at the ceiling must hold one it casts by
// turn four (#7480).
//
// The engine's mulligan is the London mulligan (ADR 0168): it always
// draws seven, and a keep puts MulliganBottom cards on the bottom (the
// bot picks them through its choose_cards scoring, which keeps the most
// valuable). So the hand the bot would play is `eff`, seven less what a
// keep bottoms, and it can bottom surplus lands: a hand is keepable when
// some way of bottoming leaves a land count in range. `next` below is
// the hand a mulligan leads to (legal.mulliganMoves' hand_size), and a
// mulligan is free while next is eff.
func (p *Policy) decideMulligan(st *state, moves []legal.Move) aiseat.Decision {
	keep := indexOfType(moves, legal.TypeKeepHand)
	mull := indexOfType(moves, legal.TypeMulligan)
	if keep < 0 {
		return aiseat.Decision{Index: 0, Reason: "no keep on offer"}
	}
	if mull < 0 || st.seat == nil {
		return aiseat.Decision{Index: keep, Reason: "keep (no mulligan on offer)"}
	}
	size := len(st.seat.Hand.Cards)
	lands, manaLands := p.handLands(st.seat.Hand.Cards)
	next := decode[mulliganParams](moves[mull].Params).HandSize
	// #3615 bot28: once the mulligan costs a card, one land with Sol
	// Ring and a second mana source counts the rock as a second land.
	fast := p.cfg.KeepCountsFastMana && next < size-min(st.seat.MulliganBottom, size) && fastManaLand(st.seat.Hand.Cards, manaLands)
	if fast {
		manaLands = 2
	}
	// #6702: a hand with no land that makes mana casts nothing at all;
	// it digs past the stops below while the next hand is big enough.
	if manaLands == 0 && size > 0 && p.cfg.MulliganNoLandTo > 0 && next >= p.cfg.MulliganNoLandTo {
		return aiseat.Decision{
			Index:  mull,
			Reason: fmt.Sprintf("mulligan: no land that makes mana in %d, to %d", size, next),
		}
	}
	stops := st.seat.MulligansTaken >= p.cfg.MaxMulligans || next <= 5
	if manaLands == 1 && stops && p.cfg.MulliganOneLandTo > 0 && next >= p.cfg.MulliganOneLandTo {
		// #6702: one land in a six-card keep is a hand that waits on
		// its draws; the five the mulligan leads to is better. Only
		// where the stops below would keep it: before them the land
		// floor ships it, with its own reason.
		return aiseat.Decision{
			Index:  mull,
			Reason: fmt.Sprintf("mulligan: one land that makes mana in %d, to %d", size, next),
		}
	}
	if st.seat.MulligansTaken >= p.cfg.MaxMulligans {
		return aiseat.Decision{Index: keep, Reason: "keep (out of mulligans)"}
	}
	if next <= 5 {
		// Digging below six costs more than a bad hand does.
		return aiseat.Decision{Index: keep, Reason: "keep (not digging past six)"}
	}
	bottom := min(st.seat.MulliganBottom, size)
	eff := size - bottom
	lo, hi := p.cfg.KeepMinLands, p.cfg.KeepMaxLands
	if eff > 0 && eff < 7 {
		// A smaller hand needs proportionally fewer lands.
		hi = eff - 1
	}
	// Bottoming can shed up to `bottom` lands but never adds one, so
	// the kept hand's lands run from lands-bottom to lands. The floor
	// counts the lands that make mana (#6702), the ceiling every land.
	if manaLands < lo || lands-bottom > hi {
		return aiseat.Decision{
			Index:  mull,
			Reason: fmt.Sprintf("mulligan: %d lands in %d, keeping %d", lands, size, eff),
		}
	}
	// #6653: a hand whose lands cast none of its spells, at any mana
	// value, is mulliganed even when the mulligan costs a card. Two
	// Plains and a hand of black spells is a six-card hand that waits
	// for a black source; a fresh seven less one is better.
	if p.cfg.KeepNeedsColour && !p.castableAtAll(st.seat.Hand.Cards) && hasSpell(st.seat.Hand.Cards) {
		return aiseat.Decision{
			Index:  mull,
			Reason: fmt.Sprintf("mulligan: %d lands in %d cast none of its spells", lands, size),
		}
	}
	if p.cfg.KeepNeedsCast && manaLands == lo && next >= eff && !p.castableSoon(st.seat.Hand.Cards, manaLands) {
		return aiseat.Decision{
			Index:  mull,
			Reason: fmt.Sprintf("mulligan: %d lands in %d and nothing castable by %d mana", manaLands, size, manaLands+p.cfg.KeepCastReach),
		}
	}
	// #7480: the ceiling's side of the same check.
	if p.cfg.KeepFloodNeedsCast && lands-bottom == hi && next >= eff && !p.castableByTurn(st.seat.Hand.Cards, manaLands, keepFloodTurn) {
		return aiseat.Decision{
			Index:  mull,
			Reason: fmt.Sprintf("mulligan: %d lands in %d and nothing castable by turn %d, free", lands, size, keepFloodTurn),
		}
	}
	if p.cfg.KeepTwoLandsNeedRamp && manaLands == lo && next >= eff && !hasRamp(st.seat.Hand.Cards, manaLands) {
		return aiseat.Decision{
			Index:  mull,
			Reason: fmt.Sprintf("mulligan: %d lands in %d and no ramp, free", manaLands, size),
		}
	}
	if fast {
		return aiseat.Decision{Index: keep, Reason: fmt.Sprintf("keep: one land that makes mana, Sol Ring and a second mana source in %d", size)}
	}
	return aiseat.Decision{Index: keep, Reason: fmt.Sprintf("keep: %d lands in %d", lands, size)}
}

// --- small helpers over a move list -------------------------------

func anyKind(moves []legal.Move, k legal.Kind) bool {
	for i := range moves {
		if moves[i].Kind == k {
			return true
		}
	}
	return false
}

func allKind(moves []legal.Move, k legal.Kind) bool {
	for i := range moves {
		if moves[i].Kind != k {
			return false
		}
	}
	return len(moves) > 0
}

func indexOfKind(moves []legal.Move, k legal.Kind) int {
	for i := range moves {
		if moves[i].Kind == k {
			return i
		}
	}
	return -1
}

func indexOfType(moves []legal.Move, t string) int {
	for i := range moves {
		if moves[i].Type == t {
			return i
		}
	}
	return -1
}

// withoutCommandZoneRows is seat s with its command zone's ability rows
// and purpose cleared, on copies: the view is shared with the other
// seats and is never written (Config.PriceCommandZoneRows off, #6659).
func withoutCommandZoneRows(s *protocol.PlayerView) *protocol.PlayerView {
	out := *s
	out.Command.Cards = slices.Clone(s.Command.Cards)
	for i := range out.Command.Cards {
		out.Command.Cards[i].AbilityRows = nil
		out.Command.Cards[i].Purpose = nil
	}
	return &out
}
