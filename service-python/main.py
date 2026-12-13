from http.server import BaseHTTPRequestHandler, HTTPServer


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == "/say":
            self.send_response(200)
            self.send_header("Content-Type", "text/plain")
            self.end_headers()
            self.wfile.write(b"Hello from Python service!")
        else:
            self.send_error(404)


server = HTTPServer(("0.0.0.0", 8078), Handler)
print("Python server started on port 8078", flush=True)
server.serve_forever()