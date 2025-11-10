package plugin

import (
	"fmt"
	"time"

	"github.com/kousha/gometa/errors"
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
		return 0, errors.NewInvalidInput("host protocol version", "version is too old").
			WithContext("host_version", hostVersion).
			WithContext("minimum_version", MinSupportedProtocolVersion).
			WithModule("plugin").
			WithOperation("DefaultProtocolNegotiator.NegotiateVersion")
	}
	if hostVersion > MaxSupportedProtocolVersion {
		return 0, errors.NewInvalidInput("host protocol version", "version is too new").
			WithContext("host_version", hostVersion).
			WithContext("maximum_version", MaxSupportedProtocolVersion).
			WithModule("plugin").
			WithOperation("DefaultProtocolNegotiator.NegotiateVersion")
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
		return nil, errors.NewInvalidInput("protocol version", "unsupported protocol version").
			WithContext("version", version).
			WithModule("plugin").
			WithOperation("GetProtocolFeatures")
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
		return nil, errors.NewInvalidInput("protocol version", "unknown protocol version").
			WithContext("version", version).
			WithModule("plugin").
			WithOperation("GetProtocolFeatures")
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
		return nil, errors.NewInvalidInput("protocol version", "unsupported protocol version").
			WithContext("from_version", fromVersion).
			WithContext("to_version", toVersion).
			WithModule("plugin").
			WithOperation("GetProtocolMigration")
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

	return nil, errors.NewNotFound("protocol migration", fmt.Sprintf("v%d to v%d", fromVersion, toVersion)).
		WithContext("from_version", fromVersion).
		WithContext("to_version", toVersion).
		WithModule("plugin").
		WithOperation("GetProtocolMigration")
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
		return nil, errors.WrapInternal(err, "protocol negotiation failed").
			WithContext("host_version", hostVersion).
			WithContext("plugin_version", pluginVersion).
			WithModule("plugin").
			WithOperation("PerformHandshake")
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
	ErrPluginVersionTooOld = errors.NewInvalidInput("plugin protocol version", "version is too old").
				WithContext("minimum_version", MinSupportedProtocolVersion).
				WithModule("plugin").
				WithOperation("ProtocolNegotiation")

	// ErrPluginVersionTooNew indicates the plugin protocol version is too new
	ErrPluginVersionTooNew = errors.NewInvalidInput("plugin protocol version", "version is too new").
				WithContext("maximum_version", MaxSupportedProtocolVersion).
				WithModule("plugin").
				WithOperation("ProtocolNegotiation")

	// ErrIncompatibleProtocol indicates the host and plugin protocols are incompatible
	ErrIncompatibleProtocol = errors.NewInvalidInput("protocol versions", "incompatible protocol versions").
				WithModule("plugin").
				WithOperation("ProtocolNegotiation")
)
