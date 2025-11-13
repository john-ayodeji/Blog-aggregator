package main

import (
    "context"
    "database/sql"
    "fmt"
    "time"

    "github.com/google/uuid"
    "github.com/john-ayodeji/gator/internal/database"
)

func handlerAgg(s *state, cmd command) error {
    if len(cmd.args) != 1 {
        return fmt.Errorf("usage: agg <time_between_reqs>")
    }
    timeBetweenRequests, err := time.ParseDuration(cmd.args[0])
    if err != nil {
        return fmt.Errorf("invalid duration: %w", err)
    }

    fmt.Printf("Collecting feeds every %s\n", timeBetweenRequests)
    ticker := time.NewTicker(timeBetweenRequests)
    defer ticker.Stop()

    for {
        if err := scrapeFeeds(s); err != nil {
            fmt.Printf("scrape error: %v\n", err)
        }
        <-ticker.C
    }
}

// scrapeFeeds selects the next feed to fetch, marks it fetched, pulls the feed,
// and persists any new posts.
func scrapeFeeds(s *state) error {
    if s == nil || s.db == nil {
        return fmt.Errorf("internal state not initialized")
    }
    // Short timeout per fetch
    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()

    feed, err := s.db.GetNextFeedToFetch(ctx)
    if err != nil {
        return fmt.Errorf("get next feed: %w", err)
    }

    if err := s.db.MarkFeedFetched(ctx, feed.ID); err != nil {
        return fmt.Errorf("mark fetched: %w", err)
    }

    fmt.Printf("Fetching feed: %s (%s)\n", feed.Name, feed.Url)

    rss, err := fetchFeed(ctx, feed.Url)
    if err != nil {
        return fmt.Errorf("fetch feed url: %w", err)
    }

    for _, item := range rss.Channel.Item {
        // Parse published date if present
        pub := parsePublishedAt(item.PubDate)
        now := time.Now()
        desc := sql.NullString{String: item.Description, Valid: item.Description != ""}
        // Save post; duplicates by URL are ignored by ON CONFLICT DO NOTHING
        if err := s.db.CreatePost(ctx, database.CreatePostParams{
            ID:          uuid.New(),
            CreatedAt:   now,
            UpdatedAt:   now,
            Title:       item.Title,
            Url:         item.Link,
            Description: desc,
            PublishedAt: pub,
            FeedID:      feed.ID,
        }); err != nil {
            // If insert failed for a reason other than duplicate (should be ignored by ON CONFLICT), log and continue
            fmt.Printf("save post error (%s): %v\n", item.Link, err)
        }
    }
    return nil
}

// parsePublishedAt tries multiple common RSS datetime formats and returns a sql.NullTime
func parsePublishedAt(s string) sql.NullTime {
    if s == "" {
        return sql.NullTime{Valid: false}
    }
    // common formats
    formats := []string{
        time.RFC1123Z,
        time.RFC1123,
        time.RFC3339,
        "Mon, 02 Jan 2006 15:04:05 -0700",
        "Mon, 02 Jan 2006 15:04:05 MST",
        "02 Jan 2006 15:04:05 -0700",
    }
    for _, f := range formats {
        if t, err := time.Parse(f, s); err == nil {
            return sql.NullTime{Time: t, Valid: true}
        }
    }
    // try parsing with time.RFC822/822Z
    if t, err := time.Parse(time.RFC822Z, s); err == nil {
        return sql.NullTime{Time: t, Valid: true}
    }
    if t, err := time.Parse(time.RFC822, s); err == nil {
        return sql.NullTime{Time: t, Valid: true}
    }
    return sql.NullTime{Valid: false}
}
