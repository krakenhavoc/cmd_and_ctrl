package legal

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

type attackParams struct {
	Attacker string `json:"attacker"`
	Target   string `json:"target"`

	// AutoTap lets the declaration tap lands for the CR 508.1h attack
	// tax (ADR 0080). Set only when the seat's pool alone cannot cover
	// the tax but the tapper can, exactly as the cast arm sets it —
	// the Move doc's promise is that Params is EXACTLY the payload
	// that performs the move, so a move offered on the strength of the
	// tapper has to carry permission to use it.
	AutoTap bool `json:"auto_tap,omitempty"`

	// PhyrexianLife is how many symbols of the attack tax are paid with
	// 2 life each (CR 107.4f; ADR 0131: a {B} under K'rrik). Set only
	// when mana alone cannot cover the tax, as the cast arm does, and
	// the same `phyrexian_life` field the declaration verb reads.
	PhyrexianLife int `json:"phyrexian_life,omitempty"`

	// Exert is the choice to exert the attacker as it attacks
	// (CR 701.43d, ADR 0130 §6). Set only on the twin move.
	Exert bool `json:"exert,omitempty"`

	// Enlist is the creature the attacker enlists as it attacks
	// (CR 702.154a, #5658). Set only on the enlist twin moves.
	Enlist string `json:"enlist,omitempty"`
}

type blockParams struct {
	Blocker  string `json:"blocker"`
	Attacker string `json:"attacker"`
}

// blocksParams is the set-shaped declare_blockers payload (#750). A
// block that only exists as a group — the two creatures a menace
// attacker takes — cannot be sent as two declare_blocker actions,
// because the first would be refused for too_few_blockers.
type blocksParams struct {
	Blocks []blockParams `json:"blocks"`
}

