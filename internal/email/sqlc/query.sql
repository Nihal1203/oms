-- name: CreateEmailTemplate :one
INSERT INTO email_templates(template_key, version, subject, body_html, body_text, variables, status)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, template_key, version, subject, body_html, body_text, variables, status, created_at, updated_at;

-- name: GetEmailTemplate :one
SELECT id, template_key, version, subject, body_html, body_text, variables, status, created_at, updated_at
FROM email_templates
WHERE template_key = $1
ORDER BY version DESC
LIMIT 1;

-- name: GetNextEmailTemplateVersion :one
SELECT COALESCE(MAX(version), 0)::int + 1 AS version
FROM email_templates
WHERE template_key = $1;

-- name: GetPublishedEmailTemplate :one
SELECT id, template_key, version, subject, body_html, body_text, variables, status, created_at, updated_at
FROM email_templates
WHERE template_key = $1 AND status = 'PUBLISHED'
ORDER BY version DESC
LIMIT 1;

-- name: PublishEmailTemplate :one
WITH archived AS (
    UPDATE email_templates
    SET status = 'ARCHIVED', updated_at = NOW()
    WHERE email_templates.template_key = $1 AND email_templates.status = 'PUBLISHED'
), activated AS (
    UPDATE email_templates
    SET status = 'PUBLISHED', updated_at = NOW()
    WHERE email_templates.template_key = $1 AND email_templates.version = $2
    RETURNING id, template_key, version, subject, body_html, body_text, variables, status, created_at, updated_at
)
SELECT id, template_key, version, subject, body_html, body_text, variables, status, created_at, updated_at
FROM activated;

-- name: DeleteEmailTemplate :one
DELETE FROM email_templates
WHERE template_key = $1
RETURNING id;
