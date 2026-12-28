CREATE TABLE IF NOT EXISTS sources (
  url text PRIMARY KEY,
  available boolean NOT NULL DEFAULT true,
  checked_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS posts (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  source_url text NOT NULL REFERENCES sources(url),
  handle text NOT NULL,
  description text NOT NULL,
  preview jsonb NOT NULL CHECK (jsonb_typeof(preview)='array' AND jsonb_array_length(preview) BETWEEN 1 AND 4),
  published_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE(handle,source_url)
);
CREATE INDEX IF NOT EXISTS posts_newest ON posts(published_at DESC,id DESC);