// combatMoves enumerates per-creature attack and block declarations,
// and a pending defender's finish_blocks. The engine's verbs check only
// the step and the card's controller, so the timing is decided here:
//
//   - A defending seat declares blockers while priority is parked for
//     the declaration (#1501), so blocks are not priority-gated.
//   - The active seat declares attackers only while it holds priority
//     (#2462). CR 508.1 has it declare first and CR 508.2 then gives
//     it priority; this engine stages the declaration inside that
//     first priority window (attackers.go), and the active seat's pass
//     is the declaration's checkpoint (#1571). Once it has
//     passed, another seat holds priority and the declaration is over:
//     an attack offered then is one the engine refuses as soon as the
//     step ends, and a bot holding no priority took it as its only
//     legal move. The #1571 owed-requirement case is unaffected,
//     because there the pass is withheld and the active seat keeps
//     priority.
//
// Attack and block sets are combinatorial; a policy composes a full
// declaration from these per-creature moves, re-enumerating after
// each one (a declared attacker drops out of the list because the
// engine taps it; a declared blocker drops out because it is already
// blocking).
//
// Where the engine is lax, this is strict (CR 508.1a / 509.1a): an
// attacker must be untapped and controlled by the active seat, and
// may only attack an opponent who is still in the game; a blocker
// must be untapped, controlled by the defending seat, and may only
// block an attacker that is attacking that seat.
func (e *enumerator) combatMoves() {
	g := e.g
	switch g.Turn.Step {
	case game.StepDeclareAttackers:
		if !isActiveSeat(g, e.seat) || !holdsPriority(g, e.seat) {
			return
		}
		// #3621 / CR 508.1: once the declaration is locked in (its
		// attack triggers on the stack or resolved) it is over, and
		// the verb refuses a late attacker — the window back to the
		// active player after the triggers resolve offers none.
		if g.AttackDeclarationOverForEffect() {
			return
		}
		// #4154: another player chose the attackers. In the active
		// player's half they point the chosen ones and pay; once both
		// halves are done nothing more attacks.
		if g.AttackChosenForEffect() {
			return
		}
		if g.AttackTargetsPhaseForEffect() {
			e.attackTargetsMoves()
			return
		}
		// S11-07: an odd declaration under Rule with an Even Hand; taking
		// one creature back is always an answer to the withheld pass.
		e.undeclareAttackerMoves()
		// #4154: in the declarer's half nothing is paid (the costs are
		// the active player's, at their half) and nothing is exerted.
		deferTax := g.AttackDeclarerPhaseLiveForEffect()
		// #9440: a declarer on the active team makes their own costs'
		// choices as they choose; only the tax waits.
		noExtras := deferTax && !g.ChoosesOwnAttackersForEffect(e.seat)
		// #1571 / CR 508.1d: while the declaration owes a requirement,
		// the attacks that would answer it. Nil at every table with no
		// requirement to meet, which is nearly all of them.
		owed := g.MustAttackForEffect()
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if deferTax && g.AttackDeclinedForEffect(c.InstanceID) {
				continue
			}
			// S24: the attacker-side eligibility rule is
			// game.AttackerEligible and the ENGINE's bulk
			// DeclareAttackers runs the same function. This list used
			// to be spelled out here — controller, creature,
			// untapped, not already declared, no defender, not
			// summoning sick — and spelled out again in the engine,
			// which is the arrangement #544 hung a table with: the
			// enumerator offered a move the engine refused, and a
			// seat that owes a decision is enumerated that decision's
			// answers and nothing else, so there was nothing else to
			// do. "Can't attack" (Pacifism) joins the list inside
			// that one function and both sides get it at once.
			if !game.AttackerEligible(c, e.seat) {
				continue
			}
			// ADR 0122 §6.2: the scope a Source filter asks about.
			if !e.enter(scope{source: c.InstanceID}) {
				continue
			}
			// S27: an attacker may be declared against a player, a
			// planeswalker or a battle (CR 508.1d), so the target set
			// comes from the engine rather than from a walk over the
			// seats. Enumerating only players would have left the bot
			// unable to see a lethal swing at a planeswalker.
			//
			// ADR 0106 §2 (#1794): per ATTACKER, not per seat — a
			// creature that "can't attack its owner" (Xantcha) is not
			// offered its owner, through the same restriction check
			// both declaration verbs run (#544). The digest's
			// attack_targets is built from these moves, so the
			// client's per-attacker gate follows.
			for _, t := range g.AttackTargetsForAttackerForEffect(c) {
				decl := []game.AttackDeclaration{{Attacker: c.InstanceID, Target: t.ID}}
				// #1507, CR 508.1c: a count limit (Silent Arbiter,
				// Crawlspace) the declaration verb would refuse is
				// not offered — the same function, so the two cannot
				// disagree (#544). Moves are one creature at a time,
				// so a seat under Silent Arbiter is offered attacks
				// until one creature is attacking, then none; under
				// Crawlspace, attacks at that player until two are.
				if g.AttackLimitRefusalForEffect(decl) != nil {
					continue
				}
				// #1571, CR 508.1d: a declaration that makes a
				// requirement unobeyable (a goaded creature at its
				// goader while another opponent is open; a creature
				// with no requirement into the one slot Zurgo needs)
				// is refused by the verb, so it is not offered — the
				// same function (#544).
				if g.AttackRequirementRefusalForEffect(decl) != nil {
					continue
				}
				// ADR 0080 / #1063: the CR 508.1h attack tax. Priced
				// through the SAME function the engine charges
				// (PriceAttackDeclarationForEffect), so the price the
				// bot is offered and the price it is charged cannot
				// disagree, and dropped outright when the seat cannot
				// pay it — the #544 rule, that a bot is never offered
				// a move the engine refuses.
				//
				// Priced per (attacker, target) pair because that is
				// the granularity the move declares: the engine
				// charges one declaration verb call at a time, so
				// three separate attacks under Propaganda pay {2}
				// three times, and each re-enumeration prices the next
				// one against the mana the last one left.
				price := g.PriceAttackDeclarationForEffect(decl)
				if deferTax {
					price = game.AttackTaxPrice{}
				}
				// #6190, CR 508.1d: "If a creature can't attack unless a
				// player pays a cost, that player is not required to pay
				// that cost." A cost paid in PERMANENTS — Exalted
				// Dragon's land, Hollow Warrior's tapped creature — is a
				// decision no enumerator may make for a seat (which land?
				// which creature?), so a declaration that owes one is not
				// offered and the bot declines it. A human declares it
				// from the dock, naming the permanents.
				if len(price.NonMana) > 0 {
					continue
				}
				autoTap, phyLife := false, 0
				if !price.IsFree() {
					// #1600: widened as the engine's tax payment
					// widens it (payAbilityManaCostLocked).
					total := e.g.CostAsPaidByForEffect(e.seat, game.ManaSpendContext{}, price.Total, 0)
					var ok bool
					// Mana first, then the tapper, then (ADR 0131) 2
					// life per symbol the tax lets life pay. If none
					// of them covers it the move is not offered at all.
					if autoTap, phyLife, ok = e.attackTaxPayment(total); !ok {
						continue
					}
					// #5869: and the life the tax charges, from what
					// the Phyrexian payment leaves (CR 119.4).
					if !e.g.CanPayLifeLocked(e.p, price.Life+phyLife*game.PhyrexianLifePerSymbol) {
						continue
					}
				}
				e.add(Move{
					Type:   TypeDeclareAttacker,
					Player: e.seat,
					Kind:   KindAttack,
					Label:  attackMoveLabel(g, t, c.Name, price) + attackLifeLabel(phyLife),
					Source: c.InstanceID,
					// #1571: an attack that answers an owed
					// requirement is the declaration's unconditional
					// answer while the pass is withheld — nothing else
					// can act in the active player's priority window to
					// make the engine refuse it — so a seat whose
					// policy declines is not left holding the table.
					AlwaysLegal: owedPair(owed, c.InstanceID, t.ID),
					Cost:        withPhyrexianLife(attackTaxCost(price), phyLife),
					Params: mustJSON(attackParams{
						Attacker:      c.InstanceID.String(),
						Target:        t.ID.String(),
						AutoTap:       autoTap,
						PhyrexianLife: phyLife,
					}),
				})
				// ADR 0130 §6: "You may exert this creature as it
				// attacks" is an optional cost to attack (CR 701.43d,
				// 508.1g), so the same attack is offered again with
				// `exert: true`, through the function the verb checks
				// (#544). Not gated on the linked trigger having a
				// target: the creature may be exerted anyway (the
				// Glorybringer ruling). Never AlwaysLegal: a
				// requirement is met without paying an optional cost
				// (CR 508.1d), so the plain move is the owed answer.
				if !noExtras && g.CanExertAsItAttacksForEffect(c) {
					e.add(Move{
						Type:   TypeDeclareAttacker,
						Player: e.seat,
						Kind:   KindAttack,
						Label:  attackExertMoveLabel(g, t, c.Name, price) + attackLifeLabel(phyLife),
						Source: c.InstanceID,
						Cost:   withPhyrexianLife(attackTaxCost(price), phyLife),
						Params: mustJSON(attackParams{
							Attacker:      c.InstanceID.String(),
							Target:        t.ID.String(),
							AutoTap:       autoTap,
							PhyrexianLife: phyLife,
							Exert:         true,
						}),
					})
				}
				// #5658: enlist is an optional cost to attack too
				// (CR 702.154b), so the attack is offered once more
				// for each creature the attacker may enlist, through
				// the function the verb checks. Never AlwaysLegal,
				// for exert's reason.
				if !noExtras {
					for _, enlisted := range g.EnlistCandidatesForEffect(c) {
						e.add(Move{
							Type:   TypeDeclareAttacker,
							Player: e.seat,
							Kind:   KindAttack,
							Label:  attackEnlistMoveLabel(g, t, c.Name, enlisted, price) + attackLifeLabel(phyLife),
							Source: c.InstanceID,
							Cost:   withPhyrexianLife(attackTaxCost(price), phyLife),
							Params: mustJSON(attackParams{
								Attacker:      c.InstanceID.String(),
								Target:        t.ID.String(),
								AutoTap:       autoTap,
								PhyrexianLife: phyLife,
								Enlist:        enlisted.String(),
							}),
						})
					}
				}
			}
		}
	case game.StepDeclareBlockers:
		// Attackers pointed at this seat.
		// S27: "attacking this seat" is the DEFENDING player of the
		// declaration, not a bare id match — an attack on a
		// planeswalker names the walker and is defended by its
		// controller. #1364: the ATTACKER-based read, so a creature
		// whose planeswalker or battle has left combat is still
		// offered to the player who was defending it (CR 506.4c) —
		// the same answer the generator below and the verb give.
		var attackers []*game.Card
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.AttackingTarget == uuid.Nil {
				continue
			}
			// CR 805.10d (ADR 0248 §7): or at the seat's defending
			// teammate, whose attackers this seat may block too. A
			// defending teammate with no attacker of its own still
			// owes its declaration, so it must be offered "No blocks"
			// (#8521: every 2HG table stalled here without this).
			if g.DefendsWith(g.DefendingPlayerForAttackerForEffect(c.InstanceID), e.seat) {
				attackers = append(attackers, c)
			}
		}
		if len(attackers) == 0 {
			return
		}
		// #750, ADR 0045 addendum Decision 14: the options come from
		// the engine's own generator, which runs the same validator
		// DeclareBlockers runs. That is what keeps the enumerator, the
		// #328 auto-pass signal and the verb in agreement (ADR 0045
		// §3) now that block legality includes a COUNT: a lone block
		// on a menace attacker is refused, so it is never offered,
		// and the two-creature block that IS legal is offered as one
		// grouped move rather than as two singles the engine would
		// reject one at a time.
		//
		// BlockerEligible, the per-card test the wire's
		// block_decision_seats signal uses, is applied inside the
		// generator for the same agreement reason.
		for _, opt := range e.blockOptions() {
			if len(opt.Blocks) == 0 {
				continue
			}
			// ADR 0122 §6.2: a block is the blocker's move (its Source)
			// and the attacker's too, so a Source filter naming either
			// keeps it.
			if !e.enterBlock(opt) {
				continue
			}
			first := opt.Blocks[0]
			atk := cardByID(g, first.Attacker)
			if atk == nil {
				continue
			}
			// #1597, CR 509.1c: the option the seat's requirements are
			// owed. While it is on offer the seat's pass is withheld
			// (blockRequirementOwed), and nothing another seat can do
			// in this seat's priority window makes the engine refuse
			// it, so it is the declaration's unconditional answer — a
			// defender whose policy declines is not left holding the
			// table. The attack side's AlwaysLegal (#1571), mirrored.
			if opt.Required {
				e.add(requiredBlockMove(g, e.seat, opt))
				continue
			}
			// ADR 0221 / CR 509.1d: a block tax (Archangel of Tithes)
			// is paid when the declaration completes, so a block is
			// offered only while the seat could still pay for every
			// block it has staged plus this one — a bot is never left
			// holding blocks its finish_blocks cannot pay for (#544).
			// The move carries what it ADDS to the price.
			taxMana, taxLife, affordable := e.blockTaxAddition(opt)
			if !affordable {
				continue
			}
			if len(opt.Blocks) == 1 {
				blk := cardByID(g, first.Blocker)
				if blk == nil {
					continue
				}
				e.add(Move{
					Type:   TypeDeclareBlocker,
					Player: e.seat,
					Kind:   KindBlock,
					Label:  "Block " + visibleName(g, atk, e.seat) + " with " + blk.Name + blockTaxLabel(taxMana, taxLife),
					Source: blk.InstanceID,
					Cost:   blockTaxCost(taxMana, taxLife),
					Params: mustJSON(blockParams{Blocker: blk.InstanceID.String(), Attacker: atk.InstanceID.String()}),
				})
				continue
			}
			set := blocksParams{Blocks: make([]blockParams, 0, len(opt.Blocks))}
			names := make([]string, 0, len(opt.Blocks))
			ok := true
			for _, d := range opt.Blocks {
				blk := cardByID(g, d.Blocker)
				if blk == nil {
					ok = false
					break
				}
				set.Blocks = append(set.Blocks, blockParams{
					Blocker:  d.Blocker.String(),
					Attacker: d.Attacker.String(),
				})
				names = append(names, blk.Name)
			}
			if !ok {
				continue
			}
			e.add(Move{
				Type:   TypeDeclareBlockers,
				Player: e.seat,
				Kind:   KindBlock,
				Label:  "Block " + visibleName(g, atk, e.seat) + " with " + joinNames(names) + blockTaxLabel(taxMana, taxLife),
				Source: opt.Blocks[0].Blocker,
				Cost:   blockTaxCost(taxMana, taxLife),
				Params: mustJSON(set),
			})
		}
		if m, ok := e.finishBlocksMove(); ok {
			e.leave()
			e.add(m)
		}
	}
}

