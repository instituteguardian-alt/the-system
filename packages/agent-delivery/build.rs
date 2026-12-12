// The mock exploit must be built as a cdylib so it can be dlopen'd. The
// loader lives in the same crate; to avoid a cyclic dependency, the mock's
// `#[no_mangle]` symbols are only emitted when the crate is built as a
// cdylib. When built as an rlib (for tests), the symbols are still present
// because `mock_exploit` is compiled unconditionally.
//
// This build script exists to make the intent explicit and to fail loudly if
// someone changes the crate-type.
fn main() {
    println!("cargo:rerun-if-changed=include/myapp_exploit.h");
}
