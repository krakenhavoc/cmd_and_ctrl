package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// conditional_returns_test.go covers Config.PriceConditionalReturns
// (#8543): a declared reanimation with terms is priced with them by the
// cast and by each plan around it. aiseat/victimize_bot_test.go plays
// Victimize through the engine.

func returnsUnder(rt protocol.ReturnTermsView) *protocol.PurposeView {
	return &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Reanimates: true, ReturnTerms: &rt}}}
}

var (
	victimizeTerms = protocol.ReturnTermsView{Cards: 2, SacrificesCreature: true, Tapped: true}
	goryoTerms     = protocol.ReturnTermsView{SacrificedAtEndStep: true}
	rebirthTerms   = protocol.ReturnTermsView{MaxManaValue: 1}
)

func victimizeCard(id string, targets ...string) protocol.CardView {
	c := sorcery(id, 0, "Victimize", "{2}{B}", returnsUnder(victimizeTerms))
	c.LegalTargets = &protocol.LegalTargetsView{Min: 2, Max: 2, Cards: targets}
	return c
}

func noConditionalReturns() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PriceConditionalReturns = false })
}

func fatty(id, name string, power int) protocol.CardView {
	return creature(id, 0, name, power, power, withCost("{4}{B}{B}"))
}

// castFromHand is seat 0 with `card` in hand and yard in its graveyard, at
// 40 life with six lands and bf, offered the cast at the yard cards named.
func castFromHand(t *testing.T, card protocol.CardView, step string, active int, yard, bf []protocol.CardView, at ...string) aiseat.Input {
	t.Helper()
	targets := make([]map[string]string, len(at))
	for i, id := range at {
		targets[i] = cardTarget(id)
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(card), withGraveyard(yard...)), newSeat(1)},
		withBattlefield(append(swamps(6, 100), bf...)...), withTurn(8, active, step))
	return input(0, v, passMove(0), castMove(t, 0, card.InstanceID, "Cast it", targets...))
}

func TestVictimizeIsPricedWithItsSacrifice(t *testing.T) {
	titan, wurm := fatty(cardID(20), "Grave Titan", 6), fatty(cardID(21), "Massacre Wurm", 5)
	yard := []protocol.CardView{titan, wurm}
	cast := func(yard []protocol.CardView, bf ...protocol.CardView) aiseat.Input {
		return castFromHand(t, victimizeCard(cardID(1), yard[0].InstanceID, yard[1].InstanceID), "precombat_main", 0, yard, bf,
			yard[0].InstanceID, yard[1].InstanceID)
	}
	spare, best := token(cardID(30), 1, 1), fatty(cardID(31), "Avatar", 12)

	with := cast(yard, spare, best)
	checkPick(t, with, heuristic.New(), "Cast it")
	// It gives up the cheaper of the two, so the big one beside the token
	// costs nothing, and alone costs a lot.
	cheap, dear := rankValue(t, heuristic.New(), with, "Cast it"), rankValue(t, heuristic.New(), cast(yard, best), "Cast it")
	if cheap <= dear+5 {
		t.Errorf("the cast is %.2f with a token to give up and %.2f with only a 12/12, want the token's price charged", cheap, dear)
	}

	// Nothing to sacrifice: it returns nothing. The switch is what declines.
	none := cast(yard)
	checkPick(t, none, heuristic.New(), "Pass priority")
	checkPick(t, none, noConditionalReturns(), "Cast it")

	// Two 1/1s aren't worth the only creature, a 12/12.
	small := []protocol.CardView{creature(cardID(20), 0, "Elf", 1, 1, withCost("{G}")), creature(cardID(21), 0, "Squire", 1, 1, withCost("{W}"))}
	checkPick(t, cast(small, best), heuristic.New(), "Pass priority")
}

// Its creatures enter tapped, so they are not the block a lethal commander
// needs, as a plain return's would be.
func TestVictimizeIsNotCreditedABlocker(t *testing.T) {
	yard := []protocol.CardView{fatty(cardID(20), "Grave Titan", 6), fatty(cardID(21), "Massacre Wurm", 5)}
	price := func(tapped bool) float64 {
		terms := victimizeTerms
		terms.Tapped = tapped
		card := victimizeCard(cardID(1), cardID(20), cardID(21))
		card.Purpose = returnsUnder(terms)
		spare := token(cardID(30), 1, 1)
		spare.Restrictions = []string{"cant_block"}
		boss := creature(cardID(40), 1, "Their Commander", 7, 7)
		boss.IsCommander = true
		in := castFromHand(t, card, "precombat_main", 0, yard, []protocol.CardView{spare, boss}, cardID(20), cardID(21))
		in.View.Seats[0].Life = 5
		in.View.Seats[0].CommanderDamage = map[string]int{boss.InstanceID: 18}
		return rankValue(t, heuristic.New(), in, "Cast it")
	}
	if tapped, untapped := price(true), price(false); tapped >= untapped {
		t.Errorf("tapped %.2f, untapped %.2f: want the block credited only to the untapped return", tapped, untapped)
	}
}

