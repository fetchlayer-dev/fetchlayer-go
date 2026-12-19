package main

import (
	"strings"
	"unicode"
)

// platform describes one FetchLayer platform: its API route segment, the Go
// package that wraps it, the Client field name, and its display name.
type platform struct {
	Segment string // route segment on api.fetchlayer.dev and docs URL
	Pkg     string // Go package name and directory
	Field   string // field on fetchlayer.Client
	Name    string // display name
}

// platforms is every platform the SDK covers, in display order.
var platforms = []platform{
	{"reddit", "reddit", "Reddit", "Reddit"},
	{"twitter", "twitter", "Twitter", "X (Twitter)"},
	{"youtube", "youtube", "YouTube", "YouTube"},
	{"tiktok", "tiktok", "TikTok", "TikTok"},
	{"instagram", "instagram", "Instagram", "Instagram"},
	{"threads", "threads", "Threads", "Threads"},
	{"bluesky", "bluesky", "Bluesky", "Bluesky"},
	{"weibo", "weibo", "Weibo", "Weibo"},
	{"douyin", "douyin", "Douyin", "Douyin"},
	{"link-in-bio", "linkinbio", "LinkInBio", "Link in Bio"},
	{"appstore", "appstore", "AppStore", "App Store"},
	{"playstore", "playstore", "PlayStore", "Google Play Store"},
	{"facebook-ad-library", "facebookadlibrary", "FacebookAdLibrary", "Facebook Ad Library"},
	{"google-ad-library", "googleadlibrary", "GoogleAdLibrary", "Google Ad Library"},
	{"tiktok-ad-library", "tiktokadlibrary", "TikTokAdLibrary", "TikTok Ad Library"},
	{"linkedin-ad-library", "linkedinadlibrary", "LinkedInAdLibrary", "LinkedIn Ad Library"},
	{"trustpilot", "trustpilot", "Trustpilot", "Trustpilot"},
	{"google-maps", "googlemaps", "GoogleMaps", "Google Maps"},
	{"tripadvisor", "tripadvisor", "Tripadvisor", "Tripadvisor"},
	{"glassdoor", "glassdoor", "Glassdoor", "Glassdoor"},
	{"goodreads", "goodreads", "Goodreads", "Goodreads"},
	{"producthunt", "producthunt", "ProductHunt", "Product Hunt"},
	{"airbnb", "airbnb", "Airbnb", "Airbnb"},
	{"booking", "booking", "Booking", "Booking.com"},
	{"amazon", "amazon", "Amazon", "Amazon"},
	{"ebay", "ebay", "Ebay", "eBay"},
	{"aliexpress", "aliexpress", "AliExpress", "AliExpress"},
	{"temu", "temu", "Temu", "Temu"},
	{"facebook-marketplace", "facebookmarketplace", "FacebookMarketplace", "Facebook Marketplace"},
	{"shopify-stores", "shopifystores", "ShopifyStores", "Shopify stores"},
	{"woocommerce-stores", "woocommercestores", "WooCommerceStores", "WooCommerce stores"},
	{"printables", "printables", "Printables", "Printables"},
	{"makerworld", "makerworld", "MakerWorld", "MakerWorld"},
	{"upwork", "upwork", "Upwork", "Upwork"},
	{"google-search", "googlesearch", "GoogleSearch", "Google Search"},
	{"bing", "bing", "Bing", "Bing"},
	{"duckduckgo", "duckduckgo", "DuckDuckGo", "DuckDuckGo"},
	{"chatgpt", "chatgpt", "ChatGPT", "ChatGPT AI Visibility"},
	{"flights", "flights", "Flights", "Flights"},
	{"email-finder", "emailfinder", "EmailFinder", "Email Finder"},
	{"web-unblocker", "webunblocker", "WebUnblocker", "Web Unblocker"},
}

