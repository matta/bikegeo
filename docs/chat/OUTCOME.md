# Suspension fork sag on frames designed around a rigid fork

Makers that design around a rigid fork assume about 20–30% sag when they call it "suspension corrected." The catalog places suspension forks at 15–20% seated sag. Both are reasonable: the maker's figure is a design convention for riding sag, and the catalog's is how a seated rider actually sits. Keep the catalog's seated class sag, and state the correction convention separately.

## What the catalog's frames show

Implied correction sag is the suspension fork's static length minus the rigid design length, divided by travel. Static lengths are the catalog's: 506 mm at 100 mm (`sid_100`), 521 mm at 110 mm, 530.5–536 mm at 120 mm, and about 541 mm at 130 mm. Evidence is in [turn01.md](turn01.md).

- **Salsa Fargo:** chart drawn on a 480 mm fork, stated as "an average 100mm fork at 20% sag." Rigid 483–486 mm against a 506 mm fork implies 20–23%; against the 511 mm maximum, 25–28%.
- **Salsa Cutthroat:** rigid 483 mm, suspension up to 506 mm at 100 mm: 23%.
- **Binary Havok:** rigid 485 mm, "suspension corrected for 100mm": 21%.
- **Sklar PBJ:** rigid 485 mm, and "a 100mm fork will keep the PBJ geometry the same": 21%.
- **Esker Hayduke:** stated outright, "120mm suspension fork at 30% sag (495mm A-C)."
- **Binary Kinetik:** rigid about 500 mm for 100–120 mm forks: about 26% at 120 mm.
- **Revel El Jefe:** rigid "as close to 510mm as possible", chart "measured at sag", 120–130 mm: 17–24%.
- **Fairlight Holt 2:** charts drawn at 20% sag for 100, 110 and 120 mm.
- **Otso Fenrir:** 490 mm rigid (its geometry table prints 495 mm), "suspension-corrected for 120mm" on one Otso page and "100mm" on others. At 490 mm that's 34% or 16%, so Otso's claim doesn't settle anything.

The catalog's own rigid stand-in rule already follows the makers' convention. 100 mm unlocks the 485 mm class (21%), while 110 and 120 mm unlock the 495 mm class (24% and 30%).

## How to read the pattern

- **Correction sag is a design convention, not a setup target.** Makers pick the rigid length for clearance and handling, then quote the sag at which a common fork matches it. A higher assumed sag lets them approve a standard 100 mm fork on a shorter rigid design.
- **It describes riding sag, not seated sag.** RockShox measures sag in the rider's normal riding position, and fork makers' setup range is about 15–20%. Seated sag runs lower, and Matt's SID measured 14.5% seated on the Fenrir. On the trail, with weight forward and the fork working, the front runs deeper than at static sag.
- **Matt's explanation fits.** If the rigid length equals the fork at 20–30%, the sagged geometry stays near the rigid design while trail riding instead of dropping below it.
- **The era explanation is plausible but unverified.** The catalog has no dated pairs to test whether older 100 mm forks ran 20–30% and newer ones less. Current fork-maker guidance (15–20%) is consistent with it.

## What the tool should do

- **Keep seated class sag (15/15/20/25%).** Matt agreed in [turn01.md](turn01.md#1-keep-seated-class-sag). It models the seated fit the score measures, and Matt's measurement supports it. Adopting each maker's correction sag would lower every suspension front by 5–15 mm, make sag depend on the frame, and invite odd pairings.
- **Accept the offset it produces.** In seated fit, a suspension fork sits above its rigid equivalent by roughly 6 mm at 100 mm, 10 mm at 110 mm, and 12 mm at 120 mm. The score already sees that height, which is the honest answer.
- **Name the correction convention in `docs/DESIGN.md`.** State that rigid stand-in classes follow makers' suspension-correction convention (about 20–30% riding sag), not seated class sag. This explains why a 100 mm fork and a 485 mm rigid fork are equivalent for eligibility but not for fit.
- **Record each maker's correction in source records.** During ingestion, note the stated rigid length, travel, and stated or implied sag. When the implied sag falls outside about 20–30%, ask Matt under the existing ambiguity rule and record his ruling. Matt chose this over a catalog test in [turn01.md](turn01.md#2-flag-unusual-correction-sag), since several frames have no recorded correction to test.
- **Replace the Deferred Follow-Up.** The fork-sag bullet added to `docs/DESIGN.md` in `3b3646a` should give way to the two notes above once adopted.

## Proposed wording

In `docs/DESIGN.md`, add a sub-bullet after `Travel130` under "Closed travel classes and seated class sag":

```markdown
  - Rigid stand-in classes follow makers' suspension-correction convention: a rigid fork about as long as a suspension fork at 20–30% riding sag. Seated class sag is lower, so in fit a suspension fork sits about 6–12 mm above its rigid stand-in. The two are equivalent for eligibility, not for fit.
```

In `docs/DESIGN.md`, delete the Deferred Follow-Up that begins "Assess suspension fork sag on frames designed around a rigid fork."

In `.claude/skills/ingest-frame/SKILL.md`, append to "The frame specs" bullet:

```markdown
  When the maker calls a rigid length suspension corrected, or pairs a rigid length with a supported travel, record the implied sag: the catalog's static A2C for that travel minus the rigid A2C, divided by travel. If it falls outside about 20–30%, ask Matt and record his ruling in the source record.
```
