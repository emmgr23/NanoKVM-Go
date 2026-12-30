# Changelog

Notable changes to NanoKVM-Go, with the newest version first. Versions 0.2.7
and older are Sipeed's.

## Rigel 0.3.11 - 2026-12-30

- Web page video (WebRTC): the page no longer shows "WebRTC could not
  connect" at the first cut. When the KVM restarts (after an update, for
  example) or the network drops, it now rebuilds the connection by itself,
  5 times over 30 s, and only shows the message if all of them fail. A slow
  first connection gets 20 s instead of 10.
- In Brave, the video stayed black until the first click, with no hint:
  Brave blocks videos from starting by themselves. The page now says
  "Click anywhere or press a key to show the screen".

## Rigel 0.3.10 - 2026-12-29

- Settings, About: a Discord link (discord.gg/x5nB8EK6FN), and a list of the
  other apps by emmgr with their store links.
- Settings, About: the GitHub link pointed to an old repository, and the
  Guide and FAQ links gave a 404 error. GitHub now opens
  emmgr23/NanoKVM-Go, Guide opens the guide built into Settings, and the
  FAQ tile is replaced by Discord.
- Releases are signed with Rigel's own key from this version on.

## Rigel 0.3.9 - 2026-12-28

- The Wi-Fi retry added in 0.3.8 ran at the same time as Sipeed's wifi.sh
  instead of after it (wifi.service is a simple service, so systemd starts
  the next step at once), so it always saw the Wi-Fi as not connected yet.
  It now waits for wifi.sh to finish, then only acts if the Wi-Fi is still
  not connected. Tested on a Go+: wifi.sh connected by itself in 5 s, the
  retry waited 6 s and did nothing.
- wifi.sh's messages really reach the journal now: the script ignores the
  DEBUG variable and only writes them with its -d option.

## Rigel 0.3.8 - 2026-12-28

- Wi-Fi at start-up: on 28 Dec, after a cold start, Sipeed's wifi.sh left
  both saved networks disabled and the KVM had no address on the local
  network. When Wi-Fi is turned on but wlan0 has no address after
  wifi.sh, Rigel now runs "wifi.sh on" again, up to 3 times, 10 s apart.
  wifi.sh now writes its messages to the journal, so the step where it
  gives up can be read next time.
- Home screen: without Wi-Fi, "Address" showed the Tailscale address
  (100.x) as if it were the local network. It now shows "Offline";
  Tailscale and NetBird keep their own lines.

## Rigel 0.3.7 - 2026-12-27

- The systemd journal kept almost nothing from the start of each boot, and
  sometimes whole days: the Go+ has no clock battery, every boot starts on
  13 April until the time is set (about 10 s), and with Sipeed's limit of 8
  journal files the part of the boot dated April was always deleted first.
  The limit is now 512 MB and 128 files; boots are kept from their first
  second.
- systemd's start-up log goes to the journal instead of the kernel buffer,
  where systemd throttled itself: 2608 lines per boot instead of 607.
- A stuck start also saves systemd's full state next to its journal (every
  unit, its state and jobs, and the dependencies of multi-user.target).
- Orion's start-up guard writes the chip temperature at every start, when the
  start is complete and when it is stuck, to check whether the freeze happens
  only on a cold KVM.

## Rigel 0.3.6 - 2026-12-27

- Contributions from @tioan, thank you:
  - Release signing in CI. Nothing changes until a Rigel public key is in the
    repository; once it is, releases are signed and a KVM accepts application
    packages signed by Rigel only, with a switch to accept Sipeed's too.
  - **Settings, Updates, Automatic update check**: a switch to stop the
    automatic checks (on by default).
  - **Settings, Advanced, Log forwarding (syslog)**: sends the journal and the
    server log to a syslog server over UDP, TCP or TLS (off by default).
  - The settings backup also holds the KVM's own settings (host name, web
    title, keyboard layout, shortcuts, Wake-on-LAN list, USB identity and
    more), and restoring a file asks for the password or the two-factor code.
  - NetBird is shown next to Tailscale on the screen and reported to the
    companion app.
  - The fleet accepts an IPv6 address in brackets without a port.
- The freeze on the logo at start-up is still not explained. To find it the
  next time it happens, Orion now records it in full:
  - systemd logs every start-up step (debug level), and goes back to its
    normal level once the KVM has started;
  - at 60 s, if systemd has stopped with nothing left to do while the start-up
    is not finished, the guard asks it to finish (the KVM may then start
    without restarting) and notes systemd's answer;
  - at 120 s, before restarting, the guard notes systemd's state, the units
    that failed or are still starting, its last messages and the programs'
    warnings, saves the journal of that start to
    `/var/lib/rigel/orion/bloques/`, and restarts through a deliberate kernel
    panic so the whole kernel log is kept in the crash memory. **About** shows
    the cause as a stuck start, not as a kernel panic.
  - The guard's restart count is written so that it survives a power cut.

