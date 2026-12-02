-- +goose up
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

-- +goose down
DROP TABLE assignment;
