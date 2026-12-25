# An activation waits for the bot's own permanent spell (#8350, S75)

The turn plan casts one card at a time. While its first permanent spell is on the
stack, the plan's next casts are sorcery-speed and aren't on offer. So an
instant-speed activation was weighed against nothing and taken, and it spent the
mana the next cast needed. In data99's games, Laurine, the Diversion's {2} goad
(sacrificing Thought Vessel) went in response to the bot's own Graywater's Fixer,
which stranded the plan's Captivating Crew and Misfortune Teller. Steelbane
Hydra's {2}{G} went in response to Rose Room Treasurer and stranded Alchemist's
Talent. Wolfwillow Haven's {4}{G} went in response to Squirrel Sovereign and
stranded Marrow-Gnawer.

With `Config.ActivationWaitsForOwnPermanent` on (`activation_own_permanent.go`),
some activations wait on the bot's own turn. The conditions are:

- every item on the stack is the bot's own;
- one of them is a permanent spell that targets nothing;
- the activation is of the bot's own permanent and costs mana.

A permanent spell does nothing as it resolves except enter. What it does on
entering is a trigger, which gives the bot priority again (CR 117.3b, CR 603.3).
So the same row is on offer once the spell resolves, priced beside the casts.

That is why this rule, unlike
[#7671](../bot-measurements/7671-weak-activations.md)'s, also holds a
row with a sacrifice cost or an opponent's target. Some rows are still not held:

- a row whose source the stack is about to remove;
- a row whose source, target or sacrificed permanent an item of the bot's
  targets;
- any row while an opponent's item is on the stack;
- any row under a permanent spell with a triggered row labelled by an ability
  word ("Coven: …"). Its "if" is checked as the permanent enters (CR 603.4), so
  the token or pump made in response may be what turns it on. Redemption Choir
  wants a third power on the battlefield before it resolves
  (`judged-400063c3-2033-s3`).

`BaselineConfig()` turns the switch off, and
`heuristic-without:ActivationWaitsForOwnPermanent` seats today's heuristic
without it.
[Measurement](../bot-measurements/8350-an-activation-waits-for-the-bots-own-permanent-spell.md).
