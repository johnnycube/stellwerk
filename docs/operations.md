# Operations

This is on the website now, for the current release:

| | |
|---|---|
| [Operate](https://stellwerk.johanneskueber.com/docs/operate/) | Check, reload, back up, upgrade |
| [How delivery works](https://stellwerk.johanneskueber.com/docs/delivery/) | Retries, circuit breaker, spool, duplicates |
| [Heartbeats and ping URLs](https://stellwerk.johanneskueber.com/docs/heartbeats/) | What has to report |
| [Canary and self ping](https://stellwerk.johanneskueber.com/docs/canary/) | Watching stellwerk itself |
| [Silences and chat commands](https://stellwerk.johanneskueber.com/docs/silences/) | Muting alerts |
| [Test the rules](https://stellwerk.johanneskueber.com/docs/test-rules/) | `stellwerk -test` |
| [Web UI and audit log](https://stellwerk.johanneskueber.com/docs/ui/) | What happened to a message |
| [Metrics](https://stellwerk.johanneskueber.com/docs/metrics/) | Every series |
| [High availability](https://stellwerk.johanneskueber.com/docs/high-availability/) | Two or three nodes |
| [Troubleshooting](https://stellwerk.johanneskueber.com/docs/troubleshooting/) | Error messages |

The source of these pages is in [`site/content/docs`](../site/content/docs).

## Reliability

Permanent failures do not show in the health of stellwerk: after a `404`, or a `301` that is not followed, `/readyz` and the self ping stay fine while every message to that address is lost. What to watch instead is in [How delivery works](../site/content/docs/delivery.md#the-circuit-breaker), and which redirects are followed in [Destinations](../site/content/docs/destinations.md#redirects). Both pages describe the code beside them, the website the current release.
