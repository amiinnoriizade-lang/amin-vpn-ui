# AMIN PANEL 1.0.0 — Native build

This is a native AMIN PANEL build from the repository's Go application and VPN service layer. It does not use the previous Python wrapper or the separately installed AminUI service.

## Included native protocol modules
PPTP, L2TP (RAW and IPsec modes), OpenVPN, OpenConnect/Cisco, SSTP, IKEv2, WireGuard (kernel/userspace), AmneziaWG, GRE site-to-site, MTProto Proxy, SSH. Availability of kernel-backed protocols depends on the host kernel/modules and distro packages.

## Install
Extract the release ZIP, then:
```bash
sudo bash install.sh
```
The installer creates an independent database under `/var/lib/amin-panel/db`, daemon/config storage under `/var/lib/amin-panel/bin`, and a separate systemd unit `amin-panel.service`. It does not import or modify the existing AminUI database.

The first admin password is saved to `/root/AMIN-PANEL-CREDENTIALS.txt`.

Panel URL: `http://SERVER-IP:8090/aminpanel/`

## Important
The installer is for a clean Ubuntu 24.04 host. Restrict port 8090 to trusted administrator IPs and put HTTPS in front of it before exposing it publicly. Kernel modules (especially AmneziaWG) remain host-kernel dependencies.
