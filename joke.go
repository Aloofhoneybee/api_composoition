package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"time"
)

// personName is a struct for the json response to the Randomname api
type personName struct {
	Title     string `json:"title"`
	FirstName string `json:"first"`
	LastName  string `json:"last"`
}

type randomUser struct {
	personName `json:"name"`
	Gender     string `json:"gender"`
}

// randomUserResponse Get the response of the randomName api and store it in a slice
type randomUserResponse struct {
	Results []randomUser `json:"results"`
}

type jokeResponse struct {
	Joke string `json:"value"`
}

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

var (
	reChuck   = regexp.MustCompile(`(?i)\bchuck\b`)
	reNorris  = regexp.MustCompile(`(?i)\bnorris\b`)
	reHe      = regexp.MustCompile(`(?i)\bhe\b`)
	reHis     = regexp.MustCompile(`(?i)\b(his|him)\b`)
	reHimself = regexp.MustCompile(`(?i)\bhimself\b`)
)

func fetchJSON(url string, target any) error {
	resp, err := httpClient.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("API request failed with client error: status %d", resp.StatusCode)
	}

	err = json.NewDecoder(resp.Body).Decode(target)
	if err != nil {
		return fmt.Errorf("there was an issue decoding the json %w", err)
	}

	return nil
}

// fetchUser get the randomName from the api
func fetchUser() (randomUser, error) {
	const url = "https://randomuser.me/api/?inc=gender,name"
	var response randomUserResponse

	if err := fetchJSON(url, &response); err != nil {
		return randomUser{}, err
	}
	if len(response.Results) == 0 {
		return randomUser{}, errors.New("request success but the slice is empty")
	}

	return response.Results[0], nil
}

func fetchTemplate() (string, error) {
	const url = "https://api.chucknorris.io/jokes/random"
	var response jokeResponse

	if err := fetchJSON(url, &response); err != nil {
		return "", err
	}

	return response.Joke, nil
}

// replaceName replace the name of the chuckjoke resposne with a random name
func replaceName(user randomUser, joke string) string {
	result := reChuck.ReplaceAllString(joke, fmt.Sprintf("%s %s", user.Title, user.FirstName))
	result = reNorris.ReplaceAllString(result, user.LastName)

	if user.Gender == "female" {
		result = reHe.ReplaceAllString(result, "she")
		result = reHis.ReplaceAllString(result, "her")
		result = reHimself.ReplaceAllString(result, "herself")
	}

	return result
}

// handleJoke combines the resposne from both api into a string
func handleJoke(w http.ResponseWriter, req *http.Request) {
	user, err := fetchUser()
	if err != nil {
		log.Printf("There was an issue getting a name %v", err)
		http.Error(w, "Unable to retrieve a random name", http.StatusBadGateway)
		return
	}

	joke, err := fetchTemplate()
	if err != nil {
		log.Printf("There was an issue getting the joke %v", err)
		http.Error(w, "Unable to get a joke", http.StatusBadGateway)
		return
	}

	result := replaceName(user, joke)

	fmt.Fprintln(w, result)
}
