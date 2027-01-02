package youtube

import (
	"context"
	"fmt"
	"strings"
)

const (
	// maxComment keeps one long comment from taking the room of the others.
	maxComment = 300

	// topComments asks for the 20 comments that YouTube puts first, without replies.
	topComments = "youtube:comment_sort=top;max_comments=20,20,0,0"
)

// Comment is what a viewer wrote below a video.
type Comment struct {
	Text  string `json:"text"`
	Likes int64  `json:"like_count"`
	// ByChannel is whether the channel of the video wrote it.
	ByChannel bool `json:"author_is_uploader"`
}

// LookWithComments is Look, with the top comments. It takes a little longer.
func (c *Client) LookWithComments(ctx context.Context, link string) (*Video, error) {
	return c.look(ctx, link, "--write-comments", "--extractor-args", topComments)
}

// CommentList has one comment in each line, without who wrote it. It is empty for
// a video without comments.
func (v *Video) CommentList() string {
	lines := make([]string, 0, len(v.Comments))

	for _, comment := range v.Comments {
		text := Shorten(strings.Join(strings.Fields(comment.Text), " "), maxComment)
		if text == "" {
			continue
		}

		from := fmt.Sprintf("%d likes", comment.Likes)
		if comment.ByChannel {
			from += ", by the channel"
		}

		lines = append(lines, "- ("+from+") "+text)
	}

	return strings.Join(lines, "\n")
}
