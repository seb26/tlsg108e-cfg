# tlsg108e-cfg

Standalone Go CLI that decodes TP-Link TL-SG108E `.cfg` backups into deterministic YAML, intended for use as a `git diff` textconv driver.

v1 surfaces VLAN name registry, PVIDs, and per-port tagged/untagged VLAN membership. Other config sections are not decoded ([tlsg108e-cfg-format.md](tlsg108e-cfg-format.md)).

## Install

```sh
git clone <this-repo>
cd tplink-tlsg108e-config
go install ./cmd/tlsg108e-cfg
```

The binary lands in `$(go env GOBIN)` (typically `~/go/bin`). Ensure that's on your `PATH`.

To wire as a git diff driver in a consuming repo:

```
git config diff.tlsg108e.textconv tlsg108e-cfg
git config diff.tlsg108e.binary true
echo '*.cfg diff=tlsg108e' >> .gitattributes
```

## Usage

```sh
tlsg108e-cfg path/to/config.cfg     # decode file to stdout
tlsg108e-cfg -                       # decode stdin to stdout
```

Exits non-zero on any decode error (including unexpected file size — see plan).

## Git diff integration (in a consuming repo)

```sh
git config diff.tlsg108e.textconv tlsg108e-cfg
git config diff.tlsg108e.binary true
echo '*.cfg diff=tlsg108e' >> .gitattributes
```

## Output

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


## Limitations

- only 802.1Q VLAN definitions are supported. MTU VLAN and Port-Based VLAN are not represented here.
- VLAN entries are stored in **creation order** in the binary. The output is keyed by VID (in `vlans`) and by port (in `vlan-ports`), so creation order never reaches the YAML — re-creating a VLAN won't produce noisy unrelated diffs.
