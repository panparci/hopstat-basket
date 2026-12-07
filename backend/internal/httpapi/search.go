package httpapi

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"hoopstat/internal/catalog"

	"github.com/jackc/pgx/v5"
)

// Keyword tokens: whitespace-split, trimmed, min 2 runes. Empty → no search.
func searchTokens(q string) []string {
	fields := strings.FieldsFunc(strings.TrimSpace(q), func(r rune) bool {
		return unicode.IsSpace(r) || r == ',' || r == ';' || r == '|'
	})
	out := make([]string, 0, len(fields))
	seen := map[string]bool{}
	for _, f := range fields {
		t := strings.ToLower(strings.TrimSpace(f))
		if len([]rune(t)) < 2 || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
		if len(out) >= 6 {
			break
		}
	}
	return out
}

func likePattern(token string) string {
	esc := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(token)
	return "%" + esc + "%"
}

// GET /api/search?q= — keyword search across matches / teams / profiles.
// SQL stays parameterized; LIMIT caps payload so mobile network stays light.
func (s *Server) search(w http.ResponseWriter, r *http.Request) {
	user := userFrom(r)
	tokens := searchTokens(r.URL.Query().Get("q"))
	if len(tokens) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{
			"q": "", "tokens": []string{},
			"matches": []any{}, "teams": []any{}, "profiles": []any{},
		})
		return
	}

	ctx := r.Context()
	matches, err := s.searchMatches(ctx, user, tokens)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	teams, err := s.searchTeams(ctx, user, tokens)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	profiles, err := s.searchProfiles(ctx, user, tokens)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"q":        strings.Join(tokens, " "),
		"tokens":   tokens,
		"matches":  matches,
		"teams":    teams,
		"profiles": profiles,
	})
}

func (s *Server) searchMatches(ctx context.Context, user map[string]any, tokens []string) ([]map[string]any, error) {
	ident, err := catalog.Ident("matches")
	if err != nil {
		return nil, err
	}
	where, args := keywordWhere(tokens, []string{
		`lower(coalesce(doc->>'name',''))`,
		`lower(coalesce(doc->>'ourTeamName',''))`,
		`lower(coalesce(doc->>'theirTeamName',''))`,
		`lower(coalesce(doc->>'venue',''))`,
		`lower(coalesce(doc->>'ageGroup',''))`,
	})
	sql := `SELECT id, doc FROM ` + ident + ` WHERE ` + where + ` AND coalesce(doc->>'status','') <> 'aborted' ORDER BY updated_at DESC LIMIT 40`
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0)
	for rows.Next() {
		doc, err := scanSearchRow(rows)
		if err != nil {
			return nil, err
		}
		if !s.canViewMatchDoc(ctx, user, doc) {
			continue
		}
		out = append(out, map[string]any{
			"id":            doc["id"],
			"name":          doc["name"],
			"ourTeamName":   doc["ourTeamName"],
			"theirTeamName": doc["theirTeamName"],
			"venue":         doc["venue"],
			"date":          doc["date"],
			"status":        doc["status"],
			"seriesId":      doc["seriesId"],
		})
		if len(out) >= 20 {
			break
		}
	}
	return out, rows.Err()
}

func (s *Server) searchTeams(ctx context.Context, user map[string]any, tokens []string) ([]map[string]any, error) {
	ident, err := catalog.Ident("teams")
	if err != nil {
		return nil, err
	}
	where, args := keywordWhere(tokens, []string{
		`lower(coalesce(doc->>'name',''))`,
		`lower(coalesce(doc->>'divisionCode',''))`,
	})
	sql := `SELECT id, doc FROM ` + ident + ` WHERE ` + where + ` AND coalesce(doc->>'status','') <> 'deleted' AND coalesce(doc->>'mergedIntoId','') = '' ORDER BY updated_at DESC LIMIT 20`
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	staff := s.can(ctx, user, "manage_teams") || s.can(ctx, user, "manage_profiles") || s.can(ctx, user, "track_match") || s.can(ctx, user, "do_stat_tasks")
	out := make([]map[string]any, 0)
	for rows.Next() {
		doc, err := scanSearchRow(rows)
		if err != nil {
			return nil, err
		}
		if !staff && !s.teamVisibleTo(ctx, user, doc) {
			continue
		}
		out = append(out, map[string]any{
			"id":           doc["id"],
			"name":         doc["name"],
			"divisionCode": doc["divisionCode"],
			"clubId":       doc["clubId"],
		})
	}
	return out, rows.Err()
}

