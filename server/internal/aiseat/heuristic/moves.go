package heuristic

import (
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// moves.go prices one move against doing nothing.
//
// ## Why this is not "Δscore on a cloned game"
//
// The S31 checklist says "move selection by Δscore on a cloned
// game". It cannot be done that way and keep ADR 0033 §3, and the
// guarantee wins. Cloning a game means holding a *game.Game; a
// Policy is handed a protocol.GameView and a []legal.Move and
// nothing else, precisely so that a policy CANNOT read a hand it is
// not entitled to. Reaching for a clone would mean importing
// internal/game into a policy package, which the import test in this
// directory fails the build over.
//
// So the delta is ESTIMATED rather than simulated: each move is
// priced in the same units score.go uses, by asking what the move
// does to the visible board. A land is a mana source; a creature
// spell is that creature minus the card it cost; a spell pointed at
// an opponent's creature is that creature's value, discounted by the
// confidence that a spell which may legally target an opponent's
// creature is removal rather than a pump. Passing is the zero.
//
// The honest limitation: with no oracle text on the wire for a
// single-faced card (CardView carries OracleText only inside Faces),
// the policy reads a spell's INTENT from what it is allowed to
// target and what it costs, not from what it says. That is the same
// information a player has when an opponent casts a face-down card,
// and it is enough for the Forge-grade bar this sprint sets. An
// oracle-text channel — ADR 0033's Input.Oracle — is what would
// close the gap, and it lands with the model tiers, not here.

// suicideValue is what a move that would pay the bot's last life is
// worth. It is eliminatedStrength — what score.go already prices a
// seat that is out of the game at — because that is precisely what
// such a move makes the bot, and the two numbers being the same one
// is the point rather than a coincidence.
const suicideValue = eliminatedStrength

// valueOf prices a single move. Positive is better than passing;
// exactly zero is "same as passing".
//
// Two halves: what the move BUYS, and what it CHARGES. The second is
// split out because it is the half the move list carries explicitly
// (legal.MoveCost, #74) and it applies to every kind — pricing it
// inside each branch of the switch would be four copies of the same
// arithmetic and a fifth one forgotten.
func (p *Policy) valueOf(st *state, m legal.Move) (float64, string) {
	v, reason := p.valueBeforePunish(st, m)
	// #9045 (target_punish.go): and what its targets' own "becomes the
	// target" triggers take from the bot.
	v, reason = p.chargeTargetPunish(st, m, v, reason)
	// #10060 (stack_fight_reflect.go): and the damage an opponent's fight
	// on the stack would reflect at the bot, which removing a fighter stops.
	v, reason = p.creditStoppedFightReflect(st, m, v, reason)
	// #10375 (drain_punisher_hold.go): and a drain looping at the bot.
	v, reason = p.creditStoppedDrain(st, m, v, reason)
	// #9987 (activation_pain.go): and an activation whose painful mana,
	// under the damage already on the stack, is the bot's last life.
	v, reason = p.chargeActivationPainOnStack(st, m, v, reason)
	// #10397 (activation_punisher.go): and the life an opponent's Harsh
	// Mentor takes for it.
	v, reason = p.chargeActivationPunishers(st, m, v, reason)
	// #9776 (shuffle_known_top.go): and the known top card its shuffle
	// gives up (valueOfChoice charges a choice's).
	if m.Kind != legal.KindChoice {
		v, reason = p.chargeShuffledTop(st, m, v, reason)
	}
	// #9415 (entry_punisher.go): and a creature whose entering is the bot's
	// last life under an opponent's Blood Seeker.
	v, reason = p.refuseFatalEntry(st, m, v, reason)
	// #10253 (sacrifice_draws.go): and sacrifices whose Korvold draws run
	// past the library.
	return p.refuseSacrificeDecking(st, m, v, reason)
}

// valueBeforePunish is valueOf before the life the move's targets charge.
func (p *Policy) valueBeforePunish(st *state, m legal.Move) (float64, string) {
	// #8307 (held_steals.go): a pick this move only changes stays, so a
	// Sower it changes keeps what it holds.
	defer st.keepsTargets(m.Label)()
	if p.cfg.VoidSelfTargetSacrifice && st.sacrificesOwnTarget(m) {
		// self_target_sacrifice.go: the cost removes the only pick.
		return -st.permanentValue(st.bf[decode[activateParams](m.Params).SourceCardID]), "its only target is the source its cost sacrifices"
	}
	if p.repeatsOwnStackItem(st, m) {
		// #6750 (own_stack.go): the same activation is already on the
		// stack.
		return restackedValue, "the same activation is already on the stack"
	}
	// #8454 (saver_idle_tap.go): Mother of Runes keeps her tap for a
	// save or for evasion that matters.
	if p.idleSaverTap(st, m) {
		return emptyActivation, "a saver's tap that gains nothing now keeps its save"
	}
	// #8518 (saver_tap_cost.go): nor is her tap spent as another
	// activation's cost.
	if p.tapCostTakesSaver(st, m) {
		return emptyActivation, "its cost taps a saver, who keeps her save"
	}
	// #3615 judged26 (payment_target.go): the mana payment sacrifices
	// every pick, as the cost does above.
	if p.paymentTakesTargets(st, m) {
		return emptyActivation, "paying its mana sacrifices its only target"
	}
	v, reason := p.payoffOf(st, m)
	// #10344 (own_row_life.go): the life the bot's own row loses it.
	var fatal bool
	if v, reason, fatal = p.chargeOwnRowLife(st, m, v, reason); fatal {
		return v, reason
	}
	// judged26: a creature the payment sacrifices (an Eldrazi Spawn).
	if bc := p.paymentBodyCost(st, m); bc > 0 {
		v -= bc
		reason += " (its payment sacrifices a creature)"
	}
	// #4979: a lifelink grant's counters (lifegain_payoff.go).
	v += p.lifelinkGrantPayoff(st, m)
	// #8008 (untap_land_pick.go): an untap of the bot's own land, by the
	// mana that land's next tap makes.
	v += p.untapLandPickBonus(st, m)
	// #7087 (attacker_save.go): a life gain that outlives lethal combat.
	v += p.lifeGainSaveValue(st, m)
	// #7116 (commander_shield.go): so is a flash shield.
	v += p.flashShieldValue(st, m)
	// #7175 (self_mill.go): a row that mills the bot's own library short.
	if p.selfMillShort(st, st.activationSelfMills(m)) {
		return millCostDeclined, "its mill would leave the library too short (#7175)"
	}
	if m.Cost == nil {
		// #8391 (sacrifice_punisher_nocost.go): a Clue's crack carries
		// no MoveCost, and its poison is charged all the same.
		return p.uncostedSacrificePoison(st, m, v, reason)
	}
	if m.Cost.PhyrexianLife > 0 && st.myLife()-m.Cost.Life < st.lifeBar(phyrexianLifeFloor) {
		return phyrexianLifeDeclined, "Phyrexian life would take it below the floor"
	}
	if p.millCostShortLibrary(st, m.Cost.Mill) {
		return millCostDeclined, "the mill would leave the library too short"
	}
	if p.libraryExileCostShortLibrary(st, m.Cost.LibraryExile) {
		return millCostDeclined, "exiling from the library would leave it too short"
	}
	c, refuse := p.costValue(st, st.bf[m.Source.String()], *m.Cost)
	if refuse {
		return suicideValue, "would pay its last life"
	}
	// #7023 (sacrifice_punisher.go): the poison an opponent's Bloodroot
	// Apothecary gives for each token the move sacrifices.
	if n := p.moveSacrificePoison(st, m); n > 0 {
		if poisonCostLethal(st, n) {
			return suicideValue, "its sacrifices would give it a tenth poison counter"
		}
		c -= poisonCostValue(st, n)
	}
	// #7150 (spent_counters.go): counters nothing else uses.
	c += p.storedCountersBack(st, m)
	// #6713 (life_buys.go): an untap of the bot's lands is worth what
	// the mana casts this turn, in place of the payoff and life proxy.
	if uv, why, ok := p.lifeBuysUntap(st, m, c); ok {
		return uv, why
	}
	// #7117 (declared_life.go): a declared row's life is only a cost.
	c += p.declaredRowLife(st, m)
	// #7150 (idle_mana.go): energy nothing else of the bot's uses.
	if m.Kind == legal.KindActivate && m.Cost.Energy > 0 {
		cp := decode[activateParams](m.Params)
		if src := st.bf[cp.SourceCardID]; src != nil && p.idleEnergy(st, src, activatedRow(src, cp.AbilityIndex)) {
			c += st.w.Energy * float64(m.Cost.Energy)
		}
	}
	// #7720 (exposed_loyalty.go): a walker left in an attacker's reach.
	if x := p.exposedLoyaltyCost(st, m); x > 0 {
		c -= x
		reason += " (leaves the planeswalker in reach)"
	}
	// #10065 (own_pick_counter_row.go): a -1/-1 counter does not pay for
	// destroying the team's own permanent.
	if ov, ok := p.ownPickCounterRowValue(st, m); ok && ov < v+c {
		return ov, "destroys the team's own permanent for a -1/-1 counter"
	}
	return v + c, reason
}

// costValue prices the cost components legal.Move declares, and
// reports whether the move has to be refused outright.
//
// THE REFUSAL BELONGS HERE, in the evaluation, rather than in a guard
// wrapped around the decision. score.go already prices a seat that is
// out of the game at eliminatedStrength, far below anything a live
// seat can reach; a move that pays the bot's last life makes the bot
// that seat, so answering with that number is the evaluation staying
// consistent with itself instead of a special case bolted on beside
// it. Everything downstream then needs no help: decideGeneral's
// threshold rejects it, the "no pass on offer" fallback rejects it
// (that one only takes a positive), and Rank sorts it last WITH its
// reason attached — which a guard that filtered the move out of the
// list would have hidden.
//
// It also does not fight concede.go. Declining to kill yourself this
// instant is not a judgement that the position is lost; that is the
// concede heuristic's business, it is measured over three turns, and
// nothing here touches it.
func (p *Policy) costValue(st *state, src *protocol.CardView, c legal.MoveCost) (float64, bool) {
	var v float64
	if c.Life > 0 {
		life := 0
		if st.myEval != nil {
			life = st.myEval.Life
		}
		if life-c.Life < p.cfg.LifeFloor {
			return 0, true
		}
		// The payoff proxy less the real price. The proxy is linear
		// in the life paid and the price is quadratic near death, so
		// one ability is a profit at 40 and a refusal at 9 without a
		// second rule saying so.
		//
		// #1677: the proxy is withheld from the life that pays a
		// Phyrexian symbol. That life buys the same spell the mana
		// would have — nothing more — so it is a pure price, and the
		// all-mana payment of the same announcement always scores
		// above it. Proxied, the bot would pay 4 life for a Dismember
		// with three Swamps untapped because the arithmetic called it
		// a profit.
		//
		// #3860: and from the life a target tax charges (Terror of the
		// Peaks' "spells your opponents cast that target this creature
		// cost an additional 3 life"). That life buys nothing either: it
		// is the same spell at a worse price for naming the taxed
		// permanent, so it is a pure price, and a bolt at the Dragon
		// scores below the same bolt at a creature that is free to name.
		v += p.cfg.LifePayoff*float64(c.Life-c.PhyrexianLife-c.TargetTaxLife) - st.w.LifeCostValue(life, c.Life)
	}
	if c.Loyalty != 0 {
		// Loyalty counters are board value the evaluation already
		// counts, so a +1 is a small gain and a −3 a real price.
		// Counters the planeswalker cannot use are cheaper
		// (spare_loyalty.go).
		v += st.w.loyaltyChange(src, c.Loyalty)
		if c.Loyalty < 0 && src != nil && src.Counters["loyalty"]+c.Loyalty <= 0 {
			// The last counter: the planeswalker dies to CR 704.5i
			// and the ability costs the whole permanent. The bot
			// cannot read what an ultimate does, so this is the only
			// half of that trade it can see — which is the right way
			// round, because an ultimate it cannot evaluate is not an
			// ultimate it should be firing.
			v -= st.permanentValue(src)
		}
	}
	for _, cp := range c.Counters {
		// #625: counters a cost removes, usually from a permanent
		// other than the source — Heart of Kiran's crew paid with a
		// planeswalker's loyalty. Priced against THAT permanent.
		from := st.bf[cp.CardID.String()]
		v -= (1 - p.doomedShare(st, from)) * st.w.counterRemovalValue(from, cp.Counter, cp.N)
	}
	// #1600: "Discard your hand" (Lion's Eye Diamond, Null Brooch,
	// Slate of Ancestry). The params name none of the cards, so the
	// count is the whole price, at what a card in hand is worth to the
	// evaluation — the weight a cast already pays for leaving the hand.
	// An empty hand costs nothing, which is how the cards are played.
	if c.Hand > 0 {
		v -= st.w.Hand * float64(c.Hand)
	}
	// #3250: "Reveal your hand" (Sasaya). It buys the opponents a look
	// at every card the seat holds, so it is priced at one card's worth
	// of hand: an activation that does something worth more is still
	// made, and a reveal that leads nowhere is not repeated.
	if c.RevealHand {
		v -= st.w.Hand
	}
	// ADR 0129 §7: the energy the move spends, at the flat per-counter
	// weight. A sink is used when what it buys is worth more than its
	// counters.
	if c.Energy > 0 {
		v -= st.w.Energy * float64(c.Energy)
	}
	// ADR 0130 §4 and §9: an activation that exerts its source (Steward
	// of Solidarity, Arena of Glory) gives up the source's next untap,
	// priced like the attack twin's exert (exertCost) under the same
	// switch, so heuristic-baseline is unchanged.
	if c.Exert && p.cfg.PriceExert && src != nil {
		v -= p.costExertCost(st, src)
	}
	// #3870: "Mill N cards" (Sinister Concoction, Rot Farm Skeleton),
	// at the dredge's price for the same cards (mill_cost.go). The
	// library floor is valueOf's, beside the Phyrexian one.
	v += p.millCostValue(st, c.Mill)
	// #3966: "Exile the top N cards of your library" (Seasoned
	// Tactician, Arc-Slogger), a mill without the graveyard fuel
	// (library_exile_cost.go). Its floor is valueOf's too.
	v -= p.libraryExileCostValue(st, c.LibraryExile)
	// #4613: "Get N poison counters" (a ward payment). Reaching ten loses
	// the game (CR 704.5c), so it is refused like a payment of the last
	// life; short of ten it is priced on the life scale (poison_cost.go).
	if poisonCostLethal(st, c.Poison) {
		return 0, true
	}
	v -= poisonCostValue(st, c.Poison)
	// #4684: "Blight N" (Gristle Glutton), priced by what the counters
	// cost the creature the move names, as a resolving blight's pick is
	// (blightCounterCost): a 1/1 token dies of them, a wall shrugs off a
	// point. The enumerator offers one move per creature, so the policy
	// takes the cheapest.
	if b := c.Blight; b != nil {
		v -= st.blightCounterCost(st.bf[b.CardID.String()], b.N)
	}
	return v, false
}

// castBeholdExiles reports whether c's mandatory additional cost exiles
// the card its behold names (#4687): `additional_cost.behold_exile`.
func castBeholdExiles(c *protocol.CardView) bool {
	return c != nil && c.AdditionalCost != nil && c.AdditionalCost.BeholdExile
}

// castTapsPermanents reports whether a cast of c pays a mandatory "tap an
// untapped <permanent> you control" additional cost (#3868): the card's
// own cost, or the either/or branch the cast names (Disruption Protocol's
// "tap an untapped artifact you control or pay {1}"). Read off the wire's
// tap_others_options, which only that cost carries.
func castTapsPermanents(c *protocol.CardView, branch *int) bool {
	if c == nil || c.AdditionalCost == nil {
		return false
	}
	ac := c.AdditionalCost
	if branch != nil {
		if *branch < 0 || *branch >= len(ac.Branches) {
			return false
		}
		return ac.Branches[*branch].TapOthersOptions != nil
	}
	return ac.TapOthersOptions != nil
}

// phyrexianLifeFloor is the life total the policy will not pay
// Phyrexian symbols below (CR 107.4f, #1677): a move whose
// legal.MoveCost.PhyrexianLife is non-zero is declined when paying its
// whole Life would leave the seat under this number.
//
// Ten, the default Weights.DangerLife — where the quadratic danger
// term starts to bite. Above it, 2 life for a symbol the board cannot
// pay is a cheap way to cast a spell the seat would otherwise hold;
// below it the life total is what the seat is racing with, and a
// Dismember that costs 4 of the last 12 is a spell that should wait
// for the mana. A constant rather than a Config field because it is a
// rule about this one cost shape, not a weight a tier tunes.
//
// It is a floor on PAYING life, not a reason to prefer it: above the
// floor the all-mana payment still wins wherever the enumerator
// offers one, because Phyrexian life gets no payoff proxy (costValue).
const phyrexianLifeFloor = 10

// phyrexianLifeDeclined is what a Phyrexian life payment under
// phyrexianLifeFloor is worth: below passing, so the policy never
// takes it, without the "would pay its last life" reason the
// CR 704.5a refusal carries — the seat would survive, it just should
// not spend that much.
const phyrexianLifeDeclined = -1.0

// myLife is the seat's own life total, or 0 when the view does not
// carry an evaluation for it.
func (st *state) myLife() int {
	if st.myEval == nil {
		return 0
	}
	return st.myEval.Life
}

// genericCounterValue is what one counter of a kind the evaluation
// does not otherwise read (gold, charge, stun, …) is worth to lose.
// Small and positive: a counter that exists is usually there to be
// spent, which is exactly what a cost that removes it does.
const genericCounterValue = 0.25

// stationPowerPayoff is what one point of a tapped creature's power is
// worth to an ability whose cost taps it (#759) — station's charge
// counters, one per point (CR 702.184a). Small: a tenth of what the
// same point is worth swinging (Weights.Power), so the attack always
// wins before combat and the counters win after it.
const stationPowerPayoff = 0.1

// zeroXActivation prices an activation of an {X} ability announced at
// X=0 (#810). Below passing, which scores 0, because the X-sized half
// of what the ability does is nothing at X=0 — and a repeatable
// no-op the policy keeps picking is a loop the game does not let run
// (CR 732.2a).
const zeroXActivation = -1.0

// counterRemovalValue prices removing n counters of `kind` from `c`,
// as a positive cost.
//
// The two kinds the evaluation already counts are priced in its own
// units, and both carry the cliff that matters: the LAST loyalty
// counter is the whole planeswalker (CR 704.5i), and the last point of
// toughness a +1/+1 counter was holding up is the whole creature
// (CR 704.5f). That cliff is what stops a bot crewing Heart of Kiran
// by killing a 1-loyalty walker for a Vehicle it had no plan for — the
// #74 lesson, one cost component over. A -1/-1 counter removed is a
// gain. A permanent the policy cannot see (nil) is priced at the
// generic rate rather than as free.
func (w Weights) counterRemovalValue(c *protocol.CardView, kind string, n int) float64 {
	if n <= 0 {
		return 0
	}
	switch kind {
	case "loyalty":
		v := -w.loyaltyChange(c, -n)
		if c != nil && isType(c, "planeswalker") && c.Counters["loyalty"]-n <= 0 {
			v += w.permanentValue(c)
		}
		return v
	case "+1/+1":
		if c != nil && isCreature(c) && c.Toughness-n <= 0 {
			return w.permanentValue(c)
		}
		return (w.Power + w.Toughness) * float64(n)
	case "-1/-1":
		return -(w.Power + w.Toughness) * float64(n)
	}
	return genericCounterValue * float64(n)
}

// payoffOf prices what a move buys, before its declared cost.
func (p *Policy) payoffOf(st *state, m legal.Move) (float64, string) {
	switch m.Kind {
	case legal.KindPass:
		return 0, "pass"

	case legal.KindFinishBlocks:
		// #1501: a defender's "done declaring blockers", priced as
		// the pass it stands in for.
		return 0, "done blocking"

	case legal.KindLand:
		// A land drop is free, once a turn, and almost never wrong.
		// It is priced above every ordinary cast so the bot plays its
		// land BEFORE it spends the turn's mana, which is the one
		// sequencing rule that matters at this level.
		return p.landDropValue(st, m)

	case legal.KindCast:
		v, reason := p.valueOfCast(st, m)
		// #7061: the life the bot's own Teval charges for the spell
		// (own_cast_life.go).
		v, reason = p.chargeOwnCastLife(st, m, v, reason)
		// #8273: and the life an opponent's Kaervek may take for it
		// (cast_punisher.go).
		v, reason = p.chargeCastPunishers(st, m, v, reason)
		// #9987 (stack_pain.go): and the pain its mana costs, under the
		// damage already on the stack.
		v, reason = p.chargeCastPainOnStack(st, m, v, reason)
		// #9676 (extra_turn_loss.go): and the game Chance for Glory's
		// extra turn gives away.
		v, reason = p.chargeExtraTurnLoss(st, m, v, reason)
		// #9047 (chalice_counters.go): and the bot's own cards a Chalice
		// of the Void at this X would counter.
		v, reason = p.chargeChaliceLockout(st, m, v, reason)
		// #4324: haste that lets a fresh creature use its {T} ability
		// (haste_tap.go).
		if g := p.hasteTapGain(st, m); g > 0 {
			v += g
			reason += " (haste for a {T} ability)"
		}
		return v, reason

	case legal.KindActivate:
		cp := decode[activateParams](m.Params)
		// #9464, #9477 (bounce_price.go): the picks it returns to hand.
		defer p.markRowBounces(st, cp)()
		// #8649: a hand row pays for the card it discards
		// (hand_discard_row.go).
		if v, why, ok := p.handDiscardRowValue(st, m, cp); ok {
			return v, why
		}
		// #810, belt and braces. The enumerator no longer offers an
		// {X} ability at X=0 when X is the whole of what it does, so
		// this should not be reachable for such a card — but the
		// policy is the other half of the pair that kept a table
		// spinning, and a move that buys nothing has to rank below
		// passing wherever it comes from. A card with a fixed rider
		// is still offered at X=0 and still lands here; the rider is
		// worth having, so the score is a small negative rather than
		// a refusal, and a bot takes it only when there is nothing
		// better on the list.
		// #6665: a sweep of "mana value X or less" is not nothing at X=0,
		// since it takes the tokens, so it is priced by what it takes.
		if cp.XValue == 0 && st.abilityDemandsX(cp.SourceCardID, cp.AbilityIndex) &&
			!(p.cfg.PriceColoredSweeps && sweepsAtZeroX(rowPurpose(st.bf[cp.SourceCardID], cp.AbilityIndex))) {
			return zeroXActivation, "activate for X=0"
		}
		// #8418: another offered row equips the same host for less mana
		// (equip_cheaper_row.go).
		if p.costlierEquipRow(st, cp) {
			return idleEquipMove, "equip: a cheaper equip row does the same"
		}
		// #6808: ninjutsu is priced by the swap it makes (ninjutsu.go).
		if p.cfg.PriceNinjutsu {
			if v, why, ok := p.ninjutsuValue(st, cp); ok {
				return v, why
			}
		}
		// #8219: a one-shot graveyard exile waits for a graveyard worth it
		// (graveyard_exile_hold.go).
		if v, why, ok := p.graveyardExileHold(st, cp); ok {
			return v, why
		}
		// #9678: Relic's one-card exile is priced by the graveyard it picks
		// (graveyard_exile_one_card.go).
		if v, why, ok := p.oneCardGraveyardExile(st, cp); ok {
			return v, why
		}
		// #7150: a free outlet's creature the bot's end step brings back
		// (recurred_sacrifice.go).
		if v, ok := p.recurredOutletValue(st, st.bf[cp.SourceCardID], rowAt(st.bf[cp.SourceCardID], cp.AbilityIndex), cp); ok {
			return v, "activate (the end step brings its sacrifice back)"
		}
		// #7120: an outlet's counter for a creature the end step returns
		// (free_activation.go).
		if v, ok := p.recurredSacrificeValue(st, st.bf[cp.SourceCardID], rowAt(st.bf[cp.SourceCardID], cp.AbilityIndex), cp.SacrificeIDs); ok {
			return v, "activate (its sacrifice comes back at the end step)"
		}
		// #7009: a graveyard row that returns its card, priced by the
		// creature it gets back (graveyard_return.go).
		if v, why, ok := p.graveyardReturnValue(st, cp); ok {
			return v, why
		}
		// #8415: a graveyard card put on top of the library is the next
		// draw, not a card in hand (library_top_return.go).
		if v, why, ok := p.libraryTopReturnValue(st, cp); ok {
			return v, why
		}
		// #8338: a hand row that discards its card to venture
		// (venture_hand_row.go).
		if v, why, ok := p.handVentureRowValue(st, cp); ok {
			return v, why
		}
		v := p.cfg.ActivateBase
		reason := "activate"
		// ADR 0106 §1 decision 8 (owner decision 2): an "Any player may
		// activate this ability" row on a permanent somebody else
		// controls is worth only what the row DECLARES it buys this
		// seat. The generic ActivateBase is positive, and an opponent's
		// Flailing Ogre pumped or Feral Hydra grown by this seat's mana
		// is a gift; so a row with no purpose is never chosen.
		src := st.bf[cp.SourceCardID]
		across := src != nil && src.Controller != "" && src.Controller != st.me
		if across {
			pv, ok := st.anyPlayerPurposeValue(src, cp.AbilityIndex)
			if !ok {
				return anyPlayerDeclined, "another player's ability with no declared purpose"
			}
			v, reason = pv, "activate another player's ability"
		}
		// #1865 (ADR 0106 §1 amendment 2026-10-16): an ability of a SPELL
		// on the stack (Lightning Storm). Another player's spell is across
		// the table exactly as their permanent is, and held to the same
		// rule: only a declared purpose buys this seat anything. Pumping
		// an opponent's storm that may be aimed at the bot is the gift
		// owner decision 2 forbids.
		if src == nil {
			if spell := st.stack[cp.SourceCardID]; spell != nil && spell.Controller != "" && spell.Controller != st.me {
				pv, ok := st.anyPlayerPurposeValue(spell, cp.AbilityIndex)
				if !ok {
					return anyPlayerDeclined, "another player's spell's ability with no declared purpose"
				}
				v, reason, across = pv, "activate another player's spell's ability", true
			}
		}
		// #2449: moving an Equipment between the bot's own creatures
		// buys only what the new host gains (equip_move.go). Priced
		// flat, a free equip beat passing from either side for ever.
		// judged19 (clamp_draws.go): an equip that kills its new host
		// for the Equipment's death draws, Skullclamp's.
		if !across && src != nil {
			// judged37 (equip_creature.go): an Equipment that is a
			// creature falls off whatever it equips (CR 301.5c).
			if p.cfg.IdleEquipWhileCreature && equipsAsCreature(src, cp) {
				return idleEquipMove, "equip by an Equipment that is a creature, which falls off"
			}
			if cv, ok := p.clampDrawValue(st, src, cp); ok {
				return cv, "equip kills its host for the draws"
			}
			// #7146: not onto a creature it does not kill while a killing
			// equip clears the bar (clamp_draws.go).
			if cv, ok := p.clampSurvivorValue(st, src, cp, p.cfg.PassThreshold); ok && !p.cfg.ClampHostByGain {
				if cv < v {
					return cv, "equip onto a host it does not kill while another draws"
				}
			}
		}
		// #7865: nor onto a creature that leaves this turn with no
		// attack left for it to help (host_leaves.go).
		if !across && p.idleOnLeavingHost(st, src, cp) {
			return idleEquipMove, "equip onto a creature that leaves this turn"
		}
		// #7150: a haste Equipment moved onto a summoning-sick creature
		// is worth the attack it makes this turn (equip_haste.go); with
		// #7207's MoveHasteByPlan a move off one of the bot's creatures
		// is the attack planner's to judge instead (haste_equip_move.go):
		// it passes idleEquip only when the planner sends the new host.
		hastePlanned := false
		if !across {
			if pays, ruled := p.hasteMoveByPlan(st, src, cp, st.manaSpentBy(m)); ruled {
				hastePlanned = pays
			} else if hv, ok := p.equipHasteValue(st, src, cp); ok {
				return hv, "equip haste onto a fresh attacker"
			}
		}
		if !across && p.clampOntoFodder(st, src, cp) {
			return clampFodderValue, "equip onto the creature a sacrifice takes next"
		}
		// #7150: before combat, when the attack kills a seat, a move is
		// judged by the attack it leaves the bot (equip_split.go).
		if !across && !hastePlanned {
			if sv, ruled := p.equipSplitValue(st, src, cp, st.manaSpentBy(m)); ruled {
				if sv < 0 {
					return sv, "equip: the attack is better with it where it is"
				}
				return sv, "equip splits the attack for a kill"
			}
		}
		// #7626: after combat a shield Equipment is judged by the shield it
		// gives the commander (shield_commander.go).
		shieldMoved := false
		if !across {
			if pays, ruled := p.shieldAfterCombat(st, src, cp, st.manaSpentBy(m)); ruled && !pays {
				return idleEquipMove, "equip: the shield is worth more where it is"
			} else if ruled {
				shieldMoved = true
			}
		}
		if !across && src != nil && st.idleEquip(p.cfg, src, cp) && !hastePlanned && !shieldMoved {
			return idleEquipMove, "equip or reconfigure for no proven gain"
		}
		// #7938: nor is one whose mana cracks the Treasure it would
		// replace (equip_payment_attached.go).
		if !across && p.equipCracksAttached(st, src, cp, m) {
			return idleEquipMove, "equip: paying it sacrifices an attached Treasure"
		}
		// #7619: a clamp on a creature it does not kill (clamp_host.go).
		if !across {
			if cv, why, ok := p.clampHostValue(st, src, cp, m, v+p.cfg.OwnPermanentTarget); ok {
				return cv, why
			}
		}
		// #7205: nor is a move that gives the new host only what it has
		// already (attach_host.go).
		if !across && !hastePlanned && p.attachAddsNothing(st, src, cp) {
			return idleEquipMove, "equip onto a host that already has what it gives"
		}
		// #7205: a first equip is charged what the best host would gain
		// over this one (attach_host.go).
		var hostShort float64
		if !across && src != nil {
			if hs, ok := p.firstEquipShortfall(st, src, cp); ok && hs > 0 {
				hostShort = hs
				reason = "activate (a better host for it)"
			}
		}
		// #7632: a manland that has to tap itself (animate_self_paid.go).
		if !across && p.animatesTapped(st, m) {
			return tappedAnimateDeclined, "activate: it would be a tapped creature"
		}
		// #2500: an untap of its own source that costs as much mana as
		// the source makes nets nothing (untap_self.go).
		if !across && src != nil && p.selfUntapIdle(st, src, cp) {
			return idleEquipMove, "untap for no net mana"
		}
		// #7183: X can only be 0, and the row gives up its source
		// (empty_activations.go).
		if p.cfg.RefuseEmptyActivations && !across && zeroXGivesUpSource(src, rowAt(src, cp.AbilityIndex)) {
			return emptyActivation, "activate: X is 0, so it only gives up its source"
		}
		// #7626: life the bot can't gain (gain_lock.go).
		if !across && st.lockedGainToken(p.cfg, src) {
			return emptyActivation, "activate: it only gains life, and I can't gain life"
		}
		// #7439: a copy of a card exiled with the source, and none is
		// (empty_copy_rows.go).
		if p.cfg.RefuseEmptyCopyRows && !across && st.copiesNothingExiled(src, rowAt(src, cp.AbilityIndex)) {
			return emptyActivation, "activate: nothing is exiled with it"
		}
		// #8255 (maze_pick.go): a Maze at an attacker aimed at someone else.
		if p.cfg.MazeAimsAtMe && !across && src != nil && st.mazeAimedElsewhere(rowAt(src, cp.AbilityIndex), cp.Targets) {
			return emptyActivation, "activate: that attacker is not attacking me"
		}
		// #7613: a row that declares it does nothing on this board
		// (empty_when.go), and mana for a mill nothing here wants
		// (mill_plan.go).
		if row := rowAt(src, cp.AbilityIndex); !across {
			if why, empty := st.emptyRow(p.cfg, src, row, cp); empty {
				return emptyActivation, why
			}
			// #7150 (populate_new_token.go).
			if p.emptyPopulate(st, row, len(cp.Targets)) {
				return emptyActivation, "activate: no token worth populating"
			}
			if p.idleMill(st, m, row, cp.Targets) {
				return emptyActivation, "activate: milling an opponent leads nowhere"
			}
		}
		// #7362: a counter ping at a player that kills no one, from a
		// creature that is not dying (ping_body.go).
		if !across && p.pingKeepsBody(st, src, cp.AbilityIndex, cp.Targets) {
			return valueInResponse, "ping: a counter at a player that kills no one keeps the body"
		}
		// #3615 judged40: X damage whose X is counters the source does
		// not have (empty_activations.go).
		if p.cfg.ZeroXDamageIsEmpty && !across && zeroXDamageOnly(src, rowAt(src, cp.AbilityIndex)) {
			return emptyActivation, "activate: X is 0 (no counters to remove), so it deals no damage"
		}
		// #7134: a row that untaps target lands is worth the mana it nets
		// (untap_lands.go), not its picks as removal.
		if !across {
			if v, why, ok := p.landUntapValue(st, cp); ok {
				return v, why
			}
			// judged39: a row that untaps a permanent already untapped
			// (untap_permanents.go).
			if p.idleUntapPicks(st, cp) {
				return idleEquipMove, "untap a permanent that is already untapped"
			}
			// #8081: two untappers untapping each other (untap_swap.go).
			if p.untapSwapPicks(st, cp) {
				return idleEquipMove, "untap another untapper: one of the two stays tapped"
			}
			// #7644: a tap that turns a face-down attacker up
			// (face_up_tapper.go).
			if v, why, ok := p.faceUpTapValue(st, src, cp); ok {
				return v, why
			}
			// #7274: a fight between two of the bot's own creatures
			// (own_fight_row.go).
			if v, why, ok := p.ownFightRowValue(st, cp); ok {
				return v, why
			}
			// #8087: a row whose source becomes a copy of its pick until
			// end of turn (become_copy_row.go).
			if v, why, ok := p.becomeCopyRowValue(st, cp); ok {
				return v, why
			}
		}
		// #4191: one more loyalty activation for each of the bot's
		// planeswalkers (loyalty_grant.go), worth something only in its
		// own main phase with walkers to use it.
		if !across && src != nil {
			if gv, ok := st.loyaltyGrantValue(p.cfg, src, cp.AbilityIndex); ok {
				if gv < 0 {
					return gv, "extra loyalty activation it cannot use"
				}
				return gv, "extra loyalty activation for its planeswalkers"
			}
		}
		// #7579 (castable_return_row.go): a return to hand of cards the
		// bot can already cast from its graveyard.
		if !across && p.returnsOnlyCastable(st, rowAt(src, cp.AbilityIndex), cp.Targets) {
			return emptyActivation, "return to hand: already castable from the graveyard"
		}
		// #8136 (return_hand_room.go): a return to a hand the cleanup
		// would discard it from.
		if !across && p.returnPastHandRoom(st, m, src, rowAt(src, cp.AbilityIndex), cp.Targets) {
			return emptyActivation, "return to hand: no room in hand, the cleanup would discard it"
		}
		// #2777: a free activation the bot already made this turn
		// buys nothing more (free_repeat.go).
		if !across && p.repeatsFreeActivation(st, m) {
			return freeRepeat, "free activation already made this turn"
		}
		// #4980: a run to the resolution that adds mana
		// (resolution_mana.go) repeats its grant on purpose.
		rmV, rmOK := 0.0, false
		if !across {
			rmV, rmOK = p.resolutionManaValue(st, m)
		}
		// #4302: a no-amount grant the row already gave the same
		// creature this turn (temporary_effect.go).
		if !across && !rmOK && p.repeatsTemporaryGrant(st, m) {
			return redundantGrant, "grant already made this turn"
		}
		// ADR 0126 §6: a row of the bot's own that declares what it
		// does — a loot, a land search, a sweep — is priced by that, in
		// place of the flat ActivateBase, and a row that sacrifices its
		// own source pays for the source. A row with no purpose keeps
		// ActivateBase (owner decision 6).
		purposed := false
		// #5084: a row that sacrifices its source for lands, priced by
		// the turn as well as the hand (ramp_curve.go).
		curveRow := false
		// #6809: a priced +1/+1 counter on the source from a row that
		// does not tap it (source_counter.go).
		untappedCounterRow := false
		// ADR 0126's amendment of 2026-10-08: a pick the row's purpose
		// declares an entry for is priced by what the row does to it.
		rowTargets := cp.Targets
		// #7829: its pick's ward, unpaid after the ability's mana,
		// counters it (ward_activate.go).
		if !across && p.activateWardCountered(st, m, cp.Targets) {
			return wardCountered, "activate declined: its target's ward would counter it"
		}
		// #6699: a row that only destroys does nothing to an
		// indestructible permanent (destroy_targets.go).
		if p.cfg.PriceDestroyIndestructible && !across && src != nil {
			if row := rowAt(src, cp.AbilityIndex); row != nil && destroyOnlyLabel(p.cfg, row.Label) {
				rowTargets = st.dropIndestructible(rowTargets)
			}
		}
		// #8669: and what its pick's controller keeps (destroy_rows_kept.go).
		var keptWaste float64
		if !across && src != nil {
			if row := rowAt(src, cp.AbilityIndex); row != nil && destroyOnlyLabel(p.cfg, row.Label) {
				keptWaste = p.destroyRowKeptWaste(st, rowTargets)
			}
		}
		// #7253: a goad at a creature the bot already goaded does
		// nothing (goad_regoad.go).
		if p.cfg.GoadSkipsGoaded && !across && src != nil {
			if row := rowAt(src, cp.AbilityIndex); row != nil && (goadOnlyLabel(row.Label) || p.goadModeChosen(row, cp.Modes)) {
				rowTargets = st.dropRegoads(rowTargets)
			}
		}
		// #7627: an untap row's pick that is already untapped
		// (untap_up_to.go).
		if p.cfg.UntapPicksSkipUntapped && !across && src != nil {
			var idle bool
			rowTargets, idle = st.untapRowPicks(p.cfg, m, rowPurpose(src, cp.AbilityIndex), rowTargets)
			if idle {
				return emptyActivation, "activate: every pick is untapped, the untap does nothing"
			}
		}
		// #7022: a steal from the opponent the attack kills this turn
		// (owner_leaves.go).
		if row := rowAt(src, cp.AbilityIndex); !across && row != nil && stealLabel(row.Label) && p.onlyDoomedSteals(st, rowTargets) {
			return valueInResponse, "steal: it leaves with its owner this turn"
		}
		// #8570: a steal row at a permanent the bot already controls
		// (own_steal.go).
		if !across && p.stealRowOnlyOwn(st, rowAt(src, cp.AbilityIndex), cp.Targets) {
			return emptyActivation, "activate: it steals only what we already control"
		}
		// #6715, #6763: "+X/+X or -X/-X" prices an opposing creature
		// only when -X/-X kills it (target_outcomes.go).
		if p.cfg.PriceTargetOutcomes && !across && src != nil {
			rowTargets = st.dropUnkilledShrinks(src, rowAt(src, cp.AbilityIndex), rowTargets)
		}
		// #6809: Chatterfang's "+X/-X" kills a pick of toughness X or
		// less (plus_minus_x.go).
		var pmV float64
		pmPriced := false
		if !across && src != nil {
			rowTargets, pmV, pmPriced = st.plusMinusXPicks(p.cfg, rowAt(src, cp.AbilityIndex), cp.XValue, rowTargets)
		}
		// #6968: a row that only taps its pick is worth what the tap
		// stops, not removal (tap_targets.go).
		var tapV float64
		if p.cfg.PriceTapPicks && !across && src != nil {
			if row := rowAt(src, cp.AbilityIndex); row != nil && tapOnlyLabel(row.Label) {
				// #7319 (tap_stops.go): a tap of the bot's own permanent
				// stops nothing.
				if p.cfg.TapStopsAttackers && st.tapsOwn(cp.Targets) {
					return emptyActivation, "activate: the tap only taps my own permanent"
				}
				var picks []*protocol.CardView
				rowTargets, picks = st.splitTapPicks(rowTargets)
				tapV = p.tapPicksValue(st, picks)
			}
		}
		// #8302: a Labyrinth of Skophos at an attacker aimed at someone
		// else (combat_removal_pick.go).
		if p.cfg.CombatRemovalAimsAtMe && !across && src != nil {
			if combatRemovalRow(rowAt(src, cp.AbilityIndex)) && st.combatRemovalElsewhere(cp.Targets) {
				return emptyActivation, "activate: that attacker is not attacking me"
			}
		}
		// #9469: nor at a blocker in a fight between two other seats
		// (combat_removal_blocker.go).
		if !across && src != nil && combatRemovalRow(rowAt(src, cp.AbilityIndex)) {
			if v, ok := p.theirBlockerRemoval(st, cp.Targets); ok {
				if v <= 0 {
					return emptyActivation, "activate: that fight is between two other players"
				}
				rowTargets = nil
				tapV += v
			}
		}
		// #7627: a row that declares it only taps (tap_entries.go).
		if !across && src != nil {
			v, ok := p.tapRowValue(st, rowAt(src, cp.AbilityIndex), rowTargets)
			if !ok {
				// #9596 (tap_mode.go): or its chosen bullet declares it.
				v, ok = p.tapModeValue(st, rowAt(src, cp.AbilityIndex), cp.Modes, rowTargets)
			}
			if ok {
				if v <= 0 {
					return valueInResponse, "tap: it stops nothing"
				}
				rowTargets = nil
				tapV += v
			}
		}
		// #9466: a row that stops its pick attacking or blocking this turn
		// (restrict_rows.go).
		if !across && src != nil {
			if v, ok := p.restrictRowValue(st, src, rowAt(src, cp.AbilityIndex), rowTargets); ok {
				if v <= 0 {
					return valueInResponse, "restrict: it stops nothing"
				}
				rowTargets = nil
				tapV += v
			}
		}
		// #7627: a goad is worth what it stops (goad_rows.go).
		goadRow := false
		if !across && src != nil {
			var gv float64
			if gv, goadRow = p.goadRowPicks(st, rowAt(src, cp.AbilityIndex), cp.Modes, rowTargets); goadRow {
				rowTargets = nil
				tapV += gv
			}
		}
		// #7620: a row that taps and stuns its pick (stun_rows.go).
		stunned := false
		if p.cfg.PriceStunRows && !across && src != nil {
			if row := rowAt(src, cp.AbilityIndex); row != nil {
				if n := stunsTarget(row); n > 0 {
					var picks []*protocol.CardView
					rowTargets, picks = st.splitTapPicks(rowTargets)
					if stunned = len(picks) > 0; stunned {
						tapV += p.stunPicksValue(st, picks, n)
						reason += stunNote(n)
					}
				}
			}
		}
		// #6715: a Beneficial clause's pick that helps an opponent
		// (beneficial_pick.go).
		var benefitV float64
		if p.cfg.PriceBeneficialRows && !across {
			bsrc := src
			if bsrc == nil {
				bsrc = st.graveyard[cp.SourceCardID]
			}
			if bsrc == nil {
				// #9522: reinforce, activated from the hand.
				bsrc = st.handCard(cp.SourceCardID)
			}
			var opposing []targetRef
			rowTargets, opposing = st.splitBeneficialOpposing(p.cfg, bsrc, cp.AbilityIndex, rowTargets)
			benefitV = st.beneficialPickValue(p.cfg, opposing, nil)
			// #9522: a row whose every pick is an opponent's permanent it
			// helps, and that does nothing else priced. The flat gift
			// charge is less than ActivateBase for a small creature, so
			// leftover mana still bought it.
			if st.onlyGifts(cp.Targets, opposing) {
				var ps purposeSet
				ps.add(rowPurpose(bsrc, cp.AbilityIndex))
				if !p.purposePriced(ps) {
					return emptyActivation, "activate: it only helps an opponent's permanent"
				}
			}
		}
		// #7448: a prevention shield's pick of an opponent's permanent, or
		// of an opponent, helps that opponent (prevent_shield_pick.go).
		if p.cfg.PreventShieldsHelpPick && !across && src != nil {
			if row := rowAt(src, cp.AbilityIndex); row != nil && preventShieldLabel(row.Label) {
				var opposing []targetRef
				rowTargets, opposing = st.splitHelpsOpponent(rowTargets)
				benefitV += st.beneficialPickValue(p.cfg, opposing, nil)
			}
		}
		// judged32: "becomes an artifact creature with power and toughness
		// each equal to its mana value" kills only a 0 (mv_animate.go).
		var animV float64
		if p.cfg.PriceManaValueAnimate && !across && src != nil {
			if row := rowAt(src, cp.AbilityIndex); row != nil && manaValueAnimateLabel(row.Label) {
				rowTargets, animV = st.splitManaValueAnimatePicks(rowTargets, p.cfg.ManaValueAnimateSparesOwn, p.cfg.ManaValueAnimateTappedOwn)
			}
		}
		// #10364 (elk_row.go): Oko's +1 at the bot's own permanent, by
		// the vanilla body it becomes.
		var elkV float64
		if !across && src != nil {
			rowTargets, elkV = p.splitElkPicks(st, rowAt(src, cp.AbilityIndex), rowTargets)
		}
		// #8442: a row that doubles the counters on its target, by what
		// the doubling adds there (double_counter_row.go).
		var dblV float64
		if !across && src != nil {
			rowTargets, dblV = p.doubleCounterRowPicks(st, src, cp.AbilityIndex, rowTargets)
		}
		// #7694: an activated fight at an opponent's creature is worth
		// what the fight does (own_fight_row.go).
		var fightV float64
		if !across {
			// #7892: a fighter that pays back the damage it is dealt
			// (fight_reflect.go).
			var reflected bool
			if rowTargets, fightV, reflected = p.reflectFightPicks(st, cp, rowTargets); !reflected {
				rowTargets, fightV, _ = p.opposingFightPicks(st, cp, rowTargets)
			}
		}
		// #7421 (mode_player_pick.go): an undeclared bullet's pick of
		// another player on a row declared `value` is no damage.
		if !across && src != nil {
			rowTargets = p.dropUndeclaredModePlayerPicks(st, rowAt(src, cp.AbilityIndex), cp.Modes, rowTargets)
		}
		if !across && src != nil {
			st.grantPay = grantPayOf(src, activatedRow(src, cp.AbilityIndex), cp.XValue)
			if pv := rowPurpose(src, cp.AbilityIndex); pv != nil {
				st.moveDraws = pv.Draws
			}
			st.flickerTaps = flickersTapped(rowAt(src, cp.AbilityIndex)) // #9691 (tapped_flicker.go)
		}
		targetV, targetsPriced := p.pricedTargetsHarm(st, rowTargets, func(t targetRef) bool {
			// #7274 (own_removal_row.go): an undeclared destroy or
			// exile row's pick of the bot's own permanent.
			return rowHarmful(src, cp.AbilityIndex, t) || p.removalRowHarmsOwn(src, cp.AbilityIndex, t)
		}, func(t targetRef) *protocol.TargetPurposeView {
			return p.countedLossEntry(st, entryAtDrawsX(entryAtX(p.giftEntry(st, rowEntryFor(src, cp.AbilityIndex, t), cp.XValue), cp.XValue, p.cfg.PriceXPumps), cp.XValue, p.cfg.PriceTargetDrawsX))
		}, nil, src)
		st.grantPay, st.moveDraws, st.flickerTaps = nil, 0, false
		targetV += benefitV + tapV + pmV + animV + elkV + fightV + dblV - keptWaste
		// #9449: what removing an exile's source keeps (undone_exiles.go).
		if !across {
			targetV += p.rowUndoneExiles(st, src, cp)
			// #9926: a land of the bot's own for one opponent's plain
			// land, at a table of several (land_trade.go).
			targetV -= p.landTradeShare(st, src, rowAt(src, cp.AbilityIndex), rowTargets, targetV)
		}
		if pmPriced {
			targetsPriced = true
		}
		if !across {
			var ps purposeSet
			ps.add(rowPurpose(src, cp.AbilityIndex))
			// #7898 (beneficial_pick.go): Fertilid's land goes to the
			// player it picks.
			st.landsToPick(p.cfg, src, cp, &ps)
			// #7081: a land put from the hand needs one there.
			st.handLands(p.cfg, &ps, nil)
			ps.targetsPriced = targetsPriced
			// #6790: Greater Good draws the sacrificed creature's power.
			st.countSacrificedDraws(&ps, cp.SacrificeIDs)
			row := rowAt(src, cp.AbilityIndex)
			// #6809: every land card in the bot's graveyard, counted from
			// the view (graveyard_lands.go).
			if n, ok := p.graveyardLands(st, row); ok {
				if n == 0 {
					return idleGraveyardLands, "return lands: none in the graveyard"
				}
				ps.lands += n
			}

			// #6696 (landfall_library.go): a fetch or a land search whose
			// lands and landfall rows empty the library.
			if p.searchDecks(st, ps) {
				return suicideValue, "activation declined: its search and landfall empty the library"
			}
			// #8237 (library_floor_lands.go): or take it under the clock's floor.
			if p.searchUnderFloor(st, ps) {
				return millCostDeclined, "activation declined: its search and landfall take the library under the clock's floor (#8237)"
			}

			answerOnly := p.cfg.PriceAnswers && p.cfg.PriceAnswerOnlyRows && row != nil &&
				len(cp.Targets) == 0 && defensiveAnswerOnly(row.Purpose)
			// #7172 (fog_removal.go): a Fog creature against a lethal
			// attack, blocks known or removal taking it first.
			if p.fogBeforeRemoval(st, src, row) {
				return shieldLethalSave, "fog: sacrificed to prevent a lethal attack's combat damage"
			}
			// save_row_combat.go (Config.SaveRowsSaveCombatDeaths): after
			// blocks, the bot's creatures this combat's damage kills.
			if answerOnly {
				if v, ok := p.saveRowCombatValue(st, src, row); ok {
					return v, "save: keeps my creatures through combat damage"
				}
			}
			if answerOnly && len(st.view.StackItems) == 0 {
				return valueInResponse, "defensive answer: nothing on the stack to answer"
			}
			// #7112: a strip of the opponents' hexproof and indestructible
			// (Shadowspear) does nothing by itself, so it waits as the
			// `restrict` row it used to be declared as did.
			if p.cfg.PriceAnswers && p.cfg.PriceAnswerOnlyRows && row != nil && row.Purpose != nil && row.Purpose.StripsProtection {
				return valueInResponse, "strips protection: nothing follows it"
			}
			// #6615: a crew with no attack or block left this turn.
			if p.cfg.PriceIdleCrew && st.idleCrew(src, row) {
				return idleCrewValue, "crew: nothing to attack or block with this turn"
			}
			// #3615: a toughness-only self pump outside combat with
			// nothing on the stack at its source (idle_pump.go).
			if p.cfg.PriceAnswers && p.cfg.PriceIdlePumps && len(cp.Targets) == 0 && st.idleToughnessPump(src, row, p.cfg.RemovalConfidence) {
				return valueInResponse, "toughness pump: nothing to stop"
			}
			// #7274: a combat keyword for its own source after the bot's
			// combat (idle_keyword_grant.go).
			if p.cfg.IdleKeywordGrants && len(cp.Targets) == 0 && st.idleKeywordGrant(src, row, p.cfg.RemovalConfidence) {
				return valueInResponse, "combat keyword: no combat left this turn"
			}
			// #7573: a power pump or an evasion grant after the turn's
			// combat, or a combat grant with no creature in combat
			// (idle_combat_rows.go).
			if p.cfg.IdleCombatRows && len(cp.Targets) == 0 {
				if st.idleAfterCombatGrant(src, row) {
					return valueInResponse, "combat grant: the turn's combat is over"
				}
				if st.idleNoCombatRow(src, row) {
					return valueInResponse, "combat grant: no creature is in combat"
				}
			}
			// #7629: a Seal's damage at a face out of reach (seal_burn.go).
			if p.sealBurnOutOfReach(st, src, row, cp.Targets) {
				return valueInResponse, "burn: keep it for a creature"
			}
			// #8010: "can't attack or block this turn" once the turn's
			// blocks are declared (idle_restrict.go).
			if p.cfg.IdleRestrictRows && st.idleRestrictRow(row) {
				return valueInResponse, "restrict: this turn's blocks are declared"
			}
			// #3146: a fetch land keeps the flat ActivateBase, and the
			// lands it puts down add what the bot's landfall payoffs pay
			// (landfall.go). Its declared lands are read nowhere else.
			if len(cp.Targets) == 0 && st.fetchRow(src, row, ps) {
				if p.cfg.PriceFetchLandfall {
					v += p.fetchLandfallValue(st, ps)
					// #8239 (fetch_own_land.go): the land it puts down taps.
					v += p.fetchOwnLandValue(st, src, row, ps)
					reason = "activate fetch"
				}
				ps = purposeSet{}
			}
			// #9698 (goad_mode.go): a chosen goad bullet isn't the row's
			// declared answer and draw.
			if goadRow && p.goadModeChosen(row, cp.Modes) {
				ps = purposeSet{}
			}
			if p.purposePriced(ps) {
				v, reason, purposed = p.purposeValue(st, ps, cp.XValue, nil, false), "activate (declared purpose)", true
				// #9043 (activated_sweep_net.go): a partial wipe at half of
				// the whole wipe's price.
				v -= p.activatedSweepExcess(st, ps, cp.XValue)
				// #8946 (energy_x_draw.go): an energy X draw past the hand's room.
				v -= p.energyXDrawWaste(st, row, cp.XValue)
				// #7632 (searched_land_drop.go): a landcycling's land is
				// this turn's drop. Only a declared one: Knight of the
				// Reliquary's row declares `lands` and `tutors` for one land.
				if ps.tutorsLandToHand > 0 {
					v += p.searchedLandDropValue(st, src, ps)
				}
				// #7150 (land_return.go): what a return of the graveyard's
				// lands pays besides the lands.
				v += p.landReturnPayoffs(st, src, row)
				// #7090 (sweep_drains.go): an activated sweep, a
				// planeswalker's minus, pays the death drains it sets
				// off, as a cast one does.
				if p.cfg.PriceActivatedSweepDrains && p.cfg.PriceSweeps && len(ps.sweeps) > 0 {
					dv, refuse := p.sweepDrainCost(st, ps.sweeps, cp.XValue, ps.sweepSpares)
					if refuse {
						return suicideValue, "activate declined: the death drains it sets off would kill the bot"
					}
					v -= dv
					// #9044 (sweep_life_joined.go): with the life the row costs.
					if p.cfg.PriceSweepDrains {
						dv, refuse = p.joinedSweepLife(st, []int{moveLife(m)}, []int{st.sweepDrainLoss(ps.sweeps, cp.XValue, ps.sweepSpares, p.cfg.DrainOthersOnly)})
						if refuse {
							return suicideValue, "activate declined: the life it pays and its deaths' drains would take it below the floor"
						}
						v -= dv
					}
				}
				// #8368 (sweep_stops_kill.go): at low life, the wipe that
				// stops the attack that kills the bot next, as a cast one.
				if p.cfg.ActivatedSweepStopsNextKill {
					if sv, why := p.sweepStopsKillValue(st, src, ps.sweeps, cp.XValue, ps.sweepSpares); sv > 0 {
						v += sv
						reason += why
					}
				}
				// A row that taps a creature pays for it below, by when the
				// tap happens (tapCreatureCost): a loot before combat
				// costs the attack it replaces.
			}
			// #8300 (extra_combat_cast.go): a row's added combat whose
			// attackers it declares is priced by the attacks it adds, in
			// place of the flat ActivateBase.
			if ec, ok := p.extraCombatRowValue(st, ps); ok && !across {
				if purposed {
					v += ec
				} else {
					v = ec
				}
				reason = "activate (an added combat)"
			}
			// #7620: a card for each opponent who lost life this turn
			// (after_combat_rows.go) keeps the flat price for the rest of
			// the row, which nothing declares.
			if p.lifeLossDrawRow(row) {
				v += p.cfg.ActivateBase
				reason = "activate (a card for each opponent who lost life)"
			}
			// #6788: a loot that would throw away a card the bot can cast
			// in this window waits for the cast (cast_before_loot.go).
			if purposed {
				if c := p.castableDiscardCost(st, ps.discards); c > 0 {
					v -= c
					reason += " (discards a card it can cast first)"
				}
			}
			if purposed && p.cfg.PriceRampCurve && rampCurveRow(row, ps) {
				if c := p.rampCurveValue(st, ps.lands); c > 0 {
					v += c
					reason += " (ramp curve)"
				}
				curveRow = true
			}
			// #7081 (precon_rows.go): an Aura's "exile enchanted
			// creature", worth the creature it is on.
			if hv, why, ok := p.hostExileValue(st, src, row); ok {
				if hv <= 0 {
					return valueInResponse, why
				}
				if !purposed {
					v, purposed = 0, true
				}
				v, reason = v+hv, why
			}
			// #5083: the +1/+1 counters the row puts on its own source
			// (source_counter.go), in place of the flat ActivateBase.
			if cv, ok := p.sourceCounterValue(st, src, row, cp.XValue); ok {
				// #6809: a row that does not tap its source gives up no
				// blocker (source_counter.go).
				untappedCounterRow = p.cfg.PriceUntappedSourceCounters && !row.TapCost
				if !purposed {
					v, reason, purposed = 0, "activate (counter on its source)", true
				}
				// #7837: the counter goes nowhere when the move
				// sacrifices its source (sacrificed_source_counter.go).
				if p.cfg.SourceCounterSkipsSacrificedSource && sacrificesSource(src.InstanceID, cp.SacrificeIDs) {
					cv = 0
					reason += ", which it sacrifices"
				}
				v += cv
			}
			// #4320: a pump of every creature the bot controls until end
			// of turn (team_pump.go), worth the attack it adds this turn,
			// in place of the flat ActivateBase.
			// #8338: a row that ventures, at the room it would enter
			// (venture_value.go), in place of the flat ActivateBase.
			if row != nil && row.Purpose != nil {
				if vv := p.ventureValue(st, row.Purpose.Ventures); vv > 0 {
					if !purposed {
						v, reason, purposed = 0, "activate (venture)", true
					}
					v += vv
				}
				// #8338: a row that takes the initiative, at the crown
				// it takes (initiative_rows.go).
				if iv := p.initiativeTakeValue(st, row.Purpose); iv > 0 {
					if !purposed {
						v, reason, purposed = 0, "activate (take the initiative)", true
					}
					v += iv
				}
			}
			// #8338: the ventures the activation sets off on the bot's
			// own triggers: a Clue beside Thorough Investigation,
			// Immovable Rod's untap (venture_activation.go).
			if av := p.ventureActivationValue(st, src, row, cp.SacrificeIDs); av > 0 {
				v += av
				reason += " (sets off a venture)"
			}
			if tv, ok := p.teamPumpValue(st, src, row); ok {
				if !purposed {
					v, reason, purposed = 0, "activate (team pump)", true
				}
				v += tv
			}
			// #6809: "this creature can't be blocked this turn", worth
			// the attack it opens (self_evasion.go), in place of
			// ActivateBase.
			if ev, ok := p.selfEvasionValue(st, src, row, len(cp.Targets)); ok {
				v, reason, purposed = ev, "activate (unblockable this turn)", true
			}
			// #7554: "gains your choice of reach, trample, or haste", worth
			// the best of them now (keyword_choice.go), in place of
			// ActivateBase.
			if kv, ok := p.keywordChoiceValue(st, src, row, len(cp.Targets)); ok {
				v, reason, purposed = kv, "activate (keyword of my choice)", true
			}
			// #6665: a row that animates the bot's own land is worth the
			// animated land's attack (animate_attack.go), in place of
			// ActivateBase; its target is not priced again as a benefit.
			if av, ok := p.animateAttackValue(st, src, row, cp.Targets); ok {
				v, reason, purposed = av, "activate (animate to attack)", true
				targetV = 0
			}
			// #7041: Bident of Thassa's forced attack, worth the active
			// opponent's blockers it taps for the bot's turn
			// (forced_attack.go), and below passing when it forces nothing.
			if fv, why, ok := p.forcedAttackValue(st, row); ok {
				if fv == idleForcedAttack {
					return idleForcedAttack, why
				}
				v, reason, purposed = fv, why, true
			}
			// #7080: a Class's level-up is worth what the level adds
			// (class_level.go), in place of ActivateBase.
			if lv, ok := p.classLevelValue(st, src, row); ok {
				v, reason, purposed = lv, "activate (Class level: what it adds)", true
			}
			// #8351, #8352: a creature land's own animation is worth its
			// attack, or a block that stops lethal damage (land_animate.go),
			// in place of ActivateBase.
			if lv, why, ok := p.landAnimateValue(st, src, row, len(cp.Targets)); ok {
				v, reason, purposed = lv, why, true
			}
			// A crew before attackers is worth the crewed Vehicle's
			// attack (crew_attack.go), in place of ActivateBase.
			if cv, ok := p.crewAttackValue(st, src, row); ok {
				v, reason, purposed = cv, "activate (crew to attack)", true
			}
			// #6851: a saddle before attackers is worth what the saddled
			// attack pays (saddle_attack.go), in place of ActivateBase.
			if sv, ok := p.saddleAttackValue(st, src, row); ok {
				v, reason, purposed = sv, "activate (saddle to attack)", true
			}
			// #6595: a doubling of the +1/+1 counters on the bot's
			// creatures (team_counters.go), in place of ActivateBase.
			if cv, ok := p.teamCountersValue(st, src, row); ok {
				v, reason, purposed = cv, "activate (double the team's counters)", true
			}
			// #3615: each opponent sacrifices a creature (edict_row.go),
			// in place of ActivateBase.
			if ev, ok := p.edictRowValue(st, src, row, len(cp.Targets)); ok {
				v, reason, purposed = ev, "activate (each opponent sacrifices a creature)", true
			}
			// #7081: "you may sacrifice a creature. When you do, …"
			// (row_sacrifice_payoff.go), in place of ActivateBase.
			if sv, ok := p.rowSacrificePayoffValue(st, src, row); ok {
				v, reason, purposed = sv, "activate (sacrifice for its payoff)", true
			}
			// #6665: each opponent discards (opponent_discard.go).
			if dv, ok := p.opponentsDiscardValue(st, row); ok {
				if !purposed {
					v, purposed = 0, true
				}
				v += dv
				reason = "activate (each opponent discards)"
			}
			// #6665: the next spell this turn paid in life
			// (next_spell_life.go), in place of ActivateBase.
			if nv, ok := p.nextSpellLifeValue(st, m, row); ok {
				v, reason, purposed = nv, "activate (next spell paid in life)", true
			}
			// #7896: the next spell made cheaper, by the card it lets
			// the bot cast (next_spell_cheaper.go).
			if nv, ok := p.nextSpellCheaperValue(st, m, row); ok {
				v, reason, purposed = nv, "activate (the next spell costs less)", true
			}
			// #6665: a +1/+1 counter on each of the bot's creatures.
			if cv, ok := p.teamCountersPutValue(st, src, row); ok {
				v, reason, purposed = cv, "activate (counters on the team)", true
			}
			// #7120: a counter on each other creature for a free tap
			// (free_activation.go).
			if cv, ok := p.freeTeamCountersValue(st, src, row); ok {
				v, reason, purposed = cv, "activate (counters on the team, the tap is free)", true
			}
			// #7150: a counter moved onto another creature
			// (counter_move.go), in place of ActivateBase and the pick's
			// flat price.
			if cv, ok := p.counterMoveValue(st, src, row, cp); ok {
				v, reason, purposed = cv, "activate (a counter moved to a better creature)", true
				targetV = 0
			}
			// #6665: creature tokens its source's counters count
			// (victim_dies.go): Twitching Doll's Spiders.
			if tv, ok := p.countedTokensRowValue(st, src, row); ok {
				if !purposed {
					v, purposed = 0, true
				}
				v += tv
				reason = "activate (tokens its source counts)"
			}
			// #6715: a +1/+1 counter on each creature that entered this
			// turn (entered_counters.go).
			if cv, ok := p.enteredCountersValue(st, src, row); ok {
				v, reason, purposed = cv, "activate (counters on what entered this turn)", true
			}
			// #6693: a team's base X/X until end of turn (team_base_x.go),
			// priced by the combat it changes, in place of the {X} proxy.
			if bv, ok := p.teamBaseXValue(st, src, row, cp.XValue); ok {
				v, reason, purposed = bv, "activate (team X/X)", true
			}
			// #6665, #7041: a free play from exile, a creature put onto the
			// battlefield, a drain on a mode or a free cast off the library
			// (unused_rows.go).
			if sv, why, ok := p.unusedRowsValue(st, src, row, cp.Modes, st.openManaOf(st.me)-st.moveManaCost(m)); ok {
				if sv <= 0 {
					return valueInResponse, why
				}
				v, reason, purposed = sv, why, true
			}
			// #6665: a card exiled with its source, traded for a token
			// (exiled_card_tokens.go).
			if tv, ok := p.exiledCardTokenValue(st, src, row); ok {
				v, reason, purposed = tv, "activate (a token for an exiled card)", true
			}
			// #8194: a token copy of a creature card exiled with its
			// source, worth that copy (exiled_copy_token.go).
			if cv, why, ok := p.exiledCopyTokenValue(st, src, row); ok {
				v, reason, purposed = cv, why, true
			}
			// #4980: the mana the run's last resolution returns, which
			// the bot's hand can spend (resolution_mana.go).
			if rmOK {
				if !purposed {
					v, purposed = 0, true
				}
				v += rmV
				reason = "activate (mana on a counted resolution)"
				if targetV < 0 && st.ownPicksOnly(cp.Targets) {
					targetV = 0
				}
			}
			// #4978: a rider on a row that declares nothing else priced
			// is added to ActivateBase (riders.go), and such a row pays
			// for its source like a priced one: a Hidden Cave's discover
			// does not come with a free land.
			rider := p.unpricedRiderValue(st, ps, nil)
			// #7041: a modal row's best bullet's riders (Cayth's populate
			// or proliferate, populate_proliferate.go).
			if !purposed {
				if mv, ok := p.modalRowRiderValue(st, row); ok && mv > 0 {
					rider += mv
					reason = "activate (its best mode)"
				}
			}
			v += rider - p.populateCounterCost(st, row, cp)
			// #7655: a mill that takes an opponent's last card
			// (decking_mill.go).
			if dv, why := p.deckingMillValue(st, rowPurpose(src, cp.AbilityIndex)); dv > 0 {
				v += dv
				reason += why
			}
			// #7080 (food_life.go): what eating a Food pays the bot's
			// life-gain payoffs, or the wait for the next once-a-turn one.
			fv, waits := p.foodPayoff(st, src, row)
			if waits {
				return valueInResponse, "food: its payoff has fired this turn"
			} else if fv > 0 {
				v += fv
				reason = "activate (food for a life-gain payoff)"
			} else if p.foodKeptAsFuel(st, src, row) {
				// #8193 (food_fuel.go): a Food another row's cost sacrifices.
				return valueInResponse, "food: fuel for another row's sacrifice cost"
			}
			// #3027: a targeted row also pays for sacrificing its source.
			// Its target value cannot justify treating the source as free:
			// Strip Mine targeting itself would otherwise beat passing.
			// #4318: purely defensive rows pay this cost in response too;
			// other untargeted rows without a priced purpose retain their proxy.
			// #7079: a granted row that sacrifices a nontoken source pays
			// for it as well (granted_sacrifice.go), and so does a
			// nontoken creature's own (creature_self_sacrifice.go).
			if row != nil && row.SacrificeSelf && (purposed || len(cp.Targets) > 0 || answerOnly || rider > 0 || p.grantedSacrificeCharged(src, row) || p.ownCreatureSacrificeCharged(src, row)) {
				charge := p.selfSacrificeCost(st, src)
				// #9993 (one_shot_kept.go): a spent one-shot's untargeted
				// bullet pays what keeping it is worth.
				if kept, ok := p.keptOneShotCost(st, src, row, m, len(cp.Targets), v); ok && kept < charge {
					charge = kept
					reason += " (a one-shot's use kept for later)"
				}
				v -= charge
			}
			// #7421 (mode_player_pick.go): a chosen undeclared bullet
			// that sacrifices its source in its words pays for it too.
			if p.modeSacrificesSource(row, cp.Modes) {
				v -= p.selfSacrificeCost(st, src)
			}
			// #7671 (last_mana_tap.go): and for the mana ability it leaves
			// with nothing to tap.
			v -= p.lastManaTapCost(st, src, row)
			// ADR 0142 decision 6 (answers.go): a row declared `value`
			// waits for the stack, and a protect, pump or prevent row on
			// a creature the stack would remove is priced by what it
			// saves.
			if p.cfg.PriceAnswers {
				if p.valueWaits(st, src, row, cp) {
					return valueInResponse, "declared value: waits for the stack"
				}
				if saved, why, ok := p.answerSave(st, src, row, cp); ok && saved > v {
					v, reason = saved, why
				}
				// #2939 gap 3: a row that saves the bot's other permanents.
				if saved, why, ok := p.answerSaveOthers(st, src, row, cp); ok && saved > v {
					v, reason = saved, why
				}
			}
		}
		// #2028: a row that returns its own source to hand pays for the
		// part of the permanent it gives up (selfReturnCost), purposed or
		// not. It is a cost the row prints, like a tap, and an unpriced
		// one would bounce Gossamer Chains at any unblocked creature for
		// the flat ActivateBase.
		if !across {
			if row := rowAt(src, cp.AbilityIndex); row != nil && (row.ReturnSelf || row.BottomSelf) {
				v -= st.selfReturnCost(src)
			}
			// #3615 judged44: a row that exiles its own source from the
			// battlefield gives it up as a sacrifice does
			// (exile_self_cost.go).
			if row := rowAt(src, cp.AbilityIndex); p.exileSelfCharged(st, src, row) {
				v -= p.selfSacrificeCost(st, src)
			}
			// #4000: a row that exiles the permanent granting it (The
			// Dominion Bracelet) gives that permanent up, priced as an
			// exiled permanent is below.
			if row := rowAt(src, cp.AbilityIndex); row != nil && row.ExileGrantor && row.GrantedBy != nil {
				if g := st.bf[row.GrantedBy.ID]; g != nil {
					v -= st.permanentValue(g)
				}
			}
		}
		if goadRow && !purposed {
			v -= p.cfg.ActivateBase
		}
		v += targetV - hostShort
		// #7620: loyalty the bot won't live to use (doomed_loyalty.go).
		if !across && (purposed || targetsPriced || stunned) {
			if back := p.doomedLoyaltyBack(st, src, m); back > 0 {
				v += back
				reason += " (loyalty it won't live to use)"
			}
		}
		// ADR 0126 §7: priced by the chance the bot would have kept
		// each permanent, less its death payoffs (sacrifice.go).
		v -= p.sacrificeCost(st, cp.SacrificeIDs) + p.costLandColors(st, cp.SacrificeIDs)
		// #8554: and the bot's commander its recast (outlet_commander.go).
		v -= p.outletCommanderCharge(st, cp.SacrificeIDs)
		// #9470: and what a creature makes, or a stolen commander
		// (sacrificed_engine_cost.go).
		v -= p.sacrificedEngineCharge(st, cp.SacrificeIDs)
		v += p.clampSacrificeCredit(st, cp.SacrificeIDs)
		// #4799: an Equipment unattached to pay the cost stays on the
		// board and can be attached again, so it costs part of itself,
		// the share a bounced permanent costs.
		for _, id := range cp.UnattachIDs {
			if c := st.bf[id]; c != nil {
				v -= bounceShare * st.permanentValue(c)
			}
		}
		// #8069: a token returned to pay the cost is gone
		// (activation_return_cost.go).
		v -= p.activationReturnCost(st, rowAt(src, cp.AbilityIndex), cp.ReturnIDs)
		// #1600: a permanent exiled to pay the cost leaves the board as
		// surely as a sacrificed one, so it costs the same.
		for _, id := range cp.ExilePermanentIDs {
			if c := st.bf[id]; c != nil {
				// ADR 0142 decision 6: a `sac_outlet` row's exiled
				// creature is priced like a sacrificed one.
				if ev, ok := p.exiledOutletCost(st, rowAt(src, cp.AbilityIndex), c); ok {
					v -= ev
					continue
				}
				v -= st.permanentValue(c)
				continue
			}
			// ADR 0137: a craft material from the graveyard is fuel,
			// priced as the exile-N-cards cost below prices it.
			v -= p.fuelValue(st, id)
		}
		// #1297: an exile-N-cards cost spends real cards — a graveyard
		// card the seat might have recast, a card in hand. One price
		// for both, and it is the SAME one the enumerator ordered the
		// payment by (Options.OrderCostFuel), so the payment offered is
		// the one priced cheapest and the two cannot disagree — escape's
		// argument (#1013), one cost site over.
		for _, id := range cp.ExileIDs {
			v -= p.fuelValue(st, id)
		}
		// #2016: the cards a "Discard N cards" cost throws away, priced
		// as a cast's additional-cost discard is (discardCost: what each
		// is worth to the bot, a late land cheap, the last land dear),
		// less any discard payoff the bot's own permanents pay.
		v -= p.discardsCost(st, cp.SourceCardID, cp.DiscardIDs)
		// #2016: a keyword counter the source already has the keyword
		// for buys nothing (CR 122.1b), so the price paid is all loss.
		if src != nil && !across && redundantKeywordCounter(src, cp.AbilityIndex) {
			v += redundantCounterPenalty
			reason = "activate (redundant counter)"
		}
		// An {X} ability does more the bigger X is, and the
		// enumerator has already picked the largest X the seat can
		// actually pay (legal/abilities.go) — so the policy never
		// chooses X, it only prices the one on offer. Same
		// mana-value proxy the instant / sorcery branch of
		// valueOfCast uses, for the same reason: with no oracle text
		// on the wire, what the ability cost is the best available
		// signal for what it does.
		if cp.XValue > 0 && !purposed {
			v += p.cfg.SpellPerMana * float64(cp.XValue)
		}
		if src != nil && !across && isCreature(src) && !src.Tapped {
			// Tapping a creature for an ability costs us a blocker,
			// priced by when it happens (ADR 0126 §5) when the row's
			// cost really taps it. A row that does not tap keeps the
			// flat price it always had.
			if row := activatedRow(src, cp.AbilityIndex); row != nil && row.TapCost {
				v -= p.tapCreatureCost(st, src)
			} else if !curveRow && !untappedCounterRow && !(p.cfg.PurposedRowsKeepBlocker && purposed && row != nil && st.sorcerySpeed) {
				// #5084: a row that sacrificed the creature has paid
				// for the blocker in its board value already. #7008:
				// in the bot's own main phase a priced row that does
				// not tap it gives up no blocker. Elsewhere the charge
				// stays, as part of what the instant bar asks of a
				// move that spends mana held for the turn's answers.
				v -= tappedBlocker
			}
		}
		// Crewing taps creatures that would otherwise block, and the
		// enumerator names them, so the cost is visible here.
		for _, id := range cp.CrewIDs {
			if c := st.bf[id]; c != nil && !c.Tapped {
				v -= p.tapCreatureCost(st, c)
			}
		}
		// #1310: a waterbend payment taps artifacts and creatures the
		// enumerator names. A tapped creature is a blocker spent, like
		// crew; a non-creature artifact costs nothing this evaluator
		// can see, which is why the enumerator taps those first.
		for _, id := range cp.WaterbendIDs {
			if c := st.bf[id]; c != nil && !c.Tapped && isCreature(c) {
				v -= p.tapCreatureCost(st, c)
			}
		}
		// #759: a tap-another cost (station) taps a creature the
		// same way, so it costs the same blocker — and before combat
		// on our own turn it also costs that creature's ATTACK, which
		// is the trade station actually asks about. Priced as the
		// power it would have swung with, so a bot stations with the
		// creatures that did not attack (main phase 2) or could not
		// (summoning sick), rather than tapping its army down before
		// combat for a Spacecraft it cannot use this turn.
		//
		// The other side of the trade is what the ability buys, which
		// the policy cannot read. Station buys charge counters equal
		// to the tapped creature's power, and that power is the one
		// number on the move that measures it, so it is priced as a
		// small payoff per point (stationPowerPayoff). Without it the
		// blocker price alone sinks every activation below
		// PassThreshold and a bot never stations at all.
		for _, id := range cp.TapIDs {
			c := st.bf[id]
			if c == nil || c.Tapped {
				continue
			}
			if c.Power > 0 && !p.stationFull(src) {
				v += stationPowerPayoff * float64(c.Power)
			}
			if p.cfg.TapByTiming {
				// ADR 0126 §5 generalised this branch's attack price to
				// every tapped creature; tapCreatureCost carries it.
				v -= p.tapCreatureCost(st, c)
				continue
			}
			v -= tappedBlocker
			if st.myTurn && st.step == "precombat_main" && !c.SummoningSick && c.Power > 0 {
				v -= st.w.Power * float64(c.Power)
			}
		}
		// #6791: the creatures the cost taps leave the bot's defence
		// until its next untap (tap_keep.go).
		if !across && p.cfg.TapKeepsBlockers {
			taps := activationTaps(st, src, cp)
			charged := 0.0
			for _, c := range taps {
				charged += p.tapCreatureCost(st, c)
			}
			if extra := p.tapKeepExtra(st, taps, charged, p.tapStopsSkip(st, src, cp), p.tapKeepTokens(st, src, cp.AbilityIndex)); extra > 0 {
				v -= extra
				reason += " (taps blockers it needs at home)"
			}
		}
		// #4324: haste that lets a fresh creature use its {T} ability
		// (haste_tap.go).
		if g := p.hasteTapGain(st, m); g > 0 {
			v += g
			reason += " (haste for a {T} ability)"
		}
		return v, reason

	case legal.KindMana:
		// #6850 (sacrifice_exiled.go): an Altar sacrificing what an
		// opponent's exile is about to take.
		if v, ok := p.manaSacrificeValue(st, m); ok {
			return v, "sacrifice what is being exiled anyway"
		}
		// Casts already carry auto_tap, so floating mana buys the bot
		// nothing and empties at the next step boundary (CR 106.4).
		// Priced negative so it is only ever reached when literally
		// nothing else is on offer.
		if pm := decode[playerManaParams](m.Params); pm.PlayerAbility != "" {
			// #4885: a player mana ability (Channel's "pay 1 life: add
			// {C}") spends life to float mana the bot's auto-tapped
			// casts cannot use. No rule here makes that worth it, so
			// it is priced below a free float and never taken.
			return p.cfg.ManaFloat - 1, "pay life to float mana"
		}
		if mp := decode[manaCostBranchParams](m.Params); mp.CostBranch != nil {
			// #5397: a mana ability whose cost forages (Thornvault
			// Forager) exiles three graveyard cards or sacrifices a Food
			// to float mana the bot's auto-tapped casts cannot use. The
			// auto-tapper never forages, and nothing here makes spending
			// a Food or a graveyard on a float worth it.
			return p.cfg.ManaFloat - 1, "forage to float mana"
		}
		if mp := decode[manaExileParams](m.Params); len(mp.ExileIDs) > 0 {
			// A mana ability that exiles cards as its cost (Cryptex's
			// collect evidence 3) spends a graveyard on a float the
			// bot's auto-tapped casts cannot use; the auto-tapper never
			// spends it, and nothing here makes it worth it.
			return p.cfg.ManaFloat - 1, "exile cards to float mana"
		}
		return p.cfg.ManaFloat, "float mana"

	case legal.KindAttack, legal.KindBlock:
		// Combat is planned in combat.go. If a declaration reaches the
		// general scorer at all, the planner has already decided it
		// does not want one.
		return -1, "combat handled elsewhere"

	case legal.KindSpecialAction:
		// CR 116.2. A special action puts nothing on the stack and
		// buys a cheaper or free cast on a later turn, which is why
		// it is priced as a flat positive rather than through
		// valueOfCast: there is no spell here to value, and the
		// payoff arrives on a turn this evaluator cannot see.
		//
		// The enumerator has already checked the timing and the
		// affordability, so anything that reaches here is a move the
		// engine will accept (#544).
		sp := decode[specialActionParams](m.Params)
		switch sp.Kind {
		case "unlock":
			return p.valueOfUnlock(st, sp)
		case "companion":
			return p.valueOfCompanion(st, sp)
		case "turn_face_up":
			return p.valueOfTurnFaceUp(st, m, sp)
		case "ignore_effect":
			return p.valueOfIgnoreEffect(st, sp)
		case "discard":
			// #6224, CR 116.2e: discarding a card from hand (Circling
			// Vultures) gains nothing this evaluator can see, and loses
			// the card. Never taken on its own.
			return -1, "discard as a special action"
		case "pay_to_prevent":
			// S82 (#5458): Guardian Angel's "pay {1}: prevent the next 1
			// damage" may be paid any number of times, so pricing it as a
			// flat positive would spend every land on shields nobody
			// needs. This evaluator cannot see the damage coming. Never
			// taken on its own.
			return -1, "pay to prevent damage"
		case "cast_as", "cast_as_chosen", "play_as_basic_land":
			// S8-25 (#6479): a declaration to cast or play a card as
			// another card (Form of the Mulldrifter, Richard Garfield,
			// Ph.D.) is worth only the cast that follows, which this
			// evaluator prices on the card's own face; declared and not
			// cast, it is undone at the pass. Never taken on its own.
			return -1, "cast a card as another card"
		case "treat_tokens":
			// S82 GAP12: switching Bin Chicken's Food/Junk treatment off
			// or on. On is its default and never worse for the seat this
			// evaluator plays. Never taken on its own.
			return -1, "switch a token treatment"
		case "planar_die":
			return p.valueOfPlanarDie(st)
		case "end_effect":
			// #5781, CR 116.2c: ending a licid's effect (the licids) takes
			// its Aura off the creature it was put on, which this
			// evaluator cannot weigh. Never taken on its own.
			return -1, "end a licid's effect"
		}
		return p.cfg.SpecialActionValue, "special action: " + sp.Kind

	case legal.KindChoice:
		return p.valueOfChoice(st, m)
	}
	return 0, "unknown move kind"
}

func (p *Policy) valueOfCast(st *state, m legal.Move) (float64, string) {
	cp := decode[castParams](m.Params)
	// ADR 0152 §6: a cast of another face is priced as that face, so
	// the cheaper converted price is not taken for the same card, and a
	// split card's front half as that half (split_half.go).
	card := st.castCard(cp)
	// #6659: a God below its devotion enters as an enchantment
	// (god_devotion.go).
	card = p.castAsGod(st, card)
	// #9464, #9477 (bounce_price.go): the picks it returns to hand.
	defer st.markBounces(p.cfg, cp.Targets, func(t targetRef) *protocol.PurposeView {
		return castStatementPurpose(card, cp, t)
	})()
	// #7119: a discover's free cast at X=0 (replaced_value.go).
	if p.freeXForHand(st, m, cp) {
		return zeroXActivation, "cast declined: X would be 0, so the card goes to hand"
	}
	if castSacrificesAll(card) {
		return sacrificeAllDeclined, "cast declined: its cost sacrifices everything (#2097)"
	}
	// #10390 (cast_trigger_kill.go): its own cast triggers kill its
	// targets first, and it does nothing.
	if p.castTriggersKillPicks(st, card, cp) {
		return castTriggerFizzle, "cast declined: its own cast triggers kill its target first (#10390)"
	}
	// #9047 (chalice_counters.go): a Chalice of the Void counters it.
	if p.castCounteredByMV(st, card, cp) {
		return chaliceCountered, "cast declined: a permanent counters each spell of its mana value (#9047)"
	}
	// #3712: cast now, it is sacrificed at cleanup before it does anything.
	if p.holdsFlashSacrifice(st, card, cp) {
		return flashSacrificeDeclined, "cast declined: sacrificed at cleanup, held for the main phase (#3712)"
	}
	// #7322: Dire Fleet Daredevil held while the spell it exiles would
	// be stranded (cast_pick.go).
	if p.strandsCastPick(st, card, m, cp) {
		return castPickDeclined, "cast declined: the spell it exiles could not be paid for this turn, held for a turn with the mana (#7322)"
	}
	// #8076: a Zenith at a small X, held for next turn's bigger one
	// (x_tutor_wait.go).
	if p.xSearchWaits(st, card, cp) {
		return xSearchDeclined, "cast declined: next turn's X searches for much more (#8076)"
	}
	// #9775 (x_spell_wait.go): any X spell at a small X, held for next
	// turn's X when that is worth much more.
	if p.xSpellWaits(st, card, m, cp) {
		return xSearchDeclined, "cast declined: next turn's X is worth much more (#9775)"
	}
	// #8375 (enters_self_mill.go): a permanent whose enters trigger mills
	// the library under the floor. Face down it has no such trigger.
	if !castFaceDown(cp) && p.castMillsShort(st, card, cp.XValue) {
		return millCostDeclined, "cast declined: its enters trigger would mill the library too short (#8375)"
	}
	// #6596: a shield over the bot's side (Teferi's Protection) is worth
	// what it saves from the stack or from combat, and less than passing
	// when it saves nothing (shield_save.go).
	// #8286: a fateful hour that keeps the bot in the game this turn
	// (fateful_hour.go).
	if v, why, ok := p.fatefulHourValue(st, card); ok {
		return v, why
	}
	if v, why, ok := p.shieldCastValue(st, card, cp); ok {
		if v > 0 {
			v -= p.shieldSpend(card, m, cp)
		}
		return v, why
	}
	// #3961: Burn at the Stake tapping no creature deals no damage.
	if tapsNoneForDamage(card, cp) {
		return tapsNoneDeclined, "cast declined: taps no creature, so it deals no damage"
	}
	// #7442: a spell that counts lands of a type the bot has none of
	// (cast_land_types.go).
	if p.castLacksLandType(st, card) {
		return tapsNoneDeclined, "cast declined: we control no land of a type it needs"
	}
	// ADR 0135 §3: an awaken cast's last target is its own land, which
	// awakenValue prices as the body it becomes; it is not a pump on a
	// permanent of the bot's (OwnPermanentTarget), and it does not make
	// an untargeted spell a targeted one (SpellFloor).
	targets := spellTargets(card, cp)
	// #9174: our lands as copies of a legend we control (land_copies.go).
	if p.landCopiesWasted(st, card, targets) {
		return tapsNoneDeclined, "cast declined: the legend rule takes the lands it copies onto"
	}
	// #7022: a steal from the opponent the attack kills this turn
	// (owner_leaves.go).
	if card != nil && card.Purpose != nil && card.Purpose.Steals && p.onlyDoomedSteals(st, targets) {
		return tapsNoneDeclined, "cast declined: what it steals leaves with its owner this turn"
	}
	// bot132: a Curse on the bot itself (curse_player.go).
	if p.curseAtSelf(st, card, targets) {
		return tapsNoneDeclined, "cast declined: a curse on ourselves"
	}
	// #7782: a steal at a permanent the bot already controls (own_steal.go).
	if p.stealsOnlyOwn(st, card, targets) {
		return tapsNoneDeclined, "cast declined: it steals only what we already control"
	}
	// #7865: a buff Aura on a creature that leaves this turn
	// (host_leaves.go).
	if v, why, ok := p.leavingAuraValue(st, card, targets); ok && !p.isBestowCast(cp) {
		return v, why
	}
	// ADR 0126's amendment of 2026-10-08: a pick the cast's purpose
	// declares an entry for is priced by what the spell does to it, and
	// the cast is then priced by its purpose rather than its mana value.
	castEntry := func(t targetRef) *protocol.TargetPurposeView {
		// #7575 (copy_held_legend.go): a declared token copy is read only
		// where the legend rule takes it.
		return p.copyEntry(st, t, entryAtTapped(entryAtEvenSplit(entryAtDrawsX(entryAtX(entryAtKicker(p.giftEntry(st, p.spellTapEntry(castEntryFor(card, cp, t)), cp.XValue), cp, p.cfg.PriceKickedDamage), cp.XValue, p.cfg.PriceXPumps), cp.XValue, p.cfg.PriceTargetDrawsX), picksFor(targets, t), p.cfg.PriceEvenSplitDamage), len(cp.TeamworkIDs)))
	}
	// #9157: a gift that gives the bot nothing is kept for later, not
	// aimed at somebody else (gift_to_player.go).
	if why := p.idleGift(st, card, targets, castEntry); why != "" {
		return tapsNoneDeclined, why
	}
	// #7960: Fireball's X split among more picks than X deals nothing
	// (even_split_damage.go).
	if p.evenSplitDealsNothing(card, cp, targets) {
		return tapsNoneDeclined, "cast declined: its X divided evenly deals no damage to each target"
	}
	// #7275: its pick's ward, unpaid after the cast, counters it
	// (ward_cast.go).
	if p.castWardCountered(st, m, cp, targets) {
		return wardCountered, "cast declined: its target's ward would counter it"
	}
	// #9414: nor its pick's ward, which the bot would not pay
	// (ward_agrees.go).
	if p.castWardDeclined(st, m, card, targets) {
		return wardCountered, "cast declined: its target's ward asks for more life than it is worth"
	}
	// #7027: a counter at a spell that can't be countered (uncounterable.go).
	if p.uncounterableDeclined(st, targets, castEntry) {
		return tapsNoneDeclined, "cast declined: its target can't be countered"
	}
	// #9114: a pay-unless counter at a caster who can pay (payable_tax.go).
	if p.payableTaxDeclined(st, card, cp, targets) {
		return tapsNoneDeclined, "cast declined: its target's controller can pay the tax (#9114)"
	}
	st.moveDraws = castPurpose(card, cp).draws // own_draw_triggers.go
	// #7976 (alt_cost_sacrifice.go): a counter saves nothing its own cost
	// sacrifices.
	st.altPaid = p.altSacrificed(st, card, cp)
	castHarms := func(t targetRef) bool {
		// #6566: removal at its own permanent (own_removal.go).
		return castHarmful(card, cp, t) || p.castRemovesOwn(st, card, cp, t)
	}
	// #9119 (payable_tax.go): less a pay-unless mode's picks at a caster
	// who can pay.
	targetV, targetsPriced := p.pricedTargetsHarm(st, p.untaxedPicks(st, card, cp, targets), castHarms, castEntry, card, card)
	st.moveDraws, st.altPaid = 0, nil
	// #9989 (unknown_own_pick.go): an undeclared spell's pick of its own
	// team's permanent.
	unknownV, unknownOnly := p.unknownOwnPicks(st, card, cp, targets)
	targetV -= unknownV
	// #9479 (tap_spells.go): a spell that only taps, by what the tap stops.
	targetV += p.tapSpellDelta(st, targets, castEntry)
	// #8571 (player_harm_cast.go): a cast that only makes a player discard
	// or lose life is still a spell aimed at a player.
	harmV, harmShare, onlyHarm := p.playerHarmCast(st, card, targets, castEntry)
	// #9682 (player_harm_own_loss.go): unless it also removes the bot's own.
	if onlyHarm && p.playerHarmTakesOwn(st, targets, castHarms, castEntry) {
		onlyHarm = false
	}
	if onlyHarm {
		targetV, targetsPriced = harmV, false
	}
	// #7186 (duel_burn.go): burn at a duel opponent's face it does not
	// bring into reach keeps none of its picks' price.
	if targetV > 0 && p.faceBurnOutOfReach(st, card, targets, castEntry) {
		targetV = 0
	}
	// #3615: an indestructible permanent, or one picked twice, is not
	// removed by the pick (wasted_targets.go).
	waste, idleProxy := p.wastedTargetsValue(st, card, cp, targets, castEntry)
	targetV -= waste
	// #8222: nor one its controller keeps for free (destroy_kept_picks.go).
	targetV -= p.keptPicksWaste(st, card, cp, targets, castEntry)
	if p.onlyRemovesOwn(st, card, cp, targets) || p.removesNothing(card, cp, targets) || unknownOnly {
		// #7631 (own_removal.go, up_to_removal.go): it does nothing else.
		// #9989 (unknown_own_pick.go): nor what it does to its own team.
		idleProxy = 1
	}
	if onlyHarm {
		idleProxy = max(idleProxy, 1-harmShare)
	}
	// data35: an edict bullet at a player with nothing to sacrifice
	// (edict_bullets.go).
	targetV -= p.emptyEdictWaste(st, card, cp, targets, castEntry)
	// #8198: a modal bullet's token copy of the bot's own permanent, by
	// the copy (spree_copy_mode.go).
	targetV += p.modeTokenCopyDelta(st, card, cp, targets)
	// #7451: a modal bullet that helps the player it picks is priced by
	// the help, not as damage at that player (player_bullets.go).
	targetV += p.playerBulletDelta(st, card, cp, targets, castEntry)
	// #8710: a modal graveyard exile is priced by the graveyard it takes
	// (mode_graveyard_exile.go).
	targetV += p.modeGraveyardExileDelta(st, card, cp, targets, castEntry)
	// bot132: a Curse at a player is priced by the seat that keeps it
	// (curse_player.go).
	targetV += p.curseTargetDelta(st, card, targets)
	// #7347: a modal +1/+1 counter bullet is a gift at an opponent's
	// creature, not removal (counter_bullets.go).
	targetV += p.counterBulletDelta(st, card, cp, targets, castEntry)
	// #7456: a modal fight bullet is priced by who survives the fight
	// (fight_bullets.go).
	targetV += p.fightBulletDelta(st, card, cp, targets, castEntry)
	// #6568: one-for-one removal at a token (token_removal.go).
	targetV -= p.tokenRemovalWaste(st, card, cp, targets, castEntry)
	// #9467: what its own creature's exile gives back (own_pick_hold.go).
	targetV += p.ridingReturns(st, card, cp, targets)
	// #9449: what removing an exile's source keeps (undone_exiles.go).
	targetV += p.castUndoneExiles(st, card, cp, targets)
	// #7719: casualty's copy at the best other pick (casualty_copy.go).
	targetV += p.casualtyCopyValue(st, card, cp, targets, func(t targetRef) bool {
		return castHarmful(card, cp, t) || p.castRemovesOwn(st, card, cp, t)
	}, castEntry)
	// #4977: an "up to" can't-block cast that names no creature is
	// priced by its purpose (cant_block.go), not the mana-value proxy.
	if !targetsPriced && len(targets) == 0 && p.declaresCantBlock(castEntryFor(card, cp, targetRef{})) {
		targetsPriced = true
	}
	// judged52: a pump or a shield at another player's creature is a
	// gift, not removal (helpful_cast_pick.go).
	helpfulDelta, giftOnly := p.helpfulCastDelta(st, card, cp, targets, castEntry)
	targetV += helpfulDelta
	// #7973: a pick that only helps an opponent's attacker doesn't stop
	// its combat damage (gift_attacker_save.go).
	targetV -= p.giftAttackerSave(st, card, cp, targets, castEntry)
	// ADR 0141: a bestowed cast's target is the creature it pumps, not
	// a creature it removes (bestow.go).
	if p.isBestowCast(cp) {
		targetV, targetsPriced = p.bestowTargetsValue(st, card, targets), false
	} else if a := auraPurposeOf(card); a != "" && p.cfg.PriceAuraPurpose && !targetsPriced && !helpsEnchantedPlayer(card, targets) {
		// #3309: an Aura that declares a buff or a curse (aura_host.go).
		targetV = st.auraTargetsValue(p.cfg, a, targets)
		// #9304: a Pacifism on a creature that can't attack or block
		// already; #9336: priced by what it takes (restriction_aura.go).
		if rv, idle, ok := st.restrictionAuraTargetsValue(p.cfg, card, targets); idle {
			return restrictedAuraDeclined, "cast declined: its restrictions take nothing the host does"
		} else if ok {
			targetV = rv
		}
		// #7205: a buff Aura is charged what the best of the bot's
		// creatures would gain over its target (attach_host.go).
		if hs, ok := p.buffAuraShortfall(st, card, targets); ok {
			targetV -= hs
		}
	}
	// #9072: a pact that draws for its player too is no Curse
	// (pact_player.go).
	if pv, ok := p.pactTargetsValue(st, card, targets); ok {
		targetV = pv
	}
	// #9157: nor is an Aura that helps its player (gift_to_player.go).
	if gv, ok := p.playerAuraValue(st, card, targets); ok {
		targetV = gv
	}
	var v float64
	// effectV is what the resolved spell itself is worth, which each
	// storm copy repeats (#8334, storm_copies.go).
	var effectV float64
	reason := "cast"
	if cp.AlternativeCost != "" {
		reason = "cast (" + cp.AlternativeCost + ")"
	}
	if card != nil {
		// What the card is worth once it resolves — the same function
		// the FUEL price reads, so "what an escape spends" and "what an
		// escape buys" cannot disagree about one card (#1013, fuel.go).
		// The targets are added below; a card being pitched points at
		// nothing, which is the one difference.
		// ADR 0126 §6: priced by the purpose of the cost or the modes
		// this cast names, so an overloaded Rift is a sweep and a
		// hard-cast one is not.
		ps := castPurpose(card, cp)
		// #8140 (saga_chapter_sweep.go): a Saga's chapter I wipe.
		if p.cfg.PriceSagaChapterSweep {
			ps.sweeps = append(ps.sweeps, sagaChapterOneSweeps(card, ps)...)
		}
		// #7081: a land put from the hand needs one there.
		st.handLands(p.cfg, &ps, card)
		ps.targetsPriced = targetsPriced
		// #8300 (extra_combat_one_target.go): Seize the Day's one untap.
		ps.untapTarget = oneUntapTarget(ps, targets)
		// #10117: Call the Coppercoats' Soldiers, counted from its
		// target opponents (target_opponent_tokens.go).
		ps = st.withTargetOpponentTokens(p.cfg, ps, targets)
		// #7461: a creature the bot's own entering damage kills as it
		// enters keeps no body (doomed_cast_body.go).
		// #7617: nor one that its own state trigger sacrifices as it
		// lands (doomed_creatures.go).
		unsupported := p.unsupportedCast(st, card)
		ps.doomedBody = unsupported || p.doomedCastBody(st, card, cp)
		// #7936: the legend rule takes one of two legends of a name
		// (legend_duplicate_cast.go).
		dupLegend := p.duplicateLegendCast(st, card)
		ps.doomedBody = ps.doomedBody || dupLegend
		for _, t := range targets {
			// #7575: a token the card declares (Echo Storm) is the copy
			// the pick priced.
			if ps.tokens > 0 && p.heldLegendCopy(st, t, castEntry(t)) {
				ps.tokens--
			}
		}
		if p.cfg.CountSweeps && len(ps.sweeps) > 0 {
			// #6703: a counted sweep at its count on this board, and the
			// target it spares.
			ps.sweeps, ps.sweepSpares = st.countedSweeps(ps.sweeps, cp.Targets)
		}
		if len(ps.sweeps) > 0 {
			// #9123: a sweep that spares the type the bot names, at the
			// type it would name (chosen_type_sweep.go).
			ps.sweeps, ps.sweepSpares = p.chosenTypeSweeps(st, ps.sweeps, ps.sweepSpares)
		}
		// #2469: a land swap is priced by what it nets. The lands that
		// replace the sacrificed ones are untapped lands, ManaSource
		// each, outside the purpose; the rest are the ramp, with the
		// floor under them.
		if n := p.landSwap(st, ps, cp.SacrificeIDs); n > 0 {
			ps.lands -= n
			v += st.w.ManaSource * float64(n)
		}
		// #6696 (landfall_library.go): a land search whose lands and
		// landfall rows empty the library.
		if p.searchDecks(st, ps) {
			return suicideValue, "cast declined: its search and landfall empty the library"
		}
		// #8237 (library_floor_lands.go): or take it under the clock's floor.
		if p.searchUnderFloor(st, ps) {
			return millCostDeclined, "cast declined: its search and landfall take the library under the clock's floor (#8237)"
		}
		// #7155: an announced mode that pumps the team is worth what the
		// pump does now, in place of the proxy (mode_team_pump.go).
		if mv, ok := p.modeTeamPumpCastValue(st, card, cp); ok {
			v += mv
			reason = "cast team pump"
		} else if p.finisherOnlyPump(st, card) {
			// #7697: a team-pump sorcery that adds nothing is worth
			// nothing, in place of the proxy (finisher_payment.go).
			reason = "cast team pump"
		} else if p.signaturePumpShortOfKill(st, card, cp.FromZone) {
			// #8615 (signature_spell_pump.go): nor has a signature
			// spell's team pump short of a kill, which spends no card.
			reason = "cast team pump"
		} else if !giftOnly {
			// judged52: a spell that only helps another player's
			// permanents keeps none of its own value (helpful_cast_pick.go).
			// #7635: a face-down cast at the body it turns up as
			// (face_down_counters.go).
			effectV = p.resolvedValueFor(st, p.faceDownBody(st, card, cp), cp.XValue, ps, false, len(targets) > 0)
			// #8613 (counter_paid_proxy.go): a counter's proxy is the
			// mana it pays.
			effectV -= p.counterUnpaidProxy(st, card, cp, ps)
			// bot281 (mode_paid_proxy.go): and a modal cast's proxy the
			// mana its extra bullets pay.
			effectV += p.extraModesProxy(card, cp, m, ps)
			v += effectV
		}
		// #6594: a team pump on the card is worth the attack it makes
		// this turn, and the kill (finisher.go).
		finisherV, finisherWhy := p.finisherCastValue(st, card)
		v += finisherV
		// #7585: a face-down cast keeps the turned-face-up trigger
		// (face_down_flip.go).
		flipV, flipWhy := p.faceDownFlipValue(st, card, cp)
		v += flipV
		finisherWhy += flipWhy
		// #6594: and an X drain the X it drains, and each kill.
		drainV, drainWhy := p.xDrainCastValue(st, card, cp.XValue)
		v += drainV
		finisherWhy += drainWhy
		// #8333: and a share of each player's life (life_share_loss.go).
		shareV, shareWhy := p.lifeShareLossValue(st, card, 1)
		v += shareV
		finisherWhy += shareWhy
		// #7655: a mill that takes an opponent's last card (decking_mill.go).
		deckV, deckWhy := p.castDecks(st, card, cp)
		v += deckV
		finisherWhy += deckWhy
		// #8338: and each venture, at the room it would enter
		// (venture_value.go).
		v += p.ventureCastValue(st, card, cp)
		// #8338: and the initiative its spell text takes
		// (initiative_rows.go).
		v += p.initiativeSpellValue(st, card)
		// #6921: an untargeted pick is removal at the pick the bot
		// votes for (picked_removal.go).
		if pv, pick := p.pickedRemovalValue(st, card); pick != nil {
			v += pv
			finisherWhy += " (removes " + pick.Name + ")"
		}
		if idleProxy > 0 && !p.purposePriced(ps) {
			// wasted_targets.go: the picks that remove nothing take
			// their share of the proxy for what the spell does.
			v -= idleProxy * p.cfg.SpellPerMana * float64(manaValue(card.ManaCost, cp.XValue))
		}
		// #3802: evoke, warp, dash and blitz put a body that leaves
		// (temporary_body.go), not the permanent resolvedValueFor priced.
		tempKind := ""
		var tempDelta float64
		tempDelta, tempKind = p.temporaryBodyDelta(st, card, cp)
		v += tempDelta
		// #3146: a landfall payoff or doubler is also worth what it will
		// pay for the lands the bot puts down next (landfall.go).
		// #7461: none of these yields from a body that dies as it
		// enters (doomed_cast_body.go).
		if !ps.doomedBody {
			v += p.landfallCastValue(st, card)
			// #9555 (filter_rows.go): a mana permanent that makes no extra mana.
			v += p.filterRowsCastValue(card)
			// #6595: an engine is also worth what its declared rows and
			// counter statics yield over the next turns (engine_yield.go).
			v += p.engineYieldValue(st, card)
			// #8309: less the cards a shared draw engine gives
			// each opponent (shared_draw_casts.go).
			v += p.sharedDrawCastValue(st, card)
			// #7671: and a creature by the counters the bot's own combat
			// trigger puts on it this turn (combat_counters_cast.go).
			v += p.combatCountersCastValue(st, card)
			// #6696: the opponents' searches it would see on the stack
			// (flash_before_search.go).
			v += p.flashSearchValue(st, m)
			// #6638: an amplifier is worth the damage it adds to the bot's
			// sources (damage_bonus.go).
			v += p.amplifierYield(st, card)
			// #7653: its own attack's counters (attack_doubling.go).
			v += p.attackDoublingValue(st, card, cp.XValue)
			// #8173: what its anthem adds to the board (hand_anthem.go).
			v += p.handAnthemValue(st, card)
			// #8402: what a Background gives the commander creature it
			// goes on (commander_grant.go).
			v += st.commanderGrantCast(p.cfg, card)
		}
		// #6696: what the cast sets off on the bot's board (cast_engines.go).
		v += st.castPayoffs(p.cfg, card)
		// #7150: and what its surveil grows (surveil_growth.go).
		v += p.surveilGrowth(st, m, card)
		// #7617: and less what the next upkeep edict takes with it out
		// (doomed_creatures.go).
		fed := p.upkeepEdictCost(st, card, cp, ps)
		v -= fed
		if fed > 0 {
			finisherWhy += " (an upkeep edict takes it)"
		}
		// #9684 (ready_edict_commander.go): and a commander cast its
		// death to an opponent's ready edict row.
		if ev, why := p.readyEdictCommanderCost(st, card, cp, ps, fed); ev > 0 {
			v -= ev
			finisherWhy += why
		}
		// #8078 (held_sweep_body.go): and the body its own castable wipe
		// would take.
		if hv, why := p.heldSweepBodyCost(st, m, card, cp); hv > 0 {
			v -= hv
			finisherWhy += why
		}
		// #9035 (standing_sweep_commander.go): and a commander cast the
		// share of its death an opponent's ready sweep would take.
		if sv, why := p.standingSweepCommanderCost(st, card, cp); sv > 0 {
			v -= sv
			finisherWhy += why
		}
		// #7150: and what a draw that untaps its lands does (refunded_draw.go).
		v += p.refundedDrawPayoffs(st, m)
		// #7653: the token copy a paid offspring cost makes (offspring.go).
		v += p.offspringValue(st, card, cp)
		// #7653: and the extra bodies' blocks at low life (extra_blockers.go).
		v += p.extraBlockersValue(st, card, cp, ps)
		// #7654: an enters trigger that takes control (enter_steal.go).
		v += p.entersStealsValue(st, card, cp)
		// #8259: less the X it announces for nothing (enter_steal_x.go).
		v -= p.stealXWaste(st, m, card, cp)
		v -= p.castEdictXWaste(st, m, card, cp.XValue)
		// #6655: an enters trigger with nothing in the graveyard to
		// return (idle_return.go).
		v -= p.idleReturnCost(st, card)
		// #8549 (reanimation_setup.go): a reanimation that could return
		// better once its own enabler has run, and that enabler.
		if w := p.reanimationWaitCost(st, card, cp); w > 0 {
			v -= w
			finisherWhy += " (a better creature can go to the graveyard first)"
		}
		v += p.reanimationSetupGain(st, card)
		// #8424: nor one with no graveyard spell to cast
		// (idle_graveyard_cast.go).
		v -= p.idleGraveyardCastCost(st, card)
		// #7317: a creature spell fires the bot's own enter triggers
		// (cast_enter_payoff.go); a bestowed one enters as an Aura. They
		// fire for a body that dies as it enters too (CR 603.6a).
		if !p.isBestowCast(cp) {
			v += p.castEnterPayoffs(st, m, card, cp)
		}
		// #6655: nor one whose condition or X is empty (idle_enters.go),
		// and Treasures counted on this board (counted_treasures.go).
		v -= p.idleEntersCost(st, card, cp)
		v += p.countedTreasuresValue(st, card)
		// #6657: Mana Drain's refund, the countered spell's mana value
		// (counter_threat.go).
		v += st.counterRefundValue(p.cfg, card, targets)
		// ADR 0126 §2: the ramp premium is a CAST price only. It is
		// what one more source is worth to a seat that is short of
		// mana now, which a card being pitched to a cost is not.
		// #6658 (wipe_reserve.go): a wipe spent now is not kept for
		// the board the opponents' hands still hold.
		// #8130 (wipe_reserve_pressure.go): less of it, the more of the
		// bot's life the board it takes could swing for.
		// #8470 (wipe_outs.go): and less again, the likelier the bot's
		// own library gives it another wipe. #8588: and none of it
		// when a second wipe, or a tutor for one, is in its hand.
		// #8512 (sweep_commander.go): and less for a real board.
		v -= st.wipeReserve(p.cfg, ps.sweeps) * st.wipeReserveShare(p.cfg, ps.sweeps, cp.XValue, ps.sweepSpares) * st.wipeOutsShare(p.cfg) * st.wipeHandOutShare(p.cfg, cp.InstanceID) * st.wipeBoardShare(p.cfg, ps.sweeps, cp.XValue, ps.sweepSpares)
		// #6712 (sweep_drains.go): and what the deaths drain from the bot.
		if p.cfg.PriceSweeps && len(ps.sweeps) > 0 {
			if dv, refuse := p.sweepDrainCost(st, ps.sweeps, cp.XValue, ps.sweepSpares); refuse {
				return suicideValue, "cast declined: the death drains it sets off would kill the bot"
			} else {
				v -= dv
			}
		}
		// #8441 (sweep_own_death_loss.go): and what the deaths cost the
		// bot through its own triggers (Life Insurance).
		if p.cfg.PriceSweeps && len(ps.sweeps) > 0 {
			if dv, refuse := p.sweepOwnDeathCost(st, card, ps.sweeps, cp.XValue, ps.sweepSpares); refuse {
				return suicideValue, "cast declined: its own death triggers would take the bot's last life"
			} else {
				v -= dv
			}
		}
		// #9044 (sweep_life_joined.go): and both come out of the life the
		// cast leaves, not out of the bot's full life.
		if life, refuse := p.castSweepLife(st, m, card, cp, ps); refuse {
			return suicideValue, "cast declined: the life it pays and its deaths' drains would take it below the floor"
		} else {
			v -= life
		}
		// #8305 (sweep_opposing_tokens.go): nor one whose deaths give an
		// opponent the tokens that kill the bot next.
		if p.cfg.PriceSweeps && p.sweepTokensKill(st, card, ps.sweeps, cp.XValue, ps.sweepSpares) {
			return suicideValue, "cast declined: the tokens its deaths give an opponent would deal the bot its last life"
		}
		// #8077 (sweep_stops_kill.go): at low life, the wipe that stops
		// the attack that kills the bot next.
		if sv, why := p.sweepStopsKillValue(st, card, ps.sweeps, cp.XValue, ps.sweepSpares); sv > 0 {
			v += sv
			finisherWhy += why
		}
		// #9876 (sweep_breaks_kill.go): nor one in its own combat that
		// kills an attacker its declared kill needs.
		if bc, why := p.sweepBreaksKillCost(st, ps.sweeps, cp.XValue, ps.sweepSpares); bc > 0 {
			v -= bc
			finisherWhy += why
		}
		// #6699 (own_sweep_drains.go): and what they drain for the bot.
		if len(ps.sweeps) > 0 {
			dv, why := p.ownSweepDrainValue(st, ps.sweeps, cp.XValue, ps.sweepSpares)
			v += dv
			finisherWhy += why
		}
		// #9679 (graveyard_lock.go): Rest in Peace, by the graveyards
		// and the bot's own death triggers it takes.
		if gv, ok := p.graveyardLockValue(st, card); ok {
			if gv < 0 {
				return graveyardLockDeclined, "cast declined: it takes more of the bot's own graveyard and death triggers than the opponents'"
			}
			v += gv
		}
		// #6923 (mass_return.go): Living Death's returns, by whose
		// creatures come back and what their entries deal the bot.
		if mv, refuse := p.massReturnValue(st, card); refuse {
			return suicideValue, "cast declined: the creatures it returns would deal the bot its last life"
		} else {
			v += mv
		}
		// #7709 (own_graveyard_return.go): a return of the bot's own
		// graveyard with nothing there to return.
		if st.ownReturnEmpty(p.cfg, card) {
			return emptyReturnValue, "cast declined: its graveyard holds nothing it returns"
		}
		// #8541 (top_creature_return.go): Corpse Dance's top creature
		// card, or nothing to return.
		if g, ok := p.topCreatureReturn(st, card); ok {
			if g == nil {
				return emptyReturnValue, "cast declined: its graveyard holds no creature card to return"
			}
			v += p.topCreatureTurnValue(st, g)
		}
		// #8414 (empty_cast.go): an "up to" spell cast with no target.
		if untargetedEmptyCast(p.cfg, card, cp) {
			return emptyReturnValue, "cast declined: with no target it does nothing"
		}
		// #9783 (x_bound_cast.go): the X past what its targets' mana
		// values need.
		if !p.purposePriced(ps) {
			v -= p.boundXWaste(card, cp)
		}
		// #8012 (own_return_value.go): and the creatures it returns.
		if rv, ok := p.ownReturnCreaturesValue(st, card); ok && rv != 0 {
			v += rv
			reason = "cast spell (the creatures it returns)"
		}
		// #7939 (goaded_return.go): a goaded return to the last opponent.
		if st.goadedReturnGift(p.cfg, card) {
			return goadedReturnDeclined, "cast declined: the creature it returns has no one to attack but me, and can't"
		}
		// #7154 (mass_goad.go): a mass goad, by the attacks it turns away.
		if gv, why, ok := p.massGoadValue(st, card); ok {
			v += gv
			finisherWhy += why
		}
		// #7632 (searched_land_drop.go): the land it finds is this turn's drop.
		v += p.searchedLandDropValue(st, card, ps)
		// #10390 (cast_trigger_kill.go): the seats its own cast triggers
		// kill.
		if kv := p.castTriggerKillValue(st, card, cp); kv > 0 {
			v += kv
			finisherWhy += " (its cast triggers kill a seat)"
		}
		// #7811 (cast_counter_mana.go): the mana this cast's counters make.
		if r := p.rampPremiumCast(st, card, cp); r > 0 {
			v += r
			// #8048 (rock_tie_colours.go): rocks of one price, by colour.
			v += st.rockTieColourFit(p.cfg, card)
			reason = "cast mana source"
		}
		switch {
		case card.Unimplemented:
			reason = "cast (unimplemented)"
		case reason == "cast mana source", reason == "cast team pump":
		case isCreature(card) || isPermanentSpell(card):
			reason = "cast permanent"
		case p.cfg.PriceSweeps && len(ps.sweeps) > 0:
			reason = "cast wipe"
		case p.purposePriced(ps):
			reason = "cast spell (declared purpose)"
		default:
			reason = "cast spell"
		}
		if tempKind != "" {
			reason += " (" + tempKind + ": a body that leaves this turn)"
		}
		if unsupported {
			reason += " (sacrificed as it lands: nothing it needs to stay)"
		} else if dupLegend {
			reason += " (a second copy of a legend it controls)"
		} else if ps.doomedBody {
			reason += " (dies to its own entering damage)"
		}
		reason += finisherWhy
	}
	// #7895 (graveyard_copy_payoff.go): and the free copy its own
	// Arcane Bombardment casts.
	v += p.graveyardCopyPayoff(st, card)
	// A card leaves HAND: one fewer resource. #673 — a cast out of the
	// graveyard, exile or the top of the library costs no card in
	// hand, and charging one there was what made every flashback,
	// escape and impulse cast score below passing and never get taken.
	// What such a cast really spends is the card in the graveyard,
	// which since #1013 is the alternative cost's own price below
	// rather than a gap.
	if (cp.FromZone == "" || cp.FromZone == "hand" || cp.FromZone == "command") && !(p.cfg.PriceOneShotCasts && p.oneShotCast(card)) {
		// #6666 (one_shot_cast.go): a one-shot permanent's card does
		// nothing in hand, and cast it keeps its use.
		if !p.wheelTakesCard(st, cp) {
			// #10303 (wheel_on_stack.go): unless a wheel on the stack
			// takes it from the hand anyway.
			v -= st.w.Hand
		}
		if cp.FromZone != "command" {
			// #6639 (hand_flashback.go): the card it leaves in the
			// graveyard is still a cast.
			v += p.handFlashbackKept(st, card)
		}
	}
	// CR 601.2b's card half of a claimed alternative cost: Force of
	// Will's pitched blue card, Daze's Island off the board, escape's
	// five cards out of the graveyard.
	//
	// #1013: one price for all three, and it is the SAME one the
	// enumerator sorted the payments by — so the payment the bot is
	// offered first is the payment it then prices as cheapest, and the
	// two cannot disagree. A graveyard card used to be worth nothing
	// here, which made an escape look free.
	//
	// ADR 0135 §1: an offer that TAPS its permanents (Orim's Cure's
	// creature, Battle Screech's three) spends none of them, so each is
	// charged what tapping it costs (tapCreatureCost), not its value.
	//
	// #4689: an offer that BEHOLDS its cards (Kindle the Inner Flame's three
	// Elementals) spends none of them and taps none, so they cost nothing.
	taps := altCostTaps(card, cp.AlternativeCost)
	beholds := altCostBeholds(card, cp.AlternativeCost)
	sacrificed := p.altSacrificed(st, card, cp)
	for _, id := range cp.AltCostIDs {
		if beholds {
			break
		}
		if taps {
			v -= p.tapFuelValue(st, id)
			continue
		}
		if sacrificed[id] {
			// #7976 (alt_cost_sacrifice.go): Flare of Denial's creature
			// is sacrificed, not pitched.
			v -= p.altSacrificeCost(st, id)
			continue
		}
		if p.altDiscardByCard(st, card, cp, id) {
			// #7983 (alt_cost_discard.go): a discarded land costs what
			// an additional cost's discard costs.
			v -= p.discardCost(st, id, cp.InstanceID, cp.AltCostIDs)
			continue
		}
		v -= p.fuelValue(st, id)
	}
	// #3868: a mandatory "tap an untapped Vampire you control" (New
	// Blood) names its permanents on teamwork_ids. Tapping spends none of
	// them, so each is charged what tapping it costs, as Orim's Cure's
	// creature is just above. Only for that cost: teamwork's and
	// escalate's taps ride the same list and keep their old price.
	if castTapsPermanents(card, cp.CostBranch) {
		for _, id := range cp.TeamworkIDs {
			v -= p.tapFuelValue(st, id)
		}
	}
	// #7706: a convoke or improvise payment's creatures are blockers and
	// attackers spent, as New Blood's are. A non-creature artifact the
	// payment taps costs nothing this evaluator can see: the enumerator
	// taps a mana rock only when nothing else pays.
	for _, id := range cp.TapIDs {
		if c := st.bf[id]; c == nil || isCreature(c) {
			v -= p.tapFuelValue(st, id)
		}
	}
	// ADR 0135 §2: an offer that DISCARDS its cards (Snag's Forest,
	// retrace's land) pays the discard payoffs, as an additional cost's
	// discard does below, so Mary Read makes Foil's Island cheaper.
	if altCostDiscards(card, cp.AlternativeCost) {
		for _, id := range cp.AltCostIDs {
			v += st.discardPayoff(p.cfg, st.mine[id])
		}
	}
	// ADR 0100: delve's exiles are graveyard fuel too, priced by the
	// same function the enumerator ordered the delve pool by, so the
	// fewest-cards payment and the full-budget one are compared on what
	// each actually spends.
	for _, id := range cp.DelveIDs {
		v -= p.fuelValue(st, id)
	}
	// #3536: and the graveyard cards an exile-N-cards additional cost
	// spends, priced as delve's and the ability form's are, so the
	// payment the enumerator ordered cheapest is the one it prices so.
	for _, id := range cp.ExileIDs {
		v -= p.fuelValue(st, id)
	}
	// Additional costs are paid out of the same pool of resources.
	// ADR 0126 §7: a discarded card costs what IT is worth to the bot,
	// so the enumerator's one payment per discard combination lets the
	// bot pitch the spare land rather than the last one.
	if p.cfg.DiscardCostByCard {
		for _, id := range cp.DiscardIDs {
			v -= p.discardCost(st, id, cp.InstanceID, cp.DiscardIDs)
		}
	} else {
		v -= st.w.Hand * float64(len(cp.DiscardIDs))
	}
	// ADR 0126's amendment of 2026-10-06: a discard the bot's own
	// permanents pay for (Mary Read's Treasure for an Island) costs
	// that much less, so the enumerator's cheapest payment is the one
	// that triggers them.
	for _, id := range cp.DiscardIDs {
		v += st.discardPayoff(p.cfg, st.mine[id])
	}
	v -= p.sacrificeCost(st, cp.SacrificeIDs) + p.costLandColors(st, cp.SacrificeIDs)
	// #8554: and the bot's commander its recast (outlet_commander.go).
	v -= p.outletCommanderCharge(st, cp.SacrificeIDs)
	// #9470: and what a creature makes, or a stolen commander
	// (sacrificed_engine_cost.go).
	v -= p.sacrificedEngineCharge(st, cp.SacrificeIDs)
	v += p.clampSacrificeCredit(st, cp.SacrificeIDs)
	// #7634: and what those deaths drain, at the life it is drained from
	// (cast_death_drain.go).
	v += p.castDrainCredit(st, cp.SacrificeIDs)
	// #3402: and the permanent an exile-a-permanent additional cost
	// gives up leaves the board as surely.
	v -= p.sacrificeCost(st, cp.ExilePermanentIDs)
	// #3615: a promised gift is what it gives its recipient
	// (gift_price.go).
	v -= p.giftCost(st, card, cp)
	// #5247: a permanent returned to pay the cost comes back as a card in
	// hand, so it costs part of what it is worth, and all of a token (CR
	// 111.7) — the price an ability's returned source pays.
	for _, id := range cp.ReturnIDs {
		v -= st.selfReturnCost(st.bf[id])
	}
	// #3175: a hand card exiled to a March is a card lost from hand, as a
	// discarded one is, without a discard's payoffs (it is not a discard).
	if p.cfg.DiscardCostByCard {
		for _, id := range cp.ExileFromHandIDs {
			v -= p.discardCost(st, id, cp.InstanceID, cp.ExileFromHandIDs)
		}
	} else {
		v -= st.w.Hand * float64(len(cp.ExileFromHandIDs))
	}
	// #4687: the card a "behold a Kithkin and exile it" exiles is gone
	// until the permanent leaves, priced as the two exile costs above
	// price a permanent and a hand card. A plain behold or reveal keeps
	// its card and costs nothing.
	if castBeholdExiles(card) {
		for _, id := range cp.RevealIDs {
			if st.bf[id] != nil {
				v -= p.sacrificeCost(st, []string{id})
				continue
			}
			if p.cfg.DiscardCostByCard {
				v -= p.discardCost(st, id, cp.InstanceID, cp.RevealIDs)
			} else {
				v -= st.w.Hand
			}
		}
	}
	v += targetV
	// #9626 (Config.AuraRemovalRisk, aura_removal_risk.go): a buff Aura
	// at the bot's own creature, into removal that could answer the host.
	if ac := p.auraRemovalCharge(st, card, cp, targets, effectV+targetV); ac > 0 {
		v -= ac
		reason += " (into open removal)"
	}
	// #8334: and each copy storm makes of it (storm_copies.go).
	if sv := p.stormCopiesValue(st, card, effectV, targetV); sv > 0 {
		v += sv
		reason += " (with its storm copies)"
	}
	// #9665: and each copy the bot's own copy-on-cast engines make of it
	// (cast_copy_engines.go).
	if cv := p.castCopyEnginesValue(st, card, effectV, targetV, p.stormCopiesPriced(st, card)); cv > 0 {
		v += cv
		reason += " (with the copies its engines make)"
	}
	// #4976: Hatred's X is paid in life and is the +X/+0 priced above.
	if life, refuse := p.pumpXLifeCost(st, card, cp, targets); refuse {
		return suicideValue, "cast declined: the life its X pays would take it below the floor"
	} else {
		v -= life
	}
	// #6713 (life_buys.go): Feed the Swarm's caster loses its target's
	// mana value.
	if life, refuse := p.lifeBuysTargetLoss(st, card, cp); refuse {
		return suicideValue, "cast declined: the life it loses would take it below the floor"
	} else {
		v -= life
	}
	// #8543 (conditional_returns.go): Victimize's sacrifice, and nothing
	// returned without one.
	if cost, declined := p.returnTermsCost(st, card, cp); declined != "" {
		return emptyReturnValue, declined
	} else {
		v -= cost
	}
	// #6793 (symmetric_damage.go): Descent into Avernus kills whoever
	// has the least life first.
	if p.symmetricDamageLoses(st, card) {
		return suicideValue, "cast declined: its upkeep damage kills the bot before the table"
	}
	// #6711 (xlife_sweep.go): Toxic Deluge's X is paid in life.
	if life, refuse := p.xLifeSweepCost(st, card, cp); refuse {
		return suicideValue, "cast declined: the life its X pays would take it below the floor"
	} else {
		v -= life
	}
	if cp.FromZone == "command" {
		// Each cast from the command zone makes the next one cost
		// {2} more (CR 903.8); the tax is already in the score, this
		// is the forward-looking half.
		v -= st.w.CommanderTax * 0.5
	}
	// #9894 (ready_sweep_cast.go): a permanent cast into a wipe ready on
	// an opponent's battlefield.
	if lost := p.readySweepCastCost(st, card); lost > 0 {
		v -= lost
		reason += " (into a wipe ready on an opponent's battlefield)"
	}
	// #7643 (cast_lockout.go): Conduit of Worlds' cast is the bot's last
	// this turn, so it costs the best one it bars.
	if lost := p.castLockoutCost(st, m); lost > 0 {
		v -= lost
		reason += " (bars the bot's other spells this turn)"
	}
	// #9262 (seen_wipe.go): a permanent cast into a wipe the bot has
	// seen in an opponent's hand.
	if lost := p.seenWipeCastCost(st, card); lost > 0 {
		v -= lost
		reason += " (into a wipe seen in an opponent's hand)"
	}
	// #9879 (set_up_kill_cast.go): a creature that completes next turn's
	// kill.
	if bonus, why := p.setUpKillValue(st, card); bonus > 0 {
		v += bonus
		reason += why
	}
	// #3521: a cast the holder's next pass closes (discover, cascade,
	// rebound, Chandra's paid cast) is taken before the mana goes
	// elsewhere, because spending it first leaves the pass that closes
	// the window. Only a cast worth making: a bad one is still declined.
	if v > 0 && card != nil && card.ExilePlay != nil &&
		card.ExilePlay.ClosesOnPass && card.ExilePlay.Player == st.me {
		v += passClosedCastUrgency
		reason += " (closes on pass)"
	}
	return v, reason
}

// passClosedCastUrgency lifts a pass-closed cast above every ordinary
// cast and the land drop (LandValue), so the mana that would pay for it
// is not spent first (#3521).
const passClosedCastUrgency = 100.0

// rampPremium is ADR 0126 §2's cast-time premium for a new repeatable
// mana source: RampPerMana for each mana it makes, up to how short the
// bot is of casting what it holds.
//
//	want    = the largest mana value among the other cards in hand and
//	          the commander in the command zone (with its tax), capped
//	          at RampWantCap
//	sources = the mana the bot's own sources make, tapped or not
//	deficit = max(0, want − sources)
//
// The card being cast is left out of `want`: once it resolves the bot
// no longer holds it, so a Signet in a hand of one-drops closes no gap.
// The premium needs no turn decay, because sources grow and the
// deficit closes on its own. A land is never cast, and a one-shot
// source (a Treasure, a ritual) is not repeatable, so neither gets it.
func (p *Policy) rampPremium(st *state, card *protocol.CardView) float64 {
	if card == nil || isLand(card) {
		return 0
	}
	return p.rampFor(st, card, repeatableMana(card))
}

// rampPremiumCast is rampPremium for the permanent one cast makes: an
// Everflowing Chalice's premium counts the kicks it pays (#7811).
func (p *Policy) rampPremiumCast(st *state, card *protocol.CardView, cp castParams) float64 {
	if card == nil || isLand(card) {
		return 0
	}
	return p.rampFor(st, card, p.castMana(card, cp))
}

// rampFor is the ramp premium for `amount` more mana a turn, with the
// card `card` (nil for none) left out of `want`: a new mana source's,
// or the lands a ramp spell puts onto the battlefield (ADR 0126 §6,
// purposeValue).
func (p *Policy) rampFor(st *state, card *protocol.CardView, amount int) float64 {
	if p.cfg.RampPerMana == 0 || amount <= 0 || st.seat == nil {
		return 0
	}
	sources := 0
	for _, c := range st.bfCards() {
		if c.Controller == st.me {
			sources += repeatableMana(c)
		}
	}
	deficit := p.manaWant(st, card) - sources
	if deficit <= 0 {
		return 0
	}
	return p.cfg.RampPerMana * float64(min(amount, deficit))
}

// manaWant is the mana a turn the bot wants to cast what it holds (ADR
// 0126 §2): the largest mana value among the cards in its hand, less
// `card` (nil for none), and its commanders in the command zone with
// their tax, capped at RampWantCap. Zero with no seat in the view.
func (p *Policy) manaWant(st *state, card *protocol.CardView) int {
	return min(p.manaWantFull(st, card), p.cfg.RampWantCap)
}

// manaWantFull is manaWant without the RampWantCap: the most mana any
// one card in the bot's hand or command zone (its tax included) costs.
func (p *Policy) manaWantFull(st *state, card *protocol.CardView) int {
	return st.dearestCast(card)
}

// dearestCast is manaWantFull's count: the dearest cost in the bot's hand
// and command zone, tax included, leaving out `card`.
func (st *state) dearestCast(card *protocol.CardView) int {
	return st.dearestCastSkipping(card, nil)
}

// dearestCastSkipping is dearestCast leaving out, too, every card skip
// reports (nil skips none).
func (st *state) dearestCastSkipping(card *protocol.CardView, skip func(*protocol.CardView) bool) int {
	if st.seat == nil {
		return 0
	}
	want := 0
	consider := func(c *protocol.CardView, tax int) {
		if (card != nil && c.InstanceID == card.InstanceID) || isLand(c) || (skip != nil && skip(c)) {
			return
		}
		if mv := manaValue(c.ManaCost, 0) + tax; mv > want {
			want = mv
		}
	}
	for i := range st.seat.Hand.Cards {
		consider(&st.seat.Hand.Cards[i], 0)
	}
	for i := range st.seat.Command.Cards {
		c := &st.seat.Command.Cards[i]
		consider(c, 2*st.seat.CommanderCasts[c.InstanceID])
	}
	return want
}

// castSource finds the card a cast move names, in any zone a cast can
// come out of: the bot's hand or command zone, any graveyard, the
// shared exile pile, and the top of the bot's own library (#673, CR
// 401.5).
//
// Before the enumerator walked those zones this could only ever be a
// hand card, so `st.mine` was the whole lookup. Leaving it that way
// once the moves arrived would have priced every flashback, escape,
// foretold and impulse cast as an unknown card — which is not a
// neutral answer: it scores below passing, and a bot offered a
// flashback would decline it forever.
//
// Nil when the card is in a zone this seat may not see, which is a
// real answer rather than a bug: the move is still offered and still
// priced, just without the body's value.
func (st *state) castSource(id string) *protocol.CardView {
	if c := st.mine[id]; c != nil {
		return c
	}
	if c := st.graveyard[id]; c != nil {
		return c
	}
	if c := st.exile[id]; c != nil {
		return c
	}
	if st.seat != nil {
		for i := range st.seat.Library.Cards {
			if st.seat.Library.Cards[i].InstanceID == id {
				return &st.seat.Library.Cards[i]
			}
		}
		// #3955: a card the bot owns outside the game and may cast or
		// play under a permission (Spawnsire of Ulamog, Wish).
		for i := range st.seat.Sideboard {
			if st.seat.Sideboard[i].InstanceID == id {
				return &st.seat.Sideboard[i]
			}
		}
	}
	// #7270 (opponent_cards.go): an opponent's card the bot may cast.
	return st.theirCastSource(id)
}

// layoutPrototype is Scryfall's layout for a prototype card, as
// CardView.Layout spells it (game.LayoutPrototype; a policy may not
// import the game package).
const layoutPrototype = "prototype"

// castFaceOf is the card as the spell a move casts: the view with the
// printed face face's name, types, cost and size in place of the
// active face's (ADR 0152 §6). The card itself when face is the one it
// already shows, or the wire carries no such face.
//
// The face's own ability rows are not on the wire, so the front's
// keyword and row bonuses are dropped rather than carried over to a
// different permanent. A face with living metal is a creature of its
// printed size on every turn the bot attacks with it, so it is priced
// as one; its value as a blocker is not counted.
//
// A prototype card's face 1 is the card cast prototyped (CR 718): the
// same permanent, smaller.
func castFaceOf(c *protocol.CardView, face int) *protocol.CardView {
	if c == nil || face <= 0 || face == c.ActiveFace || face >= len(c.Faces) {
		return c
	}
	f := c.Faces[face]
	out := *c
	out.Name, out.TypeLine, out.ManaCost = f.Name, f.TypeLine, f.ManaCost
	out.Power, out.Toughness = f.Power, f.Toughness
	out.ActiveFace = face
	// CR 718.5 (#5656): a prototype card's second face is the same card
	// with a smaller cost and size, so it keeps the front's abilities.
	if c.Layout != layoutPrototype {
		out.Abilities, out.AbilityRows, out.Protection, out.Purpose = nil, nil, nil, nil
	}
	if strings.Contains(strings.ToLower(f.OracleText), "living metal") && !isCreature(&out) {
		if head, tail, ok := strings.Cut(out.TypeLine, " — "); ok {
			out.TypeLine = head + " Creature — " + tail
		} else {
			out.TypeLine += " Creature"
		}
	}
	return &out
}

// isPermanentSpell reports whether a card in hand will become a
// permanent when it resolves.
func isPermanentSpell(c *protocol.CardView) bool {
	t := strings.ToLower(c.TypeLine)
	for _, k := range []string{"creature", "artifact", "enchantment", "planeswalker", "battle", "land"} {
		if strings.Contains(t, k) {
			return true
		}
	}
	return false
}

// abilityDemandsX reports whether the named ability of the named
// permanent carries an {X} in its mana component (#810).
//
// Read off the filtered view's own `demands_x`, which the server
// derives from the ability's cost string and ships so the client's X
// picker does not have to re-parse it (protocol.ActivatedAbilityView).
// A policy may not import internal/game (ADR 0033 §3), and this is
// what that rule looks like in practice: the fact is already on the
// wire, so the policy reads it rather than reaching for the engine.
// anyPlayerDeclined is what an "Any player may activate" row on
// another player's permanent is worth when the catalog declares no
// purpose for it (ADR 0106 §1 decision 8): below passing, so the
// policy never takes it.
const anyPlayerDeclined = -1.0

// redundantCounterPenalty sinks "put an indestructible counter on this"
// below passing when the source is already indestructible (#2016).
const redundantCounterPenalty = -1.0

// anyPlayerPurposeValue prices an "Any player may activate this
// ability" row on a permanent this seat does not control, from the
// purpose the catalog declared on it (ADR 0106 §1 decision 8, owner
// decision 2): the cards this seat draws, plus the life the
// permanent's controller loses — counted only while that controller is
// an opponent still in the game whose life can matter. Reports false
// when the row declares no purpose, or is not an any-player row at all,
// and then the move is never chosen.
//
// The purpose comes off the wire row (`purpose`), the only place a
// policy may read catalog data from (ADR 0033 §3).
func (st *state) anyPlayerPurposeValue(src *protocol.CardView, index int) (float64, bool) {
	var row *protocol.ActivatedAbilityView
	for i := range src.ActivatedAbilities {
		if src.ActivatedAbilities[i].Index == index {
			row = &src.ActivatedAbilities[i]
			break
		}
	}
	// #1865: a spell on the stack carries its rows on zone_abilities.
	for i := range src.ZoneAbilities {
		if row == nil && src.ZoneAbilities[i].Index == index {
			row = &src.ZoneAbilities[i]
		}
	}
	if row == nil || !row.AnyPlayer || !row.Purpose.Priced() {
		return 0, false
	}
	v := st.w.Hand * float64(row.Purpose.Draws)
	if n := row.Purpose.ControllerLosesLife; n > 0 {
		if e := st.evals[src.Controller]; e != nil && !e.Eliminated && !e.CantLoseLife {
			v += (st.w.Life + st.w.ThreatLifeRev) * float64(n)
		}
	}
	return v, v > 0
}

func (st *state) abilityDemandsX(sourceID string, index int) bool {
	c := st.bf[sourceID]
	if c == nil || index < 0 || index >= len(c.ActivatedAbilities) {
		return false
	}
	return c.ActivatedAbilities[index].DemandsX
}

// targetsValue prices a target list. The sign convention is the
// whole heuristic: pointing a spell at someone else's permanent is
// worth what that permanent is worth, pointing it at your own is
// worth a little (it is presumably a pump or a protection), and
// pointing it at yourself is worth less than pointing it at anyone
// else.
func (st *state) targetsValue(cfg Config, targets []targetRef) float64 {
	var v float64
	for _, t := range targets {
		switch t.Kind {
		case "player":
			// #8521 (teams.go): the teammate is priced as the bot, so
			// damage and "target player" harm go at the other team.
			if t.ID == st.me || st.mate(t.ID) {
				v -= cfg.SelfTargetPenalty
				continue
			}
			e := st.evals[t.ID]
			// Damage at a player is worth more the closer they are
			// to dead and the more of a problem they are.
			v += cfg.DamageToPlayer * st.leaderBoost(cfg, t.ID)
			// player_pick_rank.go: the rest by threat, not by seat.
			v += st.playerPickRank(cfg, t.ID)
			switch {
			case e == nil:
			case e.CantLoseLife:
				// ADR 0057 Decision 6: nothing finishes a seat that
				// can't lose to its life total, so no finishing bonus
				// and no danger premium — just the base damage value.
			case st.starSparesFace(cfg, t.ID):
				// #9869 (star_ally_face.go): nor a Star ally of
				// convenience, whose departure wins the bot nothing.
			case e.Life <= cfg.FinishLife:
				// The bot cannot read how much damage the spell
				// deals — no oracle text reaches a policy — so this
				// is a bet that a spell it may point at a player who
				// is nearly dead will finish them. It is the right
				// bet: the alternative is what this replaced, a bot
				// that burned its last removal on a 7/7 while the
				// player at 1 life untapped and won. A missed kill
				// costs one card; a taken one ends a seat.
				v += cfg.LethalBonus
			case e.Life <= st.w.DangerLife:
				v += cfg.DamageToPlayer * 3
			}
		default:
			v += st.cardTargetValue(cfg, t.ID)
		}
	}
	return v
}

// opponentsChoiceValue prices a target the bot chooses for another
// player's spell or ability ("target … of an opponent's choice", #2055).
// The effect is the controller's, so what costs the bot is what it hands
// over: a permanent of its own is priced at what losing it costs
// (Evangelize and Arena take or fight the chooser's own creature), and a
// card the controller would get back from their graveyard at what it is
// worth (Mausoleum Turnkey), so the bot gives up the least. Anything else
// (a creature or a player for a damage effect, Nova Pentacle and
// Cuombajj Witches) is priced as the bot's own pick would be, which aims
// it away from the bot.
func (st *state) opponentsChoiceValue(cfg Config, controller string, targets []targetRef) float64 {
	var v float64
	for _, t := range targets {
		if t.Kind == "card" {
			// data119 (team_losses.go): the teammate's loss is the bot's.
			if c := st.bf[t.ID]; c != nil && (c.Controller == st.me || (cfg.TeamLosses && st.mate(c.Controller))) {
				// #7749: a tapped land it loses for good untaps next turn.
				// #10391 (own_attach_loss.go): an Aura on another's permanent.
				v -= st.ownAttachLoss(cfg, untappedLoss(cfg, c))
				continue
			}
			if c := st.graveyard[t.ID]; c != nil && c.Owner == controller {
				v -= st.cardValue(cfg, c)
				continue
			}
		}
		v += st.targetsValue(cfg, []targetRef{t})
	}
	return v
}

func (st *state) cardTargetValue(cfg Config, id string) float64 {
	if st.bounced[id] {
		// #9464, #9477 (bounce_price.go): only returned to hand.
		return st.bouncedTargetValue(cfg, id)
	}
	if c := st.bf[id]; c != nil {
		// #6793 (symmetric_damage.go): a Descent into Avernus that kills
		// the bot first, its own or an opponent's.
		if v := st.symmetricDamageThreat(cfg, c); v > 0 {
			return v
		}
		// #6924: a permanent whose control passes on is priced as the
		// opponent's it becomes (passing_control.go).
		// #8521 (teams.go): and so is the teammate's, as removal's
		// target; a pump at it is worth what one at the bot's own is.
		if st.countsAsMine(c) || st.mateCard(c) {
			return cfg.OwnPermanentTarget
		}
		if cfg.PriceStackDoom && st.doomedOnStack(c, cfg.PriceStackRemoval, cfg.AbilitiesOnStack) {
			// stack_doom.go: the stack already removes it.
			return 0
		}
		if cfg.PriceCombatDoom && st.combatDoomedAtNothing(c, cfg.CombatDoomFreesAttackers) {
			// #7099 (combat_doom.go): this combat already kills it.
			return 0
		}
		if v, ok := st.leavingTargetValue(cfg, c); ok {
			// #8591 (removal_leaving.go): a delayed trigger takes it away
			// this turn.
			return v
		}
		// #7070 (stack_sweep.go): what a sweep on the stack leaves.
		left := st.sweepLeaves(cfg, c)
		if left <= 0 {
			return 0
		}
		// #6719 (pick_by_outcome.go): an Aura on a land.
		// #8444 (removal_spent_rows.go): not for a trigger it has used.
		vc := c
		if cfg.RemovalDropsSpentRows {
			vc = spentRowsDropped(c)
		}
		base := st.landAuraValue(cfg, c, st.permanentValue(opposingLossUntapped(cfg, vc)))
		if isCreature(c) {
			base = st.w.CreatureValue(vc)
			if cfg.RemovalSeesAttackGrowth {
				// #6921: Kalonian Hydra at its next attack's size.
				base = max(base, st.w.CreatureValue(attackGrown(vc)))
			}
		}
		// #8055 (duel_dork_kill.go): a duel opponent's opening mana.
		base += st.duelOpeningDorkTempo(cfg, c)
		// #6658, #6719 (engine_growth.go): the board an engine grows.
		base += st.engineGrowth(cfg, c)
		// #6719 (opposing_yield.go): what its declared firing rows yield.
		base += st.opposingYield(cfg, c)
		// #7717 (shared_draw_engines.go): less the cards it gives the bot.
		if loss := st.sharedDrawLoss(cfg, c); loss > 0 {
			base = max(base-loss, 0)
		}
		// #6767 (attack_tax_relief.go): the attacks a tax stops.
		base += st.attackTaxRelief(cfg, c)
		// #7073 (opponent_amps.go): the damage an amplifier adds.
		base += st.opponentAmpThreat(cfg, c)
		// #6719 (commander_clock.go): what shields a clocked commander.
		base += st.clockShield(cfg, c)
		// #7214 (lord_anthem.go): what a lord's anthem gives.
		base += st.anthemLoss(cfg, c)
		// #8402 (commander_grant.go): what a Background gives.
		base += st.commanderGrantLoss(cfg, c)
		// #9899 (granted_mana_removal.go): the mana rows it grants.
		base += st.grantedManaRemoval(cfg, c)
		// #8103 (rock_removal_turns.go): a rock's mana over the rounds left.
		base = max(base, st.rockRemovalFloor(cfg, c))
		// #10318 (hand_mill_answer.go): a Folio that decks the bot soon.
		base = max(base, st.handMillThreat(cfg, c))
		// #6699 (mana_denial.go): mana its controller has nothing to
		// spend on.
		base *= st.manaDenialShare(cfg, c)
		// #8103: the bot's own Auras go with it.
		base -= st.ownAurasLost(cfg, c)
		if cfg.PriceSagaChapters {
			// #6719 (saga_chapters.go): the chapters a Saga has left.
			base *= sagaShareLeft(c)
		}
		// #9465 (lifespan_target.go): the turns vanishing or fading leaves.
		base *= st.lifespanShare(cfg, c)
		// #2679: a commander comes back from the command zone, unless
		// its next hit kills the bot (removal_threat.go, #6660). #8307
		// (held_steals.go): and the bot's own card a Sower holds comes back,
		// so removing that card itself loses it.
		return (st.threatRemovalValue(cfg, c, base) + st.heldReturnValue(cfg, c) - st.heldOwnLoss(cfg, c)) * left
	}
	if c := st.stack[id]; c != nil {
		// #8521: the teammate's spell is not countered.
		if c.Controller == st.me || st.mate(c.Controller) {
			return -cfg.CounterValue * 2
		}
		if cfg.PriceUncounterable && st.stackItemCantBeCountered(id) {
			// uncounterable.go: the counter does nothing.
			return 0
		}
		if cfg.PriceCounterRelevance && st.counterIrrelevant(id) {
			// counter_relevance.go: already countered, or aimed only
			// at another opponent.
			return 0
		}
		if cfg.PriceCounterThreat {
			// counter_threat.go: by what the spell would do to the bot.
			if v, ok := st.counterThreat(cfg, c); ok {
				return v
			}
		}
		return cfg.CounterValue
	}
	// A graveyard or exile target: recursion, reanimation, something
	// that puts a card back where we can use it.
	if c := st.graveyard[id]; c != nil {
		if c.Owner == st.me {
			// #7579: a card it can already cast from there gains less
			// (castable_regrowth.go), and Exhume is worth the creature it
			// would return (each_reanimates.go).
			return max(st.regrowthGain(cfg, c, st.cardValue(cfg, c)), st.regrownReanimationValue(cfg, c))
		}
		return cfg.OwnPermanentTarget
	}
	// #3259: a card in exile. The commonest reason to point at one is to
	// TAKE it (The Darkness Crystal puts an exiled creature onto the
	// battlefield under the activator's control, whoever owned it), so a
	// card is worth what it is worth to the bot regardless of owner; a
	// hate effect over exile (Pull from Eternity) scores the same, and the
	// worst that costs is one cheap card spent on a good target. A card
	// the view does not show (face down, unseen) is not in this map and
	// is the 0 it always was.
	if c := st.exile[id]; c != nil {
		return st.cardValue(cfg, c)
	}
	return 0
}

// leaderBoost scales a payoff by how much of a problem its owner is:
// the table's biggest threat is worth hitting more than the seat
// that has done nothing all game. Returns 1 for a non-leader.
func (st *state) leaderBoost(cfg Config, seat string) float64 {
	if b, ok := st.teamDuelBoost(cfg, seat); ok {
		// #9871 (team_duel_boost.go): a 2HG team is one opponent.
		return b
	}
	if seat == st.leader && seat != st.me {
		return cfg.LeaderBoost
	}
	return 1
}

// cardValue is "how much do I want this card", for cards that are
// not on the battlefield: in hand, in a graveyard, on top of a
// library. Used by the discard, sacrifice, search and scry branches.
func (st *state) cardValue(cfg Config, c *protocol.CardView) float64 {
	if c == nil {
		return 0
	}
	switch {
	case isLand(c):
		// Lands are wanted early and dead late.
		if st.myMana < cfg.LandsWanted {
			return st.w.ManaSource * 1.5
		}
		return st.w.ManaSource * 0.3
	case isCreature(c) || isPermanentSpell(c):
		v := st.w.permanentValue(c)
		if manaValue(c.ManaCost, 0) > st.myMana+1 {
			v *= 0.6 // can't cast it for a while
		}
		return v
	default:
		v := cfg.SpellPerMana * float64(manaValue(c.ManaCost, 0))
		if manaValue(c.ManaCost, 0) > st.myMana+1 {
			v *= 0.6
		}
		return v
	}
}

// manaValue parses a Scryfall mana-cost string into a mana value
// (CR 202.3). Generic digits add their value, {X} adds x, a
// monocoloured hybrid {2/W} adds its larger component, 2 (CR 202.3f),
// and every other symbol — coloured, two-colour hybrid, Phyrexian,
// snow — counts as one.
//
// This is a second copy of game.ParsedCost.ManaValue, and it has to
// be: a policy package may not import internal/game (ADR 0033 §3,
// imports_test.go), and the engine's parser rejects the joined
// "{1}{R} // {1}{U}" split-card cost this loop reads as the sum of
// its halves. TestManaValueMatchesTheRules pins it to the same table
// the engine's test uses; keep the two in step.
func manaValue(cost string, x int) int {
	total := 0
	for {
		i := strings.IndexByte(cost, '{')
		if i < 0 {
			return total
		}
		j := strings.IndexByte(cost[i:], '}')
		if j < 0 {
			return total
		}
		sym := cost[i+1 : i+j]
		cost = cost[i+j+1:]
		switch sym {
		case "X", "x":
			total += x
		case "":
			// malformed; skip
		default:
			if n, err := strconv.Atoi(sym); err == nil {
				total += n
			} else if l, _, ok := strings.Cut(sym, "/"); ok {
				// Hybrid: the larger component (CR 202.3f). Only a
				// monocoloured {2/W} has a numeric half; {W/U},
				// {C/W} and Phyrexian {W/P} are all one.
				if n, err := strconv.Atoi(l); err == nil && n > 1 {
					total += n
				} else {
					total++
				}
			} else {
				total++
			}
		}
	}
}

// colorSymbols counts each coloured pip across a set of mana costs,
// so the mana_pick branch can add the colour the bot's own hand
// actually wants.
func colorSymbols(cards []protocol.CardView) map[string]int {
	out := map[string]int{}
	for i := range cards {
		cost := cards[i].ManaCost
		for _, ch := range cost {
			switch ch {
			case 'W', 'U', 'B', 'R', 'G', 'C':
				out[string(ch)]++
			}
		}
	}
	return out
}

// valueOfCompanion prices the companion special action (CR 116.2g,
// ADR 0172 §7): pay {3} and put a known card into your hand. That is a
// card drawn, so it is worth a card in hand (Weights.Hand), plus a
// little for what the card is: a tenth of the hand-card weight per
// point of its mana value, so a bigger companion is a bigger draw. It
// sits above the flat special-action price and below a real spell of
// any size, so the bot takes it with mana it would otherwise leave
// unused and does not skip a cast for it. The card is the bot's own
// companion, which its seat view shows (PlayerView.Companion).
func (p *Policy) valueOfCompanion(st *state, sp specialActionParams) (float64, string) {
	v := st.w.Hand
	if st.seat != nil && st.seat.Companion != nil && st.seat.Companion.InstanceID == sp.CardID {
		c := st.seat.Companion
		v += st.w.Hand * 0.1 * float64(manaValue(c.ManaCost, 0))
		return v, "take companion " + c.Name
	}
	return v, "take companion"
}

// valueOfPlanarDie prices CR 901.9's planar die (ADR 0216 §4, #6519, a
// follow-up to epic #4870): the first roll each turn is free, and the
// bot takes it at the flat special-action value, so it rolls once it
// has nothing better to do in its main phase. Each later roll costs one
// more, and this evaluator cannot see what a chaos face or a planeswalk
// is worth, so a roll the wire prices above {0} is never taken: the bot
// would otherwise tap its lands into the die turn after turn. The
// enumerator offers the move only in the bot's own main phase with
// priority and an empty stack; the price reads the die cost the view
// carries (PlanechaseView.DieCost), already through the CR 601.2f pass.
func (p *Policy) valueOfPlanarDie(st *state) (float64, string) {
	if st.view == nil || st.view.Planechase == nil {
		return -1, "planar die: no planar state"
	}
	if cost := st.view.Planechase.DieCost; cost != "{0}" {
		return -1, "planar die costs " + cost
	}
	if p.cfg.PriceChaosRows {
		// #8337 (chaos_price.go): and the face-up planes' chaos.
		return p.chaosRollValue(st)
	}
	return p.cfg.SpecialActionValue, "roll the free planar die"
}

// valueOfUnlock prices the CR 709.5e unlock special action (ADR 0103,
// owner decision 5) like casting a spell of the unlocked door's mana
// value: unlocking a door is paying that half's cost for that half's
// text, which is what casting it would have bought. An UNIMPLEMENTED
// Room's door does nothing the engine runs, so it falls back to the
// flat special-action value rather than being priced as a real spell.
func (p *Policy) valueOfUnlock(st *state, sp specialActionParams) (float64, string) {
	c := st.bf[sp.CardID]
	face := 0
	if sp.Door == "right" {
		face = 1
	}
	if c == nil || face >= len(c.Faces) || c.Unimplemented {
		return p.cfg.SpecialActionValue, "unlock door"
	}
	return p.cfg.SpellPerMana * float64(manaValue(c.Faces[face].ManaCost, 0)), "unlock " + c.Faces[face].Name
}

// turnedFaceUpValue is what the card under the bot's face-down permanent
// c does as it is turned up, when it declares a TurnedFaceUp purpose, and
// the note for the pump it gives this turn's attack ("" when none).
func (p *Policy) turnedFaceUpValue(st *state, c *protocol.CardView) (float64, string) {
	if c == nil || c.Purpose == nil || c.Purpose.TurnedFaceUp == nil {
		return 0, ""
	}
	var v float64
	var ps purposeSet
	ps.add(c.Purpose.TurnedFaceUp)
	if p.purposePriced(ps) {
		v += p.purposeValue(st, ps, 0, c, false)
	}
	v += p.unpricedRiderValue(st, ps, c)
	// #7975: and the card it returns from the graveyard to hand
	// (face_up_return.go).
	v += p.faceUpReturnValue(st, c.Purpose.TurnedFaceUp)
	// #3776: and the pump it gives the creature for this turn's attack
	// (face_up_pump.go).
	pv, note := p.faceUpPumpValue(st, c, c.Purpose.TurnedFaceUp.Pump)
	if note != "" {
		v += pv
	}
	return v, note
}

// valueOfTurnFaceUp prices the CR 708.6 turn-face-up special action
// (ADR 0189 decision 4). It keeps the flat special-action value and
// adds a small bonus for the megamorph route (CR 702.37b), the one
// offer that turns the permanent up AND adds a +1/+1 counter. A
// manifested Den Protector offers its mana cost and its megamorph cost
// for the same {1}{G}, so the bonus is what makes the bot take the
// counter; when the two cost differently the flat values tie and the
// enumerator's order, cheaper first, decides.
//
// The megamorph route is read off the move label, which names the
// route and its counter whenever a permanent has two offers (a lone
// offer has nothing to choose between, so it needs no bonus).
//
// #5249: a turn-face-up cost with an {X} (Aurelia's Vindicator's
// disguise {X}{3}{W}) arrives as ONE move, at the largest X the seat can
// pay (the enumerator's x_value, CR 107.3d), and the bot takes it at that
// X. Max affordable is the whole rule: the bot never trades X down to
// keep mana open, and the X is not priced into the value.
func (p *Policy) valueOfTurnFaceUp(st *state, m legal.Move, sp specialActionParams) (float64, string) {
	v := p.cfg.SpecialActionValue
	pumpNote := ""
	bodyNote := ""
	xNote := ""
	if sp.XValue > 0 {
		xNote = " for X=" + strconv.Itoa(sp.XValue)
	}
	// #3762: what the card under the face-down permanent does when it is
	// turned up, if it declares one: Unstable Hulk's skipped turn. The
	// view sends the controller that purpose and nothing else of the
	// card, since a face-down object has no text (CR 708.2a). Priced
	// like any declared purpose, so a turn lost is charged Weights.Turn.
	if c := st.bf[sp.CardID]; c != nil {
		pv, note := p.turnedFaceUpValue(st, c)
		v += pv
		pumpNote = note
		// #8172: and the creature it becomes (face_up_body.go).
		if bv := p.faceUpBodyValue(st, c); bv > 0 {
			v += bv
			bodyNote = " into " + c.FaceUp.Name
		}
	}
	// S82: a morph cost paid with a card from hand or permanents returned
	// to hand costs what those are worth, as a cast's costs do.
	if sp.DiscardID != "" {
		if p.cfg.DiscardCostByCard {
			v -= p.discardCost(st, sp.DiscardID, sp.CardID, []string{sp.DiscardID})
		} else {
			v -= st.w.Hand
		}
	}
	for _, id := range sp.ReturnIDs {
		v -= st.selfReturnCost(st.bf[id])
	}
	megamorph := sp.Route == "morph" && strings.Contains(m.Label, "megamorph")
	// #8989 (Config.FaceUpDeathIsLoss): a flip that leaves a 0/0 loses
	// the creature (face_up_dies.go).
	if c := st.bf[sp.CardID]; p.faceUpDies(c, megamorph) {
		return v - p.cfg.SpecialActionValue - st.w.CreatureValue(c), "special action: turn_face_up" + xNote + ", but " + c.FaceUp.Name + " dies as a 0/0 (CR 704.5f)"
	}
	if megamorph {
		return v * 1.1, "turn face up (megamorph, +1/+1 counter)" + bodyNote
	}
	return v, "special action: turn_face_up" + xNote + bodyNote + pumpNote
}
