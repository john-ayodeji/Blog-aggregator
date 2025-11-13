package main

import (
    "context"
    "fmt"
    "strconv"
    "time"

    "github.com/john-ayodeji/gator/internal/database"
)

// handlerBrowse prints posts for the current user with an optional limit (default 2)
func handlerBrowse(s *state, cmd command, user database.User) error {
    limit := 2
    if len(cmd.args) >= 1 && cmd.args[0] != "" {
        if v, err := strconv.Atoi(cmd.args[0]); err == nil && v > 0 {
            limit = v
        }
    }
    ctx := context.Background()
    posts, err := s.db.GetPostsForUser(ctx, database.GetPostsForUserParams{
        UserID: user.ID,
        Limit:  int32(limit),
    })
    if err != nil {
        return fmt.Errorf("get posts: %w", err)
    }
    for _, p := range posts {
        // PublishedAt may be nullable; prefer it if valid
        var when time.Time
        if p.PublishedAt.Valid {
            when = p.PublishedAt.Time
        } else {
            when = p.CreatedAt
        }
        fmt.Printf("- %s\n  %s\n  %s\n", p.Title, p.Url, when.Format(time.RFC3339))
    }
    return nil
}
