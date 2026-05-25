# tlsg108e-cfg

Go program that decodes TP-Link TL-SG108E `.cfg` backups into YAML, intended for use as a `git diff` textconv driver.

So far it can only read/present these details in the settings:

- Hostname
- List of 802.1Q VLANs
- 802.1Q VLAN tagged or untagged assignment, per port
- 802.1Q VLAN PVID, per port

## Limitations

- MTU VLAN and Port-Based VLAN are not represented here.
- All other settings are not represented yet.
- Didn't investigate whether this config structure is relevant for other TP-Link managed switches or devices, so for now it just exists to serve the TL-SG108E only.

## Usage

``tlsg103e-cfg "./config.cfg"``

produces this stdout:

```yaml
---
hostname: sw1
vlans:
  - vid: 1
    name: Default
  - vid: 10
    name: mgmt
ports:
  port1:
    pvid: 20
    tagged: [10]
    untagged: [1]
  # ... port2..port8
```

Exits non-zero on any decode error (including unexpected file size — see plan).

## Install

```sh
git clone <this-repo>
cd tplink-tlsg108e-config
go install ./cmd/tlsg108e-cfg
```

The binary lands in `$(go env GOBIN)` (typically `~/go/bin`). Ensure that's on your `PATH`.

Git diff integration:

```sh
git config diff.tlsg108e.textconv tlsg108e-cfg
git config diff.tlsg108e.binary true
echo '*.cfg diff=tlsg108e' >> .gitattributes
```
