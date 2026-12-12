//! Variable rate shading: `RSSetShadingRate` on each host list as it starts
//! recording, from `LARP_VRS`.
//!
//! The title is a console port and issues none of these calls itself, so the
//! rate is ours to choose for the whole list. A coarser rate makes the
//! hardware shade one pixel per block and broadcast the result to the block,
//! which is the only lever here that cuts fragment work without lowering the
//! render resolution — DLSS lowers the resolution and then reconstructs, this
//! keeps the resolution and shades less often.
//!
//! Measured region of effect: a rate of `1x2` halves the fragment shader
//! invocations of everything drawn in the list (GTA6's GBuffer, shadows,
//! volumetrics and post all live in the same lists as the UI, so the UI is
//! affected too — that is the trade the switch asks the user to accept).
//!
//! Off by default. `LARP_VRS` takes `1x1` (the layers's previous behaviour),
//! `1x2`, `2x1`, `2x2`, `2x4`, `4x2`, `4x4`, or anything else for off.

use std::sync::OnceLock;

use windows::Win32::Graphics::Direct3D12::{
    D3D12_SHADING_RATE, D3D12_SHADING_RATE_1X2, D3D12_SHADING_RATE_2X1,
    D3D12_SHADING_RATE_2X2, D3D12_SHADING_RATE_2X4, D3D12_SHADING_RATE_4X2,
    D3D12_SHADING_RATE_4X4, ID3D12GraphicsCommandList5,
};
// `cast` on a COM interface comes from this trait.
use windows::core::Interface;

use crate::host::HostList;

/// The rate `LARP_VRS` names, `None` when the switch is unset or names
/// something else (then every list keeps `1x1`, as before this module).
fn rate() -> Option<D3D12_SHADING_RATE> {
    static RATE: OnceLock<Option<D3D12_SHADING_RATE>> = OnceLock::new();
    *RATE.get_or_init(|| {
        let word = std::env::var("LARP_VRS").ok()?;
        let word = word.trim().to_ascii_lowercase();
        let rate = match word.as_str() {
            // `off` is what the launcher sends for "do not touch it": quiet,
            // because it is a decision, not a typo.
            "off" | "1x1" => return None,
            "1x2" => D3D12_SHADING_RATE_1X2,
            "2x1" => D3D12_SHADING_RATE_2X1,
            "2x2" => D3D12_SHADING_RATE_2X2,
            "2x4" => D3D12_SHADING_RATE_2X4,
            "4x2" => D3D12_SHADING_RATE_4X2,
            "4x4" => D3D12_SHADING_RATE_4X4,
            _ => {
                tracing::warn!(word, "variable rate shading: LARP_VRS names no rate; 1x1 everywhere");
                return None;
            }
        };
        tracing::info!(word, "variable rate shading: set on every list (LARP_VRS)");
        Some(rate)
    })
}

/// Sets the rate on `list`, which the title has just reset.
///
/// After a `Reset` a list's shading rate is `1x1`, and the title never sets
/// one, so doing it here covers everything the list records. A device without
/// the feature ignores the call, which is why there is no capability test: on
/// an adapter below `VariableShadingRateTier` 1 it is a no-op.
pub(crate) fn apply(list: &HostList) {
    let Some(rate) = rate() else {
        return;
    };
    let Ok(list5) = list.list.cast::<ID3D12GraphicsCommandList5>() else {
        return;
    };
    // SAFETY: a live list of ours, and `None` for the combiners is the
    // documented default (every stage passes the base rate through).
    unsafe { list5.RSSetShadingRate(rate, None) };
}
