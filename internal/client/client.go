package client

import (
	"bytes"
	"crypto/sha256"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// Client is the CyberPanel API client.
// Legacy endpoints (user/website CRUD) use POST /api/<endpoint> with adminUser+adminPass in the body.
// All other operations use POST /cloudAPI/ with a Bearer token obtained via /api/loginAPI.
type Client struct {
	baseURL    string
	adminUser  string
	adminPass  string
	httpClient *http.Client
}

// New creates a new CyberPanel client.
// Set insecureSkipVerify to true when CyberPanel uses a self-signed certificate.
func New(baseURL, adminUser, adminPass string, insecureSkipVerify bool) *Client {
	transport := http.DefaultTransport
	if insecureSkipVerify {
		transport = &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec
		}
	}
	return &Client{
		baseURL:   strings.TrimSuffix(baseURL, "/"),
		adminUser: adminUser,
		adminPass: adminPass,
		httpClient: &http.Client{
			Timeout:   30 * time.Second,
			Transport: transport,
		},
	}
}

// ── Internal helpers ──────────────────────────────────────────────────────

// debugHTTP reports whether CYBERPANEL_DEBUG_HTTP is set, enabling verbose
// request/response logging to stderr. adminPass is always redacted.
func debugHTTP() bool {
	return os.Getenv("CYBERPANEL_DEBUG_HTTP") != ""
}

func (c *Client) redact(s string) string {
	if c.adminPass == "" {
		return s
	}
	return strings.ReplaceAll(s, c.adminPass, "[redacted]")
}

// post sends a JSON POST to /api/<endpoint> (legacy API, credentials in body).
func (c *Client) post(endpoint string, payload, result interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}
	url := fmt.Sprintf("%s/api/%s", c.baseURL, endpoint)
	if debugHTTP() {
		fmt.Fprintf(os.Stderr, "CYBERPANEL_DEBUG_HTTP: POST %s body=%q\n", url, c.redact(string(body)))
	}
	resp, err := c.httpClient.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		if debugHTTP() {
			fmt.Fprintf(os.Stderr, "CYBERPANEL_DEBUG_HTTP: request failed: %v\n", err)
		}
		return fmt.Errorf("CyberPanel API request failed: %w", err)
	}
	defer resp.Body.Close()
	if debugHTTP() {
		fmt.Fprintf(os.Stderr, "CYBERPANEL_DEBUG_HTTP: response status=%s\n", resp.Status)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}
	if debugHTTP() {
		fmt.Fprintf(os.Stderr, "CYBERPANEL_DEBUG_HTTP: response body=%q\n", c.redact(string(raw)))
	}
	if err := json.Unmarshal(raw, result); err != nil {
		return fmt.Errorf("failed to parse CyberPanel response (%s): %w", string(raw), err)
	}
	return nil
}

// cloudToken computes the CyberPanel cloudAPI token: "Basic " + SHA256(username:password)
// This mirrors hashPassword.generateToken() in plogical/hashPassword.py.
func (c *Client) cloudToken() string {
	h := sha256.Sum256([]byte(c.adminUser + ":" + c.adminPass))
	return fmt.Sprintf("Basic %x", h)
}

// cloudPost sends a JSON POST to /cloudAPI/ with the computed auth token.
func (c *Client) cloudPost(controller string, payload map[string]interface{}, result interface{}) error {
	payload["serverUserName"] = c.adminUser
	payload["controller"] = controller

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}
	apiURL := fmt.Sprintf("%s/cloudAPI/", c.baseURL)
	if debugHTTP() {
		fmt.Fprintf(os.Stderr, "CYBERPANEL_DEBUG_HTTP: POST %s body=%q\n", apiURL, c.redact(string(body)))
	}
	req, err := http.NewRequest("POST", apiURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", c.cloudToken())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if debugHTTP() {
			fmt.Fprintf(os.Stderr, "CYBERPANEL_DEBUG_HTTP: request failed: %v\n", err)
		}
		return fmt.Errorf("CyberPanel cloudAPI request failed: %w", err)
	}
	defer resp.Body.Close()
	if debugHTTP() {
		fmt.Fprintf(os.Stderr, "CYBERPANEL_DEBUG_HTTP: response status=%s\n", resp.Status)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}
	if debugHTTP() {
		fmt.Fprintf(os.Stderr, "CYBERPANEL_DEBUG_HTTP: response body=%q\n", c.redact(string(raw)))
	}
	if err := json.Unmarshal(raw, result); err != nil {
		return fmt.Errorf("failed to parse CyberPanel response (%s): %w", string(raw), err)
	}
	return nil
}

