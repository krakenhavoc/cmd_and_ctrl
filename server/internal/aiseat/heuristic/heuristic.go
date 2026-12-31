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
	// unplannedMana is withoutUnplannedMana's battlefield copy of the
	// last view (opaque_rider_mana.go, #8121).
	unplannedMana unplannedManaMemo

	mu sync.Mutex
	// quietSeen is, per game and seat, the attacks the log has shown
	// (Config.AttackQuietTable, attack_quiet_table.go).
	quietSeen map[string]*quietMemo
	// agg is the aggression rotation (threat.go).
	agg aggression
	// hopelessTurns counts consecutive turns the position has been
	// judged lost; hopelessTurn is the turn the last one was
	// counted on, so one turn cannot count twice.
	hopelessTurns int
	hopelessTurn  int
	// hopelessOwnTurn: one of those turns was the bot's own, past its
	// draw (Config.ConcedeOtherClocks).
	hopelessOwnTurn bool
	// judgedTurn is the turn ShouldConcede last judged, under
	// Config.ConcedeReadsTurnStart.
	judgedTurn int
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
	// holdUpThisTurn is the cards holdUp held earlier this turn
	// (Config.HoldUpKeepsTurn, holdup_turn.go).
	holdUpThisTurn *turnHolds
	// lethalThisTurn is the spells lethalLine cast this turn
	// (Config.CounterWarGuardsLethal, counter_war_lethal.go).
	lethalThisTurn *turnHolds
	// cleanupKept is the removal held in this turn's end step that the
	// cleanup's discard keeps (Config.CleanupKeepsAnswer,
	// cleanup_keeps_answer.go).
	cleanupKept *keptAnswer
	// discardHolds is the cards held this turn for a later window, with
	// what each hold was worth (Config.DiscardKeepsHeldUp,
	// discard_held_up.go).
	discardHolds *turnPrices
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
	// swing is the sweep the bot put off to this turn's second main phase
	// and its creatures that attack first (#8117, swing_before_sweep.go).
	swing *sweepSwing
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
	// tapNoThisTurn is how often the policy declined each opposing card's
	// tap offer this turn (tap_offer_loop.go, #9254).
	tapNoThisTurn *turnPickCounts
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
	// ownDeck is the seat's own decklist, as the runner handed it
	// (SetOwnDeck, ADR 0247 §1), and ownDeckSeat the seat it is for. It
	// is given, not learned, so Reset keeps it.
	ownDeck     []aiseat.DeckCard
	ownDeckSeat string
	// ownNames is ownDeck's wipes and tutors for any card by name (#8588).
	ownNames *ownDeckNames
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
	// trickSeen is the combat tricks each seat has shown this game
	// (Config.AttackTrickSeen, attack_trick_seen.go, #9545).
	trickSeen *trickMemo
	// removalSeen is the instant removal each seat has shown this game
	// (Config.AuraRemovalRisk, aura_removal_risk.go, #9626).
	removalSeen *trickMemo
	// hits is the turn each opponent last attacked the bot
	// (Weights.Retaliation, retaliation.go, #9938).
	hits *hitMemo
	// secondCasts is the casts of second-cast win cards each seat has
	// made this game (Config.PriceAltWins, alt_win.go, #8277).
	secondCasts *secondCastMemo
}

// New returns a heuristic policy with the default tuning.
func New() *Policy { return NewWithConfig(DefaultConfig()) }

// NewWithConfig returns a heuristic policy with explicit tuning. A
// zero Weights inside cfg is filled in with DefaultWeights.
func NewWithConfig(cfg Config) *Policy {
	if cfg.Weights == (Weights{}) {
		cfg.Weights = DefaultWeights()
	}
	// ScoreEval is a Weights method, so the switch rides on the weights.
	cfg.Weights.lastOpponentOnce = cfg.CountLastOpponentOnce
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
	p.hopelessTurns, p.hopelessTurn, p.hopelessOwnTurn = 0, 0, false
	p.tail = nil
	p.heldThisTurn = nil
	p.cleanupKept = nil
	p.discardHolds = nil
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
	p.trickSeen = nil
	p.quietSeen = nil
	p.hits = nil
	p.secondCasts = nil
}

