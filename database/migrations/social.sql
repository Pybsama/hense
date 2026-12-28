ALTER TABLE users ADD COLUMN handle text UNIQUE, ADD COLUMN bio text NOT NULL DEFAULT '', ADD COLUMN avatar text NOT NULL DEFAULT '', ADD COLUMN identity uuid UNIQUE DEFAULT gen_random_uuid(), ADD COLUMN revision uuid DEFAULT gen_random_uuid();
CREATE TABLE passkeys(id text PRIMARY KEY,account uuid UNIQUE REFERENCES users(identity) ON DELETE CASCADE, credential jsonb NOT NULL);
CREATE TABLE challenges(session_id text PRIMARY KEY, purpose text NOT NULL, payload jsonb NOT NULL,expires timestamptz NOT NULL DEFAULT now()+interval '5 minutes');
CREATE TABLE codes(email text PRIMARY KEY,session_id text NOT NULL, digest text NOT NULL, purpose text NOT NULL, attempts integer DEFAULT 0,issued timestamptz NOT NULL DEFAULT now());
CREATE TABLE media(id uuid PRIMARY KEY DEFAULT gen_random_uuid(),owner uuid REFERENCES users(identity), ext text NOT NULL,created timestamptz DEFAULT now());
ALTER TABLE posts ADD COLUMN owner uuid REFERENCES users(identity), ADD COLUMN media_id text NOT NULL DEFAULT '', ADD COLUMN alt text NOT NULL DEFAULT '', ADD COLUMN models jsonb DEFAULT '[]';
CREATE TABLE previews(id uuid PRIMARY KEY DEFAULT gen_random_uuid(),owner uuid REFERENCES users(identity),url text NOT NULL,messages jsonb NOT NULL,created timestamptz DEFAULT now());
