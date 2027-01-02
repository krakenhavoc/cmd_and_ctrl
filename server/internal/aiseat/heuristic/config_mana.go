package heuristic

// ManaConfig holds the switches and numbers for rocks, ramp,
// treasures, taxes and what spare mana is spent on. Config embeds it.
type ManaConfig struct {
	// CountUntappedEntries counts the mana of a land that would enter
	// tapped while a permanent of the bot's untaps it at once
	// (tapped_entries.go, #7631: Cultivate's land under Amulet of Vigor),
	// in the turn plan, the land drop and the search. On in DefaultConfig;
	// off in BaselineConfig and the arena's
	// `heuristic-without:CountUntappedEntries`.
	CountUntappedEntries bool
	// SacrificedRockUntaps charges a tapped mana rock that a row
	// sacrifices for its own effect its untapped value: the tapped
	// discount is for this turn only (sacrificed_rock.go, #7149:
	// Commander's Sphere's draw). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-tappedrocksac`.
	SacrificedRockUntaps bool
	// PriceCountedTreasures prices an enters trigger that makes a
	// Treasure for each permanent of a kind the opponents control by that
	// count: Dockside Extortionist (counted_treasures.go, #6655). On in
	// DefaultConfig; off in BaselineConfig.
	PriceCountedTreasures bool
	// LookPickFarDiscount discounts a card taken from a look into hand by
	// DistanceDiscount for each mana it is short past lookPickNearShort,
	// on top of libraryPickValue's one step (library_pick.go, #7623). Off
	// (the baseline and `heuristic-without:LookPickFarDiscount`) a card
	// seven mana short lost one step, as one two short does, and Professor
	// Onyx's +1 took an 11-mana Worldspine Wurm at four lands over a
	// castable Nightmare Shepherd (bot48, seed 7880005).
	LookPickFarDiscount bool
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
	// CastPickNeedsMana holds a permanent whose triggered row lets the
	// bot cast an opponent's instant or sorcery card this turn
	// (TargetPurpose.CastsThisTurn: Dire Fleet Daredevil) while the best
	// such spell would be stranded: payable on a turn the bot casts the
	// permanent with its whole mana, not with what is left now
	// (cast_pick.go, #7322). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-strandpick`.
	CastPickNeedsMana bool
	// SinkManaLast spends a repeatable mana sink last (#4559,
	// mana_sink.go): an activation of the bot's own permanent whose only
	// cost is mana is taken only when no other move clears its bar, and
	// the turn plan is weighed against the best move that is not one. Off
	// lets it outbid the turn's spells one window at a time, as before.
	SinkManaLast bool
	// OneShotManaAsToken prices a token that makes mana only by
	// sacrificing itself (a Treasure), given up to pay a cost, at
	// TokenWeight, what making one is worth, rather than at a repeatable
	// mana source's board value (#2480, impulse.go). Off (the zero
	// value) charges its board value.
	OneShotManaAsToken bool
	// ReadComputedMana (#7249, computed_mana.go) reads a mana row's
	// `produces_now` as its `produced` when the row's output is computed
	// (the Tron lands, Gaea's Cradle, Cabal Coffers), on the battlefield
	// and on a search's options. A search then prices Urza's Tower beside
	// a Mine and a Power-Plant as the three mana it adds, and
	// manaSources counts an assembled Tron as seven. Off (the baseline
	// and the arena's `heuristic-computedmanablind`) such a row reads as
	// one mana of no colour.
	ReadComputedMana bool
	// LandDropReadsComputedMana (judged84, computed_mana.go) reads the
	// `produces_now` the server stamps on a land in the bot's own hand
	// the same way, so a land drop is priced by the mana it would add
	// once played: Urza's Mine beside an Urza's Tower and an Urza's
	// Power-Plant (Omo's everything counters made Command Tower and an
	// Island both) is two mana, and it pays for Benthic Anomaly this
	// turn. Needs ReadComputedMana. Off (the baseline and
	// `heuristic-without:LandDropReadsComputedMana`) a computed row in
	// hand reads as one mana of no colour, and the Forest went first.
	LandDropReadsComputedMana bool
	// PriceControlTax (#7496, control_tax.go) weighs "an opponent gains
	// control of this creature unless you sacrifice a land" (Custody
	// Battle): the creature against the land and the next upkeep's. Off
	// (the baseline and the arena's `heuristic-controltaxpaid`) a land
	// goes every upkeep.
	PriceControlTax bool
	// PayoffManaEngines charges a sacrifice payoff's fodder for the mana
	// its tap makes past the first (ManaSource each), as
	// ownPermanentKeep counts a karoo: the board value counts a mana
	// creature as one source, so Jegantha's five mana read as cheaper fodder for
	// Ziatora's fling than a 4/4 that could not attack
	// (judged-2a7bade5-1417-s0, #6724, sacrifice_payoff.go). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nopayoffmana`.
	PayoffManaEngines bool
	// PriceNextSpellReductions prices an activated row that makes the
	// bot's next spell this turn cheaper (`next_spell_reduces`, Kaza, Roil
	// Chaser; next_spell_cheaper.go, #7896) by the best card in hand it
	// lets the bot cast in this window and could not otherwise, at
	// nextSpellCheaperShare of its worth, and below passing when there is
	// none. Off, the row keeps the flat ActivateBase. On in DefaultConfig;
	// off in BaselineConfig.
	PriceNextSpellReductions bool
	// NinjutsuKeepsMana extends HoldNinjas to the mana: in the window
	// where a Ninja's cast is held, another cast that leaves too little
	// for its ninjutsu waits for after combat (ninja_hold.go, #8146).
	// Forger's Foundry and Slither Blade left two of six mana beside
	// Orochi Soul-Reaver's {3}{B} and an unblocked Thieving Skydiver. On
	// in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:NinjutsuKeepsMana`.
	NinjutsuKeepsMana bool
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
	// SpareRockHandNeed reads a mana rock as spare (spare_mana.go) only
	// when the bot's other sources cover the two dearest cards in its
	// hand or command zone together, and never while a mana permanent in
	// hand is castable in this window (spare_rock_hand.go, #7276, #3615
	// judged27): Mind Stone was cashed in for a card beside five lands
	// and three four-drops in hand. Off (the baseline and the arena's
	// `heuristic-sparerockdearest`) only the dearest card is counted.
	SpareRockHandNeed bool
	// SpareRockWantsOnColor leaves out of the mana a spare rock must
	// leave covered (spareManaBar) every card in hand or the command zone
	// whose coloured pips the bot's sources and the lands in its hand
	// can't pay, the rock included: its mana is not what such a card waits
	// for (spare_rock_on_color.go, #8225). Off (the baseline and
	// `heuristic-without:SpareRockWantsOnColor`) every card counts, and
	// Deadly Dispute kept Mind Stone for two white cards and no white
	// source for three turns.
	SpareRockWantsOnColor bool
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
	// ManaSourceKeepsBestReturn also holds a target of that "return a
	// card from your graveyard" row the bot could use now while another
	// target of the same row waits at a higher price: every target shares
	// one sacrifice (mana_source_wait.go, #8365). Atzocan Seer took back
	// Sunfrill Imitator (+0.87) with Apex Altisaur's return (+5.34) held.
	// Off (the baseline and the arena's
	// `heuristic-without:ManaSourceKeepsBestReturn`) each target waits or
	// not alone.
	ManaSourceKeepsBestReturn bool
	// SpareRockHoldsInstants keeps a mana rock from being spare while the
	// mana open covers the instants in hand together only with it
	// (spare_rock_instants.go, #7276): Mind Stone was cashed in with
	// Heroic Intervention and Fog in hand and three sources open. Off
	// (the baseline and the arena's `heuristic-without:SpareRockHoldsInstants`)
	// only next turn's sources are counted.
	SpareRockHoldsInstants bool
	// SurplusRocks caps a mana rock's keep value in the bot's own
	// discard below a surplus land's once its sources reach RampWantCap
	// (surplus_rock.go, #6764): the cleanup discard threw away Exotic
	// Orchard and kept Fellwar Stone at nine sources. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nosurplusrocks`.
	SurplusRocks bool
	// OneShotCountersNotSinks keeps a monstrosity or adapt row from being
	// taken last, after every cast, as SinkManaLast takes a mana sink
	// (mana_sink.go, oneShotCounters): it puts its counters once, so it
	// competes with the turn's casts on its price. It still waits for the
	// main phase and for the stack as a sink does.
	// Off, the arena's `heuristic-flatprecons3`, it is a sink as before.
	// On in DefaultConfig; off in BaselineConfig.
	OneShotCountersNotSinks bool
	// PriceUntapPicks prices a free untap pick ("untap up to five
	// lands", Peregrine Drake) by the lands it untaps: the bot's own are
	// worth taking, another seat's are not (untap_pick.go, #3615).
	// Before, the prompt kept the enumerator's first answer, "choose
	// nothing". On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-nountappicks`.
	PriceUntapPicks bool
	// UntapPickByMana orders the picks of an activation that untaps the
	// land it targets (Nissa, Who Shakes the World's +1, #8008) by the
	// mana that land's next tap makes, `trigger_adds` included, and above
	// all by whether that mana casts a card in hand (untap_land_pick.go).
	// Off, every land pick is priced the same and the first listed wins.
	// On in DefaultConfig; off in BaselineConfig.
	UntapPickByMana bool
	// UntapLandsOrderTapped ranks the land candidates of a row of the
	// bot's own that untaps target lands (Garruk Wildspeaker's +1,
	// Argothian Elder) by what untapping each gains: its own tapped lands
	// first, by their next tap's mana, an opponent's tapped lands last.
	// The enumerator's capped walk and fullest own set are then the pair
	// the row is for, and UntapPickByMana's tie-break reads these rows
	// too (untap_lands_order.go, #8611). Off, the candidates kept
	// boardValue's order, which puts untapped lands first, and 7 of 21
	// Garruk activations untapped one tapped land of the bot's where two
	// were there. On in DefaultConfig; off in BaselineConfig.
	UntapLandsOrderTapped bool
	// SelfUntapReadsTapped refuses a self-untap row (`untap_self`,
	// #2500) at a source that is already untapped, which does nothing
	// whatever the row nets (untap_untapped.go, #7772): Sage of the Maze
	// tapped a Gate to untap an untapped Sage. Off, only #2500's net-mana
	// rule applies. On in DefaultConfig; off in BaselineConfig.
	SelfUntapReadsTapped bool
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
	// TaxKeepsRemoval declines an opponent's card tax on the bot's own turn
	// that would leave its instant removal uncastable
	// (tax_held_removal.go, #7617).
	TaxKeepsRemoval bool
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
	// PlanCastKeepsNext pays for a turn plan's first cast, under
	// KeepManaSources, from sources that leave the plan's next members
	// payable, ahead of a held instant the plan does not hold
	// (plan_keep.go, #8821). Off, the arena's
	// `heuristic-without:PlanCastKeepsNext`, the payment kept Courageous
	// Resolve's colours and spent both Mountains on Kinjalli's Sunwing, so
	// the plan's Wayta, Trainer Prodigy was never cast. On in
	// DefaultConfig; off in BaselineConfig.
	PlanCastKeepsNext bool
	// PlanCastFloatsNext names, under PlanCastKeepsNext, the turn plan's
	// next member to the engine's auto-tapper when the plan's first cast
	// is made and no lock keeps that member payable
	// (aiseat.Decision.FloatFor, legal.Options.FloatSpareFor;
	// plan_float.go, own-pool #10161). The auto-tapper may then float a
	// source's spare mana for it: Sol Ring pays Runic Armasaur's {1} and
	// its second {C} pays Vorel of the Hull Clade's (seed 14710203). Off,
	// the arena's `heuristic-without:PlanCastFloatsNext`, a lock could
	// only keep Sol Ring whole and the plan's Vorel was stranded. On in
	// DefaultConfig; off in BaselineConfig.
	PlanCastFloatsNext bool
	// ReserveTakesCreature has a KeepManaSources reserve take the bot's
	// untapped mana creatures before its lands, so the cast pays from
	// the lands and the creature taps only if the reserved card is cast
	// (keep_mana_creature.go, #9602). Off, the arena's
	// `heuristic-without:ReserveTakesCreature`, the reserve took the
	// lands: Kami of Whispered Hopes (5/5) paid for The Great Henge while
	// five locked lands stayed untapped all turn. On in DefaultConfig;
	// off in BaselineConfig.
	ReserveTakesCreature bool
	// KeepReserveNoSpill makes a mana keep's reserve (keep_mana.go) give
	// back a source its generic picks did not need: two Plains and Sol
	// Ring reserved for {3} left the turn plan's first cast one mana
	// short, so the plan's next member reserved nothing and was stranded
	// (#9907, seed 14711702). On in DefaultConfig; off in BaselineConfig
	// and `heuristic-without:KeepReserveNoSpill`.
	KeepReserveNoSpill bool
	// KeepGenericFitsNeed makes a mana keep's generic picks (keep_mana.go)
	// take, between two sources as flexible, one that makes no more than
	// the mana still needed: Sol Ring's {C}{C} booked for Pawn of Ulamog's
	// one generic left Plaguecrafter's {2}{B} unpayable beside it, so the
	// turn plan's keep reserved nothing and Pawn was stranded (data205,
	// seed 20505000). On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:KeepGenericFitsNeed`.
	KeepGenericFitsNeed bool
	// KeepCountsFilters has a mana keep (keep_mana.go) count a filter, a
	// Signet, among its sources, fed by another source its reserve takes
	// beside it (keep_mana_filter.go, #9941): Mirrormade's {1}{U}{U} was
	// one {U} short without Dimir Signet, so Aminatou's payment stranded
	// it (seed 14711201). On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:KeepCountsFilters`.
	KeepCountsFilters bool
	// KeepHeldAltCost has a mana keep (keep_mana.go) reserve a held card
	// at an alternative mana cost when the cast being paid cannot spare
	// its printed one (keep_mana_alt.go, #10278): beside Olivia's six,
	// Baleful Mastery's {3}{B} reserved nothing, so a Plains and a
	// Mountain were locked and its {1}{B} was stranded (seed 15250802).
	// On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:KeepHeldAltCost`.
	KeepHeldAltCost bool
	// ReserveKeepsHeldCard makes a mana keep's reserve (keep_mana.go,
	// keep_mana_held_spare.go) take, of the source sets that pay a
	// reserved card, the one whose remainder after the cast still pays
	// another held card (#9978, #10000). Off, the arena's
	// `heuristic-without:ReserveKeepsHeldCard`, the reserve took the
	// narrowest sources: Kamber's two Swamps were locked for Predators'
	// Hour, Kamber tapped Spectator Seating and Isolated Chapel, and the
	// held Thrilling Discovery {R}{W} was stranded. On in DefaultConfig;
	// off in BaselineConfig.
	ReserveKeepsHeldCard bool
	// DropOpaqueRiderMana reads a mana row of the bot's own that the
	// auto-tapper never plans (`auto_tap_skips`) as one that adds no mana
	// (opaque_rider_mana.go, #8121). Off, the arena's
	// `heuristic-without:DropOpaqueRiderMana`, the turn plan counted
	// Hourglass of the Lost's {W} for an Aethersphere Harvester the
	// engine never offered. On in DefaultConfig; off in BaselineConfig.
	DropOpaqueRiderMana bool
	// KeepHeldByWorth orders, under KeepManaSources, two held instants of
	// one cost by what holding each is worth (held removal at its best
	// opposing creature, a counterspell at CounterValue), so the reserve
	// the cast can spare goes to the worthier (keep_mana_worth.go, #8513).
	// Off, the arena's `heuristic-without:KeepHeldByWorth`, hand order
	// broke the tie: An Offer You Can't Refuse kept the Island and
	// Elspeth spent every white source of a held Swords to Plowshares. On
	// in DefaultConfig; off in BaselineConfig.
	KeepHeldByWorth bool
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
	// CleanupRockKeepsHold holds rockBeforeHold's cleanup path to the
	// hold too: a rock the cleanup would discard is cast before a hold's
	// pass only when the held cards' colours stay payable
	// (rockKeepsHoldColours), and a creature without haste adds nothing to
	// the reserve's count, since it can't tap the turn it enters (CR
	// 302.6) (rock_hold_cleanup.go, #8505). Delighted Halfling was paid
	// with the only Forest beside a held Krosan Grip and Counterspell, so
	// the Grip was stranded (judged95's seed 9510102). On in
	// DefaultConfig; off in BaselineConfig.
	CleanupRockKeepsHold bool
	// CrackOneShots charges nothing for a permanent whose only use is a
	// row that sacrifices it (Wayfarer's Bauble, a Clue) when that row
	// is made in a leftover window, where its mana would otherwise go
	// unused (one_shot.go, #6759). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-keeponeshots`.
	CrackOneShots bool
	// OneShotKeepsBestRow charges an untargeted bullet of a one-shot's own
	// sacrifice row (Ransom Note's draw or cloak; its spent enters trigger
	// allowed) what keeping the source is worth, the same bullet next turn
	// at PlanNextTurnDiscount, rather than its board value, in the bot's
	// main phase with mana no held instant needs (one_shot_kept.go,
	// #9993). On in DefaultConfig; off in BaselineConfig.
	OneShotKeepsBestRow bool
	// PriceOneShotCasts does not charge the cast of a one-shot permanent
	// (Lotus Petal, Lion's Eye Diamond, Wayfarer's Bauble: every row
	// sacrifices it, no other row) the card it spends (one_shot_cast.go,
	// #6666): in hand it does nothing, and cast it keeps its use. Off, the
	// arena's `heuristic-nooneshotcasts`, Lotus Petal's cast is below a
	// pass. On in DefaultConfig; off in BaselineConfig.
	PriceOneShotCasts bool
	// PriceExiledOneShots widens PriceOneShotCasts to a mana ability
	// that exiles its source and to a card whose only static row says it
	// enters tapped (one_shot_exile.go, #8839): Abyssal Lotus. Off, the
	// arena's `heuristic-without:PriceExiledOneShots`, its cast is charged
	// the card and stays below a pass. On in DefaultConfig; off in
	// BaselineConfig.
	PriceExiledOneShots bool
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
	// SacrificeReadsGrantedMana charges a sacrifice for the mana rows it
	// grants the bot's other permanents (Ring of Unity's {C}{C} on each
	// artifact), and leaves those rows out of the mana the spare-rock
	// test counts after it (granted_mana.go, #9899). On in DefaultConfig;
	// off in BaselineConfig and `heuristic-without:SacrificeReadsGrantedMana`.
	SacrificeReadsGrantedMana bool
	// RemovalReadsGrantedMana adds, to the removal price of an opposing
	// permanent that grants mana rows to its controller's other permanents
	// (Ring of Unity, Cryptolith Rite), Weights.ManaPerExtra for each mana
	// a turn those permanents lose with it (granted_mana_removal.go,
	// #9899's removal half). Off (the baseline and
	// `heuristic-without:RemovalReadsGrantedMana`) the grantor is priced by
	// its own rows alone.
	RemovalReadsGrantedMana bool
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
	// SpareManaKeep is the least mana a turn the bot's other sources must
	// still make for a rock to be spare under PriceSpareManaSources.
	SpareManaKeep int
	// SpareManaSourceCost is what a spare rock costs when it is given up.
	SpareManaSourceCost float64
	// UntapForHand picks the lands an "untap up to N lands" untaps by the
	// colours the hand needs, and lets the turn plan count on that pick
	// (untap_for_hand.go, #7634). Off (the baseline) any N of the bot's
	// lands are as good, and the plan takes the worst N to come back.
	UntapForHand bool
	// RockFundsPastUnpayableInstants lets RockFundsActivation's held
	// instant rule count only the instant and flash cards the mana left
	// after the activation alone could pay for (#8066): Beast Within at
	// {2}{G} no longer keeps Talisman of Dominance back from Skullclamp's
	// equip {1} off two mana. On in DefaultConfig; off in BaselineConfig.
	RockFundsPastUnpayableInstants bool
	// IdleLateRocks casts a mana source with no open deficit in the
	// turn's last main-phase window when nothing else on offer is priced
	// above LeftoverThreshold, so its mana is not left unused (ADR 0126
	// §2's amendment of 2026-10-09, rocknow.go). Off (the zero value)
	// leaves it at its §2 price, below the bar.
	IdleLateRocks bool
	// TaxManaPerCard is the most mana the bot pays per card an
	// opponent's tax would otherwise draw them (#6713, tax.go): Mystic
	// Remora's {4} is declined, Rhystic Study's {1} paid. Read only
	// when the tax's source declares draws and no tokens. Zero (the
	// zero value) pays as before; the arena's `heuristic-nocardtax`.
	TaxManaPerCard float64
	// ManaFloat prices a bare mana-ability activation. Negative:
	// casts auto-tap, so floating mana is waste.
	ManaFloat float64
	// DiscoverPerMana is what each point of a discover's N adds to the
	// card it finds (one Weights.Hand): the spell it casts for free.
	DiscoverPerMana float64
	// TapUntapsOnOthersTurns charges no lost block for tapping, or
	// attacking with, a creature the view stamps untaps_on_others_turns
	// (Endbringer) on the bot's own turn or after an opponent's blocks
	// (untap_others.go, #8010). Off (the baseline and
	// `heuristic-without:TapUntapsOnOthersTurns`) Endbringer's ping was
	// charged about -20 as a lost blocker and never used.
	TapUntapsOnOthersTurns bool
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
	// UntapWaitsForCast keeps LoyaltyBeforeCast from making a plus
	// ability that declares UntapsTargets before a cast that spends mana
	// while none of its picks is tapped: after the cast the same plus can
	// untap what the cast tapped (untap_after_cast.go, #7627). Off (the
	// baseline and `heuristic-without:UntapWaitsForCast`), Tezzeret the
	// Seeker's +1 untapped an untapped Thought Vessel before the cast.
	UntapWaitsForCast bool
	// UntapRowsNeedEffect extends UntapPicksSkipUntapped to a row that
	// also declares UntapGrowsArtifactCreature (Tezzeret, Cruel Captain's
	// "0: Untap target artifact or creature. If it's an artifact creature,
	// put a +1/+1 counter on it."): an untapped artifact creature keeps
	// its pick for the counter, any other untapped pick is dropped. And a
	// row whose every named pick is dropped, and that adds no loyalty, is
	// priced below passing: it does nothing (untap_up_to.go, #7627). Off
	// (the baseline and `heuristic-without:UntapRowsNeedEffect`) such a
	// row keeps the flat activation price whatever it names, and data69's
	// Tezzeret, Cruel Captain untapped an untapped Atraxa in 37 of 40
	// activations, once over its own −3 tutor.
	UntapRowsNeedEffect bool
	// UntapSwapIsIdle prices a "{T}: Untap another target permanent." row
	// aimed at another of the bot's tapped untappers, no bigger than the
	// source, below passing: one of the two stays tapped, so it nets
	// nothing (untap_swap.go, #8081). Off, it keeps the flat price, and two
	// Kiora's Followers untapped each other forever.
	UntapSwapIsIdle bool
	// IdleUntapPayments declines a "you may pay … to untap it?" of the bot's
	// own permanent while that permanent is already untapped: the payment buys
	// nothing (untap_payment.go, #7425). Off (the baseline and the arena's
	// `heuristic-payuntapped`) the bot paid Mana Vault's upkeep {4} with the
	// Vault untapped, tapping four lands for nothing.
	IdleUntapPayments bool
	// IdleManaNow makes ADR 0126 §5's premise a test of the mana, not only
	// of the window (idle_mana.go, #7150): mana no card in hand and no
	// other ability of the bot's could spend before its untap step cracks a
	// one-shot source (a Clue) in any opponent's end step, and a
	// sorcery-speed one (a Map) in the first main phase; and mana floating
	// in the pool is not a Treasure kept for later. Off (the baseline and
	// the arena's `heuristic-idlecostskept`) they wait for the leftover
	// windows.
	IdleManaNow bool
	// IdleEnergyFree charges nothing for the energy a sorcery-speed row
	// spends when nothing else of the bot's uses energy (idle_mana.go,
	// #7150). Off (the baseline and the arena's `heuristic-idlecostskept`)
	// each counter costs Weights.Energy, and Stone Idol Generator's 6/12
	// stayed unmade.
	IdleEnergyFree bool
	// FloatingManaIsFree prices mana already in the pool, which empties at
	// the end of the step (CR 500.4), as free when nothing else could spend
	// it (#10089): a one-shot source whose row that mana pays entirely is
	// cracked with it (floating_crack.go), and a bigger X whose extra cost
	// only uses mana the smaller X's payment would float is charged nothing
	// more (payment_float.go, stealXWaste). Off (the baseline) Wayfarer's
	// Bauble waited with {C}{C} floating, and Thieving Skydiver was kicked
	// for X=1 where X=2 tapped the same Island and Thran Dynamo.
	FloatingManaIsFree bool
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
	// LastManaTapKept charges a row that sacrifices its own source the
	// mana ability of the bot's it leaves with nothing to tap
	// (last_mana_tap.go, #7671).
	LastManaTapKept bool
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
	// TakeKeepsCrackMana (judged81, crack_mana.go) keeps, in the bot's
	// own turn, an activation worth less than a one-shot crack (a Clue)
	// waiting for the turn's leftover window from spending that crack's
	// mana. Off (the baseline and `heuristic-without:TakeKeepsCrackMana`)
	// Tocasia's Dig Site's surveil took the mana three Clues needed.
	TakeKeepsCrackMana bool
	// SinkBeforeXSpell (data114, sink_before_x.go) takes a mana sink
	// before an X spell that would spend the sink's mana, when one
	// activation of the sink is worth more than the X spell. Sink-last
	// lets the sink spend what the casts leave, and an X spell leaves
	// nothing. Off (the baseline and
	// `heuristic-without:SinkBeforeXSpell`) Stonecoil Serpent for X=8
	// took the mana of Bristly Bill's doubling of the team's counters.
	SinkBeforeXSpell bool
	// RockBeforeX (#9984, rock_before_x.go) casts a mana rock that
	// enters untapped and makes more mana than it costs before an X
	// spell, as LandBeforeX plays the land drop first: the enumerator
	// offers the X spell at the most X the mana pays, so the rock's net
	// mana goes into X. Off (the baseline and
	// `heuristic-without:RockBeforeX`) Old Stickfingers was cast for X=2
	// with Sol Ring in hand, and Sol Ring was discarded at cleanup.
	RockBeforeX bool
	// KillSinkFirst lets a mana sink priced at LethalBonus or more
	// compete with the window's other moves on equal terms instead of
	// waiting until nothing else clears its bar (SinkManaLast), and puts
	// it in the best single move the turn plan must beat. Off (the
	// baseline and `heuristic-without:KillSinkFirst`) Thassa's
	// unblockable on a lethal Hakbal (+50) lost to a Genesis Hydra (+5)
	// that spent the mana, and Captivating Crew's steal waited behind an
	// Arcane Signet (kill_sink.go, #7848, judged59).
	KillSinkFirst bool
	// HeldPriceNow (tap92, #9666, held_price.go) reads a held card's cost
	// off the engine's `cast_prices` for its own hand or command zone,
	// where a cost modifier has moved it, before falling back on the
	// printed cost (and 2 per cast for a commander). It is read by
	// holdUp's counterspell, attack-bounce and combat-fog holds, the
	// mana keep's held reserve and the rock keep's ramp targets. Off
	// (the baseline and `heuristic-without:HeldPriceNow`) a Counterspell
	// under an opponent's Thalia, Guardian of Thraben was held for {U}{U}
	// beside a creature that tapped its third land.
	HeldPriceNow bool
}

