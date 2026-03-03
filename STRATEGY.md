# Mission 3: Strategic Debrief

## Scenario 1: Event Fan-Out
To reliably fan-out detection reports to the alert service, analytics engine, and SIEM webhook relay, I would use a publish/subscribe message broker like Apache Kafka or AWS SNS/SQS. The browser extension would post detections to a fast ingest API, which synchronously publishes the raw event to a central topic (e.g., `detections_raw`) and returns `202 Accepted` to minimize latency. 

Each consumer (alert vault, analytics, webhook relay) would maintain its own independent subscription/consumer group. If the webhook relay goes down, its specific offset pauses, but messages continue buffering in the broker according to retention policies. Once it recovers, it resumes processing from its last committed offset, ensuring eventual consistency. Any permanently failing events can be routed to a Dead Letter Queue (DLQ) for manual inspection, preventing poison messages from blocking the pipeline.

## Scenario 2: Noisy Neighbour
A single 100K-employee tenant generating 10x traffic in a shared-schema database will cause resource starvation: transaction queueing, CPU spikes, connection pool exhaustion, and slow queries for all other tenants. Without splitting databases, the first mitigation is application-level fair-use rate limiting (token bucket per `org_id`) to shed excessive inbound load before it reaches the database.

At the database level, we can enforce tenant isolation by limiting connection pool slots per `org_id` using a proxy like PgBouncer, preventing one tenant from monopolizing connections. Additionally, query tuning is critical—ensuring indices are prefixed with `org_id` (like my `idx_alerts_org_created_id`), and relying on partitioned tables (partitioning by `org_id` hash or range) to localize the noisy neighbour's I/O and minimize the impact of vacuuming and index bloat on others.

## Scenario 3: Real-Time Config Push
Approach (A) Polling is simple to implement, extremely resilient to network drops, and requires a stateless backend, but introduces significant latency and unnecessary load on the server if policies update infrequently. Approach (B) Real-time push (e.g., WebSockets or Server-Sent Events) gives near-instant updates and reduces idle server load, making it better suited for critical security rules. 

However, Approach B comes with massive connection management overhead. If the policy server crashes, thousands of agents will simultaneously attempt to reconnect, causing a "thundering herd" DDoS effect. To handle this failure mode, agents must implement randomized exponential backoff with jitter on reconnects. Furthermore, the agent needs a local configuration cache so it remains functional during network partitions, and must fallback to fetching the full config upon successful reconnection to ensure no missed updates while disconnected.
