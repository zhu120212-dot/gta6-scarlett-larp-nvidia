//! Process-level tuning for the execute path.
//!
//! Everything here is best-effort: a call that fails leaves the process as it
//! was and says so at `debug`, because none of it is needed for the title to
//! run — it only gives the scheduler and the memory system better input.
//!
//! Called from `main` before the title starts and before any thread of ours
//! exists, so that a process-wide affinity mask covers every thread the title
//! makes later. `LARP_NO_TUNING=1` turns all of it off; `LARP_NO_AFFINITY=1`
//! turns off only the affinity mask (for a machine where pinning hurts).

/// Applies every tuning step that the environment allows.
pub fn apply() {
    if std::env::var_os("LARP_NO_TUNING").is_some() {
        tracing::debug!("tuning: off (LARP_NO_TUNING)");
        return;
    }
    raise_priority();
    if std::env::var_os("LARP_NO_AFFINITY").is_some() {
        tracing::debug!("tuning: affinity off (LARP_NO_AFFINITY)");
    } else {
        bind_to_process_cores();
    }
    tracing::debug!("tuning: done");
}

/// Raises this process above normal so it is not the first thing the scheduler
/// trims when the desktop is busy. `HIGH_PRIORITY_CLASS` and not
/// `REALTIME_PRIORITY_CLASS`: realtime can starve the driver's own threads and
/// the compositor, which costs more frames than it gains.
fn raise_priority() {
    use windows_sys::Win32::System::Threading::{
        GetCurrentProcess, HIGH_PRIORITY_CLASS, SetPriorityClass,
    };
    // SAFETY: plain process setting; the pseudo handle needs no closing.
    let ok = unsafe { SetPriorityClass(GetCurrentProcess(), HIGH_PRIORITY_CLASS) };
    if ok == 0 {
        tracing::debug!("tuning: SetPriorityClass refused");
    }
}

/// The layout `GetLogicalProcessorInformationEx` writes for one
/// `RelationProcessorCore` entry, as bytes from the start of the entry:
///
/// ```text
///  0..4    Relationship  (u32)   == RelationProcessorCore
///  4..8    Size          (u32)   bytes of this entry, to the next
///  8       Flags         (u8)
///  9       EfficiencyClass (u8)  0 = a performance core, >0 = efficiency core
/// 10..30   Reserved      (20 bytes)
/// 30..32   GroupCount    (u16)
/// 32..40   GroupMask[0].Mask (usize)  the logical CPUs of this core
/// ```
///
/// Each core is one logical CPU here (no SMT), so the mask of a core is one
/// bit; a machine with SMT gives two or more.
const OFF_SIZE: usize = 4;
const OFF_EFFICIENCY: usize = 9;
const OFF_GROUP_MASK: usize = 32;
const ENTRY_MIN: usize = 40;

