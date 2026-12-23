# Trades at a comfortable total, commander damage and the blocker's death (#6797, #6796, S75)

Round 11's combat pass (#6723, above) filed twelve judged block windows
under two issues. They are now `judged` positions with the second tag
`block`: the games were replayed on develop `98c3df32e` (same tables,
seeds and rotation, decision logs in `all` mode with the size cap raised
for the table-D game that ran past it) and each window was cut from its
log with the judge's move as `accept` and the bot's as `reject`. Three
frozen views also gained the `dies` flag a live view now carries (below).

- `Config.BlockTradeCosts` (`block_trade.go`, #6797): a token attacker
  is killed at `TokenLossShare` of its value, as the bot's own token
  blocker is lost; an attacker's own dies row (Solemn Simulacrum) pays
  its controller a card back per firing; a nontoken creature card traded
  above 20 life (`BlockCardTradeLife`) at a table with two or more live
  opponents costs `BlockCardTradeCost` (a card) more, unless its own
  death pays; and a blocker that lives by one point of toughness or less
  risks `BlockTrickShare` of itself when the attacking player has mana
  open and a card in hand. A desperate block pays none of the last two.
  `heuristic-noblockcosts` turns it off.
- `Config.BlockDeathCredits` and `Config.BlockCommanderDamage`
  (`block_credits.go`, #6796): a lost blocker costs less what the bot's
  own `death_payoff` rows pay for it (the attack side's
  `attackerDeathValue`), its own dies row pays once per firing with
  Teysa's extra triggers, and damage saved from an attacking commander
  is also priced on that commander's track, desperately when the hit
  leaves `BlockChumpLife` or less of 21. `heuristic-noblockcredits`
  turns both off.
- Stitcher's Supplier's "enters or dies" trigger and Elenda's death
  trigger now set `Dies` on their rows (`effects.WhenThisDies` sets it,
  and these two were written by hand).

**Judged blocks** (every `judged` position tagged `block`, Wilson 95%):

| set | develop | with the change | `heuristic-pinned` |
|---|---|---|---|
| the twelve new windows | 3/12 (25%, 9–53) | 9/12 (75%, 47–91) | |
| the twenty already in the suite | 11/20 (55%, 34–74) | 13/20 (65%, 43–82) | |
| **all 32** | **14/32 (44%, 28–61)** | **22/32 (69%, 51–82)** | 8/32 (25%, 13–42) |

Develop's three on the new set are the Stitcher's Supplier and Elenda
windows, which pass on the `dies` flag alone (on the views as logged,
develop passes 11 of 32). The two older positions that now pass are
`judged-4fcf9a01-1707-s1` (the Ophiomancer Snake, a token, is not worth
a Plant; #6701's last window) and `judged-eb7ccfc0-2407-s2` (two chumps
whose deaths drain the last opponent through Bastion and Teysa). No
position anywhere in the suite changed from pass to miss. Three of the
new windows are known misses: Bloodghast's landfall return has no
purpose on its row, so killing it is priced as a card for good
(`judged-21452f36-1882-s1`); Goreclaw kills a Human token for free where
the judge read the attackers as indestructible (`judged-82ddaa66-528-s3`);
and Gray Merchant's spent drain still prices its body at 20 life
(`judged-f7b54caf-1659-s1`).

Measured on develop `fc6fbe719` plus the change, 2026-12-18 UTC, decks from
the `work/s82-cards` dump (35 `reversible_card` printings flattened),
lockstep, turn budget 60, Wilson 95%:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `--tables all --baseline heuristic-noblockcosts` | 1000–1007 | 80 | 42 / 36, 53.8% (42.9–64.5), Elo +27 (−50 to +103), 2 draws | 3 current, 0 baseline, 36 split |
| head to head, `--tables all --baseline heuristic-noblockcredits` | 1000–1007 | 80 | 40 / 38, 51.3% (40.4–62.1), Elo +9 (−68 to +85), 2 draws | 1 current, 0 baseline, 38 split |
| `boteval strength --seeds 24`, against the pin | 1000–1023 | 144 | 93 / 51, 64.6% (56.5–71.9), Elo +104 (+45 to +163) | 25 current, 4 pinned, 43 split |
| develop `fc6fbe719` against the pin, same deals | 1000–1023 | 144 | 86 / 58, 59.7% (51.6–67.4), Elo +68 (+11 to +126) | 18 current, 4 pinned, 50 split |

Both head to heads are noise: the windows are a few per game. Against the
pin the change is seven games and seven deal pairs better than develop
on the same deals, also inside noise. It is kept for the eight
judged blocks it turns to the judge's move (six new windows and two
older ones) with no position in the suite lost: the suite goes from 731 of 897 on develop `6558dff72`
to 742 of 909 (the pin 422 and 425).