// manaDefaults sets the shipped values.
func manaDefaults(c *ManaConfig) {
	c.RampPerMana = 1.00
	c.RampWantCap = 7
	// #5084: the curve for a self-sacrificing land search stays off
	// (it won no more in the arena); two turns' lead when it is on.
	c.RampCurveLead = 2
	c.SinkManaLast = true
	c.OneShotManaAsToken = true
	// #7634: and the three the next spell's colours need.
	c.UntapForHand = true
	// #8066: an instant the activation strands anyway keeps no rock back.
	c.RockFundsPastUnpayableInstants = true
	c.IdleLateRocks = true
	// #6713: a card for an opponent is not worth Mystic Remora's {4},
	// and Ripples of Undeath's 3 life is read from its question.
	c.TaxManaPerCard = taxManaPerCard
	// #6724: a mana engine is dear fodder for a payoff.
	c.PayoffManaEngines = true
	// #7896: Kaza's cheaper next spell.
	c.PriceNextSpellReductions = true
	// #8146: and the mana its ninjutsu needs.
	c.NinjutsuKeepsMana = true
	// #7249: a computed mana row reads as what it adds now.
	c.ReadComputedMana = true
	// judged84: and a Tron piece in hand, priced as the land drop.
	c.LandDropReadsComputedMana = true
	// #7496: a creature an opponent takes unless a land goes.
	c.PriceControlTax = true
	// judged62: an equip paid with the Treasure it replaces.
	c.EquipKeepsAttachedTreasure = true
	// #8115: nor, after combat, one that is itself an Equipment.
	c.EquipKeepsTreasureEquipment = true
	c.PaymentKeepsTarget = true
	c.SpareRockFullWant = true
	c.SpareRockHandNeed = true
	c.SpareRockWantsOnColor = true
	c.HandRockMatchesMana = true
	c.HandRockNextTurn = true
	c.ManaSourceWaitsForUse = true
	c.ManaSourceKeepsBestReturn = true
	c.SpareRockHoldsInstants = true
	// #6764: a rock is no keeper past the mana wanted.
	c.SurplusRocks = true
	// #3615: monstrosity and adapt are not repeatable sinks.
	c.OneShotCountersNotSinks = true
	// #3615: Peregrine Drake untaps the bot's own lands.
	c.PriceUntapPicks = true
	c.UntapPickByMana = true
	// #8611: a land-untap row untaps the bot's own tapped lands.
	c.UntapLandsOrderTapped = true
	// #7772: no untap of an untapped source.
	c.SelfUntapReadsTapped = true
	// #3615: Smothering Tithe is not paid out of this turn's casts.
	c.PriceTaxBeforeMain = true
	// #7501: against the casts the main phase makes, with its mana.
	c.TaxReadsMainPhase = true
	// #7574: Academy Loremaster's draw against its spell tax.
	c.PriceDrawTax = true
	c.TaxKeepsRemoval = true
	// #7631: Amulet of Vigor's lands are mana this turn.
	c.CountUntappedEntries = true
	// #7149: a sacrificed rock costs its untapped value.
	c.SacrificedRockUntaps = true
	// #6655: Dockside Extortionist's Treasures.
	c.PriceCountedTreasures = true
	// #7623: a look's pick far from castable is discounted per mana.
	c.LookPickFarDiscount = true
	// #6677, #6678: a cast is paid from the sources least worth keeping.
	c.KeepManaSources = true
	// #8120: and a rock's payment keeps the card it ramps into.
	c.RockKeepsRampTarget = true
	c.PlanCastKeepsNext = true
	// own-pool (#10161): and the next member may take a source's spare.
	c.PlanCastFloatsNext = true
	// #9602: a reserve takes the mana creature, the lands pay.
	c.ReserveTakesCreature = true
	// #9907: a reserve takes no mana its cost does not need.
	c.KeepReserveNoSpill = true
	// data205: a generic pick takes a source that fits the mana still needed.
	c.KeepGenericFitsNeed = true
	// #9941: a reserve counts a Signet beside the source that feeds it.
	c.KeepCountsFilters = true
	// #10278: a held card's alternative mana cost is kept when the printed one can't be.
	c.KeepHeldAltCost = true
	// #9978/#10000: a reserve leaves a held card payable where it can.
	c.ReserveKeepsHeldCard = true
	// #8121: a row auto-pay never plans is no mana.
	c.DropOpaqueRiderMana = true
	// #8513: the worthier held instant of one cost is kept first.
	c.KeepHeldByWorth = true
	// #8048: and between rocks of one price, the one that makes the colours the hand needs.
	c.RockTieColours = true
	// data25: and only when the rock keeps the held card's colours.
	c.RockKeepsHoldColours = true
	// #8505: and the cleanup's rock too, and a summoning-sick dork makes nothing.
	c.CleanupRockKeepsHold = true
	c.CrackOneShots = true
	// #9993: and a spent one-shot's untargeted bullet pays the bullet next turn.
	c.OneShotKeepsBestRow = true
	// #6666: a one-shot permanent's cast keeps its card.
	c.PriceOneShotCasts = true
	// #8839: and one whose mana ability exiles it (Abyssal Lotus).
	c.PriceExiledOneShots = true
	// #4980: Soulbright Seeker's third resolution, priced by the
	// mana it returns when the hand can spend it.
	c.PriceResolutionMana = true
	// #6754: a move that waits for the end step keeps its mana and
	// no more.
	c.IdleRockPastWaits = true
	// #6835: and in the first main phase too.
	c.IdleRockFirstMain = true
	// #7632: ramp is not held for mana the turn can't use.
	c.IdleRockKeepsPayable = true
	c.IdleRockSurvivesEntry = true
	// #5085: a spare mana rock costs what is left of it, so Mind
	// Stone is cashed in for a card late and kept early.
	c.PriceSpareManaSources = true
	// #9899: a sacrifice loses the mana it grants.
	c.SacrificeReadsGrantedMana = true
	// #9899: and so does removing an opposing grantor.
	c.RemovalReadsGrantedMana = true
	c.SpareManaKeep = 5
	c.SpareManaSourceCost = 0.50
	c.ManaFloat = -0.50
	c.DiscoverPerMana = 0.30
	// #8010: a creature that untaps on others' turns loses no block.
	c.TapUntapsOnOthersTurns = true
	// #7322: Dire Fleet Daredevil waits for the mana for its spell.
	c.CastPickNeedsMana = true
	// judged39: an untap of an untapped permanent nets nothing.
	c.IdleUntapPicks = true
	// #7627: an untap row's already-untapped pick adds nothing.
	c.UntapPicksSkipUntapped = true
	// #7627: and an untap plus waits for what the cast taps.
	c.UntapWaitsForCast = true
	// #7627: Tezzeret, Cruel Captain's 0 at an untapped non-artifact.
	c.UntapRowsNeedEffect = true
	// #8081: two untappers untapping each other net nothing.
	c.UntapSwapIsIdle = true
	// #7425: no untap paid for a permanent already untapped.
	c.IdleUntapPayments = true
	// #7150: a cost nothing else can use is no cost.
	c.IdleManaNow = true
	c.IdleEnergyFree = true
	// #10089: floating mana nothing else can spend is free.
	c.FloatingManaIsFree = true
	// judged46: a suspend waits for the mana rock it can't be paid beside.
	c.SpecialYieldsToRamp = true
	// data57: Selective Obliteration names the colour that keeps the most.
	c.PriceColorKeep = true
	c.LastManaTapKept = true
	// #7872: a rock the hand wants costs the mana it makes.
	c.WantedRockCostsMana = true
	// #7811: a Chalice makes the mana its kicks put on it.
	c.RockCountsCastCounters = true
	// #8016: an idle Chalice is cast with its kicks.
	c.IdleRockPaysKicker = true
	// judged81: an activation keeps a waiting Clue's mana.
	c.TakeKeepsCrackMana = true
	// data114: a sink worth more goes before the X spell.
	c.SinkBeforeXSpell = true
	// #9984: a rock that nets mana goes before the X spell.
	c.RockBeforeX = true
	// #7848: a sink priced at a kill is not taken last.
	c.KillSinkFirst = true
	// #9666: a held card costs what the engine says it costs now.
	c.HeldPriceNow = true
}

