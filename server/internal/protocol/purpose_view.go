package protocol

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// purpose_view.go — ADR 0126 §6: game.Purpose on the wire.
//
// A purpose is catalog data, declared on the card file, never derived:
// the printed amounts a spell, a mode, an alternative cost or an
// ability declares it does. The bot reads it from here and nowhere else
// (ADR 0033 §3: a policy reads the view, not the catalog).
//
// Where it rides, and who sees it:
//
//   - CardView.purpose — the spell, or a permanent's enters effect. On
//     the hand, the battlefield and the stack, the zones ability_rows
//     and the cast surface use. Cleared with ability_rows for a viewer
//     who cannot see the card (redactCardForViewer), so an opponent's
//     hand card and a face-down object never carry one.
//   - ModeOptionView.purpose and AlternativeCostView.purpose — beside
//     the bullet's label and the offer's label, which say the same
//     thing in words, and hidden exactly when they are.
//   - ActivatedAbilityView.purpose and AbilityRowView.purpose — the
//     row's own, public with the row.

// PurposeView is game.Purpose on the wire. Every field is omitted when
// zero, and a purpose with nothing declared is not sent at all.
type PurposeView struct {
	// EntryCounters describes fixed or X own-entry clauses. Other
	// replacements and conditional/board-dependent counts are not predicted.
	EntryCounters *[]EntryCounterView `json:"entry_counters,omitempty"`

	// LandEntry describes the land's own unconditional entry, not other
	// permanents' replacements. Empty for unknown/conditional entry.
	LandEntry string `json:"land_entry,omitempty"`
	// LandEntryOtherLandsAtMost: a fastland's "enters tapped unless you
	// control N or fewer other lands" (#6654), N; land_entry is then
	// empty, since the board decides.
	LandEntryOtherLandsAtMost int `json:"land_entry_other_lands_at_most,omitempty"`
	// LandEntryUnlessLandTypes: a checkland's "enters tapped unless you
	// control an Island or a Swamp", the land types space-separated
	// ("Island Swamp"); land_entry is then empty, since the board
	// decides.
	LandEntryUnlessLandTypes string `json:"land_entry_unless_land_types,omitempty"`
	// LandEntryOtherLandsAtLeast: a slowland's "enters tapped unless you
	// control two or more other lands", N; land_entry is then empty.
	LandEntryOtherLandsAtLeast int `json:"land_entry_other_lands_at_least,omitempty"`
	// LandEntryBasicsAtLeast: a battle land's "enters tapped unless you
	// control two or more basic lands", N; land_entry is then empty.
	LandEntryBasicsAtLeast int `json:"land_entry_basics_at_least,omitempty"`
	// LandEntryRevealsLandTypes: a reveal land's "as this land enters, you
	// may reveal a Swamp or Mountain card from your hand; if you don't, it
	// enters tapped" (#7612), the land types space-separated ("Swamp
	// Mountain"); land_entry is then empty, since the hand decides.
	LandEntryRevealsLandTypes string `json:"land_entry_reveals_land_types,omitempty"`
	// LandEntryOpponentsAtLeast: a bond land's "enters tapped unless you
	// have two or more opponents" (#8246), N; land_entry is then empty,
	// since the table decides.
	LandEntryOpponentsAtLeast int `json:"land_entry_opponents_at_least,omitempty"`
	// FetchesLands: a fetch land's own row sacrifices it to put N lands
	// onto the battlefield, N (#7224). FetchLife is the life that costs.
	FetchesLands int `json:"fetches_lands,omitempty"`
	FetchLife    int `json:"fetch_life,omitempty"`
	// NeedsExiledCard: the row only moves cards exiled with its source,
	// and does nothing while none is (#7459).
	NeedsExiledCard bool `json:"needs_exiled_card,omitempty"`
	// SelfReturn: the row returns its own card from the graveyard, and
	// where to and for what (#7242).
	SelfReturn *SelfReturnView `json:"self_return,omitempty"`
	// ExiledCardForToken: that row puts one such card into its owner's
	// graveyard for a token, a Treasure for a land card and a 2/2 creature
	// for any other (#6665).
	ExiledCardForToken bool `json:"exiled_card_for_token,omitempty"`
	// NeedsAttackers: the row reads only the creatures attacking as it
	// resolves, and does nothing while none is (#7573).
	NeedsAttackers bool `json:"needs_attackers,omitempty"`
	// RemovesAttacker: the row's whole effect removes its target
	// attacking creature from combat (Labyrinth of Skophos, #8302).
	RemovesAttacker bool `json:"removes_attacker,omitempty"`
	// EmptyWhen names the board on which an activated row does nothing
	// (#7613): "without_combat", "under_own_copy", "on_noncreature" or
	// "without_hand" (game.EmptyCase). On a spell card it is
	// "without_targets" (#8414): cast with no target, it does nothing.
	EmptyWhen string `json:"empty_when,omitempty"`
	// TargetMills: the row's whole effect is that its target player mills
	// that many cards (#7613): Nephalia Drownyard's 3.
	TargetMills int `json:"target_mills,omitempty"`
	// EachOpponentMills: each opponent of its controller mills that many
	// cards (#7655, Fractured Sanity 14). EachOpponentMillsCounted: they
	// mill a count taken as it resolves, "cards_in_their_hand" (Folio of
	// Fancies) or "cards_in_your_hand" (The Water Crystal).
	EachOpponentMills        int    `json:"each_opponent_mills,omitempty"`
	EachOpponentMillsCounted string `json:"each_opponent_mills_counted,omitempty"`
	// MillPlan: the card wants cards milled from an opponent (#7613):
	// Bruvac the Grandiloquent, Consuming Aberration.
	MillPlan bool `json:"mill_plan,omitempty"`
	// CreatureAtDevotion: a God's "isn't a creature" below this devotion
	// (#6659), its colour letters and threshold.
	CreatureAtDevotion *DevotionGateView `json:"creature_at_devotion,omitempty"`
	// YesSpellTax: an optional trigger's yes makes its chooser's spells
	// cost this much more generic mana this turn (#7574).
	YesSpellTax int `json:"yes_spell_tax,omitempty"`
	// AffinityFor: the spell costs {1} less for each permanent its
	// controller has with this type word (CR 702.41a, #7614).
	AffinityFor        string `json:"affinity_for,omitempty"`
	ReturnsLandOnEntry bool   `json:"returns_land_on_entry,omitempty"`
	// TopOfLibraryPlay: what the card lets its controller play from the
	// top of their library (CR 401.5, #8393), projected from its own
	// permission and sent on the card wherever it is.
	TopOfLibraryPlay *TopOfLibraryPlayView `json:"top_of_library_play,omitempty"`
	// GraveyardCount: the count of its controller's own graveyard one of
	// the card's statics waits for (delirium's card types, threshold's
	// cards) and the P/T it adds its source once met (#9163), projected
	// from the static and sent on the card wherever it is.
	GraveyardCount *GraveyardCountView `json:"graveyard_count,omitempty"`
	// EquipCost: the mana cost of the card's own equip ability
	// (CR 702.6a, #7736), sent on the card wherever it is.
	EquipCost string `json:"equip_cost,omitempty"`

	// Draws is the cards its controller draws (on an any-player row,
	// the activator).
	Draws int `json:"draws,omitempty"`
	// DrawsIsX: its controller draws the X the move announces ("draw X
	// cards": Pull from Tomorrow) (#6593). Draws is then zero.
	DrawsIsX bool `json:"draws_is_x,omitempty"`
	// DrawsCounted names what a draw counted at resolution counts
	// (#6593): "creatures" (a card for each creature its controller
	// controls) or "greatest_power_non_human" (the greatest power among
	// the non-Human creatures its controller controls) or
	// "greatest_power" (the greatest power among its controller's
	// creatures, #6790) or "sacrificed_power" (the power of the creature
	// an activated row's cost sacrifices: Greater Good, #6790) or
	// "creatures_with_plus_one_counter" (the creatures its controller
	// controls with a +1/+1 counter: Armorcraft Judge, #6655) or
	// "opponents_lost_life" (its opponents who lost life this turn:
	// Kaito, Bane of Nightmares, #7620) or "subtype_you_control" (the
	// permanents its controller controls of DrawCountSubtype: Champion of
	// Dusk's Vampires, #8385). Draws is then zero.
	DrawsCounted     string `json:"draws_counted,omitempty"`
	DrawCountSubtype string `json:"draw_count_subtype,omitempty"`
	// DrawLosesLife: its controller also loses 1 life for each card the
	// declared draw draws (#8385): Champion of Dusk.
	DrawLosesLife bool `json:"draw_loses_life,omitempty"`
	// ManaCounted names what a spell that only adds mana, one amount for
	// each, counts as it resolves (#7242): "creatures" (its controller's:
	// Battle Hymn), "creature_cards_in_your_graveyard" (Songs of the
	// Damned) or "creatures_of_subtype" (every ManaCountSubtype creature on
	// the battlefield: Brightstone Ritual's Goblins). With none it does
	// nothing. Not an amount of this purpose, so Priced does not count it.
	ManaCounted      string `json:"mana_counted,omitempty"`
	ManaCountSubtype string `json:"mana_count_subtype,omitempty"`
	// EachPlayerDrawsX: each player, its controller among them, draws the
	// X the move announces (#6714, Folio of Fancies). Draws is then zero.
	EachPlayerDrawsX bool `json:"each_player_draws_x,omitempty"`
	// EachPlayerReanimates: each player, its controller among them, puts
	// this many creature cards from their own graveyard onto the
	// battlefield (#7579, Exhume 1), each of mana value at most
	// EachPlayerReanimatesMaxMV when that is set (Crypt Champion 3).
	EachPlayerReanimates      int `json:"each_player_reanimates,omitempty"`
	EachPlayerReanimatesMaxMV int `json:"each_player_reanimates_max_mv,omitempty"`
	// EachPlayerDraws: each player, its controller among them, draws
	// this many cards, a printed number (#7764, Temple Bell 1). Draws is
	// then zero.
	EachPlayerDraws int `json:"each_player_draws,omitempty"`
	// PileSplit is how many cards it reveals for an opponent to split
	// into two piles, one of which goes to its controller's hand: Fact
	// or Fiction 5 (#6593).
	PileSplit int `json:"pile_split,omitempty"`
	// ControllerLosesLife is the life the SOURCE'S controller loses.
	// Any-player activated rows (ADR 0106 §1 decision 8), the
	// controller's own activated rows (#10344), and your_first_main,
	// your_upkeep, nontoken_creature_dies and you_attack_player (#10396)
	// triggers.
	ControllerLosesLife int `json:"controller_loses_life,omitempty"`
	// UntapsLands: an activated row that untaps every land its
	// controller controls (#6713, Beledros Witherbloom).
	UntapsLands bool `json:"untaps_lands,omitempty"`
	// UntapsTargets: an activated row whose whole effect untaps its
	// targets (#7627, Tezzeret the Seeker's +1).
	UntapsTargets bool `json:"untaps_targets,omitempty"`
	// UntapGrowsArtifactCreature: beside UntapsTargets, the row also puts
	// a +1/+1 counter on a pick that is an artifact creature (#7627,
	// Tezzeret, Cruel Captain's 0), so such a pick gains even untapped.
	UntapGrowsArtifactCreature bool `json:"untap_grows_artifact_creature,omitempty"`
	// SelfMills: an activated row whose effect mills its controller's own
	// library that many cards (#7175, Skola Grovedancer), or an enters
	// trigger that does (#8375, Deadbridge Chant), or an upkeep or end-step
	// row that does each turn (#10127, Demonic Covenant).
	SelfMills int `json:"self_mills,omitempty"`
	// SelfMillsCounted: the cards a self_attacks row mills its controller
	// are counted as it resolves (#8706): "source_power", The Sabertooth
	// Wizard's mill of its power. SelfMills is then zero.
	SelfMillsCounted string `json:"self_mills_counted,omitempty"`
	// ShieldsController: a flash permanent that keeps combat damage from
	// killing its controller the turn it enters (#7116, Selfless Squire),
	// or a spell that does and declares more than a fog (#7169, Take the
	// Bait).
	ShieldsController bool `json:"shields_controller,omitempty"`
	// GrowsFromPreventedDamage: beside ShieldsController, the creature
	// puts a +1/+1 counter on itself for each point of damage to its
	// controller a prevention stops (#10373, Selfless Squire).
	GrowsFromPreventedDamage bool `json:"grows_from_prevented_damage,omitempty"`
	// StripsProtection: an activated row that takes hexproof,
	// indestructible or shroud from the opponents' permanents until end
	// of turn (#7112, Shadowspear).
	StripsProtection bool `json:"strips_protection,omitempty"`
	// LosesLifeTargetManaValue: its controller loses life equal to its
	// target's mana value (#6713, Feed the Swarm; on a triggered row,
	// #6699, Phyrexian Delver).
	LosesLifeTargetManaValue bool `json:"loses_life_target_mana_value,omitempty"`
	// DamagesController: the damage it deals to its controller, or the
	// life its controller loses, on resolution (#7056, Ashes to Ashes 5).
	DamagesController int `json:"damages_controller,omitempty"`
	// EntersRemovesCreature: the creatures an opponent controls its
	// enters trigger destroys or exiles, on the card and on a graveyard
	// row that returns it (#7040, Ravenous Chupacabra 1).
	EntersRemovesCreature int `json:"enters_removes_creature,omitempty"`
	// EntersDestroys: the card types of the one target its enters trigger
	// destroys, comma-separated (#7716, Loran of the Third Path
	// "artifact,enchantment").
	EntersDestroys string `json:"enters_destroys,omitempty"`
	// EntersSteals: the card types of the one target its enters trigger
	// takes control of for good, or for as long as its controller controls
	// it, comma-separated (#7654, Master Thief "artifact").
	EntersSteals string `json:"enters_steals,omitempty"`
	// EntersStealsUpToX: that target's mana value is at most the cast's X
	// (#7654, Thieving Skydiver kicked).
	EntersStealsUpToX bool `json:"enters_steals_up_to_x,omitempty"`
	// EntersExilesEachOpponent: its enters trigger exiles up to one
	// nonland permanent of each opponent until it leaves (#7986, Grasp of
	// Fate).
	EntersExilesEachOpponent bool `json:"enters_exiles_each_opponent,omitempty"`
	// EntersDamagesCreature: the damage its enters trigger deals one
	// target creature an opponent controls (#8051, Skysovereign 3).
	EntersDamagesCreature int `json:"enters_damages_creature,omitempty"`
	// EntersReturnsToHand: the card types its enters trigger returns from
	// its controller's graveyard to their hand, comma-separated,
	// "permanent" or "card" (#6655, Eternal Witness "card").
	EntersReturnsToHand string `json:"enters_returns_to_hand,omitempty"`
	// EntersDrawsWith: what its controller must control for its enters
	// trigger to draw a card, "creature_power_4" or "artifact" (#6655,
	// Garruk's Uprising "creature_power_4").
	EntersDrawsWith string `json:"enters_draws_with,omitempty"`
	// EntersTreasuresPer: the card types its enters trigger makes one
	// Treasure for each of among its controller's opponents' permanents,
	// comma-separated (#6655, Dockside Extortionist
	// "artifact,enchantment").
	EntersTreasuresPer string `json:"enters_treasures_per,omitempty"`
	// SearchesLibrary: an instant or sorcery whose own instruction is
	// "Search your library ..." (#6696, Harrow). Not an amount: Priced
	// ignores it.
	SearchesLibrary bool `json:"searches_library,omitempty"`
	// SearchesForX: a spell with {X} in its cost that searches for a card
	// of mana value X or less (#8076, Green Sun's Zenith, Finale of
	// Devastation). Not an amount: Priced ignores it.
	SearchesForX bool `json:"searches_for_x,omitempty"`
	// MoreAtX: a spell with {X} in its cost that does more once X is this
	// or more (#9783, Finale of Promise's 10). Not an amount: Priced
	// ignores it.
	MoreAtX int `json:"more_at_x,omitempty"`
	// EntersReanimates: the card types its enters trigger returns from
	// its controller's graveyard to the battlefield (#7900, Phyrexian
	// Delver "creature").
	EntersReanimates string `json:"enters_reanimates,omitempty"`
	// EntersReanimatesLosesLife: and its controller then loses life equal
	// to the returned card's mana value (#7900, Phyrexian Delver).
	EntersReanimatesLosesLife bool `json:"enters_reanimates_loses_life,omitempty"`
	// EntersReanimatesAnyGraveyard: and its target may be in any
	// graveyard (#8238, Necromancy).
	EntersReanimatesAnyGraveyard bool `json:"enters_reanimates_any_graveyard,omitempty"`
	// UpkeepDamageEachPlayerGrows: the counters it puts on itself in its
	// controller's upkeep before dealing damage equal to its counters to
	// each player, its controller among them (#6793, Descent into
	// Avernus 2).
	UpkeepDamageEachPlayerGrows int `json:"upkeep_damage_each_player_grows,omitempty"`

	// UpkeepSacrificesSelfWithoutCreature: its upkeep trigger sacrifices
	// a creature, or itself when its controller has none (#7963, Eldrazi
	// Monument).
	UpkeepSacrificesSelfWithoutCreature bool `json:"upkeep_sacrifices_self_without_creature,omitempty"`

	// PowerCountsCreatures: a creature whose power is the number of
	// creatures its controller controls (#6723, Adeline, Resplendent
	// Cathar), so the tokens it makes as it attacks add to its damage.
	PowerCountsCreatures bool `json:"power_counts_creatures,omitempty"`
	// DamageSacrificesPermanents: a creature whose controller sacrifices
	// that many permanents instead of it being dealt damage (#7727:
	// Dralnu, Lich Lord), so damage never kills it.
	DamageSacrificesPermanents bool `json:"damage_sacrifices_permanents,omitempty"`
	// SizeCounts ("land" or "artifact"): a creature whose power and
	// toughness are each the number of such permanents its controller
	// controls (#6699: Lumra, Master of Etherium); "graveyard_creature":
	// the number of creature cards in its controller's graveyard (#7730:
	// Old Stickfingers); "all_graveyards_creature": in every player's
	// (#6699: Mortivore; Lhurgoyf's toughness is one more); "hand": the cards in its
	// controller's hand (#7617: Psychosis Crawler). Off the battlefield its
	// `power` and `toughness` are absent. A printed toughness (#8451:
	// Necrogoyf's 4) means only the power counts.
	SizeCounts string `json:"size_counts,omitempty"`
	// NeedsLandTypes: the spell does nothing unless its controller controls
	// a land with one of these land types, space separated (#7442, March
	// from Velis Vel's nonbasic types, Corrupt "Swamp").
	NeedsLandTypes string `json:"needs_land_types,omitempty"`
	// LandsBecomeCopies: the spell's controller's lands of a land type chosen
	// as it resolves each become a copy of its target (#9174, March from
	// Velis Vel). Not an amount: Priced ignores it.
	LandsBecomeCopies bool `json:"lands_become_copies,omitempty"`
	// TargetsSpell: every target clause of the spell picks from the stack
	// (#6699), a counterspell or a redirect.
	TargetsSpell bool `json:"targets_spell,omitempty"`
	// Storm: how many storm triggers the spell has (CR 702.40, #8330),
	// each a copy for every other spell cast before it this turn. Read
	// off the card's rows, never declared. Not an amount of this purpose,
	// so Priced does not count it.
	Storm int `json:"storm,omitempty"`
	// RemovesByExile: its removal of its target permanent exiles it
	// (#6789, Deadly Rollick), which indestructible does not answer.
	RemovesByExile bool `json:"removes_by_exile,omitempty"`
	// DestroysTarget: an activated row that destroys its targets, beside
	// `remove` on any but a loyalty row (#6715, Ob Nixilis Reignited;
	// #9574, Seal of Doom).
	DestroysTarget bool `json:"destroys_target,omitempty"`
	// StunsTarget: an activated row that only taps its single target and
	// puts that many stun counters on it (#7620, Kaito, Bane of
	// Nightmares 2).
	StunsTarget int `json:"stuns_target,omitempty"`
	// Steals: its controller gains control of its target permanent for
	// good (#7022); on a self_dies row, its death does (#7810, Keiga).
	Steals bool `json:"steals,omitempty"`
	// ExilesHost: an Aura's activated row that exiles the creature it
	// enchants (#7081).
	ExilesHost bool `json:"exiles_host,omitempty"`
	// FreeCastTop: it looks at the top cards of the library, one for each
	// permanent of this subtype its controller controls, and one of them of
	// mana value FreeCastMaxManaValue or less may be cast free (#7041).
	FreeCastTop          string `json:"free_cast_top,omitempty"`
	FreeCastMaxManaValue int    `json:"free_cast_max_mana_value,omitempty"`
	// FreeCastTopCount: it looks at this many top cards of the library and
	// one of them (of mana value FreeCastMaxManaValue or less, when that
	// is set) may be cast free (#7941, Aetherworks Marvel's 6).
	FreeCastTopCount int `json:"free_cast_top_count,omitempty"`
	// FreeCastFromHandMaxMV: as the spell resolves its controller may cast
	// one spell of at most this mana value free from their hand (#7974,
	// Rishkar's Expertise 5). Not an amount: Priced ignores it.
	FreeCastFromHandMaxMV int `json:"free_cast_from_hand_max_mv,omitempty"`
	// FreeWithCommander: the spell costs no mana while its controller
	// controls a commander (#7974, Flawless Maneuver). Priced ignores it.
	FreeWithCommander bool `json:"free_with_commander,omitempty"`
	// DrawStepDraws: a triggered row has each player draw this many
	// additional cards in their own draw step (#7974, Howling Mine 1).
	// Priced ignores it.
	DrawStepDraws int `json:"draw_step_draws,omitempty"`
	// RevealsTopDrains: a triggered row that reveals the top card of its
	// controller's library, puts it into their hand, and makes each
	// opponent lose life equal to its mana value (#7953, Yuriko).
	RevealsTopDrains bool `json:"reveals_top_drains,omitempty"`
	// FreePlayExiled: one exiled card may be played free (#6665): "source"
	// for those exiled with the row's source, else the counter on an
	// opponent's exiled card.
	FreePlayExiled string `json:"free_play_exiled,omitempty"`
	// PutsCreatureFromHandOrTop: it puts a creature card from the hand or
	// the top of the library onto the battlefield (#6665).
	PutsCreatureFromHandOrTop bool `json:"puts_creature_from_hand_or_top,omitempty"`
	// SurviveNeedsGift: its `survive` answer holds only when its gift
	// was promised (#6789, Dawn's Truce).
	SurviveNeedsGift bool `json:"survive_needs_gift,omitempty"`
	// SurviveBlinksSelf: its `survive` answer exiles its own source and
	// returns it at once, which a targeted item misses and a sweep does
	// not (#8241, Aethergeode Miner).
	SurviveBlinksSelf bool `json:"survive_blinks_self,omitempty"`
	// SurvivePhasesOut: its `survive` answer phases its controller's
	// permanents out, which an exile, bounce or −N/−N sweep misses too
	// (#8453, Teferi's Protection).
	SurvivePhasesOut bool `json:"survive_phases_out,omitempty"`
	// PreventsOnlyDamageToYou: every prevention its `prevent` answer
	// declares is of damage that would be dealt to its controller
	// (#7313; on the wire for #10231): Riot Control, Samite Ministration,
	// a Circle of Protection. It saves no permanent. Without
	// PreventsCombatDamageOnly beside it, it also stops a burn spell or a
	// damage trigger aimed at its controller.
	PreventsOnlyDamageToYou bool `json:"prevents_only_damage_to_you,omitempty"`
	// PreventsCombatDamageOnly: every prevention its `prevent` answer
	// declares is of combat damage alone (#7251; on the wire for #10231):
	// Holy Day, Fog, Inkshield. It answers no burn or damage trigger on
	// the stack.
	PreventsCombatDamageOnly bool `json:"prevents_combat_damage_only,omitempty"`
	// RemovesByBounce: its removal of its target permanent returns it to
	// its owner's hand (#7088, Into the Roil), which indestructible does
	// not answer. On a card, a mode, or an activated or triggered row.
	RemovesByBounce bool `json:"removes_by_bounce,omitempty"`
	// ExilesUntilLeaves: a triggered or activated row exiles its targets
	// until its source leaves the battlefield, so it exiles nothing once
	// the source has left (#9449, Banisher Priest). Not on Oblivion Ring's
	// row, whose exile happens anyway.
	ExilesUntilLeaves bool `json:"exiles_until_leaves,omitempty"`
	// Discards is the cards its controller discards on resolution.
	Discards int `json:"discards,omitempty"`
	// DiscardsHand: its controller always discards their whole hand as
	// the spell resolves, so discards stays absent (#7634: Windfall).
	DiscardsHand bool `json:"discards_hand,omitempty"`
	// EachPlayerLosesHand: the spell's resolution always takes every
	// player's whole hand away (shuffled into the library or discarded),
	// so a card held through it is gone (#10247: Timetwister, Memory).
	EachPlayerLosesHand bool `json:"each_player_loses_hand,omitempty"`
	// DrawsIfDiscards: Draws happen only if its controller discards the
	// Discards, which it may decline (#8026: Thrilling Discovery).
	DrawsIfDiscards bool `json:"draws_if_discards,omitempty"`
	// Lands is the land cards it puts onto the battlefield.
	Lands int `json:"lands,omitempty"`
	// LandsUntapped is how many of those lands enter untapped, so their
	// mana is there the turn it resolves (ADR 0136 §2). Never more than
	// Lands.
	LandsUntapped int `json:"lands_untapped,omitempty"`
	// LandsUntappedAtLands: the lands that enter tapped untap once their
	// controller controls this many lands, the found land counted (#8482:
	// Fabled Passage 4).
	LandsUntappedAtLands int `json:"lands_untapped_at_lands,omitempty"`
	// RefundsLands is the N of its "untap up to N lands" (#6767).
	RefundsLands int `json:"refunds_lands,omitempty"`
	// TutorsOntoBattlefield is how many of Tutors it puts onto the
	// battlefield rather than into the hand (#6665): Kuldotha
	// Forgemaster 1.
	TutorsOntoBattlefield int `json:"tutors_onto_battlefield,omitempty"`
	// TutorsLandToHand is how many of Tutors can find nothing but a land
	// card, put into the hand (#7632): Sylvan Scrying 1. Never more than
	// Tutors.
	TutorsLandToHand int `json:"tutors_land_to_hand,omitempty"`
	// RevealsLandsToHand is how many cards from the top of the library it
	// reveals, every land among them put into the hand (#8056): Mulch 4.
	// It may find no land.
	RevealsLandsToHand int `json:"reveals_lands_to_hand,omitempty"`
	// LandsFromHand: those lands come from its controller's hand (#7081).
	LandsFromHand bool `json:"lands_from_hand,omitempty"`
	// Tutors is the cards it searches out to hand or to the top of the
	// library.
	Tutors int `json:"tutors,omitempty"`
	// SelfMillTutor is the cards it searches out into the graveyard.
	SelfMillTutor int `json:"self_mill_tutor,omitempty"`
	// Tokens is the tokens it creates for its controller.
	Tokens int `json:"tokens,omitempty"`
	// CreatureTokens is how many of Tokens are creature tokens (#3165).
	CreatureTokens int `json:"creature_tokens,omitempty"`
	// CreatureTokenPower and CreatureTokenToughness are each creature
	// token's printed size when declared (#6851). Not amounts: Priced
	// ignores them.
	CreatureTokenPower     int `json:"creature_token_power,omitempty"`
	CreatureTokenToughness int `json:"creature_token_toughness,omitempty"`
	// CreatureTokenKeywords is each such token's keyword abilities,
	// comma separated and lowercase ("flying"), when declared (#7011).
	// Not an amount.
	CreatureTokenKeywords string `json:"creature_token_keywords,omitempty"`
	// CreatureTokenSizeX: the row's one creature token is X/X, X the
	// activation's announced X (#8705, Shark Typhoon's cycled Shark).
	// Tokens and CreatureTokens stay absent.
	CreatureTokenSizeX bool `json:"creature_token_size_x,omitempty"`
	// CycledPayoff: on a cycling row, the purpose beside its draw is
	// what the card's own "when you cycle this card" trigger does (#8705:
	// Shark Typhoon, Decree of Pain, Valor's Flagship).
	CycledPayoff bool `json:"cycled_payoff,omitempty"`
	// FaceDown is the face-down 2/2 creatures it puts onto the
	// battlefield under its controller's control: a manifest or a cloak
	// (#7916). Not tokens.
	FaceDown int `json:"face_down,omitempty"`
	// FaceDownFromHand: those face-down cards are picked from its
	// controller's own hand (#7916, Scroll of Fate).
	FaceDownFromHand bool `json:"face_down_from_hand,omitempty"`
	// TokensPerControlled is the lowercase creature subtype whose count
	// under its controller's control is the number of creature tokens it
	// creates, counted at resolution (#3165).
	TokensPerControlled string `json:"tokens_per_controlled,omitempty"`
	// TokensCounted names what of its source counts the creature tokens
	// a row makes, each CreatureTokenPower/CreatureTokenToughness
	// (#6917): "source_plus_one_counters" (Hangarback Walker's dies
	// trigger), "source_counters" (Twitching Doll's sacrifice row),
	// "source_power" (Elenda, the Dusk Rose's dies trigger),
	// "lands_you_control" (Garruk, Primal Hunter's −6, #7912; Avenger of
	// Zendikar's enters Plants, on the card itself, #8079), "x" (the
	// X its spell was cast with, on the card itself: Secure the Wastes,
	// #8015), "paid_x" (the {X} its cycle trigger's controller pays as it
	// resolves, on a cycling row: Decree of Justice, #8753),
	// "target_opponents_creatures" (the creatures its target opponents
	// control, on the card itself: Call the Coppercoats, #10117).
	TokensCounted string `json:"tokens_counted,omitempty"`
	// Energy is the energy counters it gives its controller (ADR 0129
	// §7).
	Energy int `json:"energy,omitempty"`
	// BecomesMonarch: the row makes its controller the monarch ("When
	// this enters, you become the monarch", #8104).
	BecomesMonarch bool `json:"becomes_monarch,omitempty"`
	// CantLoseAtLife: the spell's fateful hour stops its controller losing
	// the game this turn at this life or less (Courageous Resolve 5,
	// #8286). Declared on the card.
	CantLoseAtLife int `json:"cant_lose_at_life,omitempty"`
	// TakesInitiative: the row makes its controller take the initiative
	// ("When this enters, you take the initiative").
	TakesInitiative bool `json:"takes_initiative,omitempty"`
	// Sweep is present on a board wipe.
	Sweep *SweepView `json:"sweep,omitempty"`
	// PickedRemoval is present on a spell that removes one permanent
	// nobody targets, chosen as it resolves (#6921): Council's Judgment.
	PickedRemoval *PickedRemovalView `json:"picked_removal,omitempty"`
	// DeathPayoff is set on a triggered row that pays out whenever a
	// creature its controller controls dies.
	DeathPayoff bool `json:"death_payoff,omitempty"`
	// DeathPayoffAnyCreature: the death_payoff row also fires when a
	// creature another player controls dies (#6595): Blood Artist.
	DeathPayoffAnyCreature bool `json:"death_payoff_any_creature,omitempty"`
	// DeathPayoffOthersOnly: the death_payoff row does not fire on its
	// own source's death, "another creature" (#6918): Syr Konrad.
	DeathPayoffOthersOnly bool `json:"death_payoff_others_only,omitempty"`
	// DeathPayoffCreatureCards: the death_payoff row also fires when a
	// creature card is put into a graveyard from anywhere other than the
	// battlefield (#7566): Syr Konrad. Entomb's pick reads it.
	DeathPayoffCreatureCards bool `json:"death_payoff_creature_cards,omitempty"`
	// DeathPayoffTokensOnly: the death_payoff row fires on a token's
	// death or leaving alone (#9480): Nadier's Nightblade, Mirkwood Bats.
	// A nontoken creature's death does not pay it.
	DeathPayoffTokensOnly bool `json:"death_payoff_tokens_only,omitempty"`
	// TokenDeathLoseLifeEachOpponent is the life each opponent loses on
	// one firing of a death_payoff row that only a token pays (#10411):
	// Nadier's Nightblade 1, Mirkwood Bats 1. A nontoken's death pays it
	// nothing, so it is not lose_life_each_opponent.
	TokenDeathLoseLifeEachOpponent int `json:"token_death_lose_life_each_opponent,omitempty"`
	// GraveyardLeavePayoff is present on a triggered row that hurts each
	// opponent whenever cards leave its controller's graveyard (#6767:
	// Syr Konrad, the Grim).
	GraveyardLeavePayoff *GraveyardLeavePayoffView `json:"graveyard_leave_payoff,omitempty"`
	// ExilesTargetGraveyard: the row exiles the whole graveyard of the
	// player it targets (#6767: Bojuka Bog).
	ExilesTargetGraveyard bool `json:"exiles_target_graveyard,omitempty"`
	// ReturnsGraveyardCreatures: the spell puts every creature card
	// each player exiled from their graveyard onto the battlefield under
	// its owner's control, beside a Sweep that sacrifices every creature
	// (#6923: Living Death).
	ReturnsGraveyardCreatures bool `json:"returns_graveyard_creatures,omitempty"`
	// ReturnsOwnGraveyard: the spell returns every card of this sweep
	// class ("artifacts_and_enchantments") from its controller's
	// graveyard to the battlefield (#7709: Redress Fate).
	ReturnsOwnGraveyard string `json:"returns_own_graveyard,omitempty"`
	// ReturnedPower, ReturnedToughness and ReturnedKeywords: each
	// creature card ReturnsOwnGraveyard returns enters as this size with
	// these keywords, its own abilities kept (#8012: Storm of Souls'
	// 1/1 Spirits with flying). Zero when it enters as printed.
	ReturnedPower     int    `json:"returned_power,omitempty"`
	ReturnedToughness int    `json:"returned_toughness,omitempty"`
	ReturnedKeywords  string `json:"returned_keywords,omitempty"`
	// SurveilsThenReturnsCreature: the spell surveils, then returns a
	// creature card its controller picks from their own graveyard to the
	// battlefield (#7331: Charnel Serenade, Concoct). Not priced: only the
	// surveil's own answer reads it.
	SurveilsThenReturnsCreature bool `json:"surveils_then_returns_creature,omitempty"`
	// ReturnsTopCreatureForTurn: the spell returns the top creature card
	// of its controller's graveyard to the battlefield with haste, and
	// exiles it at the beginning of the next end step (#8541: Corpse
	// Dance, Shallow Grave). Not an amount: Priced ignores it.
	ReturnsTopCreatureForTurn bool `json:"returns_top_creature_for_turn,omitempty"`
	// LoseLifeEachOpponent is the life each opponent loses on one
	// firing of a triggered row: one death of a death_payoff row
	// (Zulaport Cutthroat 1), or one firing of a `fires` row (#6610).
	LoseLifeEachOpponent int `json:"lose_life_each_opponent,omitempty"`
	// DiscardPayoff is present on a triggered row that pays out
	// whenever its controller discards a card it matches (ADR 0126's
	// amendment of 2026-10-06).
	DiscardPayoff *DiscardPayoffView `json:"discard_payoff,omitempty"`
	// SacrificePayoff is present on a triggered or activated row that
	// asks "you may sacrifice" as it resolves and pays out when one goes
	// (#6984, #7081).
	SacrificePayoff *SacrificePayoffView `json:"sacrifice_payoff,omitempty"`
	// OnOpponentDiscard is present on a triggered row of a card that
	// pays out when an opponent's spell or ability makes its controller
	// discard that card, in discard_payoff's units (ADR 0153 §5).
	OnOpponentDiscard *DiscardPayoffView `json:"on_opponent_discard,omitempty"`
	// LandfallPayoff is present on a triggered row that pays out
	// whenever a land enters under its controller's control, and says
	// what it pays for each land (#3072).
	LandfallPayoff *LandfallPayoffView `json:"landfall_payoff,omitempty"`
	// CreatureEnterPayoff is present on a triggered row that pays out
	// whenever a creature enters under its controller's control, and
	// says what it pays for each creature (#3165).
	CreatureEnterPayoff *CreatureEnterPayoffView `json:"creature_enter_payoff,omitempty"`
	// LifeGainPayoff is present on a triggered row that pays out
	// whenever its controller gains life, and says what it pays for each
	// life-gain event (#4979).
	LifeGainPayoff *LifeGainPayoffView `json:"life_gain_payoff,omitempty"`
	// TargetPunish is present on a triggered row that takes life from a
	// player when a permanent becomes the target of a spell or ability, and
	// says who loses what and which targetings fire it (#9045).
	TargetPunish *TargetPunishView `json:"target_punish,omitempty"`
	// CountersManaValue is present on a triggered row that counters each
	// spell cast whose mana value is a number read off its source (#9047):
	// "source_charge_counters" (Chalice of the Void).
	CountersManaValue string `json:"counters_mana_value,omitempty"`
	// CastPayoff is present on a triggered row that pays out whenever
	// its controller casts a spell of a kind: what it pays per cast
	// (#6610).
	CastPayoff *CastPayoffView `json:"cast_payoff,omitempty"`
	// Fires is how often a triggered row fires (#6595): "your_upkeep",
	// "your_first_main" (#7654), "opponent_draw", "opponent_second_draw" (#7974, each opponent's
	// second card in a turn), "combat_damage_to_player", "creature_enters",
	// "life_gain", "self_attacks" (#6608), "you_attack" (#6659),
	// "you_attack_player" (#7638, once for each player attacked),
	// "self_dies" (#6712), "creature_attacks" (#6724), "saddled_attacks"
	// (#6851), "player_attacks" (#6922), "your_combat" (#6809),
	// "your_end_step" (#7331),
	// "becomes_level" (#7080, once), "you_cast" (#7080, each spell of
	// CastSpells' kind its controller casts), "you_draw" (#7080),
	// "opponent_artifact_dies" (#7080), "opponent_search" (#6696, each
	// search of an opponent's own library), "counters_on_self" (#7618,
	// +1/+1 counters put on its source), "your_nontoken_creature_dies"
	// (#7952, a nontoken creature its controller controls),
	// "opponent_nontoken_creature_dies" (#8305, a nontoken creature an
	// opponent of its controller controls), "nontoken_creature_dies"
	// (#8441, any player's nontoken creature), "you_surveil"
	// (#7150), "opponent_upkeep" or "each_upkeep" (#7617),
	// "opponent_loses_life" (#8011, each life loss of an opponent of its
	// controller's), once per event. The row's other amounts are what one
	// firing does. Not an amount: Priced ignores it.
	Fires string `json:"fires,omitempty"`
	// AttackersAtLeast: a "player_attacks" row fires when any player
	// attacks with at least this many creatures (#6922): Aurelia, the
	// Law Above's 3 and 5. Not an amount: Priced ignores it.
	AttackersAtLeast int `json:"attackers_at_least,omitempty"`
	// AttackerMinPower: a "you_attack" or "you_attack_player" row fires
	// only when an attacking creature (one attacking that player) has at
	// least this power (#7638): Bitter Work's 4. Not an amount: Priced
	// ignores it.
	AttackerMinPower int `json:"attacker_min_power,omitempty"`
	// FiresIf: the condition a firing also needs, "creature_died",
	// "land_entered" or "pack_tactics" (#8338). Not an amount.
	FiresIf string `json:"fires_if,omitempty"`
	// PerOpponent: one firing does the row's amounts once for each
	// opponent of its controller (#6659): Adeline's Human for each.
	PerOpponent bool `json:"per_opponent,omitempty"`
	// OncePerTurn: the row fires at most once each turn, on the first
	// event (#7080): Gourmand's Talent's "for the first time each turn".
	// Not an amount: Priced ignores it.
	OncePerTurn bool `json:"once_per_turn,omitempty"`
	// EnteringCounters is the +1/+1 counters a creature_enters row puts
	// on the creature that fired it (#6595).
	EnteringCounters int `json:"entering_counters,omitempty"`
	// EnteringDamage is the damage a creature_enters row's source deals
	// to the creature that fired it (#7183): Marauding Raptor 2.
	EnteringDamage int `json:"entering_damage,omitempty"`
	// EntryPowerDamage: whenever a creature it names enters under its
	// controller's control, that creature's power in damage to any target
	// (#7381): Terror of the Peaks, Warstorm Surge, Pyrogoyf.
	EntryPowerDamage *EntryPowerDamageView `json:"entry_power_damage,omitempty"`
	// CopiesCreature: on a self_attacks row, one firing creates a token
	// copy of another creature of its controller's that it names (#7381):
	// Satya, Aetherflux Genius.
	CopiesCreature *CopiesCreatureView `json:"copies_creature,omitempty"`
	// DrawsAtPower: a creature_enters row draws its Draws for a creature
	// with at least this power and puts its EnteringCounters on any
	// other (#6595).
	DrawsAtPower int `json:"draws_at_power,omitempty"`
	// UnlocksAtPower: the row puts a +1/+1 counter on its target, then
	// checks for a creature of its controller's with at least this
	// power (#7380): Fight Rigging 7. Not an amount: Priced ignores it.
	UnlocksAtPower int `json:"unlocks_at_power,omitempty"`
	// LoseLifeThatMuch: a life_gain row's target opponent loses as much
	// life as its controller gained (#6595).
	LoseLifeThatMuch bool `json:"lose_life_that_much,omitempty"`
	// GainLifeThatMuch: an opponent_loses_life row's controller gains as
	// much life as the opponent lost (#8011): Exquisite Blood.
	GainLifeThatMuch bool `json:"gain_life_that_much,omitempty"`
	// DrawerLosesLife: an opponent_draw row makes the opponent who drew
	// lose this much life (#6626).
	DrawerLosesLife int `json:"drawer_loses_life,omitempty"`
	// DrawerAnyPlayer: the opponent_draw row fires on every player's draw,
	// its controller's too (#6610). Not an amount.
	DrawerAnyPlayer bool `json:"drawer_any_player,omitempty"`
	// EntererLosesLife: an opponent_creature_enters row makes the opponent
	// whose creature entered lose this much life, damage included (#9415).
	// Priced ignores it.
	EntererLosesLife int `json:"enterer_loses_life,omitempty"`
	// EntererAnyPlayer: that row fires on every other creature, its
	// controller's too (#9415). Not an amount.
	EntererAnyPlayer bool `json:"enterer_any_player,omitempty"`
	// CasterLosesLife: an opponent_cast row makes the opponent whose cast
	// fired it lose this much life, damage included (#10362). Priced
	// ignores it.
	CasterLosesLife int `json:"caster_loses_life,omitempty"`
	// CasterHitAtPower: that row's source deals the caster damage equal to
	// its power (#10362). Not an amount.
	CasterHitAtPower bool `json:"caster_hit_at_power,omitempty"`
	// ActivatorLosesLife: an opponent_activates row makes the opponent who
	// activated a non-mana ability lose this much life, damage included
	// (#10397). Priced ignores it.
	ActivatorLosesLife int `json:"activator_loses_life,omitempty"`
	// ActivatorSourceTypes: the card types, comma-separated, of the
	// permanent whose ability fires that row; empty is any (#10397).
	ActivatorSourceTypes string `json:"activator_source_types,omitempty"`
	// ActivatorAnyPlayer: that row fires on every player's activation, its
	// controller's too (#10397). Not an amount.
	ActivatorAnyPlayer bool `json:"activator_any_player,omitempty"`
	// ReflectsDamageOf: each creature of this subtype the row's controller
	// controls deals the damage it is dealt to any target that isn't one
	// (#6610): Wrathful Raptors "dinosaur". Priced ignores it.
	ReflectsDamageOf string `json:"reflects_damage_of,omitempty"`
	// PlayerSacrifices ("creature"): an opponent_upkeep or each_upkeep
	// row makes the player whose upkeep it is sacrifice one permanent of
	// this kind (#7617). Not an amount: Priced ignores it.
	PlayerSacrifices string `json:"player_sacrifices,omitempty"`
	// EachPlayerSacrificesX ("creature"): each player, the row's
	// controller among them, sacrifices the X the source was cast for, of
	// this kind (#8951). Not an amount: Priced ignores it.
	EachPlayerSacrificesX string `json:"each_player_sacrifices_x,omitempty"`
	// CountersPerSacrificed: the source enters with this many +1/+1
	// counters for each permanent EachPlayerSacrificesX takes (#8951):
	// Gluttonous Hellkite 2. Priced ignores it.
	CountersPerSacrificed int `json:"counters_per_sacrificed,omitempty"`
	// SacrificedWithout: a state trigger sacrifices its source while its
	// controller controls no other permanent whose type line has all these
	// words (#7617): Covetous Dragon "artifact". Priced ignores it.
	SacrificedWithout string `json:"sacrificed_without,omitempty"`
	// OwnReturnDraws: one firing lets its controller return one nonland
	// permanent they own to their hand, and they draw this many cards only
	// if they do (#7952). Priced ignores it: named_option.go reads it.
	OwnReturnDraws int `json:"own_return_draws,omitempty"`
	// SacrificerPoison: an opponent_sacrifice row gives the opponent who
	// sacrificed this many poison counters (#7023).
	SacrificerPoison int `json:"sacrificer_poison,omitempty"`
	// SacrificedNoncreatureToken: an opponent_sacrifice row fires only
	// for a noncreature token (#7023).
	SacrificedNoncreatureToken bool `json:"sacrificed_noncreature_token,omitempty"`
	// CastSpells narrows a "you_cast" row to "instant_or_sorcery",
	// "noncreature", "legendary", "treasure_paid" (#7080), "artifact",
	// "creature", "enchantment", "historic" (#6696) or
	// "colorless_creature" (#7331) spells; empty is any spell. Not an
	// amount: Priced ignores it.
	CastSpells string `json:"cast_spells,omitempty"`
	// FiresSubtype narrows a "you_cast" row to spells of a subtype (a
	// creature type, or an Aura) and a "creature_attacks" row to attacking
	// creatures of it (#8385): Deeproot Waters "Merfolk", Sanctum Seeker
	// "Vampire". On a death_payoff row, the creatures whose death fires it
	// (#9281). On a "you_attack_player" row, the attackers that fire it
	// (#10396, Demonic Covenant "Demon"). Not an amount: Priced ignores it.
	FiresSubtype string `json:"fires_subtype,omitempty"`
	// Manifests is the cards one firing manifests from the top of the
	// controller's library, each a face-down 2/2 (#7331, CR 701.40a).
	// Read by the cast engines' prices alone: Priced ignores it.
	Manifests int `json:"manifests,omitempty"`
	// DamageEachOpponentCastMV: a you_cast row deals each opponent damage
	// equal to the cast spell's mana value (#7080). This field and the
	// four below are read by a Class level's price alone: Priced ignores
	// them.
	DamageEachOpponentCastMV bool `json:"damage_each_opponent_cast_mv,omitempty"`
	// TargetCounters is the +1/+1 counters one firing puts on one target
	// creature its controller controls (#7080).
	TargetCounters int `json:"target_counters,omitempty"`
	// GraveyardReturn is the cards a becomes_level, self_leaves or
	// self_dies row returns from its controller's graveyard (#7080,
	// #7737, #7615).
	GraveyardReturn *GraveyardReturnView `json:"graveyard_return,omitempty"`
	// CopiesToken: a becomes_level row copies a token its controller
	// controls (#7080).
	CopiesToken bool `json:"copies_token,omitempty"`
	// TreasureExtraMana is the additional mana each of its controller's
	// Treasures makes, in a level's level_adds only (#7080).
	TreasureExtraMana int `json:"treasure_extra_mana,omitempty"`
	// DoublesPlusOneCounters: on a card, +1/+1 counters put on its
	// controller's creatures are doubled (#6595).
	DoublesPlusOneCounters bool `json:"doubles_plus_one_counters,omitempty"`
	// DoublesTokens: on a card, tokens created under its controller's
	// control are doubled (#7654, Parallel Lives).
	DoublesTokens bool `json:"doubles_tokens,omitempty"`
	// DoublesDamageToChosen: on a card, a source's damage to the player
	// named by its chosen_player_id, or to a permanent that player
	// controls, is doubled (#8217): Sawhorn Nemesis.
	DoublesDamageToChosen bool `json:"doubles_damage_to_chosen,omitempty"`
	// ExtraPlusOneCounters: on a card, +1/+1 counters put on its
	// controller's permanents are that many plus this many (#7736):
	// Kami of Whispered Hopes' 1.
	ExtraPlusOneCounters int `json:"extra_plus_one_counters,omitempty"`
	// CreatureEntryCounters: on a card, the +1/+1 counters each nontoken
	// creature its controller casts can enter with because of it
	// (#6595): Rhythm of the Wild's riot 1, Grumgully, the Generous's
	// counter (#6655).
	CreatureEntryCounters int `json:"creature_entry_counters,omitempty"`
	// Pump is what the row gives its own source until end of turn
	// (ADR 0130's amendment of 2026-10-07).
	Pump *PumpView `json:"pump,omitempty"`
	// AttackerPump is what a host_attacks trigger gives the equipped
	// creature that attacked, until end of turn (#10293): Razorfield
	// Ripper's +X/+X. Pump is the row's own source.
	AttackerPump *PumpView `json:"attacker_pump,omitempty"`
	// AttackerPumpPerEnergy: AttackerPump's power and toughness also get
	// its controller's energy as the trigger resolves, after the row's own
	// energy (#10293).
	AttackerPumpPerEnergy bool `json:"attacker_pump_per_energy,omitempty"`
	// ExtraCombat is the additional combat phases it adds.
	ExtraCombat int `json:"extra_combat,omitempty"`
	// ExtraCombatAttackers is who attacks in them (#8287): "attacked"
	// (the creatures that attacked this turn, untapped by it) or
	// "vigilant" (the creatures untapped as it resolves, given vigilance)
	// or "untapped" (every creature its controller controls, untapped by
	// it: #8300, Aggravated Assault) or "each_combat" (the creatures that
	// attacked this turn, untapped at each combat this turn: #8300, Full
	// Throttle) or "one_target" (the one creature it untaps and the
	// untapped ones: #8300, Seize the Day) or "attacking" (the creatures
	// attacking as a free attack trigger resolves, untapped by it: #8300,
	// Karlach, Fury of Avernus).
	ExtraCombatAttackers string `json:"extra_combat_attackers,omitempty"`
	// ExtraTurns is the extra turns its controller takes after this one
	// (CR 500.7, ADR 0188 Decision 10).
	ExtraTurns int `json:"extra_turns,omitempty"`
	// SkipsTurns is the next turns its controller skips (CR 614.10).
	SkipsTurns int `json:"skips_turns,omitempty"`
	// LosesAtExtraTurnEnd: its controller takes an extra turn and loses
	// the game at the beginning of that turn's end step (#9676: Chance for
	// Glory, Final Fortune, Last Chance, Warrior's Oath).
	LosesAtExtraTurnEnd bool `json:"loses_at_extra_turn_end,omitempty"`
	// PreventCombatDamageToSelf: it prevents all combat damage that
	// would be dealt to its source this turn.
	PreventCombatDamageToSelf bool `json:"prevent_combat_damage_to_self,omitempty"`
	// ShieldsAttacker: it untaps its target attacking creature and
	// prevents all combat damage dealt to and by it this turn (Maze of
	// Ith, #8255).
	ShieldsAttacker bool `json:"shields_attacker,omitempty"`
	// DamageToCreature is the damage it deals to one target creature.
	DamageToCreature int `json:"damage_to_creature,omitempty"`
	// DamageEachOpponent is the damage it deals to each opponent.
	DamageEachOpponent int `json:"damage_each_opponent,omitempty"`
	// DamageEachOpponentPower: a self_dies row deals each opponent damage
	// equal to its source's power (#7141): Flaming Tyrannosaurus. So does
	// a self_attacks row, as it resolves (#7638): Giggling Skitterspike.
	DamageEachOpponentPower bool `json:"damage_each_opponent_power,omitempty"`
	// DamageEachOpponentPerType is the lowercase subtype whose
	// permanents under its controller's control are the damage a
	// self_attacks row deals to each opponent (#7638): Dáin of the
	// Ancient Halls "dwarf".
	DamageEachOpponentPerType string `json:"damage_each_opponent_per_type,omitempty"`
	// DamageDefenderPerType is the lowercase type whose permanents under
	// the defending player's control are the damage a self_attacks row
	// deals that player (#8234): Generous Plunderer "artifact".
	DamageDefenderPerType string `json:"damage_defender_per_type,omitempty"`
	// DamageAnyTargetPerType is the lowercase subtype whose permanents
	// under its controller's control are the damage a self_attacks row
	// deals to any one target as it resolves, the creature tokens the row
	// makes first included (#10156): Rolling Hamsphere's "hamster".
	DamageAnyTargetPerType string `json:"damage_any_target_per_type,omitempty"`
	// DamageDefender is the damage one firing of a creature_attacks row
	// deals the player the attacking creature attacks (#6724):
	// Hellrider's 1.
	DamageDefender int `json:"damage_defender,omitempty"`
	// CounterAnthem: on a creature_attacks row, each firing puts one
	// counter of its kind on the row's source, and with threshold or
	// more every creature its controller controls gets pump (#6724):
	// Beastmaster Ascension's {kind: quest, threshold: 7, pump: +5/+5}.
	CounterAnthem *CounterAnthemView `json:"counter_anthem,omitempty"`
	// StandingGrant, on a card: what the permanent's unconditional static
	// abilities give its controller's creatures (#6724): Echoing Assault's
	// {pump: {keywords: [menace]}, tokens_only: true}.
	StandingGrant *StandingGrantView `json:"standing_grant,omitempty"`
	// OwnTurnAnimates, on a card: during its controller's turn, each
	// non-Equipment artifact and non-Aura enchantment that controller
	// controls with mana value min_mana_value or greater is a creature of
	// this base size with these keywords (#10156): Bello, Bard of the
	// Brambles's {min_mana_value: 4, power: 4, toughness: 4, keywords:
	// [indestructible, haste]}.
	OwnTurnAnimates *OwnTurnAnimationView `json:"own_turn_animates,omitempty"`
	// CommanderGrant, on a card: what a Background gives each commander
	// creature its controller owns (#8402, ADR 0251). It does nothing
	// without one, so a reader counts it for the creatures it reaches.
	CommanderGrant *CommanderGrantView `json:"commander_grant,omitempty"`
	// HalvesLife: on a combat_damage_to_player row, the player the
	// source hits loses half their life, rounded up (#6791): Shredder,
	// Shadow Master's.
	HalvesLife bool `json:"halves_life,omitempty"`
	// DeclineEmptiesLibrary: on a cumulative upkeep row, declining sets
	// off its source's "that player exiles all cards from their library"
	// (#9312, Thought Lash). Read by the trigger-order suggestion, which
	// puts a draw before it. Priced ignores it.
	DeclineEmptiesLibrary bool `json:"decline_empties_library,omitempty"`
	// AttackerCounters: on a combat_damage_to_player row, the +1/+1
	// counters one firing puts on each attacking creature its controller
	// controls (#6724): Drana, Liberator of Malakir's 1.
	AttackerCounters int `json:"attacker_counters,omitempty"`
	// LoseLifeEachOpponentCounted: on a combat_damage_to_player row, what
	// is counted for the life each opponent loses (#7631):
	// "creature_cards_in_your_graveyard" for Black Widow, Daring Operative.
	LoseLifeEachOpponentCounted string `json:"lose_life_each_opponent_counted,omitempty"`
	// LifeGain is the life its controller gains.
	LifeGain int `json:"life_gain,omitempty"`
	// AwakenLand is the N of "Awaken N—[cost]": the +1/+1 counters put
	// on a land its controller controls as it becomes a 0/0 Elemental
	// creature with haste (ADR 0135 §3). On an awaken offer only.
	AwakenLand int `json:"awaken_land,omitempty"`
	// ExtraLandDrops is the additional lands its controller may play:
	// each turn on a permanent ("you may play an additional land on
	// each of your turns"), this turn on an instant or sorcery (#2678).
	ExtraLandDrops int `json:"extra_land_drops,omitempty"`
	// LandfallExtraTriggers is how many additional times a landfall
	// trigger of a permanent its controller controls triggers, on the
	// card of a permanent that doubles them (#3146): Ancient
	// Greenwarden 1.
	LandfallExtraTriggers int `json:"landfall_extra_triggers,omitempty"`
	// UntapsTappedEntries names what its controller would have enter tapped
	// that is untapped at once (#7631): "permanents" on Amulet of Vigor's
	// triggered row, "lands" on the card of a permanent that has them enter
	// untapped (Horizon Explorer).
	UntapsTappedEntries string `json:"untaps_tapped_entries,omitempty"`
	// InstantSorceryExtraTriggers is how many additional times a
	// triggered ability of a permanent its controller controls
	// triggers when an instant or sorcery cast causes it to, on the
	// card of a permanent that doubles them (#6610): Veyran, Voice of
	// Duality 1.
	InstantSorceryExtraTriggers int `json:"instant_sorcery_extra_triggers,omitempty"`
	// WizardExtraTriggers is how many additional times a triggered
	// ability of a Shaman or of another Wizard its controller controls
	// triggers, on the card of a permanent that doubles them (#10226):
	// Harmonic Prodigy 1.
	WizardExtraTriggers int `json:"wizard_extra_triggers,omitempty"`
	// DeathExtraTriggers is how many additional times a triggered
	// ability of a permanent its controller controls triggers when a
	// creature dying causes it to, on the card of a permanent that
	// doubles them (#6610): Teysa Karlov 1.
	DeathExtraTriggers int `json:"death_extra_triggers,omitempty"`
	// ControlPassesEachUpkeep: the permanent's control passes to the
	// player whose upkeep begins, every upkeep (#6924: Alexios).
	ControlPassesEachUpkeep bool `json:"control_passes_each_upkeep,omitempty"`
	// ExtraLoyaltyActivations is how many more times this turn each
	// planeswalker its controller controls may activate a loyalty
	// ability (#4191): The Chain Veil's activated row 1.
	ExtraLoyaltyActivations int `json:"extra_loyalty_activations,omitempty"`
	// Impulse is the cards it exiles from the top of its controller's
	// library that its controller may play this turn (#2480).
	Impulse int `json:"impulse,omitempty"`
	// SourceCounters is the +1/+1 counters an activated row of the
	// controller's own puts on its own source, to stay (#5083):
	// Hangarback Walker's {1}, {T} row 1. On a death_payoff row, the
	// counters one death puts on the row's source (#7141): Elenda, the
	// Dusk Rose's 1. On an opponent_creature_dies row, the same for one
	// such death (#7477): Yahenni, Undying Partisan's 1.
	SourceCounters int `json:"source_counters,omitempty"`
	// Adapt is the N of an activated row's "Adapt N" (CR 701.46a),
	// declared where the label goes on after the keyword (#8001):
	// Pteramander's 4.
	Adapt int `json:"adapt,omitempty"`
	// DoublesTeamCounters: an activated row of the controller's own
	// doubles the +1/+1 counters on each creature its controller
	// controls, once (#6595): Bristly Bill, Spine Sower.
	DoublesTeamCounters bool `json:"doubles_team_counters,omitempty"`
	// TeamCounters is the +1/+1 counters an activated row of the
	// controller's own puts on each creature its controller controls
	// (#6665): Leyline of Abundance 1.
	TeamCounters int `json:"team_counters,omitempty"`
	// TeamSubtype narrows TeamCounters to the creatures of this subtype
	// (#6899): a death_payoff row's "on each Vampire you control".
	TeamSubtype string `json:"team_subtype,omitempty"`
	// TeamCountersSourcePower: a "your_combat" row puts +1/+1 counters
	// equal to its source's power on each creature its controller
	// controls, its source among them (#7692): Ouroboroid. TeamCounters is
	// then absent.
	TeamCountersSourcePower bool `json:"team_counters_source_power,omitempty"`
	// LandsFromGraveyard: an activated row of the controller's own puts
	// every land card in its controller's graveyard onto the battlefield
	// (#6809): Aftermath Analyst.
	LandsFromGraveyard bool `json:"lands_from_graveyard,omitempty"`
	// ReturnsLandsToHand: the spell returns up to this many land cards
	// from its controller's graveyard to their hand (#6764): Life from the
	// Loam 3.
	ReturnsLandsToHand int `json:"returns_lands_to_hand,omitempty"`
	// ReturnsSource: an activated row of a card in its controller's
	// graveyard puts that card, or token copies of it, onto the
	// battlefield (#7009): "battlefield" (for good), "unearth" (with
	// haste until the next end step) or "encore" (a hasty token copy
	// per opponent until the next end step). "battlefield" also on a
	// triggered row that returns its card for no cost (#7637): Bloodghast.
	// On a self_dies trigger (#7141): "noncreature", the card its own
	// death puts back onto the battlefield as a noncreature permanent
	// (Enduring Curiosity).
	ReturnsSource string `json:"returns_source,omitempty"`
	// ReturnsDying: on a triggered row of a permanent, which of its
	// controller's creatures it returns to the battlefield as they die
	// (#8176): "nonflying", each nontoken creature without flying
	// (Luminous Broodmoth).
	ReturnsDying string `json:"returns_dying,omitempty"`
	// GraveyardTeamWith: while this card is in its controller's graveyard
	// and they control a land of this type (lower case), creatures they
	// control have a keyword (#7141): Brawn "forest". On the card.
	GraveyardTeamWith string `json:"graveyard_team_with,omitempty"`
	// GraveyardTeamKeyword is the keyword that clause gives (#8057):
	// Brawn "trample". On the card, beside GraveyardTeamWith.
	GraveyardTeamKeyword string `json:"graveyard_team_keyword,omitempty"`
	// DiscardsUnlessNonbasic is how many cards an activated row discards
	// unless the land returned for its cost had a nonbasic land type
	// (#8057): Wonderscape Sage 1.
	DiscardsUnlessNonbasic int `json:"discards_unless_nonbasic,omitempty"`
	// ExilesDiscard: a triggered row exiles each card its controller
	// discards from their graveyard (#7242): "may" (Currency Converter)
	// or "always" (Bag of Holding).
	ExilesDiscard string `json:"exiles_discard,omitempty"`
	// EachOpponentDiscards is how many cards each opponent discards, on
	// an activated row of the controller's own (#6665): Tinybones 1.
	EachOpponentDiscards int `json:"each_opponent_discards,omitempty"`
	// NextSpellForLife: an activated row of the controller's own lets
	// them pay life equal to the next spell's mana value this turn
	// rather than its mana cost (#6665): Marshland Bloodcaster.
	NextSpellForLife bool `json:"next_spell_for_life,omitempty"`
	// NextSpellReduces is the generic mana an activated row of the
	// controller's own takes off the next spell they cast this turn,
	// plus one for each permanent of subtype NextSpellReducesPer they
	// control; NextSpellReducesInstantSorcery limits it to an instant or
	// sorcery (#7896): Kaza, Roil Chaser is per "Wizard".
	NextSpellReduces               int    `json:"next_spell_reduces,omitempty"`
	NextSpellReducesPer            string `json:"next_spell_reduces_per,omitempty"`
	NextSpellReducesInstantSorcery bool   `json:"next_spell_reduces_instant_sorcery,omitempty"`
	// TeamBaseX: an activated row of the controller's own sets each
	// creature its controller controls to base power and toughness X/X
	// until end of turn, X the activation's X (#6693): Mirror Entity.
	TeamBaseX bool `json:"team_base_x,omitempty"`
	// TeamBaseXHand: that X is the cards in its controller's hand as
	// it resolves, not an announced X (#6665): Jolrael, Mwonvuli
	// Recluse.
	TeamBaseXHand bool `json:"team_base_x_hand,omitempty"`
	// TeamPump is what an activated row of the controller's own gives
	// each creature its controller controls until end of turn, with no
	// target (#4320): Purphoros, God of the Forge's {2}{R} row
	// {power: 1}. Pump is what a row gives its own source.
	TeamPump *PumpView `json:"team_pump,omitempty"`
	// TeamPumpPerCreature: TeamPump's power and toughness are per
	// creature the controller controls as it resolves (#6594): Craterhoof
	// Behemoth's +X/+X is team_pump {power: 1, toughness: 1} with this.
	TeamPumpPerCreature bool `json:"team_pump_per_creature,omitempty"`
	// TeamPumpMinPower: TeamPump reaches only the creatures with at
	// least this power as it resolves (#6608): Goreclaw, Terror of Qal
	// Sisma's attack trigger 4.
	TeamPumpMinPower int `json:"team_pump_min_power,omitempty"`
	// TeamPumpSubtype: TeamPump reaches only the creatures with this
	// creature subtype (#6723): Edgar Markov's attack trigger "Vampire".
	TeamPumpSubtype string `json:"team_pump_subtype,omitempty"`
	// TeamPumpExceptSubtype: TeamPump reaches only the creatures
	// WITHOUT this creature subtype (#7155, Return of the Wildspeaker's
	// non-Humans).
	TeamPumpExceptSubtype string `json:"team_pump_except_subtype,omitempty"`
	// TeamPumpOthers: TeamPump leaves out the row's own source (#8217,
	// Salvation Colossus's "other creatures you control").
	TeamPumpOthers bool `json:"team_pump_others,omitempty"`
	// LoseLifeEachOpponentX: on a spell, each opponent loses X life, X
	// the cast's announced X (#6594): Exsanguinate.
	LoseLifeEachOpponentX bool `json:"lose_life_each_opponent_x,omitempty"`
	// GainLifeX: on a spell, its controller gains X life, X the cast's
	// announced X (#7087): Sphinx's Revelation.
	GainLifeX bool `json:"gain_life_x,omitempty"`
	// HalvesX: its draws_is_x and gain_life_x amounts are half the
	// announced X, rounded down (#7138): Hydroid Krasis.
	HalvesX bool `json:"halves_x,omitempty"`
	// Ventures: how many times it ventures into the dungeon as it
	// resolves (#8338): Bar the Gate's 1, Dungeon Map's row's 1.
	Ventures int `json:"ventures,omitempty"`
	// DevotionDrain: as it enters, each opponent loses X life, X its
	// controller's devotion to these colour letters with it on the
	// battlefield (#6724): Gray Merchant of Asphodel "B".
	DevotionDrain string `json:"devotion_drain,omitempty"`
	// SubtypeDrain: as it enters, each opponent loses X life, X the
	// permanents of this subtype its controller controls, it among them,
	// and its controller gains the life lost (#8385): Malakir Bloodwitch
	// "Vampire".
	SubtypeDrain string `json:"subtype_drain,omitempty"`
	// EachPlayerLosesLifeShare: as it enters, each player, its controller
	// among them, loses 1/N of their life, rounded up, N this number
	// (#8333): Dire Fleet Ravager's 3.
	EachPlayerLosesLifeShare int `json:"each_player_loses_life_share,omitempty"`
	// DamageEachPlayer: as it is turned face up, the source deals this
	// much damage to each player, its controller among them (#10078):
	// Ashcloud Phoenix's 2. Sent inside turned_face_up only.
	DamageEachPlayer int `json:"damage_each_player,omitempty"`
	// DoublesTurnedFaceUpTriggers: each ability of its controller's
	// permanents that a turn face up triggers triggers an additional time
	// (#10078): Panoptic Projektor.
	DoublesTurnedFaceUpTriggers bool `json:"doubles_turned_face_up_triggers,omitempty"`
	// WinsGame: the card wins its controller the game when this
	// condition holds (CR 104.2b, #8277): Felidar Sovereign's 40 life.
	WinsGame *WinConditionView `json:"wins_game,omitempty"`
	// DamageBonus: while it is on the battlefield, the damage its
	// controller's sources deal an opponent or an opponent's permanent
	// is bigger (#6638): Torbran's +2 for a red source.
	DamageBonus *DamageBonusView `json:"damage_bonus,omitempty"`
	// OpponentsCreaturesShrink: while it is on the battlefield, every
	// creature its controller's opponents control has this much less
	// toughness (#7150): Elesh Norn, Grand Cenobite 2.
	OpponentsCreaturesShrink int `json:"opponents_creatures_shrink,omitempty"`
	// OpponentsCantBlock: on a spell, no creature its controller's
	// opponents control can block this turn (#6610): Taunt from the
	// Rampart.
	OpponentsCantBlock bool `json:"opponents_cant_block,omitempty"`
	// ForcesOpponentsAttack: on an activated row, the creatures its
	// controller's opponents control attack this turn if able (#7041):
	// Bident of Thassa.
	ForcesOpponentsAttack bool `json:"forces_opponents_attack,omitempty"`
	// GoadsOpponents: on a spell, every creature its controller's
	// opponents control is goaded as it resolves (#7154): Disrupt
	// Decorum. On a creature card, its enter trigger does the same
	// (#8291): Kardur, Doomscourge.
	GoadsOpponents bool `json:"goads_opponents,omitempty"`
	// ReturnsGoadedToOpponent: on a spell, it returns a creature card from
	// an opponent's graveyard under that opponent's control, goaded and
	// unable to attack its caster (#7939, Immortal Obligation).
	ReturnsGoadedToOpponent bool `json:"returns_goaded_to_opponent,omitempty"`
	// CounterRefundsMana: on a counterspell, its controller later adds
	// mana equal to the countered spell's mana value (#6657): Mana Drain.
	CounterRefundsMana bool `json:"counter_refunds_mana,omitempty"`
	// CounterUnlessPays: on a counterspell, the {N} the countered spell's
	// controller may pay to keep it (#6717): Spell Pierce 2. Also on a
	// modal spell's counter mode (#9119): Mystic Confluence's 3.
	CounterUnlessPays int `json:"counter_unless_pays,omitempty"`
	// ResolutionMana is the mana an activated row of the controller's
	// own adds on one numbered resolution of it this turn (#4980):
	// Soulbright Seeker's {Resolution: 3, Mana: "{R}{R}{R}{R}"}. Such a
	// row carries resolved_this_turn, the engine's count so far.
	ResolutionMana *ResolutionManaView `json:"resolution_mana,omitempty"`
	// The riders (#4978, ADR 0126's amendment of 2026-11-05): keyword
	// actions it does for its controller beside its main effect, as
	// printed amounts. Scry is the cards it scries (Preordain 2), Learn
	// the times it learns, Discover the N of its discover, Amass the N
	// of its amass, RingTempts the times the Ring tempts its controller.
	Scry     int `json:"scry,omitempty"`
	Learn    int `json:"learn,omitempty"`
	Discover int `json:"discover,omitempty"`
	// DiscoverCounted: the N of a self_dies row's discover is read off its
	// source (#8831): "source_toughness" (Dinosaur Egg). Discover is then
	// absent.
	DiscoverCounted string `json:"discover_counted,omitempty"`
	Amass           int    `json:"amass,omitempty"`
	RingTempts      int    `json:"ring_tempts,omitempty"`
	// Populate is the times it populates (CR 701.36a) and Proliferate
	// the times it proliferates (CR 701.34a), riders too (#7041,
	// Cayth, Famed Mechanist's two bullets).
	Populate    int `json:"populate,omitempty"`
	Proliferate int `json:"proliferate,omitempty"`
	// Surveil is the cards an untargeted instant surveils (CR 701.25a):
	// Mission Briefing 2 (#7150), or an activated row that always does:
	// Tocasia's Dig Site 1 (#6699). Not an amount: Priced ignores it.
	Surveil int `json:"surveil,omitempty"`
	// Targets is what happens to each target the statement names, one
	// entry per target clause, keyed by the clause's slot: the slot a
	// move's `targets[].slot` names, within the statement this purpose
	// rides on (ADR 0126's amendment of 2026-10-08). The amounts above
	// are the controller's; an entry's are its target's. Absent when
	// empty. A pointer so PurposeView stays comparable.
	Targets *[]TargetPurposeView `json:"targets,omitempty"`
	// Answers is what the row can do in response (ADR 0142): the wire
	// names of game.Answers, in the vocabulary's order ("protect", "survive",
	// "pump", "prevent", "remove", "sac_outlet", "restrict", "graveyard",
	// "combat_grant", "animate", "makes_blocker", "value"). Absent when
	// the row declares none; ["value"] is a declared "answers nothing".
	// On an activated row, a triggered row (only "remove"), and since
	// #2877 a card, a spell's mode and an alternative cost, which a
	// cast's value_only reads. It is not an amount: a purpose that
	// declares only answers is not Priced. A pointer so PurposeView
	// stays comparable.
	Answers *[]string `json:"answers,omitempty"`
	// Saves is which of its controller's other permanents a `survive` or
	// `protect` row covers (#2939 gap 3): Selfless Spirit's "creatures you
	// control gain indestructible" is {matches: "creatures"}. Absent for a
	// row that covers only its own source. Not an amount, like Answers. A
	// pointer so PurposeView stays comparable.
	Saves *SavesView `json:"saves,omitempty"`
	// Aura is "benefit" or "harm" on an Aura card (#3309): what it does
	// to the permanent it enchants. Absent when the card declares none.
	// Not an amount, like Answers.
	Aura string `json:"aura,omitempty"`
	// AuraRestricts is what a harm Aura that only restricts stops its host
	// doing, in the vocabulary of CardView.Restrictions ("cant_attack",
	// "cant_block", "cant_activate", "cant_activate_mana"): Pacifism's two,
	// Arrest's four (game.Purpose.AuraRestricts, #9336). Absent for any
	// other card. A pointer so PurposeView stays comparable.
	AuraRestricts *[]string `json:"aura_restricts,omitempty"`
	// EnchantedPlayerDraws: on each turn of the player this Aura enchants,
	// that player and the Aura's controller each draw this many cards
	// (#9072): Tenuous Truce 1. Beside aura "benefit" only that player
	// draws (#9157): Shadow of the Second Sun 1. Priced ignores it.
	EnchantedPlayerDraws int `json:"enchanted_player_draws,omitempty"`
	// EnchantedPlayerUpkeeps: the player this Aura enchants gets this many
	// more upkeep steps on each of their turns (#9157): Paradox Haze 1.
	// Priced ignores it.
	EnchantedPlayerUpkeeps int `json:"enchanted_player_upkeeps,omitempty"`
	// FlashCleanupSacrifice is true on a card that may be cast as though
	// it had flash and is sacrificed at the next cleanup step when it was
	// (Necromancy, Lightning Reflexes, #3712). Not an amount, like Aura.
	FlashCleanupSacrifice bool `json:"flash_cleanup_sacrifice,omitempty"`
	// Kicked is what the card does only when its kicker is paid, on top
	// of the fields above (ADR 0126's amendment of 2026-10-15, #3762).
	// A reader prices it on a cast that pays the kicker (the move's
	// optional_costs is non-empty), and on no other. Not an amount of
	// this purpose, so Priced does not count it.
	Kicked *PurposeView `json:"kicked,omitempty"`
	// KickedEach (#7823): Kicked is what each kick of a multikicker does,
	// so a reader adds it once per paid kick (Wolfbriar Elemental's Wolf).
	KickedEach bool `json:"kicked_each,omitempty"`
	// TurnedFaceUp is what turning the permanent face up does (CR
	// 708.8): the morph trigger's effect. On a face-down permanent its
	// controller may look at, it is the only field sent (a face-down
	// object has no text of its own, CR 708.2a). Read by the price of
	// the turn_face_up special action. Not an amount of this purpose, so
	// Priced does not count it.
	TurnedFaceUp *PurposeView `json:"turned_face_up,omitempty"`
}

