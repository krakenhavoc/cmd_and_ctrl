package heuristic

// TimingConfig holds the switches and numbers for which window a play
// waits for, and what is held up. Config embeds it.
type TimingConfig struct {
	// HoldGraveyardExileRows (#8219, graveyard_exile_hold.go) prices an
	// activation that exiles a graveyard and gives up its source
	// (Tormod's Crypt, Relic of Progenitus's exile-all, Soul-Guide
	// Lantern, Sentinel Totem) by the graveyards it exiles, and below
	// passing while no opposing graveyard is worth it. Off, the Crypt's
	// target was priced as damage at a player and it was sacrificed the
	// turn it landed into four empty graveyards.
	HoldGraveyardExileRows bool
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
	// FaceUpWaitsForMain extends WaitForMain to the turn-face-up special
	// action (CR 702.37e, 708.6) when it costs only mana (face_up_timing.go,
	// #9111): Titania and Yedora turned up in the bot's own upkeep spent
	// the main phase's mana before the draw. Off in BaselineConfig and
	// `heuristic-without:FaceUpWaitsForMain`.
	FaceUpWaitsForMain bool
	// LeftoverFaceUp lets that turn-face-up clear LeftoverThreshold at the
	// end step before the bot's turn (ADR 0126 §5, face_up_timing.go,
	// #9111), as a cast or an activation costing only mana does: the
	// mana untaps before the bot needs it. Off in BaselineConfig and
	// `heuristic-without:LeftoverFaceUp`.
	LeftoverFaceUp bool
	// TapRowKeepsHeldTapRow (#8428, tap_row_wait.go) drops a take that is
	// a {T} row while a {T} row of the same permanent worth more waits for
	// a later window (the main phase, or a held activation's window), so
	// tapping for the cheaper row does not throw the better one away. Off
	// (the baseline and `heuristic-without:TapRowKeepsHeldTapRow`),
	// Endbringer pinged a player in its own upkeep (+3.90) while its
	// can't-block row at Drakuseth (+13.23) waited for the main phase.
	TapRowKeepsHeldTapRow bool
	// TakeKeepsHeldGraveyardTarget (#10145, held_graveyard_target.go)
	// drops a take or sink that targets a graveyard card a move set aside
	// for a later window, and worth more, also targets. Off (the baseline
	// and `heuristic-without:TakeKeepsHeldGraveyardTarget`), Cemetery
	// Reaper exiled the Ethereal Investigator (+6.25) that Lazav's copy
	// (+8.65) waited for.
	TakeKeepsHeldGraveyardTarget bool
	// WaitForMainFromHand extends WaitForMain to the plays from hand that
	// cost mana and that it did not see (waitmain_hand.go, #6700): a cast
	// another permanent lets the bot make at instant speed, and cycling
	// or channel. It also lets go of a miracle cast and an upkeep-only
	// activation, which the main phase would not offer. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:WaitForMainFromHand`.
	WaitForMainFromHand bool
	// WaitForMainFromGraveyard extends WaitForMain to an instant-speed
	// activation of a card in the bot's own graveyard that costs mana
	// (waitmain_graveyard.go): Skeleton Crew's {5}{B} return in the bot's
	// upkeep tapped the mana a Commit at a 16/16 needed, and the bot died
	// to that creature with Commit in hand. On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:WaitForMainFromGraveyard`.
	WaitForMainFromGraveyard bool
	// WaitPastTriggers holds WaitForMain's casts and activations in the
	// bot's own upkeep and draw step when the stack holds only triggered
	// abilities that target nothing, as with an empty stack (waitmain.go,
	// #6719). Off (BaselineConfig and the arena's
	// `heuristic-answerstriggers`) such a stack is a window to cast in, as
	// before.
	WaitPastTriggers bool
	// OnceOfferedCastsSkipHolds keeps every hold rule (held removal,
	// draws, flash, Ninjas, the main-phase and own-stack waits) off a cast
	// the window offers once: a resolution_cast prompt's cast (suspend,
	// discover, Finale of Promise) or an exile play that closes on pass
	// (once_offered.go, #7269: Suspended Sentence declined off suspend).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-holdsonceoffered`.
	OnceOfferedCastsSkipHolds bool
	// WheelFreesHandCard prices a cast from the bot's hand while a spell
	// that takes every hand will resolve (wheel_on_stack.go, #10303):
	// the card is not charged Weights.Hand, since it leaves the hand at
	// that resolution anyway, and the cast clears PassThreshold rather
	// than InstantThreshold, because waiting keeps no option open. Deadly
	// Dispute held through an opponent's Windfall and discarded. On in
	// DefaultConfig; off in BaselineConfig.
	WheelFreesHandCard bool
	// TurnGrantsSkipHolds keeps held removal, the held end-step draw and
	// the held flash card off a cast the bot may make only this turn
	// (its grant's `exile_play.until` is end of turn), on the bot's own
	// turn (turn_grant_hold.go, #8253: Mission Briefing's Ephara's
	// Dispersal held for an opponent's turn). Off (BaselineConfig and
	// `heuristic-without:TurnGrantsSkipHolds`) they hold it as before.
	TurnGrantsSkipHolds bool
	// TimingLockSkipsHolds keeps held removal and the held flash card off
	// an instant-speed cast, and HoldUpMana from keeping mana for one,
	// when an opponent's "each opponent can cast spells only any time
	// they could cast a sorcery" (Teferi, Time Raveler; the view's
	// `shuts_opponents_instants`) is on the stack or the battlefield
	// (timing_lock_hold.go, #10268). The window the hold waits for never
	// comes. Off (BaselineConfig and
	// `heuristic-without:TimingLockSkipsHolds`) they hold it as before.
	TimingLockSkipsHolds bool
	// UntapHexproofReleasesHold keeps held removal off a pick that is
	// tapped on the bot's own turn and has hexproof as long as it's
	// untapped, when its controller takes the next turn
	// (hold_untap_hexproof.go, #10007: Generous Gift held past the window
	// a tapped Dragonlord Ojutai could be targeted in). Off (BaselineConfig
	// and `heuristic-without:UntapHexproofReleasesHold`) it holds as before.
	UntapHexproofReleasesHold bool
	// LethalPickOverHexproof moves such a cast to the card's best held
	// pick after all when that pick is an opposing creature whose next
	// attack alone kills the bot and none of its creatures can block
	// (hexproof_pick_lethal.go, #10160: Assassin's Trophy at a tapped
	// Ojutai beside an 8/8 flying Wan Shi Tong at 8 life). Off
	// (BaselineConfig and `heuristic-without:LethalPickOverHexproof`) the
	// cast stays at the tapped pick as before.
	LethalPickOverHexproof bool
	// HoldThroughEquip keeps it held through an opponent's Equip at its
	// pick as well, unless the Equipment shields the pick or has a
	// triggered ability a death could set off (pick_by_outcome.go, #6719).
	// Off (the zero value) every Equip at the pick releases it.
	HoldThroughEquip bool
	// HoldUpMana keeps mana open in the bot's own main phase for an
	// instant in hand when what that instant is expected to be worth on
	// the opponents' turns beats what the mana would develop now
	// (holdup.go, #6596). On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-noholdup`.
	HoldUpMana bool
	// HoldKeepsHeldColours has holdUp's search pay the casts beside a
	// reserve as the engine's auto-tapper does when a held card is in
	// hand: among the sources its order ties on, the ones the held card
	// needs go last (hold_keep_colours.go, #10205: Boros Reckoner's
	// {R/W} paid with the Plains held for Swords to Plowshares). On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:HoldKeepsHeldColours`.
	HoldKeepsHeldColours bool
	// HoldDrawsForEndStep casts an instant that draws in the end step
	// before the bot's turn: its main phase holds one that is the
	// turn's only cast and taps it out, and the other instant-speed
	// windows hold it with nothing of an opponent's on the stack
	// (eot_draws.go, #6593). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-noeotdraws`.
	HoldDrawsForEndStep bool
	// HoldCastFuel holds an instant answer that is worth casting only for the
	// free copy of the bot's own "first instant or sorcery each turn"
	// payoff (Arcane Bombardment), whose trigger the end step before the
	// bot's turn sets off as well: Aetherize with nothing attacking
	// (cast_fuel_hold.go, #9299). It is cast now when the hand has an
	// instant for every opposing turn's trigger and this one besides, or
	// when the copy helps this turn and no big attack is coming. On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:HoldCastFuel`.
	HoldCastFuel bool
	// SignatureSpellWaits casts an Oathbreaker deck's instant signature
	// spell aimed only at players, short of lethal, in the end step
	// before the bot's turn rather than in its own turn: the spell comes
	// back to the command zone, so its mana is all it costs
	// (signature_spell_hold.go, #8522). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nosigwait`.
	SignatureSpellWaits bool
	// SignaturePumpAtItsAttack prices a cast from the command zone of an
	// Oathbreaker deck's team-pump signature spell (Overrun), declaring
	// nothing else priced, at the attack it adds without the mana-value
	// proxy, unless it is lethal: the spell spends no card, and each cast
	// adds {2} to the next (signature_spell_pump.go, #8615). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:SignaturePumpAtItsAttack`.
	SignaturePumpAtItsAttack bool
	// SignatureSpellBeforeItsOathbreaker casts a held signature spell now
	// when the stack is about to take the bot's Oathbreaker: the spell
	// can be cast only while its Oathbreaker is on the battlefield
	// (signature_spell_rescue.go, #8647). On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:SignatureSpellBeforeItsOathbreaker`.
	SignatureSpellBeforeItsOathbreaker bool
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
	// HoldSelectionForEndStep extends HoldDrawsForEndStep to an instant
	// that puts chosen cards into the bot's hand (a declared Tutors: Dig
	// Through Time, Mystical Teachings), delve paid or not (eot_draws.go,
	// #6593 round 13). On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-noselection`.
	HoldSelectionForEndStep bool
	// EndStepDrawKeepsAnswers keeps the main-phase hold of a lone draw
	// instant when casting it now would leave too little mana for another
	// instant-speed card in hand that the open mana pays: the land-drop
	// and spare-mana reasons to draw now then give way, and the draw waits
	// for the end step before the bot's turn (eot_draw_answers.go, #9911).
	// On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:EndStepDrawKeepsAnswers`.
	EndStepDrawKeepsAnswers bool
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
	// HoldFlashCreatures casts a creature with flash, or an instant that
	// makes creature tokens, in the end step before the bot's turn or as a
	// blocker when an opponent attacks it, not in its own main phase
	// (flash_hold.go, #6680). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-noflashhold`.
	HoldFlashCreatures bool
	// HoldXTokenInstants lets HoldFlashCreatures hold an instant that
	// makes X creature tokens (Secure the Wastes, Grand Crescendo) as it
	// holds one with a printed count: castPurpose leaves the count at
	// zero until the move's X is priced, so the hold never saw them
	// (flash_hold_x_tokens.go, #10115). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:HoldXTokenInstants`.
	HoldXTokenInstants bool
	// FlashHoldCastsTheRest casts the best other sorcery-speed cast on
	// offer, priced above PassThreshold, in place of the pass
	// HoldFlashCreatures makes of the bot's own main phase: the held card
	// keeps, the sorcery-speed casts don't (flash_hold_rest.go, #7733).
	// On in DefaultConfig; off in BaselineConfig.
	FlashHoldCastsTheRest bool
	// MiracleWindowCloses makes a miracle cast in the window that offers
	// it: a granted miracle (Aminatou, Veil Piercer) is let go by the
	// wait-for-the-main-phase gate like a printed one, and a hold's pass
	// makes the best miracle cast above PassThreshold first
	// (miracle_window.go, #7970). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:MiracleWindowCloses`.
	MiracleWindowCloses bool
	// FlashHoldRestKeepsMana skips, among FlashHoldCastsTheRest's casts,
	// one that leaves the held card unpayable when half the held card's
	// price is worth more (flash_hold_rest.go, #8200): Mirko from the command zone at 3
	// life left 3 of the 10 mana a held Ancient Stone Idol needed. On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:FlashHoldRestKeepsMana`.
	FlashHoldRestKeepsMana bool
	// FlashHoldReleasesCombatDiscount does not hold a flash card that is
	// offered below its printed mana cost by exactly the number of
	// attacking creatures and that the bot's mana pays only at that
	// discount: Ancient Stone Idol at {4} through another seat's
	// six-creature attack (flash_combat_discount.go, #8218). On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:FlashHoldReleasesCombatDiscount`.
	FlashHoldReleasesCombatDiscount bool
	// HoldModalInstants holds a modal instant whose chosen modes only hit
	// players (Kolaghan's Command's discard and 2 damage to a player) in
	// the bot's own main phase when it is the line's only cast, for the
	// opponents' turns (modal_hold.go, #7718). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:HoldModalInstants`.
	HoldModalInstants bool
	// SinkWaitsForStack holds an untargeted mana sink while anything is
	// on the stack and nothing there threatens the bot's permanents
	// (sink_stack.go, #6692). Off takes it whenever nothing else clears
	// the bar, as #4559 did. On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-sinkonstack`.
	SinkWaitsForStack bool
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
	// HoldUpWeighsEveryAnchor keeps weighing holdUp's other reserves when
	// the decision's line keeps one hold card's mana open, so a line that
	// keeps a cheap hold but strands a dearer one is priced against the
	// dearer one's hold set (holdup_kept_anchor.go, #10328). Off, the first
	// reserve the line keeps ends the weighing. On in DefaultConfig; off
	// in BaselineConfig and the arena's
	// `heuristic-without:HoldUpWeighsEveryAnchor`.
	HoldUpWeighsEveryAnchor bool
	// HoldUpChargesTappedSources charges an activation whose cost taps
	// a mana creature (station, crew, waterbend) for that creature's
	// mana, when holdUp and ActivationsKeepAnswer ask whether it leaves
	// a held counterspell or shield castable (holdup_tapped_sources.go,
	// #6770, judged-3017aefc-1425-s2). Off (the baseline), a cost with
	// no mana in it spends none.
	HoldUpChargesTappedSources bool
	// HoldUpKeepsTurn charges HoldUpMana's PassThreshold once a turn: a
	// card holdUp held in an earlier window of this turn stays held while
	// the hold is worth more than the development at all (holdup_turn.go,
	// #6770). Off (BaselineConfig and `heuristic-without:HoldUpKeepsTurn`)
	// each window charges it again, and a hold chosen precombat was undone
	// postcombat by a small drift in its price.
	HoldUpKeepsTurn bool
	// HoldCounterReadsGas scales a counterspell held up by HoldUpMana by
	// the bot's own library's nonland share against the base rate
	// (holdup_gas.go, #8517, ADR 0247 §2). It needs DrawsReadOwnLibrary.
	// Off in DefaultConfig and BaselineConfig: measured both ways, it
	// changed no game (docs/bot-measurements/8517-counter-held-for-gas.md).
	// `heuristic-with:HoldCounterReadsGas` plays it.
	HoldCounterReadsGas bool
	// InstantKeepsHeldMana makes an instant-speed cast or activation,
	// and an opponent's mana tax on its own turn, wait or decline when it
	// would leave held instant removal uncastable that is worth more
	// (held_spend.go, #7084). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-instantspendsheld`.
	InstantKeepsHeldMana bool
	// HeldRemovalBeforeSacrifice casts a held instant removal now when the
	// window's take sacrifices permanents to remove the same target and the
	// held card is worth more (held_removal_sacrifice.go, #9292). Off
	// (BaselineConfig and `heuristic-without:HeldRemovalBeforeSacrifice`),
	// Teysa, Orzhov Scion gave its whole board, commander included, to exile
	// the Avenger of Zendikar a held Generous Gift was waiting for.
	HeldRemovalBeforeSacrifice bool
	// TakeKeepsFlashMana extends InstantKeepsHeldMana, in the bot's own
	// turn, to the flash creature the window holds for the end step before
	// the bot's next turn (flash_hold.go): a take that would leave it
	// uncastable waits unless
	// it is worth more than holdRemovalShare of the held card
	// (flash_hold_take.go, #8268). Off,
	// `heuristic-without:TakeKeepsFlashMana`, a held flash card was left
	// out as "the next window still makes it", so Cemetery Reaper's
	// activation in the bot's own combat left a held Ancient Stone Idol
	// uncastable for five rounds.
	TakeKeepsFlashMana bool
	// TakeCheaperKeepsFlash extends TakeKeepsFlashMana to an opponent's
	// turn when the take is a cast with a cheaper payment on offer: the
	// same card at the same targets for less mana (a pitch), which keeps
	// the held flash creature castable. That cast is taken instead, or
	// the take waits (flash_hold_take.go, #10298: Force of Negation
	// hard-cast while its pitch was free, stranding Hullbreaker Horror).
	// On in DefaultConfig; off in BaselineConfig.
	TakeCheaperKeepsFlash bool
	// FlashHoldKeepsOtherCasts makes a cast of the flash card the window
	// holds, at another price worth less than the held cast (an emerge
	// cost that sacrifices a creature), wait with it
	// (flash_hold_same_card.go, #9887). Off,
	// `heuristic-without:FlashHoldKeepsOtherCasts`, the bot held
	// Hullbreaker Horror in its main phase and emerged it off its
	// commander at its own beginning of combat. On in DefaultConfig; off in
	// BaselineConfig.
	FlashHoldKeepsOtherCasts bool
	// HeldRemovalKeepsOtherCasts makes a cast of a card the window holds
	// as instant removal (hold_removal.go), at another face or price worth
	// less than the held cast, wait with it (held_removal_same_card.go,
	// #10111). Off, `heuristic-without:HeldRemovalKeepsOtherCasts`, the bot
	// held Swift End for Atraxa and cast Murderous Rider as a creature in
	// the same main phase, losing the adventure. On in DefaultConfig; off
	// in BaselineConfig.
	HeldRemovalKeepsOtherCasts bool
	// InstantKeepsHeldX makes an instant-speed cast, activation or mana
	// sink wait when it would shrink the X of a draw held for the end step
	// before the bot's turn (Pull from Tomorrow) by more than it is worth
	// (held_xdraw.go, #6770). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-instantshrinksx`.
	InstantKeepsHeldX bool
	// HoldUpChargesSpecials charges a CR 116.2 special action (foretell, turn
	// face up) its mana in holdUp's line and against held removal. Off, a
	// special action taps out under a held answer (hold_specials.go, #7115).
	// On in DefaultConfig; off in BaselineConfig and the arena's `heuristic-
	// freespecials`.
	HoldUpChargesSpecials bool
	// FetchForEndStepDraw prices a fetch cracked in the end step before the
	// bot's turn at the held draw its untapped land pays for
	// (fetch_for_draw.go, #7150: Flooded Strand for Fact or Fiction). On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:FetchForEndStepDraw`.
	FetchForEndStepDraw bool
	// FetchBeforeOwnScry cracks a fetch land in response to the bot's own
	// scry or surveil on the stack, so the search's shuffle comes before
	// the look (fetch_before_scry.go, trig134). On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:FetchBeforeOwnScry`.
	FetchBeforeOwnScry bool
	// CastWaitsForOwnStack holds a cast while the stack holds only the
	// bot's own items (cast_own_stack.go, #6696): priority comes back
	// once they resolve, with what they add. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-castonownstack`.
	CastWaitsForOwnStack bool
	// CastWaitsForOwnManaSpell widens CastWaitsForOwnStack to the bot's
	// own permanent spell with a mana ability, a rock or a dork cast
	// first (#8035, own_mana_spell.go). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:CastWaitsForOwnManaSpell`.
	CastWaitsForOwnManaSpell bool
	// CastWaitsForOwnRamp widens it again to the bot's own item that makes
	// Treasures (Rain of Riches and its entry trigger) or untapped lands
	// (Harrow) as it resolves (#8397, own_ramp.go). On in DefaultConfig;
	// off in BaselineConfig and the arena's
	// `heuristic-without:CastWaitsForOwnRamp`.
	CastWaitsForOwnRamp bool
	// CastWaitsBesideOwnSpell widens it to any of the bot's own spells on
	// the stack while a live opponent has a card in hand and an untapped
	// mana source, so the mana stays for a pay-unless counter's tax
	// (#10162, own_spell_tax.go): Beast Within not cast on top of the
	// bot's own Assassin's Trophy into Flusterstorm. On in DefaultConfig;
	// off in BaselineConfig and the arena's
	// `heuristic-without:CastWaitsBesideOwnSpell`.
	CastWaitsBesideOwnSpell bool
	// CastWaitsForOwnPlan widens it to a cast that would leave the turn
	// plan's next member unpayable while the plan's own spell is on the
	// stack, unless the cast is priced above that member (#10269,
	// own_plan_stack.go): Suffer the Past X=2 (+1.50) on the bot's own
	// Night's Whisper took the only black source Disa the Restless (+9.01)
	// needed. On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:CastWaitsForOwnPlan`.
	CastWaitsForOwnPlan bool
	// CastWaitsForOwnPayoffSpell widens it to the bot's own permanent
	// spell that pays on the cast (Electrostatic Field under Lightning
	// Bolt) or a creature spell the cast's team pump reaches (Craterhoof
	// under Return of the Wildspeaker) (#9284, own_payoff_spell.go). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:CastWaitsForOwnPayoffSpell`.
	CastWaitsForOwnPayoffSpell bool
	// LoyaltyInEndStep lets a plus loyalty ability that costs nothing else
	// clear LeftoverThreshold in an end step with an empty stack, where
	// the turn's activation is otherwise lost (loyalty_eot.go, #6681).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noloyaltyeot`.
	LoyaltyInEndStep bool
	// LoyaltyOnOpponentsTurn widens LoyaltyInEndStep to every window of
	// an opponent's turn with an empty stack, the first of them its
	// upkeep (loyalty_eot.go, #8614): a walker that may activate on any
	// player's turn and is killed before the end step loses the turn's
	// activation, and the +1 it skipped would have stood in the combat.
	// Needs LoyaltyInEndStep. On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-without:LoyaltyOnOpponentsTurn`.
	LoyaltyOnOpponentsTurn bool
	// HoldFlashSacrifice holds an instant-speed cast of a card that
	// prints the "flash, but sacrificed at cleanup" rider (Necromancy,
	// Lightning Reflexes; #3712, flash_sacrifice.go) for the bot's own
	// main phase unless it earns its keep before cleanup. Off (the
	// baseline) prices it like any other cast.
	HoldFlashSacrifice bool
	// HoldPlayerTargetTokens lets HoldFlashCreatures hold a token instant
	// whose only targets are players and whose tokens are counted from
	// them (Call the Coppercoats' 1/1 for each creature its target
	// opponents control, TokensCounted target_opponents_creatures): a
	// player stays a legal target until the end step, so the hold that
	// skips a targeted cast need not skip it (flash_hold_player_targets.go,
	// #10117). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:HoldPlayerTargetTokens`.
	HoldPlayerTargetTokens bool
	// RollDieBeforeHold rolls the free ({0}) planar die before a hold
	// turns the bot's own main phase into a pass (planar_die_hold.go,
	// #8102): the roll spends none of the held mana, and the turn's free
	// roll is not thrown away. On in DefaultConfig; off in BaselineConfig.
	RollDieBeforeHold bool
	// RollSpareManaDie pays for a planar die roll in the bot's own last
	// main phase with the lands its turn would otherwise leave untapped
	// (planar_die_spare.go, #8328): a pass without a hold, no instant or
	// flash card in hand, N untapped mana lands for the {N} roll, and no
	// face-up plane declaring a sweep row. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:RollSpareManaDie`.
	RollSpareManaDie bool
	// PriceChaosRows prices a planar die roll by the face-up planes'
	// chaos rows (chaos_price.go, #8337): a declared sweep through
	// sweepCostBy, a "discard your hand" by the bot's hand, at the chaos
	// face's 1-in-6 odds. The free roll is skipped when the chaos costs
	// more than the flat price, RollSpareManaDie's paid roll reads the
	// same price in place of its two gates, and PriceDiceIgnore keeps a
	// chaos only when it is worth keeping. Off in BaselineConfig and
	// `heuristic-without:PriceChaosRows`.
	PriceChaosRows bool
	// PriceChaosEdicts adds, under PriceChaosRows, a chaos row that is an
	// edict on every player (The Pit's "each player sacrifices a
	// nonartifact creature", #8337): each live opponent gives up its
	// cheapest creature that qualifies and the bot its own
	// (chaos_edict.go). Off in BaselineConfig and
	// `heuristic-without:PriceChaosEdicts`, such a row is worth 0, unread.
	PriceChaosEdicts bool
	// ActivationsWaitOffTurn holds, in the bot's own main phase, an
	// instant-speed activation that costs no mana and gives nothing usable
	// this turn: a card-flow row (scry, surveil, draw) with no mana or land
	// to use the card on, or whose sacrifice is an untapped creature, and
	// a fetch whose land's mana unlocks no card and feeds no landfall
	// payoff. A waiting fetch is cracked in the end step before the bot's
	// turn (activation_wait.go, #7217). Off (the baseline and the arena's
	// `heuristic-activatenow`) they are taken when they clear the bar.
	ActivationsWaitOffTurn bool
	// TapDrawCreaturesWait extends ActivationsWaitOffTurn to a {T}
	// card-flow row on the bot's own untapped creature (Loran of the
	// Third Path's "{T}: You and target opponent each draw a card"): in
	// the bot's own main phase it waits for the end step before the
	// bot's turn unless the card drawn can be used this turn
	// (tap_draw_wait.go, #9785). Off in BaselineConfig and
	// `heuristic-without:TapDrawCreaturesWait`.
	TapDrawCreaturesWait bool
	// EvasionGrantsWaitForCombat holds, in the bot's own precombat main,
	// an instant-speed activation that only makes its own creature
	// unblockable (or gives it an evasion keyword) until end of turn, for
	// the beginning of combat, after the main phase's plays; a grant
	// priced at a kill is taken now (evasion_grant_wait.go, #9784). Off
	// in BaselineConfig and `heuristic-without:EvasionGrantsWaitForCombat`.
	EvasionGrantsWaitForCombat bool
	// LeftoverKeepsTreasures keeps a move out of the leftover window when
	// its mana is more than the bot's untapped repeatable sources make,
	// so paying it cracks a Treasure, a Gold or a Lotus Petal that would
	// keep to the next turn (leftover_treasure.go, #3615 judged24): three
	// Treasures went to Tocasia's Dig Site's surveil 1 in the end step
	// before the bot's turn. Off (the baseline and the arena's
	// `heuristic-leftovertreasures`) such a move is leftover too.
	LeftoverKeepsTreasures bool
	// CombatGrantWindows prices a change until end of turn on the bot's
	// own creature in combat below passing when all it grants is past its
	// window: haste or vigilance on a creature already attacking, reach in
	// combat, evasion on a blocker or once blockers are declared
	// (combat_grant_window.go, #7761). Off (the baseline and
	// `heuristic-without:CombatGrantWindows`) it is worth CombatGrant:
	// Otepec Huntmaster tapped to give an attacker haste.
	CombatGrantWindows bool
	// LockedAttackGrants prices a change until end of turn on the bot's
	// own creature that is not attacking at nothing in its own declare
	// attackers step once another creature is attacking: the next action
	// locks the declaration in, so the creature can't attack this combat
	// (haste_window.go, #3615 data129). Off (the baseline and
	// `heuristic-without:LockedAttackGrants`) it is priced as an attack
	// still to make: Thassa made three non-attackers unblockable.
	LockedAttackGrants bool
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
	// PriceEndStepTokens prices a triggered row that fires at the
	// beginning of its controller's end step and declares creature tokens
	// (no targets) over PriceEngineYield's window, as a `your_upkeep` row
	// is, each token at its declared body (end_step_tokens.go, #8070).
	// Off, the arena's `heuristic-without:PriceEndStepTokens`, such a row
	// yielded nothing and Demonic Covenant's 5/5 flier each turn was a
	// bare +3.00 permanent, never cast in 22 offers. On in DefaultConfig;
	// off in BaselineConfig.
	PriceEndStepTokens bool
	// PriceEndStepDiscover prices a triggered row that fires at the
	// beginning of its controller's end step and declares a discover (no
	// targets) over PriceEngineYield's window, one discover a turn at
	// riders.go's price (end_step_discover.go, #8388). Off, the arena's
	// `heuristic-without:PriceEndStepDiscover`, such a row yielded nothing
	// and Chimil, the Inner Sun was a bare +2.90 permanent, never cast in
	// 13 offers. On in DefaultConfig; off in BaselineConfig.
	PriceEndStepDiscover bool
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
	// The four switches of #7616 (main_phase_casts.go), each a cast the
	// bot's holds put off for nothing. On in DefaultConfig; off in
	// BaselineConfig.
	//
	// HoldOnLastingMana holds a card only on mana that outlasts the step:
	// the mana pool pays for nothing on an opponent's turn, and a hold's
	// pass that would empty it plays the land drop first.
	HoldOnLastingMana bool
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
	// HoldInstantPumpsCountPayment counts the kill HoldInstantPumps casts
	// a pump for before attackers with the mana creatures its payment taps
	// tapped (instant_pump_timing.go, bot221): a Giant Growth paid by
	// Llanowar Elves takes the Elves out of the swing. On in DefaultConfig;
	// off in BaselineConfig and
	// `heuristic-without:HoldInstantPumpsCountPayment`.
	HoldInstantPumpsCountPayment bool
	// HoldTramplePumps lets HoldInstantPumps hold an instant pump that
	// grants trample, which changes no block (CR 702.19b), and prices it
	// after blocks by what it changes in them (trample_pump_hold.go,
	// #8201). On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:HoldTramplePumps`.
	HoldTramplePumps bool
	// SinkWaitsOnOwnStack extends SinkWaitsForStack to a targeted mana
	// sink while every item on the stack is the bot's own: nothing there
	// for it to answer, and priority comes back with the same sink once
	// the items resolve (sink_own_stack.go, #7584, judged50: Ishkanah's
	// {6}{B} for 1 life with the bot's own Temple scry on the stack, its
	// sorceries not on offer). Off (the baseline and
	// `heuristic-without:SinkWaitsOnOwnStack`) a targeted sink never waits.
	SinkWaitsOnOwnStack bool
	// ActivationWaitsForOwnStack holds, on the bot's own turn with only
	// its own items on the stack, an activation costing mana that targets
	// cards in its own graveyard, or makes creature tokens while an
	// item adds mana or cards (activation_own_stack.go, #7671).
	ActivationWaitsForOwnStack bool
	// TokenWaitsForSweep holds an activation that only makes creature
	// tokens while a sweep on the stack will take them (doomed_twice.go,
	// #9182). Off (the baseline and `heuristic-without:TokenWaitsForSweep`),
	// the bot paid for a 1/1 under its own Fumigate.
	TokenWaitsForSweep bool
	// ActivationWaitsForOwnPermanent holds, on the bot's own turn with only
	// its own items on the stack and one of them a permanent spell, an
	// activation costing mana: the spell's casts after it are sorcery-speed
	// and not on offer until it resolves (activation_own_permanent.go,
	// #8350). Off in BaselineConfig and
	// `heuristic-without:ActivationWaitsForOwnPermanent`.
	ActivationWaitsForOwnPermanent bool
}

