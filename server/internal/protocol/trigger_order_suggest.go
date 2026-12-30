package protocol

import (
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_suggest.go — the order a "trigger_order" prompt (CR
// 603.3b) suggests, and the rules the bot orders its own batches by
// (#6676, #6689).
//
// The rules came first as the heuristic's (aiseat/heuristic,
// trigger_order.go, PR #6683). They read only what the view carries, so
// they live here: the heuristic prices an ordering with them, and the
// view pre-sorts a player's prompt with them
// (stampTriggerOrderSuggestions), so the order the player sees first is
// the one the bot would pick and one click accepts it.
//
// Each trigger is read from its source's ability row (matched by label,
// for the declared purpose), its label ("Tatyova — gain 1 life and draw a
// card (landfall)") and the printed effect clause after its condition
// when the view carries one, without the abilities it quotes (#6751). An ordering is priced by the pairs it puts
// the right way round:
//
//   - a token or creature maker before what counts the board or pumps
//     the team until end of turn (the new bodies are counted or pumped);
//   - +1/+1 counters before what reads a creature's power, and before
//     what proliferates or doubles them or counts the creatures with one
//     (#6863; evolve is a counter maker);
//   - a proliferate before a doubling of +1/+1 counters (#7095,
//     Evolution Sage before Mossborn Hydra): the doubling doubles the
//     counter the proliferate adds;
//   - a draw before a discard ("you may discard", a loot's second half)
//     and before "put a land from your hand" or "put a creature card from
//     your hand onto the battlefield" (the new card may be one), and such
//     a put is itself a creature maker (#6864); but with an empty hand,
//     "draw a card if you have no cards in hand" goes before another
//     draw (#7661, Flubs, the Fool);
//   - a scry or surveil before a draw (the draw takes the kept card), and
//     "reveal the top card of your library and put it into your hand" is
//     a draw (#6864);
//   - life gain before life the controller loses or damage dealt to
//     them, by far when the loss would otherwise take them to 0, and
//     before what reads their life total; but a check that they have N
//     or less life, or a reset of that total, goes before the gain
//     (#7658: Second Chance, Form of the Dragon);
//   - what destroys or sacrifices before what counts the creatures that
//     died this turn;
//   - a trigger that copies its controller's other triggered abilities
//     before the ones it would copy (#6862, Ulalek, Fused Atrocity);
//   - an untap (Amulet of Vigor's "untap it") before a bounce land's
//     "return a land you control to its owner's hand": the land untaps
//     first, its controller may tap it for mana while the return waits,
//     and may then return it (#6962);
//   - a pump until end of turn ("it gets +2/+2", Trail of Mystery)
//     before what reads power, and a fight reads power (Temur War
//     Shaman: the face-up creature fights with the +2/+2) (#6963).
//     Neither power rule fires when the counter or pump lands only on
//     its own source and the reader reads only its own source's power,
//     from another source (#7045);
//   - counters or a pump before a pump of "each creature you control
//     with power 4 or greater" (Goreclaw, Terror of Qal Sisma), whose
//     set is fixed as it resolves (#7044);
//   - a land put onto the battlefield (Lumra's returned lands, Solemn
//     Simulacrum's basic) before what counts the lands its controller
//     controls (Avenger of Zendikar's Plants) (#7044);
//   - a mill or a sacrifice before what counts the cards or card types
//     in a graveyard, and an optional exile of a dying card (Mimic Vat)
//     before that card's own "put it on the bottom of its owner's
//     library" (#6964). A surveil goes before a self-mill's "twenty or
//     more cards in your graveyard" (Cemetery Tampering) only when its
//     cards are what bring the graveyard there; otherwise the mill goes
//     first, as the cards a surveil keeps on top are what it takes.
//   - energy ("you get {E}{E}") before what pays energy ("you may pay
//     {E}{E}") or reads how much its controller has ("the amount of {E}
//     you have"), #6942: Satya, Aetherflux Genius before Razorfield
//     Ripper, Filigree Racer and Aetherstorm Roc.
//   - mana or a mana token (a Treasure, Gold or Powerstone, an Eldrazi
//     Spawn or Scion, "add {R}")
//     before its controller's "you may pay {N}" (#7491: Ramirez
//     DePietro's Treasures before Emperor Mihail II's "you may pay {1}").
//   - a manifest, a manifest dread or a cloak before what turns a
//     face-down creature its controller controls face up as it
//     resolves (#7067: Curator Beastie's manifest dread before Ugin's
//     Mastery): the new face-down creature is one more it may choose.
//   - an optional take of a dying card (Mimic Vat) before another
//     trigger's plain exile of it (#7100, Patron of the Vein), whose
//     other effects do not depend on the exile;
//   - another trigger's return of a dying card to the battlefield
//     (Athreos, Shroud-Veiled) before a mandatory exile or move of that
//     card (Mari, the Killing Quill's hit counter, Patron of the Vein,
//     Murderous Rider's own "put it on the bottom"), #10173: once the
//     card is gone the return finds nothing (CR 400.7);
//   - a +1/+1 counter put on the creature that entered (a graft) before
//     what reads that creature's toughness or power as it resolves
//     (#7101: Pantlaza, Sun-Favored's discover X, Trostani), and
//     evolve's comparison of that creature with its own (#7157);
//   - the entering creature's own counters on itself (Whiptongue Hydra)
//     before evolve's comparison with it (#10175);
//   - a permanent card put onto the battlefield, or a token copy of one,
//     before what counts its controller's devotion (#7096: Metamorphosis
//     Fanatic's reanimation before Gray Merchant of Asphodel's drain).
//   - a +1/+1 counter on a creature the trigger's controller controls
//     before damage dealt to each creature (#7103, owner decision: evolve
//     before Raging Swordtooth's 1 damage to each other creature). A
//     counter aimed at a target, which may be another player's creature,
//     keeps its place.
//
// A power rule leaves a pair alone when the counters are on a token the
// trigger creates and the other reads only creatures already set (#7180:
// Printlifter Ooze and Temur War Shaman's fight), and a count of
// attacking creatures misses tokens that don't enter attacking (#7181:
// Orochi Soul-Reaver's manifest and Drana).
//
// On combat damage, a count of an opponent's hand (Sword of War and
// Peace's damage) goes before that player's discard (Sword of Feast and
// Famine), and a draw before a count of its controller's hand (War and
// Peace's life gain), both counted as they resolve (trig60).
//
// A loss of a share of a life total that includes the controller goes
// before that player's life gain unless the share is lethal (#7197: Dire
// Fleet Ravager after Lamentation). A feeder of only another player's
// graveyard misses a count of the controller's own, and reminder text is
// no sacrifice (#7198: annihilator and Demolisher Spawn, Jadar and
// Fandaniel). A manifest makes a creature (#7199: Curator Beastie before
// Salvation Colossus).
//
// A loss of half an opponent's life goes before a fixed loss that may
// reach that opponent (#7232: Shredder, Shadow Master before Yuriko and
// Massacre Wurm), and a sacrifice of tokens only feeds no graveyard
// (#7233: Satya, Aetherflux Genius and Winter). A creature card returned
// to the battlefield makes a creature (#7250: Valkyrie's Call before Sally
// Pride's counters), and its "with a +1/+1 counter on it" reads none.
// Damage dealt to each creature goes before a trigger that puts its
// controller's creature onto the battlefield (#7159, owner decision:
// Kozilek's Return before Artisan of Kozilek's reanimation); a maker of
// another player's creature or a token copy keeps its place, and Benthic
// Anomaly's copy summed from opponents' creatures goes before the damage
// (#8704: the damage first kills what it would total). The same
// decision covers its controller's own "destroy all" and "destroy each"
// (#7674, owner decision of 2026-12-23: Novablast Wurm before Razorkin
// Hordecaller's Gremlin), not a sweep that exiles, returns, shrinks or
// makes players sacrifice.
//
// A doubling of power, "double the power of target creature you control"
// or "double Tifa Lockhart's power", reads the power it doubles (CR
// 701.10b), so counters and pumps go before it (#8150: Bristly Bill
// before Mightform Harmonizer, Ouroboroid before Neyith of the Dire Hunt).
//
// On an attack, tokens that enter tapped and attacking (Hero of
// Bladehold's Soldiers, Adeline's Humans, myriad's copies) go before battle
// cry's "each other attacking creature gets +1/+0", which pumps the
// attackers there as it resolves, and battle cry and exalted go before
// Krenko, Tin Street Kingpin's "tokens equal to Krenko's power" (trig60).
// A token copy that enters attacking is a creature's whatever names it:
// myriad's current "token copy that's tapped and attacking" and Shredder,
// Shadow Master's copy of Shredder; and Sovereign Okinec Ahau's "power
// greater than that creature's base power" is a power read, so team
// pumps go before it (trig133, #9868).
//
// A draw goes before a cumulative upkeep whose decline exiles its
// controller's library (#9312: Phyrexian Arena before Thought Lash), so
// the draw doesn't find the library already gone (CR 704.5b).
//
// None of it changes what a trigger does, only which resolves first, and
// a suggestion is display: the answer is validated as any other order.

// TriggerTraits is what one pending trigger does and reads, for ordering.
type TriggerTraits struct {
	// StarWins is, at a Star table, a trigger that can take out a player
	// whose leaving gives its controller both enemies out, which ends the
	// game with its controller the winner (ADR 0252 §3, #9686).
	// StarHandsWin is one that can take out a player whose leaving gives
	// another player still in the game both enemies out: that player
	// wins. Read from the prompt's takes_out and the seats' star_enemies
	// (StarDepartureTraits), not from the trigger's text.
	StarWins       bool
	StarHandsWin   bool
	MakesTokens    bool
	MakesCreatures bool
	MakesCounters  bool
	CountsBoard    bool
	// CountsCreatures narrows CountsBoard to creatures (#6799): "for
	// each attacking creature" counts no Treasure.
	CountsCreatures bool
	// CountsSubtype narrows it further to one creature type, "a +1/+1
	// counter on each Vampire you control" (#6766), and Creates is what
	// a maker's text says it creates, so only a Vampire maker comes
	// first.
	CountsSubtype string
	Creates       string
	ReadsPower    bool
	// ReadsCounters is a trigger whose result grows with the +1/+1
	// counters already there (#6863): proliferate, "double the +1/+1
	// counters", "for each creature … with a +1/+1 counter".
	ReadsCounters bool
	Draws         bool
	Discards      bool
	// CountsDiscardedThisTurn is a trigger whose result grows with the
	// cards its controller has discarded this turn: Astonishing
	// Spider-Man's "draw a card for each card you've discarded this
	// turn" (#9904). Any discard of their own goes before it, Amber
	// Gristle O'Maul's whole hand included.
	CountsDiscardedThisTurn bool
	// DiscardsHand is a discard of its controller's whole hand: "discard
	// your hand" (Manabond, Ox of Agonas, Smellerbee), "discard all the
	// cards in your hand" (Book Devourer), "each player discards their
	// hand" (Sire of Insanity). A card drawn before it is discarded with
	// the rest, and a discard of one chosen card before it takes a card
	// that was going anyway (#7453). A discard that counts what it
	// discarded ("for each card discarded this way", Malfegor) is not
	// one: a draw first is a bigger count. Nor is one that draws "that
	// many" back (Book Devourer, Forgotten Creation). RefillsHand is
	// such a refill ("draw that many cards", Mindmoil's "put your hand
	// on the bottom … then draw that many"): a hand discarded before it
	// is refilled just the same, so it keeps its place.
	DiscardsHand bool
	RefillsHand  bool
	// DrawsOnEmptyHand is a draw its controller gets only with no cards
	// in hand as it resolves (Flubs, the Fool, Academy at Tolaria West),
	// #7661. HandEmpty is whether their hand is empty as the batch is
	// ordered: like Graveyard, the caller fills it from the view.
	DrawsOnEmptyHand bool
	HandEmpty        bool
	// DiscardsForNothing is a discard its controller must make that
	// gives nothing for the card: Rotting Regisaur's "discard a card",
	// Ultimate Green Goblin's "discard a card, then create a Treasure
	// token" (trig135). With an empty hand it discards nothing, so a draw
	// before it only gives it a card. A discard its controller may
	// decline, one that reads what it discarded ("If you discard a
	// creature card this way", Aether Rift), and one that draws too (a
	// loot, Shadow of the Goblin's "If you do, draw a card") are not one.
	DiscardsForNothing bool
	// EachUpkeepDiscard is "at the beginning of each player's upkeep,
	// that player discards a card" (Necrogoyf, Necrogen Mists, Bottomless
	// Pit), read as OpponentDiscards until OnOwnUpkeep says the upkeep is
	// its controller's (#9895).
	EachUpkeepDiscard bool
	// CountsOwnHand is an amount its controller's hand sets as the
	// trigger resolves (CR 608.2h), "you gain 1 life for each card in
	// your hand" (Sword of War and Peace), so a draw first adds to it.
	// CountsOpponentHand is one another player's hand sets, "damage to
	// that player equal to the number of cards in their hand", and
	// OpponentDiscards a discard by such a player, "that player discards
	// a card" (Sword of Feast and Famine), which first takes one from
	// the count (trig60).
	CountsOwnHand      bool
	CountsOpponentHand bool
	OpponentDiscards   bool
	LandFromHand       bool
	Filters            bool
	GainsLife          int
	LosesLife          int
	// LosesLifeShare is the denominator of a share of its controller's
	// life total the trigger takes, "each player loses a third of their
	// life, rounded up" (3), "you lose half your life, rounded up" (2),
	// #7197. Such a loss is not counted in LosesLife.
	LosesLifeShare int
	// HalvesOpponentsLife is a loss of half a player's life, rounded up,
	// that never reaches its controller: "that player" after "deals
	// combat damage to a player" (Shredder, Shadow Master; the row's
	// halves_life), "each opponent", "target opponent". OpponentsLose is
	// a fixed loss of life or damage that may reach an opponent: "each
	// opponent loses life equal to …" (Yuriko), Massacre Wurm's "that
	// player loses 2 life", "3 damage to each opponent". A fixed loss
	// before the halving only shrinks the share (#7232).
	HalvesOpponentsLife bool
	OpponentsLose       bool
	ReadsLife           bool
	// LowLifeCeiling is the N of a check its controller passes only at N
	// or less life (Second Chance's "if you have 5 or less life", 0 for
	// none), and ResetsLife a life total set whatever it was (Form of the
	// Dragon's "your life total becomes 5"). A gain first fails the one
	// and is wasted on the other, so neither is a ReadsLife (#7658).
	LowLifeCeiling int
	ResetsLife     bool
	CausesDeaths   bool
	CountsDeaths   bool
	// CopiesTriggers is a trigger that copies its controller's other
	// triggered abilities on the stack as it resolves (#6862, Ulalek,
	// Fused Atrocity): it copies only what has not resolved yet.
	CopiesTriggers bool
	// Proliferates is a proliferate, and DoublesCounters a doubling of
	// +1/+1 counters (Mossborn Hydra, Kalonian Hydra), #7095. Both read
	// the counters already there (ReadsCounters); a proliferate first
	// adds one that the doubling then doubles.
	Proliferates    bool
	DoublesCounters bool
	// Untaps is a trigger that untaps a permanent of its controller's
	// (Amulet of Vigor's "untap it"), and ReturnsLand a bounce land's
	// "return a land you control to its owner's hand" (#6962).
	Untaps      bool
	ReturnsLand bool
	// Pumps is a trigger that gives a creature +N/+N, or +X/+0, until
	// end of turn (#6963): what reads power reads it once it resolves.
	Pumps bool
	// FeedsGraveyard is a trigger that only adds cards to graveyards
	// (#6964): a mill, or what destroys or sacrifices (an annihilator, an
	// edict). A surveil is not one: it may put nothing there, and the
	// cards it keeps on top are what a later mill takes.
	FeedsGraveyard bool
	// CountsGraveyard is a trigger whose result reads how many cards, or
	// card types, are in a graveyard (#6964): Altar of the Goyf's "card
	// types among cards in all graveyards", Cemetery Tampering's "twenty
	// or more cards in your graveyard", and Winter, Cynical
	// Opportunist's pick of cards "from your graveyard with four or more
	// card types among them" (#7043).
	CountsGraveyard bool
	// FeedsOthersGraveyard is a feeder whose cards go only to other
	// players' graveyards: annihilator's "defending player sacrifices",
	// an opponent's edict or mill. CountsOwnGraveyard is a count of its
	// controller's graveyard alone, "card types among cards in your
	// graveyard" (Demolisher Spawn's delirium), which such a feeder
	// misses (#7198).
	FeedsOthersGraveyard bool
	CountsOwnGraveyard   bool
	// TakesDyingCard is an optional take of the card that died (#6964):
	// Mimic Vat's "you may exile that card. If you do, …".
	TakesDyingCard bool
	// MovesDyingCard is a dying card's own move out of the graveyard
	// (#6964): Murderous Rider's "put it on the bottom of its owner's
	// library".
	MovesDyingCard bool
	// ExilesDyingCard is another trigger's plain exile of the card that
	// died (#7100): Patron of the Vein's "dies, exile it and put a +1/+1
	// counter on each Vampire you control", whose counters do not depend
	// on the exile. Mari, the Killing Quill's "exile it with a hit
	// counter on it" is worth something to its controller, so it is not
	// one.
	ExilesDyingCard bool
	// OpponentsDyingCard is a take, exile or move of a card only an
	// opponent's creature left (Patron of the Vein's "a creature an
	// opponent controls dies"), and ExilesItself a trigger that exiles
	// its own card from the graveyard (Skyfisher Spider's "if you do,
	// exile this card"), trig50.
	OpponentsDyingCard, ExilesItself bool
	// ReturnsDyingSelf is a dying card's own return out of the graveyard
	// (trig105): undying's and persist's "return <name>", and "when this
	// creature dies, return it to the battlefield" (Enduring Curiosity,
	// Otherworldly Escort, Ashcloud Phoenix). A count of that graveyard
	// resolving after it counts one card fewer.
	ReturnsDyingSelf bool
	// ReturnsDyingCard is another trigger's return of the card that died
	// to the battlefield (trig170): Athreos, Shroud-Veiled's "dies or is
	// put into exile, return that card to the battlefield under your
	// control", Valkyrie's Call's "return that card to the battlefield".
	ReturnsDyingCard bool
	// CastsFound is a trigger that casts the card it finds as it
	// resolves (discover, cascade), and CountsSpellsCast one that counts
	// the spells its controller has cast this turn as it resolves
	// (Murmuration's "for each spell you've cast this turn"), trig105.
	CastsFound, CountsSpellsCast bool
	// CountersOnEntering is a trigger that puts a +1/+1 counter on the
	// creature whose entering triggered it (Llanowar Reborn's graft,
	// "move a +1/+1 counter from this land onto it"; The Great Henge),
	// and ReadsEnteringSize one that reads that creature's toughness or
	// power as it resolves (Pantlaza, Sun-Favored's discover X,
	// Trostani's life gain), #7101. It is kept apart from the power rules:
	// evolve's counter and Marauding Raptor's +2/+0 land on another
	// creature, so they change nothing Pantlaza reads.
	CountersOnEntering bool
	ReadsEnteringSize  bool
	// MakesEnergy is a trigger that gives its controller energy ("you
	// get {E}{E}"), SpendsEnergy one that pays it ("you may pay {E}{E}",
	// Blaster Hulk's "pay eight {E}"), and CountsEnergy one whose result
	// grows with the amount they have (#6942, #7068). Razorfield Ripper
	// makes and counts: its +X/+X counts the {E} it has just given.
	MakesEnergy  bool
	SpendsEnergy bool
	CountsEnergy bool
	// MakesMana is a trigger that gives its controller mana or a mana
	// token as it resolves ("create two Treasure tokens", a Gold or
	// Powerstone token, an Eldrazi Spawn or Scion, "add {R}"), and PaysMana one that asks them to
	// pay mana ("you may pay {1}. If you do, …"; not {E} or life), #7491.
	// MakerLosesLife and PaysLife keep a maker that costs life (Ramirez
	// DePietro's "you lose 2 life and create two Treasure tokens") in its
	// place before a payment that also takes life.
	MakesMana      bool
	PaysMana       bool
	MakerLosesLife bool
	PaysLife       bool
	// MakesHitCounter is a trigger that exiles a card with a hit counter on
	// it or puts one there (Mari, the Killing Quill's "exile it with a hit
	// counter on it", Etrata, the Silencer), and SpendsHitCounter one that
	// removes a hit counter from a card in exile (the ability Mari gives her
	// Assassins, Mercenaries and Rogues: "you may remove a hit counter from a
	// card that player owns in exile. If you do, draw a card and create two
	// Treasure tokens"), #7474.
	MakesHitCounter  bool
	SpendsHitCounter bool
	// ReadsPowerAtLeast is a pump of "each creature you control with
	// power N or greater" (#7044, Goreclaw, Terror of Qal Sisma): a
	// counter or a pump first can bring another creature into it. It is
	// kept apart from ReadsPower so Goreclaw's own +1/+1 still goes
	// before a fight.
	ReadsPowerAtLeast bool
	// PutsLands is a trigger that puts land cards onto the battlefield
	// (Lumra, Solemn Simulacrum), and CountsLands one whose result
	// counts the lands its controller controls (Avenger of Zendikar),
	// #7044.
	PutsLands   bool
	CountsLands bool
	// Source is the trigger's source object (the view's
	// source_card_id). BoostsSelf is a trigger whose every +1/+1 counter
	// and pump lands on its source ("put a +1/+1 counter on this
	// creature", Marauding Raptor's "this creature gets +2/+0"), and
	// ReadsOwnPower one whose only read of a power its controller's
	// creatures have is its source's ("this creature deals damage equal
	// to its power", "it fights target creature you don't control").
	// A counter or a pump on one source then misses a power read on
	// another, and the power rules leave the pair alone (#7045).
	Source        string
	BoostsSelf    bool
	ReadsOwnPower bool
	// SourceName is the source's name as the label begins with it
	// ("End-Raze Forerunners — …"), lower-cased. EvolvesFor is the
	// creature an evolve trigger compares its source with ("Evolve —
	// End-Raze Forerunners entered"), and BoostsOthers a pump or +1/+1
	// counters on each other creature its controller controls, sparing
	// its source ("other creatures you control get +2/+2"). Such a boost
	// from the creature that entered raises the evolving creature but not
	// the one it is compared with (#7376).
	SourceName   string
	EvolvesFor   string
	BoostsOthers bool
	// Surveils is a surveil's N, MillsSelf a trigger's "mill N cards"
	// of its controller's own library, and GraveyardAtLeast a check of
	// "N or more cards in your graveyard" (#6964: Aminatou's surveil 2
	// with Cemetery Tampering). Graveyard is the number of cards in the
	// controller's graveyard as the batch is ordered: TriggerTraitsOf
	// does not read it, the caller fills it from the view.
	Surveils         int
	MillsSelf        int
	GraveyardAtLeast int
	Graveyard        int
	// MakesFaceDown is a trigger that puts a face-down permanent onto
	// the battlefield (manifest, manifest dread, cloak), and
	// TurnsFaceUp one that turns a face-down permanent its controller
	// controls face up, chosen as it resolves rather than targeted
	// (Ugin's Mastery), #7067.
	MakesFaceDown bool
	TurnsFaceUp   bool
	// PutsPermanentCard is a trigger that puts a permanent card onto
	// the battlefield (Metamorphosis Fanatic's "return up to one target
	// creature card from your graveyard to the battlefield", Kodama of
	// the East Tree's put from the hand) or creates a token copy of one,
	// and ReadsDevotion one whose result counts its controller's
	// devotion as it resolves (Gray Merchant of Asphodel's "where X is
	// your devotion to black"), #7096. Devotion counts the mana symbols
	// in the mana costs of the permanents its controller controls (CR
	// 700.5), so a card put onto the battlefield first can only add to
	// it. A plain token has no mana cost and adds nothing; a token copy
	// copies the mana cost (CR 707.2).
	PutsPermanentCard bool
	ReadsDevotion     bool
	// CountersOnOwn is a +1/+1 counter maker whose counters land only
	// on creatures its controller controls: evolve, a counter on its
	// source, "on each creature you control", "on target creature you
	// control", or on the creature that entered when only "a creature
	// you control" triggers it. A counter on "target creature" may go
	// on another player's creature, so it is not one (#7103).
	// DamagesEachCreature is damage dealt to each creature, or each
	// other creature (SparesSource), that may reach its controller's
	// own: "deals 1 damage to each other creature" (Raging Swordtooth),
	// not "each creature your opponents control".
	CountersOnOwn       bool
	DamagesEachCreature bool
	SparesSource        bool
	// DamagesOwnEntering is damage dealt to the creature whose entry
	// triggered it, when only a creature its controller controls
	// triggers it: Marauding Raptor's "Whenever another creature you
	// control enters, this creature deals 2 damage to it" (trig116).
	// CountersReachEntering is a +1/+1 counter maker whose counters
	// reach every creature its controller controls, or the one that
	// entered: Cathars' Crusade's "on each creature you control",
	// graft's and The Great Henge's "on it". A counter on its source or
	// on a target is not one.
	DamagesOwnEntering    bool
	CountersReachEntering bool
	// CountersOnNewToken is a +1/+1 counter maker whose every counter
	// is on a token it creates (Printlifter Ooze's "the token enters
	// with X +1/+1 counters on it"), and ReadsBoardPower a power read
	// that can reach a creature entering later ("the greatest power
	// among creatures you control"). A fight, "its power" and "that
	// creature's power" read creatures set before the batch resolves:
	// the source, the object that triggered it, a target chosen as it
	// went on the stack (CR 603.3d). The token's counters miss those
	// (#7180, #7158's seed 160235 batch).
	CountersOnNewToken bool
	ReadsBoardPower    bool
	// CountsAttacking narrows CountsCreatures to attacking creatures
	// ("a +1/+1 counter on each attacking creature you control"), and
	// MakesAttackers is a maker whose tokens enter attacking ("tapped
	// and attacking"). A permanent put onto the battlefield is
	// attacking only when its effect says so (CR 508.4), so a Treasure
	// or a manifest made in combat is not counted (#7181, #7158's seed
	// 160337 batch).
	CountsAttacking bool
	MakesAttackers  bool
	// AttacksOthers is a maker whose tokens enter attacking players the
	// declared attack didn't reach (myriad's "each opponent other than
	// defending player", Shredder's "for each other opponent", Adeline's
	// "for each opponent"), and CountsAttackedPlayers reads the players
	// being attacked as it resolves (Apothecary White's "a Food token
	// for each player being attacked", Dimir Strandcatcher's surveil):
	// a creature put onto the battlefield attacking a player attacks
	// that player (CR 508.4), so the maker first is a bigger count
	// (trig133, #9868).
	AttacksOthers         bool
	CountsAttackedPlayers bool
	// PumpsOwnToughness is a pump until end of turn that raises
	// toughness and lands only on creatures its controller controls:
	// "other attacking creatures you control with flying get +2/+2"
	// (Steel-Plume Marshal), "target creature you control gets +1/+1",
	// "this creature gets +2/+2". A +X/+0 or a pump of "target creature"
	// is not one. Like a +1/+1 counter on your creature (#7103), it goes
	// before damage to each creature (#7267).
	PumpsOwnToughness bool
	// TakesFromOwnGraveyard is a trigger that takes a card out of its
	// controller's graveyard: "return target creature card from your
	// graveyard to the battlefield" (Archpriest of Shadows), "… to your
	// hand", "exile … from your graveyard". A count of that graveyard
	// resolving after it counts one card fewer (#7268).
	TakesFromOwnGraveyard bool
	// MakesOwnCreature is a creature maker whose new creature enters
	// under its controller's control: a creature token it creates, a
	// reanimation ("return target creature card from your graveyard to
	// the battlefield", Artisan of Kozilek), a put from its hand, a
	// manifest. A maker of another player's creature ("target opponent
	// creates"), a return under its owner's control from any graveyard,
	// and a copy of a creature already there (Benthic Anomaly, whose
	// copy reads the creatures a sweep may kill first) are not one. It
	// goes after damage dealt to each creature (#7159).
	MakesOwnCreature bool
	// CopiesChosenTotal is Benthic Anomaly's "for each opponent, choose a
	// creature that player controls. Create a token that's a copy of one
	// of those creatures, except its power is equal to the total power of
	// those creatures": the creatures still there as it resolves set the
	// token's size, so it goes before its controller's damage to each
	// creature (#8704).
	CopiesChosenTotal bool
	// DestroysEach is what a "destroy all" or "destroy each" that may
	// reach its controller's own new creature destroys, "other creatures",
	// "non-dinosaur creatures", several joined with ";", or "" for none
	// (destroyedSet), #7674.
	DestroysEach string
	// MovesOwnPermanents is an exile or a return to hand of its
	// controller's own permanents as part of its effect: Day of the
	// Dragons' "exile all creatures you control", Indoctrination
	// Attendant's "return another permanent you control to its owner's
	// hand", Abdel Adrian, Gorion's Ward's "exile any number of other
	// nonland permanents you control". A destroy-all first takes those
	// permanents out of its reach, so it is not moved ahead (#7875).
	// ExilesOwnUntil narrows it to an exile of any number of them until
	// the source leaves (Abdel Adrian): choosing none is as good as the
	// destroy first, so it goes before a destroy that may hit them.
	MovesOwnPermanents bool
	ExilesOwnUntil     bool
	// NeedsPermanents is what its conditions and counts look for on the
	// battlefield as it resolves, "six or more lands", "artifacts you",
	// joined with ";" (neededPermanents): a destroy that removes them
	// first would cost it its creatures (needsDestroyed), #7674.
	NeedsPermanents string
	// ChecksOwnGraveyardSize is a condition on how many cards are in its
	// controller's graveyard, "if you have four or more creature cards in
	// your graveyard", checked again as it resolves (CR 603.4)
	// (#7288).
	ChecksOwnGraveyardSize bool
	// CountsPowerAtMost is a read of creatures "with power 2 or less"
	// (Arabella, Abandoned Doll's count, Haazda Vigilante's target), and
	// RaisesPower a +1/+1 counter, a pump of +1 or more power, or a
	// doubling of power: one first can only take a creature out of that
	// set (#7291).
	CountsPowerAtMost bool
	RaisesPower       bool
	// SacrificesChosen is a trigger whose controller sacrifices a
	// permanent they choose as it resolves: Chitterspitter's "you may
	// sacrifice a token", Drinker of Sorrow's "sacrifice a permanent",
	// Namazu Trader's "you may sacrifice another creature or artifact".
	// "Sacrifice it", "sacrifice the tokens" and another player's
	// sacrifice ("each opponent sacrifices") are not one. TokensForOthers
	// is a token maker whose tokens another player creates ("target
	// opponent creates"). Its controller's tokens made first widen what
	// the sacrifice can choose (#7337).
	SacrificesChosen bool
	TokensForOthers  bool
	// TokensForEnterer narrows TokensForOthers to a maker whose tokens
	// the entering creature's controller creates (Genesis Chamber's
	// "that creature's controller creates a Myr"). When the batch shows
	// that creature is its controller's own (ownEntererInBatch), the
	// tokens are theirs (#7394).
	TokensForEnterer bool
	// ReturnsExiled is a return of exiled cards to the battlefield that
	// its controller makes: Ghostway's delayed "return the exiled
	// creatures", Gisa, Glorious Resurrector's "put all creature cards
	// exiled with Gisa onto the battlefield under your control" (#7403).
	// A return to a hand or a graveyard (Bottled Cloister, Mimic Vat) and
	// another player's return (Dimensional Breach's "that player returns")
	// are not one.
	ReturnsExiled bool
	// CountsTapped narrows CountsCreatures to tapped creatures, "the
	// number of tapped creatures you control" (Throne of the
	// God-Pharaoh), and MakesTapped is a maker whose tokens enter tapped
	// ("tapped and attacking"): an untapped token first is not counted
	// (#7404). CountsOwnCreatures is a number its controller's creatures
	// make as it resolves ("the number of creatures you control", "for
	// each creature you control"), and SacrificesOwn a forced sacrifice
	// of a named creature of its controller's own: "sacrifice it",
	// "sacrifice this creature", Mobilize's "sacrifice the Warriors". A
	// count first is never smaller (#7404).
	CountsTapped       bool
	MakesTapped        bool
	CountsOwnCreatures bool
	SacrificesOwn      bool
	// PowerAtLeast is the N of an effect-side power floor read as
	// ReadsPowerAtLeast (#7433): Scalestorm Summoner's "if you control
	// a creature with power 4 or greater", Finneas, Ace Archer's "then
	// if creatures you control have total power 10 or greater".
	// PowerFloorAny is a floor any creature its controller controls can
	// meet ("a creature with power N or greater"), and PowerFloorTotal
	// one every creature they control adds to ("creatures you control
	// have total power N or greater"). A floor on one creature ("if Cloud
	// has power 7 or greater") is neither. TokenPower is the printed
	// power of the creature token a maker creates ("create a 4/1 black
	// Skeleton"), 0 when it prints none or an X.
	PowerAtLeast    int
	PowerFloorAny   bool
	PowerFloorTotal bool
	TokenPower      int
	// TokenToughness is the printed toughness of that token, and
	// TokenSized says the maker prints the token's size at all (#10174:
	// a 1/1 Servo is one Angelic Aberration can take, a 4/4 is not).
	TokenToughness int
	TokenSized     bool
	// SacrificesBaseSmall narrows SacrificesChosen to creatures "each
	// with base power or toughness N or less" (Angelic Aberration,
	// #10174), and SacrificeBaseMax is that N.
	SacrificesBaseSmall bool
	SacrificeBaseMax    int
	// ChecksOpponentMore is the count an "if" compares with an
	// opponent's, checked again as it resolves (CR 603.4): "creatures"
	// for Keeper of the Accord's "if that player controls more creatures
	// than you", "lands" for Knight of the White Orchid's "if an opponent
	// controls more lands than you", "cards" for Joined Researchers' "if
	// an opponent has more cards in hand than you". Empty when it makes
	// none. PutsOwnLand is a land card its controller puts onto the
	// battlefield ("search your library for a basic land card, put that
	// card onto the battlefield"). What raises its controller's side of
	// the count goes after the check (#7707).
	ChecksOpponentMore string
	PutsOwnLand        bool
	// DeclineEmptiesLibrary is a cumulative upkeep whose decline sets off
	// its source's "that player exiles all cards from their library"
	// (#9312, Thought Lash), declared on the row
	// (PurposeView.DeclineEmptiesLibrary). That trigger goes on the stack
	// above the rest of the batch.
	DeclineEmptiesLibrary bool
}

// TriggerTraitsOf reads a pending trigger from its declared row purpose
// (nil when its source has no matching row) and its label and printed
// effect text.
func TriggerTraitsOf(item *StackItemView, pu *PurposeView) TriggerTraits {
	var t TriggerTraits
	if pu != nil {
		t.MakesTokens = pu.Tokens > 0
		t.MakesCreatures = pu.CreatureTokens > 0
		t.MakesCounters = pu.SourceCounters > 0 || pu.EnteringCounters > 0
		t.CountsBoard = pu.TeamPump != nil || pu.TokensPerControlled != "" || pu.DrawsCounted != ""
		t.ReadsPower = pu.DrawsAtPower > 0
		t.Draws = pu.Draws > 0
		t.Discards = pu.Discards > 0
		t.Filters = pu.Scry > 0
		t.GainsLife = pu.LifeGain
		t.LosesLife = pu.ControllerLosesLife
		t.CausesDeaths = pu.Sweep != nil
		t.DeclineEmptiesLibrary = pu.DeclineEmptiesLibrary
	}
	text := strings.ToLower(item.Label + " " + withoutQuotedAbilities(triggerEffectText(item.AbilityText)))
	// #10174: a pending fabricate trigger's view carries only its label,
	// "Cayth, Famed Mechanist — fabricate 1", which names no Servo. Read
	// it with its reminder (CR 702.123a), as the printed keyword is read.
	text += fabricateReminder(item)
	has := func(s ...string) bool {
		for _, x := range s {
			if !strings.Contains(text, x) {
				return false
			}
		}
		return true
	}
	if has("create") || has("investigate") || has("amass") {
		t.MakesTokens = true
		if hasPowerToughness(text) || has("creature token") || has("amass") {
			t.MakesCreatures = true
		}
	}
	// #7338: a creature token named by its creature type alone, "create
	// a Citizen", "create an Eldrazi Spawn", "create a Thopter for each
	// …": the label carries no size and no "creature token". A Role is
	// an Aura ("create a Sorcerer Role token"), not a creature.
	if t.MakesTokens && !t.MakesCreatures && !has("role") && createsCreatureType(text) {
		t.MakesCreatures = true
	}
	// trig50: a token copy of a creature is a creature (CR 707.2), though
	// the label names no size: Helm of the Host's "a token that's a copy
	// of equipped creature", Rionya's "tokens that are copies of another
	// target creature you control", Mirage Phalanx's "of this creature".
	// Populate copies a creature token its controller controls (CR
	// 701.36a). Either goes before Kamahl's or Ouroboroid's team effect.
	if has("populate") {
		t.MakesTokens = true
		t.MakesCreatures = true
	} else if t.MakesTokens && !t.MakesCreatures && copiesCreature(text) {
		t.MakesCreatures = true
	}
	t.CopiesChosenTotal = has("for each opponent, choose a creature") && (has("copy of") || has("copies of"))
	// #8472: discover and cascade cast the card they find as they
	// resolve (CR 701.57a, 702.85a), and that spell resolves before the
	// rest of the batch, so a creature it finds enters under its
	// controller's control as a maker's does: Pantlaza, Sun-Favored's
	// discover goes after its controller's Wakening Sun's Avatar.
	if castsFound(withoutReminder(text)) {
		t.MakesCreatures = true
		t.CastsFound = true
	}
	t.CountsSpellsCast = has("spell you've cast this turn") || has("spells you've cast this turn")
	if has("+1/+1 counter") && !has("remove") &&
		strings.Count(text, "+1/+1 counter") > strings.Count(text, "with a +1/+1 counter") {
		t.MakesCounters = true
	}
	// #6863: evolve puts a +1/+1 counter on its creature; its stack
	// label is "Evolve — <creature> entered", with no clause to read.
	if strings.HasPrefix(text, "evolve") {
		t.MakesCounters = true
	}
	// Graft's reminder, "(This land enters with a +1/+1 counter on
	// it. …)", reads no counter as the trigger resolves (#7157).
	if has("proliferate") || has("double the number of +1/+1 counters") || has("double its +1/+1 counters") ||
		has("double the +1/+1 counters") || readsWithCounter(withoutReminder(text)) {
		t.ReadsCounters = true
	}
	t.Proliferates = has("proliferate")
	t.DoublesCounters = has("double the number of +1/+1 counters") || has("double its +1/+1 counters") ||
		has("double the +1/+1 counters")
	if counts, creatures := boardCount(text); counts {
		t.CountsCreatures = creatures && !t.CountsBoard
		t.CountsBoard = true
	}
	if t.CountsCreatures {
		t.CountsSubtype = countedSubtype(text)
	}
	// #6864: "Alandra and Drakes you control each get +X/+X until end
	// of turn" pumps the Drakes there when it resolves.
	if kind, ok := pumpedKind(text); ok && !t.CountsBoard {
		t.CountsBoard, t.CountsCreatures, t.CountsSubtype = true, true, kind
	}
	// #7454: a team grant of a keyword until end of turn, "attacking
	// creatures you control gain flying" (Thunderhawk Gunship), is given
	// to the creatures there as it resolves (CR 611.2c), like a team
	// pump.
	// The printed text is read first, then the label alone: the two
	// joined make no clause.
	kind, ok := teamGrantKind(strings.ToLower(withoutQuotedAbilities(triggerEffectText(item.AbilityText))))
	if !ok {
		kind, ok = teamGrantKind(strings.ToLower(item.Label))
	}
	if ok && !t.CountsBoard {
		t.CountsBoard, t.CountsCreatures, t.CountsSubtype = true, true, kind
	}
	if i := strings.Index(text, "create"); i >= 0 && t.MakesTokens {
		t.Creates = text[i:]
	}
	if has("equal to its power") || has("equal to that creature's power") || has("equal to the greatest power") ||
		has("equal to its toughness") ||
		// #7336: Pathbreaker Ibex's "+X/+X …, where X is the greatest
		// power among creatures you control", read as it resolves.
		has("is the greatest power among") ||
		// #7393: Sage-Eye Avengers' "if its power is less than this
		// creature's power" and Carmen, Cruel Skymarcher's "mana value
		// less than or equal to Carmen's power" compare with their
		// source's power as they resolve (CR 608.2b).
		powerComparison.MatchString(text) ||
		// trig50: Halana and Alena's "put X +1/+1 counters on another
		// target creature you control, where X is Halana and Alena's
		// power" and Maester Seymour's "+1/+1 counters equal to his power"
		// read their source's power as they resolve (CR 608.2h), so
		// Luminarch Aspirant's counter on them first adds to X.
		readsNamedPower(text) ||
		// #8150: a doubling of power reads it as it resolves: the
		// creature gets +X/+0 where X is its power then (CR 701.10b), so
		// a counter or pump on it first is doubled too (Scythecat Cub's
		// counter before Mightform Harmonizer's, Unnatural Growth's or
		// Tifa Lockhart's doubling).
		doublesPower(withoutReminder(text)) ||
		// trig133: Sovereign Okinec Ahau's "with power greater than that
		// creature's base power, put a number of +1/+1 counters on that
		// creature equal to the difference" reads each creature's power
		// as it resolves (CR 608.2h): a pump first is more counters.
		has("than that creature's base power") {
		t.ReadsPower = true
	}
	// #7101: Pantlaza, Sun-Favored's "discover X, where X is that
	// creature's toughness" and Trostani's "life equal to that creature's
	// toughness" read the creature that entered as they resolve.
	t.ReadsEnteringSize = has("that creature's toughness") || has("that creature's power") ||
		// #7157: evolve compares the creature that entered with its own
		// as it resolves (CR 702.100a, an intervening "if", CR 603.4), so
		// a graft onto that creature first can only help it.
		strings.HasPrefix(text, "evolve")
	t.CountersOnEntering = countersOnEntering(item)
	// #6963: each creature in a fight deals damage equal to its power
	// (CR 701.14a), so a fight reads it.
	if has("fight") {
		t.ReadsPower = true
	}
	if (has("gets +") || has("get +")) && has("until end of turn") {
		t.Pumps = true
	}
	// "Each player draws" includes the controller (#6766); "target
	// player draws" may not.
	if (has("draw ") || has("draws ")) && !has("opponent draws") && (!has("player draws") || has("each player draws")) {
		t.Draws = true
	}
	if has("connive") {
		// Connive is a draw, then a discard, whether or
		// not its reminder text is printed (#6766).
		t.Draws, t.Discards = true, true
	}
	if has("discard") && !has("opponent discards") && !has("player discards") && !has("each opponent") {
		t.Discards = true
	}
	t.CountsDiscardedThisTurn = has("you've discarded this turn") || has("you discarded this turn")
	if (has("discard your hand") || has("discard all the cards in your hand") || has("discard all cards in your hand") ||
		has("each player discards their hand")) && !has("discarded this way") && !has("that many") {
		t.DiscardsHand = true
	}
	t.RefillsHand = has("draw that many") || has("draws that many")
	t.DiscardsForNothing = t.Discards && !t.Draws && !t.DiscardsHand && !has("may") && !has("this way") &&
		!has("if you do") && !has("if you discard") && !has("when you discard") && !has("whenever you discard") &&
		!has("discarded")
	t.CountsOwnHand = has("for each card in your hand") || has("number of cards in your hand")
	t.CountsOpponentHand = !has("each player") && (has("number of cards in their hand") ||
		has("number of cards in that player's hand") || has("for each card in that player's hand") ||
		has("number of cards in defending player's hand") || has("number of cards in target opponent's hand"))
	t.EachUpkeepDiscard = strings.Contains(strings.ToLower(item.AbilityText), "each player's upkeep") && has("that player discards") &&
		!t.Draws
	t.OpponentDiscards = has("that player discards") || has("defending player discards") ||
		has("each opponent discards") || has("target opponent discards")
	// Captain James T. Kirk's "choose one. If you have no cards in hand,
	// choose one or more instead" reads the hand as its modes are chosen
	// (CR 603.3c), before any trigger of the batch resolves.
	t.DrawsOnEmptyHand = t.Draws && has("if you have no cards in hand") && !has("choose one")
	if has("land", "from your hand") {
		t.LandFromHand = true
	}
	// #6864: "put a permanent card … from your hand onto the
	// battlefield" (Kodama of the East Tree), "put any number of
	// creature cards from your hand onto the battlefield" (Ghalta) put
	// a body onto the battlefield as a maker does, and choose from the
	// hand as "put a land from your hand" does, so a draw goes first.
	if has("from your hand onto the battlefield") {
		t.LandFromHand = true
		if has("creature card") || has("permanent card") {
			t.MakesCreatures = true
		}
	}
	// "Reveal the top card of your library and put it into your hand"
	// (Twilight Prophet) is a draw for ordering: a scry or surveil
	// before it picks the card it takes.
	if has("reveal the top card of your library") && has("into your hand") {
		t.Draws = true
	}
	if has("scry") || has("surveil") {
		t.Filters = true
	}
	if n := lifeAmount(text, "gain "); n > t.GainsLife && !has("opponent gains") {
		t.GainsLife = n
	}
	if n := lifeAmount(text, "damage to you"); n > t.LosesLife {
		t.LosesLife = n
	}
	if n := lifeAmount(text, "you lose "); n > t.LosesLife {
		t.LosesLife = n
	}
	// #7102: "you draw a card and lose 1 life" (Phyrexian Arena,
	// Demonic Covenant) names its loser once, before the draw.
	if m := drawAndLose.FindStringSubmatch(text); m != nil {
		if n := max(atoiSafe(m[1]), 1); n > t.LosesLife {
			t.LosesLife = n
		}
	}
	if m := lifeShare.FindStringSubmatch(text); m != nil {
		t.LosesLifeShare = map[string]int{"half": 2, "a third of": 3, "a quarter of": 4}[m[2]]
		if t.LosesLife == 1 && strings.Contains(m[0], "you lose") {
			// lifeAmount read "you lose half your life" as a loss of 1.
			t.LosesLife = 0
		}
	}
	// #7232: a halving that never reaches its controller, and a
	// fixed loss that may reach an opponent (seed 270808, turn 6:
	// Shredder, Shadow Master's half after Yuriko's losses).
	if m := opponentHalving.FindStringSubmatch(text); m != nil &&
		(m[1] != "that player" || combatToPlayer.MatchString(strings.ToLower(item.AbilityText))) {
		t.HalvesOpponentsLife = true
	}
	if pu != nil && pu.HalvesLife {
		t.HalvesOpponentsLife = true
	}
	t.OpponentsLose = opponentLoss.MatchString(withoutReminder(text))
	t.LowLifeCeiling, t.ResetsLife = lowLifeCeiling(text), resetsLife(text)
	if t.LowLifeCeiling > 0 {
		// Spawn of Mayhem's "1 damage to each player. Then if you have 10
		// or less life" costs its controller life first, so at 1 life the
		// gain still goes before it.
		t.LosesLife = max(t.LosesLife, lifeAmount(text, "damage to each player"))
	} else if t.ResetsLife {
		// lifeAmount reads Soulgorger Orgg's "you lose all but 1 life" as
		// a loss of 1.
		t.LosesLife = 0
	} else if has("life total") || has("or more life") || has("or less life") {
		t.ReadsLife = true
	}
	// #7198: decayed's reminder, "(… When it attacks, sacrifice it at
	// end of combat.)", sacrifices nothing as Jadar's trigger resolves.
	if plain := withoutReminder(text); strings.Contains(plain, "sacrifice") && !strings.Contains(plain, "sacrifice it unless") ||
		strings.Contains(plain, "destroy") {
		t.CausesDeaths = true
	}
	// Vile Redeemer's "for each nontoken creature that died under your
	// control this turn" counts deaths too (#7337).
	// #7402: Morbid's "if a creature died this turn" is an intervening
	// "if" (CR 603.4), already true when the trigger triggered and never
	// made false by a later death: Muster the Departed's populate is no
	// count of deaths, so Mobilize's sacrifice of the Warriors does not go
	// first (seed 770502, turn 16). An "if" in the effect ("draw a card if
	// a creature died this turn") is read as it resolves and still counts.
	deathText := text
	if cond := interveningDeathCheck(item.AbilityText); cond != "" {
		deathText = strings.Replace(deathText, cond, "", 1)
	}
	if strings.Contains(deathText, "died this turn") || diedThisTurn.MatchString(deathText) {
		t.CountsDeaths = true
	}
	if has("copy all") && has("triggered abilities you control") {
		t.CopiesTriggers = true
	}
	// #6962: "untap it", "untap target land", not "doesn't untap during
	// its controller's next untap step" (Junk Winder taps).
	if (has("untap it") || has("untap that") || has("untap target") || has("untap up to")) &&
		!has("doesn't untap") && !has("don't untap") {
		t.Untaps = true
	}
	if has("return a land you control to its owner's hand") {
		t.ReturnsLand = true
	}
	// #6964: annihilator's stack label may carry no reminder text.
	if has("annihilator") {
		t.CausesDeaths = true
	}
	if t.CausesDeaths || has("mill ") || has("mills ") {
		// A sacrificed token leaves no card in a graveyard: it ceases to
		// exist there (CR 111.7, 704.5d). Satya, Aetherflux Genius's
		// "sacrifice the token unless you pay" is no feeder (#7233,
		// seed 270209 turns 5 and 6, before Winter, Cynical Opportunist);
		// the token still dies, so CausesDeaths stays.
		t.FeedsGraveyard = !sacrificesOnlyTokens(text)
		t.FeedsOthersGraveyard = othersFeed.MatchString(text) && !ownFeed.MatchString(withoutReminder(text))
	}
	// #7288: an upkeep "sacrifice this creature unless you exile the
	// top creature card of your graveyard" (Barrow Ghoul, Anurid
	// Scavenger) is the take a player who keeps the creature makes, not a
	// feeder (seeds 330609 turn 5, 331204 turns 14 and 15).
	if unlessGraveyardTake.MatchString(withoutReminder(text)) {
		t.FeedsGraveyard, t.FeedsOthersGraveyard = false, false
		t.TakesFromOwnGraveyard = true
	}
	// #7290: a discard of its controller's own card feeds their
	// graveyard (Wharf Infiltrator's loot before Hallowed Spiritkeeper's
	// count, seed 331112, turn 12). "Target player discards" may be
	// anyone's and is left as it was.
	if ownDiscard.MatchString(withoutReminder(text)) {
		t.FeedsGraveyard = true
		t.FeedsOthersGraveyard = false
	}
	if has("cards in your graveyard") || has("cards in all graveyards") || has("cards in graveyards") ||
		has("card types among cards in") || has("for each", "card in your graveyard") ||
		// Mortal Combat's "if twenty or more creature cards are in
		// your graveyard" (#6964), checked again as it resolves (CR
		// 603.4): a feeder first can only help it.
		has("cards are in your graveyard") ||
		// #7043: Winter, Cynical Opportunist picks "any number of cards
		// from your graveyard with four or more card types among them"
		// as it resolves; a mill first only widens its choice.
		has("from your graveyard", "card types among them") ||
		// #7289: The Master of Lake-town's "draw a card for each
		// graveyard with seven or more cards in it" (seed 331104, turn 6).
		has("for each graveyard with") {
		t.CountsGraveyard = true
		t.CountsOwnGraveyard = !has("graveyards") && !has("a graveyard") && !has("that player's graveyard") &&
			!has("their graveyard") && !has("each graveyard")
	}
	// The Vat's stack label reads "exile that card; if you do, …".
	if has("exile that card") && (has("you may") || has("if you do")) {
		t.TakesDyingCard = true
	}
	// #7390: Nightmare Shepherd's "dies, you may exile it. If you do,
	// create a token that's a copy of that creature" (Kinzu's "you may
	// pay 2 life and exile it", Timothar's "pay {1}") takes the dying
	// card the same way; its label reads "exile it; if you do, …".
	if dyingCardTake.MatchString(strings.ToLower(withoutQuotedAbilities(item.AbilityText))) ||
		strings.TrimSpace(item.AbilityText) == "" && labelDyingCardTake.MatchString(strings.ToLower(item.Label)) {
		t.TakesDyingCard = true
	}
	if has("put it on the bottom of its owner's library") || has("shuffle it into its owner's library") {
		t.MovesDyingCard = true
	}
	// The condition names the dying card, so the printed clause is read
	// whole; its label reads "exile the creature and …".
	t.ExilesDyingCard = dyingCardExile.MatchString(strings.ToLower(withoutQuotedAbilities(item.AbilityText))) ||
		has("— exile the creature and")
	// The condition names whose creature died; the effect text has none.
	t.OpponentsDyingCard = strings.Contains(strings.ToLower(item.AbilityText), "opponent controls dies")
	t.ExilesItself = has("exile this card") || has("exile this creature")
	t.ReturnsDyingSelf = returnsDyingSelf(item)
	t.ReturnsDyingCard = !t.ReturnsDyingSelf &&
		returnsDyingCard(strings.ToLower(withoutQuotedAbilities(item.AbilityText)))
	t.MakesEnergy, t.SpendsEnergy, t.CountsEnergy = energyUse(text)
	t.SpendsHitCounter = has("remove a hit counter")
	// Ravenloft Adventurer's "for each card they own in exile with a hit
	// counter on it" counts them, and makes none.
	t.MakesHitCounter = !t.SpendsHitCounter && (has("exile it with a hit counter") || has("put a hit counter on"))
	t.Source = item.SourceCardID
	t.BoostsSelf, t.ReadsOwnPower = ownPowerSites(item, pu)
	// Evolve puts its counter on its own source, the evolving creature
	// (CR 702.100a), never on the creature whose entering triggered it;
	// its label names only that creature (#7130, seed 131209 turn 9:
	// evolve was put before Apex Altisaur's own fight).
	if strings.HasPrefix(text, "evolve") {
		t.BoostsSelf = true
	}
	if name, _, ok := strings.Cut(item.Label, " — "); ok {
		t.SourceName = strings.ToLower(strings.TrimSpace(name))
	}
	if m := evolveFor.FindStringSubmatch(strings.ToLower(item.Label)); m != nil {
		t.EvolvesFor = m[1]
	}
	t.BoostsOthers = othersBoost.MatchString(withoutReminder(text))
	// #7335: "target creature you control with power 2 or less gets
	// +1/+0" (Slimy Dualleech) is a ceiling, read by CountsPowerAtMost;
	// only "with power N or greater" (Goreclaw) is a floor.
	if has("you control with power") && (has("gets +") || has("get +")) && !powerAtMost.MatchString(text) {
		t.ReadsPowerAtLeast = true
	}
	// #7415: Scalestorm Summoner's "create a 3/1 red Dinosaur … if you
	// control a creature with power 4 or greater" follows its effect, so
	// it is no intervening "if" (CR 603.4) and is checked as the trigger
	// resolves (CR 608.2h): a pump or a counter first can make it true.
	if m := powerFloorMatch(item); m != "" {
		t.ReadsPowerAtLeast = true
		// #7433: the floor's number and whose power reaches it.
		if f := powerFloorNumber.FindStringSubmatch(m); f != nil {
			t.PowerAtLeast = atoiSafe(f[1])
		}
		t.PowerFloorAny = anyCreatureFloor.MatchString(m)
		t.PowerFloorTotal = strings.HasPrefix(m, "if creatures you control have total power")
	}
	if has("land card") && (has("onto the battlefield") || has("to the battlefield")) {
		t.PutsLands = true
	}
	if has("for each land you control") || has("number of lands you control") {
		t.CountsLands = true
	}
	t.Surveils = numberAfter(text, "surveil ")
	if !has("target player mills") && !has("each opponent mills") && !has("target opponent mills") {
		t.MillsSelf = numberAfter(text, "mill ")
	}
	t.GraveyardAtLeast = numberBefore(text, " or more cards in your graveyard")
	// #7067: "you may turn a face-down creature you control face up"
	// picks as it resolves; a targeted "turn target face-down creature
	// face up" picks as it is put on the stack (CR 603.3d), before any
	// face-down maker of the batch resolves.
	if has("manifest") || has("cloak") || has("face down", "battlefield") {
		t.MakesFaceDown = true
		// #7199: a manifested or cloaked card is a 2/2 creature (CR
		// 701.40a, 701.58a, 701.62a), so it is counted or pumped as any
		// new creature is.
		if has("manifest") || has("cloak") || has("face down as a", "creature") {
			t.MakesCreatures = true
		}
	}
	// A manifest's reminder, "(… Turn it face up any time for its mana
	// cost …)", is not a turn face up, and neither is a Saga returned to
	// the battlefield "front face up" (The Argent Etchings, #7674).
	if up := strings.ReplaceAll(withoutReminder(text), "front face up", ""); strings.Contains(up, "face up") && !strings.Contains(up, "target") &&
		(strings.Contains(up, "turn a ") || strings.Contains(up, "turn it ") ||
			strings.Contains(up, "turn up to ") || strings.Contains(up, "turn any number")) {
		t.TurnsFaceUp = true
	}
	// #7250: a creature card returned to the battlefield (Valkyrie's
	// Call's "return that card to the battlefield", a reanimation of
	// "target creature card") is a new body, counted or pumped as a
	// token is: Sally Pride's "+1/+1 counter on each creature you
	// control" misses it when it resolves first.
	if returnsCreatureCard(text, item.AbilityText) {
		t.MakesCreatures = true
	}
	t.PutsPermanentCard = permanentCardPut.MatchString(text) || has("token that's a copy of") ||
		has("tokens that are copies of")
	t.ReadsDevotion = has("your devotion to")
	t.CountersOnOwn = t.MakesCounters && countersOnOwn(item, text, t)
	t.CountersOnNewToken = t.MakesCounters && countersOnNewToken(text)
	t.ReadsBoardPower = t.ReadsPower && (pu != nil && pu.DrawsAtPower > 0 || has("greatest power") ||
		has("total power") || has("power among") || has("with power"))
	t.CountsAttacking = t.CountsCreatures && (has("each attacking creature") || has("each other attacking creature") ||
		has("number of attacking creatures you control") || has("attacking creatures you control gain ") || attackersPump(text)) && !has("each creature you control") &&
		!has("number of creatures") && !has("for each creature") && !has("for each other creature")
	t.MakesAttackers = t.MakesCreatures && (has("and attacking") || has("that's attacking") || has("that are attacking"))
	t.AttacksOthers = t.MakesAttackers && (has("other than defending player") || has("for each other opponent") || has("for each opponent"))
	t.CountsAttackedPlayers = has("players being attacked") || has("player being attacked") || has("opponents being attacked") || has("opponent being attacked")
	t.CountsTapped = t.CountsCreatures && countsTapped.MatchString(text)
	t.MakesTapped = t.MakesAttackers || t.MakesCreatures && strings.Contains(t.Creates, "tapped")
	t.CountsOwnCreatures = ownCreatureCount.MatchString(text)
	// #7429: Docent of Perfection's "then if you control three or more
	// Wizards" and Stormbeacon Blade's "draw a card if you control three
	// or more attacking creatures" follow their effects, so they are
	// counted as the trigger resolves (CR 608.2h): a token of that kind
	// made first can only help them reach the number.
	if kind, attacking, ok := creatureThreshold(item); ok && !t.CountsBoard {
		t.CountsBoard, t.CountsCreatures, t.CountsSubtype, t.CountsAttacking = true, true, kind, attacking
	}
	// The Ordeals' "then if it has three or more +1/+1 counters on it,
	// sacrifice this Aura" and Hadana's Climb's transform read the
	// counters as they resolve, so another counter first can only help
	// them (#7429).
	if counterThreshold(item) {
		t.ReadsCounters = true
	}
	t.SacrificesOwn = sacrificesOwn(withoutReminder(text))
	if m := eachCreatureDamage.FindStringSubmatch(text); m != nil && !damageSparesOwn.MatchString(strings.SplitN(m[2], " and ", 2)[0]) {
		t.DamagesEachCreature, t.SparesSource = true, m[1] != ""
	}
	if damagesEntering(text) && ownEntering.MatchString(strings.ToLower(withoutQuotedAbilities(item.AbilityText))) {
		t.DamagesOwnEntering = true
	}
	t.PumpsOwnToughness = t.Pumps && pumpsOwnToughness(withoutReminder(text), t)
	t.TakesFromOwnGraveyard = t.TakesFromOwnGraveyard || ownGraveyardTake.MatchString(withoutReminder(text))
	t.ChecksOwnGraveyardSize = graveyardThreshold.MatchString(text)
	effect := strings.ToLower(withoutQuotedAbilities(triggerEffectText(item.AbilityText)))
	ownTokens, othersTokens := tokenMakers(strings.ToLower(item.Label), effect)
	t.MakesOwnCreature = t.MakesCreatures && !othersTokens && ownCreatureMaker(text)
	printed := effect
	if strings.TrimSpace(printed) == "" {
		printed = strings.ToLower(item.Label)
	}
	t.DestroysEach = destroyedSet(withoutReminder(printed))
	t.NeedsPermanents = neededPermanents(withoutReminder(printed))
	t.MovesOwnPermanents = ownPermanentsMoved(withoutReminder(printed))
	t.ExilesOwnUntil = ownPermanentsExiledUntil(withoutReminder(printed))
	t.CountsPowerAtMost = powerAtMost.MatchString(text)
	t.RaisesPower = t.MakesCounters || powerRaise.MatchString(withoutReminder(text))
	// #7298: Prowess, Exalted and Melee reach the view with their
	// engine label only, no printed "gets +" to read. Each is a +1/+1
	// until end of turn on a creature its controller controls, so it
	// goes before damage to each creature as a pump of that creature
	// does (#7267): marked damage stays until cleanup (CR 514.2).
	if onSource, ok := keywordPumps[item.Label]; ok && strings.TrimSpace(item.AbilityText) == "" {
		t.Pumps, t.PumpsOwnToughness, t.RaisesPower = true, true, true
		t.BoostsSelf = t.BoostsSelf || onSource
	} else if m := labelPump.FindStringSubmatch(strings.ToLower(item.Label)); m != nil && strings.TrimSpace(item.AbilityText) == "" {
		// #7336: a self pump whose engine label names no subject,
		// "Slimy Piper — +1/+1 until end of turn (…)", "Eagle of the
		// Great Shelf — +1/+1 until end of turn for each other creature
		// you control", "Nighthowl Pursuer — ferocious: +2/+2 until end
		// of turn": the +N/+M lands on the trigger's source.
		t.Pumps, t.BoostsSelf = true, true
		t.RaisesPower = t.RaisesPower || m[1] != "0"
		t.PumpsOwnToughness = m[2] != "0"
	}
	t.SacrificesChosen = sacrificesChosen(withoutReminder(text))
	t.TokensForOthers = t.MakesTokens && othersTokens && !ownTokens
	t.MakesMana, t.PaysMana, t.PaysLife = manaUse(withoutReminder(text))
	t.MakerLosesLife = t.MakesMana && (t.LosesLife > 0 || strings.Contains(text, "you lose"))
	if t.MakesCreatures {
		if m := tokenPower.FindStringSubmatch(t.Creates); m != nil {
			t.TokenPower = atoiSafe(m[1])
			t.TokenToughness = atoiSafe(m[2])
			t.TokenSized = true
		}
	}
	t.SacrificeBaseMax, t.SacrificesBaseSmall = sacrificeBaseMax(withoutReminder(text))
	t.SacrificesBaseSmall = t.SacrificesBaseSmall && t.SacrificesChosen
	t.ReturnsExiled = returnsExiled(withoutReminder(text))

	// #7394: exploit's only text is its reminder, "(When this creature
	// enters, you may sacrifice a creature.)" (CR 702.110a), which
	// withoutReminder strips; its engine label names the keyword.
	if exploitLabel.MatchString(strings.ToLower(item.Label)) {
		t.SacrificesChosen = true
	}
	// Amphin Mutineer's "that creature" is its target, and Bramble
	// Sovereign's token copy may be of another player's creature.
	t.TokensForEnterer = t.TokensForOthers && entererCreates.MatchString(text) &&
		strings.Contains(strings.ToLower(item.AbilityText), "creature enters") && !has("target") && !has("copy of")
	// #7338: Sanctuary Warden's "you may remove a counter from a creature
	// or planeswalker you control; if you do, …" needs a counter already
	// there, so a counter maker first can enable it.
	if has("remove a counter from a creature") {
		t.ReadsCounters = true
	}
	t.ChecksOpponentMore = opponentMoreCheck(text)
	t.PutsOwnLand = putsOwnLand(text)
	t.CountersReachEntering = t.CountersOnOwn && !t.BoostsSelf &&
		(t.CountersOnEntering || countersOnEachOwn(withoutReminder(text)))
	return t
}

// opponentMoreChecks are the starts of an "if" that compares another
// player's count with its controller's, and opponentMoreKinds the counts
// they compare, by the words the check names (#7707). Life is not one
// here: a life comparison is read with the other life checks.
var (
	opponentMoreChecks = []string{"if that player controls more ", "if an opponent controls more ", "if defending player controls more ",
		"if that player has more ", "if an opponent has more ", "if defending player has more "}
	opponentMoreKinds = [][2]string{{"creatures than you", "creatures"}, {"lands than you", "lands"}, {"cards in hand than you", "cards"}}
)

// opponentMoreCheck is the count an "if … more … than you" in text
// compares, or "" when it has none (#7707).
func opponentMoreCheck(text string) string {
	for _, start := range opponentMoreChecks {
		i := strings.Index(text, start)
		if i < 0 {
			continue
		}
		rest := text[i+len(start):]
		for _, k := range opponentMoreKinds {
			if strings.HasPrefix(rest, k[0]) {
				return k[1]
			}
		}
	}
	return ""
}

// ownLandCards are the land cards a put onto the battlefield names.
var ownLandCards = []string{"land card", "plains card", "island card", "swamp card", "mountain card", "forest card"}

// othersLandPut are the words of a put another player makes, or every
// player does (Collective Voyage).
var othersLandPut = []string{"each player", "that player", "opponent", "target player"}

// putsOwnLand reports whether text puts a land card onto the battlefield
// under its controller's control: a land search (Solemn Simulacrum,
// Keeper of the Accord's Plains) or "put a land card from your hand onto
// the battlefield" (#7707). Only the effect after an opponent check's
// "than you" is read. A put another player or every player makes is not
// one.
func putsOwnLand(text string) bool {
	if i := strings.LastIndex(text, " than you"); i >= 0 {
		text = text[i:]
	}
	if !strings.Contains(text, "onto the battlefield") {
		return false
	}
	for _, w := range othersLandPut {
		if strings.Contains(text, w) {
			return false
		}
	}
	for _, c := range ownLandCards {
		if strings.Contains(text, c) {
			return true
		}
	}
	return false
}

// raisesOwnCount reports whether t raises its controller's side of an
// opponent comparison of this kind (#7707): a creature of their own made
// or returned for "creatures", a land card put for "lands", a draw for
// "cards".
func raisesOwnCount(t TriggerTraits, kind string) bool {
	switch kind {
	case "creatures":
		return t.MakesOwnCreature || t.ReturnsExiled
	case "lands":
		return t.PutsOwnLand
	case "cards":
		return t.Draws
	}
	return false
}

// keywordPumps are the keyword triggers whose stack label is all the
// view carries (internal/game's prowessLabel, meleeLabel and
// exaltedLabel), by whether the +1/+1 lands on the trigger's own source:
// Prowess's "this creature gets +1/+1" (CR 702.108a) and Melee's "it
// gets +1/+1 … for each opponent" (CR 702.121a) do; Exalted's lands on
// the creature its controller attacks with alone (CR 702.83a), which may
// be another (#7298).
var keywordPumps = map[string]bool{
	"Prowess — +1/+1 until end of turn":                          true,
	"Melee — +1/+1 until end of turn for each opponent attacked": true,
	"Exalted — +1/+1 until end of turn":                          false,
}

// sacrificeChosen matches a sacrifice of a permanent its controller
// chooses as the trigger resolves, "you may sacrifice a token",
// "sacrifice another creature", "sacrifice a permanent" (#7337). Another
// player's sacrifice reads "sacrifices", and "sacrifice it" or
// "sacrifice the tokens" names what goes.
// A clause whose subject is another player ("each opponent may
// sacrifice a nontoken creature") is theirs.
var sacrificeChosen = regexp.MustCompile(`([^.;:—]*?)\bsacrifice (?:a|an|another|any number of|one|two|three|x) `)

func sacrificesChosen(text string) bool {
	for _, m := range sacrificeChosen.FindAllStringSubmatch(text, -1) {
		if !othersSacrifice.MatchString(m[1]) {
			return true
		}
	}
	return eachPlayerSacrificesChosen(text)
}

// eachPlayerSacrificesChosen reports "each player sacrifices a creature of
// their choice" (Fleshbag Marauder, Plaguecrafter), #7580: the trigger's
// controller is one of the players and chooses their own as it resolves,
// so a token they make first is one more they can choose. "Each player
// sacrifices a nontoken creature" (Accursed Marauder) can't take a token,
// and "each opponent sacrifices" is not theirs. Plain string search, not a
// new pattern (#7519's ratchet).
func eachPlayerSacrificesChosen(text string) bool {
	const key = "each player sacrifices "
	for rest := text; ; {
		i := strings.Index(rest, key)
		if i < 0 {
			return false
		}
		rest = rest[i+len(key):]
		words := strings.Fields(rest)
		if len(words) < 2 {
			continue
		}
		switch words[0] {
		case "a", "an", "one", "two", "three", "x":
		default:
			continue
		}
		if !strings.HasPrefix(words[1], "nontoken") {
			return true
		}
	}
}

var countsTapped = regexp.MustCompile(`\b(?:number of|each|for each) tapped creatures?\b`)

// ownCreatureCount matches a number its controller's creatures make as
// the trigger resolves: "the number of tapped creatures you control"
// (Throne of the God-Pharaoh), "for each creature you control" (#7404).
var ownCreatureCount = regexp.MustCompile(`\b(?:the number of|for each) (?:other |tapped |untapped |attacking |nontoken )*creatures? (?:you control|on the battlefield)\b`)

// ownSacrifice matches a forced sacrifice of a named creature of the
// controller's own (#7404): Stenchskipper's "sacrifice this creature",
// "sacrifice it unless …", Mobilize's "sacrifice the Warriors". A
// sacrifice another player makes ("each opponent sacrifices") or one the
// controller may decline ("you may sacrifice it") is not one.
var ownSacrifice = regexp.MustCompile(`([^.;:—]*?)\bsacrifice (?:it|this creature|this permanent|the warriors|the tokens?|the creatures?|them|those (?:creatures|tokens)|that creature|that token)\b([^.;]*)`)

// A sacrifice the trigger only schedules ("sacrifice it at the
// beginning of the next end step", "at end of combat, sacrifice it")
// happens later, not as it resolves.
var laterSacrifice = regexp.MustCompile(`\b(?:at the beginning of|at end of combat|when)\b`)

func sacrificesOwn(text string) bool {
	for _, m := range ownSacrifice.FindAllStringSubmatch(text, -1) {
		if othersSacrifice.MatchString(m[1]) || strings.Contains(m[1], "controllers") || strings.Contains(m[1], "may") ||
			strings.Contains(m[1], "at end of combat") || laterSacrifice.MatchString(m[2]) {
			continue
		}
		return true
	}
	return false
}

var diedThisTurn = regexp.MustCompile(`\bdied\b[^.;]*?\bthis turn\b`)

// interveningDied matches an intervening "if" on a death this turn right
// after a trigger condition (CR 603.4): "At the beginning of your end
// step, if a creature died this turn, populate", with or without an
// ability word ("Morbid — ") in front. Group 1 is the "if" clause.
var interveningDied = regexp.MustCompile(`^(?:[^—.]*— )?(?:at the beginning of|whenever|when)\b[^,.]*, (if [^,.;]*\bdied\b[^,.;]*\bthis turn,)`)

// interveningDeathCheck is the intervening "if … died … this turn,"
// clause of a printed trigger, lower-cased, or "" when it has none. A
// negative condition ("if no creatures died this turn") is not one: a
// death resolving first can make it false.
func interveningDeathCheck(abilityText string) string {
	m := interveningDied.FindStringSubmatch(strings.ToLower(abilityText))
	if m == nil || strings.Contains(m[1], " no ") || strings.Contains(m[1], "n't") || strings.Contains(m[1], " not ") {
		return ""
	}
	return m[1]
}

var othersSacrifice = regexp.MustCompile(`\b(?:opponents?|players?|they|controller)\b`)

// createsCreatureType reports whether the first words after "create"
// name a creature type ("create a citizen", "create an eldrazi spawn",
// "create two rats"), so the token is a creature (#7338).
func createsCreatureType(text string) bool {
	i := strings.Index(text, "create ")
	if i < 0 {
		return false
	}
	rest := text[i+len("create "):]
	if j := strings.IndexAny(rest, ",;.("); j >= 0 {
		rest = rest[:j]
	}
	words := strings.Fields(rest)
	for k, w := range words {
		if k > 4 || w == "that" || w == "that's" || w == "for" || w == "and" || w == "with" {
			break
		}
		if game.IsCreatureType(w) || strings.HasSuffix(w, "s") && game.IsCreatureType(strings.TrimSuffix(w, "s")) {
			return true
		}
	}
	return false
}

// copiesCreature reports a token copy of a creature: "a token that's a
// copy of equipped creature", "tokens that are copies of another target
// creature you control", "a tapped and attacking token copy of another
// target attacking creature", "a token that's a copy of this creature"
// (#8125). "Noncreature" is no creature, and a copy of "it" or of a token
// names no creature, so neither is read.
// castsFound reports a trigger that casts the card it finds: "discover
// 4", "you may discover x", and cascade's keyword trigger, labelled
// "<source> — cascade" (#8472).
func castsFound(text string) bool {
	if strings.HasPrefix(text, "cascade") || strings.Contains(text, " — cascade") {
		return true
	}
	for _, rest := range strings.Split(text, "discover ")[1:] {
		n := strings.TrimRight(strings.Fields(rest + " .")[0], ",.;:")
		if n == "x" || n != "" && strings.Trim(n, "0123456789") == "" {
			return true
		}
	}
	return false
}

func copiesCreature(text string) bool {
	for _, p := range []string{"token that's a copy of ", "tokens that are copies of ", "token copy of ", "token copies of ",
		"token copy that's ", "token copies that are "} {
		for rest := text; ; {
			i := strings.Index(rest, p)
			if i < 0 {
				break
			}
			rest = rest[i+len(p):]
			// trig133: only a creature attacks (CR 506.1), so a copy put
			// onto the battlefield attacking is a creature's, whatever
			// names it: myriad's current reminder, "a token copy that's
			// tapped and attacking that player", and Shredder, Shadow
			// Master's "a token that's a copy of Shredder tapped and
			// attacking that player".
			clause, _, _ := strings.Cut(rest, ".")
			if strings.Contains(clause, "attacking") {
				return true
			}
			if strings.HasSuffix(p, "that's ") || strings.HasSuffix(p, "that are ") {
				continue
			}
			for _, w := range strings.Fields(rest) {
				w = strings.TrimRight(w, ",;.")
				if w == "creature" || w == "creatures" {
					return true
				}
				// #8473: Satya, Aetherflux Genius's "a copy of up to one
				// other target nontoken creature you control".
				if !slices.Contains([]string{"equipped", "enchanted", "this", "that", "another", "other", "target", "up", "to", "one",
					"attacking", "nontoken", "each", "the"}, w) {
					break
				}
			}
		}
	}
	return false
}

// labelPump matches a label whose effect is a pump with no subject,
// "<source> — +1/+1 until end of turn …", "<source> — ferocious: +2/+2
// until end of turn" (#7336): its power and toughness raises.
var labelPump = regexp.MustCompile(`^[^—]+ — (?:[a-z ]+: )?\+(\d+|x)/\+(\d+|x) until end of turn\b`)

// exploitLabel matches exploit's engine label, "<name> — exploit"
// (effects.Exploit, #7394).
var exploitLabel = regexp.MustCompile(` — exploit$`)

// entererCreates matches a token made for the controller of the creature
// whose entering triggered it (#7394): "that creature's controller
// creates".
var entererCreates = regexp.MustCompile(`\bthat creature's controller creates?\b`)

// selfEnters matches a trigger of a creature's own entering: "When this
// creature enters", "Whenever this creature enters or attacks", and
// exploit (#7394).
var selfEnters = regexp.MustCompile(`\bwhen(?:ever)? this creature enters\b`)

// ownEntererInBatch reports whether the batch holds a trigger of a
// creature's own entering whose source is a nontoken creature `owner`
// controls (#7394). A trigger_order batch is one player's triggers that
// triggered together, so that creature entered beside what else
// triggered on an entering creature: Silumgar Scavenger's exploit beside
// Genesis Chamber's Myr for "that creature's controller".
func ownEntererInBatch(v *GameView, owner string, items []*StackItemView) bool {
	for _, it := range items {
		if it == nil || it.SourceCardID == "" {
			continue
		}
		if !selfEnters.MatchString(strings.ToLower(it.AbilityText)) && !exploitLabel.MatchString(strings.ToLower(it.Label)) {
			continue
		}
		for ci := range v.Battlefield.Cards {
			c := &v.Battlefield.Cards[ci]
			if c.InstanceID == it.SourceCardID && c.Controller == owner && !c.IsToken &&
				strings.Contains(strings.ToLower(c.TypeLine), "creature") {
				return true
			}
		}
	}
	return false
}

// tokenMakers reports who creates the tokens a trigger makes (#7662): own
// when its controller does ("create X … Wolf creature tokens, where X is
// the number of your opponents …", "that player discards a card and you
// create"), others when another player does ("its controller creates",
// "each opponent creates", and "each player creates", as before). "You and
// target opponent each create" is both. The label says what its own row
// does, so it is read first and the printed effect only when the label
// creates nothing or leaves out who does ("destroy all creatures; a 2/2
// Phyrexian for each").
func tokenMakers(label, effect string) (own, others bool) {
	own, others = clauseMakers(label)
	textOwn, textOthers := clauseMakers(effect)
	if !own && !others || own && !others && textOthers && !textOwn {
		return textOwn, textOthers
	}
	return own, others
}

// clauseMakers is tokenMakers of one lower-cased text. The maker of each
// "create" is the subject of its own clause, not a player named earlier.
func clauseMakers(text string) (own, others bool) {
	for i := 0; ; {
		j := strings.Index(text[i:], "create")
		if j < 0 {
			return own, others
		}
		i += j
		read, verb := text[:i], text[i:]
		before := afterLastOf(read, ".;:,—•(")
		i += len("create")
		if strings.HasPrefix(verb, "creature") || strings.HasPrefix(verb, "created") {
			continue
		}
		object, _, _ := strings.Cut(verb, ".")
		words := strings.Fields(before)
		for len(words) > 0 && slices.Contains([]string{"may", "each", "would"}, words[len(words)-1]) {
			words = words[:len(words)-1]
		}
		subject := ""
		if len(words) > 0 {
			subject = words[len(words)-1]
		}
		named := strings.Contains(before, "opponent") || strings.Contains(before, "player") || strings.Contains(before, "controller")
		switch {
		case strings.Contains(object, "token card"):
			// "Create three Gunk token cards and shuffle them into target
			// opponent's library" puts no token onto the battlefield.
			others = true
		case subject == "they":
			// "They create" is another player when the text named an
			// opponent or a permanent's controller, not Infernal Genesis's
			// "that player" at each player's upkeep.
			if named || strings.Contains(read, "opponent") || strings.Contains(read, "controller") {
				others = true
			} else {
				own = true
			}
		case strings.HasPrefix(verb, "creates"):
			// "Its owner creates" (Yes Man) and "the winner creates" may be
			// the controller, so they count as theirs.
			if named || strings.Contains(before, "card's owner") {
				others = true
			} else {
				own = true
			}
		case slices.Contains([]string{"opponent", "opponents", "player", "players", "controller"}, subject):
			others = true
			own = own || strings.Contains(before, "you and ")
		default:
			own = true
		}
	}
}

// ownCreatureMaker reports whether a creature maker's new creature enters
// under its controller's control (#7159). It answers false whenever it
// cannot tell: a maker for another player, a return "under its owner's
// control" of a card from any graveyard, and a token copy, whose
// original (Benthic Anomaly's opponents' creatures) a sweep resolving
// first may kill.
// exiledReturn matches a return or put of exiled cards onto the
// battlefield, as far as its sentence goes ("put all creature cards exiled
// with Gisa onto the battlefield under your control"), and bareExiledReturn
// a label that names no zone (Ghostway's "return the exiled creatures"): a
// delayed return of what was exiled is to the battlefield. Neither is "put
// a +1/+1 counter on it for each card exiled this way".
// exiledReturnElsewhere is one another player makes, or one under an
// owner's control, which may be another player's (#7403).
var (
	exiledReturn          = regexp.MustCompile(`\b(?:return|put)\b[^.;]*?\bexiled\b[^.;]*?\b(?:on)?to the battlefield\b[^.;]*`)
	bareExiledReturn      = regexp.MustCompile(`\breturn the exiled (?:creatures?|cards?|permanents?)\s*(?:$|[.;])`)
	exiledReturnElsewhere = regexp.MustCompile(`\bowners?'?s?\b|\b(?:players?|opponents?)\s+(?:returns?|puts?)\b`)
)

// returnsExiled reports whether a trigger returns exiled cards to the
// battlefield under its controller's control (#7403).
func returnsExiled(text string) bool {
	m := exiledReturn.FindString(text)
	if m == "" {
		m = bareExiledReturn.FindString(text)
	}
	return m != "" && !exiledReturnElsewhere.MatchString(m)
}

func ownCreatureMaker(text string) bool {
	if strings.Contains(text, "copy of") || strings.Contains(text, "copies of") ||
		strings.Contains(strings.ReplaceAll(text, "opponent's control this turn", ""), "opponent's control") {
		return false
	}
	return !(strings.Contains(text, "from a graveyard") && strings.Contains(text, "owner's control"))
}

// destroyedSet is what a trigger's "destroy all …" or "destroy each …"
// destroys (#7674), or "" when it has none that is known to be able to
// reach a creature its controller gets: one narrowed to other players'
// permanents, to what was in combat, chosen or marked before, or to an
// attachment. One that counts or replaces what it destroys (Whiptongue
// Hydra, The Phasing of Zhalfir) gains from one more creature, and one
// that only schedules the destruction (Bearer of the Heavens) reaches the
// new creature in either order, so neither is read. Rakdos, the
// Showstopper destroys among the creatures he flips for.
func destroyedSet(text string) string {
	for _, s := range []string{"destroyed this way", "at the beginning of the next", "at end of combat"} {
		if strings.Contains(text, s) {
			return ""
		}
	}
	if _, rest, ok := strings.Cut(text, "flip a coin for each "); ok && strings.Contains(rest, "destroy each creature") {
		set, _, _ := strings.Cut(rest, ".")
		set, _, _ = strings.Cut(set, ";")
		return "flipped " + set
	}
	var sets []string
	for _, key := range []string{"destroy all ", "destroy each "} {
		for _, rest := range strings.Split(text, key)[1:] {
			if i := strings.IndexAny(rest, ".;•"); i >= 0 {
				rest = rest[:i]
			}
			if !narrowedDestroy(rest) {
				sets = append(sets, strings.TrimSpace(rest))
			}
		}
	}
	return strings.Join(sets, ";")
}

// narrowedDestroy reports a destroy that can't be read as reaching a new
// creature of its controller's.
func narrowedDestroy(set string) bool {
	for _, s := range []string{"opponent", "you don't control", "that player", "target", "attached", "blocked", "blocking",
		"untapped", "dealt damage", "this turn", "share", "name", "votes", "equal to", "that spell's", "created with", "with flying"} {
		if strings.Contains(set, s) {
			return true
		}
	}
	return strings.Contains(set, "chosen") && !strings.Contains(set, "except") ||
		strings.Contains(set, "counter") && !strings.Contains(set, "without")
}

// destroyMayHit reports whether a "destroy all" of set may destroy the
// creature maker gives its controller (#7674). A token is compared by the
// kinds its text names: Goblin Pyromancer's Goblins, Wakening Sun's
// Avatar's non-Dinosaurs, Hulk's artifacts. A card's kinds are not known,
// so only a set that names creatures or permanents reaches it.
func destroyMayHit(sets string, maker TriggerTraits) bool {
	// "Create Murf, a legendary 0/1 … token with indestructible".
	if maker.MakesTokens && strings.Contains(maker.Creates, "indestructible") {
		return false
	}
	token := tokenDescription(maker.Creates)
	is := func(kind string) bool {
		kind = strings.Trim(kind, ",.")
		// The words around the kinds in "isn't a Demon, Devil, or Imp",
		// "except for artifacts", "except creatures chosen this way".
		if slices.Contains([]string{"a", "an", "and", "or", "for", "creatures", "chosen", "this", "way"}, kind) {
			return false
		}
		return slices.Contains(token, kind) || slices.Contains(token, strings.TrimSuffix(kind, "s"))
	}
	hits := func(set string) bool {
		if _, n, ok := strings.Cut(set, "with power "); ok && strings.Contains(n, "or greater") {
			if power, known := describedPower(token); known && power < leadingInt(n) {
				return false
			}
		}
		for _, cut := range []string{" except ", " that isn't "} {
			head, spared, _ := strings.Cut(set, cut)
			if slices.ContainsFunc(strings.Fields(spared), is) {
				return false
			}
			set = head
		}
		for _, cut := range []string{" other than ", " with ", " without ", " if ", ", then "} {
			set, _, _ = strings.Cut(set, cut)
		}
		hit, missed := false, false
		for _, w := range strings.Fields(strings.ReplaceAll(set, ",", " , ")) {
			kind, not := strings.CutPrefix(w, "non")
			switch {
			case w == "and" || w == ",":
				missed = false
			case w == "other", w == "flipped":
			case not && is(strings.TrimPrefix(kind, "-")):
				return false
			case not:
			case strings.HasPrefix(w, "creature"), strings.HasPrefix(w, "permanent"):
				hit = hit || !missed
			case w == "tapped":
				missed = missed || !maker.MakesTapped
			case is(w):
				// "Goblins" and "artifacts" name what is destroyed;
				// "legendary creatures" goes on to the noun.
				hit = true
			default:
				missed = true
			}
		}
		return hit
	}
	return slices.ContainsFunc(strings.Split(sets, ";"), hits)
}

// tokenDescription is the words that describe the tokens a maker creates.
// creates holds the label's wording, then the printed one: "create a
// thopter", "create a 1/1 colorless thopter artifact creature token". A
// description ends where the clause goes on to something else: "with
// flying if you control six or more lands", "and attach this to it".
func tokenDescription(creates string) []string {
	var words []string
	for _, made := range strings.Split(creates, "create") {
		made, _, _ = strings.Cut(made, " token")
		if i := strings.IndexAny(made, ",.;("); i >= 0 {
			made = made[:i]
		}
		made = strings.ReplaceAll(made, "that many ", "")
		for _, w := range strings.Fields(made) {
			if slices.Contains([]string{"with", "for", "if", "that", "that's", "named", "where", "equal", "on", "this",
				"then", "to", "from", "under", "unless", "when", "attached", "among", "in", "you", "your"}, w) {
				break
			}
			words = append(words, w)
		}
	}
	return words
}

// describedPower is the power a token description states, "2/2"; an
// "x/x" states none, nor does a "0/0" that lives by its counters.
func describedPower(token []string) (power int, known bool) {
	for _, w := range token {
		if p, _, ok := strings.Cut(w, "/"); ok && w != "0/0" && p != "" && p[0] >= '0' && p[0] <= '9' {
			return leadingInt(p), true
		}
	}
	return 0, false
}

// ownPermanentsMoved reports an exile or a return to hand of its
// controller's own permanents (#7875): "exile all creatures you control",
// "exile any number of other nonland permanents you control", "return
// another permanent you control to its owner's hand". A single exile paid
// for a token (Dalek Intensive Care's "exile a non-Dalek creature you
// control. If you do") and a manifest of "each nontoken creature" are not
// one.
func ownPermanentsMoved(text string) bool {
	for _, key := range []string{"exile any number of ", "exile all "} {
		if ownClauseAfter(text, key, func(c string) bool {
			return strings.Contains(c+" ", " you control ") || strings.Contains(c, " you control,")
		}) {
			return true
		}
	}
	return ownClauseAfter(text, "return ", func(c string) bool {
		return (strings.HasPrefix(c, "another ") || strings.HasPrefix(c, "up to ") && strings.Contains(c, " other ")) &&
			(strings.Contains(c, "you control to its owner's hand") || strings.Contains(c, "you control to their owners' hands"))
	})
}

// ownPermanentsExiledUntil reports "exile any number of … you control
// until …" (Abdel Adrian, Gorion's Ward).
func ownPermanentsExiledUntil(text string) bool {
	return ownClauseAfter(text, "exile any number of ", func(c string) bool { return strings.Contains(c, "you control until ") })
}

// ownClauseAfter reports whether a clause after key, up to its "." or
// ";", passes ok.
func ownClauseAfter(text, key string, ok func(clause string) bool) bool {
	for _, rest := range strings.Split(" "+text, " "+key)[1:] {
		if i := strings.IndexAny(rest, ".;"); i >= 0 {
			rest = rest[:i]
		}
		if ok(rest) {
			return true
		}
	}
	return false
}

// neededPermanents collects what a trigger's conditions, counts and costs
// look for on the battlefield as it resolves (#7674): "if you control six
// or more lands" (checked again as it resolves, CR 603.4), "the number of
// Zombies you control", "for each attacking creature", "exile a non-Dalek
// creature you control". A condition that wants fewer ("if you control no
// creatures") needs nothing, nor does a count of cards, of counters or of
// what happened this turn.
func neededPermanents(text string) string {
	var needs []string
	has := func(s string, any ...string) bool {
		return slices.ContainsFunc(any, func(a string) bool { return strings.Contains(s, a) })
	}
	isPermanent := func(w string) bool {
		return kindOfPermanent(w) != "" || strings.TrimSuffix(w, "s") == "creature" || strings.TrimSuffix(w, "s") == "permanent"
	}
	for _, key := range []string{"if ", "as long as ", "number of ", "for each ", "among ", "devotion to ", "exile ", "tap ", "remove "} {
		for _, rest := range strings.Split(" "+text, " "+key)[1:] {
			if i := strings.IndexAny(rest, ",.;•"); i >= 0 {
				rest = rest[:i]
			}
			// What entered or left "under your control" is counted from
			// the past.
			rest = strings.ReplaceAll(rest, "under your control", "")
			padded := " " + rest + " "
			needed := has(padded, " control ", " controls ")
			switch key {
			case "devotion to ":
				rest, needed = "permanents", true
			case "if ", "as long as ":
				needed = (needed || has(padded, " on the battlefield ")) &&
					!has(padded, " it's on the battlefield ", " control no ", "n't control ", " fewer ", " are no ", " control this ", " would ")
			case "exile ", "tap ", "remove ":
				needed = needed && !has(padded, " target ", "n't control ")
			default:
				needed = needed && !has(padded, " counters on ", " exiled ") || has(padded, " your party ") ||
					slices.ContainsFunc(strings.Fields(rest), isPermanent) &&
						!has(padded, "card", "counter", " died ", " this way ", " this turn ", "graveyard", " that w", " token", " times ", " mana ")
			}
			if needed {
				needs = append(needs, rest)
			}
		}
	}
	return strings.Join(needs, ";")
}

// permanentKinds are the card types a destroy may name, with the subtypes
// that stand for them in a count.
var permanentKinds = map[string][]string{
	"land":        {"land", "plains", "island", "swamp", "mountain", "forest", "desert", "gate", "town", "cave"},
	"artifact":    {"artifact", "equipment", "vehicle", "treasure", "food", "clue", "powerstone"},
	"enchantment": {"enchantment", "aura", "shrine", "room", "saga", "class", "role", "curse"},
}

// needsDestroyed reports whether a "destroy all" of sets takes what maker
// needs for its creatures (#7674): Impending Disaster's lands before
// Dragonmaster Outcast's "if you control six or more lands". A count of
// creatures ("the number of Zombies you control") matters only when the
// new creature may outlive the destroy; one that is destroyed with them
// is no loss.
func needsDestroyed(sets string, maker TriggerTraits) bool {
	if maker.NeedsPermanents == "" {
		return false
	}
	words := strings.FieldsFunc(maker.NeedsPermanents, func(r rune) bool { return r == ' ' || r == ';' || r == '/' })
	creatures := false
	for _, need := range strings.Split(maker.NeedsPermanents, ";") {
		creatures = creatures || !slices.ContainsFunc(strings.Fields(need), func(w string) bool { return kindOfPermanent(w) != "" })
	}
	if (creatures || slices.Contains(words, "creatures") || slices.Contains(words, "creature")) && !surelyDestroyed(sets, maker) {
		return true
	}
	return needsDestroyedKind(sets, maker)
}

// needsDestroyedKind reports whether a "destroy all" of sets takes the
// lands, artifacts or enchantments maker's condition or count needs
// (#7674, #7876): Impending Disaster's lands and Dragonmaster Outcast's
// "if you control six or more lands".
func needsDestroyedKind(sets string, maker TriggerTraits) bool {
	if maker.NeedsPermanents == "" {
		return false
	}
	words := strings.FieldsFunc(maker.NeedsPermanents, func(r rune) bool { return r == ' ' || r == ';' || r == '/' })
	return slices.ContainsFunc(words, func(w string) bool {
		kind := kindOfPermanent(w)
		return kind != "" && slices.ContainsFunc(strings.Split(sets, ";"), func(set string) bool {
			set, spared, _ := strings.Cut(set, " except ")
			return !strings.Contains(spared, kind) && !strings.Contains(set, "non"+kind) &&
				(strings.Contains(set, kind) || strings.Contains(set, "permanent"))
		})
	})
}

// kindOfPermanent is the card type word names, "land" for "lands" and
// "forests", or "".
func kindOfPermanent(word string) string {
	for kind, names := range permanentKinds {
		if slices.Contains(names, word) || slices.Contains(names, strings.TrimSuffix(word, "s")) {
			return kind
		}
	}
	return ""
}

// surelyDestroyed reports whether a destroy that may hit maker's creature
// always does: no coin flip or choice spares it, and a limit by type,
// power or mana value is known to include it, which it never is for a
// card or for a token of unknown power.
func surelyDestroyed(sets string, maker TriggerTraits) bool {
	if strings.Contains(sets, "flipped") || strings.Contains(sets, "chosen") {
		return false
	}
	if maker.MakesTokens {
		_, known := describedPower(tokenDescription(maker.Creates))
		return known || !strings.Contains(sets, "with power")
	}
	for _, s := range []string{"with power", "with mana value", "legendary", "tapped", "except"} {
		if strings.Contains(sets, s) {
			return false
		}
	}
	return !strings.Contains(strings.ReplaceAll(sets, "nonland", ""), "non")
}

// toughnessPump matches a pump that raises toughness, "gets +2/+2",
// "get +1/+1", "gets +x/+x"; a "+x/+0" raises none. ownPumpSite matches
// one whose subject is creatures its controller controls: "other
// attacking creatures you control with flying get +2/+2", "target
// creature you control gets +1/+1" (#7267).
var (
	toughnessPump = regexp.MustCompile(`\bgets? \+(?:\d+|x)/\+(?:[1-9]\d*|x)\b`)
	ownPumpSite   = regexp.MustCompile(`\bcreatures? you control\b[^.;]*?\bgets? \+(?:\d+|x)/\+(?:[1-9]\d*|x)\b`)
)

// pumpsOwnToughness reports whether a pump raises toughness and every
// pump in the text lands on a creature its controller controls (#7267):
// its source (BoostsSelf), or "creatures you control". It answers false
// whenever it cannot tell: a pump of "target creature" is chosen as the
// trigger goes on the stack (CR 603.3d) and may be another player's.
func pumpsOwnToughness(text string, t TriggerTraits) bool {
	if !toughnessPump.MatchString(text) || strings.Contains(text, "you don't control") {
		return false
	}
	if t.BoostsSelf {
		return true
	}
	pumps := strings.Count(text, "gets +") + strings.Count(text, "get +")
	return len(ownPumpSite.FindAllString(text, -1)) >= pumps
}

// ownGraveyardTake matches a card taken out of its controller's
// graveyard: "return target creature card from your graveyard to the
// battlefield", "exile any number of cards from your graveyard", "put
// target creature card from your graveyard on top of your library"
// (#7268). "From an opponent's graveyard" and Mimic Vat's "exile that
// card" are not.
var ownGraveyardTake = regexp.MustCompile(`\b(?:return|put|exile|shuffle)\b[^.;]*?\bfrom your graveyard\b`)

// unlessGraveyardTake matches a sacrifice its controller avoids by taking
// a card out of their graveyard: "sacrifice this creature unless you
// exile the top creature card of your graveyard", "… unless you put a
// card from your graveyard on the bottom of your library" (#7288).
// graveyardThreshold matches a check of how many cards are in its
// controller's graveyard: "four or more creature cards in your
// graveyard", "seven or more cards in your graveyard", "twenty or more
// creature cards are in your graveyard" (#7288).
var graveyardThreshold = regexp.MustCompile(`\bor more (?:[a-z]+ )?cards (?:are )?in your graveyard\b`)

// powerAtMost matches a read of creatures by a power ceiling, "creatures
// you control with power 2 or less"; powerRaise a pump of +1 or more
// power, "gets +2/+0", "get +1/+1", or a doubling, "double its power"
// (#7291). A "+0/+3" or a "-1/-0" raises none.
var (
	powerAtMost = regexp.MustCompile(`\bwith power (?:\d+|x) or less\b`)
	powerRaise  = regexp.MustCompile(`\bgets? \+(?:[1-9]\d*|x)/|\bdouble (?:its|the|this creature's|that creature's) power\b`)
)

var unlessGraveyardTake = regexp.MustCompile(`\bsacrifice [^.;]*?\bunless you (?:exile|put|return|shuffle)\b[^.;]*?\b(?:from|of) your graveyard\b`)

// ownDiscard matches a discard of its controller's own card: a loot's
// "draw a card, then discard a card", "you may draw a card; if you do,
// discard a card", "you may discard a card", a label's "— discard a
// card", "each player discards" (#7290).
var ownDiscard = regexp.MustCompile(`(?:\byou (?:may )?discard|\beach player discards|(?:then|do,|— ) ?discard) (?:a|an|one|two|three|x|that|up to|your)\b`)

// lifeShare matches a loss of a share of a life total that includes the
// trigger's controller (#7197): "each player loses a third of their
// life", "you lose half your life". "Each opponent loses half their
// life" does not include them.
var lifeShare = regexp.MustCompile(`(each player loses|you lose) (half|a third of|a quarter of) (their|your) life`)

// opponentHalving matches a loss of half a player's life that is an
// opponent's when "that player" was dealt combat damage (combatToPlayer
// on the printed condition): Shredder, Shadow Master, Blood Tribute,
// Betor. Havoc Festival's "that player" is whoever's upkeep it is, its
// controller included, and is not read as one. opponentLoss matches a
// fixed loss of life or damage that may reach an opponent: "each
// opponent loses life equal to …", "that player loses 2 life", "deals 3
// damage to each opponent" (#7232).
var (
	opponentHalving = regexp.MustCompile(`(each opponent|target opponent|defending player|that player) loses half (?:their|his or her) life`)
	combatToPlayer  = regexp.MustCompile(`deals combat damage to (?:a player|an opponent|one or more (?:of your )?opponents)`)
	opponentLoss    = regexp.MustCompile(`(?:each opponent|each other player|target opponent|that player|defending player|each player|target player|its controller|that creature's controller) loses (?:\d+|x|life)\b|\bdeals? (?:\d+ |x )?damage(?: equal to [^.;]*?)? to (?:each opponent|each other player|target opponent|that player|defending player|each player|that creature's controller)\b`)
)

// tokenSacrifice matches a sacrifice of tokens only: "sacrifice the
// token", "sacrifice the tokens", "sacrifice the Shade token".
var tokenSacrifice = regexp.MustCompile(`sacrifice (?:the|that|those|these|each) (?:[a-z]+ )?tokens?\b`)

// sacrificesOnlyTokens reports whether every card a feeder's text would
// put into a graveyard is a token's (#7233): a token sacrifice with
// no other sacrifice, destroy, mill or annihilator in the clause.
func sacrificesOnlyTokens(text string) bool {
	plain := withoutReminder(text)
	if !tokenSacrifice.MatchString(plain) {
		return false
	}
	rest := tokenSacrifice.ReplaceAllString(plain, "")
	for _, w := range []string{"sacrifice", "destroy", "mill", "annihilator"} {
		if strings.Contains(rest, w) {
			return false
		}
	}
	return true
}

// othersFeed and ownFeed tell whose graveyard a feeder fills (#7198):
// annihilator and an opponent's edict or mill fill only other players'.
var (
	othersFeed = regexp.MustCompile(`annihilator|defending player sacrifices|(each|target) opponents? (may )?sacrifices?|(target|each) opponents? mills?|target player (sacrifices|mills)`)
	ownFeed    = regexp.MustCompile(`\byou (may )?sacrifice|\bsacrifice (it|this|that|a|an|another|target)\b|\bmill |\bdestroy`)
)

// eachCreatureDamage matches damage dealt to each creature, "1 damage to
// each other creature", "2 damage to each creature and each player", with
// the rest of its clause (#7103).
var eachCreatureDamage = regexp.MustCompile(`damage to each (other )?(?:(?:non[a-z]+|attacking|blocking|tapped|untapped) )?creature\b([^.;]*)`)

// damagesEntering reports whether text deals damage to the creature a
// trigger's entry condition names, "deals 2 damage to it", "damage to
// that creature" (trig116).
func damagesEntering(text string) bool {
	return strings.Contains(text, "damage to it.") || strings.Contains(text, "damage to it ") ||
		strings.Contains(text, "damage to it;") || strings.Contains(text, "damage to that creature")
}

// countersOnEachOwn reports whether text puts +1/+1 counters on every
// creature its controller controls, "a +1/+1 counter on each creature you
// control" (Cathars' Crusade). "Each other creature" and a creature type
// are left out: they may miss the creature that entered (trig116).
func countersOnEachOwn(text string) bool {
	return strings.Contains(text, "+1/+1 counter on each creature you control") ||
		strings.Contains(text, "+1/+1 counters on each creature you control")
}

// damageSparesOwn matches a sweep's set that leaves its controller's
// creatures out, read up to its first "and": "each creature your
// opponents control", "each creature you don't control", "each creature
// defending player controls".
var damageSparesOwn = regexp.MustCompile(`^[^,]*?(?:opponents? controls?|you don't control|defending player controls|target player controls|that player controls)`)

// ownCounterSite matches a +1/+1 counter put on creatures of its
// controller's: "a +1/+1 counter on each creature you control", "on
// target creature you control", "on each other Elf you control" (#7103).
var ownCounterSite = regexp.MustCompile(`\+1/\+1 counters? on (?:each|target|another target|up to (?:one|two|three) (?:other )?target|each other|one or more|any number of target) [^.;,]*?\byou control\b`)

// ownEntering matches a trigger condition on a creature its controller
// controls entering, "whenever another creature you control enters".
// evolveFor matches an evolve trigger's label, "Evolve — <the creature
// that entered> entered" (#7376).
var evolveFor = regexp.MustCompile(`^evolve — (.+) entered$`)

// othersBoost matches a pump or +1/+1 counters on each other creature its
// controller controls, which spare the trigger's source: "other creatures
// you control get +2/+2", "each other creature you control gets +1/+1",
// "a +1/+1 counter on each other creature you control" (#7376).
var othersBoost = regexp.MustCompile(`(?:\bother creatures you control get|each other creature you control gets) \+\d+/\+\d+|\+1/\+1 counters? on each other creature you control`)

var ownEntering = regexp.MustCompile(`whenever (?:a|an|another|one or more) [^,.;]*?\byou control enters?\b`)

// countersOnOwn reports whether every +1/+1 counter a counter maker puts
// lands on a creature its controller controls (#7103). It answers false
// whenever it cannot tell: a counter on "target creature" is chosen as
// the trigger goes on the stack (CR 603.3d) and may be another
// player's, and graft's "whenever a creature enters" may be anyone's.
func countersOnOwn(item *StackItemView, text string, t TriggerTraits) bool {
	if strings.HasPrefix(text, "evolve") || t.BoostsSelf {
		return true
	}
	if t.CountersOnEntering {
		p := strings.ToLower(withoutQuotedAbilities(item.AbilityText))
		return ownEntering.MatchString(p)
	}
	sites := strings.Count(text, "+1/+1 counter on ") + strings.Count(text, "+1/+1 counters on ")
	return sites > 0 && len(ownCounterSite.FindAllString(text, -1)) >= sites && !strings.Contains(text, "you don't control")
}

// enteringCondition matches a trigger condition on another creature
// entering, "whenever a creature enters", "whenever another nontoken
// creature you control enters" (#7101).
var enteringCondition = regexp.MustCompile(`whenever (?:a|an|another|one or more) [^,.;]*?\benters?\b`)

// countersOnEntering reports whether a trigger on another creature
// entering puts a +1/+1 counter on that creature (#7101): graft's "move
// a +1/+1 counter from this land onto it", The Great Henge's "put a +1/+1
// counter on it".
func countersOnEntering(item *StackItemView) bool {
	p := strings.ToLower(withoutQuotedAbilities(item.AbilityText) + " " + item.Label)
	if !strings.Contains(p, "+1/+1 counter") {
		return false
	}
	onIt := strings.Contains(p, "onto it") || strings.Contains(p, "onto that creature") ||
		strings.Contains(p, "counter on it ") || strings.Contains(p, "counter on it.") ||
		strings.Contains(p, "counter on that creature")
	return onIt && (enteringCondition.MatchString(p) || strings.HasPrefix(p, "graft") ||
		strings.Contains(p, "— graft"))
}

// newTokenCounters matches the +1/+1 counters a token is made with,
// "the token enters with x +1/+1 counters", "a 0/0 ooze token with
// trample and x +1/+1 counters" (#7180).
var newTokenCounters = regexp.MustCompile(`\btokens? (?:that )?(?:enters? )?with (?:[a-z]+,? ){0,4}?(?:a|an|one|two|three|four|five|x|\d+) \+1/\+1 counters?`)

// countersOnNewToken reports whether every +1/+1 counter the text puts
// is one a token it creates is made with (#7180). It answers false
// whenever another counter site is left, so the power rules keep firing.
func countersOnNewToken(text string) bool {
	text = withoutReminder(text)
	if !strings.Contains(text, "create") {
		return false
	}
	n := 0
	for _, m := range newTokenCounters.FindAllString(text, -1) {
		if strings.Contains(m, " put ") || strings.Contains(m, " on ") {
			return false
		}
		n++
	}
	return n > 0 && n == strings.Count(text, "+1/+1 counter")
}

// drawAndLose matches a loss of life its controller takes with a draw,
// "you draw a card and lose 1 life" (#7102), and its label, "draw a
// card, lose 1 life".
var drawAndLose = regexp.MustCompile(`(?:\byou [^.;]*?\band|— draw [^.;]*?,) lose (\d+|x) life`)

// creatureThresholdCheck matches "if you control three or more
// Wizards", "… five or more creatures", "… three or more attacking
// creatures" (#7429).
var creatureThresholdCheck = regexp.MustCompile(`\bif you control (?:two|three|four|five|six|seven|eight|nine|ten|\d+) or more (attacking )?([a-z]+)\b( with\b)?`)

// creatureThreshold reports an effect-side creatureThresholdCheck of
// creatures or of one creature type: kind is that type ("" for any
// creature), attacking a count of attacking creatures. One that opens
// the effect, right after the trigger condition, is an intervening "if"
// (CR 603.4), already true when the ability triggered. Lands,
// artifacts and enchantments are not counted here, nor creatures "with"
// some quality (Leinore's "three or more creatures with different
// powers").
func creatureThreshold(item *StackItemView) (kind string, attacking, ok bool) {
	eff := strings.ToLower(item.Label)
	if item.AbilityText != "" {
		eff = effectClause(item.AbilityText)
		if strings.HasPrefix(eff, "if ") {
			return "", false, false
		}
	}
	m := creatureThresholdCheck.FindStringSubmatch(eff)
	if m == nil || m[3] != "" {
		return "", false, false
	}
	attacking = m[1] != ""
	if m[2] == "creatures" {
		return "", attacking, true
	}
	if attacking {
		return "", false, false
	}
	for _, one := range []string{strings.TrimSuffix(m[2], "s"), strings.TrimSuffix(m[2], "ves") + "f"} {
		if one != m[2] && game.IsCreatureType(one) {
			return one, false, true
		}
	}
	return "", false, false
}

// counterThresholdCheck matches "if it has three or more +1/+1
// counters on it" (#7429). Other kinds of counters are left out: Cursed
// Recording's seventh time counter deals 20 damage to its controller.
var counterThresholdCheck = regexp.MustCompile(`\bif [a-z][a-z ,'-]*? has (?:two|three|four|five|six|seven|eight|nine|ten|\d+) or more \+1/\+1 counters on it\b`)

// counterThreshold reports an effect-side counterThresholdCheck; an
// intervening one (CR 603.4) was already true when it triggered.
func counterThreshold(item *StackItemView) bool {
	eff := strings.ToLower(item.Label)
	if item.AbilityText != "" {
		if eff = effectClause(item.AbilityText); strings.HasPrefix(eff, "if ") {
			return false
		}
	}
	return counterThresholdCheck.MatchString(eff)
}

// controlsPowerFloorCheck matches a check that its controller controls
// a creature with at least some power, "if you control a creature with
// power 4 or greater" (#7415), that their creatures have a total power
// ("if creatures you control have total power 10 or greater", Finneas,
// Ace Archer; Ultra Magnus's "if those creatures have total power 8 or
// greater"), or that one creature has it ("then if Cloud has power 7 or
// greater", Viv Vision's "draw a card if her power is 4 or greater"),
// #7428. A spell's power ("if that spell's power is 4 or greater",
// Eshki) is the card's on the stack, which no pump reaches.
var controlsPowerFloorCheck = regexp.MustCompile(`\bif (?:you control (?:a|an|another|two or more|three or more) [a-z ]*?with power|(?:creatures you control|those creatures) have total power|[a-z][a-z ,'-]*? has power|(?:its|her|his|[a-z][a-z ,'-]*?'s) power is) \d+ or greater\b`)

// powerFloorMatch is the text of an effect-side controlsPowerFloorCheck
// (Scalestorm Summoner's "if you control a creature with power 4 or
// greater"), or "" for none. One that opens the effect, right after the
// trigger condition (Ferocious), is an intervening "if" (CR 603.4): it
// was already true when the ability triggered, and a pump can't make it
// so.
func powerFloorMatch(item *StackItemView) string {
	if item.AbilityText == "" {
		return controlsPowerFloorCheck.FindString(strings.ToLower(item.Label))
	}
	eff := effectClause(item.AbilityText)
	if strings.HasPrefix(eff, "if ") {
		return ""
	}
	m := controlsPowerFloorCheck.FindString(eff)
	// Tribute to the World Tree's "draw a card if its power is 3 or
	// greater. Otherwise, put two +1/+1 counters on it" pays either
	// way, and a pump first trades the counters for the card.
	if strings.Contains(m, "spell's power") || strings.Contains(eff, "otherwise") {
		return ""
	}
	return m
}

// anyCreatureFloor is a power floor one creature its controller controls
// meets, whichever it is: "if you control a creature with power 4 or
// greater", "… another creature with power …".
var anyCreatureFloor = regexp.MustCompile(`^if you control (?:a|an|another) (?:[a-z]+ )?creature with power\b`)

// powerFloorNumber is the N of a power floor, "… 4 or greater".
var powerFloorNumber = regexp.MustCompile(`(\d+) or greater$`)

// tokenPower is the printed power of a created creature token, "create
// a 4/1 black Skeleton", "create two 3/3 …" (#7433).
var tokenPower = regexp.MustCompile(`^create (?:a|an|one|two|three|four|five|\d+) (?:tapped )?(\d+)/(\d+) `)

// fabricateReminder is fabricate N's reminder text, lower-cased, for a
// trigger labelled "<name> — fabricate N" whose view prints no ability
// text with it (#10174), and "" otherwise. Plain string search, so the
// file's regexp count does not grow.
func fabricateReminder(item *StackItemView) string {
	label := strings.ToLower(item.Label)
	_, n, ok := strings.Cut(label, " — fabricate ")
	if !ok || strings.Contains(strings.ToLower(item.AbilityText), "fabricate") {
		return ""
	}
	if n = strings.TrimSpace(n); n == "" || strings.Trim(n, "0123456789") != "" {
		return ""
	}
	if n == "1" {
		return " (when this creature enters, put a +1/+1 counter on it or create a 1/1 colorless servo artifact creature token.)"
	}
	return " (when this creature enters, put " + n + " +1/+1 counters on it or create " + n + " 1/1 colorless servo artifact creature tokens.)"
}

// sacrificeBaseMax reads the N of a sacrifice of "creatures each with
// base power or toughness N or less" (Angelic Aberration, #10174): only
// a creature that small can be chosen (CR 208.4b reads the base size).
func sacrificeBaseMax(text string) (int, bool) {
	const key = "each with base power or toughness "
	_, rest, ok := strings.Cut(text, key)
	if !ok {
		return 0, false
	}
	n, _, ok := strings.Cut(rest, " or less")
	if !ok || n == "" || strings.Trim(n, "0123456789") != "" {
		return 0, false
	}
	return atoiSafe(n), true
}

// effectClause is a printed trigger's effect, lower-cased, without its
// quoted abilities, its trigger condition or an ability word before
// it: "Ferocious — At the beginning of combat on your turn, if you
// control …" is "if you control …".
func effectClause(abilityText string) string {
	s := abilityText
	if lead, rest, ok := strings.Cut(s, " — "); ok && !strings.ContainsAny(lead, ".,") {
		if l := strings.ToLower(rest); strings.HasPrefix(l, "when") || strings.HasPrefix(l, "at ") {
			s = rest
		}
	}
	return strings.ToLower(withoutQuotedAbilities(triggerEffectText(s)))
}

// powerComparison matches a comparison with a creature's power named by
// its owner, "if its power is less than this creature's power", "mana
// value less than or equal to Carmen's power" (#7393).
// readsNamedPower reports an amount that is a named creature's power, or
// its source's by pronoun: "where X is Halana and Alena's power", "where
// X is their power", "equal to his power" (#8123). "That creature's" and
// "the devoured creature's" power are the creature the event named, read
// as it last existed when it has left (One with the Kami's dying
// creature, CR 608.2h), and "equipped creature's" is a static's, so
// none of those is read.
func readsNamedPower(text string) bool {
	for _, p := range []string{"equal to his power", "equal to her power", "equal to their power"} {
		if strings.Contains(text, p) {
			return true
		}
	}
	// trig60: Krenko, Tin Street Kingpin's "Goblin tokens equal to
	// Krenko's power" and Jacked Rabbit's "equal to Jacked Rabbit's
	// power" read their source's power as they resolve, so a battle cry
	// or exalted pump on it first is more tokens.
	for rest := text; ; {
		i := strings.Index(rest, "equal to ")
		if i < 0 {
			break
		}
		rest = rest[i+len("equal to "):]
		clause, _, _ := strings.Cut(rest, ".")
		j := strings.Index(clause, "'s power")
		if j < 0 {
			continue
		}
		if namedOwner(clause[:j]) {
			return true
		}
	}
	for rest := text; ; {
		i := strings.Index(rest, "x is ")
		if i < 0 {
			return false
		}
		rest = rest[i+len("x is "):]
		clause, _, _ := strings.Cut(rest, ".")
		j := strings.Index(clause, " power")
		if j < 0 {
			continue
		}
		owner := clause[:j]
		if owner == "his" || owner == "her" || owner == "their" {
			return true
		}
		if !strings.HasSuffix(owner, "'s") || strings.ContainsAny(owner, ";:") {
			continue
		}
		if !slices.ContainsFunc([]string{"that ", "the ", "equipped ", "enchanted "}, func(p string) bool {
			return strings.HasPrefix(owner, p)
		}) {
			return true
		}
	}
}

// namedOwner reports whether owner, the words before "'s power" after
// "equal to", names one creature by its name or as "this creature": not
// "that creature", "the sacrificed creature", "target creature",
// "equipped creature" or "enchanted creature", and no more than four
// words, so a clause like "the number of …" is not read as one.
func namedOwner(owner string) bool {
	if owner == "" || strings.ContainsAny(owner, ";:,") || len(strings.Fields(owner)) > 4 {
		return false
	}
	for _, p := range []string{"that ", "the ", "equipped ", "enchanted ", "target ", "a ", "an ", "each ", "another ", "its "} {
		if strings.HasPrefix(owner, p) {
			return false
		}
	}
	return true
}

// doublesPower reports a doubling of a creature's power, "double its
// power", "double Tifa Lockhart's power", "double target creature's
// power", "double the power of target creature you control", "double the
// power and toughness of each creature you control" (#8150). A doubling
// of +1/+1 counters is not one, and the owner is at most four words, so
// "double strike until end of turn and deals damage equal to that
// creature's power" is not one either.
func doublesPower(text string) bool {
	for rest := text; ; {
		i := strings.Index(rest, "double ")
		if i < 0 {
			return false
		}
		rest = rest[i+len("double "):]
		if strings.HasPrefix(rest, "the power of ") || strings.HasPrefix(rest, "the power and toughness of ") ||
			strings.HasPrefix(rest, "its power") {
			return true
		}
		j := strings.Index(rest, "'s power")
		if j <= 0 {
			continue
		}
		owner := rest[:j]
		if len(strings.Fields(owner)) <= 4 && !strings.ContainsAny(owner, ".;:+/()0123456789") {
			return true
		}
	}
}

var powerComparison = regexp.MustCompile(`\bless than (?:or equal to )?[a-z][a-z ,'-]*?'s power\b`)

// dyingCardExile matches a dies trigger's plain exile of the dying card,
// "dies, exile it and …" or "dies, exile it." (#7100), and "dies, exile
// it, then return two creature cards at random …" (Moldgraf
// Monstrosity, #7390): what follows "then" happens whether or not the
// exile found the card (CR 608.2c).
var dyingCardExile = regexp.MustCompile(`\bdies, exile it(?: and\b|\.|$|, then\b)`)

// returnsDyingCard reports whether a printed clause returns the card that
// died to the battlefield (#10173, trig170): "dies or is put into exile,
// return that card to the battlefield" (Athreos, Shroud-Veiled), "dies,
// return that card to the battlefield" (Valkyrie's Call). Plain substrings,
// as TestCardTextRegexesOnlyFall allows no new expression here.
func returnsDyingCard(printed string) bool {
	for _, cond := range []string{"dies, ", "dies or is put into exile, "} {
		for _, what := range []string{"return that card to the battlefield", "return it to the battlefield"} {
			if strings.Contains(printed, cond+what) {
				return true
			}
		}
	}
	return false
}

// dyingCardTake matches an optional take of the dying card whose rest
// needs it, "dies, you may exile it. If you do, …" and "dies, you may
// pay {1} and exile it. If you do, …" (Nightmare Shepherd, Timothar,
// #7390). labelDyingCardTake is the same on a stack label alone,
// "<source> — exile it; if you do, …".
var (
	dyingCardTake      = regexp.MustCompile(`\bdies, you may (?:pay [^.;]*? and )?exile it\. if you do\b`)
	labelDyingCardTake = regexp.MustCompile(`^[^—]+ — (?:you may )?(?:pay [^;]*? and )?exile it; if you do\b`)
)

// permanentCardPut matches a permanent card put onto the battlefield
// (#7096): "return up to one target creature card from your graveyard
// to the battlefield", "put a permanent card with mana value 3 or less
// from your hand onto the battlefield". A land card has no mana cost and
// is not one; "return it" or "that card" (a blink) puts back what just
// left, so it is not one either.
var permanentCardPut = regexp.MustCompile(`\b(?:creature|permanent|artifact|enchantment|planeswalker|battle) cards?\b[^.;]*\b(?:on)?to the battlefield`)

// returnToBattlefield is a "return …" clause that ends on the
// battlefield, as far as its sentence goes.
var returnToBattlefield = regexp.MustCompile(`\breturn [^.;]*?\bto the battlefield`)

// dyingSelfReturns are the effects that return the dying card itself,
// as a stack label's effect or a printed trigger's: "return it to the
// battlefield …", "return it to its owner's hand".
var dyingSelfReturns = []string{"return it to the battlefield", "return this card to the battlefield",
	"return it to its owner's hand", "return it to your hand", "return this card to its owner's hand"}

// returnsDyingSelf reports a dying card's own return out of its owner's
// graveyard (trig105, ReturnsDyingSelf): undying's and persist's label,
// "Undying — return <name>", a label whose effect is one of
// dyingSelfReturns, or a printed "when this creature dies, [if …,]
// return it to the battlefield".
func returnsDyingSelf(item *StackItemView) bool {
	label := strings.ToLower(item.Label)
	if strings.HasPrefix(label, "undying — return ") || strings.HasPrefix(label, "persist — return ") {
		return true
	}
	_, effect, ok := strings.Cut(label, " — ")
	if !ok {
		effect = ""
	}
	printed := strings.ToLower(withoutReminder(strings.TrimSpace(item.AbilityText)))
	if i := strings.Index(printed, " dies, "); i >= 0 && strings.HasPrefix(printed, "when ") {
		printed = printed[i+len(" dies, "):]
		if strings.HasPrefix(printed, "if ") {
			if _, rest, ok := strings.Cut(printed, ", "); ok {
				printed = rest
			}
		}
	} else {
		printed = ""
	}
	for _, r := range dyingSelfReturns {
		if strings.HasPrefix(effect, r) || strings.HasPrefix(printed, r) {
			return true
		}
	}
	return false
}

// returnsCreatureCard reports whether the effect text returns a creature
// card to the battlefield (#7250): "return target creature card from
// your graveyard to the battlefield", or "return that card" / "return it"
// when the trigger's condition is a creature dying (Valkyrie's Call).
// A permanent card, a land or "them" may not be a creature, and a return
// to a hand is no return to the battlefield.
func returnsCreatureCard(text, abilityText string) bool {
	m := returnToBattlefield.FindString(text)
	if m == "" {
		return false
	}
	if strings.Contains(m, "creature card") {
		return true
	}
	if !strings.Contains(m, "return that card ") && !strings.Contains(m, "return it ") {
		return false
	}
	cond := strings.ToLower(abilityText)
	if i := strings.Index(cond, " dies, "); i >= 0 {
		cond = cond[:i]
	} else {
		return false
	}
	return strings.Contains(cond, "creature")
}

// readsWithCounter reports whether "with a +1/+1 counter" in text reads
// counters ("each creature you control with a +1/+1 counter on it",
// #6863) rather than putting one on a card it returns to the battlefield
// ("return that card to the battlefield … with a +1/+1 counter on it",
// and the stack label's "return it with a +1/+1 counter", #7250).
func readsWithCounter(text string) bool {
	const key = "with a +1/+1 counter"
	for from := 0; ; {
		i := strings.Index(text[from:], key)
		if i < 0 {
			return false
		}
		i += from
		start := strings.LastIndex(text[:i], ".") + 1
		if seg := text[start:i]; !strings.Contains(seg, "to the battlefield") && !strings.Contains(seg, "return ") {
			return true
		}
		from = i + len(key)
	}
}

// boostMissesPowerRead is whether a's counters or pump land only on its
// own source and b reads only its own source's power, and the two
// sources differ (#7045: Valgavoth's counter and Gleeful Arsonist's
// damage; Marauding Raptor's +2/+0 and Apex Altisaur's fight of a
// creature its controller doesn't control). Either order then does the
// same. Without both sources named it is not known to miss.
func boostMissesPowerRead(a, b TriggerTraits) bool {
	return a.BoostsSelf && b.ReadsOwnPower && a.Source != "" && b.Source != "" && a.Source != b.Source
}

// ownPowerSites reads, from the printed clause (or the label's effect
// when the view carries no clause), whether every counter and pump the
// trigger makes lands on its own source, and whether the only power of
// its controller's creatures it reads is its source's (#7045). It
// answers false whenever it cannot tell, so the power rules keep
// firing: "it" is the source only when the trigger condition names the
// source and nothing else ("Whenever this creature attacks, it gets
// +X/+0"); after "Whenever a nontoken creature you control enters" it
// is the creature that entered (The Great Henge), which may be the one
// whose power the other trigger reads.
func ownPowerSites(item *StackItemView, pu *PurposeView) (boostsSelf, readsOwn bool) {
	name := item.Label
	if i := strings.Index(name, " — "); i >= 0 {
		name = name[:i]
	} else {
		name = ""
	}
	printed := withoutQuotedAbilities(item.AbilityText)
	effect := triggerEffectText(printed)
	cond := ""
	if printed == "" {
		if i := strings.Index(item.Label, " — "); i >= 0 {
			effect = item.Label[i+len(" — "):]
		}
	} else if len(effect) < len(printed) {
		cond = printed[:len(printed)-len(effect)]
	}
	effect, cond, name = strings.ToLower(effect), strings.ToLower(cond), strings.ToLower(name)
	selves := []string{"this creature"}
	if name != "" {
		selves = append(selves, name)
		if i := strings.Index(name, ","); i > 0 {
			selves = append(selves, name[:i])
		}
	}
	condSelf := false
	for _, s := range selves {
		if strings.Contains(cond, s) {
			condSelf = true
		}
	}
	for _, other := range []string{"another", "a creature", "a nontoken", "a permanent", "target", "that creature",
		"enchanted", "equipped", "one or more", "your commander", "a token", "an ", "a ", "creatures"} {
		if strings.Contains(strings.TrimPrefix(strings.TrimPrefix(cond, "whenever "), "when "), other) {
			condSelf = false
		}
	}
	subjects := selves
	if condSelf {
		subjects = append(append([]string{}, selves...), "it")
	}

	counters := strings.Count(effect, "+1/+1 counter") - strings.Count(effect, "with a +1/+1 counter")
	pumps := strings.Count(effect, "gets +") + strings.Count(effect, "get +")
	own := 0
	for _, s := range subjects {
		own += strings.Count(effect, "+1/+1 counter on "+s) + strings.Count(effect, "+1/+1 counters on "+s) +
			strings.Count(effect, s+" gets +")
	}
	if counters+pumps > 0 {
		boostsSelf = own >= counters+pumps
	} else if pu != nil {
		boostsSelf = pu.SourceCounters > 0 && pu.EnteringCounters == 0
	}

	rest, reads := effect, 0
	for _, s := range subjects {
		// #7158: Jacked Rabbit's "tokens equal to this creature's
		// power" reads its source's power too.
		owner := s + "'s"
		if s == "it" {
			owner = "its"
			for _, p := range []string{"if her power is", "if his power is"} {
				reads += strings.Count(rest, p)
				rest = strings.ReplaceAll(rest, p, "")
			}
		}
		for _, p := range []string{s + " deals damage equal to its power", s + " fights target creature you don't control",
			s + " fights up to one target creature you don't control", "equal to " + owner + " power",
			// #7393: the target's power is not its controller's to raise.
			"its power is less than " + owner + " power", "less than or equal to " + owner + " power",
			// #7428: Viv Vision's "draw a card if her power is 4 or
			// greater", Cloud's "then if Cloud has power 7 or greater".
			"if " + owner + " power is", "if " + s + " has power",
			// #8150: Tifa Lockhart's "double Tifa Lockhart's power",
			// Overclocked Electromancer's "double its power" (CR 701.10b).
			"double " + owner + " power"} {
			reads += strings.Count(rest, p)
			rest = strings.ReplaceAll(rest, p, "")
		}
	}
	readsOwn = reads > 0 && !strings.Contains(rest, "fight") && !strings.Contains(rest, "power") &&
		!strings.Contains(rest, "toughness")
	return boostsSelf, readsOwn
}

// smallNumbers spells the counts card text prints as words.
var smallNumbers = []string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten",
	"eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen", "twenty"}

// numberWord reads a count written as digits or as a word, or 0.
func numberWord(w string) int {
	if n := atoiSafe(w); n > 0 {
		return n
	}
	for i, x := range smallNumbers {
		if w == x {
			return i
		}
	}
	return 0
}

// withoutReminder is text without its parenthesized reminder text.
func withoutReminder(text string) string {
	var b strings.Builder
	depth := 0
	for _, r := range text {
		switch {
		case r == '(':
			depth++
		case r == ')' && depth > 0:
			depth--
		case depth == 0:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// numberAfter is the count written right after key, "surveil 2", "mill
// three cards", or 0.
func numberAfter(text, key string) int {
	i := strings.Index(text, key)
	if i < 0 {
		return 0
	}
	rest := text[i+len(key):]
	end := strings.IndexAny(rest, " ,.;)")
	if end < 0 {
		end = len(rest)
	}
	return numberWord(rest[:end])
}

// numberBefore is the count written right before key, "twenty or more
// cards in your graveyard", or 0.
func numberBefore(text, key string) int {
	i := strings.Index(text, key)
	if i < 0 {
		return 0
	}
	head := text[:i]
	return numberWord(head[strings.LastIndexByte(head, ' ')+1:])
}

// lowLifeCeiling is the N of a check that a trigger's controller has N or
// less life, or exactly N, or 0 (#7658): Second Chance's "if you have 5 or
// less life", Near-Death Experience's "exactly 1 life", Cryptolith
// Fragment's "if each player has 10 or less life". An opponent's or "that
// player's" life is not one, nor is a check made as modes are chosen
// (Disciple of Perdition), before any trigger of the batch resolves.
func lowLifeCeiling(text string) int {
	if strings.Contains(text, "choose one") {
		return 0
	}
	head, _, _ := strings.Cut(text, " or less life")
	who := head[:max(strings.LastIndexByte(head, ' '), 0)]
	if strings.HasSuffix(who, "you have") || strings.HasSuffix(who, "each player has") {
		return numberBefore(text, " or less life")
	}
	_, rest, _ := strings.Cut(text, "you have exactly ")
	if w := strings.Fields(rest); len(w) > 1 && strings.HasPrefix(w[1], "life") {
		return numberWord(w[0])
	}
	return 0
}

// resetsLife reports a life total set to a number that does not depend on
// what it was (#7658): its controller's ("your life total becomes 5",
// Elderscale Wurm's 7, Touch of the Eternal's count of permanents), each
// player's (Arbiter of Knollridge), a target player's (Magister Sphinx,
// Torgaar), or "you lose all but 1 life" (Soulgorger Orgg). A gain after it
// is kept whoever the target is; a gain before it is wasted when the total
// is its controller's. "That player's" and "each opponent's" are not read,
// nor is a replacement that waits to happen (Nira, Hellkite Duelist).
func resetsLife(text string) bool {
	if strings.Contains(text, "would lose the game") {
		return false
	}
	for _, s := range []string{"your life total become", "each player's life total become",
		"target player's life total become", "you lose all but "} {
		if strings.Contains(text, s) {
			return true
		}
	}
	return false
}

// surveilReachesThreshold reports whether a surveil resolving before a
// self-mill threshold check (#6964, Cemetery Tampering) is the only way
// the check passes: the graveyard stays short after the check's own mill
// but the surveil's cards bring it there.
func surveilReachesThreshold(surveil, check TriggerTraits) bool {
	after := check.Graveyard + check.MillsSelf
	return after < check.GraveyardAtLeast && after+surveil.Surveils >= check.GraveyardAtLeast
}

// energyUse reads whether a trigger gives its controller energy, pays
// energy, or reads how much they have (#6942, #7068). A delayed trigger
// the ability sets up is not read: Satya's "at the beginning of the next
// end step, sacrifice that token unless you pay an amount of {E}" pays
// later, not as Satya's trigger resolves.
func energyUse(text string) (makes, spends, counts bool) {
	if i := strings.Index(text, "at the beginning of the next"); i >= 0 {
		text = text[:i]
	}
	makes = strings.Contains(text, "you get {e}")
	spends = energyPayment.MatchString(text)
	counts = strings.Contains(text, "amount of {e} you have") ||
		// Razorfield Ripper's label, "you get {E}, then it gets +X/+X".
		strings.Contains(text, "{e}, then it gets +x/+x")
	return makes, spends, counts
}

// energyPayment matches a payment of energy: "pay {e}{e}", "pay an
// amount of {e}", "pay one or more {e}", and a number before the symbol,
// as Blaster Hulk's "pay eight {e}" (#7068).
var energyPayment = regexp.MustCompile(`\bpay(?:s|ing)? (?:(?:any|an) amount of |one or more |(?:x|n|\d+|one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|fifty) )?\{e\}`)

// manaUse reads whether a trigger gives its controller mana or a mana
// token, asks them to pay mana, and asks them to pay life (#7491). As
// with energyUse, a delayed trigger the ability sets up is not read. It
// reads with plain string search, not new patterns (#7519's ratchet).
func manaUse(text string) (makes, pays, paysLife bool) {
	if i := strings.Index(text, "at the beginning of the next"); i >= 0 {
		text = text[:i]
	}
	makes = addsMana(text) || createsOwnManaToken(text)
	for rest := text; ; {
		i := strings.Index(rest, "pay ")
		if i < 0 {
			break
		}
		clause, _, _ := strings.Cut(rest[i+len("pay "):], ".")
		// "You may pay {1}", "you may pay {2}{U}". Energy ({E}) is not
		// mana, and "that player may pay {2}" (Smothering Tithe) is
		// another player's payment.
		if strings.HasSuffix(rest[:i], "you may ") && strings.HasPrefix(clause, "{") && !strings.HasPrefix(clause, "{e}") {
			pays = true
		}
		if strings.Contains(clause, " life") || strings.HasPrefix(clause, "life") {
			paysLife = true
		}
		rest = rest[i+len("pay "):]
	}
	// #7793: cumulative upkeep (CR 702.24a) is a payment its controller
	// may make or decline (and sacrifice the permanent) as the trigger
	// resolves: "Cumulative upkeep {1}" (Mystic Remora) pays mana,
	// "Cumulative upkeep—Pay 2 life" pays life. Energy is not mana.
	for rest := text; ; {
		i := strings.Index(rest, "cumulative upkeep")
		if i < 0 {
			break
		}
		rest = rest[i+len("cumulative upkeep"):]
		cost := strings.TrimLeft(rest, " —–-:")
		if strings.HasPrefix(cost, "{") && !strings.HasPrefix(cost, "{e}") {
			pays = true
		}
		if strings.HasPrefix(cost, "pay ") {
			clause, _, _ := strings.Cut(cost[len("pay "):], ".")
			if strings.Contains(clause, " life") || strings.HasPrefix(clause, "life") {
				paysLife = true
			}
		}
	}
	return makes, pays, paysLife
}

// addsMana reports mana added as the trigger resolves: "add {R}", "add
// {C}{C}", "add one mana of any color", "add X mana", "add that much
// mana".
func addsMana(text string) bool {
	words := strings.Fields(text)
	for i, w := range words {
		if (w != "add" && w != "adds") || i+1 == len(words) {
			continue
		}
		next := words[i+1]
		if strings.HasPrefix(next, "{") && !strings.HasPrefix(next, "{e}") {
			return true
		}
		if i+2 < len(words) && strings.HasPrefix(words[i+2], "mana") {
			switch next {
			case "one", "two", "three", "x", "much":
				return true
			}
		}
	}
	return false
}

// createsOwnManaToken reports a Treasure, Gold or Powerstone token, or an
// Eldrazi Spawn or Scion (which sacrifices for {C}), its controller
// creates: "create two Treasure tokens", "you create a Treasure token". "Target opponent creates a Treasure token" is another
// player's, and "for each Treasure you control" creates nothing.
func createsOwnManaToken(text string) bool {
	for _, sentence := range strings.FieldsFunc(text, func(r rune) bool { return r == '.' || r == ';' }) {
		i := strings.Index(sentence, "create")
		if i < 0 {
			continue
		}
		after := sentence[i:]
		made := false
		for _, kind := range []string{"treasure token", "gold token", "powerstone token", "eldrazi spawn", "eldrazi scion"} {
			made = made || strings.Contains(after, kind)
		}
		if !made {
			continue
		}
		before := strings.Fields(sentence[:i])
		if n := len(before); n == 0 || !othersMaker[before[n-1]] {
			return true
		}
	}
	return false
}

// othersMaker is the word before "creates" when the tokens are another
// player's.
var othersMaker = map[string]bool{"opponent": true, "opponents": true, "controller": true, "controllers": true}

// boardCount reports whether a trigger reads how many creatures,
// artifacts or tokens are on the battlefield, so one that makes them
// should resolve first, and whether it counts only creatures (#6799).
// "For each creature card in your graveyard" counts cards, not the
// board, and "for each creature destroyed this way" counts what the
// trigger itself did: a token made first is only one more thing for it
// to destroy. Nor is "flip a coin for each creature" a count (#7659):
// Rakdos, the Showstopper destroys the ones that come up tails.
func boardCount(text string) (counts, creaturesOnly bool) {
	creatures := strings.Contains(text, "for each attacking creature") || strings.Contains(text, "number of creatures") ||
		strings.Contains(text, "creatures you control get") || strings.Contains(text, "each creature you control") ||
		// "A +1/+1 counter on each Vampire you control" (#6766), and the
		// plural, "+1/+1 counters on each other creature you control"
		// (Canopy Gargantuan, #7307). "On each of up to two target
		// creatures" picks its creatures as it goes on the stack.
		strings.Contains(text, "+1/+1 counter on each") || pluralCountersOnEach(text) ||
		// Kinscaer Sentry's "where X is the number of attacking
		// creatures you control" and Rampaging Classmate's "for each
		// other attacking creature" (#7363). Lightmine Field's "equal to
		// the number of attacking creatures" damages the attackers, so
		// "you control" is required: a token first is more damage.
		strings.Contains(text, "number of attacking creatures you control") ||
		// Throne of the God-Pharaoh's "equal to the number of tapped
		// creatures you control" (#7404).
		strings.Contains(text, "number of tapped creatures") ||
		strings.Contains(text, "for each other attacking creature") ||
		// trig60: battle cry's "each other attacking creature gets
		// +1/+0" (Hero of Bladehold) and "attacking creatures you
		// control get +1/+1" pump the attackers there as they resolve
		// (CR 611.2c), so a token that enters attacking first is pumped.
		attackersPump(text)
	others := strings.Contains(text, "for each token") || strings.Contains(text, "number of artifacts")
	if !strings.Contains(text, " this way") && !strings.Contains(text, "flip a coin for each creature") {
		creatures = creatures || countsKind(text, "for each creature") || countsKind(text, "for each other creature")
		others = others || countsKind(text, "for each artifact")
	}
	return creatures || others, creatures && !others
}

// attackersPump reports a pump of every attacking creature (or every
// other one) until end of turn, whose set is fixed as it resolves (CR
// 611.2c): "each other attacking creature gets +1/+0" (battle cry),
// "each attacking creature gets +1/+0", "attacking creatures you control
// get +1/+1" (trig60).
func attackersPump(text string) bool {
	for _, p := range []string{"each other attacking creature gets +", "each attacking creature gets +",
		"attacking creatures you control get +", "other attacking creatures get +", "attacking creatures get +"} {
		if strings.Contains(text, p) {
			return true
		}
	}
	return false
}

// pluralCountersOnEach reports "+1/+1 counters on each …" that is not
// "on each of" some targets (#7307).
func pluralCountersOnEach(text string) bool {
	const key = "+1/+1 counters on each "
	for rest := text; ; {
		i := strings.Index(rest, key)
		if i < 0 {
			return false
		}
		rest = rest[i+len(key):]
		if !strings.HasPrefix(rest, "of ") {
			return true
		}
	}
}

// pumpedKind reads a team pump by creature type, "drakes you control
// each get +x/+x" or "goblins you control get +1/+0", as the type
// ("drake"), and "creatures you control each get +1/+1" as "" (every
// creature). ok is false for a text with no such pump, or one that
// pumps a kind that is not a creature type (artifacts, lands, tokens).
func pumpedKind(text string) (kind string, ok bool) {
	for _, verb := range []string{" you control each get +", " you control get +"} {
		i := strings.Index(text, verb)
		if i < 0 {
			continue
		}
		head := strings.TrimSpace(text[:i])
		if j := strings.LastIndexAny(head, " ,"); j >= 0 {
			head = head[j+1:]
		}
		switch head {
		case "creatures":
			return "", true
		case "", "artifacts", "lands", "enchantments", "permanents", "tokens", "planeswalkers":
			return "", false
		}
		switch {
		case strings.HasSuffix(head, "ves"): // elves, wolves, dwarves
			return strings.TrimSuffix(head, "ves") + "f", true
		case strings.HasSuffix(head, "s"):
			return strings.TrimSuffix(head, "s"), true
		}
		return "", false
	}
	return "", false
}

// teamGrantKind reads a team grant of an ability, "creatures you
// control gain trample", "other creatures you control gain double
// strike", "attacking creatures you control gain flying", as "" (every
// creature), and "Warrior creatures you control gain menace" or "other
// Villains you control gain flying" as the type ("warrior", "villain"),
// #7454. ok is false for a text with no such grant, a grant to targets
// chosen as it goes on the stack ("one or two target Klingons … you
// control gain"), and one narrowed by a quality a new token rarely has
// ("legendary creatures", "attacking modified creatures").
func teamGrantKind(text string) (kind string, ok bool) {
	for _, verb := range []string{" you control gain ", " you control each gain "} {
		i := strings.Index(text, verb)
		if i < 0 {
			continue
		}
		head := text[:i]
		if strings.Contains(afterLastOf(head, ".;:—"), "target") {
			return "", false
		}
		words := strings.Fields(afterLastOf(head, ".;:—,"))
		if len(words) == 0 {
			return "", false
		}
		last, prev := words[len(words)-1], ""
		if len(words) > 1 {
			prev = words[len(words)-2]
		}
		if last == "creatures" {
			switch prev {
			case "", "other", "attacking", "all", "have", "and", "then":
				return "", true
			case "legendary", "modified", "tapped", "untapped", "nontoken", "token", "your":
				return "", false
			}
			return prev, true
		}
		switch last {
		case "artifacts", "lands", "enchantments", "permanents", "tokens", "planeswalkers", "you":
			return "", false
		}
		switch {
		case last == "allies":
			return "ally", true
		case strings.HasSuffix(last, "ves"): // elves, wolves
			return strings.TrimSuffix(last, "ves") + "f", true
		case strings.HasSuffix(last, "oes"): // heroes
			return strings.TrimSuffix(last, "es"), true
		case strings.HasSuffix(last, "s"):
			return strings.TrimSuffix(last, "s"), true
		}
		return "", false
	}
	return "", false
}

// afterLastOf is s after the last rune of s found in chars, or all of
// s when there is none.
func afterLastOf(s, chars string) string {
	j := strings.LastIndexAny(s, chars)
	if j < 0 {
		return s
	}
	_, n := utf8.DecodeRuneInString(s[j:])
	return s[j+n:]
}

// countedSubtype is the creature type a "+1/+1 counter on each <type>"
// counts, "vampire" (#6766), or "" when it counts every creature.
func countedSubtype(text string) string {
	key := "+1/+1 counter on each "
	i := strings.Index(text, key)
	if i < 0 {
		key = "+1/+1 counters on each "
		if i = strings.Index(text, key); i < 0 {
			return ""
		}
	}
	word := text[i+len(key):]
	if j := strings.IndexAny(word, " ,."); j >= 0 {
		word = word[:j]
	}
	switch word {
	case "", "creature", "other", "attacking", "nontoken", "token":
		return ""
	}
	return word
}

// countsKind reports whether text has "for each <kind>" not followed by
// " card" (a card in a graveyard or a library is not on the board).
func countsKind(text, phrase string) bool {
	for rest := text; ; {
		i := strings.Index(rest, phrase)
		if i < 0 {
			return false
		}
		rest = rest[i+len(phrase):]
		if !strings.HasPrefix(rest, " card") {
			return true
		}
	}
}

// TriggerPrecedence is how much a should resolve before b, for a
// controller at life.
func TriggerPrecedence(a, b TriggerTraits, life int) float64 {
	var w float64
	for _, r := range triggerOrderRules {
		w += r.weight(a, b, life)
	}
	return w
}

// triggerOrderRule is one of the pairwise rules, with the words a
// suggestion's reason uses for it.
type triggerOrderRule struct {
	why    string
	weight func(a, b TriggerTraits, life int) float64
}

var triggerOrderRules = []triggerOrderRule{
	{"the hit that wins you the Star game first", func(a, b TriggerTraits, _ int) float64 {
		// #9686: the first departure that leaves a player with both
		// enemies out ends a Star game (ADR 0252 §3), and the state-based
		// actions run between the resolutions (CR 704.3), so the rest of
		// the batch never resolves. Weighed above every other rule: no
		// token or card later in the batch is worth the game.
		return 100 * b2f(a.StarWins && !b.StarWins)
	}},
	{"a hit that hands another player the Star game last", func(a, b TriggerTraits, _ int) float64 {
		// #9686: Hellrider's ping at an ally whose departure completes
		// another seat's pair goes after the ping at its controller's last
		// enemy, or the other seat wins first.
		return 100 * b2f(b.StarHandsWin && !a.StarHandsWin)
	}},
	{"a copy of every trigger before the triggers it copies", func(a, b TriggerTraits, _ int) float64 {
		// #6862: whatever resolves before Ulalek's trigger is not
		// there to copy. Weighed above the other rules: the copy
		// repeats the whole of what it copies.
		return 2 * b2f(a.CopiesTriggers && !b.CopiesTriggers)
	}},
	{"attacking tokens before what counts the players attacked", func(a, b TriggerTraits, _ int) float64 {
		// trig133 (#9868): Conclave Evangelist's myriad copies attack the
		// other opponents before Apothecary White counts the players
		// being attacked.
		return b2f(a.AttacksOthers && b.CountsAttackedPlayers && !a.CountsAttackedPlayers)
	}},
	{"tokens before what counts them", func(a, b TriggerTraits, _ int) float64 {
		if b.SacrificesBaseSmall {
			// #10174: Angelic Aberration's "create that many" counts the
			// creatures it sacrifices, not the board, so only a token
			// small enough to be sacrificed matters: "tokens before a
			// sacrifice of your choice" weighs that pair.
			return 0
		}
		if b.CountsAttacking && !a.MakesAttackers {
			// #7181: Orochi Soul-Reaver's Treasure and manifest are not
			// attacking, so Drana's "each attacking creature" misses
			// them (CR 508.4).
			return 0
		}
		if b.DoublesCounters && !a.MakesCounters {
			// #7414: Kalonian Hydra's "double the number of +1/+1
			// counters on each creature you control" doubles only the
			// counters already there: Threefold Thunderhulk's new Gnomes
			// have none (seed 830509, turn 11).
			return 0
		}
		if a.ReadsPowerAtLeast && b.Pumps && !b.ReadsPower {
			// #7415: Scalestorm Summoner's Dinosaur waits on "if you
			// control a creature with power 4 or greater", which
			// Kolaghan's +1/+0 first can make true. The Dinosaur isn't
			// attacking, so the +1/+0 gives it nothing this combat.
			return 0
		}
		if b.CountsTapped && !a.MakesTapped {
			// #7404: an untapped Spirit is not one of Throne of the
			// God-Pharaoh's tapped creatures.
			return 0
		}
		if b.CountsSubtype != "" {
			// #6766: a Saproling gets no counter "on each Plant".
			return b2f(a.MakesCreatures && strings.Contains(a.Creates, b.CountsSubtype))
		}
		if b.CountsCreatures {
			// #6799: a Treasure is not counted as a creature.
			return b2f(a.MakesCreatures && b.CountsBoard)
		}
		return b2f((a.MakesTokens || a.MakesCreatures) && b.CountsBoard)
	}},
	{"counters before what reads power", func(a, b TriggerTraits, _ int) float64 {
		if boostMissesPowerRead(a, b) {
			return 0
		}
		if b.ReadsPowerAtLeast {
			// #7044: Kalonian Hydra's counters before Goreclaw.
			return b2f(a.MakesCounters)
		}
		if a.CountersOnNewToken && !b.ReadsBoardPower {
			// #7180: Printlifter Ooze's new token misses Temur War
			// Shaman's fight of creatures already set.
			return 0
		}
		return b2f(a.MakesCounters && b.ReadsPower)
	}},
	{"counters before what reads them", func(a, b TriggerTraits, _ int) float64 {
		// #6863: a doubling or a proliferate both makes and reads
		// counters; a plain maker goes before it, not the reverse.
		return b2f(a.MakesCounters && !a.ReadsCounters && b.ReadsCounters)
	}},
	{"proliferate before a doubling of counters", func(a, b TriggerTraits, _ int) float64 {
		// #7095: Evolution Sage's proliferate before Mossborn Hydra's
		// "double the number of +1/+1 counters on this creature" (seed
		// 94301, turn 8): n counters become 2n+2, not 2n+1. Proliferate
		// chooses as it resolves and may leave the Hydra out, and a
		// doubling adds no counter where there was none, so it is
		// never worse.
		return b2f(a.Proliferates && !a.DoublesCounters && b.DoublesCounters)
	}},
	{"draws before discards", func(a, b TriggerTraits, _ int) float64 {
		if a.DiscardsHand || b.DiscardsHand {
			// #7453: April O'Neil's cards would go with the rest of the
			// hand Manabond discards, and Smellerbee's new cards are what
			// Wolf of Devil's Breach would discard after it.
			return 0
		}
		if b.DrawsOnEmptyHand && b.HandEmpty {
			// #7661: Flubs, the Fool draws only while the hand is empty.
			return 0
		}
		if b.DiscardsForNothing && b.HandEmpty {
			// trig135: with no cards in hand, Rotting Regisaur's discard
			// would take the card a draw first gives it.
			return 0
		}
		return b2f(a.Draws && (b.Discards || b.LandFromHand))
	}},
	{"a discard before your draws while your hand is empty", func(a, b TriggerTraits, _ int) float64 {
		// trig135: with no cards in hand, Rotting Regisaur's "discard a
		// card" before Phyrexian Arena's draw discards nothing, and the
		// card drawn is kept; the other way round it is discarded. With a
		// card in hand the draw goes first, as before any discard, for
		// the wider choice. A loot or a hand discard keeps its place.
		return b2f(a.DiscardsForNothing && a.HandEmpty && b.Draws && !b.DiscardsHand && (!b.Discards || b.DrawsOnEmptyHand))
	}},
	{"a draw that needs an empty hand before your other draws", func(a, b TriggerTraits, _ int) float64 {
		// #7661: with no cards in hand, Flubs, the Fool's "draw a card if
		// you have no cards in hand. Otherwise, discard a card" before
		// Tatyova's draw: two cards, where Tatyova first leaves none. With
		// a card in hand the draw goes first, as before any discard.
		return b2f(a.DrawsOnEmptyHand && a.HandEmpty && b.Draws && !b.DrawsOnEmptyHand)
	}},
	{"your hand discarded before you draw", func(a, b TriggerTraits, _ int) float64 {
		// #7453: Manabond's "discard your hand" before April O'Neil's
		// draw (seed 880507, turn 11), and before a loot's draw.
		// #9904: not a discard that draws back a card for every card
		// discarded this turn (Astonishing Spider-Man): a card drawn
		// before it comes back, and a loot's discard first adds one.
		return b2f(a.DiscardsHand && !a.CountsDiscardedThisTurn && b.Draws && !b.DiscardsHand && !b.RefillsHand)
	}},
	{"your discards before what counts the cards you've discarded this turn", func(a, b TriggerTraits, _ int) float64 {
		// #9904: Amber Gristle O'Maul's "discard your hand" before
		// Astonishing Spider-Man's "draw a card for each card you've
		// discarded this turn": nine cards back where Spider-Man first
		// draws one. Whatever a discard takes first is counted with the
		// hand Spider-Man discards, and nothing is lost by it.
		return b2f(a.Discards && !a.CountsDiscardedThisTurn && b.CountsDiscardedThisTurn)
	}},
	{"a chosen discard before your hand is discarded", func(a, b TriggerTraits, _ int) float64 {
		// #7453: Wolf of Devil's Breach discards one of the cards
		// Smellerbee's "discard your hand" takes anyway (seed 880305,
		// turn 6). A loot draws first, so it waits for the hand to go.
		return b2f(a.Discards && !a.Draws && !a.DiscardsHand && b.DiscardsHand)
	}},
	{"a count of an opponent's hand before they discard", func(a, b TriggerTraits, _ int) float64 {
		// trig60: Sword of War and Peace's "damage to that player equal
		// to the number of cards in their hand" before Sword of Feast and
		// Famine's "that player discards a card".
		return b2f(a.CountsOpponentHand && !a.OpponentDiscards && b.OpponentDiscards)
	}},
	{"draws before what counts your hand", func(a, b TriggerTraits, _ int) float64 {
		// trig60: Sword of Fire and Ice's or Ohran Frostfang's draw
		// before Sword of War and Peace's "you gain 1 life for each card
		// in your hand". A loot's discard takes one back, so it keeps
		// its place.
		return b2f(a.Draws && !a.Discards && !a.DiscardsHand && b.CountsOwnHand && !b.Draws)
	}},
	{"scry before draws", func(a, b TriggerTraits, _ int) float64 {
		return b2f(a.Filters && b.Draws && !a.Draws)
	}},
	{"life gain before life loss", func(a, b TriggerTraits, life int) float64 {
		if a.GainsLife <= 0 || b.LosesLife <= 0 {
			return 0
		}
		if life <= b.LosesLife {
			// Without the gain first the loss is lethal (CR 704.5a).
			return 10.5
		}
		return 0.5
	}},
	{"your lethal life loss last", func(a, b TriggerTraits, life int) float64 {
		// #7826: at 1 life, Midnight Reaper's "1 damage to you, draw a
		// card" is lethal wherever it goes (CR 704.5a), so the order
		// decides only what its controller has first. Last, Pitiless
		// Plunderer's Treasure and Grim Haruspex's card come before it,
		// with priority after each, to answer it with. A trigger that
		// loses life too keeps its place, and a gain goes first by "life
		// gain before life loss".
		if life <= 0 || b.LosesLife < life || b.GainsLife > 0 {
			return 0
		}
		return 1.5 * b2f(a.LosesLife == 0 && a.LosesLifeShare == 0)
	}},
	{"a loss of a share of life before life gain", func(a, b TriggerTraits, life int) float64 {
		// #7197: Dire Fleet Ravager's "a third of their life, rounded
		// up" before Lamentation's 3 life (seed 172000, turn 8, at 6
		// life: 7 left, not 6). A gain first only makes the share
		// larger. When the share would leave its controller at 0 (CR
		// 704.5a) the gain goes first instead.
		if a.LosesLifeShare > 0 && a.GainsLife <= 0 && b.GainsLife > 0 && !shareIsLethal(a.LosesLifeShare, life) {
			return 1
		}
		if a.GainsLife > 0 && b.LosesLifeShare > 0 && b.GainsLife <= 0 && shareIsLethal(b.LosesLifeShare, life) {
			return 10.5
		}
		return 0
	}},
	{"a halving of an opponent's life before their other losses", func(a, b TriggerTraits, _ int) float64 {
		// #7232: Shredder, Shadow Master's "that player loses half
		// their life, rounded up" before Yuriko's "each opponent loses
		// life equal to that card's mana value" (seed 270808, turn 6): at
		// 20 life, 3 then the half leaves 8, the half then 3 leaves 7. A
		// fixed loss first only shrinks the share, and the halving never
		// reaches its controller.
		return b2f(a.HalvesOpponentsLife && !a.OpponentsLose && b.OpponentsLose && !b.HalvesOpponentsLife)
	}},
	{"life gain before what checks life", func(a, b TriggerTraits, _ int) float64 {
		return b2f(a.GainsLife > 0 && b.ReadsLife)
	}},
	{"a low-life check or a life total reset before life gain", func(a, b TriggerTraits, _ int) float64 {
		// #7658: Second Chance's "if you have 5 or less life" is checked
		// again as it resolves (CR 603.4), so at 5 life Fountain of
		// Renewal's 1 life first loses the extra turn, and Form of the
		// Dragon's "your life total becomes 5" wastes a gain before it.
		// Weighed above "life gain before life loss", not above a lethal
		// loss.
		if a.LowLifeCeiling == 0 && !a.ResetsLife || b.GainsLife <= 0 {
			return 0
		}
		// Of two checks that gain life, the lower ceiling goes first:
		// Convalescent Care's 5 before Convalescence's 10.
		if a.GainsLife > 0 && b.LowLifeCeiling > 0 && b.LowLifeCeiling <= a.LowLifeCeiling {
			return 0
		}
		return 1
	}},
	{"removal before what counts deaths", func(a, b TriggerTraits, _ int) float64 {
		return b2f(a.CausesDeaths && b.CountsDeaths)
	}},
	{"pumps before what reads power", func(a, b TriggerTraits, _ int) float64 {
		// #6963: Trail of Mystery's +2/+2 before Temur War Shaman's
		// fight. A pump that also reads power keeps its place.
		if boostMissesPowerRead(a, b) {
			return 0
		}
		if b.ReadsPowerAtLeast {
			// #7044: a +2/+2 can bring a creature into Goreclaw's
			// "power 4 or greater"; two such pumps cancel.
			return b2f(a.Pumps && !a.ReadsPower && !a.ReadsPowerAtLeast)
		}
		return b2f(a.Pumps && !a.ReadsPower && b.ReadsPower)
	}},
	{"a count of creatures with power N or less before what raises power", func(a, b TriggerTraits, _ int) float64 {
		// #7291: Arabella, Abandoned Doll's "X is the number of creatures
		// you control with power 2 or less" before Gleam of Battle's
		// counters (seed 330801, turn 9) and Overclocked Electromancer's
		// doubling (seed 330809, turn 8). A power raise first can only
		// take a creature out of the count. Haazda Vigilante's "target
		// creature you control with power 2 or less" is checked again as
		// it resolves (CR 608.2b), so it goes before another raise, and
		// two such triggers cancel.
		return b2f(a.CountsPowerAtMost && b.RaisesPower)
	}},
	{"untap before a land returns to hand", func(a, b TriggerTraits, _ int) float64 {
		// #6962: Amulet of Vigor's untap before Simic Growth Chamber's
		// return, so the untapped land can be tapped for mana first.
		return b2f(a.Untaps && !a.ReturnsLand && b.ReturnsLand)
	}},
	{"lands before what counts them", func(a, b TriggerTraits, _ int) float64 {
		// #7044: Lumra's returned lands before Avenger of Zendikar's
		// "Plant for each land you control"; a land put onto the
		// battlefield only adds to the count.
		return b2f(a.PutsLands && !a.CountsLands && b.CountsLands)
	}},
	{"graveyard feeders before what counts the graveyard", func(a, b TriggerTraits, _ int) float64 {
		// #6964: a mill or a sacrifice only adds to a graveyard, so
		// what counts it later counts at least as many cards and card
		// types (Annihilator before Altar of the Goyf). A count that
		// feeds too (Cemetery Tampering's own mill) is weighed both
		// ways and cancels against another such trigger.
		if a.FeedsOthersGraveyard && b.CountsOwnGraveyard {
			// #7198: annihilator's sacrifice is the defending
			// player's; Demolisher Spawn counts only its controller's
			// graveyard (seed 170701, turn 11).
			return 0
		}
		return b2f(a.FeedsGraveyard && b.CountsGraveyard)
	}},
	{"a surveil before a graveyard check only its cards can reach", func(a, b TriggerTraits, _ int) float64 {
		// #6964: Aminatou's surveil 2 before Cemetery Tampering when
		// Tampering's own mill leaves the graveyard short of twenty
		// and the surveil's cards close the gap.
		return b2f(a.Surveils > 0 && !a.FeedsGraveyard && b.GraveyardAtLeast > 0 &&
			surveilReachesThreshold(a, b))
	}},
	{"a self-mill check before a surveil it would mill", func(a, b TriggerTraits, _ int) float64 {
		// #6964: otherwise the mill goes first. Surveiling first only
		// sets up the cards the mill then takes, and adds no more to
		// the graveyard than surveiling after it; surveiling after
		// sets up the next draw.
		return b2f(a.GraveyardAtLeast > 0 && a.MillsSelf > 0 && b.Surveils > 0 && !b.FeedsGraveyard &&
			!surveilReachesThreshold(b, a))
	}},
	{"an optional take of a dying card before its own move", func(a, b TriggerTraits, _ int) float64 {
		// #6964: Mimic Vat may exile Murderous Rider before the
		// Rider's trigger puts it on the bottom of its owner's
		// library; the Vat's "may" lets the player decline.
		return b2f(a.TakesDyingCard && !a.MovesDyingCard && b.MovesDyingCard)
	}},
	{"a count of your graveyard before a dying card leaves it", func(a, b TriggerTraits, _ int) float64 {
		// trig50: Hallowed Spiritkeeper's "X is the number of creature
		// cards in your graveyard" counts itself and the creatures that
		// died beside it, so it goes before Nightmare Shepherd's or Mimic
		// Vat's exile of one of them, and before a dying card's own "put
		// it on the bottom of its owner's library". The count moves no
		// card, so the take that follows finds the card all the same. A
		// count that takes or moves a dying card itself keeps its place.
		// A count that exiles its own card (Skyfisher Spider) would take
		// it from the Vat, so it keeps its place, and an exile of an
		// opponent's creature leaves the count alone.
		return b2f(a.CountsOwnGraveyard && !a.TakesDyingCard && !a.ExilesDyingCard && !a.MovesDyingCard && !a.ExilesItself &&
			(b.TakesDyingCard || b.ExilesDyingCard || b.MovesDyingCard) && !b.OpponentsDyingCard)
	}},
	{"a count of your graveyard before a dying creature returns itself", func(a, b TriggerTraits, _ int) float64 {
		// trig105: Skyfisher Spider's "gain 1 life for each creature card
		// in your graveyard" counts as it resolves (CR 608.2h), so it goes
		// before a creature that died beside it returns itself: undying,
		// persist, Enduring Curiosity, Ashcloud Phoenix. The count moves
		// none of those cards, so the return finds its card all the same.
		// A Spider's exile of its own card spares another creature's
		// return, and its own move of another card (Murderous Rider's "put
		// it on the bottom"), which the rule above leaves alone because the
		// Spider would take its card from Mimic Vat. A count that takes,
		// moves or returns a card itself keeps its place.
		if a.CountsOwnGraveyard && !a.ExilesItself && b.MovesDyingCard {
			return 0 // the rule above
		}
		other := a.Source == "" || a.Source != b.Source
		count := a.CountsOwnGraveyard && !a.TakesDyingCard && !a.ExilesDyingCard && !a.MovesDyingCard &&
			!a.ReturnsDyingSelf && !a.TakesFromOwnGraveyard
		return b2f(count && other && (b.ReturnsDyingSelf || b.MovesDyingCard) && !b.OpponentsDyingCard)
	}},
	{"a spell cast from what a trigger finds before a count of your spells", func(a, b TriggerTraits, _ int) float64 {
		// trig105: Chimil, the Inner Sun's end-step discover 5 casts the
		// card it finds (CR 701.57a), and that is one more spell cast this
		// turn when Murmuration's "create a Bird for each spell you've
		// cast this turn" counts as it resolves (CR 608.2h). The discover
		// may put the card in hand instead, so it is never worse first.
		return b2f(a.CastsFound && !a.CountsSpellsCast && b.CountsSpellsCast)
	}},
	{"counters on the creature that entered before what reads its size", func(a, b TriggerTraits, _ int) float64 {
		// #7101: Llanowar Reborn's graft before Pantlaza, Sun-Favored's
		// "discover X, where X is that creature's toughness" (seed
		// 103806, turn 4). The graft is a "may", and a larger X only
		// widens what the discover can find.
		return b2f(a.CountersOnEntering && !a.ReadsEnteringSize && b.ReadsEnteringSize)
	}},
	{"an optional take of a dying card before another exile of it", func(a, b TriggerTraits, _ int) float64 {
		// #7100: Mimic Vat may exile the creature before Patron of the
		// Vein's trigger exiles it (seed 104101, turns 9 and 10). Once
		// the Vat has it, the Patron's exile finds nothing, and its
		// counters are put on the Vampires all the same; the Vat's "may"
		// lets the player decline.
		return b2f(a.TakesDyingCard && !a.ExilesDyingCard && b.ExilesDyingCard)
	}},
	{"a return of a dying card before another trigger exiles it", func(a, b TriggerTraits, _ int) float64 {
		// #10173 (trig170): Athreos, Shroud-Veiled returns a creature with a coin
		// counter that died, and Mari, the Killing Quill exiles the same
		// card with a hit counter (seed 170002, turn 9). Once Mari has
		// it, Athreos's trigger finds no card to return (CR 400.7), and
		// the creature on the battlefield is worth more than the hit
		// counter. A dying card's own move (Murderous Rider's "put it on
		// the bottom") and a plain exile (Patron of the Vein) lose it the
		// same way. An optional take (Mimic Vat) can be declined, so it
		// keeps its place.
		return b2f(a.ReturnsDyingCard && !b.ReturnsDyingCard && !b.ReturnsDyingSelf &&
			(b.ExilesDyingCard || b.MovesDyingCard || b.MakesHitCounter && b.OpponentsDyingCard))
	}},
	{"energy before what spends or counts it", func(a, b TriggerTraits, _ int) float64 {
		// #6942: Razorfield Ripper both gets and counts energy; a plain
		// maker goes before it, not the reverse. Blaster Hulk gets
		// {E}{E} and may pay eight (#7068): it is not a plain maker, so
		// it is not put before the Ripper, whose +X/+X its payment
		// would shrink; that order is the player's call.
		return b2f(a.MakesEnergy && !a.SpendsEnergy && !a.CountsEnergy && (b.SpendsEnergy || b.CountsEnergy))
	}},
	{"mana before a payment of mana", func(a, b TriggerTraits, _ int) float64 {
		// #7491: Ramirez DePietro's two Treasures before Emperor Mihail
		// II's "you may pay {1}. If you do, create a 1/1 Merfolk", and
		// Malcolm's Treasure before Lifecrafter's Bestiary's "you may pay
		// {G}. If you do, draw a card". The payment is a cost paid as its
		// trigger resolves (CR 118.12), and a Treasure made first can be
		// tapped for it (CR 111.10a, 605.3a); made after, a tapped-out
		// player cannot pay.
		// The mana first only widens what can pay, as energy first does.
		// A maker that pays mana itself, or costs life before a payment
		// that also takes life, keeps its place.
		if !a.MakesMana || a.PaysMana || !b.PaysMana {
			return 0
		}
		return b2f(!(a.MakerLosesLife && b.PaysLife))
	}},
	{"a draw before a cumulative upkeep whose decline empties the library", func(a, b TriggerTraits, _ int) float64 {
		// #9312: Phyrexian Arena's draw before Thought Lash's cumulative
		// upkeep. Declined, Lash's "that player exiles all cards from
		// their library" triggers and goes on the stack above the draw,
		// so the draw then finds an empty library and its controller
		// loses (CR 704.5b). Paid, either order exiles one card and
		// draws one, and neither is better. So the draw first is never
		// worse, and by far when the player declines.
		if !a.Draws || a.DeclineEmptiesLibrary || !b.DeclineEmptiesLibrary {
			return 0
		}
		return 10.5
	}},
	{"a draw before a payment", func(a, b TriggerTraits, _ int) float64 {
		// #7793: Phyrexian Arena's draw before Mystic Remora's cumulative
		// upkeep {1}, Dark Confidant's card before Lifecrafter's
		// Bestiary's "you may pay {G}". The draw is mandatory either way,
		// adds no mana and spends none, so it can't change what pays;
		// first, the card is in hand when its controller decides whether
		// to pay. A draw that makes, pays or discards keeps its place, and
		// so does one that loses life before a payment of life (Arena's 1
		// could leave too little to pay, CR 119.4).
		if !a.Draws || a.Discards || a.DiscardsHand || a.MakesMana || a.PaysMana || a.PaysLife {
			return 0
		}
		if !b.PaysMana && !b.PaysLife {
			return 0
		}
		return b2f(!(a.LosesLife > 0 && b.PaysLife))
	}},
	{"a count of energy before what spends it", func(a, b TriggerTraits, _ int) float64 {
		// #7068: Razorfield Ripper before Filigree Racer. The Ripper
		// spends none, so its X counts the whole pool, and the {E} it
		// gets is there when the Racer pays. A spender that also makes
		// (Blaster Hulk) would add to the count, so it keeps its place.
		return b2f(a.CountsEnergy && !a.SpendsEnergy && b.SpendsEnergy && !b.MakesEnergy && !b.CountsEnergy)
	}},
	{"a hit counter before what removes one", func(a, b TriggerTraits, _ int) float64 {
		// #7474: Mari, the Killing Quill's "exile it with a hit counter on
		// it" before the "remove a hit counter from a card that player owns
		// in exile" her Rogues get, from the same combat damage step (seed
		// 7525301, turn 17). The removal is a "may", and each exile only
		// adds a card it can take its counter from; exiled first, the
		// opponent's own blocker pays for the card and two Treasures.
		return b2f(a.MakesHitCounter && b.SpendsHitCounter)
	}},
	{"a face-down creature before what turns one face up", func(a, b TriggerTraits, _ int) float64 {
		// #7067: Curator Beastie's manifest dread before Ugin's
		// Mastery's "you may turn a face-down creature you control
		// face up": a face-down maker only adds to what the "may"
		// chooses from.
		return b2f(a.MakesFaceDown && !a.TurnsFaceUp && b.TurnsFaceUp)
	}},
	{"permanents before what counts devotion", func(a, b TriggerTraits, _ int) float64 {
		// #7096: Metamorphosis Fanatic's reanimation before Gray
		// Merchant of Asphodel's drain (seed 94910, turn 9). Devotion
		// is read as the drain resolves (CR 700.5), and a permanent put
		// onto the battlefield only adds symbols to it. The Fanatic's
		// target is chosen as it goes on the stack (CR 603.3d), and its
		// "up to one" may return nothing, so first is never worse.
		return b2f(a.PutsPermanentCard && !a.ReadsDevotion && b.ReadsDevotion)
	}},
	{"counters on your creatures before damage to each creature", func(a, b TriggerTraits, _ int) float64 {
		// #7103, owner decision (2026-12-21): evolve before Raging
		// Swordtooth's "1 damage to each other creature" (seed 103800,
		// turn 15). Damage is lethal once it reaches the creature's
		// toughness (CR 704.5g), and the counter raises that
		// toughness first; the counter's own condition (evolve's
		// comparison, CR 702.100a) reads power and toughness, which
		// damage does not change. A counter on its source misses a
		// sweep that spares that source.
		if !a.CountersOnOwn || a.DamagesEachCreature || !b.DamagesEachCreature {
			return 0
		}
		return b2f(!(b.SparesSource && a.BoostsSelf && a.Source != "" && a.Source == b.Source))
	}},
	{"counters on your creatures before damage to your entering creature", func(a, b TriggerTraits, _ int) float64 {
		// trig116: Cathars' Crusade's counter on each creature you
		// control before Marauding Raptor's 2 damage to the creature
		// that entered. Damage is lethal once it reaches toughness (CR
		// 704.5g), and the counter raises it first; the damage reads
		// nothing the counter changes. Under Panharmonicon or Yarok each
		// copy of the damage resolved before the first counter, and a
		// 5/5 died. The owner settled the same trade for damage to each
		// creature (#7103).
		return b2f(a.CountersReachEntering && !a.DamagesOwnEntering && !a.DamagesEachCreature &&
			b.DamagesOwnEntering && !b.MakesCounters)
	}},
	{"pumps of your creatures before damage to each creature", func(a, b TriggerTraits, _ int) float64 {
		// #7267: Steel-Plume Marshal's "other attacking creatures you
		// control with flying get +2/+2" before the same player's
		// Lightmine Field's damage to each attacking creature (seed
		// 312200, turn 10). As with #7103's counters (the owner's
		// decision of 2026-12-21), the toughness is raised before the
		// damage is checked against it (CR 704.5g), and the pump lasts
		// until end of turn either way. A pump on its source misses a
		// sweep that spares that source.
		if !a.PumpsOwnToughness || a.DamagesEachCreature || !b.DamagesEachCreature {
			return 0
		}
		return b2f(!(b.SparesSource && a.BoostsSelf && a.Source != "" && a.Source == b.Source))
	}},
	{"damage to each creature before your new creatures", func(a, b TriggerTraits, _ int) float64 {
		// #7159, owner decision (2026-12-22), the counterpart of #7103:
		// Kozilek's Return's "5 damage to each creature" before Artisan
		// of Kozilek's reanimation (seed 160510, turn 10). A creature
		// put onto the battlefield after the damage is dealt is not
		// dealt it, so it is not destroyed by it (CR 704.5g); its
		// enters triggers happen either way. Damage counted by the board (tokens before what
		// counts them) keeps that rule's order.
		// A maker that exiles or returns its controller's own
		// permanents first keeps its place, as for a destroy (#7875).
		return b2f(a.DamagesEachCreature && !a.CountsBoard && b.MakesOwnCreature && !b.DamagesEachCreature && !b.MovesOwnPermanents)
	}},
	{"a copy summed from opponents' creatures before your damage to each creature", func(a, b TriggerTraits, _ int) float64 {
		// #8704: Benthic Anomaly's cast trigger before Kozilek's Return's
		// "5 damage to each creature" (seed 12600102, round 8). The damage
		// first killed two of the three creatures the copy would have
		// summed, and the token was a 5/6 instead of about 14/15. The copy
		// first is never worse against damage: a creature that survives
		// the damage is still there to choose, and the summed token's
		// toughness is at least that creature's, so the token survives
		// too. A destroy-all destroys the token as well, so it keeps its
		// place. Damage counted by the board (one more creature) keeps
		// its order.
		return b2f(a.CopiesChosenTotal && !a.DamagesEachCreature && b.DamagesEachCreature && !b.CountsBoard)
	}},
	{"your destroy-all before your new creatures", func(a, b TriggerTraits, _ int) float64 {
		// #7674, owner decision (2026-12-23), extending #7159's to its
		// controller's own destroy effects: Novablast Wurm's "destroy all
		// other creatures" before Razorkin Hordecaller's Gremlin, and
		// Rakdos, the Showstopper before Blessed Sanctuary's Unicorn. A
		// maker that counts, sacrifices or needs the creatures the destroy
		// would take first (Court of Embereth's "the number of creatures
		// you control") keeps its place.
		if a.DestroysEach == "" || a.CountsBoard || !b.MakesOwnCreature || b.DestroysEach != "" ||
			b.CountsOwnCreatures || b.SacrificesOwn || b.SacrificesChosen || b.ReadsPowerAtLeast ||
			b.MovesOwnPermanents || needsDestroyed(a.DestroysEach, b) {
			return 0
		}
		return b2f(destroyMayHit(a.DestroysEach, b))
	}},
	{"what your destroy-all takes before the destroy", func(a, b TriggerTraits, _ int) float64 {
		// #7876, the counterpart of #7674's exception: Dragonmaster
		// Outcast's "if you control six or more lands" is checked again
		// as it resolves (CR 603.4), so after Impending Disaster's
		// "destroy all lands" it makes no Dragon. The lands are destroyed
		// either way, and the destroy can't hit the Dragon, so the maker
		// goes first. A maker whose creature the destroy may also hit
		// (Hulk's artifacts and Thopter Spy Network's Thopter) gains
		// nothing that lasts and keeps its place. So does a need of
		// another player's permanents, which a destroy of its
		// controller's own lands only helps (Priest of the Blessed
		// Graf's "opponents who control more lands than you"), and a
		// count taken later (Hazezon Tamar's "at that time").
		if !a.MakesOwnCreature || a.DestroysEach != "" || b.DestroysEach == "" || b.CountsBoard {
			return 0
		}
		own := a
		own.NeedsPermanents = strings.Join(slices.DeleteFunc(strings.Split(a.NeedsPermanents, ";"), func(need string) bool {
			return strings.Contains(need, "opponent") || strings.Contains(need, "that time")
		}), ";")
		return b2f(needsDestroyedKind(b.DestroysEach, own) && !destroyMayHit(b.DestroysEach, a))
	}},
	{"your exile until it leaves before your sweep", func(a, b TriggerTraits, _ int) float64 {
		// #7875, decided 2026-12-24 (stated on the issue): Abdel Adrian,
		// Gorion's Ward's "exile any number of other nonland permanents
		// you control until Abdel Adrian leaves the battlefield" before
		// Novablast Wurm's "destroy all other creatures". The exiled
		// creatures escape the destroy, and come back when it destroys
		// Abdel; exiling none is as good as the destroy first. Day of
		// the Dragons (all of them, until it leaves) and Indoctrination
		// Attendant (one to hand, for a Mite the destroy then kills) are
		// worth what the board makes them, so they keep their places.
		// Damage dealt to each creature (Kozilek's Return) is the same
		// sweep, and kills what it would have exiled.
		if !a.ExilesOwnUntil || a.DestroysEach != "" || a.DamagesEachCreature || b.CountsBoard {
			return 0
		}
		return b2f(b.DamagesEachCreature || b.DestroysEach != "" && destroyMayHit(b.DestroysEach, TriggerTraits{}))
	}},
	{"a count of your graveyard before what takes from it", func(a, b TriggerTraits, _ int) float64 {
		// #7268: Graveblade Marauder's "loses life equal to the number
		// of creature cards in your graveyard" before Archpriest of
		// Shadows' "return target creature card from your graveyard to
		// the battlefield" (seed 312007, turn 11). The return's target
		// is chosen as it goes on the stack (CR 603.3d), so the count
		// first changes nothing it returns; a take first only shrinks
		// the count. A count that takes cards itself (Winter, Cynical
		// Opportunist) keeps its place, and a take that mills its
		// controller first (Teval, the Balanced Scale's "mill three
		// cards. Then you may return a land card") is a feeder, put
		// before the count by the feeder rule.
		// A count that is a condition checked as it resolves (Oversold
		// Cemetery's "if you have four or more creature cards in your
		// graveyard", CR 603.4) goes first even though it takes a card
		// too: its target is chosen as it goes on the stack (CR 603.3d),
		// and a take first can only fail the condition (#7288, seed
		// 331204, turns 14 and 15, before Barrow Ghoul).
		ownFeeder := b.FeedsGraveyard && !b.FeedsOthersGraveyard
		counts := a.CountsOwnGraveyard && (!a.TakesFromOwnGraveyard || a.ChecksOwnGraveyardSize)
		return b2f(counts && b.TakesFromOwnGraveyard && !ownFeeder)
	}},
	{"evolve before a boost of the others by the creature it compares", func(a, b TriggerTraits, _ int) float64 {
		// #7376: Pollywog Prodigy's evolve for End-Raze Forerunners
		// before End-Raze's "other creatures you control get +2/+2"
		// (seed 601012, turn 11). Evolve compares the two creatures as it
		// resolves (CR 702.100a, an intervening "if", CR 603.4); the boost
		// raises the evolving creature but spares the one that entered,
		// so first it can only fail the comparison. A boost from another
		// source reaches both, and keeps its place.
		return b2f(a.EvolvesFor != "" && b.BoostsOthers && b.SourceName == a.EvolvesFor)
	}},
	{"the entering creature's own counters before evolve compares with it", func(a, b TriggerTraits, _ int) float64 {
		// #10175: Whiptongue Hydra's "put a +1/+1 counter on this
		// creature for each creature destroyed this way" before another
		// creature's "Evolve — Whiptongue Hydra entered" (seed 170204,
		// turn 10). Evolve compares the two as it resolves (CR 702.100a,
		// an intervening "if", CR 603.4), so the entering creature made
		// bigger first can only pass the comparison. If the Hydra's
		// destroy takes the evolving creature, its counter is lost in
		// either order. Another creature's own boost keeps its place.
		grows := a.BoostsSelf && (a.RaisesPower || a.PumpsOwnToughness) && a.EvolvesFor == ""
		return b2f(grows && b.EvolvesFor != "" && a.SourceName == b.EvolvesFor)
	}},
	{"a token big enough for a power check before it", func(a, b TriggerTraits, _ int) float64 {
		// #7433: Gut, True-Soul Zealot's 4/1 Skeleton before Scalestorm
		// Summoner's "create a 3/1 red Dinosaur if you control a creature
		// with power 4 or greater" (trig22 audit, seed 850001, turn 4).
		// The floor is checked as the Summoner resolves (CR 608.2h). With
		// no other creature that big, the Summoner first makes nothing and
		// Gut first makes both. The pre-sort cannot see whether the floor
		// is already met, so the rule is weighed above "tokens before a
		// sacrifice of your choice": the wrong order here loses a whole
		// token, the other at most a choice of what to sacrifice. Any
		// creature adds to a total; a floor on one creature ("if Cloud
		// has power 7 or greater") no token meets.
		if !b.ReadsPowerAtLeast || !a.MakesOwnCreature || a.TokenPower <= 0 {
			return 0
		}
		return 2 * b2f(b.PowerFloorTotal || b.PowerFloorAny && a.TokenPower >= b.PowerAtLeast)
	}},
	{"tokens before a sacrifice of your choice", func(a, b TriggerTraits, _ int) float64 {
		// #7337: Mycoloth's Saprolings before Chitterspitter's "you may
		// sacrifice a token" (seed 470405, turns 7 to 10). The tokens
		// first only widen what the sacrifice can choose. A maker that
		// counts deaths (Vile Redeemer) or its controller's graveyard,
		// which the sacrifice can raise, keeps its place, as does a
		// maker of another player's tokens. "Each player sacrifices a
		// creature of their choice" is its controller's choice too
		// (#7580: Doomed Dissenter's Zombie before Fleshbag Marauder).
		maker := a.MakesTokens && !a.TokensForOthers && !a.SacrificesChosen && !a.CountsDeaths && !a.CountsGraveyard
		// #10174: Angelic Aberration sacrifices only creatures "each
		// with base power or toughness 1 or less". Cayth's granted
		// fabricate's 1/1 Servo first is one more it can trade for a
		// 4/4 Angel; a 4/4 token, a Treasure or a token of no printed
		// size can't be chosen, and keeps its place.
		if b.SacrificesBaseSmall {
			maker = maker && a.MakesCreatures && a.TokenSized &&
				(a.TokenPower <= b.SacrificeBaseMax || a.TokenToughness <= b.SacrificeBaseMax)
		}
		return b2f(maker && b.SacrificesChosen)
	}},
	{"a sacrifice of your choice before your forced sacrifice", func(a, b TriggerTraits, _ int) float64 {
		// trig135: Promise of Aclazotz's "you may sacrifice a non-Demon
		// creature. If you do, populate" before Encore's "sacrifice the
		// tokens" at the same end step (lcc-blood-rites, seeds 13513600–607).
		// The forced sacrifice takes its creatures either way, so the
		// choice first can spend one of them, and populate can still copy
		// one; after it, the choice must spend a creature that would have
		// lived. A choice that counts deaths or the graveyard the forced
		// sacrifice feeds keeps its place, as does a batch where either
		// trigger is both.
		choice := a.SacrificesChosen && !a.SacrificesOwn && !a.CountsDeaths && !a.CountsGraveyard
		return b2f(choice && b.SacrificesOwn && !b.SacrificesChosen)
	}},
	{"your exiled cards back before a sacrifice of your choice", func(a, b TriggerTraits, _ int) float64 {
		// #7403: Ghostway's "return the exiled creatures" before Birthing
		// Ritual's "you may sacrifice a creature" (seed 770307, turn 11),
		// and Gisa's put of the creature cards she exiled before Demonic
		// Taskmaster's "sacrifice a creature other than this creature"
		// (seed 770006, turn 11). The sacrifice is chosen as it resolves,
		// so the returned cards first only widen the choice; the Ritual's
		// "if you control a creature" was true when it triggered (CR
		// 603.4). A return that counts deaths or the graveyard the
		// sacrifice feeds keeps its place.
		back := a.ReturnsExiled && !a.SacrificesChosen && !a.CountsDeaths && !a.CountsGraveyard
		return b2f(back && b.SacrificesChosen)
	}},
	{"your exiled creatures back before what counts or grows your creatures", func(a, b TriggerTraits, _ int) float64 {
		// #8040: Flickerwisp's end-step return of your creature before
		// Brokers Ascendancy's "put a +1/+1 counter on each creature you
		// control", Dawnstrike Vanguard's counters on each other creature
		// or Alert Heedbonder's "1 life for each creature you control
		// with vigilance". The set and the count are read as the trigger
		// resolves (CR 608.2h), so the creature back first is one more
		// for them to reach; "tokens before what counts them" for a
		// creature that returns rather than one that is made. A return
		// that counts deaths or the graveyard keeps its place, and so
		// does one beside a trigger that destroys, damages or moves your
		// creatures, which the creature back first would only feed.
		back := a.ReturnsExiled && !a.SacrificesChosen && !a.SacrificesOwn && !a.CountsDeaths && !a.CountsGraveyard
		grows := b.CountsCreatures && b.CountsBoard && !b.ReturnsExiled && !b.CountsDeaths && !b.CountsGraveyard &&
			b.DestroysEach == "" && !b.DamagesEachCreature && !b.MovesOwnPermanents && !b.ExilesOwnUntil &&
			!b.SacrificesOwn && !b.SacrificesChosen
		return b2f(back && grows)
	}},
	{"a count of your creatures before your own sacrifice", func(a, b TriggerTraits, _ int) float64 {
		// #7404: Throne of the God-Pharaoh's "the number of tapped
		// creatures you control" before Stenchskipper's "sacrifice this
		// creature" (seed 770207, turn 6) and Mobilize's sacrifice of the
		// Warriors (seed 770202, turn 5). The count is made as it
		// resolves (CR 608.2h), and the sacrifice is forced either way,
		// so the count first is never smaller. A count that reads deaths
		// or the graveyard the sacrifice feeds keeps its place.
		counts := a.CountsOwnCreatures && !a.SacrificesOwn && !a.SacrificesChosen && !a.CountsDeaths && !a.CountsGraveyard
		return b2f(counts && b.SacrificesOwn && !b.CountsOwnCreatures)
	}},
	{"a check against an opponent before what grows your own", func(a, b TriggerTraits, _ int) float64 {
		// #7707: Keeper of the Accord's "if that player controls more
		// creatures than you, create a 1/1 white Soldier" is checked
		// again as it resolves (CR 603.4), so Thalisse's Spirits or a
		// return of your exiled creatures first can leave it with
		// nothing. Knight of the White Orchid's "more lands than you"
		// waits on Solemn Simulacrum's land, and Joined Researchers'
		// "more cards in hand than you" on a draw. Two checks that each
		// raise the count tie, and keep their place.
		return b2f(a.ChecksOpponentMore != "" && raisesOwnCount(b, a.ChecksOpponentMore))
	}},
}

// moveToImprove improves a batch too large to price every ordering of
// (#7094): it moves one trigger at a time to wherever the order's price
// rises most, until no move raises it. Swapping only neighbours stalled
// behind a trigger no rule orders against the mover: with Murderous
// Rider's "put it on the bottom" between them, Clavileño's Vampire Demon
// tokens stayed after ten of Cordial Vampire's "+1/+1 counter on each
// Vampire you control" (seed 94103, turn 8, an 18-trigger batch). A move
// that only ties is not made, so what no rule orders keeps its place.
// Every move strictly raises the price and the passes are bounded, so an
// intransitive batch cannot spin.
func moveToImprove(traits []TriggerTraits, order []int, life int) []int {
	n := len(order)
	// w(a, b) is what the price gains when trigger a resolves before
	// trigger b rather than after it.
	w := newPrecedenceTable(traits, life).gain
	for pass := 0; pass < n*n; pass++ {
		improved := false
		for i := 0; i < n; i++ {
			x := order[i]
			bestJ, bestGain := i, 1e-9
			// Earlier: x passes order[j..i-1].
			gain := 0.0
			for j := i - 1; j >= 0; j-- {
				gain += w(x, order[j])
				if gain > bestGain {
					bestJ, bestGain = j, gain
				}
			}
			// Later: order[i+1..j] pass x.
			gain = 0
			for j := i + 1; j < n; j++ {
				gain += w(order[j], x)
				if gain > bestGain {
					bestJ, bestGain = j, gain
				}
			}
			if bestJ == i {
				continue
			}
			if bestJ < i {
				copy(order[bestJ+1:i+1], order[bestJ:i])
			} else {
				copy(order[i:bestJ], order[i+1:bestJ+1])
			}
			order[bestJ] = x
			improved = true
		}
		if !improved {
			break
		}
	}
	// A move can carry a trigger past others it ties with (two Midnight
	// Reaper triggers swapped on their way past the Bastions' life
	// gain). Neighbours no rule orders go back to the order they came
	// in; each swap removes one inversion and leaves the price as it is.
	for swapped := true; swapped; {
		swapped = false
		for i := 0; i+1 < n; i++ {
			if a, b := order[i], order[i+1]; a > b && w(a, b) == 0 {
				order[i], order[i+1] = b, a
				swapped = true
			}
		}
	}
	return order
}

// shareIsLethal reports whether losing 1/share of life, rounded up,
// leaves 0 or less (#7197).
func shareIsLethal(share, life int) bool {
	return life-(life+share-1)/share <= 0
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// TriggerOrderScore is an ordering's price: the sum over every pair of
// how much the earlier should resolve before the later, less the
// reverse. traits is in resolution order.
func TriggerOrderScore(traits []TriggerTraits, life int) float64 {
	t := newPrecedenceTable(traits, life)
	var score float64
	for i := range traits {
		for j := i + 1; j < len(traits); j++ {
			score += t.gain(i, j)
		}
	}
	return score
}

// precedenceTable prices TriggerPrecedence once for each pair of distinct
// traits in a batch (trig119). A batch of many triggers is mostly copies:
// forty tokens entering beside Soul Warden, Impact Tremors, Cathars'
// Crusade and Marauding Raptor are 160 triggers of four kinds, and
// pricing every pair of them was 51,000 pairs, each through every rule,
// on every view of the prompt.
type precedenceTable struct {
	class []int       // class[i] is trigger i's index in the distinct traits
	w     [][]float64 // w[a][b]: precedence of class a over b, less the reverse
}

func newPrecedenceTable(traits []TriggerTraits, life int) precedenceTable {
	ids := make(map[TriggerTraits]int, len(traits))
	var distinct []TriggerTraits
	t := precedenceTable{class: make([]int, len(traits))}
	for i, tr := range traits {
		c, ok := ids[tr]
		if !ok {
			c = len(distinct)
			ids[tr] = c
			distinct = append(distinct, tr)
		}
		t.class[i] = c
	}
	t.w = make([][]float64, len(distinct))
	for a := range distinct {
		t.w[a] = make([]float64, len(distinct))
		for b := range distinct {
			if a != b {
				t.w[a][b] = TriggerPrecedence(distinct[a], distinct[b], life) - TriggerPrecedence(distinct[b], distinct[a], life)
			}
		}
	}
	return t
}

// gain is what the price gains when trigger i resolves before trigger j
// rather than after it: 0 for two triggers with the same traits.
func (t precedenceTable) gain(i, j int) float64 {
	return t.w[t.class[i]][t.class[j]]
}

// maxExhaustiveTriggerOrder is the largest batch whose every ordering is
// priced (6! = 720); a larger one is improved by moving one trigger at a
// time (moveToImprove).
const maxExhaustiveTriggerOrder = 6

// SuggestTriggerOrder is the best ordering of traits, given in the base
// resolution order, as indices into traits in resolution order. A tie
// keeps the base order, so a batch no rule reads is returned as given.
// sorted is whether it differs from the base order.
func SuggestTriggerOrder(traits []TriggerTraits, life int) (order []int, sorted bool) {
	n := len(traits)
	order = make([]int, n)
	for i := range order {
		order[i] = i
	}
	if n < 2 {
		return order, false
	}
	if n <= maxExhaustiveTriggerOrder {
		price := func(p []int) float64 {
			ts := make([]TriggerTraits, len(p))
			for i, x := range p {
				ts[i] = traits[x]
			}
			return TriggerOrderScore(ts, life)
		}
		best := price(order)
		cur := append([]int(nil), order...)
		bestPerm := append([]int(nil), order...)
		bestInv := 0
		permute(cur, 0, func(p []int) {
			// Among orders of the same price, the one nearest the base
			// order (fewest pairs swapped) wins, so triggers no rule
			// orders between them keep their places (#7068).
			s := price(p)
			if s > best+1e-9 || (s > best-1e-9 && inversions(p) < bestInv) {
				best, bestInv = s, inversions(p)
				copy(bestPerm, p)
			}
		})
		order = bestPerm
	} else {
		order = moveToImprove(traits, order, life)
	}
	for i, x := range order {
		if x != i {
			return order, true
		}
	}
	return order, false
}

// inversions counts the pairs p puts out of their base order.
func inversions(p []int) int {
	n := 0
	for i := range p {
		for j := i + 1; j < len(p); j++ {
			if p[i] > p[j] {
				n++
			}
		}
	}
	return n
}

// permute calls f with every permutation of p[k:], the identity first.
func permute(p []int, k int, f func([]int)) {
	if k == len(p) {
		f(p)
		return
	}
	for i := k; i < len(p); i++ {
		p[k], p[i] = p[i], p[k]
		permute(p, k+1, f)
		p[k], p[i] = p[i], p[k]
	}
}

// TriggerOrderSuggestedWhy names the rules an ordering (in resolution
// order) follows, "scry before draws; life gain before life loss", or ""
// when it follows none.
func TriggerOrderSuggestedWhy(traits []TriggerTraits, life int) string {
	// A pair of distinct traits a, b has a before b somewhere in the order
	// exactly when a's first place is before b's last (trig119). Two
	// triggers with the same traits weigh the same both ways round, so no
	// rule is used between them.
	var distinct []TriggerTraits
	var first, last []int
	ids := make(map[TriggerTraits]int, len(traits))
	for i, tr := range traits {
		c, ok := ids[tr]
		if !ok {
			c = len(distinct)
			ids[tr] = c
			distinct = append(distinct, tr)
			first = append(first, i)
			last = append(last, i)
		}
		last[c] = i
	}
	var whys []string
	for _, r := range triggerOrderRules {
		used := false
		for a := range distinct {
			for b := range distinct {
				if used {
					break
				}
				used = a != b && first[a] < last[b] && r.weight(distinct[a], distinct[b], life) > r.weight(distinct[b], distinct[a], life)
			}
		}
		if used {
			whys = append(whys, r.why)
		}
	}
	return strings.Join(whys, "; ")
}

// TriggerOrderValue bounds a score into (0.1, 0.9) around 0.5, the price
// the heuristic gives the declared order, so an ordering never outbids an
// answer of another kind.
func TriggerOrderValue(score float64) float64 {
	return 0.5 + 0.4*score/(1+math.Abs(score))
}

// triggerEffectText is a printed trigger's effect clause: the text after
// its condition ("Whenever another creature you control enters, Purphoros
// deals 2 damage to each opponent." → "Purphoros deals 2 damage to each
// opponent."). A clause with no condition is returned whole.
func triggerEffectText(s string) string {
	l := strings.ToLower(s)
	for _, cond := range []string{"when", "whenever", "at the beginning", "at "} {
		if strings.HasPrefix(l, cond) {
			if i := strings.Index(s, ", "); i >= 0 {
				return s[i+2:]
			}
			return s
		}
	}
	// "Landfall — Whenever a land you control enters, ..."
	if i := strings.Index(l, "— whenever"); i >= 0 {
		if j := strings.Index(s[i:], ", "); j >= 0 {
			return s[i+j+2:]
		}
	}
	return s
}

// withoutQuotedAbilities drops the quoted abilities from a printed
// clause (#6751): an investigate's reminder 'It's an artifact with "{2},
// Sacrifice this token: Draw a card."' says what the Clue does later,
// not what the trigger does now, so the trigger is not a draw or a
// sacrifice, a Food maker is not a life gain, and a Blood maker is not a
// discard. The rest of a reminder stays: connive's "(Draw a card, then
// discard a card. …)" is what the trigger does.
func withoutQuotedAbilities(s string) string {
	if !strings.ContainsAny(s, "\"“") {
		return s
	}
	var b strings.Builder
	quoted := false
	for _, r := range s {
		switch {
		case r == '"':
			quoted = !quoted
		case r == '“':
			quoted = true
		case r == '”':
			quoted = false
		case !quoted:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// hasPowerToughness reports whether text names a creature's size, "1/1",
// "2/2", "x/x": a token the trigger makes is a creature.
func hasPowerToughness(text string) bool {
	for i := 1; i+1 < len(text); i++ {
		if text[i] != '/' || text[i+1] == '+' {
			continue
		}
		if isDigitOrX(text[i-1]) && isDigitOrX(text[i+1]) {
			return true
		}
	}
	return false
}

func isDigitOrX(b byte) bool { return b >= '0' && b <= '9' || b == 'x' }

// lifeAmount is the number around key in text: after "gain " ("gain 3
// life", "gain 1 life"), before "damage to you" ("1 damage to you").
// One when the key is there with no number, zero when it is not.
func lifeAmount(text, key string) int {
	i := strings.Index(text, key)
	if i < 0 {
		return 0
	}
	if key == "gain " || key == "you lose " {
		rest := text[i+len(key):]
		if !strings.Contains(rest, "life") {
			return 0
		}
		n := leadingInt(rest)
		if n == 0 {
			return 1
		}
		return n
	}
	// The number before the key: "deals 1 damage to you".
	j := i - 1
	for j >= 0 && text[j] == ' ' {
		j--
	}
	end := j + 1
	for j >= 0 && text[j] >= '0' && text[j] <= '9' {
		j--
	}
	if n := atoiSafe(text[j+1 : end]); n > 0 {
		return n
	}
	return 1
}

func leadingInt(s string) int {
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	return atoiSafe(s[:end])
}

func atoiSafe(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0
		}
		n = n*10 + int(s[i]-'0')
		if n > 1000 {
			return 1000
		}
	}
	return n
}

// stampTriggerOrderSuggestions fills TriggerOrderSuggested (and its why)
// on every trigger_order prompt of an assembled view (#6689). The base
// order is the one a batch the game orders itself takes: collected order
// onto the stack, so the last collected resolves first. Each trigger's
// source is looked up among the public zones (battlefield, graveyards,
// exile, command zones) for its declared row purpose; a hidden source is
// read from its label alone.
func stampTriggerOrderSuggestions(v *GameView) {
	var pending map[string]*StackItemView
	var read triggerTraitsReads
	for ci := range v.PendingChoices {
		c := &v.PendingChoices[ci]
		if c.Kind != "trigger_order" || len(c.TriggerOptions) < 2 {
			continue
		}
		life, yard, handEmpty := 0, 0, false
		owner := c.Chooser
		if c.OnBehalfOf != "" {
			owner = c.OnBehalfOf
		}
		for i := range v.Seats {
			if v.Seats[i].ID == owner {
				life = v.Seats[i].Life
				yard = ZoneSize(&v.Seats[i].Graveyard)
				handEmpty = ZoneSize(&v.Seats[i].Hand) == 0
			}
		}
		ownTurn := v.Turn.ActiveSeat >= 0 && v.Turn.ActiveSeat < len(v.Seats) && v.Seats[v.Turn.ActiveSeat].ID == owner
		n := len(c.TriggerOptions)
		base := make([]string, n)
		traits := make([]TriggerTraits, n)
		items := make([]*StackItemView, n)
		if pending == nil {
			pending = make(map[string]*StackItemView, len(v.PendingTriggers))
			for i := range v.PendingTriggers {
				if _, ok := pending[v.PendingTriggers[i].ID]; !ok {
					pending[v.PendingTriggers[i].ID] = &v.PendingTriggers[i]
				}
			}
		}
		for i := range base {
			base[i] = c.TriggerOptions[n-1-i].ID
			item := pending[base[i]]
			if item == nil {
				item = &StackItemView{ID: base[i], Label: c.TriggerOptions[n-1-i].Label}
			}
			traits[i] = read.of(v, item)
			traits[i].Graveyard, traits[i].HandEmpty = yard, handEmpty
			if ownTurn {
				traits[i].OnOwnUpkeep()
			}
			StarDepartureTraits(v, owner, c.TriggerOptions[n-1-i].TakesOut, &traits[i])
			items[i] = item
		}
		withinFirstResolutions(items, traits)
		// #7394: Genesis Chamber's Myr is its controller's own when the
		// creature that entered is.
		if ownEntererInBatch(v, owner, items) {
			for i := range traits {
				if traits[i].TokensForEnterer {
					traits[i].TokensForOthers, traits[i].TokensForEnterer = false, false
					traits[i].MakesOwnCreature = traits[i].MakesCreatures
				}
			}
		}
		order, sorted := SuggestTriggerOrder(traits, life)
		c.TriggerOrderSuggested = make([]string, n)
		ordered := make([]TriggerTraits, n)
		for i, x := range order {
			c.TriggerOrderSuggested[i] = base[x]
			ordered[i] = traits[x]
		}
		if sorted {
			c.TriggerOrderSuggestedWhy = TriggerOrderSuggestedWhy(ordered, life)
		}
	}
}

// StarDepartureTraits sets t.StarWins and t.StarHandsWin from the
// players a trigger can take out (its option's takes_out, #9686): a
// player whose leaving, by itself, gives owner both enemies out is a win,
// and one whose leaving gives another player still in the game both
// enemies out hands that player the win (ADR 0252 §3). Both read the
// seats' star_enemies and who has left, so at any other table, where
// takes_out is absent, neither is set.
func StarDepartureTraits(v *GameView, owner string, takesOut []string, t *TriggerTraits) {
	if v == nil || len(takesOut) == 0 {
		return
	}
	seat := map[string]*PlayerView{}
	for i := range v.Seats {
		seat[v.Seats[i].ID] = &v.Seats[i]
	}
	for _, p := range takesOut {
		for i := range v.Seats {
			w := &v.Seats[i]
			if w.Eliminated || w.ID == p || len(w.StarEnemies) != 2 {
				continue
			}
			e0, e1 := w.StarEnemies[0], w.StarEnemies[1]
			if e1 == p {
				e0, e1 = e1, e0
			}
			if e0 != p {
				continue
			}
			if other := seat[e1]; other == nil || !other.Eliminated {
				continue
			}
			if w.ID == owner {
				t.StarWins = true
			} else {
				t.StarHandsWin = true
			}
		}
	}
}

// TriggerOptionTakesOut is the takes_out of the trigger id on v's open
// trigger-order prompt, or nil.
func TriggerOptionTakesOut(v *GameView, id string) []string {
	for ci := range v.PendingChoices {
		c := &v.PendingChoices[ci]
		if c.Kind != "trigger_order" {
			continue
		}
		for i := range c.TriggerOptions {
			if c.TriggerOptions[i].ID == id {
				return c.TriggerOptions[i].TakesOut
			}
		}
	}
	return nil
}

// withinFirstResolutions reads a "the first or second time this ability
// has resolved this turn, <A>; otherwise, <B>" row by the branch its items
// take (#8725). Rose Room Treasurer's text names both a Treasure and "you
// may pay {X}", so manaUse reads it as a maker and a payer, and the "mana
// before a payment of mana" rule (#7491) leaves it beside Mentor of the
// Meek's "you may pay {1}". But while the row's count this turn, plus
// every item of it in the batch, is at most its N, each item resolves as
// the first branch (the count is per source object and read as it
// resolves), and the payment can't happen: it is a maker only. Past N,
// one of them pays, and the text's reading stands.
func withinFirstResolutions(items []*StackItemView, traits []TriggerTraits) {
	for i, it := range items {
		if it == nil || it.FirstResolutionsUpTo <= 0 || !traits[i].PaysMana {
			continue
		}
		k := 0
		for _, o := range items {
			if o != nil && o.SourceCardID == it.SourceCardID && o.Label == it.Label {
				k++
			}
		}
		if it.ResolvedThisTurn+k <= it.FirstResolutionsUpTo {
			traits[i].PaysMana = false
		}
	}
}

// triggerTraitsReads is one view's reads of its pending triggers'
// traits (#9310). A token flood's 320 triggers are four kinds, and
// TriggerTraitsOf, triggerRowPurpose and sourceLeftBattlefield read
// only a trigger's label, ability text and source, so each distinct
// triple is read once per view. The answer is the one a fresh read
// gives (TestTriggerTraitsReadsMatchAFreshRead).
type triggerTraitsReads struct {
	byKey map[triggerTraitsKey]TriggerTraits
}

type triggerTraitsKey struct {
	label, text, source string
}

// of is item's traits as stampTriggerOrderSuggestions reads them, before
// the seat's graveyard and hand are filled in.
func (r *triggerTraitsReads) of(v *GameView, item *StackItemView) TriggerTraits {
	k := triggerTraitsKey{item.Label, item.AbilityText, item.SourceCardID}
	if t, ok := r.byKey[k]; ok {
		return t
	}
	t := readTriggerTraits(v, item)
	if r.byKey == nil {
		r.byKey = make(map[triggerTraitsKey]TriggerTraits)
	}
	r.byKey[k] = t
	return t
}

// readTriggerTraits is one pending trigger's traits read afresh: its
// row purpose and text, and its departed source's power taken out.
func readTriggerTraits(v *GameView, item *StackItemView) TriggerTraits {
	t := TriggerTraitsOf(item, triggerRowPurpose(v, item))
	if sourceLeftBattlefield(v, item) {
		withoutDepartedSourcePower(&t)
	}
	return t
}

// sourceLeftBattlefield reports whether a pending trigger's source is
// no longer on the battlefield: a dies or leaves trigger (Juri, Master
// of the Revue's "When Juri dies"), whose source is read as it last
// existed there (CR 608.2h). A trigger with no source is not one.
func sourceLeftBattlefield(v *GameView, item *StackItemView) bool {
	if item.SourceCardID == "" {
		return false
	}
	for i := range v.Battlefield.Cards {
		if v.Battlefield.Cards[i].InstanceID == item.SourceCardID {
			return false
		}
	}
	return true
}

// withoutDepartedSourcePower takes a trigger whose source has left the
// battlefield out of the power rules where they read that source
// (#8285). Its read of its own power is of the power the source had as
// it last existed on the battlefield (CR 608.2h), which no counter or
// pump that lands afterwards changes: "When Juri dies, it deals damage
// equal to its power" deals the same after Cordial Vampire's counters
// as before them. And a counter or pump that lands only on its source
// lands on nothing: the source is gone (CR 400.7). A read of other
// creatures' power, and a counter on other creatures, keep their
// rules.
func withoutDepartedSourcePower(t *TriggerTraits) {
	if t.ReadsOwnPower {
		t.ReadsPower, t.ReadsOwnPower, t.ReadsBoardPower = false, false, false
	}
	if t.BoostsSelf {
		t.MakesCounters, t.Pumps, t.BoostsSelf = false, false, false
	}
}

// ZoneSize is how many cards a zone holds: its count, or its cards
// when the count is not filled.
func ZoneSize(z *ZoneView) int {
	return max(z.Count, len(z.Cards))
}

func pendingTriggerView(v *GameView, id string) *StackItemView {
	for i := range v.PendingTriggers {
		if v.PendingTriggers[i].ID == id {
			return &v.PendingTriggers[i]
		}
	}
	return nil
}

// rowLabelOfTrigger is a pending trigger's label as its source's ability
// row shows it: the card's name and the separator after it dropped from
// the front, and the first letter capitalised (game.abilityRowLabel).
// The label as it was when it doesn't start with the name.
func rowLabelOfTrigger(label, name string) string {
	if name == "" {
		return label
	}
	for _, sep := range []string{" — ", ": ", " - "} {
		if rest, ok := strings.CutPrefix(label, name+sep); ok {
			rest = strings.TrimSpace(rest)
			r, size := utf8.DecodeRuneInString(rest)
			if r == utf8.RuneError {
				return label
			}
			return string(unicode.ToUpper(r)) + rest[size:]
		}
	}
	return label
}

// triggerRowPurpose is the declared purpose of the triggered row on the
// item's source whose label is the item's, read from the public zones,
// or nil.
func triggerRowPurpose(v *GameView, item *StackItemView) *PurposeView {
	if item.SourceCardID == "" {
		return nil
	}
	zones := []*ZoneView{&v.Battlefield, &v.Exile}
	for i := range v.Seats {
		zones = append(zones, &v.Seats[i].Graveyard, &v.Seats[i].Command)
	}
	for _, z := range zones {
		for ci := range z.Cards {
			c := &z.Cards[ci]
			if c.InstanceID != item.SourceCardID {
				continue
			}
			// A row's label drops its card's name from the front
			// ("Phyrexian Arena — draw a card…" reads "Draw a card…"),
			// and a pending trigger's keeps it (#9312).
			rowLabel := rowLabelOfTrigger(item.Label, c.Name)
			for ri := range c.AbilityRows {
				r := &c.AbilityRows[ri]
				if r.Kind == "triggered" && (r.Label == item.Label || r.Label == rowLabel) {
					return r.Purpose
				}
			}
			return nil
		}
	}
	return nil
}

// OnOwnUpkeep reads an EachUpkeepDiscard trigger in a batch its
// controller orders on their own turn: the upkeep is theirs, so "that
// player discards" is their own discard, and a draw goes before it as
// before any (#9895). Nothing else changes.
func (t *TriggerTraits) OnOwnUpkeep() {
	if t.EachUpkeepDiscard {
		t.Discards, t.OpponentDiscards, t.DiscardsForNothing = true, false, true
	}
}

// SuggestedTriggerOrder is the order the view suggests for the
// trigger-order prompt choiceID (TriggerOrderSuggested, #6689), as
// stack-item IDs in resolution order, or nil when g has no such prompt.
// The room answers a "never" seat's prompt with it (#6721, ADR 0018's
// #1968 owner decision 2 as amended): the game cannot read the row
// purposes and labels the suggestion is made from, so it asks the view.
// Takes g's read lock; caller must not hold it.
func SuggestedTriggerOrder(g *game.Game, choiceID uuid.UUID) []uuid.UUID {
	view := ViewOfGame(g)
	want := choiceID.String()
	for i := range view.PendingChoices {
		c := &view.PendingChoices[i]
		if c.ID != want || c.Kind != string(game.PendingChoiceTriggerOrder) {
			continue
		}
		out := make([]uuid.UUID, 0, len(c.TriggerOrderSuggested))
		for _, s := range c.TriggerOrderSuggested {
			id, err := uuid.Parse(s)
			if err != nil {
				return nil
			}
			out = append(out, id)
		}
		return out
	}
	return nil
}
