# ArfaTunnel

ArfaTunnel v0.3.0 is a development fork of [BackPack v2.2.0](https://github.com/AminMGMT/BackPack) by Amin Mohammadi (AminMGMT). Licensed under AGPL-3.0; see LICENSE and NOTICE. The original source and attribution are preserved.

## Standalone installation (Linux x86_64)

The v0.3.0 release contains the tested Linux amd64 executable (built with CGO/libpcap on Ubuntu 22.04). It requires compatible libc and libpcap runtime libraries. Download the pinned version and verify the installer checksum before running it:

```bash
curl -fL --proto '=https' --proto-redir '=https' https://raw.githubusercontent.com/ahmadreza0000/ArfaTunnel/v0.3.0/install-node.sh -o install-node.sh && printf '%s  %s\n' 7d3f230a05e8509bc07acb31473e843e4f790a45318371c8c1cb6559198225a0 install-node.sh | sha256sum -c - && sudo bash install-node.sh
sudo arfatunnel
```

The installer independently verifies the binary SHA-256 and version, refuses to overwrite an existing ArfaTunnel install, and installs the binary at `/usr/local/bin/arfatunnel` with a separate `/etc/arfatunnel` directory. No tunnel, public web listener, firewall rule or remote management agent is created automatically. `bash install-node.sh --check` downloads and validates the release without installing it. A checksum is not a signature of publisher identity; review the source before installation.

**Important:** this release does not provide Agent/Controller enrollment. A standalone installation can be managed locally; adding the node to the existing central panel still requires a reachable, independently verified SSH connection. Do not expect this installer to resolve a network timeout.

## فارسی
برای نصب مستقل روی سرور لینوکسی x86_64، دستور بالا را اجرا کن و سپس با `sudo arfatunnel` وارد منوی محلی شو. تنظیمات BackPack موجود تغییر نمی‌کنند. پنل یا سرویس‌ها صرفاً با اجرای دستورهای مدیریتی و انتخاب کاربر فعال می‌شوند؛ قبل از تغییر پورت‌ها و سرویس‌های موجود آن‌ها را بررسی کن.

ثبت خودکار سرور در پنل مرکزی بدون SSH در این نسخه پیاده نشده است. مانیتورینگ دوطرفه و Agent جداگانه در مسیر توسعه باشند. هیچ ادعایی درباره تشخیص‌ناپذیری یا تضمین پایداری همه ترنسپورت‌ها در شبکه‌های واقعی وجود ندارد.

## Build from corresponding source

```bash
CGO_ENABLED=1 go build -p 2 -trimpath -tags netgo,osusergo -o arfatunnel-build .
```

Prerequisites: Go compatible with go.mod, GCC, libpcap development headers. The packaged binary was tested on Linux amd64; all transports and other architectures have not been independently validated. Use `install-arfa.sh` for fresh loopback-only panel installation with a locally verified binary. The legacy upstream installer and release workflows are historical reference, not the ArfaTunnel release process.

## Versions

- v0.3.0: independent config/service paths, verified SSH host key management, live installation progress, and standalone installer.
- Original core: BackPack v2.2.0.