var initialisms = map[string]string{
	"id": "ID", "ids": "IDs", "url": "URL", "urls": "URLs", "uri": "URI",
	"api": "API", "http": "HTTP", "https": "HTTPS", "json": "JSON", "html": "HTML",
	"ip": "IP", "sku": "SKU", "faq": "FAQ", "utc": "UTC", "iso": "ISO", "eu": "EU",
	"cta": "CTA", "ai": "AI", "seo": "SEO", "sms": "SMS", "gps": "GPS", "pdf": "PDF",
	"asin": "ASIN", "gtin": "GTIN", "upc": "UPC", "ean": "EAN", "mpn": "MPN",
	"isbn": "ISBN", "isbn13": "ISBN13", "css": "CSS", "dns": "DNS", "mx": "MX",
	"ttl": "TTL", "uuid": "UUID", "cdn": "CDN", "rss": "RSS", "xml": "XML",
}

// words splits a JSON key or kebab id into lower-case words:
// "nextCursor" → [next cursor], "resolve-url" → [resolve url], "HTMLBody" → [html body].
func words(s string) []string {
	var out []string
	var cur []rune
	rs := []rune(s)
	flush := func() {
		if len(cur) > 0 {
			out = append(out, strings.ToLower(string(cur)))
			cur = cur[:0]
		}
	}
	for i, r := range rs {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			flush()
			continue
		}
		if unicode.IsUpper(r) && len(cur) > 0 {
			prev := rs[i-1]
			nextLower := i+1 < len(rs) && unicode.IsLower(rs[i+1])
			// "URLs", "IDs": a plural initialism stays one word.
			if nextLower && rs[i+1] == 's' && (i+2 == len(rs) || !unicode.IsLower(rs[i+2])) {
				nextLower = false
			}
			if unicode.IsLower(prev) || unicode.IsDigit(prev) || (unicode.IsUpper(prev) && nextLower) {
				flush()
			}
		}
		cur = append(cur, r)
	}
	flush()
	return out
}

// goName turns a JSON key or operation id into an exported Go identifier.
func goName(s string) string {
	var b strings.Builder
	for _, w := range words(s) {
		if v, ok := initialisms[w]; ok {
			b.WriteString(v)
			continue
		}
		r := []rune(w)
		r[0] = unicode.ToUpper(r[0])
		b.WriteString(string(r))
	}
	n := b.String()
	if n == "" {
		return "Field"
	}
	if unicode.IsDigit([]rune(n)[0]) {
		n = "N" + n
	}
	return n
}

var singularExceptions = map[string]string{
	"news": "news_item", "series": "series", "data": "data", "media": "media",
	"responses": "response", "statuses": "status", "addresses": "address",
	"analyses": "analysis", "businesses": "business", "children": "child",
	"people": "person", "aliases": "alias", "species": "species", "metrics": "metric",
	"specs": "spec", "details": "detail", "stats": "stat", "notes": "note",
}

// singular makes a plural JSON key singular for an array item type name.
// It returns words joined by "_", which goName turns into PascalCase.
func singular(key string) string {
	ws := words(key)
	if len(ws) == 0 {
		return key
	}
	last := ws[len(ws)-1]
	head := strings.Join(ws[:len(ws)-1], "_") + "_"
	if v, ok := singularExceptions[last]; ok {
		return head + v
	}
	switch {
	case strings.HasSuffix(last, "ies") && len(last) > 3:
		return head + last[:len(last)-3] + "y"
	case strings.HasSuffix(last, "sses"), strings.HasSuffix(last, "xes"),
		strings.HasSuffix(last, "ches"), strings.HasSuffix(last, "shes"):
		return head + last[:len(last)-2]
	case strings.HasSuffix(last, "ss"), strings.HasSuffix(last, "us"), strings.HasSuffix(last, "is"):
		return head + last + "_item"
	case strings.HasSuffix(last, "s") && len(last) > 1:
		return head + last[:len(last)-1]
	}
	return head + last + "_item"
}