// Priced reports whether the purpose declares anything the bot prices:
// an amount, a sweep, a payoff, a pump or a target entry. Answers alone
// is not one (ADR 0142 §7). A reader that drops its proxy price for a
// declared purpose asks this, not "is purpose non-nil", so a row that
// declares only what it answers keeps the price it had. Nil-safe.
func (p *PurposeView) Priced() bool {
	if p == nil {
		return false
	}
	q := *p
	q.Answers = nil
	q.Saves = nil
	q.Aura = ""
	q.AuraRestricts = nil
	q.FlashCleanupSacrifice = false
	// What it does only when kicked or turned face up is read by the
	// cast that pays the kicker and the special action that turns it up
	// (#3762). On the unkicked cast it is nothing it does.
	q.Kicked, q.KickedEach, q.TurnedFaceUp = nil, false, nil
	// How often a row fires is not what it does, and a card's counter
	// statics are read by the permanent's cast price alone (#6595).
	q.Fires, q.DoublesPlusOneCounters, q.CreatureEntryCounters = "", false, 0
	q.AttackersAtLeast, q.OncePerTurn, q.CastSpells, q.FiresSubtype = 0, false, "", ""
	q.AttackerMinPower = 0
	q.FiresIf = ""
	// And an attack trigger's counted damage, by the attack it adds to
	// (#7638, attack_counted_damage.go).
	q.DamageEachOpponentPerType, q.DamageDefenderPerType = "", ""
	// Nor the counted damage to any target an attack trigger deals, which
	// the crack-back reads (#10156, crack_own_turn.go).
	q.DamageAnyTargetPerType = ""
	// Nor is a manifest, which castFiring reads (#7331, cast_engines.go).
	q.Manifests = 0
	// What only a Class level's price reads (#7080, class_level_board.go).
	q.OwnReturnDraws = 0
	q.DamageEachOpponentCastMV, q.TargetCounters, q.GraveyardReturn, q.CopiesToken, q.TreasureExtraMana = false, 0, nil, false, 0
	// Nor is the damage it deals the creature that fired it, which a
	// creature token's price reads (#7183, doomed_tokens.go).
	q.EnteringDamage = 0
	// Nor an entry's damage and an attack's token copy, which the attack
	// that puts them together reads (#7381, attack_copy_kill.go).
	q.EntryPowerDamage, q.CopiesCreature = nil, nil
	// Nor the toughness it takes from the opponents' creatures, which a
	// creature about to enter under it reads (#7150, idle_mana.go).
	q.OpponentsCreaturesShrink = 0
	// Nor the power check after a counter (#7380, power_unlock.go).
	q.UnlocksAtPower = 0
	// Nor who a draw punisher fires on, nor the damage a team reflects,
	// which the swing reads (#6610, reflected_damage.go).
	q.DrawerAnyPlayer, q.ReflectsDamageOf = false, ""
	// Nor the life an opponent's entering creature costs it, which that
	// opponent's own cast reads (#9415, entry_punisher.go).
	q.EntererLosesLife, q.EntererAnyPlayer = 0, false
	// Nor the life an opponent's cast costs it, which that opponent's own
	// cast reads (#10362, cast_punisher.go).
	q.CasterLosesLife, q.CasterHitAtPower = 0, false
	// Nor the life an opponent's activation costs it, which that
	// opponent's own activation reads (#10397, activation_punisher.go).
	q.ActivatorLosesLife, q.ActivatorSourceTypes, q.ActivatorAnyPlayer = 0, "", false
	// Nor who an upkeep edict takes from, nor what a permanent needs to
	// stay, which a creature's cast reads (#7617).
	q.PlayerSacrifices, q.SacrificedWithout = "", ""
	// Nor what a cast trigger takes for X, which its own price reads
	// (#8951, cast_edict_x.go).
	q.EachPlayerSacrificesX, q.CountersPerSacrificed = "", 0
	// Nor the cards a pact Aura gives the player it enchants, which the
	// pick of that player reads (#9072, pact_player.go).
	q.EnchantedPlayerDraws = 0
	q.EnchantedPlayerUpkeeps = 0
	// Nor when the row does something (#7573, idle_combat_rows.go).
	q.NeedsAttackers = false
	// Nor whose attacker it takes out of combat, which the pick reads
	// (#8302, combat_removal_pick.go).
	q.RemovesAttacker = false
	// A team counter doubling is read by its own price, which a Config
	// may leave off (team_counters.go).
	q.DoublesTeamCounters = false
	// Nor what an optional trigger's yes costs (#7574, draw_tax.go).
	q.YesSpellTax = 0
	// So are counters on the team (team_counters.go, #6665).
	q.TeamCounters, q.TeamSubtype, q.TeamCountersSourcePower = 0, "", false
	// And the lands a graveyard holds (graveyard_lands.go, #6809).
	q.LandsFromGraveyard = false
	// Nor the crown an enters row takes, which the cast reads
	// (crown_cast.go, #8104).
	q.BecomesMonarch = false
	// Nor a fateful hour's can't-lose, which the cast reads
	// (fateful_hour.go, #8286).
	q.CantLoseAtLife = 0
	// Nor the initiative it takes (crown_cast.go).
	q.TakesInitiative = false
	// Nor the lands a spell takes back to hand, which a dredge offer's
	// price reads (dredge.go, #6764).
	q.ReturnsLandsToHand = 0
	// And a graveyard row that returns its card (graveyard_return.go,
	// #7009).
	q.ReturnsSource = ""
	// And a permanent that returns its controller's dying creatures,
	// which the blocks read (block_returns.go, #8176).
	q.ReturnsDying = ""
	// And what a death does by its source's power, and a clause that works
	// from the graveyard, which the drains and the blocks read (#7141).
	q.DamageEachOpponentPower, q.GraveyardTeamWith = false, ""
	// And the keyword it gives, and a discard that hangs on the land
	// returned, which an incarnation's discard reads (#8057,
	// incarnation_discard.go).
	q.GraveyardTeamKeyword, q.DiscardsUnlessNonbasic = "", 0
	// And that a card returns itself, which its discard reads
	// (discard_return.go, #7242).
	q.SelfReturn = nil
	// And a row that exiles its controller's discards (discard_gains.go,
	// #7242).
	q.ExilesDiscard = ""
	// And the opponents' discards (opponent_discard.go, #6665).
	q.EachOpponentDiscards = 0
	// And the life a next spell may be paid in (next_spell_life.go,
	// #6665).
	q.NextSpellForLife = false
	// And what the next spell costs less (next_spell_cheaper.go, #7896).
	q.NextSpellReduces, q.NextSpellReducesPer, q.NextSpellReducesInstantSorcery = 0, "", false
	// So is a team's X/X (team_base_x.go).
	q.TeamBaseX, q.TeamBaseXHand = false, false
	// What an emptied graveyard sets off is read off the stack alone
	// (#6767, stack_graveyard_kill.go).
	q.GraveyardLeavePayoff, q.ExilesTargetGraveyard = nil, false
	// Whose creatures a death payoff sees widens DeathPayoff.
	q.DeathPayoffAnyCreature, q.DeathPayoffOthersOnly, q.DeathPayoffCreatureCards = false, false, false
	q.DeathPayoffTokensOnly = false
	// A creature token's size qualifies CreatureTokens (#6851).
	q.CreatureTokenPower, q.CreatureTokenToughness, q.CreatureTokenKeywords = 0, 0, ""
	// So does an X/X token's size, and that a cycling row's payoff is its
	// cycle trigger's (#8705, cycled_payoff.go).
	q.CreatureTokenSizeX, q.CycledPayoff = false, false
	// Tokens its source counts are read by their own price (#6917,
	// victim_dies.go).
	q.TokensCounted = ""
	// What a ritual counts says when it adds nothing (#7242).
	q.ManaCounted, q.ManaCountSubtype = "", ""
	// A row's untap and a spell's life loss are read by their own price
	// (#6713, life_buys.go).
	q.UntapsLands, q.LosesLifeTargetManaValue = false, false
	// Nor what a row untaps (#7627, untap_up_to.go).
	q.UntapsTargets, q.UntapGrowsArtifactCreature = false, false
	// Lands a spell untaps are mana for the turn plan alone (#6767,
	// plan_land_refunds.go).
	q.RefundsLands = 0
	// When a fetch's tapped land untaps after all is read by the fetch's
	// timing alone (#8482, fetch_untap_at_lands.go).
	q.LandsUntappedAtLands = 0
	// Nor does what a spell returns after its surveil (#7331,
	// binned_returns.go): the cast keeps its proxy.
	q.SurveilsThenReturnsCreature = false
	// Nor the top creature card it returns for the turn (#8541,
	// top_creature_return.go): its own reader prices it.
	q.ReturnsTopCreatureForTurn = false
	// Nor what it surveils (#7150, surveil_growth.go).
	q.Surveil = 0
	// A row's self-mill is cards the library loses, not a payoff (#7175).
	q.SelfMills, q.SelfMillsCounted = 0, ""
	// A discover a death gives is read by the kill's price (#8831,
	// victim_cards.go).
	q.DiscoverCounted = ""
	// Nor is an opponent's, or when a row does nothing (#7613).
	q.EmptyWhen, q.TargetMills, q.MillPlan = "", 0, false
	// Nor is a mill of each opponent: its kill is added to the move's own
	// price (#7655, decking_mill.go).
	q.EachOpponentMills, q.EachOpponentMillsCounted = 0, ""
	// A strip of the opponents' protection only opens the way (#7112).
	q.StripsProtection = false
	// Nor does a shield on a creature price its body (#7116).
	q.ShieldsController, q.GrowsFromPreventedDamage = false, false
	// And the damage a spell deals its own controller (#7056).
	q.DamagesController = 0
	// And an enters trigger's removal (#7040, enter_removal.go).
	q.EntersRemovesCreature = 0
	// And an enters trigger's artifact or enchantment removal (#7716).
	q.EntersDestroys = ""
	// Or its steal, or a token doubling (#7654, enter_steal.go,
	// token_doubling.go).
	q.EntersSteals, q.EntersStealsUpToX, q.DoublesTokens = "", false, false
	// Nor does a damage doubler's chosen player (#8217, damage_doubler.go).
	q.DoublesDamageToChosen = false
	// Nor what targeting a permanent costs, or which casts are countered,
	// which the bot's own moves read (#9045, target_punish.go; #9047,
	// chalice_counters.go).
	q.TargetPunish, q.CountersManaValue = nil, ""
	// And one that exiles a permanent of each opponent (#7986,
	// enter_exile_each.go).
	q.EntersExilesEachOpponent = false
	// And one that damages an opposing creature (#8051, enter_damage.go).
	q.EntersDamagesCreature = 0
	// And an enters trigger's return to hand (#6655, idle_return.go).
	q.EntersReturnsToHand = ""
	// And one that draws or makes Treasures by the board (#6655,
	// idle_enters.go, counted_treasures.go).
	q.EntersDrawsWith, q.EntersTreasuresPer = "", ""
	// Nor does that a spell searches its controller's library (#6696,
	// flash_before_search.go).
	q.SearchesLibrary = false
	// Nor that its search grows with X (#8076, x_tutor_wait.go).
	q.SearchesForX = false
	// Nor that a big enough X does more (#9783, x_bound_cast.go).
	q.MoreAtX = 0
	// And an enters trigger's reanimation (#7900, enter_reanimate.go).
	q.EntersReanimates, q.EntersReanimatesLosesLife = "", false
	q.EntersReanimatesAnyGraveyard = false
	// So is a symmetric upkeep damage engine (#6793, symmetric_damage.go).
	q.UpkeepDamageEachPlayerGrows = 0
	// Nor an upkeep's sacrifice of itself, which removal at it reads
	// (#7963, self_sacrifice_doom.go).
	q.UpkeepSacrificesSelfWithoutCreature = false
	// And a power that counts creatures (#6723, attack_tokens.go).
	q.PowerCountsCreatures = false
	// And damage that sacrifices permanents instead (#7727,
	// damage_sacrifices.go).
	q.DamageSacrificesPermanents = false
	// Nor does what a size counts, or that a spell targets a spell (#6699).
	q.SizeCounts, q.TargetsSpell = "", false
	// Nor storm, which orders the turn plan's casts (#8330, plan_storm.go).
	q.Storm = 0
	// Nor does what a spell needs to do anything (#7442).
	q.NeedsLandTypes = ""
	// Nor what the bot's lands become (#9174, land_copies.go).
	q.LandsBecomeCopies = false
	// Nor does a whole-hand discard, which only orders casts (#7634).
	q.DiscardsHand = false
	// Nor does every hand leaving, which only lets held casts go (#10247,
	// wheel_on_stack.go).
	q.EachPlayerLosesHand = false
	// Nor does the condition on a rummage's draws (#8026).
	q.DrawsIfDiscards = false
	// How a removal removes and when a survive holds qualify Answers
	// (#6789).
	q.RemovesByExile, q.SurviveNeedsGift, q.RemovesByBounce = false, false, false
	// And when an exile ends (#9449, undone_exiles.go).
	q.ExilesUntilLeaves = false
	q.SurviveBlinksSelf, q.SurvivePhasesOut = false, false
	// Nor a `prevent` answer's scope (#10231).
	q.PreventsOnlyDamageToYou, q.PreventsCombatDamageOnly = false, false
	// Nor does a loyalty ability's destroy, read by the walker's cast
	// (#6715, landing_ability.go).
	q.DestroysTarget = false
	// Nor a stun, read by the row's own price (#7620, stun_rows.go).
	q.StunsTarget = 0
	// A forced attack is priced by its own reader (#7041,
	// forced_attack.go), which keeps the row's flat price otherwise.
	q.ForcesOpponentsAttack = false
	// And a mass goad, by the attacks it turns away (#7154,
	// mass_goad.go): the card's cast keeps its proxy otherwise.
	q.GoadsOpponents = false
	// And a goaded return to an opponent, by who is left to attack
	// (#7939, goaded_return.go).
	q.ReturnsGoadedToOpponent = false
	// And who owns what a steal takes (#7022, owner_leaves.go).
	q.Steals = false
	// And that an Aura's row exiles its host, or that its lands come from
	// the hand (#7081, precon_rows.go).
	q.ExilesHost, q.LandsFromHand = false, false
	// And what an activated row lets be cast, played or put onto the
	// battlefield free (#7041, #6665, unused_rows.go).
	q.FreeCastTop, q.FreeCastMaxManaValue, q.FreePlayExiled, q.PutsCreatureFromHandOrTop = "", 0, "", false
	q.FreeCastTopCount = 0
	// Nor a free cast from hand, a cost a commander waives, or what each
	// draw step adds (#7974): each is read by its own rule.
	q.FreeCastFromHandMaxMV, q.FreeWithCommander, q.DrawStepDraws = 0, false, 0
	// What a reveal off the top drains is read by the put-back's price
	// alone (#7953, reveal_drain_top.go).
	q.RevealsTopDrains = false
	// And a ping for each attacker, by the swing it adds to (#6724,
	// attack_pings.go): the card's cast is priced as before.
	q.DamageDefender = 0
	// A counter anthem, by the swing it adds to (#6724,
	// counter_anthem.go): the card's cast is priced as before.
	q.CounterAnthem = nil
	// A standing grant, by the kill it makes (#6724, standing_grants.go):
	// the card's cast is priced as before.
	q.StandingGrant = nil
	// An own-turn animation, by the crack-back it adds to (#10156,
	// crack_own_turn.go): the card's cast is priced as before.
	q.OwnTurnAnimates = nil
	// A Background's grant, by the commander creature it reaches (#8402,
	// commander_grant.go): the card's cast keeps the price it had, and
	// the grant is added.
	q.CommanderGrant = nil
	// And a hit's halving, by the block it prices (#6791,
	// block_halving.go): the card's cast is priced as before.
	q.HalvesLife = false
	// Nor what declining a cumulative upkeep does (#9312): it orders the
	// upkeep batch, and prices nothing.
	q.DeclineEmptiesLibrary = false
	// And a share of each player's life, by its own price (#8333,
	// life_share_loss.go): the card's cast is priced as before.
	q.EachPlayerLosesLifeShare = 0
	// And a turned-face-up trigger's damage to each player, a rider the
	// flip's price adds (#10078, face_up_self_damage.go), and the static
	// that doubles such triggers, which that rider reads.
	q.DamageEachPlayer, q.DoublesTurnedFaceUpTriggers = 0, false
	// And an alternate win, by its own reader (#8277, alt_win.go): it
	// is a threat to answer, not something the card's cast does.
	q.WinsGame = nil
	// And a loss at the end of the extra turn it gives, by its own
	// reader (#9676, extra_turn_loss.go): the cast keeps the price it had
	// with the switch off.
	q.LosesAtExtraTurnEnd = false
	// And a hit's counters on the attackers, by the swing they add to
	// (#6724, first_strike_counters.go).
	q.AttackerCounters = 0
	// And a venture, by its own price (#8338, venture_value.go): the
	// cast or the row keeps the price it had, and the room is added.
	q.Ventures = 0
	// And a drain counted by a subtype, by its own price (#8385,
	// subtype_drain.go): the cast keeps the price it had, and the drain
	// is added.
	q.SubtypeDrain = ""
	// And a hit's counted drain, by the casts that wait for it (#7631,
	// graveyard_drain_first.go).
	q.LoseLifeEachOpponentCounted = ""
	// And what untaps a land that enters tapped, by the mana the turn plan
	// counts (#7631, tapped_entries.go).
	q.UntapsTappedEntries = ""
	// Nor what a permanent lets its controller play from the top of their
	// library, by its own price (#8393, top_of_library_play.go).
	q.TopOfLibraryPlay = nil
	// Nor the graveyard count a static reads, by the surveil, mill or
	// discard that closes it (#9163, graveyard_count.go).
	q.GraveyardCount = nil
	// Nor a target that is only copied to a token: the cast keeps its
	// proxy unless the legend rule takes the copy (#7575,
	// copy_held_legend.go).
	// Nor one that is only tapped: the row keeps its own price, and the
	// bot adds what the tap stops (#7627, tap_entries.go).
	if onlyTokenCopies(q.Targets) || onlyTaps(q.Targets) {
		q.Targets = nil
	}
	return q != PurposeView{}
}

