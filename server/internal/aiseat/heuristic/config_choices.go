package heuristic

// ChoiceConfig holds the switches and numbers for prompts, modes,
// votes and picks. Config embeds it.
type ChoiceConfig struct {
	// OwnSpellTakesPick prices a removal spell's pick of an opposing
	// permanent at nothing while the bot's own spell on the stack already
	// targets it (own_spell_pick.go, #7629). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:OwnSpellTakesPick`.
	OwnSpellTakesPick bool
	// PickByOutcome prices a target prompt of the bot's own trigger by
	// what it does to the pick in three more cases (pick_by_outcome.go,
	// #6719): a removal that opens this turn's killing attack, damage
	// equal to the entering creature's power, and a -1/-1 counter on a
	// creature the bot has goaded. Off (the zero value) prices each by the
	// creature's size alone.
	PickByOutcome bool
	// PriceSwitchPicks prices a power and toughness switch's targets by
	// what the switch does to each (switch_pick.go, #7295). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-switchpickflat`.
	PriceSwitchPicks bool
	// SwitchReadsPending prices a switch pick at a creature that the
	// bot's own switches already pending (on the stack or in the trigger
	// batch) leave switched as switching it back (switch_pick.go,
	// #10014): two Inversion Behemoth triggers no longer cancel on one
	// Behemoth. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-without:SwitchReadsPending`.
	SwitchReadsPending bool
	// SwitchReadsBlockers prices a switch that gains the bot's creature
	// power for its attack as an idle one when an untapped opposing
	// creature that could block it kills it at its new toughness
	// (switch_pick.go, #10014). On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:SwitchReadsBlockers`.
	SwitchReadsBlockers bool
	// PriceOpponentGifts prices a "target opponent" pick that hands the
	// opponent something (a card, a token, life) as the gift it is, so it goes
	// to the seat it helps least, not as harm to the seat the bot fears most
	// (opponent_gifts.go, #7148). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-giftatthreat`.
	PriceOpponentGifts bool
	// PriceOwnPermanentPicks scores a fixed-count own_permanents pick
	// (a karoo's "return a land you control", Lotus Field's sacrifice)
	// by what each named permanent is worth to keep (#2680, puts.go):
	// the cheapest goes, a land priced by the mana it makes. Off (the
	// zero value) scores every answer 0 and the enumerator's order
	// decides.
	PriceOwnPermanentPicks bool
	// PriceModePicks scores a mode_pick answer (a modal trigger's "choose
	// one" or "choose up to N") by what its bullets do for the bot (#4674,
	// mode_pick.go): each bullet's declared purpose and its best legal
	// target, so an "up to" prompt takes the bullets that help and none
	// when every bullet hurts. Off (the zero value) scores every answer 0
	// and the enumerator's first, on an "up to" prompt none, is taken.
	PriceModePicks bool
	// VoteByResult prices the last ballot of an open vote over
	// permanents (Council's Judgment) by what the result removes: every
	// option with the most votes or tied for most, the bot's own counted
	// against it (vote_result.go, #7026). On in DefaultConfig.
	VoteByResult bool
	// PriceTriggerTargets prices the target of one of the bot's own
	// triggers by what the trigger's row declares it does to the pick,
	// as a cast's is (trigger_targets.go, #6679): Niv-Mizzet's 1 damage
	// at a creature it does not kill is no longer a removal. Off (the
	// baseline and the arena's `heuristic-notriggertargets`) prices it as
	// targetsValue does, every opposing permanent removed.
	PriceTriggerTargets bool
	// OwnSeatLast ranks the bot's own seat after every opponent in
	// TargetOrder, so a capped multi-clause enumeration extends each
	// first pick with an opponent, and the kill search drops a card's
	// option that damages the bot's own face when another reaches as far
	// without it (target_order.go, lethal_search.go, #6848): Arc Trail at a
	// creature and the bot itself. Off (the baseline and the arena's
	// `heuristic-ownseatfirst`) the bot's seat is ranked by its threat.
	OwnSeatLast bool
	// BeneficialOrdersOwnFirst ranks the bot's own permanents and its own
	// seat before every opponent's in the target order of a clause the
	// card declares Beneficial, so the enumerator's cap keeps the picks
	// that help the bot (target_order.go, #7854: every offer of Rootcast
	// Apprenticeship's counters was at an opponent's creature). On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:BeneficialOrdersOwnFirst`.
	BeneficialOrdersOwnFirst bool
	// HelpfulModesOrderOwnFirst does the same for a modal cast's clause
	// whose bullet only gives its player something (legal.TargetCandidate.
	// Helps, bot281): Prismari Command's Treasure, a Command's "target
	// player draws". Every capped offer of Prismari Command's Treasure
	// went to an opponent. On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:HelpfulModesOrderOwnFirst`.
	HelpfulModesOrderOwnFirst bool
	// ModeDamageOrdersKills ranks, in the target order of a modal cast's
	// damage bullet (legal.TargetCandidate.Damage, bot281), an opponent's
	// creature the damage kills ahead of every player but one it kills,
	// so the enumerator's cap keeps the kills: every "deals 2 damage to
	// any target" of Kolaghan's and Prismari Command was offered at a
	// face. On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:ModeDamageOrdersKills`.
	ModeDamageOrdersKills bool
	// ModeProxyByManaPaid prices a modal instant's or sorcery's extra
	// bullets bought with mana (entwine, escalate, spree) at the mana they
	// cost, when the bullets declare nothing the policy prices
	// (mode_paid_proxy.go, bot281): Promise of Power entwined for {4} more
	// kept the proxy of its printed {2}{B}{B}{B}, tied with each bullet
	// alone, and the tie cast "draw five" with nine lands up. Off (the
	// baseline and `heuristic-without:ModeProxyByManaPaid`) the printed
	// cost's proxy.
	ModeProxyByManaPaid bool
	// BeneficialClauseKeeps leaves a pick of the bot's own permanent in a
	// cast's clause the card declares Beneficial out of PriceOwnRemoval's
	// removal reading (beneficial_clause.go, #7818): Ruinous Intrusion's
	// "put X +1/+1 counters on target creature you control" read as exiling
	// its own Pantlaza, so its counters went on a 0/2 defender. Off (the
	// baseline and the arena's `heuristic-without:BeneficialClauseKeeps`)
	// such a pick is priced as removal when the card's purpose removes.
	BeneficialClauseKeeps bool
	// PriceBeneficialPicks prices a trigger's pick_target that declares
	// it helps what it picks (LegalTargetsView.Beneficial, #6572) by
	// whose permanent it is: the bot's own first, an opponent's below
	// nothing (beneficial_pick.go). Off, the arena's
	// `heuristic-nobeneficialpicks`, the pick is priced as any other and
	// an opponent's creature wins as a removal target. On in
	// DefaultConfig; off in BaselineConfig.
	PriceBeneficialPicks bool
	// BeneficialLandsSkipCreatures ranks the bot's own land that is also
	// a creature (Forest Dryad, Dryad Arbor) below its other lands on a
	// Beneficial pick whose clause picks a land and no creature (Omo,
	// Queen of Vesuva's everything counter, #7098): the counter is lost
	// when the creature dies. Off, the arena's `heuristic-landpickcreatures`,
	// a creature land's creature value breaks the tie in its favour, as
	// before. On in DefaultConfig; off in BaselineConfig.
	BeneficialLandsSkipCreatures bool
	// ModeBulletsReadText prices a modal trigger's bullet that declares
	// no purpose and no target by its printed text when every sentence is
	// a plain one: a Treasure, a draw, a creature token of a printed
	// size, "you gain/lose N life" (mode_bullet_text.go, #7306): Black
	// Market Connections' card and 3/2. Off (BaselineConfig and the
	// arena's `heuristic-modebulletsblind`) such a bullet is worth
	// nothing and the enumerator's first answer wins.
	ModeBulletsReadText bool
	// PriceBeneficialRows extends PriceBeneficialPicks to the bot's own
	// activations (#6715, beneficial_pick.go): a pick of an activated
	// row's Beneficial clause that helps an opponent, a permanent or a
	// player (Qarsi Revenant's Renew, Fertilid), is priced below nothing.
	// It also answers an option pick of "+X/+X or -X/-X" by whose
	// creature its subject is (pump_sign.go). Off, the arena's
	// `heuristic-nobeneficialrows`, both are priced as before. On in
	// DefaultConfig; off in BaselineConfig.
	PriceBeneficialRows bool
	// BeneficialSelfPick prices an activated row's Beneficial player pick
	// of the bot itself as beneficialPickValue does, +OwnPermanentTarget,
	// rather than with targetsValue's SelfTargetPenalty (#7898, #3615
	// data71, beneficial_pick.go): Fertilid's land search at itself was
	// priced 1.10 below the same search for an opponent, and never made.
	// Off (the baseline and `heuristic-without:BeneficialSelfPick`) the
	// pick pays the penalty.
	BeneficialSelfPick bool
	// PriceGifts charges a cast that promises a gift (CR 702.174) what
	// the gift gives its recipient, so the bot promises one only when
	// the promise buys more, and gives it to the opponent it helps least
	// (gift_price.go, #3615). Off, a gift was free and went to the first
	// opponent listed. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-nogiftprice`.
	PriceGifts bool
	// PricePlayerChoices answers a "choose a player / an opponent" whose
	// card says what it does to the seat chosen (control_purpose): a
	// harm goes to the opponent closest to winning, a benefit to the bot
	// or the opponent furthest from it (choose_player.go, #3615). Off,
	// every seat scored the same and the first offered was chosen. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noplayerchoices`.
	PricePlayerChoices bool
	// PriceDemonstrateOpponent gives demonstrate's "choose an opponent to
	// also copy the spell" to the weakest opponent by SeatEval.Strength
	// (demonstrate_pick.go, #8423). Off (the baseline and the arena's
	// `heuristic-without:PriceDemonstrateOpponent`) every opponent scores
	// the same and the first offered gets the copy.
	PriceDemonstrateOpponent bool
	// DeclineOwnLoss declines a "you may destroy target …" of the bot's own
	// aimed at its own permanent when the loss is more than the life it
	// gains (own_loss_prompt.go, #7617).
	DeclineOwnLoss bool
	// DeclineOwnFlicker declines a "you may exile target creature you
	// control, then return it" when the declared flicker costs the bot
	// more than it gives (own_flicker_prompt.go, #8223). Off (the
	// baseline and `heuristic-without:DeclineOwnFlicker`) it is always
	// taken.
	DeclineOwnFlicker bool
	// PriceTapOffers answers an opponent's "tap it, or I create a token"
	// by what the tap costs against the token (tap_offer.go, #7617).
	PriceTapOffers bool
	// DeclineHeadsUpAttackBars declines City Hall's "create two tapped
	// Treasure tokens? (you then can't attack the planar controller during
	// your next turn)" when the planar controller is the bot's only
	// living opponent and it has an attacker (attack_bar_offer.go,
	// #8331). Off (BaselineConfig and the arena's
	// `heuristic-without:DeclineHeadsUpAttackBars`) every such offer is
	// taken, as before.
	DeclineHeadsUpAttackBars bool
	// PlayerBulletHelpsPick prices a chosen mode's player pick that the
	// bullet helps (declared Beneficial, or "target player gains N life")
	// by the help (player_bullets.go, #7451): at the bot, the life it
	// gains; at another player, the same as a cost. Off (the baseline and
	// the arena's `heuristic-playerbulletdamage`) such a pick is priced as
	// damage at that player.
	PlayerBulletHelpsPick bool
	// CursePicksLastingSeat prices an Aura cast at a player (a Curse) by
	// the seat's leader premium and how much of a lasting life total it
	// has, not as damage at that player, and declines one at the bot
	// itself (curse_player.go, bot132). Off (the baseline and
	// `heuristic-without:CursePicksLastingSeat`), the pick is priced as
	// burn: the finishing bonus at a seat on 3.
	CursePicksLastingSeat bool
	// PactPicksWeakestSeat prices an Aura that draws cards for the player
	// it enchants as well as for the bot (Purpose.EnchantedPlayerDraws:
	// Tenuous Truce) by the bot's cards less that seat's share of the
	// opponents' threat, with no leader premium (pact_player.go, #9072).
	// Off (the baseline and `heuristic-without:PactPicksWeakestSeat`), it
	// is priced as a Curse and goes on the table leader.
	PactPicksWeakestSeat bool
	// GiftsPickWhoGains prices what a card gives a chosen player as a gift
	// where its text was read as harm (gift_to_player.go, #9157): life for
	// an X or for each creature, untapped basic lands, and an Aura that
	// gives its player upkeeps or draws go to the bot, and are held when
	// they give it nothing. A gift only an opponent may take goes, of the
	// seats it costs the bot the same at, to the least threat. Off (the
	// baseline and `heuristic-without:GiftsPickWhoGains`), the first kind
	// goes on the table leader and the second to the first such seat.
	GiftsPickWhoGains bool
	// DeclaredCursePicksLastingSeat extends CursePicksLastingSeat to a
	// Curse that declares its Aura purpose (Purpose.Aura harm: Curse of
	// the Pierced Heart, Tenuous Truce), whose player pick the
	// PriceAuraPurpose branch priced as damage again (aura_host.go,
	// #9050). Off (the baseline and
	// `heuristic-without:DeclaredCursePicksLastingSeat`), such a Curse
	// goes back to the seat closest to dying.
	DeclaredCursePicksLastingSeat bool
	// CurseSparesTeammate declines a Curse at the bot's teammate at a team
	// table as CursePicksLastingSeat declines one at the bot itself
	// (curse_team.go, #10040, data158: Curse of Opulence went on the
	// teammate at Two-Headed Giant, over both opponents). Off (the baseline
	// and `heuristic-without:CurseSparesTeammate`), the teammate is priced
	// as an opponent.
	CurseSparesTeammate bool
	// DestroyForTokenSparesTeammate, with TeamAware, prices a
	// destroy-for-a-token pick of the teammate's permanent (Terastodon's
	// Elephants) as the bot's own: the token less the permanent, since both
	// stay on one team (target_outcomes.go, #10313). Off (the baseline and
	// `heuristic-without:DestroyForTokenSparesTeammate`) it is priced as an
	// opponent's, as removal.
	DestroyForTokenSparesTeammate bool
	// OrderDamageReplacements answers a CR 616.1 replacement-order prompt
	// whose options all modify damage (double, triple, prevent half,
	// prevent N, prevent all) with the order that leaves the least damage
	// (replacement_order.go, #7460): the affected player, the bot, is the
	// one dealt it. Off (the baseline and the arena's
	// `heuristic-replacementlisted`) the listed order is taken.
	OrderDamageReplacements bool
	// PriceKeepOneOfEach prices a sweep that leaves each affected player
	// one permanent of each type (Liliana, Dreadhorde General's −9,
	// game.Sweep.KeepsOneOfEachType) by what it takes: every permanent
	// but each player's best of each type they control (keep_one.go,
	// #3615 judged37). Off (the baseline and the arena's
	// `heuristic-keeponeflat`) it is priced as any partial sweep, half
	// of every permanent its class holds.
	PriceKeepOneOfEach bool
	// PickCountsTargetsPermanents sends a "target opponent" pick whose X
	// is "the number of <subtype>s target opponent controls" to the
	// opponent with the most of them (counted_pick.go, #3615 judged41):
	// Carpet of Flowers at the seat with the Islands. Off (the baseline
	// and the arena's `heuristic-countpickflat`) the pick keeps the
	// ordinary target price.
	PickCountsTargetsPermanents bool
	// UndeclaredModePicks prices a pick of another player by a bullet that
	// declares nothing, on a modal row declared `value`, at nothing, and charges
	// such a bullet that sacrifices its own source in its words for the source
	// (mode_player_pick.go, #7421). Off (the baseline and the arena's
	// `heuristic-modepickdamage`) the pick is priced as damage at that player, and
	// Survivor's Med Kit's RadAway was sacrificed at the leader over a Stimpak
	// draw with no rad counter anywhere.
	UndeclaredModePicks bool
	// LowLifePicks makes the bot's own trigger, at Weights.DangerLife or
	// less, charge a target whose ward is paid by sacrificing a creature
	// for the life the opponents' death drains then take, and prefer the
	// creature whose attack is the next one that kills the bot
	// (low_life_picks.go, #7500). Off (the baseline and the arena's
	// `heuristic-lowlifepickblind`) the pick reads the target's body
	// alone.
	LowLifePicks bool
	// LowLifeSkipsTeammate, with LowLifePicks or a low-life wipe
	// (sweep_stops_kill.go), reads the next lethal attack at a team table
	// from the opponents alone (low_life_picks.go, #8653): the teammate's
	// seat attacks no one on the bot's team (CR 102.3), its creatures are
	// never the attack to stop, and under shared turns its untapped
	// creatures block beside the bot's (CR 805.10d). At a table with no
	// teams it changes nothing. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:LowLifeSkipsTeammate`,
	// where Overseer of the Damned's removal went at the teammate's
	// creature and was declined (data122, seed 12220505).
	LowLifeSkipsTeammate bool
	// PriceClashKeep prices the bot's own clash question, "where do you
	// put it?", as a scry of the revealed card (clash_value.go, data51):
	// the bottom is ScryKeep less the card's drawValue. Off, the arena's
	// `heuristic-clashtop`, every answer is unrecognised and the card is
	// always left on top. On in DefaultConfig; off in BaselineConfig.
	PriceClashKeep bool
	// PriceMutateOverUnder prices the bot's own mutate question, "put X
	// over or under Y?", by the printed body each answer leaves, and
	// charges Over a same-named legend the bot already controls
	// (mutate_pick.go, #8569). Off, the arena's
	// `heuristic-without:PriceMutateOverUnder`, both answers are
	// unrecognised and Over always wins. On in DefaultConfig; off in
	// BaselineConfig.
	PriceMutateOverUnder bool
	// PriceDefensePicks answers "secretly choose an opponent" on a card
	// that then answers that player's attack (Stalking Leonin, Guardian
	// Archon) with the biggest attacker the threat model reads
	// (defense_pick.go, #7553). Off (the baseline) the first opponent
	// offered is named.
	PriceDefensePicks bool
	// PickSkipsLeavingOwner prices a trigger's target at nothing when its
	// owner dies to the attackers the bot has declared
	// (leaving_picks.go, #7627). Off (the baseline) it keeps its price.
	PickSkipsLeavingOwner bool
	// DeclinePutForSpareDrop gives a land put from the hand no gain when
	// declining the put draws a card and this turn's land drops still play
	// every land in hand (put_spare_drop.go, #7656). Off, Hakbal's attack
	// put the bot's only land with its drop unused. Needs
	// PriceDeclineDraws. On in DefaultConfig; off in BaselineConfig.
	DeclinePutForSpareDrop bool
	// HelpfulCastSparesOpponents prices a spell's pick of another
	// player's creature through a statement that only helps it (a pump
	// or a survive shield, no remove) as a gift rather than removal, and
	// credits a cast whose every pick is another player's permanent,
	// that way or through a buff Aura, none of the card's own value
	// (helpful_cast_pick.go, #7713, judged52: Presumed Dead at an
	// opponent's creature in 24 of 24 casts, Gigantiform on an
	// opponent's Delighted Halfling). Off (the baseline and the arena's
	// `heuristic-without:HelpfulCastSparesOpponents`) Presumed Dead is
	// priced as removal at its pick.
	HelpfulCastSparesOpponents bool
	// CastReadsBeneficialClause extends it to a cast's pick in a clause
	// the card declares Beneficial (helpful_cast_pick.go, #9675): Travel
	// Preparations put its counters on two opposing creatures, priced as
	// removing both. Needs HelpfulCastSparesOpponents. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:CastReadsBeneficialClause`.
	CastReadsBeneficialClause bool
	// ChosenTypeKeepsMost answers the creature-type prompt of the bot's
	// own sweep that spares the chosen type (Kindred Dominance,
	// game.Sweep.SparesChosenType) with the type that keeps the most:
	// the bot's own creatures of it at what losing them costs, an
	// opponent's at minus their value (chosen_type_keep.go, #7756,
	// judged54: two Ornithopters kept and the commander destroyed). Off
	// (the baseline and the arena's
	// `heuristic-without:ChosenTypeKeepsMost`) the first type offered,
	// the bot's most common, is named.
	ChosenTypeKeepsMost bool
	// DeclineUpToPicks prices the no-target answer to a trigger's "up to
	// one target" at nothing, so the bot takes it when every candidate is
	// priced below nothing (decline_up_to.go, #7651). Off (the baseline
	// and the arena's `heuristic-without:DeclineUpToPicks`) the answer is
	// never taken and the bot picks the least bad candidate, as when the
	// move list did not offer it.
	DeclineUpToPicks bool
	// RiotPricesHaste answers riot's "a +1/+1 counter or haste" in the
	// bot's own turn before attackers by what each buys (riot_price.go,
	// #8306): haste only when this turn's attack with it is worth more
	// than the counters it would keep, or haste turns the team's swing
	// lethal. Off (the baseline and `heuristic-without:RiotPricesHaste`)
	// riot takes haste whenever the creature could attack: Grumgully,
	// Taurean Mauler and Gyre Sage took haste and stayed home.
	RiotPricesHaste bool
	// PricePhaseOutPicks prices a phase-out pick (Ripples of Potential,
	// Change of Plans; the `phase_out` destination) by what it saves: a
	// permanent an opposing attacker or stack item threatens is phased
	// out, and the rest are kept (phase_out_pick.go, #8313). Off (the
	// baseline and `heuristic-without:PricePhaseOutPicks`) "choose
	// nothing" wins at the flat score.
	PricePhaseOutPicks bool
	// BounceTriggerSparesOwn prices a bounce trigger's pick of the bot's
	// own or the teammate's permanent at what returning it to hand costs
	// (bounce_trigger_own.go, #9585): a token's worth, else its recast, its
	// counters and a turn of its attack; a cast whose enters bounce must
	// take one is charged the cheapest. On in DefaultConfig; off (the
	// baseline and `heuristic-without:BounceTriggerSparesOwn`) every own
	// pick is the flat OwnPermanentTarget and the first listed goes.
	BounceTriggerSparesOwn bool
	// DeclineOwnSpellCounter declines a "you may ... If you do, counter
	// target spell" trigger whose every target is the bot's own spell or
	// its teammate's (own_spell_counter_confirm.go, #10307): Ulamog's
	// Nullifier's copy under Ulalek can only target the original. Off (the
	// baseline and `heuristic-without:DeclineOwnSpellCounter`) the confirm
	// takes the offer.
	DeclineOwnSpellCounter bool
	// VoteSparesTeammate, with TeamAware, reads a player ballot at a team
	// table (Mob Verdict) by teams (vote_team.go, #9966): a seat on the
	// ballot controller's team reads the controller's hints, and a seat on
	// the other team never votes for its own teammate, whom the card's
	// hints rate as one more opponent of the controller. On in
	// DefaultConfig; off (the baseline and
	// `heuristic-without:VoteSparesTeammate`) every seat but the
	// controller reads ForOpponents, as at a free-for-all table.
	VoteSparesTeammate bool
}

