-- When the cases to test could last not be written.
ALTER TABLE workflow_tests ADD COLUMN failed_at TEXT NOT NULL DEFAULT '';

-- A branch without a change is no failure.
UPDATE workflow_tests SET state = 'unchanged', problem = ''
WHERE state = 'failed' AND problem LIKE '%the branch of this task has no change to test yet%';

-- Errors were kept with the JSON the interface reads: their message stays.
UPDATE workflow_tests SET problem = json_extract(problem, '$.message')
WHERE CASE WHEN json_valid(problem) THEN json_type(problem, '$.message') = 'text' ELSE 0 END;
UPDATE workflow_holds SET detail = json_extract(detail, '$.message')
WHERE CASE WHEN json_valid(detail) THEN json_type(detail, '$.message') = 'text' ELSE 0 END;
UPDATE workflow_moves SET output = 'The checks could not run: ' || json_extract(substr(output, 27), '$.message')
WHERE output LIKE 'The checks could not run: {%'
    AND CASE WHEN json_valid(substr(output, 27)) THEN json_type(substr(output, 27), '$.message') = 'text' ELSE 0 END;