func TestFootstepsOfTheGoryoIsWorthTheEntering(t *testing.T) {
	card := sorcery(cardID(1), 0, "Footsteps of the Goryo", "{2}{B}", returnsUnder(goryoTerms))
	vanilla := fatty(cardID(20), "Craw Wurm", 9)
	draws := creature(cardID(21), 0, "Mulldrifter", 2, 2, withCost("{4}{U}"))
	draws.Purpose = &protocol.PurposeView{Draws: 2}
	yard := []protocol.CardView{vanilla, draws}
	at := func(id string) aiseat.Input {
		return castFromHand(t, card, "precombat_main", 0, yard, nil, id)
	}
	// No haste and gone at the end step: a 9/9 does nothing for the turn.
	checkPick(t, at(vanilla.InstanceID), heuristic.New(), "Pass priority")
	big, drift := rankValue(t, heuristic.New(), at(vanilla.InstanceID), "Cast it"), rankValue(t, heuristic.New(), at(draws.InstanceID), "Cast it")
	if drift <= big {
		t.Errorf("Mulldrifter %.2f, Craw Wurm %.2f: want the two cards over the bigger body", drift, big)
	}
	// A plain return would keep the 9/9.
	plain := sorcery(cardID(1), 0, "Zombify", "{2}{B}", reanimateBack)
	if v := rankValue(t, heuristic.New(), castFromHand(t, plain, "precombat_main", 0, yard, nil, vanilla.InstanceID), "Cast it"); v <= big+3 {
		t.Errorf("the same return kept is %.2f, sacrificed %.2f: want the body's worth between them", v, big)
	}
}

func TestSheoldredsRestorationGainsLifeWhenKicked(t *testing.T) {
	pu := returnsUnder(protocol.ReturnTermsView{KickedGainsLife: true})
	pu.LosesLifeTargetManaValue = true
	card := sorcery(cardID(1), 0, "Sheoldred's Restoration", "{3}{B}", pu)
	yard := []protocol.CardView{fatty(cardID(20), "Grave Titan", 6)}
	at := func(life int, kicked bool) float64 {
		in := castFromHand(t, card, "precombat_main", 0, yard, nil, cardID(20))
		in.View.Seats[0].Life = life
		if kicked {
			in.Moves[1].Params = mustJSON(t, map[string]any{"instance_id": card.InstanceID, "from_zone": "hand",
				"optional_costs": []int{0}, "targets": []map[string]string{cardTarget(cardID(20))}})
		}
		return rankValue(t, heuristic.New(), in, "Cast it")
	}
	if plain, kicked := at(20, false), at(20, true); kicked <= plain {
		t.Errorf("at 20 life: kicked %.2f, unkicked %.2f, want the life gained worth more than the life lost", kicked, plain)
	}
	// Six life lost at 6 is the game; six gained is not.
	if v := at(6, false); v > -5 {
		t.Errorf("unkicked at 6 life is %.2f, want it refused", v)
	}
	if v := at(6, true); v <= 0 {
		t.Errorf("kicked at 6 life is %.2f, want it cast", v)
	}
}

func TestDoseOfDawnglowPaysTheBlightOutsideTheMainPhase(t *testing.T) {
	card := spell(cardID(1), 0, "Dose of Dawnglow", "{4}{B}")
	card.Purpose = returnsUnder(protocol.ReturnTermsView{OffMainBlight: 2})
	yard := []protocol.CardView{creature(cardID(20), 0, "Bear", 2, 2, withCost("{1}{G}"))}
	price := func(step string, active int, bf ...protocol.CardView) float64 {
		return rankValue(t, heuristic.New(), castFromHand(t, card, step, active, yard, bf, cardID(20)), "Cast it")
	}
	main, away := price("precombat_main", 0), price("end", 1)
	if away >= main-1 {
		t.Errorf("own main phase %.2f, an opponent's end step %.2f: want the blight that kills the Bear charged", main, away)
	}
	// A spare token takes the counters instead.
	if v := price("end", 1, token(cardID(30), 1, 1)); v <= away {
		t.Errorf("with a token to blight %.2f, without %.2f: want the token's price", v, away)
	}
}

