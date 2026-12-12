//! Embedded static assets served by the web workbench.

/// Workbench stylesheet promoted from the Stage 4 layout design.
#[cfg_attr(
    not(test),
    expect(
        dead_code,
        reason = "Served by the web workbench routes in the following commit."
    )
)]
pub const WORKBENCH_CSS: &str = include_str!("../assets/workbench.css");

/// Vendored HTMX client library used for progressive enhancement of GET links.
#[cfg_attr(
    not(test),
    expect(
        dead_code,
        reason = "Served by the web workbench routes in the following commit."
    )
)]
pub const HTMX_JS: &str = include_str!("../assets/htmx.min.js");

#[cfg(test)]
mod tests {
    use super::*;

    fn css_rule_body<'a>(css: &'a str, selector_prefix: &str) -> &'a str {
        let start = css
            .find(selector_prefix)
            .unwrap_or_else(|| panic!("missing selector {selector_prefix:?}"));
        let open = css[start..]
            .find('{')
            .map(|offset| start + offset + 1)
            .expect("opening brace");
        let close = css[open..]
            .find('}')
            .map(|offset| open + offset)
            .expect("closing brace");
        &css[open..close]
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

        assert!(!css_rule_body(WORKBENCH_CSS, ":root {").contains("font-size"));
        assert!(!css_rule_body(WORKBENCH_CSS, "html {").contains("font-size"));

        assert!(WORKBENCH_CSS.contains(".badge--hands-miss"));
        assert!(WORKBENCH_CSS.contains(".scenario-summary"));
        assert!(WORKBENCH_CSS.contains(".summary-list"));
    }
}
