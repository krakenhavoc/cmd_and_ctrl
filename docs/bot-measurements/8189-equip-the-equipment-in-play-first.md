# The Equipment in play is equipped before another is cast (#8189)

`Config.EquipBeforeEquipmentCast` (`equip_before_equipment_cast.go`; off =
`heuristic-without:EquipBeforeEquipmentCast`). A first equip is priced flat
(+0.90), and `attach_host.go` keeps that price for the best host. A
noncreature Equipment's cast is priced as a permanent (+1.00 to +1.90). So
the bot cast a second Equipment and left the one in play unattached.

Some decisions cast an Equipment card from hand that is not a creature and
has no triggered row of its own (no enters attach, living weapon or Hero's
Blade's attach). In those, when an Equipment of the bot's is on none of its
creatures, its grant reads, and an equip of it clears the pass bar and costs
no more mana than the cast, the best such equip is made first. A hold the
decision kept for an instant still holds, and the cast is on offer again in
the next window. Buff Auras, Equipment creatures (Lion Sash) and
self-attaching Equipment are cast as before. #7635's `CreatureBeforeEquip`
still runs after it, so a creature goes before a plain pump's equip.

## The windows (bot114 audit, develop `7a1829317`, roll-up 88)

The games are #8188's: 48 all-heuristic four-seat games on T0–T3, seeds
11400000–011 + 100·t. 25 turns cast an Equipment or a buff Aura while
another Equipment of the bot's stayed unattached all turn. These are the
clearest:

- **11400105, seat 1, turns 5–11:** Sword of Fire and Ice sat beside Aurelia
  and Lyra Dawnbringer for seven turns. On turn 8 the bot cast Loxodon
  Warhammer ({3}) and kept its last {3} for Generous Gift, so the Sword's {2}
  equip (its grant priced at 9.95 on Aurelia) was never made.
- **11400300, seat 0, turns 6–7:** Sword of Hearth and Home, then
  Embercleave, beside an unattached Sword of Feast and Famine.
- **11400102, 11400008, 11400005, 11400305, 11400309, 11400310:** Loxodon
  Warhammer, Lost Jitte, Mask of Avacyn or a Sword was cast beside an
  unattached Sword, Shadowspear, Cori-Steel Cutter, Lost Jitte or Mask.

Unit board: `TestTheEquipmentInPlayIsEquippedBeforeAnotherIsCast` (fails with
the switch off). Its guards are `TestASelfAttachingOrCreatureEquipmentIsStillCast`
(Embercleave, Lion Sash) and `TestAHostTriggerIsNotTheCardsOwnTrigger` (a
Sword in hand).

## Measured

| run | games | result |
|---|---:|---|
| head to head: two `heuristic` vs two `heuristic-without:EquipBeforeEquipmentCast`, T0–T3, seeds 11410000–007, both seatings | 64 | 31 / 64, 48.4% (Wilson 95% 36.6–60.4); same policy won both seatings 0 / 1, split 31; 4 games differ from the mirror |
| replay of the 48 audit games on the branch (every seat on) | 48 | fires in 27 windows in 13 games; 5 games change winner |
| `boteval strength --seeds 4` (curated) against the pin `7f9090ce8b6f` | 24 | identical to develop game for game: 16 / 24, 66.7% (46.7–82.0), Elo +120, pairs 6 (5 / 1) / 6 split, 0 stalls |
| strength suite | 2848 | 2630 pass on both develop and the branch, 218 known misses, 0 new |

**Verdict:** kept. The head to head is noise: the one deal won by the off
side in both seatings (11410001, the otc-quick-draw table) is 1 of 32. The
switch removes a clearly wrong decision, casting an Equipment that attaches
to nothing while the one in play stays off. The games can't show what the
grant is worth over the turns it's on, since most of these tables are
decided by the commanders.
