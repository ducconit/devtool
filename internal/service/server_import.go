package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"devtool/internal/domain"
)

const (
	maxServerImportBytes = 2 * 1024 * 1024
	maxServerImportItems = 500
)

func serverDedupKey(host string, port int64, user string) string {
	h := strings.ToLower(strings.TrimSpace(host))
	if port <= 0 || port > 65535 {
		port = domain.DefaultSSHPort
	}
	u := strings.ToLower(strings.TrimSpace(user))
	if u == "" {
		u = "root"
	}
	return fmt.Sprintf("%s:%d:%s", h, port, u)
}

func mergeServerTags(sourceTag, group string, existingTags string) string {
	seen := make(map[string]bool)
	var out []string
	add := func(raw string) {
		for _, part := range strings.Split(raw, ",") {
			clean := strings.TrimSpace(part)
			if clean == "" {
				continue
			}
			low := strings.ToLower(clean)
			if seen[low] {
				continue
			}
			seen[low] = true
			out = append(out, clean)
		}
	}
	add(existingTags)
	add(group)
	add(sourceTag)
	return strings.Join(out, ", ")
}

func detectServerImportFormat(content string) string {
	trimmed := strings.TrimSpace(strings.TrimPrefix(content, "\xef\xbb\xbf"))
	if trimmed == "" {
		return domain.ServerImportFormatSSHConfig
	}
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		return domain.ServerImportFormatJSON
	}

	lines := strings.Split(trimmed, "\n")
	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		lowerLine := strings.ToLower(line)
		if strings.HasPrefix(lowerLine, "host ") || strings.HasPrefix(lowerLine, "host\t") ||
			strings.HasPrefix(lowerLine, "hostname ") || strings.HasPrefix(lowerLine, "hostname\t") {
			return domain.ServerImportFormatSSHConfig
		}
	}

	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.Contains(line, ",") {
			lowHeader := strings.ToLower(line)
			if strings.Contains(lowHeader, "host") ||
				strings.Contains(lowHeader, "address") ||
				strings.Contains(lowHeader, "label") ||
				strings.Contains(lowHeader, "ip") ||
				strings.Contains(lowHeader, "user") {
				return domain.ServerImportFormatCSV
			}
		}
		break
	}

	return domain.ServerImportFormatSSHConfig
}