// choiceDefaults sets the shipped values.
func choiceDefaults(c *ChoiceConfig) {
	c.PriceOwnPermanentPicks = true
	c.PriceModePicks = true
	// #7026: the last vote by the permanents its result removes.
	c.VoteByResult = true
	// #6679: a trigger's target by what its row declares.
	c.PriceTriggerTargets = true
	// #6848: the bot's own seat is no later pick's first choice.
	c.OwnSeatLast = true
	// #7854: a clause that helps its pick offers the bot's own first.
	c.BeneficialOrdersOwnFirst = true
	// bot281: so does a modal bullet that only gives its player something.
	c.HelpfulModesOrderOwnFirst = true
	// bot281: and a modal damage bullet offers the creatures it kills.
	c.ModeDamageOrdersKills = true
	// bot281: and extra bullets bought with mana are worth that mana.
	c.ModeProxyByManaPaid = true
	// #7818: a Beneficial clause's own pick is not removal.
	c.BeneficialClauseKeeps = true
	// #6572: a +1/+1 counter trigger goes on its own creature.
	c.PriceBeneficialPicks = true
	// #7098: a land pick goes to a land that is not also a creature.
	c.BeneficialLandsSkipCreatures = true
	// #7306: an undeclared mode bullet read from its text.
	c.ModeBulletsReadText = true
	// #6715: and an activation's, and Liliana's sign.
	c.PriceBeneficialRows = true
	c.BeneficialSelfPick = true
	// #3615: a promised gift costs what it gives, and goes to the
	// opponent it helps least.
	c.PriceGifts = true
	// #3615: a harm goes to the leader, a benefit to the weakest.
	c.PricePlayerChoices = true
	// #8423: demonstrate's copy goes to the weakest opponent.
	c.PriceDemonstrateOpponent = true
	// #7617: a yes is priced by what it costs the bot.
	c.DeclineOwnLoss = true
	// #8223: and so is a flicker's.
	c.DeclineOwnFlicker = true
	c.PriceTapOffers = true
	// #8331: and City Hall's Treasures are declined heads-up.
	c.DeclineHeadsUpAttackBars = true
	// #7629: no removal at what the bot's own spell already takes.
	c.OwnSpellTakesPick = true
	// #6719: a pick by what the trigger does, and an Aura on a land.
	c.PickByOutcome = true
	// #7295: a switch is priced by what it does to each creature.
	c.PriceSwitchPicks = true
	// #10014: and a second switch at the same creature undoes the first.
	c.SwitchReadsPending = true
	// #10014: and not into a blocker that kills it switched.
	c.SwitchReadsBlockers = true
	// #7148: a gift to a chosen opponent goes where it helps the bot's rivals
	// least and pays the bot most.
	c.PriceOpponentGifts = true
	// #7451: a modal bullet's helping player pick is priced as help.
	c.PlayerBulletHelpsPick = true
	// bot132: a Curse goes on a seat that keeps it.
	c.CursePicksLastingSeat = true
	// #9072: and a pact on the seat its cards help least.
	c.PactPicksWeakestSeat = true
	// #9157: a gift any player may take goes to the bot.
	c.GiftsPickWhoGains = true
	// #9050: and one that declares its Aura purpose.
	c.DeclaredCursePicksLastingSeat = true
	// #10040: and not on the teammate.
	c.CurseSparesTeammate = true
	// #10313: and no Terastodon at the teammate's permanent for an Elephant.
	c.DestroyForTokenSparesTeammate = true
	// #7460: damage replacements in the order that leaves the least.
	c.OrderDamageReplacements = true
	// judged37: a keep-one-of-each sweep takes all but the kept set.
	c.PriceKeepOneOfEach = true
	// judged41: Carpet of Flowers at the seat with the Islands.
	c.PickCountsTargetsPermanents = true
	// #7421: an undeclared bullet's player pick on a `value` row is no damage.
	c.UndeclaredModePicks = true
	// #7500: at 2 life the stun goes to the flier attacking next, not
	// to a ward that drains 2.
	c.LowLifePicks = true
	// #8653: at a team table the teammate's creatures don't attack us.
	c.LowLifeSkipsTeammate = true
	// data51: a clash's "where do you put it?" is priced as a scry.
	c.PriceClashKeep = true
	// #8569: mutate goes over or under by the body it leaves.
	c.PriceMutateOverUnder = true
	// #7553: Stalking Leonin names the biggest attacker.
	c.PriceDefensePicks = true
	c.PickSkipsLeavingOwner = true
	// #7656: draw, then play the land as the turn's drop.
	c.DeclinePutForSpareDrop = true
	// judged52: a pump or a buff Aura is not cast at an opponent's
	// creature.
	c.HelpfulCastSparesOpponents = true
	// #9675: nor is a spell whose clause says it helps what it picks.
	c.CastReadsBeneficialClause = true
	// judged54: Kindred Dominance names the type that keeps the most.
	c.ChosenTypeKeepsMost = true
	// #7651: "up to one target" is declined when every pick hurts.
	c.DeclineUpToPicks = true
	// #8306: riot's haste only for an attack worth the counter.
	c.RiotPricesHaste = true
	// #8313: Ripples of Potential phases out what is threatened.
	c.PricePhaseOutPicks = true
	c.BounceTriggerSparesOwn = true
	// #10307: no counter at our own spell.
	c.DeclineOwnSpellCounter = true
	// #9966: a team table's ballot is read by teams.
	c.VoteSparesTeammate = true
}

