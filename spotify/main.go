package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/zmb3/spotify/v2"
	spotifyauth "github.com/zmb3/spotify/v2/auth"
)

type TrackInfo struct {
	Title     string `json:"title"`
	Artist    string `json:"artist"`
	Album     string `json:"album"`
	SpotifyID string `json:"spotify_id"`
}

var (
	redirectURI = "http://127.0.0.1:3000/callback"
	authConfig  *spotifyauth.Authenticator
	ch          = make(chan *spotify.Client)
	state       = "abc123" // random string for security
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	clientID := os.Getenv("SPOTIFY_ID")
	clientSecret := os.Getenv("SPOTIFY_SECRET")

	if clientID == "" || clientSecret == "" {
		log.Fatal("Missing SPOTIFY_ID or SPOTIFY_SECRET environment variables")
	}

	authConfig = spotifyauth.New(
		spotifyauth.WithRedirectURL(redirectURI),
		spotifyauth.WithScopes(spotifyauth.ScopeUserLibraryRead),
		spotifyauth.WithClientID(clientID),
		spotifyauth.WithClientSecret(clientSecret),
	)

	http.HandleFunc("/callback", completeAuth)
	go func() {
		if err := http.ListenAndServe(":3000", nil); err != nil {
			log.Fatal(err)
		}
	}()

	url := authConfig.AuthURL(state)
	fmt.Println("Please log in to Spotify by visiting:", url)

	client := <-ch

	tracks := fetchAllLikedTracks(client)
	fmt.Println("Tracks found:", len(tracks))
	file, _ := os.Create("spotify_liked.json")
	defer func() {
		if err := file.Close(); err != nil {
			log.Fatal(err)
		}
	}()
	if err := json.NewEncoder(file).Encode(tracks); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Saved liked tracks:", len(tracks))
}

func completeAuth(w http.ResponseWriter, r *http.Request) {
	tok, err := authConfig.Token(r.Context(), state, r)
	if err != nil {
		http.Error(w, "Couldn't get token", http.StatusForbidden)
		log.Fatal(err)
	}
	client := spotify.New(authConfig.Client(r.Context(), tok))
	if _, err := fmt.Fprintf(w, "Login Completed! You can close this window."); err != nil {
		log.Fatal(err)
	}
	ch <- client
}

func fetchAllLikedTracks(client *spotify.Client) []TrackInfo {
	ctx := context.Background()
	var all []TrackInfo
	limit := 50
	offset := 0

	for {
		page, err := client.CurrentUsersTracks(ctx, spotify.Limit(limit), spotify.Offset(offset))
		if err != nil {
			log.Fatal(err)
		}

		for _, item := range page.Tracks {
			all = append(all, TrackInfo{
				Title:     item.Name,
				Artist:    item.Artists[0].Name,
				Album:     item.Album.Name,
				SpotifyID: string(item.ID),
			})
		}
		offset += len(page.Tracks)
		if offset >= int(page.Total) {
			break
		}
	}
	return all
}
