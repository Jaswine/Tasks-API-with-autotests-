
-- Create tasks table
CREATE TABLE IF NOT EXISTS tasks (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    done BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Insert initial data
INSERT INTO tasks (title, done) VALUES
    ('Refactor the authentication middleware', false),
    ('Fix memory leak in the data processing service', false),
    ('Update README with deployment instructions', true),
    ('Code review for the new UI components', false),
    ('Optimize SQL queries for the analytics dashboard', false),
    ('Write unit tests for the payment gateway', false),
    ('Research OpenAI API integration', false),
    ('Debug the production crash in the logging module', true),
    ('Sync with the product team about Q3 goals', false),
    ('Upgrade React to the latest stable version', false),
    ('Implement OAuth2 social login', false),
    ('Set up CI/CD pipeline for the staging environment', true),
    ('Clean up deprecated API endpoints', false),
    ('Dockerize the microservices architecture', false),
    ('Attend the weekly sprint planning meeting', true),
    ('Configure Prometheus for system monitoring', false),
    ('Fix CSS grid alignment on the mobile view', false),
    ('Read 2 chapters of "Clean Architecture"', false),
    ('Automate database backups', false),
    ('Resolve merge conflicts in the main branch', true);