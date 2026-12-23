package game

import "github.com/google/uuid"

// teach.go — "Teach {cost}" (S82 GAP8b, #6479), a Mystery Booster 2
// playtest keyword with no Comprehensive Rules entry. Pyromancy 101
// prints its reminder:
//
//	"Teach {1}{R} (Then exile this spell taught to a creature you
//	 control. For as long as this card remains exiled, that creature has
//	 "{T}: Copy the exiled card. You may cast the copy for its teach
//	 cost.")"
//
// It is cipher (CR 702.99, cipher.go) with three differences, and it
// rides cipher's machinery for everything else:
//
//   - the exile is not optional. It is the spell's last instruction, so
//     it is asked where cipher's is (finishSpellResolutionStageLocked),
//     but with no "don't" option, and with no question at all when the
//     controller controls exactly one creature. With none, nothing is
//     exiled and the card goes to the graveyard as usual;
//   - the creature's ability is an ACTIVATED one, "{T}: Copy the exiled
//     card …", so the layer-6 grant from the card in exile names the
//     catalog bundle TeachGrantKey (filed by the effects package with the
//     activation's body) instead of cipher's text-only bundle, and no
//     trigger is derived from it;
//   - the copy is cast for the card's teach cost, CardDef.TeachCost,
//     which takes the place of its mana cost (an alternative cost,
//     CR 118.9), not for free.
//
// "Taught to" is cipher's "encoded on": Card.EncodedOn names the
// creature OBJECT, so the link ends when the creature leaves the
// battlefield (CR 400.7) or the card leaves exile, and only then. A copy
// of the spell, or a cast copy of the card, is not exiled: it is not
// "this card", and a copy of a card off the stack ceases to exist
// (CR 707.10a). No new field on Card, no new snapshot field, no new
// stored closure.

// TeachGrantKey names the bundle a taught card grants the creature it is
// taught to. On-disk identity: never renamed.
const TeachGrantKey = "teach/taught"

// TeachCostOf is the card's printed teach cost, or "" when it has no
// teach.
func TeachCostOf(c Card) string {
	d := catalogDef(catalogKeyOf(&c))
	if d == nil {
		return ""
	}
	return d.TeachCost
}

// askTeachLocked exiles the resolving spell taught to a creature its
// controller controls, asking which one when there is more than one, and
// reports whether the card's route is now settled (taught, or parked
// behind the question). False leaves the resolution to route the card as
// usual: not a teach card, a copy, or no creature to teach.
//
// Caller must hold g.mu in write mode, inside a resolution function.
func (g *Game) askTeachLocked(top Card, item *StackItem) bool {
	if item == nil || item.IsCopy || top.CardCopy || top.IsPermanent() || TeachCostOf(top) == "" {
		return false
	}
	chooser := item.Controller
	if chooser == uuid.Nil {
		chooser = top.Owner
	}
	g.RecomputeLayersIfStaleLocked()
	var creatures []uuid.UUID
	var options []ChoiceOption
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.Controller != chooser || !c.IsCreature() {
				continue
			}
			creatures = append(creatures, c.InstanceID)
			options = append(options, ChoiceOption{Label: "Teach it to " + c.PublicName(), Cards: []uuid.UUID{c.InstanceID}})
		}
	}
	switch len(creatures) {
	case 0:
		return false
	case 1:
		g.encodeCipherCardLocked(top.InstanceID, creatures[0], chooser)
		return !g.Stack.Contains(top.InstanceID)
	}
	id := g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  chooser,
		Source:   top.InstanceID,
		Question: top.Name + " — teach: exile it taught to a creature you control",
		Options:  options,
		ThenKey:  cipherEncodeThen,
		Carry:    append([]uuid.UUID{top.InstanceID}, creatures...),
	})
	if id == uuid.Nil {
		return false
	}
	g.pausedResolutionTail = &resolutionTail{item: item, cipherAsked: true}
	return true
}
