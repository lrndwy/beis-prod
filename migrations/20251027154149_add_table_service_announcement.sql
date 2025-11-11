CREATE TABLE service_announcement (
    id SERIAL PRIMARY KEY,
    content TEXT NOT NULL,
    pdf_file TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