## Rigel 0.3.5 - 2026-12-26

- "Report a problem" in Settings, Log: write a title and a description, and
  GitHub opens with the issue filled in (Rigel version and build, browser, and
  optionally today's warnings and errors with IP and MAC addresses removed).
  You check it and press Create; nothing is sent without you. A private report
  through iCloud stays available.
- The "Type it on the Mac for me" button of the Mac link is removed. It opened
  Terminal with Cmd+Space, a shortcut many people change: on a Mac with its own
  shortcuts it typed the command in the wrong app. Copy the command and paste
  it in Terminal instead.
- When the Mac refuses the KVM key (for example after a reset of the KVM), the
  alert says so and tells you to set up the Mac link again, instead of "Mac
  unreachable".
- A clean storage check after one that found a damaged file now says that
  everything reads right again, instead of leaving the red alert alone.
- Orion's start-up guard keeps its restart count even when the KVM restarted
  before the count file was renamed, so the limit of 3 restarts in a row holds.
- The web page has a favicon.ico (the browser asked for it and got a 404).

## Rigel 0.3.4 - 2026-12-26

- The virtual network card on the USB cable is on by default, once: the KVM
  screen needs it to show the name of the computer, and the Mac link needs it.
  After that, the switch in Settings, USB decides, and a restored settings
  backup counts as a choice.
- No more "Mac unreachable" alert while the USB network is off: the cable is
  connected, only the network is missing. A failed Mac command now says that
  the USB network is off instead of "no computer seen on the USB cable".
- The log no longer repeats an old kernel stop (the 20/12 panic) after a plain
  unplug: only new crash logs give a cause. Older ones stay readable in About.

## Rigel 0.3.3 - 2026-12-26

- Slimmer computer card on the KVM home screen (56 px instead of 120 in
  portrait): the name, then the system, resolution and frame rate on one line.
  The room goes to a Tailscale line (its address when connected, otherwise its
  state). Each line of the information card is now its own touch target:
  Address opens Wi-Fi, KVM Remote opens the devices, Tailscale opens remote
  access.
- The update notice appears on the KVM screen as well when the web page
  checks for updates, within a second. The screen also checks every hour
  instead of every 6 hours: 0.3.2 was offered by the web page but not yet by
  the screen.

## Rigel 0.3.2 - 2026-12-26

- Larger touch areas at the top of the KVM screen: the update notice, the
  menu, devices and every Back button. They reach further down and take the
  touch before the card underneath. Measured on the developer's KVM: taps aimed
  at the update notice landed 10 to 30 px below it and opened the computer
  card instead.
- Before restarting a stuck start-up, Orion's start-up guard now writes to the
  kernel log kept across the reset: the running programs and what each one
  waits for, systemd's pending jobs, and the state of disk writes. It then
  tries to flush pending writes for 5 s so the log of that start survives.
  A manual test run of the guard is no longer taken for a restart.
- Log lines written at start-up, before the clock is set, are kept until the
  clock is right and then dated correctly. They no longer appear mixed into
  the previous day.
- The total written to the storage, shown in About, no longer goes back after
  a power cut.

## Rigel 0.3.1 - 2026-12-25

- When a system service crashes on a signal, the page cache is dropped before
  it restarts. On the developer's KVM the time service crashed at every
  restart because a library page read into memory was wrong while the file on
  the disk was right; the clock stayed on a wrong date.
- The restart alert gives the real reason when Orion's start-up script stops
  and restarts the KVM, instead of an older kernel panic.
- The settings backup keeps the USB network setting (backup version 4). When
  the USB network is off, the log and the diagnostic say so.
- A test build made after a release no longer announces that release as an
  update, and an old update notice is cleared as soon as the server starts.
- Sipeed's Tailscale pairing client returns the cancellation when a request is
  cancelled while its answer is read.

## Rigel 0.3.0 - 2026-12-25

First public release of Rigel, built on NanoKVM-Go 0.2.7. Not made or
supported by Sipeed. Full list and status of each feature: [README](README.md).

- Orion base under Rigel: kernel and device tree built from Sipeed's sources,
  kernel log kept across a reset, hardware watchdog fed by systemd, start-up
  guard that restarts a KVM not ready 120 s after power on and writes what it
  was waiting for, hardened initramfs, time service restarted if it stops.
- Touchscreen interface: home screen in three zones, Wi-Fi networks chosen and
  password typed on the screen, saved networks (connect, forget), pairing QR
  code for the KVM Remote app, 9 languages.
- Web settings in one page per entry, five groups and a search field, in 21
  languages, with the Rigel guide.
- Macros, scenarios, screen watchers, install autopilot, text read from the
  screen on the NPU, connection quality panel, screen recording and color
  correction.
- Mac link through the cable, up to 4 virtual USB drives, Bluetooth keyboard
  and mouse, KVM fleet, more AI (MCP) tools.
- Updates from Rigel's releases only, on trial with automatic return; settings
  and firmware backup; activity log kept 3 days; diagnostic page; daily storage
  check that reads a file again from the disk before calling it damaged.

## 0.2.7 - 2026-11-05

- Support custom HTTP/HTTPS update servers with persistent settings and stable and preview channels.
- Add a localized update-server switch and editor, and prevent online installation while server settings have unsaved changes.
- Report update check failures separately from installation failures.
- Preserve spaces in OCR recognition results.

## 0.2.6 - 2026-11-04

- Remove the speaker_read MCP tool; agents transcribe audio from their WebRTC media session.
- Update frontend dependencies.

## 0.2.5 - 2026-10-30

- Add virtual media management and file sharing with file browsing and transfers, and restore local write access after USB host ejection.
- Add FRP, Cloudflare Tunnel, ZeroTier, and NetBird remote-access extensions with shared controls and two-factor protection, and fix NetBird restart crashes.
- Add on-device network setup with privacy consent, verification codes, and pairing status, and streamline Tailscale provider switching.
- Support WPA3/SAE Wi-Fi, including short and UTF-8 passwords, while preserving WPA2 compatibility.
- Add one-scan Wi-Fi setup from camera and screenshot QR codes.
- Add replayable onboarding tours for desktop and mobile users.
- Add picture-in-picture and preserve video sessions across layout changes, with clearer WebRTC fallback guidance.
- Extend two-factor protection to Web Terminal and Finger Robot press and arm-replacement actions.
- Coordinate local and USB storage ownership and keep keyboard and mouse HID working across storage conflicts.
- Enforce image upload size and free-space limits, and improve failure feedback for uploads, scripts, WoL history, and timelapse deletion.
- Reduce memory and CPU use, and refresh the device clock after timezone changes without restarting.
- Require firmware v1.0.10.

## 0.2.4 - 2026-09-24

- Persist Sipeed network consent and remove region restrictions for Sipeed Tailscale mode.
- Refresh remote-network feature settings and stabilize device pairing.
- Load Screen Timelapse playback on demand.
- Stop polling disconnected Finger Robot hardware while idle.
- Automatically dismiss the bandwidth warning after two seconds.

## 0.2.3 - 2026-09-23

- Add Sipeed-managed remote networking with pairing and device management.
- Improve Tailscale login, network cleanup, and mode switching.
- Add confirmed Finger Robot arm replacement and improve servo feedback.
- Improve AP Wi-Fi provisioning with scan-first setup and mobile-friendly network lists.
- Align MCP screenshots and pointer coordinates, and stabilize pointer capture and release.
- Improve Wi-Fi scanning, SSID scrolling, and screenshots on the device screen.

## 0.2.2 - 2026-09-04

- Keep pointer input aligned with video under Safari page zoom and scaled layouts.
- Restore the floating toolbar after orientation changes and align input calibration controls.
- Allow deleting the current Screen Timelapse day while protecting active recordings from automatic cleanup.
- Fix Screen Timelapse playback and search-result layouts on mobile screens.

## 0.2.1 - 2026-09-04

- Keep the pointer mode in sync between the browser and the device screen.
- Improve desktop and Portal viewport behavior, mobile safe areas, and interaction without a video signal.
- Improve Screen Timelapse recording controls, retention handling, and recording quality.
- Add Wi-Fi preset management with persistent boot fallback and improve touch responsiveness.

## 0.2.0 - 2026-09-01

- Add per-session input with multitouch and WebHID support, and recover from input lag.
- Add automatic and four-point input calibration with shared profiles and Portal crop controls.
- Integrate USB network controls into Virtual Devices and improve iPhone home-screen guidance.
- Validate EDID uploads, add the 4K50 preset, and stabilize virtual audio and EDID switching.
- Improve Finger Robot reliability.
- Improve video-mode transitions, Direct-mode audio, terminal, and fullscreen behavior.

## Earlier releases

See the Debian changelogs for the [application](debhelper/packages/nanokvm-go/debian/changelog)
and [device services](debhelper/packages/kvmcomm/debian/changelog).
