package storage

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var metadataCIDRs = []string{
	"169.254.169.254/32",
	"169.254.170.2/32",
	"169.254.170.23/32",
	"100.100.100.200/32",
	"169.254.42.42/32",
	"fd00:ec2::254/128",
	"fd00:ec2::23/128",
	"fd20:ce::254/128",
}

var parsedMetadataNetworks = func() []*net.IPNet {
	nets := make([]*net.IPNet, 0, len(metadataCIDRs))
	for _, cidr := range metadataCIDRs {
		if _, network, err := net.ParseCIDR(cidr); err == nil {
			nets = append(nets, network)
		}
	}
	return nets
}()

type ipAddrLookupFunc func(ctx context.Context, host string) ([]net.IPAddr, error)

// ValidateS3Endpoint rejects cloud metadata, link-local, unspecified targets, and userinfo
// across all resolved IPs to guard S3 uploads, checks, and deletes against SSRF.
func ValidateS3Endpoint(hostOrIP string) error {
	return validateOutboundTarget(hostOrIP)
}

// ParseAndValidateS3Endpoint parses an S3 endpoint URL with net/url, rejects unsupported
// schemes or embedded userinfo, validates URL.Hostname() (including bracketed IPv6 literals),
// and rejects restricted/metadata destinations.
func ParseAndValidateS3Endpoint(rawEndpoint string) (*url.URL, error) {
	return parseAndValidateS3Endpoint(context.Background(), rawEndpoint, net.DefaultResolver.LookupIPAddr)
}

func parseAndValidateS3Endpoint(ctx context.Context, rawEndpoint string, lookup ipAddrLookupFunc) (*url.URL, error) {
	clean := strings.TrimSpace(rawEndpoint)
	if clean == "" {
		return nil, fmt.Errorf("S3 endpoint is required")
	}
	if net.ParseIP(clean) != nil {
		clean = "https://" + net.JoinHostPort(clean, "")
		clean = strings.TrimSuffix(clean, ":")
	} else if !strings.Contains(clean, "://") {
		clean = "https://" + clean
	}
	u, err := url.Parse(clean)
	if err != nil {
		return nil, fmt.Errorf("invalid S3 endpoint %q: %w", rawEndpoint, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("unsupported S3 endpoint scheme %q", u.Scheme)
	}
	if u.User != nil {
		return nil, fmt.Errorf("S3 endpoint %q must not contain userinfo", rawEndpoint)
	}
	hostname := u.Hostname()
	if hostname == "" {
		return nil, fmt.Errorf("invalid S3 endpoint %q: missing host", rawEndpoint)
	}
	if _, err := resolveAndValidateOutboundIPs(ctx, hostname, lookup); err != nil {
		return nil, err
	}
	return u, nil
}

func parseTargetHostname(raw string) (string, error) {
	clean := strings.TrimSpace(raw)
	if clean == "" {
		return "", nil
	}
	if net.ParseIP(clean) != nil {
		return clean, nil
	}
	toParse := clean
	if !strings.Contains(toParse, "://") {
		toParse = "https://" + toParse
	}
	u, err := url.Parse(toParse)
	if err != nil {
		return "", fmt.Errorf("invalid outbound target %q: %w", raw, err)
	}
	if u.User != nil {
		return "", fmt.Errorf("outbound target %q must not contain userinfo", raw)
	}
	hostname := u.Hostname()
	if hostname == "" {
		return "", fmt.Errorf("invalid outbound target %q: missing host", raw)
	}
	return hostname, nil
}

func validateOutboundIP(target string, ip net.IP) error {
	if ip == nil {
		return fmt.Errorf("outbound target %s resolved to invalid address", target)
	}
	if v4 := ip.To4(); v4 != nil {
		ip = v4
	}
	if ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() {
		return fmt.Errorf("outbound target %s resolves to restricted address %s", target, ip)
	}
	for _, network := range parsedMetadataNetworks {
		if network.Contains(ip) {
			return fmt.Errorf("outbound target %s resolves to restricted cloud metadata destination %s", target, network)
		}
	}
	return nil
}

func resolveAndValidateOutboundIPs(ctx context.Context, target string, lookup ipAddrLookupFunc) ([]net.IP, error) {
	hostname, err := parseTargetHostname(target)
	if err != nil {
		return nil, err
	}
	if hostname == "" {
		return nil, nil
	}
	if lookup == nil {
		lookup = net.DefaultResolver.LookupIPAddr
	}
	var ips []net.IP
	if parsed := net.ParseIP(hostname); parsed != nil {
		ips = []net.IP{parsed}
	} else {
		resolved, err := lookup(ctx, hostname)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve outbound target %s: %w", target, err)
		}
		if len(resolved) == 0 {
			return nil, fmt.Errorf("outbound target %s resolved to no addresses", target)
		}
		ips = make([]net.IP, 0, len(resolved))
		for _, r := range resolved {
			ips = append(ips, r.IP)
		}
	}
	for _, ip := range ips {
		if err := validateOutboundIP(target, ip); err != nil {
			return nil, err
		}
	}
	return ips, nil
}

func validateOutboundTarget(hostOrIP string) error {
	_, err := resolveAndValidateOutboundIPs(context.Background(), hostOrIP, net.DefaultResolver.LookupIPAddr)
	return err
}

// SafeOutboundDialContext resolves hostnames once per connection, rejects restricted/metadata
// IPs (failing closed on DNS errors), and dials the pinned validated IP to prevent DNS rebinding.
func SafeOutboundDialContext(dialer *net.Dialer) func(ctx context.Context, network, addr string) (net.Conn, error) {
	return safeOutboundDialContextWithLookup(dialer, net.DefaultResolver.LookupIPAddr)
}

