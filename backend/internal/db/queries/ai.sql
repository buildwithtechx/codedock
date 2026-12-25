-- name: GetAISettings :one
SELECT id, default_provider, openai_key, openai_model, anthropic_key, anthropic_model,
       google_key, google_model, mistral_key, mistral_model, groq_key, groq_model,
       deepseek_key, deepseek_model, xai_key, xai_model, moonshot_key, moonshot_model,
       created_at, updated_at
FROM ai_settings
WHERE id = 'global'
LIMIT 1;

-- name: CreateAISettings :exec
INSERT INTO ai_settings (
    id, default_provider, openai_key, openai_model, anthropic_key, anthropic_model,
    google_key, google_model, mistral_key, mistral_model, groq_key, groq_model,
    deepseek_key, deepseek_model, xai_key, xai_model, moonshot_key, moonshot_model,
    created_at, updated_at
)
VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
    $11, $12, $13, $14, $15, $16, $17, $18, $19, $20
);

-- name: UpsertAISettings :exec
INSERT INTO ai_settings (
    id, default_provider, openai_key, openai_model, anthropic_key, anthropic_model,
    google_key, google_model, mistral_key, mistral_model, groq_key, groq_model,
    deepseek_key, deepseek_model, xai_key, xai_model, moonshot_key, moonshot_model,
    created_at, updated_at
)
VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
    $11, $12, $13, $14, $15, $16, $17, $18, $19, $20
)
ON CONFLICT (id) DO UPDATE SET
    default_provider = EXCLUDED.default_provider,
    openai_key = EXCLUDED.openai_key,
    openai_model = EXCLUDED.openai_model,
    anthropic_key = EXCLUDED.anthropic_key,
    anthropic_model = EXCLUDED.anthropic_model,
    google_key = EXCLUDED.google_key,
    google_model = EXCLUDED.google_model,
    mistral_key = EXCLUDED.mistral_key,
    mistral_model = EXCLUDED.mistral_model,
    groq_key = EXCLUDED.groq_key,
    groq_model = EXCLUDED.groq_model,
    deepseek_key = EXCLUDED.deepseek_key,
    deepseek_model = EXCLUDED.deepseek_model,
    xai_key = EXCLUDED.xai_key,
    xai_model = EXCLUDED.xai_model,
    moonshot_key = EXCLUDED.moonshot_key,
    moonshot_model = EXCLUDED.moonshot_model,
    updated_at = EXCLUDED.updated_at;