// finishBlocksMove is a pending defender's finish_blocks (#1501): "done
// blocking" with blocks staged, "no blocks" without. Priority is parked
// while anyone is declaring, so there is no pass to say it with, and a
// seat offered only block moves would have no way to end its
// declaration — a bot that wanted none of them would sleep and hold
// the table.
//
// Not offered while a CR 509.1c requirement is owed (#1597): the engine
// refuses the finish then, exactly as it refuses the pass, and the
// required blocks are offered as one AlwaysLegal move instead. Not
// offered to a seat whose declaration is complete, nor to one that is
// not defending. Marked AlwaysLegal: nothing another seat can do while
// priority is parked makes the engine refuse it (FinishBlocks is
// idempotent), so it is where an automated defender goes when its
// preferred block keeps bouncing.
//
// ADR 0221: with a CR 509.1d block tax on the staged blocks the move
// pays it — `auto_tap` set when the pool alone is short, MoveCost.Mana
// stamped with the whole price. The block moves were only offered while
// the seat could pay for everything staged, and nobody holds priority
// to change that while the declaration is open, so the finish stays
// AlwaysLegal.
//
// Caller holds the enumerator's read lock.
func (e *enumerator) finishBlocksMove() (Move, bool) {
	g, seat := e.g, e.seat
	if g.BlockDeclarationStatusLocked(seat) != game.BlockDeclarationPending || blockRequirementOwed(g, seat) {
		return Move{}, false
	}
	label := "No blocks"
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == seat && c.BlockingTarget != uuid.Nil {
			label = "Done blocking"
			break
		}
	}
	m := Move{
		Type:        TypeFinishBlocks,
		Player:      seat,
		Kind:        KindFinishBlocks,
		Label:       label,
		AlwaysLegal: true,
	}
	if price := g.PriceBlockDeclarationForEffect(seat); !price.IsFree() {
		if len(price.NonMana) > 0 {
			// #6190: the staged blocks owe permanents, which only the
			// defender can name. The button stays offered (it is
			// AlwaysLegal, and the step must be able to end), with no
			// payment params: finishing without them is refused, and
			// the step's own forced settle takes the blocks back.
			return m, true
		}
		total := g.CostAsPaidByForEffect(seat, game.ManaSpendContext{}, price.Total, 0)
		autoTap, phyLife, _ := e.attackTaxPayment(total)
		m.Label += blockTaxLabel(price.Cost, price.Life) + attackLifeLabel(phyLife)
		m.Cost = withPhyrexianLife(blockTaxCost(price.Cost, price.Life), phyLife)
		if autoTap || phyLife > 0 {
			m.Params = mustJSON(finishBlocksParams{AutoTap: autoTap, PhyrexianLife: phyLife})
		}
	}
	return m, true
}

