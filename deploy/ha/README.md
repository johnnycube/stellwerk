# Two or three nodes

High availability is optional and off by default. How to set it up, with a Caddyfile for the load balancer, is on the website: **[stellwerk.johanneskueber.com/docs/high-availability](https://stellwerk.johanneskueber.com/docs/high-availability/)**. The source of that page is [`site/content/docs/high-availability.md`](../../site/content/docs/high-availability.md).

Binaries built with `-tags noha` contain no cluster code and refuse `ha.enabled: true`.
