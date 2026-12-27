# ADR 0251 — What a Background gives a commander creature

**Status:** Accepted · 2026-12-27 · S75 — Agents at the table: a current seat, quieter turns, sharper bots (issue [#8402](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8402)).
**Numbering:** checked on 2026-12-27 after `git fetch --all --prune`, over `docs/decisions/` on every remote head. The highest number in use was 0250.
**Builds on:** [ADR 0033](0033-ai-bot-seat.md) §3 (the bot reads the seat's view, never oracle text), [ADR 0093](0093-abilities-granted-to-other-permanents.md) (granted abilities), [ADR 0126](0126-bots-that-play-their-decks.md) (declared purposes), [ADR 0144](0144-choose-a-background-and-the-partner-pairings.md) (Choose a Background).

---

## Context

A Background is an enchantment that does nothing alone: "Commander creatures you own have ...". The engine grants the ability correctly, but nothing on the card said what it was. Its static row carried a label and no purpose, so the bot priced the card as a bare enchantment.

In bot152's games Noble Heritage was +3.00, and Tavern Brawler and Inspiring Leader +3.30, in every window: with the commander on the battlefield, a turn away, or out of reach. An opponent choosing what to destroy read them the same way.

## Decision

1. **The card declares the grant.** `Purpose.CommanderGrant`, on the card only, says what one commander creature gets:
   - `Pump`: what the creature itself gets while the grant stays.
   - `Team`: what the granted ability gives its controller's creatures (a `StandingGrant`).
   - `Does`: what one firing of the granted trigger does, a `Purpose` whose `Fires` says how often.
   - `AsItEnters`: `Does` also fires as the creature enters, or only then with no `Fires`.
2. **Not on the row.** A purpose on the Background's own row would read as something it does unconditionally, and every reader of row purposes would count it with no commander in sight. Nested on the card, only a reader that looks for the host sees it. The granted rows on the live commander stay as they are, so what it is worth to remove or protect that creature is unchanged.
3. **The bot prices the host, not the card.** `Config.PriceCommanderGrants` (on by default, `heuristic/commander_grant.go`):
   - It counts the grant for each commander creature the Background's controller owns on the battlefield. One under another player's control works for that player, so it counts against.
   - With none there, it takes the creature in the command zone it can cast soonest, tax included, and scales the grant by the share of the two-turn window left by then.
   - A cast with no host in the window keeps the flat price. A Background belongs on the turns before the commander, and a version that halved that price won 90 games to the old price's 102.
   - Removal reads the same grant from the other side, at the half share opposing yields already use. An opposing Background with no host in the window is worth half its flat price.
4. **A Background declares only what is true without a qualification the declaration can't carry.** A partial declaration that leaves out a cost would make the bot overvalue the card.

## What declares it

Noble Heritage, Tavern Brawler, Inspiring Leader, Guild Artisan, Veteran Soldier, Agent of the Shadow Thieves, Candlekeep Sage, Feywild Visitor and Criminal Past.

Some of these are approximate:

- Guild Artisan, Veteran Soldier and Agent of the Shadow Thieves need the attacked player to have the most life among the opponents. The attacker chooses that player, so the condition is not declared and the price is a little high when the leader can't be attacked.
- Noble Heritage's counters for opponents, and the protection they buy, are not declared.
- Tavern Brawler's and Criminal Past's +X/+0, Agent of the Shadow Thieves' keywords and Candlekeep Sage's draw on leaving are not declared, so the price is low there.

Every other Background keeps the flat price. Cultist of the Absolute has an upkeep sacrifice that can't be declared beside its pump. Raised by Giants sets a base size, and the view doesn't carry what the creature's size was. The rest have a condition, a count or an effect that no purpose field says yet. Each can declare its grant when its field exists.

## Consequences

- Additive wire data (`commander_grant` on a purpose). It is catalog data, not game state, so there is no snapshot change.
- A new Background's author declares the grant on the card, or leaves it out and gets the old price.
- The switch has a baseline-off setting, so `heuristic-without:PriceCommanderGrants` seats the old price in the arena.