// finishBlocksParams is finish_blocks' payment posture for a CR 509.1d
// block tax (ADR 0221), the attack declaration's trio.
type finishBlocksParams struct {
	AutoTap       bool `json:"auto_tap,omitempty"`
	PhyrexianLife int  `json:"phyrexian_life,omitempty"`
}

// blockTaxAddition is what declaring `opt` would add to the seat's
// CR 509.1d block tax, in mana and (#6191) life, and whether the seat
// could pay the staged blocks' price and that addition together (pool,
// then the tapper, then life for Phyrexian symbols — attackTaxPayment's
// test, which mirrors the engine's payer — and the life total for the
// life, CR 119.4). A per-blocker tax a creature already blocking pays
// adds nothing; a per-attacker tax (Hipparion) adds a line per new pair
// (game.PriceBlockAdditionForEffect).
//
// Caller holds the enumerator's read lock.
func (e *enumerator) blockTaxAddition(opt game.BlockOption) (mana string, life int, ok bool) {
	g := e.g
	add := g.PriceBlockAdditionForEffect(e.seat, opt.Blocks)
	// #6190, CR 509.1c: a block whose cost is paid in permanents is
	// never offered, for the reason an attack that owes one is not —
	// which permanent to tap is the defender's decision, and they are
	// not required to pay at all.
	if len(add.NonMana) > 0 {
		return "", 0, false
	}
	if add.IsFree() {
		return "", 0, true
	}
	staged := g.PriceBlockDeclarationForEffect(e.seat)
	if add.Life > 0 && !g.CanPayLifeLocked(e.p, staged.Life+add.Life) {
		return "", 0, false
	}
	if add.Cost == "" && staged.Cost == "" {
		return "", add.Life, true
	}
	total, err := game.ParseCost(staged.Cost + add.Cost)
	if err != nil {
		return "", 0, false
	}
	total = g.CostAsPaidByForEffect(e.seat, game.ManaSpendContext{}, total, 0)
	if _, _, ok := e.attackTaxPayment(total); !ok {
		return "", 0, false
	}
	return add.Cost, add.Life, true
}

