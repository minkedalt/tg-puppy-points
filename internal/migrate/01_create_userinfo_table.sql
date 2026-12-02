-- +goose up
CREATE TABLE userinfo (
    tg_id integer PRIMARY KEY,
    tg_first_name varchar(64) NOT NULL,
    tg_last_name varchar(64),
    tg_username varchar(32)
);

-- +goose down
DROP TABLE userinfo;
