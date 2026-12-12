use std::io::Read;

fn main() {
    let args: Vec<String> = std::env::args().skip(1).collect();
    let cfg: frame_decoder_stage0::GridConfig = if let Some(arg) = args.first() {
        serde_json::from_str(arg).unwrap_or_default()
    } else {
        let mut buf = String::new();
        std::io::stdin().read_to_string(&mut buf).ok();
        serde_json::from_str(&buf).unwrap_or_default()
    };
    let bytes = match frame_decoder_stage0::build(&cfg) {
        Ok(b) => b,
        Err(e) => {
            eprintln!("{e}");
            std::process::exit(1);
        }
    };
    std::io::stdout().write_all(&bytes).unwrap();
}

use std::io::Write;