// baseResponse is the standard CyberPanel response envelope.
type baseResponse struct {
	Status int    `json:"status"`
	Error  string `json:"error_message"`
}

func (b baseResponse) Err() error {
	if b.Status != 1 {
		return fmt.Errorf("CyberPanel API error: %s (status %d)", b.Error, b.Status)
	}
	return nil
}

// ── User ──────────────────────────────────────────────────────────────────
// POST /api/submitUserCreation  (legacy)
// POST /api/submitUserDeletion  (legacy)
// POST /cloudAPI/ controller=fetchUsers

func (c *Client) CreateUser(firstName, lastName, email, userName, password, pkg string, websitesLimit int) error {
	payload := map[string]interface{}{
		"adminUser":     c.adminUser,
		"adminPass":     c.adminPass,
		"firstName":     firstName,
		"lastName":      lastName,
		"email":         email,
		"userName":      userName,
		"password":      password,
		"websitesLimit": websitesLimit,
		"selectedACL":   "user",
		"securityLevel": "HIGH",
	}
	var resp struct {
		Status int    `json:"status"`
		Error  string `json:"error_message"`
	}
	if err := c.post("submitUserCreation", payload, &resp); err != nil {
		return err
	}
	if resp.Status != 1 {
		return fmt.Errorf("CyberPanel error creating user: %s", resp.Error)
	}
	return nil
}

func (c *Client) DeleteUser(userName string) error {
	payload := map[string]interface{}{
		"adminUser":       c.adminUser,
		"adminPass":       c.adminPass,
		"accountUsername": userName,
	}
	var resp struct {
		Status int    `json:"status"`
		Error  string `json:"error_message"`
	}
	if err := c.post("submitUserDeletion", payload, &resp); err != nil {
		return err
	}
	if resp.Status != 1 {
		// Treat "does not exist" style errors as already-deleted.
		msg := strings.ToLower(resp.Error)
		if strings.Contains(msg, "does not exist") || strings.Contains(msg, "not found") {
			return nil
		}
		return fmt.Errorf("CyberPanel error deleting user: %s", resp.Error)
	}
	return nil
}

func (c *Client) GetUser(userName string) (map[string]string, error) {
	payload := map[string]interface{}{
		"adminUser": c.adminUser,
		"adminPass": c.adminPass,
		"username":  userName,
	}
	var resp struct {
		Status    int    `json:"status"`
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
		Email     string `json:"email"`
		Error     string `json:"error_message"`
	}
	if err := c.post("getUserInfo", payload, &resp); err != nil {
		return nil, err
	}
	if resp.Status != 1 {
		return nil, nil // not found
	}
	return map[string]string{
		"email":     resp.Email,
		"firstName": resp.FirstName,
		"lastName":  resp.LastName,
	}, nil
}

// ── Website ───────────────────────────────────────────────────────────────
// POST /api/createWebsite  (legacy, response field: createWebSiteStatus)
// POST /api/deleteWebsite  (legacy, response field: websiteDeleteStatus)
// POST /cloudAPI/ controller=fetchWebsites

