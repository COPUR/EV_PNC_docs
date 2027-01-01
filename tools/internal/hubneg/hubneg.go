package hubneg

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const requiredAccusationAuditPhrase = "a turkish start-up with almost no cpos on your hub"

var (
	emailRe           = regexp.MustCompile(`(?i)\b[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}\b`)
	calibratedLineRe  = regexp.MustCompile(`(?i)\b(how|what)\b[^?]{8,}\?`)
	numberedItemRe    = regexp.MustCompile(`^\s*\d+\.\s+\S`)
	headingRe         = regexp.MustCompile(`^\s*(#{1,6})\s+(.+?)\s*$`)
	preciseNumberRe   = regexp.MustCompile(`\b\d{2,6}\.\d{2}\b`)
	termMonthsRe      = regexp.MustCompile(`(?i)\b(?:term|commitment|lock-in|contract|minimum)\b[^\n.;]{0,45}?\b(\d{1,3})\s*[- ]?months?\b`)
	k6CurrencyLeakRe  = regexp.MustCompile(`(?i)\bk6(?:\s+(?:cap|ceiling|limit|budget|total))?\s*(?:is|=|:|<=|≤)\s*(?:eur|€|\$|usd|try|tl)\s*[0-9]`)
	currencyNearK6Re  = regexp.MustCompile(`(?i)(?:actual|real|confidential)\s+k6[^\n.]{0,40}(?:eur|€)\s*[0-9]`)
)

// Result summarizes validation of the PLT-28 Hubject & GIREVE negotiation one-sheet.
type Result struct {
	HasAckermanLadder       bool
	HasPreciseFinalNumber   bool
	PreciseFinalSample      string
	HasK6RedactionGuard     bool
	HasPilotReference       bool
	HasPnCVolume            bool
	HasKVKKClause           bool
	HasTermMax12Months      bool
	HasAccusationAudit      bool
	CalibratedQuestionCount int
	HubjectBlackSwanCount   int
	GireveBlackSwanCount    int
	HasHumanMeetingRule     bool
	Errors                  []string
}

// ValidateFile validates a Hubject & GIREVE negotiation one-sheet Markdown file on disk.
func ValidateFile(path string) (*Result, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Validate(f)
}

