package main

import (
	"context"
	"fmt"
	"log"

	"github.com/trustcheckdev/trustcheck-go/pkg/trustcheck"
)

func main() {
	client := trustcheck.New()
	ctx := context.Background()
	stats, err := client.Stats(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("New breaches this week:", stats.NewThisWeekBreaches)
	catalog, err := client.Breaches(ctx, "Email addresses", 10)
	if err != nil {
		log.Fatal(err)
	}
	for _, item := range catalog.Items {
		fmt.Println(item.AddedDate, item.Name)
	}
}
