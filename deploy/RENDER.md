# Free Render demo

Push the current implementation, including render.yaml, to your GitHub repo. In Render choose New > Blueprint, connect the repo, review the plan: free web service, then deploy. It builds the existing Dockerfile and serves Go + embedded frontend together. No Node production build, database, file storage or paid service is declared.

Render supplies PORT and RENDER_EXTERNAL_URL. The app uses that URL as its canonical origin when PUBLIC_ORIGIN is unset. To use a custom domain, explicitly set PUBLIC_ORIGIN to its exact HTTPS origin with no trailing slash. Do not carry the old ngrok PUBLIC_ORIGIN into Render. Container health uses the platform port.

On Render only, configuration selects CF-Connecting-IP from internal/loopback ingress hops. That preserves address-based discovery without using the proxy's address for every visitor. If the header/hop is missing or unexpected, discovery fails closed: it does not group unrelated visitors together. Explicit TRUSTED_PROXIES / PROXY_IP_HEADER settings override the defaults and require verified ingress configuration. Validate actual proxy behavior after deployment; this integration has local tests but no live Render deployment has been performed.

After deploy:

1. Open the exact HTTPS service URL. `/healthz` should return `ok`.
2. Open the same URL on two devices and enable Visible. Verify radar, then approval, consent and matching downloaded hash. Confirm a device from another network is excluded; network hints are not Wi-Fi identity proof.
3. Check browser `/ws` receives HTTP 101. A 403 usually means PUBLIC_ORIGIN is incorrect. If clients connect but do not discover peers, verify the platform's canonical client header and immediate proxy hop before changing trust settings.

The free service sleeps on idle and can restart, losing in-memory rooms. It is a demo/hobby deployment, not an always-on production guarantee. STUN is configured; TURN is not. Same-network/direct transfers can work, but restrictive different-network connections may need separately configured authenticated TURN. This blueprint does not deploy Coturn or integrate a managed TURN API. Do not use a public unauthenticated relay.

Official references: https://render.com/docs/free , https://render.com/docs/websocket , https://render.com/docs/environment-variables , https://render.com/docs/blueprint-spec .
