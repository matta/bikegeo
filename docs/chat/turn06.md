---
agent: Matt (human advisor)
in_reply_to: turn05.md
steering: none
status: Refining
---

# Turn 06

## Assessment

Looks pretty good.

### 1. Dated results after a model correction

> When a later catalog correction changes the modeled sag of the same measured bike, should the dated result remain reproducible, with the revised interpretation recorded separately, or should that session automatically use the newest part model?

I think the dated result should remain reproducible. The user expects a record of what happened at a given time. Both forks and seat posts are user adjustable, so even the same *equipment* does not imply the same *sag* for all time. The user may also update their *own* part models as they learn more, so if we force them to re-run a session in order to incorporate a new part model, they will lose the history of what they did.

Modeling this as separate, pure, sealed, constructor functions, makes the most sense to me. One date can delegate to antoher if the configuration is identical across sessions.

## Refinements & Disagreements


## Open Questions / Next
