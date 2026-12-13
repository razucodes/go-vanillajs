-- Passkeys (WebAuthn credentials), one row per credential
CREATE SEQUENCE IF NOT EXISTS passkeys_id_seq;

CREATE TABLE IF NOT EXISTS "public"."passkeys" (
    "id" int4 NOT NULL DEFAULT nextval('passkeys_id_seq'::regclass),
    "user_id" int4,
    "keys" text,
    PRIMARY KEY ("id")
);
