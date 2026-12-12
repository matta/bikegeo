//! Embedded static assets served by the web workbench.

/// Stylesheet for the localhost read-only HTML workbench.
#[cfg_attr(
    not(test),
    expect(
        dead_code,
        reason = "Served by the web workbench routes in the following commit."
    )
)]
pub(crate) const WORKBENCH_CSS: &str = include_str!("../assets/workbench.css");

/// Vendored HTMX client library used for progressive enhancement of GET links.
#[cfg_attr(
    not(test),
    expect(
        dead_code,
        reason = "Served by the web workbench routes in the following commit."
    )
)]
pub(crate) const HTMX_JS: &str = include_str!("../assets/htmx.min.js");

#[cfg(test)]
mod tests {
    use super::*;

    const MAX_WORKBENCH_PX: f64 = 3.0;

    fn is_ident_char(byte: u8) -> bool {
        byte.is_ascii_alphanumeric() || byte == b'_' || byte == b'-' || byte >= 0x80
    }

    fn skip_string_literal(bytes: &[u8], start: usize) -> Result<usize, String> {
        let quote = bytes[start];
        let mut idx = start + 1;
        while idx < bytes.len() {
            if bytes[idx] == b'\\' {
                idx = (idx + 2).min(bytes.len());
                continue;
            }
            if bytes[idx] == quote {
                return Ok(idx + 1);
            }
            idx += 1;
        }
        Err("unterminated CSS string literal".into())
    }

    fn strip_css_comments(css: &str) -> Result<String, String> {
        let bytes = css.as_bytes();
        let mut out = String::with_capacity(css.len());
        let mut idx = 0;
        while idx < bytes.len() {
            if bytes[idx] == b'"' || bytes[idx] == b'\'' {
                let end = skip_string_literal(bytes, idx)?;
                out.push_str(&css[idx..end]);
                idx = end;
                continue;
            }
            if idx + 1 < bytes.len() && bytes[idx] == b'/' && bytes[idx + 1] == b'*' {
                let Some(rel_end) = css[idx + 2..].find("*/") else {
                    return Err("unterminated CSS comment".into());
                };
                out.push(' ');
                idx = idx + 2 + rel_end + 2;
                continue;
            }
            let ch = css[idx..]
                .chars()
                .next()
                .ok_or_else(|| "invalid UTF-8 boundary".to_owned())?;
            out.push(ch);
            idx += ch.len_utf8();
        }
        Ok(out)
    }

    fn split_top_level(input: &str, delimiter: u8) -> Vec<&str> {
        let bytes = input.as_bytes();
        let mut parts = Vec::new();
        let mut start = 0;
        let mut idx = 0;
        let mut paren_depth = 0usize;
        let mut bracket_depth = 0usize;

        while idx < bytes.len() {
            match bytes[idx] {
                b'"' | b'\'' => {
                    idx = skip_string_literal(bytes, idx).unwrap_or(bytes.len());
                    continue;
                }
                b'(' => paren_depth += 1,
                b')' => paren_depth = paren_depth.saturating_sub(1),
                b'[' => bracket_depth += 1,
                b']' => bracket_depth = bracket_depth.saturating_sub(1),
                b if b == delimiter && paren_depth == 0 && bracket_depth == 0 => {
                    parts.push(&input[start..idx]);
                    start = idx + 1;
                }
                _ => {}
            }
            idx += 1;
        }
        parts.push(&input[start..]);
        parts
    }

    fn last_compound_selector(selector: &str) -> &str {
        let bytes = selector.as_bytes();
        let mut paren_depth = 0usize;
        let mut bracket_depth = 0usize;
        let mut last_split = 0usize;
        let mut idx = 0;

        while idx < bytes.len() {
            match bytes[idx] {
                b'"' | b'\'' => {
                    idx = skip_string_literal(bytes, idx).unwrap_or(bytes.len());
                    continue;
                }
                b'(' => paren_depth += 1,
                b')' => paren_depth = paren_depth.saturating_sub(1),
                b'[' => bracket_depth += 1,
                b']' => bracket_depth = bracket_depth.saturating_sub(1),
                b if paren_depth == 0
                    && bracket_depth == 0
                    && (b.is_ascii_whitespace() || matches!(b, b'>' | b'+' | b'~')) =>
                {
                    last_split = idx + 1;
                }
                _ => {}
            }
            idx += 1;
        }

        selector[last_split..].trim()
    }

