# #9336: a Pacifism is priced by what it takes (bot262, S75)

Branch `feat/bot-r11-bot262-1`, stacked on `feat/bot-r11-bot258-2` (#9304,
#9328), which is stacked on develop `6c1a0b8d3e`. Heuristic only: no engine,
wire, snapshot, catalog or closure-field change.

## What changed

- **`Config.RestrictionAuraPricesWhatItTakes`** (`restriction_aura.go`). A
  harm Aura whose static rows only restrict its host (Pacifism, Bound in
  Silence) was priced as removal of the whole creature. On an opponent's
  creature it is now priced at the share of the creature's worth that its
  restrictions take (`restrictionTakeShare`), on CreatureValue's scale:
  - `cant_attack` takes its power and keywords, less what a `{T}` ability
    it would tap for instead is worth (a mana ability's ManaSource,
    another's RowActivated);
  - `cant_block` takes its toughness, but only while the bot has a
    creature that could attack and that the host could block;
  - `cant_activate` takes its activated rows and mana abilities.

  Its triggered and static rows stay. A cast whose every target loses
  nothing is declined below passing, like #9304's.
- **The wire's wording.** `effects.RestrictAttached` labels Pacifism's row
  "Attached creature can't attack or block.", not the printed "Enchanted
  creature". `restrictAuraRe` read only the printed text, so #9304's switch
  never fired in a game. It reads both now. Arrest's row reaches the wire
  as "Ability-changing effect", so Arrest is still unread (filed: #9478).
- **`Config.CantBlockNeedsAttacker`** (`cant_block_idle.go`), from the
  partial-removal audit below. A bare "can't block this turn" is also
  worth nothing off the bot's own turn, and on its turn when the bot has
  no creature attacking, or able to attack, that the pick could block.

## Unit positions (bot's main phase, nothing else to do)

The Pacifism rows are heads-up (`pacifismWindow`); the can't-block row is four seats.

| cast | before | after |
|---|---:|---:|
| Pacifism on a 1/1 mana dork | 5.36 | declined (−0.50) |
| Pacifism on a 0/4 `{T}`: tap target creature | 3.14 | declined |
| Pacifism on Blood Artist | 1.76 | declined |
| Pacifism on the tapper with the bot's 6/4 able to attack | | cast |
| Pacifism on Grizzly Bears 2/2 | 3.98 | 2.90 |
| Pacifism on Hill Giant 5/5, the bot with no creature | 9.20 | 6.50 |
| Pacifism on Serra Angel 4/4 flying, vigilance | 9.98 | 7.82 |
| "Can't block this turn" on a 5/5, the bot with no creature | 9.58 | −1.20 |

`restriction_take_test.go` and `cant_block_attacker_test.go` fail with
their switches off.

## Measurement

No curated deck holds a restriction Aura, so the head to head ran on a
local variant (not committed): boros-voltron with Pacifism, Arrest, Faith's
Fetters and Bound in Silence in place of Sword of Vengeance, Loxodon
Warhammer, Darksteel Plate and Hero's Blade, and mono-white-weenie with the
same four in place of Intangible Virtue, Bonesplitter, Sword of Fire and Ice
and Sword of Feast and Famine.

| run | result |
|---|---|
| head to head, `heuristic` against `heuristic-without:RestrictionAuraPricesWhatItTakes+CantBlockNeedsAttacker`, two chairs each, both seatings, rotated, lockstep, `--oracle-text --block-grace 0`; tables `boros-voltron,mono-green-stompy,mono-white-weenie,simic-ramp` (seeds 26200000–015) and `mono-white-weenie,gruul-counters,boros-voltron,mono-blue-artifacts` (26200100–115) | **31 / 64, 48.4% (Wilson 36.6–60.4%)**. Pairs 0 current / 1 baseline / 31 split. 31 of 32 deals play out the same in both seatings. 0 stalls |
| the one changed deal (26200107) | replayed with a decision log, 2 Aura windows differ. Turn 4: Arrest (unread, so still priced as removal) went on Puresteel Paladin over Bound in Silence on it. Turn 5: Lyra, Archangel of Dawn was cast before Bound in Silence on Aurelia, not after. Neither is a clear error; the first is #9478's gap |
| the same runs before the wording fix | 32 / 64, all 32 deals identical, the same Aura offers and casts: the switch never fired |
| `boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f`, branch and `--current heuristic-without:RestrictionAuraPricesWhatItTakes+CantBlockNeedsAttacker` | 14 / 24 both (58.3%, 38.8–75.5%, Elo +58), pairs 3 / 1 / 8 split on both |
| strength suite | 2769 / 2960, judged 2363 / 2554, 0 new misses |

The change removes clearly wrong casts (a card and two mana for nothing)
and shows no loss in games, so it's kept under the second rule.

## The partial-removal audit

Each spell was offered alone at an opponent's Hill Giant 5/5 or Grizzly
Bears 2/2, four seats, against passing (0.00). Prices are from this branch.

| spell | 5/5 | 2/2 | verdict |
|---|---:|---:|---|
| Murder (destroy) | 10.78 | 3.48 | the reference |
| −2/−2 until end of turn | −1.20 | 2.28 | right: removal only when it kills |
| −3/−0 until end of turn, outside combat | −1.20 | −1.20 | right |
| two −1/−1 counters | 1.12 | 2.28 | right: the stats taken, or the kill (#8557) |
| "can't block this turn", the bot with two 3/3s | 9.58 | 2.28 | near removal: #4977's `PriceCantBlock` stays off by arena result |
| "can't block this turn", no attacker of the bot's | 9.58 → −1.20 | | **fixed here** (`CantBlockNeedsAttacker`) |
| tap target creature, opponent's beginning of combat, bot at 8 | 0.00 | | **filed #9479**: a tap spell isn't priced by the attack it stops |
| Into the Roil (bounce) | 10.78 | 3.48 | **filed #9477**: a bounce of a nontoken is priced as destroy |
| Pacifism, the bot with two 3/3s | 11.28 | 3.98 | above Murder by the Aura's own card value; not filed |
| Arrest | as removal | | **filed #9478**: its row is unreadable on the wire |

Also filed from this round: #9480 (a death payoff row has no token-only
filter, so Nadier's Nightblade is counted for nontoken deaths).
