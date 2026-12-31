package heuristic

// BodyConfig holds the switches and numbers for pumps, counters,
// tokens, copies, equipment and grants. Config embeds it.
type BodyConfig struct {
	// CounterTeamPumps prices a counter at an opponent's team-pump spell
	// (Overrun, Craterhoof Behemoth), cast by the active player before
	// its attack, by what the pump adds to that player's swing at the
	// bot: the added damage on the life curve, shared among the caster's
	// opponents, or the whole loss and CrackBackDeath when the pumped
	// swing kills the bot (counter_puts.go, #7203). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-pumpcountersflat`.
	CounterTeamPumps bool
	// PriceCounterMoves prices "{T}, Remove a +1/+1 counter from this
	// creature: Put a +1/+1 counter on another target creature you control"
	// by the counters its target ends up with (counter_move.go, #7150). Off,
	// the row keeps ActivateBase. On in DefaultConfig; off in BaselineConfig.
	PriceCounterMoves bool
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
	// ClampKillBeforeCast makes a clamp's killing equip priced over the
	// bar before the decision's single cast when the mana left, with the
	// untapped Treasures the bot's death payoffs make for the host
	// (`death_treasures`), still pays for the cast (clamp_before_cast.go,
	// judged84). Needs PriceClampDraws. Off (the baseline and
	// `heuristic-without:ClampKillBeforeCast`) Aftermath Analyst took both
	// lands, and Skullclamp beside two 1/1 Insects and Pitiless Plunderer
	// went unused that turn.
	ClampKillBeforeCast bool
	// ProliferateAgesTheirs has a proliferate name an opponent's permanent
	// whose only counters are age counters (proliferate_age.go, #7629). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:ProliferateAgesTheirs`.
	ProliferateAgesTheirs bool
	// PriceLandAuras prices an Aura on its controller's own land as the
	// enchantment it is when it is a removal target (pick_by_outcome.go,
	// #6719). Off (the zero value) it is worth Weights.AttachedAura.
	PriceLandAuras bool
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
	// ManifestKeepsCreature keeps part of a creature card manifested from
	// hand, which can be turned face up (library_pick.go, #7147). On in
	// DefaultConfig; off in BaselineConfig and the arena's `heuristic-
	// manifestdiscards`.
	ManifestKeepsCreature bool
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
	// TokenWeight is one token the purpose makes (a Treasure, a Clue).
	TokenWeight float64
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
	// HarmAuraSparesTeammate prices a harmful Aura (Purpose.Aura harm:
	// Kenrith's Transformation, Pacifism) on the bot's teammate's
	// permanent as one on the bot's own, at the host's worth lost, not
	// the flat OwnPermanentTarget (aura_host.go, #10136). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:HarmAuraSparesTeammate`.
	HarmAuraSparesTeammate bool
	// RestrictionAuraSkipsRestricted prices a harm Aura that only restricts
	// its host (Pacifism's "can't attack or block") at nothing on a host
	// that already has every restriction it imposes (restriction_aura.go,
	// #9304). Off, that host is priced as removal like any other. On in
	// DefaultConfig; off in BaselineConfig.
	RestrictionAuraSkipsRestricted bool
	// RestrictionAuraPricesWhatItTakes prices such an Aura on an opponent's
	// creature by the share of the creature's worth its restrictions take
	// (restriction_aura.go, #9336): its attacks, its blocks while the bot has
	// an attacker the host could block, and its activated and mana abilities
	// when the Aura stops those too. Its triggers and statics stay. Off, the
	// host is priced as removal of the whole creature. On in DefaultConfig;
	// off in BaselineConfig.
	RestrictionAuraPricesWhatItTakes bool
	// AuraSkipsDoomedHosts prices a buff Aura on one of the bot's own
	// permanents that the stack already removes (stack_doom.go) at
	// nothing, cast or put onto the battlefield (aura_host.go, #9328).
	// Off, the host keeps its share of its worth. On in DefaultConfig;
	// off in BaselineConfig.
	AuraSkipsDoomedHosts bool
	// ShareAuraBenefit prices a buff Aura on the bot's own creature at
	// auraBenefitShare of the host's worth, not all of it (aura_host.go,
	// #6612): +1/+1 on a creature does not add a second creature. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-fullaurahost`.
	ShareAuraBenefit bool
	// AuraRemovalRisk charges a buff Aura cast from hand at the bot's own
	// creature, in its own main phase, its worth times the chance an
	// opponent answers the host in response (aura_removal_risk.go,
	// #9626): per seat with a card in hand and mana open, each card one
	// with a small base share, more for each instant removal the seat has
	// shown. A warded host and an Aura that saves itself are exempt.
	AuraRemovalRisk bool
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
	// AttachRestOnce prices a first equip's hosts once a state for each
	// Equipment row, not once for each equip move that asks
	// (attach_rest_memo.go, perf8). It changes no decision, only how long
	// one takes: n hosts cost n² host prices. Off (BaselineConfig and
	// `heuristic-without:AttachRestOnce`) every equip move prices every
	// host again.
	AttachRestOnce bool
	// FirstEquipCountsTheMove credits a first equip onto a host the move
	// rule would take the Equipment off again with no more than what it adds
	// on the host it moves to, less the second equip (attach_host.go,
	// #9313). Off, that host keeps its own gain less the second equip. On
	// in DefaultConfig; off in BaselineConfig.
	FirstEquipCountsTheMove bool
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
	// PriceDoubleCounterRows prices the targets of an activated row that
	// doubles the counters on its target (Vorel of the Hull Clade) the way
	// PriceDoubleCounterPicks prices a pick (double_counter_row.go, #8442).
	// Off (`heuristic-without:PriceDoubleCounterRows`), the row's target is
	// priced as a harmful pick, an opposing creature by its size. On in
	// DefaultConfig; off in BaselineConfig.
	PriceDoubleCounterRows bool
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
	// PriceEvasionGrants prices the evasion a benefit until end of turn
	// gives an attacker before blockers (#4312, face_up_pump.go): a
	// declared "can't be blocked this turn" as the restriction it puts on
	// the creature, and a trample grant by the damage it puts over the
	// defender's biggest blocker. Off, neither adds to the attack.
	PriceEvasionGrants bool
	// PriceHasteTapRows prices haste granted until end of turn to the
	// bot's summoning-sick creature by the {T} ability it can then
	// activate (#4324, haste_tap.go; CR 302.6, 702.10c): the best row
	// costing only the tap and mana the bot still has after the grant,
	// at its declared purpose or ActivateBase, less the tapped blocker,
	// when that beats the attack the grant adds. Off, haste is worth
	// only the attack. Read only with PriceTemporaryEffects on.
	PriceHasteTapRows bool
	// PriceEntryCounters uses reliable fixed/X own-entry counters to price
	// the resolved creature body (#4322). Other replacements are not modelled.
	PriceEntryCounters bool
	// PriceSelfEvasion prices an untargeted row that makes its own
	// source unblockable this turn (Purpose.Pump with CantBeBlocked:
	// Ghostly Pilferer's discard, #6809, self_evasion.go) by the attack
	// it opens (pumpAttackGain), in place of ActivateBase or the answer
	// price of a combat grant with nothing to answer. Off (the zero
	// value) keeps those.
	PriceSelfEvasion bool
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
	// PriceTokenBodies prices each creature token a purpose declares
	// with its body (CreatureTokenPower/CreatureTokenToughness and
	// CreatureTokenKeywords) as the board prices a creature of that body,
	// summoning-sick, times TokenBodyShare, never below TokenWeight
	// (#7011, token_body.go). Off (BaselineConfig and the arena's
	// `heuristic-flattokens`) prices it at the flat TokenWeight.
	PriceTokenBodies bool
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
	// PriceFaceDownEntries prices the face-down 2/2s PriceFaceDownBodies
	// did not reach (#7916, face_down_body.go): those a spell or an enters
	// trigger puts down (Ethereal Ambush, Temur War Shaman), one for each
	// firing of an upkeep or end-step row (Veiled Ascension, Whisperwood
	// Elemental), and those taken from the bot's hand, less what the card
	// it would pick there is worth (Scroll of Fate). Needs
	// PriceFaceDownBodies. On in DefaultConfig. Off (BaselineConfig), each
	// is priced as if the card declared no face-down 2/2.
	PriceFaceDownEntries bool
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
	// FirstStrikeTeam credits a first-strike blocker with holding a
	// trampler in full, in the trample bound of a kill check, only when
	// the first strikers that could block it can kill it together
	// (trample.go, #6729). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-nofirststriketeam`.
	FirstStrikeTeam bool
	// CommanderReadsTeamGrowth adds, to an opposing commander's power in
	// the "next hit is lethal" read, the growth its controller's own
	// activated team rows (TeamCounters, TeamPump) can pay for on that
	// seat's next turn (team_growth_lethal.go, #7546): Olivia,
	// Opulent Outlaw's Treasure counters. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noteamgrowth`.
	CommanderReadsTeamGrowth bool
	// CommanderReadsHostPump adds, to an opposing commander's power in
	// the same read, the pump its attached Equipment's attack triggers
	// declare (Purpose.AttackerPump, host_attack_pump.go, #10293):
	// Razorfield Ripper's +X/+X with X its controller's energy. On in
	// DefaultConfig; off in BaselineConfig.
	CommanderReadsHostPump bool
	// HeldLethalAnswerKeepsMana keeps a held removal's mana from a take
	// at its whole price, not holdRemovalShare of it, when it targets an
	// opposing commander whose next hit kills the bot (held_spend.go,
	// host_attack_pump.go, #10293): Higure's ninjutsu spent the mana of a
	// Withering Torment held for Satya. On in DefaultConfig; off in
	// BaselineConfig.
	HeldLethalAnswerKeepsMana bool
	// CounterPaysBack takes off a counter's price what it hands the
	// countered spell's controller (counter_pays_back.go, #7977): Swan
	// Song's 2/2 Bird, Arcane Denial's two cards, An Offer You Can't
	// Refuse's two Treasures, declared as the spell target's `returns`.
	// Off (the baseline and `heuristic-without:CounterPaysBack`) Swan
	// Song countered a Lightning Bolt at the bot's face at 28 life.
	CounterPaysBack bool
	// PriceCountedBodies prices the cast of a creature whose size is a
	// count (Pyrogoyf, Lumra) at that count (cast_size.go, #7653). Off (the
	// baseline and the arena's `heuristic-without:PriceCountedBodies`) it
	// is a 0/0, as its card in hand reads.
	PriceCountedBodies bool
	// PriceCountedPower counts a Purpose.SizeCounts creature whose
	// toughness is printed and only its power is a count (Necrogoyf's
	// */4, Nightstalker Engine's */3; cast_size.go, #8451): its power is
	// the count and its toughness stays. Off (the baseline and
	// `heuristic-without:PriceCountedPower`) a nonzero toughness in the
	// view leaves the card a 0/4 however full the graveyards are.
	PriceCountedPower bool
	// PriceOffspring prices a cast that pays an offspring cost with the 1/1
	// token copy it makes (offspring.go, #7653). Off (the baseline and the
	// arena's `heuristic-without:PriceOffspring`) the paid cast prices as
	// the plain one.
	PriceOffspring bool
	// PriceTokenDoublers prices a card that doubles its controller's tokens
	// (Parallel Lives) by the tokens the bot expects to make
	// (token_doubling.go, #7654). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:PriceTokenDoublers`.
	PriceTokenDoublers bool
	// PriceEngineGrowth prices an opposing engine that grows its
	// controller's board a land at a time (Avenger of Zendikar's +1/+1
	// counter on each Plant, engine_growth.go, #6658, #6719) with the
	// growth a wipe or a removal of it denies over growthLands lands. Off
	// (the baseline and the arena's `heuristic-nogrowth`) the board is
	// priced as it stands, as before.
	PriceEngineGrowth bool
	// PriceCopies prices a pick a row copies (TargetPurpose.Copies:
	// Stella Lee, Twincast, Strionic Resonator) by what the copy does
	// (copy_value.go, #6758, #6667). Off, the arena's
	// `heuristic-nocopies`, the bot's own spell is priced as countered
	// and an ability on the stack at nothing, so neither copy is made. On
	// in DefaultConfig; off in BaselineConfig.
	PriceCopies bool
	// CopyCountsOriginalSweep prices the copy of a sweep by what it takes
	// of the board the original leaves (doomed_twice.go, #9182). Off (the
	// baseline and `heuristic-without:CopyCountsOriginalSweep`), the copy
	// was paid for every creature the original kills.
	CopyCountsOriginalSweep bool
	// PriceCopiedTeamCounters prices a copy of the bot's own triggered
	// row that declares team counters (Hakbal of the Surging Soul's
	// explore on each Merfolk, #6809, copy_value.go) by the counters it
	// puts. Off (the zero value) such a row's purpose prices nothing, so
	// its copy keeps the flat ActivateBase and is never made.
	PriceCopiedTeamCounters bool
	// DeathGrantOnCheapest prices a grant of a "when this creature dies"
	// payoff on a pick among the bot's own creatures by what losing each
	// costs, so the cheapest to lose wins (death_grant_pick.go, #8192,
	// judged-516c6d6a-538-s3: Clavileño's Demon grant on Viscera Seer, not
	// on the commander). Off, `heuristic-without:DeathGrantOnCheapest`, it
	// is priced by the host's body, as PriceOwnPickGain prices any other
	// grant. On in DefaultConfig; off in BaselineConfig.
	DeathGrantOnCheapest bool
	// PriceUndeclaredCounterPicks prices a trigger's pick_target whose
	// clause is declared neither Beneficial nor Harmful, and whose
	// wording only puts +1/+1 counters on target creature (Tenured
	// Inkcaster, Obsessive Skinner), as a Beneficial pick
	// (counter_picks.go, #7098): the bot's own creature first. Off, the
	// arena's `heuristic-undeclaredcounters`, the counter is priced as
	// removal and goes on an opponent's biggest creature, as before. On
	// in DefaultConfig; off in BaselineConfig.
	PriceUndeclaredCounterPicks bool
	// BeneficialSkipsHeldCounters ranks the bot's own permanent that
	// already has what a beneficial pick's counter grants (an everything
	// counter, or the keyword of a keyword counter, ADR 0101) below its
	// other permanents (held_counter_pick.go, #7536): Omo, Queen of
	// Vesuva's second everything counter on the same land adds nothing.
	// Off (the baseline and the arena's `heuristic-heldcounterblind`) the
	// first land offered wins the tie, marked or not.
	BeneficialSkipsHeldCounters bool
	// PriceCopyRetargets prices the bot's new target for a copy of a
	// spell that harms its pick (copy_retarget.go, #7099): its own
	// permanent at what losing it costs, and an opposing creature or
	// planeswalker the copy damages only where the stack's damage plus
	// the copy's kills it. Off, the arena's `heuristic-nocopyretargets`,
	// the pick is priced as a plain target, as before. On in
	// DefaultConfig; off in BaselineConfig.
	PriceCopyRetargets bool
	// CopySkipsStackKills prices a copy's pick at nothing when the damage
	// the stack already holds for it kills it on its own (#10234): a
	// storm copy of Grapeshot re-picked the 1-loyalty Elspeth its
	// original already kills, and the original was countered for want of
	// a target. Off, such a pick kept its full removal price.
	CopySkipsStackKills bool
	// CopyPaymentReadsTargets declines a may-pay of the bot's own that
	// makes its source a copy of another creature it controls (Aurora
	// Shifter's {E}{E}) when no candidate is worth more than the source
	// as it stands; a legendary one adds nothing (become_copy_payment.go,
	// #7532). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-copypaysblind`.
	CopyPaymentReadsTargets bool
	// EnergyBuysUsableJumpStart declines a may-pay of the bot's own energy
	// that gives a graveyard card jump-start (Filigree Racer) when its hand
	// is empty or it has the mana for no such card this turn
	// (idle_energy_payment.go, #9416). Off (the baseline and the arena's
	// `heuristic-without:EnergyBuysUsableJumpStart`) it always pays.
	EnergyBuysUsableJumpStart bool
	// SuspectSkipsSuspected prices a suspect pick (Nelly Borca) at an
	// opposing creature that is already suspected at nothing: it can't
	// become suspected again (CR 701.60d) (ward_targets.go, #7534). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-resuspects`.
	SuspectSkipsSuspected bool
	// CommanderCapCounters counts, under #2679's cap on removing an
	// opposing commander, the body its +1/+1 counters give: they don't
	// come back from the command zone (commander_cap_counters.go, #8195).
	// Off (the baseline and the arena's
	// `heuristic-without:CommanderCapCounters`) a 12/12 Valgavoth with 8
	// counters is capped at a fresh 4/4's price.
	CommanderCapCounters bool
	// PriceCountedTokens prices an activated row of the bot's own whose
	// creature tokens its source's state counts (Twitching Doll's Spider
	// per counter, #6665) by each token's declared size
	// (victim_dies.go). Off, the arena's `heuristic-novictimdies`, the
	// row keeps the flat activation price. On in DefaultConfig; off in
	// BaselineConfig.
	PriceCountedTokens bool
	// SacrificeReadsCountedTokens charges a sacrifice paid to another
	// source's cost the creature tokens the sacrificed permanent's own
	// counted-token activated row has banked (counted_tokens_bank.go,
	// #8006): Crowded Crypt's Zombie per corpse counter, not sold to
	// Trading Post for a card. Off, `heuristic-without:
	// SacrificeReadsCountedTokens`, it costs its board value. On in
	// DefaultConfig; off in BaselineConfig.
	SacrificeReadsCountedTokens bool
	// DecayedTokensWait keeps an instant-speed activation whose only
	// result is decayed creature tokens (Crowded Crypt's Zombies) for a
	// later window than the bot's own main phase, where they could
	// neither attack nor ever block (decayed_tokens_wait.go, #10172). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:DecayedTokensWait`.
	DecayedTokensWait bool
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
	// PriceModeTokenCopies prices a modal bullet's token copy of the bot's
	// own permanent by the copy it makes (spree_copy_mode.go, #8198): a
	// Spree bullet whose copy the legend rule takes is charged half
	// OwnPermanentTarget, and any other copy gets copyPickTie on its worth.
	// Off (the baseline) the pick keeps the flat OwnPermanentTarget.
	PriceModeTokenCopies bool
	// IdleKeywordGrants holds a self grant of a combat keyword until end
	// of turn (Boros Reckoner's first strike) in the bot's own turn after
	// combat, with nothing on the stack threatening the source, for the
	// stack, as an idle toughness pump waits (idle_keyword_grant.go,
	// #7274). Off (the baseline and `heuristic-idlekeywordgrant`) it
	// keeps the flat ActivateBase there.
	IdleKeywordGrants bool
	// PriceKeywordChoices prices "gains your choice of reach, trample, or
	// haste until end of turn" (Shifting Ceratops) by what the best of the
	// keywords does now, nothing when none does anything, and answers the
	// question with that keyword (keyword_choice.go, #7554). Off (the
	// baseline and `heuristic-keywordchoiceflat`) the row keeps the flat
	// ActivateBase and the first keyword is taken.
	PriceKeywordChoices bool
	// PriceKeywordCounters answers "put your choice of a first strike,
	// vigilance, or lifelink counter on it" (The Night of the Doctor,
	// Aragorn, Company Leader) by the keyword that stays: never one the
	// creature already has while another option adds one, and otherwise
	// the keyword worth most now, with a floor for one it lacks
	// (keyword_counter_pick.go, #7834). It needs PriceKeywordChoices. Off
	// (the baseline) the options are not priced and the first is taken.
	PriceKeywordCounters bool
	// CopyPickSeesToughness prices a copy of a creature whose toughness
	// is all counters (Walking Ballista) at nothing: it enters as a 0/0
	// and dies (copy_pick.go, #7286). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-copyzerobody`.
	CopyPickSeesToughness bool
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
	// MonstrousIdleEveryWindow prices a monstrosity row of a creature
	// already monstrous as idle in every window (data125): the row does
	// nothing (CR 701.37b). Off, an opponent's turn before blockers skips
	// the counter price and the monstrous check with it, so Hydra
	// Broodmaster's Monstrosity X=8 kept its X-scaled flat (+5.30) and
	// was taken three times in one game. On in DefaultConfig; off in
	// BaselineConfig.
	MonstrousIdleEveryWindow bool
	// ChargeGrantedSacrifice charges an unpriced, untargeted row that
	// another permanent grants, and that sacrifices its nontoken source,
	// for the source, as a priced row is charged (granted_sacrifice.go,
	// #7079): Gourmand's Talent's Food row no longer trades Sol Ring for 3
	// life. Off, the arena's `heuristic-freegrantedsacrifice`, the row
	// keeps the flat ActivateBase with its source free. On in
	// DefaultConfig; off in BaselineConfig.
	ChargeGrantedSacrifice bool
	// PriceXTokens prices the creature tokens a spell makes X of
	// (Purpose.TokensCounted "x", x_tokens.go, #8015): X tokens of the
	// declared body at the X the cast names. March of the Canonized was
	// +0.00 at every X and never cast. Off (BaselineConfig and
	// `heuristic-without:PriceXTokens`) the cast is priced as before the
	// tokens were declared.
	PriceXTokens bool
	// PriceTargetOpponentTokens prices the creature tokens a spell makes
	// one of for each creature its target opponents control
	// (Purpose.TokensCounted "target_opponents_creatures",
	// target_opponent_tokens.go, #10117): Call the Coppercoats' 1/1
	// Soldiers, counted from the opponents the cast names. Off
	// (BaselineConfig and `heuristic-without:PriceTargetOpponentTokens`)
	// the cast keeps the flat price of a card that declares no tokens.
	PriceTargetOpponentTokens bool
	// EarlyDeathGrowth keeps a blocker's sacrifice before combat damage
	// off sacrifice.go's "dying anyway" bar when an opposing team-counter
	// death payoff (Cordial Vampire) would grow the unblocked attackers
	// at the bot first (early_death_growth.go, #6700). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-earlydeaths`.
	EarlyDeathGrowth bool
	// PriceTeamCounters prices a row that doubles the +1/+1 counters on
	// each of the bot's creatures (Bristly Bill, Spine Sower) by the
	// counters it puts (team_counters.go, #6595), in place of the flat
	// ActivateBase. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-noengines6`.
	PriceTeamCounters bool
	// WaryOfOpenCounters plays around an opponent's open counter mana
	// with a key spell, the commander or a costly spell priced high: a
	// per-opponent estimate from its untapped blue sources, its hand and
	// the counters it has cast this game, and with the risk high another
	// cast first or a later turn (counter_wary.go, ADR 0246, #7978). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:WaryOfOpenCounters`.
	WaryOfOpenCounters bool
	// CounterWaryReadsLethal skips the counter play-around (counterWary's
	// wait and bait) when the opponents' next attack is lethal against
	// the blockers that will be home (heldLethalReach), since there is no
	// later turn to wait for (counter_wary_lethal.go, #10016). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:CounterWaryReadsLethal`.
	CounterWaryReadsLethal bool
	// ReadKnownCounters counts a counter the bot knows is in an
	// opponent's hand, castable with that seat's open mana, as at least a
	// high share of WaryOfOpenCounters' risk for a noncreature key spell
	// (counter_known.go, #8425). Off (the baseline and the arena's
	// `heuristic-without:ReadKnownCounters`) it is one more unseen card.
	ReadKnownCounters bool
	// CounterRiskSpent prices WaryOfOpenCounters' unseen-card chance as
	// the chance a counter is spent on the key spell, a measured share of
	// the chance one is held (counter_spent.go, #9957): at heuristic
	// tables a held counter met the bot's key spell about a third as often
	// as the estimate said. A counter the bot knows of (ReadKnownCounters)
	// keeps its own share. Off (the baseline and the arena's
	// `heuristic-without:CounterRiskSpent`) the held chance is the risk.
	CounterRiskSpent bool
	// CounterWaitCountsQueue gives WaryOfOpenCounters' wait test a key
	// spell's two-turn value when another key spell waits in hand and
	// next turn's mana pays only one of them (counter_wary_queue.go,
	// #8459): the lower-priced one is cast now as the other's bait, so the
	// turn's mana isn't spent on nothing. Off (the baseline and the
	// arena's `heuristic-without:CounterWaitCountsQueue`) each key spell
	// meets the one-turn test alone, and both wait.
	CounterWaitCountsQueue bool
	// CounterHoldCastsRock casts the best idle mana rock in the last main
	// phase of the bot's turn when WaryOfOpenCounters holds a key spell
	// for a later turn, unless the rock taps the mana the hand's instants
	// need (counter_wary_rock.go, #8681). Off (the baseline and the
	// arena's `heuristic-without:CounterHoldCastsRock`) the hold passes
	// with the rock in hand and the mana unused.
	CounterHoldCastsRock bool
	// CounterWaitBaitsPair casts the lesser of two waiting key spells now
	// when next turn's mana pays both of them (counter_wary_queue.go,
	// #8650): the risk next turn is the same, so one of them is the bait
	// either way, and waiting spends the turn's mana on nothing. Read only
	// with CounterWaitCountsQueue. Off (the baseline and the arena's
	// `heuristic-without:CounterWaitBaitsPair`) both wait.
	CounterWaitBaitsPair bool
	// CounterWarySkipsUncounterable keeps a cast the view marks as unable
	// to be countered (CardView.CantBeCountered, #9047) out of
	// WaryOfOpenCounters' key spells (counter_wary_uncounterable.go,
	// #9589): no hold, no bait before it, and no place in #8459's queue.
	// Dragonlord Dromoka waited a turn into 65% risk. Off (the baseline and
	// the arena's `heuristic-without:CounterWarySkipsUncounterable`) it is
	// played around like any other key spell.
	CounterWarySkipsUncounterable bool
	// CounterBaitCountsWait counts a turn WaryOfOpenCounters' wait test
	// holds a key spell toward counterMaxWaits when the turn's cast is a
	// bait, as a hold's pass is counted (counter_wary_bait_wait.go,
	// #9592): Living Death waited three turns behind baits and was never
	// cast. Off (the baseline and the arena's
	// `heuristic-without:CounterBaitCountsWait`) only a hold is counted.
	CounterBaitCountsWait bool
	// CounterHoldActivatesLoyalty lets a key spell held for a later turn
	// by WaryOfOpenCounters take the best loyalty activation priced over
	// PassThreshold before its pass (counter_wary_activate.go, #8619): no
	// counter answers an activation, and the turn's activation is lost
	// with the main phase. Off (the baseline and the arena's
	// `heuristic-without:CounterHoldActivatesLoyalty`) the hold passes.
	CounterHoldActivatesLoyalty bool
	// CounterWarByStake keeps a counter that would only protect a spell
	// of the bot's from an opponent's counter when that spell's stake,
	// what it would do for the bot, is below the KeepCounterThreat bar
	// (counter_war_stake.go, #8483). Off (the baseline and the arena's
	// `heuristic-without:CounterWarByStake`) a counter war is always
	// fought, whatever it is over.
	CounterWarByStake bool
	// CounterWarGuardsLethal never keeps a counter that would protect a
	// spell the bot cast this turn as its lethal line (lethalLine) from
	// an opponent's counter (counter_war_lethal.go, #8964: an
	// Overrun that killed a seat, Force of Negation'd while Counterspell
	// was held for +3.00). Off (the baseline and the arena's
	// `heuristic-without:CounterWarGuardsLethal`) the war is priced by
	// the spell's stake alone.
	CounterWarGuardsLethal bool
	// AnimateNeedsUntapped declines an ability that makes its own mana
	// source a creature until end of turn when the source is tapped or has
	// to tap to pay for it (animate_self_paid.go, #7632). Off (the baseline
	// and the arena's `heuristic-without:AnimateNeedsUntapped`) the row
	// keeps ActivateBase.
	AnimateNeedsUntapped bool
	// PriceLandAnimation prices a creature land's own animation row by
	// the fight the new creature makes (land_animate.go, #8351, #8352):
	// in the bot's own precombat main phase and beginning of combat, the
	// animated land's best attack; in an opponent's declare attackers
	// step, shieldLethalSave when the land as one more blocker turns
	// lethal combat damage into damage the bot survives. Off (the
	// baseline and `heuristic-without:PriceLandAnimation`) the row keeps
	// the flat ActivateBase, the turn's last mana sink.
	PriceLandAnimation bool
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
	// PriceMinusXPumps reads a +X/-X pick's -X (TargetPurpose
	// PumpToughnessIsMinusX, minus_x_pick.go, #10157: Chatterfang,
	// Squirrel General): the toughness it takes, and a pick it kills as a
	// harm, removal on an opposing creature and a loss on the bot's own.
	// Off (the baseline and `heuristic-without:PriceMinusXPumps`) every
	// pick is the declared benefit.
	PriceMinusXPumps bool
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
	// PriceFaceUpTapper prices "{T}: Turn target face-down attacking
	// creature you control face up." (Kaust) as a free turn-up made after
	// blocks, adds it to a face-down creature's attack that connects, and
	// charges its source for it when the source attacks instead
	// (face_up_tapper.go, #7644). The charge needs AttackKeepsHomeJobs. On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:PriceFaceUpTapper`.
	PriceFaceUpTapper bool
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
	// ManaValueAnimateTeamAsOwn reads a teammate's artifact as the bot's
	// own for PriceManaValueAnimate and its two own-pick switches
	// (mv_animate_team.go, #10039, data158): at Two-Headed Giant Karn's +1
	// killed the teammate's Clue and Darkmoss Bridge as 0/0s, over no pick.
	// Off (the baseline and `heuristic-without:ManaValueAnimateTeamAsOwn`)
	// a teammate's pick is priced as an opponent's.
	ManaValueAnimateTeamAsOwn bool
	// PriceElkRows prices the pick of the bot's own team's permanent by
	// an activated row that makes it lose all abilities and become a
	// creature with set base stats (Oko, Thief of Crowns' +1) by the
	// vanilla body it becomes less its worth now (elk_row.go, #10364,
	// data190: Oko's +1 made the bot's own 7/7 flying Wurm an Elk). Off
	// (the baseline and `heuristic-without:PriceElkRows`) such a pick is
	// worth the flat OwnPermanentTarget.
	PriceElkRows bool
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
	// PriceCasualtyCopy prices a cast that pays casualty with the copy it
	// makes, aimed at the best other pick the spell could take
	// (casualty_copy.go, #7719). Off (the baseline and the arena's
	// `heuristic-casualtynocopy`) the cast counts only the creature it
	// sacrifices, and Go for the Throat was held with Questing Beast,
	// Titania and Goreclaw in reach.
	PriceCasualtyCopy bool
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
	// PriceCountedCounters prices a pick's +1/+1 counters counted at
	// resolution (TargetPurpose.CountersPerControlled, Will of the
	// Sultai's one per land the caster controls, #8447,
	// counted_counters.go) by what that many add to the creature's body:
	// a gain at the bot's own, a loss at an opponent's. Off (the baseline)
	// they add nothing and the entry's other effects price the pick.
	PriceCountedCounters bool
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
	// ClampDeathReadsLibrary counts the cards a clamped creature's death
	// draws (its clamps, and the bot's enter-draw engines its dies tokens
	// fire) against the library: an equip that would let that death draw
	// the bot out is declined, and such a creature isn't declared into a
	// block that can kill it (clamp_death_library.go, #10232). Off, the
	// equip and the attack read no library.
	ClampDeathReadsLibrary bool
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
	// ClampHandKeepsDraws keeps a clamp in hand at its card plus the cards
	// its next kill draws (clampWorth) while the bot controls a creature,
	// not its commander, that the clamp kills (clamp_hand_keep.go, #8349).
	// Off (the baseline and `heuristic-without:ClampHandKeepsDraws`)
	// Frantic Search threw Skullclamp and kept a 1/3 beside a 1/1.
	ClampHandKeepsDraws bool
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
	// SacrificeKeepsGrants charges a creature the bot gives up for the
	// keywords and anthems it gives the bot's other creatures, from the
	// creatures the view says each static reaches (sacrifice_grant.go,
	// #7498). Off (the baseline and the arena's
	// `heuristic-sacgrantblind`) a lost keyword is not counted, and an
	// edict asked as a choose_cards prompt counts the creature's own body
	// and rows alone.
	SacrificeKeepsGrants bool
	// CopyIdleTriggers copies the bot's own trigger that makes a creature
	// token or destroys an opponent's creature, when the mana is idle
	// (idle_mana.go, #7150): a copy is made while the trigger is on the
	// stack or not at all. Off (the baseline and the arena's
	// `heuristic-idlecostskept`) a trigger that declares no purpose
	// is copied only above the instant-speed bar, which its flat price
	// never reaches.
	CopyIdleTriggers bool
	// OpposingEntryCounters prices an opposing permanent that gives each
	// creature its controller casts a +1/+1 counter by those counters
	// (opposing_yield.go, #6699).
	OpposingEntryCounters bool
	// StoredCountersMakeTokens lets a row that makes a token for its own
	// source's counters go at PassThreshold in the bot's own end step and
	// the one before its turn, the counters free, when nothing else uses
	// them or the mana (spent_counters.go, #7150: Spawning Pit). On in
	// DefaultConfig; off in BaselineConfig.
	StoredCountersMakeTokens bool
	// PriceCopyPicks prices each player's leg of a pick that copies one of
	// the permanents it names (choose_destination "copy", Benthic Anomaly,
	// foreign_picks.go, #6764) by what is named. Off (the baseline) the
	// first creature listed is named.
	PriceCopyPicks bool
	// PriceCombatCounterCasts adds to a creature cast before combat the
	// +1/+1 counters the bot's own declared your_combat rows put on it
	// this turn (combat_counters_cast.go, #7671).
	PriceCombatCounterCasts bool
}

