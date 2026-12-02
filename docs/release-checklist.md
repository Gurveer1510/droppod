# Release evidence still required

- [ ] Linux container build/health/security smoke.
- [ ] External DNS, HTTPS/WSS, exact origin and proxy identity.
- [ ] Two physical devices: direct transfer and independently matching hashes.
- [ ] Live authenticated TURN: valid/invalid/expired credentials, forced-relay file transfer, UDP/TCP/TLS, denied IPv4/IPv6 destinations and quotas.
- [ ] Android Chrome, iOS Safari, desktop Safari/Firefox/Chromium foreground matrix with actual versions and download/memory behavior.
- [ ] Physical-device memory validation at the requested 100 MiB/file and 500 MiB/room limits; use lower settings for constrained devices.
- [ ] Restart, immutable rollback, interrupted-room UX, certificate renewal and secret rotation.
- [ ] Budget alert, privacy/aggregate denominator review and minimal proxy/TURN logs.

Keep the experimental label until these gates pass. Automated local tests are not a universal compatibility or public-launch claim.
