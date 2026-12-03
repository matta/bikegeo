# Suspension fork sag on frames designed around a rigid fork

**Question:** Does the tool need a sag-based rule, beyond seated class sag and each maker's stated limits, to decide which forks a frame tries or how they sit?

**Answer:** No. Makers' sag figures explain their charts, but they vary too much in intent to drive a general rule. Eligibility stays with each maker's stated limits plus the existing 10 mm rigid tolerance, and fit stays with seated class sag. Sag statements become recorded evidence. [Turn 04](turn04.md)

Several frame makers publish charts at 20–30% fork sag. A rigid fork and a supported suspension fork can also give deliberately different handling. Keep the catalog’s seated class sag for fit and record the maker’s chart assumptions separately.

## What the catalog's frames show

For a specified pair, subtracting rigid axle-to-crown length (A2C) from static suspension A2C and dividing by travel estimates the sag at which their lengths match. The catalog examples use 506 mm at 100 mm, 521 mm for the published 110 mm SID D1, 530–536 mm at 120 mm and 540.5–546 mm at 130 mm. [Catalog forks](../../internal/catalog/forks.go) · [Turn 01](turn01.md)

- **Salsa Fargo:** chart drawn on a 480 mm fork, stated as "an average 100mm fork at 20% sag." Rigid 483–486 mm against a 506 mm fork implies 20–23%; against the 511 mm maximum, 25–28%.
- **Salsa Cutthroat:** the chart uses a 483 mm rigid fork. A 100 mm fork at Salsa’s 506 mm maximum would match that length at 23%. Salsa gives a compatibility limit and leaves the design sag unspecified.
- **Binary Havok:** rigid 485 mm, "suspension corrected for 100mm": 21%.
- **Sklar PBJ:** rigid 485 mm, and "a 100mm fork will keep the PBJ geometry the same": 21%.
- **Esker Hayduke:** stated outright, "120mm suspension fork at 30% sag (495mm A-C)."
- **Binary Kinetik:** the maker suggests about 500 mm rigid and recommends 100 mm travel for the two smallest sizes. A catalog 100 mm SID matches 500 mm at 6%, while the 120 mm forks match it at 25–30%. The chart itself lists 512 mm. [Kinetik source record](../../internal/catalog/frame_binary_kinetik.md)
- **Revel El Jefe:** rigid “as close to 510mm as possible”, chart “measured at sag”, 120–130 mm. Catalog fork lengths imply about 17–28%, depending on the model.
- **Fairlight Holt 2:** charts drawn at 20% sag for 100, 110 and 120 mm.
- **Otso Fenrir:** 490 mm rigid (its geometry table prints 495 mm), "suspension-corrected for 120mm" on one Otso page and "100mm" on others. At 490 mm that's 34% or 16%, so Otso's claim doesn't settle anything.

The stand-in rule unlocks the 485 mm class at 100 mm travel and the 495 mm class at 110 and 120 mm. Individual variants in a rigid class have different lengths.

## How to read the pattern

- **Chart sag.** Nordest draws the Sardinha 3 at 20% of 100 mm and separately allows up to 120 mm travel. The chart percentage belongs to the stated reference fork. [Market examples](turn03.md)
- **Setup sag.** Fork setup guides specify a rider position. Matt measured 14.5% seated on the Fenrir. A chart percentage alone tells us neither the rider’s posture nor how deep the fork runs on a trail.
- **Matt’s explanation fits frames designed to match lengths.** Other makers intend a handling change. Surly describes the Wednesday as quicker with its rigid fork and slacker with suspension. [Manufacturer evidence](turn03.md)
- **Historical evidence.** FOX’s guidance for a 100 mm XC fork narrowed from 15–25% in 2008 to 15–20% in 2025. The two manuals document a change in recommended settings for those models. Actual rider setups across the market remain unknown. [FOX manuals](turn03.md)

## What the tool should do

- **Keep seated class sag (15/15/20/25%).** Matt agreed in [turn01.md](turn01.md#1-keep-seated-class-sag). The score models seated fit. A given fork keeps its class setting across frames.
- **Accept the offset it produces.** For example, the 506 mm SID at 15% of 100 mm has a dynamic A2C of 491 mm, 6 mm longer than a 485 mm rigid fork. The score uses the actual fork placement.
- **Name the correction convention in `docs/DESIGN.md`.** Explain the one-way eligibility rule and use a concrete length example. Frame limits still apply.
- **Record each maker's correction in source records.** During ingestion, note the stated rigid length, travel, and stated or implied sag. When the implied sag falls outside about 20–30%, ask Matt under the existing ambiguity rule and record his ruling. Matt chose this over a catalog test in [turn01.md](turn01.md#2-flag-unusual-correction-sag), since several frames have no recorded correction to test.
- **Replace the Deferred Follow-Up.** The fork-sag bullet added to `docs/DESIGN.md` in `3b3646a` should give way to the two notes above once adopted.

## Proposed wording

In `docs/DESIGN.md`, add a sub-bullet after `Travel130` under "Closed travel classes and seated class sag":

```markdown
  - A listed suspension travel can unlock a rigid stand-in class within the frame’s limits. For example, 100 mm travel unlocks the 485 mm class. Several makers use 20–30% sag for chart geometry. Fit uses seated class sag and the selected fork’s actual length.
```

In `docs/DESIGN.md`, delete the Deferred Follow-Up that begins "Assess suspension fork sag on frames designed around a rigid fork."

In both copies of `ingest-frame/SKILL.md` under `.agents/skills` and `.claude/skills`, append to “The frame specs” bullet:

```markdown
  Record the maker’s rigid A2C, reference suspension fork and stated chart sag when available. For a comparison using a catalog fork, name the variant and label the percentage as an estimate of matching length. Keep a maximum A2C or supported travel range as a compatibility limit. If an implied correction falls outside about 20–30%, ask Matt and record his ruling.
```

## Open issues

- `T04-1` (`awaiting Matt`): Drop the 20–30% implied-sag prompt from ingestion, which Matt approved in turn 01, and record sag statements only. See [turn04.md](turn04.md#1-drop-the-implied-sag-band).