// Validate checks a Hubject & GIREVE negotiation one-sheet Markdown stream fail-closed.
func Validate(r io.Reader) (*Result, error) {
	rawBytes, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	raw := string(rawBytes)
	if strings.TrimSpace(raw) == "" {
		return nil, fmt.Errorf("empty hub negotiation markdown")
	}

	res := &Result{}
	lower := strings.ToLower(raw)

	// 1. Public-repository K6 redaction guard & zero concrete K6 EUR leak.
	if (strings.Contains(lower, "public repository note") || strings.Contains(lower, "genel depo notu")) &&
		(strings.Contains(lower, "never publishes") || strings.Contains(lower, "not published") || strings.Contains(lower, "omitted") || strings.Contains(lower, "off-repo")) &&
		(strings.Contains(lower, "private working file") || strings.Contains(lower, "private files")) {
		res.HasK6RedactionGuard = true
	}
	if !res.HasK6RedactionGuard {
		res.Errors = append(res.Errors, "missing public-repository K6 redaction guard stating the actual K6 ceiling stays in private working files")
	}
	if k6CurrencyLeakRe.MatchString(raw) || currencyNearK6Re.MatchString(raw) {
		res.Errors = append(res.Errors, "leaked confidential K6 currency ceiling amount in public repository document")
	}

	// 2. Targets (Hubject + GIREVE) and Ackerman ladder (65% / 85% / 95% / 100%) toward K6 ceiling.
	hasHubjectTarget := strings.Contains(lower, "hubject") && (strings.Contains(lower, "oicp") || strings.Contains(lower, "k1-h"))
	hasGireveTarget := strings.Contains(lower, "gireve") && strings.Contains(lower, "pncp")
	hasAckermanSteps := strings.Contains(lower, "ackerman") &&
		strings.Contains(lower, "65%") &&
		strings.Contains(lower, "85%") &&
		strings.Contains(lower, "95%") &&
		strings.Contains(lower, "100%") &&
		strings.Contains(lower, "k6")
	if hasHubjectTarget && hasGireveTarget && hasAckermanSteps {
		res.HasAckermanLadder = true
	} else {
		res.Errors = append(res.Errors, "missing Hubject/GIREVE targets or complete Ackerman ladder (65% / 85% / 95% / 100%) toward K6 ceiling")
	}

	// 3. Precise non-round final number at the 100% Ackerman step.
	for _, numStr := range preciseNumberRe.FindAllString(raw, -1) {
		if isPreciseNonRoundDecimal(numStr) {
			res.HasPreciseFinalNumber = true
			res.PreciseFinalSample = numStr
			break
		}
	}
	if !res.HasPreciseFinalNumber {
		res.Errors = append(res.Errors, "missing precise non-round final number (non-.00 decimal) at the 100% Ackerman ceiling step")
	}

	// 4. Four mandatory non-cash terms to trade: pilot reference, Plug&Charge volume, KVKK clause, term <= 12 months.
	res.HasPilotReference = strings.Contains(lower, "pilot reference")
	if !res.HasPilotReference {
		res.Errors = append(res.Errors, "missing non-cash trade term: pilot reference")
	}

	res.HasPnCVolume = strings.Contains(lower, "plug&charge volume") ||
		(strings.Contains(lower, "plug&charge") && strings.Contains(lower, "session volume"))
	if !res.HasPnCVolume {
		res.Errors = append(res.Errors, "missing non-cash trade term: Plug&Charge volume")
	}

	res.HasKVKKClause = strings.Contains(lower, "kvkk")
	if !res.HasKVKKClause {
		res.Errors = append(res.Errors, "missing non-cash trade term: KVKK clause")
	}

	res.HasTermMax12Months = strings.Contains(lower, "<= 12 months") ||
		strings.Contains(lower, "<= 12-month") ||
		strings.Contains(lower, "≤ 12 months") ||
		strings.Contains(lower, "≤ 12-month") ||
		strings.Contains(lower, "12-month") ||
		strings.Contains(lower, "12 months maximum")
	if !res.HasTermMax12Months {
		res.Errors = append(res.Errors, "missing non-cash trade term: contract term <= 12 months")
	}

	// Fail closed if any affirmative contract term commitment exceeds 12 months.
	for _, line := range strings.Split(raw, "\n") {
		for _, m := range termMonthsRe.FindAllStringSubmatchIndex(line, -1) {
			prefix := strings.ToLower(line[:m[0]])
			if strings.Contains(prefix, "no ") || strings.Contains(prefix, "zero ") || strings.Contains(prefix, "never ") || strings.Contains(prefix, "reject") {
				continue
			}
			months, convErr := strconv.Atoi(line[m[2]:m[3]])
			if convErr == nil && months > 12 {
				res.Errors = append(res.Errors, fmt.Sprintf("contract term exceeds 12 months (%d months found)", months))
			}
		}
	}

	// 5. Accusation-audit line.
	if strings.Contains(lower, "accusation audit") && strings.Contains(lower, requiredAccusationAuditPhrase) {
		res.HasAccusationAudit = true
	} else {
		res.Errors = append(res.Errors, "missing accusation audit addressing \"a Turkish start-up with almost no CPOs on your hub\"")
	}

	// 6. Human-led meeting rule.
	if strings.Contains(lower, "human runs the meetings") || strings.Contains(lower, "humans run the meetings") {
		res.HasHumanMeetingRule = true
	} else {
		res.Errors = append(res.Errors, "missing explicit governance rule that human runs the meetings")
	}

	// 7. Scan lines for calibrated questions, per-hub black swans, and private email leaks.
	section := ""
	scanner := bufio.NewScanner(strings.NewReader(raw))
	for scanner.Scan() {
		line := scanner.Text()
		if emailRe.MatchString(line) || strings.Contains(strings.ToLower(line), "mailto:") {
			res.Errors = append(res.Errors, "public negotiation document must not contain e-mail addresses or mailto links")
		}
		if hm := headingRe.FindStringSubmatch(line); len(hm) == 3 {
			hLower := strings.ToLower(hm[2])
			switch {
			case strings.Contains(hLower, "hubject") && strings.Contains(hLower, "black swan"):
				section = "hubject_bs"
			case strings.Contains(hLower, "gireve") && strings.Contains(hLower, "black swan"):
				section = "gireve_bs"
			default:
				if len(hm[1]) <= 3 {
					section = ""
				}
			}
			continue
		}
		if calibratedLineRe.MatchString(line) {
			res.CalibratedQuestionCount++
		}
		if numberedItemRe.MatchString(line) {
			switch section {
			case "hubject_bs":
				res.HubjectBlackSwanCount++
			case "gireve_bs":
				res.GireveBlackSwanCount++
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if res.CalibratedQuestionCount < 4 {
		res.Errors = append(res.Errors, fmt.Sprintf("expected at least 4 open-ended How/What calibrated questions, found %d", res.CalibratedQuestionCount))
	}
	if res.HubjectBlackSwanCount < 3 {
		res.Errors = append(res.Errors, fmt.Sprintf("expected at least 3 Hubject black swans, found %d", res.HubjectBlackSwanCount))
	}
	if res.GireveBlackSwanCount < 3 {
		res.Errors = append(res.Errors, fmt.Sprintf("expected at least 3 GIREVE black swans, found %d", res.GireveBlackSwanCount))
	}

	return res, nil
}

func isPreciseNonRoundDecimal(numStr string) bool {
	parts := strings.Split(numStr, ".")
	if len(parts) != 2 {
		return false
	}
	frac := parts[1]
	if frac == "00" || frac == "50" {
		return false
	}
	whole, err := strconv.Atoi(parts[0])
	if err != nil || whole <= 0 {
		return false
	}
	return whole%10 != 0
}
