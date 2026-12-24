# KVM Rigel

Rigel is an unofficial firmware for the Sipeed **NanoKVM Go+**. It is built on
Sipeed's [NanoKVM-Go](https://github.com/sipeed/NanoKVM-Go) 0.2.7 and keeps
everything Sipeed's firmware does. Under it, **Orion** replaces the kernel, the
device tree and part of the system settings to make the KVM start and run more
reliably.

Rigel is not made or supported by Sipeed. It is developed and tested on one
NanoKVM Go+. The NanoKVM Go (without +) has not been tested.

<p align="center">
  <img src="docs/assets/rigel/touchscreen.webp" alt="Rigel on the NanoKVM Go+ touchscreen: Orion start screen, home, settings, Wi-Fi networks, Wi-Fi password keypad, saved networks" width="100%">
</p>

## Contents

- [What Rigel adds](#what-rigel-adds)
- [Orion base](#orion-base)
- [Install](#install)
- [Updates](#updates)
- [Backup and restore](#backup-and-restore)
- [Go back to the official firmware](#go-back-to-the-official-firmware)
- [KVM Remote app](#kvm-remote-app)
- [Build from source](#build-from-source)
- [Reporting a problem](#reporting-a-problem)
- [License](#license)

## What Rigel adds

Every feature is explained in the KVM itself, in **Settings, Rigel guide**.
**Tested** means checked step by step on the developer's KVM. **Beta** means it
runs there but has not been checked step by step, or on other setups yet.

### Touchscreen

| Feature | Status |
| --- | --- |
| Rigel touchscreen interface, in 9 languages, with a switch back to Sipeed's | tested |
| Home screen in three zones: HDMI, address and KVM Remote, a bar to the settings | tested |
| Wi-Fi chosen on the screen: list of networks, phone-style keypad for the password, return to the previous network if the password is wrong | tested |
| Saved Wi-Fi networks: connect without typing the password again, forget a network | beta |
| Name of the device on the cable (MacBook Pro, iPad, iPhone, Windows PC) | tested |
| Pairing QR code for the KVM Remote app, with the KVM certificate checked | tested |

### Web page

| Feature | Status |
| --- | --- |
| Settings with one page per entry, five groups and a search field, in 21 languages | tested |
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

### Hardware and system

| Feature | Status |
| --- | --- |
| Up to 4 virtual USB drives at once (1 + 3 extra) | beta |
| Bluetooth keyboard and mouse for a second device | beta |
| Activity log kept on the KVM for 3 days | beta |
| Updates on trial with automatic return | beta |
| Settings and firmware backup | beta |
| Diagnostic page | beta |
| Storage check: fingerprint of every system file, daily, read again from the disk before a file is called damaged | beta |
| USB webcam | not possible on the Go+ (its kernel has no USB webcam function) |

<p align="center">
  <img src="docs/assets/rigel/settings-automations.webp" alt="Rigel settings, Automations page: macros and screen watchers" width="49%">
  <img src="docs/assets/rigel/settings-about.webp" alt="Rigel settings, About page: version, diagnostic and Orion base" width="49%">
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
  120 s after power on, the KVM writes what it is waiting for (including the
  processes stuck on the disk) to the kernel log and restarts, 3 times at most
  in a row. Checked in test mode and on normal starts (ready in 15 to 19 s);
  not yet seen on a real stuck start.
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
  number of extra drives). No password and no key are saved.

To put everything back after another firmware replaced Rigel: **Offline
update** with the downloaded firmware (signature verification off), then
**Restore a file** with your settings file.

## Go back to the official firmware

1. **Settings, About, Orion base**, remove Orion.
2. **Settings, Updates**, **Offline update** with Sipeed's official package.
3. Turn **Update signature verification** back on.

Rigel's files under `/var/lib/rigel` stay on the KVM but are not used by
Sipeed's firmware.

If the KVM no longer starts at all: hold the flash button (between the two
USB-C ports) while plugging it in; its system partition appears as a disk on
the computer.

## KVM Remote app

Rigel works fully from its web page; no app is needed. The pairing QR code on
the KVM screen opens
[KVM Remote](https://apps.apple.com/us/app/kvm/id6825457720) for iPhone, iPad
and Mac if it is installed, or its App Store page if not. KVM Remote is a
separate, paid app by the same developer.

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

Open an issue on this repository with what you did, what you expected, and the
log from **Settings, Log**.

## License

Rigel is released, like NanoKVM-Go, under the
[GNU General Public License v3.0](LICENSE). NanoKVM, NanoKVM Go and Sipeed are
names of Sipeed; Rigel is not affiliated with Sipeed.
