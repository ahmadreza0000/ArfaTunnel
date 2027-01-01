# ArfaTunnel v0.4.0

## Connect a Linux node to the panel

Open **Servers → HTTPS nodes**, enter a unique node name, and choose **Create pairing code**. Run the displayed command in the destination server's console, and paste the code at the hidden prompt. The code expires after ten minutes. The node only needs outbound HTTPS access to the panel. On a fresh host the installer also needs access to GitHub Releases to download the engine.

The installer verifies the release engine checksum, installs the local CLI, and enables the restricted systemd service `arfatunnel-agent`. The client sends a heartbeat every 30 seconds. The panel marks it offline after 95 seconds without contact. **Revoke** invalidates that identity. Use `sudo systemctl status arfatunnel-agent` on the node to inspect the service. Run the connection command again to resume an interrupted installation.

**Requirements:** Linux x86_64 for the release engine, systemd 247 or newer, Python 3.8+, curl, compatible libc and libpcap runtime. Existing v0.3.0 or v0.4.0 engines can be kept. Use the local `sudo arfatunnel` CLI to configure tunnels. This node channel provides enrollment, authenticated presence and revocation. Central tunnel configuration still uses the separate SSH management flow.

**پنل → Servers → HTTPS nodes**: یک نام وارد کن، Create pairing code را بزن و دستور نمایش‌داده‌شده را در کنسول سرور ایران اجرا کن. کد را همان‌جا وارد کن. وضعیت Online نشان‌دهنده رسیدن پیام نود به پنل است. برای مدیریت تانل‌های روی نود از منوی محلی `sudo arfatunnel` استفاده کن.

Source derived from BackPack v2.2.0 by Amin Mohammadi (AminMGMT), licensed under AGPL-3.0. See LICENSE and NOTICE. Panel fresh-install instructions and the standalone v0.3.0 installer are documented in the previous release.
