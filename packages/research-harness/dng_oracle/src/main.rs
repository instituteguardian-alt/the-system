use std::io::Read;

fn main() {
    let mut buf = Vec::new();
    if let Err(e) = std::io::stdin().read_to_end(&mut buf) {
        eprintln!("read stdin: {e}");
        std::process::exit(1);
    }
    let report = dng_oracle::parse(&buf);
    match serde_json::to_string_pretty(&report) {
        Ok(s) => println!("{s}"),
        Err(e) => {
            eprintln!("serialize: {e}");
            std::process::exit(1);
        }
    }
}
Tool 2 — dng_differ
