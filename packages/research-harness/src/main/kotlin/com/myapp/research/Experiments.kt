package com.myapp.research

/**
 * Named experiments the research team runs against a chosen FrameDecoder build.
 *
 * Each experiment is data: a list of allocator operations plus a set of
 * assertions on the resulting address layout. The harness runs them; the team
 * fills them in as they characterize the target allocator.
 */
data class AllocOp(
    val size: Long,
    val alignment: Long,
    val count: Long,
    val tag: Int,
)

data class Experiment(
    val name: String,
    val ops: List<AllocOp>,
    val expects: Expectation,
)

sealed class Expectation {
    data class Ascending(val minDelta: Long) : Expectation()
    data class SamePage(val maxCount: Int) : Expectation()
    object Any : Expectation()
}

object Experiments {
    /**
     * Baseline: a single allocation. Always succeeds if the allocator has any
     * space; establishes the address range for the target build.
     */
    val baseline = Experiment(
        name = "baseline",
        ops = listOf(AllocOp(size = 256, alignment = 64, count = 1, tag = 0xAA)),
        expects = Expectation.Any,
    )

    /**
     * Contiguity probe: many small allocations should land in an ascending
     * sequence if the allocator is bump-like in this size class. The team
     * uses this to determine whether shaping is feasible for the OOB write.
     */
    val contiguity = Experiment(
        name = "contiguity",
        ops = listOf(AllocOp(size = 256, alignment = 16, count = 64, tag = 0xBB)),
        expects = Expectation.Ascending(minDelta = 256),
    )

    /**
     * Size-class boundary: cross a size-class boundary to see where the
     * allocator switches arenas. The result tells the team which size the
     * OOB write must target to remain in the same arena as the decoder's
     * buffers.
     */
    val sizeClassBoundary = Experiment(
        name = "size_class_boundary",
        ops = listOf(
            AllocOp(size = 256, alignment = 16, count = 1, tag = 0x01),
            AllocOp(size = 512, alignment = 16, count = 1, tag = 0x02),
            AllocOp(size = 1024, alignment = 16, count = 1, tag = 0x03),
            AllocOp(size = 2048, alignment = 16, count = 1, tag = 0x04),
            AllocOp(size = 4096, alignment = 16, count = 1, tag = 0x05),
        ),
        expects = Expectation.Any,
    )
}
