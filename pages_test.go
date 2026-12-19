package fetchlayer_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	fetchlayer "github.com/fetchlayer-dev/fetchlayer-go"
	"github.com/fetchlayer-dev/fetchlayer-go/douyin"
	"github.com/fetchlayer-dev/fetchlayer-go/reddit"
	"github.com/fetchlayer-dev/fetchlayer-go/twitter"
)

func page(cursor string, ids ...string) http.HandlerFunc {
	next := `null`
	if cursor != "" {
		next = fmt.Sprintf("%q", cursor)
	}
	tweets := ""
	for i, id := range ids {
		if i > 0 {
			tweets += ","
		}
		tweets += fmt.Sprintf(`{"id":%q}`, id)
	}
	return reply(200, fmt.Sprintf(`{"nextCursor":%s,"tweets":[%s]}`, next, tweets))
}

func TestPagesFollowCursor(t *testing.T) {
	c, f := newFake(t, nil, page("c1", "1", "2"), page("c2", "3"), page("", "4"))
	var ids []string
	for tw, err := range fetchlayer.Items(c.Twitter.SearchPages(context.Background(), &twitter.SearchParams{Query: fetchlayer.Ptr("go")}), (*twitter.SearchResponse).GetTweets) {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, tw.GetID())
	}
	if fmt.Sprint(ids) != "[1 2 3 4]" || f.count() != 3 {
		t.Fatalf("ids = %v, requests = %d", ids, f.count())
	}
	if _, sent := f.get(0).body["cursor"]; sent {
		t.Error("first page sent a cursor")
	}
	if f.get(1).body["cursor"] != "c1" || f.get(2).body["cursor"] != "c2" || f.get(2).body["query"] != "go" {
		t.Errorf("follow-up bodies: %v / %v", f.get(1).body, f.get(2).body)
	}
}

func TestPagesStopOnBreakAndRepeat(t *testing.T) {
	c, f := newFake(t, nil, page("same", "1"))
	n := 0
	for _, err := range c.Twitter.SearchPages(context.Background(), &twitter.SearchParams{Query: fetchlayer.Ptr("go")}) {
		if err != nil {
			t.Fatal(err)
		}
		n++
	}
	// The cursor repeats: the iterator stops instead of looping forever.
	if n != 2 || f.count() != 2 {
		t.Errorf("pages = %d, requests = %d", n, f.count())
	}

	c2, f2 := newFake(t, nil, page("c1", "1"))
	for range c2.Twitter.SearchPages(context.Background(), nil) {
		break
	}
	if f2.count() != 1 {
		t.Errorf("break: requests = %d", f2.count())
	}
}

func TestPagesYieldError(t *testing.T) {
	c, _ := newFake(t, nil, page("c1", "1"), reply(400, `{"code":"invalid_input","retryable":false}`))
	var errs, pages int
	for _, err := range c.Twitter.SearchPages(context.Background(), nil) {
		if err != nil {
			errs++
			continue
		}
		pages++
	}
	if pages != 1 || errs != 1 {
		t.Errorf("pages = %d, errors = %d", pages, errs)
	}
	var items, itemErrs int
	c2, _ := newFake(t, nil, page("c1", "1", "2"), reply(400, `{"code":"invalid_input","retryable":false}`))
	for _, err := range fetchlayer.Items(c2.Twitter.SearchPages(context.Background(), nil), (*twitter.SearchResponse).GetTweets) {
		if err != nil {
			itemErrs++
			continue
		}
		items++
	}
	if items != 2 || itemErrs != 1 {
		t.Errorf("items = %d, errors = %d", items, itemErrs)
	}
}

func TestPagesHasMoreFalse(t *testing.T) {
	c, f := newFake(t, nil, reply(200, `{"hasMore":false,"cursor":"5","videos":[]}`))
	for _, err := range c.Douyin.CollectionVideosPages(context.Background(), &douyin.CollectionVideosParams{}) {
		if err != nil {
			t.Fatal(err)
		}
	}
	if f.count() != 1 {
		t.Errorf("requests = %d", f.count())
	}
}

func TestPagesRedditAfter(t *testing.T) {
	c, f := newFake(t, nil,
		reply(200, `{"items":[{}],"nextPageUrl":"https://api.fetchlayer.dev/reddit/user-posts?username=x&after=t3_abc"}`),
		reply(200, `{"items":[],"nextPageUrl":null}`))
	for _, err := range c.Reddit.UserPostsPages(context.Background(), &reddit.UserPostsParams{}) {
		if err != nil {
			t.Fatal(err)
		}
	}
	if f.count() != 2 || f.get(1).body["after"] != "t3_abc" {
		t.Errorf("requests = %d, second body = %v", f.count(), f.get(1).body)
	}
}
