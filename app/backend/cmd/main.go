// The PG003 operational entry point is cmd/serve-final.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "Gunakan go run ./cmd/serve-final untuk menjalankan API PG003.")
	os.Exit(2)
}
