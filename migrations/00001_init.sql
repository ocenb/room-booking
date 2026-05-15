-- +goose Up
-- +goose StatementBegin
CREATE TABLE users (
    id UUID PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
		role VARCHAR(50) NOT NULL DEFAULT 'user' CHECK (role IN ('user', 'admin')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE sessions (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE rooms (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    capacity INT CHECK (capacity > 0 AND capacity <= 100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE schedules (
    id UUID PRIMARY KEY,
    room_id UUID UNIQUE NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    days_of_week INT[] NOT NULL CHECK (array_length(days_of_week, 1) > 0 AND array_length(days_of_week, 1) <= 7 AND days_of_week <@ ARRAY[1,2,3,4,5,6,7]),
    start_time TIME NOT NULL,
    end_time TIME NOT NULL CHECK (start_time < end_time)
);

CREATE TABLE slots (
    id UUID PRIMARY KEY,
    room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    start_at TIMESTAMPTZ NOT NULL,
    end_at TIMESTAMPTZ NOT NULL,
    UNIQUE(room_id, start_at),
    CHECK (start_at < end_at),
    CHECK (end_at = start_at + INTERVAL '30 minutes')
);

CREATE TABLE bookings (
    id UUID PRIMARY KEY,
    slot_id UUID NOT NULL REFERENCES slots(id) ON DELETE RESTRICT,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
		status VARCHAR(50) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'cancelled')),
    conference_link TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_bookings_unique_active_slot ON bookings (slot_id) WHERE status = 'active';
CREATE INDEX idx_bookings_user_id ON bookings(user_id);
CREATE INDEX idx_bookings_created_at ON bookings (created_at DESC);

INSERT INTO users (id, email, password_hash, role) VALUES ('019d2065-5f86-7a96-8e07-c546f07c8564', 'dummyuser@gmail.com', '$2a$12$TPlGiJWxSuLDpYQPfVHDLOCt77qgG3oTHuRvXRjIh33QTRmyAxO2u', 'user') ON CONFLICT DO NOTHING;
INSERT INTO users (id, email, password_hash, role) VALUES ('019d2065-aae5-70c8-907c-5d5689cb6ad6', 'dummyadmin@gmail.com', '$2a$12$TPlGiJWxSuLDpYQPfVHDLOCt77qgG3oTHuRvXRjIh33QTRmyAxO2u', 'admin') ON CONFLICT DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS bookings;
DROP TABLE IF EXISTS slots;
DROP TABLE IF EXISTS schedules;
DROP TABLE IF EXISTS rooms;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS users;
-- +goose StatementEnd
