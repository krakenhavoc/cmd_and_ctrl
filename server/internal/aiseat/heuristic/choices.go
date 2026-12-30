package heuristic

import (
	"context"
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// choices.go answers the pending-choice windows. These are the
// windows a bot MUST answer — the engine refuses pass_priority while
// any choice is open — so unlike a priority window there is no
// "decline" here: one of the offered answers is going to happen.
//
// The choice's Kind comes off GameView.PendingChoices rather than
// being guessed from which payload fields are populated. That matters:
// "these card IDs" means discard the worst of them for one kind and
// take the best of them for another, and the sign is the whole
// decision.

// searchTakeBonus is what any non-empty answer to a library search is
// worth on top of its cards, so that taking something beats finding
// nothing (the empty answer scores zero). Small against cardValue's
// scale: it breaks the tie with "find nothing" and nothing else.
const searchTakeBonus = 0.01

// pending choice kinds, as they appear on the wire
// (game.PendingChoiceKind).
const (
	choiceDiscardFromHand     = "discard_from_hand"
	choiceRevealedHandPick    = "revealed_hand_pick"
	choiceMana                = "mana_pick"
	choiceManaForPlayer       = "mana_pick_for_player"
	choiceReplacementOrder    = "replacement_order"
	choiceOptionalReplacement = "optional_replacement"
	choiceDamageAssignment    = "damage_assignment"
	choiceTriggerPrompt       = "trigger_prompt"
	choicePayUnless           = "pay_unless"
	choiceTriggerOrder        = "trigger_order"
	choicePickTarget          = "pick_target"
	choiceSacrifice           = "sacrifice_choice"
	choiceScry                = "scry"
	choiceSurveil             = "surveil"
	choiceRevealPick          = "reveal_pick"
	choicePutInLibrary        = "put_in_library"
	choiceSearchLibrary       = "search_library"
	choiceEntryPayLife        = "entry_pay_life"
	choiceConfirm             = "confirm"
	choiceChooseCards         = "choose_cards"
	choiceUntapChoice         = "untap_choice"
	choiceEntryRevealFromHand = "entry_reveal_from_hand"
	choiceEntryDiscard        = "entry_discard_from_hand"
	choiceEntrySacrifice      = "entry_sacrifice"
	choiceEntryChoose         = "entry_choose_permanents"
	choiceEntryExileToGrave   = "entry_exile_to_graveyard"
	choiceEntryExileFromGrave = "entry_exile_from_graveyard"
	choiceEntryExileGraveHand = "entry_exile_from_graveyard_or_hand"
	choiceEntryCounterKind    = "entry_counter_kind"
	choiceColor               = "choose_color"
	choiceCoinCall            = "coin_call"
	choiceEntryController     = "entry_controller"
	choiceEntryReadAhead      = "entry_read_ahead"
	choiceEntryAttackTarget   = "entry_attack_target"
	choiceMayCast             = "may_cast"
	choiceChooseSource        = "choose_source"
	choiceCommanderReturn     = "commander_return"
	choicePayAmount           = "pay_amount"
	choiceAuraHost            = "aura_host"
	choiceOutsideCollection   = "outside_collection"
)

// valueTakenFromCollection scores one answer to an outside_collection
// prompt (ADR 0198): a card named from the card database comes into the
// bot's hand, so the answer is worth what valueTakenFromOutside says a
// sideboard card is worth — each named card's value plus the take floor.
// The cards are the prompt's suggestions (collection_options), matched by
// name. Declining scores zero, so a "you may" takes the best card rather
// than none, and an answer naming a card the view does not carry still
// scores the floor, never less than nothing.
func (st *state) valueTakenFromCollection(cfg Config, ch *protocol.PendingChoiceView, names []string) (float64, string) {
	if len(names) == 0 {
		return 0, "take nothing from outside the game"
	}
	byName := map[string]*protocol.CardView{}
	if ch != nil {
		for i := range ch.CollectionOptions {
			byName[ch.CollectionOptions[i].Name] = &ch.CollectionOptions[i]
		}
	}
	var v float64
	for _, n := range names {
		v += libraryTakeFloor
		if c := byName[n]; c != nil {
			v += st.cardValue(cfg, c)
		}
	}
	return v, "take the best card from outside the game"
}

// damageSourceThreat ranks a choose_source candidate (ADR 0107 §6
// decision 4): below zero for the bot's own, above every permanent for an
// opponent's spell on the stack, and otherwise an opponent's power. Its own
// sources are ranked by power among themselves, still below any
// opponent's, so a prompt that offers only the bot's own (Desperate
// Gambit's "a source you control", ADR 0108 §3) picks its hardest hitter.
func (st *state) damageSourceThreat(id string, c *protocol.CardView) float64 {
	if c == nil {
		return 0
	}
	if c.Controller == st.me {
		return -1 + float64(c.Power)/1000
	}
	if _, onStack := st.stack[id]; onStack {
		return 100 + float64(c.Power)
	}
	return 1 + float64(c.Power)
}

// decideChoice takes the highest-valued answer. Ties go to the lowest
// index, which is the enumerator's own preference order.
func (p *Policy) decideChoice(ctx context.Context, st *state, moves []legal.Move) aiseat.Decision {
	// #8103 (rock_removal_turns.go): the answer is a pick, not a hold.
	st.choiceWindow = true
	// #9703 (counter_host_memo.go): the answers share these reads.
	defer st.keepCounterHosts()()
	best, bestVal, bestReason := 0, 0.0, "first offered answer"
	for i := range moves {
		if i%16 == 0 && ctx.Err() != nil {
			break
		}
		v, reason := p.valueOfChoice(st, moves[i])
		if i == 0 || v > bestVal {
			best, bestVal, bestReason = i, v, reason
		}
	}
	return aiseat.Decision{Index: best, Reason: bestReason}
}

// valueOfChoice prices one answer to a pending choice.
func (p *Policy) valueOfChoice(st *state, m legal.Move) (float64, string) {
	v, reason := p.choiceValue(st, m)
	// #7627 (pick_adjust.go): what the pick really does.
	v, reason = p.adjustPick(st, m, v, reason)
	// #9776 (shuffle_known_top.go): an optional search's shuffle gives up
	// the known top card.
	v, reason = p.chargeShuffledTop(st, m, v, reason)
	// #7500 (low_life_picks.go): what the pick does to a low life.
	if adj, why := p.lowLifePickValue(st, m); adj != 0 {
		return v + adj, why
	}
	return v, reason
}

// choiceValue is valueOfChoice before the low-life price.
func (p *Policy) choiceValue(st *state, m legal.Move) (float64, string) {
	// The cleanup-step discard is its own action type, not a pending
	// choice: pitch whatever the bot wants least.
	if m.Type == legal.TypeDiscardSelection {
		// discard_order.go orders the hand by the same price, so the
		// subset scored highest here is offered first (#6592); with
		// CleanupPricesKeptHand each card is priced against the hand the
		// subset keeps (#8314, cleanup_kept_hand.go).
		v := -st.keptHandCost(p.cfg, decode[discardSelectionParams](m.Params).CardIDs)
		// #7242: what the discard gets the bot (discard_gains.go).
		v += p.discardGains(st, nil, decode[discardSelectionParams](m.Params).CardIDs)
		return v, "discard to hand size"
	}

	cp := decode[choiceParams](m.Params)
	ch := st.choices[cp.ChoiceID]
	kind := ""
	opts := map[string]*protocol.CardView{}
	if ch != nil {
		kind = ch.Kind
		for i := range ch.Options {
			opts[ch.Options[i].InstanceID] = &ch.Options[i]
		}
	}
	lookup := func(id string) *protocol.CardView {
		if c := opts[id]; c != nil {
			return c
		}
		if c := st.mine[id]; c != nil {
			return c
		}
		if c := st.bf[id]; c != nil {
			return c
		}
		return st.graveyard[id]
	}

	switch kind {
	case choiceOutsideCollection:
		return st.valueTakenFromCollection(p.cfg, ch, cp.CardNames)
	case choiceModePick:
		// #4674: what the chosen bullets do (mode_pick.go).
		return p.modePickValue(st, ch, cp.Modes)
	case choicePayAmount:
		return st.payAmountValue(ch, cp.Amount)
	case choiceEntryController:
		return st.entryControllerValue(ch, cp.OptionIndex)
	case choiceEntryReadAhead:
		return readAheadValue(cp.OptionIndex)
	case choiceEntryAttackTarget:
		if v, why, ok := p.entryAttackValue(st, ch, cp.OptionIndex); ok {
			return v, why
		}
		return st.entryAttackTargetValue(ch, cp.OptionIndex)
	case choiceEntryCounterKind:
		return entryCounterKindValue(ch, cp.OptionIndex)
	case choiceOptionPick:
		// data51: a clash's "top or bottom" (clash_value.go).
		if v, why, ok := p.clashKeepValue(st, ch, cp.OptionIndex); ok {
			return v, why
		}
		// #8569: mutate's "over or under" (mutate_pick.go).
		if v, why, ok := p.mutateOverUnderValue(st, ch, cp.OptionIndex); ok {
			return v, why
		}
		// #8112: "choose one of those rolls to ignore" (dice_ignore.go).
		if v, why, ok := st.diceIgnoreValue(p.cfg, ch, cp.OptionIndex); ok {
			return v, why
		}
		// #3615: the pick of a pile (piles.go).
		if v, why, ok := st.pilePickValue(p.cfg, ch, cp.OptionIndex); ok {
			return v, why
		}
		// ADR 0146: a ballot (vote.go).
		if v, why, ok := st.voteValue(p.cfg, ch, cp.OptionIndex); ok {
			return v, why
		}
		// #2854: options that cost mana (costed_options.go). An option
		// pick with none keeps the enumerator's first answer.
		if v, why, ok := costedOptionValue(ch, cp.OptionIndex); ok {
			return v, why
		}
		// #7442: "choose a nonbasic land type" for the bot's own lands
		// (land_type_pick.go).
		if v, why, ok := st.ownLandTypePickValue(p.cfg, ch, cp.OptionIndex); ok {
			return v, why
		}
		// #8336: High and Dry Black Market's modes and Two Streams
		// Facility's choice (planar_prompts.go).
		if v, why, ok := p.planarPromptValue(st, ch, cp.OptionIndex); ok {
			return v, why
		}
		// #6901: a Food or a Treasure (food_treasure.go).
		if p.cfg.FoodByLife {
			if v, why, ok := st.foodTreasureValue(ch, cp.OptionIndex, p.cfg.FoodReadsThreat); ok {
				return v, why
			}
		}
		// #3140: a villainous choice (villainous_choice.go).
		if v, why, ok := st.villainousValue(ch, cp.OptionIndex); ok {
			return v, why
		}
		// #7496: "sacrifice a land, or an opponent gains control of this
		// creature" (control_tax.go).
		if v, why, ok := p.controlTaxValue(st, ch, cp.OptionIndex); ok {
			return v, why
		}
		// ADR 0206: "choose left or right" (attack_direction.go).
		if v, why, ok := st.attackDirectionValue(ch, cp.OptionIndex); ok {
			return v, why
		}
		// ADR 0203: a venture's room choice (venture.go).
		if v, why, ok := st.ventureRoomValue(ch, cp.OptionIndex); ok {
			return v, why
		}
		// #7552: "what does it attack?" (entry_attack.go).
		if v, why, ok := p.entryAttackValue(st, ch, cp.OptionIndex); ok {
			return v, why
		}
		// #7553: a card that will answer the chosen player's attack
		// (defense_pick.go).
		if v, why, ok := p.defensePickValue(st, ch, cp.OptionIndex); ok {
			return v, why
		}
		// #8423: demonstrate's opponent copy (demonstrate_pick.go).
		if v, why, ok := p.demonstrateOpponentValue(st, ch, cp.OptionIndex); ok {
			return v, why
		}
		// #3615: "choose a player / an opponent" (choose_player.go).
		if v, why, ok := st.choosePlayerValue(p.cfg, ch, cp.OptionIndex); ok {
			return v, why
		}
		// #6715: "+X/+X or -X/-X" by whose creature it is (pump_sign.go).
		if v, why, ok := st.pumpSignValue(p.cfg, ch, cp.OptionIndex); ok {
			return v, why
		}
		// #7554: "gains your choice of" keywords (keyword_choice.go).
		if v, why, ok := p.keywordOptionValue(st, ch, cp.OptionIndex); ok {
			return v, why
		}
		// #6764: "tap or untap that permanent" by whose it is
		// (redirect_choices.go).
		if v, why, ok := st.tapOrUntapValue(p.cfg, ch, cp.OptionIndex); ok {
			return v, why
		}
		// #7952: "choose Believe or Doubt" by what each word turns on
		// (named_option.go).
		if v, why, ok := p.namedOptionValue(st, ch, cp.OptionIndex); ok {
			return v, why
		}
	case choiceCreatureType:
		// #7756: Kindred Dominance's type keeps the most
		// (chosen_type_keep.go).
		if v, why, ok := p.chosenTypeKeepValue(st, ch, cp.CreatureType); ok {
			return v, why
		}
	case choiceLegendRule:
		// data55: the legend rule's keep (legend_keep.go).
		if p.cfg.PriceLegendKeep {
			if v, ok := st.legendKeepValue(p.cfg, ch, cp.Target); ok {
				return v, "legend rule: keep the one worth the most"
			}
		}
	case choiceRetarget:
		// #6764: Deflecting Swat's new target (redirect_choices.go).
		if v, why, ok := st.retargetValue(p.cfg, ch, cp.Targets); ok {
			return v, why
		}
	case choiceEntryRiot:
		return p.riotValue(st, ch, cp.Apply)
	case choiceTurnSkipOrder:
		return turnSkipOrderValue(ch, cp.Apply)
	case choiceDamageAssignment:
		// #6901: the division that kills the blocker worth the most
		// (damage_kills.go).
		if p.cfg.DamageByKills {
			if v, ok := st.damageKillsValue(p.cfg, ch, m.Params); ok {
				return v, "damage assignment: kill the most"
			}
		}
		// The enumerator offers the canonical most-kills split first and
		// the other divisions after it (#3620). Equal values go to the
		// lowest index, so the bot keeps answering with the canonical one.
		return 1, "canonical damage assignment"

	case choiceMana, choiceManaForPlayer:
		// #6101: a mana_pick_for_player is another seat's Spectral
		// Searchlight asking this seat which colour it adds to its own
		// pool: the same question, scored the same way.
		//
		// #742: a one-pick-N-mana choice adds a different amount per
		// colour (Nyx Lotus's devotion). The amount leads, so four {G}
		// beats one {U} the hand wants; the hand's colour need only
		// breaks ties between equal amounts, which is every ordinary
		// pick (amount one).
		n := 1
		if ch != nil {
			if v, ok := ch.ColorAmounts[cp.Color]; ok {
				n = v
			}
		}
		need := colorSymbols(st.seatHand())
		return float64(n) + 0.1*float64(need[cp.Color]), "add {" + cp.Color + "}"

	case choiceColor:
		// #742 "choose a color", #780 "…for what?". Every one of the
		// five is legal (CR 105.4), so the answer turns entirely on
		// what the card does with it — and the card says, on the
		// prompt. One policy, one switch: colorChoiceValue below.
		purpose := ""
		if ch != nil {
			purpose = ch.ColorPurpose
		}
		// #7696: Selective Obliteration keeps only the chosen colour
		// (color_keep.go).
		if v, ok := p.colorKeepValue(st, ch, purpose, cp.Color); ok {
			return v, "keep " + cp.Color
		}
		if purpose == colorForProtection {
			// #6723: the colour that makes the attack lethal
			// (protection_evasion.go).
			if v := p.protectionKillColor(st, cp.Color); v > 0 {
				return v, "protect from " + cp.Color + " for the kill"
			}
		}
		if purpose == colorForProtection {
			// #7641: the opponent the protected creature is fighting
			// (protection_combat_color.go).
			if v, ok := st.protectionCombatColor(p.cfg, ch, cp.Color); ok {
				return v, "protect from " + cp.Color + " in combat"
			}
		}
		return st.colorChoiceValue(p.cfg, purpose, cp.Color)

	case choiceChooseSource:
		// ADR 0107 §6 decision 4: shield against the source most likely
		// to deal the damage — one an opponent controls, a spell on the
		// stack first (its damage is coming now), then the permanent
		// with the most power.
		var v float64
		for _, id := range cp.CardIDs {
			v += st.damageSourceThreat(id, lookup(id))
		}
		return v, "shield against the likeliest source"

	case choiceRedistributeLife:
		// #5537: the engine's suggested redistribution
		// (redistribute_life.go).
		return redistributeLifeValue(ch, cp.LifeFrom), "take the highest life total"

	case choiceProliferate:
		// #2525: the engine's suggested pick (proliferate.go).
		return p.proliferatePickValue(st, ch, cp.CardIDs), "proliferate what helps us and hurts them"

	case choiceEntryChoose:
		// ADR 0170: "as this enters, put a phylactery counter on an
		// artifact you control" (Phylactery Lich), "remove all counters
		// from any number of …" (Sin). The card's declaration knows
		// which answer serves the seat (its Suggest) and sends it as
		// choose_suggested, so the bot scores overlap with it exactly
		// as it does a proliferate.
		return proliferateValue(ch, cp.CardIDs), "the card's suggested permanents"

	case choiceRingBearer:
		// ADR 0114 §7: the creature that attacks hardest carries the
		// Ring (ring_bearer.go).
		var v float64
		for _, id := range cp.CardIDs {
			v += st.ringBearerValue(lookup(id))
		}
		return v, "the Ring to the hardest hitter"

	case choiceAuraHost:
		// #3158, CR 303.4f (aura_host.go).
		t := cp.Target
		if t == nil && len(cp.Targets) == 1 {
			t = &cp.Targets[0]
		}
		purpose := ""
		if ch != nil {
			purpose = ch.AuraPurpose
		}
		return st.auraHostValue(p.cfg, purpose, t)

	case choicePickTarget:
		targets := cp.Targets
		if cp.Target != nil {
			targets = append(append([]targetRef(nil), targets...), *cp.Target)
		}
		// #9464, #9477 (bounce_price.go): the picks it returns to hand.
		defer p.markTriggerBounces(st, ch, targets)()
		// #7651: "up to one target" answered with none (decline_up_to.go).
		if v, why, ok := p.noTargetValue(ch, targets); ok {
			return v, why
		}
		// A target the bot already picked for this prompt optionalLoopCap
		// times this turn is a loop it has to stop itself (target_loop.go).
		if p.targetLoopSpent(st, ch, targets) {
			return loopPickPrice, "pick target: stop the loop, picked too often this turn"
		}
		// #7025 (spread_triggers.go): a pick one of the bot's own items
		// already takes is worth nothing more.
		if rest, n := p.dropOwnRepeatedPicks(st, ch, targets); n > 0 {
			return p.repeatedPicksValue(st, m, rest, n)
		}
		// #2055: the bot is choosing a target of somebody else's spell
		// or ability ("of an opponent's choice").
		if ch != nil && ch.PickTarget != nil && ch.PickTarget.ChosenFor != "" && ch.PickTarget.ChosenFor != st.me {
			return st.opponentsChoiceValue(p.cfg, ch.PickTarget.ChosenFor, targets), "choose for an opponent's effect"
		}
		// #4249: the bot picks for itself, but the clause hurts what it
		// picks (The Abyss on its controller's own upkeep). A permanent
		// of its own is then priced at what losing it costs, so it gives
		// up the least valuable instead of the first listed, and a legal
		// permanent of an opponent's, if there is one, still comes first.
		if ch != nil && ch.PickTarget != nil && ch.PickTarget.Harmful {
			// #6699: -1/-1 counters cost what they take (shrink_picks.go).
			if v, ok := p.shrinkPickValue(st, ch, targets); ok {
				return v, "pick the creature the counters cost least"
			}
			return st.opponentsChoiceValue(p.cfg, st.me, targets), "pick the permanent to lose"
		}
		// #8029: a modal trigger's flicker bullet, by what the flicker
		// does to its pick (mode_flicker.go).
		if v, ok := p.modeFlickerTargetValue(st, ch, targets); ok {
			return v, "pick target: the creature worth flickering"
		}
		// #8113: a clause that doubles the counters on its picks, by the
		// counters there (double_counter_pick.go).
		if v, ok := p.doubleCounterPickValue(st, ch, targets); ok {
			return v, "pick target: where doubling the counters adds the most"
		}
		// #7577: a trigger that exiles its own source before it returns
		// the pick gets nothing back for the source (self_exile_pick.go).
		if v, ok := p.selfExilePickValue(st, ch, targets); ok {
			return v, "pick target: not the card the trigger exiles"
		}
		// #7627: Athreos's coin counter, by the card it can bring back
		// (coin_pick.go).
		if v, ok := p.coinPickValue(st, ch, targets); ok {
			return v, "pick target: a creature the coin can bring back"
		}
		// #7099: a copy's new target, by what the copied spell does to
		// it (copy_retarget.go).
		if v, ok := p.copyRetargetValue(st, ch, targets); ok {
			return v, "pick target: where the copy does something"
		}
		// #6896: an opposing permanent whose ward the bot cannot pay
		// counters the ability, so its pick is no pick (ward_targets.go).
		if p.cfg.PriceUnpaidWard {
			targets = st.dropUnpaidWard(targets, p.cfg.FaceDownWard)
			// #10224 (ward_trigger_answer.go): nor one whose ward's life
			// the confirm would then decline.
			targets = p.dropDeclinedWard(st, ch, targets)
			// A suspect or goad by the whole body it turns away.
			if ch != nil && ch.PickTarget != nil && !ch.PickTarget.Beneficial && goadsPick(st.ownPickText(ch)) {
				text := st.ownPickText(ch)
				return st.goadTargetsValue(p.cfg, targets, goadOnlyPick(text), suspectsPick(text), cantBlockRider(text)), "pick target: goad the biggest body"
			}
		}
		// #7380: a counter that takes its pick to the power the same
		// trigger then checks (Fight Rigging's 7, power_unlock.go).
		if v, ok := p.powerUnlockPickValue(st, ch, targets); ok {
			return v, "pick target: the counter reaches the power check"
		}
		// #7618: a +1/+1 counter pick, by what the counters do on each of
		// its creatures (counter_hosts.go).
		if v, ok := p.counterHostPickValue(st, ch, targets); ok {
			return v, "pick target: where the counters do the most"
		}
		// #6572: the clause helps what it picks (Bristly Bill's +1/+1
		// counter), so it goes to the bot's own permanent
		// (beneficial_pick.go).
		// #7098: a +1/+1 counter clause declared neither way is read
		// from its wording (counter_picks.go).
		if p.cfg.PriceBeneficialPicks && ch != nil && ch.PickTarget != nil && (ch.PickTarget.Beneficial || st.undeclaredCounterPick(p.cfg, ch)) {
			// #7822: a copy clause declared Beneficial (Satya's token
			// copy, Sunfrill Imitator) keeps judged22's copy pricing.
			if v, ok := p.tokenCopyPickValue(st, ch, targets); ok {
				return v, "pick target: the copy worth the most"
			}
			return st.beneficialPickValueText(p.cfg, targets, p.beneficialRepeats(st, ch.Source), st.ownPickText(ch), p.cfg.PriceOwnPickGain, landOnlyPick(p.cfg, ch)), "pick target: give it to our own"
		}
		// #7295: a power and toughness switch, by what it does to each
		// creature (switch_pick.go).
		if v, ok := p.switchPickValue(st, ch, targets); ok {
			return v, "pick target: what the switch does"
		}
		// #6699: a destroy does nothing to an indestructible permanent
		// (destroy_targets.go).
		// Its own permanent is lost to it, priced as a Harmful pick is.
		if p.cfg.PriceDestroyIndestructible && st.pickDestroysOnly(p.cfg, ch) {
			// #8643 (team_trigger_losses.go): and the teammate's.
			rest, own := st.splitOwn(st.dropIndestructible(targets), func(c *protocol.CardView) bool { return p.ownOrMateCard(st, c) })
			if len(own) > 0 {
				v, ok := p.triggerTargetValue(st, ch, rest)
				if !ok {
					v = st.targetsValue(p.cfg, rest)
				}
				return v + st.opponentsChoiceValue(p.cfg, st.me, own) - p.destroyRowKeptWaste(st, rest), "pick target: a destroy loses our own"
			}
			targets = rest
		}
		// #8669: and what its pick's controller keeps (destroy_rows_kept.go).
		if st.pickDestroysOnly(p.cfg, ch) {
			if waste := p.destroyRowKeptWaste(st, targets); waste > 0 {
				v, ok := p.triggerTargetValue(st, ch, targets)
				if !ok {
					v = st.targetsValue(p.cfg, targets)
				}
				return v - waste, "pick target: a destroy its controller keeps the creature from"
			}
		}
		// #8643 (team_trigger_losses.go): an exile trigger's pick of the
		// bot's own or the teammate's permanent is lost.
		if v, ok := p.exileTriggerOwnValue(st, ch, targets); ok {
			return v, "pick target: an exile loses our own"
		}
		// #9585 (bounce_trigger_own.go): a bounce trigger's pick of the
		// bot's own permanent costs its recast.
		if v, ok := p.bounceTriggerOwnValue(st, ch, targets); ok {
			return v, "pick target: a bounce costs our own its recast"
		}
		// #7099: a stun at a creature already tapped and stunned does
		// nothing (stun_picks.go).
		if st.pickStunsOnly(p.cfg, ch) {
			targets = st.dropStunned(targets)
			// data55: a stun on the bot's own creature is a loss.
			var ownLoss float64
			if p.cfg.StunSparesOwn {
				targets, ownLoss = st.splitOwnStuns(targets, func(c *protocol.CardView) bool { return p.ownOrMateCard(st, c) })
			}
			if st.ownStunLock() {
				return st.lockedStunValue(p.cfg, targets) - ownLoss, "pick target: lock it under the stun lock"
			}
			if ownLoss > 0 {
				return st.targetsValue(p.cfg, targets) - ownLoss, "pick target: a stun on our own"
			}
		}
		// #6968: a tap is worth what it stops (tap_targets.go).
		if p.cfg.PriceTapPicks && st.pickTapsOnly(ch) && !p.triggerTaps(st, ch) {
			rest, picks := st.splitTapPicks(targets)
			return st.targetsValue(p.cfg, rest) + p.tapPicksValue(st, picks), "pick target: what the tap stops"
		}
		// judged41: an X that counts what the target opponent controls
		// (Carpet of Flowers' Islands, counted_pick.go).
		if v, why, ok := p.countedPickValue(st, ch, targets); ok {
			return v, why
		}
		// #7472: an undeclared "target player draws" goes to the bot
		// (draw_pick.go).
		if v, why, ok := p.drawPickValue(st, ch, targets); ok {
			return v, why
		}
		// #7148: Oblivion Sower's lands in exile and a self-mill deck's
		// own mill (player_picks.go).
		if v, why, ok := p.playerPickValue(st, ch, targets); ok {
			return v, why
		}
		// #7629: an edict, by what the player gives up (edict_pick.go).
		if v, ok := p.edictPickValue(st, ch, targets); ok {
			return v, "pick target: the edict that takes the most"
		}
		// #7148: a card, a token or life given to a chosen opponent
		// (opponent_gifts.go).
		if v, ok := p.opponentGiftValue(st, ch, targets); ok {
			return v, "pick target: the gift where it helps the bot most"
		}
		// #7449: Foray of Orcs' reflexive damage is the amassed Army's
		// power (army_damage_pick.go).
		if v, ok := p.armyDamagePickValue(st, ch, targets); ok {
			return v, "pick target: what the Army's power kills"
		}
		// #6763: a fight, an undeclared ping, Terastodon, Druid Class
		// and Bojuka Bog, by what the label says happens to the pick
		// (target_outcomes.go).
		if v, why, ok := p.targetOutcomeValue(st, ch, targets); ok {
			return v + p.killMargin(st, ch, targets), why
		}
		// #6610: a drain trigger's target player is the opponent
		// closest to dead (death_drain.go).
		if v, ok := st.drainTargetValue(p.cfg, ch, targets); ok {
			return v, "drain the opponent closest to dead"
		}
		// #9418: "that much damage", by the amount the prompt carries
		// (trigger_damage.go).
		if v, ok := p.triggerDamageValue(st, ch, targets); ok {
			return v, "pick target: what that much damage does"
		}
		// #6610: a blocked team's reflected damage goes at the seat it
		// finishes (reflected_damage.go).
		if v, ok := p.reflectTargetValue(st, ch, targets); ok {
			return v, "pick target: the reflected damage finishes the seat"
		}
		// #6626: a divided damage share is worth its target only where it
		// kills (keep_answers.go).
		if v, ok := st.dividedDamageValue(p.cfg, ch, targets, cp.Distribution); ok {
			return v, "pick target: divided damage where it kills"
		}
		// #6679: the bot's own trigger, by what its row declares it does
		// to the pick (trigger_targets.go).
		if v, ok := p.triggerTargetValue(st, ch, targets); ok {
			return v + p.killMargin(st, ch, targets), "pick target: what the trigger does to it"
		}
		// #7629: and by the damage it deals when its source has left the
		// battlefield (departed_source.go).
		if v, ok := p.departedDamageValue(st, ch, targets); ok {
			return v, "pick target: what the damage does"
		}
		// #3615 judged22: a token copy of one of its own permanents copies
		// the one whose copies are worth the most (copy_pick.go).
		if v, ok := p.tokenCopyPickValue(st, ch, targets); ok {
			return v, "pick target: the copy worth the most"
		}
		// #7256: a token copy of another player's permanent is worth the
		// copies the bot keeps (copy_opposing_pick.go).
		if v, ok := p.opposingCopyPickValue(st, ch, targets); ok {
			return v, "pick target: the copies it keeps"
		}
		// #7205: an Equipment's own trigger attaches it where its grant
		// adds the most (attach_pick.go).
		if v, ok := p.attachPickValue(st, ch, targets); ok {
			return v, "pick target: the attachment's best host"
		}
		// #6895: a pick among its own creatures goes where the effect
		// adds the most (own_pick_gain.go).
		if v, ok := p.ownPickValue(st, ch, targets); ok {
			return v, "pick target: where it adds the most"
		}
		// #6719 (pick_by_outcome.go): and the attack it opens.
		// #10273 (emperor_harm_pick.go): a forced harm on its own team
		// spares the emperor.
		return st.targetsValue(p.cfg, targets) + p.pickOpensKill(st, ch, targets) + p.emperorHarmTiebreak(st, targets), "pick target"

	case choiceSacrifice:
		var v float64
		for _, id := range cp.CardIDs {
			if c := lookup(id); c != nil {
				// #3615: what giving it up for good costs
				// (sacrifice_loss.go).
				v -= st.sacrificeLoss(p.cfg, c)
				// #7496: and a land's colours, as a karoo's return
				// prices them (land_give_up.go).
				v -= p.landGiveUpColors(st, c)
			}
		}
		// #7401: what an engine makes goes with it (sacrifice_engine.go).
		if p.cfg.SacrificeKeepsEngines {
			gone := make(map[string]bool, len(cp.CardIDs))
			for _, id := range cp.CardIDs {
				gone[id] = true
			}
			for _, id := range cp.CardIDs {
				v -= p.engineLoss(st, lookup(id), gone)
			}
		}
		// #9261: the last free outlet, the deaths it would still feed
		// (last_outlet.go).
		v -= p.edictOutletKeep(st, cp.CardIDs)
		// #9296: a death payoff, the deaths it would still drain for
		// (edict_payoff_keep.go).
		v -= p.edictPayoffKeep(st, cp.CardIDs)
		// #7241: the death payoffs it keeps fire (sacrifice_pick.go).
		v += p.sacrificePickPayoffs(st, cp.CardIDs)
		// #7804: and what the asking trigger pays for this one
		// (sacrifice_power_payoff.go).
		v += p.sacrificeChoicePayoff(st, ch, cp.CardIDs)
		return v, "sacrifice the least"

	case choiceSearchLibrary:
		// #4134: the two answers that are not a pick, on the question an
		// optional search asks before it looks. "Don't search" skips the
		// shuffle, which a bot has no use for, so it scores below "find
		// nothing" (zero) and below any take; "search" beats it, and the
		// take follows on the prompt that then reveals the list.
		if cp.Apply != nil {
			if *cp.Apply {
				return searchTakeBonus, "search: begin the search"
			}
			return -searchTakeBonus, "search: decline (nothing to gain by skipping)"
		}
		// #4519: the zone question of an and/or search, asked before any
		// candidate is shown. The seat cannot see what is where, and a
		// missed zone is a missed card, so it searches every zone offered:
		// the library's shuffle costs it nothing. One zone scores below,
		// and on a three-zone prompt (#5408) all three score highest.
		if len(cp.SearchZones) > 0 {
			return searchTakeBonus * float64(len(cp.SearchZones)), "search: every zone on offer"
		}
		var v float64
		var plan *graveyardPlan
		// #8068 (tutor_hand.go): a tutor to hand or top prices its pick
		// as a card in hand.
		byHand := st.tutorPicksByHand(p.cfg, ch)
		answers := 0
		// #8412 (search_pick_sources.go): each land counts the ones
		// before it in the pick as sources.
		defer st.endSearchPick()
		for _, id := range cp.CardIDs {
			c := lookup(id)
			st.searchPickNext(p.cfg, len(cp.CardIDs), c)
			// #8079 (enters_land_tokens.go): the tokens its enters effect
			// makes, one for each land the bot controls.
			v += p.searchLandTokensValue(st, ch, c)
			// #8111 (search_enters_purpose.go): and its other declared
			// enters purposes (Old One Eye's Tyranid).
			v += p.searchEntersValue(st, ch, c)
			if byHand {
				// #8528 (tutor_reanimation.go): a reanimation spell is
				// worth the creature it would return.
				v += max(st.tutorHandValue(p.cfg, ch, c, &answers), p.tutorReanimationValue(st, c))
				continue
			}
			if p.cfg.PriceGraveyardSearch && p.cfg.GraveyardPickByUse && intoYourGraveyard(ch) {
				// #7566 (graveyard_pick.go): what it does once it is there.
				if plan == nil {
					pl := p.graveyardPlanOf(st, ch)
					plan = &pl
				}
				v += st.graveyardPickValue(p.cfg, *plan, c)
				continue
			}
			if p.cfg.PriceGraveyardSearch && intoYourGraveyard(ch) {
				// #7147 (library_pick.go): Entomb.
				v += st.graveyardSearchValue(p.cfg, c)
				continue
			}
			// #6634: and how a land enters (search_entry.go).
			// #7249: and the mana a computed row adds (a Tron piece),
			// #7612: with what it adds to the others (land_worth.go).
			// #7411: and what the board needs (tutor_board.go).
			// #7224: and the landfall it sets off after it enters (search_landfall.go).
			// #7317: and the enter triggers it and its tokens fire (search_enter_payoff.go).
			v += st.tutorBoardValue(p.cfg, c, st.searchValue(p.cfg, c), false) + p.searchEntryValue(st, c, ch) + p.searchLandfallValue(st, ch, c) + st.bounceLandDrop(p.cfg, ch, c) + p.landExtraMana(st, c) + p.searchEnterPayoffs(st, ch, c)
		}
		// #3053: a search for a stated quality may find nothing even
		// against one match, so "find nothing" is on the menu for every
		// tutor. It scores zero; a take must therefore never score at or
		// below it, or a card the bot values at nothing would be declined
		// for no reason. Taking is the default, and the best card is the
		// best take: a value below zero is lifted to zero first, then the
		// bonus is added, and two takes with positive values keep their
		// order.
		if len(cp.CardIDs) > 0 {
			v = max(v, 0) + searchTakeBonus
		}
		return v, "search: take the best"

	case choiceRevealPick:
		// #3615: an opponent's Fact or Fiction asks the bot to split
		// (piles.go). Any other reveal pick keeps the first answer.
		if v, why, ok := st.pileSplitValue(p.cfg, ch, cp.CardIDs); ok {
			return v, why
		}

	case choiceDiscardFromHand, choiceRevealedHandPick:
		// #2115: the variant pick (exile instead, "you may choose", a
		// graveyard card) is priced the same way. Choosing nothing is
		// worth zero, so the bot takes an opponent's best card and
		// declines to give up its own when it may.
		sign := 1.0
		reason := "take their best"
		if ch == nil || ch.FromPlayer == st.me {
			// The bot is discarding its own cards.
			sign, reason = -1.0, "pitch our worst"
		}
		var v float64
		// ADR 0153 §5: an opponent's spell or ability is making the bot
		// discard, so a card that does something when discarded that way
		// is priced by what it does (discard_by_opponent.go).
		forced := sign < 0 && st.opponentForcedDiscard(ch)
		for _, id := range cp.CardIDs {
			c := lookup(id)
			if sign > 0 {
				v += st.cardValue(p.cfg, c)
			} else {
				// The bot's own card: what keeping it is worth
				// (card_choices.go, #2691), against the hand the
				// answer keeps plus it (#9689, prompt_kept_hand.go).
				v -= st.namedKeepFromDiscard(p.cfg, c, cp.CardIDs)
			}
			if sign < 0 {
				// A discard the bot's own payoffs pay for
				// (discard_payoff.go).
				v += st.discardPayoff(p.cfg, c) + st.forcedDiscardCredit(p.cfg, c, forced) - st.answerDiscardCost(p.cfg, c) + st.discardBackCredit(p.cfg, c)
			}
		}
		if sign < 0 {
			v += p.discardGains(st, ch, cp.CardIDs)          // #7242
			v += p.graveyardCountDiscard(st, ch, cp.CardIDs) // #9163
		}
		return v, reason

	case choiceSurveil:
		// #3615: a surveil is a scry whose bottom is the graveyard
		// (surveil.go).
		if p.cfg.PriceSurveil {
			// #7331: the options say what their rows do. Only the
			// return of the card itself is read; the draw keeps its
			// price.
			plain := func(id string) *protocol.CardView { return withoutRows(lookup(id)) }
			// #9814 (look_lands_fill.go): and the lands it keeps on top.
			v := st.surveilValue(p.cfg, cp.Graveyard, plain, p.lookSurplus(st, ch, cp.Graveyard))
			if ch != nil {
				// #7331: and a creature a free return brings back
				// (binned_returns.go), or a card that returns itself
				// (binned_self_return.go).
				binned := make([]*protocol.CardView, len(cp.Graveyard))
				for i, id := range cp.Graveyard {
					binned[i] = lookup(id)
				}
				v += p.binnedCardsValue(st, ch.Source, binned)
				// #7331: and an engine the bot's cards rarely fire is
				// no draw to keep (rare_cast_engine.go).
				v += p.rareEngineLoss(st, binned)
				// #9162: nor is a late 1/1 (late_small_body.go).
				v += p.lateSmallBodies(st, binned)
				// #9163: and the count a creature of the bot's waits
				// for, which the binned cards close (graveyard_count.go).
				v += p.graveyardCountGain(st, binned)
			}
			// #9141: and the card the kept order draws next (scry_rank.go).
			v += p.scryTopValue(st, cp.TopOrder, lookup)
			return v, "surveil"
		}

	case choiceScry:
		// Bottom what the bot does not want. Everything not named in
		// Bottom stays on top in the order offered.
		var v float64
		// #9814 (look_lands_fill.go): and the lands it keeps on top.
		surplus := p.lookSurplus(st, ch, cp.Bottom)
		for _, id := range cp.Bottom {
			// #3615: priced as the next draw (scry_value.go).
			v += st.lookAwayValue(p.cfg, lookup(id), surplus)
		}
		// #9141: and the card the kept order draws next (scry_rank.go).
		v += p.scryTopValue(st, cp.TopOrder, lookup)
		return v, "scry"

	case choicePutInLibrary:
		// ADR 0088. Two things about an ordered placement matter to
		// the bot, and the order of a pile under a library is not
		// one of them:
		//   - the card left on top of its OWN library is its next
		//     draw, so the best of them should be first; and
		//   - on "top or bottom", what it buries: its own cards the
		//     way a scry does (ScryKeep is the indifference point),
		//     and every card an opponent owns, which is how a Hinder
		//     or an Aetherspouts is meant to be played.
		//
		// #1298's shapes need no branch of their own. An exact top count
		// (Cream of the Crop): every offered answer holds the same
		// number on top, so the two terms together rank them by the card
		// left there. A look at an opponent's library (Jace's +2) and a
		// counter (Hinder) are opponents' cards, which the bury term
		// already sends down.
		var v float64
		if len(cp.TopOrder) > 0 {
			if c := lookup(cp.TopOrder[0]); c != nil && c.Owner == st.me {
				if p.cfg.PriceFreeChoiceValue {
					// #6764: priced as the next draw, as a scry's top
					// card is (free_value.go), and at nothing when the
					// bot can't cast it and a land it needs is under it
					// (top_order.go).
					if !p.topStrandsLand(st, cp.TopOrder, lookup) {
						v += 0.1 * st.drawValue(p.cfg, c)
					}
				} else {
					v += 0.1 * st.cardValue(p.cfg, c)
				}
			} else if c != nil && p.cfg.OpponentTopWorst {
				// judged38: an opponent's next draw is their weakest
				// card (opp_library_top.go).
				v -= 0.1 * st.opponentTopCost(p.cfg, c)
			}
			// #7953: the second card is the one the bot's reveal and
			// drain takes after the next draw (reveal_drain_top.go).
			v += p.revealDrainOrderValue(st, cp.TopOrder, lookup)
		}
		for _, id := range cp.Bottom {
			if ch == nil || ch.Placement != "top_or_bottom" {
				break
			}
			c := lookup(id)
			if c != nil && c.Owner != "" && c.Owner != st.me {
				v += st.cardValue(p.cfg, c)
				continue
			}
			v += p.cfg.ScryKeep - st.cardValue(p.cfg, c)
		}
		return v, "order the library"

	case choiceLookAtTop:
		// #3615 data52: the best next draw on top (look_at_top.go).
		if v, ok := p.lookAtTopValue(st, cp.TopOrder, lookup); ok {
			return v, "order the top: the best draw first"
		}

	case choiceChooseCards:
		// The chained-choice card-set pick, and the one kind whose
		// candidates say what naming them costs.
		//
		// #798: when the candidates are cards in the bot's OWN hand,
		// naming one is giving it up. That is every effect discard
		// since #797 — Mind Rot's forced two, a loot's discard after
		// the draw, a rummage's discard before it — and it is Sylvan
		// Library's "name two of the cards you drew" as well, which
		// puts the named cards back unless the bot pays for them. So
		// score such an answer by what it KEEPS: the total cardValue
		// of the candidates it does not name. That is the same
		// valuation the cleanup-step discard, the scry and the search
		// already use, so "the worst card in hand" means one thing in
		// this package rather than two. It settles the count for free,
		// too — keeping a card is never worth less than nothing, so an
		// "up to two" prompt takes the smallest legal answer, and a
		// loot, whose count is fixed, has no count left to settle.
		//
		// #1831: when the candidates are cards in the bot's OWN
		// library, naming one is TAKING it — the opposite sign. See
		// valueTakenFromLibrary for the callers that make that true.
		//
		// Every other choose_cards keeps the flat score. Which cards a
		// bot WANTS to name there depends entirely on what the card
		// then does with them — a Ward sacrifice, a graveyard pick, a
		// reveal — and the wire carries nothing that would say which,
		// so the enumerator's order decides. What matters is that an
		// answer is always chosen: a seat owing a choice is offered
		// nothing else, and a policy with no opinion must still pick
		// (#544).
		// ADR 0187 §7: one player's leg of a per-object any-player offer
		// (Cleansing) is a choose_cards that names the lands it pays
		// for, not ones it gives up (any_player_each.go).
		if v, why, ok := st.anyPlayerEachValue(ch, cp.CardIDs, lookup); ok {
			return v, why
		}
		// #6764: Ugin's Mastery's free turn face up (free_face_up.go).
		if v, ok := p.faceUpGiftValue(st, ch, cp.CardIDs); ok {
			return v, "turn our own face up for free"
		}
		// #8336: Circus of the Sun's return for its power in cards
		// (planar_prompts.go).
		if v, ok := p.circusReturnValue(st, ch, cp.CardIDs); ok {
			return v, "return our flyers for their power in cards"
		}
		// #8402: Abdel Adrian's exile for Soldiers (abdel_exile.go).
		if v, ok := p.exileForSoldiersValue(st, ch, cp.CardIDs); ok {
			return v, "exile what a Soldier beats until Abdel leaves"
		}
		// #7365: Myr Battlesphere's tap X for X damage (tap_x_hit.go).
		if v, ok := p.tapXHitValue(st, ch, cp.CardIDs, lookup); ok {
			return v, "tap X for X damage"
		}
		// #3664: an edict's pick ("each player sacrifices a creature")
		// is a sacrifice, priced as the sacrifice_choice kind above
		// prices one: give up the least.
		if ch != nil && ch.ChooseDestination == chooseSacrifice && p.cfg.PriceEdictPicks {
			// #7615: read off the battlefield (sacrifice_board.go).
			v := -p.edictPickLoss(st, cp.CardIDs, lookup)
			// #9261: the last free outlet, the deaths it would still
			// feed (last_outlet.go).
			v -= p.edictOutletKeep(st, cp.CardIDs)
			// #9296: a death payoff, the deaths it would still drain
			// for (edict_payoff_keep.go).
			v -= p.edictPayoffKeep(st, cp.CardIDs)
			// #7241: the death payoffs it keeps fire (sacrifice_pick.go).
			v += p.sacrificePickPayoffs(st, cp.CardIDs)
			return v, "sacrifice the least"
		}
		// #8313: phase out what an opponent threatens (phase_out_pick.go).
		if v, ok := p.phaseOutPickValue(st, ch, cp.CardIDs); ok {
			return v, "phase out what is threatened"
		}
		// #4683: a blight's pick puts -1/-1 counters on the named
		// creature. Give them to the creature they cost least.
		if ch != nil && ch.ChooseDestination == chooseBlight {
			return st.blightPickValue(cp.CardIDs, lookup, st.blightCounters(p.cfg, ch)), "blight the creature it costs least"
		}
		// #3615: a free untap ("untap up to five lands") names the
		// bot's own lands (untap_pick.go).
		if ch != nil && ch.ChooseDestination == chooseUntap && p.cfg.PriceUntapPicks {
			return st.untapPickValue(cp.CardIDs, lookup) + p.untapForHandBonus(st, ch, cp.CardIDs), "untap our own lands"
		}
		// #7150: a populate copies the token whose copy is worth the most
		// (populate_new_token.go).
		if v, ok := p.populatePickValue(st, ch, cp.CardIDs); ok {
			return v, "populate the best token"
		}
		// #6764: a pick played for free (Evercoat Ursine,
		// free_play_pick.go).
		if v, ok := p.valuePlayFree(st, ch, cp.CardIDs); ok {
			return v, "play it for free"
		}
		// #6764: a pick that makes a token for the card it moves
		// (Currency Converter, convert_pick.go).
		if v, ok := p.valueConvertPick(st, ch, cp.CardIDs); ok {
			return v, "convert it into a token"
		}
		// #2680: a prompt that says the named card goes onto the
		// battlefield is not a discard (puts.go).
		if v, ok := p.valuePutOntoBattlefield(st, ch, cp.CardIDs); ok {
			return v, "put it onto the battlefield"
		}
		// #3615 judged21: an own exiled card put onto the battlefield
		// (Winter, Cynical Opportunist, exile_put.go).
		if v, ok := p.valueExilePut(st, ch, cp.CardIDs); ok {
			return v, "put the best exiled card onto the battlefield"
		}
		// ADR 0191: a pick over the bot's own sideboard brings the
		// named cards in from outside the game.
		if v, ok := st.valueTakenFromOutside(p.cfg, ch, cp.CardIDs); ok {
			return v, "take the best from outside the game"
		}
		// The London mulligan's bottom pick prices the hand it keeps as
		// a whole (opening_bottom.go).
		if v, ok := p.openingBottomValue(st, ch, cp.CardIDs); ok {
			return v, "bottom what the opening needs least"
		}
		// #7302: Sylvan Library's pick puts a card back or buys it, not a
		// discard (sylvan_pick.go).
		if v, ok := p.sylvanPickValue(st, ch, cp.CardIDs); ok {
			return v, "name what is cheapest to put back or pay for"
		}
		if v, ok := st.valueKeptInHand(p.cfg, ch, cp.CardIDs); ok {
			v += p.discardGains(st, ch, cp.CardIDs)          // #7242
			v += p.graveyardCountDiscard(st, ch, cp.CardIDs) // #9163
			// #7652: a land thrown to a loot that draws one more for it
			// (land_loot.go).
			v += p.landLootCredit(st, ch, cp.CardIDs)
			// #7953: the card a reveal-and-drain trigger takes
			// (reveal_drain_top.go).
			v += p.revealDrainPutBackValue(st, ch, cp.CardIDs)
			// #7074: a rummage's draws (rummage.go).
			if d := p.rummageDrawValue(st, ch, cp.CardIDs); d != 0 {
				return v + d, "discard the worst for the draws"
			}
			return v, "name the worst, keep the rest"
		}
		// #7294: a card exiled to be played this turn only
		// (impulse_pick.go).
		if v, ok := p.valueImpulsePick(st, ch, cp.CardIDs); ok {
			return v, "exile the best card it can play this turn"
		}
		// #7147: a hideaway hides the card it later plays for free
		// (hideaway_pick.go).
		if v, ok := p.valueHideawayPick(st, ch, cp.CardIDs); ok {
			return v, "hide the best free play"
		}
		if v, ok := st.valueTakenFromLibrary(p.cfg, ch, cp.CardIDs); ok {
			// #7612: a Tron piece by what it taps for (land_worth.go).
			// #7643's audit: and what the rest do in the graveyard
			// (look_bin.go).
			return v + p.takenLandsMana(st, ch, cp.CardIDs) + p.lookBinValue(st, ch, cp.CardIDs), "take the best from the library"
		}
		// #3615 judged21: Winter's exile pick, by the permanent it then
		// puts (exile_put.go).
		if v, ok := p.valueExileForPut(st, ch, cp.CardIDs); ok {
			// #7625: and what it leaves for the next one
			// (exile_next_put.go).
			return v + p.keptForNextPut(st, ch, cp.CardIDs), "exile the least that holds the best permanent"
		}
		if v, ok := st.valueTakenFromGraveyard(p.cfg, ch, cp.CardIDs); ok {
			// #7625: a land by the hand it joins (graveyard_land_take.go), less
			// what the card gives by staying (#7947).
			return v + p.graveyardLandTake(st, ch, cp.CardIDs) - p.recursionLeavesValue(st, cp.CardIDs), "take the best from the graveyard"
		}
		// #9046: a return from every player's graveyard onto the
		// battlefield (Necromantic Selection, graveyard_put_any.go).
		if v, ok := p.valuePutFromAnyGraveyard(st, ch, cp.CardIDs); ok {
			return v, "put the best body onto the battlefield"
		}
		return 0.5, "choose cards"

	case choiceUntapChoice:
		// #826, CR 502.3: "choose which of these untap." The one
		// card-set pick whose sign is unambiguous — a permanent the
		// bot names UNTAPS, so the answer is worth what it untaps.
		// Scored with permanentValue, the same valuation the sacrifice
		// branch uses with the opposite sign, so "the best permanent"
		// means one thing in this package rather than two.
		//
		// That settles the count for free as well: untapping is never
		// worth less than nothing, so under a Winter Orb cap the bot
		// takes a full legal set rather than a short one, and among
		// full sets it takes the most valuable. The enumerator has
		// already filtered to sets the engine accepts (the cap solver
		// is ChooseCardsPickLegalLocked), so this is a preference over
		// legal answers and never a filter.
		var v float64
		for _, id := range cp.CardIDs {
			if c := lookup(id); c != nil {
				v += st.permanentValue(c)
			}
		}
		return v, "untap the best"

	case choiceEntryRevealFromHand:
		// #1198, CR 614.1c: "as this land enters, you may reveal an
		// Island or Swamp card from your hand. If you don't, it
		// enters tapped."
		//
		// The one card-set pick whose answer is FREE. A revealed card
		// is not a spent card — nothing moves (CR 701.20b), the card
		// is still in hand when the land has finished entering — so
		// neither of the two valuations this package already has is
		// the right one: the choose_cards branch scores an answer by
		// what it KEEPS, because naming a card there gives it up, and
		// #1028's fuel pricer prices a card eaten by a cost. Through
		// either of those, "reveal nothing" wins and every reveal-land
		// in the deck enters tapped forever.
		//
		// So: naming any card is strictly better than naming none,
		// and the enumerator has already filtered to sets the engine
		// accepts. The count settles itself — one card is enough for
		// every printed member of the family, and the enumerator
		// offers the empty answer first, so a tie can never leave the
		// land tapped.
		//
		// The information given up is real and is deliberately not
		// priced: the table learns one card in this seat's hand.
		// Against an untapped land on curve that is the trade every
		// human takes, and pricing it would need an opponent model
		// this policy does not have (docs/bot.md).
		if len(cp.CardIDs) > 0 {
			return 1, "reveal, so it enters untapped"
		}
		return 0.5, "reveal nothing"

	case choiceEntryExileToGrave:
		// ADR 0170 amendment 2026-11-30, Ulamog's Despoiler: "you may put
		// two cards your opponents own from exile into their owners'
		// graveyards. If you do, it enters with four +1/+1 counters".
		// The cards are not ours and the counters are, so doing it beats
		// declining; any legal set is as good as another.
		if len(cp.CardIDs) > 0 {
			return 1, "put them into graveyards, so it enters bigger"
		}
		return 0.5, "leave exile alone"

	case choiceEntryExileFromGrave:
		// ADR 0170 amendment 2026-12-01, Frankenstein's Monster: "exile X
		// creature cards from your graveyard". Not a "may": the floor and
		// the ceiling are both X, so every offered answer exiles the same
		// number of cards and buys the same number of counters. Any legal
		// set is as good as another.
		return 1, "exile them, so it enters"

	case choiceEntryExileGraveHand:
		// S82 GAP12, Werewhat: "you may exile a creature card from your
		// graveyard or hand. If you do, that card becomes this creature's
		// back face". A back face is something for nothing (a card from
		// the hand is replaced by the draw), so any legal pick beats none.
		if len(cp.CardIDs) > 0 {
			return 1, "exile it, so it gets a back face"
		}
		return 0.5, "exile nothing"

	case choiceEntryDiscard:
		// ADR 0098, Mox Diamond: "you may discard a land card instead.
		// If you don't, put it into its owner's graveyard."
		//
		// The reveal's shape with the OPPOSITE sign on what is named:
		// a discarded card is spent. So among discards the seat names
		// its cheapest land (fuelValue, #1028 — the price of a card a
		// cost eats), and it discards rather than lose the permanent
		// unless the land is one it cannot spare: the only land card in
		// hand while it controls fewer than three lands. Declining is
		// the enumerator's AlwaysLegal answer, so either way the seat
		// has one.
		if len(cp.CardIDs) == 0 {
			return 0.5, "discard nothing: keep the land"
		}
		if st.onlyLandInHandAndShort(cp.CardIDs) {
			return 0.25, "discard: the only land in hand, and lands are short"
		}
		var fuel float64
		for _, id := range cp.CardIDs {
			fuel += p.fuelValue(st, id)
		}
		return 2 - fuel/(1+fuel), "discard the cheapest land"

	case choiceEntrySacrifice:
		if ch != nil && (ch.Devour > 0 || ch.DevourX) {
			// #2419: devour is a "may", any number, and each creature
			// sacrificed buys counters — see devour.go.
			return p.devourValue(st, ch, cp.CardIDs)
		}
		// ADR 0098 Decision 11, Heart of Yavimaya and Lotus Vale:
		// "sacrifice <N> instead" is not a "may", so every offered set
		// has the same size and the only question is which. Spend the
		// cheapest permanents, priced as the rest of the evaluation
		// prices them (fuelValue → permanentValue).
		var fuel float64
		for _, id := range cp.CardIDs {
			fuel += p.fuelValue(st, id)
		}
		return -fuel, "sacrifice the cheapest"

	case choiceConfirm:
		// The chained-choice two-way prompt. Both branches are always
		// legal — a confirm is a choice between two consequences, not
		// a payment the engine can refuse — so this is a preference
		// rather than a filter: take the accept branch, which is the
		// one the card's offer is for. A confirm whose accept branch
		// costs life is priced no better than any other life cost the
		// heuristic sees today (#507's flat-ActivateBase note), but
		// either answer clears the prompt, so the seat cannot stall.
		// #6764: explore keeps a card worth drawing (free_value.go).
		if v, ok := p.exploreBinValue(st, ch, cp.Apply != nil && *cp.Apply); ok {
			return v, "explore: bin only what we would not draw"
		}
		// #7530: Wheel of Potential's "exile your hand and draw N?"
		// (hand_swap.go).
		if v, why, ok := p.handSwapAnswer(st, ch, cp.Apply != nil && *cp.Apply); ok {
			return v, why
		}
		// #6920: Rhystic Study's "draw a card?" (may_draw.go).
		if v, why, ok := p.mayDrawAnswer(st, ch, cp.Apply != nil && *cp.Apply); ok {
			return v, why
		}
		// #8331: City Hall's Treasures, heads-up (attack_bar_offer.go).
		if v, why, ok := p.attackBarOfferAnswer(st, ch, cp.Apply != nil && *cp.Apply); ok {
			return v, why
		}
		// #7617: Charismatic Conqueror's "tap it?" (tap_offer.go).
		if v, why, ok := p.tapOfferAnswer(st, ch, cp.Apply != nil && *cp.Apply); ok {
			return v, why
		}
		// #10185: fabricate's Servos for a pending payoff (fabricate_payoff.go).
		if v, why, ok := p.fabricatePayoffAnswer(st, ch, cp.Apply != nil && *cp.Apply); ok {
			return v, why
		}
		// #7175: Cemetery Tampering's "mill three cards?" (self_mill.go).
		if v, why, ok := p.mayMillAnswer(st, ch, cp.Apply != nil && *cp.Apply); ok {
			return v, why
		}
		// #7410: Ponder's and Portent's shuffle (ordered_top_shuffle.go).
		if v, why, ok := p.orderedTopAnswer(st, ch, cp.Apply != nil && *cp.Apply); ok {
			return v, why
		}
		// #10307: a counter whose only target is our own spell
		// (own_spell_counter_confirm.go).
		if v, why, ok := p.ownSpellCounterAnswer(st, ch, cp.Apply != nil && *cp.Apply); ok {
			return v, why
		}
		if cp.Apply != nil && *cp.Apply {
			if ch != nil && ch.DeclineEndsLoop {
				// #2040: accepting would continue a loop the table is
				// already in (Channel Harm against Channel Harm). Two
				// seats that take every offer would ping-pong forever;
				// declining is how the ruling ends it.
				return 0.25, "confirm: decline, to end the loop"
			}
			// #9827 (ward_sacrifice_confirm.go): a sacrifice ward is paid
			// for what its answer does, at the cheapest that could pay it.
			if v, why, ok := p.wardSacrificeValue(st, ch, true); ok {
				return v, why
			}
			if m.Cost != nil {
				// survive1 (ward_survive.go): a ward's life paid below the
				// floor when the removal it guards keeps the bot alive.
				if v, why, ok := p.wardSurviveValue(st, ch, m.Cost.Life); ok {
					return v, why
				}
				// #7830 (ward_own_removal.go): a ward on the pick of the
				// bot's own removal, already cast, is paid for what the
				// removal does.
				if v, why, ok := p.wardOwnRemovalValue(st, ch, *m.Cost); ok {
					return v, why
				}
				// #9985 (life_keeps_shield.go): a kept card that is the
				// shield against the next, lethal attack.
				if v, why, ok := p.lifeKeepsShieldValue(st, ch, *m.Cost); ok {
					return v, why
				}
				// Same pricing the priority window uses (#547), reached
				// through a prompt instead of an activated ability:
				// Sylvan Library's "pay 4 life to keep it" is the same
				// question Griselbrand asks, and a bot at 4 life must
				// answer it the same way.
				c, refuse := p.costValue(st, nil, *m.Cost)
				if refuse {
					return suicideValue, "confirm: would pay its last life"
				}
				// #9036 (confirm_life_attack.go): at the life the next
				// attack leaves.
				c += p.confirmLifeAttack(st, m.Cost.Life)
				// #6713 (life_buys.go): a card kept past the hand size
				// is discarded at cleanup.
				if kv, ok := p.lifeBuysKeep(st, ch, *m.Cost, c); ok {
					return kv, "confirm: keep a card the hand has no room for"
				}
				// #7302 (sylvan_pick.go): nor is a land bought that the
				// bot cannot play this turn.
				if kv, ok := p.sylvanSpareLand(st, ch, *m.Cost, c); ok {
					return kv, "confirm: a land past this turn's land drops"
				}
				// #9039 (sylvan_keep.go): and any other card for what it is
				// worth a turn early.
				if kv, ok := p.sylvanKeepCard(st, ch, *m.Cost, c); ok {
					return kv, "confirm: keep the card for what it is worth"
				}
				return 1 + c, "confirm: take the offer"
			}
			return 1, "confirm: take the offer"
		}
		return 0.5, "confirm: decline"

	case choiceCoinCall:
		// Calls have no strategic content: the engine draws won/lost rather
		// than a face, so heads and tails have identical odds even across an
		// undo. Use the pending choice's crypto-random UUID bit, the same
		// answer Layer A uses. Stop is strategic and wins only once the card
		// declared a useful-win ceiling.
		if cp.Call == "stop" {
			if ch != nil && ch.AllowStop && ch.MaxUsefulWins > 0 && ch.Wins >= ch.MaxUsefulWins {
				return 3, "coin: stop at useful wins"
			}
			return 0, "coin: keep flipping"
		}
		if ch != nil && cp.Call == aiseat.CoinCall(ch.ID) {
			return 2, "coin: random call"
		}
		return 0, "coin: other call"

	case choiceOptionalReplacement:
		// #2390: every "may" replacement, audited in replacement.go —
		// dredge, unleash and CR 903.9b have rules of their own.
		return p.optionalReplacementValue(st, ch, cp.Apply)

	case choiceEntryPayLife:
		// #2390: a shockland pays only for mana it will spend.
		return p.entryPayLifeValue(st, m, cp.Apply)

	case choiceCopyTarget:
		// ADR 0160: the same prompt, asking whom to exchange text
		// boxes with (Deadpool, Trading Card).
		if ch != nil && ch.ExchangesText {
			return st.textExchangeValue(cp.CardIDs, lookup)
		}
		// #7260: among lands, the one worth most to the bot.
		if v, reason, ok := p.copyLandValue(st, ch, cp.CardIDs, lookup); ok {
			return v, reason
		}
		// #2390: "enter as a copy of" — the best permanent on offer.
		return st.copyTargetValue(cp.CardIDs, lookup)

	case choiceTriggerPrompt, choicePayUnless:
		// A "you may" the bot has said yes to optionalLoopCap times this
		// turn is a loop it has to stop itself (optional_loop.go).
		if kind == choiceTriggerPrompt && p.optionalLoopSpent(st, ch) {
			if cp.Apply != nil && *cp.Apply {
				return 0.25, "may: stop the loop, yes said too often this turn"
			}
			return 1, "may: decline, stop the loop"
		}
		// ADR 0197 §10 (#2731): a "you may" whose own ability says the
		// "yes" would not help on this board (Arni Brokenbrow's set
		// would not raise its base power) is declined.
		if kind == choiceTriggerPrompt && ch != nil && ch.NoGain {
			if cp.Apply != nil && *cp.Apply {
				return 0.25, "may: yes would not help now"
			}
			return 1, "may: decline, yes would not help"
		}
		// #7119: an imprint worth more than its replacement
		// (replaced_value.go).
		if kind == choiceTriggerPrompt && p.imprintDowngrade(st, ch) {
			if cp.Apply != nil && *cp.Apply {
				return 0.25, "may: the old imprint is worth more"
			}
			return 1, "may: keep the better imprint"
		}
		// #7242: "you may exile that card" of a discard the bot means to
		// reanimate (discard_gains.go).
		if kind == choiceTriggerPrompt && p.keepsDiscardToReturn(st, ch) {
			if cp.Apply != nil && *cp.Apply {
				return 0.25, "may: the discard is worth more returned"
			}
			return 1, "may: keep the discard to return it"
		}
		// #6763: "you may have it fight Grothama", by what the fight
		// does (fight_prompt.go).
		if kind == choiceTriggerPrompt {
			if decline, ok := p.fightPromptAnswer(st, ch); ok && decline {
				if cp.Apply != nil && *cp.Apply {
					return 0.25, "may: the fight loses the creature"
				}
				return 1, "may: decline a fight it loses"
			}
		}
		// #7617: a "may destroy" aimed at the bot's own permanent
		// (own_loss_prompt.go).
		if kind == choiceTriggerPrompt && p.declineOwnLoss(st, ch) {
			if cp.Apply != nil && *cp.Apply {
				return 0.25, "may: yes would lose our own permanent"
			}
			return 1, "may: decline, it is aimed at our own permanent"
		}
		// #8753: a cycle trigger's "may" aimed at the bot's own
		// (cycled_targets.go).
		if kind == choiceTriggerPrompt && p.declinesCycleTrigger(st, ch) {
			if cp.Apply != nil && *cp.Apply {
				return 0.25, "may: yes would cost more than it gives"
			}
			return 1, "may: decline, its target is better left alone"
		}
		// #8223: a "may flicker" that loses counters, an Aura or a token
		// for nothing (own_flicker_prompt.go).
		if kind == choiceTriggerPrompt && p.declineOwnFlicker(st, ch) {
			if cp.Apply != nil && *cp.Apply {
				return 0.25, "may: the flicker loses more than it gives"
			}
			return 1, "may: decline a flicker at a loss"
		}
		// #7709: a miracle reveal of a graveyard return with nothing in
		// the graveyard to return (own_graveyard_return.go).
		if kind == choiceTriggerPrompt && p.miracleRevealReturnsNothing(st, ch) {
			if cp.Apply != nil && *cp.Apply {
				return 0.25, "may: the miracle cast would return nothing"
			}
			return 1, "may: keep it, its graveyard holds nothing to return"
		}
		// #7301: an Equipment's "attach it to the creature that
		// entered" while it is on an attacker (equip_reattach.go).
		if kind == choiceTriggerPrompt && p.equipReattachDecline(st, ch) {
			if cp.Apply != nil && *cp.Apply {
				return 0.25, "may: keep the Equipment on the attacker"
			}
			return 1, "may: the Equipment stays on the attacker"
		}
		// ADR 0104 (owner decision 8): a "yes" that TRADES the source
		// for a spell — Perplexing Chimera — is taken only when the
		// spell is worth the creature: mana value 5 or more, or a
		// permanent spell, which the bot keeps as a permanent.
		// #6920: a "you may draw" under an opponent's draw punisher or
		// on a short library (may_draw.go).
		if kind == choiceTriggerPrompt {
			if v, why, ok := p.mayDrawAnswer(st, ch, cp.Apply != nil && *cp.Apply); ok {
				return v, why
			}
		}
		// #7175: an optional trigger's "you may mill" on a short library
		// (Titania, Nature's Force), as for a confirm (self_mill.go).
		if kind == choiceTriggerPrompt {
			if v, why, ok := p.mayMillAnswer(st, ch, cp.Apply != nil && *cp.Apply); ok {
				return v, why
			}
		}
		if kind == choiceTriggerPrompt && ch.TradeFor != "" {
			if !st.tradeIsWorthIt(ch.TradeFor) {
				if cp.Apply != nil && *cp.Apply {
					return 0.25, "trade: the spell is not worth the creature"
				}
				return 1, "trade: keep the creature"
			}
		}
		// ADR 0136's amendment of 2026-10-09: an opponent's tax that
		// would leave the turn plan's next member unpayable is weighed
		// against that member (tax.go).
		// ADR 0150 §6: an "unless any player pays" offer against the
		// bot's own effect is never paid; an opponent's is paid like
		// any tax, whoever is still to be asked (owner decision 7: no
		// free-riding).
		// Icy Prison's upkeep turns it round (HelpsController): paying
		// keeps the controller's permanent, so the controller pays and
		// an opponent never does.
		if kind == choicePayUnless && ch != nil && ch.AnyPlayerOffer != nil {
			o := ch.AnyPlayerOffer
			yes := cp.Apply != nil && *cp.Apply
			mine := o.Controller == st.me
			switch {
			case mine && !o.HelpsController:
				if yes {
					return 0.25, "any player: never pay against my own effect"
				}
				return 1, "any player: let my own effect happen"
			case !mine && o.HelpsController:
				if yes {
					return 0.25, "any player: never pay for an opponent"
				}
				return 1, "any player: let an opponent's permanent go"
			}
		}
		// ADR 0187 §7 (owner decision 3): a card exiled from the bot's
		// own graveyard is paid only against a creature that is fighting
		// the bot. Its price is then the cards it exiles (fuelValue,
		// below); out of that combat it is not worth a card.
		if kind == choicePayUnless && exilesFromMyGraveyard(ch) && !st.inCombatWithMe(ch.Source) {
			if cp.Apply != nil && *cp.Apply {
				return 0.25, "any player: that creature is not fighting me, keep the graveyard"
			}
			return 1, "any player: not my combat"
		}
		// #7049: a "you may pay" of the bot's own on a stack its own loop
		// has already filled (optional_loop.go).
		if kind == choicePayUnless && p.mayPayOnDeepStack(st, ch) {
			if cp.Apply != nil && *cp.Apply {
				return 0.25, "may pay: the stack is a loop's already, stop it"
			}
			return 1, "may pay: decline, stop the loop"
		}
		// #7425: "pay … to untap it?" while it is untapped
		// (untap_payment.go).
		if kind == choicePayUnless && p.idleUntapPayment(st, ch) {
			if cp.Apply != nil && *cp.Apply {
				return 0.25, "may pay: it is already untapped"
			}
			return 1, "may pay: decline, it is already untapped"
		}
		// #7532: Aurora Shifter's "pay {E}{E} to copy another
		// creature you control?" with nothing worth copying
		// (become_copy_payment.go).
		if kind == choicePayUnless && p.idleBecomeCopyPayment(st, ch) {
			if cp.Apply != nil && *cp.Apply {
				return 0.25, "may pay: no creature to copy is worth more than this one"
			}
			return 1, "may pay: decline, nothing worth copying"
		}
		// #9416: energy for a jump-start it can't use this turn
		// (idle_energy_payment.go).
		if kind == choicePayUnless && p.idleJumpStartPayment(st, ch) {
			if cp.Apply != nil && *cp.Apply {
				return 0.25, "may pay: no card it could cast with jump-start this turn"
			}
			return 1, "may pay: decline, no card to cast with jump-start this turn"
		}
		if kind == choicePayUnless {
			// #7617: "pay {2} to draw a card?" is no upkeep cost
			// (may_pay_draw.go).
			if decline, why, ok := p.upkeepDrawAnswer(st, ch); ok {
				yes := cp.Apply != nil && *cp.Apply
				if yes == decline {
					return 0.25, why
				}
				return 1, why
			}
			// #9579: the bot's own "pay {1} to draw?" between two of its
			// plan's casts, or with a held card's mana on an opponent's
			// turn (may_pay_draw.go).
			if decline, why, ok := p.ownDrawAgainstPlan(st, ch); ok {
				yes := cp.Apply != nil && *cp.Apply
				if yes == decline {
					return 0.25, why
				}
				return 1, why
			}
			if decline, why, ok := p.ownDrawAgainstHeld(st, ch); ok {
				yes := cp.Apply != nil && *cp.Apply
				if yes == decline {
					return 0.25, why
				}
				return 1, why
			}
			// #3615: Smothering Tithe in the bot's own draw step, before
			// any plan (tax_before_main.go).
			// #8300: Hellkite Charger's added combat
			// (extra_combat_payment.go).
			if decline, why, ok := p.extraCombatPayment(st, ch); ok {
				yes := cp.Apply != nil && *cp.Apply
				if yes == decline {
					return 0.25, why
				}
				return 1, why
			}
			// #6635: the bot's own upkeep cost (upkeep_cost.go).
			if decline, why, ok := p.ownUpkeepCost(st, ch); ok {
				yes := cp.Apply != nil && *cp.Apply
				if yes == decline {
					return 0.25, why
				}
				return 1, why
			}
			if decline, why, ok := p.taxBeforeMain(st, ch); ok {
				yes := cp.Apply != nil && *cp.Apply
				if yes == decline {
					return 0.25, why
				}
				return 1, why
			}
			// #7084: a tax that spends a held card's mana (held_spend.go).
			if decline, why, ok := p.taxAgainstHeld(st, ch); ok {
				yes := cp.Apply != nil && *cp.Apply
				if yes == decline {
					return 0.25, why
				}
				return 1, why
			}
			if decline, why, ok := p.taxAgainstPlan(st, ch); ok {
				yes := cp.Apply != nil && *cp.Apply
				if yes == decline {
					return 0.25, why
				}
				return 1, why
			}
			// #7617: a tax on the bot's own turn that spends its instant
			// removal's mana (tax_held_removal.go).
			if decline, why, ok := p.taxAgainstRemoval(st, ch); ok {
				yes := cp.Apply != nil && *cp.Apply
				if yes == decline {
					return 0.25, why
				}
				return 1, why
			}
			// #10246: the bot's own payment on its own turn, the same
			// way (own_payment_held.go).
			if decline, why, ok := p.ownPaymentAgainstRemoval(st, ch); ok {
				yes := cp.Apply != nil && *cp.Apply
				if yes == decline {
					return 0.25, why
				}
				return 1, why
			}
			// #6713: Mystic Remora's {4} for one card of an opponent's.
			if decline, why, ok := p.cardTax(st, ch); ok {
				yes := cp.Apply != nil && *cp.Apply
				if yes == decline {
					return 0.25, why
				}
				return 1, why
			}
		}
		// The enumerator only offers "pay" when the cost is payable,
		// and a trigger the bot controls is a trigger it wants. Say
		// yes, but not so emphatically that a targeted alternative
		// in the same window cannot outbid it.
		if cp.Apply != nil && *cp.Apply {
			// ADR 0187 §7: an either payment (Worms of the Earth) is
			// scored branch by branch (either_payment.go).
			if kind == choicePayUnless && ch != nil && len(ch.PayEither) > 0 {
				return p.eitherPaymentValue(st, ch, cp.PayOption, cp.CardIDs, lookup)
			}
			// ADR 0108 §5 decision 6: a payment that discards or
			// sacrifices is still paid, giving up the least valuable
			// cards. The tie-break stays above the decline's 0.5.
			if kind == choicePayUnless && ch != nil && ch.PayCards != nil && len(cp.CardIDs) > 0 {
				var loss float64
				for _, id := range cp.CardIDs {
					c := lookup(id)
					switch {
					case c == nil:
					case ch.PayCards.Action == "sacrifice":
						loss += st.permanentValue(c)
					case ch.PayCards.Action == "tap":
						// #1997: a tapped creature is lost only as an
						// attacker or blocker until it untaps, a small
						// share of what it is worth.
						loss += 0.1 * st.permanentValue(c)
					case ch.PayCards.Action == payActionMinusOneCounter:
						// #5746: one -1/-1 counter costs what a blight
						// of one costs: all a creature is worth when it
						// dies of it, else a point of toughness and
						// power, so it goes where it costs least.
						loss += st.blightCounterCost(c, 1)
					default:
						loss += st.cardValue(p.cfg, c)
					}
				}
				if loss < 0 {
					loss = 0
				}
				return 1 - 0.4*loss/(1+loss), "pay with the least valuable"
			}
			// ADR 0129 §7: an energy payment is still paid, priced at
			// Weights.Energy a counter. The tie-break stays above the
			// decline's 0.5, as a discard's does.
			if kind == choicePayUnless && ch != nil && ch.PayEnergy != nil {
				e := st.w.Energy * float64(*ch.PayEnergy)
				if e < 0 {
					e = 0
				}
				return 1 - 0.4*e/(1+e), "pay the energy"
			}
			// ADR 0150 §6: a life price (Dash Hopes' 5 life, Temporal
			// Extortion's half) or damage taken (Browbeat's 5) is
			// priced as Phyrexian life is: declined below the floor,
			// paid above it.
			if kind == choicePayUnless && ch != nil && (ch.PayLife != nil || ch.PayDamage != nil) {
				n := 0
				if ch.PayLife != nil {
					n = *ch.PayLife
				} else {
					n = *ch.PayDamage
				}
				if st.myLife()-n < st.lifeBar(phyrexianLifeFloor) {
					return phyrexianLifeDeclined, "the life would take it below the floor"
				}
				return 0.75, "pay with life"
			}
			// ADR 0131 §5: a mana payment that spends 2 life on a symbol
			// (a ward {B} under K'rrik, a printed {B/P}) is the Phyrexian
			// life a cast spends. It takes the cast's floor: declined
			// below it, and below the all-mana payment above it.
			// #6713: Ripples of Undeath's "pay {1} and 3 life", whose
			// life half rides only the question, takes the same floor.
			if n := p.promptLifeCost(ch); kind == choicePayUnless && n > 0 && st.myLife()-n < st.lifeBar(phyrexianLifeFloor) {
				return phyrexianLifeDeclined, "the life would take it below the floor"
			}
			if kind == choicePayUnless && m.Cost != nil && m.Cost.PhyrexianLife > 0 {
				if st.myLife()-m.Cost.Life < st.lifeBar(phyrexianLifeFloor) {
					return phyrexianLifeDeclined, "Phyrexian life would take it below the floor"
				}
				return 0.75, "pay with life"
			}
			return 1, "yes"
		}
		return 0.5, "no"

	case choiceMayCast:
		// Cascade's, discover's, suspend's, rebound's and madness's "you
		// may cast it without paying its mana cost". Taking the offer
		// only opens a free cast; whether to CAST is the ordinary
		// priority policy's call on the next decision, where the card is
		// scored like any other castable card. Since ADR 0099 a discover
		// or cascade grant closes on the seat's next pass and the card
		// goes where declining would have sent it, and a rebound grant
		// (#1854) does the same and leaves the card in exile, so
		// accepting is never worse than declining — say yes. A paid
		// "you may cast that card. If you don't, ..." (paid_or_else,
		// Chandra, Torch of Defiance, #3510) is the same: a pass without
		// the cast runs the "if you don't", exactly as declining does.
		// The looked-at top of a library (free_or_hand, play_or_hand,
		// #3801: Ziatora's Envoy) is the same shape, and a land offered
		// under play_or_hand is played on the spot: a free card either
		// way, so yes. Djinn of Wishes' exile forms (#6091: play_or_exile,
		// free_or_exile) lose the card on a decline, so yes all the more.
		if cp.Apply != nil && *cp.Apply {
			return 1, "may cast: take the free cast"
		}
		return 0.5, "may cast: decline"

	case choiceCommanderReturn:
		// ADR 0115 owner decision 2: CR 903.9a's "may" — send the
		// commander home, unless its owner could cast it from the
		// graveyard or exile it went to (escape, flashback, an
		// adventurer on an adventure). Home it is cast for its tax;
		// where it is, it may be cast without one.
		yes := cp.Apply != nil && *cp.Apply
		// #7784: a delayed or a waiting trigger returns it for nothing.
		if p.cfg.CommanderAwaitsReturn && ch != nil && st.commanderReturnOwed(ch.Source, st.commanderReturnName(ch.Source), p.cfg.CommanderSkipsLeavesReturns) {
			if yes {
				return 0.5, "commander: a return is owed, so leave it there"
			}
			return 1, "commander: leave it for the return it is owed"
		}
		if ch != nil && ch.PlayableFromZone {
			if yes {
				return 0.5, "commander: castable where it is, so leave it there"
			}
			return 1, "commander: leave it where it can be cast"
		}
		if yes {
			return 1, "commander: send it to the command zone"
		}
		return 0.5, "commander: leave it"

	case choiceTheirPermanents:
		// #7768: The Eternal Wanderer's "choose the creature that player
		// keeps" (keep_leg.go).
		if v, ok := p.keepLegValue(st, ch, cp.CardIDs); ok {
			return v, "that player keeps their least"
		}
		// #6764: a pick that copies one of what it names (Benthic
		// Anomaly, foreign_picks.go).
		if v, ok := p.theirCopyPickValue(st, ch, cp.CardIDs); ok {
			return v, "name the best to copy"
		}
		return 0, "unrecognised choice"

	case choiceOwnPermanents:
		// #7768: our own leg of a per-player keep (keep_leg.go).
		if v, ok := p.keepLegValue(st, ch, cp.CardIDs); ok {
			return v, "keep our best"
		}
		// #6764: "you may turn a permanent you control face up", free
		// (free_face_up.go).
		if v, ok := p.faceUpGiftValue(st, ch, cp.CardIDs); ok {
			return v, "turn our own face up for free"
		}
		// #6764: "you may put two +1/+1 counters on a creature you
		// control" (free_value.go).
		if v, ok := p.counterGiftValue(st, ch, cp.CardIDs); ok {
			// counter_offer_bar.go: Orzhov Advokist's rider costs the
			// accept a turn of attacks at the offering seat.
			if len(cp.CardIDs) > 0 {
				if c := p.counterOfferAttackCost(st, ch); c > 0 {
					return v - c, "counters on our own creature, less the attacks the rider bars"
				}
			}
			return v, "counters on our own creature"
		}
		// #6984: "you may sacrifice X. When you do, <payoff>": the
		// payoff less X (sacrifice_payoff.go).
		if v, ok := p.sacrificePayoffValue(st, ch, cp.CardIDs); ok {
			return v, "sacrifice for its payoff"
		}
		// #7952: "you may return a nonland permanent you own; if you do,
		// draw a card" (named_option.go).
		if v, ok := p.ownReturnValue(st, ch, cp.CardIDs); ok {
			return v, "return our own for a card, less its replay"
		}
		// #7085: Benthic Anomaly's "choose one of those creatures to
		// copy" copies the best (foreign_picks.go).
		if v, ok := p.chosenCopyValue(st, ch, cp.CardIDs); ok {
			return v, "copy the best"
		}
		// data51: Duneblast's "choose up to one creature; destroy the
		// rest" keeps the bot's best (destroy_rest.go).
		if v, ok := p.destroyRestKeepValue(st, ch, cp.CardIDs); ok {
			return v, "keep our best; destroy the rest"
		}
		// #7401: "choose a creature to keep; sacrifice the rest" names
		// what stays (sacrifice_engine.go).
		if v, ok := p.keepPickValue(st, ch, cp.CardIDs); ok {
			return v, "keep the most; sacrifice the rest"
		}
		// #2680: a karoo's return, Lotus Field's sacrifice — give up
		// the permanent worth least (puts.go).
		if v, ok := p.ownPermanentsValue(st, ch, cp.CardIDs); ok {
			return v, "give up the least"
		}

	case choiceTriggerOrder:
		// #6676: producers before what reads them (trigger_order.go).
		if v, why, ok := p.triggerOrderValue(st, cp.Order); ok {
			return v, why
		}
		return 0.5, "declared order"
	case choiceReplacementOrder:
		// #7460: damage modifiers in the order that leaves the least
		// damage (replacement_order.go).
		if v, why, ok := p.replacementOrderValue(ch, cp.Order); ok {
			return v, why
		}
		// Otherwise either canonical order is as good as the other at
		// this level; take the declared one.
		return 0.5, "declared order"
	}
	return 0, "unrecognised choice"
}

// tradeIsWorthIt is owner decision 8 of ADR 0104: trade a creature for
// a spell (Perplexing Chimera) when the spell's mana value is 5 or
// more, or when it is a permanent spell — one that stays with the bot
// as a permanent. A spell the view cannot find is not worth it: the
// trade gives up a certain creature for an unknown.
func (st *state) tradeIsWorthIt(spellID string) bool {
	c := st.stack[spellID]
	if c == nil {
		return false
	}
	if manaValue(c.ManaCost, 0) >= 5 {
		return true
	}
	return !isType(c, "instant") && !isType(c, "sorcery")
}

// valueKeptInHand scores one choose_cards answer over the bot's own
// hand by the total cardValue of the candidates the answer does NOT
// name — what the bot is left holding if it answers this way. The
// second return is false for a prompt this rule has no opinion about:
// candidates on the battlefield or in a library (valueTakenFromLibrary
// prices the bot's own), or in a hand that is not the bot's, where
// naming a card is not giving it up.
//
// Cost is one cardValue per candidate per answer, and cardValue is a
// type-line switch over a card already in memory. The widest prompt
// the engine queues is a seven-card hand with "choose two" — 21
// answers, 147 of those calls — so this is linear in the answers the
// enumerator already built, with nothing of its own that grows faster.
func (st *state) valueKeptInHand(cfg Config, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if ch == nil || len(ch.Options) == 0 || ch.FromPlayer != st.me || st.seat == nil {
		return 0, false
	}
	// A manifest (game.ChooseManifest, ADR 0189) gives the card up the
	// way a discard does, which is why this rule prices it: the named
	// cards leave the hand, and a face-down 2/2 is not the card. But
	// nothing is discarded, so no discard payoff is owed for them.
	manifest := ch.ChooseDestination == chooseManifest
	forced := !manifest && st.opponentForcedDiscard(ch)
	hand := st.seatHand()
	held := make(map[string]*protocol.CardView, len(hand))
	for i := range hand {
		held[hand[i].InstanceID] = &hand[i]
	}
	var kept float64
	var keeps []*protocol.CardView
	for i := range ch.Options {
		id := ch.Options[i].InstanceID
		c := held[id]
		if c == nil {
			// A candidate the bot is not holding: whatever this prompt
			// is asking, it is not asking which cards to give up.
			return 0, false
		}
		if slices.Contains(named, id) {
			if manifest {
				kept += st.manifestedKeep(cfg, c)
				continue
			}
			// Named is discarded: what the bot's own discard payoffs
			// pay for it (discard_payoff.go) is kept too.
			kept += st.discardPayoff(cfg, c) + st.forcedDiscardCredit(cfg, c, forced) - st.answerDiscardCost(cfg, c) + st.discardBackCredit(cfg, c)
			// #9120 (discard_held_up.go): the card this turn's hold-up is for.
			kept -= st.heldUpCost(id)
			continue
		}
		keeps = append(keeps, c)
	}
	discard := !manifest && strings.Contains(strings.ToLower(ch.Reason), "discard")
	for _, c := range keeps {
		if discard {
			kept += st.keepFromDiscard(cfg, c)
			continue
		}
		kept += st.handKeepValue(cfg, c)
	}
	if !manifest {
		// #9689 (prompt_kept_hand.go): a land discarded beside other lands.
		kept -= st.namedLandsExtra(cfg, named)
	}
	return kept, true
}

// libraryTakeFloor is what naming one card out of a library look is
// worth before its cardValue. A taken card is never worth less than
// nothing — it is a card the bot did not have — but cardValue prices a
// zero-cost spell, or a card the view shows redacted, at exactly zero,
// and a zero would tie with "take nothing", which the enumerator
// offers first. Small enough never to outbid a real difference
// between two cards.
const libraryTakeFloor = 0.01

// valueTakenFromLibrary scores one choose_cards answer over the bot's
// own library by the total cardValue of the candidates it NAMES (#1831)
// — the opposite sign of valueKeptInHand, because a card named out of a
// library look is a card the bot gets. The second return is false for a
// prompt this rule has no opinion about: any candidate that is not in
// the bot's own library.
//
// The zone is the whole signal, and that is a claim about the catalog
// rather than about the wire, so here is the evidence. Every
// choose_cards prompt whose candidates are cards in the chooser's own
// library comes from one of four helpers, and in all four a named card
// goes somewhere the chooser wants it (manifest dread's is the one with
// a wrinkle, see below):
//
//   - TakeFromLibraryToHand / EachPlayerTakesFromLibrary — into the
//     hand (Horn of the Mark, Explore the Vastlands);
//   - PutFromLibraryOntoBattlefield — onto the battlefield under the
//     chooser's control;
//   - hideaway — exiled face down, to be played later for free;
//   - manifest dread (#2570) — onto the battlefield face down, the OTHER
//     looked-at card going to the graveyard. A manifested creature card
//     can be turned face up for its mana cost (CR 701.40b) and a
//     noncreature one never can, so manifestDreadValue replaces the
//     generic "take the best card" rule for that prompt (#2591).
//
// The cards a look does NOT name go to the bottom, or stay where they
// were; nothing names a library card to mill it, exile it for good or
// bury it — those are put_in_library and scry, kinds of their own. A
// pile split over a revealed library is a reveal_pick since #1214, not
// a choose_cards. If a card ever asks "choose cards from your library"
// to put them somewhere bad, it needs a purpose on the prompt (the way
// choose_color carries ColorPurpose), and this branch must read it.
//
// Max, Min and any set rule (Explore the Vastlands' land-and/or-spell
// slots) are the enumerator's to enforce: every answer reaching this
// function is one the engine accepts, so this is a preference over
// legal sets and never a filter. "Any number" therefore takes every
// card, and "up to one" takes the best one.
func (st *state) valueTakenFromLibrary(cfg Config, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if ch == nil || len(ch.Options) == 0 || st.seat == nil {
		return 0, false
	}
	lib := st.seat.Library.Cards
	inLibrary := make(map[string]bool, len(lib))
	for i := range lib {
		inLibrary[lib[i].InstanceID] = true
	}
	opts := make(map[string]*protocol.CardView, len(ch.Options))
	for i := range ch.Options {
		id := ch.Options[i].InstanceID
		if !inLibrary[id] {
			return 0, false
		}
		opts[id] = &ch.Options[i]
	}
	if strings.HasPrefix(ch.Reason, manifestDreadReason) {
		var v float64
		for _, id := range named {
			v += st.manifestDreadValue(cfg, opts[id])
		}
		return v, true
	}
	var v float64
	answers := 0
	for _, id := range named {
		if cfg.LibraryPicksByHand && intoYourHand(ch) {
			// #7147 (library_pick.go); #7411 (tutor_board.go); #7623: and
			// removal by what it removes (library_pick_answer.go), or, by
			// its legal targets, what it answers (look_answer.go).
			base := st.libraryPickValue(cfg, opts[id])
			if a := st.answerPickValue(cfg, ch, opts[id], answers); a > 0 {
				answers++
				base = max(base, a)
			}
			worth := max(st.tutorBoardValue(cfg, opts[id], base, true), st.lookAnswerValue(cfg, opts[id]))
			v += libraryTakeFloor + st.lookDrawPunished(cfg, opts[id], worth)
			continue
		}
		v += libraryTakeFloor + st.tutorBoardValue(cfg, opts[id], st.searchValue(cfg, opts[id]), false)
	}
	return v, true
}

// manifestDreadReason opens the question game.ManifestDreadKeyedForEffect
// asks. The heuristic may not import internal/game, and the prompt
// carries no purpose field, so the wire text is the signal; the aiseat
// manifest-dread test fails if the engine's wording drifts from it.
const manifestDreadReason = "Manifest dread"

// manifestDreadValue scores manifesting one of the two looked-at cards
// (#2591). A creature card is worth manifesting: it can be turned face
// up for its mana cost (CR 701.40b), so the cheaper one is the one the
// bot can afford soonest. A noncreature card never turns face up, so
// manifesting it is only a 2/2 body: when neither card is a creature
// the answer prefers manifesting the LESS valuable one and graveyarding
// the better, which is the opposite of the take rule.
func (st *state) manifestDreadValue(cfg Config, c *protocol.CardView) float64 {
	if c == nil {
		return 0
	}
	if isCreature(c) {
		return manifestCreatureBase - float64(manaValue(c.ManaCost, 0))
	}
	return -st.cardValue(cfg, c)
}

// manifestCreatureBase lifts every creature answer above every
// noncreature one: noncreature answers are zero or negative, and no
// mana value approaches this.
const manifestCreatureBase = 1000

// valueTakenFromGraveyard scores one choose_cards answer over the bot's
// own graveyard by the total cardValue of the candidates it NAMES, the
// same sign as valueTakenFromLibrary (#2523, #2524). Every choose_cards
// prompt in the catalog whose candidates sit in the chooser's own
// graveyard returns or recovers the named cards — Colossal Grave-Reaver
// and Eerie Ultimatum onto the battlefield, Bound // Determined and the
// dredge family to hand, Stillness in Motion back to the library top —
// so a named card is a card the bot gets. Without this the prompt
// scored a flat 0.5 and the enumerator's first answer, "choose
// nothing", won an "any number" pick.
//
// False for any prompt with a candidate outside the bot's own
// graveyard. Min, Max and the set rule (Eerie Ultimatum's different
// names) are the enumerator's: every answer reaching here is one the
// engine accepts, so "any number" takes the largest legal set.
func (st *state) valueTakenFromGraveyard(cfg Config, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if ch == nil || len(ch.Options) == 0 || st.seat == nil {
		return 0, false
	}
	yard := st.seat.Graveyard.Cards
	inYard := make(map[string]bool, len(yard))
	for i := range yard {
		inYard[yard[i].InstanceID] = true
	}
	opts := make(map[string]*protocol.CardView, len(ch.Options))
	for i := range ch.Options {
		id := ch.Options[i].InstanceID
		if !inYard[id] {
			return 0, false
		}
		opts[id] = &ch.Options[i]
	}
	var v float64
	for _, id := range named {
		v += libraryTakeFloor + st.cardValue(cfg, opts[id])
	}
	return v, true
}

// valueTakenFromOutside scores one choose_cards answer over the bot's own
// sideboard by the total cardValue of the candidates it NAMES (ADR 0191):
// a card named out of the cards the bot owns outside the game is a card
// it brings in, so the sign is the library's, not the hand's. The
// second return is false for any prompt that does not declare the
// "outside" destination, or whose candidates are not all in the bot's
// own sideboard.
//
// Min, Max and the set rule (Extrapolate the Impossible's exactly two
// with different names) are the enumerator's: every answer reaching
// here is one the engine accepts, so this is a preference over legal
// sets. "You may reveal" takes the best card rather than none, because
// a taken card is never worth less than nothing.
func (st *state) valueTakenFromOutside(cfg Config, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if ch == nil || !isOutsidePick(ch.ChooseDestination) || len(ch.Options) == 0 || st.seat == nil {
		return 0, false
	}
	side := make(map[string]bool, len(st.seat.Sideboard))
	for i := range st.seat.Sideboard {
		side[st.seat.Sideboard[i].InstanceID] = true
	}
	opts := make(map[string]*protocol.CardView, len(ch.Options))
	for i := range ch.Options {
		id := ch.Options[i].InstanceID
		if !side[id] {
			return 0, false
		}
		opts[id] = &ch.Options[i]
	}
	var v float64
	for _, id := range named {
		v += libraryTakeFloor + st.cardValue(cfg, opts[id])
	}
	return v, true
}

// chooseFromOutside is game.ChooseFromOutside on the wire.
const chooseFromOutside = "outside"

// The two destinations of a pick whose cards are then CAST or PLAYED from
// outside the game rather than brought into the hand (game.
// ChooseCastFreeFromOutside, game.ChoosePlayFromOutside, #3955).
const (
	chooseCastFreeFromOutside = "cast_free_outside"
	choosePlayFromOutside     = "play_outside"
)

// isOutsidePick is whether a choose_cards destination takes cards from
// the bot's own container outside the game, whatever it then does with
// them. Each is priced as the take it is: a card named for a free cast
// is worth at least what bringing it into the hand is.
func isOutsidePick(dest string) bool {
	return dest == chooseFromOutside || dest == chooseCastFreeFromOutside || dest == choosePlayFromOutside
}

// chooseManifest is game.ChooseManifest on the wire: the named cards
// from the bot's own hand are manifested (Kozilek, the Broken Reality).
const chooseManifest = "manifest"

// chooseSacrifice is game.ChooseSacrifice on the wire: the named
// permanents are sacrificed (an "each player sacrifices" edict, #3664).
const chooseSacrifice = "sacrifice"

// chooseBlight is game.ChooseBlight on the wire: the named creature, one
// the bot controls, gets a blight's -1/-1 counters (#4683, CR 701.68a).
const chooseBlight = "blight"

// blightPayoff is what the bot reckons a "you may blight N. If you do, …"
// buys: the wire does not say what follows, and every printed one (two
// Goblin tokens, a Treasure, a card, a discard for each opponent, or the
// 3 life Gutsplitter Gang takes when you don't) is worth about a small
// creature. A "may" is taken when the cheapest creature costs less.
const blightPayoff = 2.0

// blightPickValue prices a blight pick: nothing named is zero (a
// declined "may"), and a creature named is blightPayoff less what the
// n counters cost it. The prompt does not carry N, so n is one unless the
// resolving spell declares it (blightCounters). At one, a creature with toughness 1 or less dies of it and
// costs all it is worth; any other loses a point of toughness and, if it
// has any, a point of power, never more than it is worth. So the bot puts
// the counters on a big body (a wall loses the least) rather than on a
// creature they would kill.
func (st *state) blightPickValue(ids []string, lookup func(string) *protocol.CardView, n int) float64 {
	if len(ids) == 0 {
		return 0
	}
	cost := 0.0
	for _, id := range ids {
		cost += st.blightCounterCost(lookup(id), n)
	}
	return blightPayoff - cost
}

// payActionMinusOneCounter is a pay-unless paid by putting a -1/-1 counter
// on a creature the payer controls (#5746, game.PayActionMinusOneCounter:
// Thelon's Chant's "unless the player puts a -1/-1 counter on a creature
// they control"), as `pay_cards.action` names it on the wire.
const payActionMinusOneCounter = "minus_one_counter"

// blightCounterCost is what n -1/-1 counters cost the creature c: all it
// is worth when its toughness is n or less (it dies, CR 704.5f), else n
// points of toughness and up to n of its power, never more than it is
// worth. blightPickValue reads it for one counter (the wire does not carry
// a resolving blight's N); a "Blight N" cost (#4684) reads it with the N
// legal.MoveCost.Blight carries.
func (st *state) blightCounterCost(c *protocol.CardView, n int) float64 {
	if c == nil || n <= 0 {
		return 0
	}
	v := st.permanentValue(c)
	if c.Toughness > n {
		v = min(v, st.w.Power*float64(min(max(c.Power, 0), n))+st.w.Toughness*float64(n))
	}
	return v
}

// --- "choose a color" (#780) -----------------------------------------

// Colour purposes, as they appear on the wire (game.ColorPurpose). The
// empty string is a prompt that declares nothing, and it is handled by
// the default arm rather than by an arm of its own.
const (
	colorForMana       = "mana"
	colorForBenefit    = "benefit"
	colorForHarm       = "harm"
	colorForFilter     = "filter"
	colorForProtection = "protect"
)

// threatAttacking multiplies a creature that is already declared as an
// attacker when the protection policy ranks threats. Protection is a
// defensive answer bought a beat before it is needed, so what is coming
// at you now outranks what is merely large.
const threatAttacking = 2.0

// threatOnTheStack lifts an opponent's item on the stack that targets one
// of the bot's permanents above every threat on the board when the
// protection policy ranks them (#4312): it is the one the protection is
// being bought against now.
const threatOnTheStack = 100.0

// boardTieBreak is the ceiling of the own-board term in the benefit
// arm. It is deliberately under 0.1 — one mana symbol in hand — so the
// board only ever breaks a tie between colours the hand wants equally.
const boardTieBreak = 0.09

// colorChoiceValue is the ONE "choose a color" policy (#780), switching
// on the purpose the card declared when it asked (CR 105.4 makes all
// five colours legal, so nothing else on the prompt can say which one
// the effect wants).
//
// The UNDECLARED prompt keeps the pre-#780 rule exactly — the colour
// the bot's hand asks for most, with ties left to the enumerator's
// order, which already ranks by the colours the bot has on the
// battlefield. That is what stops a card nobody has annotated from
// regressing quietly; the catalog guard in `cards/effects` is what
// stops one from staying unannotated.
func (st *state) colorChoiceValue(cfg Config, purpose, color string) (float64, string) {
	switch purpose {
	case colorForHarm:
		// Wash Out: everything of this colour is punished, the bot's
		// own board included. Take the colour that costs the opposition
		// most net of what it costs here — which is how a mono-green
		// bot stops naming green and bouncing itself.
		return st.colorSwing(color), "harm " + color

	case colorForFilter:
		// Oona: the colour picks which of somebody else's cards the
		// effect acts on, and nothing of the bot's is at stake. The
		// best public proxy for "what is in their deck" is what they
		// have already shown — board, graveyard and stack. With nothing
		// shown every colour scores zero and the enumerator's order
		// decides, which is the fixed fallback.
		return st.opponentColorCount(color), "filter " + color

	case colorForProtection:
		// Mother of Runes, Story Circle: the colour is what is being
		// defended AGAINST, so it is the colour of the biggest thing
		// pointed this way.
		return max(st.biggestThreatOfColor(cfg, color), st.combatGrantThreat(cfg, color)), "protect from " + color

	case colorForBenefit:
		// Heraldic Banner's anthem, and Selective Obliteration's "each
		// permanent survives only if it is its controller's chosen
		// colour" — from the chooser's seat both are "name the colour
		// you want to keep". The hand still leads, because a colour the
		// bot cannot cast is a colour it will not have; the board
		// breaks the tie, which is what makes Selective Obliteration a
		// policy rather than a coincidence.
		return st.colorWanted(color) + st.ownBoardShare(color), "benefit " + color
	}
	// colorForMana, and any prompt that declares nothing.
	return st.colorWanted(color), "choose " + color
}

// colorWanted is the pre-#780 rule: how much the bot's hand is asking
// for this colour.
func (st *state) colorWanted(color string) float64 {
	return 1 + 0.1*float64(colorSymbols(st.seatHand())[color])
}

// ownBoardShare is the fraction of the bot's own permanents that are
// this colour, scaled to stay strictly under one mana symbol's worth of
// hand need. A tie-break, never a decision.
func (st *state) ownBoardShare(color string) float64 {
	var mine, total float64
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || len(c.Colors) == 0 {
			continue
		}
		total++
		if hasColor(c, color) {
			mine++
		}
	}
	if total == 0 {
		return 0
	}
	return boardTieBreak * mine / total
}

