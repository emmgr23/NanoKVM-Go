# KVM Rigel

Rigel is an unofficial firmware for the Sipeed **NanoKVM Go+**, made of two
layers, with an iPhone, iPad and Mac app beside it:

- **Orion**, the base layer: kernel, device tree and system settings, so the
  KVM starts every time, restarts by itself when it freezes, and keeps the
  reason of a failed start.
- **Rigel**, the app layer: the server, the web page and the touchscreen app,
  built on Sipeed's [NanoKVM-Go](https://github.com/sipeed/NanoKVM-Go) 0.2.7.
  It keeps everything Sipeed's firmware does and adds a new touchscreen
  interface, a reworked web page and many tools.
- **KVM Remote**, a separate app by the same developer for iPhone, iPad,
  iPhone Duo and Mac, which can pair with the KVM from its screen.

Rigel is not made or supported by Sipeed. It is developed and tested on one
NanoKVM Go+. The NanoKVM Go (without +) has not been tested.

<p align="center">
  <img src="docs/assets/rigel/touchscreen.webp" alt="Screens that only Rigel and Orion have on the NanoKVM Go+ touchscreen: Orion start screen, AI activity on the home screen, AI approval, AI asking for a password, AI trust level, Memory, pairing with KVM Remote, paired devices, alert from the Mac, computer page, one-touch update, Tailscale and NetBird" width="100%">
</p>

## Contents