// state is everything one decision needs, computed once. Building it
// is two passes over the battlefield and one over the seats — well
// under a millisecond on a four-player board, which is what keeps
// the policy inside MaxThink with room to spare.
type state struct {
	// asked is the ID of the bot's own stack item a "you may" is being
	// priced for: not yet an answer to what is under it
	// (own_flicker_prompt.go, #8223).
	asked string
	// triggerTraits memoizes pendingTriggerTraits by trigger ID for this
	// decision: a trigger_order prompt offers about two orders per
	// trigger, each priced over every trigger (trig119).
	triggerTraits *triggerTraitsMemo
	// handRowPricing is set while handDiscardRowValue asks payoffOf for
	// a hand row's price before its own (hand_discard_row.go, #8649).
	handRowPricing bool
	// xWaitPricing is set while xSpellWaits prices a cast at another X,
	// so the prices it asks for are not held themselves (x_spell_wait.go,
	// #9775).
	xWaitPricing bool
	// searchPicked is set while a multi-card search pick is priced: the
	// lands before the one being priced, which colorSources counts as
	// the bot's own (search_pick_sources.go, #8412).
	searchPicked []*protocol.CardView
	// searchPickLast is the land searchPickNext saw last, moved into
	// searchPicked before the next one is priced.
	searchPickLast *protocol.CardView
	// stormCopy is, per storm spell priced this decision, what one more
	// copy adds to its cast (storm_copies.go, #8334), for the turn plan.
	stormCopy map[string]float64
	// heldPricing is set while heldReturnValue prices the card a holder
	// gives back, so a held card that itself holds one is not followed
	// (held_steals.go, #8307).
	heldPricing bool
	// targetsStay is set while a move that changes its pick on the
	// battlefield is priced: a holder it changes gives nothing back
	// (held_steals.go, #8307).
	targetsStay bool
	// choiceWindow is set while decideChoice prices the answers to a
	// pending choice, whose every answer is a pick: no hold is on offer
	// (rock_removal_turns.go, #8103).
	choiceWindow bool
	// counterHosts is the +1/+1 counter gains decideChoice's answers share
	// (counter_host_memo.go, #9703). Nil outside it.
	counterHosts *counterHostMemo
	// enterSeen is Policy.enterSeen as this decision began: the
	// creature_enters damage a card name's rows declared when last seen
	// this game (#6923, mass_return.go). Read only.
	enterSeen map[string]int
	// menaceBlocks is Config.MenaceBlocks, for matchBlocks (#6610).
	menaceBlocks bool
	// knownTopDraw is Config.OneDrawReadsKnownTop, for the one-draw
	// estimates (known_top_draw.go, #9263).
	knownTopDraw bool
	// exilePlayReads is Config.SeenReadsExilePlay, for seenWipe and
	// seenFog (seen_exile.go, #9263).
	exilePlayReads bool
	// runawayFocus is Config.RunawayLeaderFocus, for threatDamageScale
	// (#9057).
	runawayFocus bool
	// sweepOnlyKeyword is Config.SweepOnlyKeyword, for sweepRemoves and
	// sweepShare (only_keyword_sweep.go, #8100).
	sweepOnlyKeyword bool
	// sweepSparesKeyword is Config.SweepSparesKeyword, for the same two
	// (only_keyword_sweep.go, #8191).
	sweepSparesKeyword bool
	// sweepSparesCounter is Config.SweepSparesCounter, for the same two
	// (only_keyword_sweep.go, #8368).
	sweepSparesCounter bool
	// partialSweepDeaths is Config.CountPartialSweepDeaths, for the readers
	// of a sweep's deaths (sweep_partial_deaths.go, #9144).
	partialSweepDeaths bool
	// sweepDeathsInRange is Config.SweepDeathsInRange, for sweepsKill
	// and sweepsMayKill (#10329).
	sweepDeathsInRange bool
	// countsCreatures is Config.SweepCountsCreatures, for sweepRemoves
	// and countedSweeps (sweep_count_creatures.go, #9934).
	countsCreatures bool
	// menaceTwo is Config.MenaceNeedsTwo, for lethalCombatWith (#6724).
	menaceTwo bool
	// trimLethal is Config.TrimCountsLethalCombat under SearchLethal,
	// for committedPower.
	trimLethal bool
	// ownLib is the bot's library as its own decklist reads it, or nil
	// (Config.DrawsReadOwnLibrary, own_library.go, ADR 0247 §2).
	ownLib *ownLibrary
	// miracles is the printed miracle cost of each card of the bot's
	// own decklist that has one, by name, and miracleBy what the deck's
	// own granters would make each cost (aiseat.DeckCard.Miracle and
	// MiracleBy, #9590); nil when the policy was not told this seat's
	// deck.
	miracles  map[string]string
	miracleBy map[string]map[string]string
	// drawsPerTurn is nextTurnCards, the cards the bot draws a turn
	// (#7633, draw_punisher_lethal.go).
	drawsPerTurn float64
	// keySkipsUncounterable is Config.CounterWarySkipsUncounterable
	// (#9589, counter_wary_uncounterable.go).
	keySkipsUncounterable bool
	// rowEachLoss is Config.StackRowsLoseEachOpponent (#10030,
	// stack_row_loss.go).
	rowLossEach bool
	// castsTheirCards is Config.CastSeesOpponentCards (#7270).
	castsTheirCards bool
	// splitHalfCasts is Config.SplitHalfCasts (#7879, split_half.go).
	splitHalfCasts bool
	// faceCastPurpose is Config.FaceCastReadsPurpose (#8034, face_purpose.go).
	faceCastPurpose bool
	// wardReadsRow is Config.WardCostReadsRow (#7534, ward_targets.go).
	wardReadsRow bool
	// cfgWardEntersExile is Config.WardPaysForEntersExile (#10005,
	// ward_enters_exile.go).
	cfgWardEntersExile bool
	// holdPlayerTargetTokens is Config.HoldPlayerTargetTokens (#10117,
	// flash_hold_player_targets.go).
	holdPlayerTargetTokens bool
	// cleanupKept is the card this turn's cleanup discard keeps, or ""
	// (cleanup_keeps_answer.go, #7608).
	cleanupKept string
	// heldUp is the cards this turn's holdUp kept mana open for, with
	// what each hold was worth (Config.DiscardKeepsHeldUp,
	// discard_held_up.go); nil when there are none.
	heldUp map[string]float64
	// wardReadsAttached is Config.WardReadsAttached (#7829).
	wardReadsAttached bool
	// wardReadsLostGrant is Config.WardReadsLostGrant (#9608).
	wardReadsLostGrant bool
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
	// landNextTurn caches landNextTurnScore by land instance (#8436).
	landNextTurn map[string]nextTurnScore
	w            Weights
	me           string
	view         *protocol.GameView
	evals        map[string]*SeatEval
	// order is the seat-order list of player IDs: the deterministic
	// iteration order for anything a decision depends on.
	order []string
	// opps is the live opposition, threat-ranked, highest first.
	opps []*SeatEval
	// mates is the bot's teammates at a team table (teams.go, #8521,
	// Config.TeamAware); nil at a free-for-all table.
	mates map[string]bool
	// teams is every seat's team at a team table, nil otherwise or with
	// Config.TeamAware off (teams.go).
	teams map[string]int
	// sharedTeams is set when the teams share life and turns (Two-Headed
	// Giant, PlayerView.Team); an Archenemy table's teams (#8582,
	// archenemyTeams) and an Emperor table's (CR 809.7) share neither.
	sharedTeams bool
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
	// flickerTaps is set while the picks of a row that returns what it
	// exiles tapped are being priced (tapped_flicker.go).
	flickerTaps bool
	// tapsMates is Config.TapsSpareTeammate (tap_stops.go, #10044): a
	// tap-only row's pick of the teammate's permanent is the bot's own.
	tapsMates bool
	// altPaid is the bot's permanents that the cast whose picks are being
	// priced sacrifices for its alternative cost (alt_cost_sacrifice.go,
	// #7976). Nil outside that pricing.
	altPaid map[string]bool
	// bounced is the picks of the move being priced that it only returns
	// to their owners' hands (bounce_price.go, #9477). Nil outside that
	// pricing.
	bounced map[string]bool
	// secondCasts is Policy.secondCasts' counts as this decision began:
	// the casts each seat has made of a card declaring a second_cast win,
	// by "seat|name" (alt_win.go, #8277). Read only.
	secondCasts map[string]int

	// bf, mine, stack, graveyard, exile index the view by instance ID.
	// `mine` is the bot's own hand and command zone — the only
	// hidden zone it is entitled to read.
	bf map[string]*protocol.CardView
	// bfOrder caches bfCards: bf's cards in the view's order, for the
	// bf map it was built from (bf_order.go, #10238).
	bfOrder   *bfOrderCache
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
	// seenLoss is what each source took from the bot outside combat over
	// the last round, read off the log once (seen_drain_lethal.go, #10034).
	seenLoss map[string]int
	// heldPriceNow is Config.HeldPriceNow (held_price.go, #9666).
	heldPriceNow bool
	// keepHeldAlt is Config.KeepHeldAltCost (keep_mana_alt.go, #10278).
	keepHeldAlt bool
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
	// roomReadsSpentTurn is Config.DrawRoomReadsSpentTurn
	// (draw_room_spent.go): drawRoom counts the play left on the bot's
	// own turn only when it can make one.
	roomReadsSpentTurn bool
	// animateMatesAsOwn is Config.ManaValueAnimateTeamAsOwn
	// (mv_animate_team.go, #10039).
	animateMatesAsOwn bool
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
	// equipRuns is the equip moves this decision dry-runs, under
	// Config.CapEquipDryRuns (#9944, equip_dry_run_cap.go).
	equipRuns *equipRunCap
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
	// noTrick, while an opened attack is priced (cantBlockGain), leaves
	// Config.AttackTrickRisk's guessed pump out of the swing
	// (attack_trick.go): taking a blocker away does not answer a trick.
	noTrick bool
	// crackMemory is answeredCrackKills' memory (#7962,
	// crack_answered.go's crackMemoState).
	crackMemory *crackMemoState
	// cleanupPrices is the cleanup discard's price of each card in hand
	// (#9914, cleanup_price_memo.go).
	cleanupPrices *cleanupPriceMemo
	// attachRests is firstEquipShortfall's host tables (perf8,
	// attach_rest_memo.go).
	attachRests *attachRestMemo
	// oneDrawSwings is oneDrawLethalFloor's swing with nothing gone, by
	// seat (data159, one_draw_swing_memo.go).
	oneDrawSwings *oneDrawSwingMemo
	// freeSaves is freeSaveCost's free save rows, by controller (data159,
	// block_save_rows.go).
	freeSaves *freeSaveRowsMemo
	// pushes is lethalPushNow's answers per seat while one price asks
	// it for host after host (sharePushes, #7962); nil otherwise.
	pushes *pushShare
	// pairs is couldBlock's answers on this board (#7962,
	// pair_table.go).
	pairs *pairTable
	// blockReads is decideBlock's read of its window (#7962,
	// block_reads.go). Nil outside it.
	blockReads *blockReads
	// handKeeps is handKeepValue's memories of this state's hand
	// (hand_keep_memo.go, #9948).
	handKeeps *handKeepMemos
	// protectionEvades is Config.ProtectionEvasion (#6723): couldBlock
	// reads an attacker's protection as the blockers it shuts out.
	protectionEvades bool
	// blockerBars is Config.ReadBlockerBars (#7550) for couldBlock.
	blockerBars bool
	// attackerBars is Config.ReadAttackerBars (#8392) for couldBlock.
	attackerBars bool
	// lifelinkBlocks is Config.LifelinkBlocks for the free functions
	// that ask whether a swing kills a seat (lifelink_blocks.go).
	lifelinkBlocks bool
	// sacGainBlocks is Config.SacrificeGainBlocks for the same functions
	// (sacrifice_gain_blocks.go).
	sacGainBlocks bool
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
	// trampleAmpAbsorb is Config.TrampleAssignsBeforeAmps for the same
	// (trample_amps.go).
	trampleAmpAbsorb bool
	// counterAmps is Config.CounterDamageDoublers for the same
	// (ampDamageOf, #7729).
	counterAmps bool
	// lifeAmps is Config.OwnTurnLifeDoublers for the same (life_amps.go,
	// #7841).
	lifeAmps bool
	// crackLifeX is Config.CrackBackLifeDoublers for the crack-back's
	// free functions (crack_life_doublers.go, #10114).
	crackLifeX bool
	// exileRemovalKnown is Config.SurviveSavesByThreat for threatsTo: a
	// targeted spell that declares RemovesByExile is no destroy (#6789).
	exileRemovalKnown bool
	// bounceRemovalKnown is Config.BounceIgnoresIndestructible for
	// threatsTo: nor is one that declares RemovesByBounce (#7088).
	bounceRemovalKnown bool
	// itemRemovalKnown is Config.ThreatReadsItemRemoval for threatsTo
	// (item_beyond_destroy.go, #8196).
	itemRemovalKnown bool
	// itemTextKnown is Config.IndestructibleReadsItemText for threatsTo
	// (item_text_destroy.go, #9886).
	itemTextKnown bool
	// stackExileKnown is Config.StackExileIgnoresIndestructible for
	// stackHarmToBesides (stack_doom.go, data70).
	stackExileKnown bool
	// pendingCombatRemoval is Config.PendingCombatRemoval for
	// incomingCombatDamage (combat_removal_pending.go, #8380), and
	// leaving the attackers it reads, built on first use.
	pendingCombatRemoval bool
	leaving              map[string]bool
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
	// goadItemsNoThreat is Config.GoadItemsNoThreat for opposingThreat
	// (goad_ends.go, #9789).
	goadItemsNoThreat bool
	// doomSkipsCountered is Config.DoomSkipsCounteredSpells
	// (doom_countered.go, #7855).
	doomSkipsCountered bool
	// doomWaitsForWard is Config.DoomWaitsForWard (doom_ward.go, #9176).
	doomWaitsForWard bool
	// doomReadsCounters is Config.DoomReadsTargetedCounters
	// (doom_targeted_counter.go).
	doomReadsCounters bool
	// doomReadsOwnPasser is Config.DoomReadsOwnPasser
	// (salvage_pending.go, #10085).
	doomReadsOwnPasser bool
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
	// ownAttackDoubling is Config.OwnAttackDoubling for lethalCombatWith
	// (own_attack_doubling.go, look25).
	ownAttackDoubling bool
	// activatedPumpsInKill is Config.ActivatedPumpsInKill
	// (activated_pumps_kill.go, #7058).
	activatedPumpsInKill bool
	// raceNeedsPower is Config.RaceNeedsPower for raceSwing (#7064).
	raceNeedsPower bool
	// crackCmdr is Config.CrackBackCommanderDamage for raceAfter (#7055).
	crackCmdr bool
	// crackDouble is Config.CrackBackDoubleStrike (crack_double_strike.go).
	crackDouble bool
	// cmdrAmps is Config.CommanderDamageAmps (cmdr_damage_amps.go).
	cmdrAmps bool
	// crackAnswered is Config.CrackBackAnswered for raceAfter (#6791).
	crackAnswered bool
	// crackSpare is Config.CrackBackSpare for raceAfter (#8700).
	crackSpare bool
	// readGoad is Config.CrackBackReadsGoad (goad_crack.go, #7170).
	readGoad bool
	// readLeaving is Config.HomeSkipsLeaving (leaving_home.go, #9988).
	readLeaving bool
	// coordinate is Config.TeamCoordination (teams_play.go, #8521).
	coordinate bool
	// teamRace is Config.TeamRace (team_race.go, #8521).
	teamRace bool
	// sharedNext is Config.SharedTurnNext (shared_turn_next.go, #9576).
	sharedNext bool
	// crackGrowth is Config.CrackBackTeamGrowth (crack_back_growth.go, #7546).
	crackGrowth bool
	// crackOwnTurn is Config.CrackBackOwnTurn (crack_own_turn.go, #10156).
	crackOwnTurn bool
	// selfPumps is Config.ActivatedSelfPumps (self_pumps.go, #9101).
	selfPumps bool
	// crackCombat is Config.CrackBackCombatCounters (crack_back_combat.go, #7692).
	crackCombat bool
	// crackEquips is Config.CrackBackEquips (crack_back_equips.go, #9811).
	crackEquips bool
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
	// defenderPerType is Config.SelfAttackDefenderDamage for the same
	// (attack_defender_damage.go, #8234).
	defenderPerType bool
	// attackCountedDamage is Config.AttackCountedDamage for
	// selfAttackDamage (attack_counted_damage.go, #7638).
	attackCountedDamage bool
	// reflectedDamage is Config.ReflectedDamageKills for lethalCombatWith
	// and unblockedPower (reflected_damage.go, #6610).
	reflectedDamage bool
	// deathDrainSwing is Config.AttackDeathDrainKills for the same
	// (attack_death_drains.go, judged106).
	deathDrainSwing bool
	// teamEachLoss and teamEachLossAtUs are Config.TeamEachLoss and
	// Config.TeamEachLossAtUs (team_each_loss.go, #9573).
	teamEachLoss, teamEachLossAtUs bool
	// counterAnthems is Config.CounterAnthems for lethalCombatWith
	// (counter_anthem.go, #6724).
	counterAnthems bool
	// firstStrikeHitCounters is Config.FirstStrikeHitCounters for
	// lethalCombatWith (first_strike_counters.go, #6724).
	firstStrikeHitCounters bool
	// lifeSaves is lifeRowSaves' answer, once asked (#9177,
	// life_save_rows.go).
	lifeSaves map[string]bool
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
	// stackActivatedRemoval and mateCombatRemoval are the Config switches
	// of the same names (activated_removal_doom.go, #9574).
	stackActivatedRemoval bool
	mateCombatRemoval     bool
	// readsPendingAnswers is Config.ReadsPendingAnswers for stackHarmTo
	// (pending_answers.go, #9690).
	readsPendingAnswers bool
	// stackEachExile is Config.StackDoomReadsEachExile for stackHarmTo, and
	// sweptBefore what the original of the sweep being copied does, set
	// only while the copy is priced (doomed_twice.go, #9182).
	stackEachExile bool
	sweptBefore    map[string]sweptBefore
	// eachExileWaitsForWard is Config.EachExileWaitsForWard for
	// stackHarmTo (doomed_twice.go, #9971).
	eachExileWaitsForWard bool
	// damageDoublers is Config.CountsDamageDoublers for damageToMeFactor
	// (#8217).
	damageDoublers bool
	// sweepDoublers and pickDoublers are Config.SweepReadsDamageDoublers
	// and Config.PickReadsDamageDoublers with a doubler on the battlefield
	// (doubled_pick.go, #9175).
	sweepDoublers, pickDoublers bool
	// stackSelfSacrifice is Config.StackSelfSacrifice for stackHarmTo
	// (self_sacrifice_doom.go, #7963).
	stackSelfSacrifice bool
}

