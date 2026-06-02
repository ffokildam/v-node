#!/usr/bin/env sh

set -eu

XRAY_VERSION="${XRAY_VERSION:-latest}"

ARCH="$(uname -m)"

case "$ARCH" in
    x86_64|amd64)
        XRAY_ARCH="64"
        ;;
    aarch64|arm64)
        XRAY_ARCH="arm64-v8a"
        ;;
    armv7l)
        XRAY_ARCH="arm32-v7a"
        ;;
    i386|i486|i586|i686)
        XRAY_ARCH="32"
        ;;
    *)
        echo "Unsupported architecture: $ARCH"
        exit 1
        ;;
esac

if [ "$XRAY_VERSION" = "latest" ]; then
    XRAY_VERSION=$(
        wget -qO- \
        https://api.github.com/repos/XTLS/Xray-core/releases/latest |
        grep '"tag_name"' |
        cut -d '"' -f4
    )
fi

echo "Version: ${XRAY_VERSION}"
echo "Arch: ${XRAY_ARCH}"

wget -O /tmp/xray.zip \
    "https://github.com/XTLS/Xray-core/releases/download/${XRAY_VERSION}/Xray-linux-${XRAY_ARCH}.zip"

mkdir -p /opt/xray

unzip -j /tmp/xray.zip \
    xray \
    geoip.dat \
    geosite.dat \
    -d /opt/xray

chmod +x /opt/xray/xray

rm -f /tmp/xray.zip

echo "Xray installed"