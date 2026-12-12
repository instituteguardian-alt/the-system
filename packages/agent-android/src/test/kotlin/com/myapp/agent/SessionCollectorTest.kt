package com.myapp.agent

import com.myapp.agent.collectors.CollectorsTest
import org.junit.Test

class SessionCollectorTest {
    @Test fun delegates_to_collectors_test_suite() {
        CollectorsTest().eventBuilder_shape()
        CollectorsTest().sequence_is_monotonic_per_builder()
    }
}
