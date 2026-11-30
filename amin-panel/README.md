# AMIN PANEL — independent protocol core

This directory is the isolated workspace for the new AMIN PANEL product. It is not the AminUI frontend and must not import or reuse AminUI page templates, branding, routes, or database models.

## Product requirements

The AMIN PANEL UI is its own RGB/neon product. Protocol configuration is managed through Inbounds; customer accounts are created from the selected Inbound.

Required protocol adapters:
- PPTP
- L2TP RAW
- L2TP/IPsec
- OpenVPN
- OpenConnect (Cisco)
- SSTP
- IKEv2
- WireGuard (kernel)
- AmneziaWG
- GRE (optionally protected with IPsec)
- MTProto Proxy
- SSH

## Integration boundary

The existing AminUI repository contains working Go service implementations and installation/build logic for these protocols. Reuse is permitted at the protocol-engine/service layer only, subject to preserving their required licenses and notices. Do not copy the AminUI frontend or couple AMIN PANEL's identity, authentication, API, or database schema to AminUI.

Each adapter must expose lifecycle operations (install/check, configure, start, stop, status, remove) and protocol-specific account provisioning. Shared account fields are username/password where the protocol supports them, traffic quota, expiry, enable/disable, and connection export. GRE, WireGuard and AmneziaWG retain their protocol-native key/peer model; MTProto uses secrets; these must not be falsely represented as username/password protocols.

## Release gate

A protocol is not considered implemented merely because it appears in the UI. It is complete only after:
1. dependency and kernel capability checks;
2. inbound creation on a selected port;
3. account/peer creation and revocation;
4. service health and status reporting;
5. a real client connection test;
6. traffic and expiry enforcement where supported;
7. backup/rollback and uninstall coverage.

## Status

Workspace initialized. Protocol adapters, API integration, frontend forms, installer, and end-to-end tests are not yet implemented in this directory.