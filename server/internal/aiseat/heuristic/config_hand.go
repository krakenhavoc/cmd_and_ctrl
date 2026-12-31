package heuristic

// HandConfig holds the switches and numbers for mulligans, discards
// and which cards are kept. Config embeds it.
type HandConfig struct {
	// DiscardWeight is one card discarded on resolution (a loot's
	// second half). Below Weights.Hand: the bot discards its worst card.
	DiscardWeight float64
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
	// LeftoverAltDiscardCasts lets a cast whose only cost besides mana is
	// an alternative cost's discard of lands AltDiscardByCard already
	// charges card by card take LeftoverThreshold in a leftover window
	// (leftover_alt_discard.go, #7983): Radical Idea's jump-start pitching
	// a spare land in the end step before the bot's turn, as
	// LeftoverDiscardCasts lets Thrill of Possibility. Off (the baseline
	// and `heuristic-without:LeftoverAltDiscardCasts`) such a cast keeps
	// InstantThreshold there.
	LeftoverAltDiscardCasts bool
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
	// PriceHandDiscardRows prices a row activated from the hand that
	// discards its own card (cycling, channel, Faerie Macabre) by its
	// declared purpose in place of the flat ActivateBase, less
	// discardsCost for the card it throws away (hand_discard_row.go,
	// #8649). Off (the zero value and the arena's
	// `heuristic-without:PriceHandDiscardRows`) such a row is ActivateBase
	// plus its targets, and the card is free.
	PriceHandDiscardRows bool
	// PriceCycledPayoffs prices a cycling row by what the card's own
	// "when you cycle this card" trigger does beside its draw, as the
	// row declares it (Purpose.CycledPayoff: Shark Typhoon's X/X Shark at
	// the cycling's X, Decree of Pain's -2/-2 sweep, Valor's Flagship's X
	// Pilots; cycled_payoff.go, #8705), or, when that trigger targets, by
	// its best legal target now, with the cycling's X announced for it
	// (Webstrike Elite), and when it pays {X} as it resolves, by the mana
	// the cycling leaves (Decree of Justice; cycled_targets.go, #8753). It
	// is read through PriceHandDiscardRows. Off (the zero value and
	// `heuristic-without:PriceCycledPayoffs`) such a row is priced by its
	// draw alone.
	PriceCycledPayoffs bool
	// PriceBoundX offers a cast whose targets the X bounds by mana value
	// (Finale of Promise) at the X its targets need, and charges an X past
	// that as wasted below the card's MoreAtX (x_bound_cast.go, #9783).
	// Off (BaselineConfig and `heuristic-without:PriceBoundX`) Finale went
	// for X=7 to recast a 3-mana Cultivate.
	PriceBoundX bool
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
	// LandWantCountsHand prices a land in hand at the cleanup discard, a
	// loot or a rummage by the mana sources the bot will have with the
	// other lands (and castable rocks) in its hand down too, not by its
	// sources alone (surplus_land.go, #9729). Off (the baseline and
	// `heuristic-without:LandWantCountsHand`) a sixth land in hand at five
	// sources is wanted as the first.
	LandWantCountsHand bool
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
	// DiscardKeepsCheaperTwin keeps an instant or a sorcery that declares
	// the same purpose as a dearer one in hand, no slower and with no more
	// coloured pips, above that one (#9669, discard_twin.go): Lightning
	// Bolt over Lightning Strike. Off (BaselineConfig and
	// `heuristic-without:DiscardKeepsCheaperTwin`) the cheaper card keeps
	// its mana value and is the one discarded.
	DiscardKeepsCheaperTwin bool
	// DiscardTwinCountsRefund, with DiscardKeepsCheaperTwin, reads a
	// counterspell's refund (Purpose.CounterRefundsMana) when it compares
	// twins (#9983, discard_twin.go): Mana Drain does what Counterspell
	// does and pays the mana back, so it is kept over Counterspell, and
	// over any counter Counterspell is kept over. Off (BaselineConfig and
	// `heuristic-without:DiscardTwinCountsRefund`) the refund makes Mana
	// Drain no one's twin and it keeps its mana value.
	DiscardTwinCountsRefund bool
	// DiscardSeesReturn credits FuelRecast of a card's keep value to its
	// discard when it declares that it returns itself from the graveyard
	// (Purpose.SelfReturn) for a price the bot can pay (#7242,
	// discard_return.go): Bloodghast, Master of Death. Off (the zero
	// value) charges the whole card.
	DiscardSeesReturn bool
	// DiscardSeesIncarnation credits an incarnation's discard (Anger,
	// Brawn: Purpose.GraveyardTeamWith) with its whole keep value while the
	// bot controls a land of its type, else FuelRecast of it (#7242,
	// discard_incarnation.go). Off (the zero value) charges the whole card.
	DiscardSeesIncarnation bool
	// DiscardKeepsEntryPayoffs, DiscardKeepsVehicles and
	// DiscardKeepsScarceColor read the bot's board in a hand card's keep
	// value (discard_board.go, #7615): a creature card adds the
	// creature-enter payoffs the bot controls (Purphoros), a Vehicle is
	// worth at least half its crewed body while the bot has a creature,
	// and between two lands of one price the colour with fewer sources is
	// kept. Off (the baseline) a card is kept at its body or mana value,
	// and equal lands in hand order.
	DiscardKeepsEntryPayoffs bool

	DiscardKeepsVehicles bool

	DiscardKeepsScarceColor bool
	// DiscardKeepsTutors keeps an instant or sorcery tutor to hand
	// (Demonic, Diabolic, Vampiric Tutor) at least at the best keep price
	// of the bot's other nonland hand cards (discard_tutor.go, #8456).
	// Off, it kept DiscardSpellPerMana a mana, and the cleanup pitched
	// Demonic Tutor at 2.00 below every creature in the hand. On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:DiscardKeepsTutors`.
	DiscardKeepsTutors bool
	// DiscardKeepsCountedBodies keeps a creature card whose size is a
	// count (Ulvenwald Hydra's lands, Mortivore's graveyard creatures,
	// the Tarmogoyf family's card types) at the size it would have if
	// cast now, read by cast_size.go's countedBody as the cast price is
	// (discard_board.go, #8378). Off (BaselineConfig and
	// `heuristic-without:DiscardKeepsCountedBodies`) it is kept as the
	// 0/0 the view shows off the battlefield, as before.
	DiscardKeepsCountedBodies bool
	// DiscardKeepsWantedRocks keeps a mana rock in the bot's own
	// discard at 0.8 of DiscardLandFloor while it has fewer than
	// LandsWanted sources, can cast the rock by its next land drop, and
	// holds a card the rock brings closer (discard_rock.go, #8224, data92:
	// at one land the cleanup threw away Orzhov Signet and Talisman of
	// Hierarchy beside Metamorphosis Fanatic). Off (the baseline and
	// `heuristic-without:DiscardKeepsWantedRocks`) a rock keeps its board
	// price.
	DiscardKeepsWantedRocks bool
	// DiscardRockReach raises that floor to rockReachShare of what the
	// rock's mana adds to the other nonland cards in hand, read the way
	// landKeepValue reads a land (discard_rock_reach.go, #9952, judged127:
	// at two lands the cleanup threw away Mind Stone and kept Mycoloth and
	// Grothama, three mana away). Off (the baseline and
	// `heuristic-without:DiscardRockReach`) the floor is flat.
	DiscardRockReach bool
	// ShortPaysPipsOnce counts how far a hand card is from its coloured
	// pips with each source paying at most the mana it makes, so one {R/W}
	// land does not cover {R}{W} (color_short.go, #7615). Off (the
	// baseline), a source counts once for every colour it can make.
	ShortPaysPipsOnce bool
	// DiscardColorGapWeighs counts each coloured source a nonland hand
	// card is short as two land drops in its discard keep value, not one
	// (discard_color_gap.go, #7242): any land closes a generic gap, only a
	// land of the colour closes a colour gap. Off (the baseline and
	// `heuristic-without:DiscardColorGapWeighs`), both gaps cost one
	// DistanceDiscount step a mana.
	DiscardColorGapWeighs bool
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
	// SpareRampSeesLandTutors reads DiscardSeesDeadCards' spare ramp for a
	// spell that also puts a land into the hand (Cultivate, Kodama's
	// Reach): the land to hand is ramp past the need too (#9965,
	// spare_land_tutor.go). Off (the baseline) such a spell is priced
	// by its mana value however many sources the bot has.
	SpareRampSeesLandTutors bool
	// DiscardSeesGains prices a discard the bot picks by what it gets
	// (#7242, discard_gains.go): the extra card Lord Windgrace's +2 draws
	// for a land, a land it can still play or return from its graveyard,
	// and the creature a reanimation it can use would bring back. It also
	// declines to exile that creature (Currency Converter). Off (the zero
	// value) prices a discard by what the card is worth in hand.
	DiscardSeesGains bool
	// DiscardCostSeesGains credits an activated row's discard cost what
	// the discarded cards do in the graveyard: discardGains' reanimation,
	// and an Exhume or Living Death in hand the bot can cast (#8544,
	// discard_cost_gains.go: Survival of the Fittest bins Sheoldred with
	// Exhume in hand). On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-without:DiscardCostSeesGains`.
	DiscardCostSeesGains bool
	// DiscardSeesCheapFlashback adds to the flashback DiscardSeesGraveyard
	// credits the mana it saves over the hand cast, less the life it pays
	// (#6768, discard_graveyard.go): at seven sources Deep Analysis
	// ({3}{U}, flashback {1}{U} and 3 life) goes before Rapid
	// Hybridization. Off (the zero value) credits every flashback the
	// same share of its card.
	DiscardSeesCheapFlashback bool
	// PriceOpponentDiscards prices a row whose opponents each discard
	// (Purpose.EachOpponentDiscards) by what the discards take from each
	// opponent with a card in hand (#6665, opponent_discard.go). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noengines8`.
	PriceOpponentDiscards bool
	// CastBeforeLoot charges an activation that discards on resolution
	// (Lord Windgrace's +2) what each card it must discard is worth to
	// keep, when the window also offers that card's cast
	// (cast_before_loot.go, #6788). Off, the arena's
	// `heuristic-walkermisuse`, the discard is the flat DiscardWeight and
	// the loot can throw away the creature the bot could have cast first.
	// On in DefaultConfig; off in BaselineConfig.
	CastBeforeLoot bool
	// LootSkipsDeclinedCasts counts a card as castable first, for
	// CastBeforeLoot, only when one of its casts in the window is priced
	// above passing (loot_declined_cast.go, #9994): Lord Windgrace's +2
	// with only a held Heroic Intervention to discard. On in
	// DefaultConfig; off in BaselineConfig.
	LootSkipsDeclinedCasts bool
	// DiscardKeepsHeldPick charges a spell's additional-cost discard of
	// an instant removal card the window holds for an opponent's turn
	// what its best held cast is worth, not its flat card value
	// (discard_held.go, #7177). On in DefaultConfig (it needs
	// KeepBestPick, which notes the held casts); off in BaselineConfig
	// and the arena's `heuristic-discardsheld`.
	DiscardKeepsHeldPick bool
	// DiscardKeepsHeldUp charges a choose-cards discard pick (a loot's,
	// a rummage's resolution, a planeswalker's; not the cleanup's) that names the card an earlier window of
	// this turn's holdUp kept mana open for what that hold was worth
	// (discard_held_up.go, #9120). Off (BaselineConfig and
	// `heuristic-without:DiscardKeepsHeldUp`) the held card is priced by
	// its flat keep value, as before.
	DiscardKeepsHeldUp bool
	// DiscardSeesDeadSacrifices charges a spell's additional-cost discard
	// of a hand card whose own sacrifice cost finds nothing the bot would
	// give up for it (every permanent its sacrifice can take costs at
	// least what the card is worth) half its card value
	// (discard_dead_sacrifice.go, #8232: Thrill of Possibility pitching a
	// Deadly Dispute whose only sacrifice is the seat's last creature).
	// Off (the baseline and `heuristic-without:DiscardSeesDeadSacrifices`)
	// the discard costs its whole card value.
	DiscardSeesDeadSacrifices bool
	// ReleaseBeforeCleanup casts, in the bot's own end step, a held
	// instant (removal, a flash creature) that the cleanup's discard to
	// hand size would throw away, at LeftoverThreshold
	// (cleanup_release.go, #6969). Off, the arena's
	// `heuristic-holdthroughcleanup`, it is held and discarded. On in
	// DefaultConfig; off in BaselineConfig.
	ReleaseBeforeCleanup bool
	// LastMainKeepsDoomedHeld keeps, in the bot's postcombat main phase,
	// the mana of a held instant the cleanup would discard from a cast
	// worth less than the held one (cleanup_held_mana.go, #8622), so
	// ReleaseBeforeCleanup has it in the end step. Off (BaselineConfig and
	// `heuristic-without:LastMainKeepsDoomedHeld`) Baleful Strix spent
	// Infernal Grasp's mana and the Grasp was discarded.
	LastMainKeepsDoomedHeld bool
	// CleanupKeepsAnswer holds instant removal ReleaseBeforeCleanup would
	// cast when the hand is one card over its maximum and another card's
	// keep price is under InstantThreshold: the cleanup discards that card
	// (cleanup_keeps_answer.go, #7608). Off, the removal is cast. On in
	// DefaultConfig; off in BaselineConfig.
	CleanupKeepsAnswer bool
	// CleanupPriceOnce works out each card's cleanup-discard price
	// (cleanupPrice) once a state, not once for each cast that asks
	// whether the cleanup would discard it (cleanup_price_memo.go,
	// #9914). It changes no decision, only how long one takes: an end
	// step with a 22-card hand and 31 casts took 1.4 to 2.9 s. Off
	// (BaselineConfig and `heuristic-without:CleanupPriceOnce`) every
	// ask prices the whole hand again.
	CleanupPriceOnce bool
	// CleanupKeepsDangerAnswer keeps, at the bot's own end-of-turn
	// discard, an instant-speed counterspell it can cast on the coming
	// opponent turns over every sorcery-speed card in hand while the opponents'
	// next attack is lethal (cleanup_danger_answer.go, #10021). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:CleanupKeepsDangerAnswer`.
	CleanupKeepsDangerAnswer bool
	// DiscardKeepsLiveRemoval keeps, at a discard, a lasting removal
	// spell the bot can cast now at a live target above every nonland
	// card in hand three or more mana short (discard_far_removal.go,
	// #9965). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:DiscardKeepsLiveRemoval`, which price it by its
	// mana value alone, as before.
	DiscardKeepsLiveRemoval bool
	// LeftoverDiscardCasts lets a cast whose only cost besides mana is a
	// discard take LeftoverThreshold in a leftover window (ADR 0126 §5)
	// when DiscardCostByCard already charges the discarded card in its
	// price (#6756): Thrill of Possibility in the end step before the
	// bot's turn, discarding a spare land. Off is the arena's
	// `heuristic-noleftoverdiscards`.
	LeftoverDiscardCasts bool
	// LeftoverSpareRockCasts lets a cast whose only cost besides mana is
	// sacrificing spare mana rocks (spare_mana.go) take LeftoverThreshold
	// in a leftover window, as LeftoverDiscardCasts does for a discard:
	// sacrificeCost already charges each rock in the price
	// (spare_rock_on_color.go, #8225). Deadly Dispute on a spare Mind
	// Stone in the end step before the bot's turn. Off (the baseline and
	// `heuristic-without:LeftoverSpareRockCasts`) such a cast keeps
	// InstantThreshold there.
	LeftoverSpareRockCasts bool
	// OrderDiscards prices the hand for the cleanup discard to hand size
	// (aiseat.DiscardPricer, discard_order.go, #6592), so the enumerator's
	// twelve subsets start with the cards the bot would miss least. Off,
	// the subsets came in hand order and a discard of three from ten held
	// the hand's first two cards whatever they were. On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-nodiscardorder`.
	OrderDiscards bool
	// CleanupPricesKeptHand prices the cleanup discard against the hand
	// the discard keeps (cleanup_kept_hand.go, #8314): each card a subset
	// throws away is priced as if it alone were added back to the cards
	// the subset keeps, and the hand is ordered for the enumerator by
	// greedy elimination with re-pricing. Off, each card was priced
	// against the whole hand, so after Upheaval every land in hand saw the
	// other seven as future drops and all eight were discarded at four
	// sources. On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:CleanupPricesKeptHand`.
	CleanupPricesKeptHand bool
	// PromptPricesKeptHand prices each land a discard prompt's answer
	// names beside other lands (a loot, a rummage) against the hand the
	// answer keeps plus that land, as CleanupPricesKeptHand does for the
	// cleanup (prompt_kept_hand.go, #9689). Off (the baseline and
	// `heuristic-without:PromptPricesKeptHand`) each was priced against the
	// whole hand, so Fable of the Mirror-Breaker's rummage threw away both
	// lands, each seen as the other's next drop.
	PromptPricesKeptHand bool
	// DiscardBySources prices a land the bot might discard (the cleanup
	// discard, a loot, a rummage) by its mana sources, tapped or not,
	// rather than its untapped mana (card_choices.go, #3615): tapped out
	// at the end of its turn, it discarded Swan Song to keep a 25th land.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nodiscardsources`.
	DiscardBySources bool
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
	// OpeningBottomPlays prices a London mulligan keep that holds no
	// spell its own kept lands can cast below one that holds such a
	// spell (opening_bottom_plays.go, #8590): seed 10000101 kept three
	// lands with Ripjaw Raptor and Hulking Raptor and put both
	// three-drops on the bottom. Off (the baseline and
	// `heuristic-without:OpeningBottomPlays`) the keep is priced card by
	// card, as before.
	OpeningBottomPlays bool
	// EveryOpeningBottom asks the enumerator to offer every answer to the
	// London mulligan's bottom pick (#8590,
	// legal.Options.EveryOpeningBottom): seed 10000101's pick of 2 of 7
	// was offered 12 of its 21 pairs, none of them keeping Topography
	// Tracker. Off (the baseline and `heuristic-without:EveryOpeningBottom`)
	// the pick is offered the walk's first 12.
	EveryOpeningBottom bool
	// OpeningRampCoversLand counts the ramp a keep of six or more holds
	// (a mana rock or land search its lands cast early) as the last of
	// its wanted lands, so a fourth land beside Sol Ring is a surplus
	// land, not a land drop (opening_bottom.go, #6768): seed 123048
	// bottoms a Mountain, not Swords to Plowshares. On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-rampnocover`.
	OpeningRampCoversLand bool
	// OpeningLandsWithoutCommander makes the London mulligan's bottom pick
	// want three lands, not four, in a keep of six or more when the seat
	// has no commander (opening_bottom.go, #3615 bot267). The fourth land
	// is the commander's; a 60-card Standard deck has none, and its
	// curve tops out lower. Seed 268009 (standard-goblin-rush, one
	// mulligan) kept four Mountains, Searslicer Goblin and Courageous
	// Goblin and bottomed Boltwave; 269023 (standard-overgrowth) kept
	// four Forests and bottomed Mossborn Hydra, its three-drop. On in
	// DefaultConfig; off in BaselineConfig.
	OpeningLandsWithoutCommander bool
	// OpeningBottomKeepsColours keeps the London mulligan's bottom pick
	// reading a kept spell's coloured pips when the keep already holds
	// the lands it wants (opening_bottom.go, #9506). The shortfall
	// discount was skipped for such a keep, so every land it could
	// bottom tied and the first was taken. On the arena's two-colour
	// Standard deck (arena-standard-boros), seed 2681013 bottomed the
	// only Plains from Plains, three Mountains, Inspiring Vantage,
	// Dauntless Veteran ({1}{W}{W}) and Knight of Grace, and seed
	// 2680008 bottomed Inspiring Vantage, not a Plains, beside Sunspine
	// Lynx ({2}{R}{R}) and one Mountain. With it on, such a keep still
	// discounts each kept spell by the coloured mana its kept lands are
	// short. On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:OpeningBottomKeepsColours`.
	OpeningBottomKeepsColours bool
	// OpeningBottomKeepsDuals breaks a tie in the London mulligan's
	// bottom pick between lands by the colours the kept lands make
	// (opening_bottom.go, bot312): every land a keep holds past what it
	// is short of prices the same, so the first one went, a dual as
	// readily as a basic another land duplicates. Seed 31200302
	// (blc-squirreled-away, two mulligans) bottomed Woodland Cemetery
	// from Woodland Cemetery, Forest, Swamp, Festering Thicket, Forest,
	// Plaguecrafter and Eldrazi Confluence. With it on, each colour past
	// its first that a bottomed land makes costs openingDualTieBreak,
	// far below any price, so only a tie moves, and a basic costs
	// nothing, so a tie with a spell goes as before. On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:OpeningBottomKeepsDuals`.
	OpeningBottomKeepsDuals bool
	// OpeningRampByMana prices kept ramp in the London mulligan's bottom
	// pick by the mana it makes each turn (opening_ramp_mana.go, #3615
	// bot28): Sol Ring keeps two land drops' price where a Talisman keeps
	// one, and the piece that makes the most keeps the full price. Off,
	// every rock kept the same floor, and seed 7561006 (simic-ramp)
	// bottomed Sol Ring to keep Talisman of Curiosity on a tie. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-rampflatfloor`.
	OpeningRampByMana bool
	// IncarnationDiscardKill discards an incarnation in hand (Brawn) through
	// an outlet on the bot's board when the keyword it gives from the
	// graveyard makes this turn's attack lethal, and keeps it at nothing in
	// that discard (incarnation_discard.go, #8057). Off (the baseline and
	// the arena's `heuristic-without:IncarnationDiscardKill`) it is cast and
	// kept as any creature.
	IncarnationDiscardKill bool
	// PriceHandRecastDiscard is PriceHandFlashback for jump-start and
	// retrace (#6639): a cast from hand is credited FuelRecast of what
	// the spell does, not of the card, because the graveyard cast
	// discards another card. Off is the arena's
	// `heuristic-nohandrecast`.
	PriceHandRecastDiscard bool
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
	// KeepMidNeedsCast checks a hand between the KeepMinLands floor and
	// the KeepMaxLands ceiling (three or four lands in a seven) for a
	// spell its lands' colours cast at mana value keepFloodTurn or less
	// (mulligan_mid_cast.go, #9929). A hand without one (four Forests,
	// two five-drops and Ghalta) is mulliganed when the mulligan is
	// free, and kept as before when it would cost a card. Off keeps it on
	// its land count; the baseline and the arena's
	// `heuristic-without:KeepMidNeedsCast`.
	KeepMidNeedsCast bool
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
	// KeepReadsSplitHalves reads a split card in an opening hand by the
	// halves it can be cast as from hand (mulligan_split.go, #8811): two
	// Swamps cast Polluted Cistern's {1}{B} door, though the card's
	// joined cost (CR 709.4b) is {1}{B}{4}{B}. It feeds the keep tests and
	// the bottom pick's no-play cost. Off reads the joined cost, as
	// before; the arena's `heuristic-without:KeepReadsSplitHalves`.
	KeepReadsSplitHalves bool
	// KeepPricesSplitHalves prices a split card in hand as the half the
	// hand casts soonest (split_keep_price.go, #8822): handKeepValue's
	// per-mana price and its distance discount, and the opening bottom
	// pick's keptShort, read that half's cost and not the joined one
	// (CR 709.4b). Off prices the joined cost, as before; the arena's
	// `heuristic-without:KeepPricesSplitHalves`.
	KeepPricesSplitHalves bool
	// KeepReadsFetchTypes reads a fetch land in an opening hand whose
	// land-search row names basic land types as those types' colours
	// only (mulligan_fetch_types.go, #9935): Polluted Delta is blue or
	// black, not green. A fetch naming no type (Prismatic Vista) stays
	// any colour. It feeds the keep tests and the bottom pick's colour
	// cover and no-play cost. Off reads every land with no mana ability
	// as any colour, as before; the arena's
	// `heuristic-without:KeepReadsFetchTypes`.
	KeepReadsFetchTypes bool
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
	// PriceHandSwaps answers a "you may exile your hand and draw N"
	// prompt (Wheel of Potential, Herigast, Erupting Nullkite) by
	// weighing the hand it gives up against the draw (hand_swap.go,
	// #7530). Off (the baseline and the arena's
	// `heuristic-handswapblind`) the accept branch wins at its flat
	// price, whatever the hand holds.
	PriceHandSwaps bool
	// DiscardLandBeforeDrop makes a free loyalty ability that discards a
	// card and draws before the land drop, when the land is the discard
	// and the bot plays lands from its graveyard (discard_land_first.go,
	// #6765: Lord Windgrace's +2 with Icetill Explorer). It also prices such a replayable land as the
	// discard. Off in BaselineConfig and the arena's
	// `heuristic-landbeforediscard`.
	DiscardLandBeforeDrop bool
	// PlayerHarmKeepsProxy prices a cast that declares only harm to the
	// opponent it names (discards, life lost) as a spell aimed at a player,
	// mana-value proxy included, with its discards counted as far as the
	// player has cards and LethalBonus paid only for a kill
	// (player_harm_cast.go, #8571: Thoughtseize, Mind Rot, Bump in the
	// Night). Off in BaselineConfig and the arena's
	// `heuristic-without:PlayerHarmKeepsProxy`, where it is worth the
	// change in that player's strength, less than the card it spends.
	PlayerHarmKeepsProxy bool
	// PlayerHarmOwnLossDeclared keeps the declared price for such a cast
	// when another of its picks removes a permanent of the bot's own
	// (player_harm_own_loss.go, #9682: Kolaghan's Command's discard with
	// its bare "Destroy target artifact." mode at the bot's own Treasure
	// rode the proxy at +2.80, so the bot destroyed its Treasure). Off in
	// BaselineConfig and the arena's
	// `heuristic-without:PlayerHarmOwnLossDeclared`.
	PlayerHarmOwnLossDeclared bool
	// DiscardKeepsOverloadWipe keeps, at a discard, a card whose
	// overload is a one-sided sweep with an opposing permanent to take
	// above every single-target instant answer in hand
	// (discard_overload_wipe.go, #10343: the cleanup priced Cyclonic Rift
	// as its printed two mana, the cheapest card in a hand of answers,
	// so the bot cast it at a 2/3 in its own end step). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:DiscardKeepsOverloadWipe`.
	DiscardKeepsOverloadWipe bool
}

