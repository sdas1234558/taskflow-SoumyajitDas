WITH ensured_user AS (
    INSERT INTO users (name, email, password_hash)
    VALUES (
        'Test User',
        'test@example.com',
        crypt('password123', gen_salt('bf', 12))
    )
    ON CONFLICT (email) DO UPDATE
    SET
        name = EXCLUDED.name,
        password_hash = EXCLUDED.password_hash
    RETURNING id
),
user_row AS (
    SELECT id FROM ensured_user
    UNION ALL
    SELECT id FROM users WHERE email = 'test@example.com' LIMIT 1
),
ensured_project AS (
    INSERT INTO projects (name, description, owner_id)
    SELECT 'Website Redesign', 'Q2 project', id
    FROM user_row
    WHERE NOT EXISTS (
        SELECT 1
        FROM projects p
        WHERE p.name = 'Website Redesign' AND p.owner_id = user_row.id
    )
    RETURNING id, owner_id
),
project_row AS (
    SELECT id, owner_id FROM ensured_project
    UNION ALL
    SELECT p.id, p.owner_id
    FROM projects p
    JOIN user_row u ON u.id = p.owner_id
    WHERE p.name = 'Website Redesign'
    LIMIT 1
)
INSERT INTO tasks (title, description, status, priority, project_id, assignee_id, creator_id, due_date)
SELECT
    seed.title,
    seed.description,
    seed.status,
    seed.priority,
    p.id,
    p.owner_id,
    p.owner_id,
    seed.due_date
FROM project_row p
JOIN (
    VALUES
        ('Design homepage', 'Build hero and key sections', 'in_progress', 'high', DATE '2026-04-20'),
        ('Write API contract tests', 'Cover auth and project flows', 'todo', 'medium', DATE '2026-04-22'),
        ('Ship README polish', 'Finalize architecture notes', 'done', 'low', DATE '2026-04-10')
) AS seed(title, description, status, priority, due_date) ON true
WHERE NOT EXISTS (
    SELECT 1
    FROM tasks t
    WHERE t.project_id = p.id AND t.title = seed.title
);
