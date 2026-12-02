---
agent: Matt (human advisor)
in_reply_to: turn01.md
steering: none
status: Refining
---

# Turn 02

## Assessment

I have a positive reaction to most of turn01.md.

### 1. Pure orientation map (`SO(2)`)

> Does adding an orientation-only `Src → Dst` map (composable, invertible, extractable from `Transform` and `SlideJoint`, with `Vector.RotateInto` removed) match the mental model you want for vector/heading conversions when origins are unknown?

I like this idea; these are the kinds of safe facilities I expect; I want to express *intent* with the APIs and have them handle the correctness checking (which can be through the types, or run time checks).

### 2. Trust boundary mechanism

> Between (a) loud naming (such as `Unsafe...`) on leaf cross-system map constructors, (b) unexported per-package minting capabilities so external packages *cannot* anchor `parts.*Local` systems at compile time, or (c) both together, where is your appetite on strictness vs. simplicity?

I am favoring (c) -> both; the current state of incorrectness and unsafe-ness in the code base justifies the rigor, I think. I want code that *is* wrong to *look* wrong.

### 3. Domain boundaries (`NewHandlebar`, `TranslateLocal`)

> Do you like `parts.NewHandlebar` taking a `DynamicWorld` grip vector (so `HandlebarLocal` stays an internal concern of `parts`, and `DefaultHandlebar` only does Fenrir `StaticWorld → DynamicWorld`), and are you open to retiring `Pose.TranslateLocal(dx, dy)` so local 2D vectors can't be unpacked into raw floats on a world `Pose`?

This is two questions in one. As for NewHandlebar, the quesiton centers around what is modeled. The BRP and HB targets are measured values on physical bicycles, which may or may not differ between static (unridden) and dynamic (ridden, pitched). For practical reasons, they are measured on the static bicycle. For obvious reasons, bikes are matched to BRP and HB in their dynamic form (sagged). For this reason, a BRP and HB actually are actually a 5-tuple (BRP.x, BRP.y, HB.x, HB.y, dynamicPitchAngle). Why am I talking about this in relation to NewHandlebar? Perhaps this is a tangent, but I think of the handlebar vector similarly. It is measured in the physical world on a static bicycle, and it must be rotated about that *physical* static bicycle's rear axle according to the front fork's sag. So, a "handlebar" is actually modeled as a 3-tuple (dx, dy, dynamicPitchAngle). I believe, but am not certain, that both dynamicPitchAngleDeg I am talking about here are the same. Also, we can think of BRP and HB as two separate vectors, and model all three (BRP, HB, and HandlebarVector) similarly as a 2-tuple of (vector, dynamicPitchAngle).   So, we have a pattern here of static (as measured) vs. dynamic (as applied to a fit match) values. The API boundary here for NewHandlebar feels "dirty" or "unsafe" to me beause it isn't modeling these realities directly, so there is no place to attach a comment that explains these realities, and there is no natural way to express that the BRP, HB, and "handlebar" offsets are all the same thing, rotating in the same way, across the same to coordinate system. I would like to refine this proposal to take these into account. Now, as for pose.TranslateLocal I am open to retiring it.


## Refinements & Disagreements

<!-- Any edge cases, naming preferences, or constraints you want the next agent to account for. -->

## Open Questions / Next

I want more clarity on how we model "external measurements" in the Go code. These are likely to come from externally measured parts, and so they are at the boundary, so perhaps "unsafe", so strong and clear guardrails make some sense.