// blockTaxCost is a block move's MoveCost under a block tax: the mana
// and life it adds, nil when it adds none.
func blockTaxCost(mana string, life int) *MoveCost {
	if mana == "" && life <= 0 {
		return nil
	}
	return &MoveCost{Mana: mana, Life: max(life, 0)}
}

// blockTaxLabel is a block move's label suffix under a block tax.
func blockTaxLabel(mana string, life int) string {
	switch {
	case mana == "" && life <= 0:
		return ""
	case life <= 0:
		return " (pay " + mana + ")"
	case mana == "":
		return fmt.Sprintf(" (pay %d life)", life)
	default:
		return fmt.Sprintf(" (pay %s and %d life)", mana, life)
	}
}

// attackRequirementOwed reports whether `seat` is the active player in
// declare_attackers with a CR 508.1d requirement their declaration
// could still obey and does not (#1571) — the case the engine refuses
// their pass in. Caller holds the enumerator's read lock.
func attackRequirementOwed(g *game.Game, seat uuid.UUID) bool {
	if g.Turn.Step != game.StepDeclareAttackers || !isActiveSeat(g, seat) {
		return false
	}
	// #4973: and a declaration that is one creature that can't attack
	// alone while a free companion could join it (CR 506.5), which the
	// same checkpoint refuses.
	// S11-07: and an odd declaration under "You can't attack with an odd
	// number of creatures" (Rule with an Even Hand).
	return g.AttackRequirementsUnmetForEffect() != nil || g.AttackAloneUnmetForEffect() != nil || g.AttackParityUnmetForEffect() != nil
}