    fn compound_targets_root_or_html(compound: &str) -> bool {
        if compound.is_empty() {
            return false;
        }

        // Check leading type selector (before any `.`, `#`, `[`, or `:`).
        let type_end = compound
            .find(['.', '#', '[', ':'])
            .unwrap_or(compound.len());
        if compound[..type_end].eq_ignore_ascii_case("html") {
            return true;
        }

        // Check top-level pseudo-classes (outside `(...)` and `[...]`) for `:root`.
        let bytes = compound.as_bytes();
        let mut paren_depth = 0usize;
        let mut bracket_depth = 0usize;
        let mut idx = 0;
        while idx < bytes.len() {
            match bytes[idx] {
                b'"' | b'\'' => {
                    idx = skip_string_literal(bytes, idx).unwrap_or(bytes.len());
                    continue;
                }
                b'(' => paren_depth += 1,
                b')' => paren_depth = paren_depth.saturating_sub(1),
                b'[' => bracket_depth += 1,
                b']' => bracket_depth = bracket_depth.saturating_sub(1),
                b':' if paren_depth == 0 && bracket_depth == 0 => {
                    if idx + 1 < bytes.len() && bytes[idx + 1] == b':' {
                        idx += 2;
                        continue;
                    }
                    let rest = &compound[idx + 1..];
                    let ident_end = rest
                        .find(|ch: char| !is_ident_char(ch as u8))
                        .unwrap_or(rest.len());
                    if rest[..ident_end].eq_ignore_ascii_case("root") {
                        return true;
                    }
                }
                _ => {}
            }
            idx += 1;
        }

        false
    }

    fn selector_list_targets_root_or_html(prelude: &str) -> bool {
        split_top_level(prelude, b',').into_iter().any(|selector| {
            let subject = last_compound_selector(selector.trim());
            compound_targets_root_or_html(subject)
        })
    }

    fn block_sets_font_size(body: &str) -> bool {
        split_top_level(body, b';').into_iter().any(|decl| {
            let Some((prop, _value)) = decl.split_once(':') else {
                return false;
            };
            prop.trim().eq_ignore_ascii_case("font-size")
        })
    }

    fn scan_rule_blocks(css_no_comments: &str, scanned: &mut usize) -> Result<(), String> {
        let bytes = css_no_comments.as_bytes();
        let mut idx = 0;

        while idx < bytes.len() {
            while idx < bytes.len() && (bytes[idx].is_ascii_whitespace() || bytes[idx] == b';') {
                idx += 1;
            }
            if idx >= bytes.len() {
                break;
            }

            let prelude_start = idx;
            let mut open_brace = None;
            let mut terminated_stmt = false;

            while idx < bytes.len() {
                match bytes[idx] {
                    b'"' | b'\'' => {
                        idx = skip_string_literal(bytes, idx)?;
                        continue;
                    }
                    b';' => {
                        idx += 1;
                        terminated_stmt = true;
                        break;
                    }
                    b'{' => {
                        open_brace = Some(idx);
                        idx += 1;
                        break;
                    }
                    b'}' => return Err("unexpected closing brace in CSS".into()),
                    _ => idx += 1,
                }
            }

            if terminated_stmt {
                continue;
            }

            let Some(open) = open_brace else {
                return Err("trailing CSS tokens without rule block".into());
            };

            let mut depth = 1usize;
            while idx < bytes.len() && depth > 0 {
                match bytes[idx] {
                    b'"' | b'\'' => {
                        idx = skip_string_literal(bytes, idx)?;
                        continue;
                    }
                    b'{' => depth += 1,
                    b'}' => depth -= 1,
                    _ => {}
                }
                idx += 1;
            }
            if depth != 0 {
                return Err("unclosed CSS rule block".into());
            }

            let close = idx - 1;
            let prelude = css_no_comments[prelude_start..open].trim();
            let body = &css_no_comments[open + 1..close];
            *scanned += 1;

            if prelude.starts_with('@') {
                if split_top_level(body, b'{').len() > 1 {
                    scan_rule_blocks(body, scanned)?;
                }
            } else if selector_list_targets_root_or_html(prelude) && block_sets_font_size(body) {
                return Err(format!(
                    "selector {prelude:?} must not set font-size on :root or html"
                ));
            }
        }

        Ok(())
    }

    fn number_prefix_len(slice: &[u8]) -> Option<usize> {
        let mut idx = 0;
        if idx < slice.len() && (slice[idx] == b'+' || slice[idx] == b'-') {
            idx += 1;
        }
        let mut has_digits = false;
        while idx < slice.len() && slice[idx].is_ascii_digit() {
            has_digits = true;
            idx += 1;
        }
        if idx < slice.len() && slice[idx] == b'.' {
            idx += 1;
            while idx < slice.len() && slice[idx].is_ascii_digit() {
                has_digits = true;
                idx += 1;
            }
        }
        if !has_digits {
            return None;
        }

        if idx < slice.len() && (slice[idx] == b'e' || slice[idx] == b'E') {
            let mut exp_idx = idx + 1;
            if exp_idx < slice.len() && (slice[exp_idx] == b'+' || slice[exp_idx] == b'-') {
                exp_idx += 1;
            }
            let digit_start = exp_idx;
            while exp_idx < slice.len() && slice[exp_idx].is_ascii_digit() {
                exp_idx += 1;
            }
            if exp_idx > digit_start {
                idx = exp_idx;
            }
        }

        Some(idx)
    }

