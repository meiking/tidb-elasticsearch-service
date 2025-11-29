from elasticsearch import Elasticsearch
import logging

# Configure logging (optional, for debugging)
logging.basicConfig(level=logging.INFO, format='%(asctime)s - %(levelname)s - %(message)s')
logger = logging.getLogger(__name__)

class TidbEsClient:
    def __init__(self):
        # Service configuration (replace with your actual configuration)
        self.SERVICE_URL = "http://127.0.0.1:8080"  # TiDB-ES service address
        self.USERNAME = "abc.root"                     # TiDB username
        self.PASSWORD = "xxxx"       # TiDB password
        self.DATABASE_NAME = "test"             # project_routing (TiDB database name)
        self.TABLE_NAME = self.DATABASE_NAME + ".transaction_data"       # index (TiDB table name)
        # self.TABLE_NAME = self.DATABASE_NAME + ".transaction_data.index_name"       # index name is Optional
        
        # Initialize Elasticsearch client (compatible with Basic Auth)
        self.es_client = self._create_es_client()

    def _create_es_client(self):
        """Create Elasticsearch client (configure Basic Auth and service address)"""
        try:
            client = Elasticsearch(
                self.SERVICE_URL,
                basic_auth=(self.USERNAME, self.PASSWORD),  # Basic Auth authentication
                verify_certs=False,  # Disable certificate verification for local testing (enable in production)
                ssl_show_warn=False  # Disable SSL warnings (for local testing)
            )
            
            # Verify client connection (optional)
            if client.ping():
                logger.info("Successfully connected to TiDB-ES service")
            else:
                logger.error("Failed to connect to TiDB-ES service (ping failed)")
            return client
        except Exception as e:
            logger.error(f"Failed to create Elasticsearch client: {str(e)}")
            raise

    def search(self):
        """Call _search API: supports term/range filtering, sorting, and pagination"""
        logger.info("=== Executing Search Request ===")
        try:
            # Build ES-style query (Bool + Term + Range filtering)
            search_body = {
                "query": {
                    "bool": {
                        "filter": [
                            {"term": {"platform": 16}},  # Exact match platform=16
                            {"range": {"ts": {"gte": "2025-10-01 00:00:00"}}}  # ts >= 2025-10-01
                        ]
                    }
                },
                "sort": [{"ts": {"order": "desc"}}],  # Sort by ts in descending order
                "from": 0,  # Pagination offset (default 0)
                "size": 10  # Number of results per page (default 10, server max 1000)
            }

            # Execute search request
            response = self.es_client.search(
                index=self.TABLE_NAME,  # Specify TiDB table name (index)
                body=search_body,
                project_routing=self.DATABASE_NAME  # Required: specify TiDB database name
            )

            # Parse response result
            self._parse_search_response(response)
            return response
        except Exception as e:
            logger.error(f"Unexpected error in search: {str(e)}")
            raise

    def _parse_search_response(self, response):
        """Parse search response result"""
        # Extract basic information
        took = response["took"]  # Execution time (ms)
        total_hits = response["hits"]["total"]["value"]  # Total number of matches
        trace_id = response.meta.headers.get("X-Trace-ID", "unknown")  # Extract trace-id

        logger.info(f"Search Took: {took} ms")
        logger.info(f"Total Hits: {total_hits}")
        logger.info(f"Trace-ID: {trace_id}")

        # Print matched document data
        logger.info("Matching Documents:")
        for hit in response["hits"]["hits"]:
            document = hit["_source"]  # Document data (TiDB row data)
            logger.info(f"Document: {document}")

        logger.info("=== Search Completed ===")

    def close(self):
        """Close client connection (optional)"""
        if self.es_client:
            self.es_client.close()
            logger.info("TiDB-ES client connection closed")

if __name__ == "__main__":
    # Initialize client and execute request
    client = None
    try:
        client = TidbEsClient()
        client.search()  # Execute search
    except Exception as e:
        logger.error(f"Program exited with error: {str(e)}", exc_info=True)
    finally:
        if client:
            client.close()  # Close connection