func (s *Server) searchProfiles(ctx context.Context, user map[string]any, tokens []string) ([]map[string]any, error) {
	ident, err := catalog.Ident("profiles")
	if err != nil {
		return nil, err
	}
	where, args := keywordWhere(tokens, []string{
		`lower(coalesce(doc->>'name',''))`,
		`lower(coalesce(doc->>'displayName',''))`,
		`lower(coalesce(doc->>'jerseyName',''))`,
	})
	sql := `SELECT id, doc FROM ` + ident + ` WHERE ` + where + ` ORDER BY updated_at DESC LIMIT 40`
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	staff := s.can(ctx, user, "manage_profiles") || s.can(ctx, user, "manage_athletes") || s.can(ctx, user, "track_match") || s.can(ctx, user, "do_stat_tasks")
	uid := uidOf(user)
	out := make([]map[string]any, 0)
	for rows.Next() {
		doc, err := scanSearchRow(rows)
		if err != nil {
			return nil, err
		}
		if !staff && !profileLinkedTo(doc, uid) {
			continue
		}
		out = append(out, map[string]any{
			"id":          doc["id"],
			"name":        doc["name"],
			"displayName": doc["displayName"],
			"jerseyName":  doc["jerseyName"],
			"mainTeamId":  doc["mainTeamId"],
			"teamId":      doc["teamId"],
		})
		if len(out) >= 20 {
			break
		}
	}
	return out, rows.Err()
}

// keywordWhere: every token must hit at least one field (AND tokens, OR fields).
func keywordWhere(tokens []string, fields []string) (string, []any) {
	args := make([]any, 0, len(tokens))
	parts := make([]string, 0, len(tokens))
	for _, t := range tokens {
		args = append(args, likePattern(t))
		i := len(args)
		ors := make([]string, 0, len(fields))
		for _, f := range fields {
			ors = append(ors, f+` LIKE $`+strconv.Itoa(i)+` ESCAPE '\'`)
		}
		parts = append(parts, `(`+strings.Join(ors, ` OR `)+`)`)
	}
	return strings.Join(parts, ` AND `), args
}

func scanSearchRow(rows pgx.Rows) (map[string]any, error) {
	var rowID any
	var raw []byte
	if err := rows.Scan(&rowID, &raw); err != nil {
		return nil, err
	}
	return rowDoc("", rowID, raw)
}

func profileLinkedTo(doc map[string]any, accountID string) bool {
	if accountID == "" {
		return false
	}
	links, _ := doc["links"].([]any)
	for _, raw := range links {
		l, _ := raw.(map[string]any)
		if asString(l["accountId"]) == accountID && (l["verified"] == true || asString(l["verified"]) == "true") {
			return true
		}
	}
	return false
}

func (s *Server) teamVisibleTo(ctx context.Context, user, team map[string]any) bool {
	uid := uidOf(user)
	if uid == "" {
		return false
	}
	if asString(team["createdBy"]) == uid {
		return true
	}
	profiles, err := s.listDocs(ctx, "profiles", "", "")
	if err != nil {
		return false
	}
	tid := asString(team["id"])
	for _, p := range profiles {
		if !profileLinkedTo(p, uid) {
			continue
		}
		if asString(p["mainTeamId"]) == tid || asString(p["teamId"]) == tid {
			return true
		}
	}
	return false
}