func parseSSHConfigServers(content string) ([]domain.ImportedServerCandidate, int, []string) {
	type blockState struct {
		aliases      []string
		hostName     string
		user         string
		port         int64
		keyPath      string
		forwardAgent bool
		tags         string
		group        string
	}

	var (
		candidates   []domain.ImportedServerCandidate
		warnings     []string
		skipped      int
		pendingTags  string
		pendingGroup string
		cur          *blockState
	)

	flushBlock := func(b *blockState) {
		if b == nil {
			return
		}
		validAliases := make([]string, 0, len(b.aliases))
		for _, alias := range b.aliases {
			if strings.ContainsAny(alias, "*?") {
				continue
			}
			validAliases = append(validAliases, alias)
		}
		if len(validAliases) == 0 {
			if len(b.aliases) > 0 {
				skipped++
			}
			return
		}

		for _, alias := range validAliases {
			host := strings.TrimSpace(b.hostName)
			if host == "" {
				host = alias
			}
			if host == "" || strings.ContainsAny(host, "*?") {
				skipped++
				continue
			}
			user := strings.TrimSpace(b.user)
			if user == "" {
				user = "root"
			}
			port := b.port
			if port <= 0 || port > 65535 {
				port = domain.DefaultSSHPort
			}
			authType := string(domain.ServerAuthSSHKey)
			if strings.TrimSpace(b.keyPath) == "" && b.forwardAgent {
				authType = string(domain.ServerAuthAgent)
			}
			candidates = append(candidates, domain.ImportedServerCandidate{
				Name:         alias,
				Host:         host,
				Port:         port,
				User:         user,
				AuthType:     authType,
				KeyPath:      strings.TrimSpace(b.keyPath),
				Tags:         mergeServerTags("", b.group, b.tags),
				Group:        strings.TrimSpace(b.group),
				SourceFormat: domain.ServerImportFormatSSHConfig,
			})
		}
	}

	lines := strings.Split(strings.TrimPrefix(content, "\xef\xbb\xbf"), "\n")
	for _, rawLine := range lines {
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			comment := strings.TrimSpace(strings.TrimPrefix(trimmed, "#"))
			lowComment := strings.ToLower(comment)
			isIndented := len(rawLine) > 0 && (rawLine[0] == ' ' || rawLine[0] == '\t')
			if strings.HasPrefix(lowComment, "tags:") {
				val := strings.TrimSpace(comment[5:])
				if cur != nil && isIndented {
					cur.tags = mergeServerTags("", "", cur.tags+","+val)
				} else {
					pendingTags = mergeServerTags("", "", pendingTags+","+val)
				}
			} else if strings.HasPrefix(lowComment, "group:") {
				val := strings.TrimSpace(comment[6:])
				if cur != nil && isIndented {
					cur.group = val
				} else {
					pendingGroup = val
				}
			}
			continue
		}

		// Strip inline trailing comments safely when separated by whitespace
		if idx := strings.Index(trimmed, " #"); idx >= 0 {
			trimmed = strings.TrimSpace(trimmed[:idx])
		}

		key, val := splitSSHDirective(trimmed)
		if key == "" {
			continue
		}
		switch strings.ToLower(key) {
		case "host":
			flushBlock(cur)
			aliases := strings.Fields(val)
			hasConcrete := false
			for _, a := range aliases {
				if !strings.ContainsAny(a, "*?") {
					hasConcrete = true
					break
				}
			}
			if !hasConcrete {
				if len(aliases) > 0 {
					skipped++
				}
				cur = nil
				pendingTags = ""
				pendingGroup = ""
				continue
			}
			cur = &blockState{
				aliases: aliases,
				tags:    pendingTags,
				group:   pendingGroup,
			}
			pendingTags = ""
			pendingGroup = ""
		case "hostname":
			if cur != nil && cur.hostName == "" {
				cur.hostName = trimOptionalQuotes(val)
			}
		case "user":
			if cur != nil && cur.user == "" {
				cur.user = trimOptionalQuotes(val)
			}
		case "port":
			if cur != nil {
				if p, err := strconv.ParseInt(strings.TrimSpace(val), 10, 64); err == nil && p >= 1 && p <= 65535 {
					cur.port = p
				} else {
					warnings = append(warnings, fmt.Sprintf("Ignored invalid SSH port %q", val))
				}
			}
		case "identityfile":
			if cur != nil && cur.keyPath == "" {
				cur.keyPath = trimOptionalQuotes(val)
			}
		case "forwardagent":
			if cur != nil {
				lowVal := strings.ToLower(strings.TrimSpace(val))
				cur.forwardAgent = lowVal == "yes" || lowVal == "true"
			}
		}
	}
	flushBlock(cur)

	return candidates, skipped, warnings
}

func splitSSHDirective(line string) (string, string) {
	if eqIdx := strings.IndexByte(line, '='); eqIdx > 0 {
		spIdx := strings.IndexAny(line, " \t")
		if spIdx < 0 || eqIdx < spIdx {
			return strings.TrimSpace(line[:eqIdx]), strings.TrimSpace(line[eqIdx+1:])
		}
	}
	spIdx := strings.IndexAny(line, " \t")
	if spIdx < 0 {
		return line, ""
	}
	return strings.TrimSpace(line[:spIdx]), strings.TrimSpace(line[spIdx+1:])
}

func trimOptionalQuotes(s string) string {
	trimmed := strings.TrimSpace(s)
	if len(trimmed) >= 2 {
		if (trimmed[0] == '"' && trimmed[len(trimmed)-1] == '"') ||
			(trimmed[0] == '\'' && trimmed[len(trimmed)-1] == '\'') {
			return trimmed[1 : len(trimmed)-1]
		}
	}
	return trimmed
}

