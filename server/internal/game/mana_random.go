package game

import (
	"fmt"

	"github.com/google/uuid"
)

// mana_random.go — S8-06 (#6479): mana abilities that roll a die or flip a
// coin.
//
//	Jack-in-the-Mox  "{T}: Roll a six-sided die. This ability has the
//	                  indicated effect. 1 — Sacrifice this artifact and you
//	                  lose 5 life. 2 — Add {W}. ... 6 — Add {G}."
//	Mana Screw       "{1}: Flip a coin. If you win the flip, add {C}{C}.
//	                  Activate only as an instant."
//
// CR 605.1a: each is a mana ability (no target, could add mana). CR 605.3b:
// it resolves immediately, off the stack.
//
// A DIE is rolled through the one dice door (RollDiceThenForEffect), so a
// replacement of the roll applies and "whenever you roll" sees the kept die,
// but settled (DiceRoll.Settle): a mana ability may be activated while a
// spell is being cast or a cost paid (CR 605.3a), where nothing can wait on
// a question, so a "choose one of those rolls to ignore" ignores the die it
// added. The roll's tail applies the face at once.
//
// A CALLED COIN asks its flipper to call it (CR 705.1), through the one
// coin-call prompt (FlipCoinForEffect) and a keyed continuation. Every
// printed called-coin mana ability says "Activate only as an instant", so it
// is activated only while its controller holds priority (the row's
// OnlyAsAnInstant condition, as Rhystic Cave's), never mid-payment, and the
// auto-tapper never plans it. The mana is added when the call is answered;
// the prompt is data, so a table waiting on it is a restore point.
//
// A face that adds nothing adds nothing: the ability still resolved.

// ManaRandom is a mana ability's die or coin and what each face does.
type ManaRandom struct {
	// DieSides is the die rolled; 0 is a coin.
	DieSides int
	// CallCoin is a called flip ("if you win the flip"): Faces[0] is a
	// lost flip and Faces[1] a won one.
	CallCoin bool
	// Faces are what each result does: for a die, Faces[r-1] for a
	// result r; a result with no face does nothing.
	Faces []ManaRandomFace
}

// ManaRandomFace is one result's effect.
type ManaRandomFace struct {
	// Produced is the mana added, in the produced-mana grammar
	// ("{W}", "{C}{C}"); only fixed outputs. Empty adds nothing.
	Produced string
	// SacrificeSelf sacrifices the source; LoseLife is life its
	// controller loses ("Sacrifice this artifact and you lose 5 life").
	SacrificeSelf bool
	LoseLife      int
}

var (
	// On-disk identities: never renamed, never reused.
	manaRandomDieTail  TailRef
	manaRandomCoinThen CoinFlipThen
)

func init() {
	manaRandomDieTail = RegisterTail("mana-random/die", manaRandomDieRolled)
	manaRandomCoinThen = RegisterCoinFlipThen("mana-random/coin", manaRandomCoinCalled)
}

// startManaRandomLocked makes the roll or asks for the call.
//
// Caller must hold g.mu (write).
func (g *Game) startManaRandomLocked(playerID, cardID uuid.UUID, ab ManaAbilityShape) {
	r := ab.Random
	// Nums[0] is 1 for a source tapped for this mana (CR 605.1b's
	// triggered mana abilities watch that).
	tapped := []int{0}
	if ab.TapCost {
		tapped[0] = 1
	}
	switch {
	case r.DieSides > 0:
		if err := g.RollDiceThenForEffect(DiceRoll{
			Player: playerID, Source: cardID, Sides: r.DieSides, N: 1, Settle: true,
			Then: KeyedTail{Ref: manaRandomDieTail, Player: playerID, Source: cardID, Words: []string{ab.Label}, Nums: tapped},
		}); err != nil {
			g.EmitEvent(Event{Kind: EventEffectError, Actor: playerID, Source: cardID, ErrorMsg: err.Error()})
		}
	case r.CallCoin:
		name := "This ability"
		if c, ok := g.LookupCardForEffect(cardID); ok && c.Name != "" {
			name = c.Name
		}
		g.FlipCoinForEffect(CoinFlipSpec{
			Flipper: playerID, Source: cardID, Coins: 1,
			Question: fmt.Sprintf("%s — call the coin", name),
			ThenKey:  manaRandomCoinThen, Words: []string{ab.Label}, Nums: tapped,
		})
	}
}