// timingDefaults sets the shipped values.
func timingDefaults(c *TimingConfig) {
	// #8219: Tormod's Crypt kept until a graveyard is worth it.
	c.HoldGraveyardExileRows = true
	c.LeftoverWindows = true
	c.LeftoverThreshold = 0.00
	c.TapByTiming = true
	c.WaitForMain = true
	c.HoldFlashSacrifice = true
	// #10117: and a token instant aimed only at players waits too.
	c.HoldPlayerTargetTokens = true
	// #8102: and the free planar die is rolled before a hold.
	c.RollDieBeforeHold = true
	// #8328: and a paid roll with the mana the turn would lose.
	c.RollSpareManaDie = true
	c.PriceChaosRows = true
	// #8337: and a chaos edict on every player (The Pit).
	c.PriceChaosEdicts = true
	// #7217: free activations wait for a later window.
	c.ActivationsWaitOffTurn = true
	// #9785, #9784: a creature's tap-draw waits for the end step, an
	// evasion grant for the beginning of combat.
	c.TapDrawCreaturesWait = true
	c.EvasionGrantsWaitForCombat = true
	c.LeftoverKeepsTreasures = true
	c.LeftoverTreasureBuysMana = true
	// #7443: not by sacrificing an Eldrazi Scion.
	c.LeftoverRampSparesCreatures = true
	c.CombatGrantWindows = true
	// data129: and no grant for an attack the declaration has closed.
	c.LockedAttackGrants = true
	// #8070: an end-step token maker's yield.
	c.PriceEndStepTokens = true
	// #8388: and an end-step discover's.
	c.PriceEndStepDiscover = true
	// #7269: a cast offered once is never held.
	c.OnceOfferedCastsSkipHolds = true
	// #10303: and a card a wheel takes anyway costs no card and clears
	// the pass bar.
	c.WheelFreesHandCard = true
	// #8253: nor one whose grant ends this turn, on the bot's own turn.
	c.TurnGrantsSkipHolds = true
	// #10268: nor one an opponent's Teferi, Time Raveler shuts out.
	c.TimingLockSkipsHolds = true
	// #10007: nor one whose pick's hexproof returns at its untap.
	c.UntapHexproofReleasesHold = true
	// #10160: unless the card's held pick kills the bot alone.
	c.LethalPickOverHexproof = true
	// #6719: nor does an Equip that does not shield it.
	c.HoldThroughEquip = true
	c.HoldUpMana = true
	// #10205: the auto-tapper keeps a held card's colours.
	c.HoldKeepsHeldColours = true
	// #6593: a draw instant is cast in the end step before the bot's
	// turn.
	c.HoldDrawsForEndStep = true
	// #9911: and its land-drop and spare-mana reasons don't strand an
	// answer in hand.
	c.EndStepDrawKeepsAnswers = true
	// #9299: a cast made only for Arcane Bombardment's copy waits for it.
	c.HoldCastFuel = true
	// #8522: an Oathbreaker's face-only signature spell waits for the
	// end step before the bot's turn too.
	c.SignatureSpellWaits = true
	// #8615: and its team-pump signature spell is cast for its attack.
	c.SignaturePumpAtItsAttack = true
	c.SignatureSpellBeforeItsOathbreaker = true
	// #6770: the held draw's X leaves room for development.
	c.EndStepDrawLadder = true
	// #6593: the end step's cast of a held draw is worth more than
	// the main phase's.
	c.EndStepDrawEdge = 1.0
	c.EndStepDrawRoom = true
	// #6593 round 13: card selection waits for the end step too, and
	// Fact or Fiction's kept pile is half of what it reveals.
	c.HoldSelectionForEndStep = true
	// #6680: a flash creature waits for the opponents' turns.
	c.HoldFlashCreatures = true
	// #10115: X token instants too.
	c.HoldXTokenInstants = true
	// #7733: and its pass keeps the sorcery-speed casts.
	c.FlashHoldCastsTheRest = true
	// #7970: a miracle cast's window closes when the bot passes.
	c.MiracleWindowCloses = true
	// #8200: but not with the held card's mana.
	c.FlashHoldRestKeepsMana = true
	// #8218: and not past a discount only this combat gives.
	c.FlashHoldReleasesCombatDiscount = true
	// #7718: and a modal instant fired at players.
	c.HoldModalInstants = true
	// #6692: a mana sink waits for the stack to resolve.
	c.SinkWaitsForStack = true
	// #6770: a sink does not spend a held answer's mana.
	c.SinkKeepsHeldMana = true
	// #7083: holdUp charges a row's cost; the sink keeps a shield's.
	c.HoldUpChargesRows = true
	c.HoldUpChargesTappedSources = true
	// #10328: and a line that keeps one hold is weighed against the rest.
	c.HoldUpWeighsEveryAnchor = true
	// #6770: and a hold chosen earlier this turn pays its margin once.
	c.HoldUpKeepsTurn = true
	// #8517: off; in neither direction did it change a game.
	c.HoldCounterReadsGas = false
	// #7084: an instant-speed spend keeps a held card's mana.
	c.InstantKeepsHeldMana = true
	// #9292: a sacrifice does not remove what a held card would.
	c.HeldRemovalBeforeSacrifice = true
	// #8268: and the mana of a held flash creature.
	c.TakeKeepsFlashMana = true
	// #10298: on an opponent's turn, a cheaper payment that keeps it.
	c.TakeCheaperKeepsFlash = true
	// #9887: and a cheaper cast of the held flash card waits with it.
	c.FlashHoldKeepsOtherCasts = true
	// #10111: and a cheaper cast of a held removal card waits with it.
	c.HeldRemovalKeepsOtherCasts = true
	// #6770: an instant-speed spend keeps a held X draw's X.
	c.InstantKeepsHeldX = true
	// #7115: a special action does not spend a held answer's mana.
	c.HoldUpChargesSpecials = true
	c.FetchForEndStepDraw = true
	// trig134: a fetch resolves before the bot's own scry.
	c.FetchBeforeOwnScry = true
	// #6696: a cast waits for the bot's own stack items.
	c.CastWaitsForOwnStack = true
	// #8035: and for its own mana rock or dork spell.
	c.CastWaitsForOwnManaSpell = true
	// #8397: and for its own Treasure or untapped-land item.
	c.CastWaitsForOwnRamp = true
	// #10162: and beside its own spell while an opponent could tax it.
	c.CastWaitsBesideOwnSpell = true
	// #10269: and while it would strand the plan's next member.
	c.CastWaitsForOwnPlan = true
	// #9284: and for its own payoff permanent spell.
	c.CastWaitsForOwnPayoffSpell = true
	// #6700: an activation that costs mana waits for the main phase.
	c.ActivationsWaitForMain = true
	// #9111: and so does a turn-face-up paid in mana, which takes the
	// leftover mana at the end step before the bot's turn.
	c.FaceUpWaitsForMain = true
	c.LeftoverFaceUp = true
	c.TapRowKeepsHeldTapRow = true
	// #10145: nor takes a held move's graveyard target.
	c.TakeKeepsHeldGraveyardTarget = true
	// #6700: so do cycling and a cast another permanent gives flash.
	c.WaitForMainFromHand = true
	// data98: and a graveyard card's instant-speed activation.
	c.WaitForMainFromGraveyard = true
	// #6719: untargeted triggers on the stack leave nothing to answer.
	c.WaitPastTriggers = true
	// #6681: a plus loyalty ability is used in the end step.
	c.LoyaltyInEndStep = true
	// #8614: and in any empty-stack window of an opponent's turn.
	c.LoyaltyOnOpponentsTurn = true
	// #7061: a rock beside a held instant, its colours kept.
	c.HoldKeepsColours = true
	// #7061: and a rock whose mana keeps the hold payable is cast.
	c.RockBeforeAnyHold = true
	// #8009: a rock the bot needs, too.
	c.RampRockBeforeHold = true
	// #7616: casts the holds above put off for nothing.
	c.HoldOnLastingMana = true
	// #6598: a team pump waits for the blocks.
	c.HoldTeamPumps = true
	// #7698: an instant pump of one creature waits for them too.
	c.HoldInstantPumps = true
	// bot221: and the kill it is cast for counts its payer tapped.
	c.HoldInstantPumpsCountPayment = true
	// #8201: and so does one that grants trample.
	c.HoldTramplePumps = true
	// #7584: a targeted mana sink waits for the bot's own stack too.
	c.SinkWaitsOnOwnStack = true
	// #7671: weak activations made too early or at too high a price.
	c.ActivationWaitsForOwnStack = true
	c.TokenWaitsForSweep = true // #9182
	// #8350: and one that spends a planned cast's mana under its own spell.
	c.ActivationWaitsForOwnPermanent = true
}

