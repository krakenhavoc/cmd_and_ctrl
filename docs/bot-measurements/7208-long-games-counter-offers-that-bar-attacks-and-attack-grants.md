# Long games: counter offers that bar attacks, and attack grants with no attack (#7208, #7209, S75)

**The audit (`endgame1`).** 111 all-heuristic four-seat lockstep games on
develop `26468e061` (roll-up 26), with a throwaway build-tagged driver over
`botarena.Play` that recorded each seat's life, power, hand and library at
each turn's first window, plus every move. Tables of a curated or wide
deck, a precon, a curated or wide deck and a precon, drawn with Go's
`math/rand` seeded 210000 + *t*; table *t* played seeds 210000 + 100·*t* +
*g*. Decks came from the `work/s82-cards` dump with `s82-cards.json`
merged in and the `reversible_card` printings flattened. Turn budget 40,
`BlockGrace` off. No stalls; median 12 rounds; 24 games ran past 15 rounds,
most of them at the tables with the group-hug deck. Three causes that keep
a winning board from closing were filed:

- **#7208**: Orzhov Advokist's "you may put two +1/+1 counters …; if a
  player does, creatures that player controls can't attack you … until
  your next turn" was priced by its counters alone (free_value.go) and
  taken 25 times in 25, heads-up included: 130 power against a seat on 12
  (211300, round 15), 40 power against the Advokist seat on 4 (211004,
  round 12).
- **#7209**: 38 of 88 precombat attack grants were followed by no attack
  from their target (below).
- **#7210** (tier 3, owner question): the bot spends its mana before
  combat and makes no attack behind an attack tax. In 211001 it went four
  turns heads-up with 24–60 power and no swing at group hug behind Sphere
  of Safety.

**`Config.CounterOfferBarsAttacks`** (`counter_offer_bar.go`, #7208;
`heuristic-counteroffersfree` turns it off). An opponent's counter offer
whose trigger row reads "can't attack you" (Orzhov Advokist) or "gain
protection from each opponent who does" (Noble Heritage, CR 702.16k) costs
the accept, for each of the bot's creatures that could attack that seat,
one hit at `DamageToOpponent`, divided among the live opponents. Agitator
Ant's goad is not charged. The 211300 deal, replayed, declines the offer
at round 15.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-counteroffersfree`, four group-hug tables | 220000–220015 | 128 | 63 / 65, 49.2% (40.7–57.8), Elo −5; mean win turn 13.4 against 13.7 | 1 / 2, 61 split |
| `boteval strength` against the pin, curated, with this branch and `-2` | 240000–240007 | 48 | 26 / 48, 54.2% (40.3–67.4), Elo +29 | 6 / 4, 14 split |
| the same deals on develop `26468e061` | 240000–240007 | 48 | the same, game for game | 6 / 4, 14 split |
| strength suite | | 1233 positions | 1089 (judged 724 / 868), the same as develop, no new miss | |

The head to head's tables were group-hug with simic-ramp,
mono-blue-artifacts and otc-most-wanted; with dsc-miracle-worker,
blc-animated-army and mono-blue-artifacts; with mono-red-aggro,
gruul-counters and lcc-blood-rites; and with golgari-reanimator,
mono-green-stompy and blc-peace-offering. The games cannot tell the
switch apart (only the group-hug deck makes the offer, and a decline
changes a game only when the seat could have won that turn); it is kept for the clearly wrong
answers it removes. `TestTheBotDeclinesAdvokistsCountersHeadsUpWithABoardToAttackWith`
and `TestTheBotDeclinesNobleHeritagesCountersHeadsUp` fail with it off.

**`Config.GrantsNeedAnAttack`** (`grant_reach.go`, #7209;
`heuristic-grantsanywhere` turns it off, on `feat/bot-r11-endgame1-2`).
`pumpAttackGain` prices a pump or evasion grant until end of turn by the
attack it adds, and now counts no attack in three cases:
- a creature the grant's own {T} taps (Merfolk Sovereign aimed at itself,
  seeds 210706 and 211000);
- a seat in the creature's `AttackTargetRestrictions` (Rogue's Passage on
  a creature Orzhov Advokist bars from the last opponent, 210606 round
  21);
- a seat whose attack tax (`seatAttackTax`) is more than the untapped mana
  left after the grant's cost (Sunhome's {2}{R}{W} double strike behind
  Sphere of Safety, 211001 rounds 15–20).

A creature already attacking keeps its price. The activation path sets
`state.grantPay` around its target pricing so the grant's own cost is
known.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-grantsanywhere` | 230000–230015 | 128 | 65 / 63, 50.8% (42.2–59.3), Elo +5; mean win turn 14.3 against 14.4 | 1 / 0, 63 split |
| against the pin, and the suite | | | as for #7208 above (both branches were measured together) | |

The head to head's tables were otc-most-wanted (Sunhome) and
lcc-explorers-of-the-deep (Merfolk Sovereign) with group-hug and
mono-blue-artifacts; with blc-peace-offering and dimir-ninjas; with
group-hug and dsc-miracle-worker; and mono-blue-artifacts (Rogue's
Passage), blc-family-matters, otc-most-wanted and group-hug. The games
cannot tell the switch apart; it is kept for the wasted grants it removes.
The three `grant_reach_test.go` positions fail with it off.
