package plugin

import (
	"fmt"
	"time"
)

// Protocol version constants define the plugin protocol versions supported.
// The protocol version controls the RPC interface between host and plugin.
// Breaking changes require a new protocol version.
const (
	// ProtocolVersion1 is the initial plugin protocol version
	// Supports: Init, Execute, Capabilities, Metadata, ProtocolVersion, Shutdown
	ProtocolVersion1 = 1

	// CurrentProtocolVersion is the protocol version used by this implementation
	CurrentProtocolVersion = ProtocolVersion1

	// MinSupportedProtocolVersion is the minimum protocol version supported
	// Plugins with older versions cannot be loaded
	MinSupportedProtocolVersion = 1

	// MaxSupportedProtocolVersion is the maximum protocol version supported
	// Plugins with newer versions cannot be loaded (yet)
	MaxSupportedProtocolVersion = 1
)

// ProtocolNegotiator handles protocol version negotiation between host and plugin.
// It determines if the host and plugin can communicate based on their protocol versions.
type ProtocolNegotiator interface {
	// NegotiateVersion determines the protocol version to use for communication.
	// Takes the host's supported version and the plugin's supported version.
	// Returns the negotiated version to use, or an error if incompatible.
	NegotiateVersion(hostVersion int, pluginVersion int) (int, error)
}

// DefaultProtocolNegotiator implements the default version negotiation strategy.
// It uses the minimum of the host and plugin versions, as long as both are
// within the supported range.
type DefaultProtocolNegotiator struct{}

// NewDefaultProtocolNegotiator creates a new default protocol negotiator
func NewDefaultProtocolNegotiator() *DefaultProtocolNegotiator {
	return &DefaultProtocolNegotiator{}
}

// NegotiateVersion implements protocol version negotiation
func (n *DefaultProtocolNegotiator) NegotiateVersion(hostVersion int, pluginVersion int) (int, error) {
	// Validate host version
	if hostVersion < MinSupportedProtocolVersion {
		return 0, fmt.Errorf("host protocol version %d is too old (minimum: %d)",
			hostVersion, MinSupportedProtocolVersion)
	}
	if hostVersion > MaxSupportedProtocolVersion {
		return 0, fmt.Errorf("host protocol version %d is too new (maximum: %d)",
			hostVersion, MaxSupportedProtocolVersion)
	}

	// Validate plugin version
	if pluginVersion < MinSupportedProtocolVersion {
		return 0, ErrPluginVersionTooOld
	}
	if pluginVersion > MaxSupportedProtocolVersion {
		return 0, ErrPluginVersionTooNew
	}

	// Use the minimum version that both support
	negotiatedVersion := hostVersion
	if pluginVersion < hostVersion {
		negotiatedVersion = pluginVersion
	}

	return negotiatedVersion, nil
}

// ProtocolInfo provides information about protocol version compatibility
type ProtocolInfo struct {
	// CurrentVersion is the protocol version in use
	CurrentVersion int `json:"current_version"`

	// MinVersion is the minimum supported version
	MinVersion int `json:"min_version"`

	// MaxVersion is the maximum supported version
	MaxVersion int `json:"max_version"`

	// SupportedVersions lists all supported versions
	SupportedVersions []int `json:"supported_versions"`

	// Changelog describes changes between versions
	Changelog map[int]string `json:"changelog"`
}

// GetProtocolInfo returns information about the current protocol
func GetProtocolInfo() *ProtocolInfo {
	return &ProtocolInfo{
		CurrentVersion:    CurrentProtocolVersion,
		MinVersion:        MinSupportedProtocolVersion,
		MaxVersion:        MaxSupportedProtocolVersion,
		SupportedVersions: []int{ProtocolVersion1},
		Changelog: map[int]string{
			ProtocolVersion1: "Initial protocol version with core plugin interface",
		},
	}
}

// IsVersionSupported checks if a protocol version is supported
func IsVersionSupported(version int) bool {
	return version >= MinSupportedProtocolVersion && version <= MaxSupportedProtocolVersion
}

// VersionString returns a human-readable protocol version string
func VersionString(version int) string {
	return fmt.Sprintf("v%d", version)
}

// ValidateProtocolVersion validates that a version is within supported range
func ValidateProtocolVersion(version int) error {
	if version < MinSupportedProtocolVersion {
		return ErrPluginVersionTooOld
	}
	if version > MaxSupportedProtocolVersion {
		return ErrPluginVersionTooNew
	}
	return nil
}

// ProtocolFeatures describes features available in each protocol version
type ProtocolFeatures struct {
	// Version is the protocol version these features apply to
	Version int `json:"version"`

	// SupportsAsync indicates if async operations are supported
	SupportsAsync bool `json:"supports_async"`

	// SupportsStreaming indicates if streaming RPC is supported
	SupportsStreaming bool `json:"supports_streaming"`

	// SupportsContext indicates if context is passed to operations
	SupportsContext bool `json:"supports_context"`

	// SupportsHostInterface indicates if host interface is available
	SupportsHostInterface bool `json:"supports_host_interface"`

	// MaxPayloadSize is the maximum RPC payload size in bytes
	// Zero means no limit
	MaxPayloadSize int64 `json:"max_payload_size"`
}

