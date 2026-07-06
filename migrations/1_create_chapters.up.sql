-- Create "chapters" table
CREATE TABLE "chapters" (
  "id" uuid NOT NULL,
  "content" jsonb NOT NULL DEFAULT '{}',
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id")
);
