package game

import (
	"slices"

	"github.com/google/uuid"
)

// cast_random_choices.go — S82 GAP12 (#6479): a cast whose choices the
// engine makes at random (The Snapstone Wielder).
//
//	"Whenever The Snapstone Wielder enters or attacks, cast a random nonland
//	 Magic card without paying its mana cost. If it has targets, choose the
//	 targets at random."
//
// The card is drawn and minted as Twenty Lessons' is (cast_random_outside.go,
// S9-15): from the C2 catalog (the owner's answer to Q2), on the keyed pick
// stream, into its caster's outside container as a card they own, with a free
// permission from outside the game. What is new is that nobody is asked how
// to cast it. The engine announces the spell itself (CR 601.2b–d), during the
// resolution (CR 608.2g), making every announce-time choice at random on the
// same keyed pick stream, so an undo replays it:
//
//   - the face, for a card with more than one castable face (a split card, an
//     adventurer, a modal double-faced card's spell face; CR 709.3, 715.3,
//     712.11), drawn among them;
//   - the modes (CR 700.2): how many, drawn between the spell's bounds, and
//     which, drawn among the options (a repeatable spell may draw one twice,
//     CR 700.2d);
//   - X is 0: the spell is cast without paying its mana cost and nothing
//     defines X (CR 107.3b);
//   - the targets (CR 601.2c, the printed "choose the targets at random"):
//     for each target clause, how many (between its bounds and what is
//     legal) and which, each drawn uniformly from the legal set the earlier
//     draws leave, exactly as a trigger's "target … chosen at random" is
//     (drawStepTargetLocked, #1815);
//   - a division (CR 601.2d): at least one to each target and the rest
//     dealt out one at a time to a target drawn at random.
//
// No optional additional cost is paid (CR 601.2b: kicker and its like are
// the caster's to pay or not, and a free cast pays no mana by itself).
//
// The cast is the ordinary one (castSpellLocked), so every rule that judges
// a cast still judges this one. A draw the gate refuses (a relation between
// two targets, a pawprint budget, a cost the engine did not choose) is drawn
// again, up to randomCastAttempts times; a card that can't be cast at all
// (no legal target for a required clause) stays outside the game, as a
// Twenty Lessons card that can't be cast does.

// randomCastAttempts bounds the draws for one random cast.
const randomCastAttempts = 24

// CastRandomCatalogCardChoosingAtRandomForEffect draws one catalog card with
// the filter's quality for `player`, puts it in their outside container and
// casts it at once, during the open resolution, without paying its mana
// cost, with every choice of the announcement made at random. It answers the
// card's ID when the spell was cast, or uuid.Nil when no catalog card
// matches, the pool is not installed, the player's outside pool is closed,
// no resolution is open, or the card could not be cast (it then stays
// outside the game).
//
// Caller must hold g.mu (write).
func (g *Game) CastRandomCatalogCardChoosingAtRandomForEffect(player, source uuid.UUID, sourceName string, f CatalogCardFilter) uuid.UUID {
	if !g.resolutionOpen || !g.playerInGameLocked(player) || !g.outsidePoolOpenLocked(player) {
		return uuid.Nil
	}
	d := RandomDraw{Player: player, Source: source}
	template, ok := g.RandomCatalogCardForEffect(d, f)
	if !ok {
		return uuid.Nil
	}
	id := g.mintFromCollectionLocked(player, template)
	if id == uuid.Nil {
		return uuid.Nil
	}
	if !g.grantOutsideCastLocked(id, g.FreeCastFromOutsidePermission(player, source, sourceName)) {
		return uuid.Nil
	}
	if g.castChoosingAtRandomLocked(player, id, d) {
		return id
	}
	// Not cast: the permission goes with the instruction, and the card
	// stays outside the game.
	g.withdrawCardCopyOffersLocked(player, []uuid.UUID{id}, nil)
	return uuid.Nil
}

// castChoosingAtRandomLocked casts the outside card `cardID` for `player`,
// drawing the announcement on `d`. Reports whether the spell was cast.
//
// Caller must hold g.mu (write).
func (g *Game) castChoosingAtRandomLocked(player, cardID uuid.UUID, d RandomDraw) bool {
	for range randomCastAttempts {
		z := g.outsideCardZoneLocked(cardID)
		if z == nil {
			return false
		}
		i := slices.IndexFunc(z.Cards, func(c Card) bool { return c.InstanceID == cardID })
		if i < 0 {
			return false
		}
		params, drawn, ok := g.randomCastParamsLocked(player, z.Cards[i], d)
		if !ok {
			continue
		}
		if err := g.castSpellLocked(player, cardID, params); err != nil {
			continue
		}
		for _, r := range drawn {
			g.emitRandomTargetLocked(player, cardID, r.step, r.ref)
		}
		g.emitChoseAtRandomLocked(EventTargetsSelectedAtRandom, player, cardID, len(drawn))
		return true
	}
	return false
}

// randomDrawnTarget is one target the announcement drew, with its step, for
// the log.
type randomDrawnTarget struct {
	step AnnouncedClause
	ref  TargetRef
}

