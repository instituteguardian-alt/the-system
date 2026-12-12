use std::path::PathBuf;
use std::sync::Once;

static BUILD: Once = Once::new();

fn build_mock_target() -> PathBuf {
    BUILD.call_once(|| {
        let status = std::process::Command::new("cc")
            .args(["-shared", "-fPIC", "-o", "/tmp/mock_target.so", "tests/mock_target.c"])
            .status()
            .expect("cc");
        assert!(status.success(), "mock target build failed");
    });
    PathBuf::from("/tmp/mock_target.so")
}

#[test]
fn differ_reports_no_divergence_on_consistent_target() {
    // The mock target accepts everything and reports dims that match a
    // well-formed sample. On a well-formed input, the differ should report
    // no divergence.
    let mut sample = vec![0u8; 72];
    sample[0] = b'I'; sample[1] = b'I';
    sample[2] = 42;
    sample[4] = 8;
    sample[8] = 3;
    sample[10..12].copy_from_slice(&[0x00, 0x01]);
    sample[12..14].copy_from_slice(&[0x03, 0x00]);
    sample[14..18].copy_from_slice(&[1, 0, 0, 0]);
    sample[18] = 128;
    sample[22..24].copy_from_slice(&[0x01, 0x01]);
    sample[24..26].copy_from_slice(&[0x03, 0x00]);
    sample[26..30].copy_from_slice(&[1, 0, 0, 0]);
    sample[30] = 64;
    sample[34..36].copy_from_slice(&[0x40, 0xC7]);
    sample[36..38].copy_from_slice(&[0x07, 0x00]);
    sample[38..42].copy_from_slice(&24u32.to_le_bytes());
    sample[42..46].copy_from_slice(&48u32.to_le_bytes());
    sample[48..52].copy_from_slice(&1u32.to_be_bytes());
    sample[52..56].copy_from_slice(&1u32.to_be_bytes());
    sample[56..60].copy_from_slice(&0x0100_0000u32.to_be_bytes());
    sample[60..64].copy_from_slice(&1u32.to_be_bytes());
    sample[64..68].copy_from_slice(&4u32.to_be_bytes());
    sample[68..72].copy_from_slice(&[0xAA, 0xBB, 0xCC, 0xDD]);

    let target = build_mock_target();
    let report = dng_differ::run(&target, &sample).expect("run");
    assert!(report.oracle.accepted, "oracle should accept: {:?}", report.oracle.rejection_reason);
    // The mock target mirrors the oracle's dimensions and IFD count.
    assert!(
        report.divergences.is_empty(),
        "expected no divergence, got {:?}",
        report.divergences
    );
}
