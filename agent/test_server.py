import os
import pathlib
import tempfile
import threading
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from unittest.mock import patch
from urllib.error import HTTPError
import server

class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path.startswith("/api/agent/search"):
            self.send_response(200)
            self.end_headers()
            self.wfile.write(b'{"tracks":[]}')
        elif self.path == "/api/agent/health":
            self.send_response(302)
            self.send_header("Location", "/api/agent/search")
            self.end_headers()
        else:
            self.send_error(404)
    def log_message(self, *_):
        pass

class BridgeTest(unittest.TestCase):
    def test_readonly_and_redirect(self):
        http = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        t = threading.Thread(target=http.serve_forever, daemon=True)
        t.start()
        try:
            with tempfile.TemporaryDirectory() as tmp:
                token = pathlib.Path(tmp) / "token"
                token.write_text("a" * 64)
                with patch.dict(os.environ, {"MAOS_URL": "http://127.0.0.1:" + str(http.server_port), "MAOS_AGENT_TOKEN_FILE": str(token)}):
                    self.assertEqual(server.fetch("search", {"q": "a&b"}), {"tracks": []})
                    with self.assertRaises(ValueError):
                        server.fetch("clear")
                    with self.assertRaises(HTTPError):
                        server.fetch("health")
                    with self.assertRaises(ValueError):
                        server.search_library("x", 51)
        finally:
            http.shutdown()
            t.join()
            http.server_close()

class ProtocolTest(unittest.IsolatedAsyncioTestCase):
    async def test_discovery_and_call(self):
        from mcp import Client
        with patch.object(server, "fetch", return_value={"phase": "IDLE"}):
            async with Client(server.mcp) as client:
                names = {tool.name for tool in (await client.list_tools()).tools}
                self.assertEqual(names, {"get_health", "get_playback", "search_library"})
                result = await client.call_tool("get_health", {})
                self.assertFalse(result.is_error)
                self.assertIn("IDLE", str(result.content))

if __name__ == "__main__":
    unittest.main()
