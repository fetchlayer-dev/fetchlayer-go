// Command recipes runs the recipes from AGENTS.md against the live API.
// It makes about eight billed requests.
//
//	export FETCHLAYER_API_KEY=your-key
//	go run ./examples/recipes
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"time"

	fetchlayer "github.com/fetchlayer-dev/fetchlayer-go"
	"github.com/fetchlayer-dev/fetchlayer-go/reddit"
	"github.com/fetchlayer-dev/fetchlayer-go/twitter"
	"github.com/fetchlayer-dev/fetchlayer-go/youtube"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	client := fetchlayer.NewClient()

	fmt.Println("== 1. Search and keep the top 5 by score")
	top, err := topRedditPosts(ctx, client, "self-hosted analytics", 5)
	check(err)
	for _, p := range top {
		fmt.Printf("%6.0f  %s\n", p.GetScore(), p.GetTitle())
	}

	fmt.Println("\n== 2. One item in full")
	v, err := client.YouTube.Video(ctx, &youtube.VideoParams{Video: "https://www.youtube.com/watch?v=dQw4w9WgXcQ"})
	check(err)
	fmt.Println(v.GetTitle(), v.GetViewCount(), "views,", v.GetDurationSeconds(), "s")

	fmt.Println("\n== 3. Page through a list with a hard cap")
	tweets, err := searchTweets(ctx, client, "golang", 3)
	check(err)
	fmt.Println(len(tweets), "tweets from at most 3 pages")

	fmt.Println("\n== 4. Same question on Reddit and X, merged")
	merged, err := acrossPlatforms(ctx, client, "rust vs go")
	check(err)
	for _, m := range merged[:min(5, len(merged))] {
		fmt.Printf("%-7s %6d  %.70s\n", m.Source, m.Engagement, m.Text)
	}

	fmt.Println("\n== 5. Retryable errors")
	// An empty query is refused with a 400 invalid_input (not billed).
	_, err = client.Reddit.Search(ctx, &reddit.SearchParams{Query: ""})
	explain(err)
}

// Recipe 1.
func topRedditPosts(ctx context.Context, client *fetchlayer.Client, query string, n int) ([]reddit.Item, error) {
	res, err := client.Reddit.Search(ctx, &reddit.SearchParams{Query: query, Limit: fetchlayer.Ptr[int64](25)})
	if err != nil {
		return nil, err
	}
	posts := res.Items
	slices.SortFunc(posts, func(a, b reddit.Item) int { return cmp.Compare(b.GetScore(), a.GetScore()) })
	return posts[:min(n, len(posts))], nil
}

// Recipe 3.
func searchTweets(ctx context.Context, client *fetchlayer.Client, query string, maxPages int) ([]twitter.Tweet, error) {
	var all []twitter.Tweet
	pages := 0
	for page, err := range client.Twitter.SearchPages(ctx, &twitter.SearchParams{Query: fetchlayer.Ptr(query), Product: fetchlayer.Ptr("Latest")}) {
		if err != nil {
			return all, err
		}
		all = append(all, page.Tweets...)
		if pages++; pages == maxPages {
			break // each page is one billed request
		}
	}
	return all, nil
}

// Recipe 4.
type hit struct {
	Source     string
	Text       string
	Engagement int64
}

func acrossPlatforms(ctx context.Context, client *fetchlayer.Client, query string) ([]hit, error) {
	var hits []hit
	r, err := client.Reddit.Search(ctx, &reddit.SearchParams{Query: query, Limit: fetchlayer.Ptr[int64](10)})
	if err != nil {
		return nil, err
	}
	for _, p := range r.Items {
		hits = append(hits, hit{"reddit", p.GetTitle(), int64(p.GetScore() + p.GetCommentCount())})
	}
	x, err := client.Twitter.Search(ctx, &twitter.SearchParams{Query: fetchlayer.Ptr(query), Count: fetchlayer.Ptr[int64](10)})
	if err != nil {
		return nil, err
	}
	for _, t := range x.Tweets {
		c := t.GetCounts()
		hits = append(hits, hit{"x", t.GetText(), c.GetLikes() + c.GetReposts() + c.GetReplies()})
	}
	slices.SortFunc(hits, func(a, b hit) int { return cmp.Compare(b.Engagement, a.Engagement) })
	return hits, nil
}

// Recipe 5.
func explain(err error) {
	var apiErr *fetchlayer.Error
	switch {
	case err == nil:
		fmt.Println("no error")
	case errors.As(err, &apiErr) && apiErr.Retryable:
		// The SDK has already retried 429/503 answers; try again later.
		fmt.Println("retryable, wait", apiErr.RetryAfter, "request", apiErr.RequestID)
	case errors.As(err, &apiErr):
		fmt.Printf("not retryable: %d %s: %s (missing %v)\n", apiErr.StatusCode, apiErr.Code, apiErr.Message, apiErr.Missing)
	default:
		fmt.Println("network error:", err)
	}
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
