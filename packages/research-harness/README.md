# Research harness

Used by the research team to characterize a target FrameDecoder build before
filling in the exploit module stages. Not part of the delivery stack.

## What it does

- **Feng shui primitive**: `aligned_alloc(size, alignment) × count`, reports
  returned addresses. The team runs patterns to learn the allocator.
- **Leak scan**: walks a caller-supplied memory region and reports
  pointer-likelihood candidates in Android user-space ranges.
- **Map snapshot**: parses `/proc/self/maps` and reports readable regions
  with a per-region checksum, for stability comparison across runs.

## What it does not do

- It does not exploit anything.
- It does not include the AOSP `FrameDecoder` source. The team checks out
  the target pre-patch build themselves and runs the harness against it.
- It does not contain a weaponized input. Input construction is research.

## How the team uses it

1. Check out the target AOSP branch, pre-patch, with debug symbols.
2. Build and install the harness on the target device (or emulator with the
   same allocator config).
3. Run the named experiments (`Experiments.kt`) to characterize the
   allocator on that build.
4. Use the leak scan and map snapshot to identify stable targets.
5. Fill in the corresponding stage in
   `packages/agent-delivery/exploits/frame_decoder/src/lib.rs`.
6. Update `VALID_OS_BUILDS` with the build IDs validated against.
