package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type GitHubEvent struct {
	ID        string    `json:"id"`
	EventType string    `json:"type"`
	Actor     Actor     `json:"actor"`
	Repo      Repo      `json:"repo"`
	Payload   Payload   `json:"payload"`
	Public    bool      `json:"public"`
	CreatedAt time.Time `json:"created_at"`
}

type Actor struct {
	ID           int64  `json:"id"`
	Login        string `json:"login"`
	DisplayLogin string `json:"display_login"`
	GravatarID   string `json:"gravatar_id"`
	URL          string `json:"url"`
	AvatarURL    string `json:"avatar_url"`
}

type Repo struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Payload struct {
	RepositoryID int64  `json:"repository_id"`
	PushID       int64  `json:"push_id"`
	Ref          string `json:"ref"`
	Head         string `json:"head"`
	Before       string `json:"before"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("No arguments for username")
	} else {
		username := os.Args[1]
		resp, err := http.Get("https://api.github.com/users/" + username + "/events")
		if err != nil {
			fmt.Println("Error to set connection")
		}
		defer resp.Body.Close()
		var events []GitHubEvent
		err = json.NewDecoder(resp.Body).Decode(&events)
		if err != nil {
			fmt.Println("Error to serialize request: ", err)
		}
		fmt.Printf("----Recent Info for user: %s----\n", username)
		for _, event := range events {
			fmt.Printf("----Event ID: %s----\n", event.ID)
			fmt.Printf("Repo event: %s\n", event.EventType)
			fmt.Printf("Repo name: %s\n", event.Repo.Name)
			fmt.Printf("Repo URL: %s\n", event.Repo.URL)
			fmt.Printf("Created at: %s\n", event.CreatedAt)
		}
	}

}