func safeOutboundDialContextWithLookup(dialer *net.Dialer, lookup ipAddrLookupFunc) func(ctx context.Context, network, addr string) (net.Conn, error) {
	if dialer == nil {
		dialer = &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}
	}
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, fmt.Errorf("invalid outbound address %q: %w", addr, err)
		}
		ips, err := resolveAndValidateOutboundIPs(ctx, host, lookup)
		if err != nil {
			return nil, err
		}
		var lastErr error
		for _, ip := range ips {
			conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
			if err == nil {
				return conn, nil
			}
			lastErr = err
		}
		return nil, lastErr
	}
}

// NewSafeS3HTTPClient returns an HTTP client that blocks redirects and validates/pins
// resolved destination IPs inside DialContext to prevent DNS rebinding and SSRF.
func NewSafeS3HTTPClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.DialContext = SafeOutboundDialContext(nil)
	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: transport,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

var s3HTTPClient = NewSafeS3HTTPClient()

type S3Error struct {
	Status  int
	Code    string
	Message string
}

func (e *S3Error) Error() string {
	return fmt.Sprintf("S3 request failed: %d %s", e.Status, e.Message)
}

func sha256Hex(data []byte) string {
	h := sha256.New()
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))
}

func hmacSha256(key []byte, data string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(data))
	return h.Sum(nil)
}

func hmacHex(key []byte, data string) string {
	return hex.EncodeToString(hmacSha256(key, data))
}

func getSigningKey(secret, date, region, service string) []byte {
	kDate := hmacSha256([]byte("AWS4"+secret), date)
	kRegion := hmacSha256(kDate, region)
	kService := hmacSha256(kRegion, service)
	kSigning := hmacSha256(kService, "aws4_request")
	return kSigning
}

func encodePathSegment(value string) string {
	var buf strings.Builder
	for i := 0; i < len(value); i++ {
		c := value[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.' || c == '~' {
			buf.WriteByte(c)
		} else {
			fmt.Fprintf(&buf, "%%%02X", c)
		}
	}
	return buf.String()
}

func canonicalPath(bucket string, key string) string {
	bucketPath := encodePathSegment(bucket)
	if key == "" {
		return "/" + bucketPath
	}
	var parts []string
	for _, p := range strings.Split(key, "/") {
		parts = append(parts, encodePathSegment(p))
	}
	return "/" + bucketPath + "/" + strings.Join(parts, "/")
}

func EnsureS3Bucket(ctx context.Context, dest *S3Destination) error {
	resp, err := signedS3Request(ctx, dest, http.MethodHead, "", nil, "")
	if err != nil {
		s3Err, ok := err.(*S3Error)
		if ok && s3Err.Status == 404 {
			respPut, errPut := signedS3Request(ctx, dest, http.MethodPut, "", nil, "")
			if errPut != nil {
				return fmt.Errorf("failed to create bucket: %w", errPut)
			}
			respPut.Body.Close()
			return nil
		}
		return fmt.Errorf("failed to check if bucket exists: %w", err)
	}
	resp.Body.Close()
	return nil
}

func signedS3Request(ctx context.Context, dest *S3Destination, method, key string, body []byte, contentType string) (*http.Response, error) {
	if body == nil {
		body = []byte{}
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	payloadHash := sha256Hex(body)
	now := time.Now().UTC()
	amzDateFull := now.Format("20060102T150405Z")
	amzDateShort := now.Format("20060102")

	parsedEndpoint, err := parseAndValidateS3Endpoint(ctx, dest.Endpoint, net.DefaultResolver.LookupIPAddr)
	if err != nil {
		return nil, err
	}

	region := dest.Region
	if region == "" {
		region = "auto"
	}

	host := parsedEndpoint.Host
	pathStr := canonicalPath(dest.Bucket, key)

	signedHeaders := "content-type;host;x-amz-content-sha256;x-amz-date"
	canonicalHeaders := fmt.Sprintf("content-type:%s\nhost:%s\nx-amz-content-sha256:%s\nx-amz-date:%s\n", contentType, host, payloadHash, amzDateFull)

	canonicalRequest := fmt.Sprintf("%s\n%s\n\n%s\n%s\n%s", method, pathStr, canonicalHeaders, signedHeaders, payloadHash)

	scope := fmt.Sprintf("%s/%s/s3/aws4_request", amzDateShort, region)
	stringToSign := fmt.Sprintf("AWS4-HMAC-SHA256\n%s\n%s\n%s", amzDateFull, scope, sha256Hex([]byte(canonicalRequest)))

	signingKey := getSigningKey(dest.SecretAccessKey, amzDateShort, region, "s3")
	signature := hmacHex(signingKey, stringToSign)

	urlStr := parsedEndpoint.Scheme + "://" + parsedEndpoint.Host + strings.TrimRight(parsedEndpoint.Path, "/") + pathStr

	req, err := http.NewRequestWithContext(ctx, method, urlStr, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("x-amz-content-sha256", payloadHash)
	req.Header.Set("x-amz-date", amzDateFull)

	authHeader := fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s", dest.AccessKeyID, scope, signedHeaders, signature)
	req.Header.Set("Authorization", authHeader)

	resp, err := s3HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		return nil, &S3Error{Status: resp.StatusCode, Message: string(b)}
	}

	return resp, nil
}

func CheckS3Bucket(ctx context.Context, dest *S3Destination) error {
	response, err := signedS3Request(ctx, dest, http.MethodHead, "", nil, "")
	if err != nil {
		return fmt.Errorf("check bucket access: %w", err)
	}
	if err := response.Body.Close(); err != nil {
		return fmt.Errorf("close bucket response: %w", err)
	}
	return nil
}
