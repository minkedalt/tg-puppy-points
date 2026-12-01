CREATE TABLE assignment (
    source_tg_id    INTEGER NOT NULL,
    target_tg_id    INTEGER NOT NULL,
    value           INTEGER NOT NULL,
    CONSTRAINT not_self_tax CHECK (initiator != target),
    CONSTRAINT value_not_zero CHECK (value != 0)
);