- [Why this firmware](#why-this-firmware)
- [Why two layers](#why-two-layers)
- [Official firmware and Rigel side by side](#official-firmware-and-rigel-side-by-side)
- [What Rigel adds](#what-rigel-adds)
- [Orion base](#orion-base)
- [Install](#install)
- [Updates](#updates)
- [Backup and restore](#backup-and-restore)
- [Your own HTTPS certificate](#your-own-https-certificate)
- [Go back to the official firmware](#go-back-to-the-official-firmware)
- [KVM Remote app](#kvm-remote-app)
- [Build from source](#build-from-source)
- [Reporting a problem](#reporting-a-problem)
- [Discord](#discord)
- [Other apps by emmgr](#other-apps-by-emmgr)
- [License](#license)

## Why this firmware

On the developer's NanoKVM Go+ with Sipeed's firmware, the KVM sometimes
stayed on the Sipeed logo after being plugged in, and only unplugging it again
brought it back. Nothing was left to tell why: the kernel's messages are lost
at each reset.

**The freeze on the logo is not fixed yet: its cause has not been found.**
What Orion changes is that the KVM no longer stays frozen. If the server and
the screen app are not ready 120 s after power on, Orion restarts the KVM by
itself (3 times at most in a row). On 26 and 27 Dec 2026 a start froze on the
logo on the developer's KVM: Orion restarted it after 120 s, with no one
touching it, and it came back online. The 27 Dec record shows that systemd,
the program that starts all the others, had stopped with nothing left to do
while only 4 of its services were running. Since Rigel 0.3.7 the next freeze is
recorded in full (see [Orion base](#orion-base)) so the cause can be found.

Orion was written first, to make those starts visible and to get out of them
alone. What it has caught since then, on that KVM:

- a start that died in the initramfs on 20 Dec 2026
  (`Attempted to kill init`), right after the file system replayed its
  journal; Sipeed's start script opens a shell there and waits forever, Orion's
  repairs the file system and tries again;
- system files read back wrong from the internal storage three times
  (24, 25 and 26 Dec 2026), then read right again later, which points to the
  storage chip; Rigel now checks every system file each day and reads a file
  again before calling it damaged;
- the time service crashing at start-up, which left the KVM on a wrong date;
  it is now restarted when it stops.

Rigel came next: the touchscreen and the web page of Sipeed's firmware work,
but are hard to use on the small screen and spread over few pages. Rigel
rebuilds both, and adds what was missing for daily use: Wi-Fi chosen on the
screen, updates that undo themselves, several virtual drives, macros, a log
kept for 3 days, a backup of settings and firmware.

## Why two layers

The two layers change at different speeds and carry different risks.

- **Orion touches what can stop the KVM from starting** (kernel and device
  tree), so it changes rarely, is tested alone, and can be removed alone from
  **Settings, About, Orion base**. It never writes Sipeed's boot loader
  (`boot.bin`, `uboot.bin`), so the flash button recovery always stays.
- **Rigel changes often** and stays a branch of Sipeed's NanoKVM-Go: Sipeed's
  new versions are merged into it, and its own updates never rewrite the
  kernel. If an update goes wrong, Rigel installs the previous version again
  after 5 minutes, while Orion still guards the start.

So a Rigel update cannot break the start of the KVM, and a kernel change does
not wait for a Rigel release.

## Official firmware and Rigel side by side

| | Sipeed firmware 0.2.7 | Orion and Rigel |
| --- | --- | --- |
| KVM frozen at start | stays on the logo until unplugged | hardware watchdog restarts it; start-up guard after 120 s |
| Why a start failed | lost at reset | written to reserved memory, read in **About** |
| Start script that cannot go on | opens a shell and waits | restarts after 3 s; repairs the file system and tries again |
| Touchscreen | Sipeed's interface | new interface in 9 languages (Sipeed's one is one switch away) |
| Web settings | Sipeed's pages | one page per setting, search, 21 languages |
| Updates | Sipeed's releases | Rigel releases, notice on the screen, automatic return if one fails |
| Damaged system files | not checked | daily fingerprint check of every system file |
| Systemd journal | 8 files; the start of every boot, dated before the clock is set, deleted first | 512 MB, every boot kept from its first second |
| Settings backup | | Rigel's and the KVM's own settings in one file, restore asks for the password |

Everything Rigel adds is listed below.

## What Rigel adds

Every feature is explained in the KVM itself, in **Settings, Rigel guide**.
**Tested** means checked step by step on the developer's KVM. **Beta** means it
runs there but has not been checked step by step, or on other setups yet.

### Touchscreen

| Feature | Status |
| --- | --- |
| Rigel touchscreen interface, in 9 languages, with a switch back to Sipeed's | tested |
| Home screen: the computer on one line (name, system, resolution, frame rate), then address, KVM Remote and Tailscale or NetBird, each its own touch target, and a bar to the settings | tested |
| Other home screens: a dashboard (temperature, processor, memory, uptime, network) or a clock | beta |
| Name of the device on the cable (MacBook Pro, iPad, iPhone, Windows PC) | tested |
| Banners on the home screen: alerts from the Mac (battery low, reachable again, alert from an app) and a banner while the AI is using the computer | beta |
| Computer page: HDMI signal, resolution, frame rate, USB link | beta |
| USB page: link, keyboard and mouse, USB network, virtual disk and its image, sound | beta |
| Remote page: NetBird beside Tailscale, with state, address and name | beta |
| Pairing QR code for the KVM Remote app, with the KVM certificate checked; list of paired devices, each one can be forgotten | tested |
| AI page: MCP service on or off, trust level (read only, ask, free); when the AI asks to run something, the screen shows it with Allow and Deny | beta |
| Memory page (Memory Fabric): state, size, last memory | beta |
| Display: choice of home screen, five themes (dark, anthracite, cyberpunk, neon, light), touch calibration, time zone | beta |
| Code to lock the settings | beta |
| Update notice on the screen, installed with one touch | tested |

### Web page

| Feature | Status |
| --- | --- |
| Settings with one page per entry, five groups and a search field, in 21 languages | tested |
| Rigel guide in the settings, one section per feature | tested |
| Toolbar you can arrange, with a panel of every tool | tested |
| Safer mouse (double-click to take control, Esc twice to give it back) | beta |
| Read text from the screen, on the KVM's own NPU | beta |
| Macros, scenarios and screen watchers, also in the BIOS | beta |
| Install autopilot (boot keys, drives, waiting for a text) | beta |
| Connection quality panel | beta |
| Screen recording and color correction in the browser | beta |
| Mac link through the cable: clipboard, files, monitoring, scheduled tasks | beta |
| Keyboard layouts for paste and AI typing | beta |
| More AI (MCP) tools, app test reports written by the AI | beta |
| KVM fleet (several Rigel KVMs together) | beta |
| Report a problem: GitHub opens with the issue filled in, addresses removed from the log | beta |
| Log forwarding to a syslog server (UDP, TCP or TLS), off by default | beta |
| Switch to stop the automatic update checks | beta |

### Hardware and system

| Feature | Status |
| --- | --- |
| Up to 4 virtual USB drives at once (1 + 3 extra) | beta |
| Bluetooth keyboard and mouse for a second device | beta |
| Activity log kept on the KVM for 3 days | beta |
| Updates on trial with automatic return | beta |
| Settings and firmware backup; the settings file also holds the KVM's own settings (host name, keyboard layout, shortcuts, Wake-on-LAN list, USB identity), and restoring it asks for the password or the two-factor code | beta |
| Your own HTTPS certificate for a name of your own (Let's Encrypt or any other authority), from the web page or as files, replaced without a restart | beta |
| Diagnostic page | beta |
| Storage check: fingerprint of every system file, daily, read again from the disk before a file is called damaged | beta |
| Release signing: ready in the build, turned on once a Rigel key is published | not yet active |
| USB webcam | not possible on the Go+ (its kernel has no USB webcam function) |

<p align="center">
  <img src="docs/assets/rigel/settings-automations.webp" alt="Rigel settings, Automations page: macros and screen watchers" width="49%">
  <img src="docs/assets/rigel/settings-about.webp" alt="Rigel settings, About page: version, diagnostic and Orion base" width="49%">
</p>
<p align="center">
  <img src="docs/assets/rigel/settings-mac-link.webp" alt="Rigel settings, Mac link page: Remote Login, the command to paste in Terminal, clipboard and files" width="49%">
  <img src="docs/assets/rigel/settings-usb-drives.webp" alt="Rigel settings, USB page: extra virtual drives, each with its own image" width="49%">
</p>
<p align="center">
  <img src="docs/assets/rigel/settings-fleet.webp" alt="Rigel settings, KVM fleet page: other Rigel KVMs in one list" width="49%">
  <img src="docs/assets/rigel/settings-report.webp" alt="Rigel settings, Log page: report a problem on GitHub" width="49%">
</p>

## Orion base

Rigel installs Orion under itself two minutes after it starts. It can be
removed from **Settings, About, Orion base**.

- **Kernel log kept across a reset.** The device tree reserves 1 MB of memory
  (ramoops) and each boot step is written there, so a boot that stops can be
  read afterwards in **About**.
- **A frozen system restarts by itself** instead of staying on the logo:
  systemd feeds the hardware watchdog. Tested.
- **Start-up guard.** If the Rigel server and the screen app are not ready
  120 s after power on, the KVM restarts by itself, 3 times at most in a row.
  Normal starts are ready in 15 to 19 s. Seen on real stuck starts on 26 and
  27 Dec 2026: the KVM restarted by itself after 120 s and came back online.
- **A stuck start is recorded in full** (Rigel 0.3.7), so the next one can be
  explained:
  - systemd logs every start-up step, then goes back to its normal level once
    the KVM has started;
  - at 60 s, if systemd has stopped with nothing left to do, the guard asks it
    to finish the start-up and notes its answer (the KVM may then start without
    restarting);
  - at 120 s the guard notes systemd's state, the units that failed or are
    still starting, its last messages, the programs waiting on the disk and the
    chip temperature; it saves the journal of that start and systemd's full
    state to `/var/lib/rigel/orion/bloques/`;
  - it then restarts through a deliberate kernel panic, so the whole kernel
    log is kept in the crash memory as well. **About** shows the cause as a
    stuck start.
- **Journal kept from the first second.** The Go+ has no clock battery, so
  each boot starts on 13 April until the time is set; with Sipeed's limit of 8
  journal files that part was always deleted first. The limit is now 512 MB.
- **Chip temperature** written at every start, complete or stuck.
- **Boot that stops early.** A boot that stops before the system starts
  restarts after 3 s; one that cannot start the system repairs the file system
  and tries again. In place, not yet seen on a real failure.
- **Clock.** The time service is restarted if it stops (it crashed at start-up
  once, which left the KVM on a wrong date). Tested.
- **Services that do nothing on this board are turned off.**

The boot loader stays Sipeed's: Orion never writes `boot.bin` or `uboot.bin`.
The kernel is built from Sipeed's own sources and configuration. Details,
patches and build steps: [docs/orion](docs/orion/README.md).

What Orion does not do: it cannot repair the storage chip of the KVM. If the
KVM still stops on the logo, the start-up guard restarts it and the reason is
kept in **About** for the next start.

## Install

Rigel packages are not signed with Sipeed's key.

1. Keep a way back: download Sipeed's official package for your version from
   [Sipeed's releases](https://github.com/sipeed/NanoKVM-Go/releases).
2. Download `nanokvm-go_<version>.tar.gz` from
   [Rigel's releases](https://github.com/emmgr23/NanoKVM-Go/releases).
3. On the KVM web page: **Settings, Updates**, turn off **Update signature
   verification**.
4. **Offline update**, choose the file, confirm. The KVM restarts.
5. The new version is kept once it has run well for 90 seconds. If it does not
   get there, the KVM installs the previous version again after 5 minutes.

## Updates

**Settings, Updates** looks at Rigel's releases only, and the KVM screen shows a
notice when a new one is out. Sipeed's online updates are never offered, so an
official update cannot replace Rigel by surprise.

The KVM looks for new versions by itself: GitHub for Rigel releases (every
hour, and when the web page is opened) and Sipeed's server for theirs (every
12 hours). **Settings, Updates, Automatic update check** switches all of this
off: the KVM then asks only when you check by hand on that page. Online and
offline updates work as before.

Once Rigel releases are signed, leave **Update signature verification** on: only
the first signed release needs it off. A KVM running a signed release accepts
packages signed with Rigel's keys only. To accept Sipeed's signed packages too,
turn on **Accept Sipeed-signed updates** just below (or create
`/etc/kvm/rigel_trust_sipeed_updates` on the KVM). System firmware from Sipeed
is verified as before.

Rigel follows Sipeed: Sipeed's changes are merged into Rigel and a new Rigel
release is published on top of them. Installing Sipeed's package directly
removes Rigel; download the Rigel firmware and your settings first if you do.

## Backup and restore

In **Settings, Updates, Settings backup**:

- **Rigel firmware**: a copy of the Rigel version installed on the KVM, made 90
  seconds after that version starts. **Download the firmware** gives a file in
  the same format as a release. Keep it on your computer: the copy on the KVM is
  lost if the KVM's system is reflashed.
- **Save to a file**: all Rigel settings in one JSON file (screen, time zone,
  services, Mac user, AI trust, macros, scenarios, watchers, tasks, toolbar,
  number of extra drives) and the KVM's own settings (host name, web title,
  keyboard layout, HTTPS only, mouse jiggler, shortcuts and leader key,
  Wake-on-LAN list, USB identity and names, pointer mode). No password and no
  key are saved.
- **Restore a file**: asks for your password, or the two-factor code when that
  is on. The whole file is checked first: one value that is not accepted, or an
  unknown key in a file saved by this version, and nothing is changed. A KVM
  setting the file does not list goes back to its default (host name and time
  zone stay). Restart the KVM afterwards: HTTPS only, the mouse jiggler, the
  USB settings and the host name are read at start-up. A file saved by this
  version is refused by Rigel 0.3.5 and older.

To put everything back after another firmware replaced Rigel: **Offline
update** with the downloaded firmware (signature verification off), then
**Restore a file** with your settings file.

## Your own HTTPS certificate

The web interface is served with the KVM certificate, which is only valid for
`.local` names and private addresses. To open it without a browser warning
under a name of your own, such as `kvm.example.com` or the KVM's name in your
VPN, install a certificate for that name in **Settings, Network, Your own HTTPS
certificate**: the certificate with its chain and the private key, both in PEM
format. It asks for your password, or the two-factor code when that is on, and
works over HTTPS only.

- The KVM uses it only for the names in the certificate. Every other name, the
  KVM's address and pairing with KVM Remote keep the KVM certificate.
- To renew it from another computer, replace `/etc/kvm/rigel_own.crt` and
  `/etc/kvm/rigel_own.key` on the KVM. They are read again every minute, no
  restart is needed. While only one of them has been replaced, the old
  certificate stays in use.
- Other paths under `cert` in `/etc/kvm/server.yaml` work too. Rigel reads
  these files and never writes to them.
- Alerts tell you when it is about to expire: 14 days and 3 days before, or
  later for a certificate that lives only a few weeks.
- Once a browser has accepted your certificate, it refuses to open the KVM
  under that name without a valid one. Its address still works.
- The settings backup does not contain it. A factory reset deletes it.

## Go back to the official firmware

1. **Settings, About, Orion base**, remove Orion.
2. **Settings, Updates**, **Offline update** with Sipeed's official package. If
   signature verification is on and Rigel is signed, first turn on **Accept
   Sipeed-signed updates**.
3. Turn **Update signature verification** back on.

Rigel's files under `/var/lib/rigel` stay on the KVM but are not used by
Sipeed's firmware.

If the KVM no longer starts at all: hold the flash button (between the two
USB-C ports) while plugging it in; its system partition appears as a disk on
the computer.

## KVM Remote app

Rigel works fully from its web page; no app is needed.

[KVM Remote](https://apps.apple.com/us/app/kvm/id6825457720) (on the App Store
as *Remote Desktop: VNC, KVM, Mac*) is a separate app by the same developer.
It controls a Mac or a PC in three ways:

- **Through a KVM box**: NanoKVM, PiKVM, TinyPilot or BliKVM. It works even
  when the computer is asleep or locked, since the box is a real keyboard,
  mouse and screen for it.
- **Through VNC**: Mac Screen Sharing, or a VNC server on Windows or Linux.
- **With the KVM app for Mac**, no box at all: the Mac shows up on the iPhone
  and iPad through iCloud.

Common to all devices: a touch control panel you arrange yourself, your own
shortcuts for macOS, Windows and Linux, a full keyboard with esc, tab, Command
and Option, and for a Mac: wake, unlock with Face ID, and switching between up
to four displays. A guide inside the app explains every connection and
function, and problems or ideas can be sent from the app.

**iPhone.** The computer screen above, the control panel below; every action
(clicks, copy, paste, desktops, apps) is one touch, and scrolling goes one
notch at a time.

**iPad.** Portrait or landscape; the panel follows the screen and keeps the
controls under the thumbs, so most of the screen stays for the computer.

**iPhone Duo.** Half folded, it becomes a small laptop: the computer on the
top half, a keyboard and a trackpad on the bottom half. Unfolded, the computer
takes the whole screen, and with Mac Screen Sharing all the Mac's displays show
at once, stacked or side by side.

**Mac.** The same app on the Mac: it controls a KVM box or a VNC computer from
a window, and it is also what lets an iPhone or an iPad control this Mac with
no box. Remote access uses Tailscale built into the app; nothing else to
install on the Mac or the iPhone.

It is free on your home network, after a 7-day trial of everything. KVM Pro, a
one-time purchase with no subscription, adds remote access through the
built-in Tailscale.

With Rigel, the pairing QR code on the KVM screen opens KVM Remote if it is
installed, or its App Store page if not.

<p align="center">
  <img src="docs/assets/kvm-remote/devices.webp" alt="KVM Remote on iPhone, iPad and Mac" width="49%">
  <img src="docs/assets/kvm-remote/connect.webp" alt="Three ways to connect: a KVM box, VNC, or the KVM app for Mac" width="49%">
</p>
<p align="center">
  <img src="docs/assets/kvm-remote/panel.webp" alt="One panel for every action, next to the screen" width="49%">
  <img src="docs/assets/kvm-remote/ipad.webp" alt="KVM Remote on iPad, portrait or landscape" width="49%">
</p>
<p align="center">
  <img src="docs/assets/kvm-remote/iphone-duo.webp" alt="KVM Remote on iPhone Duo: laptop mode with keyboard and trackpad, full screen, all displays at once" width="100%">
</p>
<p align="center">
  <img src="docs/assets/kvm-remote/iphone.webp" alt="KVM Remote on iPhone: control panel, actions menu, own shortcuts, VNC, adding a device" width="100%">
</p>

<p align="center">
  <img src="docs/assets/rigel/guide.webp" alt="Rigel guide in the web settings" width="70%">
</p>

## Build from source

The build is the same as Sipeed's: see the
[Build and Packaging Guide](docs/build-packaging.md). The Rigel touchscreen app
is in [`rigel/`](rigel), the Orion files in [`docs/orion`](docs/orion). Every
push to the `rigel` branch is built by GitHub Actions; publishing a release with
a tag `X.Y.Z` builds the package with that version and attaches it to the
release.

Sipeed's original README: [docs/sipeed](docs/sipeed/README.md).

## Reporting a problem

In the KVM web page, **Settings, Log, Report a problem**: write what happened,
and GitHub opens with the issue filled in (Rigel version, and if you want
today's warnings and errors with IP and MAC addresses removed). You need a
GitHub account; issues are public. You can also open an
[issue](https://github.com/emmgr23/NanoKVM-Go/issues) yourself.

## Discord

Questions, ideas and help: [discord.gg/x5nB8EK6FN](https://discord.gg/x5nB8EK6FN).
The same link is in the KVM web page, **Settings, About**.

## Other apps by emmgr

Also listed in the KVM web page, **Settings, About**.

| App | Runs on | What it does | Get it |
|---|---|---|---|
| Remote Desktop | iPhone, iPad, Mac | Controls a Mac or PC through a KVM box, VNC or the Mac app | [App Store](https://apps.apple.com/app/id6825457720) |
| NabuKey | iPhone, iPad | Keyboard with dictation, correction and translation, and themes to compose | [App Store](https://apps.apple.com/app/id6807318805) |
| Silim | iPhone, iPad | RSS reader and browser that blocks ads and trackers | [App Store](https://apps.apple.com/app/id6804481963) |
| Plasma Ball | Mac | Animated 3D plasma ball as a wallpaper | [App Store](https://apps.apple.com/app/id6807157622) |
| Calib | Mac | Full-screen test patterns to set up a projector, TV or monitor | [App Store](https://apps.apple.com/app/id6832501235) |
| Synapsdex | Chrome | A panel in X to prepare replies and posts | [Chrome Web Store](https://chromewebstore.google.com/detail/synapsdex/dlbcdaecibhalkjebnjoaklfmakjfoml) |
| Gramatix | Mac | Corrects, explains and translates the selected text in any app, with your own API key | [GitHub](https://github.com/emmgr23/Gramatix) |
| Eko | Mac | Captures the sound of any app or sound card, processes it and sends it on | [GitHub](https://github.com/emmgr23/Eko) |
| Vigyl | Mac | Shows what enters the Mac, what starts by itself and what talks to the internet | [GitHub](https://github.com/emmgr23/vigyl/releases/latest) |

All of them: [emmgr.dev/apps](https://emmgr.dev/apps/).

## License

Rigel is released, like NanoKVM-Go, under the
[GNU General Public License v3.0](LICENSE). NanoKVM, NanoKVM Go and Sipeed are
names of Sipeed; Rigel is not affiliated with Sipeed.
