CREATE SCHEMA IF NOT EXISTS nicknames;

CREATE TABLE nicknames.nicknames (
    id       SERIAL PRIMARY KEY,
    nickname VARCHAR(255) NOT NULL
);

INSERT INTO nicknames.nicknames (nickname) VALUES
    ('Jimo'),
    ('Elo'),
    ('Gracie'),
    ('Tux'),
    ('Ada-bear');
