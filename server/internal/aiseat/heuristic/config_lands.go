package heuristic

// LandConfig holds the switches and numbers for land drops, fetches
// and searches, landfall, and what a land is worth. Config embeds it.
type LandConfig struct {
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
	// ShockTappedOnlyIfPromptTaps keeps PainlessLandBeforeShock's
	// exception, a shockland played over an untapped land that adds one
	// mana value this turn because tapped it costs one mana and no life,
	// only while the pay-life prompt would then enter it tapped
	// (land_shock_life.go, #9462). Off (the baseline) the prompt paid
	// 2 life for that one mana: Hallowed Fountain over an Island that
	// made the same mana, and Overgrown Tomb over a Forest for a turn-1
	// one-drop.
	ShockTappedOnlyIfPromptTaps bool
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
	// BondLandEntry reads a bond land's "enters tapped unless you have two
	// or more opponents" (purpose land_entry_opponents_at_least, #8246)
	// by the bot's opponents still in the game, needing LandDropColours.
	// Off, `heuristic-without:BondLandEntry`, the entry is unknown and
	// Morphic Pool is never weighed as the untapped dual it is at a
	// four-seat table. On in DefaultConfig; off in BaselineConfig.
	BondLandEntry bool
	// LandSpellNeedsTarget leaves out of the land drop's pricing a hand
	// spell whose every target clause has no legal target now (#6625,
	// legal_targets empty): an Infernal Grasp with no creature on the
	// table buys no play, so the untapped Swamp is not played over
	// Bojuka Bog for it. A counterspell's empty stack is not that: it
	// is held up for a spell to come. Off (with BattleLandEntry) is
	// the arena's `heuristic-nolandfacts`.
	LandSpellNeedsTarget bool
	// DrawFindsLandDrop casts a draw instant in the bot's own first main
	// phase while the land drop is open with no land in hand: it goes
	// before another cast worth no more, and HoldUpMana does not hold it
	// instead, unless it is an answer too (land_draw.go, #7598). On in
	// DefaultConfig; off in BaselineConfig.
	DrawFindsLandDrop bool
	// SearchBounceLand credits a searched land that returns a land with the
	// land drop it gives back (library_pick.go, #7147). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-bouncelandflat`.
	SearchBounceLand bool
	// PriceCopiedLand prices a "enter as a copy of" pick among lands as the
	// bot's own land: the mana it would make (a Tron piece beside the bot's
	// own), the colours the hand and commander need, and its useful ability
	// rows (copy_land.go, #7260). Off, every land is worth the same and the
	// first offered is copied. On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-copylandflat`.
	PriceCopiedLand bool
	// CastWaitsForOwnLandSearch widens CastWaitsForOwnStack to the bot's
	// own ability that searches for a land and puts it onto the
	// battlefield, a fetch land cracked before the casts (#7015,
	// cast_own_stack.go). On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-castonownfetch`.
	CastWaitsForOwnLandSearch bool
	// LandValue prices the once-a-turn land drop. Above every
	// ordinary cast on purpose — land first, then spend.
	LandValue float64
	// NetLandSwaps prices a cast that sacrifices the bot's own lands
	// and puts more lands onto the battlefield than it sacrifices
	// (Harrow) by what it nets (#2469, land_swap.go): the lands it
	// sacrifices are replaced one for one, untapped, and only the
	// lands it adds are ramp, with SpellFloor under the net rather
	// than under the gross. Off (the zero value) prices every land the
	// purpose declares as ramp and floors before the sacrifice.
	NetLandSwaps bool
	// AwakenLandShare is the share of a hasty N/N creature an awaken
	// cast's land is worth (ADR 0135 §3, owner decision 6): below one,
	// because the body is a land, and creature removal that answers it
	// also takes a mana source. Zero (the baseline) prices awaken at
	// nothing, so the bot casts an awaken spell for its mana cost.
	AwakenLandShare float64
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
	// SearchPickCountsEarlier (#8412, search_pick_sources.go) prices a
	// search that takes two or more cards in one pick (Harrow, Hour of
	// Promise) land by land, each counting the lands before it in the pick
	// as sources: a second Forest is the third green source, not the
	// second. Harrow beside a red and white hand takes two colours, not
	// Forest Forest. Off (the baseline) prices each land as if it came
	// alone.
	SearchPickCountsEarlier bool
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
	// RockCoversLand counts a mana rock in hand that the bot's sources
	// already cast toward LandFloorCountsHand's RampWantCap, as a land in
	// hand counts (surplus_land.go, #6768): at six lands with Talisman of
	// Creativity in hand, a Mountain is a surplus land, not the seventh
	// source. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-rocksnoland`.
	RockCoversLand bool
	// PriceExtraLandDrops prices a declared extra land drop (#2678,
	// puts.go): one more land this turn while the bot holds a land it
	// could not otherwise play, at ManaSource plus the ramp premium,
	// and ExtraLandDropRecurring per drop for a permanent while the
	// bot has fewer than RampWantCap mana sources. Off (the zero value)
	// prices Oracle of Mul Daya and Exploration by their bodies alone.
	PriceExtraLandDrops bool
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
	// LandfallProliferate reads a landfall row's `proliferate` (Evolution
	// Sage, #9587): each land is priced at what one proliferate adds
	// (proliferateGain, #7041), and the row is a landfall payoff, so the
	// card goes before the land drop. Off, a row declaring it is read as
	// no landfall row (landfall_proliferate.go). On in DefaultConfig; off
	// in BaselineConfig and `heuristic-without:LandfallProliferate`.
	LandfallProliferate bool
	// PriceFetchLandfall adds, to a fetch land's activation (a land
	// that sacrifices itself to put `lands` onto the battlefield), what
	// the bot's landfall payoffs pay for each land it puts down, and
	// prices lands beyond the one it replaces as ramp (#3146,
	// landfall.go). The flat ActivateBase stays under it, so a fetch is
	// cracked as before when no payoff is out. Off (the zero value)
	// prices the activation at the flat ActivateBase.
	PriceFetchLandfall bool
	// FetchCountsItsLand prices the first land a fetch puts down as a
	// mana source when the fetch itself makes no mana (fetch_own_land.go,
	// #8239): Marsh Flats becomes a land that taps, which its 1 life buys
	// at any life short of the last few points. That point is charged at
	// the bot's life now, not at what the strongest attack leaves. Off,
	// `heuristic-without:FetchCountsItsLand`, only the lands beyond the
	// one it sacrifices count, and under pressure the fetch stays
	// uncracked. On in DefaultConfig; off in BaselineConfig.
	FetchCountsItsLand bool
	// FetchUntapAtLands counts a fetch's tapped land as untapped when the
	// row declares the land count at which it untaps (Fabled Passage's
	// LandsUntappedAtLands 4) and the bot's lands after the fetch reach it
	// (fetch_untap_at_lands.go, #8482). The main phase's fetch timing
	// (fetchNeededNow, fetchBeforeCast) then sees its mana this turn. Off
	// (the baseline and `heuristic-without:FetchUntapAtLands`) such a
	// fetch always waits for the end step before the bot's turn.
	FetchUntapAtLands bool
	// FetchUntapLaterWaits plays, of two idle fetch lands whose land
	// enters tapped now, the one whose land never untaps first (Evolving
	// Wilds before Fabled Passage, whose land untaps at four lands:
	// fetch_untap_later.go, #8492). Off (the baseline and
	// `heuristic-without:FetchUntapLaterWaits`) the two tie.
	FetchUntapLaterWaits bool
	// SacrificeSurplusLands prices a land given up for a declared
	// sacrifice payoff (Yuma, Proud Protector's draw, #6984) at a
	// surplus land's keep value (landWantedValue past LandsWanted) once
	// the bot's other mana sources and the lands in its hand reach
	// RampWantCap and nothing it holds needs more mana. Off (the zero
	// value) charges the land its board value and the card, so a land
	// never went for a card.
	SacrificeSurplusLands bool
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
	// LandTypePickCountsOwn (land_type_pick.go, #7442) answers an own
	// "choose a nonbasic land type" option pick (March from Velis Vel) by
	// the type the most of the bot's lands have. Off (the baseline and the
	// arena's `heuristic-landtypefirst`) the first type offered is taken.
	LandTypePickCountsOwn bool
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
	// GraveyardLandsByHand prices a land taken from the bot's graveyard
	// into its hand by the lands and sources it has, and at nothing when
	// it would be discarded at cleanup (graveyard_land_take.go, #7625).
	// Off (the baseline) it is priced by the bot's untapped mana.
	GraveyardLandsByHand bool
	// LandfallTeamCounters prices the bot's own landfall rows that put
	// +1/+1 counters on a team (landfall_team.go, #7276): Avenger of
	// Zendikar's on each Plant. Off (the baseline and the arena's
	// `heuristic-without:LandfallTeamCounters`) such a row pays nothing.
	LandfallTeamCounters bool
	// CastNeedsLandTypes declines a cast whose purpose declares
	// `needs_land_types` while the bot controls no land with one of them,
	// since the spell then does nothing (cast_land_types.go, #7442). Off
	// (the baseline and the arena's `heuristic-landlesscasts`) March from
	// Velis Vel was cast with two Islands and a Forest.
	CastNeedsLandTypes bool
	// LandCopiesReadLegends declines a cast whose purpose declares
	// `lands_become_copies` at a legend the bot controls, since the legend
	// rule then takes every land it changes, and answers its land type pick
	// by the fewest lands lost (land_copies.go, #9174: March from Velis Vel
	// on the bot's own commander). On in DefaultConfig; off in
	// BaselineConfig and as `heuristic-without:LandCopiesReadLegends`.
	LandCopiesReadLegends bool
	// PriceLandUntaps prices an activation whose whole text untaps target
	// lands (Magus of the Candelabra, Ley Druid) by the mana it nets:
	// below passing when it nets none, the flat ActivateBase otherwise,
	// never its land picks as removal (untap_lands.go, #7134). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-landuntapsasremoval`.
	PriceLandUntaps bool
	// LandfallKeepsLibrary prices a land drop whose declared landfall
	// draws and mills reach the cards left in the bot's library as a
	// loss (landfall_library.go, #6696): Tatyova's draw and Icetill
	// Explorer's mill took the last two cards. On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-landfalldecks`.
	LandfallKeepsLibrary bool
	// LandBeforeHold plays a land drop priced above the bar before a
	// pass in the turn's last main phase (land_hold.go, #6787): a hold
	// for the end step (a flash creature, a plan's held members) passed
	// the turn with the land in hand, and a land can't wait. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-holdland`.
	LandBeforeHold bool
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
	// LandBeforeOneShotMana plays an untapped land drop priced above the
	// bar before a cast in the bot's own main phase that its repeatable
	// mana does not pay for, so the land pays in place of a Treasure
	// (land_saves_one_shot.go, #8642: Dragonlord Ojutai cast with four
	// lands and a Treasure, then the Island). On in DefaultConfig; off in
	// BaselineConfig.
	LandBeforeOneShotMana bool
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
	// RampFirstLandCreature counts a small creature whose own row
	// sacrifices it for lands (Sakura-Tribe Elder) as a ramp cast for
	// RampFirstEarly (ramp_first_creature.go, #10347: Walking Ballista
	// for X=1 cast over the Elder on turn 2). On in DefaultConfig; off in
	// BaselineConfig.
	RampFirstLandCreature bool
	// RampFirstBeforeDraws widens RampFirstEarly to a card-draw instant or
	// sorcery that makes no body (ramp_first_draws.go, #9040: Harmonize
	// cast over Harrow and Simic Signet on turn 3). On in DefaultConfig;
	// off in BaselineConfig.
	RampFirstBeforeDraws bool
	// LandfallPayoffFirst casts a permanent with a declared landfall row
	// before the turn's land drop, when it is on offer above the bar and
	// its mana does not crowd out the turn's biggest other cast, so the
	// land triggers it (landfall_first.go, #6765). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-landbeforepayoff`.
	LandfallPayoffFirst bool
	// LandfallCombatPayoffFirst lets LandfallPayoffFirst and
	// LandfallPayoffBeforeRamp read a landfall row that adds a combat
	// phase and declares who attacks in it (landfall_combat.go, #8300:
	// Moraug, Fury of Akoum), so Moraug goes down before the land drop
	// and the land adds its combat. Off, such a row is no landfall
	// payoff, as before. On in DefaultConfig; off in BaselineConfig.
	LandfallCombatPayoffFirst bool
	// LandfallCombatHoldsLand keeps the land drop for the postcombat main
	// when the bot controls such a row and the added combat's attacks
	// clear the pass threshold: played there, the land adds a combat with
	// every creature untapped, where in the precombat main the first one
	// adds no attack (landfall_combat.go, #8300). Read only with
	// LandfallCombatPayoffFirst. On in DefaultConfig; off in
	// BaselineConfig.
	LandfallCombatHoldsLand bool
	// LandfallCombatPricesLands prices a land the bot puts onto the
	// battlefield in its own main phase (Lord Windgrace's -3, Harrow, a
	// fetch) by the combats such a row adds for it (landfallValue,
	// landfall_combat.go, #8300). Read only with
	// LandfallCombatPayoffFirst. On in DefaultConfig; off in
	// BaselineConfig.
	LandfallCombatPricesLands bool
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
	// LandfallBestCastPricesUnlocked lets LandfallPayoffBestCast cast the
	// payoff first when the land does make a hand card payable, so long as
	// the payoff outprices every card the land unlocks, each priced as a
	// cast of it (landfall_unlocked.go): the bot then casts the payoff
	// after the land anyway, and the land paid it nothing. Druid Class
	// went down after the Forest that unlocked Earthbender Ascension, and
	// Earthbender stayed in hand. On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:LandfallBestCastPricesUnlocked`.
	LandfallBestCastPricesUnlocked bool
	// LandfallPayoffKeepsBestCast keeps LandfallPayoffFirst from casting
	// the payoff first when that leaves the best-priced cast on offer
	// unpayable this turn, where the land first pays for it
	// (landfall_keeps_best.go): Druid Class went before a Mountain for its
	// one life and Lord Windgrace stayed in the command zone. On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:LandfallPayoffKeepsBestCast`.
	LandfallPayoffKeepsBestCast bool
	// LandfallPayoffMostSpend lets LandfallPayoffFirst cast, of the
	// payoffs that may go before the land drop, the one whose first cast
	// spends the most this turn, its own landfall mana counted, over the
	// highest-priced one (landfall_first.go, #7995): Nissa, Resurgent
	// Animist before Bristly Bill and Courser of Kruphix, so the Forest's
	// mana pays for the third. Off (BaselineConfig and
	// `heuristic-without:LandfallPayoffMostSpend`) the price decides.
	LandfallPayoffMostSpend bool
	// LandfallSpendCountsKicks lets LandfallPayoffBySpend's search pay a
	// card's kicker or multikicker as often as the bot would (#7995,
	// landfall_kicks.go): Lotus Cobra before the Forest pays for Marshal's
	// Anthem kicked once and Llanowar Elves, where the printed cost read the
	// Forest first as the bigger turn. Off (BaselineConfig and
	// `heuristic-without:LandfallSpendCountsKicks`) only the printed cost is
	// read.
	LandfallSpendCountsKicks bool
	// CashSpareDrawLands charges a surplus land's keep value, not a whole
	// land, for a land that sacrifices itself to draw a card (Silent
	// Clearing) once the bot's other sources cover RampWantCap and
	// everything it holds, in a leftover window and after every other
	// move; and plays such a land before one like it (cash_draw_land.go,
	// #6765). Off (the baseline) the land costs its board value and its
	// draw is never made.
	CashSpareDrawLands bool
	// PriceSearchedLandDrop prices the land a land spell puts into the hand
	// (Cultivate's second, Sylvan Scrying's) as this turn's land drop when
	// the bot has no other (searched_land_drop.go, #7632). Off (the baseline and the
	// arena's `heuristic-without:PriceSearchedLandDrop`) it is a tutored
	// card and no more.
	PriceSearchedLandDrop bool
	// PriceRevealedLands prices a "reveal the top N, lands to your hand"
	// spell (Mulch) at the lands it is expected to find, and the first as
	// this turn's land drop at the chance it finds one (revealed_lands.go,
	// #8056). Off (the baseline and the arena's
	// `heuristic-without:PriceRevealedLands`) it keeps its proxy price.
	PriceRevealedLands bool
	// DrawsReadOwnLibrary reads the bot's expected draws off its own
	// decklist, less its own cards it can see, in place of the base rates
	// drawnLandShare, millLandShare, cheapSpellShare and uncappedSpellShare
	// (own_library.go, ADR 0247 §2, #8362). On in DefaultConfig; off (the
	// baseline and the arena's `heuristic-without:DrawsReadOwnLibrary`) the
	// constants stand.
	DrawsReadOwnLibrary bool
	// WipeReserveCountsOuts scales KeepWipeReserve by the chance that the
	// bot's next wipeOutsDraws draws find no other wipe in its library,
	// read off its own decklist (wipe_outs.go, ADR 0247 amendment 1,
	// #8470). It needs DrawsReadOwnLibrary. Off (the baseline and the
	// arena's `heuristic-without:WipeReserveCountsOuts`) the reserve is
	// the same for a deck's last wipe and for one of five.
	WipeReserveCountsOuts bool
	// WipeOutsCountHand drops the wipe reserve when the cast is not the
	// bot's last wipe: another wipe of its own deck is in its hand, or a
	// tutor that can find any card is, with a wipe still in its library
	// (wipe_outs.go, ADR 0247 amendment 2, #8588). It needs
	// WipeReserveCountsOuts. Off (the baseline and the arena's
	// `heuristic-without:WipeOutsCountHand`) only the draws are outs.
	WipeOutsCountHand bool
	// KnownLibraryCards reads the cards of its own library the bot knows
	// (a scry's, a look's), which the view shows where they lie, in place
	// of spreading them over the whole library (known_library.go, ADR 0247
	// amendment 4, #8625). It needs DrawsReadOwnLibrary. Off (the baseline
	// and the arena's `heuristic-without:KnownLibraryCards`) a land put on
	// the bottom is as likely a draw as any other.
	KnownLibraryCards bool
	// ShuffleReadsKnownTop charges a move that searches the bot's own
	// library and shuffles it (a fetch, Sakura-Tribe Elder, Cultivate,
	// Solemn Simulacrum's search) the top card the bot knows (Oracle of
	// Mul Daya, Courser of Kruphix, a scry's keep), as that card's worth as
	// the next draw less a random card's, at most a card in hand and never
	// a credit (shuffle_known_top.go, #9776, ADR 0247 §2). Off (the baseline and
	// the arena's `heuristic-without:ShuffleReadsKnownTop`) a shuffle is
	// priced as if the top were unknown.
	ShuffleReadsKnownTop bool
	// ExileTopReadsKnownTop charges an activation of the bot's own that
	// exiles the top card of its library with no way to play it (Mystic
	// Forge's "{T}, Pay 1 life: Exile the top card of your library.") the
	// top card the bot knows, as ShuffleReadsKnownTop charges a shuffle
	// (shuffle_known_top.go, #9816). Off (the baseline and the arena's
	// `heuristic-without:ExileTopReadsKnownTop`) the row is priced
	// whatever the card on top.
	ExileTopReadsKnownTop bool
	// LandsWantedReadsLibrary raises the mana sources a land is wanted up
	// to (LandsWanted, landWantedValue and drawFit) to the highest mana
	// value, at most landsWantedCap, at which the bot's own library is
	// still expected to hold landsWantedTopCards nonland cards of that
	// value or more (lands_wanted_library.go, #8666, ADR 0247 §2). It
	// needs DrawsReadOwnLibrary. Off (the baseline and the arena's
	// `heuristic-without:LandsWantedReadsLibrary`) LandsWanted stands for
	// every deck.
	LandsWantedReadsLibrary bool
	// DrawnCardsReadLibrary prices a card the bot draws by what its own
	// library still holds: the share of its next draws the model expects
	// to be lands, each worth landWantedValue rather than a card in hand,
	// against the drawnLandShare the flat Weights.Hand was written for
	// (drawn_cards_library.go, #8803, ADR 0247 §2). It needs
	// DrawsReadOwnLibrary. Off by default and in the baseline, after a
	// head to head that found no difference; `heuristic-with:
	// DrawnCardsReadLibrary` seats it. Off, every draw is worth
	// Weights.Hand.
	DrawnCardsReadLibrary bool
	// ShockPayNeedsTarget leaves out of a shockland's "pay 2 life so it
	// enters untapped?" a hand card whose spell needs a target it has none
	// of now (handCardHasNoTarget, as LandSpellNeedsTarget reads the land
	// drop, #6625) (replacement.go's untappedManaBuysSomething, #3615
	// judged36): on turn 1 Hallowed Fountain paid 2 life for Path to Exile
	// with no creature on the table, and the mana went unused. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-shockpaysblind`.
	ShockPayNeedsTarget bool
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
	// LandTradeShare charges a row that sacrifices the bot's own land to
	// destroy an opposing land that only makes mana (Strip Mine) the share
	// of the target's price that misses the other live opponents
	// (land_trade.go, #9926). Heads-up nothing changes. On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:LandTradeShare`.
	LandTradeShare bool
	// LandDropNextTurnCasts breaks a tie between untapped land drops from
	// hand by what each one casts over this turn and the next, with the
	// best other land in hand played next turn: the commander sooner,
	// then more mana value (land_next_turn.go, #8436).
	LandDropNextTurnCasts bool
	// LibraryTopLandFirst plays a land offered from the top of the bot's
	// library (Oracle of Mul Daya, Courser of Kruphix) before a land in
	// its hand, which stays for a later drop (land_library_top.go, #7989).
	// Off (BaselineConfig and `heuristic-without:LibraryTopLandFirst`)
	// the hand land's tie-breaks choose.
	LibraryTopLandFirst bool
	// LapsingLandFirst plays a land offered from exile or the graveyard
	// under a grant that lapses (impulse draws: Stella Lee, Light Up the
	// Stage) before a land in the hand, which stays for a later drop
	// (land_lapsing.go, #8327). Off (BaselineConfig and
	// `heuristic-without:LapsingLandFirst`) the hand land's tie-breaks
	// choose and the exiled land lapses.
	LapsingLandFirst bool
	// LandTwoTurnsMore lets LandDropTwoTurns play the tapped land now when
	// that order spends more over the two turns, not only as much, and
	// casts the commander a turn earlier (land_two_turns.go, #6765).
	LandTwoTurnsMore bool
	// LandTwoTurnsSpendsMore lets LandDropTwoTurns play the tapped land
	// now, commander or not, when that order spends at least
	// landTwoTurnsSpendMargin more mana value over the two turns, still
	// spends mana this turn and casts the commander no later
	// (land_two_turns.go, #8476): Glacial Fortress before the Mountain
	// that only held Pongify up, so turn 4 has white for Boss's
	// Chauffeur. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-without:LandTwoTurnsSpendsMore`.
	LandTwoTurnsSpendsMore bool
	// ReturnBounceLand prices a bounce land put back from the graveyard by
	// the tapped land it returns to hand (return_aftermath.go, #6699).
	ReturnBounceLand bool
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
	// LandLootRisksLandfall, with LandLootBeforeDrop, lets the loot go
	// before the drop beside a landfall payoff (#9991, land_loot.go): the
	// drop stays for a land the loot draws, so the payoff is lost only
	// when neither of the two cards is a land, and the loot goes first
	// when that expected loss is below the extra card. Off (BaselineConfig
	// and `heuristic-without:LandLootRisksLandfall`) any landfall payoff
	// keeps the land drop first: with Earthbender Ascension out the bot
	// played its 13th land over Lord Windgrace's +2 for two cards.
	LandLootRisksLandfall bool
	// LandLootAwaitsFetch casts a spell that searches a land into the
	// hand (Cultivate) before such a loot when the hand holds no land
	// the loot would throw (land_fetch_loot.go, #7888). Off (the
	// baseline) the loot goes first and throws a spell.
	LandLootAwaitsFetch bool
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
	// TaplandCountsDropsLeft makes a tapland idle, with two or more land
	// drops left this turn, only when no two untapped lands on offer,
	// played together, let more mana value be cast this turn than the
	// best one alone (land_two_drops.go, #9461). Off (the baseline) each
	// untapped land was judged alone: with Uro's extra drop, Temple of
	// Mystery went down while Island and Command Tower together cast
	// Oracle of Mul Daya.
	TaplandCountsDropsLeft bool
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
}