// timingBaseline turns off what BaselineConfig leaves out.
func timingBaseline(c *TimingConfig) {
	c.HoldGraveyardExileRows = false
	// §5, the two windows (PR 5).
	c.LeftoverWindows = false
	c.LeftoverThreshold = 0
	c.TapByTiming = false
	// ADR 0126's amendment of 2026-10-12 (#2457): wait for the main phase.
	c.WaitForMain = false
	// #3712: a flash-with-cleanup-sacrifice card held for the main phase.
	c.HoldFlashSacrifice = false
	c.HoldPlayerTargetTokens = false
	c.HoldTeamPumps = false
	c.HoldInstantPumps = false
	c.HoldInstantPumpsCountPayment = false
	c.HoldTramplePumps = false
	c.RollDieBeforeHold = false
	c.RollSpareManaDie = false
	c.PriceChaosRows = false
	c.PriceChaosEdicts = false
	c.ActivationsWaitOffTurn = false
	c.TapDrawCreaturesWait = false
	c.EvasionGrantsWaitForCombat = false
	c.LeftoverKeepsTreasures = false
	c.LeftoverTreasureBuysMana = false
	c.LeftoverRampSparesCreatures = false
	c.CombatGrantWindows = false
	c.LockedAttackGrants = false
	c.PriceEndStepTokens = false
	c.PriceEndStepDiscover = false
	c.OnceOfferedCastsSkipHolds = false
	c.WheelFreesHandCard = false
	c.TurnGrantsSkipHolds = false
	c.TimingLockSkipsHolds = false
	c.UntapHexproofReleasesHold = false
	c.LethalPickOverHexproof = false
	c.HoldThroughEquip = false
	c.HoldUpMana = false
	c.HoldKeepsHeldColours = false
	c.HoldDrawsForEndStep = false
	c.HoldCastFuel = false
	c.SignatureSpellWaits = false
	c.SignaturePumpAtItsAttack = false
	c.SignatureSpellBeforeItsOathbreaker = false
	c.EndStepDrawLadder = false
	c.EndStepDrawRoom = false
	c.HoldSelectionForEndStep = false
	c.EndStepDrawKeepsAnswers = false
	c.EndStepDrawEdge = 0
	c.HoldFlashCreatures = false
	c.HoldXTokenInstants = false
	c.FlashHoldCastsTheRest = false
	c.MiracleWindowCloses = false
	c.FlashHoldRestKeepsMana = false
	c.FlashHoldReleasesCombatDiscount = false
	c.HoldModalInstants = false
	c.SinkWaitsForStack = false
	c.SinkKeepsHeldMana = false
	c.HoldUpChargesRows = false
	c.HoldUpChargesTappedSources = false
	c.HoldUpWeighsEveryAnchor = false
	c.HoldUpKeepsTurn = false
	c.HoldCounterReadsGas = false
	c.InstantKeepsHeldMana = false
	c.HeldRemovalBeforeSacrifice = false
	c.TakeKeepsFlashMana = false
	c.TakeCheaperKeepsFlash = false
	c.FlashHoldKeepsOtherCasts = false
	c.HeldRemovalKeepsOtherCasts = false
	c.InstantKeepsHeldX = false
	c.HoldUpChargesSpecials = false
	c.FetchForEndStepDraw = false
	c.FetchBeforeOwnScry = false
	c.CastWaitsForOwnStack = false
	c.CastWaitsForOwnManaSpell = false
	c.CastWaitsForOwnRamp = false
	c.CastWaitsBesideOwnSpell = false
	c.CastWaitsForOwnPlan = false
	c.CastWaitsForOwnPayoffSpell = false
	c.ActivationsWaitForMain = false
	c.FaceUpWaitsForMain = false
	c.LeftoverFaceUp = false
	c.TapRowKeepsHeldTapRow = false
	c.TakeKeepsHeldGraveyardTarget = false
	c.WaitForMainFromHand = false
	c.WaitForMainFromGraveyard = false
	c.WaitPastTriggers = false
	c.LoyaltyInEndStep = false
	c.LoyaltyOnOpponentsTurn = false
	c.HoldKeepsColours = false
	c.RockBeforeAnyHold = false
	c.RampRockBeforeHold = false
	c.HoldOnLastingMana = false
	c.SinkWaitsOnOwnStack = false
	c.ActivationWaitsForOwnStack = false
	c.TokenWaitsForSweep = false
	c.ActivationWaitsForOwnPermanent = false
}
