# Judged positions, judged124 (#3615, S75): Oathbreaker tables

24 all-heuristic four-seat Oathbreaker games (ADR 0249: an Oathbreaker and a
signature spell, 20 life, no commander damage) on develop `86e0720c4`, at
three tables of the six curated Oathbreaker decks, 8 games each, seeds
12400000 + 100·*t* + *g*, *g* = 0–7 (`boteval arena --format oathbreaker
--starting-life 20 --rotate --lockstep --block-grace 0 --turn-budget 40
--oracle-text --pressure --decision-log --decision-log-mode all`,
`GOMAXPROCS=1`). No earlier round used 1240xxxx. Decks came from the
`work/s82-cards` dump. There were 0 stalls and 0 draws, and every game was
decided in 6–23 rounds (median 11). No decision-log record was dropped.

| table | decks |
|---|---|
| O1 | chandra-bolt, tezzeret-counterspell, liliana-grasp, garruk-overrun |
| O2 | elspeth-swords, kenrith-partners, chandra-bolt, liliana-grasp |
| O3 | garruk-overrun, tezzeret-counterspell, elspeth-swords, kenrith-partners |

Wins: Tezzeret 7, Chandra 5, Elspeth 4, Kenrith 3, Liliana 3, Garruk 2.

Each game was put in a digest: the game log with every applied decision, its
reason and the next three alternatives. Then scripts swept every game for
the things this round judged:

- **Signature-spell timing.** 157 casts: 61 Lightning Bolt, 43 Swords to
  Plowshares, 28 Counterspell, 16 Infernal Grasp and 9 Overrun. 8 of the 9
  Overruns were lethal lines.
- **Oathbreaker recasts under tax.** 174 casts from the command zone.
- **Targeting.** Every chosen move with a target, checked for picks of the
  bot's own permanents.
- **Blocks for the Oathbreaker.** Every declare-blockers window where
  unblocked attackers would kill the seat's own Oathbreaker while it had an
  untapped creature.
- **Attacks.** The 69 "blocked at a loss" planeswalker attacks.
- **Minus abilities.** Every loyalty minus that took an Oathbreaker to 0.

## Filed

| issue | window | what was wrong |
|---|---|---|
| **#9873** (fixed, `feat/bot-r11-judged124-1`) | 12400200 r19 c1; 12400205 r17 c2; 12400306 r10 c1 | Will Kenrith's +2 (0/3 and loses all abilities) filled its second "up to" slot with the bot's own creature. At 12400200 the Kenrith seat, on 3 life, shrank its own Hellrider before combat. The undeclared clause priced an own pick at the flat `OwnPermanentTarget` (+0.40). |

## Judged right, or already filed

- **Oathbreaker recasts.** No seat ended its own turn with its Oathbreaker
  castable from the command zone and uncast. When a turn passed it over,
  the bot was taking a lethal line or a plan priced higher, such as Master
  of Etherium before Tezzeret.
- **"Send to the command zone?"** All 112 answers were yes.
- **Blocks for the Oathbreaker.** In 13 windows an Oathbreaker died with an
  untapped creature at home. In each, the blocker couldn't block the flier
  (Falkenrath Noble, a Thopter, Thopter Fabricator), or no block would have
  kept enough damage off.
- **Minus to 0.** There were 3. Liliana cast Infernal Grasp before her −3
  (#8690's guard). Both of Chandra's −3s killed the last blocker, and the
  all-in swing behind each won.
- **Counterspell at small spells under tax.** These are #9481's family:
  Arbor Elf on the 4th cast (12400100 r13), and Soul Warden and Doomed
  Traveler.
- **Bolt to the face for leftover mana.** The 5th and 6th casts, at
  {8}{R} and {10}{R} (12400205 r16), also belong to #9481.
- **Elspeth's +3/+3 pump** was never used (0 of 88 activations).
  `feat/bot-r11-bot284-1` (#9794) is queued to fix it.
- **Overrun as a team pump at 12400301 r7.** It killed no planeswalker but
  took three to 1–2 loyalty, and the lethal Overrun came two rounds later
  anyway. That's a judgement call, so I didn't file it.
- **Pongify on the bot's own Legion Warboss** (12400205 r16) traded a 2/2
  for a 3/3 Ape with the game in hand. Not filed.

## Measurement for #9873

It's a catalog change (the clause is declared `effects.Harmful`), so the same
seeds were played on develop and on the branch. There were three Kenrith
tables: kenrith/elspeth/garruk/liliana, kenrith/chandra/tezzeret/garruk and
kenrith/elspeth/chandra/tezzeret. Each ran 16 rotated games, seeds 12410100,
12410200 and 12410300, under the round's settings without the decision log.
All **48 of 48 games are identical** in winner and turn. Kenrith won 7 / 48,
14.6% (7.2–27.2%), on both. The case is rare: 3 of 54 Will +2 activations in
the judged games. The new botarena test
(`TestWillKenrithPlusTwoLeavesTheBotsOwnCreatures`) fails on develop, where
the +2 names Soldier and Hellrider, and passes on the branch.