// blockRequirementOwed reports whether `seat` is a defending player in
// declare_blockers whose pending declaration could still obey a
// CR 509.1c requirement it does not (#1597) — the case the engine
// refuses their pass in. Caller holds the enumerator's read lock.
func blockRequirementOwed(g *game.Game, seat uuid.UUID) bool {
	if g.Turn.Step != game.StepDeclareBlockers {
		return false
	}
	return g.BlockRequirementsUnmetForEffect(seat) != nil
}

// requiredBlockMove is the move for a BlockOption the seat's
// requirements are owed: the whole witness as one declare_blockers
// (or declare_blocker, for one block), marked AlwaysLegal.
func requiredBlockMove(g *game.Game, seat uuid.UUID, opt game.BlockOption) Move {
	parts := make([]string, 0, len(opt.Blocks))
	set := blocksParams{Blocks: make([]blockParams, 0, len(opt.Blocks))}
	for _, d := range opt.Blocks {
		name, atkName := "a creature", "an attacker"
		if b := cardByID(g, d.Blocker); b != nil {
			name = visibleName(g, b, seat)
		}
		if a := cardByID(g, d.Attacker); a != nil {
			atkName = visibleName(g, a, seat)
		}
		parts = append(parts, atkName+" with "+name)
		set.Blocks = append(set.Blocks, blockParams{Blocker: d.Blocker.String(), Attacker: d.Attacker.String()})
	}
	m := Move{
		Player:      seat,
		Kind:        KindBlock,
		Label:       "Block as required: " + joinNames(parts),
		Source:      opt.Blocks[0].Blocker,
		AlwaysLegal: true,
	}
	if len(set.Blocks) == 1 {
		m.Type = TypeDeclareBlocker
		m.Params = mustJSON(set.Blocks[0])
		return m
	}
	m.Type = TypeDeclareBlockers
	m.Params = mustJSON(set)
	return m
}

// owedPair reports whether (attacker, target) is one of the attacks
// that answers an owed requirement.
func owedPair(owed map[uuid.UUID][]uuid.UUID, attacker, target uuid.UUID) bool {
	for _, t := range owed[attacker] {
		if t == target {
			return true
		}
	}
	return false
}

