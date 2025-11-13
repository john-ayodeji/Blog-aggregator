package main

import (
    "context"
    "fmt"
    "time"

    "github.com/google/uuid"
    "github.com/john-ayodeji/gator/internal/database"
)

func handlerLogin(s *state, cmd command) error {
    if len(cmd.args) == 0 {
        return fmt.Errorf("the login handler expects a single argument, the username")
    }
    if s == nil || s.cfg == nil {
        return fmt.Errorf("internal state not initialized")
    }
    if err := s.cfg.SetUser(cmd.args[0]); err != nil {
        return fmt.Errorf("failed to set user: %v", err)
    }
    _, err := s.db.GetUser(context.Background(), cmd.args[0])
    if err != nil {
        return fmt.Errorf("User does not exist: %v", err)
    }
    fmt.Println("User has been set")
    return nil
}

func registerHandler(s *state, cmd command) error {
    if len(cmd.args) == 0 {
        return fmt.Errorf("the register handler expects a single argument, the username")
    }
    id := uuid.New()
    now := time.Now()
    name := cmd.args[0]

    if s == nil || s.db == nil {
        return fmt.Errorf("internal state not initialized")
    }

    _, err0 := s.db.GetUser(context.Background(), name)
    if err0 == nil {
        return fmt.Errorf("user with this name already exists")
    }

    user, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
        ID:        id,
        CreatedAt: now,
        UpdatedAt: now,
        Name:      name,
    })
    if err != nil {
        return fmt.Errorf("failed to create user: %w", err)
    }
    if err := s.cfg.SetUser(cmd.args[0]); err != nil {
        return fmt.Errorf("failed to set user: %w", err)
    }

    fmt.Printf("User has been created:\nName: %s\ncreatedAt: %v\nupdatedAt: %v\nID: %v\n", user.Name, user.CreatedAt, user.UpdatedAt, user.ID)
    return nil
}

func resetHandler(s *state, cmd command) error {
    err := s.db.ResetDB(context.Background())
    if err != nil {
        return fmt.Errorf("Failed to reset users database: %v", err)
    }

    fmt.Println("Users db has been reset")
    return nil
}

func getUsers(s *state, cmd command) error {
    users, err := s.db.GetUsers(context.Background())
    if err != nil {
        return fmt.Errorf("Failed to fetch users: %v", err)
    }

    var userName string

    for _, user := range users {
        if user.Name == s.cfg.CurrentUserName {
            userName = fmt.Sprintf("%v (current)", user.Name)
            fmt.Println(userName)
        } else {
            userName = fmt.Sprintf("%v", user.Name)
            fmt.Println(userName)
        }
    }
    return nil
}