func parseCSVServers(content string) ([]domain.ImportedServerCandidate, int, []string, error) {
	clean := strings.TrimPrefix(content, "\xef\xbb\xbf")
	reader := csv.NewReader(strings.NewReader(clean))
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	var headers []string
	var candidates []domain.ImportedServerCandidate
	var warnings []string
	skipped := 0
	rowNum := 0

	for {
		rec, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, 0, nil, fmt.Errorf("%w: parse CSV row %d: %v", domain.ErrInvalidState, rowNum+1, err)
		}
		rowNum++
		if len(rec) == 0 {
			continue
		}

		if headers == nil {
			headers = make([]string, len(rec))
			for i, col := range rec {
				headers[i] = strings.ToLower(strings.TrimSpace(col))
			}
			continue
		}

		col := func(names ...string) string {
			for _, want := range names {
				for i, h := range headers {
					if h == want && i < len(rec) {
						return strings.TrimSpace(rec[i])
					}
				}
			}
			return ""
		}

		protocol := strings.ToLower(col("protocol", "proto", "type"))
		if protocol != "" && protocol != "ssh" && protocol != "sftp" {
			skipped++
			warnings = append(warnings, fmt.Sprintf("Row %d skipped: non-SSH protocol %q", rowNum, protocol))
			continue
		}

		host := col("hostname/ip", "hostname", "host", "address", "ip")
		if host == "" {
			skipped++
			continue
		}

		name := col("label", "name", "alias", "title")
		if name == "" {
			name = host
		}

		port := int64(domain.DefaultSSHPort)
		if rawPort := col("port"); rawPort != "" {
			if p, pErr := strconv.ParseInt(rawPort, 10, 64); pErr == nil && p >= 1 && p <= 65535 {
				port = p
			} else {
				warnings = append(warnings, fmt.Sprintf("Row %d (%s): invalid port %q, defaulted to 22", rowNum, name, rawPort))
			}
		}

		user := col("username", "user", "login")
		if user == "" {
			user = "root"
		}

		keyPath := col("ssh key", "ssh_key", "identityfile", "identity_file", "identity", "key", "key path", "key_path", "private key", "private_key")
		passwordPresent := col("password", "pass") != ""
		authHint := strings.ToLower(col("auth", "auth_type", "authentication"))

		authType := resolveImportedAuthType(keyPath, passwordPresent, authHint)
		group := col("groups", "group")
		rawTags := col("tags", "tag")

		candidates = append(candidates, domain.ImportedServerCandidate{
			Name:         name,
			Host:         host,
			Port:         port,
			User:         user,
			AuthType:     authType,
			KeyPath:      keyPath,
			Tags:         mergeServerTags("", group, rawTags),
			Group:        group,
			SourceFormat: domain.ServerImportFormatCSV,
		})
	}

	return candidates, skipped, warnings, nil
}

func resolveImportedAuthType(keyPath string, hasPassword bool, hint string) string {
	switch strings.ToLower(strings.TrimSpace(hint)) {
	case string(domain.ServerAuthAgent), "ssh-agent":
		if strings.TrimSpace(keyPath) == "" {
			return string(domain.ServerAuthAgent)
		}
	case string(domain.ServerAuthPassword):
		if strings.TrimSpace(keyPath) == "" {
			return string(domain.ServerAuthPassword)
		}
	}
	if strings.TrimSpace(keyPath) != "" {
		return string(domain.ServerAuthSSHKey)
	}
	if hasPassword {
		return string(domain.ServerAuthPassword)
	}
	return string(domain.ServerAuthSSHKey)
}