// manaRandomDieRolled applies the face of the kept die.
func manaRandomDieRolled(g *Game, o TailOutcome) error {
	label := ""
	if len(o.Tail.Words) > 0 {
		label = o.Tail.Words[0]
	}
	face, ok := g.manaRandomFaceLocked(o.Tail.Source, label, false)
	if !ok || len(o.Rolls) == 0 {
		g.emitManaAbilityResolvedLocked(o.Tail.Player, o.Tail.Source, label, 0, false)
		return nil
	}
	result := o.Rolls[0] + o.RollModifier
	if result < 1 || result > len(face) {
		g.emitManaAbilityResolvedLocked(o.Tail.Player, o.Tail.Source, label, 0, false)
		return nil
	}
	g.applyManaRandomFaceLocked(o.Tail.Player, o.Tail.Source, label, face[result-1], len(o.Tail.Nums) > 0 && o.Tail.Nums[0] == 1)
	return nil
}

// manaRandomCoinCalled applies the won or the lost face.
func manaRandomCoinCalled(g *Game, r CoinFlipped) error {
	label := ""
	if len(r.Words) > 0 {
		label = r.Words[0]
	}
	faces, ok := g.manaRandomFaceLocked(r.Source, label, true)
	if !ok || len(r.Result.Won) == 0 || len(faces) < 2 {
		g.emitManaAbilityResolvedLocked(r.Flipper, r.Source, label, 0, false)
		return nil
	}
	i := 0
	if r.Result.Won[0] {
		i = 1
	}
	g.applyManaRandomFaceLocked(r.Flipper, r.Source, label, faces[i], len(r.Nums) > 0 && r.Nums[0] == 1)
	return nil
}

// manaRandomFaceLocked finds the faces of the source's row with `label`,
// read off the catalog (the source may since have left: its row is a
// fact about the card). `coin` picks the coin row.
//
// Caller must hold g.mu.
func (g *Game) manaRandomFaceLocked(source uuid.UUID, label string, coin bool) ([]ManaRandomFace, bool) {
	c := g.findCardByIDLocked(source)
	if c == nil {
		return nil, false
	}
	if CatalogManaAbilities == nil {
		return nil, false
	}
	for _, ab := range CatalogManaAbilities(CatalogKey(*c)) {
		if ab.Random != nil && ab.Label == label && (ab.Random.CallCoin == coin) {
			return ab.Random.Faces, true
		}
	}
	return nil, false
}

// applyManaRandomFaceLocked does what a face says: the sacrifice and the
// life loss settle now (CR 605.3b: no window inside a mana ability's
// resolution), then the mana is produced through the one production body,
// with the triggered mana abilities of a source tapped for mana.
//
// Caller must hold g.mu (write).
func (g *Game) applyManaRandomFaceLocked(playerID, cardID uuid.UUID, label string, f ManaRandomFace, tapped bool) {
	p := g.playerByIDLocked(playerID)
	if p == nil || p.Eliminated {
		return
	}
	if f.SacrificeSelf && g.Battlefield.Contains(cardID) {
		if err := g.payAbilityCostSacrificesLocked(cardID, []uuid.UUID{cardID}, nil); err != nil {
			g.EmitEvent(Event{Kind: EventEffectError, Actor: playerID, Source: cardID, ErrorMsg: err.Error()})
		}
	}
	if f.LoseLife > 0 {
		ev := &ReplacementEvent{
			Kind: RepEventLife, Source: cardID, LifePlayer: playerID, LifeDelta: -f.LoseLife,
			mustSettleNow: true,
		}
		if _, err := g.changeLifeThroughReplacementsLocked(ev); err != nil {
			g.EmitEvent(Event{Kind: EventEffectError, Actor: playerID, Source: cardID, ErrorMsg: err.Error()})
		}
	}
	var colors []string
	if f.Produced != "" {
		slots, _, err := parseProducedMana(f.Produced)
		fixed, ok := fixedManaSlots(slots)
		if err == nil && ok {
			colors = g.produceManaLocked(p, cardID, fixed, nil, nil, g.manaSourceKindsLocked(cardID), true, nil)
		}
	}
	g.emitManaAbilityResolvedLocked(playerID, cardID, label, len(colors), tapped)
	if len(colors) > 0 {
		if card, ok := g.permanentTappedForManaLocked(cardID); ok && tapped {
			g.fireManaTriggersLocked(ManaProduced{Source: card, Controller: playerID, Colors: colors}, nil, nil)
		}
	}
	g.runStateChecksLocked()
}
