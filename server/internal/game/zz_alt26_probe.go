package game

// zz_alt26_probe.go — tap26's focus log: every auto-tapped cast of a
// convoke / delve / improvise / affinity spell, or one whose cost a
// reducer changed, or one made with a Treasure on the payer's board.
// NEVER MERGE.

import (
	"encoding/json"
	"os"
	"sync"

	"github.com/google/uuid"
)

var (
	alt26Mu   sync.Mutex
	alt26Out  *os.File
	alt26Busy bool
	alt26Game uuid.UUID
	alt26Seq  = -1
)

func init() {
	if p := os.Getenv("ALT26_OUT"); p != "" {
		if f, err := os.Create(p); err == nil {
			alt26Out = f
		}
	}
}

func alt26CastHook(g *Game, playerID, cardID uuid.UUID, params CastSpellParams) {
	if alt26Out == nil || !params.AutoTap {
		return
	}
	alt26Mu.Lock()
	if alt26Busy {
		alt26Mu.Unlock()
		return
	}
	alt26Busy = true
	alt26Mu.Unlock()
	defer func() { alt26Mu.Lock(); alt26Busy = false; alt26Mu.Unlock() }()
	pre := g.Clone()
	if pre.ID != alt26Game {
		alt26Game = pre.ID
		alt26Seq++
	}
	p := pre.playerByIDLocked(playerID)
	if p == nil {
		return
	}
	var card *Card
	for _, z := range []*Zone{p.Hand, p.Command, p.Graveyard} {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			if z.Cards[i].InstanceID == cardID {
				card = &z.Cards[i]
			}
		}
	}
	if card == nil {
		return
	}
	var kws []string
	for _, k := range card.Keywords {
		switch k {
		case "Convoke", "Delve", "Improvise", "Affinity":
			kws = append(kws, k)
		}
	}
	printed, _ := ParseCost(card.ManaCost)
	eff, err := pre.effectiveCostLocked(p, *card, params)
	bare := params
	bare.TapIDs, bare.DelveIDs = nil, nil
	effBare, _ := pre.effectiveCostLocked(p, *card, bare)
	treasures := 0
	for i := range pre.Battlefield.Cards {
		c := &pre.Battlefield.Cards[i]
		if c.Controller == playerID && !c.Tapped && c.Name == "Treasure" {
			treasures++
		}
	}
	reduced := err == nil && effBare.ManaValueWithX(params.XValue) != printed.ManaValueWithX(params.XValue)
	if len(kws) == 0 && !reduced && treasures == 0 && len(params.TapIDs) == 0 && len(params.DelveIDs) == 0 {
		return
	}
	c := pre.Clone()
	cerr := c.CastSpell(playerID, cardID, params)
	var tapped, gone, untappedLands, untappedOther []string
	after := map[uuid.UUID]*Card{}
	for i := range c.Battlefield.Cards {
		after[c.Battlefield.Cards[i].InstanceID] = &c.Battlefield.Cards[i]
	}
	tapIDs := map[uuid.UUID]bool{}
	for _, id := range params.TapIDs {
		tapIDs[id] = true
	}
	for i := range pre.Battlefield.Cards {
		b := &pre.Battlefield.Cards[i]
		if b.Controller != playerID {
			continue
		}
		a := after[b.InstanceID]
		switch {
		case a == nil:
			gone = append(gone, b.Name)
		case !b.Tapped && a.Tapped:
			n := b.Name
			if tapIDs[b.InstanceID] {
				n += "[tapcost]"
			}
			tapped = append(tapped, n)
		case !a.Tapped:
			if a.IsLand() {
				untappedLands = append(untappedLands, a.Name)
			} else if a.HasCardType("artifact") || a.HasCardType("creature") {
				untappedOther = append(untappedOther, a.Name)
			}
		}
	}
	pool := -1
	if cp := c.playerByIDLocked(playerID); cp != nil && cp.ManaPool != nil {
		pool = cp.ManaPool.Total()
	}
	var hand []string
	for _, h := range p.Hand.Cards {
		if h.InstanceID != cardID {
			hand = append(hand, h.Name+" "+h.ManaCost)
		}
	}
	rec := map[string]any{
		"seq": alt26Seq, "turn": pre.Turn.Round, "step": string(pre.Turn.Step), "card": card.Name, "printed": card.ManaCost,
		"eff": eff.String(), "effbare": effBare.String(), "x": params.XValue, "kw": kws, "taps": len(params.TapIDs), "delve": len(params.DelveIDs),
		"reduced": reduced, "treas": treasures, "tapped": tapped, "gone": gone, "ul": untappedLands, "uo": untappedOther,
		"pool": pool, "err": errString(cerr), "hand": hand,
	}
	b, _ := json.Marshal(rec)
	alt26Out.Write(append(b, '\n'))
}
