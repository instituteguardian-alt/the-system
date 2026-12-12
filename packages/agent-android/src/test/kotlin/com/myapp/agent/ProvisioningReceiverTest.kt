package com.myapp.agent

import org.junit.Test

class ProvisioningReceiverTest {
    @Test
    fun receiver_class_is_constructible() {
        ProvisioningReceiver()
    }

    @Test
    fun receiver_exposes_expected_action() {
        assert(ProvisioningReceiver.ACTION == "com.myapp.agent.PROVISION")
        assert(ProvisioningReceiver.EXTRA_TOKEN == "token")
        assert(ProvisioningReceiver.EXTRA_PURPOSE == "purpose")
    }
}