// GetProtocolFeatures returns the features for a specific protocol version
func GetProtocolFeatures(version int) (*ProtocolFeatures, error) {
	if !IsVersionSupported(version) {
		return nil, fmt.Errorf("unsupported protocol version: %d", version)
	}

	switch version {
	case ProtocolVersion1:
		return &ProtocolFeatures{
			Version:               ProtocolVersion1,
			SupportsAsync:         false, // Reserved for future versions
			SupportsStreaming:     false, // Reserved for future versions
			SupportsContext:       true,
			SupportsHostInterface: true,
			MaxPayloadSize:        10 * 1024 * 1024, // 10 MB
		}, nil
	default:
		return nil, fmt.Errorf("unknown protocol version: %d", version)
	}
}

// ProtocolCompatibility represents compatibility between two protocol versions
type ProtocolCompatibility int

const (
	// CompatibilityFull indicates full compatibility (same version)
	CompatibilityFull ProtocolCompatibility = iota

	// CompatibilityPartial indicates partial compatibility (different but supported)
	CompatibilityPartial

	// CompatibilityNone indicates no compatibility (unsupported)
	CompatibilityNone
)

// String returns the string representation of compatibility level
func (pc ProtocolCompatibility) String() string {
	switch pc {
	case CompatibilityFull:
		return "full"
	case CompatibilityPartial:
		return "partial"
	case CompatibilityNone:
		return "none"
	default:
		return "unknown"
	}
}

// CheckCompatibility determines compatibility between two protocol versions
func CheckCompatibility(hostVersion, pluginVersion int) ProtocolCompatibility {
	// Both versions must be supported
	if !IsVersionSupported(hostVersion) || !IsVersionSupported(pluginVersion) {
		return CompatibilityNone
	}

	// Same version = full compatibility
	if hostVersion == pluginVersion {
		return CompatibilityFull
	}

	// Different but both supported = partial compatibility
	return CompatibilityPartial
}

// ProtocolMigration describes how to migrate from one protocol version to another
type ProtocolMigration struct {
	// FromVersion is the source protocol version
	FromVersion int `json:"from_version"`

	// ToVersion is the target protocol version
	ToVersion int `json:"to_version"`

	// BreakingChanges lists incompatible changes
	BreakingChanges []string `json:"breaking_changes"`

	// AddedFeatures lists new features
	AddedFeatures []string `json:"added_features"`

	// RemovedFeatures lists removed features
	RemovedFeatures []string `json:"removed_features"`

	// MigrationGuide provides migration instructions
	MigrationGuide string `json:"migration_guide"`
}

// GetProtocolMigration returns migration information between versions
func GetProtocolMigration(fromVersion, toVersion int) (*ProtocolMigration, error) {
	if !IsVersionSupported(fromVersion) || !IsVersionSupported(toVersion) {
		return nil, fmt.Errorf("unsupported protocol version")
	}

	// Currently only v1 exists, so no migrations yet
	if fromVersion == toVersion {
		return &ProtocolMigration{
			FromVersion:     fromVersion,
			ToVersion:       toVersion,
			BreakingChanges: []string{},
			AddedFeatures:   []string{},
			RemovedFeatures: []string{},
			MigrationGuide:  "No migration needed (same version)",
		}, nil
	}

	return nil, fmt.Errorf("migration from v%d to v%d not defined", fromVersion, toVersion)
}

// ProtocolHandshake represents the initial handshake between host and plugin
type ProtocolHandshake struct {
	// HostVersion is the protocol version the host supports
	HostVersion int `json:"host_version"`

	// PluginVersion is the protocol version the plugin supports
	PluginVersion int `json:"plugin_version"`

	// NegotiatedVersion is the version agreed upon for communication
	NegotiatedVersion int `json:"negotiated_version"`

	// HostName is the host application name
	HostName string `json:"host_name"`

	// PluginName is the plugin name
	PluginName string `json:"plugin_name"`

	// Timestamp is when the handshake occurred
	Timestamp int64 `json:"timestamp"`
}

// PerformHandshake executes the protocol handshake between host and plugin
func PerformHandshake(hostVersion int, hostName string, pluginVersion int, pluginName string) (*ProtocolHandshake, error) {
	negotiator := NewDefaultProtocolNegotiator()
	negotiatedVersion, err := negotiator.NegotiateVersion(hostVersion, pluginVersion)
	if err != nil {
		return nil, fmt.Errorf("protocol negotiation failed: %w", err)
	}

	return &ProtocolHandshake{
		HostVersion:       hostVersion,
		PluginVersion:     pluginVersion,
		NegotiatedVersion: negotiatedVersion,
		HostName:          hostName,
		PluginName:        pluginName,
		Timestamp:         nowUnixTimestamp(),
	}, nil
}

// timeNow returns the current time
// Separated for easier testing
var timeNow = time.Now

// nowUnixTimestamp returns the current Unix timestamp
// Separated for easier testing
var nowUnixTimestamp = func() int64 {
	return timeNow().Unix()
}

// Protocol-related errors
var (
	// ErrPluginVersionTooOld indicates the plugin protocol version is too old
	ErrPluginVersionTooOld = fmt.Errorf("plugin protocol version is too old (minimum: %d)", MinSupportedProtocolVersion)

	// ErrPluginVersionTooNew indicates the plugin protocol version is too new
	ErrPluginVersionTooNew = fmt.Errorf("plugin protocol version is too new (maximum: %d)", MaxSupportedProtocolVersion)

	// ErrIncompatibleProtocol indicates the host and plugin protocols are incompatible
	ErrIncompatibleProtocol = fmt.Errorf("incompatible protocol versions")
)
