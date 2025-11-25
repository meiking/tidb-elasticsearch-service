import requests
import json

# Example: Count request
count_url = "http://localhost:8080/my_table/_count"
count_body = {
    "query": {
        "match": {
            "title": "golang"
        }
    }
}

response = requests.post(count_url, json=count_body)
if response.status_code == 200:
    count_response = response.json()
    print(f"Count Response: {json.dumps(count_response, indent=2)}")
else:
    print(f"Count Request Failed: {response.status_code} - {response.text}")

# Example: Search request
search_url = "http://localhost:8080/my_table/_search"
search_body = {
    "query": {
        "term": {
            "author": "meiking"
        }
    },
    "from": 0,
    "size": 5
}

response = requests.post(search_url, json=search_body)
if response.status_code == 200:
    search_response = response.json()
    print(f"Search Response: {json.dumps(search_response, indent=2)}")
else:
    print(f"Search Request Failed: {response.status_code} - {response.text}")