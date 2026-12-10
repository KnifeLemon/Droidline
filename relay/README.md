# Relay

Use a relay when the PC and the phones are both behind NAT, for example phones on LTE or 5G and a PC on a home router. Both sides connect out to the relay, which pairs them by ID and forwards lines it cannot read. If the phones share the PC's Wi-Fi, or you can forward one port to the PC, you do not need one.

Nobody runs a public relay for Droidline. Deploy your own:

* [`worker/`](worker): Cloudflare Workers. No server to keep running; a few phones fit in the free plan.
* `droidline-relay`: one binary or a Docker image for a VPS.
* [Floo](#on-floo): the same Docker image, hosted for you; no VPS to keep running.

## droidline-relay

```bash
export RELAY_TOKEN=$(openssl rand -hex 24)
droidline-relay --domain relay.example.com      # Let's Encrypt on ports 80 and 443
droidline-relay --listen :8443                  # behind your own TLS proxy
```

Docker:

```bash
docker run -d --restart unless-stopped -e RELAY_TOKEN=... -p 8443:8443 ghcr.io/knifelemon/droidline-relay
```

Then on the PC:

```bash
droidline relay set https://relay.example.com <RELAY_TOKEN>
```

Restart `droidline serve`. Paired phones learn the relay on their next connection; new phones get it from the pairing QR.

## On Floo

[Floo](https://getfloo.com) runs web apps in production (hosting, HTTPS, secrets and logs), and your agent manages them through its [MCP server](https://getfloo.com/docs/guides/mcp). That makes the relay a deploy instead of a server to maintain: Floo terminates HTTPS in front of the relay, so you do not need `--domain` or your own TLS proxy.

1. Connect your agent to the Floo MCP server, following the [Floo MCP guide](https://getfloo.com/docs/guides/mcp).
2. Generate a token and ask the agent to deploy the relay, for example:

   ```bash
   openssl rand -hex 24   # your RELAY_TOKEN; keep it secret
   ```

   > Deploy `relay/Dockerfile` from this repository on Floo, using the repository root as the build context. Set `RELAY_TOKEN` as a secret environment variable. The relay listens on port 8443 and needs WebSocket upgrades forwarded to it.

   The build context matters: the Dockerfile copies `go.mod`, `spec/` and `server/` from the repository root.
3. Check the address Floo gives the app:

   ```bash
   curl https://<your-relay-address>/healthz   # prints ok
   ```

4. Point the PC at it, as with any other relay:

   ```bash
   droidline relay set https://<your-relay-address> <RELAY_TOKEN>
   ```

Restart `droidline serve`. Paired phones learn the relay on their next connection; new phones get it from the pairing QR. Changing `RELAY_TOKEN` invalidates the tickets derived from the old value, so set it once and leave it.
