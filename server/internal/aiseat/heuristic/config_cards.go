package heuristic

// CardFlowConfig holds the switches and numbers for draws, looks,
// tutors, impulse exile and the library. Config embeds it.
type CardFlowConfig struct {
	// PricePileHalf prices the pile the bot keeps of an opponent's split
	// of n cards (Fact or Fiction) at n/2 cards: it takes the pile worth
	// more, so it keeps at least half of what the cards are worth. Off,
	// it is (n−1)/2 (draw_value.go, #6593 round 13). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-noselection`.
	PricePileHalf bool
	// PriceClampDraws prices an equip that kills its new host by the cards
	// the Equipment's death trigger draws, less the creature
	// (clamp_draws.go, #3615 judged19: Skullclamp). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-noclampdraws`.
	PriceClampDraws bool
	// PricePlayerDrawPicks reads an undeclared "target player draws N
	// cards" pick (Dire Undercurrents, Bloodgift Demon) as the bot's own
	// card draw: its own pick is worth the cards, less the life the clause
	// costs, an opponent's a little below nothing, and an opponent the
	// draw or the loss kills is the pick (draw_pick.go, #7472). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-drawpickharm`.
	PricePlayerDrawPicks bool
	// PriceFreeCastTopCount prices, with PriceUnusedRows, a row that looks
	// at a fixed number of top cards and casts one free
	// (Purpose.FreeCastTopCount, unused_rows.go, #7941, #3615 judged62):
	// Aetherworks Marvel was activated in 0 of 34 offers, at −1.30. Off
	// (the baseline and the arena's
	// `heuristic-without:PriceFreeCastTopCount`) it keeps the flat price.
	PriceFreeCastTopCount bool
	// RefundedDrawNow casts a draw instant in the bot's own main phase
	// when the lands it untaps give back at least its cost and leave mana
	// for what it finds, and credits it with the bot's own cast triggers
	// (refunded_draw.go, #7150: Frantic Search with Talrand out). On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:RefundedDrawNow`.
	RefundedDrawNow bool
	// ImpulsePickPlayable prices the card a "you may play it this turn"
	// pick exiles (Florian, Voldaren Scion) by whether the bot can play it
	// before the turn ends (impulse_pick.go, #7294). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-impulsepickraw`.
	ImpulsePickPlayable bool
	// PriceDeclineDraws adds the cards a "no" draws to an offer to put a card
	// from hand onto the battlefield (PendingChoiceView.DeclineDraws: Kynaios
	// and Tiro of Meletis, Hakbal of the Surging Soul), charged as any draw is
	// (puts.go, #6764). On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-declinedrawsfree`.
	PriceDeclineDraws bool
	// DeclineDrawsReadRoom prices those cards by the room in the bot's hand,
	// as other draws are: one it would discard at the next cleanup is worth
	// drawOverflowShare of a card (decline_draw_room.go, #9181: Hakbal of the
	// Surging Soul). Needs PriceDeclineDraws. On in DefaultConfig; off in
	// BaselineConfig and as `heuristic-without:DeclineDrawsReadRoom`.
	DeclineDrawsReadRoom bool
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
	// TutorPicksReadSearchDest lets TutorPicksByHand read the prompt's
	// search_dest (tutor_hand.go, #8411): a search to hand, or one card to
	// the top of the library, is a tutor to hand or top whatever its
	// source. A creature's own trigger (Goblin Matron, Imperial Recruiter,
	// Stoneforge Mystic) has no stack card declaring Tutors and a reason
	// that says "revealed, to hand" or nothing, so its pick was priced as
	// a board piece. On in DefaultConfig; off in BaselineConfig.
	TutorPicksReadSearchDest bool
	// TutorPricesReanimation prices a targeted reanimation spell a tutor
	// to hand offers (Dread Return, Reanimate, Animate Dead) at the best
	// creature card it would return from the bot's own graveyard, past
	// the ones the reanimation spells already in hand take
	// (tutor_reanimation.go, #8528). Off, Razaketh took Grave Titan over
	// Dread Return with Elesh Norn in the graveyard. On in DefaultConfig;
	// off in BaselineConfig and `heuristic-without:TutorPricesReanimation`.
	TutorPricesReanimation bool
	// TutorLandUnlocksHand prices a land a tutor to hand or top offers at
	// least at what it adds to the hand the bot holds: each held spell's
	// keep value with the land as one more drop, less its value without
	// (landKeepValue, the price a held land already keeps against a
	// discard; tutor_land_unlock.go, #9126). Off, a land was a flat 1.5
	// mana sources whatever it unlocked, so Demonic Tutor on two lands,
	// none in hand, took a castable 2/2 over the Swamp that casts the
	// three-drop next turn. Needs TutorPicksByHand. On in DefaultConfig;
	// off in BaselineConfig and `heuristic-without:TutorLandUnlocksHand`.
	TutorLandUnlocksHand bool
	// TutorPicksSkipTutors caps an instant or sorcery tutor offered by a
	// tutor's pick to hand or top below the best other card the same
	// search could take (tutor_chain.go, #8471): #8456's keep floor priced
	// it as the best card in hand, so Demonic Tutor took Diabolic Tutor
	// over Sheoldred. On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:TutorPicksSkipTutors`.
	TutorPicksSkipTutors bool
	// LookPicksPriceAnswers prices creature removal taken from a look into
	// hand at what it would remove, not by its mana value
	// (library_pick_answer.go, #7623). Needs LibraryPicksByHand. On in
	// DefaultConfig; off in BaselineConfig.
	LookPicksPriceAnswers bool
	// TutorAnswersLethal prices creature removal a search puts into hand
	// at TutorLethalAnswer more when the bot is dead to the swings before
	// it untaps and that card stops it (tutor_lethal_answer.go, #9142).
	// Off in BaselineConfig and `heuristic-without:TutorAnswersLethal`.
	TutorAnswersLethal bool
	// TutorLethalAnswer is TutorAnswersLethal's lift: above any card's
	// worth on a board the bot won't live to use.
	TutorLethalAnswer float64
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
	// TutorIdleRemovalShare, TutorSpareRampShare and TutorLethalShare are
	// TutorReadsBoard's shares: of an idle removal's price, of a spare mana
	// source's price, and of LethalBonus per seat a tutored drain kills.
	TutorIdleRemovalShare float64

	TutorSpareRampShare float64

	TutorLethalShare float64
	// ReadLookPurposes reads what a card offered by a look at the library
	// declares it does (its purpose and ability rows), as the bot reads a
	// hand card's (look_purposes.go, #7411). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-lookpurposeflat`.
	ReadLookPurposes bool
	// LookBinsByUse prices a look that puts one card into the hand and
	// the rest into the graveyard (Forbidden Alchemy, Professor Onyx's
	// +1) by what the binned cards do there too, with GraveyardPickByUse's
	// price (look_bin.go, #7643's audit). On in DefaultConfig; off in
	// BaselineConfig.
	LookBinsByUse bool
	// ExilesSetOffNoDeaths prices the pick of a spell declared to remove by
	// exile as no death: it is charged no death drain and no "when this dies"
	// (kill_drains.go, #6767). On in DefaultConfig; off in BaselineConfig.
	ExilesSetOffNoDeaths bool
	// TutorWeight is a card searched out to hand or the top of the
	// library, in cards drawn: above one, because the bot picks it.
	// 1.50 since #3615's pass 5: at 1.00 a tutor was worth exactly the
	// card it costs, Diabolic Tutor priced at +0.10 and was cast in none
	// of the six curated-deck seat-games it was offered in, and Dig
	// Through Time priced at nothing. The arena's
	// `heuristic-tutorweight1` seats the old 1.00.
	TutorWeight float64
	// PriceTutorCasts prices a hand tutor's cast (Demonic, Diabolic) by
	// the best nonland card ADR 0247's own-library model still expects in
	// the library that the bot could cast next turn: a card in hand plus
	// Weights.PermanentPerMana a mana, floored at Hand × TutorWeight
	// (tutor_cast.go, #8457). Needs DrawsReadOwnLibrary. On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:PriceTutorCasts`.
	PriceTutorCasts bool
	// HoldTutorWaits, with PriceTutorCasts, counts a hand tutor at its
	// flat price plus holdRemovalShare of its own-library find when
	// holdUp weighs it against held instants: waiting a turn finds the
	// same card (tutor_hold.go, #10202: Diabolic Tutor tapped out with
	// Murder held). On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:HoldTutorWaits`.
	HoldTutorWaits bool
	// PriceImpulse prices a declared `impulse` (#2480, impulse.go): a
	// card exiled that the bot may play this turn is worth Weights.Hand
	// in its own main phase with an empty stack, when it has a land drop
	// or two mana left to play it, and nothing elsewhere. Off (the zero
	// value) leaves such a row at ActivateBase, as before.
	PriceImpulse bool
	// PriceLibraryExileCost prices an "Exile the top N cards of your
	// library" cost (#3966, legal.MoveCost.LibraryExile;
	// library_exile_cost.go) as a mill without the graveyard fuel: each
	// card at the Library weight it was, and a move that would leave the
	// library under DredgeLibraryFloor declined. Off (the zero value)
	// reads the exile as free, as before.
	PriceLibraryExileCost bool
	// PricePutsFromHand prices a choose_cards prompt that puts the card
	// it names from the bot's hand onto the battlefield (#2680,
	// puts.go): Uro's land, Eureka Moment, Growth Spiral, the
	// `choose_destination` the prompt carries. The named card is worth
	// what it keeps in hand plus what it adds on the battlefield, so a
	// land is put while lands are wanted (and still put after). Off
	// (the zero value) prices the prompt as a discard of the named card.
	PricePutsFromHand bool
	// PricePutsFromAnyGraveyard prices a choose_cards pick that puts a
	// card from any player's graveyard onto the battlefield under the bot's
	// control by the body it puts (graveyard_put_any.go, #9046:
	// Necromantic Selection's return, which was a flat 0.50 for every
	// card). On in DefaultConfig; off in BaselineConfig and as the
	// arena's `heuristic-without:PricePutsFromAnyGraveyard`.
	PricePutsFromAnyGraveyard bool
	// PricePutsFromCommandZone reads the bot's own commanders in the
	// command zone as candidates of such a put (#8324,
	// put_command_zone.go): The Command Zone's "other players may put
	// their commander from the command zone onto the battlefield". A
	// commander named is worth what it adds on the battlefield; one left
	// keeps nothing, since it stays castable only for its cost and tax.
	// Off (BaselineConfig and the arena's
	// `heuristic-without:PricePutsFromCommandZone`) no reader knows the
	// candidates, so every answer scores the same and the first, "choose
	// nothing", stands.
	PricePutsFromCommandZone bool
	// SearchEnterPayoffs adds, to a card searched for, what the bot's own
	// declared creature-enter rows pay for its entry and for the creature
	// tokens it declares, when it comes soon (search_enter_payoff.go,
	// #7317): Siege-Gang Commander's four bodies under Purphoros. The
	// entry is read by PriceCastEnterPayoffs and the tokens by
	// PriceTokenPayoffs. Off (the baseline and the arena's
	// `heuristic-without:SearchEnterPayoffs`) the search reads neither.
	SearchEnterPayoffs bool
	// PriceExiledCopyTokens prices a row of the bot's own that makes a
	// token copy of a creature card exiled with its source (Mimic Vat,
	// Soul Foundry) by that copy: a hasty copy exiled at the next end step
	// by its attack this turn and its enters effect, as an unearth; a
	// lasting one as the permanent (exiled_copy_token.go, #8194). Off (the
	// baseline and the arena's `heuristic-without:PriceExiledCopyTokens`)
	// the row kept the flat token price whatever was exiled.
	PriceExiledCopyTokens bool
	// PriceBattlefieldTutors adds BattlefieldTutorWeight hands for each
	// card a purpose searches out onto the battlefield rather than into
	// the hand (`tutors_onto_battlefield`, #6665: Kuldotha Forgemaster),
	// the cast it skips. Off, the arena's `heuristic-nofieldtutors`, such
	// a card is priced as a tutor to hand.
	PriceBattlefieldTutors bool
	// BattlefieldTutorWeight is that extra, in hands (purpose.go).
	BattlefieldTutorWeight float64
	// PriceEnterExileEach prices a permanent whose enters trigger exiles
	// up to one nonland permanent of each opponent
	// (Purpose.EntersExilesEachOpponent) with each opponent's best pick
	// (enter_exile_each.go, #7986). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:PriceEnterExileEach`.
	PriceEnterExileEach bool
	// PriceSharedDrawEngines takes, off an opposing permanent's price as a
	// removal target, the cards the bot itself draws from it over
	// engineTurns turns (DrawStepDraws rows: Howling Mine, Dictate of
	// Kruphix; shared_draw_engines.go, #7717). Off (BaselineConfig and
	// `heuristic-without:PriceSharedDrawEngines`) it is priced as before,
	// as its controller's alone.
	PriceSharedDrawEngines bool
	// PriceSharedDrawCasts charges the bot's own cast of a DrawStepDraws
	// permanent (Howling Mine, Rites of Flourishing, Kami of the Crescent
	// Moon) the cards it gives each live opponent over engineTurns turns,
	// as gifts, less what the bot's draw punishers take from them
	// (shared_draw_casts.go, #8309). Off (BaselineConfig and
	// `heuristic-without:PriceSharedDrawCasts`) the cast takes the flat
	// permanent price, as before.
	PriceSharedDrawCasts bool
	// PriceDrawEngines counts what a card-draw engine yields that the
	// rows above leave out (draw_engines.go, #6719): an `opponent_cast`
	// row (Rhystic Study) for the bot's own cast and as an opponent's
	// removal target, and an opponent's `creature_enters` row that draws
	// only for a big creature (Elemental Bond's draws_at_power). Off (the
	// baseline and the arena's `heuristic-nodrawengines`) neither is
	// counted, as before.
	PriceDrawEngines bool
	// PriceLibraryClock prices the bot's own draws against its library
	// (library_clock.go, #6790): a draw past the last card is refused,
	// and a card drawn under a floor of two turns of the table's clock
	// is worth nothing; the dredge, mill-cost and exile-cost floors rise
	// to it. Off (the baseline and the arena's
	// `heuristic-nolibraryclock`) the draws are priced as before.
	PriceLibraryClock bool
	// DrawsKeepNextTurn refuses a draw the bot chooses that leaves its
	// library fewer cards than the next turn of the library clock
	// (library_next_turn.go, #7174), as a draw past the last
	// card is. Needs PriceLibraryClock. Off (the baseline and
	// the arena's `heuristic-drawspastnextturn`) such a draw is priced at
	// nothing for the cards under the floor, as before.
	DrawsKeepNextTurn bool
	// SacrificeDrawsReadLibrary counts the draws the bot's own
	// "whenever you sacrifice a permanent, draw" rows (Fires
	// `you_sacrifice`: Korvold, Fae-Cursed King) take for each permanent a
	// move sacrifices: a cost, a casualty, a "sacrifice another?" answer and
	// the Treasures its payment cracks (sacrifice_draws.go, #10253). A move
	// whose sacrifices draw past the library is refused, as a declared draw
	// past it is. Needs PriceLibraryClock. Off (the baseline and the arena's
	// `heuristic-without:SacrificeDrawsReadLibrary`) a sacrifice is priced
	// as if the library were deep, as before.
	SacrificeDrawsReadLibrary bool
	// CastCopiesCountOwnDraws counts a cast's own declared draw once more
	// for each copy its copy engines and storm make of it
	// (own_cast_draws.go, #10256): Treasure Cruise under Thousand-Year
	// Storm and Veyran. Needs PriceLibraryClock. Off (the baseline and
	// `heuristic-without:CastCopiesCountOwnDraws`) only the you_cast rows
	// it sets off are counted on its copies, as before.
	CastCopiesCountOwnDraws bool
	// LibraryFloorGatesLands refuses a land drop whose own declared
	// landfall rows (Zimone's manifest dread) and a land search whose lands
	// and landfall take the bot's library under the library clock's floor
	// (library_floor_lands.go, #8237), as a mill or a dredge under it is.
	// Needs PriceLibraryClock. Off (the baseline and the arena's
	// `heuristic-without:LibraryFloorGatesLands`) only one that empties the
	// library is refused, as before.
	LibraryFloorGatesLands bool
	// PriceTargetDrawsX reads a target entry's DrawsIsX ("target player
	// draws X cards": Blue Sun's Zenith, Braingeyser) as a draw of the X
	// the move announces (target_draws_x.go, #7959), so the bot aims it
	// at itself. Off, `heuristic-without:PriceTargetDrawsX`, no amount
	// reads the entry and the target is priced as an undeclared one. On
	// in DefaultConfig; off in BaselineConfig.
	PriceTargetDrawsX bool
	// EnergyXDrawsToRoom asks the enumerator for the X that fills the hand
	// to its room for an activation that pays X energy to draw X cards
	// (Sphinx of the Revelation), beside the largest X it announces, and
	// charges each card past the room a little, so of two X values the
	// draw prices the same the smaller keeps the energy
	// (energy_x_draw.go, aiseat.XOfferer, #8946). Off,
	// `heuristic-without:EnergyXDrawsToRoom`, the one largest X is offered,
	// as before. On in DefaultConfig; off in BaselineConfig.
	EnergyXDrawsToRoom bool
	// SearchPricesEnters adds to a search pick that puts a permanent onto
	// the battlefield, or into a hand that casts it by its next main, the
	// card's declared enters purposes, priced as the cast prices them
	// (search_enters_purpose.go, #8111): Old One Eye's 5/5 Tyranid, Hornet
	// Queen's four Insects. Off, `heuristic-without:SearchPricesEnters`,
	// the pick reads the card's body alone. On in DefaultConfig; off in
	// BaselineConfig.
	SearchPricesEnters bool
	// PriceFreeChoiceValue answers three prompts by what they give the
	// bot (free_value.go, #6764): "you may put two +1/+1 counters on a
	// creature you control" by the counters, explore's "put it into your
	// graveyard?" as a scry of the revealed card, and the card a put-back
	// (Brainstorm) leaves on top by drawValue. Off, the arena's
	// `heuristic-nofreechoicevalue`, they are answered as before. On in
	// DefaultConfig; off in BaselineConfig.
	PriceFreeChoiceValue bool
	// PriceFreeFaceUp prices a free "you may turn a permanent you control
	// face up" prompt (Zimone, Bustle, Ugin's Mastery) as the turn-face-up
	// special action without its mana (free_face_up.go, #6764): every
	// answer scored the same, so Zimone chose nothing 8 of 8 times. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nofreefaceup`.
	PriceFreeFaceUp bool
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
	// PriceRummageDraws credits a discard prompt that pays for draws
	// ("you may discard two cards. If you do, draw three cards",
	// "discard up to two cards, then draw that many") with the cards it
	// draws, at Weights.Unknown each (rummage.go, #7074). Off, the
	// arena's `heuristic-norummagedraws`, the prompt is scored by the
	// cards kept alone and an optional rummage is always declined. On in
	// DefaultConfig; off in BaselineConfig.
	PriceRummageDraws bool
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
	// LateSmallBodies has a surveil price a small creature with nothing but
	// its body and its mana as a late land once the bot has the mana it
	// wants (late_small_body.go, #9162): one kept Elvish Mystic on top on
	// thirteen sources. Needs DrawFitsMana. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:LateSmallBodies`.
	LateSmallBodies bool
	// XCardsByMana prices a card with {X} in its cost, in hand for a
	// discard or as the next draw, at the X the bot's mana sources could
	// pay (x_by_mana.go, #9420). Needs ScryBySources for the draw and
	// DiscardByDistance for the discard. Off (the baseline and the arena's
	// `heuristic-without:XCardsByMana`) it is priced at X = 0: Walking
	// Ballista is a free 0/0.
	XCardsByMana bool
	// FilterRowsPriced has a cast of an artifact or enchantment whose mana
	// abilities make no extra mana a turn (Barrels of Blasting Jelly's
	// filter, Dragonbroods' Relic's creature tap) priced by its other
	// abilities rather than as a mana source (filter_rows.go, #9555). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:FilterRowsPriced`.
	FilterRowsPriced bool
	// DrawKeepsInstants has that price give an instant the bot can cast at
	// least a card (Weights.Hand), as a card picked into hand has
	// (libraryPickValue, #7331): a one-mana Swords to Plowshares was worth
	// 0.6, less than an unknown card, and a surveil binned it. Needs
	// ScryBySources. On in DefaultConfig; off in BaselineConfig and as
	// `heuristic-without:DrawKeepsInstants`.
	DrawKeepsInstants bool
	// PriceCountedDraws prices a draw the catalog declares as the
	// announced X, a count taken at resolution or Fact or Fiction's pile
	// split by the cards it puts into the hand on this board
	// (draw_value.go, #6593). Off, such a spell keeps the mana-value
	// proxy it had when it declared nothing. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nodrawcount`.
	PriceCountedDraws bool
	// PriceSubtypeCountedDraws prices a draw declared as a count of the
	// permanents of a subtype its controller controls (DrawsCounted
	// "subtype_you_control", subtype_draws.go, #8385) by the bot's tribe,
	// the entering card among them, and casts the tribe first. Off
	// (BaselineConfig and `heuristic-without:PriceSubtypeCountedDraws`)
	// such a cast is priced as before the draw was declared: Champion of
	// Dusk a flat body.
	PriceSubtypeCountedDraws bool
	// PriceDrawLife charges a draw declared DrawLosesLife the life its
	// controller loses for each card (draw_life.go, #8385: Champion of
	// Dusk's X life), at LifeCostValue, and a draw that would take the
	// bot to 0 as a loss of the game. Off (BaselineConfig and
	// `heuristic-without:PriceDrawLife`) the life is free, as before.
	PriceDrawLife bool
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
	// PriceDrawRoom prices a card drawn past the hand the bot can hold
	// through its next cleanup at a quarter of a card (draw_value.go,
	// #6593). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nodrawcount`.
	PriceDrawRoom bool
	// DrawRoomReadsSpentTurn counts the play PriceDrawRoom's room adds on
	// the bot's own turn only when the bot can still make one after the
	// draw is paid for: a land drop left, or a card in hand or the
	// command zone the mana left pays for (draw_room_spent.go). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:DrawRoomReadsSpentTurn`.
	DrawRoomReadsSpentTurn bool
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
	// PriceUpkeepDraws weighs the bot's own "pay {2} to draw a card?"
	// before its main phase against the casts the mana makes, the commander
	// included (may_pay_draw.go, #7617). Off, it is read as an upkeep cost.
	PriceUpkeepDraws bool
	// OwnDrawKeepsMana declines the bot's own "pay {1} to draw a card?"
	// (Mentor of the Meek, Mind's Eye) when paying would leave the turn
	// plan's next member unpayable (needs PlanWeighTaxes, which remembers
	// the plan), or on an opponent's turn a held card uncastable (needs
	// InstantKeepsHeldMana), and that card is worth more than the draw
	// (may_pay_draw.go, #9579). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-without:OwnDrawKeepsMana`.
	OwnDrawKeepsMana bool
	// GiftDrawPayoffs charges a card given to an opponent what that
	// opponent's own draw triggers and hand-sized creatures make of it
	// (gift_draw_payoffs.go, #7617).
	GiftDrawPayoffs bool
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
	// FlashForSecondDraws casts a flash creature that pays out on an
	// opponent's second card in a turn before the opponents' draw steps,
	// when the board has each player draw an additional card there
	// (flash_second_draw.go, #7974). On in DefaultConfig; off in
	// BaselineConfig, as are the next two.
	FlashForSecondDraws bool
	// SearchOrderByPick ranks a library search's candidates by the price
	// the bot gives one take of each, so a search the enumerator caps at
	// twelve picks offers the bot's twelve best (search_order.go, #8154).
	// Off (the baseline) the picks are the first twelve in library order.
	SearchOrderByPick bool
	// LookOrderByPick ranks the cards of a look at the bot's library that
	// takes more than one (Dig Through Time) the same way, so the twelve
	// pairs offered are built from the cards it prices highest
	// (search_order.go, #8264). Off (the baseline) they are the first
	// twelve in reveal order.
	LookOrderByPick bool
	// ScryKeepsByRank ranks the cards a scry or a surveil shows by the
	// price of keeping each, so the enumerator also offers "keep the k
	// best, best first, the rest away" for each k, and prices the kept
	// order by the card drawn next (scry_rank.go, #9141). Off (the
	// baseline) a scry keeps its cards in the order seen and sends at
	// most one of three or more away.
	ScryKeepsByRank bool
	// LookLandsFillOnce counts the lands a scry's or a surveil's answer
	// keeps on top: once they fill the hand (LandsWanted, and every hand
	// card within reach castable, colours too), each further land it sends
	// away is priced as a late land, and the ranking puts the lands the
	// hand needs over the rest (look_lands_fill.go, #9814). Off (the
	// baseline) each shown land is priced alone, so a surveil showing four
	// lands to a hand one land short kept all four on top.
	LookLandsFillOnce bool
	// LookPickDrawPunish charges a draw spell taken from a look into the
	// bot's hand for the life its draws cost while an opponent's
	// permanent punishes each draw (library_pick.go, #8264).
	LookPickDrawPunish bool
	// PriceTopOfLibraryPlay prices a permanent that lets the bot play or
	// cast cards from the top of its library (Mystic Forge, Future Sight)
	// by the cards it will play from there over its next turns
	// (top_of_library_play.go, #8393). Off (the baseline) it is a bare
	// permanent.
	PriceTopOfLibraryPlay bool
	// ScryKeep is the indifference point for scry: a card the bot
	// values below this is worth bottoming.
	ScryKeep float64
	// ScryWeight is one card scried, in cards in hand (Weights.Hand),
	// up to ScryCap cards: a look that fixes the next draws.
	ScryWeight float64

	ScryCap int
	// LearnWeight is one learn, in cards in hand: the rummage it may
	// make, or a Lesson from outside the game.
	LearnWeight float64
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
	// TopReadsMiracle prices a card the bot leaves on top of its own
	// library at its miracle cost when that is cheaper (miracle_top.go,
	// #9590): the printed cost on its decklist, or one a permanent it
	// controls grants (Aminatou, Veil Piercer's enchantments). Off, a
	// miracle card is priced at its mana cost, so Aminatou's surveil kept
	// a Plains on top of Athreos. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:TopReadsMiracle`.
	TopReadsMiracle bool
	// PutSeesZeroBody prices a creature card put from hand onto the
	// battlefield whose body is all X counters (Walking Ballista) as the
	// card lost, since it enters as a 0/0 and dies (puts.go, judged32:
	// Kodama of the East Tree put a Ballista over a land). Off (the
	// baseline and the arena's `heuristic-putzerobody`) it is priced as
	// its cast at X=0.
	PutSeesZeroBody bool
	// ChargeExileSelf charges a row of the bot's own that exiles its
	// source from the battlefield as a cost for that source, as a
	// sacrifice of it is charged (exile_self_cost.go, #3615 judged44). Off
	// (the baseline and the arena's `heuristic-freeexileself`) an
	// undeclared exile-self row keeps the flat activation price with its
	// source free, and Enhanced Surveillance was exiled to shuffle three
	// cards back into a 72-card library.
	ChargeExileSelf bool
	// SurveilGrowsBoard adds to an instant that surveils the counters the
	// bot's own "whenever you surveil" rows put down, in its main phase with
	// mana nothing else can use (surveil_growth.go, #7150). Off (the
	// baseline) Mission Briefing is held with Mirko and Dimir Spybug out.
	SurveilGrowsBoard bool
	// PriceExileLends adds to a graveyard exile that declares ExileLends
	// what the pick's activated abilities are worth on the bot's permanents
	// that gain them (exile_lends.go, #7588: Hazel's Brewmaster's Foods).
	// Off, the pick is graveyard hate alone. Needs PriceGraveyardExile. On
	// in DefaultConfig; off in BaselineConfig.
	PriceExileLends bool
	// CreditOwnDrawTriggers adds what the bot's own triggers on an
	// opponent's draw give it (Consecrated Sphinx, Smothering Tithe) to the
	// price of a card it hands an opponent (own_draw_triggers.go, #7681).
	// Off (the baseline) the card is only a loss.
	CreditOwnDrawTriggers bool
	// PriceExiledCardTokens prices a row that trades a card exiled with its
	// source for a token by the best token on offer (Currency Converter,
	// PurposeView.ExiledCardForToken, exiled_card_tokens.go, #6665). Off
	// (the baseline) the row is the flat ActivateBase.
	PriceExiledCardTokens bool
	// ConvertTreasureCompletesCast prices a converted land card's
	// Treasure at a full mana source in the bot's own main phase, with
	// the stack empty, when that one mana lets it cast a nonland card
	// from its hand that its open mana cannot (convert_treasure_cast.go,
	// #8389). Off, the arena's `heuristic-without:ConvertTreasureCompletesCast`,
	// it is half a source whenever the bot's mana permanents, tapped or
	// not, outnumber the hand's costs: Currency Converter looted for {2}
	// with Tireless Tracker one mana short. On in DefaultConfig; off in
	// BaselineConfig.
	ConvertTreasureCompletesCast bool
}

