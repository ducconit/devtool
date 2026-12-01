package service

import (
	"slices"
	"testing"
)

func TestSplitSQLStatements(t *testing.T) {
	script := `
-- header comment; ignored
CREATE TABLE users (id INT PRIMARY KEY, bio TEXT);
/* block ; comment */
INSERT INTO users (id, bio) VALUES (1, 'hello; world ''test''');
DO $$ BEGIN RAISE NOTICE 'keep;inside;dollar'; END $$;
SELECT * FROM users WHERE bio != 'a;b';
`
	got := splitSQLStatements(script)
	if len(got) != 4 {
		t.Fatalf("expected 4 statements, got %d: %#v", len(got), got)
	}
	wantPrefixes := []string{
		"-- header comment; ignored\nCREATE TABLE users",
		"/* block ; comment */\nINSERT INTO users",
		"DO $$ BEGIN",
		"SELECT * FROM users",
	}
	for i, prefix := range wantPrefixes {
		if len(got[i]) < len(prefix) || got[i][:len(prefix)] != prefix {
			t.Fatalf("stmt[%d] = %q, want prefix %q", i, got[i], prefix)
		}
	}
}

func TestIsReadOnlySQL(t *testing.T) {
	allowed := []string{
		"SELECT * FROM users;",
		"-- comment\nSELECT 1; SHOW TABLES;",
		"/* c */ WITH active AS (SELECT * FROM users) SELECT * FROM active;",
		"PRAGMA table_info('users')",
		"EXPLAIN SELECT * FROM orders",
	}
	for _, q := range allowed {
		if !isReadOnlySQL(q) {
			t.Fatalf("expected read-only query allowed: %q", q)
		}
	}

	blocked := []string{
		"",
		"INSERT INTO users VALUES (1)",
		"SELECT 1; DELETE FROM users;",
		"UPDATE users SET name='x'",
		"DROP TABLE users",
		"WITH del AS ( DELETE FROM users RETURNING * ) SELECT * FROM del",
	}
	for _, q := range blocked {
		if isReadOnlySQL(q) {
			t.Fatalf("expected mutating query blocked: %q", q)
		}
	}
	_ = slices.Equal([]string{}, []string{})
}