func (p *Policy) newState(in aiseat.Input) *state {
	if p.cfg.ReadComputedMana {
		// #7249: a computed mana row reads as what it adds now.
		in.View = withComputedMana(in.View, &p.computedMana)
		if p.cfg.LandDropReadsComputedMana {
			// judged84: and a land in the bot's own hand.
			in.View = withComputedHandMana(in.View, in.Seat.String())
		}
	}
	if p.cfg.DropOpaqueRiderMana {
		// #8121: a row of its own that auto-pay never plans is no mana.
		in.View = withoutUnplannedMana(in.View, in.Seat.String(), &p.unplannedMana)
	}
	if !p.cfg.CombatReadsPrevention {
		in.View = withoutDamageLimits(in.View)
	}
	if !p.cfg.ShieldsSeeUmbraArmor {
		// #9010: an Aura's umbra armor reads as no shield.
		in.View = withoutUmbraArmor(in.View)
	}
	if p.cfg.CombatSeesShields {
		// #8670: a shielded creature doesn't die in combat.
		in.View = withCombatShields(in.View)
	}
	if !p.cfg.PriceKickedEach {
		// #7823: a multikicker's payoff reads as it did before.
		in.View = withoutKickedEach(in.View)
	}
	if !p.cfg.PriceConditionalReturns {
		// #8543: a return with terms reads as undeclared.
		in.View = withoutReturnTerms(in.View)
	}
	// #8937: a return that needs a colour spent (spent_color_returns.go).
	in.View = withSpentColorReturns(in.View, in.Seat.String(), p.cfg.ReturnReadsSpentColor)
	if !p.cfg.PriceSubtypeTriggers {
		// #8385: a trigger narrowed to a subtype reads as undeclared.
		in.View = withoutSubtypeTriggers(in.View)
	}
	v := &in.View
	st := &state{
		landChoices:        in.Moves,
		menaceBlocks:       p.cfg.MenaceBlocks,
		knownTopDraw:       p.cfg.OneDrawReadsKnownTop,
		exilePlayReads:     p.cfg.SeenReadsExilePlay,
		runawayFocus:       p.cfg.RunawayLeaderFocus,
		sweepOnlyKeyword:   p.cfg.SweepOnlyKeyword,
		sweepSparesKeyword: p.cfg.SweepSparesKeyword,
		sweepSparesCounter: p.cfg.SweepSparesCounter,
		partialSweepDeaths: p.cfg.CountPartialSweepDeaths,
		sweepDeathsInRange: p.cfg.SweepDeathsInRange,
		menaceTwo:          p.cfg.MenaceNeedsTwo,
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
		// #8233 (sacrifice_gain_blocks.go).
		sacGainBlocks: p.cfg.SacrificeGainBlocks,
		// #6638 (damage_bonus.go).
		damageAmps: p.cfg.DamageAmplifiers,
		// #10229 (trample_amps.go).
		trampleAmpAbsorb: p.cfg.TrampleAssignsBeforeAmps,
		counterAmps:      p.cfg.CounterDamageDoublers,
		// #7841 (life_amps.go).
		lifeAmps: p.cfg.OwnTurnLifeDoublers,
		// #10114 (crack_life_doublers.go).
		crackLifeX: p.cfg.CrackBackLifeDoublers,
		// #6770 (shield_save.go).
		// #6789 (answers.go): a declared exile is no destroy.
		exileRemovalKnown:  p.cfg.SurviveSavesByThreat,
		bounceRemovalKnown: p.cfg.BounceIgnoresIndestructible,
		itemRemovalKnown:   p.cfg.ThreatReadsItemRemoval,
		itemTextKnown:      p.cfg.IndestructibleReadsItemText,
		// data70 (stack_doom.go): an exile on the stack ignores indestructible.
		stackExileKnown: p.cfg.StackExileIgnoresIndestructible,
		// #8380 (combat_removal_pending.go).
		pendingCombatRemoval: p.cfg.PendingCombatRemoval,
		// #6850 (sacrifice_exiled.go).
		sacExiledTriggers: p.cfg.SacrificeExiledTriggers,
		// #6729 (trample.go).
		firstStrikeTeam:  p.cfg.FirstStrikeTeam,
		benefitsNoThreat: p.cfg.BenefitsNoThreat,
		triggerSweeps:    p.cfg.StackTriggerSweeps,
		goadEndsNoThreat: p.cfg.GoadEndsNoThreat,
		// #9789 (goad_ends.go).
		goadItemsNoThreat: p.cfg.GoadItemsNoThreat,
		// #7855 (doom_countered.go).
		doomSkipsCountered: p.cfg.DoomSkipsCounteredSpells,
		// #9589 (counter_wary_uncounterable.go).
		keySkipsUncounterable: p.cfg.CounterWarySkipsUncounterable,
		// #10030 (stack_row_loss.go).
		rowLossEach: p.cfg.StackRowsLoseEachOpponent,
		// #9176 (doom_ward.go).
		doomWaitsForWard:  p.cfg.DoomWaitsForWard,
		doomReadsCounters: p.cfg.DoomReadsTargetedCounters,
		// #10085 (salvage_pending.go).
		doomReadsOwnPasser: p.cfg.DoomReadsOwnPasser,
		// #6724 (own_attack_pumps.go).
		ownAttackPumps: p.cfg.OwnAttackPumps,
		// look25 (own_attack_doubling.go).
		ownAttackDoubling: p.cfg.OwnAttackDoubling,
		// #7058 (activated_pumps_kill.go).
		activatedPumpsInKill: p.cfg.ActivatedPumpsInKill,
		raceNeedsPower:       p.cfg.RaceNeedsPower,
		crackCmdr:            p.cfg.CrackBackCommanderDamage,
		crackDouble:          p.cfg.CrackBackDoubleStrike,
		cmdrAmps:             p.cfg.CommanderDamageAmps,
		crackAnswered:        p.cfg.CrackBackAnswered,
		crackSpare:           p.cfg.CrackBackSpare,
		readGoad:             p.cfg.CrackBackReadsGoad,
		readLeaving:          p.cfg.HomeSkipsLeaving,
		coordinate:           p.cfg.TeamCoordination,
		teamRace:             p.cfg.TeamRace,
		teamEachLoss:         p.cfg.TeamEachLoss,
		teamEachLossAtUs:     p.cfg.TeamEachLossAtUs,
		sharedNext:           p.cfg.SharedTurnNext,
		crackGrowth:          p.cfg.CrackBackTeamGrowth,
		crackOwnTurn:         p.cfg.CrackBackOwnTurn,
		crackCombat:          p.cfg.CrackBackCombatCounters,
		crackEquips:          p.cfg.CrackBackEquips,
		// #9101 (self_pumps.go).
		selfPumps: p.cfg.ActivatedSelfPumps,
		// #6724 (attack_pings.go).
		attackPings: p.cfg.AttackPings,
		// #6610 (attack_pings.go).
		selfAttackDamage: p.cfg.SelfAttackDamage,
		// #8234 (attack_defender_damage.go).
		defenderPerType: p.cfg.SelfAttackDefenderDamage,
		// #7638 (attack_counted_damage.go).
		attackCountedDamage: p.cfg.AttackCountedDamage,
		reflectedDamage:     p.cfg.ReflectedDamageKills,
		deathDrainSwing:     p.cfg.AttackDeathDrainKills,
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
		blockerBars:  p.cfg.ReadBlockerBars,
		attackerBars: p.cfg.ReadAttackerBars,
		// #7270 (opponent_cards.go).
		castsTheirCards:    p.cfg.CastSeesOpponentCards,
		wardReadsRow:       p.cfg.WardCostReadsRow,
		cfgWardEntersExile: p.cfg.WardPaysForEntersExile,
		// #10117 (flash_hold_player_targets.go).
		holdPlayerTargetTokens: p.cfg.HoldPlayerTargetTokens,
		wardReadsAttached:      p.cfg.WardReadsAttached,
		wardReadsLostGrant:     p.cfg.WardReadsLostGrant,
		// #7879 (split_half.go).
		splitHalfCasts:  p.cfg.SplitHalfCasts,
		faceCastPurpose: p.cfg.FaceCastReadsPurpose,
		// #9666 (held_price.go).
		heldPriceNow: p.cfg.HeldPriceNow,
		keepHeldAlt:  p.cfg.KeepHeldAltCost,
	}
	st.cleanupKept = p.keptAtCleanup(st)
	st.heldUp = p.heldThisTurnPrices(st)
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
	st.roomReadsSpentTurn = p.cfg.DrawRoomReadsSpentTurn
	st.animateMatesAsOwn = p.cfg.ManaValueAnimateTeamAsOwn
	if p.cfg.TeamAware {
		teams, shared := tableTeams(v, p.cfg.ArchenemyTeam)
		st.mates = matesIn(teams, st.me)
		st.tapsMates = p.cfg.TapsSpareTeammate
		if st.mates != nil {
			st.teams = teams
			st.sharedTeams = shared
			st.evals = withTeammates(st.evals, st.mates)
		}
		// #8523: shared life and shared turns are Two-Headed Giant's
		// (CR 805, 810), not every team's: an Emperor team has neither.
		// Every team table but Emperor's is Two-Headed Giant's.
		st.sharedTeams = st.sharedTeams && !emperorTable(v)
	}
	if p.cfg.EmperorAware {
		st.evals = withEmperors(st.evals, v)
	}
	if p.cfg.StarAware {
		// star.go (ADR 0252 §6): enemies first, allies of convenience.
		st.evals = withStarWeights(st.evals, v, st.me)
	}
	st.opps = st.w.rankOpponents(st.evals, st.me, st.order, st.mates)
	if len(st.opps) > 0 {
		st.leader = st.opps[0].ID
	}
	// #8521 (teams.go): under shared team turns (CR 805.4) the bot's
	// team's turn is its own, whichever teammate the wire names active.
	st.myTurn = st.isActive(st.me)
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
	st.stackEachExile = p.cfg.StackDoomReadsEachExile
	st.eachExileWaitsForWard = p.cfg.EachExileWaitsForWard
	st.stackActivatedRemoval = p.cfg.StackActivatedRemoval
	st.mateCombatRemoval = p.cfg.MateCombatRemoval
	st.readsPendingAnswers = p.cfg.ReadsPendingAnswers
	st.damageDoublers = p.cfg.CountsDamageDoublers
	if anyDoubler(v) {
		st.sweepDoublers = p.cfg.SweepReadsDamageDoublers
		st.pickDoublers = p.cfg.PickReadsDamageDoublers
	}
	st.stackSelfSacrifice = p.cfg.StackSelfSacrifice
	st.countsCreatures = p.cfg.SweepCountsCreatures
	// #8521: under shared team turns the next turn may be the team's.
	ns := nextTurnSeat(v)
	st.beforeMyUntap = st.step == "end" && ns >= 0 && (v.Seats[ns].ID == st.me || st.shareTeam(v.Seats[ns].ID, st.me))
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
	st.ownLib = p.ownLibraryFor(st)
	if p.ownNames != nil && p.ownDeckSeat == st.me {
		st.miracles, st.miracleBy = p.ownNames.miracles, p.ownNames.miracleBy
	}
	st.drawsPerTurn = p.nextTurnCards(st)
	p.noteEnterPayoffs(st)
	p.noteSecondCasts(st)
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
	d, plan, err := p.decideCapped(ctx, in)
	if err == nil {
		d.KeepPrices = p.planKeepPrices(in, d, plan)
		d.FloatFor = p.planFloatFor(in, d, plan) // own-pool, #10161
	}
	return d, err
}

