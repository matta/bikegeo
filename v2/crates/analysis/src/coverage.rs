use bikegeo_core::{CockpitReach, Deg, Heading, Mm, Vector, World};

// TODO(docs/V2_CHARTER.md): Provisional v1 parity helper carried over from the pre-tree spike
// (currently called only by the v1 oracle parity test). Replace with a standalone,
// grid-parameterized Layer-3 coverage API without v1 naming or hardcoded grid bounds, or move it
// into the parity test once Layer-3 coverage is designed.
/// Evaluates v1's 651-point hand neighborhood around `brp_offset`:
/// `21` distances (`nominal_distance + [-10..=+10] mm`) × `31` elevation angles
/// (`nominal_elevation + [-1.0°..=+2.0°]` in `0.1°` steps).
#[must_use]
pub fn count_passing_hands_in_v1_neighborhood(
    cockpit: &CockpitReach,
    brp_offset: Vector<World>,
    nominal_distance: Mm,
    nominal_elevation: Deg,
) -> usize {
    let mut passing = 0;
    for d_mm in -10..=10 {
        let Ok(d_offset) = Mm::try_new(f64::from(d_mm)) else {
            continue;
        };
        let Ok(dist) = nominal_distance.checked_add(d_offset) else {
            continue;
        };
        for tenth in -10..=20 {
            let Ok(a_offset) = Deg::try_new(f64::from(tenth) / 10.0) else {
                continue;
            };
            let Ok(elev_deg) = nominal_elevation.checked_add(a_offset) else {
                continue;
            };
            let elev = Heading::new(elev_deg);
            let grip_offset = brp_offset + Vector::along(elev, dist);
            if cockpit.hand_reachable(grip_offset) {
                passing += 1;
            }
        }
    }
    passing
}
