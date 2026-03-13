 CREATE TABLE endpoints (
      id SERIAL PRIMARY KEY,
      name TEXT NOT NULL,
	  url   TEXT NOT NULL,
	  user_id   INTEGER,
	  created_at TIMESTAMPTZ DEFAULT NOW(),
	  is_active BOOLEAN DEFAULT true
  );
 CREATE TABLE events (
      id SERIAL PRIMARY KEY,
	  type       TEXT,
	  endpoint_id INTEGER REFERENCES endpoints(id),
	  payload    TEXT,
	  status     TEXT,
	  created_at  TIMESTAMPTZ DEFAULT NOW()
  );
 CREATE TABLE delivery_attempts  (
      id SERIAL PRIMARY KEY,
      event_id       INTEGER REFERENCES events(id),
	  status        TEXT,
	  response_code  INTEGER,
	  attempt_number INTEGER,
	  next_retry_at   TIMESTAMPTZ,
	  created_at     TIMESTAMPTZ DEFAULT NOW()
  );
