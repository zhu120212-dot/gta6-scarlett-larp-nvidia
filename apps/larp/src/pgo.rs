//! PGO profile flushing, for the instrumented build only (`--features
//! pgo-flush` alongside `-Cprofile-generate`).
//!
//! LLVM's profile runtime writes its file from an `atexit` handler. The title
//! is not closed, it is killed — the loader's own exit path ends in
//! `ExitProcess`, and a crash skips every destructor — so the handler never
//! runs and a five-minute collection run leaves nothing on disk.
//!
//! This thread calls `__llvm_profile_write_file` every [`EVERY`] seconds
//! instead. The runtime appends rather than truncates on repeat calls, so
//! the file keeps growing and the merge step reads it once. A kill loses at
//! most the last interval.
//!
//! The symbol is supplied by LLVM when the crate is built with
//! `-Cprofile-generate`; the feature exists so a plain build never references
//! it and never fails to link.

use std::time::Duration;

/// How often the profile goes to disk. Short enough that a crash costs little,
/// long enough that the write is invisible in the frame time.
const EVERY: Duration = Duration::from_secs(15);

unsafe extern "C" {
    fn __llvm_profile_write_file() -> std::ffi::c_int;
}

/// Starts the flusher. Called once from `main`, before the title starts.
pub fn spawn() {
    let spawned = std::thread::Builder::new()
        .name("larp-pgo-flush".into())
        .spawn(|| {
            loop {
                std::thread::sleep(EVERY);
                // SAFETY: the profile runtime's own entry point; it is built
                // into this binary by `-Cprofile-generate`, and the call is
                // the one its own `atexit` handler makes.
                unsafe { __llvm_profile_write_file() };
            }
        });
    match spawned {
        Ok(_) => tracing::info!(interval_s = EVERY.as_secs(), "pgo: profile written on a timer"),
        Err(e) => tracing::warn!(error = %e, "pgo: the profile flusher did not start; collect by exiting cleanly"),
    }
}