// decide is Decide with the turn plan it chose, if any (ADR 0136 §7),
// which DecideTraced records. At a team table it first drops every attack
// at the bot's own team (teams.go, #8521): each path below, the owed
// attack of a CR 508.1d requirement included, then chooses among the
// rest, and the answer is mapped back onto in.Moves.
func (p *Policy) decide(ctx context.Context, in aiseat.Input) (aiseat.Decision, []aiseat.PlanMember, error) {
	if emperorTable(&in.View) {
		// emperor.go (#8523): deploy on purpose, or not at all.
		if p.cfg.EmperorAware {
			if i := deployMove(in, p.cfg.EmperorDeployByNeed, p.cfg.EmperorDeployLasting); i >= 0 {
				return aiseat.Decision{Index: i, Reason: "deploy: arm the general beside an opponent (CR 804.2, 809.3c)"}, nil, nil
			}
		}
		run, idx := withoutDeployMoves(in)
		d, plan, err := p.decideTeams(ctx, run)
		return remapDecision(d, plan, idx), plan, err
	}
	return p.decideTeams(ctx, in)
}

// remapDecision maps a decision made on a filtered move list back onto
// the original list's indices (idx nil: nothing was filtered).
func remapDecision(d aiseat.Decision, plan []aiseat.PlanMember, idx []int) aiseat.Decision {
	if idx == nil {
		return d
	}
	if d.Index >= 0 && d.Index < len(idx) {
		d.Index = idx[d.Index]
	}
	for i := range plan {
		if plan[i].Index >= 0 && plan[i].Index < len(idx) {
			plan[i].Index = idx[plan[i].Index]
		}
	}
	return d
}

