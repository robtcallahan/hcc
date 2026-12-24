package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/robtcallahan/hcc/pkg/things"
)

func main() {
	dbFile, err := things.FindDatabase()
	if err != nil {
		log.Fatal(err)
	}

	client, err := things.New(dbFile)
	if err != nil {
		log.Fatal(err)
	}

	//today := "CrgKv3pN7D82EDDaHukrE4"
	nextUp := "2LsixJXB4nKMrH6VXSBGjq"

	ctx := context.Background()
	items, err := client.GetToday(ctx, nextUp, time.Now())
	if err != nil {
		log.Fatal(err)
	}

	for _, item := range items {
		fmt.Println(item)
	}
}
