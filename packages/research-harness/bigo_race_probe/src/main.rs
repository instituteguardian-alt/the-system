use std::io::{self, Read};

use bigo_race_probe::{run_isolated, Probe, RaceConfig, RaceReport};

fn main() {
    let args: Vec<String> = std::env::args().collect();
    if args.len() >= 3 && args[1] == "--isolated" {
        // Child mode: parse config from stdin or argv, run once, print report.
        let cfg: RaceConfig = serde_json::from_str(&args[2]).unwrap_or_default();
        let probe = Probe::new(cfg);
        match probe.run() {
            Ok(report) => println!("{}", serde_json::to_string(&report).unwrap_or_default()),
            Err(e) => eprintln!("{e}"),
        }
        return;
    }

    // Parent mode: read config from stdin, supervise the child.
    let mut buf = String::new();
    io::stdin().read_to_string(&mut buf).ok();
    let cfg: RaceConfig = serde_json::from_str(&buf).unwrap_or_default();

    match run_isolated(&cfg) {
        Ok((stdout, code)) => {
            let report: Option<RaceReport> = serde_json::from_str(&stdout).ok();
            match report {
                Some(r) => {
                    println!("{}", serde_json::to_string_pretty(&r).unwrap_or_default());
                    if r.hits > 0 {
                        eprintln!("race hit; reclaim step is ReclaimNotResearched");
                    }
                }
                None => {
                    eprintln!("child produced no report (code {code}); this usually means the race hit and the kernel faulted");
                }
            }
        }
        Err(e) => {
            eprintln!("supervisor: {e}");
            std::process::exit(1);
        }
    }
}
