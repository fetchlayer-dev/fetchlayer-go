# FetchLayer Go SDK

<p align="center">
<a href="https://fetchlayer.dev/documentation/integrations/ai-agents#sdk-go">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/fetchlayer-dev/fetchlayer-go/main/assets/banner-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/fetchlayer-dev/fetchlayer-go/main/assets/banner-light.svg">
  <img alt="FetchLayer for Go: official SDK for 41 platforms" src="https://raw.githubusercontent.com/fetchlayer-dev/fetchlayer-go/main/assets/banner.png" width="100%">
</picture>
</a>
</p>

<p align="center">
<a href="https://fetchlayer.dev/"><picture><source media="(prefers-color-scheme: light)" srcset="https://fetchlayer.dev/api/badge/tile/requests.svg?theme=light"><img alt="FetchLayer Requests today (live)" src="https://fetchlayer.dev/api/badge/tile/requests.svg?theme=dark" width="200"></picture></a>&nbsp;
<a href="https://status.fetchlayer.dev/"><picture><source media="(prefers-color-scheme: light)" srcset="https://fetchlayer.dev/api/badge/tile/uptime.svg?theme=light"><img alt="FetchLayer Uptime, 30 days (live)" src="https://fetchlayer.dev/api/badge/tile/uptime.svg?theme=dark" width="200"></picture></a>&nbsp;
<a href="https://fetchlayer.dev/mcp"><picture><source media="(prefers-color-scheme: light)" srcset="https://fetchlayer.dev/api/badge/tile/mcp-tools.svg?theme=light"><img alt="FetchLayer MCP tools (live)" src="https://fetchlayer.dev/api/badge/tile/mcp-tools.svg?theme=dark" width="200"></picture></a>&nbsp;
<a href="https://fetchlayer.dev/documentation"><picture><source media="(prefers-color-scheme: light)" srcset="https://fetchlayer.dev/api/badge/tile/platforms.svg?theme=light"><img alt="FetchLayer Platforms (live)" src="https://fetchlayer.dev/api/badge/tile/platforms.svg?theme=dark" width="200"></picture></a>
</p>

<p align="center">
<a href="https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/fetchlayer-dev/fetchlayer-go.svg"></a>&nbsp;
<a href="https://github.com/fetchlayer-dev/fetchlayer-go/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/fetchlayer-dev/fetchlayer-go/actions/workflows/ci.yml/badge.svg"></a>&nbsp;
<a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-blue.svg"></a>&nbsp;
<a href="https://fetchlayer.dev/documentation"><img alt="Docs" src="https://img.shields.io/badge/docs-fetchlayer.dev-111"></a>&nbsp;
<a href="go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/fetchlayer-dev/fetchlayer-go"></a>
</p>