// colorSwing is what a "hurt everything of this colour" effect buys:
// the value of the opposition's permanents of that colour, less the
// value of the bot's own. Priced with the same permanentValue the board
// evaluation uses, so an opponent's 8/8 is not traded for two of the
// bot's Islands.
func (st *state) colorSwing(color string) float64 {
	var swing float64
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if !hasColor(c, color) {
			continue
		}
		v := st.permanentValue(c)
		if c.Controller == st.me {
			swing -= v
			continue
		}
		swing += v
	}
	return swing
}

// opponentColorCount counts the opponents' cards of this colour that
// the bot is entitled to see: their battlefield, their graveyards and
// the stack. Libraries and hands are counts on the wire and stay that
// way — ADR 0033 §3 is the reason this is a proxy rather than a lookup.
func (st *state) opponentColorCount(color string) float64 {
	var n float64
	count := func(cards []protocol.CardView) {
		for i := range cards {
			c := &cards[i]
			// A graveyard card carries no controller, so fall back to
			// the owner there; on the battlefield and the stack the
			// controller is the one that matters.
			if c.Controller == st.me || (c.Controller == "" && c.Owner == st.me) {
				continue
			}
			if hasColor(c, color) {
				n++
			}
		}
	}
	count(st.view.Battlefield.Cards)
	count(st.view.Stack.Cards)
	for i := range st.view.Seats {
		if st.view.Seats[i].ID == st.me {
			continue
		}
		count(st.view.Seats[i].Graveyard.Cards)
	}
	return n
}