func (c *Client) CreateWebsite(domain, ownerEmail, pkg, owner, ownerPassword, phpVersion string, ssl int) error {
	payload := map[string]interface{}{
		"adminUser":     c.adminUser,
		"adminPass":     c.adminPass,
		"domainName":    domain,
		"ownerEmail":    ownerEmail,
		"packageName":   pkg,
		"websiteOwner":  owner,
		"ownerPassword": ownerPassword,
		"phpSelection":  phpVersion,
		"ssl":           ssl,
		"dkim":          1,
		"openBasedir":   1,
	}
	var resp struct {
		Status int    `json:"createWebSiteStatus"`
		Error  string `json:"error_message"`
	}
	if err := c.post("createWebsite", payload, &resp); err != nil {
		return err
	}
	if resp.Status != 1 {
		return fmt.Errorf("CyberPanel error creating website: %s", resp.Error)
	}
	return nil
}

func (c *Client) DeleteWebsite(domain string) error {
	payload := map[string]interface{}{
		"adminUser":  c.adminUser,
		"adminPass":  c.adminPass,
		"domainName": domain,
	}
	var resp struct {
		Status int    `json:"websiteDeleteStatus"`
		Error  string `json:"error_message"`
	}
	if err := c.post("deleteWebsite", payload, &resp); err != nil {
		return err
	}
	if resp.Status != 1 {
		msg := strings.ToLower(resp.Error)
		if strings.Contains(msg, "does not exist") || strings.Contains(msg, "not found") {
			return nil
		}
		return fmt.Errorf("CyberPanel error deleting website: %s", resp.Error)
	}
	return nil
}

func (c *Client) GetWebsite(domain string) (map[string]string, error) {
	var resp struct {
		baseResponse
		Data string `json:"data"` // JSON-encoded array
	}
	if err := c.cloudPost("fetchWebsites", map[string]interface{}{"page": 1}, &resp); err != nil {
		return nil, err
	}
	var sites []struct {
		Domain  string `json:"domain"`
		Package string `json:"package"`
	}
	if err := json.Unmarshal([]byte(resp.Data), &sites); err != nil {
		return nil, fmt.Errorf("failed to parse website list: %w", err)
	}
	for _, w := range sites {
		if w.Domain == domain {
			return map[string]string{
				"domain":  w.Domain,
				"package": w.Package,
			}, nil
		}
	}
	return nil, nil
}

// ── DNS Record ────────────────────────────────────────────────────────────
// POST /cloudAPI/ controller=addDNSRecord
// POST /cloudAPI/ controller=deleteDNSRecord  (requires numeric record ID)
// POST /cloudAPI/ controller=fetchDNSRecords  (used to find ID for deletion)

// dnsRecord is used internally for list operations.
type dnsRecord struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Content string `json:"content"`
}

// recordTypeToSelection maps a DNS record type to CyberPanel's currentSelection value.
func recordTypeToSelection(recType string) string {
	switch strings.ToUpper(recType) {
	case "A":
		return "aRecord"
	case "AAAA":
		return "aaaaRecord"
	case "CNAME":
		return "cNameRecord"
	case "MX":
		return "mxRecord"
	case "TXT":
		return "txtRecord"
	case "SPF":
		return "spfRecord"
	case "NS":
		return "nsRecord"
	case "SOA":
		return "soaRecord"
	case "SRV":
		return "srvRecord"
	case "CAA":
		return "caaRecord"
	default:
		return "txtRecord"
	}
}

func (c *Client) fetchDNSRecords(domain, recType string) ([]dnsRecord, error) {
	var resp struct {
		baseResponse
		Data string `json:"data"`
	}
	payload := map[string]interface{}{
		"selectedZone":     domain,
		"currentSelection": recordTypeToSelection(recType),
	}
	if err := c.cloudPost("getCurrentRecordsForDomain", payload, &resp); err != nil {
		return nil, err
	}
	var records []dnsRecord
	if err := json.Unmarshal([]byte(resp.Data), &records); err != nil {
		return nil, fmt.Errorf("failed to parse DNS records: %w", err)
	}
	return records, nil
}

