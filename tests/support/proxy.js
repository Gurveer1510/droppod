// Test-only trusted reverse proxy. Browser extraHTTPHeaders do not reliably
// reach WebSocket handshakes; a cookie supplies the fixture IP to this proxy.
// The application never interprets this cookie and no such proxy is deployed.
import http from "node:http";
import net from "node:net";
function headers(req) {
  const raw = /(?:^|;\s*)dropfile_test_ip=([^;]+)/.exec(
    req.headers.cookie ?? "",
  )?.[1];
  const ip =
    raw && net.isIP(decodeURIComponent(raw))
      ? decodeURIComponent(raw)
      : "198.18.0.1";
  return { ...req.headers, "x-real-ip": ip };
}
const server = http.createServer((req, res) => {
  const upstream = http.request(
    {
      host: "127.0.0.1",
      port: 8787,
      path: req.url,
      method: req.method,
      headers: headers(req),
    },
    (response) => {
      res.writeHead(response.statusCode, response.headers);
      response.pipe(res);
    },
  );
  upstream.on("error", () => {
    res.writeHead(502);
    res.end();
  });
  req.pipe(upstream);
});
server.on("upgrade", (req, socket, head) => {
  const upstream = net.connect(8787, "127.0.0.1", () => {
    const lines = Object.entries(headers(req)).flatMap(([key, value]) =>
      Array.isArray(value)
        ? value.map((v) => `${key}: ${v}`)
        : [`${key}: ${value}`],
    );
    upstream.write(
      `${req.method} ${req.url} HTTP/1.1\r\n${lines.join("\r\n")}\r\n\r\n`,
    );
    if (head.length) upstream.write(head);
    socket.pipe(upstream);
    upstream.pipe(socket);
  });
  upstream.on("error", () => socket.destroy());
  socket.on("error", () => upstream.destroy());
  socket.on("close", () => upstream.destroy());
  upstream.on("close", () => socket.destroy());
});
server.listen(8786, "127.0.0.1");
