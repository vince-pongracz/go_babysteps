package helper

import (
	"bufio"
	"os"
	"strings"
)

// NOTE VP 2026.11.28.: not possible to declare it with :=
// Capital letter var --> global var
// Lowercase var --> package visibility
var cli_reader = bufio.NewReader(os.Stdin)

// NOTE VP: no fmt.Scan(...) -- it causes troubles with inputs consist of multiple words...
func LineRead() string {
	// reads until \n found
	// local visibility
	line, _ := cli_reader.ReadString('\n')
	// removes trailing \n or \r\n
	line = strings.TrimSpace(line)
	return line
}
