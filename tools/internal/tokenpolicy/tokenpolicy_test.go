package tokenpolicy_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/COPUR/EV_PNC_docs/tools/internal/tokenpolicy"
)

func TestValidateLiveMatrixCSV(t *testing.T) {
	csvPath := filepath.Join("..", "..", "..", "docs", "compliance", "plt-19-token-policy-matrix.csv")
	rows, err := tokenpolicy.LoadAndValidateCSV(csvPath)
	if err != nil {
		t.Fatalf("live matrix CSV failed validation: %v", err)
	}
	if len(rows) != 4 {
		t.Fatalf("expected 4 token types, got %d", len(rows))
	}

	expected := map[string]struct {
		whitelist   string
		messageCode string
	}{
		"RFID":        {whitelist: "ALLOWED_OFFLINE", messageCode: "POLICY_BLOCK_RFID"},
		"APP_USER":    {whitelist: "NEVER", messageCode: "POLICY_BLOCK_APP_USER"},
		"AD_HOC_USER": {whitelist: "NEVER", messageCode: "POLICY_BLOCK_AD_HOC"},
		"EMAID":       {whitelist: "ALLOWED", messageCode: "POLICY_BLOCK_EMAID"},
	}

	for _, row := range rows {
		exp, ok := expected[row.TokenType]
		if !ok {
			t.Errorf("unexpected token type %q", row.TokenType)
			continue
		}
		if row.Whitelist != exp.whitelist {
			t.Errorf("%s: whitelist=%q, want %q", row.TokenType, row.Whitelist, exp.whitelist)
		}
		if row.Authorizer == "" || row.PolicyCheckPoint == "" || row.OfflineBehaviour == "" {
			t.Errorf("%s: required policy fields must be non-empty", row.TokenType)
		}
		if row.DriverMessageCode != exp.messageCode {
			t.Errorf("%s: message_code=%q, want %q", row.TokenType, row.DriverMessageCode, exp.messageCode)
		}
		if len(row.DriverMessage) < 20 {
			t.Errorf("%s: driver_message too short: %q", row.TokenType, row.DriverMessage)
		}
		if strings.Contains(strings.ToLower(row.DriverMessage), "stack") || strings.Contains(row.DriverMessage, "secret") {
			t.Errorf("%s: driver_message must not leak internals: %q", row.TokenType, row.DriverMessage)
		}
	}
}

func TestValidateLiveSpecDocument(t *testing.T) {
	specPath := filepath.Join("..", "..", "..", "docs", "compliance", "plt-19-token-type-policy-matrix.md")
	if err := tokenpolicy.ValidateSpecMarkdown(specPath); err != nil {
		t.Fatalf("live spec markdown failed validation: %v", err)
	}
}

func TestRejectsInvalidCSVFailClosed(t *testing.T) {
	cases := []struct {
		name    string
		content string
		wantErr string
	}{
		{
			name:    "missing_header",
			content: "bad,header\n",
			wantErr: "missing required column",
		},
		{
			name: "invalid_whitelist",
			content: "token_type,whitelist,authorizer,policy_check_point,offline_behaviour,driver_message_code,driver_message\n" +
				"RFID,BOGUS,eMSP,eMSP API,Allow cached,POLICY_BLOCK_RFID,Charging cannot start due to card policy. Contact support.\n",
			wantErr: "invalid whitelist",
		},
		{
			name: "missing_token_type",
			content: "token_type,whitelist,authorizer,policy_check_point,offline_behaviour,driver_message_code,driver_message\n" +
				"RFID,ALLOWED_OFFLINE,eMSP,eMSP API,Allow cached,POLICY_BLOCK_RFID,Charging cannot start due to card policy. Contact support.\n",
			wantErr: "missing required token type",
		},
		{
			name: "duplicate_token_type",
			content: "token_type,whitelist,authorizer,policy_check_point,offline_behaviour,driver_message_code,driver_message\n" +
				"RFID,ALLOWED_OFFLINE,eMSP,eMSP API,Allow cached,POLICY_BLOCK_RFID,Charging cannot start due to card policy. Contact support.\n" +
				"RFID,ALLOWED_OFFLINE,eMSP,eMSP API,Allow cached,POLICY_BLOCK_RFID,Charging cannot start due to card policy. Contact support.\n",
			wantErr: "duplicate token_type",
		},
		{
			name: "empty_offline_behaviour",
			content: "token_type,whitelist,authorizer,policy_check_point,offline_behaviour,driver_message_code,driver_message\n" +
				"RFID,ALLOWED_OFFLINE,eMSP,eMSP API,,POLICY_BLOCK_RFID,Charging cannot start due to card policy. Contact support.\n",
			wantErr: "offline_behaviour must not be empty",
		},
		{
			name: "unknown_token_type",
			content: "token_type,whitelist,authorizer,policy_check_point,offline_behaviour,driver_message_code,driver_message\n" +
				"OTHER,NEVER,eMSP,eMSP API,Reject,POLICY_BLOCK_OTHER,Charging cannot start due to policy. Contact support.\n",
			wantErr: "unknown token_type",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), tc.name+".csv")
			if err := os.WriteFile(p, []byte(tc.content), 0o600); err != nil {
				t.Fatalf("write fixture: %v", err)
			}
			_, err := tokenpolicy.LoadAndValidateCSV(p)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error %q does not contain %q", err.Error(), tc.wantErr)
			}
		})
	}
}

func TestValidateSpecMarkdownRejectsMissingSections(t *testing.T) {
	p := filepath.Join(t.TempDir(), "incomplete.md")
	if err := os.WriteFile(p, []byte("# Incomplete\nOnly RFID mentioned.\n"), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	if err := tokenpolicy.ValidateSpecMarkdown(p); err == nil {
		t.Fatal("expected error for incomplete spec markdown, got nil")
	}
}
