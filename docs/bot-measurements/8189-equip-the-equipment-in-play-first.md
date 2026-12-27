# The Equipment in play is equipped before another is cast (#8189, S75)

`Config.EquipBeforeEquipmentCast` (`heuristic/equip_before_equipment_cast.go`; the
switch is in `config_plan.go`; off = `heuristic-without:EquipBeforeEquipmentCast`).
On in `DefaultConfig`, off in `BaselineConfig`. A first equip is priced flat
(+0.90), and `attach_host.go` keeps that price for the best host. A noncreature
Equipment's cast is priced as a permanent (+1.00 to +1.90). So the bot cast a
second Equipment and left the one in play unattached.

It applies when the decision casts an Equipment card from hand that is not a
creature and has no triggered row of its own (no enters attach, living weapon or
Hero's Blade's attach). If an Equipment of the bot's is on none of its creatures,
its grant reads, and an equip of it clears the pass bar for no more mana than the
cast, the best such equip is made first. The cast is on offer again in the next
window if the mana still pays for it. Buff Auras, Equipment creatures (Lion Sash)
and self-attaching Equipment are cast as before.

## Beside its neighbours

- **#7635, `CreatureBeforeEquip`** runs after it. When the equip only adds power
  and toughness and the mana does not pay for it and a creature in hand, the
  creature is cast.
- **#8188, `FreeEquipAfterHostLeaves`**: the equip is read at its own price, so
  Equip {0} takes the cast's place once a turn, and again when its host has left.
  A free equip that did not resolve can't hold the cast back all turn.
- **#8821, `PlanCastKeepsNext`**: when the equip replaces a turn plan's first cast,
  the plan ends there and the decision carries no payment prices. The turn's other
  casts are planned again in the next window from no less mana. An activation has
  no `locked_sources`, so the auto-tapper chooses the equip's colours, as for every
  equip before this. In principle that can strand a coloured cast.
- **#8173, `PriceHandAnthems`**: in its Glorious Anthem window, the log's Swiftfoot
  Boots become the equip of the Sword of Feast and Famine in play when that switch
  is off. `TestHandAnthemsAreCastOverTheFlatPick` reproduces the log with both
  switches off. It asserts that the anthem is cast under the full default config
  and with only #8189 off, and is not cast with only `PriceHandAnthems` off.

## The windows that started it

They are from the bot114 audit on develop `7a1829317` (the issue has the table).
In seed 11400105, seat 1, Sword of Fire and Ice sat unattached for seven turns. On
turn 8 the bot cast Loxodon Warhammer and kept its last {3} for Generous Gift, so
the Sword's {2} equip was never made. Those games were not replayed here:
`TestTheEquipmentInPlayIsEquippedBeforeAnotherIsCast` is a small board built from
that window, and fails with the switch off.

## Measured

On develop at `31c426c57` (with #8821).

| run | result |
|---|---|
| `boteval strength --no-games`, before | 2764 / 2958, 0 new misses |
| the same, with the switch | 2764 / 2958, identical report |
| head to head, on against off, seeds 8189000–8189007 | 26 / 48, 54.2% (Wilson 95% 40.3–67.4); 22 of 24 deals split, 2 won by the on side in both seatings, 0 by the off side; 0 stalls |

| table | games | wins |
|---|---:|---:|
| boros-voltron, blc-animated-army, mono-white-weenie, otc-most-wanted | 16 | 8 |
| boros-voltron, otc-quick-draw, selesnya-tokens, mkc-blame-game | 16 | 9 |
| boros-voltron, mono-white-weenie, dsc-endless-punishment, mardu-vampires | 16 | 9 |

**How often.** Twelve more games with every seat on and the full decision log (the
first and third tables, seeds 8189101–106 and 8189102–107) made the swap 3 times,
in 2 games: Sword of Feast and Famine onto Aurelia before Sword of Body and Mind,
that Sword onto a Germ before Sword of Vengeance, and Sword of Fire and Ice onto
Adeline before Lightning Greaves. In the first two the waiting Sword was cast later
the same turn. In the third the Greaves were still on offer in the next window. No
cast was stranded.

The games show no regression and can't show a gain this small. The Scryfall dump
held only the cards of the built-in decks. The switch is kept because it removes a
clearly wrong play: an Equipment that attaches to nothing, cast while the one in
play stays off.