// The prompt says neither that the blight is two nor that it may be
// declined, so the resolving spell's own statement keeps the counters off
// the creature two of them would kill.
func TestDoseOfDawnglowsBlightReadsItsTwoCounters(t *testing.T) {
	dose := spell(cardID(1), 0, "Dose of Dawnglow", "{4}{B}")
	dose.Purpose = returnsUnder(protocol.ReturnTermsView{OffMainBlight: 2})
	bear, titan := creature(cardID(2), 0, "Bear", 3, 2), creature(cardID(3), 0, "Titan", 6, 6)
	ch := protocol.PendingChoiceView{ID: "blight", Kind: "choose_cards", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
		Source: dose.InstanceID, ChooseDestination: "blight", ChooseMin: 1, ChooseMax: 1, Options: []protocol.CardView{bear, titan}}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(bear, titan), withStack(dose), withTurn(8, 1, "end"), withChoice(ch))
	in := input(0, v, choiceMove(t, 0, ch.ID, "Bear", ids(bear.InstanceID)), choiceMove(t, 0, ch.ID, "Titan", ids(titan.InstanceID)))
	checkPick(t, in, heuristic.New(), "Titan")
	checkPick(t, in, noConditionalReturns(), "Bear")
}

// Entomb beside Victimize: a second creature card makes the pair, so it is
// ready, once there is a creature to give up.
func TestEntombSeesVictimize(t *testing.T) {
	bomb := sorcery(cardID(1), 0, "Army of the Damned", "{5}{B}{B}{B}", &protocol.PurposeView{Tokens: 13, CreatureTokens: 13})
	bomb.CastsFromGraveyard = true
	wurm := fatty(cardID(2), "Massacre Wurm", 6)
	hand := []protocol.CardView{victimizeCard(cardID(21), cardID(20))}
	yard := []protocol.CardView{fatty(cardID(20), "Grave Titan", 6)}
	entomb := func(yard []protocol.CardView, bf ...protocol.CardView) aiseat.Input {
		return searchToYard(t, "Entomb — put a card into your graveyard", yard, hand, bf, bomb, wurm)
	}
	value := func(p *heuristic.Policy, in aiseat.Input) float64 { return rankValue(t, p, in, "take Massacre Wurm") }
	spare := token(cardID(30), 1, 1)
	on := value(heuristic.New(), entomb(yard, spare))
	if off := value(noConditionalReturns(), entomb(yard, spare)); on <= off+1 {
		t.Errorf("Massacre Wurm is %.2f, %.2f with the switch off: want Victimize's return counted", on, off)
	}
	for name, in := range map[string]aiseat.Input{
		"with nothing to sacrifice":    entomb(yard),
		"with no second creature card": entomb(nil, spare),
	} {
		if got, off := value(heuristic.New(), in), value(noConditionalReturns(), in); !nearly(got, off) {
			t.Errorf("%s Massacre Wurm is %.2f, %.2f with the switch off: want no change", name, got, off)
		}
	}
}

// Proclamation of Rebirth returns mana value 1 or less, so it is no plan
// for a six-drop.
func TestEntombReadsProclamationsLimit(t *testing.T) {
	elf, wurm := creature(cardID(1), 0, "Mother of Runes", 1, 1, withCost("{W}")), fatty(cardID(2), "Massacre Wurm", 6)
	hand := []protocol.CardView{sorcery(cardID(21), 0, "Proclamation of Rebirth", "{2}{W}", returnsUnder(rebirthTerms))}
	in := searchToYard(t, "Entomb — put a card into your graveyard", nil, hand, nil, elf, wurm)
	gain := func(name string) float64 {
		return rankValue(t, heuristic.New(), in, "take "+name) - rankValue(t, noConditionalReturns(), in, "take "+name)
	}
	if g := gain("Mother of Runes"); g <= 0 {
		t.Errorf("Mother of Runes gains %.2f from the Proclamation in hand, want more than nothing", g)
	}
	if g := gain("Massacre Wurm"); !nearly(g, 0) {
		t.Errorf("Massacre Wurm gains %.2f from a return it is too dear for, want nothing", g)
	}
}

