CREATE TABLE users (
    id   SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL
);

INSERT INTO users (name) VALUES
    ('Ada Lovelace'),
    ('Grace Hopper'),
    ('Linus Torvalds');
