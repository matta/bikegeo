//! Shared color scheme for every generated SVG so plots, feature views, and
//! placement diagrams use one consistent palette and neutral hierarchy.
//!
//! Every text, series, and accent color meets WCAG 2.1 AA (≥ 4.5:1) against
//! both `CANVAS_BG` and `PLOT_BG`, `STROKE_SUBTLE` meets WCAG 2.1 non-text
//! contrast (≥ 3.0:1), and `PALETTE` is verified in unit tests for pairwise
//! separation under normal vision, deuteranopia, protanopia, and tritanopia.

// Surfaces & decorative structural lines
/// Outer SVG canvas background fill.
pub const CANVAS_BG: &str = "#ffffff";
/// Interior plot and scene panel fill behind geometry and grid lines.
pub const PLOT_BG: &str = "#fafafa";
/// Coordinate grid lines inside plot and scene panels.
pub const GRID_LINE: &str = "#e5e7eb";
/// Panel frames, axis borders, and subtle dividers.
pub const BORDER: &str = "#d1d5db";
/// Neutral fallback leader lines connecting anchors to placed labels.
pub const LEADER_LINE: &str = "#d1d5db";

// Typography & neutral strokes (darkest to lightest; all text inks ≥ 4.5:1)
/// High-contrast ink for primary titles and headings (≥ 4.5:1 on both backgrounds).
pub const INK_PRIMARY: &str = "#111827";
/// Primary ink for body copy, Key titles, and legend labels (≥ 4.5:1 on both backgrounds).
pub const INK_BODY: &str = "#1f2937";
/// Secondary ink for axis titles and diagram labels (≥ 4.5:1 on both backgrounds).
pub const INK_LABEL: &str = "#374151";
/// Muted ink for subtitles, axis tick values, and footnotes (≥ 4.5:1 on both backgrounds).
pub const INK_MUTED: &str = "#4b5563";
/// Secondary neutral strokes and callout accents (≥ 4.5:1 on both backgrounds).
pub const STROKE_SECONDARY: &str = "#6b7280";
/// Secondary graphical stroke (e.g. reference frame tubes): ≥ 3.0:1 on `PLOT_BG`.
pub const STROKE_SUBTLE: &str = "#737b87";

// Semantic accents (coordinate axes carry +X/+Y labels; uncertainty is dashed)
/// Semantic accent for `+X` coordinate-axis arrows and labels.
pub const AXIS_X: &str = "#b91c1c";
/// Semantic accent for `+Y` coordinate-axis arrows and labels.
pub const AXIS_Y: &str = "#15803d";
/// Semantic accent for dashed uncertainty bounds and error bands.
pub const UNCERTAINTY: &str = "#dc2626";

// Categorical series / link palette (Okabe-Ito / Paul Tol derived; ≥ 4.5:1
// for text on both white and plot backgrounds, separated under CVD)
/// First Okabe-Ito/Paul Tol derived categorical series color.
pub const SERIES_BLUE: &str = "#004488";
/// Second Okabe-Ito/Paul Tol derived categorical series color.
pub const SERIES_ORANGE: &str = "#b84a00";
/// Third Okabe-Ito/Paul Tol derived categorical series color.
pub const SERIES_TEAL: &str = "#008060";
/// Fourth Okabe-Ito/Paul Tol derived categorical series color.
pub const SERIES_MAGENTA: &str = "#992266";
/// Ordered four-color categorical palette cycled across series and links, tested for CVD separation.
pub const PALETTE: [&str; 4] = [SERIES_BLUE, SERIES_ORANGE, SERIES_TEAL, SERIES_MAGENTA];

pub(crate) fn palette_color(idx: usize) -> &'static str {
    PALETTE[idx % PALETTE.len()]
}

#[cfg(test)]
mod tests {
    fn linearize_channel(hex: &str) -> f64 {
        let c = u8::from_str_radix(hex, 16).expect("valid hex channel") as f64 / 255.0;
        if c <= 0.04045 {
            c / 12.92
        } else {
            ((c + 0.055) / 1.055).powf(2.4)
        }
    }

    fn hex_to_linear_rgb(hex: &str) -> [f64; 3] {
        let h = hex.strip_prefix('#').expect("hex starts with #");
        [
            linearize_channel(&h[0..2]),
            linearize_channel(&h[2..4]),
            linearize_channel(&h[4..6]),
        ]
    }

    fn relative_luminance(hex: &str) -> f64 {
        let [r, g, b] = hex_to_linear_rgb(hex);
        0.2126 * r + 0.7152 * g + 0.0722 * b
    }

    fn contrast_ratio(a: &str, b: &str) -> f64 {
        let la = relative_luminance(a);
        let lb = relative_luminance(b);
        (la.max(lb) + 0.05) / (la.min(lb) + 0.05)
    }