// handDefaults sets the shipped values.
func handDefaults(c *HandConfig) {
	c.DiscardWeight = 0.60
	c.DiscardCostByCard = true
	c.LastLandDiscard = 1.00
	// #7983: and an alternative cost's discard alike.
	c.AltDiscardByCard = true
	// #7983: and takes the leftover bar for it.
	c.LeftoverAltDiscardCasts = true
	// #7814: a discard is priced against every source, tapped or not.
	c.DiscardCountsAllSources = true
	// #4977: PriceCantBlock stays off (the price lost in the
	// arena); `heuristic-cantblock` turns it on.
	c.PriceDiscardPayoffs = true
	c.SelfReplacingDiscards = true
	// #8649: a hand row pays for the card it discards.
	c.PriceHandDiscardRows = true
	// #8705: and a cycling row by its own cycle trigger's payoff.
	c.PriceCycledPayoffs = true
	// #9783: an X its targets have no use for.
	c.PriceBoundX = true
	c.DiscardByDistance = true
	c.DistanceDiscount = 0.60
	c.DiscardSpellPerMana = 1.00
	c.DeadWipeKeepShare = 0.25
	c.PriceOwnUpkeep = true
	c.DiscardLandFloor = 2.50
	// #6768: a surplus land is not kept over a spell.
	c.LandFloorCountsHand = true
	// #9729: and a land is wanted by the sources the hand brings too.
	c.LandWantCountsHand = true
	// #7242: a discard sees flashback and a lethal life loss.
	c.DiscardSeesGraveyard = true
	// #7242: and a {C} cost, and a draw that would deck the bot.
	c.DiscardSeesUncastable = true
	// #7242: and removal or a counter is worth more than its size.
	c.DiscardKeepsAnswers = true
	// #9669: and the cheaper of two spells that do the same thing.
	c.DiscardKeepsCheaperTwin = true
	// #9983: and a counter that refunds over its plain twin.
	c.DiscardTwinCountsRefund = true
	// #7242: and a card that returns itself costs little.
	c.DiscardSeesReturn = true
	// #7242: and an incarnation works from the graveyard.
	c.DiscardSeesIncarnation = true
	// #7615: and what the bot's own board makes of the card.
	c.DiscardKeepsEntryPayoffs = true
	c.DiscardKeepsVehicles = true
	c.DiscardKeepsScarceColor = true
	// #8456: and a tutor the card it would find.
	c.DiscardKeepsTutors = true
	// #8378: and a counted size at its count.
	c.DiscardKeepsCountedBodies = true
	// #8224: and a rock it still wants.
	c.DiscardKeepsWantedRocks = true
	// #9952: and what that rock's mana brings the rest of the hand.
	c.DiscardRockReach = true
	// #7615: one source, one pip; and the last land in hand.
	c.ShortPaysPipsOnce = true
	c.DiscardColorGapWeighs = true
	c.DiscardKeepsLastLand = true
	// #7242: and a dead spell, spare ramp and a land with no drop.
	c.DiscardSeesDeadCards = true
	// #9965: a spare Cultivate.
	c.SpareRampSeesLandTutors = true
	// #6768: a flashback cheaper than the hand cast saves its mana.
	c.DiscardSeesCheapFlashback = true
	// #7242: and what the discard gets.
	c.DiscardSeesGains = true
	// #8544: and so does a discard cost.
	c.DiscardCostSeesGains = true
	// #6665: Tinybones' discard.
	c.PriceOpponentDiscards = true
	// #6788: cast before a loot, and a phase-out is not removal.
	c.CastBeforeLoot = true
	// #9994: and only a cast the bot would make is a cast first.
	c.LootSkipsDeclinedCasts = true
	// #7177: a held removal card is no free discard.
	c.DiscardKeepsHeldPick = true
	// #9120: nor the card this turn's hold-up keeps mana for.
	c.DiscardKeepsHeldUp = true
	// #8232: a card its own sacrifice keeps from being cast is a cheap
	// discard.
	c.DiscardSeesDeadSacrifices = true
	// #6969: no instant held into the cleanup's discard.
	c.ReleaseBeforeCleanup = true
	// #8622: and the second main phase keeps that card's mana.
	c.LastMainKeepsDoomedHeld = true
	// #7608: a spare card is discarded before held removal.
	c.CleanupKeepsAnswer = true
	// #9914: the cleanup prices, once a state.
	c.CleanupPriceOnce = true
	// #10021: and an answer it needs before its next turn.
	c.CleanupKeepsDangerAnswer = true
	c.DiscardKeepsLiveRemoval = true
	// #6756.
	c.LeftoverDiscardCasts = true
	c.LeftoverSpareRockCasts = true
	// #6592: the cleanup discard is offered cheapest-to-keep first.
	c.OrderDiscards = true
	// #8314: priced against the hand the discard keeps.
	c.CleanupPricesKeptHand = true
	// #9689: and so is a discard prompt's answer.
	c.PromptPricesKeptHand = true
	// The London mulligan's bottom keeps the opening's ramp.
	c.OpeningBottom = true
	c.OpeningBottomSpells = true
	c.OpeningBottomPlays = true
	c.EveryOpeningBottom = true
	c.OpeningRampCoversLand = true
	// bot267: a keep with no commander wants three lands of six.
	c.OpeningLandsWithoutCommander = true
	// #9506: a keep with its lands still reads its spells' colours.
	c.OpeningBottomKeepsColours = true
	// bot312: and a tie between lands keeps the one with more colours.
	c.OpeningBottomKeepsDuals = true
	// bot28: Sol Ring over a Talisman in the bottom pick.
	c.OpeningRampByMana = true
	// #3615: a dead extra land is discarded before a spell.
	c.DiscardBySources = true
	c.IncarnationDiscardKill = true
	// #6639: and a jump-start or retrace card keeps its spell.
	c.PriceHandRecastDiscard = true
	c.LandsWanted = 5
	c.KeepMinLands = 2
	c.KeepMaxLands = 5
	c.MaxMulligans = 2
	// The lands in hand only: a two-land hand keeps a two-drop.
	c.KeepNeedsCast = true
	c.KeepCastReach = 0
	// #7480: and five lands keep only beside a spell for turn four.
	c.KeepFloodNeedsCast = true
	// #9929: and three or four lands keep only beside a spell by turn four.
	c.KeepMidNeedsCast = true
	// #6653: and a hand whose lands cast nothing is mulliganed.
	c.KeepNeedsColour = true
	// #6702: a land that makes no mana alone is no land drop, and a
	// hand with none is mulliganed down to five.
	c.KeepCountsManaLands = true
	// #7344: a filter land beside a land that pays it is a land.
	c.KeepCountsFilterLands = true
	// #8811: a split card is castable by a half.
	c.KeepReadsSplitHalves = true
	c.KeepPricesSplitHalves = true
	// #9935: Polluted Delta is an Island or a Swamp, not any colour.
	c.KeepReadsFetchTypes = true
	c.MulliganNoLandTo = 5
	// #6702: a one-land six is mulliganed to five.
	c.MulliganOneLandTo = 5
	// bot28: one land, Sol Ring and a Signet is a keep at six.
	c.KeepCountsFastMana = true
	// #7530: a hand is kept when it is worth more than the draw.
	c.PriceHandSwaps = true
	// #6765: a spare land is discarded to Lord Windgrace, not played.
	c.DiscardLandBeforeDrop = true
	// #8571: a declared discard or drain is still cast.
	c.PlayerHarmKeepsProxy = true
	// #9682: but not when it also destroys the bot's own permanent.
	c.PlayerHarmOwnLossDeclared = true
	// #10343: an overload wipe outranks the single answers at a discard.
	c.DiscardKeepsOverloadWipe = true
}