// viewedTargets is the target entries the view carries: all but one that
// says only Counters (#7787), which the enumerator alone reads.
func viewedTargets(p *game.TargetPurposes) []game.TargetPurpose {
	var out []game.TargetPurpose
	for _, t := range p.List() {
		counters := t.Counters
		t.Counters = false
		if counters && t.IsZero() {
			continue
		}
		out = append(out, t)
	}
	return out
}

// onlyTokenCopies reports whether every target entry says MakesTokenCopy
// and nothing else.
func onlyTokenCopies(targets *[]TargetPurposeView) bool {
	if targets == nil {
		return false
	}
	for _, t := range *targets {
		if t != (TargetPurposeView{Slot: t.Slot, MakesTokenCopy: true}) {
			return false
		}
	}
	return true
}

// onlyTaps reports whether every target entry says Taps and nothing else.
func onlyTaps(targets *[]TargetPurposeView) bool {
	if targets == nil || len(*targets) == 0 {
		return false
	}
	for _, t := range *targets {
		if t.Taps == "" || t != (TargetPurposeView{Slot: t.Slot, Taps: t.Taps}) {
			return false
		}
	}
	return true
}

// Declares reports whether the purpose declares answer a, a wire name
// from Answers ("protect", "pump", …). Nil-safe.
func (p *PurposeView) Declares(a string) bool {
	if p == nil || p.Answers == nil {
		return false
	}
	for _, x := range *p.Answers {
		if x == a {
			return true
		}
	}
	return false
}

