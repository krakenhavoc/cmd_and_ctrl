// Package botarena plays headless bot-vs-bot games and reports what
// happened — ADR 0052 decision 4, the measurement half of the bot
// eval harness.
//
// # Why this is not a test
//
// aiseat's whole-game tests already seat four bots and play to a
// winner. What they cannot do is answer "is `assisted` stronger than
// `heuristic`", because that question needs tens of games, minutes of
// wall clock, a model endpoint, a Scryfall dump, and an answer that
// is a number with a confidence interval rather than a pass or a
// fail. This package is that: a library the `boteval arena`
// subcommand drives, whose output is a report somebody reads.
//
// # Why it lives outside aiseat/
//
// An arena has to hold the authoritative *game.Game and a *ws.Room.
// Every package under aiseat/ is forbidden from importing
// internal/game (ADR 0033 §3, enforced by
// heuristic/imports_test.go over Imports, TestImports AND
// XTestImports), because a POLICY holding authoritative state could
// read an opponent's hand. The ban is on policies; this is a harness,
// and it hands each policy nothing but the filtered aiseat.Input the
// runner would. So it sits here, above the ban, next to the engine.
//
// # What the numbers mean
//
// A win rate from N games is a coin-flip estimate and is reported as
// one: every rate carries a Wilson 95% interval and the null rate the
// table would produce by chance (1/seats). Four-seat tables rotate
// seat order between games, because turn order in Commander is worth
// real percentage points and a fixed order would measure the chair
// rather than the policy.
package botarena

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/decisionlog"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/deckprofile"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/model"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/pinned"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/rules"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// SeatSpec is one contestant: a tier, the deck it plays, and the name
// its results are tallied under.
type SeatSpec struct {
	// Tier is the bot difficulty (random, heuristic, assisted, strong).
	Tier tiers.Tier `json:"tier"`
	// Deck is a curated deck id. Empty deals BattleDeck, which needs
	// no Scryfall dump and is what the ungated tests use.
	Deck string `json:"deck,omitempty"`
	// Name is the key this seat's results are tallied under. Empty
	// takes the tier's own name, which is what a plain
	// "assisted vs heuristic" run wants; set it to compare two
	// configurations of the SAME tier in one run.
	Name string `json:"name,omitempty"`
	// Variant is an arena-only configuration of Tier: VariantBaseline
	// or VariantNoExert. Empty is the tier as the lobby seats it.
	Variant string `json:"variant,omitempty"`
}

// VariantBaseline is the heuristic frozen as it priced cards before
// S66: heuristic.BaselineConfig, seated as the contestant
// `heuristic-baseline` (ADR 0126 §1 item 3). It is an arena name only,
// never a tier: the lobby and GET /bot/options do not know it.
const VariantBaseline = "baseline"

// BaselineContestant is VariantBaseline's contestant name.
const BaselineContestant = string(tiers.Heuristic) + "-" + VariantBaseline

// VariantNoExert is today's heuristic with ADR 0130 §9's exert pricing
// off (Config.PriceExert false), seated as `heuristic-noexert`: the
// heuristic as it played before ADR 0130 PR 3, so a run against
// `heuristic` measures the exert pricing alone. An arena name only,
// like heuristic-baseline.
const VariantNoExert = "noexert"

// NoExertContestant is VariantNoExert's contestant name.
const NoExertContestant = string(tiers.Heuristic) + "-" + VariantNoExert

// VariantNoPlan is today's heuristic with ADR 0136's turn plan off
// (Config.PlanTurnMana false), seated as `heuristic-noplan` (ADR 0136
// §8, owner answer 8): a run of `heuristic` against it measures the
// plan alone. An arena name only, like heuristic-baseline.
const VariantNoPlan = "noplan"

// NoPlanContestant is VariantNoPlan's contestant name.
const NoPlanContestant = string(tiers.Heuristic) + "-" + VariantNoPlan

// VariantNoTemporary is today's heuristic with #4302's pricing of a
// change until end of turn off (Config.PriceTemporaryEffects false),
// seated as `heuristic-notemporary`: a target that a declared benefit or
// harm is aimed at is priced as it was before #4302, so a run against
// `heuristic` measures that pricing alone. An arena name only, like
// heuristic-baseline.
const VariantNoTemporary = "notemporary"

// NoTemporaryContestant is VariantNoTemporary's contestant name.
const NoTemporaryContestant = string(tiers.Heuristic) + "-" + VariantNoTemporary

// VariantNoGrants is today's heuristic with #4312's two prices of a
// benefit until end of turn off (Config.PriceGrantSaves and
// PriceEvasionGrants false), seated as `heuristic-nogrants`: a protection
// grant in answer to removal and an evasion grant before attacks are
// priced as #4302 priced them, so a run against `heuristic` measures
// those two alone. An arena name only, like heuristic-baseline.
const VariantNoGrants = "nogrants"

// NoGrantsContestant is VariantNoGrants's contestant name.
const NoGrantsContestant = string(tiers.Heuristic) + "-" + VariantNoGrants

// VariantNoIdleAnswers disables only the #4318 defensive-row prices.
const VariantNoIdleAnswers = "noidleanswers"

// NoIdleAnswersContestant is an arena name only.
const NoIdleAnswersContestant = string(tiers.Heuristic) + "-" + VariantNoIdleAnswers

// VariantNoReconfigure disables only #4321's reconfigure pricing.
const VariantNoReconfigure = "noreconfigure"

// NoReconfigureContestant is an arena name only.
const NoReconfigureContestant = string(tiers.Heuristic) + "-" + VariantNoReconfigure

// VariantNoOutnumber disables only #4316's late-attacker loss pricing.
const VariantNoOutnumber = "nooutnumber"

// NoOutnumberContestant is an arena name only.
const NoOutnumberContestant = string(tiers.Heuristic) + "-" + VariantNoOutnumber

// VariantNoLandOrder disables only #4317's land-drop ordering.
const VariantNoLandOrder = "nolandorder"

// NoLandOrderContestant is an arena name only.
const NoLandOrderContestant = string(tiers.Heuristic) + "-" + VariantNoLandOrder

// VariantNoEntryCounters disables only #4322's entry-counter body pricing.
const VariantNoEntryCounters = "noentrycounters"

// NoEntryCountersContestant is an arena name only.
const NoEntryCountersContestant = string(tiers.Heuristic) + "-" + VariantNoEntryCounters

// VariantNoManaSink disables #4559's mana sink ordering and graveyard
// exile pricing (Config.SinkManaLast and PriceGraveyardExile false).
const VariantNoManaSink = "nomanasink"

// NoManaSinkContestant is an arena name only.
const NoManaSinkContestant = string(tiers.Heuristic) + "-" + VariantNoManaSink

// VariantRampCurve turns on #5084's ramp curve for a land search that
// sacrifices its source (Config.PriceRampCurve), which DefaultConfig leaves off.
const VariantRampCurve = "rampcurve"

// RampCurveContestant is an arena name only.
const RampCurveContestant = string(tiers.Heuristic) + "-" + VariantRampCurve

// VariantNoModePicks disables only #4674's mode_pick pricing.
const VariantNoModePicks = "nomodepicks"

// NoModePicksContestant is an arena name only.
const NoModePicksContestant = string(tiers.Heuristic) + "-" + VariantNoModePicks

// VariantSpareTokens turns on #4991's spare-token sacrifice price
// (Config.PriceSpareTokens), which DefaultConfig leaves off.
const VariantSpareTokens = "sparetokens"

// SpareTokensContestant is an arena name only.
const SpareTokensContestant = string(tiers.Heuristic) + "-" + VariantSpareTokens

// VariantSourceCounters turns on #5083's pricing of a row's +1/+1
// counter on its own source (Config.PriceSourceCounters), which
// DefaultConfig leaves off.
const VariantSourceCounters = "sourcecounters"

// SourceCountersContestant is an arena name only.
const SourceCountersContestant = string(tiers.Heuristic) + "-" + VariantSourceCounters

// VariantNoSpareMana turns off #5085's spare mana-rock sacrifice price
// (Config.PriceSpareManaSources), to measure it alone.
const VariantNoSpareMana = "nosparemana"

// NoSpareManaContestant is an arena name only.
const NoSpareManaContestant = string(tiers.Heuristic) + "-" + VariantNoSpareMana

// VariantNoRiders disables only #4978's rider prices (Config.PriceRiders
// false): scry, learn, discover, amass and the Ring priced at nothing.
const VariantNoRiders = "noriders"

// NoRidersContestant is an arena name only.
const NoRidersContestant = string(tiers.Heuristic) + "-" + VariantNoRiders

// VariantNoResolutionMana disables only #4980's price of the mana a row
// adds on a numbered resolution (Config.PriceResolutionMana false):
// Soulbright Seeker's third activation priced as a trample grant alone.
const VariantNoResolutionMana = "noresolutionmana"

// NoResolutionManaContestant is an arena name only.
const NoResolutionManaContestant = string(tiers.Heuristic) + "-" + VariantNoResolutionMana

// VariantTriggerMana turns on #4770's count of triggered mana in the turn
// plan's mana model (Config.PlanTriggerMana), which DefaultConfig leaves
// off.
const VariantTriggerMana = "triggermana"

// TriggerManaContestant is an arena name only.
const TriggerManaContestant = string(tiers.Heuristic) + "-" + VariantTriggerMana

// VariantXPumps turns on #4976's price of a pump of the announced X
// (Config.PriceXPumps), which DefaultConfig leaves off: Tyvar's Stand,
// Hatred and Mishra's Command's +X priced at the move's X.
const VariantXPumps = "xpumps"

// XPumpsContestant is an arena name only.
const XPumpsContestant = string(tiers.Heuristic) + "-" + VariantXPumps

// VariantMaxXLife is today's heuristic offered only the largest X for a
// sweep whose X is paid in life, as before #6711's second half
// (Config.OfferXLifeSteps false), seated as `heuristic-maxxlife`.
const VariantMaxXLife = "maxxlife"

// MaxXLifeContestant is an arena name only.
const MaxXLifeContestant = string(tiers.Heuristic) + "-" + VariantMaxXLife

// VariantReStack is today's heuristic stacking an activation on a pick
// an ability already on the stack takes (a graveyard exile, a ping), as
// before #6750 (Config.AbilitiesOnStack false), seated as `heuristic-
// restack`.
const VariantReStack = "restack"

// ReStackContestant is an arena name only.
const ReStackContestant = string(tiers.Heuristic) + "-" + VariantReStack

// VariantNoTeamPumps disables only #4320's team-pump price
// (Config.PriceTeamPumps false): a row that pumps every creature its
// controller controls until end of turn keeps the flat ActivateBase.
const VariantNoTeamPumps = "noteampumps"

// NoTeamPumpsContestant is an arena name only.
const NoTeamPumpsContestant = string(tiers.Heuristic) + "-" + VariantNoTeamPumps

// VariantNoStackDoom disables only #3615's price of removal at a
// permanent the stack already removes (Config.PriceStackDoom false),
// seated as `heuristic-nostackdoom`.
const VariantNoStackDoom = "nostackdoom"

// NoStackDoomContestant is an arena name only.
const NoStackDoomContestant = string(tiers.Heuristic) + "-" + VariantNoStackDoom

// VariantNoIdlePumps disables only #3615's price of a toughness-only
// self pump with nothing to stop (Config.PriceIdlePumps false), seated
// as `heuristic-noidlepumps`.
const VariantNoIdlePumps = "noidlepumps"

// NoIdlePumpsContestant is an arena name only.
const NoIdlePumpsContestant = string(tiers.Heuristic) + "-" + VariantNoIdlePumps

// VariantNoUtilityBodies disables only #3615's floor under a creature
// cast with ability rows (Config.PriceUtilityBodies false), seated as
// `heuristic-noutilitybodies`.
const VariantNoUtilityBodies = "noutilitybodies"

// NoUtilityBodiesContestant is an arena name only.
const NoUtilityBodiesContestant = string(tiers.Heuristic) + "-" + VariantNoUtilityBodies

// VariantNoLethalTrim disables only #3615's trim of an all-in swing to
// one seat and no overkill (Config.TrimLethalPush false), seated as
// `heuristic-nolethaltrim`.
const VariantNoLethalTrim = "nolethaltrim"

// NoLethalTrimContestant is an arena name only.
const NoLethalTrimContestant = string(tiers.Heuristic) + "-" + VariantNoLethalTrim

// VariantNoCounterRelevance disables only #3615's price of a counter by
// what the countered spell does to the bot (Config.PriceCounterRelevance
// false), seated as `heuristic-nocounterrelevance`.
const VariantNoCounterRelevance = "nocounterrelevance"

// NoCounterRelevanceContestant is an arena name only.
const NoCounterRelevanceContestant = string(tiers.Heuristic) + "-" + VariantNoCounterRelevance

// VariantNoAttackerSweeps reads an "attacking creatures" sweep as the
// catalog declared Aetherize before #3615 (Config.PriceAttackerSweeps
// false), seated as `heuristic-noattackersweeps`.
const VariantNoAttackerSweeps = "noattackersweeps"

// NoAttackerSweepsContestant is an arena name only.
const NoAttackerSweepsContestant = string(tiers.Heuristic) + "-" + VariantNoAttackerSweeps

// VariantNoExileIndestructible prices an exile's pick of an
// indestructible permanent like a destroy's, as before #7088
// (Config.ExileIgnoresIndestructible false), seated as
// `heuristic-noexileindestructible`.
const VariantNoExileIndestructible = "noexileindestructible"

// NoExileIndestructibleContestant is an arena name only.
const NoExileIndestructibleContestant = string(tiers.Heuristic) + "-" + VariantNoExileIndestructible

// VariantNoBounceIndestructible prices a bounce's pick of an
// indestructible permanent like a destroy's, as before #7088's bounce
// half (Config.BounceIgnoresIndestructible false), seated as
// `heuristic-nobounceindestructible`.
const VariantNoBounceIndestructible = "nobounceindestructible"

// NoBounceIndestructibleContestant is an arena name only.
const NoBounceIndestructibleContestant = string(tiers.Heuristic) + "-" + VariantNoBounceIndestructible

// VariantNoBounceModes prices a modal spell's bounce-mode pick of an
// indestructible permanent like a destroy's, as before #7088's mode half
// (Config.BounceModesIgnoreIndestructible false), seated as
// `heuristic-nobouncemodes`.
const VariantNoBounceModes = "nobouncemodes"

// NoBounceModesContestant is an arena name only.
const NoBounceModesContestant = string(tiers.Heuristic) + "-" + VariantNoBounceModes

// VariantNoPopulate prices populate and proliferate riders at nothing,
// as before #7041 (Config.PricePopulateProliferate false), seated as
// `heuristic-nopopulate`.
const VariantNoPopulate = "nopopulate"

// NoPopulateContestant is an arena name only.
const NoPopulateContestant = string(tiers.Heuristic) + "-" + VariantNoPopulate

// VariantNoForcedAttacks keeps Bident of Thassa's forced attack at the
// flat activation price, as before #7041 (Config.PriceForcedAttacks
// false), seated as `heuristic-noforcedattacks`.
const VariantNoForcedAttacks = "noforcedattacks"

// NoForcedAttacksContestant is an arena name only.
const NoForcedAttacksContestant = string(tiers.Heuristic) + "-" + VariantNoForcedAttacks

// VariantRiderLifeProxy pays the LifePayoff proxy on a row whose only
// declared payoff is a rider, as before #7187 (Config.RiderRowsPayLife
// false), seated as `heuristic-riderlifeproxy`.
const VariantRiderLifeProxy = "riderlifeproxy"

// RiderLifeProxyContestant is an arena name only.
const RiderLifeProxyContestant = string(tiers.Heuristic) + "-" + VariantRiderLifeProxy

// VariantNoMassGoad keeps a mass goad's cast (Disrupt Decorum) at the
// flat proxy, as before #7154 (Config.PriceMassGoad false), seated as
// `heuristic-nomassgoad`.
const VariantNoMassGoad = "nomassgoad"

// NoMassGoadContestant is an arena name only.
const NoMassGoadContestant = string(tiers.Heuristic) + "-" + VariantNoMassGoad

// VariantNoStackShrinks prices each of a move's shrinks on one creature
// on its own, as before #7086 (Config.StackShrinkPicks false), seated
// as `heuristic-nostackshrinks`.
const VariantNoStackShrinks = "nostackshrinks"

// NoStackShrinksContestant is an arena name only.
const NoStackShrinksContestant = string(tiers.Heuristic) + "-" + VariantNoStackShrinks

// VariantNoFlickers prices a flicker of an opposing permanent as
// removal, as before #7086 (Config.PriceFlickers false), seated as
// `heuristic-noflickers`.
const VariantNoFlickers = "noflickers"

// NoFlickersContestant is an arena name only.
const NoFlickersContestant = string(tiers.Heuristic) + "-" + VariantNoFlickers

// VariantNoRemovalPicks turns off #7088's and #7086's prices together
// (Config.ExileIgnoresIndestructible, StackShrinkPicks and
// PriceFlickers false), for their head to head, seated as
// `heuristic-noremovalpicks`.
const VariantNoRemovalPicks = "noremovalpicks"

// NoRemovalPicksContestant is an arena name only.
const NoRemovalPicksContestant = string(tiers.Heuristic) + "-" + VariantNoRemovalPicks

// VariantNoForeignPicks prices an own_permanents pick of an opponent's
// permanent as giving it up, as before #7085
// (Config.PriceForeignPermanentPicks false), seated as
// `heuristic-noforeignpicks`.
const VariantNoForeignPicks = "noforeignpicks"

// NoForeignPicksContestant is an arena name only.
const NoForeignPicksContestant = string(tiers.Heuristic) + "-" + VariantNoForeignPicks

// VariantLoyaltyAfterCast lets a cast outrank a free plus loyalty
// ability in the bot's own main phase, as before #7088's follow-on
// (Config.LoyaltyBeforeCast false), seated as
// `heuristic-loyaltyaftercast`.
const VariantLoyaltyAfterCast = "loyaltyaftercast"

// LoyaltyAfterCastContestant is an arena name only.
const LoyaltyAfterCastContestant = string(tiers.Heuristic) + "-" + VariantLoyaltyAfterCast

// VariantLoyaltyFlat prices every loyalty counter the same, usable or not,
// as before #6665 (Config.Weights.SpareLoyalty 0), seated as
// `heuristic-loyaltyflat`.
const VariantLoyaltyFlat = "loyaltyflat"

// LoyaltyFlatContestant is an arena name only.
const LoyaltyFlatContestant = string(tiers.Heuristic) + "-" + VariantLoyaltyFlat

// VariantNoActivatedSweepDrains prices an activated sweep without the
// death drains it sets off, as before #7090
// (Config.PriceActivatedSweepDrains false), seated as
// `heuristic-noactivatedsweepdrains`.
const VariantNoActivatedSweepDrains = "noactivatedsweepdrains"

// NoActivatedSweepDrainsContestant is an arena name only.
const NoActivatedSweepDrainsContestant = string(tiers.Heuristic) + "-" + VariantNoActivatedSweepDrains

// VariantNoSweepAftermath prices a sweep without its victims' death
// tokens and the edicts their deaths set off, as before #7090
// (Config.PriceSweepAftermath false), seated as
// `heuristic-nosweepaftermath`.
const VariantNoSweepAftermath = "nosweepaftermath"

// NoSweepAftermathContestant is an arena name only.
const NoSweepAftermathContestant = string(tiers.Heuristic) + "-" + VariantNoSweepAftermath

// VariantNoCopySweeps turns off #7085's and #7090's prices together
// (Config.PriceForeignPermanentPicks, PriceActivatedSweepDrains and
// PriceSweepAftermath false), for their head to head, seated as
// `heuristic-nocopysweeps`.
const VariantNoCopySweeps = "nocopysweeps"

// NoCopySweepsContestant is an arena name only.
const NoCopySweepsContestant = string(tiers.Heuristic) + "-" + VariantNoCopySweeps

// VariantNoWastedTargets disables only #3615's price of an instant's
// or a sorcery's pick that removes nothing: an indestructible permanent,
// or one picked twice (Config.PriceWastedTargets false), seated as
// `heuristic-nowastedtargets`.
const VariantNoWastedTargets = "nowastedtargets"

// NoWastedTargetsContestant is an arena name only.
const NoWastedTargetsContestant = string(tiers.Heuristic) + "-" + VariantNoWastedTargets

// VariantEmptyEdicts prices a modal cast's edict bullet at a player with
// nothing to sacrifice as the player pick it was before data35
// (Config.EmptyEdictBullets false), seated as `heuristic-emptyedicts`.
const VariantEmptyEdicts = "emptyedicts"

// EmptyEdictsContestant is an arena name only.
const EmptyEdictsContestant = string(tiers.Heuristic) + "-" + VariantEmptyEdicts

// VariantNoOwnRemoval prices a removal spell's pick of the seat's own
// permanent at the flat OwnPermanentTarget, as before #6566
// (Config.PriceOwnRemoval false), seated as `heuristic-noownremoval`.
const VariantNoOwnRemoval = "noownremoval"

// NoOwnRemovalContestant is an arena name only.
const NoOwnRemovalContestant = string(tiers.Heuristic) + "-" + VariantNoOwnRemoval

// VariantNoTokenRemoval prices one-for-one removal at an opposing token
// as at any other permanent, as before #6568 (Config.TokenRemovalShare
// 1), seated as `heuristic-notokenremoval`.
const VariantNoTokenRemoval = "notokenremoval"

// NoTokenRemovalContestant is an arena name only.
const NoTokenRemovalContestant = string(tiers.Heuristic) + "-" + VariantNoTokenRemoval

// VariantNoBeneficialPicks prices a trigger's beneficial pick_target as
// any other pick, as before #6572 (Config.PriceBeneficialPicks false),
// seated as `heuristic-nobeneficialpicks`.
const VariantNoBeneficialPicks = "nobeneficialpicks"

// NoBeneficialPicksContestant is an arena name only.
const NoBeneficialPicksContestant = string(tiers.Heuristic) + "-" + VariantNoBeneficialPicks

// VariantNoOthersOnly counts an "another creature" death payoff's own
// death, as before #6918 (Config.DrainOthersOnly false), seated as
// `heuristic-noothersonly`.
const VariantNoOthersOnly = "noothersonly"

// NoOthersOnlyContestant is an arena name only.
const NoOthersOnlyContestant = string(tiers.Heuristic) + "-" + VariantNoOthersOnly

// VariantSwingBeforeDrain starts a drain kill only when it ends more
// seats than the all-in swing alone, as before #6724's judged18 window
// (Config.DrainBeforeSwing false), seated as `heuristic-swingbeforedrain`.
const VariantSwingBeforeDrain = "swingbeforedrain"

// SwingBeforeDrainContestant is an arena name only.
const SwingBeforeDrainContestant = string(tiers.Heuristic) + "-" + VariantSwingBeforeDrain

// VariantBlindSacrificeGain counts a drain kill without what an
// opponent gains back for each sacrifice (Carmen, Cruel Skymarcher) and
// never sacrifices an outlet to another, as before #6724's judged21
// window (Config.DrainCountsSacrificeGain false), seated as
// `heuristic-blindsacgain`.
const VariantBlindSacrificeGain = "blindsacgain"

// BlindSacrificeGainContestant is an arena name only.
const BlindSacrificeGainContestant = string(tiers.Heuristic) + "-" + VariantBlindSacrificeGain

// VariantNoDestroyIndestructible prices a destroy trigger's or row's pick
// of an indestructible permanent as removal, as before #6699
// (Config.PriceDestroyIndestructible false), seated as
// `heuristic-nodestroyindestructible`.
const VariantNoDestroyIndestructible = "nodestroyindestructible"

// NoDestroyIndestructibleContestant is an arena name only.
const NoDestroyIndestructibleContestant = string(tiers.Heuristic) + "-" + VariantNoDestroyIndestructible

// VariantNoKillDrains prices a one-target kill without the death
// drains it sets off, as before #6917 (Config.PriceKillDrains false),
// seated as `heuristic-nokilldrains`.
const VariantNoKillDrains = "nokilldrains"

// NoKillDrainsContestant is an arena name only.
const NoKillDrainsContestant = string(tiers.Heuristic) + "-" + VariantNoKillDrains

// VariantNoVictimDies prices a one-target kill as the body gone, without
// the creature tokens its own death makes, and Twitching Doll's counted
// Spiders at the flat activation price (Config.PriceVictimDies and
// Config.PriceCountedTokens false, #6917, #6665), seated as
// `heuristic-novictimdies`.
const VariantNoVictimDies = "novictimdies"

// NoVictimDiesContestant is an arena name only.
const NoVictimDiesContestant = string(tiers.Heuristic) + "-" + VariantNoVictimDies

// VariantNoFreeChoiceValue answers Agitator Ant's counters, explore's
// confirm and Brainstorm's put-back order as before #6764
// (Config.PriceFreeChoiceValue false), seated as
// `heuristic-nofreechoicevalue`.
const VariantNoFreeChoiceValue = "nofreechoicevalue"

// NoFreeChoiceValueContestant is an arena name only.
const NoFreeChoiceValueContestant = string(tiers.Heuristic) + "-" + VariantNoFreeChoiceValue

// VariantNoMassReturns prices Living Death's returns at nothing, as
// before #6923 (Config.PriceMassReturns false), seated as
// `heuristic-nomassreturns`.
const VariantNoMassReturns = "nomassreturns"

// NoMassReturnsContestant is an arena name only.
const NoMassReturnsContestant = string(tiers.Heuristic) + "-" + VariantNoMassReturns

// VariantWalkerSolo is today's heuristic pricing each attacker at an
// opposing planeswalker alone against its controller's blockers, as
// before #7332 (Config.AttackWalkerGangs false), seated as
// `heuristic-walkersolo`.
const VariantWalkerSolo = "walkersolo"

// WalkerSoloContestant is an arena name only.
const WalkerSoloContestant = string(tiers.Heuristic) + "-" + VariantWalkerSolo

// VariantNoEnterSeen counts only the entry payoffs that survive on the
// battlefield when Living Death's returns are priced, as before #6923's
// leftover: a returning Witty Roastmaster counts nothing
// (Config.RememberEnterPayoffs false), seated as `heuristic-noenterseen`.
const VariantNoEnterSeen = "noenterseen"

// NoEnterSeenContestant is an arena name only.
const NoEnterSeenContestant = string(tiers.Heuristic) + "-" + VariantNoEnterSeen

// VariantNoTargetOutcomes prices a trigger's fight, undeclared ping,
// Terastodon, Druid Class and Bojuka Bog picks as before #6763
// (Config.PriceTargetOutcomes false), seated as
// `heuristic-notargetoutcomes`.
const VariantNoTargetOutcomes = "notargetoutcomes"

// NoTargetOutcomesContestant is an arena name only.
const NoTargetOutcomesContestant = string(tiers.Heuristic) + "-" + VariantNoTargetOutcomes

// VariantNoKillMana prices a fight's kill of a mana creature by its
// body alone, as before #6763's Config.KillPricesManaCreatures,
// seated as `heuristic-nokillmana`.
const VariantNoKillMana = "nokillmana"

// NoKillManaContestant is an arena name only.
const NoKillManaContestant = string(tiers.Heuristic) + "-" + VariantNoKillMana

// VariantNoFreeFaceUp prices a free "you may turn a permanent you control
// face up" prompt flat, as before #6764's Config.PriceFreeFaceUp, seated
// as `heuristic-nofreefaceup`.
const VariantNoFreeFaceUp = "nofreefaceup"

// NoFreeFaceUpContestant is an arena name only.
const NoFreeFaceUpContestant = string(tiers.Heuristic) + "-" + VariantNoFreeFaceUp

// VariantFlatRedirects prices a retarget prompt and a "tap or untap that
// permanent" pick flat, as before #6764's Config.PriceRedirectChoices,
// seated as `heuristic-flatredirects`.
const VariantFlatRedirects = "flatredirects"

// FlatRedirectsContestant is an arena name only.
const FlatRedirectsContestant = string(tiers.Heuristic) + "-" + VariantFlatRedirects

// VariantNoPlayFree prices a choose_cards pick that plays the named card
// for free (Evercoat Ursine) at choose_cards' flat price, as before
// #6764's Config.PricePlayFreePicks, seated as `heuristic-noplayfree`.
const VariantNoPlayFree = "noplayfree"

// NoPlayFreeContestant is an arena name only.
const NoPlayFreeContestant = string(tiers.Heuristic) + "-" + VariantNoPlayFree

// VariantHideawaySearch prices a hideaway's face-down exile (Evercoat
// Ursine) at the library tutor price, as before #7147's
// Config.PriceHideawayPicks, seated as `heuristic-hideawaysearch`.
const VariantHideawaySearch = "hideawaysearch"

// HideawaySearchContestant is an arena name only.
const HideawaySearchContestant = string(tiers.Heuristic) + "-" + VariantHideawaySearch

// VariantExilePutFlat prices a pick that puts an own exiled card onto
// the battlefield (Winter, Cynical Opportunist) at choose_cards' flat
// price, as before #3615 judged21's Config.PriceExilePuts, seated as
// `heuristic-exileputflat`.
const VariantExilePutFlat = "exileputflat"

// ExilePutFlatContestant is an arena name only.
const ExilePutFlatContestant = string(tiers.Heuristic) + "-" + VariantExilePutFlat

// VariantFreeFights takes a "you may have it fight" prompt as free value
// and prices Summoner's Sending's exile without its token's counter, as
// before #6763's Config.PriceFightPrompts and
// Config.PriceExileTokenCounter, seated as `heuristic-freefights`.
const VariantFreeFights = "freefights"

// FreeFightsContestant is an arena name only.
const FreeFightsContestant = string(tiers.Heuristic) + "-" + VariantFreeFights

// VariantIdleFreeValue leaves Steel Overseer's free end-step tap at the
// flat activation price and prices a haste Equipment's move onto a
// summoning-sick creature by the two bodies only, as before #7150's
// Config.FreeArtifactTeamCounters and Config.EquipHasteToFresh, seated as
// `heuristic-idlefreevalue`.
const VariantIdleFreeValue = "idlefreevalue"

// IdleFreeValueContestant is an arena name only.
const IdleFreeValueContestant = string(tiers.Heuristic) + "-" + VariantIdleFreeValue

// VariantForeignExileFlat prices a pick that puts another player's
// exiled cards onto the battlefield under the bot's control (Oblivion
// Sower's lands) at choose_cards' flat price, as before #6764's
// Config.PriceForeignExilePuts, seated as `heuristic-foreignexileflat`.
const VariantForeignExileFlat = "foreignexileflat"

// ForeignExileFlatContestant is an arena name only.
const ForeignExileFlatContestant = string(tiers.Heuristic) + "-" + VariantForeignExileFlat

// VariantConvertFlat prices a pick that sends an exiled card to its
// owner's graveyard for a token (Currency Converter's Treasure or 2/2
// Rogue) at choose_cards' flat price, as before #6764's
// Config.PriceConvertPicks, seated as `heuristic-convertflat`.
const VariantConvertFlat = "convertflat"

// ConvertFlatContestant is an arena name only.
const ConvertFlatContestant = string(tiers.Heuristic) + "-" + VariantConvertFlat

// VariantCopyPickFlat prices a trigger's pick among the bot's own
// permanents for a token copy (Satya, Hazel of the Rootbloom) at the flat
// own-permanent price, as before #3615 judged22's
// Config.PriceTokenCopyPicks, seated as `heuristic-copypickflat`.
const VariantCopyPickFlat = "copypickflat"

// CopyPickFlatContestant is an arena name only.
const CopyPickFlatContestant = string(tiers.Heuristic) + "-" + VariantCopyPickFlat

// VariantWalkerKillNet is today's heuristic with damage that kills an
// opposing commander planeswalker priced at what the commander's return
// leaves, as before #7296 (Config.DamageKillsWalker false), seated as
// `heuristic-walkerkillnet`.
const VariantWalkerKillNet = "walkerkillnet"

// WalkerKillNetContestant is an arena name only.
const WalkerKillNetContestant = string(tiers.Heuristic) + "-" + VariantWalkerKillNet

// VariantSwitchPickFlat is today's heuristic with a power and toughness
// switch's targets at the flat prices, as before #7295
// (Config.PriceSwitchPicks false), seated as `heuristic-switchpickflat`.
const VariantSwitchPickFlat = "switchpickflat"

// SwitchPickFlatContestant is an arena name only.
const SwitchPickFlatContestant = string(tiers.Heuristic) + "-" + VariantSwitchPickFlat

// VariantImpulsePickRaw is today's heuristic with a "you may play it this
// turn" pick priced at the tutor price, whether or not the bot can play
// the card, as before #7294 (Config.ImpulsePickPlayable false), seated as
// `heuristic-impulsepickraw`.
const VariantImpulsePickRaw = "impulsepickraw"

// ImpulsePickRawContestant is an arena name only.
const ImpulsePickRawContestant = string(tiers.Heuristic) + "-" + VariantImpulsePickRaw

// VariantActivateNow takes a free instant-speed activation that gives
// nothing usable this turn in the bot's own main phase, as before #7217's
// Config.ActivationsWaitOffTurn, seated as `heuristic-activatenow`.
const VariantActivateNow = "activatenow"

// ActivateNowContestant is an arena name only.
const ActivateNowContestant = string(tiers.Heuristic) + "-" + VariantActivateNow

// VariantModeBulletsBlind prices a modal trigger's bullet that declares
// no purpose at nothing, as before #7306's Config.ModeBulletsReadText,
// seated as `heuristic-modebulletsblind`.
const VariantModeBulletsBlind = "modebulletsblind"

// ModeBulletsBlindContestant is an arena name only.
const ModeBulletsBlindContestant = string(tiers.Heuristic) + "-" + VariantModeBulletsBlind

// VariantTapKeepsAttacker charges a tapper's own {T} as the blocker for
// the attacker it taps, and lets a tap-only row pick the bot's own
// permanent, as before #7319's Config.TapStopsAttackers, seated as
// `heuristic-tapkeepsattacker`.
const VariantTapKeepsAttacker = "tapkeepsattacker"

// TapKeepsAttackerContestant is an arena name only.
const TapKeepsAttackerContestant = string(tiers.Heuristic) + "-" + VariantTapKeepsAttacker

// VariantDestroyAnotherFlat reads "destroy another target" as removal that
// reaches an indestructible permanent, as before #3615 judged23's
// Config.DestroyAnotherOnly, seated as `heuristic-destroyanotherflat`.
const VariantDestroyAnotherFlat = "destroyanotherflat"

// DestroyAnotherFlatContestant is an arena name only.
const DestroyAnotherFlatContestant = string(tiers.Heuristic) + "-" + VariantDestroyAnotherFlat

// VariantSacPickFlat prices a sacrifice the bot chooses among its own
// creatures without the death payoffs it keeps, as before #7241's
// Config.SacrificePickPayoffs, seated as `heuristic-sacpickflat`.
const VariantSacPickFlat = "sacpickflat"

// SacPickFlatContestant is an arena name only.
const SacPickFlatContestant = string(tiers.Heuristic) + "-" + VariantSacPickFlat

// VariantSacEngineFlat prices a keep pick as a give-up and a sacrifice of
// the bot's own engine by its body, as before #7401's
// Config.SacrificeKeepsEngines, seated as `heuristic-sacengineflat`.
const VariantSacEngineFlat = "sacengineflat"

// SacEngineFlatContestant is an arena name only.
const SacEngineFlatContestant = string(tiers.Heuristic) + "-" + VariantSacEngineFlat

// VariantLeftoverTreasures lets a move whose payment cracks a Treasure
// clear the leftover window's bar, as before #3615 judged24's
// Config.LeftoverKeepsTreasures, seated as `heuristic-leftovertreasures`.
const VariantLeftoverTreasures = "leftovertreasures"

// LeftoverTreasuresContestant is an arena name only.
const LeftoverTreasuresContestant = string(tiers.Heuristic) + "-" + VariantLeftoverTreasures

// VariantTargetLoops picks the same target of its own prompt however
// often it has this turn, as before data42's Config.StopTargetLoops,
// seated as `heuristic-targetloops`.
const VariantTargetLoops = "targetloops"

// TargetLoopsContestant is an arena name only.
const TargetLoopsContestant = string(tiers.Heuristic) + "-" + VariantTargetLoops

// VariantSpareRockCapped reads a mana rock as spare once the bot's other sources cover its hand's dearest card capped at RampWantCap, as before #3615 judged26's Config.SpareRockFullWant (#7265), seated as `heuristic-sparerockcapped`.
const VariantSpareRockCapped = "sparerockcapped"

// SpareRockCappedContestant is an arena name only.
const SpareRockCappedContestant = string(tiers.Heuristic) + "-" + VariantSpareRockCapped

// VariantReserveByAttackers counts only the creatures offered an attack toward the attack reserve, as before #3615 judged28's Config.ReserveCountsBlockers, seated as `heuristic-reservebyattackers`.
const VariantReserveByAttackers = "reservebyattackers"

// ReserveByAttackersContestant is an arena name only.
const ReserveByAttackersContestant = string(tiers.Heuristic) + "-" + VariantReserveByAttackers

// VariantReserveOverWalkerKill keeps the attack reserve's last creature home even when it certainly kills an opponent's planeswalker, as before #7284's Config.ReserveYieldsToWalkerKill, seated as `heuristic-reserveoverwalkerkill`.
const VariantReserveOverWalkerKill = "reserveoverwalkerkill"

// ReserveOverWalkerKillContestant is an arena name only.
const ReserveOverWalkerKillContestant = string(tiers.Heuristic) + "-" + VariantReserveOverWalkerKill

// VariantReStackGrants activates a combat grant with no picks again while the bot's own activation of it is still on the stack, as before data36's Config.GrantsOnStack (#7353), seated as `heuristic-restackgrants`.
const VariantReStackGrants = "restackgrants"

// ReStackGrantsContestant is an arena name only.
const ReStackGrantsContestant = string(tiers.Heuristic) + "-" + VariantReStackGrants

// VariantPaysFromTarget pays a move with the self-sacrificing mana creature it targets and charges nothing for a creature its payment cracks, as before #3615 judged26's Config.PaymentKeepsTarget (#7264), seated as `heuristic-paysfromtarget`.
const VariantPaysFromTarget = "paysfromtarget"

// PaysFromTargetContestant is an arena name only.
const PaysFromTargetContestant = string(tiers.Heuristic) + "-" + VariantPaysFromTarget

// VariantOwnRemovalFlat prices an undeclared destroy or exile row's pick
// of the bot's own permanent at the flat own-permanent price, as before
// #3615 judged27's Config.RemovalRowsHarmOwn, seated as
// `heuristic-ownremovalflat`.
const VariantOwnRemovalFlat = "ownremovalflat"

// OwnRemovalFlatContestant is an arena name only.
const OwnRemovalFlatContestant = string(tiers.Heuristic) + "-" + VariantOwnRemovalFlat

// VariantCastIgnoresWard casts at an opponent's permanent whatever its
// ward, as before #3615 judged27's Config.CastReadsWard, seated as
// `heuristic-castignoresward`.
const VariantCastIgnoresWard = "castignoresward"

// CastIgnoresWardContestant is an arena name only.
const CastIgnoresWardContestant = string(tiers.Heuristic) + "-" + VariantCastIgnoresWard

// VariantOwnFightFlat prices an activated fight row between two of the bot's own creatures at the flat own-permanent price, as before #7274's Config.FightRowsHarmOwn, seated as
// `heuristic-ownfightflat`.
const VariantOwnFightFlat = "ownfightflat"

// OwnFightFlatContestant is an arena name only.
const OwnFightFlatContestant = string(tiers.Heuristic) + "-" + VariantOwnFightFlat

// VariantEnrageUnread reads only an "is dealt damage" row as a fight's
// payoff and keeps the flat price for every fight under one, as before
// #3615 data41's Config.FightRowsReadEnrage, seated as
// `heuristic-enrageunread`.
const VariantEnrageUnread = "enrageunread"

// EnrageUnreadContestant is an arena name only.
const EnrageUnreadContestant = string(tiers.Heuristic) + "-" + VariantEnrageUnread

// VariantOwnFlickerFlat prices a flicker of the bot's own permanent at the flat own-permanent price, as before #7274's Config.OwnFlickersPriced, seated as
// `heuristic-ownflickerflat`.
const VariantOwnFlickerFlat = "ownflickerflat"

// OwnFlickerFlatContestant is an arena name only.
const OwnFlickerFlatContestant = string(tiers.Heuristic) + "-" + VariantOwnFlickerFlat

// VariantIdleKeywordGrant activates a self combat-keyword grant after the bot's own combat, as before #7274's Config.IdleKeywordGrants, seated as
// `heuristic-idlekeywordgrant`.
const VariantIdleKeywordGrant = "idlekeywordgrant"

// IdleKeywordGrantContestant is an arena name only.
const IdleKeywordGrantContestant = string(tiers.Heuristic) + "-" + VariantIdleKeywordGrant

// VariantKeywordChoiceFlat is today's heuristic not pricing a keyword of its choice, as before #7554 (Config.PriceKeywordChoices false), seated as
// `heuristic-keywordchoiceflat`.
const VariantKeywordChoiceFlat = "keywordchoiceflat"

// KeywordChoiceFlatContestant is an arena name only.
const KeywordChoiceFlatContestant = string(tiers.Heuristic) + "-" + VariantKeywordChoiceFlat

// VariantSpareRockDearest reads a mana rock as spare once the bot's other
// sources cover its hand's single dearest card, even with a mana rock in
// hand to cast, as before #7276's Config.SpareRockHandNeed, seated as
// `heuristic-sparerockdearest`.
const VariantSpareRockDearest = "sparerockdearest"

// SpareRockDearestContestant is an arena name only.
const SpareRockDearestContestant = string(tiers.Heuristic) + "-" + VariantSpareRockDearest

// VariantHandRockAnyCast holds a spare mana rock for any castable mana
// rock in hand, even one that makes less mana than the rock it holds, as
// before #7412's Config.HandRockMatchesMana, seated as
// `heuristic-handrockanycast`.
const VariantHandRockAnyCast = "handrockanycast"

// HandRockAnyCastContestant is an arena name only.
const HandRockAnyCastContestant = string(tiers.Heuristic) + "-" + VariantHandRockAnyCast

// VariantCrackAnswers cracks a one-shot answer (Seal of Cleansing) free
// in a leftover window, as before #6719's Config.OneShotAnswersWait,
// seated as `heuristic-crackanswers`.
const VariantCrackAnswers = "crackanswers"

// CrackAnswersContestant is an arena name only.
const CrackAnswersContestant = string(tiers.Heuristic) + "-" + VariantCrackAnswers

// VariantNoBlockerShields leaves a Fog that also makes blockers
// (Arachnogenesis) out of the shields, as before #6770's
// Config.ShieldsMakeBlockers, seated as `heuristic-noblockershields`.
const VariantNoBlockerShields = "noblockershields"

// NoBlockerShieldsContestant is an arena name only.
const NoBlockerShieldsContestant = string(tiers.Heuristic) + "-" + VariantNoBlockerShields

// VariantAttackBounceLethal holds an attackers-only sweep (Aetherize)
// against a lethal attack only, not for the board it returns, as before
// #6770's Config.AttackBounceSweepsBoard, seated as
// `heuristic-attackbouncelethal`.
const VariantAttackBounceLethal = "attackbouncelethal"

// AttackBounceLethalContestant is an arena name only.
const AttackBounceLethalContestant = string(tiers.Heuristic) + "-" + VariantAttackBounceLethal

// VariantCopyZeroBody prices a token copy of a creature whose toughness
// is all counters, Walking Ballista's 0/0, as a body, as before #7286's
// Config.CopyPickSeesToughness, seated as `heuristic-copyzerobody`.
const VariantCopyZeroBody = "copyzerobody"

// CopyZeroBodyContestant is an arena name only.
const CopyZeroBodyContestant = string(tiers.Heuristic) + "-" + VariantCopyZeroBody

// VariantLandlessCasts casts a spell that needs a land of a type the bot
// controls none of (March from Velis Vel), as before #7442's
// Config.CastNeedsLandTypes, seated as `heuristic-landlesscasts`.
const VariantLandlessCasts = "landlesscasts"

// LandlessCastsContestant is an arena name only.
const LandlessCastsContestant = string(tiers.Heuristic) + "-" + VariantLandlessCasts

// VariantTreasureKeptFromRamp keeps a leftover cast that cracks a
// Treasure out of the leftover window even when the cast is itself a
// mana rock or a land-ramp spell, as before #7360's
// Config.LeftoverTreasureBuysMana, seated as
// `heuristic-treasurekeptfromramp`.
const VariantTreasureKeptFromRamp = "treasurekeptfromramp"

// TreasureKeptFromRampContestant is an arena name only.
const TreasureKeptFromRampContestant = string(tiers.Heuristic) + "-" + VariantTreasureKeptFromRamp

// VariantRampSacsCreatures lets a leftover rock or ramp cast sacrifice an
// Eldrazi Scion or Spawn for its mana, as before #7443's
// Config.LeftoverRampSparesCreatures, seated as
// `heuristic-rampsacscreatures`.
const VariantRampSacsCreatures = "rampsacscreatures"

// RampSacsCreaturesContestant is an arena name only.
const RampSacsCreaturesContestant = string(tiers.Heuristic) + "-" + VariantRampSacsCreatures

// VariantNoTaxRelief prices the removal of an opponent's attack tax as
// any permanent's, as before #6767's Config.PriceAttackTaxRelief, seated
// as `heuristic-notaxrelief`.
const VariantNoTaxRelief = "notaxrelief"

// NoTaxReliefContestant is an arena name only.
const NoTaxReliefContestant = string(tiers.Heuristic) + "-" + VariantNoTaxRelief

// VariantNoSurplusRocks keeps a mana rock in hand at its board price in
// the bot's own discard, as before #6764's Config.SurplusRocks, seated
// as `heuristic-nosurplusrocks`.
const VariantNoSurplusRocks = "nosurplusrocks"

// NoSurplusRocksContestant is an arena name only.
const NoSurplusRocksContestant = string(tiers.Heuristic) + "-" + VariantNoSurplusRocks

// VariantNoIdleEquipment keeps an Equipment in hand at its full keep
// value in the bot's own discard whatever Equipment is already out, as
// before #6768's Config.IdleEquipmentKeep, seated as
// `heuristic-noidleequipment`.
const VariantNoIdleEquipment = "noidleequipment"

// NoIdleEquipmentContestant is an arena name only.
const NoIdleEquipmentContestant = string(tiers.Heuristic) + "-" + VariantNoIdleEquipment

// VariantNoEnteredCounters prices Oran-Rief's "each creature that entered
// this turn" counters at the flat activation price, as before #6715's
// Config.PriceEnteredCounters, seated as `heuristic-noenteredcounters`.
const VariantNoEnteredCounters = "noenteredcounters"

// NoEnteredCountersContestant is an arena name only.
const NoEnteredCountersContestant = string(tiers.Heuristic) + "-" + VariantNoEnteredCounters

// VariantNoAttackPunishers reads Aurelia, the Law Above as a body as before #6922
// (Config.AttackPunishers false), seated as `heuristic-noattackpunishers`.
const VariantNoAttackPunishers = "noattackpunishers"

// NoAttackPunishersContestant is an arena name only.
const NoAttackPunishersContestant = string(tiers.Heuristic) + "-" + VariantNoAttackPunishers

// VariantNoPunisherKill declares an all-in kill's attackers in the
// push's own order, past an opponent's Aurelia threshold, as before
// #6922's item 2 (Config.PunisherKill false), seated as
// `heuristic-nopunisherkill`.
const VariantNoPunisherKill = "nopunisherkill"

// NoPunisherKillContestant is an arena name only.
const NoPunisherKillContestant = string(tiers.Heuristic) + "-" + VariantNoPunisherKill

// VariantNoPickedRemoval leaves Council's Judgment at the cast floor,
// votes by board value and prices Kalonian Hydra at its size now, as
// before #6921 (Config.PricePickedRemoval and RemovalSeesAttackGrowth
// false), seated as `heuristic-nopickedremoval`.
const VariantNoPickedRemoval = "nopickedremoval"

// NoPickedRemovalContestant is an arena name only.
const NoPickedRemovalContestant = string(tiers.Heuristic) + "-" + VariantNoPickedRemoval

// VariantNoSacrificePayoffs leaves every answer to an optional "you may
// sacrifice X. When you do, <payoff>" prompt at 0, so "choose nothing"
// wins, as before #6984 (Config.PriceSacrificePayoffs false), seated as
// `heuristic-nosacrificepayoffs`.
const VariantNoSacrificePayoffs = "nosacrificepayoffs"

// NoSacrificePayoffsContestant is an arena name only.
const NoSacrificePayoffsContestant = string(tiers.Heuristic) + "-" + VariantNoSacrificePayoffs

// VariantSisterReturnFree leaves a sacrifice payoff that returns the
// row's own graveyard target (Spirit-Sister's Call) at 0, so "choose
// nothing" wins, as before data50's Config.SacrificeReturnsTarget,
// seated as `heuristic-sisterreturnfree`.
const VariantSisterReturnFree = "sisterreturnfree"

// SisterReturnFreeContestant is an arena name only.
const SisterReturnFreeContestant = string(tiers.Heuristic) + "-" + VariantSisterReturnFree

// VariantDiscardMissesGraveyard prices a discard the bot picks by mana
// value alone, blind to a flashback it can pay and to a spell whose own
// life loss would kill it, as before #7242 (Config.DiscardSeesGraveyard
// false), seated as `heuristic-discardmissesgraveyard`.
const VariantDiscardMissesGraveyard = "discardmissesgraveyard"

// DiscardMissesGraveyardContestant is an arena name only.
const DiscardMissesGraveyardContestant = string(tiers.Heuristic) + "-" + VariantDiscardMissesGraveyard

// VariantNoPressLeader chooses an attack's seat without pressing a
// runaway leader, as before #6985 (Config.PressRunawayLeader false),
// seated as `heuristic-nopressleader`.
const VariantNoPressLeader = "nopressleader"

// NoPressLeaderContestant is an arena name only.
const NoPressLeaderContestant = string(tiers.Heuristic) + "-" + VariantNoPressLeader

// VariantNoBlockDrains calls a combat survivable without the life the
// attackers' lifelink drains take, as before #6791's drain slice
// (Config.BlockLifeGainDrains false), seated as `heuristic-noblockdrains`.
const VariantNoBlockDrains = "noblockdrains"

// NoBlockDrainsContestant is an arena name only.
const NoBlockDrainsContestant = string(tiers.Heuristic) + "-" + VariantNoBlockDrains

// VariantNoBlockTargetDrains calls a combat survivable without the
// attackers' "target opponent loses that much life" rows (Vito, Sanguine
// Bond) even where the bot is the only opponent they can pick or the
// drain kills it (Config.BlockTargetDrains false), seated as
// `heuristic-noblocktargetdrains`.
const VariantNoBlockTargetDrains = "noblocktargetdrains"

// NoBlockTargetDrainsContestant is an arena name only.
const NoBlockTargetDrainsContestant = string(tiers.Heuristic) + "-" + VariantNoBlockTargetDrains

// VariantNoSpreadTriggers aims each of the bot's own triggers at the best pick even when a
// batch-mate already takes it, as before #7025 (Config.SpreadTriggerPicks false), seated as
// `heuristic-nospreadtriggers`.
const VariantNoSpreadTriggers = "nospreadtriggers"

// NoSpreadTriggersContestant is an arena name only.
const NoSpreadTriggersContestant = string(tiers.Heuristic) + "-" + VariantNoSpreadTriggers

// VariantNoLifelinkDrain prices a team lifelink grant after blocks as before #6919
// (Config.LifelinkTeamDrain false), seated as `heuristic-nolifelinkdrain`.
const VariantNoLifelinkDrain = "nolifelinkdrain"

// NoLifelinkDrainContestant is an arena name only.
const NoLifelinkDrainContestant = string(tiers.Heuristic) + "-" + VariantNoLifelinkDrain

// VariantNoDrawPunishers prices a draw under an opponent's Sheoldred by its cards alone as before #6920
// (Config.PriceDrawPunishers false), seated as `heuristic-nodrawpunishers`.
const VariantNoDrawPunishers = "nodrawpunishers"

// NoDrawPunishersContestant is an arena name only.
const NoDrawPunishersContestant = string(tiers.Heuristic) + "-" + VariantNoDrawPunishers

// VariantNoSacrificePunishers prices a sacrifice under an opponent's Bloodroot Apothecary by the
// permanent alone as before #7023 (Config.PriceSacrificePunishers false), seated as
// `heuristic-nosacpunishers`.
const VariantNoSacrificePunishers = "nosacpunishers"

// NoSacrificePunishersContestant is an arena name only.
const NoSacrificePunishersContestant = string(tiers.Heuristic) + "-" + VariantNoSacrificePunishers

// VariantNoShrinkPicks gives up the cheapest creature to Plague
// Belcher's -1/-1 counters, as before #6699 (Config.PriceShrinkPicks
// false), seated as `heuristic-noshrinkpicks`.
const VariantNoShrinkPicks = "noshrinkpicks"

// NoShrinkPicksContestant is an arena name only.
const NoShrinkPicksContestant = string(tiers.Heuristic) + "-" + VariantNoShrinkPicks

// VariantNoTapPicks prices a tap-only ability's pick of an opposing
// creature as removal, already tapped or not, as before #6968
// (Config.PriceTapPicks false), seated as `heuristic-notappicks`.
const VariantNoTapPicks = "notappicks"

// NoTapPicksContestant is an arena name only.
const NoTapPicksContestant = string(tiers.Heuristic) + "-" + VariantNoTapPicks

// VariantLandAuraShare prices a buff Aura on the bot's own land at
// ShareAuraBenefit's quarter of the host, as before #7137
// (Config.WholeLandAuraBenefit false), seated as
// `heuristic-landaurashare`.
const VariantLandAuraShare = "landaurashare"

// LandAuraShareContestant is an arena name only.
const LandAuraShareContestant = string(tiers.Heuristic) + "-" + VariantLandAuraShare

// VariantHoldThroughCleanup holds an instant through the bot's own end
// step even when the cleanup then discards it, as before #6969
// (Config.ReleaseBeforeCleanup false), seated as
// `heuristic-holdthroughcleanup`.
const VariantHoldThroughCleanup = "holdthroughcleanup"

// HoldThroughCleanupContestant is an arena name only.
const HoldThroughCleanupContestant = string(tiers.Heuristic) + "-" + VariantHoldThroughCleanup

// VariantNoKillMargin prices the spare attackers of a swing that already
// kills one seat on their own, as before #6970
// (Config.MarginAtAnswerableKill false), seated as
// `heuristic-nokillmargin`.
const VariantNoKillMargin = "nokillmargin"

// NoKillMarginContestant is an arena name only.
const NoKillMarginContestant = string(tiers.Heuristic) + "-" + VariantNoKillMargin

// VariantNoBeneficialRows prices an activation's Beneficial pick and
// Liliana's "+X/+X or -X/-X" as before #6715
// (Config.PriceBeneficialRows false), seated as
// `heuristic-nobeneficialrows`.
const VariantNoBeneficialRows = "nobeneficialrows"

// NoBeneficialRowsContestant is an arena name only.
const NoBeneficialRowsContestant = string(tiers.Heuristic) + "-" + VariantNoBeneficialRows

// VariantNoRummageDraws scores a discard prompt that pays for draws by
// the cards kept alone, as before #7074 (Config.PriceRummageDraws
// false), seated as `heuristic-norummagedraws`.
const VariantNoRummageDraws = "norummagedraws"

// NoRummageDrawsContestant is an arena name only.
const NoRummageDrawsContestant = string(tiers.Heuristic) + "-" + VariantNoRummageDraws

// VariantNoPassingControl prices Alexios held by the bot as its own
// permanent, as before #6924 (Config.PricePassingControl false), seated
// as `heuristic-nopassingcontrol`.
const VariantNoPassingControl = "nopassingcontrol"

// NoPassingControlContestant is an arena name only.
const NoPassingControlContestant = string(tiers.Heuristic) + "-" + VariantNoPassingControl

// VariantHoldSpendsColours walks a held card's line assuming the worst
// tap and passes the last main phase with a rock the cleanup discards,
// as before #7061 (Config.HoldKeepsColours false), seated as
// `heuristic-holdspendscolours`.
const VariantHoldSpendsColours = "holdspendscolours"

// HoldSpendsColoursContestant is an arena name only.
const HoldSpendsColoursContestant = string(tiers.Heuristic) + "-" + VariantHoldSpendsColours

// VariantRockWaitsForHold is today's heuristic casting a late mana rock
// before a hold's pass only when the cleanup would discard it, as
// before Config.RockBeforeAnyHold (#7061), seated as
// `heuristic-rockwaitsforhold`.
const VariantRockWaitsForHold = "rockwaitsforhold"

// RockWaitsForHoldContestant is an arena name only.
const RockWaitsForHoldContestant = string(tiers.Heuristic) + "-" + VariantRockWaitsForHold

// VariantRockHoldCount is today's heuristic casting a late rock before
// a hold's pass when the mana count alone says the hold survives, as
// before Config.RockKeepsHoldColours (data25), seated as
// `heuristic-rockholdcount`.
const VariantRockHoldCount = "rockholdcount"

// RockHoldCountContestant is an arena name only.
const RockHoldCountContestant = string(tiers.Heuristic) + "-" + VariantRockHoldCount

// VariantNoSweepPassing charges a sweep's loss of Alexios held by the
// bot to the bot, as before #6924's sweep half
// (Config.SweepPassingControl false), seated as
// `heuristic-nosweeppassing`.
const VariantNoSweepPassing = "nosweeppassing"

// NoSweepPassingContestant is an arena name only.
const NoSweepPassingContestant = string(tiers.Heuristic) + "-" + VariantNoSweepPassing

// VariantNoPassingKeep keeps an answer to Alexios held by the bot by its
// mana value, as before #6924's keep half
// (Config.KeepAnswerForPassing false), seated as
// `heuristic-nopassingkeep`.
const VariantNoPassingKeep = "nopassingkeep"

// NoPassingKeepContestant is an arena name only.
const NoPassingKeepContestant = string(tiers.Heuristic) + "-" + VariantNoPassingKeep

// VariantNoAdapt prices an adapt row at the flat activation price, as
// before #6665's adapt half (Config.PriceAdapt false), seated as
// `heuristic-noadapt`.
const VariantNoAdapt = "noadapt"

// NoAdaptContestant is an arena name only.
const NoAdaptContestant = string(tiers.Heuristic) + "-" + VariantNoAdapt

// VariantNoNextLife prices a row that lets the next spell be paid in life
// at the flat activation price, as before #6665's Marshland Bloodcaster
// half (Config.PriceNextSpellLife false), seated as
// `heuristic-nonextlife`.
const VariantNoNextLife = "nonextlife"

// NoNextLifeContestant is an arena name only.
const NoNextLifeContestant = string(tiers.Heuristic) + "-" + VariantNoNextLife

// VariantNoFieldTutors prices a card searched out onto the battlefield as
// one searched out to hand, as before #6665's Kuldotha Forgemaster half
// (Config.PriceBattlefieldTutors false), seated as
// `heuristic-nofieldtutors`.
const VariantNoFieldTutors = "nofieldtutors"

// NoFieldTutorsContestant is an arena name only.
const NoFieldTutorsContestant = string(tiers.Heuristic) + "-" + VariantNoFieldTutors

// VariantNoStackRemoval reads only declared damage and exiles on the
// stack as removal on removal (Config.PriceStackRemoval false), seated
// as `heuristic-nostackremoval` (#3615).
const VariantNoStackRemoval = "nostackremoval"

// NoStackRemovalContestant is an arena name only.
const NoStackRemovalContestant = string(tiers.Heuristic) + "-" + VariantNoStackRemoval

// VariantTutorWeight1 prices a tutored card at one card drawn
// (Config.TutorWeight 1.00, its value before #3615's pass 5), seated as
// `heuristic-tutorweight1`.
const VariantTutorWeight1 = "tutorweight1"

// TutorWeight1Contestant is an arena name only.
const TutorWeight1Contestant = string(tiers.Heuristic) + "-" + VariantTutorWeight1

// VariantNoDiscardSources disables only #3615's price of a land in a discard by the mana sources rather than the untapped mana (Config.DiscardBySources
// false), seated as `heuristic-nodiscardsources`.
const VariantNoDiscardSources = "nodiscardsources"

// NoDiscardSourcesContestant is an arena name only.
const NoDiscardSourcesContestant = string(tiers.Heuristic) + "-" + VariantNoDiscardSources

// VariantNoTaxBeforeMain disables only #3615's weighing of an opponent's mana tax in its own upkeep or draw step against the turn's casts (Config.PriceTaxBeforeMain
// false), seated as `heuristic-notaxbeforemain`.
const VariantNoTaxBeforeMain = "notaxbeforemain"

// NoTaxBeforeMainContestant is an arena name only.
const NoTaxBeforeMainContestant = string(tiers.Heuristic) + "-" + VariantNoTaxBeforeMain

// VariantTaxFlat is today's heuristic weighing an opponent's tax in its
// own draw step against every card its mana casts, at the card's price,
// without its main phase's trigger mana, as before #7501
// (Config.TaxReadsMainPhase false), seated as `heuristic-taxflat`.
const VariantTaxFlat = "taxflat"

// TaxFlatContestant is an arena name only.
const TaxFlatContestant = string(tiers.Heuristic) + "-" + VariantTaxFlat

// VariantNoLifeLethal prices an opposing commander whose combat power
// reaches the bot's life total at #2679's cap, as before #6771
// (Config.LethalHitByLife false), seated as `heuristic-nolifelethal`.
const VariantNoLifeLethal = "nolifelethal"

// NoLifeLethalContestant is an arena name only.
const NoLifeLethalContestant = string(tiers.Heuristic) + "-" + VariantNoLifeLethal

// VariantNoSwingLethal prices an opposing commander that makes its
// seat's next swing lethal on the bot at #2679's cap, as before #6660's
// slice (Config.CommanderSwingLethal false), seated as
// `heuristic-noswinglethal`.
const VariantNoSwingLethal = "noswinglethal"

// NoSwingLethalContestant is an arena name only.
const NoSwingLethalContestant = string(tiers.Heuristic) + "-" + VariantNoSwingLethal

// VariantNoTeamGrowth reads an opposing commander's next hit at its
// current power, without the team growth its controller's activated rows
// can pay for (Config.CommanderReadsTeamGrowth false, #7546),
// seated as `heuristic-noteamgrowth`.
const VariantNoTeamGrowth = "noteamgrowth"

// NoTeamGrowthContestant is an arena name only.
const NoTeamGrowthContestant = string(tiers.Heuristic) + "-" + VariantNoTeamGrowth

// VariantNoCardTax pays an opponent's draw tax whatever it costs and
// reads no life from a pay_unless question, as before #6713
// (Config.TaxManaPerCard 0, ReadPromptLife false), seated as
// `heuristic-nocardtax`.
const VariantNoCardTax = "nocardtax"

// NoCardTaxContestant is an arena name only.
const NoCardTaxContestant = string(tiers.Heuristic) + "-" + VariantNoCardTax

// VariantNoChoicePicks disables all of #3615's pending-choice prices
// at once: PriceUntapPicks, PricePiles, PriceSurveil, PriceSacrificeLoss
// and ScryBySources, seated as `heuristic-nochoicepicks`.
const VariantNoChoicePicks = "nochoicepicks"

// NoChoicePicksContestant is an arena name only.
const NoChoicePicksContestant = string(tiers.Heuristic) + "-" + VariantNoChoicePicks

// VariantNoScrySources disables only #3615's price of a scried card by the mana sources the bot will have when it draws it (Config.ScryBySources
// false), seated as `heuristic-noscrysources`.
const VariantNoScrySources = "noscrysources"

// NoScrySourcesContestant is an arena name only.
const NoScrySourcesContestant = string(tiers.Heuristic) + "-" + VariantNoScrySources

// VariantDrawFitFlat is today's heuristic pricing its next draw without
// the lands in its hand or what it can reach, as before #7331
// (Config.DrawFitsMana false), seated as `heuristic-drawfitflat`.
const VariantDrawFitFlat = "drawfitflat"

// DrawFitFlatContestant is an arena name only.
const DrawFitFlatContestant = string(tiers.Heuristic) + "-" + VariantDrawFitFlat

// VariantRockVetoed is today's heuristic letting a move that waits for
// the end step veto an idle late rock, as before #6754
// (Config.IdleRockPastWaits false), seated as `heuristic-rockvetoed`.
const VariantRockVetoed = "rockvetoed"

// RockVetoedContestant is an arena name only.
const RockVetoedContestant = string(tiers.Heuristic) + "-" + VariantRockVetoed

// VariantNoSelection is today's heuristic casting an instant that
// selects cards (Dig Through Time, an instant tutor) whenever it clears
// the bar and pricing Fact or Fiction's kept pile at (n−1)/2 cards, as
// before #6593's round 13 (Config.HoldSelectionForEndStep and
// Config.PricePileHalf false), seated as `heuristic-noselection`.
const VariantNoSelection = "noselection"

// NoSelectionContestant is an arena name only.
const NoSelectionContestant = string(tiers.Heuristic) + "-" + VariantNoSelection

// VariantNoSacrificeLoss disables only #3615's price of a sacrificed permanent by what losing it for good costs (Config.PriceSacrificeLoss
// false), seated as `heuristic-nosacrificeloss`.
const VariantNoSacrificeLoss = "nosacrificeloss"

// NoSacrificeLossContestant is an arena name only.
const NoSacrificeLossContestant = string(tiers.Heuristic) + "-" + VariantNoSacrificeLoss

// VariantNoDoomedLife keeps a sacrifice outlet that costs life off the
// dying-anyway bar, as before the mixed-table study (Config.
// DoomedLifeOutlets false), seated as `heuristic-nodoomedlife`.
const VariantNoDoomedLife = "nodoomedlife"

// NoDoomedLifeContestant is an arena name only.
const NoDoomedLifeContestant = string(tiers.Heuristic) + "-" + VariantNoDoomedLife

// VariantNoSurveil disables only #3615's price of a surveil as a scry into the graveyard (Config.PriceSurveil
// false), seated as `heuristic-nosurveil`.
const VariantNoSurveil = "nosurveil"

// NoSurveilContestant is an arena name only.
const NoSurveilContestant = string(tiers.Heuristic) + "-" + VariantNoSurveil

// VariantNoPiles disables only #3615's price of a pile split and the pick of a pile by what each pile is worth (Config.PricePiles
// false), seated as `heuristic-nopiles`.
const VariantNoPiles = "nopiles"

// NoPilesContestant is an arena name only.
const NoPilesContestant = string(tiers.Heuristic) + "-" + VariantNoPiles

// VariantNoUntapPicks disables only #3615's price of a free untap pick by the lands it untaps (Config.PriceUntapPicks
// false), seated as `heuristic-nountappicks`.
const VariantNoUntapPicks = "nountappicks"

// NoUntapPicksContestant is an arena name only.
const NoUntapPicksContestant = string(tiers.Heuristic) + "-" + VariantNoUntapPicks

// VariantNoThreatDamage prices an ordinary attack's damage at the flat
// DamageToOpponent whoever it hits, as before #3615
// (Config.ThreatWeightedAttacks false), seated as
// `heuristic-nothreatdamage`.
const VariantNoThreatDamage = "nothreatdamage"

// NoThreatDamageContestant is an arena name only.
const NoThreatDamageContestant = string(tiers.Heuristic) + "-" + VariantNoThreatDamage

// VariantNoCommanderFirst prices the commander's first cast like a
// recast, as before #3615 (Config.CommanderFirstCastBonus 0), seated as
// `heuristic-nocommanderfirst`.
const VariantNoCommanderFirst = "nocommanderfirst"

// NoCommanderFirstContestant is an arena name only.
const NoCommanderFirstContestant = string(tiers.Heuristic) + "-" + VariantNoCommanderFirst

// VariantNoCommanderRows reads the bot's own commander without the
// ability rows and purpose the command zone carries, as before #6659
// (Config.PriceCommandZoneRows false), seated as
// `heuristic-nocommanderrows`.
const VariantNoCommanderRows = "nocommanderrows"

// NoCommanderRowsContestant is an arena name only.
const NoCommanderRowsContestant = string(tiers.Heuristic) + "-" + VariantNoCommanderRows

// VariantNoGodDevotion prices a God's cast as its printed creature body
// whatever its devotion, as before #6659's God slice
// (Config.PriceGodDevotion false), seated as `heuristic-nogoddevotion`.
const VariantNoGodDevotion = "nogoddevotion"

// NoGodDevotionContestant is an arena name only.
const NoGodDevotionContestant = string(tiers.Heuristic) + "-" + VariantNoGodDevotion

// VariantNoStrikeOrder reads an attack's blockers as striking at once,
// as before #3615 (Config.AttackStrikeOrder false), seated as
// `heuristic-nostrikeorder`.
const VariantNoStrikeOrder = "nostrikeorder"

// NoStrikeOrderContestant is an arena name only.
const NoStrikeOrderContestant = string(tiers.Heuristic) + "-" + VariantNoStrikeOrder

// VariantNoGiftPrice disables only #3615's price of a promised gift by
// what it gives its recipient (Config.PriceGifts false), seated as
// `heuristic-nogiftprice`.
const VariantNoGiftPrice = "nogiftprice"

// NoGiftPriceContestant is an arena name only.
const NoGiftPriceContestant = string(tiers.Heuristic) + "-" + VariantNoGiftPrice

// VariantRaceFreeKills is today's heuristic with the race's refusal of a swing that hands the defender a free kill off (Config.RaceRefusesFreeKills false) (#6569), seated as `heuristic-racefreekills`.
const VariantRaceFreeKills = "racefreekills"

// RaceFreeKillsContestant is an arena name only.
const RaceFreeKillsContestant = string(tiers.Heuristic) + "-" + VariantRaceFreeKills

// VariantRaceSpendsFree is today's heuristic with the race's preference
// for the swing that gives away the fewest free kills off
// (Config.RaceSparesFreeKills false) (#6597), seated as
// `heuristic-racespendsfree`.
const VariantRaceSpendsFree = "racespendsfree"

// RaceSpendsFreeContestant is an arena name only.
const RaceSpendsFreeContestant = string(tiers.Heuristic) + "-" + VariantRaceSpendsFree

// VariantRaceHoldsReserve is today's heuristic keeping every creature
// outside a committed race's swing home even when no crack-back could
// kill it with nothing home (#7413, Config.RaceSpendsSpareReserve
// false), seated as `heuristic-raceholdsreserve`.
const VariantRaceHoldsReserve = "raceholdsreserve"

// RaceHoldsReserveContestant is an arena name only.
const RaceHoldsReserveContestant = string(tiers.Heuristic) + "-" + VariantRaceHoldsReserve

// VariantRaceGangBlind is today's heuristic racing against a defender that
// spends its surviving blockers before it looks for a gang that kills the
// best attacker (#7545, Config.RaceFindsGangKill false), seated as
// `heuristic-racegangblind`.
const VariantRaceGangBlind = "racegangblind"

// RaceGangBlindContestant is an arena name only.
const RaceGangBlindContestant = string(tiers.Heuristic) + "-" + VariantRaceGangBlind

// VariantRaceNoTrades is today's heuristic racing against a defender that
// never trades a cheaper blocker for an attacker (#7544,
// Config.RaceDefenderTrades false), seated as `heuristic-racenotrades`.
const VariantRaceNoTrades = "racenotrades"

// RaceNoTradesContestant is an arena name only.
const RaceNoTradesContestant = string(tiers.Heuristic) + "-" + VariantRaceNoTrades

// VariantAttritionFreeCommander is today's heuristic counting its
// commander's death in an attrition exchange as free when it can be cast
// again (#7544, Config.AttritionPricesCommander false), seated as
// `heuristic-attritionfreecommander`.
const VariantAttritionFreeCommander = "attritionfreecommander"

// AttritionFreeCommanderContestant is an arena name only.
const AttritionFreeCommanderContestant = string(tiers.Heuristic) + "-" + VariantAttritionFreeCommander

// VariantPumpsEarly is today's heuristic pricing a team pump before
// blocks as #4320 did (Config.HoldTeamPumps false) (#6598), seated as
// `heuristic-pumpsearly`.
const VariantPumpsEarly = "pumpsearly"

// PumpsEarlyContestant is an arena name only.
const PumpsEarlyContestant = string(tiers.Heuristic) + "-" + VariantPumpsEarly

// VariantBlockBodies is today's heuristic pricing a block by its creatures' bodies alone, as before #6611 (Config.BlockTradesByCard false), seated as `heuristic-blockbodies`.
const VariantBlockBodies = "blockbodies"

// BlockBodiesContestant is an arena name only.
const BlockBodiesContestant = string(tiers.Heuristic) + "-" + VariantBlockBodies

// VariantAttackBlocked is today's heuristic choosing an attacker's seat
// without preferring one that cannot block it, as before #6609
// (Config.AttackOpenSeats false), seated as `heuristic-attackblocked`.
const VariantAttackBlocked = "attackblocked"

// AttackBlockedContestant is an arena name only.
const AttackBlockedContestant = string(tiers.Heuristic) + "-" + VariantAttackBlocked

// VariantAttackLocked is today's heuristic attacking a seat whose life
// total is locked or that has protection from everything (Teferi's
// Protection), as before #6762 (Config.ReadLockedLife false), seated as
// `heuristic-attacklocked`.
const VariantAttackLocked = "attacklocked"

// AttackLockedContestant is an arena name only.
const AttackLockedContestant = string(tiers.Heuristic) + "-" + VariantAttackLocked

// VariantNoBlockersAtHome is today's heuristic pricing an attacker without what it is worth on defence until its next untap, as before #6608 (Config.AttackKeepsBlockers false), seated as `heuristic-noblockersathome`.
const VariantNoBlockersAtHome = "noblockersathome"

// NoBlockersAtHomeContestant is an arena name only.
const NoBlockersAtHomeContestant = string(tiers.Heuristic) + "-" + VariantNoBlockersAtHome

// VariantLookahead is today's heuristic with the one-turn lookahead on
// (Config.Lookahead, #6642), seated as `heuristic-lookahead`.
const VariantLookahead = "lookahead"

// LookaheadContestant is an arena name only.
const LookaheadContestant = string(tiers.Heuristic) + "-" + VariantLookahead

// VariantNoPlayerChoices disables only #3615's answer to a "choose a
// player / an opponent" by what it does to the seat chosen
// (Config.PricePlayerChoices false), seated as
// `heuristic-noplayerchoices`.
const VariantNoPlayerChoices = "noplayerchoices"

// NoPlayerChoicesContestant is an arena name only.
const NoPlayerChoicesContestant = string(tiers.Heuristic) + "-" + VariantNoPlayerChoices

// VariantNoDrawCount is today's heuristic pricing a draw of X, of a
// count or of Fact or Fiction's piles by its mana value, and every drawn
// card at a full card whatever the hand size (Config.PriceCountedDraws
// and Config.PriceDrawRoom false) (#6593), seated as
// `heuristic-nodrawcount`.
const VariantNoDrawCount = "nodrawcount"

// NoDrawCountContestant is an arena name only.
const NoDrawCountContestant = string(tiers.Heuristic) + "-" + VariantNoDrawCount

// VariantFreeDraws is today's heuristic pricing a draw each player gets at
// the flat activation price, as before #6714 (Config.PriceSymmetricDraws
// false), seated as `heuristic-freedraws`.
const VariantFreeDraws = "freedraws"

// FreeDrawsContestant is an arena name only.
const FreeDrawsContestant = string(tiers.Heuristic) + "-" + VariantFreeDraws

// VariantNoEngines is today's heuristic pricing a planeswalker's cast
// with no loyalty and a sacrifice-outlet Altar as a mana source
// (Config.PricePlaneswalkerLoyalty and Config.PriceSacOutlets false)
// (#6595), seated as `heuristic-noengines`.
const VariantNoEngines = "noengines"

// NoEnginesContestant is an arena name only.
const NoEnginesContestant = string(tiers.Heuristic) + "-" + VariantNoEngines

// VariantNoYield is today's heuristic pricing an engine permanent's cast
// without what its declared rows and counter statics yield over the next
// turns (Config.PriceEngineYield false) (#6595), seated as
// `heuristic-noyield`.
const VariantNoYield = "noyield"

// NoYieldContestant is an arena name only.
const NoYieldContestant = string(tiers.Heuristic) + "-" + VariantNoYield

// VariantNoFinishers disables only #6594's price of a team pump on a
// cast (Overrun, Craterhoof Behemoth) by the attack and the kill it makes
// (Config.PriceFinishers false), seated as `heuristic-nofinishers`.
const VariantNoFinishers = "nofinishers"

// NoFinishersContestant is an arena name only.
const NoFinishersContestant = string(tiers.Heuristic) + "-" + VariantNoFinishers

// VariantNoDevotionDrains is today's heuristic blind to a permanent's
// enters drain by devotion (Gray Merchant), as before #6724
// (Config.DevotionDrains false), seated as `heuristic-nodevotiondrains`.
const VariantNoDevotionDrains = "nodevotiondrains"

// NoDevotionDrainsContestant is an arena name only.
const NoDevotionDrainsContestant = string(tiers.Heuristic) + "-" + VariantNoDevotionDrains

// VariantNoAmplifiers is today's heuristic blind to a damage
// amplifier's declared bonus (Torbran), as before #6638
// (Config.DamageAmplifiers false), seated as `heuristic-noamplifiers`.
const VariantNoAmplifiers = "noamplifiers"

// NoAmplifiersContestant is an arena name only.
const NoAmplifiersContestant = string(tiers.Heuristic) + "-" + VariantNoAmplifiers

// VariantNoCantBlock is today's heuristic blind to a spell that leaves
// the opponents no blockers (Taunt from the Rampart) in its kill search,
// as before #6610's slice (Config.CantBlockSpells false), seated as
// `heuristic-nocantblock`.
const VariantNoCantBlock = "nocantblock"

// NoCantBlockContestant is an arena name only.
const NoCantBlockContestant = string(tiers.Heuristic) + "-" + VariantNoCantBlock

// VariantNoBlockerRemoval is today's heuristic whose kill search does
// not count removing an opposing blocker (Config.KillRemovesBlockers
// false, #6699), seated as `heuristic-noblockerremoval`.
const VariantNoBlockerRemoval = "noblockerremoval"

// NoBlockerRemovalContestant is an arena name only.
const NoBlockerRemovalContestant = string(tiers.Heuristic) + "-" + VariantNoBlockerRemoval

// VariantNoFaceDownBlocker is today's heuristic whose kill search counts
// a blocker gone when its removal hands its controller a face-down 2/2
// (Config.KillCountsFaceDown false, #6724), seated as
// `heuristic-nofacedownblocker`.
const VariantNoFaceDownBlocker = "nofacedownblocker"

// NoFaceDownBlockerContestant is an arena name only.
const NoFaceDownBlockerContestant = string(tiers.Heuristic) + "-" + VariantNoFaceDownBlocker

// VariantSweepFirst is today's heuristic casting a sweep in its first
// main phase though its swing already kills a seat, as before #6724's
// slice (Config.SweepAfterKill false), seated as `heuristic-sweepfirst`.
const VariantSweepFirst = "sweepfirst"

// SweepFirstContestant is an arena name only.
const SweepFirstContestant = string(tiers.Heuristic) + "-" + VariantSweepFirst

// VariantNoKillOrder is today's heuristic without #6724's turn order
// around a kill: it casts a spell that adds nothing to the kill in its
// first main phase though its swing already kills a seat
// (Config.DevelopAfterKill false), and makes a kill line's cast before
// the turn's land drop (Config.LandBeforeKill false). Seated as
// `heuristic-nokillorder`.
const VariantNoKillOrder = "nokillorder"

// NoKillOrderContestant is an arena name only.
const NoKillOrderContestant = string(tiers.Heuristic) + "-" + VariantNoKillOrder

// VariantNoDeadAnyway is today's heuristic without #6724's and #6791's
// desperation swing (Config.DeadAnywayAttacks false): with one opponent
// left and the crack-back lethal whatever it keeps home, it prices each
// attacker as if it lived to use what it keeps. Seated as
// `heuristic-nodeadanyway`.
const VariantNoDeadAnyway = "nodeadanyway"

// NoDeadAnywayContestant is an arena name only.
const NoDeadAnywayContestant = string(tiers.Heuristic) + "-" + VariantNoDeadAnyway

// VariantNoMenaceBlocks is today's heuristic counting one blocker as
// stopping a menace attacker, as before #6610's slice
// (Config.MenaceBlocks false), seated as `heuristic-nomenaceblocks`.
const VariantNoMenaceBlocks = "nomenaceblocks"

// NoMenaceBlocksContestant is an arena name only.
const NoMenaceBlocksContestant = string(tiers.Heuristic) + "-" + VariantNoMenaceBlocks

// VariantNoPayoffMana is today's heuristic charging a sacrifice payoff's
// fodder nothing for the mana its tap makes past the first, as before
// #6724's slice (Config.PayoffManaEngines false), seated as
// `heuristic-nopayoffmana`.
const VariantNoPayoffMana = "nopayoffmana"

// NoPayoffManaContestant is an arena name only.
const NoPayoffManaContestant = string(tiers.Heuristic) + "-" + VariantNoPayoffMana

// VariantNoOwnAttackPumps is today's heuristic blind to its own attack
// triggers' team pumps (Goreclaw) in its swing, as before #6724's slice
// (Config.OwnAttackPumps false), seated as `heuristic-noownattackpumps`.
const VariantNoOwnAttackPumps = "noownattackpumps"

// NoOwnAttackPumpsContestant is an arena name only.
const NoOwnAttackPumpsContestant = string(tiers.Heuristic) + "-" + VariantNoOwnAttackPumps

// VariantNoAttackPings is today's heuristic blind to the damage its
// "whenever a creature you control attacks" rows deal (Hellrider) in its
// swing, as before #6724's slice (Config.AttackPings false), seated as
// `heuristic-noattackpings`.
const VariantNoAttackPings = "noattackpings"

// NoAttackPingsContestant is an arena name only.
const NoAttackPingsContestant = string(tiers.Heuristic) + "-" + VariantNoAttackPings

// VariantNoSelfAttackDamage is today's heuristic blind to the damage an
// attacker's own "whenever this creature attacks" row deals each opponent
// (Tectonic Giant) in its swing, as before #6610's slice
// (Config.SelfAttackDamage false), seated as `heuristic-noselfattackdamage`.
const VariantNoSelfAttackDamage = "noselfattackdamage"

// NoSelfAttackDamageContestant is an arena name only.
const NoSelfAttackDamageContestant = string(tiers.Heuristic) + "-" + VariantNoSelfAttackDamage

// VariantNoCounterAnthems is today's heuristic blind to the anthem its
// own attack switches on by a source's counters (Beastmaster Ascension)
// in its swing, as before (Config.CounterAnthems false), seated as
// `heuristic-nocounteranthems` (#6724).
const VariantNoCounterAnthems = "nocounteranthems"

// NoCounterAnthemsContestant is an arena name only.
const NoCounterAnthemsContestant = string(tiers.Heuristic) + "-" + VariantNoCounterAnthems

// VariantNoFirstStrikeCounters is today's heuristic blind to the
// counters a first striker's hit puts on the rest of its swing
// (Config.FirstStrikeHitCounters false, #6724), seated as
// `heuristic-nofirststrikecounters`.
const VariantNoFirstStrikeCounters = "nofirststrikecounters"

// NoFirstStrikeCountersContestant is an arena name only.
const NoFirstStrikeCountersContestant = string(tiers.Heuristic) + "-" + VariantNoFirstStrikeCounters

// VariantFullAuraHost is today's heuristic pricing a buff Aura on its own
// creature at the host's whole worth, as before #6612
// (Config.ShareAuraBenefit false), seated as `heuristic-fullaurahost`.
const VariantFullAuraHost = "fullaurahost"

// FullAuraHostContestant is an arena name only.
const FullAuraHostContestant = string(tiers.Heuristic) + "-" + VariantFullAuraHost

// VariantOwedElsewhere sends an attacker a requirement forces into
// combat at the seat its ordinary price prefers even while the bot's
// declared swing kills another seat, as before #7176
// (Config.OwedJoinsKill false), seated as `heuristic-owedelsewhere`.
const VariantOwedElsewhere = "owedelsewhere"

// OwedElsewhereContestant is an arena name only.
const OwedElsewhereContestant = string(tiers.Heuristic) + "-" + VariantOwedElsewhere

// VariantDiscardsHeld prices a spell's additional-cost discard of a
// removal card held for an opponent's turn at its flat card value, as
// before #7177 (Config.DiscardKeepsHeldPick false), seated as
// `heuristic-discardsheld`.
const VariantDiscardsHeld = "discardsheld"

// DiscardsHeldContestant is an arena name only.
const DiscardsHeldContestant = string(tiers.Heuristic) + "-" + VariantDiscardsHeld

// VariantSelfTargetSac prices a sacrifice-this activation aimed at its
// own source like any other pick, as before #7182
// (Config.VoidSelfTargetSacrifice false), seated as
// `heuristic-selftargetsac`.
const VariantSelfTargetSac = "selftargetsac"

// SelfTargetSacContestant is an arena name only.
const SelfTargetSacContestant = string(tiers.Heuristic) + "-" + VariantSelfTargetSac

// VariantPushBiggest is today's heuristic crediting an attacker in the
// all-in push with all the damage it adds, so its biggest attacker goes
// at the seat that needs the least, as before #6773
// (Config.PushLeastPower false), seated as `heuristic-pushbiggest`.
const VariantPushBiggest = "pushbiggest"

// PushBiggestContestant is an arena name only.
const PushBiggestContestant = string(tiers.Heuristic) + "-" + VariantPushBiggest

// VariantNoLethalSearch disables only #6610's search for a kill this
// turn that takes several cards and combat, and its game-winning swing
// (Config.SearchLethal false), seated as `heuristic-nolethalsearch`.
const VariantNoLethalSearch = "nolethalsearch"

// NoLethalSearchContestant is an arena name only.
const NoLethalSearchContestant = string(tiers.Heuristic) + "-" + VariantNoLethalSearch

// VariantNoPings is today's heuristic without #6610's pings toward a
// kill: no ping finish, no pings in the kill search and no pinging
// outlet in a drain line (Config.PingKills false), seated as
// `heuristic-nopings`.
const VariantNoPings = "nopings"

// NoPingsContestant is an arena name only.
const NoPingsContestant = string(tiers.Heuristic) + "-" + VariantNoPings

// VariantNoLifelinkBlocks is today's heuristic with #6727's count of a
// defender's lifelink blockers in the kill checks off
// (Config.LifelinkBlocks false), seated as `heuristic-nolifelinkblocks`.
const VariantNoLifelinkBlocks = "nolifelinkblocks"

// NoLifelinkBlocksContestant is an arena name only.
const NoLifelinkBlocksContestant = string(tiers.Heuristic) + "-" + VariantNoLifelinkBlocks

// VariantNoAttackTokens is today's heuristic leaving a "whenever you
// attack" row's tokens out of the all-in kill check, as before #6723
// (Config.AttackTokensInKill false), seated as `heuristic-noattacktokens`.
const VariantNoAttackTokens = "noattacktokens"

// NoAttackTokensContestant is an arena name only.
const NoAttackTokensContestant = string(tiers.Heuristic) + "-" + VariantNoAttackTokens

// VariantNoKillTracks is today's heuristic without #6728's kill this
// turn by commander damage or poison (Config.KillTracksNow false),
// seated as `heuristic-nokilltracks`.
const VariantNoKillTracks = "nokilltracks"

// NoKillTracksContestant is an arena name only.
const NoKillTracksContestant = string(tiers.Heuristic) + "-" + VariantNoKillTracks

// VariantNoPushByKill is today's heuristic pricing an attacker in the
// all-in push as before #6726 (Config.PushByKill false), seated as
// `heuristic-nopushbykill`.
const VariantNoPushByKill = "nopushbykill"

// NoPushByKillContestant is an arena name only.
const NoPushByKillContestant = string(tiers.Heuristic) + "-" + VariantNoPushByKill

// VariantNoPushFixes turns both of #6726's and #6728's push changes
// off, seated as `heuristic-nopushfixes`.
const VariantNoPushFixes = "nopushfixes"

// NoPushFixesContestant is an arena name only.
const NoPushFixesContestant = string(tiers.Heuristic) + "-" + VariantNoPushFixes

// VariantNoFirstStrikeTeam is today's heuristic crediting a lone
// first-strike blocker with a whole trampler in the trample bound, as
// before #6729 (Config.FirstStrikeTeam false), seated as
// `heuristic-nofirststriketeam`.
const VariantNoFirstStrikeTeam = "nofirststriketeam"

// NoFirstStrikeTeamContestant is an arena name only.
const NoFirstStrikeTeamContestant = string(tiers.Heuristic) + "-" + VariantNoFirstStrikeTeam

// VariantNoBestPick is today's heuristic casting a removal card at a
// weaker pick while its best pick is held, as before #6767
// (Config.KeepBestPick false), seated as `heuristic-nobestpick`.
const VariantNoBestPick = "nobestpick"

// NoBestPickContestant is an arena name only.
const NoBestPickContestant = string(tiers.Heuristic) + "-" + VariantNoBestPick

// VariantBlindTheirCards is today's heuristic pricing a free cast of an
// opponent's card (Silent-Blade Oni, Extract Brain) as an unknown card,
// as before #7270 (Config.CastSeesOpponentCards false), seated as
// `heuristic-blindtheircards`.
const VariantBlindTheirCards = "blindtheircards"

// BlindTheirCardsContestant is an arena name only.
const BlindTheirCardsContestant = string(tiers.Heuristic) + "-" + VariantBlindTheirCards

// VariantNoRemovalThreat is today's heuristic pricing a removal pick with
// LeaderBoost at Weights.Threat's leader and every opposing commander at
// #2679's cap, as before #6719's threat slice (Config.RemovalByThreat
// false), seated as `heuristic-noremovalthreat`.
const VariantNoRemovalThreat = "noremovalthreat"

// NoRemovalThreatContestant is an arena name only.
const NoRemovalThreatContestant = string(tiers.Heuristic) + "-" + VariantNoRemovalThreat

// VariantFlatLeaderBoost is today's heuristic giving the table threat
// model's leader the whole LeaderBoost on a removal pick however small its
// lead, as before #7213 (Config.GradeLeaderBoost false), seated as
// `heuristic-flatleaderboost`.
const VariantFlatLeaderBoost = "flatleaderboost"

// FlatLeaderBoostContestant is an arena name only.
const FlatLeaderBoostContestant = string(tiers.Heuristic) + "-" + VariantFlatLeaderBoost

// VariantNoLordAnthems is today's heuristic pricing removal at a lord by
// its body, without what its anthem gives the creatures it reaches, as
// before #7214 (Config.PriceLordAnthems false), seated as
// `heuristic-nolordanthems`.
const VariantNoLordAnthems = "nolordanthems"

// NoLordAnthemsContestant is an arena name only.
const NoLordAnthemsContestant = string(tiers.Heuristic) + "-" + VariantNoLordAnthems

// VariantCastMVFlat is today's heuristic before #7213's near-tie slice:
// Kaervek's cast-mana-value damage priced at the generic target price
// (Config.PriceCastMVDamage false), the commander floor kept when the bot
// is doomed by creature-enter damage on the stack
// (Config.EnterDoomSkipsClock false) and no near-tie grading
// (LeaderTieRatio 1), seated as `heuristic-castmvflat`.
const VariantCastMVFlat = "castmvflat"

// CastMVFlatContestant is an arena name only.
const CastMVFlatContestant = string(tiers.Heuristic) + "-" + VariantCastMVFlat

// VariantNoTieBoost is today's heuristic with #7213's near-tie grading
// off (LeaderTieRatio 1) and Kaervek's damage still read, seated as
// `heuristic-notieboost`.
const VariantNoTieBoost = "notieboost"

// NoTieBoostContestant is an arena name only.
const NoTieBoostContestant = string(tiers.Heuristic) + "-" + VariantNoTieBoost

// VariantHoldMarked is today's heuristic holding instant damage for an
// opponent's turn even when it kills its pick only with the damage marked
// this turn, as before #6771 (Config.ReleaseMarkedKills false), seated as
// `heuristic-holdmarked`.
const VariantHoldMarked = "holdmarked"

// HoldMarkedContestant is an arena name only.
const HoldMarkedContestant = string(tiers.Heuristic) + "-" + VariantHoldMarked

// VariantNoRemovalMana is today's heuristic spending held instant
// removal's mana on development, as before #6770 (Config.HoldRemovalMana
// false), seated as `heuristic-noremovalmana`.
const VariantNoRemovalMana = "noremovalmana"

// NoRemovalManaContestant is an arena name only.
const NoRemovalManaContestant = string(tiers.Heuristic) + "-" + VariantNoRemovalMana

// VariantLandFloorAll is today's heuristic giving every land in hand
// DiscardLandFloor below seven sources, surplus lands included, as before
// #6768 (Config.LandFloorCountsHand false), seated as
// `heuristic-landfloorall`.
const VariantLandFloorAll = "landfloorall"

// LandFloorAllContestant is an arena name only.
const LandFloorAllContestant = string(tiers.Heuristic) + "-" + VariantLandFloorAll

// VariantNoDeathDrains disables only #6610's and #6595's death drains:
// in the kill search, the outlet's sacrifices, the drain trigger's
// target and the drain and Sanguine Bond yields (Config.DeathDrains
// false), seated as `heuristic-nodeathdrains`.
const VariantNoDeathDrains = "nodeathdrains"

// NoDeathDrainsContestant is an arena name only.
const NoDeathDrainsContestant = string(tiers.Heuristic) + "-" + VariantNoDeathDrains

// VariantNoEngines6 is today's heuristic without #6595's round-6
// prices: a row that doubles the counters on the bot's creatures at
// the flat ActivateBase, and a Blood Artist-style drain counting only
// the bot's own creatures' deaths (Config.PriceTeamCounters and
// Config.DeathsAnyCreature false), seated as `heuristic-noengines6`.
const VariantNoEngines6 = "noengines6"

// NoEngines6Contestant is an arena name only.
const NoEngines6Contestant = string(tiers.Heuristic) + "-" + VariantNoEngines6

// VariantNoFreeCounters is today's heuristic pricing a +1/+1 counter
// row of a creature's own that does not tap it at the flat activation
// price, as before #6809 (Config.PriceUntappedSourceCounters false),
// seated as `heuristic-nofreecounters`.
const VariantNoFreeCounters = "nofreecounters"

// NoFreeCountersContestant is an arena name only.
const NoFreeCountersContestant = string(tiers.Heuristic) + "-" + VariantNoFreeCounters

// VariantRowBlocker is today's heuristic charging a priced row of a
// creature's own that does not tap it the flat blocker price, as before
// #7008 (Config.PurposedRowsKeepBlocker false), seated as
// `heuristic-rowblocker`.
const VariantRowBlocker = "rowblocker"

// RowBlockerContestant is an arena name only.
const RowBlockerContestant = string(tiers.Heuristic) + "-" + VariantRowBlocker

// VariantFlatTokens is today's heuristic pricing every creature token a
// purpose declares at the flat TokenWeight, whatever its declared body,
// as before #7011 (Config.PriceTokenBodies false), seated as
// `heuristic-flattokens`.
const VariantFlatTokens = "flattokens"

// FlatTokensContestant is an arena name only.
const FlatTokensContestant = string(tiers.Heuristic) + "-" + VariantFlatTokens

// VariantModePumpFlat is today's heuristic pricing a cast whose announced
// mode pumps the team (Return of the Wildspeaker's +3/+3) at the
// mana-value proxy, as before #7155 (Config.PriceModeTeamPumps false),
// seated as `heuristic-modepumpflat`.
const VariantModePumpFlat = "modepumpflat"

// ModePumpFlatContestant is an arena name only.
const ModePumpFlatContestant = string(tiers.Heuristic) + "-" + VariantModePumpFlat

// VariantDorksAttack is today's heuristic attacking with a mana creature
// whatever casts its mana pays for this turn, as before #7191
// (Config.AttackKeepsCastMana false), seated as `heuristic-dorksattack`.
const VariantDorksAttack = "dorksattack"

// DorksAttackContestant is an arena name only.
const DorksAttackContestant = string(tiers.Heuristic) + "-" + VariantDorksAttack

// VariantSaversAttack is today's heuristic attacking with a creature
// whose {T} activation saves a creature (Mother of Runes) as with any
// other, as before #7538 (Config.AttackKeepsSavers false), seated as
// `heuristic-saversattack`.
const VariantSaversAttack = "saversattack"

// SaversAttackContestant is an arena name only.
const SaversAttackContestant = string(tiers.Heuristic) + "-" + VariantSaversAttack

// VariantFlatAttachHosts is today's heuristic pricing the first equip of
// an Equipment flat on every host and a buff Aura by its host's worth
// alone, as before #7205 (Config.PriceAttachHosts false), seated as
// `heuristic-flatattachhosts`.
const VariantFlatAttachHosts = "flatattachhosts"

// FlatAttachHostsContestant is an arena name only.
const FlatAttachHostsContestant = string(tiers.Heuristic) + "-" + VariantFlatAttachHosts

// VariantNoSelfAttackTokens is today's heuristic leaving the tokens a
// creature's own attack makes attacking each opponent out of the kill
// check, as before #7205 (Config.SelfAttackTokensInKill false), seated as
// `heuristic-noselfattacktokens`.
const VariantNoSelfAttackTokens = "noselfattacktokens"

// NoSelfAttackTokensContestant is an arena name only.
const NoSelfAttackTokensContestant = string(tiers.Heuristic) + "-" + VariantNoSelfAttackTokens

// VariantNoEngines7 is today's heuristic pricing a sorcery-speed +1/+1
// counter row of a creature's own (outlast, #6665) and a return of the
// lands in its graveyard (Aftermath Analyst, #6809) at the flat
// activation price, as before (Config.PriceSorcerySourceCounters and
// Config.PriceGraveyardLands false), seated as `heuristic-noengines7`.
const VariantNoEngines7 = "noengines7"

// NoEngines7Contestant is an arena name only.
const NoEngines7Contestant = string(tiers.Heuristic) + "-" + VariantNoEngines7

// VariantNoEngines8 is today's heuristic pricing Tinybones' "each
// opponent discards a card" at the flat activation price, as before #6665
// (Config.PriceOpponentDiscards false), seated as `heuristic-noengines8`.
const VariantNoEngines8 = "noengines8"

// NoEngines8Contestant is an arena name only.
const NoEngines8Contestant = string(tiers.Heuristic) + "-" + VariantNoEngines8

// VariantNoEngines9 is today's heuristic charging a land given up for
// Yuma's draw its board value, pricing Ghostly Pilferer's "can't be
// blocked this turn" as an answer with nothing to answer, and Chatterfang's
// "+X/-X" as a benefit, as before #6984 and #6809
// (Config.SacrificeSurplusLands, PriceSelfEvasion and PricePlusMinusX
// false), seated as `heuristic-noengines9`.
const VariantNoEngines9 = "noengines9"

// NoEngines9Contestant is an arena name only.
const NoEngines9Contestant = string(tiers.Heuristic) + "-" + VariantNoEngines9

// VariantNoAnimateAttacks prices a row that animates the bot's own land
// at the flat activation price, as before #6665's animate slice
// (Config.PriceAnimateAttacks false), seated as
// `heuristic-noanimateattacks`.
const VariantNoAnimateAttacks = "noanimateattacks"

// NoAnimateAttacksContestant is an arena name only.
const NoAnimateAttacksContestant = string(tiers.Heuristic) + "-" + VariantNoAnimateAttacks

// VariantDelveFlat is today's heuristic paying a delve spell in mana
// whenever it can, whatever else the mana would cast, as before #7318
// (Config.DelveSavesMana false), seated as `heuristic-delveflat`.
const VariantDelveFlat = "delveflat"

// DelveFlatContestant is an arena name only.
const DelveFlatContestant = string(tiers.Heuristic) + "-" + VariantDelveFlat

// VariantNoEngines10 is today's heuristic pricing a copy of Hakbal of the
// Surging Soul's combat explore at nothing, as before #6809's last
// Strionic Resonator window (Config.PriceCopiedTeamCounters false),
// seated as `heuristic-noengines10`.
const VariantNoEngines10 = "noengines10"

// NoEngines10Contestant is an arena name only.
const NoEngines10Contestant = string(tiers.Heuristic) + "-" + VariantNoEngines10

// VariantNoWalkerAttacks is today's heuristic never attacking a
// planeswalker, as before #6633 (Config.AttackPlaneswalkers
// false), seated as `heuristic-nowalkerattacks`.
const VariantNoWalkerAttacks = "nowalkerattacks"

// NoWalkerAttacksContestant is an arena name only.
const NoWalkerAttacksContestant = string(tiers.Heuristic) + "-" + VariantNoWalkerAttacks

// VariantHitBlind is today's heuristic pricing an attack at a player by
// its damage alone, without the attacker's own combat-damage-to-a-player
// triggers, as before #7351 (Config.AttackPricesHitTriggers false),
// seated as `heuristic-hitblind`.
const VariantHitBlind = "hitblind"

// HitBlindContestant is an arena name only.
const HitBlindContestant = string(tiers.Heuristic) + "-" + VariantHitBlind

// VariantHoldLand is today's heuristic letting a hold in the turn's last
// main phase pass with the land drop unplayed, as before #6787
// (Config.LandBeforeHold false), seated as `heuristic-holdland`.
const VariantHoldLand = "holdland"

// HoldLandContestant is an arena name only.
const HoldLandContestant = string(tiers.Heuristic) + "-" + VariantHoldLand

// VariantLandBeforePayoff is today's heuristic playing the turn's land
// drop before a landfall payoff it casts that turn, as before #6765
// (Config.LandfallPayoffFirst false), seated as
// `heuristic-landbeforepayoff`.
const VariantLandBeforePayoff = "landbeforepayoff"

// LandBeforePayoffContestant is an arena name only.
const LandBeforePayoffContestant = string(tiers.Heuristic) + "-" + VariantLandBeforePayoff

// VariantOldPayoffOrder is today's heuristic casting its own land
// spell (Three Visits) before a landfall payoff it casts that turn, and
// keeping a payoff behind the land drop whenever the mana left would not
// pay for the turn's biggest other card, as before lands7's #6765 slice
// (Config.LandfallPayoffBeforeRamp and Config.LandfallPayoffBySpend
// false), seated as `heuristic-oldpayofforder`.
const VariantOldPayoffOrder = "oldpayofforder"

// OldPayoffOrderContestant is an arena name only.
const OldPayoffOrderContestant = string(tiers.Heuristic) + "-" + VariantOldPayoffOrder

// VariantXBeforeLand is today's heuristic casting an X spell before the
// untapped land drop that would raise its X, as before #6902
// (Config.LandBeforeX false), seated as `heuristic-xbeforeland`.
const VariantXBeforeLand = "xbeforeland"

// XBeforeLandContestant is an arena name only.
const XBeforeLandContestant = string(tiers.Heuristic) + "-" + VariantXBeforeLand

// VariantLandfallPlain is today's heuristic reading a landfall row that
// declares `doubles_counters`, `cost` or `land_subtype` as no landfall
// row, as before #7135 (Config.LandfallPayoffKinds false), seated as
// `heuristic-landfallplain`.
const VariantLandfallPlain = "landfallplain"

// LandfallPlainContestant is an arena name only.
const LandfallPlainContestant = string(tiers.Heuristic) + "-" + VariantLandfallPlain

// VariantCastEnterFlat prices a creature spell without the bot's own
// creature-enter triggers it fires, as before #7317's
// Config.PriceCastEnterPayoffs, seated as `heuristic-castenterflat`.
const VariantCastEnterFlat = "castenterflat"

// CastEnterFlatContestant is an arena name only.
const CastEnterFlatContestant = string(tiers.Heuristic) + "-" + VariantCastEnterFlat

// VariantNoRampFirst is today's heuristic casting a small creature, or
// removal at one, over a mana rock or a ramp spell on its turns 2 and
// 3, as before the owner's decision of 2026-12-21 on #6655 and #6625
// (Config.RampFirstEarly false), seated as `heuristic-norampfirst`.
const VariantNoRampFirst = "norampfirst"

// NoRampFirstContestant is an arena name only.
const NoRampFirstContestant = string(tiers.Heuristic) + "-" + VariantNoRampFirst

// VariantOldBottoms is today's heuristic pricing the London mulligan's
// bottom pick card by card at the discard's price, as before
// Config.OpeningBottom, seated as `heuristic-oldbottoms`.
const VariantOldBottoms = "oldbottoms"

// OldBottomsContestant is an arena name only.
const OldBottomsContestant = string(tiers.Heuristic) + "-" + VariantOldBottoms

// VariantFloodBottoms is today's heuristic keeping a London mulligan's
// fifth land over its second spell and paying the bottom's colour cover
// for each needed colour kept, as before Config.OpeningBottomSpells
// (#3615 mull1), seated as `heuristic-floodbottoms`.
const VariantFloodBottoms = "floodbottoms"

// FloodBottomsContestant is an arena name only.
const FloodBottomsContestant = string(tiers.Heuristic) + "-" + VariantFloodBottoms

// VariantRampNoCover is today's heuristic keeping a London mulligan's
// fourth land at a land drop's floor beside the ramp it keeps, as before
// #6768's Config.OpeningRampCoversLand, seated as `heuristic-rampnocover`.
const VariantRampNoCover = "rampnocover"

// RampNoCoverContestant is an arena name only.
const RampNoCoverContestant = string(tiers.Heuristic) + "-" + VariantRampNoCover

// VariantRampFlatFloor is today's heuristic keeping every piece of ramp
// in a London mulligan's bottom pick at one land drop's floor, whatever
// mana it makes, as before #3615 bot28's Config.OpeningRampByMana,
// seated as `heuristic-rampflatfloor`.
const VariantRampFlatFloor = "rampflatfloor"

// RampFlatFloorContestant is an arena name only.
const RampFlatFloorContestant = string(tiers.Heuristic) + "-" + VariantRampFlatFloor

// VariantShipFastMana is today's heuristic counting only lands for a
// one-land hand's floor once the mulligan costs a card, so one land, Sol
// Ring and Arcane Signet goes back, as before #3615 bot28's
// Config.KeepCountsFastMana, seated as `heuristic-shipfastmana`.
const VariantShipFastMana = "shipfastmana"

// ShipFastManaContestant is an arena name only.
const ShipFastManaContestant = string(tiers.Heuristic) + "-" + VariantShipFastMana

// VariantCastBeforeFetch is today's heuristic casting before it cracks a
// fetch land whose land enters untapped, as before #6903
// (Config.FetchBeforeCasts false), seated as `heuristic-castbeforefetch`.
const VariantCastBeforeFetch = "castbeforefetch"

// CastBeforeFetchContestant is an arena name only.
const CastBeforeFetchContestant = string(tiers.Heuristic) + "-" + VariantCastBeforeFetch

// VariantLateIdleRock is today's heuristic leaving an idle mana rock for
// the turn's last main phase, as before #6835 (Config.IdleRockFirstMain
// false), seated as `heuristic-lateidlerock`.
const VariantLateIdleRock = "lateidlerock"

// LateIdleRockContestant is an arena name only.
const LateIdleRockContestant = string(tiers.Heuristic) + "-" + VariantLateIdleRock

// VariantKeepOneShots is today's heuristic charging a one-shot source
// (Wayfarer's Bauble) its board value in every window, as before #6759
// (Config.CrackOneShots false), seated as `heuristic-keeponeshots`.
const VariantKeepOneShots = "keeponeshots"

// KeepOneShotsContestant is an arena name only.
const KeepOneShotsContestant = string(tiers.Heuristic) + "-" + VariantKeepOneShots

// VariantKeepWipes is today's heuristic keeping a wipe in hand at its mana value when it would hit its own board, as before #6636 (Config.DeadWipeKeepShare 0), seated as `heuristic-keepwipes`.
const VariantKeepWipes = "keepwipes"

// KeepWipesContestant is an arena name only.
const KeepWipesContestant = string(tiers.Heuristic) + "-" + VariantKeepWipes

// VariantKeepDoomedCounters is today's heuristic charging counters a
// cost removes from a permanent the bot is about to lose at their full
// price, as before #6682 (Config.DoomedCounters false), seated as
// `heuristic-keepdoomedcounters`.
const VariantKeepDoomedCounters = "keepdoomedcounters"

// KeepDoomedCountersContestant is an arena name only.
const KeepDoomedCountersContestant = string(tiers.Heuristic) + "-" + VariantKeepDoomedCounters

// VariantDoomedReborn is today's heuristic giving the dying-anyway bar
// to a permanent made after the item that dooms it, as before #7372
// (Config.DoomedAtFirstSight false), seated as
// `heuristic-doomedreborn`.
const VariantDoomedReborn = "doomedreborn"

// DoomedRebornContestant is an arena name only.
const DoomedRebornContestant = string(tiers.Heuristic) + "-" + VariantDoomedReborn

// VariantPaysUpkeep is today's heuristic paying every upkeep cost of its own it can, as before #6635 (Config.PriceOwnUpkeep false), seated as `heuristic-paysupkeep`.
const VariantPaysUpkeep = "paysupkeep"

// PaysUpkeepContestant is an arena name only.
const PaysUpkeepContestant = string(tiers.Heuristic) + "-" + VariantPaysUpkeep

// VariantEmptyActivations is today's heuristic making an activation whose only result is a loss, Hourglass of the Lost at X = 0 or a token its own Marauding Raptor kills, as before #7183 (Config.RefuseEmptyActivations false), seated as `heuristic-emptyactivations`.
const VariantEmptyActivations = "emptyactivations"

// EmptyActivationsContestant is an arena name only.
const EmptyActivationsContestant = string(tiers.Heuristic) + "-" + VariantEmptyActivations

// VariantCopyEmptyVat is today's heuristic activating a row that copies a card exiled with its source while none is, Mimic Vat with nothing imprinted, as before #7439 (Config.RefuseEmptyCopyRows false), seated as `heuristic-copyemptyvat`.
const VariantCopyEmptyVat = "copyemptyvat"

// CopyEmptyVatContestant is an arena name only.
const CopyEmptyVatContestant = string(tiers.Heuristic) + "-" + VariantCopyEmptyVat

// VariantTappedFetch is today's heuristic pricing a searched land that enters tapped like one that does not, as before #6634 (Config.SearchUntappedLands false), seated as `heuristic-tappedfetch`.
const VariantTappedFetch = "tappedfetch"

// TappedFetchContestant is an arena name only.
const TappedFetchContestant = string(tiers.Heuristic) + "-" + VariantTappedFetch

// VariantSearchLandFlat is today's heuristic pricing a searched shockland like an untapped dual and a searched land's unlock by this turn's mana only, as before #7184 (Config.SearchLandFit false), seated as `heuristic-searchlandflat`.
const VariantSearchLandFlat = "searchlandflat"

// SearchLandFlatContestant is an arena name only.
const SearchLandFlatContestant = string(tiers.Heuristic) + "-" + VariantSearchLandFlat

// VariantSearchColorsNow is today's heuristic reading a land search's colour need from the hand, the command zone and the battlefield's sources only, as before #7184's second fix (Config.SearchColorsAhead false), seated as `heuristic-searchcolorsnow`.
const VariantSearchColorsNow = "searchcolorsnow"

// SearchColorsNowContestant is an arena name only.
const SearchColorsNowContestant = string(tiers.Heuristic) + "-" + VariantSearchColorsNow

// VariantSearchColorSum is today's heuristic pricing a searched land by the sum of its colours, with no short-colour bonus and no land-subtype payoff, as before #7343 (Config.SearchFillsShortColor false), seated as `heuristic-searchcolorsum`.
const VariantSearchColorSum = "searchcolorsum"

// SearchColorSumContestant is an arena name only.
const SearchColorSumContestant = string(tiers.Heuristic) + "-" + VariantSearchColorSum

// VariantSearchNextUntapped is today's heuristic giving a searched land's next-turn unlock bonus only to a land that enters untapped, as before #7184's third fix (Config.SearchNextTurnAnyEntry false), seated as `heuristic-searchnextuntapped`.
const VariantSearchNextUntapped = "searchnextuntapped"

// SearchNextUntappedContestant is an arena name only.
const SearchNextUntappedContestant = string(tiers.Heuristic) + "-" + VariantSearchNextUntapped

// VariantSearchDestBlind is today's heuristic pricing a searched land as if it entered the battlefield as its own text says, wherever the search puts it, as before #7184's fourth fix (Config.SearchReadsDest false), seated as `heuristic-searchdestblind`.
const VariantSearchDestBlind = "searchdestblind"

// SearchDestBlindContestant is an arena name only.
const SearchDestBlindContestant = string(tiers.Heuristic) + "-" + VariantSearchDestBlind

// VariantSearchNoDrop is today's heuristic reading a searched land's next-turn unlock from the battlefield and the searched land alone, without next turn's land drop from the hand, as before #7184's fifth fix (Config.NextTurnHandLand false), seated as `heuristic-searchnodrop`.
const VariantSearchNoDrop = "searchnodrop"

// SearchNoDropContestant is an arena name only.
const SearchNoDropContestant = string(tiers.Heuristic) + "-" + VariantSearchNoDrop

// VariantComputedManaBlind is today's heuristic reading a mana row whose output is computed (the Tron lands, Gaea's Cradle) as one mana of no colour, as before #7249 (Config.ReadComputedMana false), seated as `heuristic-computedmanablind`.
const VariantComputedManaBlind = "computedmanablind"

// ComputedManaBlindContestant is an arena name only.
const ComputedManaBlindContestant = string(tiers.Heuristic) + "-" + VariantComputedManaBlind

// VariantLandGiveUpFlat is today's heuristic pricing every one-mana land it gives up alike, whatever colours it makes, as before #7258 (Config.LandGiveUpColors false), seated as `heuristic-landgiveupflat`.
const VariantLandGiveUpFlat = "landgiveupflat"

// LandGiveUpFlatContestant is an arena name only.
const LandGiveUpFlatContestant = string(tiers.Heuristic) + "-" + VariantLandGiveUpFlat

// VariantControlTaxPaid is today's heuristic sacrificing a land every
// upkeep to Custody Battle, whatever creature it keeps, as before #7496
// (Config.PriceControlTax false), seated as `heuristic-controltaxpaid`.
const VariantControlTaxPaid = "controltaxpaid"

// ControlTaxPaidContestant is an arena name only.
const ControlTaxPaidContestant = string(tiers.Heuristic) + "-" + VariantControlTaxPaid

// VariantSearchEntryRaw is today's heuristic reading a searched land's entry from its own land_entry only, so a battle land with no basics out is priced as if it entered untapped, as before #7266 (Config.SearchEntryByBoard false), seated as `heuristic-searchentryraw`.
const VariantSearchEntryRaw = "searchentryraw"

// SearchEntryRawContestant is an arena name only.
const SearchEntryRawContestant = string(tiers.Heuristic) + "-" + VariantSearchEntryRaw

// VariantSearchLandfallBlind is today's heuristic not counting the later
// landfall of a searched fetch or bounce land, as before #7224
// (Config.SearchLaterLandfall false), seated as
// `heuristic-searchlandfallblind`.
const VariantSearchLandfallBlind = "searchlandfallblind"

// SearchLandfallBlindContestant is an arena name only.
const SearchLandfallBlindContestant = string(tiers.Heuristic) + "-" + VariantSearchLandfallBlind

// VariantNoWide is today's heuristic pricing attackers one at a time only, without a swing wider than the defender's blockers, as before #6640 (Config.AttackWide false), seated as `heuristic-nowide`.
const VariantNoWide = "nowide"

// NoWideContestant is an arena name only.
const NoWideContestant = string(tiers.Heuristic) + "-" + VariantNoWide

// VariantNoHoldRemoval is today's heuristic casting instant removal
// whenever it clears the bar, as before #6596 (Config.HoldInstantRemoval
// false), seated as `heuristic-noholdremoval`.
const VariantNoHoldRemoval = "noholdremoval"

// NoHoldRemovalContestant is an arena name only.
const NoHoldRemovalContestant = string(tiers.Heuristic) + "-" + VariantNoHoldRemoval

// VariantHoldsOnceOffered is today's heuristic letting its hold rules set
// aside a cast the window offers once (a resolution_cast prompt, an exile
// play that closes on pass), as before #7269
// (Config.OnceOfferedCastsSkipHolds false), seated as
// `heuristic-holdsonceoffered`.
const VariantHoldsOnceOffered = "holdsonceoffered"

// HoldsOnceOfferedContestant is an arena name only.
const HoldsOnceOfferedContestant = string(tiers.Heuristic) + "-" + VariantHoldsOnceOffered

// VariantChipOpenings is today's heuristic releasing held instant
// removal for any attack its pick opens worth PassThreshold, as before
// #6719 (Config.HoldOpensAttackMin 0), seated as `heuristic-chipopenings`.
const VariantChipOpenings = "chipopenings"

// ChipOpeningsContestant is an arena name only.
const ChipOpeningsContestant = string(tiers.Heuristic) + "-" + VariantChipOpenings

// VariantLeftoverAnswers is today's heuristic letting leftover mana spend
// a removal card, as before #6696 (Config.LeftoverKeepsAnswers false),
// seated as `heuristic-leftoveranswers`.
const VariantLeftoverAnswers = "leftoveranswers"

// LeftoverAnswersContestant is an arena name only.
const LeftoverAnswersContestant = string(tiers.Heuristic) + "-" + VariantLeftoverAnswers

// VariantBenefitThreats is today's heuristic reading every opponent's item
// aimed at its creature without declared damage as removal, a declared
// benefit included, as before #6757 (Config.BenefitsNoThreat false),
// seated as `heuristic-benefitthreats`.
const VariantBenefitThreats = "benefitthreats"

// BenefitThreatsContestant is an arena name only.
const BenefitThreatsContestant = string(tiers.Heuristic) + "-" + VariantBenefitThreats

// VariantNoBites is today's heuristic pricing a bite (Bite Down) as a
// removal of both picks, blind to the biter's power and the recipient's
// protection, as before #6700 (Config.PriceBites false), seated as
// `heuristic-nobites`.
const VariantNoBites = "nobites"

// NoBitesContestant is an arena name only.
const NoBitesContestant = string(tiers.Heuristic) + "-" + VariantNoBites

// VariantLandfallDecks is today's heuristic playing a land whose
// landfall draws and mills empty its library, as before #6696
// (Config.LandfallKeepsLibrary false), seated as
// `heuristic-landfalldecks`.
const VariantLandfallDecks = "landfalldecks"

// LandfallDecksContestant is an arena name only.
const LandfallDecksContestant = string(tiers.Heuristic) + "-" + VariantLandfallDecks

// VariantSearchDecks is today's heuristic casting a land search or
// cracking a fetch whose lands and landfall draws and mills empty its
// library, as before #6696's search slice (Config.SearchKeepsLibrary
// false), seated as `heuristic-searchdecks`.
const VariantSearchDecks = "searchdecks"

// SearchDecksContestant is an arena name only.
const SearchDecksContestant = string(tiers.Heuristic) + "-" + VariantSearchDecks

// VariantEarlyDeaths is today's heuristic sacrificing its own blocker
// before combat damage as dying anyway even when an opposing team-counter
// death payoff grows the attackers still to hit it, as before #6700's
// early-death slice (Config.EarlyDeathGrowth false), seated as
// `heuristic-earlydeaths`.
const VariantEarlyDeaths = "earlydeaths"

// EarlyDeathsContestant is an arena name only.
const EarlyDeathsContestant = string(tiers.Heuristic) + "-" + VariantEarlyDeaths

// VariantNoHoldUp is today's heuristic without #6596's mana held up in
// its main phase for an instant worth more on the opponents' turns, and
// pricing a shield spell (Teferi's Protection) by its mana value
// (Config.HoldUpMana and Config.PriceShieldSaves false), seated as
// `heuristic-noholdup`.
const VariantNoHoldUp = "noholdup"

// NoHoldUpContestant is an arena name only.
const NoHoldUpContestant = string(tiers.Heuristic) + "-" + VariantNoHoldUp

// VariantNoEOTDraws is today's heuristic casting a draw instant whenever
// it clears the bar, as before #6593's end-step hold
// (Config.HoldDrawsForEndStep false), seated as `heuristic-noeotdraws`.
const VariantNoEOTDraws = "noeotdraws"

// NoEOTDrawsContestant is an arena name only.
const NoEOTDrawsContestant = string(tiers.Heuristic) + "-" + VariantNoEOTDraws

// VariantNoSigWait is today's heuristic casting an Oathbreaker's
// face-only signature spell whenever it clears the bar, as before
// #8522's end-step hold (Config.SignatureSpellWaits false), seated as
// `heuristic-nosigwait`.
const VariantNoSigWait = "nosigwait"

// NoSigWaitContestant is an arena name only.
const NoSigWaitContestant = string(tiers.Heuristic) + "-" + VariantNoSigWait

// VariantNoFlashHold is today's heuristic casting a flash creature
// whenever it clears the bar, as before #6680's hold for the opponents'
// turns (Config.HoldFlashCreatures false), seated as
// `heuristic-noflashhold`.
const VariantNoFlashHold = "noflashhold"

// NoFlashHoldContestant is an arena name only.
const NoFlashHoldContestant = string(tiers.Heuristic) + "-" + VariantNoFlashHold

// VariantNoLoyaltyEOT is today's heuristic holding a plus loyalty ability
// to InstantThreshold in an end step, as before #6681
// (Config.LoyaltyInEndStep false), seated as `heuristic-noloyaltyeot`.
const VariantNoLoyaltyEOT = "noloyaltyeot"

// NoLoyaltyEOTContestant is an arena name only.
const NoLoyaltyEOTContestant = string(tiers.Heuristic) + "-" + VariantNoLoyaltyEOT

// VariantRemovalOnStack is today's heuristic releasing held instant
// removal for any opponent's spell or ability on the stack, as before
// #6691 (Config.HoldRemovalThroughStack false), seated as
// `heuristic-removalonstack`.
const VariantRemovalOnStack = "removalonstack"

// RemovalOnStackContestant is an arena name only.
const RemovalOnStackContestant = string(tiers.Heuristic) + "-" + VariantRemovalOnStack

// VariantOpensOnStack is today's heuristic letting the attack a held
// removal's pick opens release the cast with something on the stack,
// the bot's own spell included, as before #6767's stack slice
// (Config.OpensAttackOnEmptyStack false), seated as
// `heuristic-opensonstack`.
const VariantOpensOnStack = "opensonstack"

// OpensOnStackContestant is an arena name only.
const OpensOnStackContestant = string(tiers.Heuristic) + "-" + VariantOpensOnStack

// VariantNoBaseX is today's heuristic pricing Mirror Entity's team X/X
// by the {X} proxy, as before #6693 (Config.PriceTeamBaseX false), seated
// as `heuristic-nobasex`.
const VariantNoBaseX = "nobasex"

// NoBaseXContestant is an arena name only.
const NoBaseXContestant = string(tiers.Heuristic) + "-" + VariantNoBaseX

// VariantNoHandX is today's heuristic pricing Jolrael, Mwonvuli Recluse's
// team X/X (X the cards in hand) at the flat activation price, as before
// #6665 (Config.PriceTeamBaseXHand false), seated as `heuristic-nohandx`.
const VariantNoHandX = "nohandx"

// NoHandXContestant is an arena name only.
const NoHandXContestant = string(tiers.Heuristic) + "-" + VariantNoHandX

// VariantNoRowSacPayoffs is today's heuristic pricing an activated row
// that declares a sacrifice payoff (Grist, the Hunger Tide's −2) at the
// flat activation price and declining its prompt, as before #7081
// (Config.PriceRowSacrificePayoffs false), seated as
// `heuristic-norowsacpayoffs`.
const VariantNoRowSacPayoffs = "norowsacpayoffs"

// NoRowSacPayoffsContestant is an arena name only.
const NoRowSacPayoffsContestant = string(tiers.Heuristic) + "-" + VariantNoRowSacPayoffs

// VariantNoIdleCrew is today's heuristic crewing a Vehicle whenever the
// flat activation price clears passing, as before #6615
// (Config.PriceIdleCrew false), seated as `heuristic-noidlecrew`.
const VariantNoIdleCrew = "noidlecrew"

// NoIdleCrewContestant is an arena name only.
const NoIdleCrewContestant = string(tiers.Heuristic) + "-" + VariantNoIdleCrew

// VariantSinkOnStack is today's heuristic taking a mana sink with
// something on the stack, as before #6692 (Config.SinkWaitsForStack
// false), seated as `heuristic-sinkonstack`.
const VariantSinkOnStack = "sinkonstack"

// SinkOnStackContestant is an arena name only.
const SinkOnStackContestant = string(tiers.Heuristic) + "-" + VariantSinkOnStack

// VariantSinkSpendsHeld is today's heuristic letting a mana sink spend
// the mana a held card needs, as before #6770 (Config.SinkKeepsHeldMana
// false), seated as `heuristic-sinkspendsheld`.
const VariantSinkSpendsHeld = "sinkspendsheld"

// SinkSpendsHeldContestant is an arena name only.
const SinkSpendsHeldContestant = string(tiers.Heuristic) + "-" + VariantSinkSpendsHeld

// VariantFreeRowSinks is today's heuristic reading an activation with no
// stamped cost as free in holdUp's line, and letting a mana sink spend a
// held shield's or counterspell's mana, as before #7083
// (Config.HoldUpChargesRows false), seated as `heuristic-freerowsinks`.
const VariantFreeRowSinks = "freerowsinks"

// FreeRowSinksContestant is an arena name only.
const FreeRowSinksContestant = string(tiers.Heuristic) + "-" + VariantFreeRowSinks

// VariantInstantSpendsHeld is today's heuristic letting an instant-speed
// cast or activation, or an opponent's tax, spend a held card's mana, as
// before #7084 (Config.InstantKeepsHeldMana false), seated as
// `heuristic-instantspendsheld`.
const VariantInstantSpendsHeld = "instantspendsheld"

// InstantSpendsHeldContestant is an arena name only.
const InstantSpendsHeldContestant = string(tiers.Heuristic) + "-" + VariantInstantSpendsHeld

// VariantInstantShrinksX is today's heuristic letting an instant-speed
// cast, activation or mana sink spend a held X draw's mana however few
// cards it is worth, as before #6770's held_xdraw.go
// (Config.InstantKeepsHeldX false), seated as `heuristic-instantshrinksx`.
const VariantInstantShrinksX = "instantshrinksx"

// InstantShrinksXContestant is an arena name only.
const InstantShrinksXContestant = string(tiers.Heuristic) + "-" + VariantInstantShrinksX

// VariantFreeSpecials is today's heuristic letting a special action spend
// a held answer's mana, as before #7115 (Config.HoldUpChargesSpecials
// false), seated as `heuristic-freespecials`.
const VariantFreeSpecials = "freespecials"

// FreeSpecialsContestant is an arena name only.
const FreeSpecialsContestant = string(tiers.Heuristic) + "-" + VariantFreeSpecials

// VariantShieldLifeOnly is today's heuristic holding a shield against
// lethal life damage alone, as before #7116 (Config.HoldCommanderShields
// false), seated as `heuristic-shieldlifeonly`.
const VariantShieldLifeOnly = "shieldlifeonly"

// ShieldLifeOnlyContestant is an arena name only.
const ShieldLifeOnlyContestant = string(tiers.Heuristic) + "-" + VariantShieldLifeOnly

// VariantMillsFree is today's heuristic taking a "you may mill" and a row
// that mills its own library whatever the library holds, as before #7175
// (Config.MillsKeepLibrary false), seated as `heuristic-millsfree`.
const VariantMillsFree = "millsfree"

// MillsFreeContestant is an arena name only.
const MillsFreeContestant = string(tiers.Heuristic) + "-" + VariantMillsFree

// VariantEarlyFaceBurn is today's heuristic pricing burn at a duel
// opponent's face out of reach as before #7186 (Config.DuelFaceBurnReach
// false), seated as `heuristic-earlyfaceburn`.
const VariantEarlyFaceBurn = "earlyfaceburn"

// EarlyFaceBurnContestant is an arena name only.
const EarlyFaceBurnContestant = string(tiers.Heuristic) + "-" + VariantEarlyFaceBurn

// VariantLifeProxyStack is today's heuristic adding the life-payment proxy
// on top of a declared payoff, as before #7117 (Config.DeclaredRowsPayLife
// false), seated as `heuristic-lifeproxystack`.
const VariantLifeProxyStack = "lifeproxystack"

// LifeProxyStackContestant is an arena name only.
const LifeProxyStackContestant = string(tiers.Heuristic) + "-" + VariantLifeProxyStack

// VariantThreatenRemoval is today's heuristic pricing "gain control until
// end of turn" as removal, as before #7025 (Config.PriceThreatens false),
// seated as `heuristic-threatenremoval`.
const VariantThreatenRemoval = "threatenremoval"

// ThreatenRemovalContestant is an arena name only.
const ThreatenRemovalContestant = string(tiers.Heuristic) + "-" + VariantThreatenRemoval

// VariantBlindSwap is today's heuristic taking an offer at the value of
// the new thing alone, as before #7119 (Config.PriceReplacedValue false),
// seated as `heuristic-blindswap`.
const VariantBlindSwap = "blindswap"

// BlindSwapContestant is an arena name only.
const BlindSwapContestant = string(tiers.Heuristic) + "-" + VariantBlindSwap

// VariantIdleFree is today's heuristic leaving a free team counter or a
// recurred sacrifice unused, as before #7120 (Config.PriceFreeActivations
// false), seated as `heuristic-idlefree`.
const VariantIdleFree = "idlefree"

// IdleFreeContestant is an arena name only.
const IdleFreeContestant = string(tiers.Heuristic) + "-" + VariantIdleFree

// VariantNoClampDraws is today's heuristic pricing Skullclamp's equip
// onto a creature it kills at its previous price, as before #3615's
// judged19 (Config.PriceClampDraws false), seated as
// `heuristic-noclampdraws`.
const VariantNoClampDraws = "noclampdraws"

// NoClampDrawsContestant is an arena name only.
const NoClampDrawsContestant = string(tiers.Heuristic) + "-" + VariantNoClampDraws

// VariantTappedRockSac is today's heuristic charging a tapped mana rock
// that its own row sacrifices its tapped value, as before #7149
// (Config.SacrificedRockUntaps false), seated as
// `heuristic-tappedrocksac`.
const VariantTappedRockSac = "tappedrocksac"

// TappedRockSacContestant is an arena name only.
const TappedRockSacContestant = string(tiers.Heuristic) + "-" + VariantTappedRockSac

// VariantClampAnyHost is today's heuristic pricing a clamp's equip onto
// a creature it does not kill at the flat activation price, as before
// #7146 (Config.ClampKillsFirst false), seated as
// `heuristic-clampanyhost`.
const VariantClampAnyHost = "clampanyhost"

// ClampAnyHostContestant is an arena name only.
const ClampAnyHostContestant = string(tiers.Heuristic) + "-" + VariantClampAnyHost

// VariantClampEquipped is today's heuristic charging the creature a clamp
// kills the power, toughness and keywords its own Equipment grants, as
// before #7243 (Config.ClampKeepsEquipment false), seated as
// `heuristic-clampequipped`.
const VariantClampEquipped = "clampequipped"

// ClampEquippedContestant is an arena name only.
const ClampEquippedContestant = string(tiers.Heuristic) + "-" + VariantClampEquipped

// VariantPlayerPickHarm is today's heuristic pricing a player pick as
// plain harm to the opponent, whoever gains from it, as before #7148
// (Config.PricePlayerPickGains false), seated as
// `heuristic-playerpickharm`.
const VariantPlayerPickHarm = "playerpickharm"

// PlayerPickHarmContestant is an arena name only.
const PlayerPickHarmContestant = string(tiers.Heuristic) + "-" + VariantPlayerPickHarm

// VariantDrawPickHarm is today's heuristic pricing an undeclared "target
// player draws" pick as harm to the opponent, as before #7472
// (Config.PricePlayerDrawPicks false, #7472), seated as `heuristic-drawpickharm`.
const VariantDrawPickHarm = "drawpickharm"

// DrawPickHarmContestant is an arena name only.
const DrawPickHarmContestant = string(tiers.Heuristic) + "-" + VariantDrawPickHarm

// VariantFoodLifeNow is today's heuristic pricing a Food's life at the
// bot's life now, whatever the opposing boards, as before #7475
// (Config.FoodReadsThreat false), seated as `heuristic-foodlifenow`.
const VariantFoodLifeNow = "foodlifenow"

// FoodLifeNowContestant is an arena name only.
const FoodLifeNowContestant = string(tiers.Heuristic) + "-" + VariantFoodLifeNow

// VariantCopyPaysBlind is today's heuristic paying Aurora Shifter's
// {E}{E} whatever it could copy, as before #7532
// (Config.CopyPaymentReadsTargets false), seated as
// `heuristic-copypaysblind`.
const VariantCopyPaysBlind = "copypaysblind"

// CopyPaysBlindContestant is an arena name only.
const CopyPaysBlindContestant = string(tiers.Heuristic) + "-" + VariantCopyPaysBlind

// VariantWardKeywordOnly is today's heuristic reading a bare "ward"
// keyword as a ward with no cost, so every ward counts as payable, as
// before #7534 (Config.WardCostReadsRow false), seated as
// `heuristic-wardkeywordonly`.
const VariantWardKeywordOnly = "wardkeywordonly"

// WardKeywordOnlyContestant is an arena name only.
const WardKeywordOnlyContestant = string(tiers.Heuristic) + "-" + VariantWardKeywordOnly

// VariantResuspects is today's heuristic pricing a suspect pick at a
// creature already suspected by its body, as before #7534
// (Config.SuspectSkipsSuspected false), seated as `heuristic-resuspects`.
const VariantResuspects = "resuspects"

// ResuspectsContestant is an arena name only.
const ResuspectsContestant = string(tiers.Heuristic) + "-" + VariantResuspects

// VariantStealsDoomed is today's heuristic stealing from the opponent it
// kills this turn, as before #7022 (Config.StealLeavesWithOwner false),
// seated as `heuristic-stealsdoomed`.
const VariantStealsDoomed = "stealsdoomed"

// StealsDoomedContestant is an arena name only.
const StealsDoomedContestant = string(tiers.Heuristic) + "-" + VariantStealsDoomed

// VariantOwnCastLifeFree is today's heuristic not counting the life
// its own Teval takes for a cast, as before #7061
// (Config.ChargeOwnCastLife false), seated as `heuristic-owncastlifefree`.
const VariantOwnCastLifeFree = "owncastlifefree"

// OwnCastLifeFreeContestant is an arena name only.
const OwnCastLifeFreeContestant = string(tiers.Heuristic) + "-" + VariantOwnCastLifeFree

// VariantPreconRowsFlat is today's heuristic pricing "exile enchanted
// creature" flat and a land put from hand without one in hand, as before
// #7081 (Config.PricePreconRows false), seated as `heuristic-
// preconrowsflat`.
const VariantPreconRowsFlat = "preconrowsflat"

// PreconRowsFlatContestant is an arena name only.
const PreconRowsFlatContestant = string(tiers.Heuristic) + "-" + VariantPreconRowsFlat

// VariantBlindPicks is today's heuristic aiming a trigger's or a
// copy's damage without the damage beside it, as before #7099
// (Config.DamagePicksReadCombat false), seated as `heuristic-blindpicks`.
const VariantBlindPicks = "blindpicks"

// BlindPicksContestant is an arena name only.
const BlindPicksContestant = string(tiers.Heuristic) + "-" + VariantBlindPicks

// VariantUnusedRows is today's heuristic pricing Kuldotha Forgemaster,
// Dauthi Voidwalker, Eladamri, Korvecdal, Lobelia and Marshland
// Bloodcaster at the flat activation price, as before #6665
// (Config.PriceUnusedRows false), seated as `heuristic-unusedrows`.
const VariantUnusedRows = "unusedrows"

// UnusedRowsContestant is an arena name only.
const UnusedRowsContestant = string(tiers.Heuristic) + "-" + VariantUnusedRows

// VariantWalkerShareOnly is today's heuristic with a block that keeps its
// planeswalker alive priced by the share of loyalty it keeps, as before
// #7139 (Config.BlockKeepsWalkerAlive false), seated as
// `heuristic-walkershareonly`.
const VariantWalkerShareOnly = "walkershareonly"

// WalkerShareOnlyContestant is an arena name only.
const WalkerShareOnlyContestant = string(tiers.Heuristic) + "-" + VariantWalkerShareOnly

// VariantEquipFollowsEntry is today's heuristic saying yes to an optional
// trigger that moves its Equipment off an attacker onto a creature that
// just entered, as before #7301 (Config.EquipStaysOnAttacker false),
// seated as `heuristic-equipfollowsentry`.
const VariantEquipFollowsEntry = "equipfollowsentry"

// EquipFollowsEntryContestant is an arena name only.
const EquipFollowsEntryContestant = string(tiers.Heuristic) + "-" + VariantEquipFollowsEntry

// VariantDoomedTapWaits is today's heuristic holding a declared value row
// that taps a permanent the stack is about to destroy until the stack
// resolves, as before #7303 (Config.DoomedTapRows false), seated as
// `heuristic-doomedtapwaits`.
const VariantDoomedTapWaits = "doomedtapwaits"

// DoomedTapWaitsContestant is an arena name only.
const DoomedTapWaitsContestant = string(tiers.Heuristic) + "-" + VariantDoomedTapWaits

// VariantDeathTokensFree is today's heuristic with a block that kills an
// attacker paid in full, whatever tokens its death makes, as before #7140
// (Config.BlockPricesDeathTokens false), seated as
// `heuristic-deathtokensfree`.
const VariantDeathTokensFree = "deathtokensfree"

// DeathTokensFreeContestant is an arena name only.
const DeathTokensFreeContestant = string(tiers.Heuristic) + "-" + VariantDeathTokensFree

// VariantClampDeathBlind is today's heuristic with a block that ignores
// the cards a clamped blocker's death draws, as before #7140
// (Config.BlockReadsClampDeaths false), seated as
// `heuristic-clampdeathblind`.
const VariantClampDeathBlind = "clampdeathblind"

// ClampDeathBlindContestant is an arena name only.
const ClampDeathBlindContestant = string(tiers.Heuristic) + "-" + VariantClampDeathBlind

// VariantBlockSweepBlind is today's heuristic with a block that ignores
// the sweeper it will cast next turn, as before #7140
// (Config.BlockBeforeOwnSweep false), seated as
// `heuristic-blocksweepblind`.
const VariantBlockSweepBlind = "blocksweepblind"

// BlockSweepBlindContestant is an arena name only.
const BlockSweepBlindContestant = string(tiers.Heuristic) + "-" + VariantBlockSweepBlind

// VariantLostKeepsCards is today's heuristic with its creature cards kept
// home when the next swing kills either way, as before #6791
// (Config.BlockDeadEitherWay false), seated as `heuristic-lostkeepscards`.
const VariantLostKeepsCards = "lostkeepscards"

// LostKeepsCardsContestant is an arena name only.
const LostKeepsCardsContestant = string(tiers.Heuristic) + "-" + VariantLostKeepsCards

// VariantDeathTriggerBlind is today's heuristic with a block that does not
// count the opposing death triggers in what a combat takes, as before
// #6791 (Config.BlockDeathTriggers false), seated as
// `heuristic-deathtriggerblind`.
const VariantDeathTriggerBlind = "deathtriggerblind"

// DeathTriggerBlindContestant is an arena name only.
const DeathTriggerBlindContestant = string(tiers.Heuristic) + "-" + VariantDeathTriggerBlind

// VariantChumpNextTurn is today's heuristic with a creature card kept home
// that must chump the next swing for less, as before #6791
// (Config.BlockChumpNow false), seated as `heuristic-chumpnextturn`.
const VariantChumpNextTurn = "chumpnextturn"

// ChumpNextTurnContestant is an arena name only.
const ChumpNextTurnContestant = string(tiers.Heuristic) + "-" + VariantChumpNextTurn

// VariantDeclineDrawsFree is today's heuristic with a declined land
// offer's draw unread, as before #6764 (Config.PriceDeclineDraws false),
// seated as `heuristic-declinedrawsfree`.
const VariantDeclineDrawsFree = "declinedrawsfree"

// DeclineDrawsFreeContestant is an arena name only.
const DeclineDrawsFreeContestant = string(tiers.Heuristic) + "-" + VariantDeclineDrawsFree

// VariantWalkerLandsFlat is today's heuristic with a planeswalker's cast
// priced by its body and loyalty alone, as before #6715
// (Config.PriceLandingAbility false), seated as `heuristic-
// walkerlandsflat`.
const VariantWalkerLandsFlat = "walkerlandsflat"

// WalkerLandsFlatContestant is an arena name only.
const WalkerLandsFlatContestant = string(tiers.Heuristic) + "-" + VariantWalkerLandsFlat

// VariantClampTempKept is today's heuristic charging a clamped creature
// for the keywords it has only until end of turn, as before #7243
// (Config.ClampDropsTemporary false), seated as `heuristic-clamptempkept`.
const VariantClampTempKept = "clamptempkept"

// ClampTempKeptContestant is an arena name only.
const ClampTempKeptContestant = string(tiers.Heuristic) + "-" + VariantClampTempKept

// VariantClampWholeLoss is today's heuristic charging a clamped creature
// its whole body and a card spent, as before #7146
// (Config.ClampReplacementLoss false), seated as `heuristic-
// clampwholeloss`.
const VariantClampWholeLoss = "clampwholeloss"

// ClampWholeLossContestant is an arena name only.
const ClampWholeLossContestant = string(tiers.Heuristic) + "-" + VariantClampWholeLoss

// VariantClampDeathsFree is today's heuristic giving no credit for a
// clamp's draws when its host goes to a sacrifice, as before
// #7146 (Config.CreditClampDeaths false), seated as `heuristic-
// clampdeathsfree`.
const VariantClampDeathsFree = "clampdeathsfree"

// ClampDeathsFreeContestant is an arena name only.
const ClampDeathsFreeContestant = string(tiers.Heuristic) + "-" + VariantClampDeathsFree

// VariantImpulseNoMana is today's heuristic pricing an impulse as a whole
// card while a land drop is open, with no mana to cast it, as before #7146
// (Config.ImpulseNeedsMana false), seated as `heuristic-impulsenomana`.
const VariantImpulseNoMana = "impulsenomana"

// ImpulseNoManaContestant is an arena name only.
const ImpulseNoManaContestant = string(tiers.Heuristic) + "-" + VariantImpulseNoMana

// VariantLibraryPickFlat is today's heuristic pricing a library look's
// pick into hand by its worth on the board, as before #7147
// (Config.LibraryPicksByHand false), seated as `heuristic-
// librarypickflat`.
const VariantLibraryPickFlat = "librarypickflat"

// LibraryPickFlatContestant is an arena name only.
const LibraryPickFlatContestant = string(tiers.Heuristic) + "-" + VariantLibraryPickFlat

// VariantTutorFlat is today's heuristic pricing a tutor's pick without
// reading the board, as before #7411 (Config.TutorReadsBoard false),
// seated as `heuristic-tutorflat`.
const VariantTutorFlat = "tutorflat"

// TutorFlatContestant is an arena name only.
const TutorFlatContestant = string(tiers.Heuristic) + "-" + VariantTutorFlat

// VariantTutorWipeBlind is today's heuristic pricing a tutored wipe
// without the seats its deaths kill, as before #6610
// (Config.TutorSeesWipeKills false), seated as `heuristic-tutorwipeblind`.
const VariantTutorWipeBlind = "tutorwipeblind"

// TutorWipeBlindContestant is an arena name only.
const TutorWipeBlindContestant = string(tiers.Heuristic) + "-" + VariantTutorWipeBlind

// VariantNoSacrificeKills is today's heuristic making its main-phase drain
// kills without the tokens the deaths make or the checks that the deaths
// happen, as before #6610 (Config.SacrificeKills false), seated as
// `heuristic-nosacrificekills`.
const VariantNoSacrificeKills = "nosacrificekills"

// NoSacrificeKillsContestant is an arena name only.
const NoSacrificeKillsContestant = string(tiers.Heuristic) + "-" + VariantNoSacrificeKills

// VariantLookPurposeFlat is today's heuristic pricing the cards of a library
// look without what they declare they do, as before #7411
// (Config.ReadLookPurposes false), seated as `heuristic-lookpurposeflat`.
const VariantLookPurposeFlat = "lookpurposeflat"

// LookPurposeFlatContestant is an arena name only.
const LookPurposeFlatContestant = string(tiers.Heuristic) + "-" + VariantLookPurposeFlat

// VariantEntombBest is today's heuristic taking the best board piece in a
// search that puts it into the graveyard, as before #7147
// (Config.PriceGraveyardSearch false), seated as `heuristic-entombbest`.
const VariantEntombBest = "entombbest"

// EntombBestContestant is an arena name only.
const EntombBestContestant = string(tiers.Heuristic) + "-" + VariantEntombBest

// VariantEntombHand is today's heuristic pricing a card a search puts into
// the graveyard as before #7566 (Config.GraveyardPickByUse false): a
// creature only over the best one there, a reanimation spell only in
// hand, and no Syr Konrad payoff. Seated as `heuristic-entombhand`.
const VariantEntombHand = "entombhand"

// EntombHandContestant is an arena name only.
const EntombHandContestant = string(tiers.Heuristic) + "-" + VariantEntombHand

// VariantBounceLandFlat is today's heuristic giving a searched bounce land
// no credit for the land it returns, as before #7147
// (Config.SearchBounceLand false), seated as `heuristic-bouncelandflat`.
const VariantBounceLandFlat = "bouncelandflat"

// BounceLandFlatContestant is an arena name only.
const BounceLandFlatContestant = string(tiers.Heuristic) + "-" + VariantBounceLandFlat

// VariantManifestDiscards is today's heuristic pricing a creature card
// manifested from hand as a discard, as before #7147
// (Config.ManifestKeepsCreature false), seated as `heuristic-
// manifestdiscards`.
const VariantManifestDiscards = "manifestdiscards"

// ManifestDiscardsContestant is an arena name only.
const ManifestDiscardsContestant = string(tiers.Heuristic) + "-" + VariantManifestDiscards

// VariantNoReturnedCards is today's heuristic with a graveyard return
// priced by the card's body or mana value, as before #6699
// (Config.PriceReturnedCards false), seated as
// `heuristic-noreturnedcards`.
const VariantNoReturnedCards = "noreturnedcards"

// NoReturnedCardsContestant is an arena name only.
const NoReturnedCardsContestant = string(tiers.Heuristic) + "-" + VariantNoReturnedCards

// VariantClockFlat is today's heuristic with a commander's removal capped
// at its tax until its next hit kills, as before #6719
// (Config.PriceCommanderClock false), seated as `heuristic-clockflat`.
const VariantClockFlat = "clockflat"

// ClockFlatContestant is an arena name only.
const ClockFlatContestant = string(tiers.Heuristic) + "-" + VariantClockFlat

// VariantTokenEngineFlat is today's heuristic with an opposing token maker
// about to kill the bot priced as its body, as before #6719
// (Config.PriceLethalTokenEngine false), seated as
// `heuristic-tokenengineflat`.
const VariantTokenEngineFlat = "tokenengineflat"

// TokenEngineFlatContestant is an arena name only.
const TokenEngineFlatContestant = string(tiers.Heuristic) + "-" + VariantTokenEngineFlat

// VariantCopyLandFlat is today's heuristic copying the first land offered,
// as before #7260 (Config.PriceCopiedLand false), seated as
// `heuristic-copylandflat`.
const VariantCopyLandFlat = "copylandflat"

// CopyLandFlatContestant is an arena name only.
const CopyLandFlatContestant = string(tiers.Heuristic) + "-" + VariantCopyLandFlat

// VariantGiftAtThreat is today's heuristic with a gift to a chosen
// opponent aimed at the biggest threat, as before #7148
// (Config.PriceOpponentGifts false), seated as `heuristic-giftatthreat`.
const VariantGiftAtThreat = "giftatthreat"

// GiftAtThreatContestant is an arena name only.
const GiftAtThreatContestant = string(tiers.Heuristic) + "-" + VariantGiftAtThreat

// VariantSylvanFlat is today's heuristic pricing Sylvan Library's pick as
// a discard and paying life for a land it can't play this turn, as before
// #7302 (Config.PriceSylvanPick false), seated as `heuristic-sylvanflat`.
const VariantSylvanFlat = "sylvanflat"

// SylvanFlatContestant is an arena name only.
const SylvanFlatContestant = string(tiers.Heuristic) + "-" + VariantSylvanFlat

// VariantNoAttackerSave is today's heuristic pricing removal at an
// attacker by its body alone, whatever lethal damage it stops, as before
// #7089 (Config.CreditAttackerRemoval false), seated as
// `heuristic-noattackersave`.
const VariantNoAttackerSave = "noattackersave"

// NoAttackerSaveContestant is an arena name only.
const NoAttackerSaveContestant = string(tiers.Heuristic) + "-" + VariantNoAttackerSave

// VariantNoFogSave is today's heuristic holding a creature's own Fog
// (Spore Frog) through a lethal attack, blocks known or removal taking
// it first, as before #7172 (Config.FogBeforeRemoval false), seated as `heuristic-nofogsave`.
const VariantNoFogSave = "nofogsave"

// NoFogSaveContestant is an arena name only.
const NoFogSaveContestant = string(tiers.Heuristic) + "-" + VariantNoFogSave

// VariantNoEvasiveSave is today's heuristic leaving an opponent's
// declare attackers step unread for an attacker's removal while the bot
// has any untapped creature, even one that can block none of the
// attackers, as before #7089's second slice (Config.EvasiveAttackSave
// false), seated as `heuristic-noevasivesave`.
const VariantNoEvasiveSave = "noevasivesave"

// NoEvasiveSaveContestant is an arena name only.
const NoEvasiveSaveContestant = string(tiers.Heuristic) + "-" + VariantNoEvasiveSave

// VariantNoLifeSave is today's heuristic holding a draw instant for the
// end step through a lethal attack its life gain would survive, as
// before #7087 (Config.DrawSavesFromLethal false), seated as
// `heuristic-nolifesave`.
const VariantNoLifeSave = "nolifesave"

// NoLifeSaveContestant is an arena name only.
const NoLifeSaveContestant = string(tiers.Heuristic) + "-" + VariantNoLifeSave

// VariantNoStackLifeSave is today's heuristic reading only combat damage
// in DrawSavesFromLethal's test, not a burn spell or drain on the stack
// aimed at the bot, as before #7087's second half
// (Config.LifeSaveReadsStack false), seated as
// `heuristic-nostacklifesave`.
const VariantNoStackLifeSave = "nostacklifesave"

// NoStackLifeSaveContestant is an arena name only.
const NoStackLifeSaveContestant = string(tiers.Heuristic) + "-" + VariantNoStackLifeSave

// VariantAttackerPick is today's heuristic answering an attacker at the
// bot with a removal card whose best pick is held, however far below
// that pick the attacker is priced, as before #6767's in-combat slice
// (Config.BestPickInCombat false), seated as `heuristic-attackerpick`.
const VariantAttackerPick = "attackerpick"

// AttackerPickContestant is an arena name only.
const AttackerPickContestant = string(tiers.Heuristic) + "-" + VariantAttackerPick

// VariantBlockerPick is today's heuristic answering a blocker of its
// attacker with a removal card whose best pick is held, whatever the
// block costs it, as before #6767's blocker slice
// (Config.BestPickBlockers false), seated as `heuristic-blockerpick`.
const VariantBlockerPick = "blockerpick"

// BlockerPickContestant is an arena name only.
const BlockerPickContestant = string(tiers.Heuristic) + "-" + VariantBlockerPick

// VariantDoomBlockers is today's heuristic pricing a pick at a blocker
// of its attacker that combat kills at nothing even when removing it
// saves the attacker or lets a trampler's lethal damage through, as
// before #6767's fix to #7099 (Config.CombatDoomFreesAttackers false),
// seated as `heuristic-doomblockers`.
const VariantDoomBlockers = "doomblockers"

// DoomBlockersContestant is an arena name only.
const DoomBlockersContestant = string(tiers.Heuristic) + "-" + VariantDoomBlockers

// VariantNoCrewAttacks is today's heuristic pricing a crew before
// attackers at the flat activation price, as before the round 7 sweep
// (Config.PriceCrewAttacks false), seated as `heuristic-nocrewattacks`.
const VariantNoCrewAttacks = "nocrewattacks"

// NoCrewAttacksContestant is an arena name only.
const NoCrewAttacksContestant = string(tiers.Heuristic) + "-" + VariantNoCrewAttacks

// VariantNoLandTempo is today's heuristic pricing the land drop without
// this turn's mana, as before #6625 (Config.LandDropByTurnMana false),
// seated as `heuristic-nolandtempo`.
const VariantNoLandTempo = "nolandtempo"

// NoLandTempoContestant is an arena name only.
const NoLandTempoContestant = string(tiers.Heuristic) + "-" + VariantNoLandTempo

// VariantKeepScrewed is today's heuristic keeping a hand whose lands
// cast none of its spells when the mulligan costs a card, as before
// #6653 (Config.KeepNeedsColour false), seated as
// `heuristic-keepscrewed`.
const VariantKeepScrewed = "keepscrewed"

// KeepScrewedContestant is an arena name only.
const KeepScrewedContestant = string(tiers.Heuristic) + "-" + VariantKeepScrewed

// VariantKeepFlood is today's heuristic keeping a hand at the land
// ceiling on the free mulligan whatever its spells cost, as before #7480
// (Config.KeepFloodNeedsCast false), seated as `heuristic-keepflood`.
const VariantKeepFlood = "keepflood"

// KeepFloodContestant is an arena name only.
const KeepFloodContestant = string(tiers.Heuristic) + "-" + VariantKeepFlood

// VariantOldKeeps is today's heuristic counting every land in an opening
// hand and keeping a no-land hand at the mulligan stops, as before #6702
// (Config.KeepCountsManaLands false, Config.MulliganNoLandTo 0), seated
// as `heuristic-oldkeeps`.
const VariantOldKeeps = "oldkeeps"

// OldKeepsContestant is an arena name only.
const OldKeepsContestant = string(tiers.Heuristic) + "-" + VariantOldKeeps

// VariantShipTwoLands is today's heuristic shipping a two-land seven with
// no ramp on the free mulligan (Config.KeepTwoLandsNeedRamp, #6702's
// third bullet), seated as `heuristic-shiptwolands`.
const VariantShipTwoLands = "shiptwolands"

// ShipTwoLandsContestant is an arena name only.
const ShipTwoLandsContestant = string(tiers.Heuristic) + "-" + VariantShipTwoLands

// VariantNoLandText is today's heuristic choosing between land drops
// without reading the lands' rows, as before #6900
// (Config.LandDropReadsText false), seated as `heuristic-nolandtext`.
const VariantNoLandText = "nolandtext"

// NoLandTextContestant is an arena name only.
const NoLandTextContestant = string(tiers.Heuristic) + "-" + VariantNoLandText

// VariantNoLandColours is today's heuristic choosing between land drops
// without the colours its hand needs, as before #6654
// (Config.LandDropColours false), seated as `heuristic-nolandcolours`.
const VariantNoLandColours = "nolandcolours"

// NoLandColoursContestant is an arena name only.
const NoLandColoursContestant = string(tiers.Heuristic) + "-" + VariantNoLandColours

// VariantNoCheckLand is today's heuristic reading a checkland's entry as
// unknown, as before #6775 (Config.CheckLandEntry false), seated as
// `heuristic-nocheckland`.
const VariantNoCheckLand = "nocheckland"

// NoCheckLandContestant is an arena name only.
const NoCheckLandContestant = string(tiers.Heuristic) + "-" + VariantNoCheckLand

// VariantShockFirst is today's heuristic playing a shockland tapped
// before a tapland on a turn whose mana buys nothing, as before #6776
// (Config.IdleTaplandBeforeShock false), seated as `heuristic-shockfirst`.
const VariantShockFirst = "shockfirst"

// ShockFirstContestant is an arena name only.
const ShockFirstContestant = string(tiers.Heuristic) + "-" + VariantShockFirst

// VariantLandSpendOff is today's heuristic pricing the land drop by one
// spell at a time, as before #6765 (Config.LandDropBySpend false),
// seated as `heuristic-landspendoff`.
const VariantLandSpendOff = "landspendoff"

// LandSpendOffContestant is an arena name only.
const LandSpendOffContestant = string(tiers.Heuristic) + "-" + VariantLandSpendOff

// VariantLandOneTurn is today's heuristic pricing the land drop by this
// turn's plays alone, as before #6765's two-turn tapland
// (Config.LandDropTwoTurns false), seated as `heuristic-landoneturn`.
const VariantLandOneTurn = "landoneturn"

// LandOneTurnContestant is an arena name only.
const LandOneTurnContestant = string(tiers.Heuristic) + "-" + VariantLandOneTurn

// VariantNoLandFacts is today's heuristic reading a battle land's entry
// as unknown and counting a hand spell with no target as a play the land
// drop buys, as before #6765's battle lands and #6625's targets
// (Config.BattleLandEntry and Config.LandSpellNeedsTarget false), seated
// as `heuristic-nolandfacts`.
const VariantNoLandFacts = "nolandfacts"

// NoLandFactsContestant is an arena name only.
const NoLandFactsContestant = string(tiers.Heuristic) + "-" + VariantNoLandFacts

// VariantPowerUnlockFlat prices a +1/+1 counter pick without the power check its trigger makes, as before #7380 (Config.PowerUnlockPicks false, #7380), seated as
// `heuristic-powerunlockflat`.
const VariantPowerUnlockFlat = "powerunlockflat"

// PowerUnlockFlatContestant is an arena name only.
const PowerUnlockFlatContestant = string(tiers.Heuristic) + "-" + VariantPowerUnlockFlat

// VariantLandBeforeBestPayoff plays the land before a landfall payoff that is the best-priced cast on offer when the spend search prefers other cards, as before #7379 (Config.LandfallPayoffBestCast false, #7379), seated as
// `heuristic-landbeforebestpayoff`.
const VariantLandBeforeBestPayoff = "landbeforebestpayoff"

// LandBeforeBestPayoffContestant is an arena name only.
const LandBeforeBestPayoffContestant = string(tiers.Heuristic) + "-" + VariantLandBeforeBestPayoff

// VariantAttackTokensFlat leaves out of an attack's trigger price the creature tokens a row counts off its source, as before #7381 (Config.AttackCountedTokens false, #7381), seated as
// `heuristic-attacktokensflat`.
const VariantAttackTokensFlat = "attacktokensflat"

// AttackTokensFlatContestant is an arena name only.
const AttackTokensFlatContestant = string(tiers.Heuristic) + "-" + VariantAttackTokensFlat

// VariantNoCommanderEngine is today's heuristic pricing the commander
// in the two-turn rock comparison like any other card, as before
// #6655 (Config.PlanCommanderEngine 0), seated as
// `heuristic-nocommanderengine`.
const VariantNoCommanderEngine = "nocommanderengine"

// NoCommanderEngineContestant is an arena name only.
const NoCommanderEngineContestant = string(tiers.Heuristic) + "-" + VariantNoCommanderEngine

// VariantNoCountedDrawsLast is today's heuristic ordering the turn plan
// as before #6655's counted draws (Config.PlanCountedDrawsLast off),
// seated as `heuristic-nocounteddrawslast`.
const VariantNoCountedDrawsLast = "nocounteddrawslast"

// NoCountedDrawsLastContestant is an arena name only.
const NoCountedDrawsLastContestant = string(tiers.Heuristic) + "-" + VariantNoCountedDrawsLast

// VariantNoLandSpendRocks is today's heuristic pricing the land drop's
// spend without a rock cast this turn or a land's trigger mana
// (Config.LandSpendRocks off, #7050), seated as
// `heuristic-nolandspendrocks`.
const VariantNoLandSpendRocks = "nolandspendrocks"

// NoLandSpendRocksContestant is an arena name only.
const NoLandSpendRocksContestant = string(tiers.Heuristic) + "-" + VariantNoLandSpendRocks

// VariantKeepOneLand is today's heuristic keeping a one-land six at the
// stop, as before #6702's second slice (Config.MulliganOneLandTo 0),
// seated as `heuristic-keeponeland`.
const VariantKeepOneLand = "keeponeland"

// KeepOneLandContestant is an arena name only.
const KeepOneLandContestant = string(tiers.Heuristic) + "-" + VariantKeepOneLand

// VariantNoHandFlashback is today's heuristic charging a flashback card
// cast from hand the whole card, as before #6639
// (Config.PriceHandFlashback false), seated as `heuristic-nohandflashback`.
const VariantNoHandFlashback = "nohandflashback"

// NoHandFlashbackContestant is an arena name only.
const NoHandFlashbackContestant = string(tiers.Heuristic) + "-" + VariantNoHandFlashback

// VariantNoHandRecast is today's heuristic charging a jump-start or
// retrace card cast from hand the whole card, as before #6639's second
// half (Config.PriceHandRecastDiscard false), seated as
// `heuristic-nohandrecast`.
const VariantNoHandRecast = "nohandrecast"

// NoHandRecastContestant is an arena name only.
const NoHandRecastContestant = string(tiers.Heuristic) + "-" + VariantNoHandRecast

// VariantNoBogDredge is today's heuristic pricing a graveyard exile by
// its reanimation targets alone, as before #6900 (Config.ExileReadsDredge
// false), seated as `heuristic-nobogdredge`.
const VariantNoBogDredge = "nobogdredge"

// NoBogDredgeContestant is an arena name only.
const NoBogDredgeContestant = string(tiers.Heuristic) + "-" + VariantNoBogDredge

// VariantNoKeepAnswers is today's heuristic spending its only instant
// answer on whatever clears the bar, and waiting for the main phase to
// kill Sheoldred, as before #6626 (Config.KeepAnswers false), seated as
// `heuristic-nokeepanswers`.
const VariantNoKeepAnswers = "nokeepanswers"

// NoKeepAnswersContestant is an arena name only.
const NoKeepAnswersContestant = string(tiers.Heuristic) + "-" + VariantNoKeepAnswers

// VariantNoWipeReserve is today's heuristic pricing a wipe by what it
// removes now only, as before #6658 (Config.KeepWipeReserve 0), seated as
// `heuristic-nowipereserve`.
const VariantNoWipeReserve = "nowipereserve"

// NoWipeReserveContestant is an arena name only.
const NoWipeReserveContestant = string(tiers.Heuristic) + "-" + VariantNoWipeReserve

// VariantNoCounterThreat is today's heuristic pricing a counter on an
// opponent's spell at the flat CounterValue, as before #6657
// (Config.PriceCounterThreat false), seated as `heuristic-nocounterthreat`.
const VariantNoCounterThreat = "nocounterthreat"

// NoCounterThreatContestant is an arena name only.
const NoCounterThreatContestant = string(tiers.Heuristic) + "-" + VariantNoCounterThreat

// VariantNoTriggerOrder is today's heuristic taking the declared order of
// its own simultaneous triggers, as before #6676 (Config.OrderTriggers
// false), seated as `heuristic-notriggerorder`.
const VariantNoTriggerOrder = "notriggerorder"

// NoTriggerOrderContestant is an arena name only.
const NoTriggerOrderContestant = string(tiers.Heuristic) + "-" + VariantNoTriggerOrder

// VariantNoTriggerTargets is today's heuristic pricing its own trigger's
// target as every opposing permanent removed, as before #6679
// (Config.PriceTriggerTargets false), seated as
// `heuristic-notriggertargets`.
const VariantNoTriggerTargets = "notriggertargets"

// NoTriggerTargetsContestant is an arena name only.
const NoTriggerTargetsContestant = string(tiers.Heuristic) + "-" + VariantNoTriggerTargets

// VariantNoSweepCounts is today's heuristic reading a counted sweep's
// amount as the move's X, which is none, as before #6703
// (Config.CountSweeps false), seated as `heuristic-nosweepcounts`.
const VariantNoSweepCounts = "nosweepcounts"

// NoSweepCountsContestant is an arena name only.
const NoSweepCountsContestant = string(tiers.Heuristic) + "-" + VariantNoSweepCounts

// VariantNoLeftoverDiscards is today's heuristic holding a cast with a
// discard cost to the normal bar in a leftover window, as before #6756
// (Config.LeftoverDiscardCasts false), seated as
// `heuristic-noleftoverdiscards`.
const VariantNoLeftoverDiscards = "noleftoverdiscards"

// NoLeftoverDiscardsContestant is an arena name only.
const NoLeftoverDiscardsContestant = string(tiers.Heuristic) + "-" + VariantNoLeftoverDiscards

// VariantReshield is today's heuristic making a regeneration shield
// again after one resolved against the same threats, as before #6757
// (Config.ShieldsStand false), seated as `heuristic-reshield`.
const VariantReshield = "reshield"

// ReshieldContestant is an arena name only.
const ReshieldContestant = string(tiers.Heuristic) + "-" + VariantReshield

// VariantFuelPrintedOnly prices a card in hand a cost would spend by its
// own purpose alone, as before #7204's Config.FuelReadsAltCosts (Cyclonic
// Rift by its single-target bounce), seated as `heuristic-fuelprintedonly`.
const VariantFuelPrintedOnly = "fuelprintedonly"

// FuelPrintedOnlyContestant is an arena name only.
const FuelPrintedOnlyContestant = string(tiers.Heuristic) + "-" + VariantFuelPrintedOnly

// VariantCounterBodyOnly prices the permanent a counter saves or stops by
// its board value alone, as before #7204's Config.CounterReadsYield,
// seated as `heuristic-counterbodyonly`.
const VariantCounterBodyOnly = "counterbodyonly"

// CounterBodyOnlyContestant is an arena name only.
const CounterBodyOnlyContestant = string(tiers.Heuristic) + "-" + VariantCounterBodyOnly

// VariantFoodLifeBlind leaves Foods out of the life gain a payoff counts
// and eats them at the flat activation price, as before #7080's
// Config.FoodFeedsLifePayoffs, seated as `heuristic-foodlifeblind`.
const VariantFoodLifeBlind = "foodlifeblind"

// FoodLifeBlindContestant is an arena name only.
const FoodLifeBlindContestant = string(tiers.Heuristic) + "-" + VariantFoodLifeBlind

// VariantChumpOverTrade is today's heuristic chumping the biggest
// attacker at a low total when the same creature could trade with
// another, though nothing kills it, as before #7502's
// Config.BlockCalmTrade, seated as `heuristic-chumpovertrade`.
const VariantChumpOverTrade = "chumpovertrade"

// ChumpOverTradeContestant is an arena name only.
const ChumpOverTradeContestant = string(tiers.Heuristic) + "-" + VariantChumpOverTrade

// VariantSacGrantBlind is today's heuristic pricing a sacrifice pick
// without the keywords the creature gives the bot's others, as before
// #7498's Config.SacrificeKeepsGrants, seated as
// `heuristic-sacgrantblind`.
const VariantSacGrantBlind = "sacgrantblind"

// SacGrantBlindContestant is an arena name only.
const SacGrantBlindContestant = string(tiers.Heuristic) + "-" + VariantSacGrantBlind

// VariantAttackerSweepBlind is today's heuristic pricing an attack
// without the creatures its own attack trigger kills, as before #7499's
// Config.AttackCountsOwnSweep, seated as `heuristic-attackersweepblind`.
const VariantAttackerSweepBlind = "attackersweepblind"

// AttackerSweepBlindContestant is an arena name only.
const AttackerSweepBlindContestant = string(tiers.Heuristic) + "-" + VariantAttackerSweepBlind

// VariantLowLifePickBlind is today's heuristic choosing a trigger's
// target at low life without the ward's drain or the next lethal attack,
// as before #7500's Config.LowLifePicks, seated as
// `heuristic-lowlifepickblind`.
const VariantLowLifePickBlind = "lowlifepickblind"

// LowLifePickBlindContestant is an arena name only.
const LowLifePickBlindContestant = string(tiers.Heuristic) + "-" + VariantLowLifePickBlind

// VariantBlockBarsBlind is today's heuristic letting any untapped creature
// block an attacker that "can't be blocked by creatures with power 2 or
// less", as before #7550's Config.ReadBlockerBars, seated as
// `heuristic-blockbarsblind`.
const VariantBlockBarsBlind = "blockbarsblind"

// BlockBarsBlindContestant is an arena name only.
const BlockBarsBlindContestant = string(tiers.Heuristic) + "-" + VariantBlockBarsBlind

// VariantAttackBarsBlind is today's heuristic letting a creature block an
// attacker its own blocker-side rule refuses ("can't block creatures with
// power 2 or less", Sidar Kondo of Jamuraa's), as before #8392's
// Config.ReadAttackerBars, seated as `heuristic-attackbarsblind`.
const VariantAttackBarsBlind = "attackbarsblind"

// AttackBarsBlindContestant is an arena name only.
const AttackBarsBlindContestant = string(tiers.Heuristic) + "-" + VariantAttackBarsBlind

// VariantOverkillUncapped charges PushLeastPower's overkill per point
// without a cap, as before #3615 judged38's Config.PushOverkillCapped,
// seated as `heuristic-overkilluncapped`.
const VariantOverkillUncapped = "overkilluncapped"

// OverkillUncappedContestant is an arena name only.
const OverkillUncappedContestant = string(tiers.Heuristic) + "-" + VariantOverkillUncapped

// VariantOppTopFlat leaves an ordered placement on top of an opponent's
// library unpriced, as before #3615 judged38's Config.OpponentTopWorst,
// seated as `heuristic-opptopflat`.
const VariantOppTopFlat = "opptopflat"

// OppTopFlatContestant is an arena name only.
const OppTopFlatContestant = string(tiers.Heuristic) + "-" + VariantOppTopFlat

// VariantLookAtTopFlat leaves a look_at_top order (Ponder, Index,
// Sensei's Divining Top, Spy Network) unpriced, as before #3615 data52's
// Config.PriceLookAtTop, so "leave the order alone" always wins. Seated
// as `heuristic-lookattopflat`.
const VariantLookAtTopFlat = "lookattopflat"

// LookAtTopFlatContestant is an arena name only.
const LookAtTopFlatContestant = string(tiers.Heuristic) + "-" + VariantLookAtTopFlat

// VariantCounterSummaryBlind reads an undeclared +1/+1 counter pick from
// its "put" wording only, as before Config.CounterPickReadsSummary (#3615
// judged31: Heliod, Sun-Crowned's counter on itself while it is not a
// creature), seated as `heuristic-countersummaryblind`.
const VariantCounterSummaryBlind = "countersummaryblind"

// CounterSummaryBlindContestant is an arena name only.
const CounterSummaryBlindContestant = string(tiers.Heuristic) + "-" + VariantCounterSummaryBlind

// VariantCounterEachBlind leaves an undeclared "+1/+1 counter on each of
// up to two target creatures" pick unread, as before
// Config.CounterPickReadsEachOf (#7431: Rishkar, Peema Renegade, Weftblade
// Enhancer, Miles Morales), seated as `heuristic-countereachblind`.
const VariantCounterEachBlind = "countereachblind"

// CounterEachBlindContestant is an arena name only.
const CounterEachBlindContestant = string(tiers.Heuristic) + "-" + VariantCounterEachBlind

// VariantBecomeCopyFlat prices a "becomes a copy of" pick among the bot's
// own permanents flat, as before #7315's Config.PriceBecomeCopyPicks
// (Sunfrill Imitator copying the first Dinosaur offered), seated as
// `heuristic-becomecopyflat`.
const VariantBecomeCopyFlat = "becomecopyflat"

// BecomeCopyFlatContestant is an arena name only.
const BecomeCopyFlatContestant = string(tiers.Heuristic) + "-" + VariantBecomeCopyFlat

// VariantMVAnimateFlat prices the pick of Karn, the Great Creator's +1
// ("becomes an artifact creature with power and toughness each equal to
// its mana value") as removal, as before judged32's
// Config.PriceManaValueAnimate, seated as `heuristic-mvanimateflat`.
const VariantMVAnimateFlat = "mvanimateflat"

// MVAnimateFlatContestant is an arena name only.
const MVAnimateFlatContestant = string(tiers.Heuristic) + "-" + VariantMVAnimateFlat

// VariantPutZeroBody prices a creature card put from hand whose body is
// all X counters (Walking Ballista) as its cast at X=0, as before
// judged32's Config.PutSeesZeroBody, seated as `heuristic-putzerobody`.
const VariantPutZeroBody = "putzerobody"

// PutZeroBodyContestant is an arena name only.
const PutZeroBodyContestant = string(tiers.Heuristic) + "-" + VariantPutZeroBody

// VariantNoShroudWindow keeps the instant bar on removal aimed at a
// creature an equip on the stack is about to give shroud or hexproof, as
// before #3615 judged33's Config.RemovalBeforeShroud, seated as
// `heuristic-noshroudwindow`.
const VariantNoShroudWindow = "noshroudwindow"

// NoShroudWindowContestant is an arena name only.
const NoShroudWindowContestant = string(tiers.Heuristic) + "-" + VariantNoShroudWindow

// VariantEquipLeavesFresh lets a haste Equipment move off a creature that
// entered this turn before the attack, as before #3615 judged33's
// Config.EquipKeepsFreshHaste, seated as `heuristic-equipleavesfresh`.
const VariantEquipLeavesFresh = "equipleavesfresh"

// EquipLeavesFreshContestant is an arena name only.
const EquipLeavesFreshContestant = string(tiers.Heuristic) + "-" + VariantEquipLeavesFresh

// VariantNinjaHoldOpen is today's heuristic holding a Ninja for ninjutsu only beside an attacker some opponent cannot block at all, as before #7352
// (Config.HoldNinjasPastBlockers false, #7352), seated as `heuristic-ninjaholdopen`.
const VariantNinjaHoldOpen = "ninjaholdopen"

// NinjaHoldOpenContestant is an arena name only.
const NinjaHoldOpenContestant = string(tiers.Heuristic) + "-" + VariantNinjaHoldOpen

// VariantDestroyReadsCost is today's heuristic reading a destroy row's cost as something it does to its pick, so a sacrifice cost keeps an indestructible pick priced, as before #3615 judged42
// (Config.DestroyLabelSkipsCost false), seated as `heuristic-destroyreadscost`.
const VariantDestroyReadsCost = "destroyreadscost"

// DestroyReadsCostContestant is an arena name only.
const DestroyReadsCostContestant = string(tiers.Heuristic) + "-" + VariantDestroyReadsCost

// VariantFreeCreatureSac is today's heuristic leaving a nontoken creature's own undeclared self-sacrifice row uncharged for the creature, as before #3615 judged42
// (Config.ChargeCreatureSelfSacrifice false), seated as `heuristic-freecreaturesac`.
const VariantFreeCreatureSac = "freecreaturesac"

// FreeCreatureSacContestant is an arena name only.
const FreeCreatureSacContestant = string(tiers.Heuristic) + "-" + VariantFreeCreatureSac

// VariantPreventShieldHarm is today's heuristic pricing a prevention shield's pick of an opponent's permanent as harm, as before #7448
// (Config.PreventShieldsHelpPick false, #7448), seated as `heuristic-preventshieldharm`.
const VariantPreventShieldHarm = "preventshieldharm"

// PreventShieldHarmContestant is an arena name only.
const PreventShieldHarmContestant = string(tiers.Heuristic) + "-" + VariantPreventShieldHarm

// VariantCasualtyNoCopy is today's heuristic pricing a casualty cast
// without the copy it makes, as before #7719 (Config.PriceCasualtyCopy
// false), seated as `heuristic-casualtynocopy`.
const VariantCasualtyNoCopy = "casualtynocopy"

// CasualtyNoCopyContestant is an arena name only.
const CasualtyNoCopyContestant = string(tiers.Heuristic) + "-" + VariantCasualtyNoCopy

// VariantFreeExileSelf is today's heuristic leaving a row that exiles its own source from the battlefield uncharged for that source, as before #3615 judged44
// (Config.ChargeExileSelf false, #3615 judged44), seated as `heuristic-freeexileself`.
const VariantFreeExileSelf = "freeexileself"

// FreeExileSelfContestant is an arena name only.
const FreeExileSelfContestant = string(tiers.Heuristic) + "-" + VariantFreeExileSelf

// VariantCounterBulletFlat is today's heuristic pricing a modal +1/+1 counter bullet's pick of an opponent's creature as removal, as before #7347
// (Config.CounterBulletIsGift false, #7347), seated as `heuristic-counterbulletflat`.
const VariantCounterBulletFlat = "counterbulletflat"

// CounterBulletFlatContestant is an arena name only.
const CounterBulletFlatContestant = string(tiers.Heuristic) + "-" + VariantCounterBulletFlat

// VariantClampTokenBody charges a token Skullclamp kills its whole body, as
// before #7364's Config.ClampCapsTokens, seated as `heuristic-clamptokenbody`.
const VariantClampTokenBody = "clamptokenbody"

// ClampTokenBodyContestant is an arena name only.
const ClampTokenBodyContestant = string(tiers.Heuristic) + "-" + VariantClampTokenBody

// VariantPlayerBulletDamage is today's heuristic pricing a modal bullet's helping player pick as damage at that player, as before #7451
// (Config.PlayerBulletHelpsPick false, #7451), seated as `heuristic-playerbulletdamage`.
const VariantPlayerBulletDamage = "playerbulletdamage"

// PlayerBulletDamageContestant is an arena name only.
const PlayerBulletDamageContestant = string(tiers.Heuristic) + "-" + VariantPlayerBulletDamage

// VariantTapXFlat prices Myr Battlesphere's tap-X pick flat, as before
// #7365's Config.PriceTapXHits, seated as `heuristic-tapxflat`.
const VariantTapXFlat = "tapxflat"

// TapXFlatContestant is an arena name only.
const TapXFlatContestant = string(tiers.Heuristic) + "-" + VariantTapXFlat

// VariantShockPaysBlind pays a shockland's life for a hand card whose spell
// has no target, as before #3615 judged36's Config.ShockPayNeedsTarget,
// seated as `heuristic-shockpaysblind`.
const VariantShockPaysBlind = "shockpaysblind"

// ShockPaysBlindContestant is an arena name only.
const ShockPaysBlindContestant = string(tiers.Heuristic) + "-" + VariantShockPaysBlind

// VariantReplacementListed is today's heuristic taking the listed order on a replacement-order prompt over damage modifiers, as before #7460
// (Config.OrderDamageReplacements false, #7460), seated as `heuristic-replacementlisted`.
const VariantReplacementListed = "replacementlisted"

// ReplacementListedContestant is an arena name only.
const ReplacementListedContestant = string(tiers.Heuristic) + "-" + VariantReplacementListed

// VariantKeepOneFlat prices a keep-one-of-each sweep (Liliana,
// Dreadhorde General's −9) as any partial sweep, half of every
// permanent, as before #3615 judged37's Config.PriceKeepOneOfEach,
// seated as `heuristic-keeponeflat`.
const VariantKeepOneFlat = "keeponeflat"

// KeepOneFlatContestant is an arena name only.
const KeepOneFlatContestant = string(tiers.Heuristic) + "-" + VariantKeepOneFlat

// VariantEquipAsCreature keeps the ordinary price of an equip by an
// Equipment that is itself a creature, which falls off at once (CR
// 301.5c), as before #3615 judged37's Config.IdleEquipWhileCreature,
// seated as `heuristic-equipascreature`.
const VariantEquipAsCreature = "equipascreature"

// EquipAsCreatureContestant is an arena name only.
const EquipAsCreatureContestant = string(tiers.Heuristic) + "-" + VariantEquipAsCreature

// VariantRaceKeepsExtras keeps every creature outside a committed race's
// swing home, as before #3615 judged40's Config.RaceSendsFreeExtras,
// seated as `heuristic-racekeepsextras`.
const VariantRaceKeepsExtras = "racekeepsextras"

// RaceKeepsExtrasContestant is an arena name only.
const RaceKeepsExtrasContestant = string(tiers.Heuristic) + "-" + VariantRaceKeepsExtras

// VariantZeroXDamage prices an X-damage row with no counters to pay X by
// its targets, as before #3615 judged40's Config.ZeroXDamageIsEmpty,
// seated as `heuristic-zeroxdamage`.
const VariantZeroXDamage = "zeroxdamage"

// ZeroXDamageContestant is an arena name only.
const ZeroXDamageContestant = string(tiers.Heuristic) + "-" + VariantZeroXDamage

// VariantDoomedCastBody prices a creature cast the bot's own entering
// damage kills as it enters as if its body stays, as before #3615
// judged44's Config.DoomedCastBodies (#7461), seated as
// `heuristic-doomedcastbody`.
const VariantDoomedCastBody = "doomedcastbody"

// DoomedCastBodyContestant is an arena name only.
const DoomedCastBodyContestant = string(tiers.Heuristic) + "-" + VariantDoomedCastBody

// VariantUntapUntapped is today's heuristic pricing an untap row's pick of a permanent already untapped at the flat activation price, as before #3615 judged39
// (Config.IdleUntapPicks false), seated as `heuristic-untapuntapped`.
const VariantUntapUntapped = "untapuntapped"

// UntapUntappedContestant is an arena name only.
const UntapUntappedContestant = string(tiers.Heuristic) + "-" + VariantUntapUntapped

// VariantCountPickFlat is today's heuristic pricing a "target opponent" pick whose X counts what that opponent controls at the ordinary target price, as
// before #3615 judged41 (Config.PickCountsTargetsPermanents false), seated as `heuristic-countpickflat`.
const VariantCountPickFlat = "countpickflat"

// CountPickFlatContestant is an arena name only.
const CountPickFlatContestant = string(tiers.Heuristic) + "-" + VariantCountPickFlat

// VariantModePickDamage is today's heuristic pricing an undeclared bullet's player pick on a modal row declared `value` as damage at that player, and not charging the bullet's own sacrifice, as before #7421
// (Config.UndeclaredModePicks false), seated as `heuristic-modepickdamage`.
const VariantModePickDamage = "modepickdamage"

// ModePickDamageContestant is an arena name only.
const ModePickDamageContestant = string(tiers.Heuristic) + "-" + VariantModePickDamage

// VariantPayUntapped is today's heuristic paying a "you may pay … to untap it?" while its permanent is already untapped, Mana Vault's upkeep {4}, as before #7425
// (Config.IdleUntapPayments false), seated as `heuristic-payuntapped`.
const VariantPayUntapped = "payuntapped"

// PayUntappedContestant is an arena name only.
const PayUntappedContestant = string(tiers.Heuristic) + "-" + VariantPayUntapped

// VariantHandSwapBlind is today's heuristic saying yes to every "exile your hand and draw N?", Wheel of Potential's six cards for three, as before #7530
// (Config.PriceHandSwaps false), seated as `heuristic-handswapblind`.
const VariantHandSwapBlind = "handswapblind"

// HandSwapBlindContestant is an arena name only.
const HandSwapBlindContestant = string(tiers.Heuristic) + "-" + VariantHandSwapBlind

// VariantFightBulletFlat prices a modal fight bullet's picks as before
// #7456's Config.PriceFightBullets: the bot's fighter at the flat
// own-permanent price and the other creature as removed, whatever the
// powers. Seated as `heuristic-fightbulletflat`.
const VariantFightBulletFlat = "fightbulletflat"

// FightBulletFlatContestant is an arena name only.
const FightBulletFlatContestant = string(tiers.Heuristic) + "-" + VariantFightBulletFlat

// VariantPutLandShare prices a land put from hand by the average its
// landfall rows pay over the bot's lands, as before #6764's
// Config.PutSeesLandSubtype. Seated as `heuristic-putlandshare`.
const VariantPutLandShare = "putlandshare"

// PutLandShareContestant is an arena name only.
const PutLandShareContestant = string(tiers.Heuristic) + "-" + VariantPutLandShare

// VariantTopUncastable orders the bot's own library top by the better card
// alone, castable or not, as before #6764's Config.LandOnTopOfUncastable.
// Seated as `heuristic-topuncastable`.
const VariantTopUncastable = "topuncastable"

// TopUncastableContestant is an arena name only.
const TopUncastableContestant = string(tiers.Heuristic) + "-" + VariantTopUncastable

// VariantStrandPick is today's heuristic casting Dire Fleet Daredevil
// whether or not the spell it exiles can still be paid for this turn, as
// before #7322 (Config.CastPickNeedsMana false), seated as
// `heuristic-strandpick`.
const VariantStrandPick = "strandpick"

// StrandPickContestant is an arena name only.
const StrandPickContestant = string(tiers.Heuristic) + "-" + VariantStrandPick

// VariantIdleCostsKept is today's heuristic charging for what nothing else of
// its own can use, as before #7150 (Config.IdleManaNow, CopyIdleTriggers and
// IdleEnergyFree false), seated as `heuristic-idlecostskept`.
const VariantIdleCostsKept = "idlecostskept"

// IdleCostsKeptContestant is an arena name only.
const IdleCostsKeptContestant = string(tiers.Heuristic) + "-" + VariantIdleCostsKept

// VariantLandBeforeDiscard is today's heuristic playing the land drop
// before a free ability that would discard the land for cards, as before
// #6765 (Config.DiscardLandBeforeDrop false), seated as
// `heuristic-landbeforediscard`.
const VariantLandBeforeDiscard = "landbeforediscard"

// LandBeforeDiscardContestant is an arena name only.
const LandBeforeDiscardContestant = string(tiers.Heuristic) + "-" + VariantLandBeforeDiscard

// VariantOldLandChoice is today's heuristic without #6765's which-land
// rules (land_choice.go and LandTwoTurnsMore: Config.LandDropXSinks,
// LandDropUnlockFirst, LandDropSubtypePays, IdleBounceLand,
// LandDropSpareAbility and LandTwoTurnsMore false), seated as
// `heuristic-oldlandchoice`.
const VariantOldLandChoice = "oldlandchoice"

// OldLandChoiceContestant is an arena name only.
const OldLandChoiceContestant = string(tiers.Heuristic) + "-" + VariantOldLandChoice

// VariantNoDrainGain is today's heuristic pricing a devotion drain without
// the life it gains the bot, as before #6699's Config.DrainGainsLife.
// Seated as `heuristic-nodraingain`.
const VariantNoDrainGain = "nodraingain"

// NoDrainGainContestant is an arena name only.
const NoDrainGainContestant = string(tiers.Heuristic) + "-" + VariantNoDrainGain

// VariantFreeReturnLife is today's heuristic with the life a trigger takes
// for the card it returns free, as before #6699's
// Config.PriceReturnLifeLoss. Seated as `heuristic-freereturnlife`.
const VariantFreeReturnLife = "freereturnlife"

// FreeReturnLifeContestant is an arena name only.
const FreeReturnLifeContestant = string(tiers.Heuristic) + "-" + VariantFreeReturnLife

// VariantTakesReanimationTarget is today's heuristic returning a creature
// card to hand whatever reanimation spell it holds, as before #6699's
// Config.KeepReanimationTarget. Seated as
// `heuristic-takesreanimationtarget`.
const VariantTakesReanimationTarget = "takesreanimationtarget"

// TakesReanimationTargetContestant is an arena name only.
const TakesReanimationTargetContestant = string(tiers.Heuristic) + "-" + VariantTakesReanimationTarget

// VariantNoReturnAftermath is today's heuristic with all three of #6699's
// return_aftermath.go switches off, for one head to head. Seated as
// `heuristic-noreturnaftermath`.
const VariantNoReturnAftermath = "noreturnaftermath"

// NoReturnAftermathContestant is an arena name only.
const NoReturnAftermathContestant = string(tiers.Heuristic) + "-" + VariantNoReturnAftermath

// VariantSpecialOverRamp is today's heuristic pricing a suspend, foretell or plot at its flat value over a mana source cast the mana can't pay beside it, Watcher of Hours suspended over Arcane Signet, as before judged46
// (Config.SpecialYieldsToRamp false), seated as `heuristic-specialoverramp`.
const VariantSpecialOverRamp = "specialoverramp"

// SpecialOverRampContestant is an arena name only.
const SpecialOverRampContestant = string(tiers.Heuristic) + "-" + VariantSpecialOverRamp

// VariantClashTop is today's heuristic leaving every card it reveals in a clash on top of its library, as before data51
// (Config.PriceClashKeep false), seated as `heuristic-clashtop`.
const VariantClashTop = "clashtop"

// ClashTopContestant is an arena name only.
const ClashTopContestant = string(tiers.Heuristic) + "-" + VariantClashTop

// VariantDestroyRestNone is today's heuristic keeping nothing from Duneblast's "choose up to one creature; destroy the rest", as before data51
// (Config.DestroyRestKeepsBest false), seated as `heuristic-destroyrestnone`.
const VariantDestroyRestNone = "destroyrestnone"

// DestroyRestNoneContestant is an arena name only.
const DestroyRestNoneContestant = string(tiers.Heuristic) + "-" + VariantDestroyRestNone

// VariantRockFundsNothing prices a late mana rock in a turn plan at its
// own price below zero even when the plan's other cast spends its mana
// this turn, as before #7484 (Config.PlanRockFundsSet false). Seated as
// `heuristic-rockfundsnothing`.
const VariantRockFundsNothing = "rockfundsnothing"

// RockFundsNothingContestant is an arena name only.
const RockFundsNothingContestant = string(tiers.Heuristic) + "-" + VariantRockFundsNothing

// VariantRaceKeepsForcers keeps an attacker outside a committed race's
// swing home even when it would force a block it survives at the race's
// seat, as before judged47's Config.RaceSendsForcingExtras (#7413).
// Seated as `heuristic-racekeepsforcers`.
const VariantRaceKeepsForcers = "racekeepsforcers"

// RaceKeepsForcersContestant is an arena name only.
const RaceKeepsForcersContestant = string(tiers.Heuristic) + "-" + VariantRaceKeepsForcers

// VariantNoSweepDrains is today's heuristic pricing a sweep without the opponents' death drains it sets off, as before #6712
// (Config.PriceSweepDrains false), seated as `heuristic-nosweepdrains`.
const VariantNoSweepDrains = "nosweepdrains"

// NoSweepDrainsContestant is an arena name only.
const NoSweepDrainsContestant = string(tiers.Heuristic) + "-" + VariantNoSweepDrains

// VariantNoSweepPlan is today's heuristic ordering its turn plan with a sweep as before #6710: a drawing creature cast before its own wipe, and a wipe put off by the two-turn rock comparison
// (Config.PlanKeepsSweeps false), seated as `heuristic-nosweepplan`.
const VariantNoSweepPlan = "nosweepplan"

// VariantRampBeforeSweep is today's heuristic keeping a ramp body before its own sweep even when the sweep is paid without it, as before #6722
// (Config.PlanSweepsPaidFirst false), seated as `heuristic-rampbeforesweep`.
const VariantRampBeforeSweep = "rampbeforesweep"

// RampBeforeSweepContestant is an arena name only.
const RampBeforeSweepContestant = string(tiers.Heuristic) + "-" + VariantRampBeforeSweep

// VariantSingleTargets is today's heuristic offered an "up to N targets" clause without its fullest set, as before #6716
// (Config.FullestTargetSets false), seated as `heuristic-singletargets`.
const VariantSingleTargets = "singletargets"

// SingleTargetsContestant is an arena name only.
const SingleTargetsContestant = string(tiers.Heuristic) + "-" + VariantSingleTargets

// VariantHeldCounterBlind is today's heuristic giving a beneficial pick's counter to a permanent that already has what it grants, Omo's second everything counter on the same land, as before #7536
// (Config.BeneficialSkipsHeldCounters false), seated as `heuristic-heldcounterblind`.
const VariantHeldCounterBlind = "heldcounterblind"

// HeldCounterBlindContestant is an arena name only.
const HeldCounterBlindContestant = string(tiers.Heuristic) + "-" + VariantHeldCounterBlind

// NoSweepPlanContestant is an arena name only.
const NoSweepPlanContestant = string(tiers.Heuristic) + "-" + VariantNoSweepPlan

// VariantFreeXLife is today's heuristic leaving the life a sweep's X pays (Toxic Deluge) free, as before #6711
// (Config.PriceXLifeSweeps false), seated as `heuristic-freexlife`.
const VariantFreeXLife = "freexlife"

// FreeXLifeContestant is an arena name only.
const FreeXLifeContestant = string(tiers.Heuristic) + "-" + VariantFreeXLife

// VariantFreeLife is today's heuristic pricing life paid as before #6713
// (Config.PriceLifeBuys false), seated as `heuristic-freelife`.
const VariantFreeLife = "freelife"

// FreeLifeContestant is an arena name only.
const FreeLifeContestant = string(tiers.Heuristic) + "-" + VariantFreeLife

// VariantFreeResolutionLife is today's heuristic leaving the life a
// spell's resolution takes free, as before #7056 and #7057
// (Config.PriceResolutionLife false), seated as
// `heuristic-freeresolutionlife`.
const VariantFreeResolutionLife = "freeresolutionlife"

// FreeResolutionLifeContestant is an arena name only.
const FreeResolutionLifeContestant = string(tiers.Heuristic) + "-" + VariantFreeResolutionLife

// VariantNoFreeBeforeHold is today's heuristic passing a main phase it
// holds mana in without its loyalty ability, as before #7060
// (Config.FreeBeforeHold false), seated as `heuristic-nofreebeforehold`.
const VariantNoFreeBeforeHold = "nofreebeforehold"

// NoFreeBeforeHoldContestant is an arena name only.
const NoFreeBeforeHoldContestant = string(tiers.Heuristic) + "-" + VariantNoFreeBeforeHold

// VariantNoActivatedPumps is today's heuristic leaving its own activated
// team pump, Purphoros's {2}{R}, out of the all-in kill check, as before
// #7058 (Config.ActivatedPumpsInKill false), seated as
// `heuristic-noactivatedpumps`.
const VariantNoActivatedPumps = "noactivatedpumps"

// NoActivatedPumpsContestant is an arena name only.
const NoActivatedPumpsContestant = string(tiers.Heuristic) + "-" + VariantNoActivatedPumps

// VariantFlatClassLevels is today's heuristic pricing a Class's level-up
// at the flat activation price, as before #7080
// (Config.PriceClassLevels false), seated as `heuristic-flatclasslevels`.
const VariantFlatClassLevels = "flatclasslevels"

// FlatClassLevelsContestant is an arena name only.
const FlatClassLevelsContestant = string(tiers.Heuristic) + "-" + VariantFlatClassLevels

// VariantNoClassEffects is today's heuristic leaving a Class level's
// one-shot trigger and team counters out of its level-up price and
// taking a priced level-up last as a mana sink, as before #7080's second
// slice (Config.PriceClassLevelEffects and ClassLevelsNotSinks false),
// seated as `heuristic-noclasseffects`.
const VariantNoClassEffects = "noclasseffects"

// NoClassEffectsContestant is an arena name only.
const NoClassEffectsContestant = string(tiers.Heuristic) + "-" + VariantNoClassEffects

// VariantNoClassCasts is today's heuristic leaving a Class level that
// fires on each spell its controller casts (Fires you_cast) at the flat
// level-up price, as before #7080's third slice
// (Config.PriceClassLevelCasts false), seated as
// `heuristic-noclasscasts`.
const VariantNoClassCasts = "noclasscasts"

// NoClassCastsContestant is an arena name only.
const NoClassCastsContestant = string(tiers.Heuristic) + "-" + VariantNoClassCasts

// VariantNoEnterRemoval is today's heuristic pricing a creature without
// its enters trigger's removal, as before #7040
// (Config.PriceEnterRemoval false), seated as `heuristic-noenterremoval`.
const VariantNoEnterRemoval = "noenterremoval"

// NoEnterRemovalContestant is an arena name only.
const NoEnterRemovalContestant = string(tiers.Heuristic) + "-" + VariantNoEnterRemoval

// VariantBlindPunishers prices an each-player draw (Folio of Fancies)
// without the life the bot's own per-draw punishers (Scrawling Crawler)
// take from the opponents, as before #6724's
// Config.PriceOwnDrawPunishers, seated as `heuristic-blindpunishers`.
const VariantBlindPunishers = "blindpunishers"

// BlindPunishersContestant is an arena name only.
const BlindPunishersContestant = string(tiers.Heuristic) + "-" + VariantBlindPunishers

// VariantFreeDamage is today's heuristic casting a symmetric upkeep
// damage engine as before #6793 (Config.PriceSymmetricDamage false),
// seated as `heuristic-freedamage`.
const VariantFreeDamage = "freedamage"

// FreeDamageContestant is an arena name only.
const FreeDamageContestant = string(tiers.Heuristic) + "-" + VariantFreeDamage

// VariantNoGrowth is today's heuristic pricing an opposing engine's board
// as it stands, without the growth a wipe or removal of it denies, as
// before #6658 (Config.PriceEngineGrowth false), seated as
// `heuristic-nogrowth`.
const VariantNoGrowth = "nogrowth"

// NoGrowthContestant is an arena name only.
const NoGrowthContestant = string(tiers.Heuristic) + "-" + VariantNoGrowth

// VariantNoOpposingYield is today's heuristic pricing an opposing engine
// as a removal target by its body, without what its declared firing rows
// yield, as before #6719's Config.PriceOpposingYield, seated as
// `heuristic-noopposingyield`.
const VariantNoOpposingYield = "noopposingyield"

// NoOpposingYieldContestant is an arena name only.
const NoOpposingYieldContestant = string(tiers.Heuristic) + "-" + VariantNoOpposingYield

// VariantBlockKillBody prices the attacker a block kills at its board
// value alone, without what its engine rows would yield, as before
// #7141's Config.BlockKillsYield, seated as `heuristic-blockkillbody`.
const VariantBlockKillBody = "blockkillbody"

// BlockKillBodyContestant is an arena name only.
const BlockKillBodyContestant = string(tiers.Heuristic) + "-" + VariantBlockKillBody

// VariantNoDrawEngines is today's heuristic without the draw engines'
// opponent_cast and opponent draws_at_power yield (Rhystic Study,
// Elemental Bond), as before #6719's Config.PriceDrawEngines, seated as
// `heuristic-nodrawengines`.
const VariantNoDrawEngines = "nodrawengines"

// NoDrawEnginesContestant is an arena name only.
const NoDrawEnginesContestant = string(tiers.Heuristic) + "-" + VariantNoDrawEngines

// VariantKeepDescent is today's heuristic pricing the removal of a
// symmetric upkeep damage engine on the table as any enchantment's, as
// before #6793's second slice (Config.AnswerSymmetricDamage false),
// seated as `heuristic-keepdescent`.
const VariantKeepDescent = "keepdescent"

// KeepDescentContestant is an arena name only.
const KeepDescentContestant = string(tiers.Heuristic) + "-" + VariantKeepDescent

// VariantNoProtectionEvasion is today's heuristic reading protection as
// damage prevention only, as before #6723's slice (Config.ProtectionEvasion
// false), seated as `heuristic-noprotectionevasion`.
const VariantNoProtectionEvasion = "noprotectionevasion"

// NoProtectionEvasionContestant is an arena name only.
const NoProtectionEvasionContestant = string(tiers.Heuristic) + "-" + VariantNoProtectionEvasion

// VariantNoLibraryClock is today's heuristic pricing its own draws
// without the cards left in its library, as before #6790
// (Config.PriceLibraryClock false), seated as `heuristic-nolibraryclock`.
const VariantNoLibraryClock = "nolibraryclock"

// NoLibraryClockContestant is an arena name only.
const NoLibraryClockContestant = string(tiers.Heuristic) + "-" + VariantNoLibraryClock

// VariantCastOnOwnStack is today's heuristic casting with only its own items on the stack, as before #6696
// (Config.CastWaitsForOwnStack false), seated as `heuristic-castonownstack`.
const VariantCastOnOwnStack = "castonownstack"

// CastOnOwnStackContestant is an arena name only.
const CastOnOwnStackContestant = string(tiers.Heuristic) + "-" + VariantCastOnOwnStack

// VariantCastOnOwnFetch is today's heuristic casting with only its own
// land search on the stack, a fetch land cracked first, as before #7015
// (Config.CastWaitsForOwnLandSearch false), seated as
// `heuristic-castonownfetch`.
const VariantCastOnOwnFetch = "castonownfetch"

// CastOnOwnFetchContestant is an arena name only.
const CastOnOwnFetchContestant = string(tiers.Heuristic) + "-" + VariantCastOnOwnFetch

// VariantUndeclaredCounters is today's heuristic pricing a +1/+1 counter
// pick declared neither Beneficial nor Harmful (Tenured Inkcaster) as
// removal, as before #7098 (Config.PriceUndeclaredCounterPicks false),
// seated as `heuristic-undeclaredcounters`.
const VariantUndeclaredCounters = "undeclaredcounters"

// UndeclaredCountersContestant is an arena name only.
const UndeclaredCountersContestant = string(tiers.Heuristic) + "-" + VariantUndeclaredCounters

// VariantLandPickCreatures is today's heuristic letting a creature land's
// creature value win a Beneficial land pick (Omo's everything counter on
// Forest Dryad), as before #7098's land slice
// (Config.BeneficialLandsSkipCreatures false), seated as
// `heuristic-landpickcreatures`.
const VariantLandPickCreatures = "landpickcreatures"

// LandPickCreaturesContestant is an arena name only.
const LandPickCreaturesContestant = string(tiers.Heuristic) + "-" + VariantLandPickCreatures

// VariantRestun is today's heuristic pricing a stun at an opposing
// creature already tapped and stunned as removal, as before #7099
// (Config.StunSkipsStunned false), seated as `heuristic-restun`.
const VariantRestun = "restun"

// RestunContestant is an arena name only.
const RestunContestant = string(tiers.Heuristic) + "-" + VariantRestun

// VariantNoCopyRetargets is today's heuristic pricing a copy's new target
// as a plain pick, as before #7099 (Config.PriceCopyRetargets false),
// seated as `heuristic-nocopyretargets`.
const VariantNoCopyRetargets = "nocopyretargets"

// NoCopyRetargetsContestant is an arena name only.
const NoCopyRetargetsContestant = string(tiers.Heuristic) + "-" + VariantNoCopyRetargets

// VariantKillFreeTax is today's heuristic counting every creature in an
// all-in swing whatever the defending seat's attack tax and whatever the
// window offers, as before #7121 (Config.KillPaysAttackTax false), seated
// as `heuristic-killfreetax`.
const VariantKillFreeTax = "killfreetax"

// KillFreeTaxContestant is an arena name only.
const KillFreeTaxContestant = string(tiers.Heuristic) + "-" + VariantKillFreeTax

// VariantSpendsBeforeTax is today's heuristic spending its mana before
// combat on whatever clears the bar while its swing kills a seat behind
// an attack tax, as before #7210 (Config.HoldTaxedKillMana false),
// seated as `heuristic-spendsbeforetax`.
const VariantSpendsBeforeTax = "spendsbeforetax"

// SpendsBeforeTaxContestant is an arena name only.
const SpendsBeforeTaxContestant = string(tiers.Heuristic) + "-" + VariantSpendsBeforeTax

// VariantSpendsBeforeSwing is today's heuristic spending, heads-up, the
// mana of a taxed attack that does not kill before combat whatever the
// attack is worth, as before #7210's second half
// (Config.HoldTaxedSwingMana false), seated as
// `heuristic-spendsbeforeswing`.
const VariantSpendsBeforeSwing = "spendsbeforeswing"

// SpendsBeforeSwingContestant is an arena name only.
const SpendsBeforeSwingContestant = string(tiers.Heuristic) + "-" + VariantSpendsBeforeSwing

// VariantSweepsFreeSaves is today's heuristic pricing a destroy or damage
// sweep it casts as if an opponent's free save (Selfless Spirit) kept
// nothing, as before #7123 (Config.SweepSeesFreeSaves false), seated as
// `heuristic-sweepsfreesaves`.
const VariantSweepsFreeSaves = "sweepsfreesaves"

// SweepsFreeSavesContestant is an arena name only.
const SweepsFreeSavesContestant = string(tiers.Heuristic) + "-" + VariantSweepsFreeSaves

// VariantDrawsPastNextTurn is today's heuristic pricing a draw that
// leaves its library short of the next turn's clock at nothing for the
// cards under the floor, as before #7174
// (Config.DrawsKeepNextTurn false), seated as
// `heuristic-drawspastnextturn`.
const VariantDrawsPastNextTurn = "drawspastnextturn"

// DrawsPastNextTurnContestant is an arena name only.
const DrawsPastNextTurnContestant = string(tiers.Heuristic) + "-" + VariantDrawsPastNextTurn

// VariantHasteStays is today's heuristic pricing a move of a haste
// Equipment onto a summoning-sick creature by that creature's lone attack
// (#7150's EquipHasteToFresh) instead of by the attack planner, as before
// #7207 (Config.MoveHasteByPlan false), seated as `heuristic-hastestays`.
const VariantHasteStays = "hastestays"

// HasteStaysContestant is an arena name only.
const HasteStaysContestant = string(tiers.Heuristic) + "-" + VariantHasteStays

// VariantHasteCommanderFlat is today's heuristic pricing the shield a
// haste Equipment's move takes off the commander at the same share as any
// creature's, as before #7283 (Config.HasteMoveGuardsCommander false),
// seated as `heuristic-hastecommanderflat`.
const VariantHasteCommanderFlat = "hastecommanderflat"

// HasteCommanderFlatContestant is an arena name only.
const HasteCommanderFlatContestant = string(tiers.Heuristic) + "-" + VariantHasteCommanderFlat

// VariantNoShrinkDeaths is today's heuristic not reading a creature a
// -N/-N kills as a death: no death drains charged, no price for what the
// victim's death makes and no credit for an attacker it removes, as before
// #7086's last slice (Config.ShrinksAreDeaths false), seated as
// `heuristic-noshrinkdeaths`.
const VariantNoShrinkDeaths = "noshrinkdeaths"

// NoShrinkDeathsContestant is an arena name only.
const NoShrinkDeathsContestant = string(tiers.Heuristic) + "-" + VariantNoShrinkDeaths

// VariantHasteMoveFree is today's heuristic not charging a haste
// Equipment's move the mana its equip costs, as before #7283
// (Config.HasteMovePaysMana false), seated as `heuristic-hastemovefree`.
const VariantHasteMoveFree = "hastemovefree"

// HasteMoveFreeContestant is an arena name only.
const HasteMoveFreeContestant = string(tiers.Heuristic) + "-" + VariantHasteMoveFree

// VariantNoCombatDoom is today's heuristic pricing a pick at an opposing
// creature that this combat's damage already kills as removal, as before
// #7099's combat slice (Config.PriceCombatDoom false), seated as
// `heuristic-nocombatdoom`.
const VariantNoCombatDoom = "nocombatdoom"

// NoCombatDoomContestant is an arena name only.
const NoCombatDoomContestant = string(tiers.Heuristic) + "-" + VariantNoCombatDoom

// VariantWholeSagas is today's heuristic pricing removal at an opposing
// Saga as a whole permanent whatever its lore, as before #6719's Saga
// slice (Config.PriceSagaChapters false), seated as `heuristic-wholesagas`.
const VariantWholeSagas = "wholesagas"

// WholeSagasContestant is an arena name only.
const WholeSagasContestant = string(tiers.Heuristic) + "-" + VariantWholeSagas

// VariantDrawsPastHorizon is today's heuristic pricing a card drawn past
// its hand at a quarter of a card however short its library is, and its
// landfall draws at a card each, as before #7124 (Config.DrawsKeepHorizon
// false), seated as `heuristic-drawspasthorizon`.
const VariantDrawsPastHorizon = "drawspasthorizon"

// DrawsPastHorizonContestant is an arena name only.
const DrawsPastHorizonContestant = string(tiers.Heuristic) + "-" + VariantDrawsPastHorizon

// VariantExilePlaysFlat is today's heuristic counting Valakut
// Exploration's exiled card as a card the library horizon loses, as
// before #7367 (Config.HorizonKeepsPlayableExile false), seated as
// `heuristic-exileplaysflat`.
const VariantExilePlaysFlat = "exileplaysflat"

// ExilePlaysFlatContestant is an arena name only.
const ExilePlaysFlatContestant = string(tiers.Heuristic) + "-" + VariantExilePlaysFlat

// VariantKillWipeFirst is today's heuristic casting a kill line's sweep of
// its own creatures in the order found and counting the swept creatures'
// cast payoffs for every spell after it, as before #6610's closeout1 slice
// (Config.KillWipeLast false), seated as `heuristic-killwipefirst`.
const VariantKillWipeFirst = "killwipefirst"

// KillWipeFirstContestant is an arena name only.
const KillWipeFirstContestant = string(tiers.Heuristic) + "-" + VariantKillWipeFirst

// VariantKrasisBody is today's heuristic pricing Hydroid Krasis's cast by
// its body alone, without the half-X draw its cast trigger declares, as
// before #7138 (Config.PriceHalfXDraws false), seated as
// `heuristic-krasisbody`.
const VariantKrasisBody = "krasisbody"

// KrasisBodyContestant is an arena name only.
const KrasisBodyContestant = string(tiers.Heuristic) + "-" + VariantKrasisBody

// VariantLandUntapsAsRemoval is today's heuristic pricing an ability that
// untaps target lands (Magus of the Candelabra) at the flat activation
// price with its opposing land picks as removal, as before #7134
// (Config.PriceLandUntaps false), seated as
// `heuristic-landuntapsasremoval`.
const VariantLandUntapsAsRemoval = "landuntapsasremoval"

// LandUntapsAsRemovalContestant is an arena name only.
const LandUntapsAsRemovalContestant = string(tiers.Heuristic) + "-" + VariantLandUntapsAsRemoval

// VariantNoLandRefunds is today's heuristic planning a turn as if a spell
// that untaps lands (Frantic Search) gave no mana back, as before #6767
// (Config.PlanLandRefunds false), seated as `heuristic-nolandrefunds`.
const VariantNoLandRefunds = "nolandrefunds"

// NoLandRefundsContestant is an arena name only.
const NoLandRefundsContestant = string(tiers.Heuristic) + "-" + VariantNoLandRefunds

// VariantNoPayoffEngines is today's heuristic pricing removal at an
// opposing creature-enter or cast payoff, Purphoros or Guttersnipe, by its
// body alone, as before #7211 (Config.PriceOpposingPayoffs
// false), seated as `heuristic-nopayoffengines`.
const VariantNoPayoffEngines = "nopayoffengines"

// NoPayoffEnginesContestant is an arena name only.
const NoPayoffEnginesContestant = string(tiers.Heuristic) + "-" + VariantNoPayoffEngines

// VariantCommanderCap is today's heuristic capping removal at an
// opposing commander at its tax and one turn of its combat power, whatever
// engine it is, as before #7212 (Config.CommanderCapYield false), seated
// as `heuristic-commandercap`.
const VariantCommanderCap = "commandercap"

// CommanderCapContestant is an arena name only.
const CommanderCapContestant = string(tiers.Heuristic) + "-" + VariantCommanderCap

// VariantCounterOffersFree is today's heuristic pricing an opponent's counter
// offer whose rider bars its attacks at that opponent (Orzhov Advokist,
// Noble Heritage) by the counters alone (Config.CounterOfferBarsAttacks
// false), seated as `heuristic-counteroffersfree`.
const VariantCounterOffersFree = "counteroffersfree"

// CounterOffersFreeContestant is an arena name only.
const CounterOffersFreeContestant = string(tiers.Heuristic) + "-" + VariantCounterOffersFree

// VariantGrantsAnywhere is today's heuristic pricing a pump or evasion grant
// by its attack at every seat, whether or not its creature can attack there
// once the grant is paid (Config.GrantsNeedAnAttack false), seated as
// `heuristic-grantsanywhere`.
const VariantGrantsAnywhere = "grantsanywhere"

// GrantsAnywhereContestant is an arena name only.
const GrantsAnywhereContestant = string(tiers.Heuristic) + "-" + VariantGrantsAnywhere

// VariantFlatCounters is today's heuristic pricing a counter without
// what it saves, as before #6717 (Config.PriceCounterSaves false),
// seated as `heuristic-flatcounters`.
const VariantFlatCounters = "flatcounters"

// FlatCountersContestant is an arena name only.
const FlatCountersContestant = string(tiers.Heuristic) + "-" + VariantFlatCounters

// VariantNoPairBlocks is today's heuristic declaring one blocker at a
// time without the double block that kills, as before #6701
// (Config.BlockPairKills false), seated as `heuristic-nopairblocks`.
const VariantNoPairBlocks = "nopairblocks"

// NoPairBlocksContestant is an arena name only.
const NoPairBlocksContestant = string(tiers.Heuristic) + "-" + VariantNoPairBlocks

// VariantNoBlockPunish is today's heuristic blocking to kill without the
// attacking player's death triggers, as before #6701
// (Config.BlockDeathPunish false), seated as `heuristic-noblockpunish`.
const VariantNoBlockPunish = "noblockpunish"

// NoBlockPunishContestant is an arena name only.
const NoBlockPunishContestant = string(tiers.Heuristic) + "-" + VariantNoBlockPunish

// VariantNoBlockCosts is today's heuristic blocking without #6797's
// trade costs (Config.BlockTradeCosts false), seated as
// `heuristic-noblockcosts`.
const VariantNoBlockCosts = "noblockcosts"

// NoBlockCostsContestant is an arena name only.
const NoBlockCostsContestant = string(tiers.Heuristic) + "-" + VariantNoBlockCosts

// VariantNoBlockCredits is today's heuristic blocking without #6796's
// commander damage and the blocker's own death value
// (Config.BlockDeathCredits and Config.BlockCommanderDamage false),
// seated as `heuristic-noblockcredits`.
const VariantNoBlockCredits = "noblockcredits"

// NoBlockCreditsContestant is an arena name only.
const NoBlockCreditsContestant = string(tiers.Heuristic) + "-" + VariantNoBlockCredits

// VariantNoBlockPick is today's heuristic without #6899's two block
// picks: a block in front of an attacker at its own planeswalker priced
// by life, and the first half of a double block in move order
// (Config.BlockSavesWalkers and Config.BlockPairLeadsBest false), seated
// as `heuristic-noblockpick`.
const VariantNoBlockPick = "noblockpick"

// NoBlockPickContestant is an arena name only.
const NoBlockPickContestant = string(tiers.Heuristic) + "-" + VariantNoBlockPick

// VariantNoBlockSaves is today's heuristic pricing a block's kill of an
// attacker its controller can save for free (Selfless Spirit) at the
// whole kill, as before #6701's last window (Config.BlockKillSaves
// false), seated as `heuristic-noblocksaves`.
const VariantNoBlockSaves = "noblocksaves"

// NoBlockSavesContestant is an arena name only.
const NoBlockSavesContestant = string(tiers.Heuristic) + "-" + VariantNoBlockSaves

// VariantNoDrawLadder is today's heuristic holding an X draw for the end
// step at its largest X alone, as before #6770 (Config.EndStepDrawLadder
// false), seated as `heuristic-nodrawladder`.
const VariantNoDrawLadder = "nodrawladder"

// NoDrawLadderContestant is an arena name only.
const NoDrawLadderContestant = string(tiers.Heuristic) + "-" + VariantNoDrawLadder

// VariantNoEOTDrawRoom is today's heuristic pricing a draw held for the
// end step before its turn as if its cards met this turn's cleanup, as
// before #6770's room (Config.EndStepDrawRoom false), seated as
// `heuristic-noeotdrawroom`.
const VariantNoEOTDrawRoom = "noeotdrawroom"

// NoEOTDrawRoomContestant is an arena name only.
const NoEOTDrawRoomContestant = string(tiers.Heuristic) + "-" + VariantNoEOTDrawRoom

// VariantNoKillGuard is today's heuristic holding a counterspell at its
// ordinary share while its next swing already kills the one opponent
// left, as before #6770's kill guard (Config.CounterGuardsKill false),
// seated as `heuristic-nokillguard`.
const VariantNoKillGuard = "nokillguard"

// NoKillGuardContestant is an arena name only.
const NoKillGuardContestant = string(tiers.Heuristic) + "-" + VariantNoKillGuard

// VariantNoLifeGuard is today's heuristic holding a counterspell at its
// ordinary share while an opponent's next creature kills it through that
// opponent's creature-enter payoffs, as before #6770's life guard
// (Config.CounterGuardsLife false), seated as `heuristic-nolifeguard`.
const VariantNoLifeGuard = "nolifeguard"

// NoLifeGuardContestant is an arena name only.
const NoLifeGuardContestant = string(tiers.Heuristic) + "-" + VariantNoLifeGuard

// VariantNoEdictEngines is today's heuristic pricing a counter at an
// opponent's Grave Pact by the enchantment's body, as before #6696's
// edict-engine price (Config.PriceEdictEngines false), seated as
// `heuristic-noedictengines`.
const VariantNoEdictEngines = "noedictengines"

// NoEdictEnginesContestant is an arena name only.
const NoEdictEnginesContestant = string(tiers.Heuristic) + "-" + VariantNoEdictEngines

// VariantPumpCountersFlat is today's heuristic pricing a counter at an
// opponent's team pump (Overrun) or reanimation spell (Dread Return) at
// its mana value, as before #7203 (Config.CounterTeamPumps and
// Config.CounterReanimations false), seated as
// `heuristic-pumpcountersflat`.
const VariantPumpCountersFlat = "pumpcountersflat"

// PumpCountersFlatContestant is an arena name only.
const PumpCountersFlatContestant = string(tiers.Heuristic) + "-" + VariantPumpCountersFlat

// VariantNoSalvage is today's heuristic pricing removal with a return
// (Pongify) at its own permanent at the permanent lost even when an
// opponent's removal on the stack already takes it, as before #7206
// (Config.SalvageDoomedOwn false), seated as `heuristic-nosalvage`.
const VariantNoSalvage = "nosalvage"

// NoSalvageContestant is an arena name only.
const NoSalvageContestant = string(tiers.Heuristic) + "-" + VariantNoSalvage

// VariantSalvageOverAnswer is today's heuristic salvaging its own
// commander an opponent's removal on the stack takes (Pongify at it) even
// while it holds a counter castable at that removal, as before #7324
// (Config.SalvageYieldsToOwnAnswer false), seated as
// `heuristic-salvageoveranswer`.
const VariantSalvageOverAnswer = "salvageoveranswer"

// SalvageOverAnswerContestant is an arena name only.
const SalvageOverAnswerContestant = string(tiers.Heuristic) + "-" + VariantSalvageOverAnswer

// VariantRocksNoLand is today's heuristic keeping a land in hand at the
// discard floor beside a mana rock its sources cast, as before #6768's
// Frantic Search slice (Config.RockCoversLand false), seated as
// `heuristic-rocksnoland`.
const VariantRocksNoLand = "rocksnoland"

// RocksNoLandContestant is an arena name only.
const RocksNoLandContestant = string(tiers.Heuristic) + "-" + VariantRocksNoLand

// VariantNoAttackBounceHold is today's heuristic keeping no mana open for
// an attackers-only sweep (Aetherize) against a lethal attack, as before
// #6770 (Config.HoldAttackBounce false), seated as
// `heuristic-noattackbouncehold`.
const VariantNoAttackBounceHold = "noattackbouncehold"

// NoAttackBounceHoldContestant is an arena name only.
const NoAttackBounceHoldContestant = string(tiers.Heuristic) + "-" + VariantNoAttackBounceHold

// VariantNoNextAttack is today's heuristic pricing a spare token's chump
// without #6791's next attack (Config.BlockNextAttack false), seated as
// `heuristic-nonextattack`.
const VariantNoNextAttack = "nonextattack"

// NoNextAttackContestant is an arena name only.
const NoNextAttackContestant = string(tiers.Heuristic) + "-" + VariantNoNextAttack

// VariantNoHalvingHits is today's heuristic blind, when it blocks, to the
// half of its life a Shredder's hit takes (Config.BlockHalvingHits
// false), seated as `heuristic-nohalvinghits` (#6791).
const VariantNoHalvingHits = "nohalvinghits"

// NoHalvingHitsContestant is an arena name only.
const NoHalvingHitsContestant = string(tiers.Heuristic) + "-" + VariantNoHalvingHits

// VariantChumpUnderFog is today's heuristic chumping lethal damage that
// a Fog it holds would prevent (Config.BlockHeldFog false), seated as
// `heuristic-chumpunderfog` (#3615 blocks1).
const VariantChumpUnderFog = "chumpunderfog"

// ChumpUnderFogContestant is an arena name only.
const ChumpUnderFogContestant = string(tiers.Heuristic) + "-" + VariantChumpUnderFog

// VariantFogIgnoresCantCast counts a held Fog stamped `cant_cast` as one
// the bot can cast, so it skips the chump the Fog would make needless, as
// before #3615 judged25's Config.HeldFogReadsCantCast (#7252), seated as
// `heuristic-fogignorescantcast`.
const VariantFogIgnoresCantCast = "fogignorescantcast"

// FogIgnoresCantCastContestant is an arena name only.
const FogIgnoresCantCastContestant = string(tiers.Heuristic) + "-" + VariantFogIgnoresCantCast

// VariantBlockOneHit is today's heuristic counting a double striker's
// damage once when it blocks (Config.BlockDoubleStrike false), seated as
// `heuristic-blockonehit` (#3615 blocks1).
const VariantBlockOneHit = "blockonehit"

// BlockOneHitContestant is an arena name only.
const BlockOneHitContestant = string(tiers.Heuristic) + "-" + VariantBlockOneHit

// VariantBlockIgnoresPoison is today's heuristic pricing a block in life
// only, blind to the toxic and infect poison it stops
// (Config.BlockToxicPoison false), seated as
// `heuristic-blockignorespoison` (#7142).
const VariantBlockIgnoresPoison = "blockignorespoison"

// BlockIgnoresPoisonContestant is an arena name only.
const BlockIgnoresPoisonContestant = string(tiers.Heuristic) + "-" + VariantBlockIgnoresPoison

// VariantBlockExactKills is today's heuristic leaving a gang kill with
// no damage to spare as it is (Config.BlockSpareKill false), seated as
// `heuristic-blockexactkills` (#7142).
const VariantBlockExactKills = "blockexactkills"

// BlockExactKillsContestant is an arena name only.
const BlockExactKillsContestant = string(tiers.Heuristic) + "-" + VariantBlockExactKills

// VariantBlockSpendsAny is today's heuristic letting an attacker kill the
// most combat value among its blockers and chumping with whichever
// creature scores best alone (Config.BlockSpendsCheapest false), seated
// as `heuristic-blockspendsany` (#7140).
const VariantBlockSpendsAny = "blockspendsany"

// BlockSpendsAnyContestant is an arena name only.
const BlockSpendsAnyContestant = string(tiers.Heuristic) + "-" + VariantBlockSpendsAny

// VariantBlockTrickAnyway is today's heuristic charging a free block the
// trick risk and a lifelink blocker nothing for its gain
// (Config.BlockFreeSurvivors false), seated as
// `heuristic-blocktrickanyway` (#7235).
const VariantBlockTrickAnyway = "blocktrickanyway"

// BlockTrickAnywayContestant is an arena name only.
const BlockTrickAnywayContestant = string(tiers.Heuristic) + "-" + VariantBlockTrickAnyway

// VariantBlockOwnAmps is today's heuristic reading every creature's power
// as its damage in a block, blind to its own damage bonuses and to
// Gisela's halving (Config.BlockOwnDamageBonus false), seated as
// `heuristic-blockownamps` (#7141).
const VariantBlockOwnAmps = "blockownamps"

// BlockOwnAmpsContestant is an arena name only.
const BlockOwnAmpsContestant = string(tiers.Heuristic) + "-" + VariantBlockOwnAmps

// VariantBlockFreeGang is today's heuristic scoring each step of a gang
// block on its own, so free deaths under its own payoffs never build up
// to a kill (Config.BlockFreeGangKills false), seated as
// `heuristic-blockfreegang` (#7141).
const VariantBlockFreeGang = "blockfreegang"

// BlockFreeGangContestant is an arena name only.
const BlockFreeGangContestant = string(tiers.Heuristic) + "-" + VariantBlockFreeGang

// VariantNoSourceGrowth is today's heuristic blind to a death_payoff
// row's SourceCounters (Elenda's growth) in a block and in its own death
// payoffs (Config.BlockSourceGrowth false), seated as
// `heuristic-nosourcegrowth` (#7141).
const VariantNoSourceGrowth = "nosourcegrowth"

// NoSourceGrowthContestant is an arena name only.
const NoSourceGrowthContestant = string(tiers.Heuristic) + "-" + VariantNoSourceGrowth

// VariantBlockIgnoresSelfSave is today's heuristic crediting a block the
// whole kill of an attacker that can save itself for free (Yahenni's
// "Sacrifice another creature: indestructible"), as before #7477
// (Config.BlockSelfSaves false), seated as
// `heuristic-blockignoresselfsave`.
const VariantBlockIgnoresSelfSave = "blockignoresselfsave"

// BlockIgnoresSelfSaveContestant is an arena name only.
const BlockIgnoresSelfSaveContestant = string(tiers.Heuristic) + "-" + VariantBlockIgnoresSelfSave

// VariantFixedLife is today's heuristic reading its life bars
// (BlockChumpLife, DangerLife and the floors pegged to them) as absolute
// totals tuned for 40 life, whatever the table started on
// (Config.ScaleLifeToStart false), seated as `heuristic-fixedlife`
// (#7192).
const VariantFixedLife = "fixedlife"

// FixedLifeContestant is an arena name only.
const FixedLifeContestant = string(tiers.Heuristic) + "-" + VariantFixedLife

// VariantFixedReserve is today's heuristic keeping a body home under
// ReserveLife (25) whatever the table started on
// (Config.ScaleReserveLife false), seated as `heuristic-fixedreserve`
// (#7192).
const VariantFixedReserve = "fixedreserve"

// FixedReserveContestant is an arena name only.
const FixedReserveContestant = string(tiers.Heuristic) + "-" + VariantFixedReserve

// VariantNoCombatGrants is today's heuristic pricing a protection grant
// only against the stack, as before #6637 (Config.GrantCombatSaves
// false), seated as `heuristic-nocombatgrants`.
const VariantNoCombatGrants = "nocombatgrants"

// NoCombatGrantsContestant is an arena name only.
const NoCombatGrantsContestant = string(tiers.Heuristic) + "-" + VariantNoCombatGrants

// VariantNoTapKeep is today's heuristic pricing a tap cost without the
// blockers it taps (#6791, Config.TapKeepsBlockers false), seated as
// `heuristic-notapkeep`.
const VariantNoTapKeep = "notapkeep"

// NoTapKeepContestant is an arena name only.
const NoTapKeepContestant = string(tiers.Heuristic) + "-" + VariantNoTapKeep

// VariantNoPowerSweeps is today's heuristic reading Elspeth, Sun's Champion's −3 as every creature, partially,
// as before #6788 (Config.PricePowerSweeps false), seated as `heuristic-nopowersweeps`.
const VariantNoPowerSweeps = "nopowersweeps"

// NoPowerSweepsContestant is an arena name only.
const NoPowerSweepsContestant = string(tiers.Heuristic) + "-" + VariantNoPowerSweeps

// VariantNoOneShotCasts is today's heuristic charging a one-shot permanent's cast the card in hand, as before
// #6666 (Config.PriceOneShotCasts false), seated as `heuristic-nooneshotcasts`.
const VariantNoOneShotCasts = "nooneshotcasts"

// NoOneShotCastsContestant is an arena name only.
const NoOneShotCastsContestant = string(tiers.Heuristic) + "-" + VariantNoOneShotCasts

// VariantWalkerMisuse is today's heuristic looting away a card it could cast first and pricing a phase-out as
// removal, as before #6788's second slice (Config.CastBeforeLoot and Config.PricePhaseOut false), seated as
// `heuristic-walkermisuse`.
const VariantWalkerMisuse = "walkermisuse"

// WalkerMisuseContestant is an arena name only.
const WalkerMisuseContestant = string(tiers.Heuristic) + "-" + VariantWalkerMisuse

// VariantNoCopies is today's heuristic pricing a copy of its own spell as a counter of it and a copy of an
// ability at nothing, as before #6758 (Config.PriceCopies false), seated as `heuristic-nocopies`.
const VariantNoCopies = "nocopies"

// NoCopiesContestant is an arena name only.
const NoCopiesContestant = string(tiers.Heuristic) + "-" + VariantNoCopies

// VariantFullSurvive is today's heuristic pricing a survive row on its own creature at the whole creature even for a
// keyword counter it already has or against an exile sweep, as before #6789 (Config.SurviveSavesByThreat false), seated as `heuristic-fullsurvive`.
const VariantFullSurvive = "fullsurvive"

// FullSurviveContestant is an arena name only.
const FullSurviveContestant = string(tiers.Heuristic) + "-" + VariantFullSurvive

// VariantNoBlockGrowth is today's heuristic with #6899's block growth price off (Config.BlockDeathGrowth false), seated as `heuristic-noblockgrowth`.
const VariantNoBlockGrowth = "noblockgrowth"

// NoBlockGrowthContestant is an arena name only.
const NoBlockGrowthContestant = string(tiers.Heuristic) + "-" + VariantNoBlockGrowth

// VariantFlatChoices is today's heuristic with #6901's choice prices off (Config.SacrificeDiesCredit, DamageByKills and FoodByLife false), seated as `heuristic-flatchoices`.
const VariantFlatChoices = "flatchoices"

// FlatChoicesContestant is an arena name only.
const FlatChoicesContestant = string(tiers.Heuristic) + "-" + VariantFlatChoices

// VariantLandTypeFirst is today's heuristic answering March from Velis
// Vel's "choose a nonbasic land type" with the first type offered, as
// before #7442's Config.LandTypePickCountsOwn, seated as
// `heuristic-landtypefirst`.
const VariantLandTypeFirst = "landtypefirst"

// LandTypeFirstContestant is an arena name only.
const LandTypeFirstContestant = string(tiers.Heuristic) + "-" + VariantLandTypeFirst

// VariantFlatDefenders is today's heuristic with #6897's attack-target prices off (Config.AttackUltimates and Config.UntaxedFocus false), seated as `heuristic-flatdefenders`.
const VariantFlatDefenders = "flatdefenders"

// FlatDefendersContestant is an arena name only.
const FlatDefendersContestant = string(tiers.Heuristic) + "-" + VariantFlatDefenders

// VariantIgnoreWard is today's heuristic pricing a trigger's pick of a ward permanent it cannot pay for, and a suspect or goad, as removal, as before #6896 (Config.PriceUnpaidWard false), seated as `heuristic-ignoreward`.
const VariantIgnoreWard = "ignoreward"

// IgnoreWardContestant is an arena name only.
const IgnoreWardContestant = string(tiers.Heuristic) + "-" + VariantIgnoreWard

// VariantWardFloor is today's heuristic declining a ward's life below the
// life floor even when the removal it guards keeps the bot alive through
// the combat at it (Config.WardPaysToSurvive false), seated as
// `heuristic-wardfloor` (#7168).
const VariantWardFloor = "wardfloor"

// WardFloorContestant is an arena name only.
const WardFloorContestant = string(tiers.Heuristic) + "-" + VariantWardFloor

// VariantPureShields is today's heuristic pricing as a shield only a spell
// that declares nothing but defensive answers, so Take the Bait and Druid's
// Deliverance keep the flat cast price (Config.ShieldsWithExtras false),
// seated as `heuristic-pureshields` (#7169).
const VariantPureShields = "pureshields"

// PureShieldsContestant is an arena name only.
const PureShieldsContestant = string(tiers.Heuristic) + "-" + VariantPureShields

// VariantBlindFaceDownWard is today's heuristic reading no ward on a face-down disguised or cloaked permanent, as before #7099's ward slice (Config.FaceDownWard false), seated as `heuristic-blindfacedownward`.
const VariantBlindFaceDownWard = "blindfacedownward"

// BlindFaceDownWardContestant is an arena name only.
const BlindFaceDownWardContestant = string(tiers.Heuristic) + "-" + VariantBlindFaceDownWard

// VariantFlatOwnPicks is today's heuristic pricing a trigger's pick among its own creatures flat, the first listed winning, as before #6895 (Config.PriceOwnPickGain false), seated as `heuristic-flatownpicks`.
const VariantFlatOwnPicks = "flatownpicks"

// FlatOwnPicksContestant is an arena name only.
const FlatOwnPicksContestant = string(tiers.Heuristic) + "-" + VariantFlatOwnPicks

// VariantOwnSeatFirst is today's heuristic ranking its own seat by its threat among a spell's targets and keeping a kill piece that damages its own face, as before #6848
// (Config.OwnSeatLast false), seated as `heuristic-ownseatfirst`.
const VariantOwnSeatFirst = "ownseatfirst"

// OwnSeatFirstContestant is an arena name only.
const OwnSeatFirstContestant = string(tiers.Heuristic) + "-" + VariantOwnSeatFirst

// VariantBareModes is today's heuristic pricing a modal removal mode with no purpose of its own at its own permanent at the flat OwnPermanentTarget, as before #6849
// (Config.BareModesRemove false), seated as `heuristic-baremodes`.
const VariantBareModes = "baremodes"

// BareModesContestant is an arena name only.
const BareModesContestant = string(tiers.Heuristic) + "-" + VariantBareModes

// VariantNoExiledSacrifice is today's heuristic reading an opponent's exile of its creature as any removal, and passing an Altar's sacrifice in response, as before #6850
// (Config.SacrificeExiledAnyway false), seated as `heuristic-noexiledsacrifice`.
const VariantNoExiledSacrifice = "noexiledsacrifice"

// VariantNoExiledTriggers is today's heuristic reading only spells and activations for an exile of its creature, not a trigger such as Oblivion Ring's (Config.SacrificeExiledTriggers false, #6850), seated as `heuristic-noexiledtriggers`.
const VariantNoExiledTriggers = "noexiledtriggers"

// NoExiledTriggersContestant is an arena name only.
const NoExiledTriggersContestant = string(tiers.Heuristic) + "-" + VariantNoExiledTriggers

// NoExiledSacrificeContestant is an arena name only.
const NoExiledSacrificeContestant = string(tiers.Heuristic) + "-" + VariantNoExiledSacrifice

// VariantNoPingPrice is today's heuristic counting Hellrider's pings toward a kill only, not in the price of a swing that kills nobody, as before #6868
// (Config.PriceAttackPings false), seated as `heuristic-nopingprice`.
const VariantNoPingPrice = "nopingprice"

// NoPingPriceContestant is an arena name only.
const NoPingPriceContestant = string(tiers.Heuristic) + "-" + VariantNoPingPrice

// VariantNoSaddleAttacks is today's heuristic pricing a saddle at the flat activation price, as before #6851
// (Config.PriceSaddleAttacks false), seated as `heuristic-nosaddleattacks`.
const VariantNoSaddleAttacks = "nosaddleattacks"

// NoSaddleAttacksContestant is an arena name only.
const NoSaddleAttacksContestant = string(tiers.Heuristic) + "-" + VariantNoSaddleAttacks

// VariantNoOpenFree is today's heuristic holding an attack at a seat with nothing that can block it to PassThreshold,
// as before #6795 (Config.AttackOpenFree false), seated as `heuristic-noopenfree`.
const VariantNoOpenFree = "noopenfree"

// NoOpenFreeContestant is an arena name only.
const NoOpenFreeContestant = string(tiers.Heuristic) + "-" + VariantNoOpenFree

// VariantNoBounceOff is today's heuristic pricing an attack that bounces off a blocker at nothing, its attack triggers
// uncounted, as before #6795's bounce-off price (Config.AttackBounceOff false), seated as `heuristic-nobounceoff`.
const VariantNoBounceOff = "nobounceoff"

// NoBounceOffContestant is an arena name only.
const NoBounceOffContestant = string(tiers.Heuristic) + "-" + VariantNoBounceOff

// VariantCrownBlind is today's heuristic attacking without reading who holds the monarch or the initiative, as before
// #7225 (Config.AttackForCrown false), seated as `heuristic-crownblind`.
const VariantCrownBlind = "crownblind"

// CrownBlindContestant is an arena name only.
const CrownBlindContestant = string(tiers.Heuristic) + "-" + VariantCrownBlind

// VariantCrownUnguarded is today's heuristic blocking without the monarch or the initiative it keeps, as before #7226
// (Config.BlockForCrown false), seated as `heuristic-crownunguarded`.
const VariantCrownUnguarded = "crownunguarded"

// CrownUnguardedContestant is an arena name only.
const CrownUnguardedContestant = string(tiers.Heuristic) + "-" + VariantCrownUnguarded

// VariantInstantCounterBar is today's heuristic holding a counter at a spell aimed at it to InstantThreshold, as before
// #6657's bar (Config.CounterBarAtMe false), seated as `heuristic-instantcounterbar`.
const VariantInstantCounterBar = "instantcounterbar"

// InstantCounterBarContestant is an arena name only.
const InstantCounterBarContestant = string(tiers.Heuristic) + "-" + VariantInstantCounterBar

// VariantNoNinjutsu is today's heuristic pricing a ninjutsu row at the flat ActivateBase, as before #6808
// (Config.PriceNinjutsu false), seated as `heuristic-noninjutsu`.
const VariantNoNinjutsu = "noninjutsu"

// NoNinjutsuContestant is an arena name only.
const NoNinjutsuContestant = string(tiers.Heuristic) + "-" + VariantNoNinjutsu

// VariantFlatGraveyard is today's heuristic pricing a graveyard row that
// returns its card (encore, unearth, Skeleton Crew) at the flat
// ActivateBase, as before #7009 (Config.PriceGraveyardReturns false),
// seated as `heuristic-flatgraveyard`.
const VariantFlatGraveyard = "flatgraveyard"

// FlatGraveyardContestant is an arena name only.
const FlatGraveyardContestant = string(tiers.Heuristic) + "-" + VariantFlatGraveyard

// VariantFlatPrecons3 is today's heuristic without the precon rows
// #3615's third precon sweep priced (#7010: Config.PriceMonstrosityX
// false; Config.PriceEdictRows and Config.OneShotCountersNotSinks false),
// seated as `heuristic-flatprecons3`.
const VariantFlatPrecons3 = "flatprecons3"

// FlatPrecons3Contestant is an arena name only.
const FlatPrecons3Contestant = string(tiers.Heuristic) + "-" + VariantFlatPrecons3

// VariantFreeGrantedSacrifice is today's heuristic leaving a granted
// row's nontoken source free, as before #7079
// (Config.ChargeGrantedSacrifice false), seated as
// `heuristic-freegrantedsacrifice`.
const VariantFreeGrantedSacrifice = "freegrantedsacrifice"

// FreeGrantedSacrificeContestant is an arena name only.
const FreeGrantedSacrificeContestant = string(tiers.Heuristic) + "-" + VariantFreeGrantedSacrifice

// VariantCastNinjas is today's heuristic casting a Ninja in its first
// main phase whatever this turn's attack, as before #6879
// (Config.HoldNinjas false), seated as `heuristic-castninjas`.
const VariantCastNinjas = "castninjas"

// CastNinjasContestant is an arena name only.
const CastNinjasContestant = string(tiers.Heuristic) + "-" + VariantCastNinjas

// VariantNinjutsuBar is today's heuristic holding a ninjutsu before
// combat damage to InstantThreshold and pricing Sakashima's Student as
// a 0/0, as before #6879's second pass (Config.NinjutsuPassBar false),
// seated as `heuristic-ninjutsubar`.
const VariantNinjutsuBar = "ninjutsubar"

// NinjutsuBarContestant is an arena name only.
const NinjutsuBarContestant = string(tiers.Heuristic) + "-" + VariantNinjutsuBar

// VariantNoEOTEdge is today's heuristic pricing a draw instant held for
// the end step before its turn at exactly its main-phase cast, as
// before #6593's last slice (Config.EndStepDrawEdge 0), seated as
// `heuristic-noeotedge`.
const VariantNoEOTEdge = "noeotedge"

// NoEOTEdgeContestant is an arena name only.
const NoEOTEdgeContestant = string(tiers.Heuristic) + "-" + VariantNoEOTEdge

// VariantUpkeepActivations is today's heuristic spending mana on an activation in its own upkeep or draw step, as before #6700
// (Config.ActivationsWaitForMain false), seated as `heuristic-upkeepactivations`.
const VariantUpkeepActivations = "upkeepactivations"

// UpkeepActivationsContestant is an arena name only.
const UpkeepActivationsContestant = string(tiers.Heuristic) + "-" + VariantUpkeepActivations

// VariantAnswersTriggers is today's heuristic casting in its own upkeep or
// draw step in response to triggered abilities that target nothing, as
// before #6719 (Config.WaitPastTriggers false), seated as
// `heuristic-answerstriggers`.
const VariantAnswersTriggers = "answerstriggers"

// AnswersTriggersContestant is an arena name only.
const AnswersTriggersContestant = string(tiers.Heuristic) + "-" + VariantAnswersTriggers

// VariantNoStackSweeps is today's heuristic pricing removal at a
// permanent a declared sweep on the stack already takes at its full
// value, as before #7070 (Config.PriceStackSweeps false), seated as
// `heuristic-nostacksweeps`.
const VariantNoStackSweeps = "nostacksweeps"

// NoStackSweepsContestant is an arena name only.
const NoStackSweepsContestant = string(tiers.Heuristic) + "-" + VariantNoStackSweeps

// VariantNoOpponentAmps is today's heuristic pricing removal at an
// opponent's damage amplifier by its body alone, as before #7073
// (Config.PriceOpponentAmps false), seated as `heuristic-noopponentamps`.
const VariantNoOpponentAmps = "noopponentamps"

// NoOpponentAmpsContestant is an arena name only.
const NoOpponentAmpsContestant = string(tiers.Heuristic) + "-" + VariantNoOpponentAmps

// VariantNoReanimateBlocker is today's heuristic pricing a reanimation
// without the lethal commander its pick would block, as before #7071
// (Config.ReanimateBlocksLethal false), seated as
// `heuristic-noreanimateblocker`.
const VariantNoReanimateBlocker = "noreanimateblocker"

// NoReanimateBlockerContestant is an arena name only.
const NoReanimateBlockerContestant = string(tiers.Heuristic) + "-" + VariantNoReanimateBlocker

// VariantAuraAsBody is today's heuristic pricing a counter at an
// opponent's Aura spell by the Aura's own body, as before #7072
// (Config.CounterPricesAuraGrant false), seated as `heuristic-auraasbody`.
const VariantAuraAsBody = "auraasbody"

// AuraAsBodyContestant is an arena name only.
const AuraAsBodyContestant = string(tiers.Heuristic) + "-" + VariantAuraAsBody

// VariantNoAttackPumps is today's heuristic with the crack-back blind to
// an opponent's attack-trigger team pump (Goreclaw's), as before #6608's
// second slice (Config.CrackBackAttackPumps false), seated as
// `heuristic-noattackpumps`.
const VariantNoAttackPumps = "noattackpumps"

// NoAttackPumpsContestant is an arena name only.
const NoAttackPumpsContestant = string(tiers.Heuristic) + "-" + VariantNoAttackPumps

// VariantNoCrackBackTrample is today's heuristic counting a trampler in
// the crack-back through in full unless one blocker holds all of it, as
// before #6608's second slice (Config.CrackBackTrample false), seated as
// `heuristic-nocrackbacktrample`.
const VariantNoCrackBackTrample = "nocrackbacktrample"

// NoCrackBackTrampleContestant is an arena name only.
const NoCrackBackTrampleContestant = string(tiers.Heuristic) + "-" + VariantNoCrackBackTrample

// VariantBlindGoad is today's heuristic reading the crack-back blind to
// goad, as before #7170 (Config.CrackBackReadsGoad false): a creature it
// must attack with counts as a blocker at home, and an opponent's
// creature it goaded as attacking it. Seated as `heuristic-blindgoad`.
const VariantBlindGoad = "blindgoad"

// BlindGoadContestant is an arena name only.
const BlindGoadContestant = string(tiers.Heuristic) + "-" + VariantBlindGoad

// VariantReGoad is today's heuristic pricing a goad at a creature it has
// already goaded at the creature's body, as before #7253
// (Config.GoadSkipsGoaded false), seated as `heuristic-regoad`.
const VariantReGoad = "regoad"

// ReGoadContestant is an arena name only.
const ReGoadContestant = string(tiers.Heuristic) + "-" + VariantReGoad

// VariantNoNextKill is today's heuristic pricing an attack's damage
// without what it does toward next turn's kill, as before #6609's second
// slice (Config.AttackTowardKill false), seated as `heuristic-nonextkill`.
const VariantNoNextKill = "nonextkill"

// NoNextKillContestant is an arena name only.
const NoNextKillContestant = string(tiers.Heuristic) + "-" + VariantNoNextKill

// VariantRaceFocusFirst is today's heuristic sending the two-turn race at
// the first seat in focus order that races, as before #6609's race slice
// (Config.RaceBestSeat false), seated as `heuristic-racefocusfirst`.
const VariantRaceFocusFirst = "racefocusfirst"

// RaceFocusFirstContestant is an arena name only.
const RaceFocusFirstContestant = string(tiers.Heuristic) + "-" + VariantRaceFocusFirst

// VariantFlatFocus is today's heuristic pricing the focus seat's bonus flat whatever the attacker's damage, as before #6608's third slice (Config.FocusByDamage false), seated as `heuristic-flatfocus`.
const VariantFlatFocus = "flatfocus"

// FlatFocusContestant is an arena name only.
const FlatFocusContestant = string(tiers.Heuristic) + "-" + VariantFlatFocus

// VariantNoFreeBlocks is today's heuristic pricing the damage a blocker that lives saves at the defender's marginal life, as before #6609's round-5 slice (Config.AttackFreeBlocks false), seated as `heuristic-nofreeblocks`.
const VariantNoFreeBlocks = "nofreeblocks"

// NoFreeBlocksContestant is an arena name only.
const NoFreeBlocksContestant = string(tiers.Heuristic) + "-" + VariantNoFreeBlocks

// VariantNoDeathAttacks is today's heuristic pricing an attacker's death without what the bot's death triggers pay for it, as before #6609's round-5 slice (Config.AttackDeathTriggers false), seated as `heuristic-nodeathattacks`.
const VariantNoDeathAttacks = "nodeathattacks"

// NoDeathAttacksContestant is an arena name only.
const NoDeathAttacksContestant = string(tiers.Heuristic) + "-" + VariantNoDeathAttacks

// VariantNoTokenTrades is today's heuristic pricing a defender's token blocker at its whole body, as before #6609's round-5 slice (Config.AttackTokenTrades false), seated as `heuristic-notokentrades`.
const VariantNoTokenTrades = "notokentrades"

// NoTokenTradesContestant is an arena name only.
const NoTokenTradesContestant = string(tiers.Heuristic) + "-" + VariantNoTokenTrades

// VariantAttritionFocus is today's heuristic trying the attrition plan's seats in focus order, as before #6609's round-5 slice (Config.AttritionOpenSeats false), seated as `heuristic-attritionfocus`.
const VariantAttritionFocus = "attritionfocus"

// AttritionFocusContestant is an arena name only.
const AttritionFocusContestant = string(tiers.Heuristic) + "-" + VariantAttritionFocus

// VariantNoRound6Attacks is today's heuristic with all five of round 6's attack prices off (#6608, #6609: FocusByDamage, AttackFreeBlocks, AttackDeathTriggers, AttackTokenTrades, AttritionOpenSeats), seated as `heuristic-noround6attacks`.
const VariantNoRound6Attacks = "noround6attacks"

// NoRound6AttacksContestant is an arena name only.
const NoRound6AttacksContestant = string(tiers.Heuristic) + "-" + VariantNoRound6Attacks

// VariantNoDiscardOrder disables only #6592's ordering of the hand for
// the cleanup discard to hand size (Config.OrderDiscards false), seated
// as `heuristic-nodiscardorder`.
const VariantNoDiscardOrder = "nodiscardorder"

// NoDiscardOrderContestant is an arena name only.
const NoDiscardOrderContestant = string(tiers.Heuristic) + "-" + VariantNoDiscardOrder

// VariantNoKeepMana disables only #6677's and #6678's choice of the mana
// sources a cast leaves untapped (Config.KeepManaSources false), seated
// as `heuristic-nokeepmana`.
const VariantNoKeepMana = "nokeepmana"

// NoKeepManaContestant is an arena name only.
const NoKeepManaContestant = string(tiers.Heuristic) + "-" + VariantNoKeepMana

// VariantNoBlockCurve is today's heuristic pricing a desperate block's saved damage at the flat DesperateDamage (Config.BlockLifeCurve false) (#6570), seated as `heuristic-noblockcurve`.
const VariantNoBlockCurve = "noblockcurve"

// NoBlockCurveContestant is an arena name only.
const NoBlockCurveContestant = string(tiers.Heuristic) + "-" + VariantNoBlockCurve

// VariantCantBlock turns on #4977's price of "can't block this turn" by
// the attack it opens (Config.PriceCantBlock), which DefaultConfig leaves
// off: there such a pick is priced as removal.
const VariantCantBlock = "cantblock"

// CantBlockContestant is an arena name only.
const CantBlockContestant = string(tiers.Heuristic) + "-" + VariantCantBlock

// VariantNoHasteTap disables only #4324's price of haste by the {T}
// ability it unlocks (Config.PriceHasteTapRows false), seated as
// `heuristic-nohastetap` (#4981).
const VariantNoHasteTap = "nohastetap"

// NoHasteTapContestant is an arena name only.
const NoHasteTapContestant = string(tiers.Heuristic) + "-" + VariantNoHasteTap

// VariantFilterLandsNone counts a filter land in an opening hand as no
// land even beside a land that pays it, as #6702 did before data35
// (Config.KeepCountsFilterLands false), seated as
// `heuristic-filterlandsnone`.
const VariantFilterLandsNone = "filterlandsnone"

// FilterLandsNoneContestant is an arena name only.
const FilterLandsNoneContestant = string(tiers.Heuristic) + "-" + VariantFilterLandsNone

// VariantPingsSpendBody fires a creature's +1/+1 counters at a player
// short of a kill, as the heuristic did before data37
// (Config.PingsKeepTheBody false), seated as `heuristic-pingsspendbody`.
const VariantPingsSpendBody = "pingsspendbody"

// PingsSpendBodyContestant is an arena name only.
const PingsSpendBodyContestant = string(tiers.Heuristic) + "-" + VariantPingsSpendBody

// VariantEdictPickFlat takes the first listed permanent on a choose_cards
// sacrifice pick (Config.PriceEdictPicks false): an edict's leg (#3664)
// and, since #7551, an effects.SacrificeChoice such as Rootcast
// Apprenticeship's. Seated as `heuristic-edictpickflat`.
const VariantEdictPickFlat = "edictpickflat"

// EdictPickFlatContestant is an arena name only.
const EdictPickFlatContestant = string(tiers.Heuristic) + "-" + VariantEdictPickFlat

// VariantPinned seats the heuristic FROZEN at pinned.Commit
// (internal/aiseat/pinned, scripts/pin-heuristic.sh): not a Config of
// today's code but a copy of the code itself, so a change to the
// heuristic's logic moves today's seats and leaves these where they
// were. `boteval strength` measures today's heuristic against it
// (#3615).
const VariantPinned = "pinned"

// PinnedContestant is an arena name only, and the pinned seat's
// policy name.
const PinnedContestant = pinned.Name

// ParseContestant reads one `--seats` entry: a tier,
// `heuristic-baseline`, `heuristic-noexert`, `heuristic-noplan`,
// `heuristic-notemporary`, `heuristic-nogrants`, `heuristic-noidleanswers`,
// `heuristic-noreconfigure`, `heuristic-nooutnumber`, `heuristic-nolandorder`,
// `heuristic-noentrycounters`, `heuristic-nomanasink`, `heuristic-nomodepicks`
// or `heuristic-sparetokens`, and `heuristic-rampcurve`.
// It also reads `heuristic-nosparemana` (#5085).
// `heuristic-sourcecounters` (#5083) is one too.
// `heuristic-noriders` (#4978) is one too.
// `heuristic-noresolutionmana` (#4980) is one too.
// `heuristic-flatleaderboost` (#7213) is one too.
// `heuristic-nolordanthems` (#7214) is one too.
// `heuristic-castmvflat` and `heuristic-notieboost` (#7213) are too.
// `heuristic-triggermana` (#4770) is one too.
// `heuristic-xpumps` (#4976) is one too.
// `heuristic-restack` (#6750) is one too.
// `heuristic-noteampumps` (#4320) is one too.
// `heuristic-cantblock` (#4977) is one too.
// `heuristic-nohastetap` (#4981) is one too.
// `heuristic-nostackdoom` (#3615) is one too.
// `heuristic-noidlepumps` (#3615) is one too.
// `heuristic-noutilitybodies` (#3615) is one too.
// `heuristic-nolethaltrim` (#3615) is one too.
// `heuristic-nocounterrelevance` (#3615) is one too.
// `heuristic-noattackersweeps` (#3615) is one too.
// `heuristic-nodiscardsources` (#3615) is one too.
// `heuristic-notaxbeforemain` (#3615) is one too.
// `heuristic-nochoicepicks` (#3615) is one too.
// `heuristic-noscrysources` (#3615) is one too.
// `heuristic-rockvetoed` (#6754) is one too.
// `heuristic-noselection` (#6593) is one too.
// `heuristic-nosacrificeloss` (#3615) is one too.
// `heuristic-nosurveil` (#3615) is one too.
// `heuristic-nopiles` (#3615) is one too.
// `heuristic-nountappicks` (#3615) is one too.
// `heuristic-nothreatdamage` (#3615) is one too.
// `heuristic-nocommanderfirst` (#3615) is one too.
// `heuristic-noblockcurve` (#6570) is one too.
// `heuristic-nostrikeorder` (#3615) is one too.
// `heuristic-nogiftprice` (#3615) is one too.
// `heuristic-racefreekills` (#6569) is one too.
// `heuristic-racespendsfree` (#6597) is one too.
// `heuristic-pumpsearly` (#6598) is one too.
// `heuristic-blockbodies` (#6611) is one too.
// `heuristic-attackblocked` (#6609) is one too.
// `heuristic-attacklocked` (#6762) is one too.
// `heuristic-noblockersathome` (#6608) is one too.
// `heuristic-lookahead` (#6642) is one too.
// `heuristic-noplayerchoices` (#3615) is one too.
// `heuristic-nodrawcount` (#6593) is one too.
// `heuristic-noengines` (#6595) is one too.
// `heuristic-noyield` (#6595) is one too.
// `heuristic-nofinishers` (#6594) is one too.
// `heuristic-nodevotiondrains` (#6724) is one too.
// `heuristic-noamplifiers` (#6638) is one too.
// `heuristic-nocantblock` (#6610) is one too.
// `heuristic-noblockerremoval` (#6699) is one too.
// `heuristic-nofacedownblocker` (#6724) is one too.
// `heuristic-sweepfirst` (#6724) is one too.
// `heuristic-nokillorder` (#6724) is one too.
// `heuristic-nodeadanyway` (#6724, #6791) is one too.
// `heuristic-nomenaceblocks` (#6610) is one too.
// `heuristic-nopayoffmana` (#6724) is one too.
// `heuristic-noownattackpumps` (#6724) is one too.
// `heuristic-noattackpings` (#6724) is one too.
// `heuristic-noselfattackdamage` (#6610) is one too.
// `heuristic-nocounteranthems` (#6724) is one too.
// `heuristic-nofirststrikecounters` (#6724) is one too.
// `heuristic-fullaurahost` (#6612) is one too.
// `heuristic-pushbiggest` (#6773) is one too.
// `heuristic-nolethalsearch` (#6610) is one too.
// `heuristic-nopings` (#6610) is one too.
// `heuristic-nolifelinkblocks` (#6727) is one too.
// `heuristic-noattacktokens` (#6723) is one too.
// `heuristic-nokilltracks`, `heuristic-nopushbykill` and
// `heuristic-nopushfixes` (#6726, #6728) are too.
// `heuristic-nofirststriketeam` (#6729) is one too.
// `heuristic-nobestpick` (#6767) is one too.
// `heuristic-attackerpick` (#6767) is one too.
// `heuristic-blockerpick` (#6767) is one too.
// `heuristic-doomblockers` (#6767) is one too.
// `heuristic-opensonstack` (#6767) is one too.
// `heuristic-landfloorall` (#6768) is one too.
// `heuristic-nodeathdrains` (#6610, #6595) is one too.
// `heuristic-noengines6` (#6595) is one too.
// `heuristic-noholdremoval` (#6596) is one too.
// `heuristic-chipopenings` (#6719) is one too.
// `heuristic-leftoveranswers` (#6696) is one too.
// `heuristic-benefitthreats` (#6757) is one too.
// `heuristic-nobites` (#6700) is one too.
// `heuristic-landfalldecks` (#6696) is one too.
// `heuristic-searchdecks` (#6696) is one too.
// `heuristic-earlydeaths` (#6700) is one too.
// `heuristic-nowide` (#3615 round 6) is one too.
// `heuristic-tappedfetch` (#3615 round 6) is one too.
// `heuristic-paysupkeep` (#3615 round 6) is one too.
// `heuristic-keepdoomedcounters` (#6682) is one too.
// `heuristic-keepwipes` (#3615 round 6) is one too.
// `heuristic-nowalkerattacks` (#6633) is one too.
// `heuristic-nofreecounters` (#6809) is one too.
// `heuristic-rowblocker` (#7008) is one too.
// `heuristic-flattokens` (#7011) is one too.
// `heuristic-modepumpflat` (#7155) is one too.
// `heuristic-dorksattack` (#7191) is one too.
// `heuristic-saversattack` (#7538) is one too.
// `heuristic-flatattachhosts` (#7205) is one too.
// `heuristic-noselfattacktokens` (#7205) is one too.
// `heuristic-holdland` (#6787) is one too.
// `heuristic-xbeforeland` (#6902) is one too.
// `heuristic-castbeforefetch` (#6903) is one too.
// `heuristic-lateidlerock` (#6835) is one too.
// `heuristic-keeponeshots` (#6759) is one too.
// `heuristic-noholdup` (#6596) is one too.
// `heuristic-noeotdraws` (#6593) is one too.
// `heuristic-nosigwait` (#8522) is one too.
// `heuristic-nodiscardorder` (#6592) is one too.
// `heuristic-nokeepmana` (#6677, #6678) is one too.
// `heuristic-noidlecrew` (#6615) is one too, and so is
// `heuristic-nocrewattacks` (the round 7 sweep).
// `heuristic-nolandtempo` (#6625) is one too.
// `heuristic-oldkeeps` and `heuristic-shiptwolands` (#6702) are too.
// `heuristic-keepscrewed` (#6653) and `heuristic-nolandcolours` (#6654) are too.
// `heuristic-nolandtext` (#6900) is one too.
// `heuristic-nocheckland` (#6775) is one too.
// `heuristic-shockfirst` (#6776) is one too.
// `heuristic-nokeepanswers` (#6626) is one too.
// `heuristic-nowipereserve` (#6658) is one too.
// `heuristic-nocounterthreat` (#6657) is one too.
// `heuristic-nogoddevotion` (#6659) is one too.
// `heuristic-notriggerorder` (#6676) is one too.
// `heuristic-notriggertargets` (#6679) is one too.
// `heuristic-freexlife` (#6711) is one too.
// `heuristic-upkeepactivations` (#6700) is one too.
// `heuristic-answerstriggers` (#6719) is one too.
// `heuristic-castonownstack` (#6696) is one too.
// `heuristic-nostacksweeps` (#7070) and `heuristic-noopponentamps` (#7073) are too.
// `heuristic-noreanimateblocker` (#7071) and `heuristic-auraasbody` (#7072) are too.
// `heuristic-castonownfetch` (#7015) is one too.
// `heuristic-undeclaredcounters` (#7098) is one too.
// `heuristic-landpickcreatures` (#7098) is one too.
// `heuristic-restun` (#7099) is one too.
// `heuristic-nocopyretargets` (#7099) is one too.
// `heuristic-killfreetax` (#7121) is one too.
// `heuristic-drawspastnextturn` (#7174) is one too.
// `heuristic-spendsbeforetax` (#7210) is one too.
// `heuristic-sweepsfreesaves` (#7123) is one too.
// `heuristic-hastestays` (#7207) is one too.
// `heuristic-hastecommanderflat` (#7283) is one too.
// `heuristic-noshrinkdeaths` (#7086) is one too.
// `heuristic-hastemovefree` (#7283) is one too.
// `heuristic-nocombatdoom` (#7099) is one too.
// `heuristic-wholesagas` (#6719) is one too.
// `heuristic-nopayoffengines` (#7211) and `heuristic-commandercap` (#7212) are too.
// `heuristic-drawspasthorizon` (#7124) is one too.
// `heuristic-killwipefirst` (#6610) is one too.
// `heuristic-krasisbody` (#7138) is one too.
// `heuristic-landuntapsasremoval` (#7134) is one too.
// `heuristic-nolandrefunds` (#6767) is one too.
// `heuristic-counteroffersfree` (#7208) is one too.
// `heuristic-grantsanywhere` (#7209) is one too.
// `heuristic-flatcounters` (#6717) is one too.
// `heuristic-nopairblocks` and `heuristic-noblockpunish` (#6701) are too.
// `heuristic-noblockcosts` (#6797) and `heuristic-noblockcredits` (#6796) are too.
// `heuristic-nonextattack` (#6791) is one too.
// `heuristic-nohalvinghits` (#6791) is one too.
// `heuristic-chumpunderfog` (#3615 blocks1) is one too.
// `heuristic-blockonehit` (#3615 blocks1) is one too.
// `heuristic-blockignorespoison` and `heuristic-blockexactkills` (#7142) are too.
// `heuristic-blockspendsany` (#7140) is one too.
// `heuristic-blocktrickanyway` (#7235) is one too.
// `heuristic-blockownamps`, `heuristic-blockfreegang` and `heuristic-nosourcegrowth` (#7141) are too.
// `heuristic-blockignoresselfsave` (#7477) is one too.
// `heuristic-fixedlife` (#7192) is one too.
// `heuristic-fixedreserve` (#7192) is one too.
// `heuristic-nocombatgrants` (#6637) is one too.
// `heuristic-noblockpick` (#6899) is one too.
// `heuristic-notapkeep` (#6791) is one too.
// `heuristic-nopowersweeps` (#6788) is one too.
// `heuristic-nooneshotcasts` (#6666) is one too.
// `heuristic-walkermisuse` (#6788) is one too.
// `heuristic-nocopies` (#6758) is one too.
// `heuristic-fullsurvive` (#6789) is one too.
// `heuristic-flatchoices` (#6901) is one too.
// `heuristic-noblockgrowth` (#6899) is one too.
// `heuristic-flatdefenders` (#6897) is one too.
// `heuristic-ignoreward` (#6896) is one too.
// `heuristic-wardfloor` (#7168) is one too.
// `heuristic-pureshields` (#7169) is one too.
// `heuristic-flatownpicks` (#6895) is one too.
// `heuristic-noopenfree` (#6795) is one too.
// `heuristic-nobounceoff` (#6795) is one too.
// `heuristic-crownblind` (#7225) is one too.
// `heuristic-crownunguarded` (#7226) is one too.
// `heuristic-nosaddleattacks` (#6851) is one too.
// `heuristic-nopingprice` (#6868) is one too.
// `heuristic-noexiledsacrifice` (#6850) is one too.
// `heuristic-noexiledtriggers` (#6850) is one too.
// `heuristic-ownseatfirst` (#6848) is one too.
// `heuristic-baremodes` (#6849) is one too.
// `heuristic-instantcounterbar` (#6657) is one too.
// `heuristic-noninjutsu` (#6808) is one too.
// `heuristic-flatgraveyard` (#7009) is one too.
// `heuristic-flatprecons3` (#7010) is one too.
// `heuristic-freegrantedsacrifice` (#7079) is one too.
// `heuristic-castninjas` (#6879) is one too.
// `heuristic-ninjutsubar` (#6879) is one too.
// `heuristic-noeotedge` (#6593) is one too.
// `heuristic-nosweepplan` (#6710) is one too.
// `heuristic-rampbeforesweep` (#6722) is one too.
// `heuristic-singletargets` (#6716) is one too.
// `heuristic-nosweepdrains` (#6712) is one too.
// `heuristic-nosweepcounts` (#6703) is one too.
// `heuristic-noattackpumps` and `heuristic-nocrackbacktrample` (#6608) are too.
// `heuristic-nonextkill` and `heuristic-racefocusfirst` (#6609) are too.
// `heuristic-flatfocus`, `heuristic-nofreeblocks`, `heuristic-nodeathattacks`,
// `heuristic-notokentrades`, `heuristic-attritionfocus` and
// `heuristic-noround6attacks` (#6608, #6609) are too.
func ParseContestant(s string) (SeatSpec, error) {
	if spec, ok, err := parseSwitchContestant(s); ok {
		return spec, err
	}
	switch s {
	case PinnedContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantPinned}, nil
	case TriggerManaContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantTriggerMana}, nil
	case XPumpsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantXPumps}, nil
	case CopyAsRemovalContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCopyAsRemoval}, nil
	case CommanderKillCapContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCommanderKillCap}, nil
	case MaxXLifeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantMaxXLife}, nil
	case ReStackContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantReStack}, nil
	case CantBlockContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCantBlock}, nil
	case BaselineContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBaseline}, nil
	case RampCurveContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRampCurve}, nil
	case NoExertContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoExert}, nil
	case NoPlanContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoPlan}, nil
	case NoTemporaryContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoTemporary}, nil
	case NoIdleAnswersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoIdleAnswers}, nil
	case NoReconfigureContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoReconfigure}, nil
	case NoEntryCountersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoEntryCounters}, nil
	case NoModePicksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoModePicks}, nil
	case NoLandOrderContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoLandOrder}, nil
	case NoOutnumberContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoOutnumber}, nil
	case NoGrantsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoGrants}, nil
	case NoManaSinkContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoManaSink}, nil
	case SpareTokensContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSpareTokens}, nil
	case SourceCountersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSourceCounters}, nil
	case NoSpareManaContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoSpareMana}, nil
	case NoRidersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoRiders}, nil
	case NoTeamPumpsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoTeamPumps}, nil
	case NoStackDoomContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoStackDoom}, nil
	case NoIdlePumpsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoIdlePumps}, nil
	case NoUtilityBodiesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoUtilityBodies}, nil
	case NoLethalTrimContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoLethalTrim}, nil
	case NoCounterRelevanceContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoCounterRelevance}, nil
	case NoAttackerSweepsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoAttackerSweeps}, nil
	case NoExileIndestructibleContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoExileIndestructible}, nil
	case NoBounceIndestructibleContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoBounceIndestructible}, nil
	case NoBounceModesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoBounceModes}, nil
	case NoPopulateContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoPopulate}, nil
	case NoForcedAttacksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoForcedAttacks}, nil
	case RiderLifeProxyContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRiderLifeProxy}, nil
	case NoMassGoadContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoMassGoad}, nil
	case NoStackShrinksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoStackShrinks}, nil
	case NoFlickersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoFlickers}, nil
	case NoRemovalPicksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoRemovalPicks}, nil
	case LoyaltyAfterCastContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLoyaltyAfterCast}, nil
	case LoyaltyFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLoyaltyFlat}, nil
	case NoForeignPicksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoForeignPicks}, nil
	case NoActivatedSweepDrainsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoActivatedSweepDrains}, nil
	case NoSweepAftermathContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoSweepAftermath}, nil
	case NoCopySweepsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoCopySweeps}, nil
	case NoWastedTargetsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoWastedTargets}, nil
	case EmptyEdictsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantEmptyEdicts}, nil
	case NoStackRemovalContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoStackRemoval}, nil
	case NoOwnRemovalContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoOwnRemoval}, nil
	case NoTokenRemovalContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoTokenRemoval}, nil
	case NoBeneficialPicksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoBeneficialPicks}, nil
	case NoOthersOnlyContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoOthersOnly}, nil
	case SwingBeforeDrainContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSwingBeforeDrain}, nil
	case BlindSacrificeGainContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBlindSacrificeGain}, nil
	case NoDestroyIndestructibleContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoDestroyIndestructible}, nil
	case NoKillDrainsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoKillDrains}, nil
	case NoVictimDiesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoVictimDies}, nil
	case NoBeneficialRowsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoBeneficialRows}, nil
	case NoRummageDrawsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoRummageDraws}, nil
	case NoPassingControlContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoPassingControl}, nil
	case HoldSpendsColoursContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantHoldSpendsColours}, nil
	case RockWaitsForHoldContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRockWaitsForHold}, nil
	case RockHoldCountContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRockHoldCount}, nil
	case NoSweepPassingContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoSweepPassing}, nil
	case NoPassingKeepContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoPassingKeep}, nil
	case NoAdaptContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoAdapt}, nil
	case NoNextLifeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoNextLife}, nil
	case NoFieldTutorsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoFieldTutors}, nil
	case NoFreeChoiceValueContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoFreeChoiceValue}, nil
	case NoMassReturnsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoMassReturns}, nil
	case WalkerSoloContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantWalkerSolo}, nil
	case NoEnterSeenContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoEnterSeen}, nil
	case NoTargetOutcomesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoTargetOutcomes}, nil
	case NoKillManaContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoKillMana}, nil
	case NoSurplusRocksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoSurplusRocks}, nil
	case NoIdleEquipmentContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoIdleEquipment}, nil
	case NoTaxReliefContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoTaxRelief}, nil
	case NoFreeFaceUpContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoFreeFaceUp}, nil
	case FlatRedirectsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFlatRedirects}, nil
	case NoPlayFreeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoPlayFree}, nil
	case HideawaySearchContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantHideawaySearch}, nil
	case ExilePutFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantExilePutFlat}, nil
	case FreeFightsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFreeFights}, nil
	case IdleFreeValueContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantIdleFreeValue}, nil
	case ForeignExileFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantForeignExileFlat}, nil
	case ConvertFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantConvertFlat}, nil
	case CopyPickFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCopyPickFlat}, nil
	case WalkerKillNetContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantWalkerKillNet}, nil
	case SwitchPickFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSwitchPickFlat}, nil
	case ImpulsePickRawContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantImpulsePickRaw}, nil
	case ActivateNowContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantActivateNow}, nil
	case ModeBulletsBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantModeBulletsBlind}, nil
	case TapKeepsAttackerContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantTapKeepsAttacker}, nil
	case DestroyAnotherFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantDestroyAnotherFlat}, nil
	case SacPickFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSacPickFlat}, nil
	case SacEngineFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSacEngineFlat}, nil
	case LeftoverTreasuresContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLeftoverTreasures}, nil
	case TargetLoopsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantTargetLoops}, nil
	case SpareRockCappedContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSpareRockCapped}, nil
	case ReserveByAttackersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantReserveByAttackers}, nil
	case ReserveOverWalkerKillContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantReserveOverWalkerKill}, nil
	case ReStackGrantsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantReStackGrants}, nil
	case PaysFromTargetContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantPaysFromTarget}, nil
	case OwnRemovalFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantOwnRemovalFlat}, nil
	case CastIgnoresWardContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCastIgnoresWard}, nil
	case OwnFightFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantOwnFightFlat}, nil
	case EnrageUnreadContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantEnrageUnread}, nil
	case OwnFlickerFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantOwnFlickerFlat}, nil
	case IdleKeywordGrantContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantIdleKeywordGrant}, nil
	case KeywordChoiceFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantKeywordChoiceFlat}, nil
	case SpareRockDearestContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSpareRockDearest}, nil
	case HandRockAnyCastContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantHandRockAnyCast}, nil
	case CrackAnswersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCrackAnswers}, nil
	case NoBlockerShieldsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoBlockerShields}, nil
	case AttackBounceLethalContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantAttackBounceLethal}, nil
	case CopyZeroBodyContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCopyZeroBody}, nil
	case LandlessCastsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLandlessCasts}, nil
	case TreasureKeptFromRampContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantTreasureKeptFromRamp}, nil
	case RampSacsCreaturesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRampSacsCreatures}, nil
	case NoEnteredCountersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoEnteredCounters}, nil
	case NoAttackPunishersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoAttackPunishers}, nil
	case NoPunisherKillContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoPunisherKill}, nil
	case NoPickedRemovalContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoPickedRemoval}, nil
	case NoSacrificePayoffsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoSacrificePayoffs}, nil
	case SisterReturnFreeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSisterReturnFree}, nil
	case NoPressLeaderContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoPressLeader}, nil
	case DiscardMissesGraveyardContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantDiscardMissesGraveyard}, nil
	case NoSpreadTriggersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoSpreadTriggers}, nil
	case NoLifelinkDrainContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoLifelinkDrain}, nil
	case NoBlockDrainsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoBlockDrains}, nil
	case NoBlockTargetDrainsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoBlockTargetDrains}, nil
	case NoDrawPunishersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoDrawPunishers}, nil
	case NoSacrificePunishersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoSacrificePunishers}, nil
	case NoShrinkPicksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoShrinkPicks}, nil
	case NoTapPicksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoTapPicks}, nil
	case LandAuraShareContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLandAuraShare}, nil
	case HoldThroughCleanupContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantHoldThroughCleanup}, nil
	case NoKillMarginContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoKillMargin}, nil
	case TutorWeight1Contestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantTutorWeight1}, nil
	case NoDiscardSourcesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoDiscardSources}, nil
	case NoTaxBeforeMainContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoTaxBeforeMain}, nil
	case TaxFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantTaxFlat}, nil
	case NoLifeLethalContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoLifeLethal}, nil
	case NoSwingLethalContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoSwingLethal}, nil
	case NoTeamGrowthContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoTeamGrowth}, nil
	case NoCardTaxContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoCardTax}, nil
	case NoChoicePicksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoChoicePicks}, nil
	case NoScrySourcesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoScrySources}, nil
	case DrawFitFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantDrawFitFlat}, nil
	case RockVetoedContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRockVetoed}, nil
	case NoSelectionContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoSelection}, nil
	case NoSacrificeLossContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoSacrificeLoss}, nil
	case NoDoomedLifeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoDoomedLife}, nil
	case NoSurveilContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoSurveil}, nil
	case NoPilesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoPiles}, nil
	case NoUntapPicksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoUntapPicks}, nil
	case NoThreatDamageContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoThreatDamage}, nil
	case NoCommanderFirstContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoCommanderFirst}, nil
	case NoCommanderRowsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoCommanderRows}, nil
	case NoGodDevotionContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoGodDevotion}, nil
	case NoBlockCurveContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoBlockCurve}, nil
	case NoStrikeOrderContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoStrikeOrder}, nil
	case NoGiftPriceContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoGiftPrice}, nil
	case RaceFreeKillsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRaceFreeKills}, nil
	case RaceSpendsFreeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRaceSpendsFree}, nil
	case RaceHoldsReserveContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRaceHoldsReserve}, nil
	case RaceGangBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRaceGangBlind}, nil
	case RaceNoTradesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRaceNoTrades}, nil
	case AttritionFreeCommanderContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantAttritionFreeCommander}, nil
	case PumpsEarlyContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantPumpsEarly}, nil
	case BlockBodiesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBlockBodies}, nil
	case AttackBlockedContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantAttackBlocked}, nil
	case AttackLockedContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantAttackLocked}, nil
	case NoBlockersAtHomeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoBlockersAtHome}, nil
	case LookaheadContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLookahead}, nil
	case NoPlayerChoicesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoPlayerChoices}, nil
	case NoDrawCountContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoDrawCount}, nil
	case FreeDrawsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFreeDraws}, nil
	case NoEnginesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoEngines}, nil
	case NoYieldContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoYield}, nil
	case NoFinishersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoFinishers}, nil
	case NoDevotionDrainsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoDevotionDrains}, nil
	case NoAmplifiersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoAmplifiers}, nil
	case NoCantBlockContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoCantBlock}, nil
	case NoBlockerRemovalContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoBlockerRemoval}, nil
	case NoFaceDownBlockerContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoFaceDownBlocker}, nil
	case SweepFirstContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSweepFirst}, nil
	case NoKillOrderContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoKillOrder}, nil
	case NoDeadAnywayContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoDeadAnyway}, nil
	case NoMenaceBlocksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoMenaceBlocks}, nil
	case NoPayoffManaContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoPayoffMana}, nil
	case NoOwnAttackPumpsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoOwnAttackPumps}, nil
	case NoAttackPingsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoAttackPings}, nil
	case NoSelfAttackDamageContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoSelfAttackDamage}, nil
	case NoCounterAnthemsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoCounterAnthems}, nil
	case NoFirstStrikeCountersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoFirstStrikeCounters}, nil
	case FullAuraHostContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFullAuraHost}, nil
	case OwedElsewhereContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantOwedElsewhere}, nil
	case DiscardsHeldContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantDiscardsHeld}, nil
	case SelfTargetSacContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSelfTargetSac}, nil
	case PushBiggestContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantPushBiggest}, nil
	case NoLethalSearchContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoLethalSearch}, nil
	case NoPingsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoPings}, nil
	case NoLifelinkBlocksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoLifelinkBlocks}, nil
	case NoAttackTokensContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoAttackTokens}, nil
	case NoKillTracksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoKillTracks}, nil
	case NoPushByKillContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoPushByKill}, nil
	case NoPushFixesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoPushFixes}, nil
	case NoFirstStrikeTeamContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoFirstStrikeTeam}, nil
	case NoBestPickContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoBestPick}, nil
	case BlindTheirCardsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBlindTheirCards}, nil
	case NoRemovalThreatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoRemovalThreat}, nil
	case FlatLeaderBoostContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFlatLeaderBoost}, nil
	case NoLordAnthemsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoLordAnthems}, nil
	case CastMVFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCastMVFlat}, nil
	case NoTieBoostContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoTieBoost}, nil
	case HoldMarkedContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantHoldMarked}, nil
	case NoRemovalManaContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoRemovalMana}, nil
	case LandFloorAllContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLandFloorAll}, nil
	case NoDeathDrainsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoDeathDrains}, nil
	case NoEngines6Contestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoEngines6}, nil
	case NoHoldRemovalContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoHoldRemoval}, nil
	case HoldsOnceOfferedContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantHoldsOnceOffered}, nil
	case ChipOpeningsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantChipOpenings}, nil
	case LeftoverAnswersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLeftoverAnswers}, nil
	case BenefitThreatsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBenefitThreats}, nil
	case NoBitesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoBites}, nil
	case LandfallDecksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLandfallDecks}, nil
	case SearchDecksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSearchDecks}, nil
	case EarlyDeathsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantEarlyDeaths}, nil
	case NoWideContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoWide}, nil
	case TappedFetchContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantTappedFetch}, nil
	case SearchLandFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSearchLandFlat}, nil
	case SearchColorsNowContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSearchColorsNow}, nil
	case SearchColorSumContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSearchColorSum}, nil
	case SearchNextUntappedContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSearchNextUntapped}, nil
	case SearchDestBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSearchDestBlind}, nil
	case SearchNoDropContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSearchNoDrop}, nil
	case ComputedManaBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantComputedManaBlind}, nil
	case LandGiveUpFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLandGiveUpFlat}, nil
	case SearchLandfallBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSearchLandfallBlind}, nil
	case ControlTaxPaidContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantControlTaxPaid}, nil
	case SearchEntryRawContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSearchEntryRaw}, nil
	case PaysUpkeepContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantPaysUpkeep}, nil
	case EmptyActivationsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantEmptyActivations}, nil
	case CopyEmptyVatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCopyEmptyVat}, nil
	case KeepDoomedCountersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantKeepDoomedCounters}, nil
	case DoomedRebornContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantDoomedReborn}, nil
	case KeepWipesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantKeepWipes}, nil
	case NoWalkerAttacksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoWalkerAttacks}, nil
	case HitBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantHitBlind}, nil
	case NoFreeCountersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoFreeCounters}, nil
	case RowBlockerContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRowBlocker}, nil
	case FlatTokensContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFlatTokens}, nil
	case ModePumpFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantModePumpFlat}, nil
	case DorksAttackContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantDorksAttack}, nil
	case SaversAttackContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSaversAttack}, nil
	case FlatAttachHostsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFlatAttachHosts}, nil
	case NoSelfAttackTokensContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoSelfAttackTokens}, nil
	case NoEngines7Contestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoEngines7}, nil
	case NoEngines8Contestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoEngines8}, nil
	case NoEngines9Contestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoEngines9}, nil
	case NoAnimateAttacksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoAnimateAttacks}, nil
	case DelveFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantDelveFlat}, nil
	case NoEngines10Contestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoEngines10}, nil
	case HoldLandContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantHoldLand}, nil
	case CastBeforeFetchContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCastBeforeFetch}, nil
	case LateIdleRockContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLateIdleRock}, nil
	case XBeforeLandContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantXBeforeLand}, nil
	case LandfallPlainContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLandfallPlain}, nil
	case CastEnterFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCastEnterFlat}, nil
	case NoRampFirstContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoRampFirst}, nil
	case LandBeforePayoffContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLandBeforePayoff}, nil
	case OldPayoffOrderContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantOldPayoffOrder}, nil
	case OldBottomsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantOldBottoms}, nil
	case FloodBottomsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFloodBottoms}, nil
	case RampNoCoverContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRampNoCover}, nil
	case RampFlatFloorContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRampFlatFloor}, nil
	case ShipFastManaContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantShipFastMana}, nil
	case KeepOneShotsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantKeepOneShots}, nil
	case NoHoldUpContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoHoldUp}, nil
	case NoEOTDrawsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoEOTDraws}, nil
	case NoSigWaitContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoSigWait}, nil
	case NoFlashHoldContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoFlashHold}, nil
	case NoDiscardOrderContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoDiscardOrder}, nil
	case NoKeepManaContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoKeepMana}, nil
	case SinkOnStackContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSinkOnStack}, nil
	case SinkSpendsHeldContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSinkSpendsHeld}, nil
	case FreeRowSinksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFreeRowSinks}, nil
	case InstantSpendsHeldContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantInstantSpendsHeld}, nil
	case InstantShrinksXContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantInstantShrinksX}, nil
	case FreeSpecialsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFreeSpecials}, nil
	case ShieldLifeOnlyContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantShieldLifeOnly}, nil
	case MillsFreeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantMillsFree}, nil
	case EarlyFaceBurnContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantEarlyFaceBurn}, nil
	case LifeProxyStackContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLifeProxyStack}, nil
	case ThreatenRemovalContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantThreatenRemoval}, nil
	case BlindSwapContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBlindSwap}, nil
	case IdleFreeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantIdleFree}, nil
	case NoClampDrawsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoClampDraws}, nil
	case TappedRockSacContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantTappedRockSac}, nil
	case ClampAnyHostContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantClampAnyHost}, nil
	case ClampEquippedContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantClampEquipped}, nil
	case PlayerPickHarmContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantPlayerPickHarm}, nil
	case DrawPickHarmContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantDrawPickHarm}, nil
	case FoodLifeNowContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFoodLifeNow}, nil
	case CopyPaysBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCopyPaysBlind}, nil
	case WardKeywordOnlyContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantWardKeywordOnly}, nil
	case ResuspectsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantResuspects}, nil
	case StealsDoomedContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantStealsDoomed}, nil
	case OwnCastLifeFreeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantOwnCastLifeFree}, nil
	case PreconRowsFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantPreconRowsFlat}, nil
	case BlindPicksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBlindPicks}, nil
	case UnusedRowsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantUnusedRows}, nil
	case WalkerShareOnlyContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantWalkerShareOnly}, nil
	case EquipFollowsEntryContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantEquipFollowsEntry}, nil
	case DoomedTapWaitsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantDoomedTapWaits}, nil
	case DeathTokensFreeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantDeathTokensFree}, nil
	case ClampDeathBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantClampDeathBlind}, nil
	case BlockSweepBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBlockSweepBlind}, nil
	case LostKeepsCardsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLostKeepsCards}, nil
	case DeathTriggerBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantDeathTriggerBlind}, nil
	case ChumpNextTurnContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantChumpNextTurn}, nil
	case DeclineDrawsFreeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantDeclineDrawsFree}, nil
	case WalkerLandsFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantWalkerLandsFlat}, nil
	case ClampTempKeptContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantClampTempKept}, nil
	case ClampWholeLossContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantClampWholeLoss}, nil
	case ClampDeathsFreeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantClampDeathsFree}, nil
	case ImpulseNoManaContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantImpulseNoMana}, nil
	case LibraryPickFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLibraryPickFlat}, nil
	case NoSacrificeKillsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoSacrificeKills}, nil
	case TutorWipeBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantTutorWipeBlind}, nil
	case TutorFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantTutorFlat}, nil
	case LookPurposeFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLookPurposeFlat}, nil
	case EntombBestContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantEntombBest}, nil
	case EntombHandContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantEntombHand}, nil
	case BounceLandFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBounceLandFlat}, nil
	case ManifestDiscardsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantManifestDiscards}, nil
	case NoReturnedCardsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoReturnedCards}, nil
	case ClockFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantClockFlat}, nil
	case TokenEngineFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantTokenEngineFlat}, nil
	case CopyLandFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCopyLandFlat}, nil
	case GiftAtThreatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantGiftAtThreat}, nil
	case SylvanFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSylvanFlat}, nil
	case NoAttackerSaveContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoAttackerSave}, nil
	case NoFogSaveContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoFogSave}, nil
	case NoLifeSaveContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoLifeSave}, nil
	case NoEvasiveSaveContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoEvasiveSave}, nil
	case NoStackLifeSaveContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoStackLifeSave}, nil
	case AttackerPickContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantAttackerPick}, nil
	case BlockerPickContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBlockerPick}, nil
	case DoomBlockersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantDoomBlockers}, nil
	case NoLoyaltyEOTContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoLoyaltyEOT}, nil
	case RemovalOnStackContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRemovalOnStack}, nil
	case OpensOnStackContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantOpensOnStack}, nil
	case NoBaseXContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoBaseX}, nil
	case NoHandXContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoHandX}, nil
	case NoRowSacPayoffsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoRowSacPayoffs}, nil
	case NoIdleCrewContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoIdleCrew}, nil
	case NoCrewAttacksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoCrewAttacks}, nil
	case NoLandTempoContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoLandTempo}, nil
	case KeepScrewedContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantKeepScrewed}, nil
	case KeepFloodContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantKeepFlood}, nil
	case OldKeepsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantOldKeeps}, nil
	case ShipTwoLandsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantShipTwoLands}, nil
	case NoLandColoursContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoLandColours}, nil
	case NoLandTextContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoLandText}, nil
	case NoCheckLandContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoCheckLand}, nil
	case ShockFirstContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantShockFirst}, nil
	case LandSpendOffContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLandSpendOff}, nil
	case LandOneTurnContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLandOneTurn}, nil
	case NoLandFactsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoLandFacts}, nil
	case PowerUnlockFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantPowerUnlockFlat}, nil
	case LandBeforeBestPayoffContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLandBeforeBestPayoff}, nil
	case AttackTokensFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantAttackTokensFlat}, nil
	case NoCommanderEngineContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoCommanderEngine}, nil
	case NoCountedDrawsLastContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoCountedDrawsLast}, nil
	case NoLandSpendRocksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoLandSpendRocks}, nil
	case KeepOneLandContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantKeepOneLand}, nil
	case NoHandFlashbackContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoHandFlashback}, nil
	case NoHandRecastContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoHandRecast}, nil
	case NoBogDredgeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoBogDredge}, nil
	case NoKeepAnswersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoKeepAnswers}, nil
	case NoWipeReserveContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoWipeReserve}, nil
	case NoCounterThreatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoCounterThreat}, nil
	case NoTriggerOrderContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoTriggerOrder}, nil
	case NoTriggerTargetsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoTriggerTargets}, nil
	case NoSweepCountsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoSweepCounts}, nil
	case NoLeftoverDiscardsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoLeftoverDiscards}, nil
	case ReshieldContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantReshield}, nil
	case FuelPrintedOnlyContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFuelPrintedOnly}, nil
	case CounterBodyOnlyContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCounterBodyOnly}, nil
	case FoodLifeBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFoodLifeBlind}, nil
	case ChumpOverTradeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantChumpOverTrade}, nil
	case SacGrantBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSacGrantBlind}, nil
	case AttackerSweepBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantAttackerSweepBlind}, nil
	case LowLifePickBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLowLifePickBlind}, nil
	case BlockBarsBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBlockBarsBlind}, nil
	case AttackBarsBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantAttackBarsBlind}, nil
	case OverkillUncappedContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantOverkillUncapped}, nil
	case OppTopFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantOppTopFlat}, nil
	case LookAtTopFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLookAtTopFlat}, nil
	case CounterSummaryBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCounterSummaryBlind}, nil
	case CounterEachBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCounterEachBlind}, nil
	case BecomeCopyFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBecomeCopyFlat}, nil
	case MVAnimateFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantMVAnimateFlat}, nil
	case PutZeroBodyContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantPutZeroBody}, nil
	case NoShroudWindowContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoShroudWindow}, nil
	case EquipLeavesFreshContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantEquipLeavesFresh}, nil
	case NinjaHoldOpenContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNinjaHoldOpen}, nil
	case DestroyReadsCostContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantDestroyReadsCost}, nil
	case FreeCreatureSacContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFreeCreatureSac}, nil
	case PreventShieldHarmContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantPreventShieldHarm}, nil
	case CasualtyNoCopyContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCasualtyNoCopy}, nil
	case FreeExileSelfContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFreeExileSelf}, nil
	case CounterBulletFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCounterBulletFlat}, nil
	case ClampTokenBodyContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantClampTokenBody}, nil
	case PlayerBulletDamageContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantPlayerBulletDamage}, nil
	case TapXFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantTapXFlat}, nil
	case ShockPaysBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantShockPaysBlind}, nil
	case ReplacementListedContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantReplacementListed}, nil
	case KeepOneFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantKeepOneFlat}, nil
	case EquipAsCreatureContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantEquipAsCreature}, nil
	case RaceKeepsExtrasContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRaceKeepsExtras}, nil
	case ZeroXDamageContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantZeroXDamage}, nil
	case DoomedCastBodyContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantDoomedCastBody}, nil
	case UntapUntappedContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantUntapUntapped}, nil
	case CountPickFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCountPickFlat}, nil
	case ModePickDamageContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantModePickDamage}, nil
	case PayUntappedContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantPayUntapped}, nil
	case HandSwapBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantHandSwapBlind}, nil
	case FightBulletFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFightBulletFlat}, nil
	case PutLandShareContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantPutLandShare}, nil
	case TopUncastableContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantTopUncastable}, nil
	case StrandPickContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantStrandPick}, nil
	case IdleCostsKeptContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantIdleCostsKept}, nil
	case LandBeforeDiscardContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLandBeforeDiscard}, nil
	case OldLandChoiceContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantOldLandChoice}, nil
	case NoDrainGainContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoDrainGain}, nil
	case FreeReturnLifeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFreeReturnLife}, nil
	case TakesReanimationTargetContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantTakesReanimationTarget}, nil
	case NoReturnAftermathContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoReturnAftermath}, nil
	case SpecialOverRampContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSpecialOverRamp}, nil
	case ClashTopContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantClashTop}, nil
	case DestroyRestNoneContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantDestroyRestNone}, nil
	case RockFundsNothingContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRockFundsNothing}, nil
	case RaceKeepsForcersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRaceKeepsForcers}, nil
	case NoSweepDrainsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoSweepDrains}, nil
	case NoSweepPlanContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoSweepPlan}, nil
	case RampBeforeSweepContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRampBeforeSweep}, nil
	case SingleTargetsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSingleTargets}, nil
	case HeldCounterBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantHeldCounterBlind}, nil
	case FreeXLifeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFreeXLife}, nil
	case FreeLifeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFreeLife}, nil
	case FreeResolutionLifeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFreeResolutionLife}, nil
	case NoFreeBeforeHoldContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoFreeBeforeHold}, nil
	case NoEnterRemovalContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoEnterRemoval}, nil
	case BlindPunishersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBlindPunishers}, nil
	case NoActivatedPumpsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoActivatedPumps}, nil
	case FlatClassLevelsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFlatClassLevels}, nil
	case NoClassEffectsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoClassEffects}, nil
	case NoClassCastsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoClassCasts}, nil
	case FreeDamageContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFreeDamage}, nil
	case NoGrowthContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoGrowth}, nil
	case NoOpposingYieldContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoOpposingYield}, nil
	case BlockKillBodyContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBlockKillBody}, nil
	case NoDrawEnginesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoDrawEngines}, nil
	case KeepDescentContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantKeepDescent}, nil
	case NoProtectionEvasionContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoProtectionEvasion}, nil
	case NoLibraryClockContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoLibraryClock}, nil
	case UpkeepActivationsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantUpkeepActivations}, nil
	case AnswersTriggersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantAnswersTriggers}, nil
	case NoStackSweepsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoStackSweeps}, nil
	case NoOpponentAmpsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoOpponentAmps}, nil
	case NoReanimateBlockerContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoReanimateBlocker}, nil
	case AuraAsBodyContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantAuraAsBody}, nil
	case CastOnOwnStackContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCastOnOwnStack}, nil
	case CastOnOwnFetchContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCastOnOwnFetch}, nil
	case UndeclaredCountersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantUndeclaredCounters}, nil
	case LandPickCreaturesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLandPickCreatures}, nil
	case RestunContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRestun}, nil
	case NoCopyRetargetsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoCopyRetargets}, nil
	case KillFreeTaxContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantKillFreeTax}, nil
	case SpendsBeforeTaxContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSpendsBeforeTax}, nil
	case SpendsBeforeSwingContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSpendsBeforeSwing}, nil
	case SweepsFreeSavesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSweepsFreeSaves}, nil
	case DrawsPastNextTurnContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantDrawsPastNextTurn}, nil
	case HasteStaysContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantHasteStays}, nil
	case HasteMoveFreeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantHasteMoveFree}, nil
	case HasteCommanderFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantHasteCommanderFlat}, nil
	case NoShrinkDeathsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoShrinkDeaths}, nil
	case NoCombatDoomContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoCombatDoom}, nil
	case WholeSagasContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantWholeSagas}, nil
	case DrawsPastHorizonContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantDrawsPastHorizon}, nil
	case ExilePlaysFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantExilePlaysFlat}, nil
	case KillWipeFirstContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantKillWipeFirst}, nil
	case KrasisBodyContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantKrasisBody}, nil
	case NoLandRefundsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoLandRefunds}, nil
	case LandUntapsAsRemovalContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLandUntapsAsRemoval}, nil
	case NoPayoffEnginesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoPayoffEngines}, nil
	case CommanderCapContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCommanderCap}, nil
	case CounterOffersFreeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCounterOffersFree}, nil
	case GrantsAnywhereContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantGrantsAnywhere}, nil
	case FlatCountersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFlatCounters}, nil
	case NoPairBlocksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoPairBlocks}, nil
	case NoBlockPunishContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoBlockPunish}, nil
	case NoBlockCostsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoBlockCosts}, nil
	case NoBlockCreditsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoBlockCredits}, nil
	case NoNextAttackContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoNextAttack}, nil
	case NoHalvingHitsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoHalvingHits}, nil
	case ChumpUnderFogContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantChumpUnderFog}, nil
	case FogIgnoresCantCastContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFogIgnoresCantCast}, nil
	case BlockOneHitContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBlockOneHit}, nil
	case BlockIgnoresPoisonContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBlockIgnoresPoison}, nil
	case BlockExactKillsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBlockExactKills}, nil
	case BlockSpendsAnyContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBlockSpendsAny}, nil
	case BlockTrickAnywayContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBlockTrickAnyway}, nil
	case BlockOwnAmpsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBlockOwnAmps}, nil
	case BlockFreeGangContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBlockFreeGang}, nil
	case NoSourceGrowthContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoSourceGrowth}, nil
	case BlockIgnoresSelfSaveContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBlockIgnoresSelfSave}, nil
	case FixedLifeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFixedLife}, nil
	case FixedReserveContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFixedReserve}, nil
	case NoCombatGrantsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoCombatGrants}, nil
	case NoBlockPickContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoBlockPick}, nil
	case NoBlockSavesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoBlockSaves}, nil
	case NoDrawLadderContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoDrawLadder}, nil
	case NoEOTDrawRoomContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoEOTDrawRoom}, nil
	case NoAttackBounceHoldContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoAttackBounceHold}, nil
	case NoKillGuardContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoKillGuard}, nil
	case NoLifeGuardContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoLifeGuard}, nil
	case NoEdictEnginesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoEdictEngines}, nil
	case PumpCountersFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantPumpCountersFlat}, nil
	case NoSalvageContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoSalvage}, nil
	case SalvageOverAnswerContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantSalvageOverAnswer}, nil
	case RocksNoLandContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRocksNoLand}, nil
	case NoTapKeepContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoTapKeep}, nil
	case NoPowerSweepsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoPowerSweeps}, nil
	case NoOneShotCastsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoOneShotCasts}, nil
	case WalkerMisuseContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantWalkerMisuse}, nil
	case NoCopiesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoCopies}, nil
	case FullSurviveContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFullSurvive}, nil
	case FlatChoicesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFlatChoices}, nil
	case LandTypeFirstContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantLandTypeFirst}, nil
	case NoBlockGrowthContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoBlockGrowth}, nil
	case FlatDefendersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFlatDefenders}, nil
	case IgnoreWardContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantIgnoreWard}, nil
	case WardFloorContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantWardFloor}, nil
	case PureShieldsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantPureShields}, nil
	case BlindFaceDownWardContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBlindFaceDownWard}, nil
	case FlatOwnPicksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFlatOwnPicks}, nil
	case OwnSeatFirstContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantOwnSeatFirst}, nil
	case BareModesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBareModes}, nil
	case NoExiledSacrificeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoExiledSacrifice}, nil
	case NoExiledTriggersContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoExiledTriggers}, nil
	case NoPingPriceContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoPingPrice}, nil
	case NoSaddleAttacksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoSaddleAttacks}, nil
	case NoOpenFreeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoOpenFree}, nil
	case NoBounceOffContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoBounceOff}, nil
	case CrownBlindContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCrownBlind}, nil
	case CrownUnguardedContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCrownUnguarded}, nil
	case InstantCounterBarContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantInstantCounterBar}, nil
	case NoNinjutsuContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoNinjutsu}, nil
	case FlatGraveyardContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFlatGraveyard}, nil
	case FlatPrecons3Contestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFlatPrecons3}, nil
	case FreeGrantedSacrificeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFreeGrantedSacrifice}, nil
	case CastNinjasContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantCastNinjas}, nil
	case NinjutsuBarContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNinjutsuBar}, nil
	case NoEOTEdgeContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoEOTEdge}, nil
	case NoAttackPumpsContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoAttackPumps}, nil
	case NoCrackBackTrampleContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoCrackBackTrample}, nil
	case BlindGoadContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantBlindGoad}, nil
	case ReGoadContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantReGoad}, nil
	case NoNextKillContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoNextKill}, nil
	case RaceFocusFirstContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantRaceFocusFirst}, nil
	case FlatFocusContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFlatFocus}, nil
	case NoFreeBlocksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoFreeBlocks}, nil
	case NoDeathAttacksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoDeathAttacks}, nil
	case NoTokenTradesContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoTokenTrades}, nil
	case AttritionFocusContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantAttritionFocus}, nil
	case NoRound6AttacksContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoRound6Attacks}, nil
	case NoResolutionManaContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoResolutionMana}, nil
	case NoHasteTapContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantNoHasteTap}, nil
	case FilterLandsNoneContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantFilterLandsNone}, nil
	case PingsSpendBodyContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantPingsSpendBody}, nil
	case EdictPickFlatContestant:
		return SeatSpec{Tier: tiers.Heuristic, Variant: VariantEdictPickFlat}, nil
	}
	t, err := tiers.Parse(s)
	if err != nil {
		return SeatSpec{}, fmt.Errorf("%w, or %q, or %q, or %q, or %q, or %q, or %q, or %q, or %q, or %q, or %q, or %q, or %q, or %q, or %q, or %q, or %q, or %q, or %q, or %q, or %q, or %q", err, BaselineContestant, NoExertContestant, NoPlanContestant, NoTemporaryContestant, NoGrantsContestant, NoIdleAnswersContestant, NoReconfigureContestant, NoOutnumberContestant, NoLandOrderContestant, NoEntryCountersContestant, NoManaSinkContestant, NoModePicksContestant, SpareTokensContestant, RampCurveContestant, SourceCountersContestant, NoRidersContestant,
			CantBlockContestant, NoTeamPumpsContestant, NoStackDoomContestant, NoIdlePumpsContestant, NoUtilityBodiesContestant)
	}
	return SeatSpec{Tier: t}, nil
}

// Contestant is the name the seat is asked for by: its tier, or
// `heuristic-baseline`.
func (s SeatSpec) Contestant() string {
	if s.Variant != "" {
		return string(s.Tier) + "-" + s.Variant
	}
	return string(s.Tier)
}

// Label is the tally key: Name, or the contestant.
func (s SeatSpec) Label() string {
	if strings.TrimSpace(s.Name) != "" {
		return s.Name
	}
	return s.Contestant()
}

// Config is one arena run.
type Config struct {
	// Seats are the contestants, in their game-0 order. At least two.
	Seats []SeatSpec
	// wrapSeat, when set, wraps the policy in chair pos: the tests'
	// way to force one decision and replay the rest (mulligan audit).
	wrapSeat func(pos int, p aiseat.Policy) aiseat.Policy
	// onGame, when set, is handed each game as it is made: the tests'
	// way to read the engine beside a wrapped seat (auto-tapper audit,
	// tap127).
	onGame func(g *game.Game)
	// Games is how many to play. At least one.
	Games int
	// Seed is the first game's seed; game i uses Seed+i, so two runs
	// with different policies are played on the same deals. The seed
	// fixes the deal and the policies' randomness; whether it also
	// fixes the GAME is Lockstep's question.
	Seed uint64
	// Lockstep plays every game on one goroutine: each seat's ordinary
	// act-loop (aiseat.NewStepped / Runner.Step) in seat order, round
	// after round, so a seed replays move for move (#1503). Off — the
	// default — runs one runner goroutine per seat exactly as a live
	// table does, and the scheduler picks which seat acts first after
	// each commit, so a rerun is the same deals and not always the
	// same games.
	//
	// Lockstep also drops the runner's wall-clock holds (MinThink,
	// BlockGrace — see aiseat.NewStepped), because nobody else can act
	// while one seat holds, and it detects a stall exactly rather than
	// on a timer: a full round in which no seat committed anything is a
	// table nothing will move again. Stall is unused.
	//
	// A model seat is still only as reproducible as its endpoint.
	Lockstep bool
	// Rotate moves each spec one chair along per game: spec k sits at
	// position (k+i)%n in game i. On with more than two seats it is
	// the difference between measuring a policy and measuring a
	// chair. Off replays the same seating every game, which is what
	// you want when isolating a single change.
	Rotate bool
	// TurnBudget stops a game that will not end. Default 60.
	TurnBudget int
	// Wall is the per-game deadline. Default 30m — generous, because
	// four model seats on one GPU serialise.
	Wall time.Duration
	// Stall is how long the room's sequence number may stand still
	// before the game is declared stalled. Default 3×MaxThink+15s.
	Stall time.Duration
	// Index is the Scryfall index curated decks and model deck
	// profiles are built from. Nil is fine for BattleDeck runs.
	Index *cards.Index
	// Client is the model transport. Nil refuses a model tier rather
	// than quietly seating Layer A + B under its name — see validate.
	Client model.Client
	// Models overrides the two model ids the funnel asks for.
	Models tiers.Models
	// MaxThink is the model tiers' per-window deadline.
	MaxThink time.Duration
	// Think and MaxTokens are tiers.Options' own: the model's thinking
	// on for every model seat, and the decision calls' reply budget
	// (#2196). Both zero is the shipped behaviour.
	Think     bool
	MaxTokens int
	// Temperature is tiers.Options' own: the sampling temperature of
	// every model seat. Nil, the shipped behaviour, sends none.
	Temperature *float64
	// ModelConfig overrides the funnel's tuning. Nil takes the
	// tier's default. This is the knob every Part 2 lever is A/B'd on.
	ModelConfig *model.Config
	// Runner is the runner pacing. The ZERO VALUE is the arena
	// default and is deliberately not aiseat.DefaultConfig: MinThink
	// 0 (nobody is watching, so there is no reason to hold a decision
	// back) and Narrate off (there is no chat to narrate to). MaxThink
	// is filled per seat from the tier when left at zero.
	//
	// BlockGrace is the ONE field where zero does not mean the arena
	// default: it is filled with PRODUCTION's 4s. It is how long an
	// attacking runner holds its pass during declare-blockers while
	// some defender is still declaring with a legal block to make, and
	// aiseat's own withDefaults does not fill it. Before #1279, with
	// MinThink at 0 and no grace the attacker re-stepped on its own
	// commit and raced the defenders, so combats resolved with
	// systematically fewer blocks than a real table. The engine now
	// completes each defender's declaration explicitly and returns
	// priority to the attacker after the last one (ADR 0045 Decision
	// 38), so no block is lost without it; production's value is kept
	// so a run matches a live table's pacing. A NEGATIVE
	// duration turns the hold off (aiseat treats <= 0 as off), which
	// is the only way to buy back the wall clock it costs;
	// `boteval arena --block-grace 0` spells exactly that.
	Runner aiseat.Config
	// DecisionLog, when set, gets one log file per game.
	DecisionLog *decisionlog.Logger
	// ReplayDir, when set, turns on the room's JSONL replay. Off by
	// default: a four-seat game's replay is ~320 MiB.
	ReplayDir string
	// Log is where the harness and the runners log. Nil discards.
	Log *slog.Logger
	// Lists are decks that exist for this run only, by the deck id a
	// seat names: the decks a draft bot built (#5439). A list is called
	// once a game and returns fresh cards. An id here wins over a
	// synthetic or curated deck of the same name.
	Lists map[string]func() []game.Card
	// StartingLife, when positive, is each seat's starting life: 20 for
	// a two-player game of drafted decks (#5439). Zero leaves the
	// engine's default, which every run before it used.
	StartingLife int
	// Autopass turns on #4734 slice 8's measurement (autopass.go): every
	// priority window any seat is given is read through smart auto-pass at
	// the default settings, and GameResult.Autopass and Summary.Autopass
	// carry the result. Off by default; it reads every decision twice.
	Autopass bool
	// Pressure records, per turn, the attacks, damage, removal and
	// targeting each seat aimed at each other seat, beside both threat
	// reads' leader (pressure.go, #8030); GameResult.Pressure carries it
	// and `boteval pressure` sums it. Off by default.
	Pressure bool
	// Planechase turns the table's Planechase option on before Start
	// (ADR 0216). The caller installs game.PlanarCards; with none,
	// Start refuses (game.ErrNoPlanarCards). Off by default.
	Planechase bool
	// Format is the table's format (ADR 0222 §1), set in the lobby
	// before the starting life: "" is Commander. An Oathbreaker run
	// (ADR 0249) deals Oathbreaker decks.
	Format game.Format
	// TwoHeadedGiant plays every game as a Two-Headed Giant table (CR
	// 810, ADR 0248, #8521): the table option on before Start, four seats,
	// cfg.Seats[0] and [1] one team and [2] and [3] the other in every
	// game (TeamOrder, teams.go), Pressure on, and each game's TeamFire
	// and team winner in the Summary. Off by default.
	TwoHeadedGiant bool
	// Archenemy is the table's Archenemy option, set before Start (ADR
	// 0231): 0 off, game.ArchenemyRandom, or the 1-based chair. The
	// caller installs game.SchemeCards; with none, Start refuses
	// (game.ErrNoSchemeCards). Off by default.
	Archenemy int
	// Emperor plays every game as an Emperor table (CR 809, ADR 0250,
	// #8523): the option on before any seat is added, six seats,
	// cfg.Seats[0..2] one team and [3..5] the other, the middle chair of
	// each its emperor (EmperorTeamOrder, teams.go), Pressure on, and the
	// team tally and teammate fire in the Summary. Off by default.
	Emperor bool
	// Star plays every game as a Star table (ADR 0252, #8524, star.go):
	// the option on before any seat is added, five seats, each
	// position's enemies the two not beside it, Pressure on, and the
	// Star tally in the Summary. Off by default.
	Star bool
	// EmperorTeamSize and EmperorTeams are an Emperor run's layout (CR
	// 809.6, ADR 0250 §12): players a team and how many teams. Zero is
	// CR 809.1's two teams of three. cfg.Seats is then dealt to teams in
	// runs of the team size, and len(cfg.Seats) must be their product.
	EmperorTeamSize int
	EmperorTeams    int
	// Note is free-form text recorded in the report — the model's
	// quantisation, what was being tested, whatever the next reader
	// will wish somebody had written down.
	Note string
}

const (
	defaultTurnBudget = 60
	defaultWall       = 30 * time.Minute
	defaultStallBase  = 15 * time.Second
)

func (c Config) withDefaults() Config {
	if c.TwoHeadedGiant || c.Emperor || c.Star {
		// teams.go, star.go: TeamFire and StarFire are read off the
		// pressure record.
		c.Pressure = true
	}
	if c.TurnBudget <= 0 {
		c.TurnBudget = defaultTurnBudget
	}
	if c.Wall <= 0 {
		c.Wall = defaultWall
	}
	if c.Stall <= 0 {
		c.Stall = 3*c.MaxThink + defaultStallBase
	}
	if c.Runner.BlockGrace == 0 {
		// See Config.Runner. Zero is production's 4s, negative is
		// off; aiseat.Config.withDefaults fills neither.
		c.Runner.BlockGrace = aiseat.DefaultConfig().BlockGrace
	}
	if c.Log == nil {
		c.Log = slog.New(slog.NewTextHandler(discard{}, &slog.HandlerOptions{Level: slog.LevelError}))
	}
	return c
}

// discard is an io.Writer that drops everything, so that the nil-Log
// default costs one method call rather than a nil check at every use.
type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }

// Validate reports the configuration errors worth refusing before a
// single game is played.
func (c Config) Validate() error {
	if len(c.Seats) < 2 {
		return fmt.Errorf("botarena: need at least 2 seats, got %d", len(c.Seats))
	}
	if c.Star && (len(c.Seats) != StarSeats || c.TwoHeadedGiant || c.Emperor) {
		return fmt.Errorf("botarena: a Star table seats %d and plays no other variant, got %d seats", StarSeats, len(c.Seats))
	}
	if max := game.MaxPlayers; len(c.Seats) > max && !c.Emperor && !c.Star {
		return fmt.Errorf("botarena: %d seats, the engine seats at most %d", len(c.Seats), max)
	}
	if !c.Emperor && (c.EmperorTeamSize != 0 || c.EmperorTeams != 0) {
		return fmt.Errorf("botarena: an Emperor layout needs the Emperor option")
	}
	if want := c.emperorSettings().EmperorSeatCount(); c.Emperor && (len(c.Seats) != want || c.TwoHeadedGiant) {
		return fmt.Errorf("botarena: this Emperor table seats %d and is no Two-Headed Giant table, got %d seats", want, len(c.Seats))
	}
	if c.Games < 1 {
		return fmt.Errorf("botarena: need at least 1 game, got %d", c.Games)
	}
	if c.TwoHeadedGiant && len(c.Seats) != TwoHeadedGiantSeats {
		return fmt.Errorf("botarena: a Two-Headed Giant table seats %d, got %d", TwoHeadedGiantSeats, len(c.Seats))
	}
	for i, s := range c.Seats {
		if _, err := tiers.Parse(string(s.Tier)); err != nil {
			return fmt.Errorf("botarena: seat %d: %w", i, err)
		}
		if s.Variant != "" && (!knownVariant(s.Variant) || s.Tier != tiers.Heuristic) {
			return fmt.Errorf("botarena: seat %d: %q is not a contestant (the arena variants are %q, %q and %q)", i, s.Contestant(), BaselineContestant, NoExertContestant, NoPlanContestant)
		}
		// A model tier with no client is the one misconfiguration
		// that would silently corrupt the measurement rather than
		// break it: tiers.New happily builds an `assisted` seat with
		// a nil Client, it plays Layer A + B, and the report says
		// "assisted won 51%" about a heuristic. The lobby refuses the
		// same thing (docs/bot.md, "An unavailable tier is refused,
		// not downgraded"); so does this.
		if s.Tier.NeedsModel() && c.Client == nil {
			return fmt.Errorf("botarena: seat %d is %s, which needs a model endpoint: set --endpoint or $CMDCTRL_OPENAI_ENDPOINT (an %s seat with no client silently plays the heuristic)", i, s.Tier, s.Tier)
		}
		if c.Lists[s.Deck] == nil && !IsSynthetic(s.Deck) && c.Index == nil {
			return fmt.Errorf("botarena: seat %d plays %q, which needs a Scryfall dump: set --dump or $CMDCTRL_SCRYFALL_DUMP", i, s.Deck)
		}
	}
	return nil
}

// knownVariant reports whether v is one of the arena's heuristic
// variants.
func knownVariant(v string) bool {
	if _, ok, err := switchVariant(v); ok {
		return err == nil
	}
	switch v {
	case VariantRampCurve, VariantCopyAsRemoval, VariantCommanderKillCap:
		return true
	case VariantBaseline, VariantNoExert, VariantNoPlan, VariantNoTemporary, VariantNoGrants, VariantNoIdleAnswers, VariantNoReconfigure, VariantNoOutnumber, VariantNoLandOrder, VariantNoEntryCounters, VariantNoManaSink, VariantNoModePicks, VariantSpareTokens, VariantNoRiders:
		return true
	case VariantSourceCounters, VariantNoSpareMana, VariantNoTeamPumps:
		return true
	case VariantNoResolutionMana, VariantTriggerMana:
		return true
	case VariantXPumps:
		return true
	case VariantNoKillDrains:
		return true
	case VariantNoVictimDies:
		return true
	case VariantMaxXLife:
		return true
	case VariantReStack:
		return true
	case VariantCantBlock:
		return true
	case VariantNoHasteTap:
		return true
	case VariantFilterLandsNone:
		return true
	case VariantPingsSpendBody:
		return true
	case VariantEdictPickFlat:
		return true
	case VariantNoStackDoom, VariantNoIdlePumps:
		return true
	case VariantNoMassReturns:
		return true
	case VariantWalkerSolo:
		return true
	case VariantNoEnterSeen:
		return true
	case VariantNoUtilityBodies, VariantNoLethalTrim:
		return true
	case VariantNoCounterRelevance, VariantNoAttackerSweeps:
		return true
	case VariantNoDiscardSources:
		return true
	case VariantLandlessCasts:
		return true
	case VariantNoOthersOnly, VariantSwingBeforeDrain, VariantBlindSacrificeGain:
		return true
	case VariantPinned:
		return true
	case VariantNoFreeFaceUp, VariantFlatRedirects, VariantNoPlayFree, VariantHideawaySearch, VariantExilePutFlat, VariantFreeFights, VariantIdleFreeValue, VariantCopyPickFlat, VariantWalkerKillNet, VariantSwitchPickFlat, VariantImpulsePickRaw, VariantOwnRemovalFlat, VariantCastIgnoresWard, VariantSpareRockDearest, VariantHandRockAnyCast, VariantOwnFightFlat, VariantEnrageUnread, VariantOwnFlickerFlat, VariantIdleKeywordGrant, VariantKeywordChoiceFlat, VariantDestroyAnotherFlat, VariantSacPickFlat, VariantSacEngineFlat, VariantLeftoverTreasures, VariantTargetLoops, VariantTreasureKeptFromRamp, VariantRampSacsCreatures, VariantPaysFromTarget, VariantSpareRockCapped, VariantReserveByAttackers, VariantReserveOverWalkerKill, VariantActivateNow, VariantTapKeepsAttacker, VariantModeBulletsBlind, VariantCopyZeroBody, VariantReStackGrants:
		return true
	case VariantNoExileIndestructible, VariantNoBounceIndestructible, VariantNoBounceModes:
		return true
	case VariantForeignExileFlat:
		return true
	case VariantCrackAnswers, VariantNoBlockerShields, VariantAttackBounceLethal:
		return true
	case VariantConvertFlat:
		return true
	case VariantNoStackShrinks, VariantNoPopulate, VariantNoForcedAttacks, VariantRiderLifeProxy, VariantNoMassGoad:
		return true
	case VariantNoFlickers:
		return true
	case VariantNoRemovalPicks:
		return true
	case VariantNoForeignPicks:
		return true
	case VariantLoyaltyAfterCast:
		return true
	case VariantLoyaltyFlat:
		return true
	case VariantNoActivatedSweepDrains:
		return true
	case VariantNoSweepAftermath:
		return true
	case VariantNoCopySweeps:
		return true
	case VariantNoWastedTargets, VariantNoStackRemoval, VariantTutorWeight1, VariantNoThreatDamage:
		return true
	case VariantEmptyEdicts:
		return true
	case VariantNoOwnRemoval, VariantNoTokenRemoval, VariantNoBeneficialPicks, VariantNoDestroyIndestructible, VariantNoBeneficialRows, VariantNoRummageDraws, VariantNoFreeChoiceValue, VariantNoTargetOutcomes, VariantNoShrinkPicks, VariantNoTapPicks, VariantHoldThroughCleanup, VariantNoKillMargin, VariantLandAuraShare:
		return true
	case VariantNoKillMana, VariantNoSurplusRocks, VariantNoEnteredCounters, VariantNoIdleEquipment:
		return true
	case VariantHoldSpendsColours:
		return true
	case VariantRockWaitsForHold, VariantRockHoldCount:
		return true
	case VariantNoTaxRelief:
		return true
	case VariantNoPickedRemoval, VariantNoSacrificePayoffs, VariantNoPressLeader:
		return true
	case VariantSisterReturnFree:
		return true
	case VariantDiscardMissesGraveyard:
		return true
	case VariantNoSpreadTriggers:
		return true
	case VariantNoLifelinkDrain, VariantNoBlockDrains, VariantNoBlockTargetDrains:
		return true
	case VariantNoAttackPunishers, VariantNoPunisherKill:
		return true
	case VariantNoDrawPunishers, VariantNoSacrificePunishers:
		return true
	case VariantNoTaxBeforeMain, VariantNoLifeLethal, VariantNoCardTax, VariantNoSwingLethal, VariantNoTeamGrowth:
		return true
	case VariantTaxFlat:
		return true
	case VariantNoChoicePicks:
		return true
	case VariantNoScrySources, VariantDrawFitFlat:
		return true
	case VariantRockVetoed:
		return true
	case VariantNoSelection:
		return true
	case VariantNoSacrificeLoss:
		return true
	case VariantNoPassingControl:
		return true
	case VariantNoDoomedLife:
		return true
	case VariantNoSweepPassing:
		return true
	case VariantNoPassingKeep:
		return true
	case VariantNoAdapt:
		return true
	case VariantNoNextLife:
		return true
	case VariantNoFieldTutors:
		return true
	case VariantNoSurveil:
		return true
	case VariantNoPiles:
		return true
	case VariantNoUntapPicks:
		return true
	case VariantNoCommanderFirst:
		return true
	case VariantNoCommanderRows:
		return true
	case VariantNoGodDevotion:
		return true
	case VariantNoBlockCurve:
		return true
	case VariantNoStrikeOrder:
		return true
	case VariantNoGiftPrice:
		return true
	case VariantRaceFreeKills:
		return true
	case VariantRaceSpendsFree:
		return true
	case VariantRaceHoldsReserve:
		return true
	case VariantRaceGangBlind:
		return true
	case VariantRaceNoTrades:
		return true
	case VariantAttritionFreeCommander:
		return true
	case VariantPumpsEarly:
		return true
	case VariantBlockBodies:
		return true
	case VariantAttackBlocked:
		return true
	case VariantAttackLocked:
		return true
	case VariantNoBlockersAtHome:
		return true
	case VariantLookahead:
		return true
	case VariantNoPlayerChoices:
		return true
	case VariantFreeDraws:
		return true
	case VariantHoldsOnceOffered:
		return true
	case VariantNoDrawCount, VariantNoHoldRemoval, VariantNoHoldUp, VariantNoEOTDraws, VariantNoSigWait, VariantNoFlashHold, VariantNoLoyaltyEOT, VariantRemovalOnStack, VariantOpensOnStack, VariantNoBaseX, VariantNoHandX, VariantNoRowSacPayoffs:
		return true
	case VariantChipOpenings, VariantLeftoverAnswers, VariantBenefitThreats, VariantNoBites, VariantLandfallDecks, VariantSearchDecks, VariantEarlyDeaths:
		return true
	case VariantSinkOnStack:
		return true
	case VariantNoWide:
		return true
	case VariantTappedFetch:
		return true
	case VariantSearchLandFlat:
		return true
	case VariantSearchColorsNow:
		return true
	case VariantSearchColorSum:
		return true
	case VariantSearchNextUntapped:
		return true
	case VariantSearchDestBlind:
		return true
	case VariantSearchNoDrop:
		return true
	case VariantComputedManaBlind:
		return true
	case VariantLandGiveUpFlat:
		return true
	case VariantControlTaxPaid:
		return true
	case VariantSearchEntryRaw, VariantSearchLandfallBlind:
		return true
	case VariantPaysUpkeep:
		return true
	case VariantEmptyActivations:
		return true
	case VariantCopyEmptyVat:
		return true
	case VariantKeepDoomedCounters:
		return true
	case VariantDoomedReborn:
		return true
	case VariantKeepWipes:
		return true
	case VariantNoWalkerAttacks:
		return true
	case VariantHitBlind:
		return true
	case VariantNoFreeCounters:
		return true
	case VariantRowBlocker:
		return true
	case VariantFlatTokens:
		return true
	case VariantModePumpFlat:
		return true
	case VariantDorksAttack:
		return true
	case VariantSaversAttack:
		return true
	case VariantFlatAttachHosts:
		return true
	case VariantNoSelfAttackTokens:
		return true
	case VariantNoEngines7:
		return true
	case VariantNoEngines8:
		return true
	case VariantNoEngines9:
		return true
	case VariantNoAnimateAttacks:
		return true
	case VariantDelveFlat:
		return true
	case VariantNoEngines10:
		return true
	case VariantHoldLand, VariantXBeforeLand, VariantNoRampFirst, VariantLandBeforePayoff, VariantOldPayoffOrder, VariantOldBottoms, VariantFloodBottoms, VariantRampNoCover, VariantRampFlatFloor, VariantShipFastMana:
		return true
	case VariantCastBeforeFetch, VariantLateIdleRock:
		return true
	case VariantLandfallPlain, VariantCastEnterFlat:
		return true
	case VariantKeepOneShots:
		return true
	case VariantNoEngines, VariantNoYield:
		return true
	case VariantNoFinishers, VariantNoLethalSearch, VariantNoDeathDrains:
		return true
	case VariantNoDevotionDrains, VariantNoAmplifiers, VariantNoCantBlock, VariantSweepFirst, VariantNoKillOrder:
		return true
	case VariantNoDeadAnyway:
		return true
	case VariantNoMenaceBlocks, VariantNoPayoffMana:
		return true
	case VariantNoBlockerRemoval, VariantNoFaceDownBlocker:
		return true
	case VariantNoOwnAttackPumps, VariantNoAttackPings, VariantNoSelfAttackDamage, VariantNoCounterAnthems, VariantNoFirstStrikeCounters:
		return true
	case VariantNoEngines6:
		return true
	case VariantFullAuraHost:
		return true
	case VariantOwedElsewhere, VariantDiscardsHeld, VariantSelfTargetSac:
		return true
	case VariantPushBiggest:
		return true
	case VariantNoPings, VariantNoLifelinkBlocks, VariantNoAttackTokens, VariantNoKillTracks, VariantNoPushByKill, VariantNoPushFixes, VariantNoFirstStrikeTeam:
		return true
	case VariantNoBestPick, VariantLandFloorAll, VariantNoRemovalThreat, VariantHoldMarked, VariantNoRemovalMana:
		return true
	case VariantFlatLeaderBoost:
		return true
	case VariantNoLordAnthems:
		return true
	case VariantCastMVFlat, VariantNoTieBoost:
		return true
	case VariantBlindTheirCards:
		return true
	case VariantNoDiscardOrder:
		return true
	case VariantNoKeepMana:
		return true
	case VariantNoIdleCrew, VariantNoCrewAttacks:
		return true
	case VariantNoLandTempo:
		return true
	case VariantOldKeeps, VariantShipTwoLands, VariantKeepOneLand:
		return true
	case VariantKeepScrewed, VariantNoLandColours, VariantNoLandText:
		return true
	case VariantKeepFlood:
		return true
	case VariantLandOneTurn:
		return true
	case VariantNoCheckLand, VariantShockFirst, VariantLandSpendOff, VariantNoLandFacts:
		return true
	case VariantPowerUnlockFlat:
		return true
	case VariantLandBeforeBestPayoff:
		return true
	case VariantAttackTokensFlat:
		return true
	case VariantNoCommanderEngine, VariantNoCountedDrawsLast, VariantNoLandSpendRocks:
		return true
	case VariantNoHandFlashback, VariantNoHandRecast, VariantNoBogDredge:
		return true
	case VariantNoKeepAnswers:
		return true
	case VariantNoWipeReserve:
		return true
	case VariantNoCounterThreat:
		return true
	case VariantNoTriggerOrder:
		return true
	case VariantNoTriggerTargets:
		return true
	case VariantFreeXLife:
		return true
	case VariantFreeLife:
		return true
	case VariantFreeResolutionLife:
		return true
	case VariantNoFreeBeforeHold:
		return true
	case VariantNoEnterRemoval:
		return true
	case VariantBlindPunishers:
		return true
	case VariantNoActivatedPumps:
		return true
	case VariantFlatClassLevels:
		return true
	case VariantNoClassEffects:
		return true
	case VariantNoClassCasts:
		return true
	case VariantFreeDamage:
		return true
	case VariantNoGrowth, VariantNoOpposingYield, VariantNoDrawEngines, VariantBlockKillBody:
		return true
	case VariantKeepDescent:
		return true
	case VariantNoProtectionEvasion:
		return true
	case VariantNoLibraryClock:
		return true
	case VariantUpkeepActivations:
		return true
	case VariantAnswersTriggers:
		return true
	case VariantCastOnOwnStack:
		return true
	case VariantNoStackSweeps, VariantNoOpponentAmps:
		return true
	case VariantNoReanimateBlocker, VariantAuraAsBody:
		return true
	case VariantCastOnOwnFetch:
		return true
	case VariantUndeclaredCounters:
		return true
	case VariantLandPickCreatures:
		return true
	case VariantRestun:
		return true
	case VariantHasteStays, VariantHasteCommanderFlat, VariantNoShrinkDeaths, VariantHasteMoveFree:
		return true
	case VariantNoCopyRetargets:
		return true
	case VariantSpendsBeforeSwing:
		return true
	case VariantKillFreeTax, VariantSweepsFreeSaves, VariantDrawsPastNextTurn, VariantNoCombatDoom, VariantWholeSagas, VariantDrawsPastHorizon, VariantKillWipeFirst, VariantKrasisBody, VariantLandUntapsAsRemoval, VariantSpendsBeforeTax, VariantNoLandRefunds:
		return true
	case VariantExilePlaysFlat:
		return true
	case VariantNoPayoffEngines, VariantCommanderCap:
		return true
	case VariantCounterOffersFree, VariantGrantsAnywhere:
		return true
	case VariantFlatCounters:
		return true
	case VariantNoPairBlocks, VariantNoBlockPunish, VariantNoBlockCosts, VariantNoBlockCredits, VariantNoNextAttack, VariantNoCombatGrants, VariantNoTapKeep, VariantNoHalvingHits, VariantChumpUnderFog, VariantBlockOneHit:
		return true
	case VariantFogIgnoresCantCast:
		return true
	case VariantBlockIgnoresPoison, VariantBlockExactKills, VariantBlockSpendsAny, VariantFixedLife, VariantFixedReserve, VariantBlockOwnAmps, VariantBlockFreeGang, VariantNoSourceGrowth, VariantBlockIgnoresSelfSave:
		return true
	case VariantNoBlockPick, VariantNoBlockSaves, VariantNoDrawLadder, VariantNoEOTDrawRoom, VariantNoAttackBounceHold, VariantNoKillGuard, VariantRocksNoLand, VariantNoEdictEngines, VariantPumpCountersFlat, VariantNoSalvage, VariantSalvageOverAnswer:
		return true
	case VariantBlockTrickAnyway:
		return true
	case VariantNoLifeGuard:
		return true
	case VariantNoPowerSweeps:
		return true
	case VariantNoOneShotCasts:
		return true
	case VariantNoCopies:
		return true
	case VariantWalkerMisuse:
		return true
	case VariantFullSurvive:
		return true
	case VariantFlatChoices:
		return true
	case VariantLandTypeFirst:
		return true
	case VariantNoBlockGrowth:
		return true
	case VariantFlatDefenders:
		return true
	case VariantIgnoreWard, VariantBlindFaceDownWard:
		return true
	case VariantWardFloor:
		return true
	case VariantPureShields:
		return true
	case VariantFlatOwnPicks:
		return true
	case VariantOwnSeatFirst:
		return true
	case VariantBareModes:
		return true
	case VariantNoExiledSacrifice:
		return true
	case VariantNoExiledTriggers:
		return true
	case VariantNoPingPrice:
		return true
	case VariantNoSaddleAttacks:
		return true
	case VariantNoOpenFree, VariantNoBounceOff, VariantCrownBlind, VariantCrownUnguarded, VariantInstantCounterBar, VariantNoNinjutsu, VariantCastNinjas, VariantFlatGraveyard, VariantFlatPrecons3, VariantFreeGrantedSacrifice:
		return true
	case VariantNinjutsuBar, VariantNoEOTEdge, VariantSinkSpendsHeld, VariantAttackerPick, VariantBlockerPick, VariantDoomBlockers:
		return true
	case VariantFreeSpecials, VariantShieldLifeOnly, VariantLifeProxyStack:
		return true
	case VariantMillsFree, VariantEarlyFaceBurn:
		return true
	case VariantThreatenRemoval:
		return true
	case VariantBlindSwap:
		return true
	case VariantIdleFree, VariantNoClampDraws, VariantTappedRockSac, VariantClampAnyHost, VariantPlayerPickHarm, VariantDrawPickHarm, VariantFoodLifeNow, VariantCopyPaysBlind, VariantWardKeywordOnly, VariantResuspects:
		return true
	case VariantClampEquipped:
		return true
	case VariantWalkerShareOnly:
		return true
	case VariantEquipFollowsEntry:
		return true
	case VariantDoomedTapWaits:
		return true
	case VariantDeathTokensFree:
		return true
	case VariantClampDeathBlind:
		return true
	case VariantBlockSweepBlind:
		return true
	case VariantLostKeepsCards:
		return true
	case VariantDeathTriggerBlind:
		return true
	case VariantChumpNextTurn:
		return true
	case VariantDeclineDrawsFree:
		return true
	case VariantWalkerLandsFlat:
		return true
	case VariantClampTempKept:
		return true
	case VariantClampWholeLoss:
		return true
	case VariantClampDeathsFree:
		return true
	case VariantImpulseNoMana:
		return true
	case VariantLibraryPickFlat:
		return true
	case VariantTutorFlat, VariantTutorWipeBlind, VariantNoSacrificeKills:
		return true
	case VariantLookPurposeFlat:
		return true
	case VariantEntombBest:
		return true
	case VariantEntombHand:
		return true
	case VariantBounceLandFlat:
		return true
	case VariantManifestDiscards:
		return true
	case VariantNoReturnedCards:
		return true
	case VariantClockFlat:
		return true
	case VariantTokenEngineFlat:
		return true
	case VariantCopyLandFlat:
		return true
	case VariantGiftAtThreat:
		return true
	case VariantSylvanFlat:
		return true
	case VariantFreeRowSinks, VariantInstantSpendsHeld, VariantNoAttackerSave, VariantNoFogSave, VariantNoLifeSave, VariantNoStackLifeSave, VariantNoEvasiveSave:
		return true
	case VariantInstantShrinksX:
		return true
	case VariantStealsDoomed:
		return true
	case VariantOwnCastLifeFree:
		return true
	case VariantPreconRowsFlat:
		return true
	case VariantBlindPicks:
		return true
	case VariantUnusedRows:
		return true
	case VariantNoSweepPlan:
		return true
	case VariantRampBeforeSweep:
		return true
	case VariantSingleTargets:
		return true
	case VariantHeldCounterBlind:
		return true
	case VariantNoSweepDrains:
		return true
	case VariantNoSweepCounts:
		return true
	case VariantChumpOverTrade:
		return true
	case VariantSacGrantBlind:
		return true
	case VariantAttackerSweepBlind:
		return true
	case VariantLowLifePickBlind:
		return true
	case VariantBlockBarsBlind:
		return true
	case VariantAttackBarsBlind:
		return true
	case VariantNoLeftoverDiscards, VariantReshield, VariantFuelPrintedOnly, VariantKeepOneFlat, VariantEquipAsCreature, VariantFightBulletFlat, VariantRaceKeepsForcers, VariantShockPaysBlind, VariantClampTokenBody, VariantTapXFlat, VariantNoShroudWindow, VariantEquipLeavesFresh, VariantOverkillUncapped, VariantOppTopFlat, VariantLookAtTopFlat, VariantCounterBodyOnly, VariantFoodLifeBlind, VariantStrandPick, VariantIdleCostsKept, VariantLandBeforeDiscard, VariantOldLandChoice, VariantNoDrainGain, VariantFreeReturnLife, VariantTakesReanimationTarget, VariantNoReturnAftermath:
		return true
	case VariantCounterSummaryBlind, VariantCounterEachBlind, VariantBecomeCopyFlat:
		return true
	case VariantPlayerBulletDamage:
		return true
	case VariantMVAnimateFlat, VariantPutZeroBody:
		return true
	case VariantPutLandShare, VariantTopUncastable:
		return true
	case VariantReplacementListed, VariantDoomedCastBody:
		return true
	case VariantFreeExileSelf:
		return true
	case VariantPreventShieldHarm:
		return true
	case VariantCasualtyNoCopy:
		return true
	case VariantNinjaHoldOpen, VariantDestroyReadsCost, VariantFreeCreatureSac, VariantUntapUntapped, VariantModePickDamage, VariantRaceKeepsExtras, VariantZeroXDamage:
		return true
	case VariantCounterBulletFlat, VariantPayUntapped, VariantRockFundsNothing:
		return true
	case VariantSpecialOverRamp:
		return true
	case VariantClashTop:
		return true
	case VariantDestroyRestNone:
		return true
	case VariantHandSwapBlind:
		return true
	case VariantCountPickFlat:
		return true
	case VariantNoAttackPumps, VariantNoCrackBackTrample, VariantNoNextKill, VariantRaceFocusFirst, VariantBlindGoad:
		return true
	case VariantReGoad:
		return true
	case VariantFlatFocus, VariantNoFreeBlocks, VariantNoDeathAttacks, VariantNoTokenTrades, VariantAttritionFocus, VariantNoRound6Attacks:
		return true
	}
	return false
}

// Order is the seating for game i: Order(n, i, rotate)[p] is the
// index into Config.Seats of the spec sitting at position p.
//
// The rotation is "spec k sits at position (k+i) mod n", which is the
// cyclic shift that gives every spec every chair exactly Games/n
// times over a run whose length is a multiple of n. Anything fancier
// (a random permutation per game) would need many more games to
// balance and could not be reasoned about from the seed alone.
func Order(n, game int, rotate bool) []int {
	out := make([]int, n)
	for k := 0; k < n; k++ {
		pos := k
		if rotate {
			pos = ((k+game)%n + n) % n
		}
		out[pos] = k
	}
	return out
}

// ChairCounts is the seating a run will actually produce:
// ChairCounts(n, games, rotate)[k][p] is how many of the games spec k
// spends in chair p.
//
// It is recorded with every run because rotation only balances over a
// run whose length is a multiple of the table size, and the residual
// is a turn-order bias of the same order as the effect being
// measured. A finished run has to be auditable on that point rather
// than trusted.
func ChairCounts(n, games int, rotate bool) [][]int {
	if n <= 0 || games <= 0 {
		return nil
	}
	out := make([][]int, n)
	for k := range out {
		out[k] = make([]int, n)
	}
	for i := 0; i < games; i++ {
		for pos, k := range Order(n, i, rotate) {
			out[k][pos]++
		}
	}
	return out
}

// ChairBalanceWarning names the turn-order bias a rotated run cannot
// cancel, or "" when there is none.
//
// Rotation moves each contestant one chair along per game, so it
// balances exactly when the run length is a whole number of
// rotations. The default `--games 10` on a four-seat table is not:
// two contestants get three first-chair games and two get two. Turn
// order in Commander is worth real percentage points, which is the
// same order as the difference an arena run is trying to resolve.
//
// It is a WARNING and not a correction on purpose. Quietly rounding
// the operator's --games up to 12 would spend three unasked-for hours
// of GPU time; quietly rounding it down to 8 would throw two games of
// evidence away. Saying so, and putting the chair histogram in the
// report, leaves the choice where it belongs.
func ChairBalanceWarning(n, games int, rotate bool) string {
	if !rotate || n <= 1 || games <= 0 || games%n == 0 {
		return ""
	}
	extra := games % n
	low := games / n
	lower, upper := games-extra, games-extra+n
	if lower == 0 {
		lower, upper = upper, upper+n
	}
	return fmt.Sprintf("rotation cannot balance turn order: %d games over %d seats is not a whole number of rotations, so %d of the %d contestants sit in each chair %d times and the other %d sit there %d times. Turn order in Commander is worth real percentage points — the same order as the difference being measured. Play %d or %d games for a balanced run; the chair histogram is in the report either way.",
		games, n, extra, n, low+1, n-extra, low, lower, upper)
}

// SeatResult is one spec's game: where it sat, whether it survived,
// and everything its runner and its funnel counted.
type SeatResult struct {
	Spec     SeatSpec `json:"spec"`
	Position int      `json:"position"`
	// Policy is the name the POLICY reported, which is not
	// necessarily the tier that was asked for. A seat whose tier and
	// policy disagree is the one bug this layer cannot otherwise
	// show you, so it is recorded rather than assumed.
	Policy     string `json:"policy"`
	Life       int    `json:"life"`
	Eliminated bool   `json:"eliminated"`
	// LossCause is why an eliminated seat left the game (#6790):
	// "life", "empty_draw", "poison", "commander_damage", "effect" or
	// "concede", or "team" for a seat that went out only because its
	// teammate did (#9351). A self-inflicted loss (a deck drawn out) shows here.
	LossCause string           `json:"loss_cause,omitempty"`
	Runner    aiseat.Stats     `json:"runner"`
	Funnel    *model.Stats     `json:"funnel,omitempty"`
	Meter     rules.MeterStats `json:"meter"`
	// Decision and ModelCall are this seat's own latency
	// distributions for this game, measured from the runner's
	// decision events rather than from the runner's internal ring —
	// the ring holds the most recent 1024 windows and a long game
	// rolls off the front.
	Decision  aiseat.Percentiles `json:"decision_latency"`
	ModelCall aiseat.Percentiles `json:"model_call_latency"`
	// PromptBytesP50 is the median rendered prompt size, zero when
	// this seat assembled no prompts.
	PromptBytesP50 int `json:"prompt_bytes_p50,omitempty"`
	// Cards is this seat's Cards-section tally for this game (ADR 0126
	// §1 item 2): every non-land card of its own it was offered, in how
	// many windows, and how often it took it.
	Cards []CardUse `json:"cards,omitempty"`
	// TurnMana is this seat's ADR 0136 §8 numbers for this game:
	// stranded mana and plan misses (turnmana.go).
	TurnMana TurnMana `json:"turn_mana"`
	// Opening is this seat's mulligans, kept hand and land drops on its
	// own turns 2–4 (opening.go).
	Opening Opening `json:"opening"`

	// raw carries the samples the two distributions above were
	// computed from, so that Run can take a run-wide percentile
	// rather than a percentile of percentiles. Never serialised: a
	// games.jsonl with every latency in it would be enormous and
	// nobody reads it.
	raw *samples
}

// GameResult is one game.
type GameResult struct {
	Seed   uint64       `json:"seed"`
	GameID uuid.UUID    `json:"game_id"`
	Order  []int        `json:"order"`
	Seats  []SeatResult `json:"seats"`
	Turns  int          `json:"turns"`
	State  game.State   `json:"state"`
	// Winner is the POSITION of the single survivor, or of the one
	// player an effect made win with others still in the game (#8316),
	// or -1 when the game ended without one (turn budget, wall clock,
	// stall, a draw, or several winners at once).
	Winner int `json:"winner"`
	// Winners is every winning position when several players won the
	// game at once (Team-Up!, Princess Twilight Sparkle); Winner is then
	// -1 (#8316, effect_winner.go). Empty otherwise.
	Winners []int `json:"winners,omitempty"`
	// Cause is the game's outcome cause (game.OutcomeCause*: a Star
	// table's star_enemies_out, last_standing, effect, ...), empty when
	// the game did not end.
	Cause string `json:"cause,omitempty"`
	// Loops is every loop the server's cycle detector announced in the
	// game (ADR 0253, #10139), as "<kind>/<outcome>: <log line>", so a
	// run can be read for false positives. Empty in an ordinary game.
	Loops []string `json:"loops,omitempty"`
	// TeamSize is an Emperor game's players a team (ADR 0250 §12), so a
	// position's team is position/TeamSize + 1. Zero at every other
	// table.
	TeamSize int           `json:"team_size,omitempty"`
	Elapsed  time.Duration `json:"elapsed_ns"`
	// Stalled is true when the table stopped committing moves. It is
	// REPORTED, not fatal: a stalled game still played twenty turns
	// of real decisions, and throwing those away would lose the
	// evidence that says why it stalled.
	Stalled   bool   `json:"stalled,omitempty"`
	StallDump string `json:"stall_dump,omitempty"`
	// Aborted is true when the RUN's context was cancelled while this
	// game was still being played — a Ctrl-C, not a stall and not a
	// result. The game stopped wherever the cancel found it, so its
	// tallies are a fraction of a game; Run DROPS such a result
	// rather than folding it into every policy's win rate. Never
	// confuse it with Stalled: a stall is evidence about the engine,
	// this is an interruption of the measurement.
	Aborted bool `json:"aborted,omitempty"`
	// DecisionLog and Replay are where this game's artifacts landed.
	DecisionLog string `json:"decision_log,omitempty"`
	Replay      string `json:"replay,omitempty"`
	// DecisionLogStats is the writer's own tally, read after the log
	// was closed and drained. It is reported rather than assumed
	// because the writer is asynchronous and drops rather than
	// blocks a bot seat: a run whose corpus has holes in it should
	// say so on the face of the report, not in a log line nobody
	// kept.
	DecisionLogStats *decisionlog.Stats `json:"decision_log_stats,omitempty"`
	// Autopass is #4734 slice 8's measurement of this game, when
	// Config.Autopass is on.
	Autopass *AutopassReport `json:"autopass,omitempty"`
	// Pressure is Config.Pressure's per-turn, per-seat harm record
	// (pressure.go, #8030). Nil with the switch off.
	Pressure *PressureReport `json:"pressure,omitempty"`
}

// WinnerLabel is the tally key of the winning spec, or "" for none.
func (r GameResult) WinnerLabel() string {
	if r.Winner < 0 && len(r.Winners) > 0 {
		return r.sharedWinnerLabel()
	}
	for _, s := range r.Seats {
		if s.Position == r.Winner {
			return s.Spec.Label()
		}
	}
	return ""
}

// samples are one seat's raw measurements for one game.
type samples struct {
	mu          sync.Mutex
	decision    []time.Duration
	modelCall   []time.Duration
	promptBytes []int
}

// Observe implements aiseat.DecisionObserver. It runs inline on the
// runner's goroutine, so it does nothing but append.
func (s *samples) Observe(ev aiseat.DecisionEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.decision = append(s.decision, ev.Latency)
	if ev.Trace.ModelLatency > 0 {
		s.modelCall = append(s.modelCall, ev.Trace.ModelLatency)
	}
	if p := ev.Trace.Prompt; p != nil {
		n := len(p.User)
		for _, b := range p.System {
			n += len(b)
		}
		s.promptBytes = append(s.promptBytes, n)
	}
}

// fanOut sends every event to each of several observers. The arena
// always has at least one of its own (the latency samples) and
// usually a second (the decision log), and Config carries a single
// Observer slot.
type fanOut []aiseat.DecisionObserver

func (f fanOut) Observe(ev aiseat.DecisionEvent) {
	for _, o := range f {
		o.Observe(ev)
	}
}

// ObserveOwnDeck hands a seat's told decklist to each observer that
// takes one (the decision log, #9968).
func (f fanOut) ObserveOwnDeck(game, seat uuid.UUID, deck []aiseat.DeckCard) {
	for _, o := range f {
		if d, ok := o.(aiseat.OwnDeckObserver); ok {
			d.ObserveOwnDeck(game, seat, deck)
		}
	}
}

// seatMaxThink is the think deadline a seat's runner gets: the caller's
// Runner.MaxThink when set, else the tier's.
//
// #10077: a lockstep game's moves may not depend on how busy the
// machine is. The heuristic reads its window's deadline in its plan,
// rank and lookahead loops and returns a partial pick once it passes, so
// a window that a loaded box stretched past the tier's two seconds
// chose from part of its list, and one deal played two games (an
// Emperor deal at seed 20293202, and seed 156000 under load ~26). So in
// lockstep a seat that needs no model gets the game's wall clock, as
// #7387 gave every `boteval strength` seat (strengthBase): a game that
// reaches it is stopped, not played differently. A model seat keeps its
// tier's deadline, which is how long its endpoint is given, and a
// concurrent game keeps production's, races included.
func seatMaxThink(cfg Config, spec SeatSpec) time.Duration {
	if cfg.Runner.MaxThink > 0 {
		return cfg.Runner.MaxThink
	}
	if cfg.Lockstep && !spec.Tier.NeedsModel() {
		return cfg.withDefaults().Wall
	}
	return spec.Tier.RunnerConfigWith(cfg.MaxThink).MaxThink
}

// Play plays one game and returns what happened.
//
// It is aiseat's playCatalogGame with the stall RETURNED rather than
// fatal, the policies built from tiers rather than hard-coded, and
// the per-seat telemetry kept. order is the seating (see Order); nil
// seats the specs in their configured order.
//
// A stall is not an error. An error is a game that could not be
// STARTED — an unknown deck, a refused player — because that is a
// configuration mistake and playing on would measure nothing.
func Play(ctx context.Context, cfg Config, seed uint64, order []int) (GameResult, error) {
	cfg = cfg.withDefaults()
	if err := cfg.Validate(); err != nil {
		return GameResult{}, err
	}
	n := len(cfg.Seats)
	if order == nil {
		order = Order(n, 0, false)
	}
	if err := checkOrder(order, n); err != nil {
		return GameResult{}, err
	}

	g := game.NewGame()
	if cfg.onGame != nil {
		cfg.onGame(g)
	}
	// ADR 0250: an Emperor table seats six, so the option comes before
	// the seats.
	if err := setEmperor(g, cfg.Emperor, cfg.EmperorTeamSize, cfg.EmperorTeams); err != nil {
		return GameResult{}, err
	}
	// ADR 0252: and a Star table five.
	if err := setStar(g, cfg.Star); err != nil {
		return GameResult{}, err
	}
	for pos := 0; pos < n; pos++ {
		spec := cfg.Seats[order[pos]]
		list, err := seatDeck(cfg, spec)
		if err != nil {
			return GameResult{}, err
		}
		name := fmt.Sprintf("%s%d", spec.Label(), pos)
		if _, err := g.AddPlayer(name, list); err != nil {
			return GameResult{}, fmt.Errorf("botarena: add player %s: %w", name, err)
		}
	}
	// The format first: changing it resets the starting life to the
	// format's own, which an explicit StartingLife then overrides.
	if err := setFormat(g, cfg.Format); err != nil {
		return GameResult{}, err
	}
	if err := setStartingLife(g, cfg.StartingLife); err != nil {
		return GameResult{}, err
	}
	if err := setPlanechase(g, cfg.Planechase); err != nil {
		return GameResult{}, err
	}
	if err := setTwoHeadedGiant(g, cfg.TwoHeadedGiant); err != nil {
		return GameResult{}, err
	}
	if err := setArchenemy(g, cfg.Archenemy); err != nil {
		return GameResult{}, err
	}
	// The same two-stream seeding the whole-game tests use, so an
	// arena game and a test game on the same seed deal the same
	// cards.
	if err := g.StartWithFirstPlayerRoll(rand.New(rand.NewPCG(seed, seed+1))); err != nil {
		return GameResult{}, fmt.Errorf("botarena: start: %w", err)
	}

	room := ws.NewRoom(g, cfg.Log, cfg.ReplayDir)
	res := GameResult{Seed: seed, GameID: g.ID, Order: append([]int(nil), order...), Winner: -1}
	if cfg.Emperor {
		res.TeamSize = cfg.emperorSettings().EffectiveEmperorTeamSize()
	}
	if cfg.ReplayDir != "" {
		res.Replay = filepath.Join(cfg.ReplayDir, "replays", g.ID.String()+".jsonl")
	}

	var gameLog *decisionlog.GameLog
	if cfg.DecisionLog != nil {
		gl, err := cfg.DecisionLog.OpenGame(g.ID)
		if err != nil {
			return GameResult{}, fmt.Errorf("botarena: decision log: %w", err)
		}
		gameLog, res.DecisionLog = gl, gl.Path()
	}

	// The wall deadline gets its OWN cause, so that watchTable can
	// tell "my own deadline fired" from "the operator pressed
	// Ctrl-C". Both are ctx.Err() != nil, and reporting the second as
	// the first writes a stall dump claiming a cause that did not
	// happen — into the file an operator files stall reports from.
	ctx, cancel := context.WithTimeoutCause(ctx, cfg.Wall, errWallClock)
	defer cancel()

	started := time.Now()
	runners := make([]*aiseat.Runner, 0, n)
	seats := make([]SeatResult, 0, n)
	metersAndFunnels := make([]seatInstruments, 0, n)
	tallies := make([]*cardTally, 0, n)
	openings := make([]*openingWatch, 0, n)
	// One for the whole table: a plan miss needs to see the other
	// seats' moves (turnmana.go).
	manaWatch := newTurnManaWatch()
	var passWatch *autopassWatch
	if cfg.Autopass {
		passWatch = newAutopassWatch(n)
	}
	var pressure *pressureWatch
	if cfg.Pressure {
		ids := make([]uuid.UUID, 0, n)
		for _, p := range g.Seats {
			ids = append(ids, p.ID)
		}
		pressure = newPressureWatch(ids)
	}
	seatIDs := make([]uuid.UUID, 0, n)
	for pos, p := range g.Seats {
		spec := cfg.Seats[order[pos]]
		pol, inst, err := newSeat(cfg, spec, seed, pos)
		if err != nil {
			if gameLog != nil {
				_ = gameLog.Close()
			}
			return GameResult{}, err
		}
		if cfg.wrapSeat != nil {
			pol = cfg.wrapSeat(pos, pol)
		}
		raw := &samples{}
		tally := newCardTally()
		rc := cfg.Runner
		rc.MaxThink = seatMaxThink(cfg, spec)
		// Built by appending rather than as a literal: a nil
		// *decisionlog.GameLog in an interface slot is a non-nil
		// interface holding a nil pointer, and calling Observe on it
		// panics on the runner's own goroutine.
		opening := newOpeningWatch(p.ID)
		obs := fanOut{raw, tally, manaWatch, opening}
		if gameLog != nil {
			obs = append(obs, gameLog)
		}
		if passWatch != nil {
			obs = append(obs, passWatch)
		}
		if pressure != nil {
			obs = append(obs, pressure)
		}
		// Guarded the way gameLog is, and for the same reason: a
		// caller that left a nil *decisionlog.GameLog (or any other
		// nil pointer) in the interface slot hands us a non-nil
		// interface holding a nil pointer, and Observe on it panics
		// on the runner's own goroutine, mid-game.
		if !isNilObserver(cfg.Runner.Observer) {
			obs = append(obs, cfg.Runner.Observer)
		}
		rc.Observer = obs
		if cfg.Lockstep {
			runners = append(runners, aiseat.NewStepped(room, p.ID, pol, rc, cfg.Log))
		} else {
			runners = append(runners, aiseat.Start(ctx, room, p.ID, pol, rc, nil, cfg.Log))
		}
		seats = append(seats, SeatResult{Spec: spec, Position: pos, Policy: pol.Name(), raw: raw})
		seatIDs = append(seatIDs, p.ID)
		tallies = append(tallies, tally)
		openings = append(openings, opening)
		metersAndFunnels = append(metersAndFunnels, inst)
	}

	if cfg.Lockstep {
		stepTable(ctx, room, g, runners, cfg, &res)
	} else {
		watchTable(ctx, room, g, cfg, &res)
	}

	cancel()
	for _, r := range runners {
		<-r.Done()
	}
	// Closed only after every runner is done: a runner still in a
	// window would write into a closed file. Close drains the
	// writer, so the stats read after it are final.
	if gameLog != nil {
		// #735's one record per game, written here for the same
		// reason the server's Manager writes it: every seat has
		// exited, so the numbers are final, and it has to land
		// before the file is closed.
		gameLog.ObserveSpend(aiseat.SpendOfRunners(g.ID, runners))
		if err := gameLog.Close(); err != nil {
			cfg.Log.Error("botarena: closing the decision log", "err", err)
		}
		st := gameLog.Stats()
		res.DecisionLogStats = &st
	}

	snap := g.Snapshot()
	res.State, res.Turns, res.Elapsed = snap.State, snap.Turn.Round, time.Since(started)
	g.ReadSnapshot(func() {
		for i, p := range g.Seats {
			seats[i].Life, seats[i].Eliminated = p.Life, p.Eliminated
			seats[i].LossCause = string(p.LossCause)
		}
		// #8316 (effect_winner.go): the last seat standing, or the
		// player an effect made win.
		res.Winner, res.Winners = resultWinners(g.Seats, g.Outcome)
		if g.Outcome != nil {
			res.Cause = g.Outcome.Cause
		}
		res.Loops = detectedLoops(g)
	})
	for i := range seats {
		seats[i].Runner = runners[i].Stats()
		seats[i].Meter = metersAndFunnels[i].meterStats()
		if f := metersAndFunnels[i].funnel; f != nil {
			s := f.Stats()
			seats[i].Funnel = &s
		}
		raw := seats[i].raw
		raw.mu.Lock()
		seats[i].Decision = aiseat.PercentilesOf(raw.decision)
		seats[i].ModelCall = aiseat.PercentilesOf(raw.modelCall)
		seats[i].PromptBytesP50 = medianInt(raw.promptBytes)
		raw.mu.Unlock()
		seats[i].Cards = tallies[i].list()
		seats[i].TurnMana = manaWatch.forSeat(seatIDs[i])
		seats[i].Opening = openings[i].result()
	}
	res.Seats = seats
	if passWatch != nil {
		res.Autopass = passWatch.report()
	}
	if pressure != nil {
		res.Pressure = pressure.report(g)
	}
	return res, nil
}

// setStartingLife applies Config.StartingLife to a game still in its
// lobby. Zero changes nothing: the table keeps the engine's default
// settings, a Commander table's, as every arena run before #5439 did.
func setStartingLife(g *game.Game, life int) error {
	if life <= 0 {
		return nil
	}
	if len(g.Seats) == 0 {
		return errors.New("botarena: starting life: no seat to set it")
	}
	if err := g.UpdateSettings(g.Seats[0].ID, game.SettingsPatch{StartingLife: &life}); err != nil {
		return fmt.Errorf("botarena: starting life: %w", err)
	}
	return nil
}

// isNilObserver reports whether an observer slot is empty — nil, or a
// non-nil interface holding a nil pointer. The second is the trap:
// `var gl *decisionlog.GameLog; cfg.Runner.Observer = gl` compares
// != nil and panics on first use.
func isNilObserver(o aiseat.DecisionObserver) bool {
	if o == nil {
		return true
	}
	switch rv := reflect.ValueOf(o); rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer, reflect.Slice, reflect.UnsafePointer, reflect.Interface:
		return rv.IsNil()
	default:
		return false
	}
}

// seatInstruments are the per-seat measurement handles Play keeps
// hold of: they have to be created before the policy and read after
// the game.
type seatInstruments struct {
	meter  *rules.Meter
	funnel *model.Policy
	// pinnedMeter is a pinned seat's Layer A tally, as JSON of the
	// frozen package's MeterStats (pinned.Seat.MeterJSON). Nil for every
	// other seat.
	pinnedMeter func() []byte
}

// meterStats is the seat's Layer A tally in today's type.
func (inst seatInstruments) meterStats() rules.MeterStats {
	if inst.pinnedMeter != nil {
		var st rules.MeterStats
		if b := inst.pinnedMeter(); len(b) > 0 {
			_ = json.Unmarshal(b, &st) // a field only one side has is dropped, not fatal
		}
		return st
	}
	return inst.meter.Stats()
}

// newSeat builds one seat's policy and the instruments that will be
// read off it.
//
// The meter is PER SEAT, not per table. ADR 0052's report block wants
// the Layer A / B / C share per policy, and for a heuristic seat the
// meter is the only place that share exists (a heuristic seat has no
// model.Stats). One meter shared by a mixed table would add an
// `assisted` seat's absorption to a `heuristic` seat's and make both
// numbers unreadable; the table-wide figure is the sum of these, so
// nothing is lost by splitting them.
func newSeat(cfg Config, spec SeatSpec, seed uint64, pos int) (aiseat.Policy, seatInstruments, error) {
	inst := seatInstruments{meter: &rules.Meter{}}
	opt := tiers.Options{
		Meter:     inst.meter,
		Client:    cfg.Client,
		Models:    cfg.Models,
		MaxThink:  cfg.MaxThink,
		Think:     cfg.Think,
		MaxTokens: cfg.MaxTokens,
		Config:    cfg.ModelConfig,

		Temperature: cfg.Temperature,
		// Seeded from the game seed and the CHAIR, so that a run is
		// reproducible and two random seats at one table are not
		// playing the same moves.
		Rand: rand.NewPCG(seed, uint64(pos)+1),
	}
	if h, ok, err := switchVariant(spec.Variant); err != nil {
		return nil, inst, err
	} else if ok {
		opt.Heuristic = &h
	}
	switch spec.Variant {
	case VariantPinned:
		// The frozen copy is assembled by its own package, because
		// tiers.New only knows today's heuristic. Its Layer A meter is
		// its own type and is read back through JSON.
		ps := pinned.New()
		inst.pinnedMeter = ps.MeterJSON
		return ps.Policy, inst, nil
	case VariantBaseline:
		h := heuristic.BaselineConfig()
		opt.Heuristic = &h
	case VariantCopyAsRemoval:
		h := heuristic.DefaultConfig()
		h.PriceOpposingCopyPicks = false
		opt.Heuristic = &h
	case VariantCommanderKillCap:
		h := heuristic.DefaultConfig()
		h.CommanderKillByRecast = false
		opt.Heuristic = &h
	case VariantRampCurve:
		h := heuristic.DefaultConfig()
		h.PriceRampCurve = true
		opt.Heuristic = &h
	case VariantNoExert:
		h := heuristic.DefaultConfig()
		h.PriceExert = false
		opt.Heuristic = &h
	case VariantNoPlan:
		h := heuristic.DefaultConfig()
		h.PlanTurnMana = false
		opt.Heuristic = &h
	case VariantNoTemporary:
		h := heuristic.DefaultConfig()
		h.PriceTemporaryEffects = false
		opt.Heuristic = &h
	case VariantNoIdleAnswers:
		h := heuristic.DefaultConfig()
		h.PriceAnswerOnlyRows = false
		opt.Heuristic = &h
	case VariantNoReconfigure:
		h := heuristic.DefaultConfig()
		h.PriceReconfigure = false
		opt.Heuristic = &h
	case VariantNoEntryCounters:
		h := heuristic.DefaultConfig()
		h.PriceEntryCounters = false
		opt.Heuristic = &h
	case VariantNoModePicks:
		h := heuristic.DefaultConfig()
		h.PriceModePicks = false
		opt.Heuristic = &h
	case VariantNoLandOrder:
		h := heuristic.DefaultConfig()
		h.OrderLandDrops = false
		opt.Heuristic = &h
	case VariantNoOutnumber:
		h := heuristic.DefaultConfig()
		h.PriceOutnumberLoss = false
		opt.Heuristic = &h
	case VariantNoGrants:
		h := heuristic.DefaultConfig()
		h.PriceGrantSaves = false
		h.PriceEvasionGrants = false
		opt.Heuristic = &h
	case VariantNoManaSink:
		h := heuristic.DefaultConfig()
		h.SinkManaLast = false
		h.PriceGraveyardExile = false
		opt.Heuristic = &h
	case VariantSpareTokens:
		h := heuristic.DefaultConfig()
		h.PriceSpareTokens = true
		opt.Heuristic = &h
	case VariantSourceCounters:
		h := heuristic.DefaultConfig()
		h.PriceSourceCounters = true
		opt.Heuristic = &h
	case VariantNoSpareMana:
		h := heuristic.DefaultConfig()
		h.PriceSpareManaSources = false
		opt.Heuristic = &h
	case VariantNoRiders:
		h := heuristic.DefaultConfig()
		h.PriceRiders = false
		opt.Heuristic = &h
	case VariantNoResolutionMana:
		h := heuristic.DefaultConfig()
		h.PriceResolutionMana = false
		opt.Heuristic = &h
	case VariantTriggerMana:
		h := heuristic.DefaultConfig()
		h.PlanTriggerMana = true
		opt.Heuristic = &h
	case VariantMaxXLife:
		h := heuristic.DefaultConfig()
		h.OfferXLifeSteps = false
		opt.Heuristic = &h
	case VariantXPumps:
		h := heuristic.DefaultConfig()
		h.PriceXPumps = true
		opt.Heuristic = &h
	case VariantReStack:
		h := heuristic.DefaultConfig()
		h.AbilitiesOnStack = false
		opt.Heuristic = &h
	case VariantNoTeamPumps:
		h := heuristic.DefaultConfig()
		h.PriceTeamPumps = false
		opt.Heuristic = &h
	case VariantCantBlock:
		h := heuristic.DefaultConfig()
		h.PriceCantBlock = true
		opt.Heuristic = &h
	case VariantNoHasteTap:
		h := heuristic.DefaultConfig()
		h.PriceHasteTapRows = false
		opt.Heuristic = &h
	case VariantFilterLandsNone:
		h := heuristic.DefaultConfig()
		h.KeepCountsFilterLands = false
		opt.Heuristic = &h
	case VariantPingsSpendBody:
		h := heuristic.DefaultConfig()
		h.PingsKeepTheBody = false
		opt.Heuristic = &h
	case VariantEdictPickFlat:
		h := heuristic.DefaultConfig()
		h.PriceEdictPicks = false
		opt.Heuristic = &h
	case VariantNoStackDoom:
		h := heuristic.DefaultConfig()
		h.PriceStackDoom = false
		opt.Heuristic = &h
	case VariantNoIdlePumps:
		h := heuristic.DefaultConfig()
		h.PriceIdlePumps = false
		opt.Heuristic = &h
	case VariantNoUtilityBodies:
		h := heuristic.DefaultConfig()
		h.PriceUtilityBodies = false
		opt.Heuristic = &h
	case VariantNoLethalTrim:
		h := heuristic.DefaultConfig()
		h.TrimLethalPush = false
		opt.Heuristic = &h
	case VariantNoCounterRelevance:
		h := heuristic.DefaultConfig()
		h.PriceCounterRelevance = false
		opt.Heuristic = &h
	case VariantNoAttackerSweeps:
		h := heuristic.DefaultConfig()
		h.PriceAttackerSweeps = false
		opt.Heuristic = &h
	case VariantNoExileIndestructible:
		h := heuristic.DefaultConfig()
		h.ExileIgnoresIndestructible = false
		opt.Heuristic = &h
	case VariantNoBounceIndestructible:
		h := heuristic.DefaultConfig()
		h.BounceIgnoresIndestructible = false
		opt.Heuristic = &h
	case VariantNoBounceModes:
		h := heuristic.DefaultConfig()
		h.BounceModesIgnoreIndestructible = false
		opt.Heuristic = &h
	case VariantNoPopulate:
		h := heuristic.DefaultConfig()
		h.PricePopulateProliferate = false
		opt.Heuristic = &h
	case VariantNoForcedAttacks:
		h := heuristic.DefaultConfig()
		h.PriceForcedAttacks = false
		opt.Heuristic = &h
	case VariantRiderLifeProxy:
		h := heuristic.DefaultConfig()
		h.RiderRowsPayLife = false
		opt.Heuristic = &h
	case VariantNoMassGoad:
		h := heuristic.DefaultConfig()
		h.PriceMassGoad = false
		opt.Heuristic = &h
	case VariantNoStackShrinks:
		h := heuristic.DefaultConfig()
		h.StackShrinkPicks = false
		opt.Heuristic = &h
	case VariantNoFlickers:
		h := heuristic.DefaultConfig()
		h.PriceFlickers = false
		opt.Heuristic = &h
	case VariantNoRemovalPicks:
		h := heuristic.DefaultConfig()
		h.ExileIgnoresIndestructible = false
		h.StackShrinkPicks = false
		h.PriceFlickers = false
		opt.Heuristic = &h
	case VariantNoForeignPicks:
		h := heuristic.DefaultConfig()
		h.PriceForeignPermanentPicks = false
		opt.Heuristic = &h
	case VariantLoyaltyAfterCast:
		h := heuristic.DefaultConfig()
		h.LoyaltyBeforeCast = false
		opt.Heuristic = &h
	case VariantLoyaltyFlat:
		h := heuristic.DefaultConfig()
		h.Weights.SpareLoyalty = 0
		opt.Heuristic = &h
	case VariantNoActivatedSweepDrains:
		h := heuristic.DefaultConfig()
		h.PriceActivatedSweepDrains = false
		opt.Heuristic = &h
	case VariantNoSweepAftermath:
		h := heuristic.DefaultConfig()
		h.PriceSweepAftermath = false
		opt.Heuristic = &h
	case VariantNoCopySweeps:
		h := heuristic.DefaultConfig()
		h.PriceForeignPermanentPicks = false
		h.PriceActivatedSweepDrains = false
		h.PriceSweepAftermath = false
		opt.Heuristic = &h
	case VariantNoWastedTargets:
		h := heuristic.DefaultConfig()
		h.PriceWastedTargets = false
		opt.Heuristic = &h
	case VariantEmptyEdicts:
		h := heuristic.DefaultConfig()
		h.EmptyEdictBullets = false
		opt.Heuristic = &h
	case VariantNoStackRemoval:
		h := heuristic.DefaultConfig()
		h.PriceStackRemoval = false
		opt.Heuristic = &h
	case VariantNoOwnRemoval:
		h := heuristic.DefaultConfig()
		h.PriceOwnRemoval = false
		opt.Heuristic = &h
	case VariantNoTokenRemoval:
		h := heuristic.DefaultConfig()
		h.TokenRemovalShare = 1
		opt.Heuristic = &h
	case VariantNoBeneficialPicks:
		h := heuristic.DefaultConfig()
		h.PriceBeneficialPicks = false
		opt.Heuristic = &h
	case VariantNoOthersOnly:
		h := heuristic.DefaultConfig()
		h.DrainOthersOnly = false
		opt.Heuristic = &h
	case VariantSwingBeforeDrain:
		h := heuristic.DefaultConfig()
		h.DrainBeforeSwing = false
		opt.Heuristic = &h
	case VariantBlindSacrificeGain:
		h := heuristic.DefaultConfig()
		h.DrainCountsSacrificeGain = false
		opt.Heuristic = &h
	case VariantNoDestroyIndestructible:
		h := heuristic.DefaultConfig()
		h.PriceDestroyIndestructible = false
		opt.Heuristic = &h
	case VariantNoKillDrains:
		h := heuristic.DefaultConfig()
		h.PriceKillDrains = false
		opt.Heuristic = &h
	case VariantNoVictimDies:
		h := heuristic.DefaultConfig()
		h.PriceVictimDies = false
		h.PriceCountedTokens = false
		opt.Heuristic = &h
	case VariantNoBeneficialRows:
		h := heuristic.DefaultConfig()
		h.PriceBeneficialRows = false
		opt.Heuristic = &h
	case VariantNoRummageDraws:
		h := heuristic.DefaultConfig()
		h.PriceRummageDraws = false
		opt.Heuristic = &h
	case VariantNoPassingControl:
		h := heuristic.DefaultConfig()
		h.PricePassingControl = false
		opt.Heuristic = &h
	case VariantHoldSpendsColours:
		h := heuristic.DefaultConfig()
		h.HoldKeepsColours = false
		opt.Heuristic = &h
	case VariantRockWaitsForHold:
		h := heuristic.DefaultConfig()
		h.RockBeforeAnyHold = false
		opt.Heuristic = &h
	case VariantRockHoldCount:
		h := heuristic.DefaultConfig()
		h.RockKeepsHoldColours = false
		opt.Heuristic = &h
	case VariantNoSweepPassing:
		h := heuristic.DefaultConfig()
		h.SweepPassingControl = false
		opt.Heuristic = &h
	case VariantNoPassingKeep:
		h := heuristic.DefaultConfig()
		h.KeepAnswerForPassing = false
		opt.Heuristic = &h
	case VariantNoAdapt:
		h := heuristic.DefaultConfig()
		h.PriceAdapt = false
		opt.Heuristic = &h
	case VariantNoNextLife:
		h := heuristic.DefaultConfig()
		h.PriceNextSpellLife = false
		opt.Heuristic = &h
	case VariantNoFieldTutors:
		h := heuristic.DefaultConfig()
		h.PriceBattlefieldTutors = false
		opt.Heuristic = &h
	case VariantNoFreeChoiceValue:
		h := heuristic.DefaultConfig()
		h.PriceFreeChoiceValue = false
		opt.Heuristic = &h
	case VariantNoMassReturns:
		h := heuristic.DefaultConfig()
		h.PriceMassReturns = false
		opt.Heuristic = &h
	case VariantWalkerSolo:
		h := heuristic.DefaultConfig()
		h.AttackWalkerGangs = false
		opt.Heuristic = &h
	case VariantNoEnterSeen:
		h := heuristic.DefaultConfig()
		h.RememberEnterPayoffs = false
		opt.Heuristic = &h
	case VariantNoTargetOutcomes:
		h := heuristic.DefaultConfig()
		h.PriceTargetOutcomes = false
		opt.Heuristic = &h
	case VariantNoKillMana:
		h := heuristic.DefaultConfig()
		h.KillPricesManaCreatures = false
		opt.Heuristic = &h
	case VariantNoSurplusRocks:
		h := heuristic.DefaultConfig()
		h.SurplusRocks = false
		opt.Heuristic = &h
	case VariantNoIdleEquipment:
		h := heuristic.DefaultConfig()
		h.IdleEquipmentKeep = 0
		opt.Heuristic = &h
	case VariantNoTaxRelief:
		h := heuristic.DefaultConfig()
		h.PriceAttackTaxRelief = false
		opt.Heuristic = &h
	case VariantNoEnteredCounters:
		h := heuristic.DefaultConfig()
		h.PriceEnteredCounters = false
		opt.Heuristic = &h
	case VariantNoAttackPunishers:
		h := heuristic.DefaultConfig()
		h.AttackPunishers = false
		opt.Heuristic = &h
	case VariantNoPunisherKill:
		h := heuristic.DefaultConfig()
		h.PunisherKill = false
		opt.Heuristic = &h
	case VariantNoPickedRemoval:
		h := heuristic.DefaultConfig()
		h.PricePickedRemoval = false
		h.RemovalSeesAttackGrowth = false
		opt.Heuristic = &h
	case VariantNoSacrificePayoffs:
		h := heuristic.DefaultConfig()
		h.PriceSacrificePayoffs = false
		opt.Heuristic = &h
	case VariantSisterReturnFree:
		h := heuristic.DefaultConfig()
		h.SacrificeReturnsTarget = false
		opt.Heuristic = &h
	case VariantDiscardMissesGraveyard:
		h := heuristic.DefaultConfig()
		h.DiscardSeesGraveyard = false
		opt.Heuristic = &h
	case VariantNoPressLeader:
		h := heuristic.DefaultConfig()
		h.PressRunawayLeader = false
		opt.Heuristic = &h
	case VariantNoSpreadTriggers:
		h := heuristic.DefaultConfig()
		h.SpreadTriggerPicks = false
		opt.Heuristic = &h
	case VariantNoLifelinkDrain:
		h := heuristic.DefaultConfig()
		h.LifelinkTeamDrain = false
		opt.Heuristic = &h
	case VariantNoBlockTargetDrains:
		h := heuristic.DefaultConfig()
		h.BlockTargetDrains = false
		opt.Heuristic = &h
	case VariantNoBlockDrains:
		h := heuristic.DefaultConfig()
		h.BlockLifeGainDrains = false
		opt.Heuristic = &h
	case VariantNoDrawPunishers:
		h := heuristic.DefaultConfig()
		h.PriceDrawPunishers = false
		opt.Heuristic = &h
	case VariantNoSacrificePunishers:
		h := heuristic.DefaultConfig()
		h.PriceSacrificePunishers = false
		opt.Heuristic = &h
	case VariantNoShrinkPicks:
		h := heuristic.DefaultConfig()
		h.PriceShrinkPicks = false
		opt.Heuristic = &h
	case VariantNoTapPicks:
		h := heuristic.DefaultConfig()
		h.PriceTapPicks = false
		opt.Heuristic = &h
	case VariantLandAuraShare:
		h := heuristic.DefaultConfig()
		h.WholeLandAuraBenefit = false
		opt.Heuristic = &h
	case VariantHoldThroughCleanup:
		h := heuristic.DefaultConfig()
		h.ReleaseBeforeCleanup = false
		opt.Heuristic = &h
	case VariantNoKillMargin:
		h := heuristic.DefaultConfig()
		h.MarginAtAnswerableKill = false
		opt.Heuristic = &h
	case VariantTutorWeight1:
		h := heuristic.DefaultConfig()
		h.TutorWeight = 1.00
		opt.Heuristic = &h
	case VariantNoDiscardSources:
		h := heuristic.DefaultConfig()
		h.DiscardBySources = false
		opt.Heuristic = &h
	case VariantNoTaxBeforeMain:
		h := heuristic.DefaultConfig()
		h.PriceTaxBeforeMain = false
		opt.Heuristic = &h
	case VariantTaxFlat:
		h := heuristic.DefaultConfig()
		h.TaxReadsMainPhase = false
		opt.Heuristic = &h
	case VariantNoLifeLethal:
		h := heuristic.DefaultConfig()
		h.LethalHitByLife = false
		opt.Heuristic = &h
	case VariantNoSwingLethal:
		h := heuristic.DefaultConfig()
		h.CommanderSwingLethal = false
		opt.Heuristic = &h
	case VariantNoTeamGrowth:
		h := heuristic.DefaultConfig()
		h.CommanderReadsTeamGrowth = false
		opt.Heuristic = &h
	case VariantNoCardTax:
		h := heuristic.DefaultConfig()
		h.TaxManaPerCard = 0
		h.ReadPromptLife = false
		opt.Heuristic = &h
	case VariantNoChoicePicks:
		h := heuristic.DefaultConfig()
		h.PriceUntapPicks = false
		h.PricePiles = false
		h.PriceSurveil = false
		h.PriceSacrificeLoss = false
		h.ScryBySources = false
		opt.Heuristic = &h
	case VariantNoScrySources:
		h := heuristic.DefaultConfig()
		h.ScryBySources = false
		opt.Heuristic = &h
	case VariantDrawFitFlat:
		h := heuristic.DefaultConfig()
		h.DrawFitsMana = false
		opt.Heuristic = &h
	case VariantRockVetoed:
		h := heuristic.DefaultConfig()
		h.IdleRockPastWaits = false
		opt.Heuristic = &h
	case VariantNoSelection:
		h := heuristic.DefaultConfig()
		h.HoldSelectionForEndStep = false
		h.PricePileHalf = false
		opt.Heuristic = &h
	case VariantNoSacrificeLoss:
		h := heuristic.DefaultConfig()
		h.PriceSacrificeLoss = false
		opt.Heuristic = &h
	case VariantNoDoomedLife:
		h := heuristic.DefaultConfig()
		h.DoomedLifeOutlets = false
		opt.Heuristic = &h
	case VariantNoSurveil:
		h := heuristic.DefaultConfig()
		h.PriceSurveil = false
		opt.Heuristic = &h
	case VariantNoPiles:
		h := heuristic.DefaultConfig()
		h.PricePiles = false
		opt.Heuristic = &h
	case VariantNoUntapPicks:
		h := heuristic.DefaultConfig()
		h.PriceUntapPicks = false
		opt.Heuristic = &h
	case VariantNoThreatDamage:
		h := heuristic.DefaultConfig()
		h.ThreatWeightedAttacks = false
		opt.Heuristic = &h
	case VariantNoCommanderFirst:
		h := heuristic.DefaultConfig()
		h.CommanderFirstCastBonus = 0
		opt.Heuristic = &h
	case VariantNoCommanderRows:
		h := heuristic.DefaultConfig()
		h.PriceCommandZoneRows = false
		opt.Heuristic = &h
	case VariantNoGodDevotion:
		h := heuristic.DefaultConfig()
		h.PriceGodDevotion = false
		opt.Heuristic = &h
	case VariantNoBlockCurve:
		h := heuristic.DefaultConfig()
		h.BlockLifeCurve = false
		opt.Heuristic = &h
	case VariantNoStrikeOrder:
		h := heuristic.DefaultConfig()
		h.AttackStrikeOrder = false
		opt.Heuristic = &h
	case VariantNoGiftPrice:
		h := heuristic.DefaultConfig()
		h.PriceGifts = false
		opt.Heuristic = &h
	case VariantRaceFreeKills:
		h := heuristic.DefaultConfig()
		h.RaceRefusesFreeKills = false
		opt.Heuristic = &h
	case VariantRaceSpendsFree:
		h := heuristic.DefaultConfig()
		h.RaceSparesFreeKills = false
		opt.Heuristic = &h
	case VariantRaceHoldsReserve:
		h := heuristic.DefaultConfig()
		h.RaceSpendsSpareReserve = false
		opt.Heuristic = &h
	case VariantRaceGangBlind:
		h := heuristic.DefaultConfig()
		h.RaceFindsGangKill = false
		opt.Heuristic = &h
	case VariantRaceNoTrades:
		h := heuristic.DefaultConfig()
		h.RaceDefenderTrades = false
		opt.Heuristic = &h
	case VariantAttritionFreeCommander:
		h := heuristic.DefaultConfig()
		h.AttritionPricesCommander = false
		opt.Heuristic = &h
	case VariantPumpsEarly:
		h := heuristic.DefaultConfig()
		h.HoldTeamPumps = false
		opt.Heuristic = &h
	case VariantBlockBodies:
		h := heuristic.DefaultConfig()
		h.BlockTradesByCard = false
		opt.Heuristic = &h
	case VariantAttackBlocked:
		h := heuristic.DefaultConfig()
		h.AttackOpenSeats = false
		opt.Heuristic = &h
	case VariantAttackLocked:
		h := heuristic.DefaultConfig()
		h.ReadLockedLife = false
		opt.Heuristic = &h
	case VariantNoBlockersAtHome:
		h := heuristic.DefaultConfig()
		h.AttackKeepsBlockers = false
		opt.Heuristic = &h
	case VariantLookahead:
		h := heuristic.LookaheadConfig()
		opt.Heuristic = &h
	case VariantNoPlayerChoices:
		h := heuristic.DefaultConfig()
		h.PricePlayerChoices = false
		opt.Heuristic = &h
	case VariantFreeDraws:
		h := heuristic.DefaultConfig()
		h.PriceSymmetricDraws = false
		opt.Heuristic = &h
	case VariantNoDrawCount:
		h := heuristic.DefaultConfig()
		h.PriceCountedDraws = false
		h.PriceDrawRoom = false
		opt.Heuristic = &h
	case VariantNoEngines:
		h := heuristic.DefaultConfig()
		h.PricePlaneswalkerLoyalty = false
		h.PriceSacOutlets = false
		opt.Heuristic = &h
	case VariantNoYield:
		h := heuristic.DefaultConfig()
		h.PriceEngineYield = false
		opt.Heuristic = &h
	case VariantNoFinishers:
		h := heuristic.DefaultConfig()
		h.PriceFinishers = false
		opt.Heuristic = &h
	case VariantNoDevotionDrains:
		h := heuristic.DefaultConfig()
		h.DevotionDrains = false
		opt.Heuristic = &h
	case VariantNoAmplifiers:
		h := heuristic.DefaultConfig()
		h.DamageAmplifiers = false
		opt.Heuristic = &h
	case VariantNoCantBlock:
		h := heuristic.DefaultConfig()
		h.CantBlockSpells = false
		opt.Heuristic = &h
	case VariantNoBlockerRemoval:
		h := heuristic.DefaultConfig()
		h.KillRemovesBlockers = false
		opt.Heuristic = &h
	case VariantNoFaceDownBlocker:
		h := heuristic.DefaultConfig()
		h.KillCountsFaceDown = false
		opt.Heuristic = &h
	case VariantSweepFirst:
		h := heuristic.DefaultConfig()
		h.SweepAfterKill = false
		opt.Heuristic = &h
	case VariantNoKillOrder:
		h := heuristic.DefaultConfig()
		h.DevelopAfterKill = false
		h.LandBeforeKill = false
		opt.Heuristic = &h
	case VariantNoDeadAnyway:
		h := heuristic.DefaultConfig()
		h.DeadAnywayAttacks = false
		opt.Heuristic = &h
	case VariantNoMenaceBlocks:
		h := heuristic.DefaultConfig()
		h.MenaceBlocks = false
		opt.Heuristic = &h
	case VariantNoPayoffMana:
		h := heuristic.DefaultConfig()
		h.PayoffManaEngines = false
		opt.Heuristic = &h
	case VariantNoOwnAttackPumps:
		h := heuristic.DefaultConfig()
		h.OwnAttackPumps = false
		opt.Heuristic = &h
	case VariantNoAttackPings:
		h := heuristic.DefaultConfig()
		h.AttackPings = false
		opt.Heuristic = &h
	case VariantNoSelfAttackDamage:
		h := heuristic.DefaultConfig()
		h.SelfAttackDamage = false
		opt.Heuristic = &h
	case VariantNoCounterAnthems:
		h := heuristic.DefaultConfig()
		h.CounterAnthems = false
		opt.Heuristic = &h
	case VariantNoFirstStrikeCounters:
		h := heuristic.DefaultConfig()
		h.FirstStrikeHitCounters = false
		opt.Heuristic = &h
	case VariantFullAuraHost:
		h := heuristic.DefaultConfig()
		h.ShareAuraBenefit = false
		opt.Heuristic = &h
	case VariantOwedElsewhere:
		h := heuristic.DefaultConfig()
		h.OwedJoinsKill = false
		opt.Heuristic = &h
	case VariantDiscardsHeld:
		h := heuristic.DefaultConfig()
		h.DiscardKeepsHeldPick = false
		opt.Heuristic = &h
	case VariantSelfTargetSac:
		h := heuristic.DefaultConfig()
		h.VoidSelfTargetSacrifice = false
		opt.Heuristic = &h
	case VariantPushBiggest:
		h := heuristic.DefaultConfig()
		h.PushLeastPower = false
		opt.Heuristic = &h
	case VariantNoLethalSearch:
		h := heuristic.DefaultConfig()
		h.SearchLethal = false
		opt.Heuristic = &h
	case VariantNoPings:
		h := heuristic.DefaultConfig()
		h.PingKills = false
		opt.Heuristic = &h
	case VariantNoLifelinkBlocks:
		h := heuristic.DefaultConfig()
		h.LifelinkBlocks = false
		opt.Heuristic = &h
	case VariantNoAttackTokens:
		h := heuristic.DefaultConfig()
		h.AttackTokensInKill = false
		opt.Heuristic = &h
	case VariantNoKillTracks:
		h := heuristic.DefaultConfig()
		h.KillTracksNow = false
		opt.Heuristic = &h
	case VariantNoPushByKill:
		h := heuristic.DefaultConfig()
		h.PushByKill = false
		opt.Heuristic = &h
	case VariantNoPushFixes:
		h := heuristic.DefaultConfig()
		h.KillTracksNow = false
		h.PushByKill = false
		opt.Heuristic = &h
	case VariantNoFirstStrikeTeam:
		h := heuristic.DefaultConfig()
		h.FirstStrikeTeam = false
		opt.Heuristic = &h
	case VariantNoBestPick:
		h := heuristic.DefaultConfig()
		h.KeepBestPick = false
		opt.Heuristic = &h
	case VariantBlindTheirCards:
		h := heuristic.DefaultConfig()
		h.CastSeesOpponentCards = false
		opt.Heuristic = &h
	case VariantNoRemovalThreat:
		h := heuristic.DefaultConfig()
		h.RemovalByThreat = false
		opt.Heuristic = &h
	case VariantFlatLeaderBoost:
		h := heuristic.DefaultConfig()
		h.GradeLeaderBoost = false
		opt.Heuristic = &h
	case VariantNoLordAnthems:
		h := heuristic.DefaultConfig()
		h.PriceLordAnthems = false
		opt.Heuristic = &h
	case VariantCastMVFlat:
		h := heuristic.DefaultConfig()
		h.PriceCastMVDamage = false
		h.EnterDoomSkipsClock = false
		h.LeaderTieRatio = 1
		opt.Heuristic = &h
	case VariantNoTieBoost:
		h := heuristic.DefaultConfig()
		h.LeaderTieRatio = 1
		opt.Heuristic = &h
	case VariantHoldMarked:
		h := heuristic.DefaultConfig()
		h.ReleaseMarkedKills = false
		opt.Heuristic = &h
	case VariantNoRemovalMana:
		h := heuristic.DefaultConfig()
		h.HoldRemovalMana = false
		opt.Heuristic = &h
	case VariantLandFloorAll:
		h := heuristic.DefaultConfig()
		h.LandFloorCountsHand = false
		opt.Heuristic = &h
	case VariantNoDeathDrains:
		h := heuristic.DefaultConfig()
		h.DeathDrains = false
		opt.Heuristic = &h
	case VariantNoEngines6:
		h := heuristic.DefaultConfig()
		h.PriceTeamCounters = false
		h.DeathsAnyCreature = false
		opt.Heuristic = &h
	case VariantKeepWipes:
		h := heuristic.DefaultConfig()
		h.DeadWipeKeepShare = 0
		opt.Heuristic = &h
	case VariantKeepDoomedCounters:
		h := heuristic.DefaultConfig()
		h.DoomedCounters = false
		opt.Heuristic = &h
	case VariantDoomedReborn:
		h := heuristic.DefaultConfig()
		h.DoomedAtFirstSight = false
		opt.Heuristic = &h
	case VariantPaysUpkeep:
		h := heuristic.DefaultConfig()
		h.PriceOwnUpkeep = false
		opt.Heuristic = &h
	case VariantEmptyActivations:
		h := heuristic.DefaultConfig()
		h.RefuseEmptyActivations = false
		opt.Heuristic = &h
	case VariantCopyEmptyVat:
		h := heuristic.DefaultConfig()
		h.RefuseEmptyCopyRows = false
		opt.Heuristic = &h
	case VariantTappedFetch:
		h := heuristic.DefaultConfig()
		h.SearchUntappedLands = false
		opt.Heuristic = &h
	case VariantSearchLandFlat:
		h := heuristic.DefaultConfig()
		h.SearchLandFit = false
		opt.Heuristic = &h
	case VariantSearchColorsNow:
		h := heuristic.DefaultConfig()
		h.SearchColorsAhead = false
		opt.Heuristic = &h
	case VariantSearchColorSum:
		h := heuristic.DefaultConfig()
		h.SearchFillsShortColor = false
		opt.Heuristic = &h
	case VariantSearchNextUntapped:
		h := heuristic.DefaultConfig()
		h.SearchNextTurnAnyEntry = false
		opt.Heuristic = &h
	case VariantSearchDestBlind:
		h := heuristic.DefaultConfig()
		h.SearchReadsDest = false
		opt.Heuristic = &h
	case VariantSearchNoDrop:
		h := heuristic.DefaultConfig()
		h.NextTurnHandLand = false
		opt.Heuristic = &h
	case VariantComputedManaBlind:
		h := heuristic.DefaultConfig()
		h.ReadComputedMana = false
		opt.Heuristic = &h
	case VariantLandGiveUpFlat:
		h := heuristic.DefaultConfig()
		h.LandGiveUpColors = false
		opt.Heuristic = &h
	case VariantSearchLandfallBlind:
		h := heuristic.DefaultConfig()
		h.SearchLaterLandfall = false
		opt.Heuristic = &h
	case VariantControlTaxPaid:
		h := heuristic.DefaultConfig()
		h.PriceControlTax = false
		opt.Heuristic = &h
	case VariantSearchEntryRaw:
		h := heuristic.DefaultConfig()
		h.SearchEntryByBoard = false
		opt.Heuristic = &h
	case VariantNoWide:
		h := heuristic.DefaultConfig()
		h.AttackWide = false
		opt.Heuristic = &h
	case VariantNoHoldRemoval:
		h := heuristic.DefaultConfig()
		h.HoldInstantRemoval = false
		opt.Heuristic = &h
	case VariantHoldsOnceOffered:
		h := heuristic.DefaultConfig()
		h.OnceOfferedCastsSkipHolds = false
		opt.Heuristic = &h
	case VariantChipOpenings:
		h := heuristic.DefaultConfig()
		h.HoldOpensAttackMin = 0
		opt.Heuristic = &h
	case VariantLeftoverAnswers:
		h := heuristic.DefaultConfig()
		h.LeftoverKeepsAnswers = false
		opt.Heuristic = &h
	case VariantBenefitThreats:
		h := heuristic.DefaultConfig()
		h.BenefitsNoThreat = false
		opt.Heuristic = &h
	case VariantNoBites:
		h := heuristic.DefaultConfig()
		h.PriceBites = false
		opt.Heuristic = &h
	case VariantLandfallDecks:
		h := heuristic.DefaultConfig()
		h.LandfallKeepsLibrary = false
		opt.Heuristic = &h
	case VariantSearchDecks:
		h := heuristic.DefaultConfig()
		h.SearchKeepsLibrary = false
		opt.Heuristic = &h
	case VariantEarlyDeaths:
		h := heuristic.DefaultConfig()
		h.EarlyDeathGrowth = false
		opt.Heuristic = &h
	case VariantNoWalkerAttacks:
		h := heuristic.DefaultConfig()
		h.AttackPlaneswalkers = false
		opt.Heuristic = &h
	case VariantHitBlind:
		h := heuristic.DefaultConfig()
		h.AttackPricesHitTriggers = false
		opt.Heuristic = &h
	case VariantNoFreeCounters:
		h := heuristic.DefaultConfig()
		h.PriceUntappedSourceCounters = false
		opt.Heuristic = &h
	case VariantRowBlocker:
		h := heuristic.DefaultConfig()
		h.PurposedRowsKeepBlocker = false
		opt.Heuristic = &h
	case VariantFlatTokens:
		h := heuristic.DefaultConfig()
		h.PriceTokenBodies = false
		opt.Heuristic = &h
	case VariantModePumpFlat:
		h := heuristic.DefaultConfig()
		h.PriceModeTeamPumps = false
		opt.Heuristic = &h
	case VariantDorksAttack:
		h := heuristic.DefaultConfig()
		h.AttackKeepsCastMana = false
		opt.Heuristic = &h
	case VariantSaversAttack:
		h := heuristic.DefaultConfig()
		h.AttackKeepsSavers = false
		opt.Heuristic = &h
	case VariantFlatAttachHosts:
		h := heuristic.DefaultConfig()
		h.PriceAttachHosts = false
		opt.Heuristic = &h
	case VariantNoSelfAttackTokens:
		h := heuristic.DefaultConfig()
		h.SelfAttackTokensInKill = false
		opt.Heuristic = &h
	case VariantNoEngines7:
		h := heuristic.DefaultConfig()
		h.PriceSorcerySourceCounters = false
		h.PriceGraveyardLands = false
		opt.Heuristic = &h
	case VariantNoEngines8:
		h := heuristic.DefaultConfig()
		h.PriceOpponentDiscards = false
		opt.Heuristic = &h
	case VariantNoEngines9:
		h := heuristic.DefaultConfig()
		h.SacrificeSurplusLands = false
		h.PriceSelfEvasion = false
		h.PricePlusMinusX = false
		opt.Heuristic = &h
	case VariantNoAnimateAttacks:
		h := heuristic.DefaultConfig()
		h.PriceAnimateAttacks = false
		opt.Heuristic = &h
	case VariantDelveFlat:
		h := heuristic.DefaultConfig()
		h.DelveSavesMana = false
		opt.Heuristic = &h
	case VariantNoEngines10:
		h := heuristic.DefaultConfig()
		h.PriceCopiedTeamCounters = false
		opt.Heuristic = &h
	case VariantHoldLand:
		h := heuristic.DefaultConfig()
		h.LandBeforeHold = false
		opt.Heuristic = &h
	case VariantCastBeforeFetch:
		h := heuristic.DefaultConfig()
		h.FetchBeforeCasts = false
		opt.Heuristic = &h
	case VariantLateIdleRock:
		h := heuristic.DefaultConfig()
		h.IdleRockFirstMain = false
		opt.Heuristic = &h
	case VariantXBeforeLand:
		h := heuristic.DefaultConfig()
		h.LandBeforeX = false
		opt.Heuristic = &h
	case VariantNoRampFirst:
		h := heuristic.DefaultConfig()
		h.RampFirstEarly = false
		opt.Heuristic = &h
	case VariantLandfallPlain:
		h := heuristic.DefaultConfig()
		h.LandfallPayoffKinds = false
		opt.Heuristic = &h
	case VariantCastEnterFlat:
		h := heuristic.DefaultConfig()
		h.PriceCastEnterPayoffs = false
		opt.Heuristic = &h
	case VariantLandBeforePayoff:
		h := heuristic.DefaultConfig()
		h.LandfallPayoffFirst = false
		opt.Heuristic = &h
	case VariantOldPayoffOrder:
		h := heuristic.DefaultConfig()
		h.LandfallPayoffBeforeRamp = false
		h.LandfallPayoffBySpend = false
		opt.Heuristic = &h
	case VariantOldBottoms:
		h := heuristic.DefaultConfig()
		h.OpeningBottom = false
		opt.Heuristic = &h
	case VariantFloodBottoms:
		h := heuristic.DefaultConfig()
		h.OpeningBottomSpells = false
		opt.Heuristic = &h
	case VariantRampNoCover:
		h := heuristic.DefaultConfig()
		h.OpeningRampCoversLand = false
		opt.Heuristic = &h
	case VariantRampFlatFloor:
		h := heuristic.DefaultConfig()
		h.OpeningRampByMana = false
		opt.Heuristic = &h
	case VariantShipFastMana:
		h := heuristic.DefaultConfig()
		h.KeepCountsFastMana = false
		opt.Heuristic = &h
	case VariantKeepOneShots:
		h := heuristic.DefaultConfig()
		h.CrackOneShots = false
		opt.Heuristic = &h
	case VariantNoHoldUp:
		h := heuristic.DefaultConfig()
		h.HoldUpMana = false
		h.PriceShieldSaves = false
		opt.Heuristic = &h
	case VariantNoEOTDraws:
		h := heuristic.DefaultConfig()
		h.HoldDrawsForEndStep = false
		opt.Heuristic = &h
	case VariantNoSigWait:
		h := heuristic.DefaultConfig()
		h.SignatureSpellWaits = false
		opt.Heuristic = &h
	case VariantNoFlashHold:
		h := heuristic.DefaultConfig()
		h.HoldFlashCreatures = false
		opt.Heuristic = &h
	case VariantNoLoyaltyEOT:
		h := heuristic.DefaultConfig()
		h.LoyaltyInEndStep = false
		opt.Heuristic = &h
	case VariantOpensOnStack:
		h := heuristic.DefaultConfig()
		h.OpensAttackOnEmptyStack = false
		opt.Heuristic = &h
	case VariantRemovalOnStack:
		h := heuristic.DefaultConfig()
		h.HoldRemovalThroughStack = false
		opt.Heuristic = &h
	case VariantNoBaseX:
		h := heuristic.DefaultConfig()
		h.PriceTeamBaseX = false
		opt.Heuristic = &h
	case VariantNoHandX:
		h := heuristic.DefaultConfig()
		h.PriceTeamBaseXHand = false
		opt.Heuristic = &h
	case VariantNoRowSacPayoffs:
		h := heuristic.DefaultConfig()
		h.PriceRowSacrificePayoffs = false
		opt.Heuristic = &h
	case VariantNoDiscardOrder:
		h := heuristic.DefaultConfig()
		h.OrderDiscards = false
		opt.Heuristic = &h
	case VariantNoKeepMana:
		h := heuristic.DefaultConfig()
		h.KeepManaSources = false
		opt.Heuristic = &h
	case VariantSinkOnStack:
		h := heuristic.DefaultConfig()
		h.SinkWaitsForStack = false
		opt.Heuristic = &h
	case VariantNoIdleCrew:
		h := heuristic.DefaultConfig()
		h.PriceIdleCrew = false
		opt.Heuristic = &h
	case VariantNoCrewAttacks:
		h := heuristic.DefaultConfig()
		h.PriceCrewAttacks = false
		opt.Heuristic = &h
	case VariantNoLandTempo:
		h := heuristic.DefaultConfig()
		h.LandDropByTurnMana = false
		opt.Heuristic = &h
	case VariantKeepScrewed:
		h := heuristic.DefaultConfig()
		h.KeepNeedsColour = false
		opt.Heuristic = &h
	case VariantKeepFlood:
		h := heuristic.DefaultConfig()
		h.KeepFloodNeedsCast = false
		opt.Heuristic = &h
	case VariantOldKeeps:
		h := heuristic.DefaultConfig()
		h.KeepCountsManaLands = false
		h.MulliganNoLandTo = 0
		opt.Heuristic = &h
	case VariantShipTwoLands:
		h := heuristic.DefaultConfig()
		h.KeepTwoLandsNeedRamp = true
		opt.Heuristic = &h
	case VariantNoLandColours:
		h := heuristic.DefaultConfig()
		h.LandDropColours = false
		opt.Heuristic = &h
	case VariantNoLandText:
		h := heuristic.DefaultConfig()
		h.LandDropReadsText = false
		opt.Heuristic = &h
	case VariantNoCheckLand:
		h := heuristic.DefaultConfig()
		h.CheckLandEntry = false
		opt.Heuristic = &h
	case VariantShockFirst:
		h := heuristic.DefaultConfig()
		h.IdleTaplandBeforeShock = false
		opt.Heuristic = &h
	case VariantLandSpendOff:
		h := heuristic.DefaultConfig()
		h.LandDropBySpend = false
		opt.Heuristic = &h
	case VariantLandOneTurn:
		h := heuristic.DefaultConfig()
		h.LandDropTwoTurns = false
		opt.Heuristic = &h
	case VariantNoLandFacts:
		h := heuristic.DefaultConfig()
		h.BattleLandEntry = false
		h.LandSpellNeedsTarget = false
		opt.Heuristic = &h
	case VariantPowerUnlockFlat:
		h := heuristic.DefaultConfig()
		h.PowerUnlockPicks = false
		opt.Heuristic = &h
	case VariantLandBeforeBestPayoff:
		h := heuristic.DefaultConfig()
		h.LandfallPayoffBestCast = false
		opt.Heuristic = &h
	case VariantAttackTokensFlat:
		h := heuristic.DefaultConfig()
		h.AttackCountedTokens = false
		opt.Heuristic = &h
	case VariantNoCommanderEngine:
		h := heuristic.DefaultConfig()
		h.PlanCommanderEngine = 0
		opt.Heuristic = &h
	case VariantNoCountedDrawsLast:
		h := heuristic.DefaultConfig()
		h.PlanCountedDrawsLast = false
		opt.Heuristic = &h
	case VariantNoLandSpendRocks:
		h := heuristic.DefaultConfig()
		h.LandSpendRocks = false
		opt.Heuristic = &h
	case VariantKeepOneLand:
		h := heuristic.DefaultConfig()
		h.MulliganOneLandTo = 0
		opt.Heuristic = &h
	case VariantNoHandFlashback:
		h := heuristic.DefaultConfig()
		h.PriceHandFlashback = false
		opt.Heuristic = &h
	case VariantNoHandRecast:
		h := heuristic.DefaultConfig()
		h.PriceHandRecastDiscard = false
		opt.Heuristic = &h
	case VariantNoBogDredge:
		h := heuristic.DefaultConfig()
		h.ExileReadsDredge = false
		opt.Heuristic = &h
	case VariantNoKeepAnswers:
		h := heuristic.DefaultConfig()
		h.KeepAnswers = false
		opt.Heuristic = &h
	case VariantNoWipeReserve:
		h := heuristic.DefaultConfig()
		h.KeepWipeReserve = 0
		opt.Heuristic = &h
	case VariantNoCounterThreat:
		h := heuristic.DefaultConfig()
		h.PriceCounterThreat = false
		opt.Heuristic = &h
	case VariantNoTriggerOrder:
		h := heuristic.DefaultConfig()
		h.OrderTriggers = false
		opt.Heuristic = &h
	case VariantNoTriggerTargets:
		h := heuristic.DefaultConfig()
		h.PriceTriggerTargets = false
		opt.Heuristic = &h
	case VariantFreeXLife:
		h := heuristic.DefaultConfig()
		h.PriceXLifeSweeps = false
		opt.Heuristic = &h
	case VariantFreeLife:
		h := heuristic.DefaultConfig()
		h.PriceLifeBuys = false
		opt.Heuristic = &h
	case VariantFreeResolutionLife:
		h := heuristic.DefaultConfig()
		h.PriceResolutionLife = false
		opt.Heuristic = &h
	case VariantNoFreeBeforeHold:
		h := heuristic.DefaultConfig()
		h.FreeBeforeHold = false
		opt.Heuristic = &h
	case VariantNoEnterRemoval:
		h := heuristic.DefaultConfig()
		h.PriceEnterRemoval = false
		opt.Heuristic = &h
	case VariantBlindPunishers:
		h := heuristic.DefaultConfig()
		h.PriceOwnDrawPunishers = false
		opt.Heuristic = &h
	case VariantNoActivatedPumps:
		h := heuristic.DefaultConfig()
		h.ActivatedPumpsInKill = false
		opt.Heuristic = &h
	case VariantFlatClassLevels:
		h := heuristic.DefaultConfig()
		h.PriceClassLevels = false
		opt.Heuristic = &h
	case VariantNoClassEffects:
		h := heuristic.DefaultConfig()
		h.PriceClassLevelEffects = false
		h.ClassLevelsNotSinks = false
		opt.Heuristic = &h
	case VariantNoClassCasts:
		h := heuristic.DefaultConfig()
		h.PriceClassLevelCasts = false
		opt.Heuristic = &h
	case VariantFreeDamage:
		h := heuristic.DefaultConfig()
		h.PriceSymmetricDamage = false
		opt.Heuristic = &h
	case VariantNoGrowth:
		h := heuristic.DefaultConfig()
		h.PriceEngineGrowth = false
		opt.Heuristic = &h
	case VariantNoOpposingYield:
		h := heuristic.DefaultConfig()
		h.PriceOpposingYield = false
		opt.Heuristic = &h
	case VariantBlockKillBody:
		h := heuristic.DefaultConfig()
		h.BlockKillsYield = false
		opt.Heuristic = &h
	case VariantNoDrawEngines:
		h := heuristic.DefaultConfig()
		h.PriceDrawEngines = false
		opt.Heuristic = &h
	case VariantKeepDescent:
		h := heuristic.DefaultConfig()
		h.AnswerSymmetricDamage = false
		opt.Heuristic = &h
	case VariantNoProtectionEvasion:
		h := heuristic.DefaultConfig()
		h.ProtectionEvasion = false
		opt.Heuristic = &h
	case VariantNoLibraryClock:
		h := heuristic.DefaultConfig()
		h.PriceLibraryClock = false
		opt.Heuristic = &h
	case VariantUpkeepActivations:
		h := heuristic.DefaultConfig()
		h.ActivationsWaitForMain = false
		opt.Heuristic = &h
	case VariantAnswersTriggers:
		h := heuristic.DefaultConfig()
		h.WaitPastTriggers = false
		opt.Heuristic = &h
	case VariantNoStackSweeps:
		h := heuristic.DefaultConfig()
		h.PriceStackSweeps = false
		opt.Heuristic = &h
	case VariantNoOpponentAmps:
		h := heuristic.DefaultConfig()
		h.PriceOpponentAmps = false
		opt.Heuristic = &h
	case VariantNoReanimateBlocker:
		h := heuristic.DefaultConfig()
		h.ReanimateBlocksLethal = false
		opt.Heuristic = &h
	case VariantAuraAsBody:
		h := heuristic.DefaultConfig()
		h.CounterPricesAuraGrant = false
		opt.Heuristic = &h
	case VariantCastOnOwnStack:
		h := heuristic.DefaultConfig()
		h.CastWaitsForOwnStack = false
		opt.Heuristic = &h
	case VariantCastOnOwnFetch:
		h := heuristic.DefaultConfig()
		h.CastWaitsForOwnLandSearch = false
		opt.Heuristic = &h
	case VariantUndeclaredCounters:
		h := heuristic.DefaultConfig()
		h.PriceUndeclaredCounterPicks = false
		opt.Heuristic = &h
	case VariantLandPickCreatures:
		h := heuristic.DefaultConfig()
		h.BeneficialLandsSkipCreatures = false
		opt.Heuristic = &h
	case VariantRestun:
		h := heuristic.DefaultConfig()
		h.StunSkipsStunned = false
		opt.Heuristic = &h
	case VariantNoCopyRetargets:
		h := heuristic.DefaultConfig()
		h.PriceCopyRetargets = false
		opt.Heuristic = &h
	case VariantKillFreeTax:
		h := heuristic.DefaultConfig()
		h.KillPaysAttackTax = false
		opt.Heuristic = &h
	case VariantSpendsBeforeTax:
		h := heuristic.DefaultConfig()
		h.HoldTaxedKillMana = false
		opt.Heuristic = &h
	case VariantSpendsBeforeSwing:
		h := heuristic.DefaultConfig()
		h.HoldTaxedSwingMana = false
		opt.Heuristic = &h
	case VariantSweepsFreeSaves:
		h := heuristic.DefaultConfig()
		h.SweepSeesFreeSaves = false
		opt.Heuristic = &h
	case VariantDrawsPastNextTurn:
		h := heuristic.DefaultConfig()
		h.DrawsKeepNextTurn = false
		opt.Heuristic = &h
	case VariantHasteStays:
		h := heuristic.DefaultConfig()
		h.MoveHasteByPlan = false
		opt.Heuristic = &h
	case VariantHasteCommanderFlat:
		h := heuristic.DefaultConfig()
		h.HasteMoveGuardsCommander = false
		opt.Heuristic = &h
	case VariantNoShrinkDeaths:
		h := heuristic.DefaultConfig()
		h.ShrinksAreDeaths = false
		opt.Heuristic = &h
	case VariantHasteMoveFree:
		h := heuristic.DefaultConfig()
		h.HasteMovePaysMana = false
		opt.Heuristic = &h
	case VariantNoCombatDoom:
		h := heuristic.DefaultConfig()
		h.PriceCombatDoom = false
		opt.Heuristic = &h
	case VariantWholeSagas:
		h := heuristic.DefaultConfig()
		h.PriceSagaChapters = false
		opt.Heuristic = &h
	case VariantDrawsPastHorizon:
		h := heuristic.DefaultConfig()
		h.DrawsKeepHorizon = false
		opt.Heuristic = &h
	case VariantExilePlaysFlat:
		h := heuristic.DefaultConfig()
		h.HorizonKeepsPlayableExile = false
		opt.Heuristic = &h
	case VariantKillWipeFirst:
		h := heuristic.DefaultConfig()
		h.KillWipeLast = false
		opt.Heuristic = &h
	case VariantKrasisBody:
		h := heuristic.DefaultConfig()
		h.PriceHalfXDraws = false
		opt.Heuristic = &h
	case VariantNoLandRefunds:
		h := heuristic.DefaultConfig()
		h.PlanLandRefunds = false
		opt.Heuristic = &h
	case VariantLandUntapsAsRemoval:
		h := heuristic.DefaultConfig()
		h.PriceLandUntaps = false
		opt.Heuristic = &h
	case VariantNoPayoffEngines:
		h := heuristic.DefaultConfig()
		h.PriceOpposingPayoffs = false
		opt.Heuristic = &h
	case VariantCommanderCap:
		h := heuristic.DefaultConfig()
		h.CommanderCapYield = false
		opt.Heuristic = &h
	case VariantCounterOffersFree:
		h := heuristic.DefaultConfig()
		h.CounterOfferBarsAttacks = false
		opt.Heuristic = &h
	case VariantGrantsAnywhere:
		h := heuristic.DefaultConfig()
		h.GrantsNeedAnAttack = false
		opt.Heuristic = &h
	case VariantFlatCounters:
		h := heuristic.DefaultConfig()
		h.PriceCounterSaves = false
		opt.Heuristic = &h
	case VariantNoPairBlocks:
		h := heuristic.DefaultConfig()
		h.BlockPairKills = false
		opt.Heuristic = &h
	case VariantNoBlockPunish:
		h := heuristic.DefaultConfig()
		h.BlockDeathPunish = false
		opt.Heuristic = &h
	case VariantNoBlockCosts:
		h := heuristic.DefaultConfig()
		h.BlockTradeCosts = false
		opt.Heuristic = &h
	case VariantNoBlockCredits:
		h := heuristic.DefaultConfig()
		h.BlockDeathCredits = false
		h.BlockCommanderDamage = false
		opt.Heuristic = &h
	case VariantNoHalvingHits:
		h := heuristic.DefaultConfig()
		h.BlockHalvingHits = false
		opt.Heuristic = &h
	case VariantChumpUnderFog:
		h := heuristic.DefaultConfig()
		h.BlockHeldFog = false
		opt.Heuristic = &h
	case VariantFogIgnoresCantCast:
		h := heuristic.DefaultConfig()
		h.HeldFogReadsCantCast = false
		opt.Heuristic = &h
	case VariantBlockOneHit:
		h := heuristic.DefaultConfig()
		h.BlockDoubleStrike = false
		opt.Heuristic = &h
	case VariantBlockIgnoresPoison:
		h := heuristic.DefaultConfig()
		h.BlockToxicPoison = false
		opt.Heuristic = &h
	case VariantBlockExactKills:
		h := heuristic.DefaultConfig()
		h.BlockSpareKill = false
		opt.Heuristic = &h
	case VariantBlockSpendsAny:
		h := heuristic.DefaultConfig()
		h.BlockSpendsCheapest = false
		opt.Heuristic = &h
	case VariantBlockTrickAnyway:
		h := heuristic.DefaultConfig()
		h.BlockFreeSurvivors = false
		opt.Heuristic = &h
	case VariantBlockOwnAmps:
		h := heuristic.DefaultConfig()
		h.BlockOwnDamageBonus = false
		opt.Heuristic = &h
	case VariantBlockFreeGang:
		h := heuristic.DefaultConfig()
		h.BlockFreeGangKills = false
		opt.Heuristic = &h
	case VariantNoSourceGrowth:
		h := heuristic.DefaultConfig()
		h.BlockSourceGrowth = false
		opt.Heuristic = &h
	case VariantBlockIgnoresSelfSave:
		h := heuristic.DefaultConfig()
		h.BlockSelfSaves = false
		opt.Heuristic = &h
	case VariantFixedLife:
		h := heuristic.DefaultConfig()
		h.ScaleLifeToStart = false
		opt.Heuristic = &h
	case VariantFixedReserve:
		h := heuristic.DefaultConfig()
		h.ScaleReserveLife = false
		opt.Heuristic = &h
	case VariantNoNextAttack:
		h := heuristic.DefaultConfig()
		h.BlockNextAttack = false
		opt.Heuristic = &h
	case VariantNoCombatGrants:
		h := heuristic.DefaultConfig()
		h.GrantCombatSaves = false
		opt.Heuristic = &h
	case VariantNoBlockPick:
		h := heuristic.DefaultConfig()
		h.BlockSavesWalkers = false
		h.BlockPairLeadsBest = false
		opt.Heuristic = &h
	case VariantNoBlockSaves:
		h := heuristic.DefaultConfig()
		h.BlockKillSaves = false
		opt.Heuristic = &h
	case VariantNoDrawLadder:
		h := heuristic.DefaultConfig()
		h.EndStepDrawLadder = false
		opt.Heuristic = &h
	case VariantNoEOTDrawRoom:
		h := heuristic.DefaultConfig()
		h.EndStepDrawRoom = false
		opt.Heuristic = &h
	case VariantNoAttackBounceHold:
		h := heuristic.DefaultConfig()
		h.HoldAttackBounce = false
		opt.Heuristic = &h
	case VariantNoLifeGuard:
		h := heuristic.DefaultConfig()
		h.CounterGuardsLife = false
		opt.Heuristic = &h
	case VariantNoKillGuard:
		h := heuristic.DefaultConfig()
		h.CounterGuardsKill = false
		opt.Heuristic = &h
	case VariantNoEdictEngines:
		h := heuristic.DefaultConfig()
		h.PriceEdictEngines = false
		opt.Heuristic = &h
	case VariantPumpCountersFlat:
		h := heuristic.DefaultConfig()
		h.CounterTeamPumps = false
		h.CounterReanimations = false
		opt.Heuristic = &h
	case VariantNoSalvage:
		h := heuristic.DefaultConfig()
		h.SalvageDoomedOwn = false
		opt.Heuristic = &h
	case VariantSalvageOverAnswer:
		h := heuristic.DefaultConfig()
		h.SalvageYieldsToOwnAnswer = false
		opt.Heuristic = &h
	case VariantRocksNoLand:
		h := heuristic.DefaultConfig()
		h.RockCoversLand = false
		opt.Heuristic = &h
	case VariantNoTapKeep:
		h := heuristic.DefaultConfig()
		h.TapKeepsBlockers = false
		opt.Heuristic = &h
	case VariantNoPowerSweeps:
		h := heuristic.DefaultConfig()
		h.PricePowerSweeps = false
		opt.Heuristic = &h
	case VariantNoOneShotCasts:
		h := heuristic.DefaultConfig()
		h.PriceOneShotCasts = false
		opt.Heuristic = &h
	case VariantNoCopies:
		h := heuristic.DefaultConfig()
		h.PriceCopies = false
		opt.Heuristic = &h
	case VariantWalkerMisuse:
		h := heuristic.DefaultConfig()
		h.CastBeforeLoot = false
		h.PricePhaseOut = false
		opt.Heuristic = &h
	case VariantFullSurvive:
		h := heuristic.DefaultConfig()
		h.SurviveSavesByThreat = false
		opt.Heuristic = &h
	case VariantNoBlockGrowth:
		h := heuristic.DefaultConfig()
		h.BlockDeathGrowth = false
		opt.Heuristic = &h
	case VariantFlatChoices:
		h := heuristic.DefaultConfig()
		h.SacrificeDiesCredit = false
		h.DamageByKills = false
		h.FoodByLife = false
		opt.Heuristic = &h
	case VariantLandTypeFirst:
		h := heuristic.DefaultConfig()
		h.LandTypePickCountsOwn = false
		opt.Heuristic = &h
	case VariantFlatDefenders:
		h := heuristic.DefaultConfig()
		h.AttackUltimates = false
		h.UntaxedFocus = false
		opt.Heuristic = &h
	case VariantIgnoreWard:
		h := heuristic.DefaultConfig()
		h.PriceUnpaidWard = false
		opt.Heuristic = &h
	case VariantWardFloor:
		h := heuristic.DefaultConfig()
		h.WardPaysToSurvive = false
		opt.Heuristic = &h
	case VariantPureShields:
		h := heuristic.DefaultConfig()
		h.ShieldsWithExtras = false
		opt.Heuristic = &h
	case VariantBlindFaceDownWard:
		h := heuristic.DefaultConfig()
		h.FaceDownWard = false
		opt.Heuristic = &h
	case VariantFlatOwnPicks:
		h := heuristic.DefaultConfig()
		h.PriceOwnPickGain = false
		opt.Heuristic = &h
	case VariantOwnSeatFirst:
		h := heuristic.DefaultConfig()
		h.OwnSeatLast = false
		opt.Heuristic = &h
	case VariantBareModes:
		h := heuristic.DefaultConfig()
		h.BareModesRemove = false
		opt.Heuristic = &h
	case VariantNoExiledSacrifice:
		h := heuristic.DefaultConfig()
		h.SacrificeExiledAnyway = false
		opt.Heuristic = &h
	case VariantNoExiledTriggers:
		h := heuristic.DefaultConfig()
		h.SacrificeExiledTriggers = false
		opt.Heuristic = &h
	case VariantNoPingPrice:
		h := heuristic.DefaultConfig()
		h.PriceAttackPings = false
		opt.Heuristic = &h
	case VariantNoSaddleAttacks:
		h := heuristic.DefaultConfig()
		h.PriceSaddleAttacks = false
		opt.Heuristic = &h
	case VariantNoOpenFree:
		h := heuristic.DefaultConfig()
		h.AttackOpenFree = false
		opt.Heuristic = &h
	case VariantNoBounceOff:
		h := heuristic.DefaultConfig()
		h.AttackBounceOff = false
		opt.Heuristic = &h
	case VariantCrownBlind:
		h := heuristic.DefaultConfig()
		h.AttackForCrown = false
		opt.Heuristic = &h
	case VariantCrownUnguarded:
		h := heuristic.DefaultConfig()
		h.BlockForCrown = false
		opt.Heuristic = &h
	case VariantInstantCounterBar:
		h := heuristic.DefaultConfig()
		h.CounterBarAtMe = false
		opt.Heuristic = &h
	case VariantNoNinjutsu:
		h := heuristic.DefaultConfig()
		h.PriceNinjutsu = false
		opt.Heuristic = &h
	case VariantNoFreeFaceUp:
		h := heuristic.DefaultConfig()
		h.PriceFreeFaceUp = false
		opt.Heuristic = &h
	case VariantFlatRedirects:
		h := heuristic.DefaultConfig()
		h.PriceRedirectChoices = false
		opt.Heuristic = &h
	case VariantNoPlayFree:
		h := heuristic.DefaultConfig()
		h.PricePlayFreePicks = false
		opt.Heuristic = &h
	case VariantHideawaySearch:
		h := heuristic.DefaultConfig()
		h.PriceHideawayPicks = false
		opt.Heuristic = &h
	case VariantExilePutFlat:
		h := heuristic.DefaultConfig()
		h.PriceExilePuts = false
		opt.Heuristic = &h
	case VariantFreeFights:
		h := heuristic.DefaultConfig()
		h.PriceFightPrompts = false
		h.PriceExileTokenCounter = false
		opt.Heuristic = &h
	case VariantIdleFreeValue:
		h := heuristic.DefaultConfig()
		h.FreeArtifactTeamCounters = false
		h.EquipHasteToFresh = false
		opt.Heuristic = &h
	case VariantForeignExileFlat:
		h := heuristic.DefaultConfig()
		h.PriceForeignExilePuts = false
		opt.Heuristic = &h
	case VariantConvertFlat:
		h := heuristic.DefaultConfig()
		h.PriceConvertPicks = false
		opt.Heuristic = &h
	case VariantCopyPickFlat:
		h := heuristic.DefaultConfig()
		h.PriceTokenCopyPicks = false
		opt.Heuristic = &h
	case VariantWalkerKillNet:
		h := heuristic.DefaultConfig()
		h.DamageKillsWalker = false
		opt.Heuristic = &h
	case VariantSwitchPickFlat:
		h := heuristic.DefaultConfig()
		h.PriceSwitchPicks = false
		opt.Heuristic = &h
	case VariantImpulsePickRaw:
		h := heuristic.DefaultConfig()
		h.ImpulsePickPlayable = false
		opt.Heuristic = &h
	case VariantActivateNow:
		h := heuristic.DefaultConfig()
		h.ActivationsWaitOffTurn = false
		opt.Heuristic = &h
	case VariantModeBulletsBlind:
		h := heuristic.DefaultConfig()
		h.ModeBulletsReadText = false
		opt.Heuristic = &h
	case VariantTapKeepsAttacker:
		h := heuristic.DefaultConfig()
		h.TapStopsAttackers = false
		opt.Heuristic = &h
	case VariantDestroyAnotherFlat:
		h := heuristic.DefaultConfig()
		h.DestroyAnotherOnly = false
		opt.Heuristic = &h
	case VariantSacPickFlat:
		h := heuristic.DefaultConfig()
		h.SacrificePickPayoffs = false
		opt.Heuristic = &h
	case VariantSacEngineFlat:
		h := heuristic.DefaultConfig()
		h.SacrificeKeepsEngines = false
		opt.Heuristic = &h
	case VariantLeftoverTreasures:
		h := heuristic.DefaultConfig()
		h.LeftoverKeepsTreasures = false
		opt.Heuristic = &h
	case VariantTargetLoops:
		h := heuristic.DefaultConfig()
		h.StopTargetLoops = false
		opt.Heuristic = &h
	case VariantSpareRockCapped:
		h := heuristic.DefaultConfig()
		h.SpareRockFullWant = false
		opt.Heuristic = &h
	case VariantReserveByAttackers:
		h := heuristic.DefaultConfig()
		h.ReserveCountsBlockers = false
		opt.Heuristic = &h
	case VariantReserveOverWalkerKill:
		h := heuristic.DefaultConfig()
		h.ReserveYieldsToWalkerKill = false
		opt.Heuristic = &h
	case VariantReStackGrants:
		h := heuristic.DefaultConfig()
		h.GrantsOnStack = false
		opt.Heuristic = &h
	case VariantPaysFromTarget:
		h := heuristic.DefaultConfig()
		h.PaymentKeepsTarget = false
		opt.Heuristic = &h
	case VariantOwnRemovalFlat:
		h := heuristic.DefaultConfig()
		h.RemovalRowsHarmOwn = false
		opt.Heuristic = &h
	case VariantCastIgnoresWard:
		h := heuristic.DefaultConfig()
		h.CastReadsWard = false
		opt.Heuristic = &h
	case VariantOwnFightFlat:
		h := heuristic.DefaultConfig()
		h.FightRowsHarmOwn = false
		opt.Heuristic = &h
	case VariantEnrageUnread:
		h := heuristic.DefaultConfig()
		h.FightRowsReadEnrage = false
		opt.Heuristic = &h
	case VariantOwnFlickerFlat:
		h := heuristic.DefaultConfig()
		h.OwnFlickersPriced = false
		opt.Heuristic = &h
	case VariantIdleKeywordGrant:
		h := heuristic.DefaultConfig()
		h.IdleKeywordGrants = false
		opt.Heuristic = &h
	case VariantKeywordChoiceFlat:
		h := heuristic.DefaultConfig()
		h.PriceKeywordChoices = false
		opt.Heuristic = &h
	case VariantSpareRockDearest:
		h := heuristic.DefaultConfig()
		h.SpareRockHandNeed = false
		opt.Heuristic = &h
	case VariantHandRockAnyCast:
		h := heuristic.DefaultConfig()
		h.HandRockMatchesMana = false
		opt.Heuristic = &h
	case VariantCrackAnswers:
		h := heuristic.DefaultConfig()
		h.OneShotAnswersWait = false
		opt.Heuristic = &h
	case VariantNoBlockerShields:
		h := heuristic.DefaultConfig()
		h.ShieldsMakeBlockers = false
		opt.Heuristic = &h
	case VariantAttackBounceLethal:
		h := heuristic.DefaultConfig()
		h.AttackBounceSweepsBoard = false
		opt.Heuristic = &h
	case VariantCopyZeroBody:
		h := heuristic.DefaultConfig()
		h.CopyPickSeesToughness = false
		opt.Heuristic = &h
	case VariantLandlessCasts:
		h := heuristic.DefaultConfig()
		h.CastNeedsLandTypes = false
		opt.Heuristic = &h
	case VariantTreasureKeptFromRamp:
		h := heuristic.DefaultConfig()
		h.LeftoverTreasureBuysMana = false
		opt.Heuristic = &h
	case VariantRampSacsCreatures:
		h := heuristic.DefaultConfig()
		h.LeftoverRampSparesCreatures = false
		opt.Heuristic = &h
	case VariantFlatGraveyard:
		h := heuristic.DefaultConfig()
		h.PriceGraveyardReturns = false
		opt.Heuristic = &h
	case VariantFlatPrecons3:
		h := heuristic.DefaultConfig()
		h.PriceMonstrosityX = false
		h.PriceEdictRows = false
		h.OneShotCountersNotSinks = false
		opt.Heuristic = &h
	case VariantFreeGrantedSacrifice:
		h := heuristic.DefaultConfig()
		h.ChargeGrantedSacrifice = false
		opt.Heuristic = &h
	case VariantCastNinjas:
		h := heuristic.DefaultConfig()
		h.HoldNinjas = false
		opt.Heuristic = &h
	case VariantNinjutsuBar:
		h := heuristic.DefaultConfig()
		h.NinjutsuPassBar = false
		opt.Heuristic = &h
	case VariantNoEOTEdge:
		h := heuristic.DefaultConfig()
		h.EndStepDrawEdge = 0
		opt.Heuristic = &h
	case VariantSinkSpendsHeld:
		h := heuristic.DefaultConfig()
		h.SinkKeepsHeldMana = false
		opt.Heuristic = &h
	case VariantFreeRowSinks:
		h := heuristic.DefaultConfig()
		h.HoldUpChargesRows = false
		opt.Heuristic = &h
	case VariantInstantSpendsHeld:
		h := heuristic.DefaultConfig()
		h.InstantKeepsHeldMana = false
		opt.Heuristic = &h
	case VariantInstantShrinksX:
		h := heuristic.DefaultConfig()
		h.InstantKeepsHeldX = false
		opt.Heuristic = &h
	case VariantFreeSpecials:
		h := heuristic.DefaultConfig()
		h.HoldUpChargesSpecials = false
		opt.Heuristic = &h
	case VariantShieldLifeOnly:
		h := heuristic.DefaultConfig()
		h.HoldCommanderShields = false
		opt.Heuristic = &h
	case VariantMillsFree:
		h := heuristic.DefaultConfig()
		h.MillsKeepLibrary = false
		opt.Heuristic = &h
	case VariantEarlyFaceBurn:
		h := heuristic.DefaultConfig()
		h.DuelFaceBurnReach = false
		opt.Heuristic = &h
	case VariantLifeProxyStack:
		h := heuristic.DefaultConfig()
		h.DeclaredRowsPayLife = false
		opt.Heuristic = &h
	case VariantThreatenRemoval:
		h := heuristic.DefaultConfig()
		h.PriceThreatens = false
		opt.Heuristic = &h
	case VariantBlindSwap:
		h := heuristic.DefaultConfig()
		h.PriceReplacedValue = false
		opt.Heuristic = &h
	case VariantIdleFree:
		h := heuristic.DefaultConfig()
		h.PriceFreeActivations = false
		opt.Heuristic = &h
	case VariantNoClampDraws:
		h := heuristic.DefaultConfig()
		h.PriceClampDraws = false
		opt.Heuristic = &h
	case VariantTappedRockSac:
		h := heuristic.DefaultConfig()
		h.SacrificedRockUntaps = false
		opt.Heuristic = &h
	case VariantClampAnyHost:
		h := heuristic.DefaultConfig()
		h.ClampKillsFirst = false
		opt.Heuristic = &h
	case VariantClampEquipped:
		h := heuristic.DefaultConfig()
		h.ClampKeepsEquipment = false
		opt.Heuristic = &h
	case VariantPlayerPickHarm:
		h := heuristic.DefaultConfig()
		h.PricePlayerPickGains = false
		opt.Heuristic = &h
	case VariantDrawPickHarm:
		h := heuristic.DefaultConfig()
		h.PricePlayerDrawPicks = false
		opt.Heuristic = &h
	case VariantFoodLifeNow:
		h := heuristic.DefaultConfig()
		h.FoodReadsThreat = false
		opt.Heuristic = &h
	case VariantCopyPaysBlind:
		h := heuristic.DefaultConfig()
		h.CopyPaymentReadsTargets = false
		opt.Heuristic = &h
	case VariantWardKeywordOnly:
		h := heuristic.DefaultConfig()
		h.WardCostReadsRow = false
		opt.Heuristic = &h
	case VariantResuspects:
		h := heuristic.DefaultConfig()
		h.SuspectSkipsSuspected = false
		opt.Heuristic = &h
	case VariantStealsDoomed:
		h := heuristic.DefaultConfig()
		h.StealLeavesWithOwner = false
		opt.Heuristic = &h
	case VariantOwnCastLifeFree:
		h := heuristic.DefaultConfig()
		h.ChargeOwnCastLife = false
		opt.Heuristic = &h
	case VariantPreconRowsFlat:
		h := heuristic.DefaultConfig()
		h.PricePreconRows = false
		opt.Heuristic = &h
	case VariantBlindPicks:
		h := heuristic.DefaultConfig()
		h.DamagePicksReadCombat = false
		opt.Heuristic = &h
	case VariantUnusedRows:
		h := heuristic.DefaultConfig()
		h.PriceUnusedRows = false
		opt.Heuristic = &h
	case VariantWalkerShareOnly:
		h := heuristic.DefaultConfig()
		h.BlockKeepsWalkerAlive = false
		opt.Heuristic = &h
	case VariantEquipFollowsEntry:
		h := heuristic.DefaultConfig()
		h.EquipStaysOnAttacker = false
		opt.Heuristic = &h
	case VariantDoomedTapWaits:
		h := heuristic.DefaultConfig()
		h.DoomedTapRows = false
		opt.Heuristic = &h
	case VariantDeathTokensFree:
		h := heuristic.DefaultConfig()
		h.BlockPricesDeathTokens = false
		opt.Heuristic = &h
	case VariantClampDeathBlind:
		h := heuristic.DefaultConfig()
		h.BlockReadsClampDeaths = false
		opt.Heuristic = &h
	case VariantBlockSweepBlind:
		h := heuristic.DefaultConfig()
		h.BlockBeforeOwnSweep = false
		opt.Heuristic = &h
	case VariantLostKeepsCards:
		h := heuristic.DefaultConfig()
		h.BlockDeadEitherWay = false
		opt.Heuristic = &h
	case VariantDeathTriggerBlind:
		h := heuristic.DefaultConfig()
		h.BlockDeathTriggers = false
		opt.Heuristic = &h
	case VariantChumpNextTurn:
		h := heuristic.DefaultConfig()
		h.BlockChumpNow = false
		opt.Heuristic = &h
	case VariantDeclineDrawsFree:
		h := heuristic.DefaultConfig()
		h.PriceDeclineDraws = false
		opt.Heuristic = &h
	case VariantWalkerLandsFlat:
		h := heuristic.DefaultConfig()
		h.PriceLandingAbility = false
		opt.Heuristic = &h
	case VariantClampTempKept:
		h := heuristic.DefaultConfig()
		h.ClampDropsTemporary = false
		opt.Heuristic = &h
	case VariantClampWholeLoss:
		h := heuristic.DefaultConfig()
		h.ClampReplacementLoss = false
		opt.Heuristic = &h
	case VariantClampDeathsFree:
		h := heuristic.DefaultConfig()
		h.CreditClampDeaths = false
		opt.Heuristic = &h
	case VariantImpulseNoMana:
		h := heuristic.DefaultConfig()
		h.ImpulseNeedsMana = false
		opt.Heuristic = &h
	case VariantLibraryPickFlat:
		h := heuristic.DefaultConfig()
		h.LibraryPicksByHand = false
		opt.Heuristic = &h
	case VariantTutorFlat:
		h := heuristic.DefaultConfig()
		h.TutorReadsBoard = false
		opt.Heuristic = &h
	case VariantNoSacrificeKills:
		h := heuristic.DefaultConfig()
		h.SacrificeKills = false
		opt.Heuristic = &h
	case VariantTutorWipeBlind:
		h := heuristic.DefaultConfig()
		h.TutorSeesWipeKills = false
		opt.Heuristic = &h
	case VariantLookPurposeFlat:
		h := heuristic.DefaultConfig()
		h.ReadLookPurposes = false
		opt.Heuristic = &h
	case VariantEntombBest:
		h := heuristic.DefaultConfig()
		h.PriceGraveyardSearch = false
		opt.Heuristic = &h
	case VariantEntombHand:
		h := heuristic.DefaultConfig()
		h.GraveyardPickByUse = false
		opt.Heuristic = &h
	case VariantBounceLandFlat:
		h := heuristic.DefaultConfig()
		h.SearchBounceLand = false
		opt.Heuristic = &h
	case VariantManifestDiscards:
		h := heuristic.DefaultConfig()
		h.ManifestKeepsCreature = false
		opt.Heuristic = &h
	case VariantNoReturnedCards:
		h := heuristic.DefaultConfig()
		h.PriceReturnedCards = false
		opt.Heuristic = &h
	case VariantClockFlat:
		h := heuristic.DefaultConfig()
		h.PriceCommanderClock = false
		opt.Heuristic = &h
	case VariantTokenEngineFlat:
		h := heuristic.DefaultConfig()
		h.PriceLethalTokenEngine = false
		opt.Heuristic = &h
	case VariantCopyLandFlat:
		h := heuristic.DefaultConfig()
		h.PriceCopiedLand = false
		opt.Heuristic = &h
	case VariantGiftAtThreat:
		h := heuristic.DefaultConfig()
		h.PriceOpponentGifts = false
		opt.Heuristic = &h
	case VariantSylvanFlat:
		h := heuristic.DefaultConfig()
		h.PriceSylvanPick = false
		opt.Heuristic = &h
	case VariantNoAttackerSave:
		h := heuristic.DefaultConfig()
		h.CreditAttackerRemoval = false
		opt.Heuristic = &h
	case VariantNoFogSave:
		h := heuristic.DefaultConfig()
		h.FogBeforeRemoval = false
		opt.Heuristic = &h
	case VariantNoLifeSave:
		h := heuristic.DefaultConfig()
		h.DrawSavesFromLethal = false
		opt.Heuristic = &h
	case VariantNoEvasiveSave:
		h := heuristic.DefaultConfig()
		h.EvasiveAttackSave = false
		opt.Heuristic = &h
	case VariantNoStackLifeSave:
		h := heuristic.DefaultConfig()
		h.LifeSaveReadsStack = false
		opt.Heuristic = &h
	case VariantAttackerPick:
		h := heuristic.DefaultConfig()
		h.BestPickInCombat = false
		opt.Heuristic = &h
	case VariantBlockerPick:
		h := heuristic.DefaultConfig()
		h.BestPickBlockers = false
		opt.Heuristic = &h
	case VariantDoomBlockers:
		h := heuristic.DefaultConfig()
		h.CombatDoomFreesAttackers = false
		opt.Heuristic = &h
	case VariantNoSweepPlan:
		h := heuristic.DefaultConfig()
		h.PlanKeepsSweeps = false
		opt.Heuristic = &h
	case VariantRampBeforeSweep:
		h := heuristic.DefaultConfig()
		h.PlanSweepsPaidFirst = false
		opt.Heuristic = &h
	case VariantSingleTargets:
		h := heuristic.DefaultConfig()
		h.FullestTargetSets = false
		opt.Heuristic = &h
	case VariantHeldCounterBlind:
		h := heuristic.DefaultConfig()
		h.BeneficialSkipsHeldCounters = false
		opt.Heuristic = &h
	case VariantNoSweepDrains:
		h := heuristic.DefaultConfig()
		h.PriceSweepDrains = false
		opt.Heuristic = &h
	case VariantNoSweepCounts:
		h := heuristic.DefaultConfig()
		h.CountSweeps = false
		opt.Heuristic = &h
	case VariantNoLeftoverDiscards:
		h := heuristic.DefaultConfig()
		h.LeftoverDiscardCasts = false
		opt.Heuristic = &h
	case VariantReshield:
		h := heuristic.DefaultConfig()
		h.ShieldsStand = false
		opt.Heuristic = &h
	case VariantFuelPrintedOnly:
		h := heuristic.DefaultConfig()
		h.FuelReadsAltCosts = false
		opt.Heuristic = &h
	case VariantCounterBodyOnly:
		h := heuristic.DefaultConfig()
		h.CounterReadsYield = false
		opt.Heuristic = &h
	case VariantFoodLifeBlind:
		h := heuristic.DefaultConfig()
		h.FoodFeedsLifePayoffs = false
		opt.Heuristic = &h
	case VariantChumpOverTrade:
		h := heuristic.DefaultConfig()
		h.BlockCalmTrade = false
		opt.Heuristic = &h
	case VariantSacGrantBlind:
		h := heuristic.DefaultConfig()
		h.SacrificeKeepsGrants = false
		opt.Heuristic = &h
	case VariantAttackerSweepBlind:
		h := heuristic.DefaultConfig()
		h.AttackCountsOwnSweep = false
		opt.Heuristic = &h
	case VariantLowLifePickBlind:
		h := heuristic.DefaultConfig()
		h.LowLifePicks = false
		opt.Heuristic = &h
	case VariantBlockBarsBlind:
		h := heuristic.DefaultConfig()
		h.ReadBlockerBars = false
		opt.Heuristic = &h
	case VariantAttackBarsBlind:
		h := heuristic.DefaultConfig()
		h.ReadAttackerBars = false
		opt.Heuristic = &h
	case VariantOverkillUncapped:
		h := heuristic.DefaultConfig()
		h.PushOverkillCapped = false
		opt.Heuristic = &h
	case VariantOppTopFlat:
		h := heuristic.DefaultConfig()
		h.OpponentTopWorst = false
		opt.Heuristic = &h
	case VariantLookAtTopFlat:
		h := heuristic.DefaultConfig()
		h.PriceLookAtTop = false
		opt.Heuristic = &h
	case VariantCounterSummaryBlind:
		h := heuristic.DefaultConfig()
		h.CounterPickReadsSummary = false
		opt.Heuristic = &h
	case VariantCounterEachBlind:
		h := heuristic.DefaultConfig()
		h.CounterPickReadsEachOf = false
		opt.Heuristic = &h
	case VariantBecomeCopyFlat:
		h := heuristic.DefaultConfig()
		h.PriceBecomeCopyPicks = false
		opt.Heuristic = &h
	case VariantMVAnimateFlat:
		h := heuristic.DefaultConfig()
		h.PriceManaValueAnimate = false
		opt.Heuristic = &h
	case VariantPutZeroBody:
		h := heuristic.DefaultConfig()
		h.PutSeesZeroBody = false
		opt.Heuristic = &h
	case VariantNoShroudWindow:
		h := heuristic.DefaultConfig()
		h.RemovalBeforeShroud = false
		opt.Heuristic = &h
	case VariantEquipLeavesFresh:
		h := heuristic.DefaultConfig()
		h.EquipKeepsFreshHaste = false
		opt.Heuristic = &h
	case VariantNinjaHoldOpen:
		h := heuristic.DefaultConfig()
		h.HoldNinjasPastBlockers = false
		opt.Heuristic = &h
	case VariantDestroyReadsCost:
		h := heuristic.DefaultConfig()
		h.DestroyLabelSkipsCost = false
		opt.Heuristic = &h
	case VariantFreeCreatureSac:
		h := heuristic.DefaultConfig()
		h.ChargeCreatureSelfSacrifice = false
		opt.Heuristic = &h
	case VariantPreventShieldHarm:
		h := heuristic.DefaultConfig()
		h.PreventShieldsHelpPick = false
		opt.Heuristic = &h
	case VariantCasualtyNoCopy:
		h := heuristic.DefaultConfig()
		h.PriceCasualtyCopy = false
		opt.Heuristic = &h
	case VariantFreeExileSelf:
		h := heuristic.DefaultConfig()
		h.ChargeExileSelf = false
		opt.Heuristic = &h
	case VariantCounterBulletFlat:
		h := heuristic.DefaultConfig()
		h.CounterBulletIsGift = false
		opt.Heuristic = &h
	case VariantClampTokenBody:
		h := heuristic.DefaultConfig()
		h.ClampCapsTokens = false
		opt.Heuristic = &h
	case VariantPlayerBulletDamage:
		h := heuristic.DefaultConfig()
		h.PlayerBulletHelpsPick = false
		opt.Heuristic = &h
	case VariantTapXFlat:
		h := heuristic.DefaultConfig()
		h.PriceTapXHits = false
		opt.Heuristic = &h
	case VariantShockPaysBlind:
		h := heuristic.DefaultConfig()
		h.ShockPayNeedsTarget = false
		opt.Heuristic = &h
	case VariantReplacementListed:
		h := heuristic.DefaultConfig()
		h.OrderDamageReplacements = false
		opt.Heuristic = &h
	case VariantKeepOneFlat:
		h := heuristic.DefaultConfig()
		h.PriceKeepOneOfEach = false
		opt.Heuristic = &h
	case VariantEquipAsCreature:
		h := heuristic.DefaultConfig()
		h.IdleEquipWhileCreature = false
		opt.Heuristic = &h
	case VariantRaceKeepsExtras:
		h := heuristic.DefaultConfig()
		h.RaceSendsFreeExtras = false
		opt.Heuristic = &h
	case VariantZeroXDamage:
		h := heuristic.DefaultConfig()
		h.ZeroXDamageIsEmpty = false
		opt.Heuristic = &h
	case VariantDoomedCastBody:
		h := heuristic.DefaultConfig()
		h.DoomedCastBodies = false
		opt.Heuristic = &h
	case VariantUntapUntapped:
		h := heuristic.DefaultConfig()
		h.IdleUntapPicks = false
		opt.Heuristic = &h
	case VariantCountPickFlat:
		h := heuristic.DefaultConfig()
		h.PickCountsTargetsPermanents = false
		opt.Heuristic = &h
	case VariantModePickDamage:
		h := heuristic.DefaultConfig()
		h.UndeclaredModePicks = false
		opt.Heuristic = &h
	case VariantPayUntapped:
		h := heuristic.DefaultConfig()
		h.IdleUntapPayments = false
		opt.Heuristic = &h
	case VariantStrandPick:
		h := heuristic.DefaultConfig()
		h.CastPickNeedsMana = false
		opt.Heuristic = &h
	case VariantHandSwapBlind:
		h := heuristic.DefaultConfig()
		h.PriceHandSwaps = false
		opt.Heuristic = &h
	case VariantFightBulletFlat:
		h := heuristic.DefaultConfig()
		h.PriceFightBullets = false
		opt.Heuristic = &h
	case VariantPutLandShare:
		h := heuristic.DefaultConfig()
		h.PutSeesLandSubtype = false
		opt.Heuristic = &h
	case VariantTopUncastable:
		h := heuristic.DefaultConfig()
		h.LandOnTopOfUncastable = false
		opt.Heuristic = &h
	case VariantIdleCostsKept:
		h := heuristic.DefaultConfig()
		h.IdleManaNow = false
		h.CopyIdleTriggers = false
		h.IdleEnergyFree = false
		opt.Heuristic = &h
	case VariantLandBeforeDiscard:
		h := heuristic.DefaultConfig()
		h.DiscardLandBeforeDrop = false
		opt.Heuristic = &h
	case VariantOldLandChoice:
		h := heuristic.DefaultConfig()
		h.LandDropXSinks = false
		h.LandDropUnlockFirst = false
		h.LandDropSubtypePays = false
		h.IdleBounceLand = false
		h.LandDropSpareAbility = false
		h.LandTwoTurnsMore = false
		opt.Heuristic = &h
	case VariantNoDrainGain:
		h := heuristic.DefaultConfig()
		h.DrainGainsLife = false
		opt.Heuristic = &h
	case VariantFreeReturnLife:
		h := heuristic.DefaultConfig()
		h.PriceReturnLifeLoss = false
		opt.Heuristic = &h
	case VariantTakesReanimationTarget:
		h := heuristic.DefaultConfig()
		h.KeepReanimationTarget = false
		opt.Heuristic = &h
	case VariantNoReturnAftermath:
		h := heuristic.DefaultConfig()
		h.DrainGainsLife, h.PriceReturnLifeLoss, h.KeepReanimationTarget = false, false, false
		opt.Heuristic = &h
	case VariantSpecialOverRamp:
		h := heuristic.DefaultConfig()
		h.SpecialYieldsToRamp = false
		opt.Heuristic = &h
	case VariantClashTop:
		h := heuristic.DefaultConfig()
		h.PriceClashKeep = false
		opt.Heuristic = &h
	case VariantDestroyRestNone:
		h := heuristic.DefaultConfig()
		h.DestroyRestKeepsBest = false
		opt.Heuristic = &h
	case VariantRockFundsNothing:
		h := heuristic.DefaultConfig()
		h.PlanRockFundsSet = false
		opt.Heuristic = &h
	case VariantRaceKeepsForcers:
		h := heuristic.DefaultConfig()
		h.RaceSendsForcingExtras = false
		opt.Heuristic = &h
	case VariantNoAttackPumps:
		h := heuristic.DefaultConfig()
		h.CrackBackAttackPumps = false
		opt.Heuristic = &h
	case VariantNoCrackBackTrample:
		h := heuristic.DefaultConfig()
		h.CrackBackTrample = false
		opt.Heuristic = &h
	case VariantBlindGoad:
		h := heuristic.DefaultConfig()
		h.CrackBackReadsGoad = false
		opt.Heuristic = &h
	case VariantReGoad:
		h := heuristic.DefaultConfig()
		h.GoadSkipsGoaded = false
		opt.Heuristic = &h
	case VariantNoNextKill:
		h := heuristic.DefaultConfig()
		h.AttackTowardKill = false
		opt.Heuristic = &h
	case VariantRaceFocusFirst:
		h := heuristic.DefaultConfig()
		h.RaceBestSeat = false
		opt.Heuristic = &h
	case VariantFlatFocus:
		h := heuristic.DefaultConfig()
		h.FocusByDamage = false
		opt.Heuristic = &h
	case VariantNoFreeBlocks:
		h := heuristic.DefaultConfig()
		h.AttackFreeBlocks = false
		opt.Heuristic = &h
	case VariantNoDeathAttacks:
		h := heuristic.DefaultConfig()
		h.AttackDeathTriggers = false
		opt.Heuristic = &h
	case VariantNoTokenTrades:
		h := heuristic.DefaultConfig()
		h.AttackTokenTrades = false
		opt.Heuristic = &h
	case VariantAttritionFocus:
		h := heuristic.DefaultConfig()
		h.AttritionOpenSeats = false
		opt.Heuristic = &h
	case VariantNoRound6Attacks:
		h := heuristic.DefaultConfig()
		h.FocusByDamage = false
		h.AttackFreeBlocks = false
		h.AttackDeathTriggers = false
		h.AttackTokenTrades = false
		h.AttritionOpenSeats = false
		opt.Heuristic = &h
	}
	if spec.Tier.NeedsModel() && spec.Deck != "" {
		// The static, prompt-cached half of a model seat's prompt is
		// the decklist it is holding. A model seat given the wrong
		// deck profile is being asked to reason about a list it was
		// never dealt, which is a worse measurement than no profile
		// at all.
		if p, ok := deckprofile.Build(cfg.Index, spec.Deck); ok {
			opt.Deck = p
		}
	}
	pol, err := tiers.New(spec.Tier, opt)
	if err != nil {
		return nil, inst, fmt.Errorf("botarena: %w", err)
	}
	if mp, ok := pol.(*model.Policy); ok {
		inst.funnel = mp
	}
	return pol, inst, nil
}

func seatDeck(cfg Config, spec SeatSpec) ([]game.Card, error) {
	if list := cfg.Lists[spec.Deck]; list != nil {
		return list(), nil
	}
	switch spec.Deck {
	case "":
		return BattleDeck(uuid.Nil), nil
	case ExertDeckID:
		return ExertBattleDeck(uuid.Nil), nil
	case MonolithDeckID:
		return MonolithBattleDeck(uuid.Nil), nil
	case AnswersDeckID:
		return AnswersBattleDeck(uuid.Nil), nil
	case TricksDeckID:
		return TricksBattleDeck(uuid.Nil), nil
	case ThopterDeckID:
		return ThopterBattleDeck(uuid.Nil), nil
	case GhastDeckID:
		return GhastBattleDeck(uuid.Nil), nil
	case XPumpsDeckID:
		return XPumpsBattleDeck(uuid.Nil), nil
	case CantBlockDeckID:
		return CantBlockBattleDeck(uuid.Nil), nil
	case HasteDeckID:
		return HasteBattleDeck(uuid.Nil), nil
	case CountersDeckID:
		return CountersBattleDeck(uuid.Nil), nil
	case CyclingDeckID:
		return CyclingBattleDeck(uuid.Nil), nil
	case TapsDeckID:
		return TapsBattleDeck(uuid.Nil), nil
	}
	return CuratedDeck(cfg.Index, spec.Deck)
}

func checkOrder(order []int, n int) error {
	if len(order) != n {
		return fmt.Errorf("botarena: order has %d entries for %d seats", len(order), n)
	}
	seen := make([]bool, n)
	for _, k := range order {
		if k < 0 || k >= n || seen[k] {
			return fmt.Errorf("botarena: order %v is not a permutation of 0..%d", order, n-1)
		}
		seen[k] = true
	}
	return nil
}

// errWallClock is the cause this game's own wall deadline cancels
// with. It is what tells a cancelled game apart from an exhausted
// one — see watchTable.
var errWallClock = errors.New("botarena: per-game wall clock exhausted")

// watchInterval is how often the supervision loop looks at the table.
//
// It used to be 2ms. Every pass takes the game's read lock (Snapshot)
// and the room's mutex (Seq) — the same mutex ws.Room.apply holds
// across a Game clone and a dump write — so 500 Hz is ~900k lock
// acquisitions over a 30-minute budget, contending with precisely the
// decision latency this harness reports, and burning a core per game
// to do it. The stall threshold is 3×MaxThink+15s, so polling at
// 100ms costs the stall detector nothing measurable.
const watchInterval = 100 * time.Millisecond

// watchTable is the supervision loop: it stops the game at the turn
// budget, the wall clock or a stall, and fills the evidence in.
func watchTable(ctx context.Context, room *ws.Room, g *game.Game, cfg Config, res *GameResult) {
	lastSeq, lastMove := room.Seq(), time.Now()
	tick := time.NewTicker(watchInterval)
	defer tick.Stop()
	for {
		snap := g.Snapshot()
		if snap.State != game.StateActive || snap.Turn.Round > cfg.TurnBudget {
			return
		}
		if seq := room.Seq(); seq != lastSeq {
			lastSeq, lastMove = seq, time.Now()
		} else if time.Since(lastMove) > cfg.Stall {
			res.Stalled = true
			res.StallDump = stallDump(g, snap.Turn, fmt.Sprintf("no move for %s", cfg.Stall))
			return
		}
		if ctx.Err() != nil {
			stopped(ctx, cfg, snap.Turn.Round, res)
			return
		}
		select {
		case <-ctx.Done():
		case <-tick.C:
		}
	}
}

// stopped classifies a game whose context ended before the game did:
// its own wall clock ran out (a stall, reported) or the RUN was
// cancelled (an abort, dropped). Both watchTable and stepTable end
// this way, and the two must not disagree about which is which.
func stopped(ctx context.Context, cfg Config, round int, res *GameResult) {
	if errors.Is(context.Cause(ctx), errWallClock) {
		res.Stalled = true
		res.StallDump = fmt.Sprintf("wall clock (%s) exhausted at turn %d", cfg.Wall, round)
		return
	}
	// The RUN was cancelled — a Ctrl-C, or a caller's own deadline.
	// This game neither stalled nor finished: it is a fragment, and the
	// only honest thing to say about it is that it was interrupted.
	res.Aborted = true
}

// stepTable is watchTable for a lockstep game (Config.Lockstep): it
// does not watch the seats, it IS their schedule. Each round steps
// every seat once, in seat order, on this goroutine; the game ends at
// the turn budget, the wall clock, or a stall.
//
// The stall is exact rather than timed. Every commit at the table is
// made inside some seat's Step, so a round in which the room's
// sequence did not move is a round in which no seat had anything it
// was willing to do — and the next round would be the same round.
// Waiting Config.Stall to be sure would buy nothing.
//
// The wall clock still bounds it: Step checks ctx before every action,
// and a policy's decision is bounded by MaxThink.
func stepTable(ctx context.Context, room *ws.Room, g *game.Game, runners []*aiseat.Runner, cfg Config, res *GameResult) {
	// retired marks a seat whose Step said "exit" while the game went
	// on — a concession. A concurrent runner's loop ends there, so a
	// stepped one is not stepped again either.
	retired := make([]bool, len(runners))
	var watch progressWatch
	for {
		snap := g.Snapshot()
		if snap.State != game.StateActive || snap.Turn.Round > cfg.TurnBudget {
			return
		}
		if ctx.Err() != nil {
			stopped(ctx, cfg, snap.Turn.Round, res)
			return
		}
		before := room.Seq()
		for i, r := range runners {
			if retired[i] || r.Step(ctx) {
				continue
			}
			if ctx.Err() != nil || g.CurrentState() != game.StateActive {
				// The game ended or ctx is done: the top of the loop
				// says which.
				break
			}
			retired[i] = true
		}
		if ctx.Err() != nil || g.CurrentState() != game.StateActive {
			continue
		}
		if room.Seq() == before {
			res.Stalled = true
			res.StallDump = stallDump(g, g.Snapshot().Turn, "no move in a full lockstep round")
			return
		}
		// #10043: moves applied, but the game did not move. Every pass
		// commits, so the sequence check above never sees a table whose
		// passes all apply while the stack never resolves.
		if watch.round(g) {
			res.Stalled = true
			res.StallDump = stallDump(g, g.Snapshot().Turn,
				fmt.Sprintf("moves applied but the game did not move in %d lockstep rounds", idleRoundLimit))
			return
		}
	}
}

// stallDump is everything a reader needs to file the stall: where the
// table froze, what it was waiting for, and every seat's legal moves.
// cause is the stall's own first words — "no move for 45s", or the
// lockstep schedule's "no move in a full lockstep round".
func stallDump(g *game.Game, turn game.Turn, cause string) string {
	var pending int
	var kinds []string
	g.ReadSnapshot(func() {
		pending = len(g.PendingChoices)
		seen := map[game.PendingChoiceKind]bool{}
		for _, c := range g.PendingChoices {
			if c == nil || seen[c.Kind] {
				continue
			}
			seen[c.Kind] = true
			kinds = append(kinds, string(c.Kind))
		}
	})
	sort.Strings(kinds)
	return fmt.Sprintf("%s at turn %d step %s priority=%v pending=%d kinds=[%s]\n%s",
		cause, turn.Round, turn.Step, turn.PriorityHolder,
		pending, strings.Join(kinds, ", "), describeSeats(g))
}

// describeSeats prints every seat and every move on offer to it — the
// same dump the whole-game tests print on a stall, because the first
// question about a frozen table is always "what could anybody have
// done".
func describeSeats(g *game.Game) string {
	var b strings.Builder
	type line struct {
		id         uuid.UUID
		name       string
		life, hand int
		elim       bool
	}
	var seats []line
	g.ReadSnapshot(func() {
		for _, p := range g.Seats {
			seats = append(seats, line{p.ID, p.Name, p.Life, p.Hand.Size(), p.Eliminated})
		}
	})
	for _, p := range seats {
		moves := legal.EnumerateFor(g, p.id)
		fmt.Fprintf(&b, "  %s life=%d hand=%d elim=%v moves=%d\n", p.name, p.life, p.hand, p.elim, len(moves))
		for _, m := range moves {
			fmt.Fprintf(&b, "      %s  %s\n", m.Label, string(m.Params))
		}
	}
	g.ReadSnapshot(func() {
		for _, c := range g.PendingChoices {
			if c == nil {
				continue
			}
			fmt.Fprintf(&b, "  pending %s chooser=%s reason=%q\n", c.Kind, c.Chooser, c.Reason)
		}
		// #10043: what is waiting to resolve, newest first, so a stack
		// that never resolves names the item it is stuck under.
		items := make([]*game.StackItem, 0, len(g.StackMeta))
		for _, it := range g.StackMeta {
			if it != nil {
				items = append(items, it)
			}
		}
		sort.Slice(items, func(i, j int) bool { return items[i].Seq > items[j].Seq })
		for i, it := range items {
			if i == 12 {
				fmt.Fprintf(&b, "  stack: %d more\n", len(items)-i)
				break
			}
			fmt.Fprintf(&b, "  stack seq=%d kind=%s label=%q source=%s\n", it.Seq, it.Kind, it.Label, it.SourceCardID)
		}
	})
	return b.String()
}

// Run plays Config.Games games and aggregates them.
//
// sink, when non-nil, is called with each GameResult as it finishes,
// on Run's own goroutine. That is how `boteval arena` streams
// games.jsonl: a run of ten model games takes an hour, and a harness
// that writes nothing until the end is a harness whose evidence a
// Ctrl-C destroys.
func Run(ctx context.Context, cfg Config, sink func(GameResult)) (Summary, error) {
	cfg = cfg.withDefaults()
	if err := cfg.Validate(); err != nil {
		return Summary{}, err
	}
	sum := Summary{Config: describeConfig(cfg), Started: time.Now(), PerPolicy: map[string]*PolicyTotals{}}
	acc := newRunAcc(len(cfg.Seats))
	if cfg.TwoHeadedGiant {
		acc.twoHeadedGiant()
	}
	if cfg.Emperor {
		acc.emperor(cfg.emperorSettings().EffectiveEmperorTeams())
	}
	if cfg.Star {
		acc.star()
	}
	started := time.Now()
	for i := 0; i < cfg.Games; i++ {
		if err := ctx.Err(); err != nil {
			// A cancelled run reports what it managed, rather than
			// throwing away an hour of games because the last one
			// was interrupted.
			finishSummary(&sum, acc, cfg, started)
			return sum, err
		}
		order := Order(len(cfg.Seats), i, cfg.Rotate)
		if cfg.TwoHeadedGiant {
			order = TeamOrder(i, cfg.Rotate)
		}
		if cfg.Emperor {
			es := cfg.emperorSettings()
			order = EmperorTeamOrderOf(i, cfg.Rotate, es.EffectiveEmperorTeamSize(), es.EffectiveEmperorTeams())
		}
		res, err := Play(ctx, cfg, cfg.Seed+uint64(i), order)
		if err != nil {
			// Finalised exactly like the cancellation path above. The
			// games that DID play can be hours of evidence, and
			// returning a Summary whose PerPolicy is the empty map it
			// started as would print a report with empty Play, Funnel
			// and Latency tables and `elapsed 0s` over a games.jsonl
			// full of real games.
			finishSummary(&sum, acc, cfg, started)
			return sum, err
		}
		if res.Aborted {
			// Cancelled mid-game: a fraction of a game, not a result.
			// Dropped rather than tallied — a half-played game folded
			// into every policy's win rate is worse than no game.
			finishSummary(&sum, acc, cfg, started)
			if cerr := ctx.Err(); cerr != nil {
				return sum, cerr
			}
			return sum, context.Canceled
		}
		if sink != nil {
			sink(res)
		}
		acc.add(res)
		if res.DecisionLogStats != nil {
			sum.DecisionLog.Add(*res.DecisionLogStats)
		}
		if res.Autopass != nil {
			if sum.Autopass == nil {
				sum.Autopass = &AutopassReport{}
			}
			sum.Autopass.merge(res.Autopass)
		}
		sum.Games = append(sum.Games, digest(res))
		if cfg.TwoHeadedGiant || cfg.Emperor {
			sum.Teams = sum.Teams.add(res)
		}
		if cfg.Star {
			sum.Star = sum.Star.add(res)
		}
	}
	finishSummary(&sum, acc, cfg, started)
	return sum, nil
}

// finishSummary derives result-shaped metadata from the games that actually
// completed. Config.Games remains the requested run length, while Chairs and
// ChairWarning describe the evidence present in this summary. That distinction
// matters when cancellation or a later game-start error returns a partial run.
func finishSummary(sum *Summary, acc *runAcc, cfg Config, started time.Time) {
	sum.Elapsed = time.Since(started)
	acc.fill(sum, len(cfg.Seats))
	played := len(sum.Games)
	sum.Config.Chairs = ChairCounts(len(cfg.Seats), played, cfg.Rotate)
	if cfg.TwoHeadedGiant {
		// teams.go: TeamOrder also cycles every four games, so the
		// warning below holds as it is.
		sum.Config.Chairs = TeamChairCounts(played, cfg.Rotate)
	}
	if cfg.Emperor {
		es := cfg.emperorSettings()
		sum.Config.Chairs = EmperorChairCountsOf(played, cfg.Rotate, es.EffectiveEmperorTeamSize(), es.EffectiveEmperorTeams())
	}
	sum.Config.ChairWarning = ChairBalanceWarning(len(cfg.Seats), played, cfg.Rotate)
}

// detectedLoops is the cycle detector's announcements in g's event log
// (ADR 0253). Caller holds the read lock.
func detectedLoops(g *game.Game) []string {
	var out []string
	for _, ev := range g.Events {
		if ev.Kind == game.EventLoopRecording && ev.Call == game.LoopPhaseDetected {
			out = append(out, fmt.Sprintf("seq %d: %s", ev.Seq, ev.Label))
		}
	}
	return out
}
