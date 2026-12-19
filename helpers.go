package fetchlayer

import "iter"

// Ptr returns a pointer to v, for the optional fields of request types:
//
//	&reddit.SearchParams{Query: "golang", Sort: fetchlayer.Ptr("new")}
func Ptr[T any](v T) *T { return &v }

// Items flattens a pages iterator (the …Pages methods) into its items, with
// items picking the list out of each page:
//
//	pages := client.Twitter.SearchPages(ctx, &twitter.SearchParams{Query: fetchlayer.Ptr("golang")})
//	for tweet, err := range fetchlayer.Items(pages, (*twitter.SearchResponse).GetTweets) { … }
//
// An error is yielded with the zero item, and iteration stops after it.
func Items[P, T any](pages iter.Seq2[P, error], items func(P) []T) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for page, err := range pages {
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}
			for _, it := range items(page) {
				if !yield(it, nil) {
					return
				}
			}
		}
	}
}

// PlatformInfo describes one platform the SDK covers (see Platforms).
type PlatformInfo struct {
	ID        string // route segment, e.g. "google-maps"
	Name      string // display name
	Package   string // Go import path of its package
	Field     string // Client field, e.g. "GoogleMaps"
	DocsURL   string
	Endpoints []EndpointInfo
}

// EndpointInfo describes one endpoint.
type EndpointInfo struct {
	ID        string // operation id, e.g. "search"
	Method    string // HTTP method
	Path      string // route on api.fetchlayer.dev, e.g. "/twitter/search"
	GoMethod  string // method on the platform's Service
	Summary   string
	DocsURL   string
	Paginated bool // has a GoMethod+"Pages" iterator
}