    fn check_px_values(css_no_comments: &str, max_px: f64) -> Result<(), String> {
        let bytes = css_no_comments.as_bytes();
        let mut idx = 0;

        while idx < bytes.len() {
            match bytes[idx] {
                b'"' | b'\'' => {
                    idx = skip_string_literal(bytes, idx)?;
                }
                b'#' => {
                    idx += 1;
                    while idx < bytes.len() && is_ident_char(bytes[idx]) {
                        idx += 1;
                    }
                }
                b if b.is_ascii_alphabetic()
                    || b == b'_'
                    || b >= 0x80
                    || (b == b'-'
                        && idx + 1 < bytes.len()
                        && (bytes[idx + 1] == b'-'
                            || bytes[idx + 1].is_ascii_alphabetic()
                            || bytes[idx + 1] == b'_'
                            || bytes[idx + 1] >= 0x80)) =>
                {
                    idx += 1;
                    while idx < bytes.len() && is_ident_char(bytes[idx]) {
                        idx += 1;
                    }
                }
                _ => {
                    if let Some(num_len) = number_prefix_len(&bytes[idx..]) {
                        let unit_start = idx + num_len;
                        if unit_start + 2 <= bytes.len()
                            && bytes[unit_start..unit_start + 2].eq_ignore_ascii_case(b"px")
                            && (unit_start + 2 == bytes.len()
                                || !is_ident_char(bytes[unit_start + 2]))
                        {
                            let raw_num = &css_no_comments[idx..unit_start];
                            let value: f64 = raw_num
                                .parse()
                                .map_err(|err| format!("invalid px literal {raw_num:?}: {err}"))?;
                            if !value.is_finite() || value.abs() > max_px {
                                return Err(format!(
                                    "px value {raw_num}px exceeds {max_px}px contract"
                                ));
                            }
                        }
                        idx = unit_start;
                    } else {
                        idx += 1;
                    }
                }
            }
        }

        Ok(())
    }

    fn check_workbench_css_contract(css: &str) -> Result<(), String> {
        let stripped = strip_css_comments(css)?;
        let mut rules_scanned = 0usize;
        scan_rule_blocks(&stripped, &mut rules_scanned)?;
        if rules_scanned == 0 {
            return Err("expected at least one CSS rule block".into());
        }
        check_px_values(&stripped, MAX_WORKBENCH_PX)
    }

    #[test]
    fn embedded_assets_are_present_and_follow_workbench_contract() {
        assert!(!WORKBENCH_CSS.trim().is_empty());
        assert!(!HTMX_JS.trim().is_empty());
        assert!(HTMX_JS.contains("htmx"));

        assert!(!WORKBENCH_CSS.contains(".mockup-bar"));
        assert!(!WORKBENCH_CSS.contains(".index-"));
        assert!(!WORKBENCH_CSS.contains(".state-"));
        assert!(!WORKBENCH_CSS.contains(".query-form"));

        assert_eq!(check_workbench_css_contract(WORKBENCH_CSS), Ok(()));

        assert!(WORKBENCH_CSS.contains(".badge--hands-miss"));
        assert!(WORKBENCH_CSS.contains(".scenario-summary"));
        assert!(WORKBENCH_CSS.contains(".summary-list"));
    }

    #[test]
    fn workbench_css_contract_rejects_root_or_html_font_size_and_large_px() {
        for bad_css in [
            ":root { font-size: 1rem; }",
            "html { font-size: 100%; }",
            "body, html { font-size: 1rem; }",
            "html.compact { font-size: 1rem; }",
            "@media (min-width: 60em) { :root { font-size: 1rem; } }",
        ] {
            let err = check_workbench_css_contract(bad_css)
                .expect_err("expected font-size on :root/html to fail");
            assert!(err.contains("font-size"), "unexpected error: {err}");
        }

        for bad_px_css in [
            ".card { border-width: 4px; }",
            ".card { margin-left: -4px; }",
            ".card { padding: 0.5rem 12px; }",
            ".card { width: 1e2px; }",
            "@media (max-width: 768px) { .card { color: red; } }",
        ] {
            let err =
                check_workbench_css_contract(bad_px_css).expect_err("expected >3px value to fail");
            assert!(err.contains("px contract"), "unexpected error: {err}");
        }

        assert_eq!(
            check_workbench_css_contract(
                "/* 16px in comment */\n:root { --font-size: 1rem; }\nhtml body { font-size: 1rem; }\n.col-16px { border: 1px solid #111827; outline: 2px solid #004488; box-shadow: inset 3px 0 0 #004488; }"
            ),
            Ok(())
        );
    }
}
