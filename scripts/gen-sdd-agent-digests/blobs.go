package main

import "strconv"

// unquote decodes the body of a Go string literal captured from a release's source.
func unquote(tag, literal string) string {
	value, err := strconv.Unquote(`"` + literal + `"`)
	if err != nil {
		fail("%s: unquote %q: %v", tag, literal, err)
	}
	return value
}

var blobs = map[string]string{}

// cachedBlob returns the content of a git blob, reading each blob once.
func cachedBlob(blob string) string {
	if content, ok := blobs[blob]; ok {
		return content
	}
	content := git("cat-file", "blob", blob)
	blobs[blob] = content
	return content
}