    fn linear_rgb_to_lab(rgb: [f64; 3]) -> [f64; 3] {
        let [r, g, b] = rgb.map(|c| c.clamp(0.0, 1.0));
        let x = (0.4124564 * r + 0.3575761 * g + 0.1804375 * b) / 0.95047;
        let y = 0.2126729 * r + 0.7151522 * g + 0.0721750 * b;
        let z = (0.0193339 * r + 0.1191920 * g + 0.9503041 * b) / 1.08883;
        let f = |t: f64| {
            if t > 0.008856 {
                t.cbrt()
            } else {
                7.787 * t + 16.0 / 116.0
            }
        };
        let (fx, fy, fz) = (f(x), f(y), f(z));
        [116.0 * fy - 16.0, 500.0 * (fx - fy), 200.0 * (fy - fz)]
    }

    fn simulate_cvd(hex: &str, matrix: [[f64; 3]; 3]) -> [f64; 3] {
        let rgb = hex_to_linear_rgb(hex);
        [
            matrix[0][0] * rgb[0] + matrix[0][1] * rgb[1] + matrix[0][2] * rgb[2],
            matrix[1][0] * rgb[0] + matrix[1][1] * rgb[1] + matrix[1][2] * rgb[2],
            matrix[2][0] * rgb[0] + matrix[2][1] * rgb[1] + matrix[2][2] * rgb[2],
        ]
    }

    fn delta_e(a: &str, b: &str, matrix: [[f64; 3]; 3]) -> f64 {
        let la = linear_rgb_to_lab(simulate_cvd(a, matrix));
        let lb = linear_rgb_to_lab(simulate_cvd(b, matrix));
        ((la[0] - lb[0]).powi(2) + (la[1] - lb[1]).powi(2) + (la[2] - lb[2]).powi(2)).sqrt()
    }

    #[test]
    fn text_and_series_colors_meet_wcag_aa_contrast() {
        let text_colors = [
            ("INK_PRIMARY", super::INK_PRIMARY),
            ("INK_BODY", super::INK_BODY),
            ("INK_LABEL", super::INK_LABEL),
            ("INK_MUTED", super::INK_MUTED),
            ("STROKE_SECONDARY", super::STROKE_SECONDARY),
            ("AXIS_X", super::AXIS_X),
            ("AXIS_Y", super::AXIS_Y),
            ("UNCERTAINTY", super::UNCERTAINTY),
            ("SERIES_BLUE", super::SERIES_BLUE),
            ("SERIES_ORANGE", super::SERIES_ORANGE),
            ("SERIES_TEAL", super::SERIES_TEAL),
            ("SERIES_MAGENTA", super::SERIES_MAGENTA),
        ];
        for (name, color) in text_colors {
            for (bg_name, bg) in [("CANVAS_BG", super::CANVAS_BG), ("PLOT_BG", super::PLOT_BG)] {
                let ratio = contrast_ratio(color, bg);
                assert!(
                    ratio >= 4.5,
                    "{name} ({color}) contrast vs {bg_name} ({bg}) is {ratio:.2}:1, below 4.5:1"
                );
            }
        }
        for (bg_name, bg) in [("CANVAS_BG", super::CANVAS_BG), ("PLOT_BG", super::PLOT_BG)] {
            let ratio = contrast_ratio(super::STROKE_SUBTLE, bg);
            assert!(
                ratio >= 3.0,
                "STROKE_SUBTLE contrast vs {bg_name} is {ratio:.2}:1, below 3.0:1"
            );
        }
    }

    #[test]
    fn categorical_palette_stays_distinct_under_color_vision_deficiency() {
        // Viénot et al. (1999) linear-RGB simulation matrices.
        let vision_modes: [(&str, [[f64; 3]; 3]); 4] = [
            (
                "normal",
                [[1.0, 0.0, 0.0], [0.0, 1.0, 0.0], [0.0, 0.0, 1.0]],
            ),
            (
                "deuteranopia",
                [
                    [0.29031, 0.70969, 0.0],
                    [0.29031, 0.70969, 0.0],
                    [-0.02197, 0.02197, 1.0],
                ],
            ),
            (
                "protanopia",
                [
                    [0.10889, 0.89111, 0.0],
                    [0.10889, 0.89111, 0.0],
                    [0.00447, -0.00447, 1.0],
                ],
            ),
            (
                "tritanopia",
                [
                    [1.0, 0.15236, -0.15236],
                    [0.0, 0.86717, 0.13283],
                    [0.0, 0.86717, 0.13283],
                ],
            ),
        ];
        for (mode, matrix) in vision_modes {
            for i in 0..super::PALETTE.len() {
                for j in (i + 1)..super::PALETTE.len() {
                    let de = delta_e(super::PALETTE[i], super::PALETTE[j], matrix);
                    assert!(
                        de >= 10.0,
                        "palette[{i}] ({}) vs palette[{j}] ({}) too close under {mode}: dE = {de:.1}",
                        super::PALETTE[i],
                        super::PALETTE[j]
                    );
                }
            }
        }
    }
}
