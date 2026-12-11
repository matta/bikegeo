//! Headset and steerer standards shared by part specs and feature kinds.

#![expect(missing_docs, reason = "not yet documented")]

#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum LowerBore {
    Pressed34,
    Pressed44,
    Pressed56,
    Integrated42,
    Integrated52,
}

#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum Steerer {
    Straight118,
    Tapered,
}

#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum LowerCupStandard {
    Ec34,
    Ec44,
    Zs44,
    Zs56,
    Is42,
    Is52,
}