// biggestThreatOfColor is the value of the largest thing of this colour
// that an opponent has pointed at the table: a declared attacker first,
// then any creature, then any other permanent, then a spell on the
// stack. Zero for a colour nobody is threatening in, so a quiet board
// leaves the enumerator's order to decide.
//
// An opponent's item on the stack that targets one of the bot's
// permanents outranks all of it (#4312): that is what a protection grant
// made in response is answering (grant_save.go), and naming the colour
// of the biggest creature on the board instead lets the Murder resolve.
func (st *state) biggestThreatOfColor(cfg Config, color string) float64 {
	var best float64
	consider := func(v float64) {
		if v > best {
			best = v
		}
	}
	if cfg.PriceGrantSaves {
		for i := range st.view.StackItems {
			it := &st.view.StackItems[i]
			if it.Controller == st.me {
				continue
			}
			src := st.stack[it.SourceCardID]
			if src == nil {
				src = st.bf[it.SourceCardID]
			}
			if src == nil || !hasColor(src, color) {
				continue
			}
			for _, ref := range it.Targets {
				if c := st.bf[ref.ID]; c != nil && c.Controller == st.me {
					consider(threatOnTheStack + st.permanentValue(c))
				}
			}
			// #8525 (protection_sweep_damage.go): a damage sweep of this
			// colour, by the best of the bot's creatures it kills.
			if cfg.ProtectionStopsSweepDamage {
				if v, ok := st.damageSweepThreat(it); ok {
					consider(threatOnTheStack + v)
				}
			}
		}
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me || !hasColor(c, color) {
			continue
		}
		if !isCreature(c) {
			consider(st.permanentValue(c))
			continue
		}
		v := st.w.CombatValue(c)
		if c.AttackingTarget != "" {
			v *= threatAttacking
		}
		consider(v)
	}
	for i := range st.view.Stack.Cards {
		c := &st.view.Stack.Cards[i]
		if c.Controller == st.me || !hasColor(c, color) {
			continue
		}
		consider(st.cardValue(cfg, c))
	}
	return best
}