// choiceBaseline turns off what BaselineConfig leaves out.
func choiceBaseline(c *ChoiceConfig) {
	c.PriceOwnPermanentPicks = false
	// #4674: mode_pick answers.
	c.PriceModePicks = false
	c.VoteByResult = false
	c.VoteSparesTeammate = false
	c.PriceTriggerTargets = false
	c.OwnSeatLast = false
	c.BeneficialOrdersOwnFirst = false
	c.HelpfulModesOrderOwnFirst = false
	c.ModeDamageOrdersKills = false
	c.ModeProxyByManaPaid = false
	c.BeneficialClauseKeeps = false
	c.PriceBeneficialPicks = false
	c.BeneficialLandsSkipCreatures = false
	c.ModeBulletsReadText = false
	c.PriceBeneficialRows = false
	c.BeneficialSelfPick = false
	c.PriceGifts = false
	c.PricePlayerChoices = false
	c.PriceDemonstrateOpponent = false
	c.DeclineOwnLoss = false
	c.DeclineOwnFlicker = false
	c.PriceTapOffers = false
	c.DeclineHeadsUpAttackBars = false
	c.OwnSpellTakesPick = false
	c.PickByOutcome = false
	c.PriceSwitchPicks = false
	c.SwitchReadsPending = false
	c.SwitchReadsBlockers = false
	c.PriceOpponentGifts = false
	c.PlayerBulletHelpsPick = false
	c.CursePicksLastingSeat = false
	c.PactPicksWeakestSeat = false
	c.GiftsPickWhoGains = false
	c.DeclaredCursePicksLastingSeat = false
	c.CurseSparesTeammate = false
	c.DestroyForTokenSparesTeammate = false
	c.OrderDamageReplacements = false
	c.PriceKeepOneOfEach = false
	c.PickCountsTargetsPermanents = false
	c.UndeclaredModePicks = false
	c.LowLifePicks = false
	c.LowLifeSkipsTeammate = false
	c.PriceClashKeep = false
	c.PriceMutateOverUnder = false
	c.PriceDefensePicks = false
	c.PickSkipsLeavingOwner = false
	c.DeclinePutForSpareDrop = false
	c.HelpfulCastSparesOpponents = false
	c.CastReadsBeneficialClause = false
	c.ChosenTypeKeepsMost = false
	c.DeclineUpToPicks = false
	c.RiotPricesHaste = false
	c.PricePhaseOutPicks = false
	c.BounceTriggerSparesOwn = false
	c.DeclineOwnSpellCounter = false
}
