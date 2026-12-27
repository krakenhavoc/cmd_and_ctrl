# A spare blocker against several lethal attackers (#8700, S75)

The bot was at 18 life. One opponent had three creatures that would attack
for 27, 27 and 21. The bot had four untapped creatures, so three could chump
and the fourth, Kokusho, looked free. It attacked a 33-life player for 5. One
removal spell on any of the three chump blockers then kills the bot.

`Config.CrackBackSpare` (`crack_spare.go`) keeps one spare blocker home.

- It applies when **one opponent has two or more creatures that would each
  kill the bot unblocked**, by life or by commander damage. They are read
  as the crack-back reads them, with what grows them before they attack.
- If losing any one creature at home would let that swing kill the bot, the
  opponent counts as one more that could kill it. An attacker that is the
  spare pays `Config.CrackBackDeath` at the chance that opponent swings at
  the bot. This is the charge a blocker their own board can answer already
  has (`Config.CrackBackAnswered`, #6791).
- It is **one spare, not two**, and one lethal attacker does not ask for it.
- In the attack's price it is a cost, so an attack worth more still goes.
  The two-turn race and the attrition plan count a swing that gives up the
  spare as a lethal crack-back, as they do an answered blocker. A home that
  had no spare to begin with stops neither.

The rule, one spare against two or more lethal attackers, is the owner's
decision on #8700.

Measurements: [bot-measurements](../bot-measurements/8700-a-spare-blocker-against-several-lethal-attackers.md).
