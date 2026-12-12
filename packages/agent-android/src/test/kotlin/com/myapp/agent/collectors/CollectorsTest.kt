package com.myapp.agent.collectors

import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class CollectorsTest {
    @Test fun eventBuilder_shape() {
        val b = EventBuilder("signal")
        val j: JSONObject = b.build("message", "hello", "inbound", "peer-1")
        assertEquals("session", j.getString("channel"))
        assertEquals(1, j.getInt("schema_version"))
        assertTrue(j.has("event_id"))
        val payload = j.getJSONObject("payload")
        assertEquals("signal", payload.getString("source"))
        assertEquals("message", payload.getString("kind"))
        assertEquals("hello", payload.getString("content"))
    }

    @Test fun sequence_is_monotonic_per_builder() {
        val b = EventBuilder("whatsapp")
        val s1 = b.build("message", "a", "inbound", "p").getLong("client_seq")
        val s2 = b.build("message", "b", "inbound", "p").getLong("client_seq")
        assertTrue(s2 > s1)
    }
}
