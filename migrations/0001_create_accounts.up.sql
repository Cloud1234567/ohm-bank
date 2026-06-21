CREATE TABLE accounts (
      id      TEXT   PRIMARY KEY,
      owner   TEXT   NOT NULL,
      balance BIGINT NOT NULL DEFAULT 0 CHECK (balance >= 0)
);