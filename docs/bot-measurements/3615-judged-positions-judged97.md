# Judged positions, judged97 (#3615, S75)

24 all-heuristic four-seat games on develop `2c55579e7` (roll-up 116). They
were judged on the bot's **commander decisions**: when it casts and recasts
its commander, what it pays in tax, whether it sends the commander home, and
how it values commander damage. Table *t* (1–3) played 8 games at seeds
9700000 + 100·*t* + *g*, *g* = 0–7 (`--lockstep --block-grace 0
--decision-log --decision-log-mode all --oracle-text`, turn budget 40,
`GOMAXPROCS=1`). Decks came from the `work/s82-cards` dump, flattened as in
judged90. There were 0 stalls and 0 draws, and games ran 8 to 17 rounds.

| table | decks (commanders) |
|---|---|
| T1 | boros-voltron (Aurelia), mono-white-weenie (Adeline), mono-green-stompy (Goreclaw), simic-ramp (Tatyova) |
| T2 | mono-blue-artifacts (Sai), mono-black-aristocrats (Syr Konrad), esper-control (Y'shtola), gruul-counters (Grumgully) |
| T3 | orzhov-aristocrats (Teysa), izzet-spellslinger (Veyran), mono-red-aggro (Purphoros), wubrg-dragons (The Ur-Dragon) |

## The scans

- **First casts.** Every commander was offered on curve and cast the turn it
  was first offered, or one turn later. The exceptions were Tatyova (twice
  two turns later, for Rampaging Baloths and Titania's Command), Y'shtola
  (twice, for a wipe), and The Ur-Dragon in 9700301 (below). Sai was cast
  first in 10 of the 13 turns that cast it beside other spells. In the
  other 3, a rock it needed the mana from (Thran Dynamo, Mind Stone) or a
  removal spell came first. Purphoros was cast before the creatures it
  pays off in all 4 such turns.
- **Recasts and tax.** 95 own turns left a castable commander in the command
  zone. 6 of them passed with nothing cast:
  - Teferi's Protection held over Adeline twice (+13.22 against +3.45, at
    6 life facing a 59-life Tatyova board).
  - Fact or Fiction held over Sai on turn 5.
  - Pull from Tomorrow held over Y'shtola.
  - Aetherize held over Veyran twice.

  These are the hold-ups #6770 and #8348 cover, so I filed nothing new. The
  recasts at 9 to 13 mana (Syr Konrad's fifth, Y'shtola's fifth) came when
  nothing better was castable.
- **Command zone or not.** All 121 `commander_return` answers were yes,
  and none was owed a return.
- **Sacrificing its own commander.** This happened 9 times:
  - 3 in response to removal or a wipe: Mortify on Syr Konrad, Day of
    Judgment, and Austere Command (Teysa to Carrion Feeder);
  - 2 for a drain kill;
  - 2 to an edict, keeping a bigger creature;
  - **2 were misses, #8554**: Yawgmoth, Thran Physician took Teysa for a
    card and a −1/−1 counter with nothing on the stack. In 9700300 round 9
    that was the turn she was recast. An outlet's sacrifice cost charged
    the commander no recast tax. Fixed on `feat/bot-r11-judged97-2`. The
    9700304 window stays a known miss for **#8557**: Yawgmoth's counter is
    priced as removal of a 6/5 Covetous Dragon.
- **Commander damage, blocks.** 11 windows had an attacking commander at
  lethal commander damage. Each time the bot blocked when it could, or had
  no legal block (a flier, or protection from Mother of Runes).
- **Commander damage, attacks.** 181 attacks by the bot's own commander. In
  8 of them it attacked a seat that had none of its commander damage, while
  another open seat already had some. Only Aurelia's 3 mattered, which is
  **#8551** (filed, not fixed). The attack-punisher gate kept Adeline home
  once (9700100 round 6). She was an 11/4 with vigilance, 11 from lethal
  commander damage on a seat whose only blocker was a 2/1. The gate priced
  the forced chump (+0.30) below the card Aurelia's trigger gives (1.00).
  That's arguable, and I filed nothing.

## The miss fixed

**#8548**, 9700301 round 8 (T3, wubrg-dragons). The turn plan cast Dimir
Signet and Talisman of Curiosity "→ The Ur-Dragon (+15.29)". After the
Talisman resolved, the Ur-Dragon's cast at `{6}{W}{U}{B}{R}{G}` was gone
from the move list. Six lands, four Signets and the Talisman pay it. The
auto-tapper's Signet-chain search spent its budget on chains too short to
make 11 mana. The measurement is in
[8548-costed-chain-min-length.md](8548-costed-chain-min-length.md).
