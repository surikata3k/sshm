// Command sshm manages OpenSSH client hosts, keys and connections.
package main

import (
	"os"

	"github.com/surikata3k/sshm/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
