//! Typed SVG XML writer with structured attribute formatting, product types,
//! indentation, and XML escaping.

use std::fmt::Write;

use crate::colors;
use crate::label_layout::{PxPoint, PxRect};
use crate::style::{StrokeStyle, TextStyle};

const SWATCH_ELLIPSE_RX: &str = "7";
const SWATCH_ELLIPSE_RY: &str = "4";

/// Two-dimensional pixel extent `(width, height)`.
#[derive(Copy, Clone, Debug, PartialEq)]
pub(crate) struct PxSize {
    pub width: f64,
    pub height: f64,
}

impl PxSize {
    pub const fn new(width: f64, height: f64) -> Self {
        Self { width, height }
    }
}

/// Color and opacity pair for SVG `fill` + optional `fill-opacity` emission.
#[derive(Copy, Clone, Debug, PartialEq)]
pub(crate) struct Fill {
    pub color: &'static str,
    pub opacity: f64,
}

impl Fill {
    pub const fn solid(color: &'static str) -> Self {
        Self {
            color,
            opacity: 1.0,
        }
    }

    pub const fn new(color: &'static str, opacity: f64) -> Self {
        Self { color, opacity }
    }
}

#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub(crate) enum TextAnchor {
    Start,
    Middle,
    End,
}

impl TextAnchor {
    fn as_attr(self) -> Option<&'static str> {
        match self {
            Self::Start => None,
            Self::Middle => Some("middle"),
            Self::End => Some("end"),
        }
    }
}

pub(crate) fn escape_xml(s: &str) -> String {
    let mut out = String::with_capacity(s.len());
    for ch in s.chars() {
        match ch {
            '&' => out.push_str("&amp;"),
            '<' => out.push_str("&lt;"),
            '>' => out.push_str("&gt;"),
            '"' => out.push_str("&quot;"),
            '\'' => out.push_str("&apos;"),
            _ => out.push(ch),
        }
    }
    out
}

