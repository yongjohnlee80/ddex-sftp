# ddex-sftp

An SFTP server that doesn't make you want to throw your laptop out the window.

## What is this?

`ddex-sftp` is a Go library for spinning up SFTP servers — either a plain vanilla one or a specialized server built for inbound [DDEX](https://ddex.net/) music delivery ingestion. It's the kind of thing you reach for when you need an SFTP endpoint yesterday and don't want to duct-tape together SSH configs at 2 AM.

## Why?

Because standing up an SFTP server in Go shouldn't require a PhD in SSH internals. And if you're in the music industry dealing with DDEX batch deliveries, you've already got enough problems.

## Design Philosophy

**Bring your own everything.** This library is deliberately modular so it plays nicely with whatever you've already built:

- **Authentication** — Plug in your own auth backend. Password auth ships out of the box, but the `Auth` interface is yours to implement however you like. LDAP, OAuth, a spreadsheet your ops team swears by — no judgment.

- **Storage drivers** — Local filesystem and Google Cloud Storage are included. Need S3? Azure Blob? A network-attached tostrader from 2003? Implement the `Driver` interface and you're in business.

- **Logging** — The generic `Logger` interface means you wire in your existing logging stack instead of adopting yet another opinionated logger that formats things slightly differently than the other five you're already using.

- **Batch handling** — For DDEX workflows, the server automatically detects `BatchComplete` manifest uploads and triggers your `BatchHandler` with the manifest payload. You handle the business logic; the server handles the plumbing.

## Quick Start

```go
package main

import (
    "log"

    "golang.org/x/crypto/ssh"

    ddex "github.com/yongjohnlee80/ddex-sftp"
    "github.com/yongjohnlee80/ddex-sftp/auth"
)

func main() {
    // Parse your host key
    hostKey, _ := ssh.ParsePrivateKey([]byte("your-private-key"))

    // Set up a user
    user := auth.NewSimpleUser("alice", "s3cret")

    // Create the server
    server, err := ddex.NewServer(
        yourLogger,
        &ddex.ServerOptions{
            Auth:    auth.NewPasswordAuth(user),
            Port:    2022,
            HostKey: hostKey,
            Driver:  ddex.LocalDriverFactory("/var/sftp"),
        },
    )
    if err != nil {
        log.Fatal(err)
    }

    log.Fatal(server.ListenAndServe())
}
```

## Storage Drivers

| Driver | Status | Description |
|--------|--------|-------------|
| Local filesystem | Included | Files on disk. Old reliable. |
| Google Cloud Storage | Included | For when "the cloud" is actually the answer. |
| _Your custom driver_ | `Driver` interface | Go wild. |

## Status

This is **beta** — the first public cut. The core is solid and functional, but there are more features on the roadmap:

- Additional auth methods (public key registry, multi-user stores)
- DDEX validation and batch handling (manifests, and resources)
- More storage drivers
- Rate limiting and connection management
- Transfer hooks and event callbacks
- Improved metrics and observability

Expect the API to evolve. If something breaks between versions, it probably got better.

## License

This project is licensed under the [BSD 2-Clause License](LICENSE).

In short: do whatever you want with it — use it, modify it, ship it in your own product, sell it on a USB stick at a flea market. Just keep the copyright notice and license text intact when you redistribute. No warranties, no guarantees, no strings attached beyond that.

## Contributing

This is a personal project in its early days. Issues and ideas are welcome — pull requests even more so.