// AnswersNothing reports whether the purpose is declared "value" (ADR
// 0142 decision 1): the row answers nothing on the stack or in combat.
// False for a row that declares no answers at all. Nil-safe.
func (p *PurposeView) AnswersNothing() bool {
	return p != nil && p.Answers != nil && len(*p.Answers) == 1 && (*p.Answers)[0] == "value"
}

// GraveyardReturnView mirrors game.GraveyardReturn: up to Cards cards of
// Kind ("creature", "artifact", "instant_or_sorcery" or
// "noncreature_nonland_permanent", or "card" for any card inside
// TurnedFaceUp, #7975), to the battlefield or the hand.
type GraveyardReturnView struct {
	Kind   string `json:"kind"`
	Cards  int    `json:"cards"`
	ToHand bool   `json:"to_hand,omitempty"`
	// MaxPower: the most power a returned creature card may have, when
	// above zero (#7737: Reveillark's 2).
	MaxPower int `json:"max_power,omitempty"`
}

// ReturnTermsView is game.ReturnTerms (#8543): the conditions and charges
// of a declared reanimation.
type ReturnTermsView struct {
	// Cards: exactly this many cards, when more than one.
	Cards int `json:"cards,omitempty"`
	// SacrificesCreature: only if its controller sacrifices a creature as
	// it resolves; with none to sacrifice it does nothing.
	SacrificesCreature bool `json:"sacrifices_creature,omitempty"`
	// Tapped: the returned cards enter tapped.
	Tapped bool `json:"tapped,omitempty"`
	// SacrificedAtEndStep: the returned creature is sacrificed at the
	// beginning of the next end step, and gains no haste.
	SacrificedAtEndStep bool `json:"sacrificed_at_end_step,omitempty"`
	// OffMainBlight: outside its controller's own main phase it then
	// blights this much.
	OffMainBlight int `json:"off_main_blight,omitempty"`
	// MaxManaValue: the greatest mana value a returned card may have.
	MaxManaValue int `json:"max_mana_value,omitempty"`
	// KickedGainsLife: a kicked cast gains the life that
	// loses_life_target_mana_value takes on an unkicked one.
	KickedGainsLife bool `json:"kicked_gains_life,omitempty"`
	// SpentColor: the return happens only if mana of this colour ("B")
	// was spent to cast the spell.
	SpentColor string `json:"spent_color,omitempty"`
}

