// Code generated from https://ukku.io/docs/openapi.yaml. DO NOT EDIT.
package runtime

import (
	"encoding/json"
	"time"
)

type ConfigurationEntry struct {
	ProductID string                      `json:"product_id"`
	Key       string                      `json:"key"`
	ValueType ConfigurationEntryValueType `json:"value_type"`
	Secret    bool                        `json:"secret"`
	Masked    bool                        `json:"masked"`
	Source    ConfigurationEntrySource    `json:"source"`
	Value     json.RawMessage             `json:"value,omitempty"`
}
type ConfigEntry = ConfigurationEntry

type ConfigurationEntryValueType string

const (
	ConfigurationEntryValueTypeString ConfigurationEntryValueType = "string"
	ConfigurationEntryValueTypeInt    ConfigurationEntryValueType = "int"
	ConfigurationEntryValueTypeFloat  ConfigurationEntryValueType = "float"
	ConfigurationEntryValueTypeBool   ConfigurationEntryValueType = "bool"
	ConfigurationEntryValueTypeJson   ConfigurationEntryValueType = "json"
)

func (v ConfigurationEntryValueType) Valid() bool {
	switch v {
	case ConfigurationEntryValueTypeString, ConfigurationEntryValueTypeInt, ConfigurationEntryValueTypeFloat, ConfigurationEntryValueTypeBool, ConfigurationEntryValueTypeJson:
		return true
	}
	return false
}

type ConfigurationEntrySource string

const (
	ConfigurationEntrySourceProductDefault  ConfigurationEntrySource = "product_default"
	ConfigurationEntrySourceLicenseOverride ConfigurationEntrySource = "license_override"
	ConfigurationEntrySourceAPIKeyOverride  ConfigurationEntrySource = "api_key_override"
)

func (v ConfigurationEntrySource) Valid() bool {
	switch v {
	case ConfigurationEntrySourceProductDefault, ConfigurationEntrySourceLicenseOverride, ConfigurationEntrySourceAPIKeyOverride:
		return true
	}
	return false
}

type Ed25519PublicKey struct {
	KeyType string `json:"kty"`
	Curve   string `json:"crv"`
	X       string `json:"x"`
}
type publicJWK = Ed25519PublicKey

type InstanceEnrollment struct {
	InstanceID string            `json:"instance_id"`
	PublicJWK  Ed25519PublicKey  `json:"public_jwk"`
	Thumbprint string            `json:"thumbprint"`
	Proof      string            `json:"proof"`
	Metadata   map[string]string `json:"metadata,omitempty"`
}

type KeyConfigurationRequest struct {
	APIKey string `json:"api_key"`
}

type LeaseResponse struct {
	Instance     RuntimeInstance `json:"instance"`
	Lease        RuntimeLease    `json:"lease"`
	ActiveLeases int64           `json:"active_leases"`
	MaxInstances int64           `json:"max_instances"`
}

type ReleasedLease struct {
	Released bool `json:"released"`
}

type RuntimeConfiguration struct {
	ProductID   string               `json:"product_id"`
	Entries     []ConfigurationEntry `json:"entries"`
	GeneratedAt time.Time            `json:"generated_at"`
	APIKeyID    string               `json:"api_key_id,omitempty"`
	LicenseID   string               `json:"license_id,omitempty"`
}
type Configuration = RuntimeConfiguration

type RuntimeInstance struct {
	ID              string                `json:"id"`
	LineageID       string                `json:"license_lineage_id"`
	Name            string                `json:"name"`
	PublicJWK       Ed25519PublicKey      `json:"public_jwk"`
	Thumbprint      string                `json:"thumbprint"`
	Status          RuntimeInstanceStatus `json:"status"`
	ControlRevision int64                 `json:"control_revision"`
	CreatedAt       time.Time             `json:"created_at"`
	UpdatedAt       time.Time             `json:"updated_at"`
	CurrentLease    *RuntimeLease         `json:"current_lease,omitempty"`
	LastSeenAt      *time.Time            `json:"last_seen_at,omitempty"`
	RevokedAt       *time.Time            `json:"revoked_at,omitempty"`
}

type RuntimeInstanceStatus string

const (
	RuntimeInstanceStatusActive  RuntimeInstanceStatus = "active"
	RuntimeInstanceStatusRevoked RuntimeInstanceStatus = "revoked"
)

func (v RuntimeInstanceStatus) Valid() bool {
	switch v {
	case RuntimeInstanceStatusActive, RuntimeInstanceStatusRevoked:
		return true
	}
	return false
}

type RuntimeKeySet struct {
	Keys []RuntimeResponseKey `json:"keys"`
}

type RuntimeLease struct {
	ID         string    `json:"id"`
	InstanceID string    `json:"runtime_instance_id"`
	LineageID  string    `json:"license_lineage_id"`
	LicenseID  string    `json:"license_id"`
	IssuedAt   time.Time `json:"issued_at"`
	ExpiresAt  time.Time `json:"expires_at"`
}
type Lease = RuntimeLease

type RuntimeResponseKey struct {
	KeyID     string `json:"kid"`
	KeyType   string `json:"kty"`
	Curve     string `json:"crv"`
	X         string `json:"x"`
	Algorithm string `json:"alg"`
	Use       string `json:"use"`
}

type ValidationDecision struct {
	Valid              *bool                      `json:"valid"`
	Reason             string                     `json:"reason"`
	AuthorizationToken string                     `json:"authorization_token,omitempty"`
	ConsumerID         string                     `json:"consumer_id,omitempty"`
	KeyID              string                     `json:"key_id,omitempty"`
	KeyKind            *ValidationDecisionKeyKind `json:"key_kind,omitempty"`
}

type ValidationDecisionKeyKind string

const (
	ValidationDecisionKeyKindSecret      ValidationDecisionKeyKind = "secret"
	ValidationDecisionKeyKindPublishable ValidationDecisionKeyKind = "publishable"
)

func (v ValidationDecisionKeyKind) Valid() bool {
	switch v {
	case ValidationDecisionKeyKindSecret, ValidationDecisionKeyKindPublishable:
		return true
	}
	return false
}

type ValidationRequestBody struct {
	APIKey                    string                        `json:"api_key"`
	Scope                     string                        `json:"scope"`
	AuthorizationToken        string                        `json:"authorization_token,omitempty"`
	ClientIP                  string                        `json:"client_ip,omitempty"`
	ConsumerID                string                        `json:"consumer_id,omitempty"`
	IssueAuthorizationSeconds *int64                        `json:"issue_authorization_seconds,omitempty"`
	KeyKind                   *ValidationRequestBodyKeyKind `json:"key_kind,omitempty"`
	OperationID               string                        `json:"operation_id,omitempty"`
	Origin                    string                        `json:"origin,omitempty"`
	RemoteIP                  string                        `json:"remote_ip,omitempty"`
}

type ValidationRequestBodyKeyKind string

const (
	ValidationRequestBodyKeyKindSecret      ValidationRequestBodyKeyKind = "secret"
	ValidationRequestBodyKeyKindPublishable ValidationRequestBodyKeyKind = "publishable"
)

func (v ValidationRequestBodyKeyKind) Valid() bool {
	switch v {
	case ValidationRequestBodyKeyKindSecret, ValidationRequestBodyKeyKindPublishable:
		return true
	}
	return false
}
