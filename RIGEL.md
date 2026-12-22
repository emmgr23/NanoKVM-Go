# Rigel

Rigel is an unofficial firmware for the Sipeed NanoKVM Go+. It is built on
Sipeed's NanoKVM-Go and keeps everything Sipeed's firmware does. It is not made
or supported by Sipeed.

Status: preview for testers. Features marked beta below run on the developer's
KVM but have not been checked step by step or on other setups yet.

## Before you install

- Rigel packages are not signed with Sipeed's key. To install one, turn off
  **Settings, Update, Update signature verification** on the KVM.
- Keep a way back: download Sipeed's official package for your version from
  [Sipeed's releases](https://github.com/sipeed/NanoKVM-Go/releases) before you
  start.

## Install

1. Download `nanokvm-go_<version>.tar.gz` from
   [Rigel's releases](https://github.com/emmgr23/NanoKVM-Go/releases).
2. On the KVM web page: **Settings, Update**, turn off **Update signature
   verification**.
3. **Offline update**, choose the file, confirm. The KVM restarts.
4. The new version is kept once it has run well for 90 seconds. If it does not
   get there, the KVM installs the previous version again after 5 minutes.

After that, **Check for Updates** looks at Rigel's releases only. Sipeed's
online updates are never offered, so an official update cannot replace Rigel
by surprise.

## Backup and restore

In **Settings, Update, Settings backup**:

- **Rigel firmware**: a copy of the Rigel version installed on the KVM, made 90
  seconds after that version starts. **Download the firmware** gives a file in
  the same format as a release (`nanokvm-go_<version>.tar.gz`). Keep it on your
  computer: the copy on the KVM is lost if the KVM's system is reflashed.
- **Save to a file**: all Rigel settings in one JSON file (screen, time zone,
  services, Mac user, AI trust, macros, scenarios, watchers, tasks, toolbar,
  number of extra drives). No password and no key are saved.

To put everything back after another firmware replaced Rigel:

1. **Offline update** with the downloaded `nanokvm-go_<version>.tar.gz`
   (signature verification off).
2. **Restore a file** with your settings file.

## New Sipeed versions

Rigel follows Sipeed: a daily check merges Sipeed's changes into Rigel, and a
new Rigel release is published on top of them. When Sipeed publishes a newer
version, Rigel says so on the update page. Installing Sipeed's package directly
removes Rigel; download the Rigel firmware and your settings first if you do.

## Go back to the official firmware

1. **Settings, Update**, **Offline update** with Sipeed's official package.
2. Turn **Update signature verification** back on.

Rigel's files under `/var/lib/rigel` stay on the KVM but are not used by
Sipeed's firmware.

## What Rigel adds

The full list, with where to find each feature, is in the KVM itself:
**Settings, Rigel guide**. In short:

| Feature | Status |
| --- | --- |
| Name of the device on the cable (Mac, iPad, iPhone, PC) | tested |
| Safer mouse (double-click to take control, Esc twice to give it back) | beta |
| Activity log kept on the KVM, 3 days | beta |
| Mac link through the cable (clipboard, files) | beta |
| Rigel touchscreen interface | beta |
| Toolbar you can arrange, with a panel of every tool | tested |
| Updates that stay Rigel, updates on trial with automatic return | beta |
| Read text from the screen (on the KVM's NPU) | beta |
| Macros, scenarios, screen watchers | beta |
| Several USB drives at once (up to 3 extra) | beta |
| Bluetooth keyboard and mouse for a second device | beta |
| Settings and firmware backup | beta |
| Diagnostic page | beta |
| Storage check (fingerprints of every system file, daily) and Orion base status | beta |
| Monitoring of the Mac, scheduled tasks | beta |
| Extra AI (MCP) tools, app testing reports | beta |
| KVM fleet (several Rigel KVMs together) | beta |
| Screen recording and color correction in the browser | beta |
| USB webcam | not possible on the Go+ (its kernel has no USB webcam function) |

## Orion base

Rigel installs **Orion** under it, two minutes after it starts, and removes it
from **About, Orion base**. Orion replaces Sipeed's kernel, device tree and part
of the system settings with versions built from Sipeed's own sources:

- the kernel's last messages are kept across a reset, and each boot step is
  written there, so a boot that stops can be read afterwards;
- a frozen system restarts by itself instead of staying on the logo (tested);
- a boot that stops before the system starts restarts after 3 s, and one that
  cannot start the system repairs the file system and tries again (in place,
  not yet seen on a real failure);
- services that do nothing on this board are turned off.

The boot loader stays Sipeed's: Orion never writes `boot.bin` or `uboot.bin`.
Details and sources: [docs/orion](docs/orion/README.md).

## Reporting a problem

Open an issue on this repository with what you did, what you expected, and the
log from **Settings, Log**.
