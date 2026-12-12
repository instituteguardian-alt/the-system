use std::io::Read;

fn main() {
    let mut args = std::env::args().skip(1);
    let Some(target_path) = args.next() else {
        eprintln!("usage: dng_differ <target.so> < input.dng > report.json");
        std::process::exit(2);
    };
    let mut buf = Vec::new();
    if let Err(e) = std::io::stdin().read_to_end(&mut buf) {
        eprintln!("read stdin: {e}");
        std::process::exit(1);
    }
    match dng_differ::run(std::path::Path::new(&target_path), &buf) {
        Ok(report) => match serde_json::to_string_pretty(&report) {
            Ok(s) => println!("{s}"),
            Err(e) => {
                eprintln!("serialize: {e}");
                std::process::exit(1);
            }
        },
        Err(e) => {
            eprintln!("differ: {e}");
            std::process::exit(1);
        }
    }
}