// decideTeams is decide without the team's own attacks (teams.go).
func (p *Policy) decideTeams(ctx context.Context, in aiseat.Input) (aiseat.Decision, []aiseat.PlanMember, error) {
	if !p.cfg.TeamAware {
		return p.decideAll(ctx, in)
	}
	run, idx := withoutTeamAttackMoves(in, p.cfg.ArchenemyTeam)
	d, plan, err := p.decideAll(ctx, run)
	if idx != nil {
		if d.Index >= 0 && d.Index < len(idx) {
			d.Index = idx[d.Index]
		}
		for i := range plan {
			if plan[i].Index >= 0 && plan[i].Index < len(idx) {
				plan[i].Index = idx[plan[i].Index]
			}
		}
	}
	return d, plan, err
}

// decideAll is decide on the moves it keeps.
func (p *Policy) decideAll(ctx context.Context, in aiseat.Input) (aiseat.Decision, []aiseat.PlanMember, error) {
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
	p.noteTricks(st)
	p.noteRemovals(st)
	p.noteHits(st)
	p.noteQuiet(st)

	// Windows where the enumerator offers one family of moves and
	// nothing else. Each is answered on its own terms.
	switch {
	case allKind(in.Moves, legal.KindMulligan):
		return p.decideMulligan(st, in.Moves), nil, nil
	case allKind(in.Moves, legal.KindChoice):
		d := p.decideChoice(ctx, st, in.Moves)
		p.noteBeneficialPick(st, in.Moves, d)
		p.noteMayYes(st, in.Moves, d)
		p.noteTapNo(st, in.Moves, d)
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
		if !ok {
			// #8702: a creature only this turn (turn_creature_attack.go).
			d, ok = p.turnCreatureAttack(st, am)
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
			// #8654: nor one whose own attack trigger mills the library
			// under the floor for no kill (attack_self_mill.go).
			if d2, ok := p.attackSelfMillGate(st, am, d); ok {
				return back(d2), nil, nil
			}
			return back(d), nil, nil
		}
	}

	// #6610: pings that finish an opponent now (pinger.go).
	if d, ok := p.pingFinish(st, in.Moves); ok {
		return d, nil, nil
	}
	// #6610: an activation on offer whose declared loss kills, mana-cost
	// rows included (activation_kill.go).
	if d, ok := p.activationKill(st, in.Moves); ok {
		return d, nil, nil
	}

	// #6610: a kill this turn across several cards and the attack is
	// cast before anything the ordinary scoring prefers
	// (lethal_search.go).
	if d, ok := p.lethalLine(st, in.Moves); ok {
		p.noteLethalCast(st, in.Moves, d)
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
	if d2, ok := p.saveKeepingLife(st, in.Moves, d); ok {
		// #10022 (lethal_save_life.go): of the casts that survive a
		// lethal attack, the one that leaves the most life.
		d, plan = d2, nil
	}
	if d2, ok := p.signatureBeforeExit(st, in.Moves, d, plan); ok {
		// #8690 (oathbreaker_guard.go): the signature spell before its
		// Oathbreaker's last loyalty locks it.
		d, plan = d2, nil
	}
	if d2, ok := p.mainPhaseCast(st, in.Moves, d); ok {
		// #7616 (main_phase_casts.go): waiting gains nothing here.
		d, plan = d2, nil
	}
	if d2, ok := p.crackRelief(st, in.Moves, d); ok {
		// #10143 (crack_relief.go): the answer that leaves a lethal
		// crack-back short of the bot's life.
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
		if d3, ok := p.counterHoldRock(st, in.Moves, d); ok {
			// #8681 (counter_wary_rock.go): the turn's idle mana casts a
			// rock before the hold's pass.
			d = d3
		}
	}
	d, plan = p.atBestPick(st, in.Moves, d, plan)
	// chip_held_pick.go: nor below the pick the chip hold kept.
	d, plan = p.atChipHeldBest(st, in.Moves, d, plan)
	// #7828 (punisher_pick.go): nor at a draw punisher in the upkeep.
	d, plan = p.atPunisherBest(st, in.Moves, d, plan)
	if d2, ok := p.lethalSwingKeeps(st, in.Moves, d); ok {
		// #10059 (lethal_swing_hold.go): the attack coming kills the bot,
		// and the card at one of its creatures would not let it.
		d, plan = d2, nil
	}
	if d2, ok := p.rampFirst(st, in.Moves, d); ok {
		// The owner's decision of 2026-12-21 (ramp_first.go): a rock or
		// a ramp spell before a small creature on turns 2 and 3.
		d, plan = d2, nil
	} else if d2, ok := p.rockBeforeIdleEnters(st, in.Moves, d); ok {
		// #6655 (idle_enters.go): a rock before an enters effect that
		// does nothing yet.
		d, plan = d2, nil
	}
	if d2, ok := p.grantSwingPick(st, in.Moves, d); ok {
		// #10081 (grant_swing_pick.go): the attack coming kills the bot,
		// and the card at its keyword grant's source lets less through.
		d, plan = d2, nil
	}
	if d2, ok := p.equipBeforeEquipmentCast(st, in.Moves, d); ok {
		// #8189 (equip_before_equipment_cast.go): the Equipment in play
		// is equipped before another Equipment is cast.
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
	} else if d2, ok := p.swingBeforeSweep(st, in.Moves, d); ok {
		// #8117 (swing_before_sweep.go): the creatures the sweep removes
		// attack before it.
		d, plan = d2, nil
	} else if d2, ok := p.developAfterKill(st, in.Moves, d); ok {
		// #6724 (develop_after_kill.go): before a cast that adds nothing
		// to it, too.
		d, plan = d2, nil
	} else if d2, ok := p.holdTaxedKillMana(st, in.Moves, d); ok {
		// #7210 (taxed_kill_hold.go): and before a spend that leaves the
		// killing swing's attack tax unpaid.
		d, plan = d2, nil
	} else if d2, ok := p.holdPingKillMana(st, in.Moves, d); ok {
		// #6610 (push_pings.go): and before a spend that leaves the
		// pings beside the killing swing unpaid.
		d, plan = d2, nil
	} else if d2, ok := p.holdTaxedSwingMana(ctx, st, in.Moves, d, plan); ok {
		// #7210 (taxed_swing_hold.go): or, heads-up, one worth less than
		// the taxed attack it prevents.
		d, plan = d2, nil
	} else if d2, ok := p.graveyardDrainFirst(st, in.Moves, d, plan); ok {
		// #7631 (graveyard_drain_first.go): before a cast that takes a
		// creature card this turn's hit counts.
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
	} else if d2, ok := p.rockBeforeX(st, in.Moves, d); ok {
		// #9984 (rock_before_x.go): and a rock's net mana.
		d, plan = d2, nil
	} else if d2, ok := p.fetchBeforeCast(st, in.Moves, d); ok {
		// #6903 (fetch_first.go): the fetched land's mana is on offer.
		d, plan = d2, nil
	} else if d2, ok := p.landBeforeOneShotMana(st, in.Moves, d); ok {
		// #8642 (land_saves_one_shot.go): the land pays, not a Treasure.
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
	if d2, ok := p.landfallCombatHoldsLand(st, in.Moves, d); ok {
		// #8300 (landfall_combat.go): with Moraug out, the land drop
		// waits for the postcombat main, where its combat untaps all.
		d, plan = d2, nil
	}
	if d2, ok := p.clampKillBeforeCast(st, in.Moves, d, plan); ok {
		// judged84 (clamp_before_cast.go): the killing equip first, when
		// the cast is still paid for after it.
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
	if d2, ok := p.miracleBeforeHold(st, in.Moves, d); ok {
		// #7970 (miracle_window.go): the hold's pass would end the
		// miracle window.
		d, plan = d2, nil
	}
	if d2, ok := p.rollSpareManaDie(st, in.Moves, d); ok {
		// #8328 (planar_die_spare.go): a paid planar die with the mana
		// the turn's last main phase would lose.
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
	if d2, ok := p.keepSweepAfterSwing(st, in.Moves, d); ok {
		// #8117 (swing_before_sweep.go): the sweep put off is still cast.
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
	// heldRemAll is every such cast over the bar, with its price.
	var heldRemAll []int
	var heldRemAllVals []float64
	// heldDraw is the best draw instant held for the end step before the
	// bot's turn (eot_draws.go).
	heldDraw, heldDrawVal := -1, 0.0
	// heldFuel is the best cast held for a later turn's cast payoff
	// (cast_fuel_hold.go).
	heldFuel, heldFuelVal := -1, 0.0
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
		isSink := p.cfg.SinkManaLast && (p.manaSink(st, moves[i]) || p.oneShotCrack(st, moves[i])) &&
			// #9177 (life_save_rows.go): a life gain it dies without is not taken last.
			!p.lifeRowSave(st, moves[i])
		// #7848 (kill_sink.go): a sink priced at a kill is weighed
		// against the casts, not after them.
		killer := isSink && p.killSink(v)
		// #7269 (once_offered.go): a cast offered once has no later
		// window, so no hold below sets it aside.
		// #6767 (stack_graveyard_kill.go): nor has an answer to what kills
		// the bot as the stack resolves.
		// #8506 (cast_punisher_hold.go): nor at a cast payoff hurting the
		// bot in its controller's turn.
		// #10060 (stack_fight_reflect.go): nor at a fighter whose fight on
		// the stack reflects damage at the bot.
		once := p.castOfferedOnce(st, moves[i]) || p.answersGraveyardKill(st, moves[i]) || p.answersFiringPunisher(st, moves[i]) ||
			p.lifeRowSave(st, moves[i]) || // #9177
			p.answersReflectFight(st, moves[i])
		if !once && (p.holdsRemoval(st, moves[i]) || p.holdsThroughChip(st, moves[i], v) || p.weakPickWaits(st, moves[i], v)) {
			// #6596 (hold_removal.go): instant removal that clears no
			// blocker now waits for an opponent's turn. It is not this
			// window's best move either, so no plan is weighed against it.
			if v > threshold && (heldRem < 0 || v > heldRemVal) {
				heldRem, heldRemVal = i, v
			}
			if v > threshold {
				// #8622 (cleanup_held_mana.go): every held cast, not only
				// the best, since the cleanup may discard another one.
				heldRemAll, heldRemAllVals = append(heldRemAll, i), append(heldRemAllVals, v)
			}
			continue
		}
		if !once && (p.holdsDraw(st, moves[i]) || p.holdsSignatureSpell(st, moves[i])) {
			// #6593 (eot_draws.go): a draw instant waits for the end
			// step before the bot's turn, its mana kept open. #8522
			// (signature_spell_hold.go): so does an Oathbreaker's
			// face-only signature spell.
			if v > threshold && (heldDraw < 0 || v > heldDrawVal) {
				heldDraw, heldDrawVal = i, v
			}
			continue
		}
		if !once && p.holdsFuel(st, moves, moves[i], v) {
			// #9299 (cast_fuel_hold.go): so does a cast worth making only
			// for the copy a later turn's trigger makes as well.
			if v > threshold && (heldFuel < 0 || v > heldFuelVal) {
				heldFuel, heldFuelVal = i, v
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
			p.activationWaitsForOwnStack(st, moves[i]) || p.activationWaitsForOwnPermanent(st, moves[i]) ||
			p.tokenWaitsForSweep(st, moves[i]) || p.faceUpTapWaits(st, moves[i]) ||
			p.tapDrawWaits(st, moves, moves[i]) || p.evasionGrantWaits(st, moves[i], v) {
			// #7217 (activation_wait.go): a free instant-speed activation
			// that gives nothing usable this turn waits. #7624
			// (mana_source_wait.go): so does one that spends a mana source.
			// #7671 (activation_own_stack.go): and one the bot's own items
			// on the stack can only make better. #8350
			// (activation_own_permanent.go): and one whose mana a planned
			// cast after the bot's own permanent spell wants. #7644 (face_up_tapper.go):
			// a face-down attacker is turned up after blocks. #9182
			// (doomed_twice.go): and a token is made after a sweep on the
			// stack that would take it.
			// #9785 (tap_draw_wait.go): a creature's tap-draw waits for the
			// end step. #9784 (evasion_grant_wait.go): an evasion grant for
			// the beginning of combat.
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
		if (!isSink || killer || p.oneShotCounters(st, moves[i]) || p.classLevelOneShot(st, moves[i]) || p.hostExileOneShot(st, moves[i])) && (best < 0 || v > bestVal) {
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
		} else if p.cfg.LeftoverThreshold < threshold && v <= threshold && p.boastUseOrLose(st, moves[i]) {
			// data164 (boast_eot.go): the attack's boast is lost at
			// cleanup, or with its creature in this combat.
			bar = p.cfg.LeftoverThreshold
			reason += ", boast this turn or never"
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
		} else if p.cfg.PassThreshold < threshold && v <= threshold && p.evasionGrantNow(st, moves[i]) {
			// #9784 (evasion_grant_wait.go): the grant waited for this
			// window from the main phase.
			bar = p.cfg.PassThreshold
			reason += ", before attackers"
		} else if p.cfg.PassThreshold < threshold && v <= threshold && p.crackBeforeMyTurn(st, moves[i]) {
			// #7217 (activation_wait.go): a fetch that waited is cracked
			// before the bot's turn.
			bar = p.cfg.PassThreshold
			reason += ", fetch before my turn"
		} else if p.cfg.PassThreshold < threshold && v <= threshold && p.fetchBeforeOwnScry(st, moves[i]) {
			// trig134 (fetch_before_scry.go): the shuffle before the bot's
			// own scry, not after it.
			bar = p.cfg.PassThreshold
			reason += ", fetch before my scry"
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
		} else if p.cfg.PassThreshold < threshold && v <= threshold && p.wheelCastNow(st, moves[i]) {
			// #10303 (wheel_on_stack.go): a spell on the stack takes the
			// card from the hand anyway.
			bar = p.cfg.PassThreshold
			reason += ", the wheel takes it anyway"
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
		} else if p.cfg.PassThreshold < threshold && v <= threshold && p.fuelDue(st, moves, moves[i], v) {
			// #9299 (cast_fuel_hold.go): this turn's last window for its copy.
			bar = p.cfg.PassThreshold
			reason += ", this turn's cast trigger"
		} else if p.cfg.LeftoverThreshold < threshold && v <= threshold && p.spareGrantSave(st, moves[i]) {
			// #4312: a grant that keeps a permanent the stack would
			// remove, with mana the rest of the turn does not need.
			bar = p.cfg.LeftoverThreshold
			reason += ", spare mana for a save"
		}
		// #3615: monstrosity and adapt wait as sinks do, but are not
		// taken last (mana_sink.go, oneShotCounters).
		if isSink && !killer && !p.oneShotCounters(st, moves[i]) && !p.classLevelOneShot(st, moves[i]) && !p.hostExileOneShot(st, moves[i]) {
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
	if chosen && p.planSpendsNinjaHold(st, moves, pl, heldNinja, heldNinjaVal) {
		// #8272 (ninja_hold_casts.go): the plan's first cast spends the
		// mana of a cast held for this combat's ninjutsu, worth more.
		d, plan, chosen = aiseat.Decision{}, nil, false
	}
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
	if e, eVal, why, ok := p.takeKeepsExpiring(st, moves, vals, threshold, take, takeVal); ok {
		// judged81 (expiring_cast.go): the take's card waits a turn; the
		// expiring cast's would be lost.
		take, takeVal, takeReason = e, eVal, why
	}
	if h, ok := p.heldRemovalBeforeSacrifice(moves, take, takeVal, heldRemAll, heldRemAllVals); ok {
		// #9292 (held_removal_sacrifice.go): the take sacrifices to remove
		// what a held card worth more is kept for; the card goes now.
		take, takeVal, takeReason = h, vals[h], "cast held removal over a sacrifice for the same target"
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
	if p.takeStrandsDoomedHeld(st, moves, take, takeVal, heldRemAll, heldRemAllVals) {
		// #8622 (cleanup_held_mana.go): nor, in the second main phase, the
		// mana of a held card the cleanup discards.
		take = -1
	}
	if j, ok := p.cheaperCastKeepsFlash(st, moves, vals, take, takeVal, heldFlash, heldFlashVal); ok {
		// #10298 (flash_hold_take.go): on an opponent's turn, a cheaper
		// payment of the same cast keeps the held flash creature's mana,
		// or the take waits.
		take = j
		if j >= 0 {
			takeVal, takeReason = vals[j], "cast it for less, keeping mana for the held flash creature"
		}
	}
	if p.takeSpendsFlashHold(st, moves, take, takeVal, heldFlash, heldFlashVal) {
		// #8268 (flash_hold_take.go): or the held flash creature's.
		take = -1
	}
	if p.takeCastsHeldRemovalCard(moves, take, takeVal, heldRemAll, heldRemAllVals) {
		// #10111 (held_removal_same_card.go): nor is a held removal card
		// cast at another face for less.
		take = -1
	}
	if p.takeCastsHeldFlashCard(moves, take, takeVal, heldFlash, heldFlashVal) {
		// #9887 (flash_hold_same_card.go): nor is the held card cast at
		// a worse price.
		take = -1
	}
	if p.activationSpendsNinjaHold(st, moves, take, takeVal, heldNinja, heldNinjaVal) {
		// #8190 (ninja_hold.go): the activation spends the mana a cast
		// held for this combat's ninjutsu needs.
		take = -1
	}
	if p.takeStrandsShield(st, moves, take, takeVal) {
		// #8197 (attack_shield_hold.go): a fog the declared attack needs
		// keeps its mana for the blockers step.
		take = -1
	}
	if p.castSpendsNinjaHold(st, moves, take, takeVal, heldNinja, heldNinjaVal) {
		// #8272 (ninja_hold_casts.go): so does a cast, when the held cast
		// is worth more.
		take = -1
	}
	if p.takeSpendsWaiting(st, moves, take, takeVal, waitAct, waitActVal) {
		// #6770 (activation_answer.go): the take is worth less than the
		// activation whose mana it spends.
		take = -1
	}
	if p.takeTapsWaitingRow(st, moves, take, takeVal, []int{waited, heldAct}, []float64{waitedVal, heldActVal}) {
		// #8428 (tap_row_wait.go): the take taps the permanent whose
		// better {T} row waits for a later window.
		take = -1
	}
	if p.takeTakesHeldGraveyardTarget(st, moves, take, takeVal, []int{waited, heldAct, heldRem, sink}, []float64{waitedVal, heldActVal, heldRemVal, sinkVal}) {
		// #10145 (held_graveyard_target.go): nor takes the graveyard card
		// such a move, or the sink taken last, worth more targets.
		take = -1
	}
	if p.takeSpendsSinkForX(st, moves, take, takeVal, sink, sinkVal) {
		// data114 (sink_before_x.go): an X spell leaves nothing for a
		// sink worth more; the sink goes first.
		take = -1
	}
	if crack, crackVal := p.waitingCrack(st, moves, vals); p.takeSpendsCrack(st, moves, take, takeVal, crack, crackVal) {
		// judged81 (crack_mana.go): the activation spends the mana a Clue
		// waiting for the leftover window needs.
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
	if take < 0 && sink >= 0 && p.activationSpendsNinjaHold(st, moves, sink, sinkVal, heldNinja, heldNinjaVal) {
		// #8190 (ninja_hold.go): so does a sink.
		sink = -1
	}
	if take < 0 && sink >= 0 && p.sinkSpendsHeld(st, moves, sink, heldRem, heldDraw, heldFlash, heldFuel) {
		// #6770 (sink_hold.go): the sink's mana is a held card's.
		sink = -1
	}
	if take < 0 && sink >= 0 && p.takeStrandsShield(st, moves, sink, sinkVal) {
		// #8197 (attack_shield_hold.go): nor a sink.
		sink = -1
	}
	if take < 0 && sink >= 0 && p.sinkSpendsReserve(st, moves, sink, sinkVal) {
		// #7083 (held_spend.go): or a held shield's or counterspell's.
		sink = -1
	}
	if take < 0 && sink >= 0 && p.takeTapsWaitingRow(st, moves, sink, sinkVal, []int{waited, heldAct}, []float64{waitedVal, heldActVal}) {
		// #8428 (tap_row_wait.go): nor a sink.
		sink = -1
	}
	if take < 0 && sink >= 0 && p.takeTakesHeldGraveyardTarget(st, moves, sink, sinkVal, []int{waited, heldAct, heldRem}, []float64{waitedVal, heldActVal, heldRemVal}) {
		// #10145 (held_graveyard_target.go): nor a sink.
		sink = -1
	}
	if take < 0 && sink >= 0 {
		// #4559: the sink spends what nothing else wanted.
		take, takeVal, takeReason = sink, sinkVal, sinkReason+", mana sink last"
	}
	if j, ok := p.castBeforeStorm(st, moves, vals, take, threshold); ok {
		// #8330 (plan_storm.go): a storm spell waits for a cast it copies for.
		take, takeVal, takeReason = j, vals[j], "cast before the storm spell "+moves[take].Label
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
	if passIdx >= 0 && heldFuel >= 0 {
		return aiseat.Decision{Index: passIdx, Reason: fmt.Sprintf("hold for a later turn's cast trigger: %s (+%.2f)", moves[heldFuel].Label, heldFuelVal)}, nil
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
	// #9929: and the land counts between them.
	if p.cfg.KeepMidNeedsCast && manaLands > lo && lands-bottom < hi && next >= eff && !p.castableByFour(st.seat.Hand.Cards) {
		return aiseat.Decision{
			Index:  mull,
			Reason: fmt.Sprintf("mulligan: %d lands in %d and nothing castable at %d mana, free", lands, size, keepFloodTurn),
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
