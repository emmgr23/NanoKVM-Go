# Build environment for wireguard.ko: gcc 10, as for the Orion kernel.
FROM docker.io/library/ubuntu:22.04
RUN apt-get update && apt-get install -y --no-install-recommends \
    bc binutils-arm-linux-gnueabihf bison ca-certificates flex gcc-10 \
    gcc-10-arm-linux-gnueabihf git kmod libc6-dev libssl-dev make \
    && rm -rf /var/lib/apt/lists/*
