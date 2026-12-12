# bigo_race_probe — CVE-2025-36934 race-window characterization

## What this tool does

Drives the vulnerable BigWave VPU driver (`/dev/bigwave0`) concurrently with
submit/cancel/teardown ioctls, to win the race window that `bigo_worker_thread`
exposes. On a won race, the worker dereferences a freed `shared_job` and the
kernel faults (or, with a canary, the tool detects the UAF without faulting).

## What this tool does NOT do

The **reclaim step** — turning a won race into a controlled write — is
`ReclaimNotResearched`. That step requires:

1. The exact `kmalloc` cache the `shared_job` is allocated from
2. The exact allocation size to reclaim the slot
3. A controlled user-space allocation of that size to fill the slot
4. A field at the right offset to be dereferenced as a function pointer

None of these are publicly documented. Research fills `reclaim_after_hit`
per target build.

## What research needs to supply to make reclaim real

- **Target build**: the exact kernel build ID with pre-patch `bigo.c`
- **IOCTL numbers**: `BIGO_IOCTL_*` constants for that build (currently
  defaults; the driver's ioctl numbers are not standardized)
- **Slab cache**: `cat /proc/slabinfo | grep bigo` on the target
- **Struct layout**: `shared_job` field offsets (from the driver source or
  reverse engineering of the `.ko`)
- **Reclaim primitive**: a user-space allocation of the same size that
  maps to the same cache, with a controlled pointer at the right offset
- **Control transfer**: a function pointer reachable from `shared_job` that
  the worker will call

## How to use it
echo '{"device_path":"/dev/bigwave0","iterations":100000,"parallelism":8,"delay_us":50,"timeout_ms":100}'
| bigo_race_probe

text

The parent process supervises a child. If the race hits and the kernel faults,
the child dies; the parent reports "child produced no report". That is the
success signal.
Tool 4 — frame_decoder_stage0