// seatHand is the bot's own hand, or nil. Used for colour-preference
// counting; an empty hand simply yields no preference.
func (st *state) seatHand() []protocol.CardView {
	if st.seat == nil {
		return nil
	}
	return st.seat.Hand.Cards
}

// readAheadValue scores one chapter of a read ahead prompt (#2123,
// CR 702.155b): the earlier the better, so the bot starts on chapter I
// and gets every chapter the Saga prints. Skipping ahead trades the
// chapters it passes for tempo, and the heuristic has no measure of
// when that trade is worth it, so it never makes it.
func readAheadValue(index *int) (float64, string) {
	if index == nil || *index < 0 {
		return 0, "read ahead: chapter I"
	}
	return -float64(*index), "read ahead: start early and get every chapter"
}

// entryCounterKindValue scores one counter kind of an entry_counter_kind
// prompt (Frankenstein's Monster's "+2/+0, +1/+1, or +0/+2"). Each adds
// the same total to power and toughness, so the +1/+1 counter wins: it
// is the one every "+1/+1 counter" payoff and CR 704.5q read. The
// enumerator's first offered kind wins any other tie.
func entryCounterKindValue(ch *protocol.PendingChoiceView, index *int) (float64, string) {
	if ch == nil || index == nil || *index < 0 || *index >= len(ch.PickOptions) {
		return 0, "entry counter: the first kind"
	}
	label := ch.PickOptions[*index].Label
	if label == "+1/+1" {
		return 1, "a +1/+1 counter"
	}
	return -float64(*index) / 1000, "a " + label + " counter"
}

