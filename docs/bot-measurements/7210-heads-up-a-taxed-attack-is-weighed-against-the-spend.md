# Heads-up, a taxed attack is weighed against the spend (#7210, S75)

**`Config.HoldTaxedSwingMana`** (`taxed_swing_hold.go`;
`heuristic-spendsbeforeswing` turns it off) is the owner's decision of
2026-12-23 on #7210: the bot holds its precombat spend for a taxed attack
that does not kill only when the taxed seat is the last opponent. It
compares spending first with attacking first and casting from what is left
(see [bot.md](../bot.md)). `TestHeadsUpATaxedAttackKeepsItsMana` fails with
the switch off. The other tests in `taxed_swing_hold_test.go` pin what is
not held: a spend that fits beside the tax or is worth more than the
attack, any spend with two opponents left, a big hasty creature, an
anthem, removal of the tax, and a body that untaps its lands.

In 24 logged two-seat games against group-hug (seeds 730100–730405) it
held a spend in 5 turns. In each, the attackers the dry run counted were
the ones declared, and in 4 the bot cast from the leftover mana in its
second main phase.

| measurement | seeds | games | result |
|---|---|---:|---|
| two-seat head to head against `heuristic-spendsbeforeswing`: group-hug against each of otc-most-wanted, mono-green-stompy, simic-ramp and gruul-counters, both seatings | 731000–731015 | 128 | 67 / 61, 52.3% (43.7–60.8), Elo +16; pairs 5 / 2 / 57 split |
| four-seat head to head, two tables: group-hug, simic-ramp, otc-most-wanted, mono-blue-artifacts; blc-peace-offering, dimir-ninjas, mono-red-aggro, gruul-counters | 732000–732005 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0; pairs 0 / 0 / 12 split |
| strength suite, switch on and off | | 2,305 positions | 1908 on both; no position's move changes |

The games do not show a gain beyond noise. `judged-4fbb9698-2310-s2`
stays a known miss: it has one opponent left, but Sphere of Safety asks
{3} a creature and the bot has two mana, so there is no attack to hold
for.
