package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/trustcheckdev/trustcheck-go/pkg/trustcheck"
)

const usage = "trustcheck health | stats | announcements | breaches [query] [limit]"

func run(args []string) (any, error) {
	api := trustcheck.New()
	ctx := context.Background()
	if len(args) == 1 {
		switch args[0] {
		case "health":
			return api.Health(ctx)
		case "stats":
			return api.Stats(ctx)
		case "announcements":
			return api.Announcements(ctx)
		}
	}
	if len(args) < 1 || len(args) > 3 || args[0] != "breaches" {
		return nil, errors.New(usage)
	}
	query, limit := "", 40
	if len(args) >= 2 {
		query = args[1]
	}
	if len(args) == 3 {
		n, err := strconv.Atoi(args[2])
		if err != nil {
			return nil, err
		}
		limit = n
	}
	return api.Breaches(ctx, query, limit)
}

func main() {
	if len(os.Args) == 1 || os.Args[1] == "--help" {
		fmt.Println(usage)
		return
	}
	result, err := run(os.Args[1:])
	if err == nil {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		err = encoder.Encode(result)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
