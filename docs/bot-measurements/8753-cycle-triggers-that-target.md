# A cycle trigger that targets, or pays its X, is priced on the cycling (#8753, S75)

2026-12-28 UTC, develop `275a7728f5` plus the branch. Switch:
`Config.PriceCycledPayoffs`, #8705's, extended (`heuristic/cycled_targets.go`;
off = `heuristic-without:PriceCycledPayoffs`). On in `DefaultConfig`, off in
`BaselineConfig`.

## What changed

#8705 let a cycling row declare what the card's own "when you cycle this card"
trigger does. A trigger that targets could not say it there, so Webstrike Elite,
Deem Worthy and the like were cycled as a plain draw, and so was Decree of
Justice, whose trigger pays {X} as it resolves.

- **Targets.** The server names the trigger on the cycling row
  (`cycle_trigger`: its label, its row's own purpose, its legal targets now). The
  bot prices each target as its answer to the prompt the trigger will ask, and
  the best is what the cycling adds. A "you may" and an "up to one" are never
  worth less than nothing; a trigger that must take a target takes the least bad
  one.
- **The X.** For a trigger that reads the cycling's X the bot also names the X
  values worth announcing. Only the largest payable X was offered before.
- **Paid X.** Decree of Justice's cycling row declares `tokens_counted: "paid_x"`,
  and its Soldiers are counted by the mana left after the cycling.
- **The "may".** A "you may" cycle trigger whose target would cost the bot more
  than it gives is declined.

The switch covers the pricing, the X values, the "may" and "destroy up to X
target" read as a destroy. What the cards declare is data, and both arms read it
when the trigger's prompt comes up.

## Unit positions

| position | off | on |
|---|---:|---:|
| Webstrike Elite cycled for X=3, an opposing three-mana artifact | −0.25 | +1.55, chosen over passing |
| the same with no artifact | −0.25 | −2.08, passes |
| Decree of Justice cycled on 3 / 5 / 7 lands | +0.50 each | +0.50 / +2.59 / +4.68 |

Through the engine and the production runner (`aiseat/cycle_trigger_game_test.go`):
Webstrike Elite on seven Forests is cycled for X=3 and destroys the three-mana
artifact; Rampaging War Mammoth for X=2 takes two opposing artifacts and leaves
the bot's own; Decree of Justice on five Plains makes two Soldiers; Deem Worthy
kills a 2/2, and with only the bot's own creature to hit its "may" is declined;
Decree of Savagery's counters go on the bot's own creature; Resounding Thunder
kills a 6/6.

## Suite

`strength --no-games`: 2776 / 2965 before and after, 0 new misses, the report
identical line for line. No suite position names the cards the switch is for
(Webstrike Elite, Decree of Justice, Deem Worthy, Solar Blast and five more were
searched).

## Games

No built-in deck holds any of the four cards below, so the games use a new
synthetic arena deck, `cycling-battle` (`botarena/cycling_deck.go`): four each of
Webstrike Elite, Decree of Justice, Deem Worthy and Solar Blast, with artifact
creatures of mana value 4 for Webstrike Elite. All four seats play it.

`boteval arena --seats heuristic,heuristic-without:PriceCycledPayoffs,heuristic,heuristic-without:PriceCycledPayoffs --decks cycling-battle,cycling-battle,cycling-battle,cycling-battle --rotate --lockstep --games 48 --seed 8753000`

**On 27 / 48, 56.3% (95% CI 42.3%–69.3%), no draws or stalls.** The interval
holds 50%, so the games show no gain and none is claimed.

How often each card was cycled, from the decision logs of all 48 games:

| card | on: cycled (games) | off: cycled (games) |
|---|---:|---:|
| Decree of Justice | 93 (38) | 93 (42) |
| Deem Worthy | 35 (28) | 13 (10) |
| Solar Blast | 40 (25) | 26 (22) |
| Webstrike Elite | 22 (15) | 3 (2) |
| all | 190 | 135 |

Every one of the 22 Webstrike Elites was cycled for X=4, the mana value of the
deck's artifact creatures; the three with the switch off went for X = 10, 11 and
14. Decree of Justice was cycled as often either way, but with the switch on it
paid for Soldiers 84 times out of 93 (4.2 a time) against 64 out of 93 (3.9).

What this can't show: the deck is built to hold the cards, so it says nothing of
how often they matter in a real deck. Which target each trigger took was not
counted in these games; the runner tests above check it.
