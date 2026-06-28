# seedmusicai-org-go

Go metadata and integration helper module for [seedmusicai.org](https://seedmusicai.org).

This module gives Go scripts, content automation jobs, indexing utilities, and future SDK code a stable import path for SeedMusic AI. It exposes the canonical website URL, documentation URL, source repository, local repository path, MDX content path, and Next.js app path used by the project.

## Website focus

SeedMusic AI focuses on AI music generation, lyrics-to-song creation, voice cloning, and melody editing workflows. This first release intentionally publishes a lightweight metadata layer that can grow into a fuller API client later.

## Installation

```bash
go get github.com/youram470-art/seedmusicai-org-go@v0.1.0
```

## Quick start

```go
package main

import (
    "fmt"

    site "github.com/youram470-art/seedmusicai-org-go"
)

func main() {
    fmt.Println(site.Hello())
    fmt.Println(site.Homepage)
    fmt.Printf("%+v\n", site.GetSiteInfo())
}
```

## Links

- Website: https://seedmusicai.org
- Documentation: https://seedmusicai.org/docs
- Source: https://github.com/youram470-art/seedmusicai-org-go
- pkg.go.dev: https://pkg.go.dev/github.com/youram470-art/seedmusicai-org-go

## License

MIT
