package heuristic

// SaveConfig holds the switches and numbers for wards, shields and
// saves. Config embeds it.
type SaveConfig struct {
	// PriceShieldSaves prices a spell that shields the bot's whole side
	// (Teferi's Protection) by what it saves from the stack or from
	// combat damage (shield_save.go, #6596). Off prices it by its mana
	// value. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noholdup`.
	PriceShieldSaves bool
	// ShieldOptionValue prices a team shield in hand at what it would save
	// from a sweep: the bot's creatures times the chance the opponents'
	// hands hold one (shield_option.go, #9908), when that is more than a
	// card. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:ShieldOptionValue`.
	ShieldOptionValue bool
	// ShieldKeepsFromOneRemoval drops ShieldOptionValue's stack exemption
	// for a single removal at a non-commander creature: a team shield is
	// kept from it as from a minor combat save, and spent on a sweep, two
	// or more removal items, a commander or a lethal save as before
	// (shield_option.go, #10431: Teferi's Protection for a Naturalize at
	// Rabbit Battery). On in DefaultConfig; off in BaselineConfig.
	ShieldKeepsFromOneRemoval bool
	// ShieldReadsStackDamage prices a shield that declares `prevent` and
	// SurvivePhasesOut (Teferi's Protection) at shieldLethalSave before
	// blockers when the damage to the bot on the stack, with the
	// attack's combat damage as declared, kills it (stack_pain.go,
	// #9987). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:ShieldReadsStackDamage`.
	ShieldReadsStackDamage bool
	// FogReadsStackDamage lets ShieldReadsStackDamage credit a fog spell
	// of all damage to the bot from sources it doesn't control
	// (Comeuppance, Channel Harm: ShieldsController, not combat-only, no
	// combat_grant) with the stack's damage before blockers, at
	// shieldLethalSave when that and the attack kill it (stack_pain.go,
	// #9987). On in DefaultConfig; off in BaselineConfig.
	FogReadsStackDamage bool
	// ShieldPricesStackLife extends ShieldReadsStackDamage to a shield
	// whose every prevention is of damage to the bot and not combat-only
	// (Riot Control, not Holy Day), and prices it short of lethal by the
	// life the stack's damage takes (stack_pain.go, #10231). On in
	// DefaultConfig; off in BaselineConfig and as
	// `heuristic-without:ShieldPricesStackLife`.
	ShieldPricesStackLife bool
	// ShieldSavesCombatDeaths prices a shield spell that declares
	// `survive`, once blockers are declared, by the bot's creatures the
	// combat damage would kill (shield_combat_deaths.go, #8204). On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:ShieldSavesCombatDeaths`.
	ShieldSavesCombatDeaths bool
	// SaveRowsSaveCombatDeaths prices an activation that declares
	// `survive` for its controller's permanents (a Saves class: Selfless
	// Spirit's sacrifice), once blockers are declared, by the bot's
	// creatures the combat damage would kill (save_row_combat.go, #8491). Off
	// (the baseline and `heuristic-without:SaveRowsSaveCombatDeaths`) it
	// waited for a stack item, so Adeline and eleven blockers died with
	// Selfless Spirit untapped.
	SaveRowsSaveCombatDeaths bool
	// ShieldsTakeTeamTricks makes a shield spell of an untargeted team
	// indestructible or protection instant whose pump declares no amount,
	// such as Make a Stand (shield_team_trick.go, #8205). On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:ShieldsTakeTeamTricks`.
	ShieldsTakeTeamTricks bool
	// CountsDamageDoublers doubles the combat damage coming at the bot for
	// each permanent that declares DoublesDamageToChosen with the bot as
	// its chosen player (damage_doubler.go, #8217): Sawhorn Nemesis. It is
	// read by combatDamageComing (a shield's save) and attackReach (a life
	// payment's price). Off (the baseline and
	// `heuristic-without:CountsDamageDoublers`) the damage is read undoubled.
	CountsDamageDoublers bool
	// SweepReadsDamageDoublers doubles a damage sweep's amount at each
	// creature whose controller such a permanent chose (doubled_pick.go,
	// #9175). Off (the baseline and
	// `heuristic-without:SweepReadsDamageDoublers`), Kozilek's Return for 2
	// was priced as leaving the bot's 3/4 commander, and killed it.
	SweepReadsDamageDoublers bool
	// PickReadsDamageDoublers does the same for declared damage aimed at a
	// creature or a planeswalker, and for what the stack already deals one
	// (doubled_pick.go, #9175). Off in the baseline and
	// `heuristic-without:PickReadsDamageDoublers`.
	PickReadsDamageDoublers bool
	// ReadsStackAttackPumps adds an opponent's attack-trigger team pump
	// still on the stack (a triggered item whose row declares Fires
	// you_attack or self_attacks with a TeamPump: Salvation Colossus's
	// +2/+2) to the attack attackShieldSave reads at the bot in the
	// declare attackers step (stack_attack_pump.go, #8217). Off (the
	// baseline and `heuristic-without:ReadsStackAttackPumps`) the
	// attackers are read as they stand.
	ReadsStackAttackPumps bool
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
	// ShieldSweepSkipsHexproof prices a shield spell that declares
	// `protect` beside `survive` (Heroic Intervention, Dawn's Truce with
	// its gift: hexproof and indestructible) at nothing for a creature
	// that only a sweep that exiles, bounces or gives −N/−N would remove
	// (threats.sweepBeyondDestroy), unless the card declares
	// SurvivePhasesOut (Teferi's Protection) (shield_save.go, #8453). Off,
	// the arena's `heuristic-without:ShieldSweepSkipsHexproof`, Dawn's
	// Truce gave a card away under Toxic Deluge (seed 17300000, turn 10).
	// On in DefaultConfig; off in BaselineConfig.
	ShieldSweepSkipsHexproof bool
	// PhaseShieldKeepsKill prices a shield that declares SurvivePhasesOut
	// (Teferi's Protection) at nothing in the declare attackers and
	// declare blockers steps of the bot's own turn when its attackers that
	// the stack doesn't threaten still kill a player they attack: phasing
	// takes them out of combat (phase_shield_attack.go, #8672). Off, the
	// arena's `heuristic-without:PhaseShieldKeepsKill`, Teferi's Protection
	// answered Chaos Warp at Adeline and phased out a lethal attack (seed
	// 10550302, round 7). On in DefaultConfig; off in BaselineConfig.
	PhaseShieldKeepsKill bool
	// LifeKeepsShield pays the life a confirm asks to keep a card
	// (Sylvan Library's "pay 4 life to keep it?") when the card is an
	// instant-speed shield against combat damage that the bot's mana pays
	// for and the next attack is lethal: put back, it is drawn after that
	// attack (life_keeps_shield.go, #9985). Off, the arena's
	// `heuristic-without:LifeKeepsShield`, Teferi's Protection went back
	// on top at 8 life and the bot died to the next swing (seed 2424100,
	// round 7). On in DefaultConfig; off in BaselineConfig.
	LifeKeepsShield bool
	// FogSavesHalfLife casts such a fog against an attack that isn't lethal
	// and costs the bot half its life, and keeps its mana for one, also when
	// the card can't be cast in the bot's own main phase (half_life_fog.go,
	// #6770, the owner's decision of 2026-12-24). On in DefaultConfig; off in
	// BaselineConfig.
	FogSavesHalfLife bool
	// FogHoldSkipsAttackers reads a held fog's attack (shieldHoldValue,
	// halfLifeFogHold, attackBounceHoldValue) with only the bot's creatures
	// that will be home to block: in its own first main phase, a creature
	// it can attack with this turn (no vigilance, not summoning sick) is
	// not counted (fog_hold_blockers.go, #8274, the owner's decision of
	// 2026-12-25). Off, the arena's `heuristic-without:FogHoldSkipsAttackers`,
	// any creature halved the opposing non-evasive power, and the bot
	// tapped out for its commander over a held Riot Control, swung with
	// every creature and died to 19. On in DefaultConfig; off in
	// BaselineConfig.
	FogHoldSkipsAttackers bool
	// ShieldSpendTieBreak charges a shield spell's cast a small tie-break
	// for what it spends (shield_spend.go, #8047): ShieldManaTieBreak a
	// mana it pays and ShieldBreadthTieBreak each defensive answer it
	// declares past the first. Off, the arena's
	// `heuristic-without:ShieldSpendTieBreak`, equal saves tied and the
	// first in the move list won: Teferi's Protection, then a hard-cast
	// Flawless Maneuver, over a free Flawless Maneuver. On in
	// DefaultConfig; off in BaselineConfig.
	ShieldSpendTieBreak bool
	// HoldCommanderShields holds a shield against an opposing commander one
	// hit from lethal commander damage, and counts a flash permanent that
	// declares prevent or survive as a shield. Off, a shield is held against
	// lethal life damage alone, and only an instant is one
	// (commander_shield.go, #7116). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-shieldlifeonly`.
	HoldCommanderShields bool
	// FlashShieldPricesBigHits credits a flash shield cast after blocks
	// against combat damage that doesn't kill but is at least its mana
	// value, with the life it keeps and the body it grows into, and lets
	// its hold go (commander_shield.go, #10373). Needs
	// HoldCommanderShields. On in DefaultConfig; off in BaselineConfig.
	FlashShieldPricesBigHits bool
	// ShieldCommanderAfterCombat lets a shield Equipment (Lightning
	// Greaves, Swiftfoot Boots) move in the second main phase onto the
	// bot's commander, by what the shield is worth there
	// (shield_commander.go, #7626). Off, it moves only to a better body. On
	// in DefaultConfig; off in BaselineConfig.
	ShieldCommanderAfterCombat bool
	// ShieldCommanderBeforeCombat judges such a move in the first main
	// phase the same way when neither creature needs the haste it grants
	// (shield_commander.go, judged115, #9259). Off, the move rule's body
	// comparison takes Lightning Greaves off the commander before combat
	// onto a creature with haste of its own. On in DefaultConfig; off in
	// BaselineConfig.
	ShieldCommanderBeforeCombat bool
	// ShieldHostsLastTheTurn keeps those shield rules from moving the
	// Equipment onto a creature that stops being one when the turn ends
	// (Bello's animated Class), where it falls off (CR 301.5c) and shields
	// nothing through the opponents' turns (shield_commander.go, #9295).
	// Off, the shield rules price that host like any other. On in
	// DefaultConfig; off in BaselineConfig.
	ShieldHostsLastTheTurn bool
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
	// DrawSavesFromLethal releases a draw instant held for the end step
	// when its declared X life gain (Purpose.GainLifeX, Sphinx's
	// Revelation) keeps the bot alive through the combat damage coming
	// at it, and credits that cast with shieldLethalSave
	// (attacker_save.go, #7087). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nolifesave`.
	DrawSavesFromLethal bool
	// LifeRowsSaveFromLethal credits an activated ability that declares a
	// life gain (a Food) with shieldLethalSave when it, with the others the
	// bot can pay for, keeps the bot alive through the combat damage still
	// coming at it or the stack's loss, one activation at a time
	// (life_save_rows.go, #9177). On in DefaultConfig; off in
	// BaselineConfig and as the arena's
	// `heuristic-without:LifeRowsSaveFromLethal`.
	LifeRowsSaveFromLethal bool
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
	// ProtectionStopsSweepDamage reads a protection grant as a save
	// against a damage sweep (protection_sweep_damage.go, #8525): damage
	// from a source with the quality is prevented (CR 702.16e), so
	// protection from red keeps a creature through Blasphemous Act. Only
	// where every threat to the creature is preventable damage from
	// sources sharing a colour; the colour choice then counts the sweep.
	// Mother of Runes passed under a red Blasphemous Act aimed at the
	// bot's commander. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-without:ProtectionStopsSweepDamage`.
	ProtectionStopsSweepDamage bool
	// SweepSeesFreeSaves prices a destroy or damage sweep the bot casts
	// without the opponents' permanents their controller saves for free:
	// Selfless Spirit's indestructible, a declared `survive` row with a
	// Saves class and no mana cost (sweep_saves.go, #7123). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-sweepsfreesaves`.
	SweepSeesFreeSaves bool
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
	// PricePhaseOut prices a pick a row phases out (TargetPurpose.
	// PhasesOut: Teferi, Master of Time's −3) as the turns it is gone,
	// not as removal (phase_out.go, #6788). Off, the arena's
	// `heuristic-walkermisuse`, the pick of an opposing creature is
	// priced as removed for good, so Teferi on 3 loyalty spent itself to
	// phase out a creature for a turn. On in DefaultConfig; off in
	// BaselineConfig.
	PricePhaseOut bool
	// SurviveSavesByThreat prices a `survive` row on the bot's own
	// creature by the threat it answers (survive_save.go, #6789):
	// nothing against an exile or sacrifice sweep or a declared targeted
	// exile, or for a keyword counter whose keyword is already on; and a
	// shield's gift-only survive (Dawn's Truce) only with the gift. Off
	// (the baseline and the arena's
	// `heuristic-fullsurvive`) it saves the whole creature, as before.
	SurviveSavesByThreat bool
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
	// WardPaysForHarm prices a ward's confirm the same way when what it
	// guards against is the bot's own Aura, or the enters trigger of a
	// permanent that declares enters_destroys (Kenrith's Transformation,
	// Spine of Ish Sah; ward_agrees.go, #9414). It needs WardPaysForRemoval.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:WardPaysForHarm`.
	WardPaysForHarm bool
	// WardSacrificeWeighed prices a sacrifice ward's "yes" by the cheapest
	// permanents the prompt says could pay it (edictPickLoss) against what
	// the bot's own answer at the ward's source does, nothing unless the
	// stack reads it as removing the source (ward_sacrifice_confirm.go,
	// #9827). Off, the arena's `heuristic-without:WardSacrificeWeighed`,
	// the "yes" is the flat 1.0 against 0.5, so three seats paid Ulamog's
	// Dreadsire's ward eleven times, with two commanders, for copies that
	// couldn't kill it. On in DefaultConfig; off in BaselineConfig.
	WardSacrificeWeighed bool
	// WardPaysForEntersExile adds the enters trigger of a permanent that
	// declares enters_exiles_each_opponent (Bronzebeak Foragers) to
	// WardPaysForHarm's answers (ward_enters_exile.go, #10005: Valgavoth's
	// 2 life declined at 16, the 6/6 flier kept, the game lost). It needs
	// WardPaysForHarm. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-without:WardPaysForEntersExile`.
	WardPaysForEntersExile bool
	// CastReadsWardAnswer declines a cast at a permanent whose ward asks for
	// life the bot would then not pay (ward_agrees.go, #9414). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:CastReadsWardAnswer`.
	CastReadsWardAnswer bool
	// FaceDownWard reads the ward {2} a face-down disguised or cloaked
	// permanent has (CR 702.168a, CR 701.58a) in PriceUnpaidWard's
	// test (ward_targets.go, #7099): its view shows no ward row, so a
	// stun at a cloaked 2/2 with every land tapped read as payable. On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-blindfacedownward`.
	FaceDownWard bool
	// WardCostReadsRow reads a ward's cost from its "Ward {N}" row when the
	// view's Abilities list carries the bare "ward" keyword, which it
	// does in a game (ward_targets.go, #7534). Off, the bare keyword
	// reads as a ward with no cost, so every ward counts as payable, as
	// before. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-wardkeywordonly`.
	WardCostReadsRow bool
	// ProtectionReadsCombat names a protection colour for the bot's
	// creature in combat by the opponent it is fighting: what is aimed at
	// it, that seat's blockers or attacker, and the open mana
	// (protection_combat_color.go, #7641). Off (the baseline) the biggest
	// opposing permanent on the table names it.
	ProtectionReadsCombat bool
	// AttackKeepsShield keeps a fog's mana in an opponent's declare
	// attackers step, with creatures attacking the bot, from a cast or an
	// activation that doesn't target an attacker and is worth less now
	// than the fog's save against the attack as declared
	// (attack_shield_hold.go, #8197). Needs PriceShieldSaves. Off (the
	// baseline) the mana is spent before blockers.
	AttackKeepsShield bool
	// AttackTakeKeepsShield narrows AttackKeepsShield's exemption of a
	// take at an attacker to one that can matter for the kill: when the
	// attack at the bot is lethal after its best blocks and stays lethal
	// without the take's attackers, the take is held for the fog like any
	// other. With blocks known, a shield spell is not waited for held
	// mana while the combat damage coming kills the bot
	// (shield_lethal_take.go, #10383). Needs AttackKeepsShield. On in
	// DefaultConfig; off in BaselineConfig.
	AttackTakeKeepsShield bool
	// MazeAimsAtMe declines a Maze of Ith row's pick of an opponent's
	// attacker aimed at another player or at a permanent the bot doesn't
	// control (maze_pick.go, #8255): the shield stops that player's damage
	// and leaves the Maze tapped for the round. Off,
	// `heuristic-without:MazeAimsAtMe`, the pick is priced by the
	// attacker's threat whoever it attacks. On in DefaultConfig; off in
	// BaselineConfig.
	MazeAimsAtMe bool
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
	// ActivateReadsWardAnswer declines, beside ActivateReadsWard, an
	// activation whose pick's ward asks for life the bot would then decline
	// to pay, as CastReadsWardAnswer does a cast (ward_activate.go,
	// #10223, data175: Bounty Board at Valgavoth's "Ward—Pay 2 life", declined at
	// 21 life three times in seed 17510200). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:ActivateReadsWardAnswer`.
	ActivateReadsWardAnswer bool

	WardReadsAttached bool
	// WardReadsLostGrant leaves out a ward WardReadsAttached would read when
	// the creature lost all abilities after the attachment granted it
	// (ward_targets.go, #9608): Turn to Frog on a creature wearing Lavaspur
	// Boots. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:WardReadsLostGrant`.
	WardReadsLostGrant bool
	// ShieldsStand stops a "survive" answer (a regeneration shield) from
	// being made again while one made after the threats arrived still
	// stands (answers.go shieldsStand, #6757): Mortivore regenerated 25
	// times in one step. Off is the arena's `heuristic-reshield`.
	ShieldsStand bool
	// PreventShieldsHelpPick reads an activated row whose whole text is a
	// prevention shield for its target ("Prevent the next 1 damage that
	// would be dealt to any target this turn", Elvish Healer) as helping
	// what it picks (prevent_shield_pick.go, #7448): an opponent's pick,
	// or an opponent, is priced below nothing, as a Beneficial clause's
	// is. Off (the baseline and the arena's `heuristic-preventshieldharm`)
	// the undeclared pick is priced as harm, by the target's threat.
	PreventShieldsHelpPick bool
	// CombatReadsPrevention reads CardView.CombatDamageLimit in who dies
	// in combat (damage_limit.go, #7610): a creature a standing prevention
	// covers takes no more than the limit from each source. Off (the
	// baseline) a 4/4 was credited with killing a Dinosaur beside Temple
	// Altisaur, and any big enough creature with killing Cho-Manno.
	CombatReadsPrevention bool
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
	// OwnFlickerSaves prices a declared flicker of the bot's own
	// nontoken permanent that a targeted opposing item on the stack
	// would remove as the save it is: the permanent comes back as a new
	// object (CR 400.7), so the item's target is gone (CR 608.2b)
	// (flicker_picks.go, #8027). Off (the baseline and
	// `heuristic-without:OwnFlickerSaves`) Ephemerate under Path to
	// Exile keeps the flat own-permanent price and is never cast.
	OwnFlickerSaves bool
	// FlickerFightSaves, with OwnFlickerSaves, prices a flicker of an
	// opponent's creature that an opposing fight on the stack has picked
	// as its fighter with the save of the creature of the bot's team it
	// would fight (flicker_fight_save.go, #10044): the fight does nothing
	// (CR 701.14b). Off (the baseline and
	// `heuristic-without:FlickerFightSaves`) Eldrazi Displacer flickers
	// the victim, which loses its counters, over the fighter.
	FlickerFightSaves bool
	// BlinkSurvivesTargetsOnly prices a `survive` row that exiles its
	// own source and returns it at once (SurviveBlinksSelf: Aethergeode
	// Miner) by what it does: a new object (CR 400.7) that an item
	// targeting the creature misses, back before a declared sweep
	// resolves and dies to it (survive_blink.go, #8241). Off (the
	// baseline and `heuristic-without:BlinkSurvivesTargetsOnly`) it saves
	// the whole creature from either, and two Aetherstorm Rocs refunding
	// the energy kept the Miner blinking under Kozilek's Return.
	BlinkSurvivesTargetsOnly bool
	// FatefulHourSaves casts a spell whose fateful hour stops the bot
	// losing the game this turn (Purpose.CantLoseAtLife: Courageous
	// Resolve 5) at that life or less on an opponent's turn, when an
	// opponent can still make it lose that life this turn: lethal combat
	// damage after blocks, a loss on the stack, or opponents' ping rows
	// (fateful_hour.go, #8286). Off (the baseline and
	// `heuristic-without:FatefulHourSaves`) it is priced as its draw and
	// grant, and at 1 life the bot passed it under a Walking Ballista.
	FatefulHourSaves bool
}