// cardFlowDefaults sets the shipped values.
func cardFlowDefaults(c *CardFlowConfig) {
	c.TutorWeight = 1.50
	// #8457: and a hand tutor's cast priced by what is left to find.
	c.PriceTutorCasts = true
	// #10202: and beside a hold, a tutor waits a turn.
	c.HoldTutorWaits = true
	// #2480: Professional Face-Breaker's impulse for a Treasure.
	c.PriceImpulse = true
	// #3966: a library exile cost priced like a mill, without the fuel.
	c.PriceLibraryExileCost = true
	// #8154: and a capped search offers the cards it wants most.
	c.SearchOrderByPick = true
	// #8264: and a look that takes two, with its draws' life charged.
	c.LookOrderByPick = true
	// #9141: and a scry keeps its best card on top.
	c.ScryKeepsByRank = true
	// #9814: and counts the lands it keeps for the hand.
	c.LookLandsFillOnce = true
	c.LookPickDrawPunish = true
	// #8393: Mystic Forge's top-of-library casts.
	c.PriceTopOfLibraryPlay = true
	c.PricePutsFromHand = true
	// #9046: Necromantic Selection returns the best body.
	c.PricePutsFromAnyGraveyard = true
	// #8324: and a put of the bot's own commander from the command zone.
	c.PricePutsFromCommandZone = true
	c.SearchEnterPayoffs = true
	// #8194: and a copy of the card exiled with Mimic Vat.
	c.PriceExiledCopyTokens = true
	c.PriceBattlefieldTutors = true
	c.BattlefieldTutorWeight = 1.0
	// #7986: and a per-opponent enters exile (enter_exile_each.go).
	c.PriceEnterExileEach = true
	// #7717: removing a Howling Mine costs the bot its own cards.
	c.PriceSharedDrawEngines = true
	c.PriceSharedDrawCasts = true
	// #6719: and a draw engine's opponent_cast and draws_at_power rows.
	c.PriceDrawEngines = true
	// #6790: the library is a clock.
	c.PriceLibraryClock = true
	// #10253: Korvold's draws for the bot's own sacrifices.
	c.SacrificeDrawsReadLibrary = true
	c.DrawsKeepNextTurn = true
	c.CastCopiesCountOwnDraws = true
	// #8237: and a land drop or search under its floor.
	c.LibraryFloorGatesLands = true
	// #7959: Blue Sun's Zenith draws the bot its X.
	c.PriceTargetDrawsX = true
	// #8946: an energy X draw for the cards the hand holds.
	c.EnergyXDrawsToRoom = true
	// #8111: and a search pick its found card's enters purposes.
	c.SearchPricesEnters = true
	// #6764: counters, explore and Brainstorm's top card.
	c.PriceFreeChoiceValue = true
	// #6764: a free turn face up is taken.
	c.PriceFreeFaceUp = true
	// #6764: Evercoat Ursine's free play.
	c.PricePlayFreePicks = true
	// #7147: a hideaway hides its best free play.
	c.PriceHideawayPicks = true
	// #7625: Winter exiles a set that leaves another put.
	c.ExileKeepsNextPut = true
	c.PriceExilePuts = true
	// #7643: an exiled card put in is the permanent it becomes.
	c.ExilePutsByBoard = true
	// #6764: Oblivion Sower's lands from an opponent's exile.
	c.PriceForeignExilePuts = true
	// #7074: a rummage's discard buys its draws.
	c.PriceRummageDraws = true
	// #3615: Fact or Fiction's piles, split and picked.
	c.PricePiles = true
	// #3615: a surveil bins what a scry would bottom.
	c.PriceSurveil = true
	// #3615: a scry reads the mana the bot will have when it draws.
	c.ScryBySources = true
	// #7331: the next draw reads the lands in hand and the reach.
	c.DrawFitsMana = true
	// #9162: nor is a 1/1 worth a draw on turn thirteen.
	c.LateSmallBodies = true
	// #9420: Walking Ballista is no 0/0 for nothing.
	c.XCardsByMana = true
	// #9555: a card a filter artifact draws is worth the cast.
	c.FilterRowsPriced = true
	// #7331: an instant it can cast is worth a card.
	c.DrawKeepsInstants = true
	// #6593: a draw of X, of a count or of a pile is priced by its
	// cards, and a card past the hand-size room by a quarter.
	c.PriceCountedDraws = true
	// #8385: Champion of Dusk's Vampires.
	c.PriceSubtypeCountedDraws = true
	// #8385: and the X life it loses with them.
	c.PriceDrawLife = true
	c.PriceDrawRoom = true
	// draw_room_spent.go: and the own turn's play only when it is left.
	c.DrawRoomReadsSpentTurn = true
	// #6714: a symmetric draw gives the opponents their cards too.
	c.PriceSymmetricDraws = true
	c.PriceFixedSymmetricDraws = true
	// #7138: Hydroid Krasis's half-X draw.
	c.PriceHalfXDraws = true
	// #7124: a draw past the hand under the library horizon.
	c.DrawsKeepHorizon = true
	c.PriceUpkeepDraws = true
	c.OwnDrawKeepsMana = true
	c.GiftDrawPayoffs = true
	c.PriceExileTokenCounter = true
	// #7588: what an exiled card lends the bot's permanents.
	c.PriceExileLends = true
	// #6696: a search for lands that decks the bot.
	c.SearchKeepsLibrary = true
	c.PricePileHalf = true
	// #3615 judged19: Skullclamp's equip is priced by its draws.
	c.PriceClampDraws = true
	// #7472: a "target player draws" pick is our own draw.
	c.PricePlayerDrawPicks = true
	// judged62: Aetherworks Marvel's free cast off the top six.
	c.PriceFreeCastTopCount = true
	// #7150: a draw that untaps the lands it costs, and a fetch for the
	// end step's draw.
	c.RefundedDrawNow = true
	// #7294: an impulse pick takes a card the bot can play this turn.
	c.ImpulsePickPlayable = true
	// #6764: a declined put that draws is worth the card.
	c.PriceDeclineDraws = true
	// #9181: and only a card the hand has room for is worth a whole one.
	c.DeclineDrawsReadRoom = true
	// #7146: an impulse with no mana left plays only a land.
	c.ImpulseNeedsMana = true
	// #7147: a pick into hand is priced as a card in hand.
	c.LibraryPicksByHand = true
	// #8068: and a tutor's pick to hand or top.
	c.TutorPicksByHand = true
	// #8411: whatever the search's source, by where it puts the card.
	c.TutorPicksReadSearchDest = true
	// #8528: and a reanimation spell by the creature it would return.
	c.TutorPricesReanimation = true
	// #9126: and a land by what it unlocks in the hand.
	c.TutorLandUnlocksHand = true
	// #8471: and a tutor it finds is worth less than what that would find.
	c.TutorPicksSkipTutors = true
	// #7623: removal picked into hand is worth what it removes.
	c.LookPicksPriceAnswers = true
	// #9142: and a searched answer that keeps the bot alive to its turn.
	c.TutorAnswersLethal = true
	c.TutorLethalAnswer = tutorLethalAnswer
	// #7147: a looked-at removal is worth what it would remove.
	c.LookWantsAnswer = true
	// #7411: a tutor's pick reads the board.
	c.TutorReadsBoard = true
	// #6610: and a wipe that kills through the bot's death drains.
	c.TutorSeesWipeKills = true
	c.TutorIdleRemovalShare = tutorIdleRemovalShare
	c.TutorSpareRampShare = tutorSpareRampShare
	c.TutorLethalShare = tutorLethalShare
	// #7411: a looked-at card says what it does.
	c.ReadLookPurposes = true
	// #7643's audit: and so are the cards a look bins.
	c.LookBinsByUse = true
	// #6767: Utter End at a Blood Artist sets off no death drain.
	c.ExilesSetOffNoDeaths = true
	// #7974.
	c.FlashForSecondDraws = true
	c.ScryKeep = 1.00
	c.ScryWeight = 0.25
	c.ScryCap = 3
	c.LearnWeight = 0.30
	// judged38: an opponent's library top is its weakest card.
	c.OpponentTopWorst = true
	// #7410: a good order is not shuffled away.
	c.KeepOrderedTop = true
	// #3615 data52: a look_at_top order puts the best draw on top.
	c.PriceLookAtTop = true
	c.TopReadsMiracle = true
	// judged32: a Ballista put from hand dies as a 0/0 (puts.go).
	c.PutSeesZeroBody = true
	// judged44: a row that exiles its own source pays for it.
	c.ChargeExileSelf = true
	// #7150: what a surveil grows.
	c.SurveilGrowsBoard = true
	// #7681: an opponent's draw sets off the bot's own triggers.
	c.CreditOwnDrawTriggers = true
	// #6665: a card exiled with its source, traded for a token.
	c.PriceExiledCardTokens = true
	// #8389: and a land's Treasure that casts a hand card this turn.
	c.ConvertTreasureCompletesCast = true
}

