-- Initial database schema for Stackwise
-- This creates the core tables for forms, choices, responses, and response_choices

-- Enable UUID extension for future use
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Forms table - stores ranking forms
CREATE TABLE forms (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    top_x INTEGER DEFAULT 0,
    active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

-- Add index on forms
CREATE INDEX idx_forms_active ON forms (active);
CREATE INDEX idx_forms_created_at ON forms (created_at);
CREATE INDEX idx_forms_deleted_at ON forms (deleted_at);

-- Choices table - stores individual choices for forms
CREATE TABLE choices (
    id SERIAL PRIMARY KEY,
    form_id INTEGER NOT NULL REFERENCES forms(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    "group" VARCHAR(100),
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Add indexes on choices
CREATE INDEX idx_choices_form_id ON choices (form_id);
CREATE INDEX idx_choices_group ON choices ("group");
CREATE INDEX idx_choices_name ON choices (name);

-- Responses table - stores user responses to forms
CREATE TABLE responses (
    id SERIAL PRIMARY KEY,
    form_id INTEGER NOT NULL REFERENCES forms(id) ON DELETE CASCADE,
    user_id VARCHAR(100),
    free_text TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Add indexes on responses
CREATE INDEX idx_responses_form_id ON responses (form_id);
CREATE INDEX idx_responses_user_id ON responses (user_id);
CREATE INDEX idx_responses_created_at ON responses (created_at);

-- Response choices table - stores ranked choices in responses
CREATE TABLE response_choices (
    id SERIAL PRIMARY KEY,
    response_id INTEGER NOT NULL REFERENCES responses(id) ON DELETE CASCADE,
    choice_id INTEGER NOT NULL REFERENCES choices(id) ON DELETE CASCADE,
    rank INTEGER NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    -- Ensure unique rank per response
    UNIQUE(response_id, rank),
    -- Ensure unique choice per response
    UNIQUE(response_id, choice_id)
);

-- Add indexes on response_choices
CREATE INDEX idx_response_choices_response_id ON response_choices (response_id);
CREATE INDEX idx_response_choices_choice_id ON response_choices (choice_id);
CREATE INDEX idx_response_choices_rank ON response_choices (rank);

-- Create updated_at trigger function
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Add updated_at triggers
CREATE TRIGGER update_forms_updated_at
    BEFORE UPDATE ON forms
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_choices_updated_at
    BEFORE UPDATE ON choices
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_responses_updated_at
    BEFORE UPDATE ON responses
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Insert sample data for testing (optional)
INSERT INTO forms (title, description, top_x, active) VALUES
(
    'Favorite Programming Languages',
    'Rank your favorite programming languages in order of preference',
    5,
    true
);

INSERT INTO choices (form_id, name, "group", description) VALUES
(1, 'Python', 'High-Level', 'Easy to learn and powerful for data science'),
(1, 'JavaScript', 'Web', 'Essential for web development'),
(1, 'Go', 'Systems', 'Fast compilation and great for backend services'),
(1, 'Rust', 'Systems', 'Memory safety without garbage collection'),
(1, 'Java', 'Enterprise', 'Popular for large-scale applications'),
(1, 'TypeScript', 'Web', 'JavaScript with static typing'),
(1, 'C++', 'Systems', 'High performance applications'),
(1, 'Swift', 'Mobile', 'iOS and macOS development');

-- Note: Views removed to avoid conflicts with GORM AutoMigrate
-- These can be recreated after initial migration if needed

-- Add comments to tables
COMMENT ON TABLE forms IS 'Stores ranking forms with their configuration';
COMMENT ON TABLE choices IS 'Stores individual choices that can be ranked in forms';
COMMENT ON TABLE responses IS 'Stores user responses/submissions to forms';
COMMENT ON TABLE response_choices IS 'Stores the ranked choices for each response';

COMMENT ON COLUMN forms.top_x IS 'Limits users to rank only their top X choices (0 = no limit)';
COMMENT ON COLUMN choices."group" IS 'Optional grouping for organizing choices';
COMMENT ON COLUMN responses.user_id IS 'Identifier for the user (can be session ID or actual user ID)';
COMMENT ON COLUMN response_choices.rank IS 'Rank position (1 = highest rank)';