// saveDefaults sets the shipped values.
func saveDefaults(c *SaveConfig) {
	// #4312: a grant that saves a permanent, and evasion before
	// blockers.
	c.PriceGrantSaves = true
	// #8525: protection prevents a damage sweep's damage.
	c.ProtectionStopsSweepDamage = true
	// #7123: Selfless Spirit keeps its controller's board through
	// the bot's wipe.
	c.SweepSeesFreeSaves = true
	// #6723: protection from a colour shuts out its blockers.
	c.ProtectionEvasion = true
	c.SurviveSavesByThreat = true
	c.PricePhaseOut = true
	// #6896: no trigger at a ward it cannot pay.
	c.PriceUnpaidWard = true
	// survive1: a ward's life paid when the removal it guards is
	// what keeps the bot alive.
	c.WardPaysToSurvive = true
	// #7830 (ward_own_removal.go).
	c.WardPaysForRemoval = true
	// #9414 (ward_agrees.go).
	c.WardPaysForHarm = true
	// #9827 (ward_sacrifice_confirm.go).
	c.WardSacrificeWeighed = true
	// #10005 (ward_enters_exile.go).
	c.WardPaysForEntersExile = true
	c.CastReadsWardAnswer = true
	// #7099: a face-down disguised or cloaked permanent has ward {2}.
	c.FaceDownWard = true
	c.ProtectionReadsCombat = true
	// #7534: a ward's cost from its row, not the bare keyword.
	c.WardCostReadsRow = true
	// #8197: a fog's mana waits for the blockers step.
	c.AttackKeepsShield = true
	// #10383: and from a take at an attacker that leaves the attack lethal.
	c.AttackTakeKeepsShield = true
	// #8255: a Maze only at an attacker aimed at the bot.
	c.MazeAimsAtMe = true
	c.CastReadsWard = true
	// #7829 (ward_activate.go, ward_targets.go).
	c.ActivateReadsWard = true
	c.ActivateReadsWardAnswer = true
	c.WardReadsAttached = true
	// #9608: and none of a grant the creature has lost.
	c.WardReadsLostGrant = true
	// #6757.
	c.ShieldsStand = true
	// #6596: a shield is priced by its save, and the main phase keeps
	// mana open for an instant worth more on the opponents' turns.
	c.PriceShieldSaves = true
	c.ShieldOptionValue = true // #9908
	// #10431: and not spent on one removal spell at a minor creature.
	c.ShieldKeepsFromOneRemoval = true
	// #9987: and before blockers, by the stack's damage and the attack.
	c.ShieldReadsStackDamage = true
	// #9987: and a fog of all damage to the bot (Comeuppance).
	c.FogReadsStackDamage = true
	// #10231: and a shield of damage to the bot, by the life it saves.
	c.ShieldPricesStackLife = true
	// #8204: and by the creatures combat would kill.
	c.ShieldSavesCombatDeaths = true
	c.SaveRowsSaveCombatDeaths = true
	// #8205: Make a Stand is such a shield.
	c.ShieldsTakeTeamTricks = true
	// #8217: and a Sawhorn Nemesis that chose the bot.
	c.CountsDamageDoublers = true
	// #9175: and in the damage dealt to that player's permanents.
	c.SweepReadsDamageDoublers = true
	c.PickReadsDamageDoublers = true
	// #8217: and an attack-trigger pump still on the stack.
	c.ReadsStackAttackPumps = true
	// #7169: a fog that does something else too.
	c.ShieldsWithExtras = true
	// #8046: and not against an exile when it only grants indestructible.
	c.ShieldSkipsExile = true
	// #8453: nor a hexproof-and-indestructible one against −X/−X.
	c.ShieldSweepSkipsHexproof = true
	// #8672: nor a phasing one that would phase out the bot's own kill.
	c.PhaseShieldKeepsKill = true
	// #9985: and a shield Sylvan Library offers is kept against lethal.
	c.LifeKeepsShield = true
	// #6770: and against half the bot's life, not only all of it.
	c.FogSavesHalfLife = true
	// #8274: and its blockers are the ones that stay home.
	c.FogHoldSkipsAttackers = true
	// #8047: and the cheapest, narrowest of equal shields first.
	c.ShieldSpendTieBreak = true
	// #7116: a shield is held against commander damage, and may be a flash
	// creature.
	c.HoldCommanderShields = true
	// #10373: and against a big hit that doesn't kill.
	c.FlashShieldPricesBigHits = true
	c.ShieldCommanderAfterCombat = true
	// judged115: and before combat, when the haste buys no attack.
	c.ShieldCommanderBeforeCombat = true
	// #9295: and never onto a creature for this turn only.
	c.ShieldHostsLastTheTurn = true
	// #7172: a Fog creature is sacrificed under removal before a
	// lethal attack.
	c.FogBeforeRemoval = true
	// #7087: a held draw's life gain is cast against lethal combat.
	c.DrawSavesFromLethal = true
	// #9177: and so does a Food.
	c.LifeRowsSaveFromLethal = true
	c.PriceSaveOthers = true
	// #7448: a prevention shield helps what it picks.
	c.PreventShieldsHelpPick = true
	// #7610: Temple Altisaur's Dinosaurs take 1 from a blocker.
	c.CombatReadsPrevention = true
	// #7973: counters on an opponent's attacker don't stop its damage.
	c.GiftPicksSaveNothing = true
	// #8027: a flicker of its own creature saves it from removal.
	c.OwnFlickerSaves = true
	c.FlickerFightSaves = true
	// #8241: a blink of its own source doesn't outlast a sweep.
	c.BlinkSurvivesTargetsOnly = true
	c.FatefulHourSaves = true
}

