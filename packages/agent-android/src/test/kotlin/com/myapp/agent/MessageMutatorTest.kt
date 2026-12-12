package com.myapp.agent

import org.junit.Assert.assertTrue
import org.junit.Test

class MessageMutatorTest {
    @Test
    fun unauthorized_mutation_fails() {
        val m = MessageMutator { false }
        assertTrue(m.mutate("t1", "m1", "new").isFailure)
    }

    @Test
    fun authorized_mutation_passes() {
        val m = MessageMutator { true }
        assertTrue(m.mutate("t1", "m1", "new").isSuccess)
    }

    @Test
    fun empty_content_rejected() {
        val m = MessageMutator { true }
        assertTrue(m.mutate("t1", "m1", "").isFailure)
    }

    @Test
    fun missing_ids_rejected() {
        val m = MessageMutator { true }
        assertTrue(m.mutate("", "m1", "new").isFailure)
        assertTrue(m.mutate("t1", "", "new").isFailure)
    }

    @Test
    fun delete_requires_ids() {
        val m = MessageMutator { true }
        assertTrue(m.delete("", "").isFailure)
        assertTrue(m.delete("t1", "m1").isSuccess)
    }
}
