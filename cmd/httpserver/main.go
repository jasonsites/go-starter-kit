package main

import (
	"github.com/jasonsites/go-starter-kit/internal/runtime"
)

func main() {
	runconf := &runtime.RunConfig{Entry: "http"}
	runtime.NewRuntime(nil).Run(runconf)
}
