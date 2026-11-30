# Security Policy

Ember is an Android VPN and proxy client used for routing traffic and performing authorized network inspection. Because it handles device traffic, proxy credentials, subscription URLs, and local control APIs, security issues are treated with high priority.

## Supported Versions

Security fixes are shipped on the latest `2.0.x` release line. Please update to the latest release on [GitHub Releases](https://github.com/NonBytes/Ember/releases) before testing or reporting an issue.

| Version | Supported | Notes |
| :--- | :---: | :--- |
| `2.0.3` and newer (`2.0.x`) | ✅ | Current release line and active signing key |
| `2.0.1` – `2.0.2` | ⚠️ | Upgrade to the latest `2.0.x` release |
| `2.0.0` and `1.4.x` | ❌ | Legacy builds signed with a retired key; no longer maintained |

## Reporting a Vulnerability

**Please do not report undisclosed security vulnerabilities through public GitHub issues, pull requests, or discussions.**

Instead, submit a private report via **[GitHub Security Advisories](https://github.com/NonBytes/Ember/security/advisories/new)** on this repository (under **Security → Report a vulnerability**), or contact the maintainer [@NonBytes](https://github.com/NonBytes) directly if advisory submission is unavailable.

To help reproduce and triage the issue quickly, include:

- **Affected version & ABI** (for example, `Ember 2.0.3`, `arm64-v8a`, or commit SHA).
- **Android environment** (Android version, device model, rooted vs. unrooted).
- **Affected component** (VPN routing, `ConfigBuilder`, deep links, subscription parser, WebView dashboard, or `libcore`).
- **Reproduction steps or proof of concept** (minimal profile link, subscription payload, Intent command, or network setup).
- **Security impact** (credential exposure, traffic/DNS leak, local privilege escalation, arbitrary file access, or RCE).

### Response Expectations

- **Initial acknowledgment:** within **72 hours**.
- **Triage & status update:** within **7 days** with severity assessment and remediation plan.
- **Coordinated disclosure:** once a fix is released, credit will be given in the release notes and advisory unless anonymity is requested.

## Scope

### In Scope

- **Intent, deep-link, and IPC handling:** exported activities, services, broadcast receivers, or `sn://` / `clash://` URI handlers that allow unauthorized profile injection, VPN state manipulation, or data exposure from untrusted apps.
- **Subscription & profile parsing:** remote code execution, path traversal, SSRF against internal listeners, or unintended config injection via malicious subscription responses or share links.
- **Traffic & DNS leaks:** routing bypasses where traffic or DNS queries escape the configured VPN/proxy scope unexpectedly (excluding documented Android OS behaviors).
- **Credential & storage protection:** exposure of proxy passwords, SSH keys, WireGuard private keys, or exported traffic logs to other unprivileged apps on the device.
- **Local WebView & Clash API (`127.0.0.1:9090`):** cross-site scripting (XSS), cross-origin abuse from external websites against the local Clash API, or unintended LAN exposure when *Allow Access from LAN* is disabled.

### Out of Scope

- **Expected HTTPS MITM behavior during proxy testing:** TLS handshake rejections (`certificate_unknown`) or certificate pinning blocks in third-party Android apps when routing through Burp Suite, mitmproxy, or OWASP ZAP on unrooted devices.
- **User-trusted CA certificates:** interception performed by a proxy whose CA certificate the user explicitly installed into Android's credential store.
- **Intentional LAN exposure:** network access to the mixed port or Clash API when the user explicitly enables **Allow Access from LAN** or sets an empty API secret on an untrusted network.
- **Malicious proxy servers:** traffic inspection or manipulation by an untrusted upstream proxy or subscription provider configured by the user.
- **Rooted device compromise:** attacks requiring existing root (`uid 0`) or ADB shell access on the target Android device.

## Upstream Vulnerabilities

Ember builds upon upstream open-source components:

- **[SagerNet/sing-box](https://github.com/SagerNet/sing-box)** — core proxy and TUN engine.
- **[MatsuriDayo/NekoBoxForAndroid](https://github.com/MatsuriDayo/NekoBoxForAndroid)** — base Android client architecture and `libcore` bindings.
- **[MetaCubeX/Yacd-meta](https://github.com/MetaCubeX/Yacd-meta)** — bundled local dashboard UI.

If a vulnerability originates strictly in an upstream protocol implementation (such as `sing-box` cryptography or wire parsing), reporting it directly to the upstream maintainers is encouraged so the entire ecosystem benefits. You are still welcome to notify Ember so bundled dependencies can be patched or updated promptly.

## Release Integrity & Signing Key Notice

- Official release APKs (`2.0.1` and newer) are signed with Ember's dedicated release key and published on [GitHub Releases](https://github.com/NonBytes/Ember/releases) together with SHA-256 checksums (`Ember-<version>-SHA256SUMS.txt`). Always verify the SHA-256 digest before installing.
- **Historical keystore notice:** commits up to `2.0.0` contained a legacy keystore file inherited during early setup whose passphrase was permanently lost. That key was retired in `2.0.1`, removed from tracking, and is never used to sign current releases. Android enforces signature matching on upgrades (`moe.nb4a`), so devices running `2.0.1+` will automatically reject APKs signed with any other key.