// landDefaults sets the shipped values.
func landDefaults(c *LandConfig) {
	c.OrderLandDrops = true
	c.LandDropByTurnMana = true
	c.LandDropColours = true
	c.LandDropReadsText = true
	// #8031: Bojuka Bog kept until a graveyard is worth it.
	c.HoldExileLand = true
	// #6775: a checkland's entry read off the board.
	c.CheckLandEntry = true
	// #6776: Bojuka Bog before Hallowed Fountain on an idle turn.
	c.IdleTaplandBeforeShock = true
	// #6765: the land drop priced by the plays it leaves this turn.
	c.LandDropBySpend = true
	c.LandDropTwoTurns = true
	// #6765: at most the one mana a tapped land costs.
	c.LandTwoTurnsOneMana = true
	// #6765: the same turn without paying 2 life.
	c.PainlessLandBeforeShock = true
	c.ShockTappedOnlyIfPromptTaps = true
	// #7050: a rock cast this turn pays for the spells after it.
	c.LandSpendRocks = true
	// #6765: a battle land's entry read off the bot's basics.
	c.BattleLandEntry = true
	// #8246: and a bond land's off its live opponents.
	c.BondLandEntry = true
	// #6625: a spell with no target buys the land drop nothing.
	c.LandSpellNeedsTarget = true
	c.LandValue = 8.00
	c.NetLandSwaps = true
	c.AwakenLandShare = 0.75
	c.LandColorNeed = 0.30
	c.SearchUntappedLands = true
	// #6768: a castable rock in hand is a source toward the cap.
	c.RockCoversLand = true
	c.PriceExtraLandDrops = true
	c.ExtraLandDropRecurring = 0.50
	c.PriceLandfallPayoffs = true
	c.PriceLandfallDoublers = true
	c.PriceLandfallCasts = true
	c.LandfallPayoffKinds = true
	c.LandfallQuestCounters = true
	c.PriceFetchLandfall = true
	c.SacrificeSurplusLands = true
	// #6809: Aftermath Analyst's lands, counted in the graveyard.
	c.PriceGraveyardLands = true
	c.LandReturnPayoffs = true
	// #7442: March from Velis Vel names the type of the most lands.
	c.LandTypePickCountsOwn = true
	// #7912: and Garruk's Wurms, a token for each land.
	c.PriceLandCountedTokens = true
	// #8079: and Avenger of Zendikar's enters Plants.
	c.PriceEntersLandTokens = true
	// #8239: a fetch's land is a mana source it did not have.
	c.FetchCountsItsLand = true
	// #8482: and Fabled Passage's land is untapped once it is the fourth.
	c.FetchUntapAtLands = true
	// #8492: and the Passage goes after the Wilds.
	c.FetchUntapLaterWaits = true
	// #7184: a searched shockland pays for its life, and a searched
	// basic counts next turn's casts.
	c.SearchLandFit = true
	// #7625: a land out of the graveyard, by the hand it joins.
	c.GraveyardLandsByHand = true
	// #7184: and reads the commander's colours and the lands in hand.
	c.SearchColorsAhead = true
	// #7343: and fills the colour a card is short of first.
	c.SearchFillsShortColor = true
	// #8412: and a two-land pick counts its first land for the second.
	c.SearchPickCountsEarlier = true
	// #7612: one price for a land, wherever one is picked or given up.
	c.PriceLandWorth = true
	// #7184: and next turn's unlock counts for a tapped entry too.
	c.SearchNextTurnAnyEntry = true
	// #7258: a land given up by the colours it makes.
	c.LandGiveUpColors = true
	c.CostSacrificeLandColors = true
	// judged61: keep the basics a battle land in hand needs.
	c.LandGiveUpKeepsEntry = true
	// #7184: and reads where the search puts the land.
	c.SearchReadsDest = true
	// #7184: and counts next turn's land drop from the hand.
	c.NextTurnHandLand = true
	// #7266: and reads a conditional land's entry off the board.
	c.SearchEntryByBoard = true
	// #7224: a searched fetch or bounce land is one more landfall.
	c.SearchLaterLandfall = true
	c.LandfallTeamCounters = true
	// #7442: March from Velis Vel needs a land with a nonbasic type.
	c.CastNeedsLandTypes = true
	// #9174: nor is it cast at a legend the bot controls.
	c.LandCopiesReadLegends = true
	// #7137: a land Aura's mana is priced at its whole host.
	c.WholeLandAuraBenefit = true
	// #7134: Magus of the Candelabra untaps for the mana it nets.
	c.PriceLandUntaps = true
	// #6696: a land drop that decks the bot.
	c.LandfallKeepsLibrary = true
	// #7598: unless it may find this turn's land drop.
	c.DrawFindsLandDrop = true
	// #7147: a searched bounce land gives back a land drop.
	c.SearchBounceLand = true
	// #7260: Copy Land takes the blue source, not a fifth Forest.
	c.PriceCopiedLand = true
	// #7015: and for its own land search, a fetch land cracked first.
	c.CastWaitsForOwnLandSearch = true
	// #6787: the land drop before a hold.
	c.LandBeforeHold = true
	// #6903: the fetch before the casts.
	c.FetchBeforeCasts = true
	// #6902: the land drop before an X spell.
	c.LandBeforeX = true
	// #8642: and before a cast that would sacrifice a Treasure.
	c.LandBeforeOneShotMana = true
	// #6765: Silent Clearing's draw once its mana is spare.
	c.CashSpareDrawLands = true
	// #6655, #6625: ramp first on turns 2 and 3.
	c.RampFirstEarly = true
	// #6655: and before a crewless Vehicle or removal at a trinket.
	c.RampFirstMinor = true
	// #8049: and on turn 1, beside a turn-1 Sol Ring.
	c.RampFirstRoundOne = true
	// #10347: and a creature that sacrifices itself for a land.
	c.RampFirstLandCreature = true
	// #9040: and before a draw spell that makes no body.
	c.RampFirstBeforeDraws = true
	// #6765: a landfall payoff before the land drop.
	c.LandfallPayoffFirst = true
	// #8300: and a landfall row's added combat (Moraug).
	c.LandfallCombatPayoffFirst = true
	c.LandfallCombatHoldsLand = true
	c.LandfallCombatPricesLands = true
	c.LandfallPayoffBeforeRamp = true
	// #7654: a draw for the land drop that pays for the other cast.
	c.DrawForLandFirst = true
	c.LandfallPayoffBySpend = true
	// #7379: the best-priced cast goes before the land it pays on.
	c.LandfallPayoffBestCast = true
	// #9041: and when the land unlocks only cheaper-priced casts.
	c.LandfallBestCastPricesUnlocked = true
	// #9041: and never at the cost of the best-priced cast.
	c.LandfallPayoffKeepsBestCast = true
	// #7995: the payoff whose landfall mana spends the most goes first.
	c.LandfallPayoffMostSpend = true
	// #7995: and a kicked cast is part of that spend.
	c.LandfallSpendCountsKicks = true
	c.PriceSearchedLandDrop = true
	c.PriceRevealedLands = true
	// #8362: expected draws from the bot's own decklist (ADR 0247).
	c.DrawsReadOwnLibrary = true
	// #8470: a wipe spent costs less with more wipes left to draw.
	c.WipeReserveCountsOuts = true
	// #8588: and costs nothing when a second wipe, or a tutor for one, is
	// in hand.
	c.WipeOutsCountHand = true
	c.KnownLibraryCards = true
	// #9776: a shuffle gives up the known top card.
	c.ShuffleReadsKnownTop = true
	// #9816: so does exiling it (Mystic Forge).
	c.ExileTopReadsKnownTop = true
	// #8666: a land stays wanted while the library holds the top end.
	c.LandsWantedReadsLibrary = true
	// #8803: off. Pricing a draw by the lands the library still holds
	// changed no result over 480 games (docs/bot-measurements/
	// 8803-drawn-cards-read-the-library.md).
	c.DrawnCardsReadLibrary = false
	// judged36: a shockland's life buys only a spell that can be cast.
	c.ShockPayNeedsTarget = true
	// #6764: a put land by the subtype payoffs it triggers.
	c.PutSeesLandSubtype = true
	// #6764: the next draw is a land drop over a card it can't cast.
	c.LandOnTopOfUncastable = true
	// #6765: which land (land_choice.go).
	c.LandDropXSinks = true
	c.LandDropUnlockFirst = true
	c.LandDropSubtypePays = true
	c.IdleBounceLand = true
	c.LandDropSpareAbility = true
	// #8436: the untapped land that casts the commander next turn.
	c.LandDropNextTurnCasts = true
	// #7989: the land on top of the library before the one in hand.
	c.LibraryTopLandFirst = true
	c.LapsingLandFirst = true
	c.LandTwoTurnsMore = true
	c.TaplandCountsDropsLeft = true
	// #8476: and when it spends two more, commander or not.
	c.LandTwoTurnsSpendsMore = true
	c.ReturnBounceLand = true
	// #7652: a spare land goes to the loot that draws two for it.
	c.CreditLandLoot = true
	c.LandLootBeforeDrop = true
	// #9991: and beside a landfall payoff, when a land drawn likely keeps it.
	c.LandLootRisksLandfall = true
	// #7888: Cultivate before Windgrace's +2.
	c.LandLootAwaitsFetch = true
	// #6764: a dredged Life from the Loam brings lands back.
	c.DredgeCountsReturnedLands = true
	// #6764: the land drop still to come pays for a card cast this turn.
	c.CastPickCountsLandDrop = true
	// #7684: Omnath, Locus of Rage's landfall makes a 5/5.
	c.PriceLandfallTokenBodies = true
	// #7684: the land does not grow a wipe into the bot's own creature.
	c.LandBeforeXPricesX = true
	// #9587: Evolution Sage's landfall proliferate.
	c.LandfallProliferate = true
	// #9926: a land for an opposing land, at a table of several.
	c.LandTradeShare = true
}

