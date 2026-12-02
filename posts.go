package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/Dougle101/Gator/internal/database"
)

func printPost(s *state, post database.Post) {
	feed, err := s.db.FeedID(context.Background(), post.FeedID)
	if err == nil {
		fmt.Printf("From feed: %s\n", feed.Name)
	} else {
		fmt.Printf("From feed ID: %s\n", post.FeedID)
	}
	fmt.Printf("Title: %s\n", post.Title)
	fmt.Printf("URL: %s\n", post.Url)
	fmt.Printf("Created (locally) at: %s\n", post.CreatedAt)
	if post.PublishedAt.Valid {
		fmt.Printf("Published at: %s\n", post.PublishedAt.Time)
	}
	if post.Description.Valid {
		fmt.Printf("Description: %s\n", post.Description.String)
	}
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	if (len(cmd.args) != 0) && (len(cmd.args) != 1) {
		return fmt.Errorf("Usage: 'gator browse <Optional: Number of posts>', receieved %d arguments (expecting 0 or 1)\n", len(cmd.args))
	}

	if len(cmd.args) == 1 {
		limit, err := strconv.Atoi(cmd.args[0])
		if err != nil {
			return fmt.Errorf("Usage: 'gator browse <Optional: Number of posts>', received non-integer number of posts\n")
		}
		/* Call browse with specified limit */
		posts, err := s.db.GetUserPosts(context.Background(), database.GetUserPostsParams{ID: user.ID, Limit: int32(limit)})

		if err != nil {
			return fmt.Errorf("Error fetching posts: %v\n", err)
		}

		fmt.Printf("Printing posts for user: %s\n", user.Name)
		for i, post := range posts {
			fmt.Printf("--- Post #%d ---\n", i+1)
			printPost(s, post)
			fmt.Printf("--- End of Post ---\n")
		}
	} else {
		/* Call browse with default limit */
		posts, err := s.db.GetUserPosts(context.Background(), database.GetUserPostsParams{ID: user.ID, Limit: int32(3)})

		if err != nil {
			return fmt.Errorf("Error fetching posts: %v\n", err)
		}

		fmt.Printf("Printing posts for user: %s\n", user.Name)
		for i, post := range posts {
			fmt.Printf("--- Post #%d ---\n", i+1)
			printPost(s, post)
			fmt.Printf("--- End of Post ---\n")
		}
	}
	return nil
}
