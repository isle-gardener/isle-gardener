// Command wordcloud renders a word cloud from the public repositories of GITHUB_REPOSITORY_OWNER.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"
)

const (
	apiBase  = "https://api.github.com"
	pageSize = 100
	maxWords = 20

	languageWeight = 2
	topicWeight    = 3
)

var client = &http.Client{Timeout: 15 * time.Second}

type repo struct {
	Name   string   `json:"name"`
	Fork   bool     `json:"fork"`
	Topics []string `json:"topics"`
}

type scores map[string]int

// top keeps the n highest scores; ties are ordered by word so results are stable.
func (s scores) top(n int) scores {
	words := make([]string, 0, len(s))
	for word := range s {
		words = append(words, word)
	}
	slices.SortFunc(words, func(a, b string) int {
		if s[a] != s[b] {
			return s[b] - s[a]
		}
		return strings.Compare(a, b)
	})
	result := scores{}
	for _, word := range words[:min(n, len(words))] {
		result[word] = s[word]
	}
	return result
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	owner := os.Getenv("GITHUB_REPOSITORY_OWNER")
	if owner == "" {
		return errors.New("GITHUB_REPOSITORY_OWNER is not set")
	}
	total := scores{}
	if err := collect(total, owner); err != nil {
		return err
	}
	if len(total) == 0 {
		return errors.New("no words found: check GITHUB_REPOSITORY_OWNER")
	}

	words := total.top(maxWords)
	for _, t := range themes {
		if err := os.WriteFile(t.file, renderSVG(words, t), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func collect(total scores, owner string) error {
	for page := 1; ; page++ {
		var repos []repo
		path := fmt.Sprintf("/users/%s/repos?per_page=%d&page=%d", url.PathEscape(owner), pageSize, page)
		if err := get(path, &repos); err != nil {
			return err
		}
		for _, r := range repos {
			if r.Fork {
				continue
			}
			for _, topic := range r.Topics {
				total[topic] += topicWeight
			}
			if err := addLanguages(total, owner, r.Name); err != nil {
				return err
			}
		}
		if len(repos) < pageSize {
			return nil
		}
	}
}

// addLanguages counts every language GitHub detects in the repository.
func addLanguages(total scores, owner, name string) error {
	var languages map[string]int
	path := fmt.Sprintf("/repos/%s/%s/languages", url.PathEscape(owner), url.PathEscape(name))
	if err := get(path, &languages); err != nil {
		return err
	}
	for language := range languages {
		total[strings.ToLower(language)] += languageWeight
	}
	return nil
}

func get(path string, target any) error {
	req, err := http.NewRequest(http.MethodGet, apiBase+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "profile-wordcloud")
	if token := os.Getenv("GITHUB_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// 409 means the repository is empty.
	if resp.StatusCode == http.StatusConflict {
		return nil
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", path, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(target)
}