// landBaseline turns off what BaselineConfig leaves out.
func landBaseline(c *LandConfig) {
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
	c.ShockTappedOnlyIfPromptTaps = false
	c.LandSpendRocks = false
	c.BattleLandEntry = false
	c.BondLandEntry = false
	c.LandSpellNeedsTarget = false
	// #2469: a land swap priced by what it nets.
	c.NetLandSwaps = false
	// ADR 0135 §3: awaken, priced at nothing before it.
	c.AwakenLandShare = 0
	// #2677 and #2691: land searches by colour, discards by distance.
	c.LandColorNeed = 0
	c.SearchUntappedLands = false
	c.PriceExtraLandDrops = false
	c.ExtraLandDropRecurring = 0
	// #3072: landfall payoffs.
	c.PriceLandfallPayoffs = false
	// #3146: landfall doublers, payoff casts and fetch lands.
	c.PriceLandfallDoublers = false
	c.PriceLandfallCasts = false
	c.LandfallPayoffKinds = false
	c.LandfallQuestCounters = false
	c.PriceFetchLandfall = false
	c.FetchCountsItsLand = false
	c.FetchUntapAtLands = false
	c.FetchUntapLaterWaits = false
	c.SacrificeSurplusLands = false
	c.PriceGraveyardLands = false
	c.LandReturnPayoffs = false
	c.RockCoversLand = false
	c.LandTypePickCountsOwn = false
	c.PriceLandCountedTokens = false
	c.PriceEntersLandTokens = false
	c.SearchLandFit = false
	c.GraveyardLandsByHand = false
	c.SearchColorsAhead = false
	c.SearchFillsShortColor = false
	c.SearchPickCountsEarlier = false
	c.PriceLandWorth = false
	c.SearchNextTurnAnyEntry = false
	c.LandGiveUpColors = false
	c.LandGiveUpKeepsEntry = false
	c.CostSacrificeLandColors = false
	c.SearchReadsDest = false
	c.NextTurnHandLand = false
	c.SearchEntryByBoard = false
	c.SearchLaterLandfall = false
	c.LandfallTeamCounters = false
	c.CastNeedsLandTypes = false
	c.LandCopiesReadLegends = false
	c.WholeLandAuraBenefit = false
	c.PriceLandUntaps = false
	c.LandfallKeepsLibrary = false
	c.DrawFindsLandDrop = false
	c.SearchBounceLand = false
	c.PriceCopiedLand = false
	c.CastWaitsForOwnLandSearch = false
	c.LandBeforeHold = false
	c.FetchBeforeCasts = false
	c.LandBeforeX = false
	c.LandBeforeOneShotMana = false
	c.RampFirstEarly = false
	c.RampFirstMinor = false
	c.RampFirstRoundOne = false
	c.RampFirstLandCreature = false
	c.RampFirstBeforeDraws = false
	c.LandfallPayoffFirst = false
	c.LandfallCombatPayoffFirst = false
	c.LandfallCombatHoldsLand = false
	c.LandfallCombatPricesLands = false
	c.LandfallPayoffBeforeRamp = false
	c.DrawForLandFirst = false
	c.LandfallPayoffBySpend = false
	c.LandfallPayoffBestCast = false
	c.LandfallBestCastPricesUnlocked = false
	c.LandfallPayoffKeepsBestCast = false
	c.LandfallPayoffMostSpend = false
	c.LandfallSpendCountsKicks = false
	c.CashSpareDrawLands = false
	c.PriceSearchedLandDrop = false
	c.PriceRevealedLands = false
	c.DrawsReadOwnLibrary = false
	c.WipeReserveCountsOuts = false
	c.WipeOutsCountHand = false
	c.KnownLibraryCards = false
	c.ShuffleReadsKnownTop = false
	c.ExileTopReadsKnownTop = false
	c.LandsWantedReadsLibrary = false
	c.DrawnCardsReadLibrary = false
	c.ShockPayNeedsTarget = false
	c.PutSeesLandSubtype = false
	c.LandOnTopOfUncastable = false
	c.LandDropXSinks = false
	c.LandDropUnlockFirst = false
	c.LandDropSubtypePays = false
	c.IdleBounceLand = false
	c.LandDropSpareAbility = false
	c.LibraryTopLandFirst = false
	c.LapsingLandFirst = false
	c.LandTwoTurnsMore = false
	c.TaplandCountsDropsLeft = false
	c.LandTwoTurnsSpendsMore = false
	c.ReturnBounceLand = false
	c.CreditLandLoot = false
	c.LandLootBeforeDrop = false
	c.LandLootRisksLandfall = false
	c.LandLootAwaitsFetch = false
	c.DredgeCountsReturnedLands = false
	c.CastPickCountsLandDrop = false
	c.PriceLandfallTokenBodies = false
	c.LandBeforeXPricesX = false
	c.LandfallProliferate = false
	c.LandTradeShare = false
}
