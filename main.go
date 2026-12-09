package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"time"
)

// Name is a struct for the json response to the Randomname api
type Name struct {
	Title     string `json:"title"`
	Firstname string `json:"first"`
	Lastname  string `json:"last"`
}

type Randomname struct {
	Name   Name   `json:"name"`
	Gender string `json:"gender"`
}

// Result Get the response of the randomName api and store it in a slice
type Result struct {
	Result []Randomname `json:"results"`
}

type Chuckjoke struct {
	Joke string `json:"value"`
}

// get the randomName from the api
func getName(url string) (Result, error) {
	var name Result
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return name, err
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 400 && resp.StatusCode < 500 {
		return name, fmt.Errorf("API request failed with client error: status %d", resp.StatusCode)
	}

	err = json.NewDecoder(resp.Body).Decode(&name)
	if err != nil {
		return name, fmt.Errorf("there was an issue decoding the json %d", err)
	}

	return name, nil
}

func getJoke(url string) (Chuckjoke, error) {
	var joke Chuckjoke
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	resp, err := client.Get(url)
	if err != nil {
		return joke, err
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 400 && resp.StatusCode < 500 {
		return joke, fmt.Errorf("API request failed with client error: status %d", resp.StatusCode)
	}

	err = json.NewDecoder(resp.Body).Decode(&joke)
	if err != nil {
		return joke, fmt.Errorf("there was an issue decoding the json %d", err)
	}

	return joke, nil
}

// composition combines the resposne from both api into a string
func composition(w http.ResponseWriter, req *http.Request) {
	if req.Method != "GET" {
		http.Error(w, "Please send only GET requests to this endpoint", http.StatusBadRequest)
		return

	}

	randomName, err := getName("https://randomuser.me/api/?inc=gender,name")
	if err != nil {
		log.Printf("There was an issue getting a name %v", err)
		http.Error(w, "Unable to retrieve a random name", http.StatusBadGateway)
	}
	if len(randomName.Result) == 0 {

		http.Error(w, "Request success but the slice is empty", http.StatusInternalServerError)
		return
	}

	joke, err := getJoke("https://api.chucknorris.io/jokes/random")
	if err != nil {
		log.Printf("There was an issue getting the joke %v", err)
		http.Error(w, "Unable to get a joke", http.StatusBadGateway)
	}

	rechuck := regexp.MustCompile(`(?i)\bchuck\b`)
	renorris := regexp.MustCompile(`(?i)\bnorris\b`)
	rehe := regexp.MustCompile(`(?i)\bhe\b`)
	rehis := regexp.MustCompile(`(?i)\b(his|him)\b`)
	rehimself := regexp.MustCompile(`(?i)\bhimself\b`)

	result := rechuck.ReplaceAllString(joke.Joke, fmt.Sprintf("%v %v", randomName.Result[0].Name.Title, randomName.Result[0].Name.Firstname))
	result = renorris.ReplaceAllString(result, randomName.Result[0].Name.Lastname)

	if randomName.Result[0].Gender == "female" {

		if rehe.MatchString(joke.Joke) {
			result = rehe.ReplaceAllString(result, "she")
		}

		if rehis.MatchString(joke.Joke) {
			result = rehis.ReplaceAllString(result, "her")
		}
		if rehimself.MatchString(joke.Joke) {
			result = rehis.ReplaceAllString(result, "herself")
		}

	}

	fmt.Fprintln(w, result)
}

func main() {
	http.HandleFunc("GET /joke", composition)

	http.ListenAndServe(":8080", nil)
}
