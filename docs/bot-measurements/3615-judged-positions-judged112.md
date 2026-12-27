# Judged positions, judged112 (#3615, S75)

24 all-heuristic four-seat Commander games on develop `c0f503768`, at
three token and aristocrat tables (go-wide, anthems, sacrifice outlets), 8
games each. Seeds are 11200000 + 100·*t* + *g*, *g* = 0–7 (`boteval arena
--rotate --lockstep --block-grace 0 --decision-log --decision-log-mode all
--oracle-text --turn-budget 40`, `GOMAXPROCS=1`). No earlier round used
1120xxxx. Decks came from the `work/s82-cards` dump, with its 35
`reversible_card` printings flattened to their front face and its
art-series rows dropped. There were 0 stalls and 0 draws.

| table | decks |
|---|---|
| T1 | selesnya-tokens, orzhov-aristocrats, mono-white-weenie, blc-family-matters |
| T2 | mono-black-aristocrats, lcc-blood-rites, blc-squirreled-away, blc-peace-offering |
| T3 | orzhov-aristocrats, blc-squirreled-away, selesnya-tokens, lcc-blood-rites |

Every applied decision went into a per-game digest: the board at each
round start, each move with its reason and the next three alternatives,
the hand in main phases, and the game log. I scanned it by kind:

- every sacrifice, edict pick and outlet activation (about 400);
- every wipe and its mode;
- every anthem and token-maker cast;
- every chump block above 40 life;
- every declare-attackers window where a seat looked killable through its
  untapped blockers (26 windows).

I checked each finding against the board, the oracle text and the game log.

## Filed

| issue | window | what was wrong |
|---|---|---|
| **#9118** (fixed, `feat/bot-r11-judged112-1`) | 11200102 r5, r10, r11; 11200105 r4; 11200206 r9 | Carrion Feeder sacrificed Blood Artist for its +1/+1 counter beside three Spirit tokens, and beside Teysa Karlov with no other fodder. A payoff was priced as its 0/1 body |
| **#9124** (fixed, `feat/bot-r11-judged112-2`) | 11200302 r7 s1 | Patron of the Vein and Cruel Celebrant attacked a seat on 15 with no creature ("all-in for the kill"). Patron then said yes to Grothama's fight, a trade, and died. The seat lived on 4 |

## Seen, not filed

- **Chumps at high life.** At 11200300 r12, six Eldrazi Spawn chumped at 82
  life ("chump before the next attack"). That's #8840's cause. The 11200305
  r12 blocks at 49 life were against 22 attackers carrying 64 through:
  they're right.
- **Early wipes into the caster's own tokens.** Starstorm X=4 at 33 life
  (11200100 r4) took 3 Soldiers and Skycat Sovereign with Adeline's army.
  Austere Command with both creature modes (11200106 r5) took the caster's
  own Trostani with Adeline's seven bodies. Both are defensible against
  Adeline, and I filed neither.
- **Yawgmoth's draw paid with Zulaport Cutthroat** (11200103 r8 on the
  branch). Yawgmoth's row also costs life, so it's no `SacrificeOutlet`
  row, and the charge doesn't see it as an outlet that stays. The draw and
  the counter make it close, and I filed nothing.

## Judged right (a sample)

- The drain wins: Woe Strider and Viscera Seer sacrificing everything into
  Syr Konrad, Blood Artist and Grave Pact for exact lethal (11200200 r9,
  11200203 r16), with Blood Artist last.
- Austere Command's modes at 11200103 r7: enchantments and MV ≤ 3. It took
  Doubling Season, Anointed Procession, Adeline (11/6 with Sword of Fire
  and Ice) and 14 tokens, and spared the caster's own Teysa and Yawgmoth.
- Chump blocks followed by a sacrifice for value (Vindictive Vampire to
  Carrion Feeder at 11200202 r10, Goat to Woe Strider at 11200203 r15).
- Fights declined when they only lose the creature (Cruel Celebrant,
  Clavileño and Junk Winder into Grothama).
- Fandaniel's villainous choices: life at 34, a creature at 10.
- Anthems: 31 of 32 cast before combat.

## Games

On `feat/bot-r11-judged112-1` the tally counts 136 games: 24 judged, 48
head to head, 2 × 24 strength (develop and the branch) and 16 replays of
T1 and T2. On `feat/bot-r11-judged112-2` it counts 48: 24 head to head
and 24 strength.
