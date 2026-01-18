# uwurandom-go

A Go version of [Bread's uwurandom.php](https://github.com/BreadTeleporter/uwurandom.php) inspired by the [Rust version](https://git.lunya.pet/lunya/uwurandom-rs).

## Usage

```go
package main

import (
	"fmt"
	"strings"

	"github.com/matu6968/uwurandom-go/uwurandom"
)

func main() {
	output, err := uwurandom.Generate(5000)
	if err != nil {
		fmt.Println(fmt.Sprintf("error: %s", err))
		return
	}
	fmt.Println(strings.Join(output.Output, ""))
}

```