// entryAttackTargetValue scores one defender of an entry_attack_target
// prompt: what a creature entering tapped and attacking attacks
// (CR 508.4, Kira Nerys, Firebrand). A player is scored by how little
// life they have, so the extra attacker goes where its damage is closest
// to finishing a seat; a seat that can't lose for life, a planeswalker or
// battle, and a seat the view has no evaluation for score below every
// other player, and the enumerator's first offered defender (the one the
// bot's attack is already pointed at) wins every tie.
func (st *state) entryAttackTargetValue(ch *protocol.PendingChoiceView, index *int) (float64, string) {
	if ch == nil || index == nil || *index < 0 || *index >= len(ch.PickOptions) {
		return 0, "entry attack: the defender already attacked"
	}
	opt := ch.PickOptions[*index]
	tie := -float64(*index) / 1000
	e := st.evals[opt.Player]
	if opt.Player == "" || e == nil || e.CantLoseLife {
		return tie - 1000, "entry attack: " + opt.Label
	}
	return -float64(e.Life) + tie, "send it at the opponent with the least life (" + opt.Label + ")"
}

// entryControllerValue scores one seat of an entry_controller prompt —
// "this enters under the control of an opponent of your choice"
// (ADR 0102). The prompt's control_purpose says which way round the
// gift cuts (owner decision 6, 2026-09-30):
//
//   - "harm" (Captive Audience, Xantcha): the STRONGEST opponent, by
//     SeatEval.Strength. Not Threat, which ranks a seat by how close it
//     is to dying — "your life total becomes 4" costs a seat at 5 life
//     almost nothing, and punishes the leader most.
//   - "benefit" (Pendant of Prosperity): the WEAKEST opponent, so the
//     help goes where it threatens the bot least.
//
// A seat the view has no evaluation for scores as neither, so the
// enumerator's first offered seat wins the tie.
func (st *state) entryControllerValue(ch *protocol.PendingChoiceView, index *int) (float64, string) {
	if ch == nil || index == nil || *index < 0 || *index >= len(ch.PickOptions) {
		return 0, "entry controller: first offered opponent"
	}
	opt := ch.PickOptions[*index]
	e := st.evals[opt.Player]
	if e == nil {
		return 0, "entry controller: " + opt.Label
	}
	if ch.ControlPurpose == "benefit" {
		return -e.Strength, "give it to the weakest opponent (" + opt.Label + ")"
	}
	return e.Strength, "give it to the strongest opponent (" + opt.Label + ")"
}
