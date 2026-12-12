LOCAL_PATH := $(call my-dir)
include $(CLEAR_VARS)
LOCAL_MODULE := myapp_lab_bridge
LOCAL_SRC_FILES := lab_bridge_client.cpp
LOCAL_LDLIBS := -llog
include $(BUILD_SHARED_LIBRARY)