/// Narrows the process' affinity mask, minus CPU 0.
///
/// Windows lands device interrupts and most DPCs on CPU 0; a render thread
/// that shares it loses microseconds to them every frame, and the loss is
/// invisible in any profile of our own code. So CPU 0 always leaves the mask.
///
/// Narrowing past that is opt-in (`LARP_PIN_PCORES=1`), not the default. On a
/// hybrid part (Core Ultra: 8 P-cores, 12 E-cores) the tempting move is the
/// P-cores alone, but the title's worker threads — streaming, decompression,
/// the audio mixer — run well on an E-core, and losing 12 of 20 cores to gain
/// nothing on them costs more than the P-core IPC buys back. The default keeps
/// every core and drops only CPU 0; the opt-in narrows to the fastest class for
/// a machine whose workers do not saturate.
fn bind_to_process_cores() {
    use windows_sys::Win32::System::SystemInformation::{
        GetLogicalProcessorInformationEx, RelationProcessorCore,
    };
    use windows_sys::Win32::System::Threading::{GetCurrentProcess, SetProcessAffinityMask};

    // First call: the length. It fails with ERROR_INSUFFICIENT_BUFFER and sets
    // the length, which is the documented way to size the buffer.
    let mut len: u32 = 0;
    // SAFETY: a null buffer with a valid length pointer is the sizing call.
    unsafe { GetLogicalProcessorInformationEx(RelationProcessorCore, std::ptr::null_mut(), &mut len) };
    if len < ENTRY_MIN as u32 {
        tracing::debug!("tuning: no processor-core information ({len} bytes)");
        return;
    }
    let mut buf = vec![0u8; len as usize];
    // SAFETY: `buf` is `len` bytes and `len` is the length the call asked for.
    let ok = unsafe {
        GetLogicalProcessorInformationEx(
            RelationProcessorCore,
            buf.as_mut_ptr().cast(),
            &mut len,
        )
    };
    if ok == 0 {
        tracing::debug!("tuning: GetLogicalProcessorInformationEx failed");
        return;
    }

    let read_u32 = |at: usize| u32::from_ne_bytes(buf[at..at + 4].try_into().unwrap());
    let read_mask = |at: usize| usize::from_ne_bytes(buf[at..at + 8].try_into().unwrap());

    // Pass one: the best (lowest) efficiency class present. Lower is faster on
    // Intel's hybrid parts; all cores report 0 on a uniform machine.
    let mut best = u8::MAX;
    let mut at = 0usize;
    while at + ENTRY_MIN <= len as usize {
        let size = read_u32(at + OFF_SIZE) as usize;
        if size < ENTRY_MIN || at + size > len as usize {
            break;
        }
        best = best.min(buf[at + OFF_EFFICIENCY]);
        at += size;
    }
    if best == u8::MAX {
        tracing::debug!("tuning: no processor-core entry parsed");
        return;
    }

    // Pass two: every core's logical CPUs, and those of the fastest class apart.
    let mut all: usize = 0;
    let mut fastest: usize = 0;
    let mut cores = 0usize;
    let mut fast_cores = 0usize;
    at = 0;
    while at + ENTRY_MIN <= len as usize {
        let size = read_u32(at + OFF_SIZE) as usize;
        if size < ENTRY_MIN || at + size > len as usize {
            break;
        }
        let core = read_mask(at + OFF_GROUP_MASK);
        all |= core;
        cores += 1;
        if buf[at + OFF_EFFICIENCY] == best {
            fastest |= core;
            fast_cores += 1;
        }
        at += size;
    }

    let pin = std::env::var_os("LARP_PIN_PCORES").is_some();
    let (mut mask, kept, why) = if pin && fastest != 0 {
        (fastest, fast_cores, "fastest class (LARP_PIN_PCORES)")
    } else {
        (all, cores, "all cores")
    };
    // CPU 0 stays out; the mask must stay non-empty.
    mask &= !1usize;
    if mask == 0 {
        tracing::debug!("tuning: affinity mask empty after dropping CPU 0");
        return;
    }
    // SAFETY: a plain process setting on the pseudo handle.
    let ok = unsafe { SetProcessAffinityMask(GetCurrentProcess(), mask) };
    if ok == 0 {
        tracing::debug!(mask, "tuning: SetProcessAffinityMask refused");
    } else {
        // Info, not debug: one line at startup, and it is how a run is checked
        // for whether the tuning took at all.
        tracing::info!(
            mask,
            kept,
            of = cores,
            efficiency_class = best,
            why,
            "tuning: process affinity set"
        );
    }
}

// Large pages are not taken here. `VirtualAlloc(MEM_LARGE_PAGES)` needs the
// commit to be a whole 2 MiB multiple at a 2 MiB-aligned address, and the
// title's address space is reserved by *its* `XMemVirtualAlloc` calls
// (`crates/larp-gpu/src/regions.rs`), committed page by page
// (`wcdemand.rs`, `pager.rs:583`). A forced large-page commit there fails and
// the title reads that as out-of-memory. The TLB win is taken instead in
// mimalloc's own arenas, which pick their own alignment: the launcher sets
// `MIMALLOC_ALLOW_LARGE_OS_PAGES=1` and `MIMALLOC_LARGE_OS_PAGES=1` before
// this process starts (`darner-port/launch.go`).