// TargetPurposeView is game.TargetPurpose on the wire: what the spell
// or ability does to the target picked for clause `slot`. Every amount
// is omitted when zero; `slot` is always sent.
type TargetPurposeView struct {
	Slot  int `json:"slot"`
	Draws int `json:"draws,omitempty"`
	// DrawsIsX: the target player draws the spell's or ability's X
	// (#7959, Blue Sun's Zenith); Draws is then absent.
	DrawsIsX bool `json:"draws_is_x,omitempty"`
	Discards int  `json:"discards,omitempty"`
	// ExtraTurns: the target player takes this many extra turns (Time
	// Warp 1, Time Stretch 2; ADR 0188 Decision 10).
	ExtraTurns int `json:"extra_turns,omitempty"`
	Tokens     int `json:"tokens,omitempty"`
	LifeGain   int `json:"life_gain,omitempty"`
	// LifeGainPerX: the target player gains this much life for each point
	// of the spell's or ability's X (#9157, Stream of Life 1); LifeGain is
	// then absent.
	LifeGainPerX int `json:"life_gain_per_x,omitempty"`
	// LifeGainPerCreature: the target player gains this much life for each
	// creature on the battlefield (#9157, Congregate 2); LifeGain is then
	// absent.
	LifeGainPerCreature int `json:"life_gain_per_creature,omitempty"`
	// UntapsBasics: the target player untaps all basic lands they control
	// (#9157, Early Harvest).
	UntapsBasics bool `json:"untaps_basics,omitempty"`
	LifeLoss     int  `json:"life_loss,omitempty"`
	// LifeLossPerControlled: the player loses 1 life for each permanent of
	// this lowercase subtype the row's controller controls (#7584,
	// Ishkanah, Grafwidow's "spider"); LifeLoss is then absent.
	LifeLossPerControlled string `json:"life_loss_per_controlled,omitempty"`
	Damage                int    `json:"damage,omitempty"`
	// DamageIsX: the damage is the spell's or ability's X (#1944);
	// Damage is then absent.
	DamageIsX bool `json:"damage_is_x,omitempty"`
	// DamageDividedEvenly: beside DamageIsX, the X is divided evenly,
	// rounded down, among every target the move names (#7960, Fireball).
	DamageDividedEvenly bool `json:"damage_divided_evenly,omitempty"`
	// DamagePerTapped: the damage is this many times the number of
	// permanents the cast's "tap any number" cost taps (#3961); Damage is
	// then absent.
	DamagePerTapped int `json:"damage_per_tapped,omitempty"`
	// DamageIsCastMV: the damage is the mana value of the spell whose
	// cast triggered the ability (#7213, Kaervek the Merciless); Damage
	// is then absent.
	DamageIsCastMV bool `json:"damage_is_cast_mv,omitempty"`
	// DamageKicked: the damage instead of Damage on a cast that pays the
	// card's kicker (#7780, Burst Lightning's 4). Absent when the kicker
	// adds no damage.
	DamageKicked int `json:"damage_kicked,omitempty"`
	// DamageIsEnteredPower: the damage is the power of the creature whose
	// entering triggered the ability (#6719, Pyrogoyf); Damage is then
	// absent.
	DamageIsEnteredPower bool `json:"damage_is_entered_power,omitempty"`
	// DamageIsEventAmount: the damage is the amount of the event that
	// triggered the ability (#9418, Boros Reckoner's "that much damage");
	// Damage is then absent, and the prompt for the target carries it as
	// PendingChoiceView.TriggerDamage.
	DamageIsEventAmount bool `json:"damage_is_event_amount,omitempty"`
	// Returns is what the target's controller is given when the target
	// is removed (#2679). Absent when nothing comes back.
	Returns *TargetReturnView `json:"returns,omitempty"`
	// Reanimates: the spell puts the picked graveyard card onto the
	// battlefield under its caster's control (#3161).
	Reanimates bool `json:"reanimates,omitempty"`
	// LesserPower: the picked creature card's power must be less than the
	// row's source's (#7331, Mirko). Only beside Reanimates.
	LesserPower bool `json:"lesser_power,omitempty"`
	// ReanimatesForTurn: beside reanimates, the returned card gains haste
	// and is exiled at the beginning of the next end step (#7901, Whip of
	// Erebos).
	ReanimatesForTurn bool `json:"reanimates_for_turn,omitempty"`
	// ReturnTerms: beside reanimates, what the return asks for or takes
	// back (#8543). Absent for an unconditional return.
	ReturnTerms *ReturnTermsView `json:"return_terms,omitempty"`
	// Exiles: the effect exiles the picked graveyard card (#4559).
	Exiles bool `json:"exiles,omitempty"`
	// PhasesOut: the clause phases the picked permanent out until its
	// controller's next untap step (CR 702.26, #6788).
	PhasesOut bool `json:"phases_out,omitempty"`
	// Flickers: the clause exiles the picked permanent and returns it to
	// the battlefield, so only a token is removed (CR 400.7, CR 111.7,
	// #7086).
	Flickers bool `json:"flickers,omitempty"`
	// MakesTokenCopy: the clause creates a token for the row's controller
	// that is a plain copy of the picked permanent, legendary when it is
	// (CR 707.2, CR 704.5j, #7575).
	MakesTokenCopy bool `json:"makes_token_copy,omitempty"`
	// Taps: all the clause does to the picked permanent is "tap" it, or
	// tap or untap it ("tap_or_untap") (#7627).
	Taps string `json:"taps,omitempty"`
	// Sacrifices: the picked player sacrifices one permanent of their
	// choice of this kind, "creature or planeswalker" (#7629).
	Sacrifices string `json:"sacrifices,omitempty"`
	// FlickersLater: the clause exiles the picked permanent and returns
	// it at a later step, such as its owner's next end step, so it is
	// gone until then and a token is gone for good (CR 111.7, #7877).
	FlickersLater bool `json:"flickers_later,omitempty"`
	// Copies: the clause copies the picked spell or ability on the stack
	// for the row's controller (CR 707.10, #6758).
	Copies bool `json:"copies,omitempty"`
	// Animates: the clause makes the picked permanent a creature until
	// end of turn, of Pump's power and toughness with Pump's keywords
	// (#6665, Llanowar Loamspeaker).
	Animates bool `json:"animates,omitempty"`
	// Redirects: the clause changes the targets of the picked spell or
	// ability on the stack (CR 115.7, #6764).
	Redirects bool `json:"redirects,omitempty"`
	// Threatens: the row's controller gains control of the picked
	// permanent until end of turn, untaps it and gives it haste (#7025).
	Threatens bool `json:"threatens,omitempty"`
	// Goads: the clause only goads or suspects the picked creature, or
	// both (CR 701.15, 701.60; #9789). It takes nothing away.
	Goads bool `json:"goads,omitempty"`
	// ToHand: the clause puts the picked graveyard card, or a duplicate
	// of it, into the row's controller's hand (#7071).
	ToHand bool `json:"to_hand,omitempty"`
	// ReturnsWithinExperience: the picked graveyard card goes to the
	// battlefield if its mana value is at most the controller's
	// experience counters, else to their hand (#6699, Meren).
	ReturnsWithinExperience bool `json:"returns_within_experience,omitempty"`
	// CastsFree: the row's controller may cast the picked graveyard card
	// free as the ability resolves (#6699, Diluvian Primordial).
	CastsFree bool `json:"casts_free,omitempty"`
	// CastsThisTurn: the row's controller may cast the picked graveyard
	// card this turn, paying for it (#6699, Dire Fleet Daredevil).
	CastsThisTurn bool `json:"casts_this_turn,omitempty"`
	// ExileGrows: the card type ("permanent" or "creature") an exiled
	// pick must have for the effect to put a +1/+1 counter on its
	// source (#4559). Absent when the exile grows nothing.
	ExileGrows string `json:"exile_grows,omitempty"`
	// ExileCounterAt: the mana value an exiled pick must reach for the
	// effect to put a +1/+1 counter on the token it makes (#6763,
	// Summoner's Sending 4). Absent when the pick's mana value changes
	// nothing.
	ExileCounterAt int `json:"exile_counter_at,omitempty"`
	// ExileLends: the exiled pick's activated abilities are lent to
	// permanents of the controller's (#7588, Hazel's Brewmaster). Absent
	// when the exile lends nothing. A pointer so TargetPurposeView stays
	// comparable.
	ExileLends *ExileLendsView `json:"exile_lends,omitempty"`
	// UntilEndOfTurn is "benefit" or "harm": which way a change that ends
	// with the turn cuts for the picked permanent's controller (#4302).
	// Absent when the entry declares none.
	UntilEndOfTurn string `json:"until_end_of_turn,omitempty"`
	// Pump is that change in printed amounts: the power and toughness it
	// adds (negative for a harm) and the keywords a benefit grants.
	// Absent for an amount counted at resolution or a change that is not
	// a pump. Beside a Lasting benefit and no UntilEndOfTurn it is the
	// counters the change puts on the pick (#8250). A pointer so
	// TargetPurposeView stays comparable.
	Pump *PumpView `json:"pump,omitempty"`
	// PumpPowerIsX / PumpToughnessIsX: beside a "benefit", the power or
	// the toughness the change adds is the announced X (#4976): Tyvar's
	// Stand's +X/+X sends both, Hatred's +X/+0 the power alone. `pump`
	// then carries no amount on that side.
	PumpPowerIsX     bool `json:"pump_power_is_x,omitempty"`
	PumpToughnessIsX bool `json:"pump_toughness_is_x,omitempty"`
	// PumpToughnessIsMinusX: beside a "benefit", the toughness the change
	// adds is minus the announced X (#10157): Chatterfang, Squirrel
	// General's +X/-X sends it beside pump_power_is_x. `pump` then
	// carries no toughness. Picked at an opposing creature, an X of its
	// toughness or more kills it.
	PumpToughnessIsMinusX bool `json:"pump_toughness_is_minus_x,omitempty"`
	// Lasting is "benefit" or "harm": which way a change that does not
	// end with the turn (a counter, a type) cuts for the picked
	// permanent's controller (#6757). Absent when the entry declares none.
	Lasting string `json:"lasting,omitempty"`
	// CountersPerControlled: beside a Lasting benefit, the pick gets one
	// +1/+1 counter for each permanent of this lowercase type or subtype
	// the row's controller controls, counted at resolution (#8447, Will of
	// the Sultai's "land").
	CountersPerControlled string `json:"counters_per_controlled,omitempty"`
	// Bites: the picked creature deals damage equal to its power to the
	// move's picks in the other slots, as their damage's source (#6700,
	// Bite Down). Declared on the biter's slot.
	Bites bool `json:"bites,omitempty"`
	// BiterCounters: the +1/+1 counters the biter gets before it bites
	// (#8308, Archdruid's Charm 1), so the bite is its grown power.
	BiterCounters int `json:"biter_counters,omitempty"`
}

