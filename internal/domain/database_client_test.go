package domain

import (
	"errors"
	"testing"
)

func TestDatabaseConnection_Validate(t *testing.T) {
	validPG := DatabaseConnection{
		Name:     "Local PG",
		Driver:   DBDriverPostgres,
		Host:     "127.0.0.1",
		Port:     5432,
		Username: "devtool",
		Database: "devtool",
	}
	if err := validPG.Validate(); err != nil {
		t.Fatalf("expected valid PG connection to pass: %v", err)
	}

	validMySQLSSH := DatabaseConnection{
		Name:              "Prod Replica",
		Driver:            DBDriverMySQL,
		Host:              "10.0.1.12",
		Port:              3306,
		Username:          "readonly",
		Database:          "app",
		SSHEnabled:        true,
		SSHHost:           "bastion.example.com",
		SSHPort:           22,
		SSHUser:           "ubuntu",
		SSHAuthType:       SSHAuthPrivateKey,
		SSHPrivateKeyPath: "~/.ssh/id_ed25519",
	}
	if err := validMySQLSSH.Validate(); err != nil {
		t.Fatalf("expected valid MySQL+SSH connection to pass: %v", err)
	}

	validSQLite := DatabaseConnection{
		Name:     "Dev SQLite",
		Driver:   DBDriverSQLite,
		FilePath: "/tmp/test.db",
	}
	if err := validSQLite.Validate(); err != nil {
		t.Fatalf("expected valid SQLite connection to pass: %v", err)
	}

	cases := []struct {
		name string
		conn DatabaseConnection
	}{
		{
			name: "empty name",
			conn: DatabaseConnection{Name: "", Driver: DBDriverPostgres, Host: "127.0.0.1", Port: 5432},
		},
		{
			name: "unsupported driver",
			conn: DatabaseConnection{Name: "Oracle", Driver: "oracle", Host: "127.0.0.1", Port: 1521},
		},
		{
			name: "sqlite empty path",
			conn: DatabaseConnection{Name: "SQ", Driver: DBDriverSQLite, FilePath: ""},
		},
		{
			name: "sqlite path traversal",
			conn: DatabaseConnection{Name: "SQ", Driver: DBDriverSQLite, FilePath: "../secret.db"},
		},
		{
			name: "postgres bad port",
			conn: DatabaseConnection{Name: "PG", Driver: DBDriverPostgres, Host: "127.0.0.1", Port: 70000},
		},
		{
			name: "postgres empty host",
			conn: DatabaseConnection{Name: "PG", Driver: DBDriverPostgres, Host: "", Port: 5432},
		},
		{
			name: "ssh missing host",
			conn: DatabaseConnection{
				Name: "PG", Driver: DBDriverPostgres, Host: "127.0.0.1", Port: 5432,
				SSHEnabled: true, SSHPort: 22, SSHUser: "root", SSHAuthType: SSHAuthAgent,
			},
		},
		{
			name: "ssh invalid auth type",
			conn: DatabaseConnection{
				Name: "PG", Driver: DBDriverPostgres, Host: "127.0.0.1", Port: 5432,
				SSHEnabled: true, SSHHost: "10.0.0.1", SSHPort: 22, SSHUser: "root", SSHAuthType: "kerberos",
			},
		},
		{
			name: "ssh key traversal",
			conn: DatabaseConnection{
				Name: "PG", Driver: DBDriverPostgres, Host: "127.0.0.1", Port: 5432,
				SSHEnabled: true, SSHHost: "10.0.0.1", SSHPort: 22, SSHUser: "root",
				SSHAuthType: SSHAuthPrivateKey, SSHPrivateKeyPath: "../../etc/shadow",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.conn.Validate()
			if err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
			if !errors.Is(err, ErrInvalidState) {
				t.Fatalf("expected ErrInvalidState, got %v", err)
			}
		})
	}
}
