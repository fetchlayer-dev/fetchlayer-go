// Command quickstart searches Reddit with the FetchLayer Go SDK.
//
//	export FETCHLAYER_API_KEY=your-key   # free at https://fetchlayer.dev/signin
//	go run ./examples/quickstart
package main

import (
	"context"
	"fmt"
	"log"

	fetchlayer "github.com/fetchlayer-dev/fetchlayer-go"
	"github.com/fetchlayer-dev/fetchlayer-go/reddit"
)

func main() {
	ctx := context.Background()
	client := fetchlayer.NewClient() // reads FETCHLAYER_API_KEY
	res, err := client.Reddit.Search(ctx, &reddit.SearchParams{Query: "golang generics"})
	if err != nil {
		log.Fatal(err)
	}
	for _, post := range res.Items {
		fmt.Println(post.GetScore(), post.GetTitle())
	}
}
