# Dexk Local Device ID v3

Dexk v1.3.0 is local-only. It does not use a cloud directory or relay.

## Format

A Local Device ID contains 12 digits, normally displayed as:

```text
306 177 551 422
```

The ID has three parts:

1. Version digit `3`.
2. Ten decimal digits containing a reversible, collision-free permutation of the 32-bit private IPv4 address.
3. One Luhn check digit for typo detection.

The codec accepts equivalent formatting such as:

```text
306177551422
306 177 551 422
306-177-551-422
DEXK-306-177-551-422
```

Non-digit separators are ignored. Incorrect digits are rejected by the checksum.

## Mapping

The mapping is one-to-one for IPv4 values. Decoding restores the exact private IPv4 address and Dexk connects on fixed port `45911`.

Examples for the network reported during development:

```text
10.67.44.83   -> 306 177 551 422
192.168.56.1  -> 329 152 675 412
```

The selected routed Wi-Fi adapter should be used, rather than a VirtualBox/host-only adapter.

## Important limits

- This is an **encoding**, not a hash and not encryption.
- Anyone with the algorithm and ID can recover the private IP.
- It works only when controller and host can route to each other on the LAN or trusted VPN.
- The ID changes when the selected IPv4 address changes.
- One-time PIN, visible host approval, and host permissions remain the security boundary.
- IPv6 and public internet routing are intentionally excluded from v1.3.0.
