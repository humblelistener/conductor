CREATE DATABASE conductor;
CREATE USER conductor WITH PASSWORD 'conductor';
GRANT ALL PRIVILEGES ON DATABASE conductor TO conductor;
GRANT ALL PRIVILEGES ON SCHEMA public TO conductor;
ALTER DATABASE conductor OWNER TO conductor;