func TestDiscardSeesVictimize(t *testing.T) {
	table := func(bf ...protocol.CardView) aiseat.Input {
		in := fattyDiscard(t, 4, "{2}{B}", bf...)
		withGraveyardCards(fatty(cardID(20), "Grave Titan", 6))(&in.View.Seats[0])
		in.View.Seats[0].Hand.Cards[2].Purpose = returnsUnder(victimizeTerms)
		in.View.Seats[0].Hand.Cards[2].LegalTargets = &protocol.LegalTargetsView{Min: 2, Max: 2, Cards: []string{cardID(20)}}
		return in
	}
	spare := token(cardID(30), 1, 1)
	if got := pickWith(t, heuristic.New(), table(spare)); got != "discard Fatty" {
		t.Errorf("chose %q, want the 8/8 that Victimize returns with Grave Titan", got)
	}
	if got := pickWith(t, noConditionalReturns(), table(spare)); got == "discard Fatty" {
		t.Error("with the switch off it discarded the 8/8 too: the test shows nothing")
	}
	if got := pickWith(t, heuristic.New(), table()); got == "discard Fatty" {
		t.Error("discarded the 8/8 for a Victimize with nothing to sacrifice")
	}
}

func TestMayExileTheDiscardKeepsVictimizesTarget(t *testing.T) {
	ask := func(p *heuristic.Policy, bf ...protocol.CardView) string {
		big, other := fatty(cardID(1), "Fatty", 8), fatty(cardID(2), "Grave Titan", 6)
		v := newView([]protocol.PlayerView{newSeat(0, withHand(victimizeCard(cardID(3), cardID(1), cardID(2))), withGraveyardCards(big, other)), newSeat(1)},
			withBattlefield(append(append(manaLandsAnyColour(4), discardExiler(cardID(60), "may")), bf...)...),
			withTurn(6, 0, "precombat_main"),
			withChoice(protocol.PendingChoiceView{ID: mayChoiceID, Kind: "trigger_prompt", Chooser: seatID(0).String(),
				Source: cardID(60), Reason: "exile that card from your graveyard?", Subject: &big}))
		return pickWith(t, p, input(0, v,
			choiceMove(t, 0, mayChoiceID, "no", map[string]any{"apply": false}),
			choiceMove(t, 0, mayChoiceID, "yes", map[string]any{"apply": true})))
	}
	spare := token(cardID(30), 1, 1)
	if got := ask(heuristic.New(), spare); got != "no" {
		t.Errorf("one of Victimize's two targets: %q, want no", got)
	}
	if got := ask(noConditionalReturns(), spare); got != "yes" {
		t.Errorf("switch off: %q, want the old yes", got)
	}
	if got := ask(heuristic.New()); got != "yes" {
		t.Errorf("with nothing to sacrifice: %q, want yes", got)
	}
}

func TestFuelKeepsVictimizesTargets(t *testing.T) {
	titan, wurm := fatty(cardID(20), "Grave Titan", 6), fatty(cardID(21), "Massacre Wurm", 6)
	price := func(p *heuristic.Policy, bf ...protocol.CardView) float64 {
		v := newView([]protocol.PlayerView{newSeat(0, withHand(victimizeCard(cardID(1), cardID(20), cardID(21))), withGraveyard(titan, wurm)), newSeat(1)}, withBattlefield(bf...))
		return policyFuelPrices(t, p, v, titan.InstanceID)[titan.InstanceID]
	}
	spare := token(cardID(30), 1, 1)
	on, off, none := price(heuristic.New(), spare), price(noConditionalReturns(), spare), price(heuristic.New())
	if on <= off {
		t.Errorf("Grave Titan as fuel is %.2f, %.2f with the switch off: want it dearer with Victimize in hand", on, off)
	}
	if !nearly(none, off) {
		t.Errorf("with nothing to sacrifice it is %.2f, want the %.2f of a hand with no return", none, off)
	}
}

func TestTutorTakesVictimizeForThePair(t *testing.T) {
	titan := creature(cardID(1), 0, "Grave Titan", 6, 6, withCost("{4}{B}{B}"), withAbilities("deathtouch"))
	search := func(yard, bf []protocol.CardView) aiseat.Input {
		ch := libraryChoice("razaketh", "Razaketh, the Foulblooded — a card, to hand", 1, 1, titan, sorcery(cardID(2), 0, "Victimize", "{2}{B}", returnsUnder(victimizeTerms)))
		ch.Kind, ch.SearchDest = "search_library", "hand"
		return pickOne(t, newSeat(0, withGraveyard(yard...)), append(swamps(5, 40), bf...), "precombat_main", ch)
	}
	norn := eleshNorn()
	second := eleshNorn()
	second.InstanceID, second.Name = cardID(21), "Sheoldred, Whispering One"
	spare := []protocol.CardView{token(cardID(30), 1, 1)}
	in := search([]protocol.CardView{norn, second}, spare)
	checkPick(t, in, heuristic.New(), "take Victimize")
	checkPick(t, in, noConditionalReturns(), "take Grave Titan")
	checkPick(t, search([]protocol.CardView{norn, second}, nil), heuristic.New(), "take Grave Titan")
	checkPick(t, search([]protocol.CardView{norn}, spare), heuristic.New(), "take Grave Titan")
}

