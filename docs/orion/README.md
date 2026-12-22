# Orion

Orion is the base layer under Rigel on the NanoKVM Go+ (AX620QE, Linux 4.19.125).
Rigel installs it by itself and removes it from About > Orion base.

What Orion changes:

- **Device tree**: Sipeed's tree with ramoops (1 MB at 0x55f00000), so the kernel's last messages survive a reset.
- **systemd watchdog**: systemd feeds `/dev/watchdog0`; a frozen system restarts by itself.
- **Kernel** (`kernel_orion_2.img`, embedded in the Rigel server): built from Sipeed's sources (`sipeed/maix_ax620e_sdk_kernel`) with Sipeed's `axera_AX620Q_emmc_arm32_k419_sipeed_nanoagent_defconfig`, plus:
  - a boot guard: if nothing opens `watchdog0` within 60 s, the kernel stops feeding it and the board restarts instead of staying on the logo;
  - a hardened initramfs `/init` (file `initramfs_init`), based on Sipeed's:
    - each step is written to the kernel log at level 3, so it is kept by `console-ramoops` even if the boot stops;
    - a boot that cannot continue restarts after 3 s instead of opening an endless shell;
    - `/sbin/init` is tried before `switch_root`; if it cannot run, `e2fsck -fy` and up to 3 attempts (a boot died there on 20 Dec 2026: `Attempted to kill init! exitcode=0x00007f00`, right after an ext4 journal replay);
    - recovery mode feeds the watchdog so it is never reset while a computer writes to it.
- **Services masked**: `e2scrub_all.timer`, `e2scrub_reap.service`, `dpkg-db-backup.timer`, `20-zram-generator.conf`.

Files here:

- `orion_noyau.patch`: kernel source changes (watchdog guard, `#alloc` section flags for current binutils).
- `orion_kernel.config`: the full kernel configuration used.
- `initramfs_init`: the initramfs `/init` script.

Build (Ubuntu, `gcc-10-arm-linux-gnueabihf`): the compiler needs `-mfloat-abi=soft`; the image is packed with Axera's `ax_gzip -9`, then signed with `sec_boot_AX620E_sign.py -cap 0x54FAFE -key_bit 2048` and the key pair from Sipeed's SDK, which reproduces Sipeed's own `kernel.img` byte for byte.

Recovery: hold the flash button (between the two USB-C ports) while plugging in; the system partition appears as a disk on the computer.