// bodyDefaults sets the shipped values.
func bodyDefaults(c *BodyConfig) {
	c.PriceAuraPurpose = true
	// #10136: and a curse spares the teammate's permanents too.
	c.HarmAuraSparesTeammate = true
	c.RestrictionAuraSkipsRestricted = true
	c.RestrictionAuraPricesWhatItTakes = true
	c.AuraSkipsDoomedHosts = true
	c.TokenWeight = 0.50
	c.BestowShare = 0.25
	// #3802, #3776: a body that leaves this turn, and a flip that wins.
	c.PriceTemporaryBodies = true
	c.PriceFaceUpPump = true
	// #4302: a change until end of turn, priced by what it does now.
	c.PriceTemporaryEffects = true
	c.PriceReconfigure = true
	// #7864: a first equip onto a host the move rule leaves it on.
	c.FirstEquipAtRest = true
	// perf8: and its hosts once a state.
	c.AttachRestOnce = true
	c.FirstEquipCountsTheMove = true
	// #7205: an attachment's host by what its grant adds there.
	c.PriceAttachHosts = true
	// #7618: a free +1/+1 counter where it does the most.
	c.PriceCounterHosts = true
	// #8113: a counter-doubling pick goes where the counters are.
	c.PriceDoubleCounterPicks = true
	// #8442: and so does a counter-doubling activation's target.
	c.PriceDoubleCounterRows = true
	// #7669: and by the triggers its host's combat fires.
	c.PriceHostTriggers = true
	// #7833: a host that is a creature this turn only keeps it this turn.
	c.AttachHostsLastTheTurn = true
	c.CombatGrant = 0.50
	c.PriceEvasionGrants = true
	// #4324: haste priced by the {T} ability it unlocks.
	c.PriceHasteTapRows = true
	c.PriceEntryCounters = true
	c.PriceSelfEvasion = true
	// #6809: a copy of Hakbal's explore is worth its counters.
	c.PriceCopiedTeamCounters = true
	// #4991: spare tokens stay at their board value (the price lost
	// in the arena); two copies kept when it is turned on.
	c.SpareTokenKeep = 2
	// #5083: PriceSourceCounters stays off (the price lost in the
	// arena); `heuristic-sourcecounters` turns it on.
	// #6809: a row that does not tap its source is priced by its
	// counter anyway.
	c.PriceUntappedSourceCounters = true
	// #7837: Carrion Feeder's counter isn't priced when it sacrifices itself.
	c.SourceCounterSkipsSacrificedSource = true
	// #7011: a creature token priced by its declared body.
	c.PriceTokenBodies = true
	c.TokenBodyShare = 0.80
	// #7916: and a face-down 2/2 a row declares it puts down.
	c.PriceFaceDownBodies = true
	c.PriceFaceDownEntries = true
	// #6665: so is a sorcery-speed row (outlast), which has no end
	// step to wait for.
	c.PriceSorcerySourceCounters = true
	// #4320: a team pump priced by the attack it adds this turn.
	c.PriceTeamPumps = true
	// #7155: Return of the Wildspeaker's pump mode as a team pump.
	c.PriceModeTeamPumps = true
	// #7786: and Akroma's Will's two pump modes together.
	c.CombineModeTeamPumps = true
	// #7207: Greaves follows the creature the planner would send.
	c.MoveHasteByPlan = true
	// #7283: and does not leave the commander bare for a small attack.
	c.HasteMoveGuardsCommander = true
	// #7283: an equip that moves haste pays for its mana.
	c.HasteMovePaysMana = true
	// #6724: Beastmaster Ascension's anthem counts in the bot's own
	// swing.
	c.CounterAnthems = true
	// #6724: Drana's first-strike hit grows the rest of the swing.
	c.FirstStrikeHitCounters = true
	// #6729: a first striker holds a trampler only if they can kill it.
	c.FirstStrikeTeam = true
	// #7546: and counts the team growth its seat can pay for.
	c.CommanderReadsTeamGrowth = true
	// #10293: and an attached Equipment's attack pump.
	c.CommanderReadsHostPump = true
	c.HeldLethalAnswerKeepsMana = true
	// #7977: a counter's payment to the countered player.
	c.CounterPaysBack = true
	c.PriceCountedBodies = true
	c.PriceCountedPower = true
	c.PriceOffspring = true
	c.PriceTokenDoublers = true
	// #6658, #6719: an engine is priced with the board it grows.
	c.PriceEngineGrowth = true
	// #6758, #6667: a copy is priced by what it does.
	c.PriceCopies = true
	c.CopyCountsOriginalSweep = true // #9182
	// #8192: a granted death payoff to the creature cheapest to lose.
	c.DeathGrantOnCheapest = true
	// #7098: an undeclared +1/+1 counter pick goes to its own.
	c.PriceUndeclaredCounterPicks = true
	// #7536: a second everything counter goes to an unmarked land.
	c.BeneficialSkipsHeldCounters = true
	// #7099: a copy's new target by what the copy does.
	c.PriceCopyRetargets = true
	// #10234: a copy's pick the stack already kills is worth nothing.
	c.CopySkipsStackKills = true
	// #8195: a grown commander's counters don't come back.
	c.CommanderCapCounters = true
	// #7532: no copy payment with nothing worth copying.
	c.CopyPaymentReadsTargets = true
	// #9416: no energy for a jump-start it can't use.
	c.EnergyBuysUsableJumpStart = true
	// #7534: no suspect at a creature already suspected.
	c.SuspectSkipsSuspected = true
	// #6665: Twitching Doll's Spiders by their size.
	c.PriceCountedTokens = true
	// #8006: and a sacrifice to another cost pays for those tokens.
	c.SacrificeReadsCountedTokens = true
	// #10172: decayed tokens wait for the end step before the bot's turn.
	c.DecayedTokensWait = true
	// #7256: a token copy of another player's permanent.
	c.PriceOpposingCopyPicks = true
	// #7575: nor a cast's copy of a legend it already has.
	c.CastCopiesReadLegends = true
	// #8198: and a modal bullet's copy of its own permanent.
	c.PriceModeTokenCopies = true
	c.PriceTokenCopyPicks = true
	c.IdleKeywordGrants = true
	c.PriceKeywordChoices = true
	c.PriceKeywordCounters = true
	// #7286: a copy that enters as a 0/0 adds nothing.
	c.CopyPickSeesToughness = true
	// #6768: an Equipment with no creature to go on is no keeper.
	c.IdleEquipmentKeep = 0.5
	// #6715: Oran-Rief by what entered this turn.
	c.PriceEnteredCounters = true
	// #6665: adapt by its counters.
	c.PriceAdapt = true
	// #8001: and an adapt row with a cost clause after it.
	c.AdaptReadsCostClause = true
	// #7010: Monstrosity X by its announced X.
	c.PriceMonstrosityX = true
	// #8679: a monstrous creature's monstrosity row is idle everywhere.
	c.MonstrousIdleEveryWindow = true
	// #7079: a granted row pays for the card it sacrifices.
	c.ChargeGrantedSacrifice = true
	// #8015: "create X tokens" by its X.
	c.PriceXTokens = true
	// #10117: Call the Coppercoats by the creatures its targets control.
	c.PriceTargetOpponentTokens = true
	// #6700: a blocker sacrificed before damage pumps the attackers.
	c.EarlyDeathGrowth = true
	// #6595, round 6: Bristly Bill's doubling and the deaths of the
	// opponents' creatures for Blood Artist-style drains.
	c.PriceTeamCounters = true
	// #7203: a counter at Overrun by the swing it makes, at Dread
	// Return by the body it returns.
	c.CounterTeamPumps = true
	c.PriceCounterMoves = true
	// #7146: a clamp goes on the creature it kills first.
	c.ClampKillsFirst = true
	// #8007: a clamp's kill draws for every clamp on the host.
	c.ClampCountsHostDraws = true
	// judged84: Skullclamp's kill before a cast it leaves payable.
	c.ClampKillBeforeCast = true
	// #7243: a clamped creature's Equipment stays.
	c.ClampKeepsEquipment = true
	// #7629: a mana creature is not the first body given up.
	// #7629: a proliferate ages an opponent's cumulative upkeep.
	c.ProliferateAgesTheirs = true
	c.PriceLandAuras = true
	// #7150: Steel Overseer's free tap and a haste equip.
	c.FreeArtifactTeamCounters = true
	c.EquipHasteToFresh = true
	// #7243: a clamped creature is not charged for keywords that end this
	// turn.
	c.ClampDropsTemporary = true
	// #7146: an X/1 costs at most a card and its mana to clamp.
	c.ClampReplacementLoss = true
	// #7146: a clamped creature given to a sacrifice draws.
	c.CreditClampDeaths = true
	// #7147: a manifested creature card can be turned face up.
	c.ManifestKeepsCreature = true
	// #6693: Mirror Entity's X/X is priced after blocks.
	c.PriceTeamBaseX = true
	// #6665: so is Jolrael's, X the cards in hand.
	c.PriceTeamBaseXHand = true
	// #7978: a key spell plays around open counter mana.
	c.WaryOfOpenCounters = true
	// #10016: not while the next attack kills it.
	c.CounterWaryReadsLethal = true
	// #8425: and reads the counters it knows are in a hand.
	c.ReadKnownCounters = true
	// #9957: and an unseen counter is priced at the share that is spent.
	c.CounterRiskSpent = true
	// #8459: and two waiting key spells count the turn's queue.
	c.CounterWaitCountsQueue = true
	c.CounterHoldCastsRock = true
	// #8650: and when next turn pays for both, the lesser goes now.
	c.CounterWaitBaitsPair = true
	// #9589: and a spell that can't be countered never waits on one.
	c.CounterWarySkipsUncounterable = true
	// #9592: and a turn spent on a bait counts as a wait.
	c.CounterBaitCountsWait = true
	c.CounterHoldActivatesLoyalty = true
	// #8483: and a counter war is fought only over a spell worth it.
	c.CounterWarByStake = true
	c.CounterWarGuardsLethal = true
	// #6612: a buff Aura is worth a share of its host.
	c.ShareAuraBenefit = true
	// #9626: a buff Aura into open removal. Off until measured;
	// heuristic-with:AuraRemovalRisk seats it.
	c.AuraRemovalRisk = false
	c.AnimateNeedsUntapped = true
	// #8351, #8352: a creature land animates to attack or to block lethal.
	c.PriceLandAnimation = true
	// #7041: populate and proliferate.
	c.PricePopulateProliferate = true
	c.PopulateMakesNewToken = true
	c.PriceRepeatedPumps = true
	// #7644: Kaust turns a face-down attacker up after blocks.
	c.PriceFaceUpTapper = true
	// #3615 judged31: a counter pick named by its trigger summary.
	c.CounterPickReadsSummary = true
	// #7431: a counter pick on "each of up to two target creatures".
	c.CounterPickReadsEachOf = true
	// #7315: a "becomes a copy of" pick by the body it copies.
	c.PriceBecomeCopyPicks = true
	// #8087: Mirage Mirror by the body it becomes for the turn.
	c.PriceBecomeCopyRows = true
	// #7621: a copy with the total size has it whichever it copies.
	c.CopyPickReadsSetSize = true
	// #7621: and a chosen copy is a new token, legend rule and all.
	c.ChosenCopyIsNewToken = true
	// #7621: a token copy enters, and does what its original did then.
	c.CopyPickSeesEnterTrigger = true
	// judged32: Karn's +1 kills only a 0 (mv_animate.go).
	c.PriceManaValueAnimate = true
	// #7583: Karn's +1 spares the bot's own mana value 0 artifact.
	c.ManaValueAnimateSparesOwn = true
	c.ManaValueAnimateTappedOwn = true
	// #10039: and a teammate's artifact is the bot's own.
	c.ManaValueAnimateTeamAsOwn = true
	// #10364: Oko's +1 at its own permanent, by the Elk it becomes.
	c.PriceElkRows = true
	// judged33: a haste Equipment stays on the fresh creature it hastes.
	c.EquipKeepsFreshHaste = true
	// #7865: an attachment does not outlast a host that leaves.
	c.PriceLeavingHosts = true
	// #7719: casualty's copy is priced.
	c.PriceCasualtyCopy = true
	// #7449: Foray of Orcs' reflexive damage is the Army's power.
	c.AmassedArmyDamagePicks = true
	// #7347: a modal +1/+1 counter bullet is priced by whose creature.
	c.CounterBulletIsGift = true
	c.PriceCountedCounters = true
	// #7364: a token a clamp kills costs at most a one-mana card.
	c.ClampCapsTokens = true
	// #7146: an X/1 a clamp kills costs its size, not its mana value.
	c.ClampBodyBySize = true
	// #7619: which creature a clamp goes on, kills, or is given up for.
	c.ClampHostByGain = true
	// #10232: a clamped host's death draws against the library.
	c.ClampDeathReadsLibrary = true
	c.ClampDropsSpentRows = true
	c.ClampFodderReturns = true
	c.ClampKeepsUseful = true
	c.SacrificeReadsClamps = true
	// #8349: and keeps a clamp in hand for its draws.
	c.ClampHandKeepsDraws = true
	// #7585: a face-down cast keeps the turned-face-up trigger.
	c.FaceDownKeepsFlip = true
	// #7635: a face-down body's turned-up counters, and a lasting mark
	// that removes nothing.
	c.PriceTurnedUpCounters = true
	// judged37: an animated Equipment's equip does nothing.
	c.IdleEquipWhileCreature = true
	// A free equip again once its last host has left.
	c.FreeEquipAfterHostLeaves = true
	// #7498: a sacrifice keeps the creature that gives the others
	// first strike.
	c.SacrificeKeepsGrants = true
	c.CopyIdleTriggers = true
	c.OpposingEntryCounters = true
	c.StoredCountersMakeTokens = true
	// #6764: each player's leg of a copy pick names its best.
	c.PriceCopyPicks = true
	c.PriceCombatCounterCasts = true
	// #10157: a +X/-X pick the -X kills is a harm.
	c.PriceMinusXPumps = true
}

