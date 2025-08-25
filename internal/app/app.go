package app

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/spf13/cobra"

	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

func Run(rootCommand *cobra.Command) {
	fmt.Println("Welcome")
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("ПВЗ > ")

		if !scanner.Scan() {
			break
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		rootCommand.SetArgs(parts)

		if err := rootCommand.Execute(); err != nil {
			fmt.Println(cstmErr.FormatError(err))
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("%s", err)
	}
}
