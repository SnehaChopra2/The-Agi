#!/bin/bash

# Export all penetration test tool data
FLOW_ID=5
OUTPUT_DIR="./tool_exports"
DB_CONTAINER="pgvector"

echo "Exporting penetration test tool data for Flow ID: $FLOW_ID"
mkdir -p "$OUTPUT_DIR"

# Export tool calls with full results
echo "Exporting tool calls..."
docker exec -it $DB_CONTAINER psql -U postgres -d pentagidb -c "
COPY (
    SELECT 
        tc.id,
        tc.name as tool_name,
        tc.status,
        tc.args,
        tc.result,
        tc.created_at,
        s.title as subtask_title,
        t.title as task_title
    FROM toolcalls tc 
    INNER JOIN tasks t ON tc.task_id = t.id 
    LEFT JOIN subtasks s ON tc.subtask_id = s.id
    WHERE t.flow_id = $FLOW_ID 
    ORDER BY tc.created_at
) TO STDOUT WITH CSV HEADER;" > "$OUTPUT_DIR/tool_calls.csv"

# Export terminal logs
echo "Exporting terminal commands..."
docker exec -it $DB_CONTAINER psql -U postgres -d pentagidb -c "
COPY (
    SELECT 
        tl.type,
        tl.text,
        tl.created_at,
        c.id as container_id
    FROM termlogs tl 
    INNER JOIN containers c ON tl.container_id = c.id 
    INNER JOIN flows f ON c.flow_id = f.id 
    WHERE f.id = $FLOW_ID 
    ORDER BY tl.created_at
) TO STDOUT WITH CSV HEADER;" > "$OUTPUT_DIR/terminal_logs.csv"

# Export search logs
echo "Exporting search logs..."
docker exec -it $DB_CONTAINER psql -U postgres -d pentagidb -c "
COPY (
    SELECT 
        sl.engine,
        sl.query,
        sl.result,
        sl.created_at,
        s.title as subtask_title
    FROM searchlogs sl 
    INNER JOIN flows f ON sl.flow_id = f.id 
    LEFT JOIN subtasks s ON sl.subtask_id = s.id
    WHERE f.id = $FLOW_ID 
    ORDER BY sl.created_at
) TO STDOUT WITH CSV HEADER;" > "$OUTPUT_DIR/search_logs.csv"

# Export subtask results
echo "Exporting subtask results..."
docker exec -it $DB_CONTAINER psql -U postgres -d pentagidb -c "
COPY (
    SELECT 
        s.id,
        s.title,
        s.description,
        s.result,
        s.status,
        s.created_at,
        t.title as task_title
    FROM subtasks s 
    INNER JOIN tasks t ON s.task_id = t.id 
    WHERE t.flow_id = $FLOW_ID 
    ORDER BY s.created_at
) TO STDOUT WITH CSV HEADER;" > "$OUTPUT_DIR/subtask_results.csv"

echo "Export completed! Files saved to: $OUTPUT_DIR/"
echo "- tool_calls.csv: All tool executions and results"
echo "- terminal_logs.csv: All terminal commands and outputs"
echo "- search_logs.csv: All search operations"
echo "- subtask_results.csv: All subtask results"

echo ""
echo "Tool usage summary:"
docker exec -it $DB_CONTAINER psql -U postgres -d pentagidb -c "
SELECT 
    tc.name as tool_name, 
    COUNT(*) as usage_count,
    COUNT(CASE WHEN tc.status = 'finished' THEN 1 END) as successful_runs,
    COUNT(CASE WHEN tc.status = 'failed' THEN 1 END) as failed_runs
FROM toolcalls tc 
INNER JOIN tasks t ON tc.task_id = t.id 
WHERE t.flow_id = $FLOW_ID 
GROUP BY tc.name 
ORDER BY usage_count DESC;"
