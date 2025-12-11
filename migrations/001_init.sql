CREATE TABLE IF NOT EXISTS works (
    id   TEXT PRIMARY KEY,
    student_id  TEXT NOT NULL,
    assignment_id TEXT NOT NULL,
    file_id TEXT NOT NULL,
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS reports (
    id                TEXT PRIMARY KEY,
    work_id           TEXT NOT NULL,
    is_plagiarized    BOOLEAN NOT NULL DEFAULT FALSE,
    status            TEXT NOT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_report_work
        FOREIGN KEY (work_id)
        REFERENCES works(id)
        ON DELETE CASCADE
);