fn push_stroke_attrs(out: &mut String, stroke: StrokeStyle) {
    let _ = write!(
        out,
        r##" stroke="{}" stroke-width="{:.2}""##,
        stroke.color, stroke.width
    );
    if stroke.opacity < 0.999 {
        let _ = write!(out, r##" stroke-opacity="{:.2}""##, stroke.opacity);
    }
    if let Some(dash) = stroke.dash {
        let _ = write!(out, r##" stroke-dasharray="{dash}""##);
    }
}

fn push_fill_attrs(out: &mut String, fill: Option<Fill>) {
    match fill {
        None => out.push_str(r##" fill="none""##),
        Some(f) => {
            let _ = write!(out, r##" fill="{}""##, f.color);
            if f.opacity < 0.999 {
                let _ = write!(out, r##" fill-opacity="{:.2}""##, f.opacity);
            }
        }
    }
}

/// Deterministic, self-contained SVG XML document builder.
pub(crate) struct SvgWriter {
    buf: String,
    indent: usize,
}

impl SvgWriter {
    pub fn new(size: PxSize) -> Self {
        let width = size.width;
        let height = size.height;
        let mut buf = String::with_capacity(12_288);
        let _ = writeln!(
            buf,
            r##"<svg xmlns="http://www.w3.org/2000/svg" width="{width}" height="{height}" viewBox="0 0 {width} {height}" font-family="ui-sans-serif, system-ui, -apple-system, sans-serif">"##
        );
        let _ = writeln!(
            buf,
            r##"  <rect width="{width}" height="{height}" fill="{}"/>"##,
            colors::CANVAS_BG
        );
        Self { buf, indent: 1 }
    }

    /// Creates an unframed fragment writer for isolated SVG primitive tests.
    #[cfg(test)]
    pub fn fragment() -> Self {
        Self {
            buf: String::new(),
            indent: 1,
        }
    }

    pub fn finish(mut self) -> String {
        let _ = writeln!(self.buf, "</svg>");
        self.buf
    }

    #[cfg(test)]
    pub fn into_string(self) -> String {
        self.buf
    }

    fn write_indent(&mut self) {
        for _ in 0..self.indent {
            self.buf.push_str("  ");
        }
    }

    pub fn defs(&mut self, build: impl FnOnce(&mut Self)) {
        self.write_indent();
        let _ = writeln!(self.buf, "<defs>");
        self.indent += 1;
        build(self);
        self.indent -= 1;
        self.write_indent();
        let _ = writeln!(self.buf, "</defs>");
    }

    pub fn clip_rect(&mut self, id: &str, rect: PxRect) {
        self.write_indent();
        let _ = writeln!(
            self.buf,
            r##"<clipPath id="{}"><rect x="{:.2}" y="{:.2}" width="{:.2}" height="{:.2}"/></clipPath>"##,
            escape_xml(id),
            rect.left,
            rect.top,
            rect.width(),
            rect.height()
        );
    }

    pub fn clipped_group(&mut self, clip_id: &str, build: impl FnOnce(&mut Self)) {
        self.write_indent();
        let _ = writeln!(
            self.buf,
            r##"<g clip-path="url(#{})">"##,
            escape_xml(clip_id)
        );
        self.indent += 1;
        build(self);
        self.indent -= 1;
        self.write_indent();
        let _ = writeln!(self.buf, "</g>");
    }

    pub fn rect(
        &mut self,
        rect: PxRect,
        fill: Option<Fill>,
        stroke: Option<StrokeStyle>,
        rx: Option<f64>,
    ) {
        self.write_indent();
        let _ = write!(
            self.buf,
            r##"<rect x="{:.2}" y="{:.2}" width="{:.2}" height="{:.2}""##,
            rect.left,
            rect.top,
            rect.width(),
            rect.height()
        );
        if let Some(radius) = rx {
            let _ = write!(self.buf, r##" rx="{radius:.2}""##);
        }
        push_fill_attrs(&mut self.buf, fill);
        if let Some(st) = stroke
            && st.width > 0.0
        {
            push_stroke_attrs(&mut self.buf, st);
        }
        self.buf.push_str("/>\n");
    }

    pub fn line(&mut self, a: PxPoint, b: PxPoint, stroke: StrokeStyle, round_cap: bool) {
        if stroke.width <= 0.0 {
            return;
        }
        self.write_indent();
        let _ = write!(
            self.buf,
            r##"<line x1="{:.2}" y1="{:.2}" x2="{:.2}" y2="{:.2}""##,
            a.x, a.y, b.x, b.y
        );
        push_stroke_attrs(&mut self.buf, stroke);
        if round_cap {
            self.buf.push_str(r##" stroke-linecap="round""##);
        }
        self.buf.push_str("/>\n");
    }

    pub fn polyline(&mut self, points: &[PxPoint], stroke: StrokeStyle, rounded: bool) {
        if points.len() < 2 || stroke.width <= 0.0 {
            return;
        }
        self.write_indent();
        self.buf.push_str(r##"<polyline points=""##);
        for (idx, pt) in points.iter().enumerate() {
            if idx > 0 {
                self.buf.push(' ');
            }
            let _ = write!(self.buf, "{:.2},{:.2}", pt.x, pt.y);
        }
        self.buf.push_str(r##"" fill="none""##);
        push_stroke_attrs(&mut self.buf, stroke);
        if rounded {
            self.buf
                .push_str(r##" stroke-linecap="round" stroke-linejoin="round""##);
        }
        self.buf.push_str("/>\n");
    }

    pub fn polygon(
        &mut self,
        points: &[PxPoint],
        fill: Fill,
        stroke: Option<StrokeStyle>,
        round_join: bool,
    ) {
        if points.len() < 3 {
            return;
        }
        self.write_indent();
        self.buf.push_str(r##"<polygon points=""##);
        for (idx, pt) in points.iter().enumerate() {
            if idx > 0 {
                self.buf.push(' ');
            }
            let _ = write!(self.buf, "{:.2},{:.2}", pt.x, pt.y);
        }
        self.buf.push('"');
        push_fill_attrs(&mut self.buf, Some(fill));
        if let Some(st) = stroke
            && st.width > 0.0
        {
            push_stroke_attrs(&mut self.buf, st);
            if round_join {
                self.buf.push_str(r##" stroke-linejoin="round""##);
            }
        }
        self.buf.push_str("/>\n");
    }

    pub fn circle(
        &mut self,
        center: PxPoint,
        radius: f64,
        fill: Option<Fill>,
        stroke: Option<StrokeStyle>,
    ) {
        self.write_indent();
        let _ = write!(
            self.buf,
            r##"<circle cx="{:.2}" cy="{:.2}" r="{radius:.2}""##,
            center.x, center.y
        );
        push_fill_attrs(&mut self.buf, fill);
        if let Some(st) = stroke
            && st.width > 0.0
        {
            push_stroke_attrs(&mut self.buf, st);
        }
        self.buf.push_str("/>\n");
    }

    pub fn ellipse(
        &mut self,
        center: PxPoint,
        rx: f64,
        ry: f64,
        rot_deg: f64,
        fill: Option<Fill>,
        stroke: StrokeStyle,
    ) {
        self.write_indent();
        let _ = write!(
            self.buf,
            r##"<ellipse cx="{:.2}" cy="{:.2}" rx="{rx:.2}" ry="{ry:.2}""##,
            center.x, center.y
        );
        if rot_deg.abs() > 1e-6 {
            let _ = write!(
                self.buf,
                r##" transform="rotate({rot_deg:.2} {:.2} {:.2})""##,
                center.x, center.y
            );
        }
        push_fill_attrs(&mut self.buf, fill);
        if stroke.width > 0.0 {
            push_stroke_attrs(&mut self.buf, stroke);
        }
        self.buf.push_str("/>\n");
    }

    /// Emits a compact legend-swatch ellipse with integer `rx="7" ry="4"` dimensions.
    pub fn swatch_ellipse(&mut self, center: PxPoint, fill: Option<Fill>, stroke: StrokeStyle) {
        self.write_indent();
        let _ = write!(
            self.buf,
            r##"<ellipse cx="{:.2}" cy="{:.2}" rx="{SWATCH_ELLIPSE_RX}" ry="{SWATCH_ELLIPSE_RY}""##,
            center.x, center.y
        );
        push_fill_attrs(&mut self.buf, fill);
        if stroke.width > 0.0 {
            push_stroke_attrs(&mut self.buf, stroke);
        }
        self.buf.push_str("/>\n");
    }

    pub fn arc_path(
        &mut self,
        start: PxPoint,
        end: PxPoint,
        radius: f64,
        large_arc: bool,
        sweep_flag: bool,
        stroke: StrokeStyle,
    ) {
        if stroke.width <= 0.0 {
            return;
        }
        self.write_indent();
        let large_bit = u8::from(large_arc);
        let sweep_bit = u8::from(sweep_flag);
        let _ = write!(
            self.buf,
            r##"<path d="M {:.2} {:.2} A {radius:.2} {radius:.2} 0 {large_bit} {sweep_bit} {:.2} {:.2}" fill="none""##,
            start.x, start.y, end.x, end.y
        );
        push_stroke_attrs(&mut self.buf, stroke);
        self.buf.push_str(r##" stroke-linecap="round"/>"##);
        self.buf.push('\n');
    }

    pub fn text(
        &mut self,
        pos: PxPoint,
        content: &str,
        style: TextStyle,
        color: &str,
        anchor: TextAnchor,
    ) {
        self.write_text_inner(pos, None, content, style, color, anchor);
    }

    pub fn rotated_text(
        &mut self,
        pos: PxPoint,
        angle_deg: f64,
        content: &str,
        style: TextStyle,
        color: &str,
        anchor: TextAnchor,
    ) {
        self.write_text_inner(pos, Some(angle_deg), content, style, color, anchor);
    }

    fn write_text_inner(
        &mut self,
        pos: PxPoint,
        angle_deg: Option<f64>,
        content: &str,
        style: TextStyle,
        color: &str,
        anchor: TextAnchor,
    ) {
        self.write_indent();
        let _ = write!(self.buf, r##"<text x="{:.2}" y="{:.2}""##, pos.x, pos.y);
        if let Some(a) = anchor.as_attr() {
            let _ = write!(self.buf, r##" text-anchor="{a}""##);
        }
        let _ = write!(self.buf, r##" font-size="{}" "##, style.font_size);
        if let Some(weight) = style.weight {
            let _ = write!(self.buf, r##"font-weight="{weight}" "##);
        }
        let _ = write!(self.buf, r##"fill="{color}""##);
        if let Some(deg) = angle_deg {
            let _ = write!(
                self.buf,
                r##" transform="rotate({deg:.2} {:.2} {:.2})""##,
                pos.x, pos.y
            );
        }
        let _ = writeln!(self.buf, ">{}</text>", escape_xml(content));
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::style;

    #[test]
    fn writer_escapes_xml_formats_strokes_and_tracks_group_indentation() {
        let mut w = SvgWriter::new(PxSize::new(400.0, 200.0));
        w.defs(|w| {
            w.clip_rect(
                "main-clip",
                PxRect {
                    left: 10.0,
                    top: 20.0,
                    right: 110.0,
                    bottom: 120.0,
                },
            );
        });
        w.clipped_group("main-clip", |w| {
            w.line(
                PxPoint::new(0.0, 0.0),
                PxPoint::new(10.0, 20.0),
                StrokeStyle::solid(colors::SERIES_BLUE, 1.5)
                    .with_opacity(0.6)
                    .with_dash(Some("4 3")),
                true,
            );
            w.text(
                PxPoint::new(12.0, 24.0),
                "A & B < C > \"D\" 'E'",
                style::SUBTITLE,
                colors::INK_PRIMARY,
                TextAnchor::Middle,
            );
        });
        let svg = w.finish();

        assert!(svg.starts_with("<svg "));
        assert!(svg.trim_end().ends_with("</svg>"));
        assert!(svg.contains("  <defs>\n    <clipPath id=\"main-clip\">"));
        assert!(svg.contains("  <g clip-path=\"url(#main-clip)\">\n    <line "));
        assert!(svg.contains(
            r##"stroke="#004488" stroke-width="1.50" stroke-opacity="0.60" stroke-dasharray="4 3" stroke-linecap="round""##
        ));
        assert!(svg.contains("A &amp; B &lt; C &gt; &quot;D&quot; &apos;E&apos;"));

        let mut opaque = SvgWriter::fragment();
        opaque.line(
            PxPoint::new(0.0, 0.0),
            PxPoint::new(5.0, 5.0),
            StrokeStyle::solid(colors::INK_PRIMARY, 2.0),
            false,
        );
        let frag = opaque.into_string();
        assert!(frag.contains(r##"stroke="#111827" stroke-width="2.00"/>"##));
        assert!(!frag.contains("stroke-opacity"));
        assert!(!frag.contains("stroke-dasharray"));
    }

    #[test]
    fn writer_emits_all_primitive_shapes_and_text_transforms() {
        let mut w = SvgWriter::fragment();
        let rect = PxRect {
            left: 10.0,
            top: 20.0,
            right: 50.0,
            bottom: 40.0,
        };
        w.rect(
            rect,
            Some(Fill::new(colors::CANVAS_BG, 0.9)),
            Some(StrokeStyle::solid(colors::BORDER, 0.8)),
            Some(3.0),
        );
        w.polyline(
            &[PxPoint::new(0.0, 0.0), PxPoint::new(10.0, 15.0)],
            StrokeStyle::solid(colors::SERIES_BLUE, 2.0),
            false,
        );
        w.polygon(
            &[
                PxPoint::new(0.0, 0.0),
                PxPoint::new(20.0, 0.0),
                PxPoint::new(10.0, 10.0),
            ],
            Fill::new(colors::SERIES_ORANGE, 0.25),
            None,
            false,
        );
        w.circle(
            PxPoint::new(30.0, 30.0),
            5.0,
            None,
            Some(StrokeStyle::solid(colors::SERIES_TEAL, 1.5)),
        );
        w.ellipse(
            PxPoint::new(60.0, 60.0),
            12.0,
            6.0,
            0.0,
            Some(Fill::new(colors::INK_PRIMARY, 0.08)),
            StrokeStyle::solid(colors::INK_PRIMARY, 1.5),
        );
        w.swatch_ellipse(
            PxPoint::new(70.0, 70.0),
            None,
            StrokeStyle::solid(colors::UNCERTAINTY, 1.4),
        );
        w.arc_path(
            PxPoint::new(80.0, 80.0),
            PxPoint::new(90.0, 90.0),
            20.0,
            true,
            false,
            StrokeStyle::solid(colors::INK_PRIMARY, 1.5),
        );
        w.rotated_text(
            PxPoint::new(22.0, 100.0),
            -90.0,
            "Axis Y",
            style::AXIS_TITLE,
            colors::INK_LABEL,
            TextAnchor::End,
        );
        let frag = w.into_string();

        assert!(frag.contains(r##"rx="3.00" fill="#ffffff" fill-opacity="0.90""##));
        assert!(frag.contains(r##"<polyline points="0.00,0.00 10.00,15.00" fill="none""##));
        assert!(frag.contains(r##"<polygon points="0.00,0.00 20.00,0.00 10.00,10.00" fill="#b84a00" fill-opacity="0.25"/>"##));
        assert!(frag.contains(r##"<circle cx="30.00" cy="30.00" r="5.00" fill="none""##));
        assert!(frag.contains(r##"<ellipse cx="60.00" cy="60.00" rx="12.00" ry="6.00" fill="#111827" fill-opacity="0.08""##));
        assert!(!frag.contains("rotate(0.00"));
        assert!(frag.contains(r##"rx="7" ry="4" fill="none""##));
        assert!(frag.contains(r##"d="M 80.00 80.00 A 20.00 20.00 0 1 0 90.00 90.00""##));
        assert!(frag.contains(r##"text-anchor="end" font-size="12" font-weight="600" fill="#374151" transform="rotate(-90.00 22.00 100.00)">Axis Y</text>"##));
    }
}
