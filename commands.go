package main

import (
	"context"
	"fmt"

	"github.com/john-ayodeji/gator/internal/config"
	"github.com/john-ayodeji/gator/internal/database"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}

type command struct {
	name string
	args []string
}

type commands struct {
	handlers map[string]func(*state, command) error
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		if s == nil || s.db == nil || s.cfg == nil {
			return fmt.Errorf("internal state not initialized")
		}
		if s.cfg.CurrentUserName == "" {
			return fmt.Errorf("no current user set; run login first")
		}
		ctx := context.Background()
		user, err := s.db.GetUser(ctx, s.cfg.CurrentUserName)
		if err != nil {
			return fmt.Errorf("current user not found: %w", err)
		}
		return handler(s, cmd, user)
	}
}

func (c *commands) run(s *state, cmd command) error {
	f, ok := c.handlers[cmd.name]
	if !ok {
		return fmt.Errorf("Command does not exist")
	}
	err := f(s, cmd)
	if err != nil {
		return fmt.Errorf("%v", err)
	}

	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.handlers[name] = f
}

 