// ExileLendsView is game.ExileLends on the wire (#7588).
type ExileLendsView struct {
	// Cards is the card type a pick must have to lend ("creature" or
	// "land"); absent when every pick lends.
	Cards string `json:"cards,omitempty"`
	// To is which of the controller's permanents gain the abilities:
	// "source", "foods", "creatures" or "countered_creatures".
	To string `json:"to"`
	// New is how many more such permanents the same effect makes.
	New int `json:"new,omitempty"`
}

// TargetReturnView is game.TargetReturn on the wire: what a removal
// spell hands the controller of the permanent it removes (#2679). Every
// field is omitted when zero.
type TargetReturnView struct {
	CreatureTokens   int  `json:"creature_tokens,omitempty"`
	TokenPower       int  `json:"token_power,omitempty"`
	TokenToughness   int  `json:"token_toughness,omitempty"`
	LifeEqualToPower bool `json:"life_equal_to_power,omitempty"`
	Lands            int  `json:"lands,omitempty"`
	LandsUntapped    int  `json:"lands_untapped,omitempty"`
	// FaceDown is the face-down 2/2 creatures the target's controller
	// puts onto the battlefield (a manifest, a manifest dread), #6724.
	FaceDown int `json:"face_down,omitempty"`
	// Draws and Treasures are the cards the target's controller draws
	// and the Treasures it creates: a counter's price paid to the
	// countered spell's controller (Arcane Denial, An Offer You Can't
	// Refuse), #7977.
	Draws     int `json:"draws,omitempty"`
	Treasures int `json:"treasures,omitempty"`
}

// SavesView is game.Saves on the wire: the class of its controller's
// permanents a survive or protect row covers, named as a sweep names its
// class (SweepView.Matches).
type SavesView struct {
	Matches string `json:"matches"`
	Partial bool   `json:"partial,omitempty"`
}

// WinConditionView is game.WinCondition on the wire (#8277): what an
// alternate win counts. Kind is one of game.WinConditionKind's names;
// N, Counter, Type and Color are the parts that kind reads.
type WinConditionView struct {
	Kind    string `json:"kind"`
	N       int    `json:"n,omitempty"`
	Counter string `json:"counter,omitempty"`
	Type    string `json:"type,omitempty"`
	Color   string `json:"color,omitempty"`
}

// DamageBonusView is game.DamageBonus on the wire (#6638): each damage
// event of a matching source to an opponent or an opponent's permanent
// is multiplied by Times (2 or more) and then Plus is added.
type DamageBonusView struct {
	Plus  int `json:"plus,omitempty"`
	Times int `json:"times,omitempty"`
	// Colors are the colour letters a source needs one of; empty is any.
	Colors string `json:"colors,omitempty"`
	// HalvesTaken: half of each damage event to the controller or its
	// permanents is prevented, rounded up (#7141): Gisela.
	HalvesTaken bool `json:"halves_taken,omitempty"`
	// PlusOneCounterSources: only a creature with a +1/+1 counter on it
	// is a matching source, and its damage to any permanent or player
	// is changed (#7729): Uncivil Unrest.
	PlusOneCounterSources bool `json:"plus_one_counter_sources,omitempty"`
	// OpponentsLifeOnOwnTurn: the bonus is to the life an opponent
	// loses, and only while its controller is the active player; damage
	// to a permanent is unchanged (#7841): Bloodletter of Aclazotz.
	OpponentsLifeOnOwnTurn bool `json:"opponents_life_on_own_turn,omitempty"`
	// AnySource: the bonus applies to any source's damage to the
	// controller's opponents, not only the controller's (#7750): Gisela.
	AnySource bool `json:"any_source,omitempty"`
}

// PumpView is game.Pump on the wire: a self pump until end of turn.

// EntryPowerDamageView is PurposeView.EntryPowerDamage (#7381): the row's
// own source fires it unless Others, and any other creature entering under
// its controller's control does if it has Subtype (empty is any).
type EntryPowerDamageView struct {
	Subtype string `json:"subtype,omitempty"`
	Others  bool   `json:"others,omitempty"`
}

// CopiesCreatureView is PurposeView.CopiesCreature (#7381): which other
// creatures of its controller's the row can copy.
type CopiesCreatureView struct {
	Nontoken bool   `json:"nontoken,omitempty"`
	Subtype  string `json:"subtype,omitempty"`
}

// StandingGrantView is PurposeView.StandingGrant (#6724).
type StandingGrantView struct {
	Pump                PumpView `json:"pump"`
	TokensOnly          bool     `json:"tokens_only,omitempty"`
	OpponentsLoseFlying bool     `json:"opponents_lose_flying,omitempty"`
}

// OwnTurnAnimationView is PurposeView.OwnTurnAnimates (#10156).
type OwnTurnAnimationView struct {
	MinManaValue int      `json:"min_mana_value"`
	Power        int      `json:"power"`
	Toughness    int      `json:"toughness"`
	Keywords     []string `json:"keywords,omitempty"`
}

// CommanderGrantView is PurposeView.CommanderGrant (#8402, ADR 0251).
type CommanderGrantView struct {
	// Pump is what each commander creature itself gets while the grant
	// stays; absent for none.
	Pump *PumpView `json:"pump,omitempty"`
	// Team is what the granted ability gives the creatures of the
	// commander's controller.
	Team *StandingGrantView `json:"team,omitempty"`
	// Does is what one firing of the granted trigger does, its `fires`
	// how often. AsItEnters: it fires as the creature enters too, and
	// only then when `does` has no `fires`.
	Does       *PurposeView `json:"does,omitempty"`
	AsItEnters bool         `json:"as_it_enters,omitempty"`
}

// CounterAnthemView is PurposeView.CounterAnthem (#6724).
type CounterAnthemView struct {
	Kind      string   `json:"kind"`
	Threshold int      `json:"threshold"`
	Pump      PumpView `json:"pump"`
}

type PumpView struct {
	Power     int      `json:"power,omitempty"`
	Toughness int      `json:"toughness,omitempty"`
	Keywords  []string `json:"keywords,omitempty"`
	// CantBeBlocked: the change makes the creature unblockable this turn
	// (#4312).
	CantBeBlocked bool `json:"cant_be_blocked,omitempty"`
	// CantBlock: a harm's change says the creature can't block this turn
	// (#4977).
	CantBlock bool `json:"cant_block,omitempty"`
	// OneOf: the creature also gains one of these keywords, its
	// controller's choice as the effect resolves (#7554).
	OneOf []string `json:"one_of,omitempty"`
}

// DiscardPayoffView is game.DiscardPayoff on the wire: which discarded
// cards the row pays on, and what it pays for each one.
type DiscardPayoffView struct {
	// Any: every card its controller discards pays.
	Any bool `json:"any,omitempty"`
	// Types: otherwise, the lowercase card types and subtypes it pays
	// on; a card with any one of them on its type line matches.
	Types []string `json:"types,omitempty"`
	// Tokens is the tokens it creates for its controller per card.
	Tokens int `json:"tokens,omitempty"`
	// Counters is the +1/+1 counters it puts on its source per card.
	Counters int `json:"counters,omitempty"`
	// DamageEachOpponent is the damage its source deals to each
	// opponent per card.
	DamageEachOpponent int `json:"damage_each_opponent,omitempty"`
	// Draws, on an activated row that makes its controller discard, is
	// the cards the row draws on top of its own `draws` when a matching
	// card is discarded, once however many match (#7242): Lord
	// Windgrace's land.
	Draws int `json:"draws,omitempty"`
}

// SacrificePayoffView is game.SacrificePayoff on the wire: what one
// optional sacrifice of a triggered or activated row buys (#6984, #7081).
type SacrificePayoffView struct {
	// DamageAtPower: damage equal to the sacrificed creature's power to
	// any target.
	DamageAtPower bool `json:"damage_at_power,omitempty"`
	// DestroysNonland: destroy target nonland permanent.
	DestroysNonland bool `json:"destroys_nonland,omitempty"`
	// DestroysCreatureOrPlaneswalker: destroy target creature or
	// planeswalker (#7081).
	DestroysCreatureOrPlaneswalker bool `json:"destroys_creature_or_planeswalker,omitempty"`
	// Tokens is the tokens it creates for its controller.
	Tokens int `json:"tokens,omitempty"`
	// TokenPower, TokenToughness and TokenKeywords are each token's body
	// when every token is a creature with one declared body (#9900);
	// absent otherwise.
	TokenPower     int    `json:"token_power,omitempty"`
	TokenToughness int    `json:"token_toughness,omitempty"`
	TokenKeywords  string `json:"token_keywords,omitempty"`
	// Each: the prompt names any number of permanents, and the payoff is
	// paid once for each one sacrificed (#9900).
	Each bool `json:"each,omitempty"`
	// Populate is how many times it populates.
	Populate int `json:"populate,omitempty"`
	// Draws is the cards its controller draws.
	Draws int `json:"draws,omitempty"`
	// SubtypeAnthemCounters is the counters it puts on its source, each
	// giving creatures of AnthemSubtype +1/+1.
	SubtypeAnthemCounters int    `json:"subtype_anthem_counters,omitempty"`
	AnthemSubtype         string `json:"anthem_subtype,omitempty"`
	// ReturnsTarget: the row's own target, a permanent card in its
	// controller's graveyard, returns to the battlefield.
	ReturnsTarget bool `json:"returns_target,omitempty"`
	// Damage is the fixed damage its source deals (#7668).
	Damage int `json:"damage,omitempty"`
	// DamageTo is what Damage or DamageAtPower may be dealt to, when that
	// is less than any target: "creature" or "opponent_or_planeswalker".
	DamageTo string `json:"damage_to,omitempty"`
	// DestroysCreature: destroy target creature an opponent controls.
	DestroysCreature bool `json:"destroys_creature,omitempty"`
	// Counters is the +1/+1 counters it puts on its source.
	Counters int `json:"counters,omitempty"`
	// DrawsAtPower: its controller draws cards equal to the sacrificed
	// creature's power (#7804).
	DrawsAtPower bool `json:"draws_at_power,omitempty"`
	// MillsAtPower: its controller mills cards equal to the sacrificed
	// creature's power (#7804).
	MillsAtPower bool `json:"mills_at_power,omitempty"`
	// Of is the class of permanent given up: "land", "creature",
	// "artifact" or "creature_or_artifact" (#8698).
	Of string `json:"of,omitempty"`
}

// LandfallPayoffView is game.LandfallPayoff on the wire: what a landfall
// row pays its controller for each land that enters under their control
// (#3072). Every field is omitted when zero.
type LandfallPayoffView struct {
	// Draws is the cards its controller draws per land.
	Draws int `json:"draws,omitempty"`
	// LifeGain is the life its controller gains per land.
	LifeGain int `json:"life_gain,omitempty"`
	// Tokens is the tokens it creates for its controller per land.
	Tokens int `json:"tokens,omitempty"`
	// Mana is the mana it adds per land.
	Mana int `json:"mana,omitempty"`
	// Counters is the +1/+1 counters it puts on its source per land.
	Counters int `json:"counters,omitempty"`
	// Energy is the energy counters its controller gets per land.
	Energy int `json:"energy,omitempty"`
	// DamageEachOpponent is the damage its source deals to each
	// opponent per land.
	DamageEachOpponent int `json:"damage_each_opponent,omitempty"`
	// Mills is the cards its controller mills per land (#6696).
	Mills int `json:"mills,omitempty"`
	// MillsPlayable: the cards Mills counts are exiled and may be played
	// (#7367): Valakut Exploration.
	MillsPlayable bool `json:"mills_playable,omitempty"`
	// MillsOthers is the cards it mills per land from a target player or
	// from each opponent (#7614): Hedron Crab, Ruin Crab.
	MillsOthers int `json:"mills_others,omitempty"`
	// TeamCounters is the +1/+1 counters it puts per land on each
	// creature its controller controls of TeamSubtype, or on each one
	// when TeamSubtype is empty (#6658): Avenger of Zendikar 1 on each
	// Plant.
	TeamCounters int `json:"team_counters,omitempty"`
	// TeamSubtype is the creature subtype TeamCounters reaches.
	TeamSubtype string `json:"team_subtype,omitempty"`
	// DoublesCounters: it doubles the +1/+1 counters on its source
	// (#7135).
	DoublesCounters bool `json:"doubles_counters,omitempty"`
	// Cost is the generic mana its controller may pay for each payout;
	// the payout is had only if it is paid (#7135).
	Cost int `json:"cost,omitempty"`
	// LandSubtype is the land subtype a land must have to trigger the
	// row ("Forest"); absent for any land (#7135).
	LandSubtype string `json:"land_subtype,omitempty"`
	// CreatureSubtype is the creature subtype an entering creature must
	// have to trigger the row ("Pirate"); absent for any creature. On a
	// creature-enter payoff only (#7317).
	CreatureSubtype string `json:"creature_subtype,omitempty"`
	// TokenPower and TokenToughness are each token's printed power and
	// toughness, when every token is a creature with that one body; both
	// are absent when none is declared (#7684).
	TokenPower     int `json:"token_power,omitempty"`
	TokenToughness int `json:"token_toughness,omitempty"`
	// TokenKeywords is each such token's keyword abilities, comma
	// separated and lowercase.
	TokenKeywords string `json:"token_keywords,omitempty"`
	// TargetCounters is the +1/+1 counters it puts per land on one
	// target creature (#7724): Bristly Bill, Spine Sower 1.
	TargetCounters int `json:"target_counters,omitempty"`
	// QuestCounters is the quest counters it puts per land on its own
	// source, and QuestThreshold the count at which a firing also puts a
	// +1/+1 counter on a target creature (#8005): Earthbender Ascension
	// 1 and 4.
	QuestCounters  int `json:"quest_counters,omitempty"`
	QuestThreshold int `json:"quest_threshold,omitempty"`
	// Proliferate is the times it proliferates per land (#9587):
	// Evolution Sage 1.
	Proliferate int `json:"proliferate,omitempty"`
}

// CreatureEnterPayoffView is game.CreatureEnterPayoff on the wire: what a
// row pays its controller for each creature that enters under their
// control (#3165), in LandfallPayoffView's fields. One with no amount pays
// what the row's `targets` declare (#7317).
type CreatureEnterPayoffView LandfallPayoffView

// CastPayoffView is game.CastPayoff on the wire: what a row pays its
// controller for each spell of a kind they cast (#6610).
type CastPayoffView struct {
	// Spells is the kind of spell it pays on: "noncreature",
	// "instant_or_sorcery", or absent for any spell.
	Spells string `json:"spells,omitempty"`
	// MinManaValue is the least mana value a spell must have to pay.
	MinManaValue int `json:"min_mana_value,omitempty"`
	// DamageEachOpponent is the damage its source deals to each
	// opponent per cast.
	DamageEachOpponent int `json:"damage_each_opponent,omitempty"`
	// LoseLifeEachOpponent is the life each opponent loses per cast.
	LoseLifeEachOpponent int `json:"lose_life_each_opponent,omitempty"`
	// FreeCast: each such cast may cast another spell without paying its
	// mana cost (Sunbird's Invocation, #7622).
	FreeCast bool `json:"free_cast,omitempty"`
	// FromHand: it pays only on a spell cast from hand.
	FromHand bool `json:"from_hand,omitempty"`
	// FirstEachTurn: it pays only on the first such spell each turn
	// (Arcane Bombardment, #7895).
	FirstEachTurn bool `json:"first_each_turn,omitempty"`
	// GraveyardCopy: each such cast copies an instant or sorcery card
	// exiled at random from the caster's graveyard, cast free (Arcane
	// Bombardment, #7895).
	GraveyardCopy bool `json:"graveyard_copy,omitempty"`
	// Copies is how many copies of the cast spell one firing makes
	// (Swarm Intelligence 1, #9665).
	Copies int `json:"copies,omitempty"`
	// CopiesEarlierCasts: one copy for each other spell of its kind cast
	// before it this turn (Thousand-Year Storm, #9665).
	CopiesEarlierCasts bool `json:"copies_earlier_casts,omitempty"`
}

// GraveyardLeavePayoffView is game.GraveyardLeavePayoff on the wire: what
// a row does to each opponent when cards leave its controller's graveyard
// (#6767).
type GraveyardLeavePayoffView struct {
	// CreatureCards: only creature cards count. Absent when any card does.
	CreatureCards bool `json:"creature_cards,omitempty"`
	// OncePerBatch: cards leaving together are one trigger. Absent when
	// each card is its own.
	OncePerBatch bool `json:"once_per_batch,omitempty"`
	// DamageEachOpponent and LoseLifeEachOpponent are per trigger.
	DamageEachOpponent   int `json:"damage_each_opponent,omitempty"`
	LoseLifeEachOpponent int `json:"lose_life_each_opponent,omitempty"`
}