// contentField maps a record type to the correct addDNSRecord payload key.
func contentField(recType string) string {
	switch strings.ToUpper(recType) {
	case "A":
		return "recordContentA"
	case "AAAA":
		return "recordContentAAAA"
	case "CNAME":
		return "recordContentCNAME"
	case "MX":
		return "recordContentMX"
	case "TXT":
		return "recordContentTXT"
	case "SPF":
		return "recordContentSPF"
	case "NS":
		return "recordContentNS"
	case "SRV":
		return "recordContentSRV"
	case "CAA":
		return "recordContentCAA"
	default:
		return "recordContentTXT"
	}
}

func (c *Client) CreateDNSRecord(domain, name, recType, content string, ttl int) error {
	payload := map[string]interface{}{
		"selectedZone":        domain,
		"recordType":          recType,
		"recordName":          name,
		"ttl":                 ttl,
		contentField(recType): content,
	}
	var resp baseResponse
	if err := c.cloudPost("addDNSRecord", payload, &resp); err != nil {
		return err
	}
	return resp.Err()
}

func (c *Client) DeleteDNSRecord(domain, name, recType string) error {
	records, err := c.fetchDNSRecords(domain, recType)
	if err != nil {
		// Best-effort: if we can't list, skip deletion.
		return nil
	}
	for _, r := range records {
		if strings.EqualFold(r.Type, recType) && (r.Name == name || r.Name == name+".") {
			var resp baseResponse
			_ = c.cloudPost("deleteDNSRecord", map[string]interface{}{"id": r.ID}, &resp)
			return nil
		}
	}
	return nil // record not found, treat as already deleted
}

// ── Database ──────────────────────────────────────────────────────────────
// POST /cloudAPI/ controller=submitDBCreation
// POST /cloudAPI/ controller=submitDatabaseDeletion

func (c *Client) CreateDatabase(domain, dbName, dbUser, dbPass, owner string) error {
	payload := map[string]interface{}{
		"databaseWebsite": domain,
		"dbName":          dbName,
		"dbUsername":      dbUser,
		"dbPassword":      dbPass,
		"webUserName":     owner,
	}
	var resp baseResponse
	if err := c.cloudPost("submitDBCreation", payload, &resp); err != nil {
		return err
	}
	return resp.Err()
}

func (c *Client) DeleteDatabase(dbName string) error {
	var resp baseResponse
	_ = c.cloudPost("submitDatabaseDeletion", map[string]interface{}{"dbName": dbName}, &resp)
	return nil
}

// ── Email Account ─────────────────────────────────────────────────────────
// POST /cloudAPI/ controller=submitEmailCreation
// POST /cloudAPI/ controller=submitEmailDeletion  (takes full email address)

func (c *Client) CreateEmailAccount(domain, mailUser, password string) error {
	payload := map[string]interface{}{
		"domain":         domain,
		"username":       mailUser,
		"passwordByPass": password,
	}
	var resp baseResponse
	if err := c.cloudPost("submitEmailCreation", payload, &resp); err != nil {
		return err
	}
	return resp.Err()
}

func (c *Client) DeleteEmailAccount(domain, mailUser string) error {
	email := fmt.Sprintf("%s@%s", mailUser, domain)
	var resp baseResponse
	_ = c.cloudPost("submitEmailDeletion", map[string]interface{}{"email": email}, &resp)
	return nil
}

// ── SSL ───────────────────────────────────────────────────────────────────
// POST /cloudAPI/ controller=issueSSL

func (c *Client) IssueSSL(domain string) error {
	payload := map[string]interface{}{"virtualHost": domain}
	var resp baseResponse
	if err := c.cloudPost("issueSSL", payload, &resp); err != nil {
		return err
	}
	return resp.Err()
}

// ── Backup ────────────────────────────────────────────────────────────────
// POST /cloudAPI/ controller=submitBackupCreation

func (c *Client) CreateBackup(websiteName string) error {
	payload := map[string]interface{}{"websiteToBeBacked": websiteName}
	var resp baseResponse
	if err := c.cloudPost("submitBackupCreation", payload, &resp); err != nil {
		return err
	}
	return resp.Err()
}
