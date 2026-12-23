// stock-exporter captures stock data as Prometheus metrics
package main

import (
	"fmt"
	"os"

	"github.com/akerl/stock-exporter/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