// LifeGainPayoffView is game.LifeGainPayoff on the wire: what a row pays
// its controller for each life-gain event of theirs (#4979), in
// LandfallPayoffView's fields. Its life_gain is always absent.
type LifeGainPayoffView LandfallPayoffView

// TargetPunishView is game.TargetPunish on the wire (#9045). `hits` is
// "targeter", "each_opponent", "any_target" or "controller"; `watches` is
// absent for the source itself, else "your_dragons" or
// "you_or_your_permanents".
type TargetPunishView struct {
	Damage            int    `json:"damage,omitempty"`
	DamageSourcePower bool   `json:"damage_source_power,omitempty"`
	LifeLoss          int    `json:"life_loss,omitempty"`
	Hits              string `json:"hits"`
	Watches           string `json:"watches,omitempty"`
	SpellsOnly        bool   `json:"spells_only,omitempty"`
	OpponentsOnly     bool   `json:"opponents_only,omitempty"`
}

// SelfReturnView is game.SelfReturn on the wire (#7242): `to` is "hand" or
// "battlefield"; `mana` and `life` are the price of one return, absent
// for a free one.
type SelfReturnView struct {
	To   string `json:"to"`
	Mana string `json:"mana,omitempty"`
	Life int    `json:"life,omitempty"`
}

// DevotionGateView is game.DevotionGate on the wire (#6659): a God is a
// creature only while its controller's devotion to `colors` is at least
// `threshold`.
type DevotionGateView struct {
	Colors    string `json:"colors"`
	Threshold int    `json:"threshold"`
}

// ResolutionManaView is game.ResolutionMana on the wire (#4980): which
// resolution of the row this turn adds mana, counting the one resolving,
// and the printed symbols it adds.
type ResolutionManaView struct {
	Resolution int    `json:"resolution"`
	Mana       string `json:"mana"`
}

// ActivationPurposeView is ADR 0106's name for PurposeView, from when a
// purpose was declared on any-player rows alone. Kept so a reader of
// that ADR finds the type.
type ActivationPurposeView = PurposeView

// PickedRemovalView is game.PickedRemoval on the wire (#6921).
type PickedRemovalView struct {
	// Matches is the class it picks from (game.SweepMatches).
	Matches string `json:"matches"`
	// How is destroy, exile, bounce or sacrifice.
	How string `json:"how"`
	// By is "vote" or "controller": who picks.
	By string `json:"by"`
	// NotYours: only a permanent its controller doesn't control.
	NotYours bool `json:"not_yours,omitempty"`
}

// SweepView is game.Sweep on the wire.
type SweepView struct {
	// Matches is the class of permanents it removes (game.SweepMatches).
	Matches string `json:"matches"`
	// How is destroy, exile, bounce, damage, minus or sacrifice.
	How string `json:"how"`
	// Amount is the damage or the N of -N/-N; absent otherwise and
	// when AmountIsX.
	Amount int `json:"amount,omitempty"`
	// AmountIsX: the amount is the spell's or ability's X.
	AmountIsX bool `json:"amount_is_x,omitempty"`
	// AmountCounted names what a counted amount counts as it resolves
	// (game.SweepCounts, #6703); Amount is then added to the count.
	AmountCounted string `json:"amount_counted,omitempty"`
	// CountSubtype is the subtype a subtype_you_control count counts, or
	// several joined by commas (#7974).
	CountSubtype string `json:"count_subtype,omitempty"`
	// SparesSubtype: permanents with this subtype, or any of several
	// joined by commas, are spared.
	SparesSubtype string `json:"spares_subtype,omitempty"`
	// SparesChosenType: creatures of the type chosen as it resolves are
	// spared (Kindred Dominance, #7756).
	SparesChosenType bool `json:"spares_chosen_type,omitempty"`
	// ByVote: a player vote decides whose permanents are hit, one strike
	// of Amount for each vote an opponent received, to that player and
	// their permanents of the class (Mob Verdict, #7777).
	ByVote bool `json:"by_vote,omitempty"`
	// SparesTarget: the creature it targets is spared.
	SparesTarget bool `json:"spares_target,omitempty"`
	// DamagesOpponents: a damage sweep deals its amount to each opponent
	// of its controller too, an X or a counted one (#7655, Chandra's
	// Ignition). A printed amount is damage_each_opponent.
	DamagesOpponents bool `json:"damages_opponents,omitempty"`
	// DefendingPlayer: on a self_attacks row, only what that attack's
	// defending player controls is removed, and SparesKeyword is all of
	// the class it spares (#7499).
	DefendingPlayer bool `json:"defending_player,omitempty"`
	// SparesKeyword: the sweep spares creatures with it: a
	// defending_player sweep (#7499), and any other ("each creature
	// without flying", #8191). Sent with partial; with it, the class less
	// the keyword's holders is the whole set.
	SparesKeyword string `json:"spares_keyword,omitempty"`
	// OnlyKeyword: only permanents of the class with this keyword are
	// removed ("destroy all creatures with flying", #8100). Sent with
	// partial; with it, the class and the keyword are the whole set.
	OnlyKeyword string `json:"only_keyword,omitempty"`
	// SparesCounter: permanents with at least one counter of this kind
	// are spared (Oblivion Stone's fate counters, #8368). Sent with
	// partial; with it, the class less those permanents is the whole set.
	SparesCounter string `json:"spares_counter,omitempty"`
	// OpponentsOnly: only permanents its controller's opponents
	// control are removed.
	OpponentsOnly bool `json:"opponents_only,omitempty"`
	// MinX: the sweep happens only when the announced X is at least
	// this (Martial Coup's "If X is 5 or more", #8025).
	MinX int `json:"min_x,omitempty"`
	// Partial: some permanents of the class are spared by a condition
	// the view does not name, so Matches is an upper bound.
	Partial bool `json:"partial,omitempty"`
	// KeepsOneOfEachType: each affected player keeps a permanent of
	// each permanent type they control and sacrifices the rest
	// (Liliana, Dreadhorde General's −9).
	KeepsOneOfEachType bool `json:"keeps_one_of_each_type,omitempty"`
	// Returns: what the sweep gives the players whose permanents it takes
	// (#7682). Absent when it gives nothing back.
	Returns *SweepReturnView `json:"returns,omitempty"`
}

// SweepReturnView is game.SweepReturn on the wire: what a sweep hands the
// controller of each permanent it removes, or with PerPlayer each player
// who controls one of its class, once. Every field is omitted when zero.
type SweepReturnView struct {
	CreatureTokens int    `json:"creature_tokens,omitempty"`
	TokenPower     int    `json:"token_power,omitempty"`
	TokenToughness int    `json:"token_toughness,omitempty"`
	TokenKeywords  string `json:"token_keywords,omitempty"`
	Draws          int    `json:"draws,omitempty"`
	Lands          int    `json:"lands,omitempty"`
	PerPlayer      bool   `json:"per_player,omitempty"`
	// TotalPowerCounters: the token gets +1/+1 counters equal to the total
	// power of the creatures its controller lost to the sweep.
	TotalPowerCounters bool `json:"total_power_counters,omitempty"`
}

// EntryCounterView is one reliable own-entry counter amount.
type EntryCounterView struct {
	Kind      string `json:"kind"`
	Amount    int    `json:"amount,omitempty"`
	AmountIsX bool   `json:"amount_is_x,omitempty"`
	// AmountPerKick (#7811): N counters for each time the spell was
	// kicked (Everflowing Chalice's charge counter).
	AmountPerKick int `json:"amount_per_kick,omitempty"`
}