func TestReturnToHandLeavesVictimizeItsPair(t *testing.T) {
	big, other, bear := fatty(cardID(3), "Big", 9), fatty(cardID(4), "Titan", 8), creature(cardID(5), 0, "Bear", 3, 3, withCost("{1}{G}"))
	price := func(p *heuristic.Policy, bf ...protocol.CardView) float64 {
		in := returnInput(t, protocol.TargetPurposeView{ToHand: true}, 0, 7, 0, big, other, bear)
		in.View.Seats[0].Hand.Cards = append(in.View.Seats[0].Hand.Cards, victimizeCard(cardID(20), cardID(3), cardID(4), cardID(5)))
		return rankValue(t, p, in, "Big")
	}
	if on, off := price(heuristic.New()), price(noConditionalReturns()); on >= off {
		t.Errorf("taking the 9/9 to hand is %.2f, %.2f with the switch off: want Victimize's loss charged", on, off)
	}
}

func TestExileLendsChargesVictimizesTarget(t *testing.T) {
	titan := lendBallista(cardID(21), 0)
	titan.Name, titan.Power, titan.Toughness = "Own Titan", 7, 7
	b := lendBoard{
		battlefield: []protocol.CardView{brewmaster(cardID(1)), lendFood(cardID(2))},
		mine:        []protocol.CardView{titan, fatty(cardID(22), "Grave Titan", 6)},
		hand:        []protocol.CardView{victimizeCard(cardID(40), cardID(21), cardID(22))},
	}
	in := exilePick(t, b)
	if got := pickWith(t, heuristic.New(), in); got != "none" {
		t.Errorf("exiled %q, want Victimize's pair kept", got)
	}
	if got := pickWith(t, noConditionalReturns(), in); got == "none" {
		t.Error("with the switch off it kept the pair too: the test shows nothing")
	}
}

// An opponent's Victimize is the two bodies less the creature it eats, and
// nothing with none to eat.
func TestCounterReadsAnOpponentsVictimize(t *testing.T) {
	threat := func(p *heuristic.Policy, rt *protocol.ReturnTermsView, casterHasCreature bool) float64 {
		in := dreadReturnTable(t, true)
		(*in.View.Stack.Cards[0].Purpose.Targets)[0].ReturnTerms = rt
		if !casterHasCreature {
			in.View.Battlefield.Cards = in.View.Battlefield.Cards[:2]
		}
		return rankValue(t, p, in, "Drain it")
	}
	on := heuristic.New()
	plain := threat(on, nil, true)
	paid := threat(on, &victimizeTerms, true)
	blank := threat(on, &victimizeTerms, false)
	turn := threat(on, &goryoTerms, true)
	if !(paid < plain && blank < paid && nearly(turn, threat(noConditionalReturns(), &goryoTerms, true))) {
		t.Errorf("counter at a plain return %.2f, one that ate a creature %.2f, one with none to eat %.2f, one sacrificed at the end step %.2f", plain, paid, blank, turn)
	}
}

// A return with terms nobody taught a reader is no plain reanimation: a
// forecast-like row on a permanent adds nothing to its cast.
func TestARowWithTermsIsNoReanimatingEngine(t *testing.T) {
	price := func(pu *protocol.PurposeView) float64 {
		v, moves := whipCastTable(t, true)
		v.Seats[0].Hand.Cards[0].AbilityRows[1].Purpose = pu
		return castValue(t, heuristic.New(), v, moves, 1)
	}
	if terms, none := price(returnsUnder(rebirthTerms)), price(nil); !nearly(terms, none) {
		t.Errorf("a row with terms makes the cast %.2f, an undeclared one %.2f: want the same", terms, none)
	}
}

func TestPriceConditionalReturnsIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().PriceConditionalReturns {
		t.Error("DefaultConfig: PriceConditionalReturns is off")
	}
	if heuristic.BaselineConfig().PriceConditionalReturns {
		t.Error("BaselineConfig: PriceConditionalReturns is on")
	}
}
