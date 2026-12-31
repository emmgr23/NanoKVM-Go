# WireGuard kernel module

The Linux 4.19.125 kernel of the NanoKVM Go+ has no WireGuard. `wireguard.ko`
adds it, so `wg` and `wg-quick` can use a kernel interface. The KVM has no
`/lib/modules`; `kvmcomm.sh` loads the file from `/kvmcomm/ko` at start.

NetBird would switch to the module by itself. It stays in userspace through
`NB_WG_KERNEL_DISABLED=true` in its service, because its iptables firewall can
save an incomplete state and crash at the next start.

## Sources

- [wireguard-linux-compat](https://git.zx2c4.com/wireguard-linux-compat)
  v1.0.20220627 (GPL-2.0), the WireGuard module for kernels before 5.6
- [sipeed/maix_ax620e_sdk_kernel](https://github.com/sipeed/maix_ax620e_sdk_kernel)
  at `f0c18b6`, with `docs/orion/orion_kernel.config`. Sipeed's own
  configuration gives the same module.

The kernel is built without `NET_UDP_TUNNEL`, which WireGuard needs. `build.sh`
therefore links the kernel's own `udp_tunnel.c` and `ip6_udp_tunnel.c` into the
module. Nothing else is changed.

## Build

From the repository root, with Docker or Podman:

```bash
docker build -t nanokvm-wireguard support/wireguard
docker run --rm -v "$PWD:/src" nanokvm-wireguard /src/support/wireguard/build.sh
cp support/wireguard/build/wireguard.ko debhelper/packages/kvmcomm/rootfs/kvmcomm/ko/
```

## After a kernel change

The kernel is built without `MODVERSIONS`: it also loads a module that was built
for another configuration, and that module then reads the wrong fields. After a
change to the kernel sources or configuration, rebuild the module and check it
on the KVM first:

```bash
insmod layout_check.ko
dmesg | grep layout_check
```

`layout_check.ko` only reads and never stays loaded, so `insmod` always ends
with "No such device". Load `wireguard.ko` only if the last line says
`all ok, 0 mismatches`.