// randomCastParamsLocked draws one announcement of `card` for `player`: its
// face, modes, targets and division. ok is false when the draw found a
// required clause with too few legal targets, so this draw can't be cast.
//
// Caller must hold g.mu.
func (g *Game) randomCastParamsLocked(player uuid.UUID, card Card, d RandomDraw) (params CastSpellParams, drawn []randomDrawnTarget, ok bool) {
	params = CastSpellParams{FromZone: string(ZoneOutside), Strict: true, AutoTap: true, TargetsStamped: true}
	faces := card.CastableFaces()
	face := faces[0]
	if len(faces) > 1 {
		face = faces[g.ChooseIndexAtRandomForEffect(d, len(faces))]
	}
	if face != card.ActiveFace {
		card.SetFace(face)
	}
	if typeLineHas(card.TypeLine, "land") {
		// A land face is played, never cast (CR 305.9).
		return params, nil, false
	}
	params.Face = face
	key := CatalogKey(card)
	ms := ModeSpecFor(key)
	if ms != nil && !ms.ChosenByOpponent {
		// An opponent's "choose one" (CR 700.2e) is theirs to make.
		modes, mok := g.randomModesLocked(player, key, ms, d)
		if !mok {
			return params, nil, false
		}
		params.Modes = modes
	}
	spec, _ := castClauseSources(key)
	steps := AnnouncedClauses(spec, ms, params.Modes)
	exact := resolveStepCountsFromX(steps, 0)
	bindStepsX(steps, 0)
	g.bindDivideAmountsLocked(steps, DivideAmountArgs{Controller: player, Source: card.InstanceID})
	src := SourceCast(player, &card)
	var picked []TargetRef
	for i, s := range steps {
		if StepChosenByOpponent(s) || StepChosenAtRandom(s) || s.Clause.afterOpponentMode {
			// Asked of an opponent, or already drawn by the cast itself.
			continue
		}
		var own []TargetRef
		legal := func() LegalTargets {
			lt := withoutPicked(g.LegalTargetsForAnnouncedClauseForEffect(src, steps, i, slices.Clone(picked)), picked, s.Clause.Distinct)
			if !s.Clause.AllowSame {
				lt = withoutPicked(lt, own, true)
			}
			return lt
		}
		lt := legal()
		avail := len(lt.Players) + len(lt.Cards)
		lo := g.clauseMinLocked(player, &s.Clause)
		hi := s.Clause.Max
		if slices.Contains(exact, i) {
			lo, hi = 0, 0
		} else if hi <= 0 || hi > avail {
			hi = avail
		}
		if avail < lo {
			return params, nil, false
		}
		n := lo
		if hi > lo {
			n += g.ChooseIndexAtRandomForEffect(d, hi-lo+1)
		}
		for k := 0; k < n; k++ {
			if k > 0 {
				lt = legal()
			}
			if len(lt.Players)+len(lt.Cards) == 0 {
				break
			}
			ref := g.drawStepTargetLocked(d, s, lt)
			own = append(own, ref)
			picked = append(picked, ref)
			drawn = append(drawn, randomDrawnTarget{step: s, ref: ref})
		}
	}
	params.Targets = picked
	params.Distribution = g.randomDivisionLocked(steps, picked, d)
	return params, drawn, true
}

// randomModesLocked draws the modes of a modal spell: a count between its
// bounds, then that many options (CR 700.2), distinct unless the spell
// may repeat a mode (CR 700.2d), in printed order. ok is false when the
// bounds admit no choice.
//
// Caller must hold g.mu.
func (g *Game) randomModesLocked(player uuid.UUID, key string, ms *ModeSpec, d RandomDraw) ([]int, bool) {
	lo, hi := g.modeBoundsLocked(ms, ModeCountQuery{Chooser: player, OracleID: key})
	n := len(ms.Options)
	if n == 0 {
		return nil, false
	}
	if hi <= 0 && !ms.CountIsX && !ms.upToX() {
		hi = n
	}
	if !ms.Repeatable && hi > n {
		hi = n
	}
	if hi < lo {
		return nil, false
	}
	count := lo
	if hi > lo {
		count += g.ChooseIndexAtRandomForEffect(d, hi-lo+1)
	}
	var modes []int
	left := make([]int, n)
	for i := range left {
		left[i] = i
	}
	for range count {
		if ms.Repeatable {
			modes = append(modes, g.ChooseIndexAtRandomForEffect(d, n))
			continue
		}
		j := g.ChooseIndexAtRandomForEffect(d, len(left))
		modes = append(modes, left[j])
		left = slices.Delete(left, j, j+1)
	}
	slices.Sort(modes)
	return modes, true
}

// randomDivisionLocked divides each divided step's amount among its drawn
// targets (CR 601.2d): one to each, then the rest one at a time to a target
// drawn at random. Nil when nothing is divided.
//
// Caller must hold g.mu.
func (g *Game) randomDivisionLocked(steps []AnnouncedClause, targets []TargetRef, d RandomDraw) map[uuid.UUID]int {
	var out map[uuid.UUID]int
	for _, s := range steps {
		if s.Clause.Divide == nil {
			continue
		}
		ids := dividedStepIDs(s, targets)
		if len(ids) == 0 {
			continue
		}
		if out == nil {
			out = map[uuid.UUID]int{}
		}
		for _, id := range ids {
			out[id] = 1
		}
		for left := s.Clause.Divide.TotalFor(0) - len(ids); left > 0; left-- {
			out[ids[g.ChooseIndexAtRandomForEffect(d, len(ids))]]++
		}
	}
	return out
}
