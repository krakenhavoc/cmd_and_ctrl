# Judged positions, judged96 (#3615, S75)

32 all-heuristic four-seat games on develop `2c55579e7` (roll-up 116), judged
on **blocks and combat tricks**: every block the bot declared, every chump,
double block and gang block, every pump or protection spell it held or cast
in combat, and every answer it had when an opponent aimed removal at its
commander. Table *t* (1–4) played 8 games at seeds 9610000 + 100·*t* + *g*,
*g* = 0–7 (`--rotate --lockstep --block-grace 0 --decision-log
--decision-log-mode all --oracle-text`, turn budget 40, `GOMAXPROCS=1`). No
earlier round used 961xxxx. Decks come from the `work/s82-cards` dump, with
its 35 `reversible_card` printings flattened to their front face, its 2,411
art-series rows dropped and its 27 doubled `X // X` names cut. There were 0
stalls and 0 draws. Games ran 6 to 19 rounds, median 10.

| table | decks |
|---|---|
| T1 | boros-voltron, gruul-counters, selesnya-tokens, blc-animated-army |
| T2 | mono-white-weenie, jund-landfall, blc-squirreled-away, lcc-veloci-ramp-tor |
| T3 | mono-green-stompy, wubrg-dragons, dsc-jump-scare, mkc-deadly-disguise |
| T4 | boros-voltron, mono-red-aggro, blc-peace-offering, lcc-ahoy-mateys |

**The sample.** 633 block decisions in 319 seat-combats. The bot played 175
`chump to survive`, 84 `trade`, 87 double or gang blocks, 24 `chump before
the next attack`, 6 `block for commander damage` and 212 `No blocks` where a
block was on offer. Each combat's outcome (which blockers and attackers died,
and the damage each seat took) was read from the log beside the decision.

- **Result: 1 clear miss.** #8542 (fixed on `feat/bot-r11-judged96-1`):
  the bot's own commander chumped an opposing commander whose hit wasn't
  lethal on the commander-damage track.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-6d39e7ab-765-s0` | block | 9610104, T1, round 5 (boros-voltron) | #8542 (fixed) |

- **#8542:** at 27 life with 9 of 21 commander damage from a 9/9 Bello, Bard
  of the Brambles without trample, Aurelia, the Law Above chumped it
  (`block for commander damage (+7.20)`). The hand held Sword of Feast and
  Famine (protection from green) and Generous Gift. Aurelia came back,
  chumped Bello again in round 8 at 7 life, and the seat died that turn.

**Scans with no clear miss.**

- **Chumps with life to spare (11 with 8+ life left after the swing):**
  each was a token or a mana creature in front of a swing that the next
  attack would finish (`chump before the next attack`), or a trampler at 41
  life with 31 incoming. Arguable, not wrong.
- **Own commander lost in a block (12):** one is #8542. Of the others, 10
  were chumps at the edge of lethal or blocks that killed the attacker. Seed 9610300 round 5 (Zimone, Mystery Unraveler
  in front of a trampling Goreclaw at 11 left on the track) is arguable:
  trample lets the toughness through each time, so chumping now and again
  next turn buys a turn that one chump later does not. #8542 leaves it
  alone on purpose.
- **Seats that died in combat with a block on offer (23):** every one was
  unavoidable. The swing was wider than the blockers, the attackers had
  trample or flying, or a pump came after blocks. Examples: Aurelia with
  double strike and trample through a lone reach blocker (seed 9610103
  round 9), and Anya, Merciless Angel in the air beside ground attackers
  (9610300 round 7).
- **Double and gang blocks that lost two or more (19):** all killed the
  attacker. Most spent 1/1 tokens to kill a real card (Puresteel Paladin,
  Sram, Coercive Recruiter) or were part of a chump-to-survive layout. The
  four "failed" gangs were a trampling Primordial Hydra, an indestructible
  first-striking Danitha (chumps that kept the seat alive), a Kalonian Hydra
  chump, and a double block that the attacker's free Flawless Maneuver
  answered.
- **"Trade" blocks where the blocker died alone (11):** each blocker was a
  token with a death payoff or a sacrifice outlet (Pest, Haywire Mite,
  Eldrazi Spawn, Plants). The label is loose, but the choice holds.
- **Combat tricks held (31 seat-combats with a trick on offer):** only
  tokens died while a trick was held (Adeline's Humans, Cats, Soldiers),
  plus one Charismatic Conqueror and one animated Felidar Retreat. Flawless
  Maneuver (twice), Heroic Intervention (twice) and Selfless Squire (once)
  were cast after blocks, with the reason `saves my creatures from combat
  damage`.
- **Commander protection (4 removal spells at a commander with an answer
  held):** each pass was right. Flawless Maneuver doesn't stop Swords to
  Plowshares or Deadly Rollick (exile), and Mother of Runes can't give
  protection from colourless Spine of Ish Sah. Against Austere Command, the
  bot sacrificed Thrashing Brontodon in response for value.
- **Commanders attacking into double blocks (4, all Goreclaw):** each was
  priced as a 2-for-1 attrition or an open seat with 10 through. Arguable.

**Measured:** see
[`8542-a-commander-chump-for-commander-damage-waits.md`](8542-a-commander-chump-for-commander-damage-waits.md).
