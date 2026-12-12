use agent_delivery::exploit_contract::Status;
use agent_delivery::exploit_loader::{Exploit, ExploitCtx};
use std::ffi::CString;
use std::path::PathBuf;
use std::sync::Once;

static BUILD_MOCK: Once = Once::new();

fn build_mock() -> PathBuf {
    BUILD_MOCK.call_once(|| {
        let status = std::process::Command::new("cargo")
            .args(["build", "--lib", "--release"])
            .current_dir(env!("CARGO_MANIFEST_DIR"))
            .status()
            .expect("cargo build");
        assert!(status.success(), "mock build failed");
    });
    let target = std::env::var("CARGO_TARGET_DIR").unwrap_or_else(|_| "target".into());
    PathBuf::from(format!(
        "{}/{}/release/libagent_delivery.so",
        env!("CARGO_MANIFEST_DIR"),
        target
    ))
}

fn ctx() -> ExploitCtx {
    ExploitCtx {
        os_build: CString::new("AP2A.240905.003").unwrap(),
        app_version: CString::new("24.10.1").unwrap(),
        arch: CString::new("arm64-v8a").unwrap(),
        vendor: CString::new("qualcomm").unwrap(),
        vector_kind: CString::new("imessage").unwrap(),
        vector_handle: 0,
        cancel_flag: Box::new(0),
        user: std::ptr::null_mut(),
    }
}

#[test]
fn load_and_invoke_success() {
    std::env::set_var("MYAPP_MOCK_MODE", "success");
    let path = build_mock();
    let ex = Exploit::load(&path).expect("load");
    assert_eq!(ex.abi.0, 1);
    let r = ex.invoke(&ctx(), None, None).expect("invoke");
    assert_eq!(r.status, Status::Ok);
    assert!(r.is_success());
}

#[test]
fn invoke_unsupported() {
    std::env::set_var("MYAPP_MOCK_MODE", "unsupported");
    let ex = Exploit::load(&build_mock()).expect("load");
    let r = ex.invoke(&ctx(), None, None).expect("invoke");
    assert_eq!(r.status, Status::Unsupported);
    assert!(!r.is_success());
}

#[test]
fn invoke_target_mismatch() {
    std::env::set_var("MYAPP_MOCK_MODE", "mismatch");
    let ex = Exploit::load(&build_mock()).expect("load");
    let r = ex.invoke(&ctx(), None, None).expect("invoke");
    assert_eq!(r.status, Status::TargetMismatch);
}

#[test]
fn invoke_cancelled_before_launch() {
    std::env::set_var("MYAPP_MOCK_MODE", "success");
    let ex = Exploit::load(&build_mock()).expect("load");
    let mut c = ctx();
    c.cancel();
    let r = ex.invoke(&c, None, None).expect("invoke");
    assert_eq!(r.status, Status::Cancelled);
    assert!(r.is_cancelled());
}

#[test]
fn missing_file_fails_cleanly() {
    let path = PathBuf::from("/nonexistent/libfake.so");
    let err = Exploit::load(&path).unwrap_err();
    match err {
        agent_delivery::DeliveryError::Load { .. } => {}
        other => panic!("unexpected: {other:?}"),
    }
}
