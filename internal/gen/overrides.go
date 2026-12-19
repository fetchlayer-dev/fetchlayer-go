package main

// typeOverrides corrects field types where live API responses differ from the
// published OpenAPI spec. Key: "<platform> <operationId> <path>", where path
// starts at "resp" and uses "[]" for array items. Value: a JSON Schema "type".
// Each entry records a live finding (2026-12-19); remove it once the spec is fixed.
var typeOverrides = map[string]string{
	// Documented as arrays of objects; live they are arrays of strings.
	"aliexpress product-details resp.product.categoryPath.[]":   `"string"`,
	"makerworld designer-profile resp.profile.links.[]":         `"string"`,
	"tripadvisor location-profile resp.profile.geoHierarchy.[]": `"string"`,
	// Documented as a string; live it is an object (or null).
	"booking hotel-reviews resp.reviews.[].hostResponse": `["object","string","null"]`,
	// Documented as the comment text; live it is the whole parent comment
	// (id, username, comment, likes, nestedReplies…).
	"youtube replies resp.comment": `["object","null"]`,
	// youtube search documents these as shared rows ("viewCount / viewCountText");
	// types from live responses.
	"youtube search resp.items.[].durationSeconds":     `["integer","null"]`,
	"youtube search resp.items.[].durationText":        `["string","null"]`,
	"youtube search resp.items.[].isLive":              `["boolean","null"]`,
	"youtube search resp.items.[].liveViewerCount":     `["integer","null"]`,
	"youtube search resp.items.[].playlistKind":        `["string","null"]`,
	"youtube search resp.items.[].itemCount":           `["integer","null"]`,
	"youtube search resp.items.[].itemCountText":       `["string","null"]`,
	"youtube search resp.items.[].scheduledStartAt":    `["string","null"]`,
	"youtube search resp.items.[].isUpcoming":          `["boolean","null"]`,
	"youtube search resp.items.[].subscriberCount":     `["integer","null"]`,
	"youtube search resp.items.[].subscriberCountText": `["string","null"]`,
	"youtube search resp.items.[].viewCount":           `["integer","null"]`,
	"youtube search resp.items.[].viewCountText":       `["string","null"]`,
	"youtube search resp.items.[].viewCountIsRounded":  `["boolean","null"]`,
}

// pathOverrides corrects routes where the spec's path is not the live one.
var pathOverrides = map[string]string{
	// Spec: /comments/replies → 404 "Unknown endpoint"; /replies answers.
	"youtube replies": "/replies",
}

var usedOverrides = map[string]bool{}
