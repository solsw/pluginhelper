# pluginhelper
[![Go Reference](https://pkg.go.dev/badge/github.com/solsw/pluginhelper.svg)](https://pkg.go.dev/github.com/solsw/pluginhelper)
[![GitHub](https://img.shields.io/badge/github--green?logo=github)](https://github.com/solsw/pluginhelper)

`pluginhelper` looks up exported Go plugin symbols and returns them as the type you request. Use `Value[T](p, name)` when you already have an open `*plugin.Plugin`. Use `ValuePath[T](path, name)` to open a plugin and look up a symbol in one call.

## Installation

From your Go module, run

```sh
go get github.com/solsw/pluginhelper
```

The package requires Go 1.18 or later. To load plugins, use a supported Linux, FreeBSD, or macOS target with cgo enabled. Build the host and plugin with the same Go toolchain, compatible build settings, and identical source for shared dependencies. [Go plugin documentation](https://pkg.go.dev/plugin)

## Example

Save this plugin as `counter/main.go` in your module. It exports a variable and a function that updates it.

```go
package main

var Count int

func Add(n int) { Count += n }
```

Save the host as `host/main.go`. Look up `Count` as `*int` because a variable symbol points to the plugin's storage. Look up `Add` using its declared function signature.

```go
package main

import (
	"fmt"
	"log"
	"plugin"

	"github.com/solsw/pluginhelper"
)

func main() {
	p, err := plugin.Open("./counter.so")
	if err != nil {
		log.Fatal(err)
	}
	count, err := pluginhelper.Value[*int](p, "Count")
	if err != nil {
		log.Fatal(err)
	}
	add, err := pluginhelper.Value[func(int)](p, "Add")
	if err != nil {
		log.Fatal(err)
	}
	add(3)
	fmt.Println(*count) // 3
}
```

Build the plugin and run the host from the module root.

```sh
go build -buildmode=plugin -o counter.so ./counter
go run ./host
```

For a single lookup, `pluginhelper.ValuePath[*int]("./counter.so", "Count")` returns the same pointer and an error result.

## Errors

Both helpers return the zero value of `T` and an error if the symbol is missing or its type fails the assertion to `T`. For example, requesting `Count` as `int` returns `0` and an error identifying the symbol's actual type as `*int`. `ValuePath` also returns the zero value of `T` and the error from `plugin.Open` if opening the file fails.
