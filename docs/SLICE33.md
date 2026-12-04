# Slice 33: Catalog framing for comparing the Seven

Status: Planned 2026-12-04
Implementer: Medium — specified catalog and compatibility changes across several files; no geometry or scoring math.
Review: required — two new eligibility rules change which builds every page and CLI command offers.

## Goal

Record the lasting catalog facts every Seven comparison depends on, so the `bikegeo coverage` slice that follows needs no workarounds. These are the roadmap's "Catalog framing" items in [DESIGN.md](DESIGN.md#2-active-roadmap).

## Matt's choices (settled 2026-12-04)

- **Maker's frames only.** A frame maker's own rigid fork is offered only on that maker's frames. One rule covers all three rulings: the Surly Krampus fork, the Sklar steel fork and the Salsa Firestarter Deluxe.
- **Rulings apart from frame limits.** A frame gets a separate travel cap for Matt's rulings, applied on top of `ForkLimits`. The PBJ keeps Sklar's 120 mm in `ForkLimits` and gets a 110 mm ruled cap.
- **The 100 mm conversion's sag is the class's 15%,** plus a 20% entry.
- **`sid_d1_110_fenrir` stays at the class's 15%.** Today's 16 mm becomes a separate entry.

**Veto point: the Seven Rev 2's 100 mm stays in `ForkLimits`.** Matt's answer moved it to the ruled cap. Two reasons keep it in `ForkLimits`. First, it stands in for Seven's unknown frame limit until Seven answers; it is not a preference about forks the frame accepts. Second, `ForkLimits` reads a travel of 0 as "takes no suspension", so moving the cap would need a new "unpublished" state there. The source record will say the figure is Matt's ruling, pending Seven.

## Meanings and proposed names

- **Frame maker of a fork:** the frame maker that sells the fork for its own frames. When it is set, only that maker's frames offer the fork, whatever rigid class their listed forks unlock. Proposed field: `Fork.FrameMaker`, compared with `Frame.Manufacturer`. Empty means the fork goes on any frame its class, steerer and limits allow.
- **Ruled travel cap:** the longest suspension travel Matt will consider on a frame. It is lower than what the frame accepts, and leaves `ForkLimits` unchanged. Proposed field: `Frame.RuledMaxTravelMm`, where 0 means no ruling.
- **Fork entry's own sag:** the seated sag a fork entry is placed at. It replaces its travel class's sag. Proposed field: `Fork.SeatedSagPct`, where 0 means the class's sag. A method `Fork.SeatedSagPct()` returns the effective value, and every caller that reads `Travel.SeatedSagPct()` for a catalog fork switches to it. Rigid forks must leave it 0. Each sag is a separate `Fork` entry with its own ID, so two sags can never share a variant ID. `TestForks` already checks that IDs are unique.

## Laws and rules relied on

- **Compatibility:** `Frame.CompatibleForks` and `Frame.ForkOptions` in `internal/catalog/frame.go` decide which forks a frame offers. Both new rules filter there, so `/bike`, `/compare` and both CLI commands follow from one place.
- **Rated length:** `ForkVariant.ratedA2cMm` checks frame limits against the published length when a specimen is measured. The 100 mm conversion carries RockShox's published 511 mm, so the Cutthroat's 506 mm maximum rejects it.
- **Sag:** `parts.SuspensionFork` places the fork at the sag it is given. Today the class's sag comes from `ForkTravel.SeatedSagPct`.

## Commits

1. **Delete Seven Custom Revision 1.**
   - Remove `frame_seven_custom.go`, its source record, and its registration. Update the frame-count pins and the `/compare` test fixture that uses it.
   - Move `sevenSeatTubeTopOffsetMm`, which Rev 2 and the 926d/926f still use, into a file that keeps it.
   - Rev 2's source record cites Revision 1 for the 631 mm stack and the 11 mm cup hypothesis. Rewrite those as facts of Rev 2's own record, keeping the archived Revision 1 drawing and the legacy note section as their sources.
2. **Offer a maker's own rigid fork only on that maker's frames.**
   - Add `Fork.FrameMaker` and filter by it in `CompatibleForks`.
   - Set it on `surly_krampus_483` (Surly), `sklar_steel_485` (Sklar) and `firestarter_deluxe_483` (Salsa).
   - Record each ruling and Matt's reason in `forks_rigid.md`. For the Firestarter, the reason is that he would never buy one that didn't come with a frame; the ENVE Mountain Boost covers other frames.
3. **Add a ruled travel cap and rule 120 mm out on the PBJ.**
   - Add `Frame.RuledMaxTravelMm` and filter by it in `CompatibleForks` and `ForkOptions`. Set the PBJ to 110.
   - Record the ruling in the PBJ source record, and update the PBJ line under Fork limits in [compare-fork-options.md](compare-fork-options.md#fork-limits).
4. **Let a fork entry carry its own sag.**
   - Add the field and method, and route `compare`'s fork builder and `/bike`'s default `sag` through the method.
   - Behavior-neutral: no catalog entry sets the field yet.
5. **Add Matt's SID at today's 16 mm and at 20%.**
   - New entries `sid_d1_110_fenrir_sag16mm` and `sid_d1_110_fenrir_sag20`, measured like `sid_d1_110_fenrir`.
   - Read the 16 mm from the measurement session; export it there if needed, so it stays written once.
   - Update the fork-count pins and `fork_rockshox_sid.md`, following the [ingest-fork](../.agents/skills/ingest-fork/SKILL.md) skill.
6. **Add Matt's SID converted to 100 mm.**
   - New entries `sid_d1_100_fenrir` (class 15%) and `sid_d1_100_fenrir_sag20`.
   - Static length is the measured 514.5 mm less RockShox's published 10 mm difference between the 110 mm and 100 mm D1 (521 mm and 511 mm), and `PublishedA2cMm` is 511.
   - Record the derivation in `fork_rockshox_sid.md` as derived, not measured. Update the pins.

Each commit passes `make pre-commit`. Where a ranking pin changes, the commit message says why.

## Tests

- **Maker's frames:**
  - The Krampus fork is offered on the Krampus, and not on the 926d, where it appeared before.
  - The Sklar fork is offered on the PBJ only.
  - The Firestarter is offered on the Cutthroat and Fargo, and on no other frame.
  - A fork with no frame maker still crosses frames by class (the ENVE Mountain Boost on the Krampus).
- **Ruled cap:**
  - No PBJ option has more than 110 mm travel, and its 100 mm and 110 mm options remain.
  - The PBJ's `ForkLimits` still say 120.
  - Requesting `fork=fox34_120` on the PBJ is rejected as an unknown fork.
- **Own sag:**
  - The two 110 mm entries place at 16 mm and 22 mm of compression: dynamic A2C 498.5 and 492.5 mm through `bikegeo bike` ranked builds and the `/compare` row.
  - The 100 mm entries read 489.5 mm (15%) and 484.5 mm (20%).
  - A rigid fork with a sag set is rejected by the catalog's structure test.
  - The `/bike` `sag` default for a fork with its own sag is that sag.
- **100 mm conversion:**
  - Offered on the Seven Rev 2 and the Krampus; not on the Cutthroat (rated 511 mm against its 506 mm maximum).
  - Not offered on any frame that lists no 100 mm fork.

## Out of scope

- **`bikegeo coverage`:** the next slice.
- **Maker-only for the Sunliner and ECR forks.** Matt ruled on three forks; those two already reach no other frame, because no other frame unlocks their classes.
- **Seven's answer on Rev 2 suspension:** the 100 mm limit stands until then.
- **The ruled cap on other frames:** no other travel ruling is pending.
