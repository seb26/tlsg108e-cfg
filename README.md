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
hostname: sw1

vlans:
  1: Default
  10: mgmt

pvids:
  port1: 20
  # ...

vlan-ports:
  port1:
    tagged: [10]
    untagged: [1]
  # ...
```
