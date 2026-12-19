package fetchlayer_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	fetchlayer "github.com/fetchlayer-dev/fetchlayer-go"
	"github.com/fetchlayer-dev/fetchlayer-go/reddit"
	"github.com/fetchlayer-dev/fetchlayer-go/twitter"
)

// Search Reddit and print each post's score and title.
func Example() {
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

func ExampleNewClient() {
	client := fetchlayer.NewClient(
		fetchlayer.WithAPIKey("your-key"),        // default: $FETCHLAYER_API_KEY
		fetchlayer.WithUserAgent("my-agent/1.0"), // identifies your app
		fetchlayer.WithMaxRetries(5),             // retries of 429/503 (default 3)
		fetchlayer.WithTimeoutMs(30000),          // API time budget for every request
	)
	_ = client
}

// Optional request fields are pointers; response fields have nil-safe getters.
func ExampleClient_twitterSearch() {
	ctx := context.Background()
	client := fetchlayer.NewClient()
	res, err := client.Twitter.Search(ctx, &twitter.SearchParams{
		Query:    fetchlayer.Ptr("from:golang"),
		Product:  fetchlayer.Ptr("Latest"),
		MinLikes: fetchlayer.Ptr[int64](10),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, t := range res.Tweets {
		fmt.Println(t.GetAuthor().GetHandle(), t.GetCounts().GetLikes(), t.GetText())
	}
}

// Follow nextCursor with an iterator, capped at 3 pages.
func ExampleItems() {
	ctx := context.Background()
	client := fetchlayer.NewClient()
	pages := 0
	for page, err := range client.Twitter.SearchPages(ctx, &twitter.SearchParams{Query: fetchlayer.Ptr("golang")}) {
		if err != nil {
			log.Fatal(err)
		}
		for _, t := range page.Tweets {
			fmt.Println(t.GetText())
		}
		if pages++; pages == 3 {
			break // each page is one billed request
		}
	}

	// Or iterate over the tweets themselves:
	for tweet, err := range fetchlayer.Items(client.Twitter.SearchPages(ctx, nil), (*twitter.SearchResponse).GetTweets) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(tweet.GetID())
		break
	}
}

// Branch on the error code and retryable flag.
func ExampleError() {
	ctx := context.Background()
	client := fetchlayer.NewClient()
	_, err := client.Reddit.Search(ctx, &reddit.SearchParams{Query: ""})
	var apiErr *fetchlayer.Error
	switch {
	case errors.As(err, &apiErr) && apiErr.Code == fetchlayer.CodeInvalidInput:
		fmt.Println("fix the request:", apiErr.Message, apiErr.Missing)
	case errors.As(err, &apiErr) && apiErr.Retryable:
		fmt.Println("try again in", apiErr.RetryAfter)
	case err != nil:
		log.Fatal(err)
	}
}

// A context deadline is sent to the API as timeoutMs.
func ExampleClient_timeout() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client := fetchlayer.NewClient()
	res, err := client.Reddit.Search(ctx, &reddit.SearchParams{Query: "golang"})
	if fetchlayer.ErrorCode(err) == fetchlayer.CodeTimeLimit {
		log.Println("the API ran out of time; ask again with more")
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(res.Items))
}

// Call any endpoint, including ones newer than this SDK.
func ExampleClient_Call() {
	ctx := context.Background()
	client := fetchlayer.NewClient()
	var out map[string]any
	err := client.Call(ctx, "reddit", "POST", "/search", map[string]any{"query": "golang"}, &out)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(out["itemCount"])
}