The official Go SDK for [FetchLayer](https://fetchlayer.dev/), the public-data API that returns Reddit, X/Twitter, TikTok, Instagram, YouTube, reviews, ad libraries, marketplaces and search results from 41 platforms as typed JSON. One client covers every platform and endpoint, with typed requests and responses, typed errors, automatic retries, and pagination iterators. It uses only the Go standard library.

> **Open-source SDK, hosted API.** This module is MIT-licensed. The API needs a free [FetchLayer API key](https://fetchlayer.dev/signin): 30 free requests, no card. After that you pay per request ([pricing](https://fetchlayer.dev/pricing)).

## Quick start

**Use it from your AI agent (no code):**

```bash
npx fetchlayer
```

This finds Claude Code, Codex, Cursor, VS Code, Antigravity, OpenCode and Hermes on your machine, signs you up free and adds the FetchLayer MCP server to each one.

**Use it from code:**

```bash
go get github.com/fetchlayer-dev/fetchlayer-go
export FETCHLAYER_API_KEY=your-key
```

```go
client := fetchlayer.NewClient() // reads FETCHLAYER_API_KEY
res, err := client.Reddit.Search(ctx, &reddit.SearchParams{Query: "golang generics"})
if err != nil { log.Fatal(err) }
for _, post := range res.Items { fmt.Println(post.GetScore(), post.GetTitle()) }
```

The complete program, with imports, is in [examples/quickstart](examples/quickstart/main.go). Run it with `go run ./examples/quickstart`.

## Contents

- [Install](#install)
- [Authentication](#authentication)
- [Platforms and endpoints](#platforms-and-endpoints)
- [Requests and responses](#requests-and-responses)
- [Errors and retries](#errors-and-retries)
- [Pagination](#pagination)
- [Timeouts](#timeouts)
- [Media downloads](#media-downloads)
- [Use with AI agents / MCP](#use-with-ai-agents--mcp)
- [FAQ](#faq)
- [Related SDKs](#related-sdks)

## Install

```bash
go get github.com/fetchlayer-dev/fetchlayer-go
```

It needs Go 1.23 or newer (for range-over-func iterators) and has no dependencies outside the standard library.

## Authentication

1. Sign in at [fetchlayer.dev/signin](https://fetchlayer.dev/signin). It's free, with 30 requests and no card.
2. Copy your API key from the dashboard.
3. Put it in the `FETCHLAYER_API_KEY` environment variable, or pass it in code:

```go
client := fetchlayer.NewClient(fetchlayer.WithAPIKey(os.Getenv("MY_KEY")))
```

The key is sent as `Authorization: Bearer <key>`. A `Client` is safe for concurrent use: create one and share it.

Other options: `WithBaseURL`, `WithHTTPClient`, `WithUserAgent`, `WithMaxRetries`, `WithMaxRetryWait`, `WithTimeoutMs`, `WithDeadlineTimeout` and `WithDecodeErrorHandler`.

## Platforms and endpoints

Each platform is a field on the client (`client.Twitter`, `client.GoogleMaps`, …) backed by its own package (`github.com/fetchlayer-dev/fetchlayer-go/twitter`, …). Every endpoint is a method that takes `(ctx, *<Method>Params)` and returns `(*<Method>Response, error)`. Each method links to its reference on fetchlayer.dev. `fetchlayer.Platforms` lists the same table at run time.

<!-- BEGIN GENERATED PLATFORMS (go generate) -->
41 platforms, 305 endpoints. Methods marked ⟳ also have a `…Pages` iterator.

| Platform | Client field | Endpoints (Go methods) |
|---|---|---|
| [Reddit](https://fetchlayer.dev/documentation/reddit) | `client.Reddit` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/reddit)) | [Search ⟳](https://fetchlayer.dev/documentation/reddit/endpoints/search) · [SearchComments ⟳](https://fetchlayer.dev/documentation/reddit/endpoints/search-comments) · [Post](https://fetchlayer.dev/documentation/reddit/endpoints/post) · [MoreComments](https://fetchlayer.dev/documentation/reddit/endpoints/more-comments) · [CommunityPosts ⟳](https://fetchlayer.dev/documentation/reddit/endpoints/community-posts) · [DomainPosts ⟳](https://fetchlayer.dev/documentation/reddit/endpoints/domain-posts) · [CommunityDetails](https://fetchlayer.dev/documentation/reddit/endpoints/community-details) · [UserProfile](https://fetchlayer.dev/documentation/reddit/endpoints/user-profile) · [UserPosts ⟳](https://fetchlayer.dev/documentation/reddit/endpoints/user-posts) · [UserComments ⟳](https://fetchlayer.dev/documentation/reddit/endpoints/user-comments) · [CommunityComments ⟳](https://fetchlayer.dev/documentation/reddit/endpoints/community-comments) · [SearchCommunities ⟳](https://fetchlayer.dev/documentation/reddit/endpoints/search-communities) · [SearchUsers ⟳](https://fetchlayer.dev/documentation/reddit/endpoints/search-users) · [CommentPermalink](https://fetchlayer.dev/documentation/reddit/endpoints/comment-permalink) · [Popular ⟳](https://fetchlayer.dev/documentation/reddit/endpoints/popular) · [Leaderboard ⟳](https://fetchlayer.dev/documentation/reddit/endpoints/leaderboard) · [ResolveURLType](https://fetchlayer.dev/documentation/reddit/endpoints/resolve-url-type) · [Explore](https://fetchlayer.dev/documentation/reddit/endpoints/explore) |
| [X (Twitter)](https://fetchlayer.dev/documentation/twitter) | `client.Twitter` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/twitter)) | [Search ⟳](https://fetchlayer.dev/documentation/twitter/endpoints/search) · [TweetDetail](https://fetchlayer.dev/documentation/twitter/endpoints/tweet-detail) · [TweetReplies ⟳](https://fetchlayer.dev/documentation/twitter/endpoints/tweet-replies) · [TweetQuotes ⟳](https://fetchlayer.dev/documentation/twitter/endpoints/tweet-quotes) · [TweetThread ⟳](https://fetchlayer.dev/documentation/twitter/endpoints/tweet-thread) · [VideoTranscript](https://fetchlayer.dev/documentation/twitter/endpoints/video-transcript) · [UserProfileDetails](https://fetchlayer.dev/documentation/twitter/endpoints/user-profile-details) · [AboutProfile](https://fetchlayer.dev/documentation/twitter/endpoints/about-profile) · [UserTweets ⟳](https://fetchlayer.dev/documentation/twitter/endpoints/user-tweets) · [UserReplies ⟳](https://fetchlayer.dev/documentation/twitter/endpoints/user-replies) · [Following ⟳](https://fetchlayer.dev/documentation/twitter/endpoints/following) · [Followers ⟳](https://fetchlayer.dev/documentation/twitter/endpoints/followers) · [VerifiedFollowers ⟳](https://fetchlayer.dev/documentation/twitter/endpoints/verified-followers) |
| [YouTube](https://fetchlayer.dev/documentation/youtube) | `client.YouTube` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/youtube)) | [Comments ⟳](https://fetchlayer.dev/documentation/youtube/endpoints/comments) · [Transcript](https://fetchlayer.dev/documentation/youtube/endpoints/transcript) · [Replies](https://fetchlayer.dev/documentation/youtube/endpoints/replies) · [Search ⟳](https://fetchlayer.dev/documentation/youtube/endpoints/search) · [Video](https://fetchlayer.dev/documentation/youtube/endpoints/video) · [Channel](https://fetchlayer.dev/documentation/youtube/endpoints/channel) |
| [TikTok](https://fetchlayer.dev/documentation/tiktok) | `client.TikTok` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/tiktok)) | [UserProfile](https://fetchlayer.dev/documentation/tiktok/endpoints/user-profile) · [UserVideos ⟳](https://fetchlayer.dev/documentation/tiktok/endpoints/user-videos) · [VideoDetail](https://fetchlayer.dev/documentation/tiktok/endpoints/video-detail) · [Comments ⟳](https://fetchlayer.dev/documentation/tiktok/endpoints/comments) · [VideoTranscript](https://fetchlayer.dev/documentation/tiktok/endpoints/video-transcript) · [SearchVideos ⟳](https://fetchlayer.dev/documentation/tiktok/endpoints/search-videos) · [HashtagVideos ⟳](https://fetchlayer.dev/documentation/tiktok/endpoints/hashtag-videos) · [ResolveURL](https://fetchlayer.dev/documentation/tiktok/endpoints/resolve-url) · [Media](https://fetchlayer.dev/documentation/tiktok/endpoints/media) |
| [Instagram](https://fetchlayer.dev/documentation/instagram) | `client.Instagram` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/instagram)) | [UserProfile](https://fetchlayer.dev/documentation/instagram/endpoints/user-profile) · [UserPosts ⟳](https://fetchlayer.dev/documentation/instagram/endpoints/user-posts) · [HashtagPosts ⟳](https://fetchlayer.dev/documentation/instagram/endpoints/hashtag-posts) · [TaggedPosts ⟳](https://fetchlayer.dev/documentation/instagram/endpoints/tagged-posts) · [UserReels ⟳](https://fetchlayer.dev/documentation/instagram/endpoints/user-reels) · [TrialReels](https://fetchlayer.dev/documentation/instagram/endpoints/trial-reels) · [UserStories](https://fetchlayer.dev/documentation/instagram/endpoints/user-stories) · [PostDetail](https://fetchlayer.dev/documentation/instagram/endpoints/post-detail) · [PostComments ⟳](https://fetchlayer.dev/documentation/instagram/endpoints/post-comments) · [CommentReplies ⟳](https://fetchlayer.dev/documentation/instagram/endpoints/comment-replies) · [ReelsFeed ⟳](https://fetchlayer.dev/documentation/instagram/endpoints/reels-feed) · [ReelsSearch ⟳](https://fetchlayer.dev/documentation/instagram/endpoints/reels-search) · [TrendingSearches](https://fetchlayer.dev/documentation/instagram/endpoints/trending-searches) · [ResolveURL](https://fetchlayer.dev/documentation/instagram/endpoints/resolve-url) · [Media](https://fetchlayer.dev/documentation/instagram/endpoints/media) |
| [Threads](https://fetchlayer.dev/documentation/threads) | `client.Threads` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/threads)) | [PostDetail](https://fetchlayer.dev/documentation/threads/endpoints/post-detail) · [PostReplies ⟳](https://fetchlayer.dev/documentation/threads/endpoints/post-replies) · [UserProfile](https://fetchlayer.dev/documentation/threads/endpoints/user-profile) · [UserThreads ⟳](https://fetchlayer.dev/documentation/threads/endpoints/user-threads) · [SearchPosts](https://fetchlayer.dev/documentation/threads/endpoints/search-posts) · [SearchUsers](https://fetchlayer.dev/documentation/threads/endpoints/search-users) · [TopicPosts](https://fetchlayer.dev/documentation/threads/endpoints/topic-posts) · [TrendingTopics](https://fetchlayer.dev/documentation/threads/endpoints/trending-topics) · [ResolveURL](https://fetchlayer.dev/documentation/threads/endpoints/resolve-url) · [Media](https://fetchlayer.dev/documentation/threads/endpoints/media) |
| [Bluesky](https://fetchlayer.dev/documentation/bluesky) | `client.Bluesky` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/bluesky)) | [PostDetail](https://fetchlayer.dev/documentation/bluesky/endpoints/post-detail) · [PostReplies](https://fetchlayer.dev/documentation/bluesky/endpoints/post-replies) · [PostQuotes ⟳](https://fetchlayer.dev/documentation/bluesky/endpoints/post-quotes) · [PostLikes ⟳](https://fetchlayer.dev/documentation/bluesky/endpoints/post-likes) · [PostReposts ⟳](https://fetchlayer.dev/documentation/bluesky/endpoints/post-reposts) · [UserProfile](https://fetchlayer.dev/documentation/bluesky/endpoints/user-profile) · [UserPosts ⟳](https://fetchlayer.dev/documentation/bluesky/endpoints/user-posts) · [UserLikes ⟳](https://fetchlayer.dev/documentation/bluesky/endpoints/user-likes) · [UserFollowers ⟳](https://fetchlayer.dev/documentation/bluesky/endpoints/user-followers) · [UserFollowing ⟳](https://fetchlayer.dev/documentation/bluesky/endpoints/user-following) · [SearchPosts ⟳](https://fetchlayer.dev/documentation/bluesky/endpoints/search-posts) · [HashtagPosts ⟳](https://fetchlayer.dev/documentation/bluesky/endpoints/hashtag-posts) · [SearchUsers ⟳](https://fetchlayer.dev/documentation/bluesky/endpoints/search-users) · [TrendingTopics](https://fetchlayer.dev/documentation/bluesky/endpoints/trending-topics) · [TopicPosts ⟳](https://fetchlayer.dev/documentation/bluesky/endpoints/topic-posts) · [FeedPosts ⟳](https://fetchlayer.dev/documentation/bluesky/endpoints/feed-posts) · [FeedDetail ⟳](https://fetchlayer.dev/documentation/bluesky/endpoints/feed-detail) · [ListDetail ⟳](https://fetchlayer.dev/documentation/bluesky/endpoints/list-detail) · [ListPosts ⟳](https://fetchlayer.dev/documentation/bluesky/endpoints/list-posts) · [StarterPack ⟳](https://fetchlayer.dev/documentation/bluesky/endpoints/starter-pack) · [ResolveURL](https://fetchlayer.dev/documentation/bluesky/endpoints/resolve-url) · [Media](https://fetchlayer.dev/documentation/bluesky/endpoints/media) |
| [Weibo](https://fetchlayer.dev/documentation/weibo) | `client.Weibo` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/weibo)) | [PostDetail](https://fetchlayer.dev/documentation/weibo/endpoints/post-detail) · [PostComments ⟳](https://fetchlayer.dev/documentation/weibo/endpoints/post-comments) · [CommentReplies ⟳](https://fetchlayer.dev/documentation/weibo/endpoints/comment-replies) · [UserProfile](https://fetchlayer.dev/documentation/weibo/endpoints/user-profile) · [UserPosts ⟳](https://fetchlayer.dev/documentation/weibo/endpoints/user-posts) · [SearchPosts ⟳](https://fetchlayer.dev/documentation/weibo/endpoints/search-posts) · [SearchUsers](https://fetchlayer.dev/documentation/weibo/endpoints/search-users) · [Trending](https://fetchlayer.dev/documentation/weibo/endpoints/trending) · [ResolveURL](https://fetchlayer.dev/documentation/weibo/endpoints/resolve-url) · [Media](https://fetchlayer.dev/documentation/weibo/endpoints/media) |
| [Douyin](https://fetchlayer.dev/documentation/douyin) | `client.Douyin` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/douyin)) | [VideoDetail](https://fetchlayer.dev/documentation/douyin/endpoints/video-detail) · [VideoComments ⟳](https://fetchlayer.dev/documentation/douyin/endpoints/video-comments) · [CommentReplies ⟳](https://fetchlayer.dev/documentation/douyin/endpoints/comment-replies) · [RelatedVideos](https://fetchlayer.dev/documentation/douyin/endpoints/related-videos) · [CollectionVideos ⟳](https://fetchlayer.dev/documentation/douyin/endpoints/collection-videos) · [UserProfile](https://fetchlayer.dev/documentation/douyin/endpoints/user-profile) · [UserVideos](https://fetchlayer.dev/documentation/douyin/endpoints/user-videos) · [Trending](https://fetchlayer.dev/documentation/douyin/endpoints/trending) · [HashtagDetail](https://fetchlayer.dev/documentation/douyin/endpoints/hashtag-detail) · [ResolveURL](https://fetchlayer.dev/documentation/douyin/endpoints/resolve-url) |
| [Link in Bio](https://fetchlayer.dev/documentation/link-in-bio) | `client.LinkInBio` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/linkinbio)) | [Profile](https://fetchlayer.dev/documentation/link-in-bio/endpoints/profile) · [Links](https://fetchlayer.dev/documentation/link-in-bio/endpoints/links) · [UnwrapLink](https://fetchlayer.dev/documentation/link-in-bio/endpoints/unwrap-link) · [DetectProvider](https://fetchlayer.dev/documentation/link-in-bio/endpoints/detect-provider) · [ResolveURL](https://fetchlayer.dev/documentation/link-in-bio/endpoints/resolve-url) |
| [App Store](https://fetchlayer.dev/documentation/appstore) | `client.AppStore` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/appstore)) | [Search](https://fetchlayer.dev/documentation/appstore/endpoints/search) · [Reviews](https://fetchlayer.dev/documentation/appstore/endpoints/reviews) |
| [Google Play Store](https://fetchlayer.dev/documentation/playstore) | `client.PlayStore` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/playstore)) | [Search](https://fetchlayer.dev/documentation/playstore/endpoints/search) · [Reviews](https://fetchlayer.dev/documentation/playstore/endpoints/reviews) |
| [Facebook Ad Library](https://fetchlayer.dev/documentation/facebook-ad-library) | `client.FacebookAdLibrary` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/facebookadlibrary)) | [SearchAds ⟳](https://fetchlayer.dev/documentation/facebook-ad-library/endpoints/search-ads) · [AdvertiserAds ⟳](https://fetchlayer.dev/documentation/facebook-ad-library/endpoints/advertiser-ads) · [SearchAdvertisers](https://fetchlayer.dev/documentation/facebook-ad-library/endpoints/search-advertisers) · [AdvertiserProfile](https://fetchlayer.dev/documentation/facebook-ad-library/endpoints/advertiser-profile) · [AdDetail](https://fetchlayer.dev/documentation/facebook-ad-library/endpoints/ad-detail) · [AdMedia](https://fetchlayer.dev/documentation/facebook-ad-library/endpoints/ad-media) · [Media](https://fetchlayer.dev/documentation/facebook-ad-library/endpoints/media) · [ResolveURL](https://fetchlayer.dev/documentation/facebook-ad-library/endpoints/resolve-url) |
| [Google Ad Library](https://fetchlayer.dev/documentation/google-ad-library) | `client.GoogleAdLibrary` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/googleadlibrary)) | [SearchAds ⟳](https://fetchlayer.dev/documentation/google-ad-library/endpoints/search-ads) · [AdvertiserAds ⟳](https://fetchlayer.dev/documentation/google-ad-library/endpoints/advertiser-ads) · [SearchAdvertisers](https://fetchlayer.dev/documentation/google-ad-library/endpoints/search-advertisers) · [AdvertiserProfile](https://fetchlayer.dev/documentation/google-ad-library/endpoints/advertiser-profile) · [AdDetail](https://fetchlayer.dev/documentation/google-ad-library/endpoints/ad-detail) · [AdMedia](https://fetchlayer.dev/documentation/google-ad-library/endpoints/ad-media) · [Media](https://fetchlayer.dev/documentation/google-ad-library/endpoints/media) · [ResolveURL](https://fetchlayer.dev/documentation/google-ad-library/endpoints/resolve-url) |
| [TikTok Ad Library](https://fetchlayer.dev/documentation/tiktok-ad-library) | `client.TikTokAdLibrary` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/tiktokadlibrary)) | [SearchAds ⟳](https://fetchlayer.dev/documentation/tiktok-ad-library/endpoints/search-ads) · [AdvertiserAds ⟳](https://fetchlayer.dev/documentation/tiktok-ad-library/endpoints/advertiser-ads) · [SearchAdvertisers](https://fetchlayer.dev/documentation/tiktok-ad-library/endpoints/search-advertisers) · [AdvertiserProfile](https://fetchlayer.dev/documentation/tiktok-ad-library/endpoints/advertiser-profile) · [AdDetail](https://fetchlayer.dev/documentation/tiktok-ad-library/endpoints/ad-detail) · [AdMedia](https://fetchlayer.dev/documentation/tiktok-ad-library/endpoints/ad-media) · [Media](https://fetchlayer.dev/documentation/tiktok-ad-library/endpoints/media) · [ResolveURL](https://fetchlayer.dev/documentation/tiktok-ad-library/endpoints/resolve-url) |
| [LinkedIn Ad Library](https://fetchlayer.dev/documentation/linkedin-ad-library) | `client.LinkedInAdLibrary` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/linkedinadlibrary)) | [SearchAds ⟳](https://fetchlayer.dev/documentation/linkedin-ad-library/endpoints/search-ads) · [AdvertiserAds ⟳](https://fetchlayer.dev/documentation/linkedin-ad-library/endpoints/advertiser-ads) · [SearchAdvertisers](https://fetchlayer.dev/documentation/linkedin-ad-library/endpoints/search-advertisers) · [AdDetail](https://fetchlayer.dev/documentation/linkedin-ad-library/endpoints/ad-detail) · [AdMedia](https://fetchlayer.dev/documentation/linkedin-ad-library/endpoints/ad-media) · [Media](https://fetchlayer.dev/documentation/linkedin-ad-library/endpoints/media) · [ResolveURL](https://fetchlayer.dev/documentation/linkedin-ad-library/endpoints/resolve-url) |
| [Trustpilot](https://fetchlayer.dev/documentation/trustpilot) | `client.Trustpilot` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/trustpilot)) | [SearchCompanies ⟳](https://fetchlayer.dev/documentation/trustpilot/endpoints/search-companies) · [CompanyProfile](https://fetchlayer.dev/documentation/trustpilot/endpoints/company-profile) · [CompanyReviews ⟳](https://fetchlayer.dev/documentation/trustpilot/endpoints/company-reviews) · [Review](https://fetchlayer.dev/documentation/trustpilot/endpoints/review) · [ResolveURL](https://fetchlayer.dev/documentation/trustpilot/endpoints/resolve-url) |
| [Google Maps](https://fetchlayer.dev/documentation/google-maps) | `client.GoogleMaps` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/googlemaps)) | [PlaceSearch ⟳](https://fetchlayer.dev/documentation/google-maps/endpoints/place-search) · [PlaceDetails](https://fetchlayer.dev/documentation/google-maps/endpoints/place-details) · [PlaceContacts](https://fetchlayer.dev/documentation/google-maps/endpoints/place-contacts) · [Reviews](https://fetchlayer.dev/documentation/google-maps/endpoints/reviews) |
| [Tripadvisor](https://fetchlayer.dev/documentation/tripadvisor) | `client.Tripadvisor` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/tripadvisor)) | [SearchLocations](https://fetchlayer.dev/documentation/tripadvisor/endpoints/search-locations) · [LocationProfile](https://fetchlayer.dev/documentation/tripadvisor/endpoints/location-profile) · [LocationReviews ⟳](https://fetchlayer.dev/documentation/tripadvisor/endpoints/location-reviews) · [LocationPhotos ⟳](https://fetchlayer.dev/documentation/tripadvisor/endpoints/location-photos) · [Media](https://fetchlayer.dev/documentation/tripadvisor/endpoints/media) · [ResolveURL](https://fetchlayer.dev/documentation/tripadvisor/endpoints/resolve-url) |
| [Glassdoor](https://fetchlayer.dev/documentation/glassdoor) | `client.Glassdoor` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/glassdoor)) | [SearchCompanies](https://fetchlayer.dev/documentation/glassdoor/endpoints/search-companies) · [CompanyProfile](https://fetchlayer.dev/documentation/glassdoor/endpoints/company-profile) · [CompanyReviews ⟳](https://fetchlayer.dev/documentation/glassdoor/endpoints/company-reviews) · [CompanySalaries](https://fetchlayer.dev/documentation/glassdoor/endpoints/company-salaries) · [InterviewReports ⟳](https://fetchlayer.dev/documentation/glassdoor/endpoints/interview-reports) · [ResolveURL](https://fetchlayer.dev/documentation/glassdoor/endpoints/resolve-url) |
| [Goodreads](https://fetchlayer.dev/documentation/goodreads) | `client.Goodreads` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/goodreads)) | [BookDetail](https://fetchlayer.dev/documentation/goodreads/endpoints/book-detail) · [BookReviews ⟳](https://fetchlayer.dev/documentation/goodreads/endpoints/book-reviews) · [ReviewComments ⟳](https://fetchlayer.dev/documentation/goodreads/endpoints/review-comments) · [BookEditions ⟳](https://fetchlayer.dev/documentation/goodreads/endpoints/book-editions) · [SearchBooks ⟳](https://fetchlayer.dev/documentation/goodreads/endpoints/search-books) · [SearchAuthors ⟳](https://fetchlayer.dev/documentation/goodreads/endpoints/search-authors) · [AuthorProfile](https://fetchlayer.dev/documentation/goodreads/endpoints/author-profile) · [AuthorBooks ⟳](https://fetchlayer.dev/documentation/goodreads/endpoints/author-books) · [Quotes ⟳](https://fetchlayer.dev/documentation/goodreads/endpoints/quotes) · [Series](https://fetchlayer.dev/documentation/goodreads/endpoints/series) · [List ⟳](https://fetchlayer.dev/documentation/goodreads/endpoints/list) · [ResolveURL](https://fetchlayer.dev/documentation/goodreads/endpoints/resolve-url) |
| [Product Hunt](https://fetchlayer.dev/documentation/producthunt) | `client.ProductHunt` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/producthunt)) | [SearchProducts ⟳](https://fetchlayer.dev/documentation/producthunt/endpoints/search-products) · [ProductDetail](https://fetchlayer.dev/documentation/producthunt/endpoints/product-detail) · [ProductComments ⟳](https://fetchlayer.dev/documentation/producthunt/endpoints/product-comments) · [Leaderboard ⟳](https://fetchlayer.dev/documentation/producthunt/endpoints/leaderboard) · [TopicProducts ⟳](https://fetchlayer.dev/documentation/producthunt/endpoints/topic-products) · [Collections ⟳](https://fetchlayer.dev/documentation/producthunt/endpoints/collections) · [UserProfile](https://fetchlayer.dev/documentation/producthunt/endpoints/user-profile) · [Media](https://fetchlayer.dev/documentation/producthunt/endpoints/media) · [ResolveURL](https://fetchlayer.dev/documentation/producthunt/endpoints/resolve-url) |
| [Airbnb](https://fetchlayer.dev/documentation/airbnb) | `client.Airbnb` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/airbnb)) | [SearchListings ⟳](https://fetchlayer.dev/documentation/airbnb/endpoints/search-listings) · [ListingDetail](https://fetchlayer.dev/documentation/airbnb/endpoints/listing-detail) · [ListingReviews ⟳](https://fetchlayer.dev/documentation/airbnb/endpoints/listing-reviews) · [ListingAvailability](https://fetchlayer.dev/documentation/airbnb/endpoints/listing-availability) · [ResolveURL](https://fetchlayer.dev/documentation/airbnb/endpoints/resolve-url) |
| [Booking.com](https://fetchlayer.dev/documentation/booking) | `client.Booking` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/booking)) | [SearchHotels ⟳](https://fetchlayer.dev/documentation/booking/endpoints/search-hotels) · [HotelDetail](https://fetchlayer.dev/documentation/booking/endpoints/hotel-detail) · [HotelReviews ⟳](https://fetchlayer.dev/documentation/booking/endpoints/hotel-reviews) · [ResolveURL](https://fetchlayer.dev/documentation/booking/endpoints/resolve-url) |
| [Amazon](https://fetchlayer.dev/documentation/amazon) | `client.Amazon` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/amazon)) | [PriceCheck](https://fetchlayer.dev/documentation/amazon/endpoints/price-check) · [ProductDetails](https://fetchlayer.dev/documentation/amazon/endpoints/product-details) · [SearchProducts ⟳](https://fetchlayer.dev/documentation/amazon/endpoints/search-products) · [ResolveURL](https://fetchlayer.dev/documentation/amazon/endpoints/resolve-url) |
| [eBay](https://fetchlayer.dev/documentation/ebay) | `client.Ebay` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/ebay)) | [SearchListings ⟳](https://fetchlayer.dev/documentation/ebay/endpoints/search-listings) · [ListingDetails](https://fetchlayer.dev/documentation/ebay/endpoints/listing-details) · [PriceCheck](https://fetchlayer.dev/documentation/ebay/endpoints/price-check) · [SellerFeedback ⟳](https://fetchlayer.dev/documentation/ebay/endpoints/seller-feedback) · [ProductReviews ⟳](https://fetchlayer.dev/documentation/ebay/endpoints/product-reviews) · [ResolveURL](https://fetchlayer.dev/documentation/ebay/endpoints/resolve-url) |
| [AliExpress](https://fetchlayer.dev/documentation/aliexpress) | `client.AliExpress` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/aliexpress)) | [SearchProducts ⟳](https://fetchlayer.dev/documentation/aliexpress/endpoints/search-products) · [CategoryProducts ⟳](https://fetchlayer.dev/documentation/aliexpress/endpoints/category-products) · [ProductDetails](https://fetchlayer.dev/documentation/aliexpress/endpoints/product-details) · [ProductPrices](https://fetchlayer.dev/documentation/aliexpress/endpoints/product-prices) · [ProductReviews ⟳](https://fetchlayer.dev/documentation/aliexpress/endpoints/product-reviews) · [ResolveURL](https://fetchlayer.dev/documentation/aliexpress/endpoints/resolve-url) · [Media](https://fetchlayer.dev/documentation/aliexpress/endpoints/media) |
| [Temu](https://fetchlayer.dev/documentation/temu) | `client.Temu` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/temu)) | [Product](https://fetchlayer.dev/documentation/temu/endpoints/product) · [PriceCheck](https://fetchlayer.dev/documentation/temu/endpoints/price-check) · [ResolveURL](https://fetchlayer.dev/documentation/temu/endpoints/resolve-url) |
| [Facebook Marketplace](https://fetchlayer.dev/documentation/facebook-marketplace) | `client.FacebookMarketplace` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/facebookmarketplace)) | [SearchListings ⟳](https://fetchlayer.dev/documentation/facebook-marketplace/endpoints/search-listings) · [CategoryListings ⟳](https://fetchlayer.dev/documentation/facebook-marketplace/endpoints/category-listings) · [ListingDetail](https://fetchlayer.dev/documentation/facebook-marketplace/endpoints/listing-detail) · [Locations](https://fetchlayer.dev/documentation/facebook-marketplace/endpoints/locations) · [ResolveURL](https://fetchlayer.dev/documentation/facebook-marketplace/endpoints/resolve-url) · [Media](https://fetchlayer.dev/documentation/facebook-marketplace/endpoints/media) |
| [Shopify stores](https://fetchlayer.dev/documentation/shopify-stores) | `client.ShopifyStores` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/shopifystores)) | [DetectStore](https://fetchlayer.dev/documentation/shopify-stores/endpoints/detect-store) · [StoreProfile](https://fetchlayer.dev/documentation/shopify-stores/endpoints/store-profile) · [Products ⟳](https://fetchlayer.dev/documentation/shopify-stores/endpoints/products) · [ProductDetail](https://fetchlayer.dev/documentation/shopify-stores/endpoints/product-detail) · [Collections ⟳](https://fetchlayer.dev/documentation/shopify-stores/endpoints/collections) · [ReviewProviders](https://fetchlayer.dev/documentation/shopify-stores/endpoints/review-providers) · [ProductReviews ⟳](https://fetchlayer.dev/documentation/shopify-stores/endpoints/product-reviews) · [StoreReviews ⟳](https://fetchlayer.dev/documentation/shopify-stores/endpoints/store-reviews) · [Media](https://fetchlayer.dev/documentation/shopify-stores/endpoints/media) · [ResolveURL](https://fetchlayer.dev/documentation/shopify-stores/endpoints/resolve-url) |
| [WooCommerce stores](https://fetchlayer.dev/documentation/woocommerce-stores) | `client.WooCommerceStores` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/woocommercestores)) | [DetectStore](https://fetchlayer.dev/documentation/woocommerce-stores/endpoints/detect-store) · [StoreProfile](https://fetchlayer.dev/documentation/woocommerce-stores/endpoints/store-profile) · [Products ⟳](https://fetchlayer.dev/documentation/woocommerce-stores/endpoints/products) · [ProductDetail](https://fetchlayer.dev/documentation/woocommerce-stores/endpoints/product-detail) · [Categories ⟳](https://fetchlayer.dev/documentation/woocommerce-stores/endpoints/categories) · [ReviewProviders](https://fetchlayer.dev/documentation/woocommerce-stores/endpoints/review-providers) · [ProductReviews ⟳](https://fetchlayer.dev/documentation/woocommerce-stores/endpoints/product-reviews) · [StoreReviews ⟳](https://fetchlayer.dev/documentation/woocommerce-stores/endpoints/store-reviews) · [Media](https://fetchlayer.dev/documentation/woocommerce-stores/endpoints/media) · [ResolveURL](https://fetchlayer.dev/documentation/woocommerce-stores/endpoints/resolve-url) |
| [Printables](https://fetchlayer.dev/documentation/printables) | `client.Printables` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/printables)) | [SearchModels ⟳](https://fetchlayer.dev/documentation/printables/endpoints/search-models) · [BrowseModels ⟳](https://fetchlayer.dev/documentation/printables/endpoints/browse-models) · [ModelDetail](https://fetchlayer.dev/documentation/printables/endpoints/model-detail) · [UserProfile](https://fetchlayer.dev/documentation/printables/endpoints/user-profile) · [UserModels ⟳](https://fetchlayer.dev/documentation/printables/endpoints/user-models) · [UserCollections](https://fetchlayer.dev/documentation/printables/endpoints/user-collections) · [CollectionDetail](https://fetchlayer.dev/documentation/printables/endpoints/collection-detail) · [Contests](https://fetchlayer.dev/documentation/printables/endpoints/contests) · [ContestDetail](https://fetchlayer.dev/documentation/printables/endpoints/contest-detail) · [FilterValues](https://fetchlayer.dev/documentation/printables/endpoints/filter-values) · [ResolveURL](https://fetchlayer.dev/documentation/printables/endpoints/resolve-url) · [Media](https://fetchlayer.dev/documentation/printables/endpoints/media) |
| [MakerWorld](https://fetchlayer.dev/documentation/makerworld) | `client.MakerWorld` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/makerworld)) | [SearchModels ⟳](https://fetchlayer.dev/documentation/makerworld/endpoints/search-models) · [ModelDetail](https://fetchlayer.dev/documentation/makerworld/endpoints/model-detail) · [SearchDesigners ⟳](https://fetchlayer.dev/documentation/makerworld/endpoints/search-designers) · [DesignerProfile](https://fetchlayer.dev/documentation/makerworld/endpoints/designer-profile) · [SearchCollections ⟳](https://fetchlayer.dev/documentation/makerworld/endpoints/search-collections) · [CollectionDetail](https://fetchlayer.dev/documentation/makerworld/endpoints/collection-detail) · [Categories](https://fetchlayer.dev/documentation/makerworld/endpoints/categories) · [Contests](https://fetchlayer.dev/documentation/makerworld/endpoints/contests) · [ResolveURL](https://fetchlayer.dev/documentation/makerworld/endpoints/resolve-url) · [Media](https://fetchlayer.dev/documentation/makerworld/endpoints/media) |
| [Upwork](https://fetchlayer.dev/documentation/upwork) | `client.Upwork` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/upwork)) | [SearchJobs](https://fetchlayer.dev/documentation/upwork/endpoints/search-jobs) · [JobDetail](https://fetchlayer.dev/documentation/upwork/endpoints/job-detail) · [ResolveURL](https://fetchlayer.dev/documentation/upwork/endpoints/resolve-url) |
| [Google Search](https://fetchlayer.dev/documentation/google-search) | `client.GoogleSearch` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/googlesearch)) | [Search ⟳](https://fetchlayer.dev/documentation/google-search/endpoints/search) · [RankCheck](https://fetchlayer.dev/documentation/google-search/endpoints/rank-check) · [Autocomplete](https://fetchlayer.dev/documentation/google-search/endpoints/autocomplete) · [ResolveURL](https://fetchlayer.dev/documentation/google-search/endpoints/resolve-url) |
| [Bing](https://fetchlayer.dev/documentation/bing) | `client.Bing` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/bing)) | [Search ⟳](https://fetchlayer.dev/documentation/bing/endpoints/search) · [RankCheck](https://fetchlayer.dev/documentation/bing/endpoints/rank-check) · [Suggestions](https://fetchlayer.dev/documentation/bing/endpoints/suggestions) · [News](https://fetchlayer.dev/documentation/bing/endpoints/news) · [Videos](https://fetchlayer.dev/documentation/bing/endpoints/videos) · [ResolveURL](https://fetchlayer.dev/documentation/bing/endpoints/resolve-url) |
| [DuckDuckGo](https://fetchlayer.dev/documentation/duckduckgo) | `client.DuckDuckGo` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/duckduckgo)) | [Search ⟳](https://fetchlayer.dev/documentation/duckduckgo/endpoints/search) · [RankCheck](https://fetchlayer.dev/documentation/duckduckgo/endpoints/rank-check) · [InstantAnswer](https://fetchlayer.dev/documentation/duckduckgo/endpoints/instant-answer) · [Suggestions](https://fetchlayer.dev/documentation/duckduckgo/endpoints/suggestions) · [News](https://fetchlayer.dev/documentation/duckduckgo/endpoints/news) · [Videos](https://fetchlayer.dev/documentation/duckduckgo/endpoints/videos) · [Images](https://fetchlayer.dev/documentation/duckduckgo/endpoints/images) · [ResolveURL](https://fetchlayer.dev/documentation/duckduckgo/endpoints/resolve-url) |
| [ChatGPT AI Visibility](https://fetchlayer.dev/documentation/chatgpt) | `client.ChatGPT` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/chatgpt)) | [Mentions](https://fetchlayer.dev/documentation/chatgpt/endpoints/mentions) · [AIRank](https://fetchlayer.dev/documentation/chatgpt/endpoints/ai-rank) · [Ask](https://fetchlayer.dev/documentation/chatgpt/endpoints/ask) · [PromptDiscovery](https://fetchlayer.dev/documentation/chatgpt/endpoints/prompt-discovery) · [VisibilityReport](https://fetchlayer.dev/documentation/chatgpt/endpoints/visibility-report) · [EndThread](https://fetchlayer.dev/documentation/chatgpt/endpoints/end-thread) · [Report](https://fetchlayer.dev/documentation/chatgpt/endpoints/report) |
| [Flights](https://fetchlayer.dev/documentation/flights) | `client.Flights` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/flights)) | [Search](https://fetchlayer.dev/documentation/flights/endpoints/search) |
| [Email Finder](https://fetchlayer.dev/documentation/email-finder) | `client.EmailFinder` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/emailfinder)) | [FindEmail](https://fetchlayer.dev/documentation/email-finder/endpoints/find-email) · [ResolveTarget](https://fetchlayer.dev/documentation/email-finder/endpoints/resolve-target) |
| [Web Unblocker](https://fetchlayer.dev/documentation/web-unblocker) | `client.WebUnblocker` ([pkg](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go/webunblocker)) | [Fetch ⟳](https://fetchlayer.dev/documentation/web-unblocker/endpoints/fetch) · [Screenshot](https://fetchlayer.dev/documentation/web-unblocker/endpoints/screenshot) |
<!-- END GENERATED PLATFORMS -->

## Requests and responses

Required request fields are plain values. Optional ones are pointers, so a field you leave nil is not sent. `fetchlayer.Ptr` makes them:

```go
res, err := client.Twitter.Search(ctx, &twitter.SearchParams{
	Query:    fetchlayer.Ptr("from:golang"),
	Product:  fetchlayer.Ptr("Latest"),
	MinLikes: fetchlayer.Ptr[int64](10),
})
```

The API can leave out any response field or send it as null, so response fields are pointers too. Each field has a nil-safe getter that returns the zero value instead, and getters chain:

```go
for _, t := range res.Tweets {
	fmt.Println(t.GetAuthor().GetHandle(), t.GetCounts().GetLikes(), t.GetText())
}
```

Decoding is tolerant. A field whose JSON type differs from what the SDK expects gets its zero value instead of failing the call; `WithDecodeErrorHandler` reports these. Every response keeps the body exactly as received in `RawJSON`, including fields newer than this version of the SDK. For an endpoint the SDK doesn't cover yet, call it directly:

```go
var out map[string]any
err := client.Call(ctx, "reddit", "POST", "/search", map[string]any{"query": "golang"}, &out)
```

The types are generated from FetchLayer's [OpenAPI specs](https://fetchlayer.dev/documentation) and checked against live API responses. Where live data differed from the spec, the SDK follows the live data, and fields seen live but missing from the spec are included too.

## Errors and retries

Any non-2xx answer is a `*fetchlayer.Error` with the HTTP status, a stable `Code`, `Retryable`, `RetryAfter`, `RequestID` and, for invalid input, the `Missing` parameters:

```go
res, err := client.TikTok.UserProfile(ctx, &tiktok.UserProfileParams{Username: "nasa"})
var apiErr *fetchlayer.Error
if errors.As(err, &apiErr) {
	switch apiErr.Code {
	case fetchlayer.CodeNotFound:          // no such profile
	case fetchlayer.CodeInsufficientCredits: // top up at fetchlayer.dev/pricing
	default:
		log.Printf("%v (retryable=%v, request %s)", apiErr, apiErr.Retryable, apiErr.RequestID)
	}
}
```

Branch on `Code` and `Retryable`, not on the message. `fetchlayer.ErrorCode(err)` and `fetchlayer.IsRetryable(err)` are shortcuts. Platforms can add their own codes, so treat a code you don't recognise by its `Retryable` flag.

**Retries.** The client follows the error's `retryable` flag. A 429 or 503 that the API marks retryable (temporarily unavailable, time limit, results not ready yet) is retried automatically, 3 times by default. The client waits as long as the `Retry-After` header asks, or backs off exponentially when there is none. An error marked `retryable: false` is returned at once, including the 429s for your account's quota or spend cap (`quota_exceeded`, `spend_cap_reached`). Retries stop when the context is done, or when `Retry-After` is longer than `WithMaxRetryWait` (60 s by default). Set `WithMaxRetries(0)` to handle retries yourself. Retryable errors are not billed.

## Pagination

List endpoints return a `nextCursor`, and you pass it back as `cursor` (on Reddit, `after`) to get the next page. Every such endpoint (⟳ in the table) also has a `…Pages` method that returns an `iter.Seq2` and follows the cursor for you:

```go
pages := client.Twitter.SearchPages(ctx, &twitter.SearchParams{Query: fetchlayer.Ptr("golang")})
for tweet, err := range fetchlayer.Items(pages, (*twitter.SearchResponse).GetTweets) {
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(tweet.GetText())
	if seen++; seen == 200 {
		break // stop whenever you like; each page is one billed request
	}
}
```

Ranging over `SearchPages` directly gives you whole pages. The iterator stops after the last page, at the first error (which it yields), or when you break. Many endpoints also take `maxItems`, which collects several pages in one call on the server.

**Partial results (X/Twitter search).** With `Prioritize: "completeness"` and `PartialResults: true`, a search that runs out of time returns the results it has with `Partial: true`, instead of an error. The `nextCursor` it returns fetches the rest, and `SearchPages` follows it automatically.

## Timeouts

Use a context deadline. The SDK forwards it to the API as `timeoutMs`, so the API answers just before your deadline, with what it has or a retryable 503, instead of being cut off mid-request:

```go
ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
defer cancel()
res, err := client.TikTok.SearchVideos(ctx, &tiktok.SearchVideosParams{Query: "golang"})
```

You can also set `TimeoutMs` on a request that documents it, or set a default for every request with `WithTimeoutMs(30000)`. A request's own value always wins. Forwarded values are kept within each platform's accepted range. `WithDeadlineTimeout(false)` turns forwarding off. The default HTTP client has no timeout of its own, so the context is in control.

## Media downloads

Platforms whose responses carry image or video links (Instagram, TikTok, Bluesky, the ad libraries, stores…) have a `Media` method that streams the file through the API:

```go
resp, err := client.Instagram.Media(ctx, &instagram.MediaParams{URL: post.GetDisplayURL()})
if err != nil { return err }
defer resp.Body.Close()
_, err = io.Copy(file, resp.Body)
```

## Use with AI agents / MCP

**No code:** connect your agent to FetchLayer's MCP server.

```bash
npx fetchlayer
```

This finds Claude Code, Codex, Cursor, VS Code, Antigravity, OpenCode and Hermes on your machine, signs you up free and adds the FetchLayer MCP server to each one. You can also add the server by hand: it's at `https://mcp.fetchlayer.dev` (setup: [fetchlayer.dev/mcp](https://fetchlayer.dev/mcp)).

**Agents that write Go:** copy this block.

```text
Use the FetchLayer Go SDK for public web data (Reddit, X/Twitter, TikTok, Instagram,
YouTube, reviews, ad libraries, marketplaces, search engines; 41 platforms).
Install: go get github.com/fetchlayer-dev/fetchlayer-go
Auth: export FETCHLAYER_API_KEY=... (free key: https://fetchlayer.dev/signin)
Call: client := fetchlayer.NewClient()
      res, err := client.<Platform>.<Method>(ctx, &<platform>.<Method>Params{...})
Example: client.Reddit.Search(ctx, &reddit.SearchParams{Query: "golang"})
Pages: for page, err := range client.<Platform>.<Method>Pages(ctx, params) { ... }
Errors: errors.As(err, &apiErr) with apiErr *fetchlayer.Error; check apiErr.Code and apiErr.Retryable.
Endpoint list: https://github.com/fetchlayer-dev/fetchlayer-go/blob/main/llms.txt
```

[AGENTS.md](AGENTS.md) is the guide for coding agents: the one pattern to use, pagination, timeouts, errors, cost and verified recipes. [llms.txt](llms.txt) lists every client method with its route and docs link, in a form an LLM can read at once. The method and type docs on [pkg.go.dev](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go) copy the API reference word for word.

## FAQ

**What is FetchLayer?**
[FetchLayer](https://fetchlayer.dev/) is a public-data API: one key, REST or MCP, for structured JSON from 41 platforms, including social networks, app stores, review sites, ad libraries, marketplaces and search engines.

**Is this an official SDK?**
Yes. FetchLayer maintains it, and it is generated from the same OpenAPI specs as the [API documentation](https://fetchlayer.dev/documentation).

**What does it cost?**
The SDK is free and MIT-licensed. The API bills per request, and failed and retryable answers are not billed. A new account gets 30 free requests with no card. See [pricing](https://fetchlayer.dev/pricing).

**Which Go versions are supported?**
Go 1.23 and newer. CI tests the latest two Go releases.

**How do I get the next page?**
Pass the response's `nextCursor` as the request's `Cursor`, or use the `…Pages` iterator. See [Pagination](#pagination).

**How do I stop a slow request?**
Give it a context with a deadline. The SDK forwards the deadline as `timeoutMs`, so the API answers in time. See [Timeouts](#timeouts).

**A field I need is missing from the response type.**
It's in `res.RawJSON`. Please [open an issue](https://github.com/fetchlayer-dev/fetchlayer-go/issues) so the next version types it.

**Can I mock the client in tests?**
Each platform package has `New(caller)`, which accepts anything with the `Caller` interface's `Call` and `Stream` methods. You can also point `WithBaseURL` at an `httptest.Server`.

## Development

The platform packages, the client's platform fields, the endpoint table above and `llms.txt` are generated from the specs in `spec/`:

```bash
go generate ./...                 # regenerate from spec/
go run ./internal/gen -fetch      # refresh spec/ from fetchlayer.dev, then regenerate
go test ./...
```

Corrections from live checks are in `internal/gen/overrides.go` and `internal/gen/live_fields.json`.

## Related SDKs

- **JavaScript & TypeScript:** [fetchlayer-js](https://github.com/fetchlayer-dev/fetchlayer-js) (`@fetchlayer/sdk`)
- [fetchlayer-python](https://github.com/fetchlayer-dev/fetchlayer-python): Python, every platform (`pip install fetchlayer`)
- [fetchlayer-rust](https://github.com/fetchlayer-dev/fetchlayer-rust): Rust, every platform, async and blocking (`cargo add fetchlayer`)
- [tiktok-scraper-js](https://github.com/fetchlayer-dev/tiktok-scraper-js): FetchLayer TikTok API for JavaScript & TypeScript
- Single-platform JavaScript & TypeScript SDKs: [Reddit](https://github.com/fetchlayer-dev/reddit-scraper-js), [X/Twitter](https://github.com/fetchlayer-dev/twitter-scraper-js), [YouTube](https://github.com/fetchlayer-dev/youtube-scraper-js), [App Store](https://github.com/fetchlayer-dev/appstore-scraper-js)
- All FetchLayer SDKs: https://github.com/fetchlayer-dev

## Links

- Website: [fetchlayer.dev](https://fetchlayer.dev/)
- API documentation: [fetchlayer.dev/documentation](https://fetchlayer.dev/documentation)
- Pricing: [fetchlayer.dev/pricing](https://fetchlayer.dev/pricing)
- MCP server: [fetchlayer.dev/mcp](https://fetchlayer.dev/mcp)
- Go reference: [pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go](https://pkg.go.dev/github.com/fetchlayer-dev/fetchlayer-go)
- Support: [GitHub issues](https://github.com/fetchlayer-dev/fetchlayer-go/issues)

## License

[MIT](LICENSE)