// saveBaseline turns off what BaselineConfig leaves out.
func saveBaseline(c *SaveConfig) {
	c.PriceGrantSaves = false
	c.ProtectionStopsSweepDamage = false
	// #2939 gap 3: a row that saves the bot's other permanents.
	c.PriceSaveOthers = false
	c.SweepSeesFreeSaves = false
	c.ProtectionEvasion = false
	c.PricePhaseOut = false
	c.SurviveSavesByThreat = false
	c.PriceUnpaidWard = false
	c.WardPaysToSurvive = false
	c.WardPaysForRemoval = false
	c.WardPaysForHarm = false
	c.WardSacrificeWeighed = false
	c.WardPaysForEntersExile = false
	c.CastReadsWardAnswer = false
	c.FaceDownWard = false
	c.ProtectionReadsCombat = false
	c.WardCostReadsRow = false
	c.AttackKeepsShield = false
	c.AttackTakeKeepsShield = false
	c.MazeAimsAtMe = false
	c.CastReadsWard = false
	c.ActivateReadsWard = false
	c.ActivateReadsWardAnswer = false
	c.WardReadsAttached = false
	c.WardReadsLostGrant = false
	c.ShieldsStand = false
	c.PriceShieldSaves = false
	c.ShieldOptionValue = false
	c.ShieldKeepsFromOneRemoval = false
	c.ShieldReadsStackDamage = false
	c.FogReadsStackDamage = false
	c.ShieldPricesStackLife = false
	c.ShieldSavesCombatDeaths = false
	c.SaveRowsSaveCombatDeaths = false
	c.ShieldsTakeTeamTricks = false
	c.CountsDamageDoublers = false
	c.SweepReadsDamageDoublers = false
	c.PickReadsDamageDoublers = false
	c.ReadsStackAttackPumps = false
	c.ShieldsWithExtras = false
	c.ShieldSkipsExile = false
	c.ShieldSweepSkipsHexproof = false
	c.PhaseShieldKeepsKill = false
	c.LifeKeepsShield = false
	c.FogSavesHalfLife = false
	c.FogHoldSkipsAttackers = false
	c.ShieldSpendTieBreak = false
	c.HoldCommanderShields = false
	c.FlashShieldPricesBigHits = false
	c.ShieldCommanderAfterCombat = false
	c.ShieldCommanderBeforeCombat = false
	c.ShieldHostsLastTheTurn = false
	c.FogBeforeRemoval = false
	c.DrawSavesFromLethal = false
	c.LifeRowsSaveFromLethal = false
	c.PreventShieldsHelpPick = false
	c.CombatReadsPrevention = false
	c.GiftPicksSaveNothing = false
	c.OwnFlickerSaves = false
	c.FlickerFightSaves = false
	c.BlinkSurvivesTargetsOnly = false
	c.FatefulHourSaves = false
}
