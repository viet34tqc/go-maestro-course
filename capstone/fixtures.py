#!/usr/bin/env python3
"""Two local fake providers; public fixture data, no external dependencies."""
import json
import argparse
import signal
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import unquote, urlsplit


def handler(schema):
    class Handler(BaseHTTPRequestHandler):
        def do_GET(self):
            path = urlsplit(self.path).path
            if not path.startswith('/devices/'):
                self.send_error(404)
                return
            device_id = unquote(path.removeprefix('/devices/'))
            if not device_id:
                self.send_error(400)
                return
            data = ({'id': device_id, 'name': 'AO fixture', 'online': False}
                    if schema == 'ao' else {'serial': device_id, 'label': 'CloudCheck fixture'})
            encoded = json.dumps(data).encode()
            self.send_response(200)
            self.send_header('Content-Type', 'application/json')
            self.send_header('Content-Length', str(len(encoded)))
            self.end_headers()
            self.wfile.write(encoded)

    return Handler


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--ao-port', type=int, default=18081)
    parser.add_argument('--cc-port', type=int, default=18082)
    args = parser.parse_args()
    servers = []
    threads = []
    stopped = threading.Event()
    for event in (signal.SIGINT, signal.SIGTERM):
        signal.signal(event, lambda *_: stopped.set())
    try:
        for port, schema in ((args.ao_port, 'ao'), (args.cc_port, 'cc')):
            server = ThreadingHTTPServer(('127.0.0.1', port), handler(schema))
            thread = threading.Thread(target=server.serve_forever, daemon=True)
            servers.append(server)
            threads.append(thread)
            thread.start()
        print(f'Fixtures: AO :{args.ao_port}, CloudCheck :{args.cc_port}. Ctrl-C to stop.', flush=True)
        stopped.wait()
    finally:
        for server in servers:
            server.shutdown()
            server.server_close()
        for thread in threads:
            thread.join()


if __name__ == '__main__':
    main()
