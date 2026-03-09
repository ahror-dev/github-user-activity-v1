package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type GitHubEvent struct {
	Type string `json:Type`
	Repo struct {
		Name string `json:Name`

	}`json:Repo`

	Payload struct {
		Commits []struct {
			Message string `json: Message`

		}`json:Commits`

	}`json:Payload`

}



func main() {
	// 1. argument tekshiramiz
	if len(os.Args) < 2 {
		fmt.Println("Xato: Username kiriting!")
		return
	}

	username := os.Args[1]
	url := fmt.Sprintf("https://api.github.com/users/%s/events", username)


	// 2. http get sorovi
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("xato:", err)
			return
	}

	defer resp.Body.Close()

	// username topilmasa
	if resp.StatusCode == 404 {
		fmt.Printf("Xato: Foydalanuvchi topilmadi")
		return
	}

	// 3. json malumotini oqish
	var events []GitHubEvent
	if err := json.NewDecoder(resp.Body).Decode(&events); err != nil {
		fmt.Printf("xato: Malumotni oqishda xato!", err)
		return
	}

	// 4. natijani chiqarish
	fmt.Printf("%s ning oxirgi faolligi: \n", username)
	for _, event := range events {
		displayEvent(event)

	}



}



func displayEvent(event GitHubEvent) {
	switch event.Type {


	case "PushEvent":
		fmt.Printf("-pushed %d commits to %s \n", len(event.Payload.Commits), event.Repo.Name)
	case "IssuesEvent":
		fmt.Printf("-created an issue in %s \n", event.Repo.Name)
	case "WatchEvent":
		fmt.Printf("-starred %s\n", event.Repo.Name)
	case "CreateEvent":
		fmt.Printf("-created a new resourse in %s\n", event.Repo.Name)
	default:
		fmt.Printf("-%s in %s \n", event.Type, event.Repo.Name)
		
	}
}
