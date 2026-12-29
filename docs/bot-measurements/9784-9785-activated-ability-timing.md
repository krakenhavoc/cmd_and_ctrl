# Activated-ability timing: a tap-draw creature and an evasion grant (#9784, #9785)

bot282's round 11 audit asked whether the heuristic keeps its instant-speed
activations for the window where they do the most, and still takes the
sorcery-speed ones in its main phase. It read every activation in 24
all-heuristic games on the three curated tables (develop `b0e0ebc8f`, seeds
28200–28207 each, `--rotate --lockstep --block-grace 0 --oracle-text`, full
decision logs).

Most of it was sound: fetches, Mikaeus and Steel Overseer's taps waited for
an opponent's turn. Removal pings and sacrifice outlets answered the stack or
combat. Equips, reconfigures, Ozolith and planeswalkers were used in the main
phase. Mind Stone, Hedron Archive and Arch of Orazca drew in the main phase
with an empty hand or most of the bot's mana up, where the card can still be
cast. Two faults were found and filed:

| issue | switch | what was wrong |
|---|---|---|
| #9785 | `TapDrawCreaturesWait` | Loran of the Third Path's `{T}` draw was taken in its controller's postcombat main, 2 of 3 times. The land drop was used and the casts on offer were held for the opponents' turns, so the card drawn had no use, and Loran was tapped through every opponent's turn (seed 28201 turn 7, seed 28206 turn 6). |
| #9784 | `EvasionGrantsWaitForCombat` | Rogue's Passage was activated in the precombat main 13 times and in the declare attackers step twice. In seed 28206 turn 10 it made Phyrexian Germ unblockable, and then Batterskull was moved to a Bird, so the 0/0 Germ died. |

## What changed

- `tap_draw_wait.go`: a card-flow row that costs only the `{T}` of the bot's
  own untapped creature, and picks at most players, waits in the bot's own
  main phase. It is taken anyway if a land drop can be found, or if
  `eotDrawSpare` mana is up with no cast on offer and room in hand. The end
  step before the bot's turn takes it. `cardFlowClause` now also reads "you
  and target opponent each draw".
- `evasion_grant_wait.go`: an instant-speed grant of "can't be blocked" or an
  evasion keyword alone, until end of turn on the bot's own creature, waits in
  the bot's precombat main. That holds with the stack empty or with only the
  bot's own items on it. A grant priced at `LethalBonus` or more is taken at
  once. In the bot's own beginning of combat it clears `PassThreshold`, not
  `InstantThreshold`, or a grant priced between the two would be lost. Haste
  is left out, since a haste grant may be for a `{T}` row the main phase uses.

## Games

Head to head, `boteval strength --baseline heuristic-without:TapDrawCreaturesWait+EvasionGrantsWaitForCombat`
(two chairs each, every deal in both seatings):

| tables | deals | games | heuristic wins | share (Wilson 95%) | same policy won both seatings |
|---|---:|---:|---:|---|---|
| curated (all three), seeds 28282000–007 | 24 | 48 | 24 | 50.0% (36.4–63.6%) | 0 (24 split) |
| the two holding Loran and the Passage, seeds 28283000–023 | 48 | 96 | 48 | 50.0% (40.2–59.8%) | 0 (48 split) |

Against the pin `7f9090ce8b6f` (`boteval strength --tables curated --seeds 4`),
develop `b0e0ebc8f` and this branch play the same games: 14 / 24, 58.3%
(38.8–75.5%), Elo +58, pairs 3 current / 1 baseline / 8 split.

Strength suite: develop 2794 / 2983, branch 2799 / 2987 (judged 2380 → 2381 of
2569: `judged-4d469080-1732-s1`, judged31's Loran with seven cards in hand, now
passes and leaves `known-misses/`), 0 new misses. Four new positions:
`tap-draw-8d0e71fb-1308-s3`, `tap-draw-3c656cfe-1105-s0`,
`passage-combat-ad8715a0-1582-s0`, `passage-combat-3110d270-1583-s0`.

Pressure (`boteval arena --pressure`, the two tables, 12 games each, rotated,
`heuristic` and the without-contestant in alternate chairs, seeds 28281000–011
and 28282000–011): 0 dogpiles in 52 four-alive rounds, 50% of attackers at the
attacker's Threat leader. The switches' chairs won 9 of 24 to 15 of 24. These
games are not paired, so read that against the paired 144 games above, where
every deal split.

Replays of the audit's seeds with the switches on: on the Loran table Loran
was tapped only on opponents' turns (twice in the end step before its turn,
once in response). On the Passage table it was activated twice in the
beginning of combat, and in the main phase only when priced at a kill (+28.78,
+28.28, +53.30). The one hold that was not followed by a Passage gave way to a
Teferi's Protection cast.

## What the games can't show

The two cards are in two of twelve decks, and a misplay with either seldom
decides a game: every paired deal split. These are kept because they remove
clearly wrong decisions and cost nothing in games or the suite.
