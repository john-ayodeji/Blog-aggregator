package main

import (
    "context"
    "fmt"
    "time"

    "github.com/google/uuid"
    "github.com/john-ayodeji/gator/internal/database"
)

func handlerAddFeed(s *state, cmd command, user database.User) error {
    if len(cmd.args) != 2 {
        return fmt.Errorf("usage: addfeed <name> <url>")
    }
    feedName := cmd.args[0]
    feedURL := cmd.args[1]

    ctx := context.Background()
    now := time.Now()
    feed, err := s.db.CreateFeed(ctx, database.CreateFeedParams{
        ID:        uuid.New(),
        CreatedAt: now,
        UpdatedAt: now,
        Name:      feedName,
        Url:       feedURL,
        UserID:    user.ID,
    })
    if err != nil {
        return fmt.Errorf("create feed: %w", err)
    }

    // Auto-follow the new feed
    if _, err := s.db.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
        ID:        uuid.New(),
        CreatedAt: now,
        UpdatedAt: now,
        UserID:    user.ID,
        FeedID:    feed.ID,
    }); err != nil {
        return fmt.Errorf("create feed follow: %w", err)
    }

    fmt.Printf("Feed created:\nID: %s\nName: %s\nURL: %s\nUserID: %s\nCreatedAt: %v\nUpdatedAt: %v\n",
        feed.ID, feed.Name, feed.Url, feed.UserID, feed.CreatedAt, feed.UpdatedAt)
    return nil
}

func getFeeds(s *state, cmd command) error {
    feeds, err := s.db.GetFeeds(context.Background())
    if err != nil {
        return fmt.Errorf("Unable to fetch feeds: %v", err)
    }

    for _, feed := range feeds {
        feedText := fmt.Sprintf("Name: %s, Url: %s, User: %s", feed.Name, feed.Url, feed.User)
        fmt.Println(feedText)
    }

    return nil
}