// bodyBaseline turns off what BaselineConfig leaves out.
func bodyBaseline(c *BodyConfig) {
	// #3309: an Aura's host priced by what the Aura does to it.
	c.PriceAuraPurpose = false
	c.HarmAuraSparesTeammate = false
	c.RestrictionAuraSkipsRestricted = false
	c.RestrictionAuraPricesWhatItTakes = false
	c.AuraSkipsDoomedHosts = false
	c.ShareAuraBenefit = false
	c.AuraRemovalRisk = false
	c.PriceTemporaryBodies = false
	c.PriceFaceUpPump = false
	// #4302: a change until end of turn priced as an ordinary target.
	c.PriceTemporaryEffects = false
	c.PriceReconfigure = false
	c.FirstEquipAtRest = false
	c.AttachRestOnce = false
	c.FirstEquipCountsTheMove = false
	// #7205: the first equip was flat on every host.
	c.PriceAttachHosts = false
	// #7618: a gift of counters goes on the first creature listed.
	c.PriceCounterHosts = false
	c.PriceDoubleCounterPicks = false
	c.PriceDoubleCounterRows = false
	c.PriceHostTriggers = false
	c.AttachHostsLastTheTurn = false
	c.CombatGrant = 0
	c.PriceEvasionGrants = false
	c.PriceHasteTapRows = false
	c.TokenWeight = 0
	// ADR 0141: bestow, priced as any other cast before it.
	c.BestowShare = 0
	// #2939 gap 2: a pump that takes several activations.
	c.PriceRepeatedPumps = false
	c.PriceFaceUpTapper = false
	c.PriceEntryCounters = false
	c.PriceSelfEvasion = false
	c.PriceCopiedTeamCounters = false
	// #4991: every sacrificed token cost its board value.
	c.PriceSpareTokens = false
	c.SpareTokenKeep = 0
	// #5083: a row's counter on its own source was the flat ActivateBase.
	c.PriceSourceCounters = false
	c.PriceUntappedSourceCounters = false
	c.SourceCounterSkipsSacrificedSource = false
	c.PriceTokenBodies = false
	c.TokenBodyShare = 0
	c.PriceFaceDownBodies = false
	c.PriceFaceDownEntries = false
	c.PriceSorcerySourceCounters = false
	// #4320: a team pump was the flat ActivateBase in every window.
	c.PriceTeamPumps = false
	// #7155: a mode's team pump was the mana-value proxy.
	c.PriceModeTeamPumps = false
	// #7786: two pump modes announced together kept the proxy.
	c.CombineModeTeamPumps = false
	c.MoveHasteByPlan = false
	c.HasteMoveGuardsCommander = false
	c.HasteMovePaysMana = false
	c.CounterAnthems = false
	c.FirstStrikeHitCounters = false
	c.FirstStrikeTeam = false
	c.CommanderReadsTeamGrowth = false
	c.CommanderReadsHostPump = false
	c.HeldLethalAnswerKeepsMana = false
	c.CounterPaysBack = false
	c.PriceCountedBodies = false
	c.PriceCountedPower = false
	c.PriceOffspring = false
	c.PriceTokenDoublers = false
	c.PriceEngineGrowth = false
	c.PriceCopies = false
	c.CopyCountsOriginalSweep = false
	c.DeathGrantOnCheapest = false
	c.PriceUndeclaredCounterPicks = false
	c.BeneficialSkipsHeldCounters = false
	c.PriceCopyRetargets = false
	c.CopySkipsStackKills = false
	c.CommanderCapCounters = false
	c.CopyPaymentReadsTargets = false
	c.EnergyBuysUsableJumpStart = false
	c.SuspectSkipsSuspected = false
	c.PriceCountedTokens = false
	c.SacrificeReadsCountedTokens = false
	c.DecayedTokensWait = false
	c.PriceTokenCopyPicks = false
	c.PriceOpposingCopyPicks = false
	c.CastCopiesReadLegends = false
	c.PriceModeTokenCopies = false
	c.IdleKeywordGrants = false
	c.PriceKeywordChoices = false
	c.PriceKeywordCounters = false
	c.CopyPickSeesToughness = false
	c.IdleEquipmentKeep = 0
	c.PriceEnteredCounters = false
	c.PriceAdapt = false
	c.AdaptReadsCostClause = false
	c.PriceMonstrosityX = false
	c.MonstrousIdleEveryWindow = false
	c.ChargeGrantedSacrifice = false
	c.PriceXTokens = false
	c.PriceTargetOpponentTokens = false
	c.EarlyDeathGrowth = false
	c.PriceTeamCounters = false
	c.CounterTeamPumps = false
	c.PriceCounterMoves = false
	c.ClampKillsFirst = false
	c.ClampCountsHostDraws = false
	c.ClampKillBeforeCast = false
	c.ClampKeepsEquipment = false
	c.ProliferateAgesTheirs = false
	c.PriceLandAuras = false
	c.FreeArtifactTeamCounters = false
	c.EquipHasteToFresh = false
	c.ClampDropsTemporary = false
	c.ClampReplacementLoss = false
	c.CreditClampDeaths = false
	c.ManifestKeepsCreature = false
	c.PriceTeamBaseX = false
	c.PriceTeamBaseXHand = false
	c.WaryOfOpenCounters = false
	c.CounterWaryReadsLethal = false
	c.ReadKnownCounters = false
	c.CounterRiskSpent = false
	c.CounterWaitCountsQueue = false
	c.CounterHoldCastsRock = false
	c.CounterWaitBaitsPair = false
	c.CounterWarySkipsUncounterable = false
	c.CounterBaitCountsWait = false
	c.CounterHoldActivatesLoyalty = false
	c.CounterWarByStake = false
	c.CounterWarGuardsLethal = false
	c.AnimateNeedsUntapped = false
	c.PriceLandAnimation = false
	// #4976: a pump of the announced X was a benefit with no amount.
	c.PriceXPumps = false
	c.PriceMinusXPumps = false
	c.PricePopulateProliferate = false
	c.PopulateMakesNewToken = false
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
	c.ManaValueAnimateTeamAsOwn = false
	c.PriceElkRows = false
	c.EquipKeepsFreshHaste = false
	c.PriceLeavingHosts = false
	c.PriceCasualtyCopy = false
	c.AmassedArmyDamagePicks = false
	c.CounterBulletIsGift = false
	c.PriceCountedCounters = false
	c.ClampCapsTokens = false
	c.ClampBodyBySize = false
	c.ClampHostByGain = false
	c.ClampDeathReadsLibrary = false
	c.ClampDropsSpentRows = false
	c.ClampFodderReturns = false
	c.ClampKeepsUseful = false
	c.SacrificeReadsClamps = false
	c.ClampHandKeepsDraws = false
	c.FaceDownKeepsFlip = false
	c.PriceTurnedUpCounters = false
	c.IdleEquipWhileCreature = false
	c.FreeEquipAfterHostLeaves = false
	c.SacrificeKeepsGrants = false
	c.CopyIdleTriggers = false
	c.OpposingEntryCounters = false
	c.StoredCountersMakeTokens = false
	c.PriceCopyPicks = false
	c.PriceCombatCounterCasts = false
}