// handBaseline turns off what BaselineConfig leaves out.
func handBaseline(c *HandConfig) {
	c.PlayerHarmKeepsProxy = false
	c.PlayerHarmOwnLossDeclared = false
	c.PriceHandRecastDiscard = false
	c.DiscardWeight = 0
	c.DiscardCostByCard = false
	c.AltDiscardByCard = false
	c.LeftoverAltDiscardCasts = false
	c.LastLandDiscard = 0
	c.DiscardCountsAllSources = false
	// ADR 0126's amendment of 2026-10-06: discard payoffs.
	c.PriceDiscardPayoffs = false
	// ADR 0126's amendment of 2026-10-12 (#2457): self-replacing discards.
	c.SelfReplacingDiscards = false
	c.PriceHandDiscardRows = false
	c.PriceCycledPayoffs = false
	c.PriceBoundX = false
	c.DiscardByDistance = false
	c.DeadWipeKeepShare = 0
	c.PriceOwnUpkeep = false
	c.DistanceDiscount = 0
	c.DiscardSpellPerMana = 0
	c.DiscardLandFloor = 0
	c.DiscardSeesGraveyard = false
	c.DiscardSeesUncastable = false
	c.DiscardKeepsAnswers = false
	c.DiscardKeepsCheaperTwin = false
	c.DiscardTwinCountsRefund = false
	c.DiscardSeesReturn = false
	c.DiscardSeesIncarnation = false
	c.DiscardKeepsEntryPayoffs = false
	c.DiscardKeepsVehicles = false
	c.DiscardKeepsScarceColor = false
	c.DiscardKeepsTutors = false
	c.DiscardKeepsCountedBodies = false
	c.DiscardKeepsWantedRocks = false
	c.DiscardRockReach = false
	c.ShortPaysPipsOnce = false
	c.DiscardColorGapWeighs = false
	c.DiscardKeepsLastLand = false
	c.DiscardSeesDeadCards = false
	c.SpareRampSeesLandTutors = false
	c.DiscardSeesDeadSacrifices = false
	c.DiscardSeesGains = false
	c.DiscardCostSeesGains = false
	c.DiscardSeesCheapFlashback = false
	c.PriceOpponentDiscards = false
	c.LandFloorCountsHand = false
	c.LandWantCountsHand = false
	c.CastBeforeLoot = false
	c.LootSkipsDeclinedCasts = false
	c.DiscardKeepsHeldPick = false
	c.DiscardKeepsHeldUp = false
	c.ReleaseBeforeCleanup = false
	c.LastMainKeepsDoomedHeld = false
	c.CleanupKeepsAnswer = false
	c.CleanupPriceOnce = false
	c.CleanupKeepsDangerAnswer = false
	c.DiscardKeepsLiveRemoval = false
	c.LeftoverDiscardCasts = false
	c.LeftoverSpareRockCasts = false
	c.OrderDiscards = false
	c.CleanupPricesKeptHand = false
	c.PromptPricesKeptHand = false
	c.DiscardBySources = false
	c.OpeningBottom = false
	c.OpeningBottomSpells = false
	c.OpeningBottomPlays = false
	c.EveryOpeningBottom = false
	c.OpeningRampCoversLand = false
	c.OpeningLandsWithoutCommander = false
	c.OpeningBottomKeepsColours = false
	c.OpeningBottomKeepsDuals = false
	c.OpeningRampByMana = false
	c.IncarnationDiscardKill = false
	// #2693: the mulligan counted lands only.
	c.KeepNeedsCast = false
	c.KeepCastReach = 0
	// #7480: five lands were kept whatever the spells cost.
	c.KeepFloodNeedsCast = false
	// #9929: three or four lands were kept whatever the spells cost.
	c.KeepMidNeedsCast = false
	// #6653: a colour-screwed hand was kept when its mulligan cost a card.
	c.KeepNeedsColour = false
	// #6702: every land counted, and a no-land hand kept at six.
	c.KeepCountsManaLands = false
	c.KeepCountsFilterLands = false
	c.KeepReadsSplitHalves = false
	c.KeepReadsFetchTypes = false
	c.MulliganNoLandTo = 0
	c.MulliganOneLandTo = 0
	c.KeepCountsFastMana = false
	c.PriceHandSwaps = false
	c.DiscardLandBeforeDrop = false
	c.DiscardKeepsOverloadWipe = false
}