// manaBaseline turns off what BaselineConfig leaves out.
func manaBaseline(c *ManaConfig) {
	c.RampPerMana = 0
	c.RampWantCap = 0
	// #5084: the hand's deficit alone priced a land search.
	c.PriceRampCurve = false
	c.RampCurveLead = 0
	c.SinkManaLast = false
	c.CastPickNeedsMana = false
	c.OneShotManaAsToken = false
	c.TapUntapsOnOthersTurns = false
	c.UntapForHand = false
	c.RockFundsPastUnpayableInstants = false
	// ADR 0126 §2's amendment of 2026-10-09: an idle late rock.
	c.IdleLateRocks = false
	c.TaxManaPerCard = 0
	c.PayoffManaEngines = false
	c.PriceNextSpellReductions = false
	c.NinjutsuKeepsMana = false
	c.ReadComputedMana = false
	c.LandDropReadsComputedMana = false
	c.PriceControlTax = false
	c.EquipKeepsAttachedTreasure = false
	c.EquipKeepsTreasureEquipment = false
	c.PaymentKeepsTarget = false
	c.SpareRockFullWant = false
	c.SpareRockHandNeed = false
	c.SpareRockWantsOnColor = false
	c.HandRockMatchesMana = false
	c.HandRockNextTurn = false
	c.ManaSourceWaitsForUse = false
	c.ManaSourceKeepsBestReturn = false
	c.SpareRockHoldsInstants = false
	c.SurplusRocks = false
	c.OneShotCountersNotSinks = false
	c.PriceUntapPicks = false
	c.UntapPickByMana = false
	c.UntapLandsOrderTapped = false
	c.SelfUntapReadsTapped = false
	c.PriceTaxBeforeMain = false
	c.TaxReadsMainPhase = false
	c.PriceDrawTax = false
	c.TaxKeepsRemoval = false
	c.CountUntappedEntries = false
	c.SacrificedRockUntaps = false
	c.PriceCountedTreasures = false
	c.LookPickFarDiscount = false
	c.KeepManaSources = false
	c.RockKeepsRampTarget = false
	c.PlanCastKeepsNext = false
	c.PlanCastFloatsNext = false
	c.ReserveTakesCreature = false
	c.KeepReserveNoSpill = false
	c.KeepGenericFitsNeed = false
	c.KeepCountsFilters = false
	c.KeepHeldAltCost = false
	c.ReserveKeepsHeldCard = false
	c.DropOpaqueRiderMana = false
	c.KeepHeldByWorth = false
	c.RockTieColours = false
	c.RockKeepsHoldColours = false
	c.CleanupRockKeepsHold = false
	c.CrackOneShots = false
	c.OneShotKeepsBestRow = false
	c.PriceOneShotCasts = false
	c.PriceExiledOneShots = false
	// #4980: a row's mana on its nth resolution was not priced.
	c.PriceResolutionMana = false
	// #5085: every sacrificed mana rock cost its board value.
	c.PriceSpareManaSources = false
	c.SacrificeReadsGrantedMana = false
	c.RemovalReadsGrantedMana = false
	c.IdleRockPastWaits = false
	c.IdleRockFirstMain = false
	c.IdleRockKeepsPayable = false
	c.IdleRockSurvivesEntry = false
	c.SpareManaKeep = 0
	c.SpareManaSourceCost = 0
	c.IdleUntapPicks = false
	c.UntapPicksSkipUntapped = false
	c.UntapWaitsForCast = false
	c.UntapRowsNeedEffect = false
	c.IdleUntapPayments = false
	c.IdleManaNow = false
	c.IdleEnergyFree = false
	c.FloatingManaIsFree = false
	c.SpecialYieldsToRamp = false
	c.PriceColorKeep = false
	c.LastManaTapKept = false
	c.WantedRockCostsMana = false
	c.RockCountsCastCounters = false
	c.IdleRockPaysKicker = false
	c.TakeKeepsCrackMana = false
	c.SinkBeforeXSpell = false
	c.RockBeforeX = false
	c.KillSinkFirst = false
	c.HeldPriceNow = false
}
