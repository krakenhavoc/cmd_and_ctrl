# A Background no longer outbids a commander the bot can cast now (#8644)

2026-12-27 UTC, develop `7a5b0cf71` plus the branch. Switch:
`Config.GrantYieldsToCastableCommander` (`commander_grant.go`, building on
#8402's `PriceCommanderGrants`). Card data: the `work/s82-cards` dump
(`all-cards.json.gz`).

## What changed

With no commander creature on the battlefield, #8402 credits a Background with
its grant at the share a commander "a turn away" earns. When the bot could cast
that commander now, but not beside the Background, the credit outbid the
commander. If the commander had gone down first, the Background would have
followed it a turn later and the grant would have started on the same turn
either way. With the switch on, such a Background keeps only the share of a
firing the grant makes as the commander enters (Noble Heritage's counters,
Candlekeep Sage's draw). Those firings do need the Background out first.

## Decks

No curated deck plays a Background, so the decks are built locally as in
[8402-backgrounds.md](8402-backgrounds.md): Karlach, Fury of Avernus with Tavern
Brawler on mono-red-aggro, Abdel Adrian, Gorion's Ward with Inspiring Leader on
mono-white-weenie, and Sarevok, Deathbringer with Noble Heritage on
orzhov-aristocrats, each with one basic land fewer. The fourth seat is Will and
Rowan Kenrith, partners, on izzet-spellslinger with one Island fewer.

## The windows

The audit's 8 games (seeds 213300–213307, every seat today's heuristic,
`--lockstep --rotate --oracle-text`) had four windows where the commander was
castable and the Background went down instead. Replayed with the switch on:

| seed | seat | before: commander cast | after: commander cast |
|---|---|---:|---:|
| 213301 | Abdel behind Inspiring Leader (+4.75) | turn 7 | turn 6, first castable |
| 213303 | Sarevok behind Noble Heritage (+7.35) | turn 4 | turn 3, first castable |
| 213304 | Sarevok behind Noble Heritage (+7.35) | turn 4 | turn 3, first castable |
| 213306 | Abdel behind Inspiring Leader (+9.10) | turn 7 | turn 7 |

In 213306 the game had already diverged by turn 5. Abdel now waits behind
Righteous Valkyrie and an Inspiring Leader priced flat at +3.30, not behind the
credit. With the commander castable, Noble Heritage falls from +7.35 to +4.45
(its entry counters) and Inspiring Leader from +4.75 to its flat +3.30.

## Head to head

`boteval arena --rotate --lockstep --oracle-text`, today's heuristic in two
chairs against `heuristic-without:GrantYieldsToCastableCommander` in the other
two. Each seed is played twice with the sides swapped, so each side plays every
deck on every deal.

| seeds | games | switch on | switch off | share (Wilson 95%) | seeds won by one side in both seatings |
|---|---:|---:|---:|---|---|
| 2134000–2134031 | 64 | 33 | 31 | 51.6% (39.6–63.4) | on 3, off 2 |
| 2135000–2135031 | 64 | 32 | 32 | 50.0% (38.1–61.9) | none |
| both | 128 | 65 | 63 | 50.8% (42.2–59.3) | on 3, off 2 |

No game stalled. In the second set, the decision logs show the switch-off side
casting a Background ahead of a castable commander creature on the grant credit
in 6 windows. The switch-on side did it in 4: three with Noble Heritage's
entry-counter share (+4.45) plus another cast outbidding Sarevok, and one with
two lands and a mana rock, where `st.myMana` read less than Sarevok's four and
the check missed it.

## Strength

`boteval strength --seeds 4` against the pin (`7f9090ce8b6f`): 14 of 24, 58.3%
(38.8–75.5), Elo +58. The suite is 2756 of 2952 with 0 new misses, and the same
with the switch off: no curated deck or suite position has a Background, so the
switch can't change either.

**Kept** because it removes a clearly wrong decision, the commander waiting a
turn behind a Background that does nothing until it lands. The games show no
gain and no loss; one turn of a commander in three or four games out of 128 is
too small an effect for them to show. They also don't cover the six other
declared Backgrounds; the unit tests cover their shapes.
