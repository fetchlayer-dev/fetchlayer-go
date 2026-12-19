# FetchLayer Go SDK

> The official Go SDK for FetchLayer (https://fetchlayer.dev/), the public-data API for 41 platforms: Reddit, X/Twitter, TikTok, Instagram, YouTube, Threads, Bluesky, app stores, Google Maps and other review sites, ad libraries, Amazon, eBay and other marketplaces, Shopify and WooCommerce stores, and search engines. One client covers every endpoint, with typed requests and responses, typed errors, automatic retries on 429/503, cursor-pagination iterators and context deadlines forwarded as timeoutMs. Standard library only, Go 1.23+.

## Install and auth

- Install: `go get github.com/fetchlayer-dev/fetchlayer-go`
- Key: free at https://fetchlayer.dev/signin (30 requests, no card). Set `FETCHLAYER_API_KEY`; `fetchlayer.NewClient()` reads it and sends `Authorization: Bearer <key>` to https://api.fetchlayer.dev.
- No code: `npx fetchlayer` adds the FetchLayer MCP server (https://mcp.fetchlayer.dev) to Claude Code, Codex, Cursor, VS Code, Antigravity, OpenCode and Hermes.

## Usage

```go
client := fetchlayer.NewClient()
res, err := client.Reddit.Search(ctx, &reddit.SearchParams{Query: "golang"})
for _, post := range res.Items { fmt.Println(post.GetTitle()) }
```

- Platform packages: github.com/fetchlayer-dev/fetchlayer-go/<package> (listed below). Request type `<Method>Params`, response type `<Method>Response`.
- Optional request fields are pointers (`fetchlayer.Ptr(v)`). Response fields are pointers with nil-safe `GetX()` getters. `res.RawJSON` holds the raw body.
- Pagination: `client.<Platform>.<Method>Pages(ctx, params)` is an `iter.Seq2` that follows `nextCursor`. Each page is one billed request, so cap it.
- Errors: `*fetchlayer.Error` {StatusCode, Code, Message, Retryable, RetryAfter, RequestID, Missing}. 429/503 are retried automatically.
- Any endpoint: `client.Call(ctx, platform, "POST", "/endpoint", body, &out)`.
- Guide for coding agents: https://github.com/fetchlayer-dev/fetchlayer-go/blob/main/AGENTS.md
- Go reference: https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go
- API docs: https://fetchlayer.dev/documentation · MCP: https://fetchlayer.dev/mcp · Pricing: https://fetchlayer.dev/pricing
