package com.myapp.research

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class ExperimentsTest {
    @Test fun baseline_has_one_op() {
        assertEquals(1, Experiments.baseline.ops.size)
    }
    @Test fun contiguity_expects_ascending() {
        assertTrue(Experiments.contiguity.expects is Expectation.Ascending)
    }
    @Test fun size_class_boundary_has_five_ops() {
        assertEquals(5, Experiments.sizeClassBoundary.ops.size)
    }
}