// viewOfPurpose projects a declared purpose, nil when none is declared.
func viewOfPurpose(p game.Purpose) *PurposeView {
	// Server-side only (#7313): a purpose that says nothing else is no view.
	p.DamagesUntargetedPlayer = false
	p.TapsCreature = false             // #8258, the same
	p.HitsUntargetedPermanents = false // likewise (#8243)
	if len(viewedTargets(p.Targets)) == 0 {
		p.Targets = nil // an activated row that says only Counters (#7787)
	}
	if p.IsZero() {
		return nil
	}
	v := &PurposeView{
		LandEntry:                   p.LandEntry,
		LandEntryOtherLandsAtMost:   p.LandEntryOtherLandsAtMost,
		LandEntryUnlessLandTypes:    p.LandEntryUnlessLandTypes,
		LandEntryOtherLandsAtLeast:  p.LandEntryOtherLandsAtLeast,
		LandEntryBasicsAtLeast:      p.LandEntryBasicsAtLeast,
		LandEntryRevealsLandTypes:   p.LandEntryRevealsLandTypes,
		LandEntryOpponentsAtLeast:   p.LandEntryOpponentsAtLeast,
		FetchesLands:                p.FetchesLands,
		FetchLife:                   p.FetchLife,
		NeedsExiledCard:             p.NeedsExiledCard,
		ExiledCardForToken:          p.ExiledCardForToken,
		NeedsAttackers:              p.NeedsAttackers,
		RemovesAttacker:             p.RemovesAttacker,
		EmptyWhen:                   string(p.EmptyWhen),
		TargetMills:                 p.TargetMills,
		EachOpponentMills:           p.EachOpponentMills,
		EachOpponentMillsCounted:    string(p.EachOpponentMillsCounted),
		MillPlan:                    p.MillPlan,
		ReturnsLandOnEntry:          p.ReturnsLandOnEntry,
		YesSpellTax:                 p.YesSpellTax,
		Kicked:                      viewOfPurpose(derefPurpose(p.Kicked)),
		KickedEach:                  p.KickedEach,
		TurnedFaceUp:                viewOfPurpose(derefPurpose(p.FaceUp)),
		Draws:                       p.Draws,
		DrawsIsX:                    p.DrawsIsX,
		DrawsCounted:                string(p.DrawsCounted),
		DrawCountSubtype:            p.DrawCountSubtype,
		DrawLosesLife:               p.DrawLosesLife,
		ManaCounted:                 string(p.ManaCounted),
		ManaCountSubtype:            p.ManaCountSubtype,
		PileSplit:                   p.PileSplit,
		EachPlayerDrawsX:            p.EachPlayerDrawsX,
		EachPlayerReanimates:        p.EachPlayerReanimates,
		EachPlayerReanimatesMaxMV:   p.EachPlayerReanimatesMaxMV,
		EachPlayerDraws:             p.EachPlayerDraws,
		ControllerLosesLife:         p.ControllerLosesLife,
		UntapsLands:                 p.UntapsLands,
		UntapsTargets:               p.UntapsTargets,
		UntapGrowsArtifactCreature:  p.UntapGrowsArtifactCreature,
		SelfMills:                   p.SelfMills,
		SelfMillsCounted:            string(p.SelfMillsCounted),
		DiscoverCounted:             string(p.DiscoverCounted),
		ShieldsController:           p.ShieldsController,
		GrowsFromPreventedDamage:    p.GrowsFromPreventedDamage, // #10373
		StripsProtection:            p.StripsProtection,
		LosesLifeTargetManaValue:    p.LosesLifeTargetManaValue,
		DamagesController:           p.DamagesController,
		EntersRemovesCreature:       p.EntersRemovesCreature,
		EntersReturnsToHand:         p.EntersReturnsToHand,
		EntersDrawsWith:             p.EntersDrawsWith,
		EntersTreasuresPer:          p.EntersTreasuresPer,
		SearchesLibrary:             p.SearchesLibrary,
		SearchesForX:                p.SearchesForX,
		MoreAtX:                     p.MoreAtX,
		EntersReanimates:            p.EntersReanimates,
		EntersReanimatesLosesLife:   p.EntersReanimatesLosesLife,
		EntersDestroys:              p.EntersDestroys,
		EntersSteals:                p.EntersSteals,
		EntersStealsUpToX:           p.EntersStealsUpToX,
		EntersExilesEachOpponent:    p.EntersExilesEachOpponent,
		EntersDamagesCreature:       p.EntersDamagesCreature,
		UpkeepDamageEachPlayerGrows: p.UpkeepDamageEachPlayerGrows,
		PowerCountsCreatures:        p.PowerCountsCreatures,
		DamageSacrificesPermanents:  p.DamageSacrificesPermanents,
		SizeCounts:                  p.SizeCounts,
		NeedsLandTypes:              p.NeedsLandTypes,
		LandsBecomeCopies:           p.LandsBecomeCopies,
		TargetsSpell:                p.TargetsSpell,
		Storm:                       p.Storm,
		RemovesByExile:              p.RemovesByExile,
		DestroysTarget:              p.DestroysTarget,
		StunsTarget:                 p.StunsTarget,
		Steals:                      p.Steals,
		ExilesHost:                  p.ExilesHost,
		FreeCastTop:                 p.FreeCastTop,
		FreeCastMaxManaValue:        p.FreeCastMaxManaValue,
		FreeCastTopCount:            p.FreeCastTopCount,
		FreeCastFromHandMaxMV:       p.FreeCastFromHandMaxMV,
		FreeWithCommander:           p.FreeWithCommander,
		DrawStepDraws:               p.DrawStepDraws,
		RevealsTopDrains:            p.RevealsTopDrains,
		FreePlayExiled:              p.FreePlayExiled,
		PutsCreatureFromHandOrTop:   p.PutsCreatureFromHandOrTop,
		LandsFromHand:               p.LandsFromHand,
		SurviveNeedsGift:            p.SurviveNeedsGift,
		SurviveBlinksSelf:           p.SurviveBlinksSelf,
		SurvivePhasesOut:            p.SurvivePhasesOut,
		PreventsOnlyDamageToYou:     p.PreventsOnlyDamageToYou,  // #10231
		PreventsCombatDamageOnly:    p.PreventsCombatDamageOnly, // #10231
		RemovesByBounce:             p.RemovesByBounce,
		ExilesUntilLeaves:           p.ExilesUntilLeaves,
		Discards:                    p.Discards,
		DiscardsHand:                p.DiscardsHand,
		EachPlayerLosesHand:         p.EachPlayerLosesHand,
		DrawsIfDiscards:             p.DrawsIfDiscards,
		Lands:                       p.Lands,
		LandsUntapped:               p.LandsUntapped,
		LandsUntappedAtLands:        p.LandsUntappedAtLands,
		RefundsLands:                p.RefundsLands,
		TutorsOntoBattlefield:       p.TutorsOntoBattlefield,
		TutorsLandToHand:            p.TutorsLandToHand,
		RevealsLandsToHand:          p.RevealsLandsToHand,
		Tutors:                      p.Tutors,
		SelfMillTutor:               p.SelfMillTutor,
		Tokens:                      p.Tokens,
		CreatureTokens:              p.CreatureTokens,
		CreatureTokenPower:          p.CreatureTokenPower,
		CreatureTokenToughness:      p.CreatureTokenToughness,
		CreatureTokenKeywords:       p.CreatureTokenKeywords,
		CreatureTokenSizeX:          p.CreatureTokenSizeX,
		CycledPayoff:                p.CycledPayoff,
		FaceDown:                    p.FaceDown,
		FaceDownFromHand:            p.FaceDownFromHand,
		TokensPerControlled:         p.TokensPerControlled,
		TokensCounted:               string(p.TokensCounted),
		Energy:                      p.Energy,
		BecomesMonarch:              p.BecomesMonarch,
		CantLoseAtLife:              p.CantLoseAtLife,
		TakesInitiative:             p.TakesInitiative,
		DeathPayoff:                 p.DeathPayoff,
		DeathPayoffAnyCreature:      p.DeathPayoffAnyCreature,
		DeathPayoffOthersOnly:       p.DeathPayoffOthersOnly,
		DeathPayoffCreatureCards:    p.DeathPayoffCreatureCards,
		ExilesTargetGraveyard:       p.ExilesTargetGraveyard,
		ReturnsGraveyardCreatures:   p.ReturnsGraveyardCreatures,
		ReturnsOwnGraveyard:         string(p.ReturnsOwnGraveyard),
		ReturnedPower:               p.ReturnedPower,
		ReturnedToughness:           p.ReturnedToughness,
		ReturnedKeywords:            p.ReturnedKeywords,
		SurveilsThenReturnsCreature: p.SurveilsThenReturnsCreature,
		ReturnsTopCreatureForTurn:   p.ReturnsTopCreatureForTurn,
		ExtraCombat:                 p.ExtraCombat,
		ExtraCombatAttackers:        string(p.ExtraCombatAttackers),
		ExtraTurns:                  p.ExtraTurns,
		SkipsTurns:                  p.SkipsTurns,
		LosesAtExtraTurnEnd:         p.LosesAtExtraTurnEnd,
		PreventCombatDamageToSelf:   p.PreventCombatDamageToSelf,
		ShieldsAttacker:             p.ShieldsAttacker,
		DamageToCreature:            p.DamageToCreature,
		DamageEachOpponent:          p.DamageEachOpponent,
		DamageEachOpponentPower:     p.DamageEachOpponentPower,
		DamageDefender:              p.DamageDefender,
		DamageEachOpponentPerType:   p.DamageEachOpponentPerType,
		DamageDefenderPerType:       p.DamageDefenderPerType,
		DamageAnyTargetPerType:      p.DamageAnyTargetPerType,
		HalvesLife:                  p.HalvesLife,
		DeclineEmptiesLibrary:       p.DeclineEmptiesLibrary,
		LoseLifeEachOpponentCounted: string(p.LoseLifeEachOpponentCounted),
		AttackerCounters:            p.AttackerCounters,
		LoseLifeEachOpponentX:       p.LoseLifeEachOpponentX,
		GainLifeX:                   p.GainLifeX,
		HalvesX:                     p.HalvesX,
		Ventures:                    p.Ventures,
		DevotionDrain:               p.DevotionDrain,
		SubtypeDrain:                p.SubtypeDrain,
		EachPlayerLosesLifeShare:    p.EachPlayerLosesLifeShare,
		DamageEachPlayer:            p.DamageEachPlayer,
		DoublesTurnedFaceUpTriggers: p.DoublesTurnedFaceUpTriggers,
		OpponentsCreaturesShrink:    p.OpponentsCreaturesShrink,
		OpponentsCantBlock:          p.OpponentsCantBlock,
		ForcesOpponentsAttack:       p.ForcesOpponentsAttack,
		GoadsOpponents:              p.GoadsOpponents,
		ReturnsGoadedToOpponent:     p.ReturnsGoadedToOpponent,
		CounterRefundsMana:          p.CounterRefundsMana,
		CounterUnlessPays:           p.CounterUnlessPays,
		LifeGain:                    p.LifeGain,
		AwakenLand:                  p.AwakenLand,
		ExtraLandDrops:              p.ExtraLandDrops,
		LandfallExtraTriggers:       p.LandfallExtraTriggers,
		UntapsTappedEntries:         string(p.UntapsTappedEntries),
		InstantSorceryExtraTriggers: p.InstantSorceryExtraTriggers,
		WizardExtraTriggers:         p.WizardExtraTriggers,
		DeathExtraTriggers:          p.DeathExtraTriggers,
		ControlPassesEachUpkeep:     p.ControlPassesEachUpkeep,
		LoseLifeEachOpponent:        p.LoseLifeEachOpponent,
		ExtraLoyaltyActivations:     p.ExtraLoyaltyActivations,
		Impulse:                     p.Impulse,
		SourceCounters:              p.SourceCounters,
		Adapt:                       p.Adapt,
		DoublesTeamCounters:         p.DoublesTeamCounters,
		TeamCounters:                p.TeamCounters,
		TeamSubtype:                 p.TeamSubtype,
		TeamCountersSourcePower:     p.TeamCountersSourcePower,
		LandsFromGraveyard:          p.LandsFromGraveyard,
		ReturnsLandsToHand:          p.ReturnsLandsToHand,
		ReturnsSource:               p.ReturnsSource,
		ReturnsDying:                p.ReturnsDying,
		GraveyardTeamWith:           p.GraveyardTeamWith,
		GraveyardTeamKeyword:        p.GraveyardTeamKeyword,
		DiscardsUnlessNonbasic:      p.DiscardsUnlessNonbasic,
		ExilesDiscard:               p.ExilesDiscard,
		EachOpponentDiscards:        p.EachOpponentDiscards,
		NextSpellForLife:            p.NextSpellForLife,
		TeamBaseX:                   p.TeamBaseX,
		TeamBaseXHand:               p.TeamBaseXHand,
		Scry:                        p.Scry,
		Learn:                       p.Learn,
		Surveil:                     p.Surveil,
		Discover:                    p.Discover,
		Amass:                       p.Amass,
		RingTempts:                  p.RingTempts,
		Populate:                    p.Populate,
		Proliferate:                 p.Proliferate,
		Aura:                        string(p.Aura),
		FlashCleanupSacrifice:       p.FlashCleanupSacrifice,
		Fires:                       string(p.Fires),
		AttackersAtLeast:            p.AttackersAtLeast,
		AttackerMinPower:            p.AttackerMinPower,
		FiresIf:                     string(p.FiresIf),
		PerOpponent:                 p.PerOpponent,
		OncePerTurn:                 p.OncePerTurn,
		EnteringCounters:            p.EnteringCounters,
		EnteringDamage:              p.EnteringDamage,
		DrawsAtPower:                p.DrawsAtPower,
		UnlocksAtPower:              p.UnlocksAtPower,
		DrawerAnyPlayer:             p.DrawerAnyPlayer,
		EntererLosesLife:            p.EntererLosesLife,
		EntererAnyPlayer:            p.EntererAnyPlayer,
		CasterLosesLife:             p.CasterLosesLife,
		CasterHitAtPower:            p.CasterHitAtPower,
		ActivatorLosesLife:          p.ActivatorLosesLife,
		ActivatorSourceTypes:        p.ActivatorSourceTypes,
		ActivatorAnyPlayer:          p.ActivatorAnyPlayer,
		ReflectsDamageOf:            p.ReflectsDamageOf,
		LoseLifeThatMuch:            p.LoseLifeThatMuch,
		GainLifeThatMuch:            p.GainLifeThatMuch,
		DrawerLosesLife:             p.DrawerLosesLife,
		PlayerSacrifices:            p.PlayerSacrifices,
		EachPlayerSacrificesX:       p.EachPlayerSacrificesX,
		EnchantedPlayerDraws:        p.EnchantedPlayerDraws,
		EnchantedPlayerUpkeeps:      p.EnchantedPlayerUpkeeps,
		CountersPerSacrificed:       p.CountersPerSacrificed,
		SacrificedWithout:           p.SacrificedWithout,
		SacrificerPoison:            p.SacrificerPoison,
		OwnReturnDraws:              p.OwnReturnDraws,
		SacrificedNoncreatureToken:  p.SacrificedNoncreatureToken,
		CastSpells:                  p.CastSpells,
		FiresSubtype:                p.FiresSubtype,
		Manifests:                   p.Manifests,
		DamageEachOpponentCastMV:    p.DamageEachOpponentCastMV,
		TargetCounters:              p.TargetCounters,
		CopiesToken:                 p.CopiesToken,
		TreasureExtraMana:           p.TreasureExtraMana,
		DoublesPlusOneCounters:      p.DoublesPlusOneCounters,
		DoublesTokens:               p.DoublesTokens,
		DoublesDamageToChosen:       p.DoublesDamageToChosen,
		ExtraPlusOneCounters:        p.ExtraPlusOneCounters,
		CreatureEntryCounters:       p.CreatureEntryCounters,

		// #7963 (self_sacrifice_doom.go).
		UpkeepSacrificesSelfWithoutCreature: p.UpkeepSacrificesSelfWithoutCreature,

		// #8238 (enter_reanimate.go).
		EntersReanimatesAnyGraveyard: p.EntersReanimatesAnyGraveyard,
	}
	// #10411: what a token-only death payoff's firing drains.
	v.TokenDeathLoseLifeEachOpponent = p.TokenDeathLoseLifeEachOpponent
	// #9480: a death payoff only a token pays.
	v.DeathPayoffTokensOnly = p.DeathPayoffTokensOnly
	// #7896: what a next spell costs less.
	v.NextSpellReduces, v.NextSpellReducesPer, v.NextSpellReducesInstantSorcery = p.NextSpellReduces, p.NextSpellReducesPer, p.NextSpellReducesInstantSorcery
	if r := p.GraveyardReturn; r != nil {
		v.GraveyardReturn = &GraveyardReturnView{Kind: r.Kind, Cards: r.Cards, ToHand: r.ToHand, MaxPower: r.MaxPower}
	}
	if p.EntryCounters != nil {
		entries := make([]EntryCounterView, 0, len(*p.EntryCounters))
		for _, e := range *p.EntryCounters {
			entries = append(entries, EntryCounterView{Kind: e.Kind, Amount: e.Amount, AmountIsX: e.AmountIsX, AmountPerKick: e.PerKick})
		}
		v.EntryCounters = &entries
	}
	if pm := p.Pump; pm != nil {
		v.Pump = &PumpView{Power: pm.Power, Toughness: pm.Toughness, Keywords: append([]string(nil), pm.Keywords...), CantBeBlocked: pm.CantBeBlocked}
		v.Pump.CantBlock = pm.CantBlock // #4977
		v.Pump.OneOf = append([]string(nil), pm.OneOf...)
	}
	if pm := p.AttackerPump; pm != nil {
		v.AttackerPump = &PumpView{Power: pm.Power, Toughness: pm.Toughness, Keywords: append([]string(nil), pm.Keywords...), CantBeBlocked: pm.CantBeBlocked}
		v.AttackerPumpPerEnergy = p.AttackerPumpPerEnergy
	}
	if e := p.EntryPowerDamage; e != nil {
		v.EntryPowerDamage = &EntryPowerDamageView{Subtype: e.Subtype, Others: e.Others}
	}
	if cc := p.CopiesCreature; cc != nil {
		v.CopiesCreature = &CopiesCreatureView{Nontoken: cc.Nontoken, Subtype: cc.Subtype}
	}
	if ca := p.CounterAnthem; ca != nil {
		v.CounterAnthem = &CounterAnthemView{Kind: ca.Kind, Threshold: ca.Threshold, Pump: PumpView{Power: ca.Pump.Power, Toughness: ca.Pump.Toughness, Keywords: append([]string(nil), ca.Pump.Keywords...)}}
	}
	v.StandingGrant = viewOfStandingGrant(p.StandingGrant)
	if an := p.OwnTurnAnimates; an != nil {
		v.OwnTurnAnimates = &OwnTurnAnimationView{MinManaValue: an.MinManaValue, Power: an.Power, Toughness: an.Toughness, Keywords: append([]string(nil), an.Keywords...)}
	}
	if cg := p.CommanderGrant; cg != nil {
		v.CommanderGrant = &CommanderGrantView{Team: viewOfStandingGrant(cg.Team), Does: viewOfPurpose(derefPurpose(cg.Does)), AsItEnters: cg.AsItEnters}
		if pm := cg.Pump; pm.Power != 0 || pm.Toughness != 0 || len(pm.Keywords) > 0 {
			v.CommanderGrant.Pump = &PumpView{Power: pm.Power, Toughness: pm.Toughness, Keywords: append([]string(nil), pm.Keywords...)}
		}
	}
	if w := p.WinsGame; w != nil {
		v.WinsGame = &WinConditionView{Kind: string(w.Kind), N: w.N, Counter: w.Counter, Type: w.Type, Color: w.Color}
	}
	if db := p.DamageBonus; db != nil {
		v.DamageBonus = &DamageBonusView{Plus: db.Plus, Times: db.Times, Colors: db.Colors, HalvesTaken: db.HalvesTaken, PlusOneCounterSources: db.PlusOneCounterSources, OpponentsLifeOnOwnTurn: db.OpponentsLifeOnOwnTurn, AnySource: db.AnySource}
	}
	if pm := p.TeamPump; pm != nil {
		v.TeamPump = &PumpView{Power: pm.Power, Toughness: pm.Toughness, Keywords: append([]string(nil), pm.Keywords...), CantBeBlocked: pm.CantBeBlocked}
		v.TeamPumpPerCreature = p.TeamPumpPerCreature
		v.TeamPumpMinPower = p.TeamPumpMinPower
		v.TeamPumpSubtype = p.TeamPumpSubtype
		v.TeamPumpExceptSubtype = p.TeamPumpExceptSubtype
		v.TeamPumpOthers = p.TeamPumpOthers
	}
	if d := p.DiscardPayoff; d != nil {
		v.DiscardPayoff = &DiscardPayoffView{
			Any:                d.Any,
			Types:              append([]string(nil), d.Types...),
			Tokens:             d.Tokens,
			Counters:           d.Counters,
			DamageEachOpponent: d.DamageEachOpponent,
			Draws:              d.Draws,
		}
	}
	if d := p.OnOpponentDiscard; d != nil {
		v.OnOpponentDiscard = &DiscardPayoffView{
			Any:                d.Any,
			Types:              append([]string(nil), d.Types...),
			Tokens:             d.Tokens,
			Counters:           d.Counters,
			DamageEachOpponent: d.DamageEachOpponent,
			Draws:              d.Draws,
		}
	}
	if l := p.LandfallPayoff; l != nil {
		v.LandfallPayoff = &LandfallPayoffView{
			Draws: l.Draws, LifeGain: l.LifeGain, Tokens: l.Tokens, Mana: l.Mana,
			Counters: l.Counters, Energy: l.Energy, DamageEachOpponent: l.DamageEachOpponent, Mills: l.Mills, MillsPlayable: l.MillsPlayable, MillsOthers: l.MillsOthers,
			TeamCounters: l.TeamCounters, TeamSubtype: l.TeamSubtype,
			DoublesCounters: l.DoublesCounters, Cost: l.Cost, LandSubtype: l.LandSubtype,
			CreatureSubtype: l.CreatureSubtype,
			TokenPower:      l.TokenPower, TokenToughness: l.TokenToughness, TokenKeywords: l.TokenKeywords,
			TargetCounters: l.TargetCounters,
			QuestCounters:  l.QuestCounters, QuestThreshold: l.QuestThreshold,
			Proliferate: l.Proliferate,
		}
	}
	if c := p.CreatureEnterPayoff; c != nil {
		pay := CreatureEnterPayoffView(*c)
		v.CreatureEnterPayoff = &pay
	}
	if g := p.LifeGainPayoff; g != nil {
		pay := LifeGainPayoffView(*g)
		v.LifeGainPayoff = &pay
	}
	if t := p.TargetPunish; t != nil {
		v.TargetPunish = &TargetPunishView{Damage: t.Damage, DamageSourcePower: t.DamageSourcePower, LifeLoss: t.LifeLoss,
			Hits: string(t.Hits), Watches: string(t.Watches), SpellsOnly: t.SpellsOnly, OpponentsOnly: t.OpponentsOnly}
	}
	v.CountersManaValue = string(p.CountersManaValue)
	if c := p.CastPayoff; c != nil {
		v.CastPayoff = &CastPayoffView{Spells: c.Spells, MinManaValue: c.MinManaValue,
			DamageEachOpponent: c.DamageEachOpponent, LoseLifeEachOpponent: c.LoseLifeEachOpponent,
			FreeCast: c.FreeCast, FromHand: c.FromHand,
			FirstEachTurn: c.FirstEachTurn, GraveyardCopy: c.GraveyardCopy, // #7895
			Copies: c.Copies, CopiesEarlierCasts: c.CopiesEarlierCasts} // #9665
	}
	if r := p.SelfReturn; r != nil {
		v.SelfReturn = &SelfReturnView{To: string(r.To), Mana: r.Mana, Life: r.Life}
	}
	if gl := p.GraveyardLeavePayoff; gl != nil {
		pay := GraveyardLeavePayoffView(*gl)
		v.GraveyardLeavePayoff = &pay
	}
	if dg := p.CreatureAtDevotion; dg != nil {
		v.CreatureAtDevotion = &DevotionGateView{Colors: dg.Colors, Threshold: dg.Threshold}
	}
	v.AffinityFor = p.AffinityFor
	if tp := p.TopOfLibraryPlay; tp != nil {
		v.TopOfLibraryPlay = &TopOfLibraryPlayView{Lands: tp.Lands, Spells: tp.Spells,
			Types: tp.Types, CreatureTypes: tp.CreatureTypes, Narrow: tp.Narrow}
	}
	if gc := p.GraveyardCount; gc != nil {
		v.GraveyardCount = &GraveyardCountView{CardTypes: gc.CardTypes, Cards: gc.Cards, Power: gc.Power, Toughness: gc.Toughness, Keywords: gc.Keywords}
	}
	v.EquipCost = p.EquipCost
	if rm := p.ResolutionMana; rm != nil {
		v.ResolutionMana = &ResolutionManaView{Resolution: rm.Resolution, Mana: rm.Mana}
	}
	if ts := viewedTargets(p.Targets); len(ts) > 0 {
		out := make([]TargetPurposeView, len(ts))
		for i, t := range ts {
			out[i] = TargetPurposeView{
				Slot: t.Slot, Draws: t.Draws, DrawsIsX: t.DrawsIsX, Discards: t.Discards, ExtraTurns: t.ExtraTurns, Tokens: t.Tokens,
				LifeGain: t.LifeGain, LifeGainPerX: t.LifeGainPerX, LifeGainPerCreature: t.LifeGainPerCreature, UntapsBasics: t.UntapsBasics, // #9157
				LifeLoss: t.LifeLoss, Damage: t.Damage, DamageIsX: t.DamageIsX, DamageDividedEvenly: t.DamageDividedEvenly, DamagePerTapped: t.DamagePerTapped, Reanimates: t.Reanimates, LesserPower: t.LesserPower, ReanimatesForTurn: t.ReanimatesForTurn, // #7901
				Exiles: t.Exiles, ExileGrows: t.ExileGrows,
				ExileCounterAt: t.ExileCounterAt, // #6763
				UntilEndOfTurn: string(t.UntilEndOfTurn), Lasting: string(t.Lasting), Bites: t.Bites,
				BiterCounters:           t.BiterCounters,                                                                   // #8308
				PhasesOut:               t.PhasesOut,                                                                       // #6788
				Flickers:                t.Flickers,                                                                        // #7086
				MakesTokenCopy:          t.MakesTokenCopy,                                                                  // #7575
				Taps:                    string(t.Taps),                                                                    // #7627
				Sacrifices:              t.Sacrifices,                                                                      // #7629
				FlickersLater:           t.FlickersLater,                                                                   // #7877
				Threatens:               t.Threatens,                                                                       // #7025
				Goads:                   t.Goads,                                                                           // #9789
				ToHand:                  t.ToHand,                                                                          // #7071
				ReturnsWithinExperience: t.ReturnsWithinExperience, CastsFree: t.CastsFree, CastsThisTurn: t.CastsThisTurn, // #6699
				Copies:    t.Copies,    // #6758
				Animates:  t.Animates,  // #6665
				Redirects: t.Redirects, // #6764
				// #7213
				DamageIsCastMV: t.DamageIsCastMV,
				// #7584
				LifeLossPerControlled: t.LifeLossPerControlled,
				CountersPerControlled: t.CountersPerControlled, // #8447
				DamageKicked:          t.DamageKicked,          // #7780
				// #6719
				DamageIsEnteredPower: t.DamageIsEnteredPower,
				DamageIsEventAmount:  t.DamageIsEventAmount, // #9418
			}
			if rt := t.ReturnTerms; rt != nil {
				// #8543
				v := ReturnTermsView(*rt)
				out[i].ReturnTerms = &v
			}
			if pm := t.Pump; pm != nil {
				out[i].Pump = &PumpView{Power: pm.Power, Toughness: pm.Toughness, Keywords: append([]string(nil), pm.Keywords...), CantBeBlocked: pm.CantBeBlocked}
				out[i].Pump.CantBlock = pm.CantBlock // #4977
				out[i].Pump.OneOf = append([]string(nil), pm.OneOf...)
			}
			if l := t.ExileLends; l != nil { // #7588
				lends := ExileLendsView(*l)
				out[i].ExileLends = &lends
			}
			// #4976: a pump of the announced X.
			out[i].PumpPowerIsX, out[i].PumpToughnessIsX = t.PumpPowerIsX, t.PumpToughnessIsX
			out[i].PumpToughnessIsMinusX = t.PumpToughnessIsMinusX
			if r := t.Returns; !r.IsZero() {
				out[i].Returns = &TargetReturnView{
					CreatureTokens: r.CreatureTokens, TokenPower: r.TokenPower, TokenToughness: r.TokenToughness,
					LifeEqualToPower: r.LifeEqualToPower, Lands: r.Lands, LandsUntapped: r.LandsUntapped,
					FaceDown: r.FaceDown, Draws: r.Draws, Treasures: r.Treasures,
				}
			}
		}
		v.Targets = &out
	}
	if sp := p.SacrificePayoff; sp != nil {
		v.SacrificePayoff = &SacrificePayoffView{
			DamageAtPower:                  sp.DamageAtPower,
			DestroysNonland:                sp.DestroysNonland,
			DestroysCreatureOrPlaneswalker: sp.DestroysCreatureOrPlaneswalker,
			Tokens:                         sp.Tokens,
			TokenPower:                     sp.TokenPower,
			TokenToughness:                 sp.TokenToughness,
			TokenKeywords:                  sp.TokenKeywords,
			Each:                           sp.Each,
			Populate:                       sp.Populate,
			Draws:                          sp.Draws,
			SubtypeAnthemCounters:          sp.SubtypeAnthemCounters,
			AnthemSubtype:                  sp.AnthemSubtype,
			ReturnsTarget:                  sp.ReturnsTarget,
			Damage:                         sp.Damage,
			DamageTo:                       string(sp.DamageTo),
			DestroysCreature:               sp.DestroysCreature,
			Counters:                       sp.Counters,
			DrawsAtPower:                   sp.DrawsAtPower,
			MillsAtPower:                   sp.MillsAtPower,
			Of:                             string(sp.Of),
		}
	}
	if w := p.Answers.Wire(); len(w) > 0 {
		v.Answers = &w
	}
	if s := p.Saves; s != nil {
		v.Saves = &SavesView{Matches: string(s.Matches), Partial: s.Partial}
	}
	if r := p.PickedRemoval; !r.IsZero() {
		v.PickedRemoval = &PickedRemovalView{Matches: string(r.Matches), How: string(r.How), By: string(r.By), NotYours: r.NotYours}
	}
	if s := p.Sweep; !s.IsZero() {
		v.Sweep = &SweepView{
			Matches:         string(s.Matches),
			How:             string(s.How),
			Amount:          s.Amount,
			AmountIsX:       s.AmountIsX,
			AmountCounted:   string(s.AmountCounted),
			CountSubtype:    s.CountSubtype,
			SparesSubtype:   s.SparesSubtype,
			SparesTarget:    s.SparesTarget,
			DefendingPlayer: s.DefendingPlayer,
			SparesKeyword:   s.SparesKeyword,
			OnlyKeyword:     s.OnlyKeyword,
			SparesCounter:   s.SparesCounter,
			OpponentsOnly:   s.OpponentsOnly,
			MinX:            s.MinX,
			Partial:         s.Partial,

			KeepsOneOfEachType: s.KeepsOneOfEachType,
			SparesChosenType:   s.SparesChosenType,
			ByVote:             s.ByVote,
			DamagesOpponents:   s.DamagesOpponents,
		}
		if r := s.Returns; !r.IsZero() {
			v.Sweep.Returns = &SweepReturnView{
				CreatureTokens: r.CreatureTokens, TokenPower: r.TokenPower, TokenToughness: r.TokenToughness,
				TokenKeywords: r.TokenKeywords, Draws: r.Draws, Lands: r.Lands,
				PerPlayer: r.PerPlayer, TotalPowerCounters: r.TotalPowerCounters,
			}
		}
	}
	if names := p.AuraRestricts.Names(); len(names) > 0 {
		v.AuraRestricts = &names
	}
	return v
}

// viewOfStandingGrant is sg on the wire, nil for nil.
func viewOfStandingGrant(sg *game.StandingGrant) *StandingGrantView {
	if sg == nil {
		return nil
	}
	return &StandingGrantView{
		Pump:       PumpView{Power: sg.Pump.Power, Toughness: sg.Pump.Toughness, Keywords: append([]string(nil), sg.Pump.Keywords...)},
		TokensOnly: sg.TokensOnly, OpponentsLoseFlying: sg.OpponentsLoseFlying,
	}
}

// derefPurpose is *p, the zero Purpose for nil.
func derefPurpose(p *game.Purpose) game.Purpose {
	if p == nil {
		return game.Purpose{}
	}
	return *p
}

// GraveyardCountView is PurposeView.GraveyardCount (#9163): card_types
// is the number of card types among the cards in the controller's own
// graveyard the static waits for (delirium, 4), cards the number of cards
// there (threshold, 7); power and toughness are what it adds to its own
// source once met, absent for a static that grants something else;
// keywords the keywords it grants its own source once met, comma-separated.
type GraveyardCountView struct {
	CardTypes int    `json:"card_types,omitempty"`
	Cards     int    `json:"cards,omitempty"`
	Power     int    `json:"power,omitempty"`
	Toughness int    `json:"toughness,omitempty"`
	Keywords  string `json:"keywords,omitempty"`
}

// TopOfLibraryPlayView is PurposeView.TopOfLibraryPlay (#8393): a land
// on top may be played (lands), a spell on top may be cast (spells) when
// it has one of the card types in types (space-separated; empty is any
// spell; "colorless" and "noncreature" are words of their own) and, when
// creature_types is set, one of those creature types. narrow says the
// permission has a clause these fields do not, so fewer cards qualify.
type TopOfLibraryPlayView struct {
	Lands         bool   `json:"lands,omitempty"`
	Spells        bool   `json:"spells,omitempty"`
	Types         string `json:"types,omitempty"`
	CreatureTypes string `json:"creature_types,omitempty"`
	Narrow        bool   `json:"narrow,omitempty"`
}
