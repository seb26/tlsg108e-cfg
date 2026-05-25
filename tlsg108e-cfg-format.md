---
name: tlsg108e-cfg-format
description: "Reverse-engineered binary format of TP-Link TL-SG108E switch config (.cfg) — VLAN table and PVID layout, verified by controlled-mutation diffs"
metadata: 
  node_type: memory
  type: reference
  originSessionId: 4ce21f44-ee99-40dc-a326-229e7d0a7e49
---

TP-Link TL-SG108E config backup is a 2258-byte proprietary binary blob. Verified field offsets (sample: 8-VLAN config, 8-port switch):

**PVID table** at `0x400-0x40f` — 8 × u16 BE, one per port (1..8). Stored as raw VID values, not indices.

**VLAN table** starts at `0x4a2`:
- `0x4a2-0x4a3`: 2-byte section header `06 00` (meaning unknown)
- `0x4a4+`: 8 entries of 26 bytes each, in creation order

Each 26-byte VLAN entry:
| Offset | Field |
|--------|-------|
| 0-1    | VID (u16 BE) |
| 2-17   | Name (null-padded ASCII, 16 bytes) |
| 18-19  | padding `00 00` |
| 20     | Member port bitmask (bit 0 = port 1, bit 7 = port 8) |
| 21-23  | padding |
| 24     | Tagged port bitmask |
| 25     | flag `0x01` |

Untagged = Member XOR Tagged.

Other readable regions (verified):
- `0x17`: hostname (null-terminated ASCII). Spec previously said `0x18` — corrected after smoke-testing the decoder against a known config with hostname `sw1`; the byte at `0x17` is `'s'`.
- `0x460`: VID lookup table — 9 × u16 BE (first is 0 sentinel, then 8 VIDs in creation order)

Verified by mutation diffs:
- Toggling port 6 tag on VLAN 170 → only byte `0x558` changes (`0x01`→`0x21`), matches entry 7 (external) offset 24.
- Changing port 7 PVID 21→170 → only byte `0x40d` changes (`0x15`→`0xaa`), matches PVID slot for port 7.

Unparsed regions (still binary, contents change on unknown settings): `0x20-0x3ff` (device info, possibly encrypted creds), `0x130-0x1df` (per-port QoS/rate-limit blocks of `00 0f ff f8` / `ff 00 00 00` / `00 10 40 00` patterns), `0x4be+` post-VLAN section.

Tool location: `/Volumes/Development/infrastructure/home-server/network/sw1/tools/tlsg108e-cfg/` (planned Go textconv driver for `git diff`).

Sample fixtures co-located in `network/sw1/`: original `config.cfg` plus controlled-mutation files named `config <description>.cfg`. Keep these as golden test fixtures.
