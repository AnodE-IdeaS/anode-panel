<p align="right"><a href="README.fa.md">فارسی</a> · <b>English</b> · <a href="https://t.me/AnodE_IdeaS">Telegram</a></p>

# AnodE Panel

**AnodE Panel is a web panel for running a proxy server.** It is [S-UI](https://github.com/alireza0/s-ui) — the
sing-box panel by **alireza0** — with six more protocols built in (**mieru**, **Sudoku**,
**TrustTunnel**, **CottenDNS**, **Soar** and a **Telegram proxy**), Iran routing rules in the core, a page of their
own for every client, a redesigned interface, and an installer that can seamlessly take over an existing **F-UI** or **S-UI**
server without losing anything. *(Previously named F-UI.)*

Everything S-UI does, AnodE Panel still does: the same inbounds, clients, traffic limits, subscriptions,
routing, TLS and DNS pages. Your S-UI database works in AnodE Panel as it is.

- [Credits](#credits)
- [What AnodE Panel adds](#what-anode-panel-adds)
- [Install](#install)
- [Set up the new protocols](#set-up-the-new-protocols)
- [Iranian sites: direct or blocked](#iranian-sites-direct-or-blocked)
- [Connect: the client's page and Hiddify](#connect-the-clients-page-and-hiddify)
- [Update, back up, roll back](#update-back-up-roll-back)
- [Troubleshooting](#troubleshooting)
- [Changelog](#changelog)
- [For developers](#for-developers)

---

## Credits

AnodE Panel exists because of other people's work. Thank you to:

| Project | Author | What AnodE Panel uses | Licence |
|---|---|---|---|
| [S-UI](https://github.com/alireza0/s-ui) and [s-ui-frontend](https://github.com/alireza0/s-ui-frontend) | **alireza0** | The whole panel: backend, database, subscriptions, interface. AnodE Panel is S-UI 1.7.2 with additions. | GPL-3.0 |
| [sing-box](https://github.com/SagerNet/sing-box) | SagerNet | The proxy core inside the panel | GPL-3.0 |
| [hiddify-sing-box](https://github.com/hiddify/hiddify-sing-box), [Hiddify app](https://github.com/hiddify/hiddify-app), [ray2sing](https://github.com/hiddify/ray2sing) | Hiddify | The Sudoku implementation and the TrustTunnel inbound (the same code the Hiddify app runs), and the link formats AnodE Panel writes | GPL-3.0 |
| [mieru](https://github.com/enfein/mieru) | enfein | The mieru server | GPL-3.0 |
| [sing-trusttunnel](https://github.com/xchacha20-poly1305/sing-trusttunnel) ([Hiddify's branch](https://github.com/hiddify/sing-trusttunnel)) | xchacha20-poly1305, Hiddify | The TrustTunnel server (built in from source); the protocol is [TrustTunnel](https://github.com/TrustTunnel/TrustTunnel)'s | GPL-3.0 |
| [CottenDNS](https://github.com/WhiteDNS/CottenDNS) | WhiteDNS | The CottenDNS server (included in `third_party/cottendns`) | MIT |
| [Soar](https://github.com/getlantern/soar) | Lantern | The Soar server | Apache-2.0 |
| [paqet](https://github.com/hanselime/paqet) | hanselime | The `paqet` raw-TCP KCP server, adapted with a zero-CGo Linux `AF_PACKET` + kernel BPF socket backend | MIT |
| [mtg](https://github.com/9seconds/mtg) | 9seconds | The Telegram proxy (MTProto with fake TLS) | MIT |
| [Iran-sing-box-rules](https://github.com/Chocolate4U/Iran-sing-box-rules), [Iran-clash-rules](https://github.com/Chocolate4U/Iran-clash-rules), [Iran-v2ray-rules](https://github.com/Chocolate4U/Iran-v2ray-rules) | Chocolate4U | The lists of Iranian domains and IP ranges, downloaded daily (not included in AnodE Panel) | GPL-3.0 |
| [go-qrcode](https://github.com/skip2/go-qrcode) | skip2 | QR codes on the client's page | MIT |
| [Inter](https://github.com/rsms/inter) | Rasmus Andersson | The panel's Latin typeface, bundled so the panel looks the same on every system | SIL OFL 1.1 |
| [Vazirmatn](https://fonts.google.com/specimen/Vazirmatn) | Saber Rastikerdar | The panel's and client page's Persian variable typeface (weights 100–900), bundled so Persian renders the same on every system | SIL OFL 1.1 |

**If AnodE Panel is useful to you, please support the original developer of S-UI:
[donate.alireza0.dev](https://donate.alireza0.dev).** AnodE Panel would not exist without S-UI.

AnodE Panel is not affiliated with or endorsed by any of these projects. Problems in AnodE Panel should be reported
here, not to them.

---

## What AnodE Panel adds

### Six protocols

| Protocol | What it is | Why it helps | Needs a domain? | How clients connect |
|---|---|---|---|---|
| **mieru** | An encrypted TCP/UDP proxy that does not use TLS | Nothing looks like TLS or a known protocol, so TLS-based blocking does not apply. Every client gets its own login, so traffic is counted per client. Can listen on a port range. An optional traffic pattern (low entropy, printable nonces, padding, TCP splitting) changes how its packets look. | No | `mierus://` link |
| **Sudoku** | A proxy that shapes its bytes to look like low-entropy text, with an optional HTTP mask | Defeats filters that flag random-looking (encrypted) traffic. A fallback address sends anything that is not Sudoku to a real website, so active probes see an ordinary server. Custom byte layouts change its fingerprint. | No | JSON subscription |
| **TrustTunnel** | TCP and UDP carried inside ordinary HTTPS requests (HTTP/2 over TCP or HTTP/3 over QUIC) to your own domain | On the wire it is a browser-like HTTPS session to your site, with no proxy protocol inside TLS to spot. Without a login a visitor gets an ordinary refusal. Every client gets its own login, so traffic is counted per client. | Yes (a certificate for a domain pointing at the server) | `tt://` link (TrustTunnel apps); JSON subscription (Hiddify) |
| **CottenDNS** | A DNS tunnel: traffic travels inside DNS queries through public resolvers | Works when almost everything except DNS is blocked. Speaks the MasterDnsVPN protocol, so the Hiddify app's `masterdns` client connects to it. AES-256-GCM, up to 8 tunnel domains. | Yes (a delegated subdomain) | `masterdns://` link |
| **Soar** | A DNS tunnel with a pinned Ed25519 server key | Same use as CottenDNS; clients verify the server's key, and the app can find working resolvers in your country itself. | Yes (a delegated subdomain) | `soar://` link |
| **Proxy-Only SSH (`ssh`)** | Pure-Go SSH proxy server inside `sing-box` (no Linux OS accounts, no shell/exec/SFTP) | Gives every client an encrypted SSH tunnel with per-user traffic accounting and Iran routing without ever granting shell or server access (just like Hiddify Manager's proxy-only SSH). Supports optional UDP-over-TCP (UoT). | No | `ssh://` link & JSON subscription (AnodE) |
| **Paqet Raw-TCP (`paqet`)** | Raw-TCP KCP tunnel with XChaCha20-Poly1305 encryption in 100% pure Go (zero `libpcap` CGo) | Uses a Linux `AF_PACKET` socket with a **16-instruction kernel BPF filter (`SO_ATTACH_FILTER`)** so the kernel drops unrelated NIC traffic before Go wakes up; auto-detects NIC, IP, and gateway MAC, manages `iptables`, and exports a client/Iran-relay SOCKS5 entry directly into AnodE subscriptions. | No | Iran-relay / local client YAML + AnodE subscription (`PAQET / KCP`) |
| **Telegram proxy** | MTProto with fake TLS, served by mtg inside the core | Telegram works without any VPN app: the link opens in Telegram itself. The connection looks like HTTPS to a website you choose; anyone without a valid secret (a browser, a scanner, a censor's probe) is handed to that real website. TLS record sizes and traffic timing imitate a real web server, and replayed handshakes are refused. Every client gets its own secret, so traffic is counted per client. | Recommended (your own, pointing at the server) | `https://t.me/proxy` link, opened in Telegram |

### Light on the server

AnodE Panel stays one program with one sing-box core, like S-UI. A protocol costs nothing until an inbound
uses it: nothing listens and nothing runs in the background for protocols you do not use. The added
protocols are built from source into the same program and share the code sing-box already carries
(TrustTunnel uses the same QUIC and HTTP/2 code as Hysteria2 and naive), so the download and memory
use stay close to S-UI's. Options that cost bandwidth say so where you set them (mieru's low entropy
adds 15–100 %, and only for clients that ask for it).

### Iranian sites in the core

On **Rules**, choose what the server does with traffic to Iranian domains and to Iranian IP ranges:
no rule, **direct**, or **block**. Blocking keeps clients from reaching Iranian sites through your
server, which helps keep the server from being identified. Each client can be given its own choice in
its settings. The rules run in sing-box itself, ahead of your other rules, so they apply to every
protocol, every app and every kind of subscription. The lists are Chocolate4U's, downloaded next to
the database and refreshed every day while a rule is on.

### A page for every client

Opening a client's subscription link in a browser shows that client's page instead of the raw
subscription (apps still get the subscription from the same link):

- name, status, data used and left, and the end date (in the Persian calendar in Persian);
- subscription links in three variants — **Iran direct**, **Iran blocked** and **no routing** —
  each with a QR code. The variants carry the routing to the device: rule-sets in the JSON
  (sing-box, Hiddify) and Clash subscriptions, and a routing profile that Happ applies by itself;
- one-tap import buttons for Hiddify, Happ, v2rayNG, Streisand, sing-box and Clash;
- the Telegram proxy with an **Open in Telegram** button;
- every config on its own, with a QR code;
- the apps for Android, iPhone, Windows, macOS and Linux, with download links and steps;
- Persian and English, light and dark, in AnodE Panel's look. The page loads nothing from other sites.

Apps that show a profile's website (Hiddify, Happ) link to this page.

### Port 53 shared by every DNS tunnel

All DNS-tunnel inbounds on a server share UDP and TCP port 53 and are told apart by their domain.
Queries for any other domain go to a fallback you choose (**Other zones go to**), so an existing
**MasterDnsVPN** server keeps working behind AnodE Panel on `127.0.0.1:5300`, with its links unchanged.

DNS tunnels never connect to port 25 (to stop spam), and do not reach private addresses (your
server's local network and the panel itself) unless you turn on **Allow private addresses**.

### A redesigned interface

- A calmer look: floating sidebar grouped into Proxy / Routing / Panel, flat cards with thin borders,
  compact type.
- Light and dark themes, plus five accent colours (in the theme menu at the top right).
- Full Persian translation of everything AnodE Panel adds.
- Help text under each new protocol explaining what to set and how clients connect.

### An installer that respects what you already run

- **Takes over S-UI**: copies its database, so the panel address, login, inbounds, clients and
  subscription links stay the same. S-UI is stopped and disabled, not deleted.
- **Rolls back** to S-UI with one command.
- **Moves MasterDnsVPN behind AnodE Panel** with one command, keeping a backup of its config.
- Frees port 53 from systemd-resolved's stub listener without breaking the server's own DNS.
- Upgrades the database automatically on install and on every start.

---

## Install

**Requirements:** a Linux server (amd64 or arm64) with systemd, root access, and the ports you plan
to use open in the firewall.

### 1. Back up first (recommended)

If S-UI is running: in S-UI open **Home → Backup & Restore → Download Backup** and keep the file.
If MasterDnsVPN is running: `cp /root/server_config.toml /root/server_config.toml.bak`

### 2. Get the files

On the server,

```bash
bash <(curl -fsSL https://github.com/AnodE-IdeaS/anode-panel/releases/latest/download/anode-panel-install.sh)
```

If the server cannot reach GitHub, download `anode-panel-install.sh` and `anode-panel-linux-amd64.tar.gz` (or
`arm64`) from the [latest release](../../releases/latest) on your computer, copy both into one folder
on the server, and run:

```bash
cd /root && bash anode-panel-install.sh
```

The installer uses an archive placed next to it instead of downloading one.

### 3. What happens

- **S-UI found:** AnodE Panel asks to take it over, copies its database and starts in its place. Open the
  panel at the same address and sign in with the same username and password.
- **Fresh server:** AnodE Panel installs with a new database. Run `anode-panel` for the menu (admin login, panel
  address, logs).
- At the end the installer prints the panel address.

### Installer options

| Command | What it does |
|---|---|
| `bash anode-panel-install.sh` | Install or upgrade; takes over S-UI if it is installed |
| `bash anode-panel-install.sh --yes` | The same, without questions |
| `bash anode-panel-install.sh --masterdns-behind` | Move MasterDnsVPN from port 53 to `127.0.0.1:5300` |
| `bash anode-panel-install.sh --rollback` | Stop AnodE Panel, start S-UI again, put MasterDnsVPN back on port 53 |
| `bash anode-panel-install.sh --uninstall` | Remove AnodE Panel (S-UI and its database are left alone) |
| `bash anode-panel-install.sh --version=v1.7.2.0` | Install a specific release |

---

## Set up the new protocols

All six are added from **Inbounds → Add → Type**. After saving, attach clients to the inbound
(in the inbound's **Clients** field, or from the client's own page). Each client's links and
subscriptions then include it.

### mieru

1. **Type:** Mieru. Keep the suggested port or choose one.
2. **Transport:** TCP (works almost everywhere) or UDP (faster where UDP is not throttled).
3. **Extra port range** (optional), for example `30000-30100`: clients spread connections over these
   ports, which makes per-port blocking harder.
4. **Multiplexing (client):** leave on Default unless you know you need another level.
5. Under **Clients**, choose who can use it, and save.
6. Open the port in the firewall, for example `ufw allow 27459/tcp` (use `/udp` if you chose UDP, and
   open the range too if you set one).

Every client gets its own mieru username (the client's name) and password, shown on the client's
**Config** tab.

**Traffic pattern (optional, in the collapsed section of the mieru form).** It changes how mieru's
packets look, against filters that flag random-looking data. Leave fields empty and mieru picks them;
set a **Seed** to make its picks the same on every restart.

- **Nonce:** `Printable text` makes the start of each packet look like ASCII. Costs nothing.
- **Max middle / end padding** and **Split TCP packets:** change packet sizes and timing. Almost free;
  splitting adds a little delay and can target either all session packets or only the first packet
  of each TCP connection, with configurable fragment byte bounds (0–1024) and fragment count (2–16).
- **Low entropy:** hides the encrypted data among padding bits, so it no longer looks random. It costs
  bandwidth (+15 % at 56/64 up to +100 % at 32/64), and the server uses it only for clients that use
  it too: the mieru app does (the `mierus://` link carries the pattern), Hiddify does not yet.

Client and server do not need the same pattern; Hiddify clients keep working whatever you set here.
Because AnodE Panel uses mieru v3.41.0, older clients (mieru `<= v3.30.1` or mihomo `<= 1.19.23`) must
update before connecting.

### Sudoku

1. **Type:** Sudoku. A random **Key** is generated; every client of this inbound uses it.
2. **Encryption:** keep `chacha20-poly1305`.
3. **Traffic look:** `ASCII (looks like text)` is the usual choice.
4. **Min / Max padding:** extra random bytes per packet, in percent. The defaults (10–30) are fine.
5. **HTTP mask** (on by default) wraps the connection in HTTP-looking requests. Leave the mode on
   auto unless your network needs a specific one.
6. **Fallback address** (recommended), for example `127.0.0.1:80` or a website's address: any
   connection that is not Sudoku is sent there, so scanners see a normal web server.
7. **Custom byte layouts** (optional, shown for the entropy traffic looks): 8 letters with two `x`,
   two `p` and four `v`, for example `xpxvvpvv`, or press the dice. Several, separated by commas,
   are used in turn. They change Sudoku's fingerprint; clients get them through the JSON subscription,
   and the server still accepts the default layout while clients refresh.
8. Attach clients, save, and open the port.

Sudoku has no share link format yet, so clients get it through the **JSON subscription**.

### TrustTunnel

TrustTunnel needs a real certificate for a domain that points at this server, like any HTTPS site.

1. Under **TLS**, add a setting for your domain (for example `vpn.example.com`) with its certificate,
   or use the ACME option to get one from Let's Encrypt.
2. **Type:** TrustTunnel. Port **443** is the least suspicious.
3. **Listen on:** `TCP and UDP` (default), `TCP only (HTTP/2)` or `UDP only (HTTP/3)`. Where UDP is
   throttled, TCP is the safe choice; **Clients use HTTP/3** decides which one the links ask for.
4. **HTTP/3 congestion control:** BBR (default) suits most links; Cubic or Reno are gentler.
5. **Anti-DPI in TrustTunnel apps** (optional): asks the TrustTunnel apps to split their TLS hello.
6. Choose the TLS setting from step 1, attach clients, save, and open the port
   (`ufw allow 443/tcp` and `ufw allow 443/udp`).

Each client gets its own login (the client's name and a password, on its **Config** tab). The
TrustTunnel apps (Android, iPhone, macOS and Windows; a command-line client on Linux) import the
`tt://` link from the client's page; the Hiddify app gets TrustTunnel from the JSON subscription.

### DNS records for CottenDNS and Soar

A DNS tunnel needs a **subdomain delegated to your server**. Use a different subdomain for each
tunnel. For example, with `ns1.example.com` already pointing at your server:

| Name | Type | Value |
|---|---|---|
| `ns1.example.com` | A | your server's IP |
| `c.example.com` | NS | `ns1.example.com` |
| `s.example.com` | NS | `ns1.example.com` |

Do **not** proxy these records through Cloudflare (grey cloud, DNS only). Open port 53 for **both**
UDP and TCP:

```bash
ufw allow 53/udp && ufw allow 53/tcp
```

### CottenDNS

1. **Type:** CottenDNS. Port 53 and a 32-character **Encryption key** are filled in for you.
2. **Tunnel domains:** your delegated subdomain, for example `c.example.com` (up to 8).
3. **Resolvers in the link:** `auto` lets the app find working public resolvers. You can list your
   own instead, for example `8.8.8.8, 1.1.1.1`.
4. **Other zones go to:** if another DNS tunnel (such as MasterDnsVPN) runs on this server, put its
   address here, for example `127.0.0.1:5300`. Otherwise leave empty.
5. Optional: **Allowed ports** (for example `80,443`) limits where clients may connect;
   **Max sessions** limits simultaneous tunnels.
6. Attach clients and save.

### Soar

1. **Type:** Soar. Port 53 and a **Private key** are filled in; the **Public key** shown under it is
   what clients pin (it is put in their links for you).
2. **Tunnel domain:** your delegated subdomain, for example `s.example.com`.
3. **Resolvers in the link:** `auto`; **Resolver discovery country:** `ir` (lets the app look for
   resolvers that work from Iran).
4. **Other zones go to:** as for CottenDNS.
5. Attach clients and save.

### Telegram proxy

1. **Type:** MTProto. Port **443** is the least suspicious; any free port works.
2. **Posed-as website (domain):** the site the connection pretends to be. Best: a domain of your own
   whose A record points at this server, for example `www.example.com`. A well-known site you do not
   control also works but is easier to spot (its real IPs are not yours).
3. **Website address / port** (optional): where visitors who are not Telegram are sent. Empty means
   the domain itself on port 443. With your own domain, run a small real website on another port of
   this server (for example nginx with a Let's Encrypt certificate on `127.0.0.1:8443`) and enter
   `127.0.0.1` and `8443`: the server then answers browsers and probes exactly like that website.
4. **Record sizes like a real web server (DRS):** keep on. **Pages to imitate** (optional): one or
   two `https://` pages of that site, which mtg fetches now and then to shape its traffic like it.
5. **Reach Telegram over:** IPv4 first unless your server has good IPv6.
6. Attach clients, save, and open the port (`ufw allow 443/tcp`).

Each client gets its own secret (on the client's **Config** tab) and its own link. The link is not
put in subscriptions, which proxy apps cannot use it from; it is on the client's page with an
**Open in Telegram** button and a QR code, and in the panel's QR dialog. Connections to Telegram go
through sing-box's routing, so a rule that sends traffic out through WARP or another server applies
to them too.

### Keeping MasterDnsVPN working (if you already run it)

MasterDnsVPN and AnodE Panel cannot both listen on port 53, so AnodE Panel listens and passes MasterDnsVPN's
queries on. Do these two steps back to back, because port 53 is unanswered in between:

```bash
bash anode-panel-install.sh --masterdns-behind      # MasterDnsVPN moves to 127.0.0.1:5300
```

Then immediately add a CottenDNS or Soar inbound with **Other zones go to** = `127.0.0.1:5300`.
Your existing MasterDnsVPN domain and links keep working unchanged. Test:

```bash
dig @YOUR_SERVER_IP test.r.example.com TXT    # answered by MasterDnsVPN through AnodE Panel
dig @YOUR_SERVER_IP test.c.example.com TXT    # answered by CottenDNS
```

---

## Iranian sites: direct or blocked

1. Open **Rules**. The **Iranian sites and IPs** card is at the top.
2. Set **Iranian domains** and **Iranian IP ranges** to **Direct**, **Block** or **No rule**, and
   save. The core restarts once; the lists download in the background and the rules start working
   as soon as they are in place (**Update lists now** fetches them at once).
3. For a client that needs something else, open the client and set **Iranian sites** to its own
   choice (**As the server** follows the card). Sudoku and the DNS tunnels share one key for all
   clients, so only the server-wide choice applies to them.

The server needs to reach `raw.githubusercontent.com` or `cdn.jsdelivr.net` to download the lists.

On the user's side, the client's page offers the **Iran direct** subscription: Iranian sites then
open on the device without going through the server at all (JSON and Clash subscriptions carry the
rules; Happ gets them as a routing profile; in other apps use their own Iran routing setting).

---

## Connect: the client's page and Hiddify

- **The client's page (easiest):** in the client list open the QR dialog and press **Client's page**,
  or send the client their subscription link: opened in a browser it shows the page, with one-tap
  import buttons, QR codes, the Telegram proxy and instructions for every system.
- **Subscription (recommended):** copy the client's **JSON subscription** link from the client's
  QR code dialog (the QR icon in the Clients list) and add it in Hiddify (**+** → paste). It carries every protocol, including Sudoku and TrustTunnel.
  After changing inbounds, refresh the profile in Hiddify.
- **Single links:** each client's page lists a `mierus://`, `masterdns://` or `soar://` link per
  inbound. Copy one into Hiddify. TrustTunnel's `tt://` link is for the TrustTunnel apps.
- The normal (base64) subscription carries mieru, TrustTunnel, CottenDNS and Soar links (apps skip
  the ones they cannot read). The Clash subscription skips the new protocols, because Clash has no
  equivalent outbounds.

DNS tunnels are much slower than the other protocols. Use them when the others are blocked.

---

## Update, back up, roll back

- **Update:** run the install command again (or copy the new files from the
  [latest release](../../releases/latest) and run `bash anode-panel-install.sh`). The database is backed up first to
  `/usr/local/anode-panel/db/anode-panel.db.before-<version>`.
- **Back up / restore:** **Home → Backup & Restore**. A backup from S-UI can be restored into AnodE Panel;
  it is upgraded automatically and every client gets mieru and TrustTunnel logins. The database being replaced is
  kept next to it as `anode-panel.db.backup-<date>`.
- **Roll back to S-UI:** `bash anode-panel-install.sh --rollback`.

| What | Where |
|---|---|
| Program | `/usr/local/anode-panel/sui` |
| Database | `/usr/local/anode-panel/db/anode-panel.db` |
| Service | `anode-panel.service` (`systemctl status anode-panel`, `journalctl -u anode-panel -f`) |
| Menu | `anode-panel` |
| Installer state and MasterDnsVPN backup | `/etc/anode-panel/` |

---

## Troubleshooting

| Symptom | Fix |
|---|---|
| Saving a mieru inbound fails with `converting NULL to string` | Clients copied from S-UI have no mieru login yet. Fixed in current releases; on an older one run `/usr/local/anode-panel/sui migrate && systemctl restart anode-panel`. |
| Hiddify: `initialize outbound/masterdns…: resolvers "auto" … needs smart_pool` | Fixed in current releases (the JSON subscription turns the pool on). Refresh the subscription in Hiddify. |
| A DNS-tunnel inbound will not start | Something else holds port 53: `ss -lunp 'sport = :53'`. For MasterDnsVPN run `--masterdns-behind`; the installer frees systemd-resolved's stub itself. |
| DNS tunnel connects but no traffic | Check the NS record with `dig NS c.example.com`, make sure the records are not proxied, and that TCP **and** UDP 53 are open. |
| The panel's own update button finds nothing | Use the installer to update; releases may keep the same version number. |
| Iran rules saved but not working | On **Rules**, check that both lists show a date. If not, press **Update lists now** and look at the error under it: the server must reach `raw.githubusercontent.com` or `cdn.jsdelivr.net`. |
| TrustTunnel inbound will not save or start | It needs a TLS setting; choose one under **TLS** on the inbound. `journalctl -u anode-panel -n 50` shows the reason if the certificate cannot be read. |
| TrustTunnel app or Hiddify cannot connect | The certificate must be valid for the domain clients connect to (or turn on *insecure* in the TLS setting's client part for a self-signed one). For HTTP/3, UDP must be open on the port; switch **Listen on** to TCP if UDP is blocked. |
| mieru: saving fails with `traffic pattern` | A value is out of range (nonce bytes 0–12, padding 0–255, pause 0–100 ms). Correct it or clear the field. |
| Telegram proxy link does nothing | Open it on a device with Telegram installed. If Telegram shows the proxy as unavailable, check the port is open and the client is attached to the MTProto inbound; check the server's clock (fake TLS refuses clients whose time is far off). |

Logs: `journalctl -u anode-panel -n 100 --no-pager`.

---

## Changelog

Every release updates both this file and [README.fa.md](README.fa.md); CI automatically enforces matching changelog entries and publishes them to the GitHub Release notes.

### v1.7.3.0 (2027-01-01)

Synced upstream **S-UI** (`d653cdfd`) and additional packages (**Soar `v0.2.7`**, **Paqet `364edbb0` / `kcp-go v5.7.14`**), removed deprecated `gfk`, added **Proxy-Only SSH**, wired **Paqet** directly into client subscriptions, and added **Cloudflare MASQUE / Aether** links on every client's page.

- **Proxy-Only SSH (`ssh`) inbound (`core/protocol/ssh`, `SSH.vue`, `util/fuiSSH.go`):** 100% pure-Go SSH proxy server (`golang.org/x/crypto/ssh`, zero new dependencies, zero Linux OS user accounts, zero `/etc/ssh/sshd_config` changes). Accepts **only** `direct-tcpip` forwarding (and optional UDP-over-TCP) while explicitly rejecting `session`, `shell`, `exec`, `sftp`, and `tcpip-forward` so clients have zero server access; auto-generates an Ed25519 host key if omitted, back-fills per-client SSH logins on migration with full per-user traffic accounting & Iran routing, and emits `ssh://` links and native `sing-box` `"type": "ssh"` JSON outbounds for AnodE.
- **Paqet subscription integration & update (`364edbb0`, `kcp-go v5.7.14`):** made `paqet` self-contained (moved Linux `iptables` `NOTRACK`/`RST`-drop helper directly into `core/protocol/paqet/firewall_linux.go`), added `client_addr` / `client_user` / `client_pass` fields in `Paqet.vue`, made `paqet` attachable to clients, and emitted a `socks5://` link + `sing-box` outbound (`PAQET / KCP` in AnodE) so Paqet Iran-relays and local Paqet clients appear directly in AnodE's proxy list.
- **Cloudflare MASQUE / Aether (`?format=masque` & Client Page):** added a zero-VPS Cloudflare MASQUE endpoint returning native `aether://` links (HTTP/3 Auto-Scan, HTTP/2 + TLS Fragment for UDP-blocked networks, and MASQUE + WireGuard) and a 1-tap **Open in AnodE** / Copy / QR block inside the client subscription page's **Serverless & Rescue Mode** card.
- **Removed `gfk` (`gfw_resist_tcp_proxy`):** cleanly removed `gfk` backend, frontend form, UPSTREAM pin, and patches since upstream declared it non-functional, keeping the binary even leaner.
- **Upstream sync (`S-UI d653cdfd`, `Soar v0.2.7`):** pulled upstream S-UI fixes (Naive in Clash subscriptions, Naive client network matching, VMess link parsing hardening, default Chrome fingerprint on REALITY links) and upgraded **Soar** to `v0.2.7`.

### v1.7.2.1 (2026-12-30)

Added two high-speed, zero-CGo raw-TCP tunnel protocols (**GFW-Resist Raw-TCP `gfk`** and **Paqet Raw-TCP KCP `paqet`**) plus **Serverless & Rescue Mode** on subscriptions and client pages — engineered for maximum speed and minimal server resource usage.

- **GFW-Resist Raw-TCP (`gfk`) inbound:** vendored `GFW-knocker/gfw_resist_tcp_proxy` (`go implementation`, commit `bbc9c6de`) directly into AnodE Panel's sing-box core in 100% pure Go; reuses sing-box's existing `sagernet/quic-go` (no duplicate QUIC stack), automatically manages `iptables` `NOTRACK` + kernel-RST suppression rules, routes SOCKS5 through sing-box while allowing `127.0.0.1` loopback forwarding for per-user accounting, and includes a panel form with a 1-click copyable client YAML generator.
- **Paqet Raw-TCP KCP (`paqet`) inbound:** vendored `hanselime/paqet` (commit `b2afa364`, the engine behind Paqet Tunnel Manager) with a custom **100% pure-Go Linux `AF_PACKET` socket backend (zero `libpcap` CGo)** and a **kernel-level classic BPF filter (`SO_ATTACH_FILTER`)** that drops unrelated NIC packets inside the kernel before waking Go; auto-detects the default network interface, local IPv4, and gateway MAC from `/proc/net/route` & `/proc/net/arp`, auto-manages `iptables`, supports `forward_only` loopback accounting, and provides a 1-click Iran-relay / client YAML generator.
- **Serverless & Panel Rescue subscriptions (`sub/fuiServerless.go`):**
  - **Reach Blocked Panel Inbounds via Serverless (`?format=json&serverless=1[&mode=segment|record|disorder][&edge=188.114.99.0]`):** upgrades a client's sing-box JSON subscription so every TLS outbound dials with native sing-box TLS fragmentation (and optional clean CDN edge IP fronting on WS / XHTTP / HTTPUpgrade / gRPC while keeping original SNI & `Host`), plus appends a `Serverless · Direct Internet` fallback node.
  - **Direct Serverless → Free Internet (`?format=serverless[&iran=direct|block|none][&mode=segment|record|disorder]`):** generates a standalone zero-VPS sing-box profile with clean Cloudflare DoH bootstrap (`188.114.99.0`), QUIC rejection, native TLS fragmentation, and Iran routing.
  - **Client subscription page:** added a dedicated **Serverless & Rescue Mode** card with 1-tap **Open in AnodE**, Copy, and QR buttons for both Serverless Relay and Direct Serverless.
- **Zero idle overhead:** `gfk` and `paqet` remain completely dormant (zero sockets, zero goroutines, zero `iptables` rules, zero RAM) unless an operator creates an inbound of that type.

### v1.7.2.0 (2026-12-29)

Synced to upstream **S-UI v1.7.2** (`s-ui` + `s-ui-frontend`) and **sing-box v1.14.12**, updated Sudoku's transport with upstream multiplex stability & memory-cap fixes, and refreshed bundled fonts (TrustTunnel `5ee19eb`, CottenDNS `ac8e86e`, mieru `v3.41.0`, Soar `v0.2.6`, Telegram proxy `mtg v2.3.0`, and `gobwas/ws v1.6.1` are already at their latest stable versions).

**Upstream S-UI v1.7.2:**
- **Core & dependencies:** upgraded `sing-box` to **v1.14.12** (`sing-quic v0.7.2`) and updated Go and frontend dependencies.
- **Security:** stripped Hysteria2 directory file-serving masquerades when restoring a backup database so a crafted backup cannot expose host files (re-configure manually after restore if needed).
- **Bug fixes:** dropped `max_hop_interval` on Hysteria2 realm outbounds and skipped empty `ports` entries in Clash subscriptions.
- **Frontend improvements:** added missing `sing-box 1.14` options across forms plus a built-in **JSON editor** on modals, moved optional fields into compact **Options menus**, added a standalone **Tailscale** exit-node switch and options, moved Routing and DNS save buttons directly beneath the settings they save, and fixed missing/incorrect translations (including Persian).

**AnodE Panel protocol & asset updates:**
- **Sudoku (`hiddify-sing-box` `c44e968` → `aa7388a`, commit `565ca06c`):** bundled Hiddify's bounded `recvqueue` package so multiplexed Sudoku connections cap queued unread data at 4 MB per stream (8 MB per tunnel) and evict stalled streams after 5 seconds instead of hanging other streams or leaking unbounded memory; enforced real read/write deadlines on queued streams, made split HTTP-mask session close non-blocking on dead networks, added a 1-second write deadline on WebSocket close frames, and fixed a nil-connection crash on failed WebSocket REALITY TLS handshakes.
- **Bundled variable fonts:** updated **Inter** (`6.0.0` → `6.0.1`) and **Vazirmatn** (`6.0.0` → `6.0.1`).
- **Installer:** updated `anode-panel-install.sh` to recognize S-UI up to `1.7.2` for seamless takeover.

### v1.7.1.3 (2026-12-27)

Full rebrand from **F-UI** to **AnodE Panel** (`AnodE-IdeaS/anode-panel`) with a new vector favicon & logo matching the [AnodE](https://github.com/AnodE-IdeaS/anode) client app.

- **New AnodE Panel favicon & brand artwork:** designed a crisp vector SVG icon matching the AnodE client app (deep navy rounded badge with cyan-to-violet glowing "A" monogram and warm gold-amber orbital swoosh), shipped as both `favicon.svg` and multi-resolution `favicon.ico` (16/32/48/64px) with cache-busting links in `index.html`, PWA icons (`192px` / `512px`), sidebar logo, and inline SVG on the client's subscription page.
- **Complete rebrand to AnodE Panel:** renamed panel title, sidebar brand, client page header/footer, Linux systemd unit (`anode-panel.service`), install path (`/usr/local/anode-panel`), CLI menu (`/usr/bin/anode-panel`), release archives (`anode-panel-linux-{amd64,arm64}.tar.gz`), and installer (`anode-panel-install.sh`).
- **Seamless takeover from both F-UI and S-UI:** `anode-panel-install.sh` automatically detects an existing `F-UI` (`/usr/local/f-ui`) or `S-UI` (`/usr/local/s-ui`) server, copies its database (plus cached Iran rule-sets and MasterDnsVPN state when migrating from F-UI), disables the old service without deleting it, and supports `--rollback` back to either one.
- **AnodE companion client on the client's page:** added **AnodE** as the top recommended client across Android, Windows, macOS, and Linux alongside Hiddify, with an `AnodE / Hiddify` one-tap import button.
- **Automated bilingual changelog CI:** added `scripts/changelog.py` and `.github/workflows/docs-check.yml` to enforce matching English & Persian changelog entries, strict RTL/LTR formatting, and automatic GitHub Release notes sync.

### v1.7.1.2 (2026-12-26)

- Bundled Google Fonts' **Vazirmatn Variable** typeface (`@fontsource-variable/vazirmatn` v6.0.0, weights `100–900`, SIL OFL 1.1) into both the panel frontend (replacing the static Regular-only file) and the embedded client subscription page so Persian text renders consistently across every OS and browser without external font requests.

### v1.7.1.1 (2026-12-26)

Updated every F-UI protocol addition and bundled asset to its latest upstream version (CottenDNS `ac8e86e`, Telegram proxy `mtg v2.3.0`, and `go-qrcode` were already at latest):

- **Sudoku (`hiddify-sing-box` `c44e968`, Sudoku v0.5.2 codec):** switched to pooled buffers for much lower memory per connection, answered the original client's multiplex ping (preventing 15-second disconnects), stopped idle HTTP mask tunnels from waking 200 times per second, wrapped routed TCP/UoT streams with `deadline.NewConn` / `deadline.NewPacketConn` so sniffing never breaks Sudoku on slow links, and propagated half-close (`NewDuplexConn`, `Upstream`/`WriterReplaceable`, macOS/iOS fix).
- **TrustTunnel (`hiddify/sing-trusttunnel` `hiddify` branch `5ee19eb`):** added `NeedAdditionalReadDeadline` so sing-box sniffing (and domain-based Iran routing) works on TrustTunnel connections, increased HTTP/2 server receive buffers to 16 MB/conn and 4 MB/stream for much faster uploads, preserved client UDP source addresses in replies, added dead HTTP/2 connection detection, and updated `tturl` v1/v2 emission.
- **mieru (`v3.38.2` → `v3.41.0`):** added the new TCP fragment traffic-pattern controls (`target`, `minLen`, `maxLen`, `maxFragments`) to the panel form and links, tuned UDP retransmission, fixed UDP close data loss, stuck UDP open-session, goroutine leaks on restart, and private-IP egress bypass, added idle TCP cleanup, and optimized outbound memory allocation. Note: mieru `v3.41.0` requires clients newer than mieru `v3.30.1` or mihomo `1.19.23`.
- **Soar (`v0.2.4` → `v0.2.6`):** major server-side reliability improvements for slow resolvers — holds a TLS stream's first record on port 443 and redials on slow tunnels, and adapts retransmission timeout up to 10 s based on ack RTT.
- **Dependencies & assets:** updated `gobwas/ws` (`v1.4.0` → `v1.6.1`, fixing GHSA-w3c3-gp3p-3wxm and adding SIMD masking + RFC 6455 hardening) and the bundled **Inter** variable font (`5.3.1` → `6.0.0`).

### v1.7.1.0 (2026-12-26)

Synced to upstream **S-UI v1.7.1** (from v1.6.11) and **sing-box v1.14.11**.

**Upstream S-UI v1.7.0 – v1.7.1:**
- Upgraded sing-box core to **v1.14.11** (via v1.14.10) and Go to **1.27.5**, adding the `http2legacy` build tag to keep HTTP/2 connection reuse and reset working.
- Moved route rules, DNS servers, and DNS rules into dedicated database tables with per-item editing, rule naming, drag-and-drop table reordering, and individual enable/disable toggles.
- Added hot-reloading for route rules, rule-sets, and DNS changes without restarting the sing-box core, plus pre-save validation so invalid routing configs are rejected before being stored.
- Auto-detected rule-set format from URL extensions during import.

**Upstream S-UI v1.6.12:**
- Added changes-log management: clear all entries, enable or disable logging, and configure retention age.
- Added OpenVPN (`.ovpn`) and WireGuard (`.conf`) endpoint import, OpenVPN QR codes, and OpenVPN TLS enhancements.
- Cloned inbounds now save disabled by default and keep multi-domain ports in step; disabled inbounds remain disabled when changing protocol type in the form.
- Hardened subscriptions: drop proxies and outbounds a client lacks from Clash and JSON templates, rename colliding external node tags, match domain rule-sets before IP rule-sets in JSON subscriptions, restore pinned self-signed certificate fingerprints in Clash, and cap external subscription size, headers, and nesting depth.
- Security and reliability improvements: database-backed panel sessions (revoked on logout, password change, or CLI reset), per-IPv6 `/64` login rate limiting, stricter CSRF/SameOrigin/domain/trusted-proxy checks, immediate disconnection of removed or re-keyed user sessions across protocols, safe backup restore (stripping host-writing options with automatic rollback on failure), and preserving operator-edited service unit files across in-panel updates.

**F-UI changes:**
- Integrated F-UI's core Iran routing rules into S-UI v1.7's `buildConfig` and `detached.Go` lifecycle so hot-reloaded routing keeps Iran rules active.
- Preserved custom `Profile-Web-Page-Url` subscription headers configured by the operator instead of overwriting them with the default client page URL.
- Updated `f-ui-install.sh` to recognize S-UI up to `1.7.1` and to keep the shipped `f-ui.service` copy beside the binary for safe in-panel updates.
- Refreshed all F-UI patches and `FuiIranRules` for S-UI v1.7.1 compatibility.

### v1.6.11.0 (2026-12-13)

Synced to upstream **S-UI v1.6.11** and **sing-box v1.14.9**.

- Added **Trusted Proxies** setting (`X-Forwarded-*` headers are trusted only from configured proxies; loopback by default).
- Added stale-page config save protection (`configStamp`) and automatic page reload after a restore or restart.
- Added interactive admin password reset with confirmation and CLI/script TLS certificate & key path configuration.
- Preserved Hysteria2 Gecko/BBR options in external links and Naive UDP-over-TCP in share links.

### v1.6.10.5 (2026-12-09)

- Apps identifying as **Hiddify** (including AnodE) now automatically receive the sing-box JSON subscription so Sudoku and TrustTunnel reach them out of the box.
- Added `?format=links` to explicitly request plain links regardless of the app's User-Agent.
- Added retry logic in CI for transient Go module proxy errors.

### v1.6.10.4 (2026-12-09)

- Added **TrustTunnel** inbound built from Hiddify's `sing-trusttunnel`, serving HTTP/2 (TCP) and HTTP/3 (QUIC) from one TLS config, with per-client logins (automatically back-filled for existing clients), `tt://` share links, and Hiddify JSON subscriptions.
- Added optional **mieru traffic pattern** configuration (printable nonces, padding, TCP splitting, low entropy) in the panel form and `mierus://` links.
- Added **Sudoku custom byte layouts** (`custom_tables`) in the panel form and JSON subscriptions.

### v1.6.10.3 (2026-12-08)

- Added **Telegram proxy (MTProto with fake TLS)** powered by `mtg` v2 inside the core, with per-client secrets, dynamic record sizing (DRS), doppelganger site imitation, replay protection, and `https://t.me/proxy` links.
- Added **Iranian sites and IPs routing** directly in the sing-box core (`Direct`, `Block`, or `No rule`) with per-client overrides and daily refreshed Chocolate4U rule-sets.
- Added **a dedicated page for every client** when opening a subscription link in a browser: usage and expiry (with Persian calendar in Persian), three Iran-routing subscription variants (`direct`, `block`, `none`) for JSON, Clash, and Happ, one-tap app import buttons, per-config QR codes, Telegram proxy button, and bilingual light/dark themes.

### v1.6.10.2 (2026-12-08)

Initial F-UI release, based on **S-UI v1.6.10**.

- Added **mieru**, **Sudoku** (from `hiddify-sing-box`), **CottenDNS** (MasterDnsVPN-compatible), and **Soar** (Ed25519 key-pinned) inbounds with panel forms, share links, and JSON outbounds.
- Added a shared UDP/TCP **port 53 multiplexer** for all DNS tunnels with domain-based routing, fallback forwarding for standalone MasterDnsVPN (`127.0.0.1:5300`), and port-25 / private-IP protection.
- Redesigned the panel interface with a grouped floating sidebar, flat cards, bundled Inter and Vazirmatn fonts, light/dark themes with five accent colours, and full Persian translations.
- Added automatic database migration on every start and `f-ui-install.sh` with S-UI takeover, `--rollback`, `--masterdns-behind`, `--uninstall`, and automatic port-53 cleanup from `systemd-resolved`.
- Set up automated GitHub Actions CI/CD for static Linux `amd64` and `arm64` releases.

---

## For developers

This repository holds only AnodE Panel's own work. The full source is assembled from upstream at the commits
pinned in [`UPSTREAM`](UPSTREAM):

| Path | What |
|---|---|
| `UPSTREAM` | S-UI, S-UI frontend, hiddify-sing-box (Sudoku), Hiddify's sing-trusttunnel and CottenDNS commits, and the Inter and Vazirmatn font packages |
| `fui/` | Files AnodE Panel adds or replaces, at their place in the tree |
| `patches/*.patch` | AnodE Panel's edits to upstream files, applied in name order |
| `i18n/en.block`, `i18n/fa.block` | AnodE Panel's interface strings in English and Persian |
| `scripts/assemble.sh` | Fetches upstream, renames S-UI to AnodE Panel, copies `fui/`, applies the patches |
| `scripts/ci.sh` | Verifies changelogs, assembles, tests and builds for linux amd64 and arm64 |
| `scripts/changelog.py` | Enforces matching English/Persian changelogs & RTL tags and builds GitHub Release notes |

```bash
scripts/assemble.sh      # full source in ./src
```

Every push to `main` (and to `dev`, which builds and tests without releasing) builds on GitHub Actions. The build log is published on the
[`ci-logs`](../../tree/ci-logs) branch (`ci.log`, `STATUS`), and every successful build refreshes the
release named after the version with `anode-panel-linux-amd64.tar.gz`, `anode-panel-linux-arm64.tar.gz`,
`SHA256SUMS` and `anode-panel-install.sh`.

The Go module path stays `github.com/alireza0/s-ui`, so following S-UI means moving `SUI_COMMIT`
and refreshing the patches. S-UI's original README is kept in the built source as `README.s-ui.md`.

**Licence:** GPL-3.0, like S-UI. Included components keep their own licences (see [Credits](#credits)).