func parseJSONServers(content string) ([]domain.ImportedServerCandidate, int, []string, error) {
	clean := strings.TrimPrefix(strings.TrimSpace(content), "\xef\xbb\xbf")
	var decoded any
	if err := json.Unmarshal([]byte(clean), &decoded); err != nil {
		return nil, 0, nil, fmt.Errorf("%w: parse JSON export: %v", domain.ErrInvalidState, err)
	}

	groupNames := make(map[string]string)
	identityInfo := make(map[string]map[string]any)
	var hostObjects []map[string]any

	collectLookup := func(root map[string]any) {
		if rawGroups, ok := root["groups"].([]any); ok {
			for _, g := range rawGroups {
				gm, ok := g.(map[string]any)
				if !ok {
					continue
				}
				id := firstStringField(gm, "id", "uuid")
				label := firstStringField(gm, "label", "name", "title")
				if id != "" && label != "" {
					groupNames[id] = label
				}
			}
		}
		if rawIds, ok := root["identities"].([]any); ok {
			for _, idItem := range rawIds {
				im, ok := idItem.(map[string]any)
				if !ok {
					continue
				}
				id := firstStringField(im, "id", "uuid")
				if id != "" {
					identityInfo[id] = im
				}
			}
		}
	}

	switch val := decoded.(type) {
	case []any:
		for _, item := range val {
			if m, ok := item.(map[string]any); ok {
				hostObjects = append(hostObjects, m)
			}
		}
	case map[string]any:
		collectLookup(val)
		if dataMap, ok := val["data"].(map[string]any); ok {
			collectLookup(dataMap)
			for _, key := range []string{"hosts", "servers", "items"} {
				if arr, ok := dataMap[key].([]any); ok {
					for _, item := range arr {
						if m, ok := item.(map[string]any); ok {
							hostObjects = append(hostObjects, m)
						}
					}
				}
			}
		}
		for _, key := range []string{"hosts", "servers", "items"} {
			if arr, ok := val[key].([]any); ok {
				for _, item := range arr {
					if m, ok := item.(map[string]any); ok {
						hostObjects = append(hostObjects, m)
					}
				}
			}
		}
	default:
		return nil, 0, nil, fmt.Errorf("%w: JSON export must be an object or array of hosts", domain.ErrInvalidState)
	}

	var candidates []domain.ImportedServerCandidate
	var warnings []string
	skipped := 0

	for idx, hm := range hostObjects {
		protocol := strings.ToLower(firstStringField(hm, "protocol", "type"))
		if protocol != "" && protocol != "ssh" && protocol != "sftp" {
			skipped++
			warnings = append(warnings, fmt.Sprintf("Host #%d skipped: non-SSH protocol %q", idx+1, protocol))
			continue
		}

		sshCfg, _ := hm["ssh_config"].(map[string]any)

		host := firstStringField(hm, "address", "hostname", "host", "ip")
		if host == "" && sshCfg != nil {
			host = firstStringField(sshCfg, "address", "hostname", "host")
		}
		if host == "" {
			skipped++
			continue
		}

		name := firstStringField(hm, "label", "name", "alias", "title")
		if name == "" {
			name = host
		}

		port := int64(domain.DefaultSSHPort)
		if p := firstInt64Field(hm, "port"); p >= 1 && p <= 65535 {
			port = p
		} else if sshCfg != nil {
			if p := firstInt64Field(sshCfg, "port"); p >= 1 && p <= 65535 {
				port = p
			}
		}

		user := firstStringField(hm, "username", "user", "login")
		if user == "" && sshCfg != nil {
			user = firstStringField(sshCfg, "username", "user")
		}

		keyPath := firstStringField(hm, "ssh_key", "identity_file", "key_path", "private_key_path", "identity")
		if keyPath == "" && sshCfg != nil {
			keyPath = firstStringField(sshCfg, "ssh_key", "identity_file", "key_path", "private_key_path", "identity")
		}

		hasPassword := firstStringField(hm, "password") != ""
		if !hasPassword && sshCfg != nil {
			hasPassword = firstStringField(sshCfg, "password") != ""
		}

		// Resolve nested or referenced identity object if present
		idRef := firstStringField(hm, "identity_id", "identity")
		if idRef == "" && sshCfg != nil {
			idRef = firstStringField(sshCfg, "identity_id", "identity")
		}
		if idMap, ok := identityInfo[idRef]; ok {
			if user == "" {
				user = firstStringField(idMap, "username", "user")
			}
			if keyPath == "" {
				keyPath = firstStringField(idMap, "key_path", "identity_file", "ssh_key", "private_key_path")
			}
			if !hasPassword {
				hasPassword = firstStringField(idMap, "password") != ""
			}
		}

		if user == "" {
			user = "root"
		}

		group := firstStringField(hm, "group", "group_name")
		if group == "" {
			gid := firstStringField(hm, "group_id", "parent_id")
			if resolved, ok := groupNames[gid]; ok {
				group = resolved
			}
		}

		tagsJoined := extractJSONTags(hm["tags"])
		authHint := firstStringField(hm, "auth_type", "auth")
		authType := resolveImportedAuthType(keyPath, hasPassword, authHint)

		candidates = append(candidates, domain.ImportedServerCandidate{
			Name:         name,
			Host:         host,
			Port:         port,
			User:         user,
			AuthType:     authType,
			KeyPath:      keyPath,
			Tags:         mergeServerTags("", group, tagsJoined),
			Group:        group,
			SourceFormat: domain.ServerImportFormatJSON,
		})
	}

	return candidates, skipped, warnings, nil
}

