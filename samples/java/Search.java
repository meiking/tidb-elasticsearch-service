import co.elastic.clients.elasticsearch.*;
import co.elastic.clients.elasticsearch._types.query_dsl.*;
import co.elastic.clients.elasticsearch.core.*;
import co.elastic.clients.elasticsearch.core.search.*;
import co.elastic.clients.transport.*;
import com.fasterxml.jackson.annotation.*;
import com.fasterxml.jackson.databind.ObjectMapper;
import java.util.*;

public class Search {
  @JsonIgnoreProperties(ignoreUnknown = true)
  public static class SwapTxSolana {
    public long height;
    @JsonProperty("log_id")
    public long logId;
    public String maker;
    @JsonProperty("no_anchor")
    public boolean noAnchor;
    public int platform;
    @JsonProperty("token0_address")
    public String token0Address;
    @JsonProperty("token1_address")
    public String token1Address;
    public String ts;
    @JsonProperty("tx_id")
    public long txId;
    public short type;
    public double volume;
  }

  static String USERNAME = "abc.root";
  static String PASSWORD = "xxxx";
  static String SERVER_URL = "http://localhost:8080";
  static String DB_TABLE = "test.transaction_data";
  //static String DB_TABLE = "test.transaction_data.index_name"; // index_name is optional

  public static void main(String[] args) throws Exception {
    ElasticsearchClient esClient = ElasticsearchClient.of(b -> b
        .host(SERVER_URL)
        .usernameAndPassword(USERNAME, PASSWORD)
        .sslContext(TransportUtils.insecureSSLContext())
        .transportOptions(to -> to
          .addHeader("Accept", "application/json")
          .addHeader("Content-Type", "application/json")
        )
    );

    SearchResponse<SwapTxSolana> response = esClient.search(s -> s
        .index(DB_TABLE)
        .query(q -> q
          .bool(b -> b 
            .filter(
              TermQuery.of(t -> t
                .field("platform")
                .value(16)
              )._toQuery()
            ).filter(
              TermQuery.of(t -> t
                .field("no_anchor")
                .value(false)
                )._toQuery()
            ).filter(
              BoolQuery.of(bq -> bq
                .should(
                  TermQuery.of(t -> t
                    .field("token0_address")
                    .value("6p6xgHyF7AeE6TZkSmFsko444wqoP15icUSqi2jfGiPN")
                  )._toQuery(),
                  TermQuery.of(t -> t
                    .field("token0_address")
                    .value("6p6xgHyF7AeE6TZkSmFsko444wqoP15icUSqi2jfGiPN")
                  )._toQuery()
                )
                .minimumShouldMatch("1")
              )
            ).filter(
              DateRangeQuery.of(drq -> drq
                .field("ts")
                .gte("2025-10-01 00:00:00")
                .lte("2025-12-01 00:00:00")
              )._toRangeQuery()
            )
          )
      ),
      SwapTxSolana.class
    );

    System.err.println(response.toString());
    List<Hit<SwapTxSolana>> hits = response.hits().hits();
    ObjectMapper mapper = new ObjectMapper();
    for (Hit<SwapTxSolana> hit: hits) {
      SwapTxSolana tx = hit.source();
      System.err.println(mapper.writeValueAsString(tx));
    }
    esClient.close();
  }
}
