// A collection query is a page. Order by a stable property, then __key__,
// and call ApplyPage and ReadPage. Do not GetAll a kind with no limit.
// When a related key name is already known, load those keys with GetMulti.
package model

import (
	"errors"

	"github.com/geoct826/govig/variables"

	"google.golang.org/appengine/v2/datastore"
)

// ErrInvalidCursor means the client sent a cursor this query cannot resume.
var ErrInvalidCursor = errors.New("invalid cursor")

// PageLimit turns a requested page size into the size the query will use.
func PageLimit(requested int) int {
	if requested < 1 {
		return variables.PageLimitDefault
	}
	if requested > variables.PageLimitMax {
		return variables.PageLimitMax
	}
	return requested
}

// ApplyPage sets the query limit to one past the page size and resumes from cursor.
// The extra row tells ReadPage whether another page exists.
func ApplyPage(q *datastore.Query, limit int, cursor string) (*datastore.Query, int, error) {
	limit = PageLimit(limit)
	q = q.Limit(limit + 1)
	if cursor == "" {
		return q, limit, nil
	}
	decoded, err := datastore.DecodeCursor(cursor)
	if err != nil {
		return nil, 0, ErrInvalidCursor
	}
	return q.Start(decoded), limit, nil
}

// ReadPage collects at most limit rows. next is the cursor after the last row,
// or empty when the iterator ends on this page.
func ReadPage[T any](it *datastore.Iterator, limit int) ([]*T, string, error) {
	if limit < 1 {
		limit = PageLimit(limit)
	}
	rows := make([]*T, 0, limit)
	var next string
	for {
		var row T
		_, err := it.Next(&row)
		if errors.Is(err, datastore.Done) {
			return rows, "", nil
		}
		if err != nil {
			return nil, "", err
		}
		if len(rows) == limit {
			return rows, next, nil
		}
		rows = append(rows, &row)
		if len(rows) == limit {
			cur, err := it.Cursor()
			if err != nil {
				return nil, "", err
			}
			next = cur.String()
		}
	}
}
