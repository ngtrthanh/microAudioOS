# μ Audio OS — read-only agent diagnostics

MCP is deliberately separate from the audio path. Box A serves bounded read-only JSON on the existing HTTP listener; Box B is unchanged. The MCP stdio bridge runs on the trusted agent workstation (Python 3.11+, official MCP Python SDK 2.3.0). No extra service or polling loop is installed on either audio box.

## Enable locally on A

```sh
/usr/local/bin/maos-ui -init-agent-token
/etc/init.d/S90maos-ui restart
```

The separate credential is /root/.maos-ui/agent-token, mode 0600. Transfer it privately to a local file on the agent workstation. Never commit it or paste it into a chat. The UI admin password cannot authenticate to the agent route, and the agent password cannot access the ordinary UI/API. Delete agent-token locally and restart the UI to revoke. The credential is loaded at startup. Use an isolated trusted LAN only: HTTP Basic is not encrypted. Do not expose the service to the Internet.

## Agent workstation

```sh
python -m venv .venv
# Activate the environment as appropriate for your OS.
python -m pip install -r agent/requirements.txt
```

MCP host configuration example (replace absolute paths and IP, no token in JSON):

```json
{
  "mcpServers": {
    "microaudioos": {
      "command": "/absolute/path/to/.venv/bin/python",
      "args": ["/absolute/path/to/repo/agent/server.py"],
      "env": {
        "MAOS_URL": "http://BOX_A_IP:8080",
        "MAOS_AGENT_TOKEN_FILE": "/absolute/private/path/agent-token"
      }
    }
  }
}
```

Windows uses the actual .venv\\Scripts\\python.exe path. Host configuration formats differ; follow your MCP client's documentation.

| Tool | Purpose |
|---|---|
| get_health | cached Box A state, transport mode, configured device, track/queue counts, last ALSA parameters |
| get_playback | current session and source metadata; unknown position is null |
| search_library | at most 50 metadata matches per call |

No shell, filesystem listing, config edits, playback commands, live endpoint probes, secret disclosure or autonomous tuning. Metadata is untrusted data. No periodic polling: call on demand; avoid repeated library searches while playing. Returned ALSA parameters are not proof of analog or end-to-end bit-perfect output.

Tests: Go agent isolation/credential/search tests and Python mock HTTP bridge tests in CI. Hardware and external agent-host interoperability still need qualification. SDK reference: https://github.com/modelcontextprotocol/python-sdk .
