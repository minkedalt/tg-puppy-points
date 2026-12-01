DROP TABLE IF EXISTS userinfo;

CREATE TABLE userinfo (
    tg_id integer PRIMARY KEY,
    tg_first_name varchar(64) NOT NULL,
    tg_last_name varchar(64),
    tg_username varchar(32)
);

DROP TABLE IF EXISTS assignment;

CREATE TABLE assignment (
    source_tg_id integer NOT NULL,
    target_tg_id integer NOT NULL,
    source_msg_id integer NOT NULL,
    target_msg_id integer NOT NULL,
    chat_id integer NOT NULL,
    value integer NOT NULL,
    CONSTRAINT not_self_pts CHECK (source_tg_id != target_tg_id),
    CONSTRAINT not_self_msg CHECK (source_msg_id != target_msg_id),
    CONSTRAINT value_not_zero CHECK (value != 0),
    UNIQUE (target_msg_id, source_msg_id)
);

