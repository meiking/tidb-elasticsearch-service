package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/elastic/go-elasticsearch/v9"
	"github.com/elastic/go-elasticsearch/v9/esapi"
)

func main() {
	// 1. Configure Elasticsearch client
	cfg := elasticsearch.Config{
		Addresses: []string{
			"http://localhost:8080",
		},
		Username: "abc.root", // replace with your TiDB ES service username
		Password: "xxxx",     // replace with your TiDB ES service password
	}

	// Create client
	es, err := elasticsearch.NewClient(cfg)
	if err != nil {
		log.Fatalf("Error creating the client: %s", err)
	}

	// Define the index name to query
	tableName := "transaction_data"
	dbName := "test"

	// 2. Define your search query
	searchQuery := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{
						"bool": map[string]interface{}{
							"should": []map[string]interface{}{
								{
									"term": map[string]interface{}{
										"token0_address": "6p6xgHyF7AeE6TZkSmFsko444wqoP15icUSqi2jfGiPN",
									},
								},
								{
									"term": map[string]interface{}{
										"token1_address": "6p6xgHyF7AeE6TZkSmFsko444wqoP15icUSqi2jfGiPN",
									},
								},
							},
						},
					},
					{
						"term": map[string]interface{}{
							"platform": 16,
						},
					},
					{
						"term": map[string]interface{}{
							"no_anchor": false,
						},
					},
					{
						"range": map[string]interface{}{
							"ts": map[string]interface{}{
								"gte": "2025-10-01 00:00:00",
								"lte": "2025-12-01 00:00:00",
							},
						},
					},
					{
						"bool": map[string]interface{}{
							"should": []map[string]interface{}{
								{
									"term": map[string]interface{}{
										"maker": "Ha2VnPUzZe6MpBx9TPT5NLRRtXD6gBFmXjrrZBtKuZKz",
									},
								},
							},
						},
					},
				},
			},
		},
		"sort": []map[string]interface{}{
			{
				"ts": map[string]interface{}{
					"order": "desc",
				},
			},
		},
		"from": 0,
		"size": 10,
	}

	// Encode query condition to JSON
	queryJSON, err := json.Marshal(searchQuery)
	if err != nil {
		log.Fatalf("Error marshaling query to JSON: %s", err)
	}

	fmt.Println("--------------------------------------------------")
	fmt.Println("Executing the following search query:")
	fmt.Println(string(queryJSON))
	fmt.Println("--------------------------------------------------")

	// 3. Execute search request
	searchReq := esapi.SearchRequest{
		Index:          []string{tableName}, // Specify the index to query
		Body:           bytes.NewReader(queryJSON),
		ProjectRouting: dbName, // Required: specify TiDB database name
	}

	// Send request
	resp, err := searchReq.Do(context.Background(), es)
	if err != nil {
		log.Fatalf("Error getting search response: %s", err)
	}
	defer resp.Body.Close() // Ensure response body is closed

	// Check if response has errors
	if resp.IsError() {
		var e map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&e); err != nil {
			log.Fatalf("Error parsing the error response body: %s", err)
		} else {
			// Print detailed error information
			log.Fatalf("Search request failed: %s", resp.String())
		}
	}

	// 4. Parse and print search results
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Fatalf("Error parsing the search response body: %s", err)
	}

	// Print formatted complete response body
	fmt.Println("Received search response:")
	prettyJSON, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		log.Fatalf("Error marshaling response to pretty JSON: %s", err)
	}
	fmt.Println(string(prettyJSON))

	// 5. (Optional) Extract and print key information
	fmt.Println("\n--------------------------------------------------")
	// Extract total hits
	totalHits := result["hits"].(map[string]interface{})["total"].(map[string]interface{})["value"].(float64)
	fmt.Printf("Total matching documents found: %d\n", int(totalHits))

	// Iterate and print each hit document
	fmt.Println("Detailed hits:")
	for i, hit := range result["hits"].(map[string]interface{})["hits"].([]interface{}) {
		hitMap := hit.(map[string]interface{})
		source := hitMap["_source"].(map[string]interface{})

		fmt.Printf("\nHit %d:", i+1)
		fmt.Printf("\n  Document ID: %s", hitMap["_id"])
		fmt.Printf("\n  Tx Hash: %s", source["tx_hash"])
		fmt.Printf("\n  Maker: %s", source["maker"])
		fmt.Printf("\n  Timestamp: %s", source["ts"])
		fmt.Printf("\n  Platform: %v", int(source["platform"].(float64))) // Note type conversion
	}
	fmt.Println("\n--------------------------------------------------")
}
