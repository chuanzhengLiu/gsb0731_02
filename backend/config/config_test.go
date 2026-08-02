package config

import "testing"

func TestBuildMySQLDSNFromParts(t *testing.T) {
	cfg := Config{
		MySQLHost:     "mysql",
		MySQLPort:     "3306",
		MySQLUser:     "succucare",
		MySQLPassword: "p@ss:w0rd",
		MySQLDatabase: "succucare",
	}
	cfg.buildMySQLDSN()

	want := "succucare:p@ss:w0rd@tcp(mysql:3306)/succucare?parseTime=true&charset=utf8mb4"
	if cfg.MySQLDSN != want {
		t.Fatalf("unexpected dsn: %q", cfg.MySQLDSN)
	}
}

func TestBuildMySQLDSNKeepsExplicitValue(t *testing.T) {
	cfg := Config{MySQLDSN: "explicit-dsn", MySQLHost: "mysql"}
	cfg.buildMySQLDSN()
	if cfg.MySQLDSN != "explicit-dsn" {
		t.Fatalf("explicit dsn was overwritten: %q", cfg.MySQLDSN)
	}
}

func TestIsPlaceholder(t *testing.T) {
	blocked := []string{
		"",
		"please-change-this-to-a-long-random-string",
		"PLEASE-CHANGE-THIS-TO-A-LONG-RANDOM-STRING",
		"change-root-password",
		"change-app-password",
		"change-me",
		"change-me-in-production",
		"succucare-dev-secret-change-me",
		"your-app-id",
		"your-app-secret",
		"your-subscribe-template-id",
		"secret",
		"password",
		"root",
		"test",
		"test-secret",
		"please-change",
		"xxx-change-me-yyy",
		"CHANGE-THIS-NOW",
		"  please-change-this-to-a-long-random-string  ",
		"\tchange-root-password\n",
		" change-app-password ",
	}
	for _, v := range blocked {
		if !isPlaceholder(v) {
			t.Errorf("expected %q to be treated as placeholder", v)
		}
	}

	allowed := []string{
		"please-let-me-in",
		"pleasedontguess",
		"change",
		"changed",
		"rooted-in-truth",
		"testing123",
		"supersecret",
		"0123456789abcdef",
		"r00t@p@ss!",
	}
	for _, v := range allowed {
		if isPlaceholder(v) {
			t.Errorf("did not expect %q to be treated as placeholder", v)
		}
	}
}