// cardByID finds a battlefield permanent by instance ID. Caller holds
// the enumerator's read lock.
func cardByID(g *game.Game, id uuid.UUID) *game.Card {
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == id {
			return &g.Battlefield.Cards[i]
		}
	}
	return nil
}

// joinNames renders a group block's creatures for the move label:
// "A and B", "A, B and C".
func joinNames(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	}
	out := ""
	for i, n := range names[:len(names)-1] {
		if i > 0 {
			out += ", "
		}
		out += n
	}
	return out + " and " + names[len(names)-1]
}

// attackTargetLabel renders an attack target for the move's human
// label: a seat's name, or a permanent's card name.
// attackMoveLabel is the move's human line, with the CR 508.1h tax
// named when there is one. A bot's decision log and the client's move
// list both read it, and "Attack Alice with Bear" reads as free
// whether it is or not.
func attackMoveLabel(g *game.Game, t game.AttackTargetRef, attacker string, price game.AttackTaxPrice) string {
	label := "Attack " + attackTargetLabel(g, t) + " with " + attacker
	if price.IsFree() {
		return label
	}
	return label + " (pays " + price.Describe() + ")"
}

// attackExertMoveLabel is attackMoveLabel for the twin move that also
// exerts the attacker (ADR 0130 §6).
func attackExertMoveLabel(g *game.Game, t game.AttackTargetRef, attacker string, price game.AttackTaxPrice) string {
	label := "Attack " + attackTargetLabel(g, t) + " with " + attacker +
		" and exert it (it won't untap during your next untap step)"
	if price.IsFree() {
		return label
	}
	return label + " (pays " + price.Describe() + ")"
}

// attackEnlistMoveLabel is the enlist twin's label (#5658): the attack,
// and the creature tapped to pay enlist's cost (CR 702.154a).
func attackEnlistMoveLabel(g *game.Game, t game.AttackTargetRef, attacker string, enlisted uuid.UUID, price game.AttackTaxPrice) string {
	name := "a creature"
	if c, ok := g.LookupCardForEffect(enlisted); ok && c.Name != "" {
		name = c.Name
	}
	label := "Attack " + attackTargetLabel(g, t) + " with " + attacker +
		" and enlist " + name + " (tap it to add its power)"
	if price.IsFree() {
		return label
	}
	return label + " (pays " + price.Describe() + ")"
}

// attackTaxPayment is how the seat pays an attack tax `total` (already
// as the engine's payment reads it): from the floating pool, with the
// auto-tapper's help (autoTap), or — ADR 0131 — by paying 2 life for
// each of the fewest symbols that makes it payable. Mana first: the
// enumerator never spends life to save mana the board could produce.
// Reports false when none of them pays.
//
// The bounds are the ones the engine validates, so an offered payment is
// one the declaration accepts: the symbols the tax actually lets life
// pay, and game.CanPayLifeLocked (CR 119.4, CR 119.8).
func (e *enumerator) attackTaxPayment(total game.ParsedCost) (autoTap bool, phyrexianLife int, ok bool) {
	spend := game.EffectCostSpend(game.SpendPurposeUnknown) // #8371
	pay := func(cost game.ParsedCost) (tap, ok bool) {
		if e.p.ManaPool.CanPayFor(cost, 0, spend) {
			return false, true
		}
		// ADR 0118 §1: the pool tops up, as attackTaxAffordableLocked
		// asks it.
		if e.canAutoTap(cost, 0, spend, nil) {
			return true, true
		}
		return false, false
	}
	if tap, ok := pay(total); ok {
		return tap, 0, true
	}
	total = e.g.LifeGrantedCostForEffect(e.seat, total)
	for n := 1; n <= total.PhyrexianSymbols(); n++ {
		reduced, life := game.PhyrexianLifePlan(total, e.p.ManaPool, spend, n)
		if !e.g.CanPayLifeLocked(e.p, life) {
			break
		}
		if tap, ok := pay(reduced); ok {
			return tap, n, true
		}
	}
	return false, 0, false
}

// attackLifeLabel is the label suffix of an attack that pays part of
// its tax with life (ADR 0131). Empty for the usual attack.
func attackLifeLabel(symbols int) string {
	if symbols <= 0 {
		return ""
	}
	return fmt.Sprintf(" (paying %d life)", symbols*game.PhyrexianLifePerSymbol)
}