func firstStringField(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if raw, ok := m[k]; ok && raw != nil {
			switch v := raw.(type) {
			case string:
				if s := strings.TrimSpace(v); s != "" {
					return s
				}
			}
		}
	}
	return ""
}

func firstInt64Field(m map[string]any, keys ...string) int64 {
	for _, k := range keys {
		if raw, ok := m[k]; ok && raw != nil {
			switch v := raw.(type) {
			case float64:
				return int64(v)
			case int64:
				return v
			case int:
				return int64(v)
			case string:
				if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
					return n
				}
			}
		}
	}
	return 0
}

func extractJSONTags(raw any) string {
	switch v := raw.(type) {
	case string:
		return v
	case []any:
		var out []string
		for _, item := range v {
			switch t := item.(type) {
			case string:
				if s := strings.TrimSpace(t); s != "" {
					out = append(out, s)
				}
			case map[string]any:
				if label := firstStringField(t, "name", "label", "title"); label != "" {
					out = append(out, label)
				}
			}
		}
		return strings.Join(out, ", ")
	default:
		return ""
	}
}

func (s *serverService) PreviewImportServers(ctx context.Context, req domain.ServerImportPreviewRequest) (domain.ServerImportPreviewResult, error) {
	if len(req.Content) > maxServerImportBytes {
		return domain.ServerImportPreviewResult{}, fmt.Errorf("%w: import payload exceeds 2MB limit", domain.ErrInvalidState)
	}
	if strings.TrimSpace(req.Content) == "" {
		return domain.ServerImportPreviewResult{}, fmt.Errorf("%w: import content is required", domain.ErrInvalidState)
	}

	format := strings.ToLower(strings.TrimSpace(req.Format))
	if format == "" || format == domain.ServerImportFormatAuto {
		format = detectServerImportFormat(req.Content)
	}

	var (
		parsed   []domain.ImportedServerCandidate
		skipped  int
		warnings []string
		parseErr error
	)

	switch format {
	case domain.ServerImportFormatSSHConfig:
		parsed, skipped, warnings = parseSSHConfigServers(req.Content)
	case domain.ServerImportFormatCSV:
		parsed, skipped, warnings, parseErr = parseCSVServers(req.Content)
	case domain.ServerImportFormatJSON:
		parsed, skipped, warnings, parseErr = parseJSONServers(req.Content)
	default:
		return domain.ServerImportPreviewResult{}, fmt.Errorf("%w: unsupported import format %q", domain.ErrInvalidState, req.Format)
	}
	if parseErr != nil {
		return domain.ServerImportPreviewResult{}, parseErr
	}

	existingServers, err := s.repo.ListServers(ctx)
	if err != nil {
		return domain.ServerImportPreviewResult{}, fmt.Errorf("list existing servers: %w", err)
	}
	existingKeys := make(map[string]bool, len(existingServers))
	for _, srv := range existingServers {
		existingKeys[serverDedupKey(srv.Host, srv.Port, srv.User)] = true
	}

	seenInBatch := make(map[string]bool, len(parsed))
	candidates := make([]domain.ImportedServerCandidate, 0, len(parsed))
	for _, c := range parsed {
		key := serverDedupKey(c.Host, c.Port, c.User)
		if seenInBatch[key] {
			skipped++
			warnings = append(warnings, fmt.Sprintf("Duplicate entry in import skipped: %s (%s)", c.Name, key))
			continue
		}
		seenInBatch[key] = true
		c.AlreadyExists = existingKeys[key]
		candidates = append(candidates, c)
		if len(candidates) >= maxServerImportItems {
			warnings = append(warnings, fmt.Sprintf("Truncated preview at %d hosts limit", maxServerImportItems))
			break
		}
	}

	return domain.ServerImportPreviewResult{
		DetectedFormat: format,
		Candidates:     candidates,
		Warnings:       warnings,
		SkippedCount:   skipped,
	}, nil
}

