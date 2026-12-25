# A phase-out pick phases out what is threatened (#8313, S75)

`Config.PricePhaseOutPicks` (`phase_out_pick.go`, read in `choices.go`'s
choose_cards branch). The engine side is `game.ChoosePhaseOut` on Ripples of
Potential's and Change of Plans' picks, and `legal/phase_out_order.go`. Off is
`heuristic-without:PricePhaseOutPicks`. Found by bot136 (#3615): 6
all-heuristic four-seat games on develop `f7b774095`. The settings were
`--rotate --lockstep --block-grace 0`, turn budget 40, `--oracle-text`,
`GOMAXPROCS=1` and decision log `all`, with the flattened `work/s82-cards` dump.
Table `gruul-counters, mono-white-weenie, atraxa-superfriends, mono-black-aristocrats`,
seeds 1362000–1362005.

## The miss

Seed 1362005 (game `04b35977`), turn 11. Ripples of Potential was cast in an
opponent's declare-blockers step at +4.16, as "shield: saves my creatures from
combat damage". It phased out none of the five planeswalkers: all 13 offered
answers scored 0.5, and "choose nothing" came first. Bloodghast, attacking
Tezzeret the Seeker, took 2 loyalty off it.

## Measurement

| run | games | result |
|---|---:|---|
| head to head, two `heuristic` vs two `heuristic-without:PricePhaseOutPicks`, both seatings, `gruul-counters, mono-white-weenie, atraxa-superfriends, mono-black-aristocrats` (seeds 8313100–107) and `jund-landfall, atraxa-superfriends, group-hug, dimir-ninjas` (8313200–207), branch on develop `f7b774095` | 32 | switch on 16 / 32, 50.0% (Wilson 33.6–66.4). Deals won by the same policy in both seatings: on 0, off 0, split 16. In 15 of 16 deals the same deck won on the same turn in both seatings. 0 stalls |
| `boteval strength --seeds 4 --parallel 1` (curated) against the pin `7f9090ce8b6f`, develop `f7b774095` and the branch | 24 each | identical game for game: 15 / 24, 62.5% (42.7–78.8), Elo +89, pairs 5 (4 / 1) / 7 split, 0 stalls |
| strength suite | — | 2665 / 2870 on both |

**Verdict:** kept. The pick is rare: only atraxa-superfriends carries Ripples, and
no curated deck carries either card. So the games can't measure it, and they show
no regression. It removes a clearly wrong decision: a spell cast as a shield
shields nothing. `TestRipplesPhasesOutTheAttackedPlaneswalker` pins the position.
