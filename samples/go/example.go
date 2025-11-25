package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

func main() {
	// Example: Count request
	countURL := "http://localhost:8080/my_table/_count"
	countBody := `{"query": {"match": {"title": "golang"}}}`

	resp, err := http.Post(countURL, "application/json", bytes.NewBufferString(countBody))
	if err != nil {
		fmt.Printf("Failed to send count request: %v\n", err)
		return
	}
	defer resp.Body.Close()

	var countResponse map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&countResponse); err != nil {
		fmt.Printf("Failed to decode count response: %v\n", err)
		return
	}

	fmt.Printf("Count Response: %+v\n", countResponse)

	// Example: Search request
	searchURL := "http://localhost:8080/my_table/_search"
	searchBody := `{"query": {"term": {"author": "meiking"}}, "from": 0, "size": 5}`

	resp, err = http.Post(searchURL, "application/json", bytes.NewBufferString(searchBody))
	if err != nil {
		fmt.Printf("Failed to send search request: %v\n", err)
		return
	}
	defer resp.Body.Close()

	var searchResponse map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&searchResponse); err != nil {
		fmt.Printf("Failed to decode search response: %v\n", err)
		return
	}

	fmt.Printf("Search Response: %+v\n", searchResponse)
}