func (s *serverService) ImportServers(ctx context.Context, req domain.ServerImportRequest) (domain.ServerImportResult, error) {
	if len(req.Items) == 0 {
		return domain.ServerImportResult{}, fmt.Errorf("%w: no servers selected for import", domain.ErrInvalidState)
	}
	if len(req.Items) > maxServerImportItems {
		return domain.ServerImportResult{}, fmt.Errorf("%w: cannot import more than %d servers at once", domain.ErrInvalidState, maxServerImportItems)
	}

	knownKeys := make(map[string]bool)
	if req.SkipDuplicates {
		existingServers, err := s.repo.ListServers(ctx)
		if err != nil {
			return domain.ServerImportResult{}, fmt.Errorf("list existing servers: %w", err)
		}
		for _, srv := range existingServers {
			knownKeys[serverDedupKey(srv.Host, srv.Port, srv.User)] = true
		}
	}

	res := domain.ServerImportResult{
		Imported: make([]domain.ServerItem, 0, len(req.Items)),
	}

	for _, item := range req.Items {
		item.Name = strings.TrimSpace(item.Name)
		item.Host = strings.TrimSpace(item.Host)
		item.User = strings.TrimSpace(item.User)
		item.KeyPath = strings.TrimSpace(item.KeyPath)
		item.Tags = strings.TrimSpace(item.Tags)
		if item.Port == 0 {
			item.Port = domain.DefaultSSHPort
		}
		if item.User == "" {
			item.User = "root"
		}
		if item.AuthType == "" {
			item.AuthType = string(domain.ServerAuthSSHKey)
		}

		key := serverDedupKey(item.Host, item.Port, item.User)
		if req.SkipDuplicates && knownKeys[key] {
			res.SkippedCount++
			continue
		}

		created, err := s.CreateServer(ctx, item)
		if err != nil {
			res.SkippedCount++
			res.Warnings = append(res.Warnings, fmt.Sprintf("Failed to import %q (%s): %v", item.Name, item.Host, err))
			continue
		}
		if created != nil {
			res.Imported = append(res.Imported, *created)
			res.ImportedCount++
			knownKeys[key] = true
		}
	}

	return res, nil
}

func sanitizeSSHHostAlias(name, fallbackHost string) string {
	raw := strings.TrimSpace(name)
	if raw == "" {
		raw = strings.TrimSpace(fallbackHost)
	}
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return fallbackHost
	}
	return strings.Join(fields, "-")
}

func formatSSHConfigValue(val string) string {
	trimmed := strings.TrimSpace(val)
	if strings.ContainsAny(trimmed, " \t") {
		return `"` + trimmed + `"`
	}
	return trimmed
}

