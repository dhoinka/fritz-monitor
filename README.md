# FRITZ!Box monitor

Enable TR-064 application access on the router and use a FRITZ!Box account with permission to read router information. Run `go run ./cmd/fritz-monitor` from the project root. The monitor loads an optional `.env` from the working directory at startup. Existing environment variables take precedence. Restart after editing the file.

```dotenv
FRITZ_USER=your-username
FRITZ_PASSWORD='your-password'
# FRITZ_URL=http://192.168.178.1:49000
```

Alternatively, use this zsh prompt to supply credentials for one run.

```zsh
(
  read 'FRITZ_USER?Router username: '
  read -rs 'FRITZ_PASSWORD?Router password: '
  echo
  export FRITZ_USER FRITZ_PASSWORD
  go run ./cmd/fritz-monitor
)
```

Open http://127.0.0.1:8080/ or fetch the latest JSON from /api/status. Stop with Ctrl+C. Restart after correcting an access denial.

The default FRITZ_URL is http://192.168.178.1:49000. HTTP Digest leaves monitoring data unencrypted. Use only on a trusted LAN or set FRITZ_URL to an HTTPS origin such as https://fritz.box:49443 with a trusted, matching certificate.

One collector polls every five seconds. Rates in decimal Mbps need two successful samples. Known hosts include inactive entries. The Go process keeps only the latest sample and each browser tab holds up to five minutes of chart data. Reloading clears the chart.

Run `go test ./...` for tests with a simulated router. See [AVM interfaces](https://avm.de/schnittstellen/) for TR-064 service specifications.
