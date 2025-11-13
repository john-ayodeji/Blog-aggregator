package main

import (
	// "os"
	"database/sql"
	"fmt"
	"os"

	"github.com/john-ayodeji/gator/internal/config"
	"github.com/john-ayodeji/gator/internal/database"
	_ "github.com/lib/pq"
)

func main() {
	cfg, err0 := config.Read()
	if err0 != nil {
		fmt.Printf("ERROR: %v\n", err0)
		os.Exit(1)
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = os.Getenv("DB_URL")
	}
	if dsn == "" {
		dsn = cfg.DBURL
	}
	if dsn == "" {
		fmt.Println("ERROR: db_url is empty in config")
		os.Exit(1)
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		fmt.Printf("DB ERROR: %v\n", err)
		os.Exit(1)
	}

	dbQueries := database.New(db)

	var s *state
	var cds commands 
	var cd command

	s = &state{}
	s.cfg = &cfg
	s.db = dbQueries
	cds.handlers = make(map[string]func(*state, command) error)

	cds.handlers["login"] = handlerLogin
	cds.handlers["register"] = registerHandler
	cds.handlers["reset"] = resetHandler
	cds.handlers["users"] = getUsers
	cds.handlers["agg"] = handlerAgg
	cds.handlers["addfeed"] = middlewareLoggedIn(handlerAddFeed)
	cds.handlers["feeds"] = getFeeds
	cds.handlers["follow"] = middlewareLoggedIn(handlerFollow)
	cds.handlers["following"] = middlewareLoggedIn(handlerFollowing)
	cds.handlers["unfollow"] = middlewareLoggedIn(handlerUnfollow)
	cds.handlers["browse"] = middlewareLoggedIn(handlerBrowse)

	args := os.Args[0:]
	if len(args) < 2 {
		fmt.Println("Two arguments required")
		os.Exit(1)
	}

	cd.name = args[1]
	cd.args = args[2:]

	err1 := cds.run(s, cd)
	if err1 != nil {
		fmt.Println(err1)
		os.Exit(1)
	}
}