func (s *serverService) ExportServers(ctx context.Context, req domain.ServerExportRequest) (domain.ServerExportResult, error) {
	format := strings.ToLower(strings.TrimSpace(req.Format))
	if format == "" {
		format = domain.ServerImportFormatSSHConfig
	}
	switch format {
	case domain.ServerImportFormatSSHConfig, domain.ServerImportFormatCSV, domain.ServerImportFormatJSON:
	default:
		return domain.ServerExportResult{}, fmt.Errorf("%w: unsupported export format %q", domain.ErrInvalidState, req.Format)
	}

	allServers, err := s.repo.ListServers(ctx)
	if err != nil {
		return domain.ServerExportResult{}, fmt.Errorf("list servers: %w", err)
	}

	selected := allServers
	if len(req.ServerIDs) > 0 {
		wantIDs := make(map[string]bool, len(req.ServerIDs))
		for _, id := range req.ServerIDs {
			if clean := strings.TrimSpace(id); clean != "" {
				wantIDs[clean] = true
			}
		}
		selected = make([]domain.ServerItem, 0, len(req.ServerIDs))
		for _, srv := range allServers {
			if wantIDs[srv.ID] {
				selected = append(selected, srv)
			}
		}
	}

	if len(selected) == 0 {
		return domain.ServerExportResult{}, fmt.Errorf("%w: no SSH hosts available to export", domain.ErrInvalidState)
	}

	switch format {
	case domain.ServerImportFormatSSHConfig:
		var buf strings.Builder
		buf.WriteString("# Exported by DevTool\n\n")
		for i, srv := range selected {
			port := srv.Port
			if port <= 0 || port > 65535 {
				port = domain.DefaultSSHPort
			}
			user := strings.TrimSpace(srv.User)
			if user == "" {
				user = "root"
			}
			alias := sanitizeSSHHostAlias(srv.Name, srv.Host)
			if tags := strings.TrimSpace(srv.Tags); tags != "" {
				buf.WriteString(fmt.Sprintf("# Tags: %s\n", tags))
			}
			buf.WriteString(fmt.Sprintf("Host %s\n", alias))
			buf.WriteString(fmt.Sprintf("  HostName %s\n", strings.TrimSpace(srv.Host)))
			buf.WriteString(fmt.Sprintf("  User %s\n", user))
			buf.WriteString(fmt.Sprintf("  Port %d\n", port))
			if keyPath := strings.TrimSpace(srv.KeyPath); keyPath != "" {
				buf.WriteString(fmt.Sprintf("  IdentityFile %s\n", formatSSHConfigValue(keyPath)))
			}
			if strings.EqualFold(strings.TrimSpace(srv.AuthType), string(domain.ServerAuthAgent)) {
				buf.WriteString("  ForwardAgent yes\n")
			}
			if i < len(selected)-1 {
				buf.WriteByte('\n')
			}
		}
		return domain.ServerExportResult{
			Format:      domain.ServerImportFormatSSHConfig,
			Filename:    "devtool-ssh-config.conf",
			ContentType: "text/plain;charset=utf-8",
			Content:     buf.String(),
			ServerCount: len(selected),
		}, nil

	case domain.ServerImportFormatCSV:
		var buf bytes.Buffer
		w := csv.NewWriter(&buf)
		_ = w.Write([]string{"name", "host", "port", "user", "auth_type", "key_path", "tags"})
		for _, srv := range selected {
			port := srv.Port
			if port <= 0 || port > 65535 {
				port = domain.DefaultSSHPort
			}
			user := strings.TrimSpace(srv.User)
			if user == "" {
				user = "root"
			}
			_ = w.Write([]string{
				strings.TrimSpace(srv.Name),
				strings.TrimSpace(srv.Host),
				strconv.FormatInt(port, 10),
				user,
				strings.TrimSpace(srv.AuthType),
				strings.TrimSpace(srv.KeyPath),
				strings.TrimSpace(srv.Tags),
			})
		}
		w.Flush()
		if err := w.Error(); err != nil {
			return domain.ServerExportResult{}, fmt.Errorf("encode CSV export: %w", err)
		}
		return domain.ServerExportResult{
			Format:      domain.ServerImportFormatCSV,
			Filename:    "devtool-ssh-hosts.csv",
			ContentType: "text/csv;charset=utf-8",
			Content:     buf.String(),
			ServerCount: len(selected),
		}, nil

	default: // domain.ServerImportFormatJSON
		type jsonServerExportEntry struct {
			Name     string `json:"name"`
			Host     string `json:"host"`
			Port     int64  `json:"port"`
			User     string `json:"user"`
			AuthType string `json:"auth_type"`
			KeyPath  string `json:"key_path,omitempty"`
			Tags     string `json:"tags,omitempty"`
		}
		type jsonServerExportDoc struct {
			Version    int                     `json:"version"`
			ExportedAt string                  `json:"exported_at"`
			Servers    []jsonServerExportEntry `json:"servers"`
		}

		entries := make([]jsonServerExportEntry, 0, len(selected))
		for _, srv := range selected {
			port := srv.Port
			if port <= 0 || port > 65535 {
				port = domain.DefaultSSHPort
			}
			user := strings.TrimSpace(srv.User)
			if user == "" {
				user = "root"
			}
			entries = append(entries, jsonServerExportEntry{
				Name:     strings.TrimSpace(srv.Name),
				Host:     strings.TrimSpace(srv.Host),
				Port:     port,
				User:     user,
				AuthType: strings.TrimSpace(srv.AuthType),
				KeyPath:  strings.TrimSpace(srv.KeyPath),
				Tags:     strings.TrimSpace(srv.Tags),
			})
		}

		rawJSON, err := json.MarshalIndent(jsonServerExportDoc{
			Version:    1,
			ExportedAt: time.Now().UTC().Format(time.RFC3339),
			Servers:    entries,
		}, "", "  ")
		if err != nil {
			return domain.ServerExportResult{}, fmt.Errorf("encode JSON export: %w", err)
		}
		return domain.ServerExportResult{
			Format:      domain.ServerImportFormatJSON,
			Filename:    "devtool-ssh-hosts.json",
			ContentType: "application/json;charset=utf-8",
			Content:     string(rawJSON) + "\n",
			ServerCount: len(selected),
		}, nil
	}
}
