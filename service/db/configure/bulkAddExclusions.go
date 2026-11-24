package configure

import (
	"fmt"
	"strings"

	"github.com/v2rayA/v2rayA/common"
	"github.com/v2rayA/v2rayA/kernel/serverObj"
)

// BulkAddExclusionPolicyInsecureVMessVLESS is a display-only policy entry. It
// describes the existing DisableReason() rules and is never persisted.
const BulkAddExclusionPolicyInsecureVMessVLESS = "insecure-vmess-vless"

var (
	// BulkAddExclusionProtocolOptions is the canonical protocol catalog exposed
	// by GET /api/setting and accepted by both setting write paths.
	BulkAddExclusionProtocolOptions = []string{
		"vmess", "vless", "shadowsocks", "shadowsocksr", "trojan", "hysteria2",
		"tuic", "juicity", "anytls", "wireguard", "socks", "http", "plugin",
	}
	// BulkAddExclusionTransportOptions is the canonical transport catalog
	// exposed by GET /api/setting and accepted by both setting write paths.
	BulkAddExclusionTransportOptions = []string{
		"tcp", "ws", "grpc", "xhttp", "httpupgrade", "h2", "http", "kcp", "quic",
	}
)

type BulkAddExclusionPolicy struct {
	Value  string `json:"value"`
	Reason string `json:"reason"`
}

type BulkAddExclusionOptions struct {
	Protocols      []string              `json:"protocols"`
	Transports     []string              `json:"transports"`
	AlwaysExcluded BulkAddAlwaysExcluded `json:"alwaysExcluded"`
}

// BulkAddAlwaysExcluded is informational only. xhttp and the insecure
// VMess/VLESS policy are already blocked by DisableReason(); they are shown as
// checked, disabled checkboxes and are not written back to the setting.
type BulkAddAlwaysExcluded struct {
	Protocols  []string                 `json:"protocols"`
	Transports []string                 `json:"transports"`
	Policies   []BulkAddExclusionPolicy `json:"policies"`
}

// GetBulkAddExclusionOptions returns a copy of the catalog so callers cannot
// mutate the values shared by every request.
func GetBulkAddExclusionOptions() BulkAddExclusionOptions {
	return BulkAddExclusionOptions{
		Protocols:  append([]string(nil), BulkAddExclusionProtocolOptions...),
		Transports: append([]string(nil), BulkAddExclusionTransportOptions...),
		AlwaysExcluded: BulkAddAlwaysExcluded{
			Protocols:  []string{},
			Transports: []string{"xhttp"},
			Policies: []BulkAddExclusionPolicy{{
				Value:  BulkAddExclusionPolicyInsecureVMessVLESS,
				Reason: "VMess/VLESS configurations without safe encryption are always excluded",
			}},
		},
	}
}

// NormalizeBulkAddValue canonicalizes protocol and transport names. It is
// shared with serverObj so touch metadata and stored exclusions use the same
// spelling; it does not validate against a catalog.
func NormalizeBulkAddValue(value string) string {
	return serverObj.NormalizeBulkAddValue(value)
}

// NormalizeBulkAddExclusions lowercases, trims, maps aliases, deduplicates and
// validates values against allowed. Unknown values are rejected so a typo
// cannot silently disable a filter the user meant to set.
func NormalizeBulkAddExclusions(values []string, allowed []string) ([]string, error) {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, value := range allowed {
		allowedSet[NormalizeBulkAddValue(value)] = struct{}{}
	}
	normalized := make([]string, 0, len(values))
	for _, value := range values {
		canonical := NormalizeBulkAddValue(value)
		if _, ok := allowedSet[canonical]; !ok {
			return nil, fmt.Errorf("unknown bulk-add exclusion %q; allowed values: %s", value, strings.Join(allowed, ", "))
		}
		normalized = append(normalized, canonical)
	}
	return common.Deduplicate(normalized), nil
}

// IsBulkAddExcluded reports whether a node matches the user's protocol or
// transport exclusions. An empty transport means "not applicable" and is
// never excluded by a transport checkbox.
func IsBulkAddExcluded(setting *Setting, protocol, transport string) bool {
	if setting == nil {
		return false
	}
	protocol = NormalizeBulkAddValue(protocol)
	if protocol != "" && containsNormalized(setting.BulkAddExcludedProtocols, protocol) {
		return true
	}
	transport = NormalizeBulkAddValue(transport)
	return transport != "" && containsNormalized(setting.BulkAddExcludedTransports, transport)
}

func containsNormalized(values []string, target string) bool {
	for _, value := range values {
		if NormalizeBulkAddValue(value) == target {
			return true
		}
	}
	return false
}
