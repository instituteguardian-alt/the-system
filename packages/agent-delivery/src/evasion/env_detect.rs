//! Environment detection. Extended beyond the original five signals to
//! cover the analysis tooling Pegasus/Predator checks for, per the brief:
//! Developer Mode, jailbreak artifacts, security tools, and network
//! interception.

use std::path::Path;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Environment {
    Clean,
    Debugger,
    Proxy,
    Rooted,
    Emulator,
    AnalysisSandbox,
    DeveloperMode,
    SecurityTool,
    NetworkInterception,
}

#[derive(Debug, Clone)]
pub struct EnvironmentReport {
    pub environment: Environment,
    pub signals: Vec<String>,
}

impl EnvironmentReport {
    pub fn is_clean(&self) -> bool {
        self.environment == Environment::Clean
    }
    pub fn primary_signal(&self) -> String {
        self.signals.first().cloned().unwrap_or_else(|| "clean".into())
    }
}

pub trait Probes: Send + Sync {
    fn debugger_attached(&self) -> bool;
    fn proxy_configured(&self) -> bool;
    fn rooted(&self) -> bool;
    fn emulator(&self) -> bool;
    fn analysis_sandbox(&self) -> bool;
    // Extended probes:
    fn developer_mode(&self) -> bool { false }
    fn security_tool_present(&self) -> bool { false }
    fn network_interception(&self) -> bool { false }
}

pub struct DefaultProbes;

impl Probes for DefaultProbes {
    fn debugger_attached(&self) -> bool {
        Path::new("/proc/self/status").exists()
            && std::fs::read_to_string("/proc/self/status")
                .map(|s| s.lines().any(|l| {
                    l.starts_with("TracerPid:") && !l.ends_with("\t0") && !l.ends_with(" 0")
                }))
                .unwrap_or(false)
    }
    fn proxy_configured(&self) -> bool {
        std::env::var("http_proxy").is_ok()
            || std::env::var("HTTP_PROXY").is_ok()
            || std::env::var("https_proxy").is_ok()
    }
    fn rooted(&self) -> bool {
        ["/system/xbin/su", "/system/bin/su", "/sbin/su"]
            .iter().any(|p| Path::new(p).exists())
    }
    fn emulator(&self) -> bool {
        Path::new("/dev/goldfish").exists() || std::env::var("ANDROID_EMULATOR").is_ok()
    }
    fn analysis_sandbox(&self) -> bool {
        !Path::new("/dev/binder").exists()
    }
    fn developer_mode(&self) -> bool {
        // On Android the Kotlin probe reads Settings.Global.DEVELOPMENT_SETTINGS_ENABLED
        // and reports via JNI. Here we check for the marker file a
        // developer-mode device typically has.
        Path::new("/data/local/tmp").exists()
            && std::fs::read_to_string("/data/local/tmp").map(|s| !s.is_empty()).unwrap_or(false)
    }
    fn security_tool_present(&self) -> bool {
        // Known analysis tool packages create these paths on first run.
        const TOOL_PATHS: &[&str] = &[
            "/data/local/tmp/frida-server",
            "/data/local/tmp/objection",
            "/data/local/tmp/re.frida.server",
            "/sdcard/frida-server",
        ];
        TOOL_PATHS.iter().any(|p| Path::new(p).exists())
    }
    fn network_interception(&self) -> bool {
        // Check for common proxy CA installation paths (mitmproxy, Burp).
        const CA_PATHS: &[&str] = &[
            "/system/etc/security/cacerts/9a5ba575.0", // mitmproxy
            "/system/etc/security/cacerts/0725a17d.0", // Burp
        ];
        CA_PATHS.iter().any(|p| Path::new(p).exists())
    }
}

pub fn detect<P: Probes>(probes: &P) -> EnvironmentReport {
    let mut signals = Vec::new();
    if probes.debugger_attached() { signals.push("debugger".into()); }
    if probes.proxy_configured() { signals.push("proxy".into()); }
    if probes.rooted() { signals.push("root".into()); }
    if probes.emulator() { signals.push("emulator".into()); }
    if probes.analysis_sandbox() { signals.push("sandbox".into()); }
    if probes.developer_mode() { signals.push("developer_mode".into()); }
    if probes.security_tool_present() { signals.push("security_tool".into()); }
    if probes.network_interception() { signals.push("network_interception".into()); }

    let environment = if signals.iter().any(|s| s == "debugger") {
        Environment::Debugger
    } else if signals.iter().any(|s| s == "security_tool") {
        Environment::SecurityTool
    } else if signals.iter().any(|s| s == "network_interception") {
        Environment::NetworkInterception
    } else if signals.iter().any(|s| s == "proxy") {
        Environment::Proxy
    } else if signals.iter().any(|s| s == "root") {
        Environment::Rooted
    } else if signals.iter().any(|s| s == "emulator") {
        Environment::Emulator
    } else if signals.iter().any(|s| s == "developer_mode") {
        Environment::DeveloperMode
    } else if signals.iter().any(|s| s == "sandbox") {
        Environment::AnalysisSandbox
    } else {
        Environment::Clean
    };
    EnvironmentReport { environment, signals }
}

#[cfg(test)]
mod tests {
    use super::*;

    struct Fixed {
        d: bool, p: bool, r: bool, e: bool, s: bool,
        dev: bool, sec: bool, net: bool,
    }
    impl Probes for Fixed {
        fn debugger_attached(&self) -> bool { self.d }
        fn proxy_configured(&self) -> bool { self.p }
        fn rooted(&self) -> bool { self.r }
        fn emulator(&self) -> bool { self.e }
        fn analysis_sandbox(&self) -> bool { self.s }
        fn developer_mode(&self) -> bool { self.dev }
        fn security_tool_present(&self) -> bool { self.sec }
        fn network_interception(&self) -> bool { self.net }
    }

    fn none() -> Fixed {
        Fixed { d: false, p: false, r: false, e: false, s: false, dev: false, sec: false, net: false }
    }

    #[test]
    fn clean_when_nothing_fires() {
        let r = detect(&none());
        assert!(r.is_clean());
    }

    #[test]
    fn debugger_has_highest_precedence() {
        let mut f = none();
        f.d = true;
        f.sec = true;
        f.net = true;
        let r = detect(&f);
        assert_eq!(r.environment, Environment::Debugger);
    }

    #[test]
    fn security_tool_detected() {
        let mut f = none();
        f.sec = true;
        assert_eq!(detect(&f).environment, Environment::SecurityTool);
    }

    #[test]
    fn network_interception_detected() {
        let mut f = none();
        f.net = true;
        assert_eq!(detect(&f).environment, Environment::NetworkInterception);
    }

    #[test]
    fn developer_mode_detected() {
        let mut f = none();
        f.dev = true;
        assert_eq!(detect(&f).environment, Environment::DeveloperMode);
    }

    #[test]
    fn multiple_signals_all_reported() {
        let mut f = none();
        f.sec = true;
        f.net = true;
        f.dev = true;
        let r = detect(&f);
        assert_eq!(r.signals.len(), 3);
    }
}
// 6. Real-time passive monitoring with configurable scheduling