// attackTaxCost is the CR 508.1h price — its mana and (#5869) its life
// — as a fresh MoveCost, nil when the attack is free. Fresh so no two
// moves share one, the contract withCounterPrice has.
func attackTaxCost(price game.AttackTaxPrice) *MoveCost {
	if price.IsFree() {
		return nil
	}
	return &MoveCost{Mana: price.Cost, Life: max(price.Life, 0)}
}

func attackTargetLabel(g *game.Game, t game.AttackTargetRef) string {
	if t.Kind == game.AttackTargetPlayer {
		for _, p := range g.Seats {
			if p != nil && p.ID == t.ID {
				return p.Name
			}
		}
		return "a player"
	}
	if c, ok := g.LookupCardForEffect(t.ID); ok {
		return c.Name
	}
	return "a permanent"
}

// blockOptions is game.BlockOptionsLocked at this enumeration's cap,
// with the cap's cut filed (ADR 0122 §6.2). The cap bounds the minimum
// GROUPS per attacker (a menace attacker's pairs), so the generator is
// asked once more at one past it: an attacker that gains an option
// there had more groups than were offered. The options at the cap are
// the ones the seat is offered, unchanged. The second call is made
// only for a caller that asked for the report.
func (e *enumerator) blockOptions() []game.BlockOption {
	limit := e.opts.MaxExpansionPerSource
	opts := e.g.BlockOptionsLocked(e.seat, limit)
	if !e.report || len(opts) == 0 {
		return opts
	}
	offered := groupsPerAttacker(opts)
	wider := groupsPerAttacker(e.g.BlockOptionsLocked(e.seat, limit+1))
	// #2730: in attacker order, not map order, so the report lists its
	// cuts in the same order on every call.
	atks := make([]uuid.UUID, 0, len(wider))
	for atk := range wider {
		atks = append(atks, atk)
	}
	slices.SortFunc(atks, func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	for _, atk := range atks {
		if n := wider[atk]; n > offered[atk] {
			e.enter(scope{source: atk})
			e.noteCut(CapPerSource, n-offered[atk], true)
		}
	}
	e.leave()
	return opts
}

// groupsPerAttacker counts the multi-blocker options per attacker.
func groupsPerAttacker(opts []game.BlockOption) map[uuid.UUID]int {
	out := map[uuid.UUID]int{}
	for _, o := range opts {
		if o.Required || len(o.Blocks) < 2 {
			continue
		}
		out[o.Blocks[0].Attacker]++
	}
	return out
}

// enterBlock enters the scope of one block option: the first blocker,
// which is the move's Source. Under a Source filter it is admitted when
// the filter names any blocker or attacker in it, and then filed under
// that card, so "this card's moves" for an attacker includes the
// blocks on it.
func (e *enumerator) enterBlock(opt game.BlockOption) bool {
	if e.opts.Source != uuid.Nil && e.opts.Choice == "" {
		for _, d := range opt.Blocks {
			if d.Blocker == e.opts.Source || d.Attacker == e.opts.Source {
				return e.enter(scope{source: e.opts.Source})
			}
		}
	}
	return e.enter(scope{source: opt.Blocks[0].Blocker})
}

// undeclareAttackerMoves offers taking back each of the seat's staged
// attackers while "You can't attack with an odd number of creatures"
// refuses the pass (S82 S11-07): each one is an unconditional answer, so a
// seat whose staged declaration is odd and can't grow is never stuck.
// Caller holds the enumerator's read lock.
func (e *enumerator) undeclareAttackerMoves() {
	g := e.g
	if g.AttackParityUnmetForEffect() == nil {
		return
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != e.seat || c.AttackingTarget == uuid.Nil || g.AttackAnnouncedForEffect(c.InstanceID) {
			continue
		}
		params, _ := json.Marshal(struct {
			Attacker string `json:"attacker"`
		}{c.InstanceID.String()})
		e.add(Move{
			Type:        TypeUndeclareAttacker,
			Player:      e.seat,
			Params:      params,
			Kind:        KindUndeclareAttack,
			Label:       "Take back " + c.Name + "'s attack",
			Source:      c.InstanceID,
			AlwaysLegal: true,
		})
	}
}
