CREATE TABLE execution_control (
 singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
 paused boolean NOT NULL DEFAULT false,
 version bigint NOT NULL DEFAULT 0 CHECK (version >= 0),
 updated_at timestamptz NOT NULL DEFAULT now()
);
INSERT INTO execution_control(singleton) VALUES(true);
CREATE TABLE execution_control_audit (
 version bigint PRIMARY KEY CHECK(version > 0),
 paused boolean NOT NULL,
 actor_role text NOT NULL CHECK(actor_role IN ('operator','approver')),
 created_at timestamptz NOT NULL DEFAULT now()
);
