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
	Name   `json:"name"`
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
func getName(url string) (Randomname, error) {
	var resposne Result
	var name Randomname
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

	err = json.NewDecoder(resp.Body).Decode(&resposne)
	if err != nil {
		return name, fmt.Errorf("there was an issue decoding the json %d", err)
	}
	if len(resposne.Result) == 0 {
		return name, fmt.Errorf("request success but the slice is empty %v", http.StatusInternalServerError)
	}
	name = resposne.Result[0]

	return name, nil
}

func getJokeTemplate(url string) (string, error) {
	var resposne Chuckjoke
	var joke string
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

	err = json.NewDecoder(resp.Body).Decode(&resposne)
	if err != nil {
		return joke, fmt.Errorf("there was an issue decoding the json %d", err)
	}

	joke = resposne.Joke
	return joke, nil
}

// Replacename replace the name of the chuckjoke resposne with a random name
func Replacename(name Randomname, joke string) string {
	rechuck := regexp.MustCompile(`(?i)\bchuck\b`)
	renorris := regexp.MustCompile(`(?i)\bnorris\b`)
	rehe := regexp.MustCompile(`(?i)\bhe\b`)
	rehis := regexp.MustCompile(`(?i)\b(his|him)\b`)
	rehimself := regexp.MustCompile(`(?i)\bhimself\b`)

	result := rechuck.ReplaceAllString(joke, fmt.Sprintf("%v %v", name.Title, name.Firstname))
	result = renorris.ReplaceAllString(result, name.Lastname)

	if name.Gender == "female" {
		result = rehe.ReplaceAllString(result, "she")
		result = rehis.ReplaceAllString(result, "her")
		result = rehimself.ReplaceAllString(result, "herself")
	}

	return result
}

// makeNewJoke combines the resposne from both api into a string
func makeNewJoke(w http.ResponseWriter, req *http.Request) {
	if req.Method != "GET" {
		http.Error(w, "Please send only GET requests to this endpoint", http.StatusBadRequest)
		return

	}

	name, err := getName("https://randomuser.me/api/?inc=gender,name")
	if err != nil {
		log.Printf("There was an issue getting a name %v", err)
		http.Error(w, "Unable to retrieve a random name", http.StatusBadGateway)
	}

	joke, err := getJokeTemplate("https://api.chucknorris.io/jokes/random")
	if err != nil {
		log.Printf("There was an issue getting the joke %v", err)
		http.Error(w, "Unable to get a joke", http.StatusBadGateway)
	}

	result := Replacename(name, joke)

	fmt.Fprintln(w, result)
}
