package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"time"

	"github.com/Dougle101/Gator/internal/database"
	"github.com/google/uuid"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Error creating HTTP request: %v\n", err)
	}
	req.Header.Set("User-Agent", "gator")

	fmt.Printf("Requesting feed from '%s'\n", feedURL)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Error sending HTTP request: %v\n", err)
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("Error requesting feed: %s\n", res.Status)
	}

	raw_xml, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("Error reading response body: %v\n", err)
	}

	var dec_xml RSSFeed
	err = xml.Unmarshal(raw_xml, &dec_xml)
	if err != nil {
		return nil, fmt.Errorf("Error unmarshalling XML: %v\n", err)
	}

	dec_xml.Channel.Title = html.UnescapeString(dec_xml.Channel.Title)
	dec_xml.Channel.Description = html.UnescapeString(dec_xml.Channel.Description)
	for i := range dec_xml.Channel.Item {
		item := &dec_xml.Channel.Item[i]
		item.Title = html.UnescapeString(item.Title)
		item.Description = html.UnescapeString(item.Description)
	}

	return &dec_xml, nil
}

func scrapeFeeds(s *state) (database.Feed, error) {

	db_feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return database.Feed{}, fmt.Errorf("Error finding next feed to fetch: %v\n", err)
	}

	err = s.db.MarkFeedFetched(context.Background(), database.MarkFeedFetchedParams{ID: db_feed.ID, LastFetchedAt: sql.NullTime{Time: time.Now(), Valid: true}})
	if err != nil {
		return database.Feed{}, fmt.Errorf("Error updating Feed: %v\n", err)
	}

	return db_feed, nil
}

func handlerAgg(s *state, cmd command) error {

	if len(cmd.args) != 1 {
		return fmt.Errorf("Usage: 'gator agg <Time string (e.g. 1m0s)>', received %d arguments (expecting 1)\n", len(cmd.args))
	}

	between_reqs, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("Usage: 'gator agg <Time string (e.g. 1m0s)>', received improper time string\n")
	}

	fmt.Printf("Collecting feeds every %s.\n", between_reqs)

	ticker := time.NewTicker(between_reqs)
	for ; ; <-ticker.C {

		db_feed, err := scrapeFeeds(s)
		if err != nil {
			return err
		}

		feed, err := fetchFeed(context.Background(), db_feed.Url)
		if err != nil {
			return err
		}

		for _, item := range feed.Channel.Item {
			desc := sql.NullString{String: "", Valid: false}
			if item.Description != "" {
				desc.String = item.Description
				desc.Valid = true
			}

			pub_date := sql.NullTime{Time: time.Time{}, Valid: false}

			published, err := time.Parse(time.RFC1123Z, item.PubDate)
			if err == nil {
				pub_date.Time = published
				pub_date.Valid = true
			} else {
				published, err = time.Parse(time.RFC1123, item.PubDate)
				if err == nil {
					pub_date.Time = published
					pub_date.Valid = true
				}
			}

			s.db.CreatePost(context.Background(), database.CreatePostParams{ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), Title: item.Title, Url: item.Link, Description: desc, PublishedAt: pub_date, FeedID: db_feed.ID})
		}
	}
}

func handlerCreateFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 2 {
		return fmt.Errorf("Usage: gator addfeed <Feed Name> <Feed URL>, received %d arguments (expecting 2)", len(cmd.args))
	}

	_, err := fetchFeed(context.Background(), cmd.args[1])
	if err != nil {
		return fmt.Errorf("Error validating URL: %s", err)
	}

	feed_params := database.CreateFeedParams{ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), Name: cmd.args[0], Url: cmd.args[1], UserID: user.ID}

	feed, err := s.db.CreateFeed(context.Background(), feed_params)
	if err != nil {
		return fmt.Errorf("Error creating feed: %v\n", err)
	}

	fmt.Printf("Created Feed: %v\n", feed.Name)
	handlerFollow(s, command{name: "follow", args: []string{feed_params.Url}}, user)
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("Usage: 'gator feeds', received %d arguments (expecting 0)\n", len(cmd.args))
	}

	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("Error fetching feeds: %v\n", err)
	}

	if len(feeds) == 0 {
		fmt.Printf("Feeds database is empty.\n")
		return nil
	}

	for i, feed := range feeds {
		feed_user, err := s.db.MatchUser(context.Background(), feed.UserID)
		if err != nil {
			fmt.Printf("Error fetching feed details, skipping (index: %d) ...\n", i)
			continue
		}
		fmt.Printf("#%d\n", i+1)
		fmt.Printf("Name: %s\n", feed.Name)
		fmt.Printf("URL: %s\n", feed.Url)
		fmt.Printf("Created by: %s\n", feed_user)
		fmt.Printf("------\n")
	}

	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("Usage: 'gator follow <feed URL>, received %d arguments (expecting 1)\n", len(cmd.args))
	}

	feed_id, err := s.db.FeedURL(context.Background(), cmd.args[0])
	if err != nil {
		return fmt.Errorf("Error matching Feed URL (%s) to ID: %v\n", cmd.args[0], err)
	}

	follow_row, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), UserID: user.ID, FeedID: feed_id.ID})
	if err != nil {
		return fmt.Errorf("Error creating FeedFollow entry: %v\n", err)
	}

	fmt.Printf("Created Feedfollow, user: %s following: %s\n", follow_row.UserName, follow_row.FeedName)
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("Usage: 'gator following', received %d arguments (expecting 0)\n", len(cmd.args))
	}

	feedFollows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("Error fetching FeedFollows for User ID %v: %v\n", user.ID, err)
	}

	if len(feedFollows) == 0 {
		fmt.Printf("Current user (%s) has not followed any feeds", user.Name)
		return nil
	}

	fmt.Printf("Feeds for user: %s\n", user.Name)
	for i, feed := range feedFollows {
		fmt.Printf("Feed #%d: %s\n", i+1, feed.FeedName)
	}
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("Usage: 'gator <Feed URL>', received %d arguments (expecting 1)\n", len(cmd.args))
	}

	feed, err := s.db.FeedURL(context.Background(), cmd.args[0])
	if err != nil {
		return fmt.Errorf("Error fetching Feed ID: %s\n", err)
	}

	err = s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{UserID: user.ID, FeedID: feed.ID})
	if err != nil {
		return fmt.Errorf("Error deleting FeedFollow: %v\n", err)
	}

	fmt.Printf("User: %s unfollowed feed: %s\n", user.Name, feed.Name)
	return nil
}
