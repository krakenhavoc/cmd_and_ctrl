package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// resolution_life.go is Config.PriceResolutionLife (#7056, #7057): life
// a spell's resolution takes from the bot, which is no cost (CR 118.1),
// is charged to the cast at LifeCostValue and refused below LifeFloor,
// as #6713 does for Feed the Swarm.
//
// In #3615's data19 two seats lost the next turn to it:
//
//   - Reanimate's "you lose life equal to that card's mana value" read
//     its target's mana value from the battlefield, where a graveyard
//     card is not, and the card declared nothing: Goldspan Dragon
//     returned at 9 life left the bot on 4 (56002 B, turn 16). Reanimate,
//     Grave Researcher's Reanimate and Command the Dreadhorde now declare
//     LosesLifeTargetManaValue, and the target's mana value is read from
//     the graveyard card it names.
//   - Ashes to Ashes deals 5 to its caster: cast at 11 it left the bot
//     on 6, swung out the next turn (55505 A, turn 40). A spell's fixed
//     damage to its controller is declared as DamagesController (Ashes
//     to Ashes 5, Notion Rain 2, Sarkhan's Rage 2).
//   - A removal that hands its target's controller a creature token
//     (Rapid Hybridization, Pongify) sets off that seat's creature-enters
//     damage payoffs: under Purphoros, God of the Forge the 3/3 Frog
//     Lizard dealt 2 to a bot on 4, which then died to the next
//     creature that entered (56709 A, turn 20). The token's entering is
//     charged the damage the receiver's payoffs deal each opponent
//     (mass_return.go's enterDamage, #6923), once per token.
//
// Off (the baseline and the arena's `heuristic-freeresolutionlife`)
// each is free, as before.

// graveyardCard is the card with instance id in any seat's graveyard,
// or nil.
func (st *state) graveyardCard(id string) *protocol.CardView {
	if st.view == nil || id == "" {
		return nil
	}
	for i := range st.view.Seats {
		cs := st.view.Seats[i].Graveyard.Cards
		for j := range cs {
			if cs[j].InstanceID == id {
				return &cs[j]
			}
		}
	}
	return nil
}

// resolutionLifeLoss is the life a cast's own resolution takes from its
// caster: its targets' mana value where it declares
// LosesLifeTargetManaValue (graveyard targets only under
// PriceResolutionLife), and its DamagesController under
// PriceResolutionLife.
func (p *Policy) resolutionLifeLoss(st *state, card *protocol.CardView, cp castParams) int {
	loses, loss := false, 0
	for _, pv := range castPurposeViews(card, cp) {
		if pv == nil {
			continue
		}
		if pv.LosesLifeTargetManaValue {
			loses = true
		}
		if p.cfg.PriceResolutionLife {
			loss += pv.DamagesController
		}
	}
	if loses {
		for _, t := range cp.Targets {
			c := st.bf[t.ID]
			if c == nil && p.cfg.PriceResolutionLife {
				c = st.graveyardCard(t.ID)
			}
			if c != nil {
				loss += manaValue(c.ManaCost, 0)
			}
		}
	}
	return loss
}

// giftEnterDamageCost is the life the creature tokens a removal's picks
// hand their controllers take from the bot as they enter: each token
// sets off every creature-enters damage payoff its new controller has
// (Purphoros), the removed permanent's own aside. It is priced at
// LifeCostValue; refuse is set when it would leave the bot below
// LifeFloor.
func (p *Policy) giftEnterDamageCost(st *state, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) (float64, bool) {
	if !p.cfg.PriceResolutionLife || st.view == nil {
		return 0, false
	}
	loss := 0
	for _, t := range targets {
		if t.Kind == "player" {
			continue
		}
		e := entryOf(t)
		if e == nil || e.Returns == nil || e.Returns.CreatureTokens <= 0 {
			continue
		}
		c := st.bf[t.ID]
		if c == nil || c.Controller == st.me || st.passesAway(c) {
			continue
		}
		per := 0
		for i := range st.view.Battlefield.Cards {
			o := &st.view.Battlefield.Cards[i]
			if o.Controller == c.Controller && o.InstanceID != c.InstanceID {
				per += enterDamage(o)
			}
		}
		loss += per * e.Returns.CreatureTokens
	}
	if loss <= 0 {
		return 0, false
	}
	life := st.myLife()
	if life-loss < p.cfg.LifeFloor {
		return 0, true
	}
	return st.w.LifeCostValue(life, loss), false
}
