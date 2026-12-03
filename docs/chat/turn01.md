---
agent: Claude Opus 5.5 (Claude Code)
reviewed: fcb2037
stance: revise
---

Matt's observation holds in the catalog. Every frame designed around a rigid fork that states or implies a suspension correction lands at 20–30% sag. The catalog places 100–120 mm forks at 15–20% seated sag. I drafted an outcome that keeps the seated sag and names the makers' convention separately, since they answer different questions.

What I checked:

- **Source records for every frame** in `internal/catalog/frame_*.md`, for rigid lengths, suspension limits, and charts drawn "at sag." The quotes in `OUTCOME.md` are verbatim from those records. I computed implied sag against the catalog's static fork lengths in `internal/catalog/forks.go`.
- **The catalog's sag model.** `parts.ForkTravel.SeatedSagPct` fixes 15/15/20/25% by class, and `docs/DESIGN.md` says fitting never chooses sag. Matt's measured SID on the Fenrir is 14.5% seated (`forks.go`, `sidD1_110Fenrir`).
- **Fork-maker setup guidance**, from secondary sources only. RockShox measures sag in the normal riding position and gives a starting target around 20%. The common range cited across Fox, RockShox, Marzocchi and SR Suntour is 15–20%, and seated measurement reads lower ([BikeRadar](https://www.bikeradar.com/advice/workshop/how-to-set-your-suspension-sag), [Bikerumor](https://bikerumor.com/2014/07/24/suspension-setup-series-1-set-your-sag-properly/), [Mondraker setup guide](https://cdn.mondraker.com/storage/resources/product_group/file/68b5a937b72c7407973662-podium-rr-2026-suspension-setup-guide.pdf)). The 20–25% "suspension corrected" convention shows up mostly in forum posts ([Bike Forums](https://www.bikeforums.net/general-cycling-discussion/687623-suspension-corrected-forks.html)). The catalog's makers are the stronger evidence for it.

Assumptions and limits:

- Implied sag uses one representative static length per travel class. A maker designing around a shorter or longer fork would shift the figure by a few points.
- A maximum length such as the Fargo's 511 mm is a strength limit, not a design length, so I report both readings.
- I found no dated evidence for the era explanation (older forks ran 20–30% sag, newer ones less). It is consistent with current guidance but untested.
- I did no new market survey beyond the catalog's own frames. A wider survey could confirm the 20–30% band but is unlikely to change the recommendation.

## Questions for Matt

### 1. Keep seated class sag

Should suspension forks stay at 15/15/20/25% seated sag in fitting, rather than moving toward makers' 20–30% correction sag?

I recommend keeping it. The score models a seated rider, and your 14.5% measurement matches the 100–110 mm class value. Moving to correction sag would drop every suspension front 5–15 mm in fit. Doing that per frame would make the same fork sit differently on different bikes, which is the crazy-pairing risk you named.

<!-- Your response here. -->

Yes.

### 2. Flag unusual correction sag

When a frame's stated rigid length and supported travel imply a sag outside about 20–30%, should a catalog test fail (forcing a ruling in the source record), or should ingestion just note it?

I recommend noting it during ingestion and asking you when it falls outside the band, under the existing ambiguity rule. A test needs a recorded correction for every frame first, and several frames (Seven, Turner, Tumbleweed) have none. Choosing a test now means backfilling those records before it can pass.

<!-- Your response here. -->

Yes.

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->
