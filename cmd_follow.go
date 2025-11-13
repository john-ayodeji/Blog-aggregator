package main

import (
    "context"
    "fmt"
    "time"

    "github.com/google/uuid"
    "github.com/john-ayodeji/gator/internal/database"
)

func handlerFollow(s *state, cmd command, user database.User) error {
    if len(cmd.args) != 1 {
        return fmt.Errorf("usage: follow <feed-url>")
    }
    url := cmd.args[0]
    ctx := context.Background()

    feed, err := s.db.GetFeedByURL(ctx, url)
    if err != nil {
        return fmt.Errorf("feed not found for url %s: %w", url, err)
    }

    now := time.Now()
    if _, err := s.db.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
        ID:        uuid.New(),
        CreatedAt: now,
        UpdatedAt: now,
        UserID:    user.ID,
        FeedID:    feed.ID,
    }); err != nil {
        return fmt.Errorf("create feed follow: %w", err)
    }

    fmt.Printf("Feed: %s, User: %s\n", feed.Name, user.Name)
    return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
    ctx := context.Background()
    rows, err := s.db.GetFeedFollowsForUser(ctx, user.ID)
    if err != nil {
        return fmt.Errorf("get feed follows: %w", err)
    }
    for _, r := range rows {
        fmt.Println(r.FeedName)
    }
    return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
    if len(cmd.args) != 1 {
        return fmt.Errorf("usage: unfollow <feed-url>")
    }
    url := cmd.args[0]
    ctx := context.Background()

    feed, err := s.db.GetFeedByURL(ctx, url)
    if err != nil {
        return fmt.Errorf("feed not found for url %s: %w", url, err)
    }

    // Delete the follow (no rows returned)
    if err := s.db.DeleteFeedFollow(ctx, database.DeleteFeedFollowParams{
        UserID: user.ID, FeedID: feed.ID,
    }); err != nil {
        return fmt.Errorf("delete feed follow: %w", err)
    }

    fmt.Printf("Unfollowed feed: %s\n", feed.Name)
    return nil
}
