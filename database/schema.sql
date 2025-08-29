-- GridGuard PostgreSQL Schema
-- Fully normalized for optimal performance and native SQL control

-- Enable UUID extension for generating IDs
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Users table
CREATE TABLE users (
    uid VARCHAR(128) PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    display_name VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- User preferences (normalized)
CREATE TABLE user_preferences (
    user_id VARCHAR(128) PRIMARY KEY REFERENCES users(uid) ON DELETE CASCADE,
    notifications_enabled BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- User push tokens (normalized)
CREATE TABLE user_push_tokens (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id VARCHAR(128) NOT NULL REFERENCES users(uid) ON DELETE CASCADE,
    token VARCHAR(512) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(user_id, token)
);

-- Devices table
CREATE TABLE devices (
    device_id VARCHAR(128) PRIMARY KEY,
    owner_id VARCHAR(128) REFERENCES users(uid) ON DELETE SET NULL,
    is_new BOOLEAN NOT NULL DEFAULT true,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    last_updated TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    current_status VARCHAR(50) NOT NULL DEFAULT 'off',
    last_signal_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    voltage DECIMAL(10,3),
    CHECK (current_status IN ('on', 'off'))
);

-- Device locations (normalized)
CREATE TABLE device_locations (
    device_id VARCHAR(128) PRIMARY KEY REFERENCES devices(device_id) ON DELETE CASCADE,
    address TEXT,
    latitude DECIMAL(10,8),
    longitude DECIMAL(11,8),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Device users relationship (many-to-many)
CREATE TABLE device_users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    device_id VARCHAR(128) NOT NULL REFERENCES devices(device_id) ON DELETE CASCADE,
    user_id VARCHAR(128) NOT NULL REFERENCES users(uid) ON DELETE CASCADE,
    custom_name VARCHAR(255),
    icon VARCHAR(255),
    role VARCHAR(50) NOT NULL DEFAULT 'viewer',
    added_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(device_id, user_id),
    CHECK (role IN ('owner', 'admin', 'viewer'))
);

-- Power events
CREATE TABLE power_events (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    device_id VARCHAR(128) NOT NULL REFERENCES devices(device_id) ON DELETE CASCADE,
    event_type VARCHAR(50) NOT NULL,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    voltage DECIMAL(10,3),
    duration_minutes DECIMAL(10,2),
    CHECK (event_type IN ('on', 'off', 'outage_start', 'outage_end'))
);

-- Device stats (flattened)
CREATE TABLE device_stats (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    device_id VARCHAR(128) NOT NULL REFERENCES devices(device_id) ON DELETE CASCADE,
    period VARCHAR(20) NOT NULL,
    date DATE NOT NULL,
    total_outage_minutes INTEGER NOT NULL DEFAULT 0,
    total_outages INTEGER NOT NULL DEFAULT 0,
    longest_outage_minutes INTEGER NOT NULL DEFAULT 0,
    average_restoration_minutes INTEGER NOT NULL DEFAULT 0,
    on_time_minutes INTEGER NOT NULL DEFAULT 0,
    off_time_minutes INTEGER NOT NULL DEFAULT 0,
    last_updated TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(device_id, period, date),
    CHECK (period IN ('daily', 'weekly', 'monthly', 'yearly'))
);

-- User badges
CREATE TABLE user_badges (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id VARCHAR(128) NOT NULL REFERENCES users(uid) ON DELETE CASCADE,
    device_id VARCHAR(128) NOT NULL REFERENCES devices(device_id) ON DELETE CASCADE,
    badge_type VARCHAR(100) NOT NULL,
    earned_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    metadata_value DECIMAL(10,3),
    metadata_streak INTEGER
);

-- Notifications
CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id VARCHAR(128) NOT NULL REFERENCES users(uid) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    body TEXT NOT NULL,
    is_read BOOLEAN NOT NULL DEFAULT false,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Indexes for performance
CREATE INDEX idx_devices_owner_id ON devices(owner_id);
CREATE INDEX idx_devices_status ON devices(current_status);
CREATE INDEX idx_devices_last_signal ON devices(last_signal_at);

CREATE INDEX idx_device_users_device_id ON device_users(device_id);
CREATE INDEX idx_device_users_user_id ON device_users(user_id);

CREATE INDEX idx_power_events_device_id ON power_events(device_id);
CREATE INDEX idx_power_events_timestamp ON power_events(timestamp);
CREATE INDEX idx_power_events_type ON power_events(event_type);

CREATE INDEX idx_device_stats_device_id ON device_stats(device_id);
CREATE INDEX idx_device_stats_period_date ON device_stats(period, date);

CREATE INDEX idx_user_badges_user_id ON user_badges(user_id);
CREATE INDEX idx_user_badges_device_id ON user_badges(device_id);
CREATE INDEX idx_user_badges_type ON user_badges(badge_type);

CREATE INDEX idx_notifications_user_id ON notifications(user_id);
CREATE INDEX idx_notifications_timestamp ON notifications(timestamp);
CREATE INDEX idx_notifications_unread ON notifications(user_id, is_read) WHERE is_read = false;

CREATE INDEX idx_user_push_tokens_user_id ON user_push_tokens(user_id);

-- Updated at triggers
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_user_preferences_updated_at BEFORE UPDATE ON user_preferences
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_devices_updated_at BEFORE UPDATE ON devices
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_device_locations_updated_at BEFORE UPDATE ON device_locations
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
