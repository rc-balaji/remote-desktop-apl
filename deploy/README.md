# Deploying Dexk Relay

1. Copy `Caddyfile.example` to `Caddyfile`.
2. Replace `relay.example.com` in both files with a DNS name you own.
3. Point the DNS A/AAAA record to this server.
4. Run `docker compose up -d --build` from this directory.
5. Confirm `https://your-relay-domain/healthz` returns JSON with `ok: true`.
6. Add the repository variable `DEXK_RELAY_PUBLIC_URL=https://your-relay-domain` before building clients.

The relay is the live directory and transport path for numeric Device-ID connections. The numeric ID is stable and not reversible to an IP address. Direct LAN connections remain available without the relay.
