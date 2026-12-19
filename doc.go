// Package fetchlayer is the official Go SDK for FetchLayer (https://fetchlayer.dev/),
// the public-data API that returns Reddit, X/Twitter, TikTok, Instagram, YouTube,
// reviews, ad libraries, marketplaces and search results from 41 platforms as
// typed JSON.
//
// One [Client] covers every platform and endpoint, with typed requests and
// responses, typed errors, automatic retries and pagination iterators. It uses
// only the standard library.
//
// # Quick start
//
// No code: run "npx fetchlayer". It finds Claude Code, Codex, Cursor, VS Code,
// Antigravity, OpenCode and Hermes on your machine, signs you up free and adds
// the FetchLayer MCP server (https://mcp.fetchlayer.dev) to each one.
//
// From code:
//
//	go get github.com/fetchlayer-dev/fetchlayer-go
//	export FETCHLAYER_API_KEY=your-key   # free at https://fetchlayer.dev/signin
//
//	client := fetchlayer.NewClient() // reads FETCHLAYER_API_KEY
//	res, err := client.Reddit.Search(ctx, &reddit.SearchParams{Query: "golang generics"})
//	if err != nil { log.Fatal(err) }
//	for _, post := range res.Items { fmt.Println(post.GetScore(), post.GetTitle()) }
//
// # Authentication
//
// [NewClient] reads the API key from the FETCHLAYER_API_KEY environment
// variable; [WithAPIKey] sets it in code. The key is sent as
// "Authorization: Bearer <key>" to https://api.fetchlayer.dev. A new account
// gets 30 free requests with no card; after that the API bills per request
// (https://fetchlayer.dev/pricing). A Client is safe for concurrent use.
//
// # Platforms and endpoints
//
// Each platform is a field on the client (client.Reddit, client.Twitter,
// client.GoogleMaps, …) backed by a package of the same name in lower case,
// for example [github.com/fetchlayer-dev/fetchlayer-go/twitter]. Every endpoint
// is a method that takes (ctx, *<Method>Params) and returns
// (*<Method>Response, error). [Platforms] lists every platform and endpoint
// with its documentation URL.
//
// # Requests and responses
//
// Required request fields are plain values. Optional ones are pointers, and a
// nil field is not sent. Use [Ptr] to make them:
//
//	client.Twitter.Search(ctx, &twitter.SearchParams{Query: fetchlayer.Ptr("from:golang"), MinLikes: fetchlayer.Ptr[int64](10)})
//
// The API may leave out any response field or send it as null, so response
// fields are pointers with nil-safe getters that return the zero value instead.
// Getters chain: t.GetAuthor().GetHandle(). Decoding is tolerant: a field of
// an unexpected JSON type gets its zero value instead of failing the call (see
// [WithDecodeErrorHandler]). The response's RawJSON keeps the body exactly as
// received. [Client.Call] reaches any endpoint, including ones newer than this
// version.
//
// # Errors and retries
//
// A non-2xx answer is an [*Error] carrying the HTTP status, a stable Code (see
// the Code constants), Retryable, RetryAfter, RequestID and, for invalid input,
// Missing. Branch on Code and Retryable, not on the message:
//
//	var apiErr *fetchlayer.Error
//	if errors.As(err, &apiErr) && apiErr.Code == fetchlayer.CodeNotFound { … }
//
// Answers of 429 and 503 that the API marks retryable are retried
// automatically, 3 times by default ([WithMaxRetries]). The client waits as
// long as Retry-After asks (up to [WithMaxRetryWait]), or backs off
// exponentially. Errors marked "retryable": false (such as quota_exceeded and
// spend_cap_reached) are returned at once. Retryable errors are not billed.
//
// # Pagination
//
// List endpoints return nextCursor, which you pass back as cursor (Reddit:
// after) for the next page. Each such endpoint also has a <Method>Pages
// method returning an [iter.Seq2] that follows it; [Items] flattens the pages
// into items:
//
//	pages := client.Twitter.SearchPages(ctx, &twitter.SearchParams{Query: fetchlayer.Ptr("golang")})
//	for tweet, err := range fetchlayer.Items(pages, (*twitter.SearchResponse).GetTweets) { … }
//
// Each page is one billed request, so cap the number of pages and break when
// you have enough.
//
// # Timeouts
//
// Use a context deadline. The SDK forwards it to the API as timeoutMs (kept
// within each platform's accepted range), so the API answers before your
// deadline, with what it has or a retryable 503, instead of being cut off.
// [WithTimeoutMs] sets a default for every request; a request's own TimeoutMs
// wins. [WithDeadlineTimeout] turns forwarding off.
//
// # Use with AI agents / MCP
//
// Agents can use FetchLayer without code through the MCP server at
// https://mcp.fetchlayer.dev (setup: https://fetchlayer.dev/mcp, or run
// "npx fetchlayer"). For agents writing Go, the repository's AGENTS.md and
// llms.txt list the pattern to use and every method.
//
// Documentation: https://fetchlayer.dev/documentation
package fetchlayer
