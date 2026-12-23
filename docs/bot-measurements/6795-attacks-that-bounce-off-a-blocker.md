# Attacks that bounce off a blocker (#6795, S75)

`Config.AttackBounceOff` (docs/bot.md, "An attack that bounces off a
blocker") builds the owner's decision of 2026-12-21: a vigilant attack
that bounces off a blocker with no downside is worth 0.10 and is sent
when nothing clears the bar; the bot's attack triggers are counted on
every attack it prices one at a time; a bounce-off with neither stays
worth nothing. `heuristic-nobounceoff` is the switch off.

**Positions.** Three hand-built `combat` / `bounce-off` positions, a 2/4
into three seats that each hold one untapped 2/3:
`bounce-off-vigilant-s0` (vigilance: attack), `bounce-off-trigger-s0`
(an attack trigger that draws a card: attack) and `bounce-off-plain-s0`
(neither: pass). Today's heuristic passes all three; with the switch off
it misses the first two (`TestBounceOffPositions`). The pin attacks in
all three, so it misses the plain one. `judged-41b97135-1738-s3` (#3615)
now sends the vigilant Ms. Bumbleflower at the player instead of
passing; the judge wanted Garruk, so it stays a known miss with its new
pick. The suite goes from 917 of 1039 (develop `47423f476`) to 920 of
1042; the pin from 458 to 460.

**Games.** Measured on develop `4d39eb5f7` plus the change, 2026-12-21
UTC, decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no
stalls. The mixed tables are #6850's M1–M8. The 3-seat tables are
`boteval arena` runs over four deck triples (boros-voltron,
mono-white-weenie, selesnya-tokens; atraxa-superfriends,
mono-green-stompy, mardu-vampires; otc-most-wanted, golgari-reanimator,
esper-control; dsc-death-toll, izzet-spellslinger, gruul-counters), 12
games each, seeds 91000–91011, once with one chair of the first policy
and two of the second and once the other way round, so each side holds
half the chairs (`boteval strength` needs an even number of chairs).

| run | tables, seeds | games | result | paired |
|---|---|---:|---|---|
| head to head against `heuristic-nobounceoff` | mixed M1–M8, 90000–90003 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0, 32 split |
| against the pin, switch on | mixed M1–M8, 90000–90003 | 64 | 36 / 28, 56.2% (44.1–67.7), Elo +44 | 9 / 5, 18 split |
| against the pin, switch off, same deals | mixed M1–M8, 90000–90003 | 64 | 36 / 28, 56.2% (44.1–67.7), Elo +44 | 9 / 5, 18 split; 62 of 64 games the same winner and turn as the switch on |
| head to head against `heuristic-nobounceoff` | 3-seat, 91000–91011 | 96 | 41 / 55, 42.7% (33.3–52.7), Elo −51 (−121 to +19) | 94 of 96 games the same winner and turn as all three chairs switched off; the other 2 keep their winner |
| against the pin, switch on | 3-seat, 91000–91011 | 96 | 60 / 36, 62.5% (52.5–71.5), Elo +89 (+17 to +160) | |
| against the pin, switch off, same deals | 3-seat, 91000–91011 | 96 | 60 / 36, 62.5% (52.5–71.5), Elo +89 (+17 to +160) | 95 of 96 games the same winner and turn as the switch on |

The 3-seat head to head's lean is the chair split, not the switch: run
again against a table with every chair switched off, on the same seeds,
94 of the 96 games replay move for move and the other two have the same
winner. In 48 all-heuristic games with decision logs (seeds 92000–92003
on M1–M8 and the four triples), the switch decided 13 vigilant
bounce-off attacks (12 sent under the bar) and priced attack triggers
into 14 of 1808 attack decisions (12 for Adeline's Humans, 2 for the
bot's own Aurelia, the Law Above's attack-count draw). The
games cannot tell it from noise. It ships on, for the decisions the owner
named, with no regression in games or the suite.
wide tables hold mardu-vampires (Cordial Vampire) and golgari-reanimator
(Umbral Collar Zealot).

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-earlydeaths`, wide D–E | 92000–92023 | 96 | 46 / 50, 47.9% (38.2–57.8), Elo −14 | 0 current, 2 baseline, 46 split |
| the same, second batch | 92100–92123 | 96 | 47 / 47 and 2 draws, 50.0% (40.1–59.9), Elo +0 | 0 / 0, 47 split, 1 drawn |
| **both** | | 192 | 93 / 97, 48.9% (41.9–56.0) | 0 current, 2 baseline |
| `boteval strength` against the pin, mixed M1–M8 | 93000–93003 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11; every game the same winner and turn as develop | 5 current, 4 pinned, 23 split |
| strength suite | | 1038 positions | 916 against develop's 915, no new miss; the pin 457 | |

The games cannot tell the change from noise. It is kept for the judged
decision it fixes, with no change against the pin.