// cardFlowBaseline turns off what BaselineConfig leaves out.
func cardFlowBaseline(c *CardFlowConfig) {
	c.TutorWeight = 0
	c.PriceTutorCasts = false
	c.HoldTutorWaits = false
	// #2480: an impulse priced, and a Treasure given up priced as a token.
	c.PriceImpulse = false
	// #3966: a library exile cost, read as free before it.
	c.PriceLibraryExileCost = false
	c.SearchOrderByPick = false
	c.LookOrderByPick = false
	c.ScryKeepsByRank = false
	c.LookLandsFillOnce = false
	c.LookPickDrawPunish = false
	c.PriceTopOfLibraryPlay = false
	// #2680 and #2678: puts from hand, own-permanent picks and extra
	// land drops.
	c.PricePutsFromHand = false
	c.PricePutsFromAnyGraveyard = false
	c.PricePutsFromCommandZone = false
	c.SearchEnterPayoffs = false
	c.PriceExiledCopyTokens = false
	c.PriceBattlefieldTutors = false
	c.BattlefieldTutorWeight = 0
	c.PriceEnterExileEach = false
	c.PriceSharedDrawEngines = false
	c.PriceSharedDrawCasts = false
	c.PriceDrawEngines = false
	c.PriceLibraryClock = false
	c.SacrificeDrawsReadLibrary = false
	c.DrawsKeepNextTurn = false
	c.CastCopiesCountOwnDraws = false
	c.LibraryFloorGatesLands = false
	c.PriceTargetDrawsX = false
	c.EnergyXDrawsToRoom = false
	c.SearchPricesEnters = false
	c.PriceFreeChoiceValue = false
	c.PriceFreeFaceUp = false
	c.PricePlayFreePicks = false
	c.PriceHideawayPicks = false
	c.PriceExilePuts = false
	c.ExileKeepsNextPut = false
	c.ExilePutsByBoard = false
	c.PriceForeignExilePuts = false
	c.PriceRummageDraws = false
	c.PricePiles = false
	c.PriceSurveil = false
	c.ScryBySources = false
	c.DrawFitsMana = false
	c.LateSmallBodies = false
	c.XCardsByMana = false
	c.FilterRowsPriced = false
	c.DrawKeepsInstants = false
	c.PriceCountedDraws = false
	c.PriceSubtypeCountedDraws = false
	c.PriceDrawLife = false
	c.PriceSymmetricDraws = false
	c.PriceFixedSymmetricDraws = false
	c.PriceHalfXDraws = false
	c.PriceDrawRoom = false
	c.DrawRoomReadsSpentTurn = false
	c.DrawsKeepHorizon = false
	c.PriceUpkeepDraws = false
	c.OwnDrawKeepsMana = false
	c.GiftDrawPayoffs = false
	c.PriceExileTokenCounter = false
	c.PriceExileLends = false
	c.SearchKeepsLibrary = false
	c.PricePileHalf = false
	c.PriceClampDraws = false
	c.PricePlayerDrawPicks = false
	c.PriceFreeCastTopCount = false
	c.RefundedDrawNow = false
	c.ImpulsePickPlayable = false
	c.PriceDeclineDraws = false
	c.DeclineDrawsReadRoom = false
	c.ImpulseNeedsMana = false
	c.LibraryPicksByHand = false
	c.TutorPicksByHand = false
	c.TutorPicksReadSearchDest = false
	c.TutorPricesReanimation = false
	c.TutorLandUnlocksHand = false
	c.TutorPicksSkipTutors = false
	c.LookPicksPriceAnswers = false
	c.TutorAnswersLethal = false
	c.LookWantsAnswer = false
	c.TutorReadsBoard = false
	c.TutorSeesWipeKills = false
	c.ReadLookPurposes = false
	c.LookBinsByUse = false
	c.ExilesSetOffNoDeaths = false
	c.FlashForSecondDraws = false
	c.OpponentTopWorst = false
	c.KeepOrderedTop = false
	c.PriceLookAtTop = false
	c.TopReadsMiracle = false
	c.PutSeesZeroBody = false
	c.ChargeExileSelf = false
	c.SurveilGrowsBoard = false
	c.CreditOwnDrawTriggers = false
	c.PriceExiledCardTokens = false
	c.ConvertTreasureCompletesCast = false
}
