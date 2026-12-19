package main

import "testing"

func TestGoName(t *testing.T) {
	for in, want := range map[string]string{
		"nextCursor": "NextCursor", "resolve-url": "ResolveURL", "descriptionURLs": "DescriptionURLs",
		"userId": "UserID", "HTMLBody": "HTMLBody", "post_id": "PostID", "3dModel": "N3dModel",
		"isbn13": "ISBN13", "imageUrls": "ImageURLs",
	} {
		if got := goName(in); got != want {
			t.Errorf("goName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSingular(t *testing.T) {
	for in, want := range map[string]string{
		"tweets": "Tweet", "replies": "Reply", "mediaDetails": "MediaDetail", "news": "NewsItem",
		"addresses": "Address", "status": "StatusItem", "data": "Data", "descriptionURLs": "DescriptionURL",
		"boxes": "Box", "items": "Item",
	} {
		if got := goName(singular(in)); got != want {
			t.Errorf("singular(%q) = %q, want %q", in, got, want)
		}
	}
}
