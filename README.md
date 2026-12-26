# rollbar

[![Lint and Testing](https://github.com/gin-contrib/rollbar/actions/workflows/testing.yml/badge.svg)](https://github.com/gin-contrib/rollbar/actions/workflows/testing.yml)
[![Trivy Security Scan](https://github.com/gin-contrib/rollbar/actions/workflows/trivy-scan.yml/badge.svg)](https://github.com/gin-contrib/rollbar/actions/workflows/trivy-scan.yml)
[![codecov](https://codecov.io/gh/gin-contrib/rollbar/branch/master/graph/badge.svg)](https://codecov.io/gh/gin-contrib/rollbar)
[![Go Reference](https://pkg.go.dev/badge/github.com/gin-contrib/rollbar.svg)](https://pkg.go.dev/github.com/gin-contrib/rollbar)

Middleware to integrate with [rollbar](https://rollbar.com/) error monitoring. It uses [rollbar-go](https://github.com/rollbar/rollbar-go) SDK that reports errors and logs messages.

## Usage

Download and install it:

```sh
go get github.com/gin-contrib/rollbar
```

Import it in your code:

```go
import "github.com/gin-contrib/rollbar"
```

## Example

```go
package main

import (
  "log"

  "github.com/gin-contrib/rollbar"
  "github.com/gin-gonic/gin"

  roll "github.com/rollbar/rollbar-go"
)

func main() {
  roll.SetToken("MY_TOKEN")
  // roll.SetEnvironment("production") // defaults to "development"

  r := gin.Default()
  r.Use(rollbar.Recovery(true))

  if err := r.Run(":8080"); err != nil {
    log.Fatal(err)
  }
}
```

## Panics with gin v1.13.0 or later

Since gin v1.13.0, `gin.Recovery()` adds the recovered panic to `c.Errors`. If you register it after `rollbar.Recovery(false)`, panics that gin recovers are now also reported to Rollbar, at `error` level.

`rollbar.Recovery(true)` is not affected. Neither is registering this middleware after `gin.Default()`, as in the example above: it recovers the panic first and reports it at `critical` level.
