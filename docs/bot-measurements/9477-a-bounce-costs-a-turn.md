# A bounce costs its controller a turn, not the permanent (#9464, #9477, S75)

2026-12-28 UTC, develop `0b5e98ee3` plus the branch. Switch:
`Config.PriceBounceTempo` (`heuristic/bounce_price.go`, in `config_answers.go`; off =
`heuristic-without:PriceBounceTempo`). On in `DefaultConfig`, off in `BaselineConfig`.

Returning an opponent's permanent to hand was priced as destroying it. It is now worth
the share its controller loses. The formula and what keeps the removal price are on
[the purposes page](../bot/purposes-what-a-spell-or-an-ability-does.md). The terms were
settled before any run below, and nothing was changed after one.

The branch also declares `RemovesByBounce` on every catalog card that bounces a target.
Both sides of every run here have those declarations, so **the runs measure the price
only, not the declarations**.

Card data: a partial dump (one printing of each arena deck's card, its tokens and the
basics), so these games may not replay move for move on a full one.

## Strength

| run | result |
|---|---|
| `strength --no-games`, on | 2777 / 2966 |
| `strength --no-games`, off | 2776 / 2966; the one more is #9464's own position, added here |
| on against off, `izzet-spellslinger`, `mono-blue-artifacts`, `esper-control`, `simic-ramp`, seeds 9477000-9477023, 48 games | 26 / 48, 54.2% (95% CI 40.3%-67.4%) |
| on against off, `blc-peace-offering`, `gruul-counters`, `orzhov-aristocrats`, `dimir-ninjas`, seeds 9477100-9477123, 48 games | 23 / 46, 50.0% (36.1%-63.9%), 2 draws |
| both | 49 / 94, 52.1% (42.1%-61.9%) |

**No strength difference shows.** On the first table 20 of 24 deals ended with the same
chair winning in both seatings; on the second, all 23 that finished. The suite's other
positions were recorded before most cards declared their bounce, so they say little
about this price.

`simic-ramp` holds no bounce. It is there because #9477 names it. The first table's
bounces are Cyclonic Rift (three decks), Mystic Confluence (two) and Otawara, Soaring
City (one).

The two draws are one deal, 9477102, in both seatings: the game never leaves turn 12,
where a seat goes on choosing hosts for +1/+1 counters until the clock runs out. It
does the same with the switch off for every seat, so it is not this change's. The run
was first started with a 30-minute clock a game and restarted, same decks and seeds,
with 8 minutes. The tally files name revision `97bf427d3`, a local commit since folded
into this one; the bot's code is the same.

## The issue's own game

Seed 13570700 replays on the partial dump with the switch off, up to #9464's window
(round 11): Jace, the Mind Sculptor's -1 at Ulvenwald Hydra, +40.66. With the switch on
the bot takes Steelbane Hydra there. The window is in the strength suite as
`bounce-price-b2fe74fa-1901-s0`, and `TestJacesBounceTakesTheCounters` checks it both
ways.

## How often it changes a move

`arena --lockstep --rotate --block-grace 0`, all four seats with the switch on, 24 games
on each line-up (seeds 9477200-9477223 and 9477300-9477323). A logging build, not
committed, asked a second bot with the switch off at every window.

| line-up | games | games offered a bounce | bounces chosen, on | bounces the other bot chose | windows where they differed on a bounce | games with one |
|---|---:|---:|---:|---:|---:|---:|
| first | 24 | 18 | 31 | 55 | 30 | 11 |
| second | 24 | 6 | 7 | 8 | 2 | 2 |

**The bot bounces less often**, mostly by doing something else with the mana: 25 of the
32 windows. In the other 7 it bounced something else. The second bot's column counts
windows, not spells: a Rift the first bot keeps is offered, and counted, again.

- Infernal Grasp at Guttersnipe, where the other bot spent Cyclonic Rift on it.
- Whiptongue Hydra, where the other bot had Jace return Wan Shi Tong, Librarian.
- Rifts that found a kill or an expensive creature went as before.

The two bots also differed in 91 windows where neither chose a bounce. The second bot
remembers its own plans and holds, which drift from the game being played, so these are
not evidence of anything.

## Not covered

- The target prompt of a modal trigger (Hullbreaker Horror) keeps the removal price.
- A commander whose share is above #2679's cap is priced at that cap, as a destroy is.
  At four mana beside eight lands that is still the cap.
- What the opponent does with the turn is not read: a hand too full to cast it all makes
  a bounce worth more than this.
