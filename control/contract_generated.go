// Code generated from https://ukku.io/docs/openapi.yaml. DO NOT EDIT.
package control

import (
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"net/http"
	"net/url"
)

const (
	APIVersion    = "2026-12-12"
	versionHeader = "Ukku-Version"
)

type APIErrorLevel string

const (
	APIErrorLevelConfirmation  APIErrorLevel = "confirmation"
	APIErrorLevelJustification APIErrorLevel = "justification"
)

type APIKeyCreationKind string

const (
	APIKeyCreationKindSecret      APIKeyCreationKind = "secret"
	APIKeyCreationKindPublishable APIKeyCreationKind = "publishable"
)

type APIKeyEffectiveAccess string

const (
	APIKeyEffectiveAccessAllowed APIKeyEffectiveAccess = "allowed"
	APIKeyEffectiveAccessBlocked APIKeyEffectiveAccess = "blocked"
)

type APIKeyKind string

const (
	APIKeyKindSecret      APIKeyKind = "secret"
	APIKeyKindPublishable APIKeyKind = "publishable"
)

type APIKeyStatus string

const (
	APIKeyStatusActive          APIKeyStatus = "active"
	APIKeyStatusPendingRotation APIKeyStatus = "pending_rotation"
	APIKeyStatusSuspended       APIKeyStatus = "suspended"
	APIKeyStatusRevoked         APIKeyStatus = "revoked"
	APIKeyStatusExpired         APIKeyStatus = "expired"
)

type AuthorizationSimulationKind string

const (
	AuthorizationSimulationKindSecret      AuthorizationSimulationKind = "secret"
	AuthorizationSimulationKindPublishable AuthorizationSimulationKind = "publishable"
)

type ChangePreviewRequestOperation string

const (
	ChangePreviewRequestOperationUpdate           ChangePreviewRequestOperation = "update"
	ChangePreviewRequestOperationDelete           ChangePreviewRequestOperation = "delete"
	ChangePreviewRequestOperationUpsert           ChangePreviewRequestOperation = "upsert"
	ChangePreviewRequestOperationGrant            ChangePreviewRequestOperation = "grant"
	ChangePreviewRequestOperationConfigure        ChangePreviewRequestOperation = "configure"
	ChangePreviewRequestOperationRotate           ChangePreviewRequestOperation = "rotate"
	ChangePreviewRequestOperationCompleteRotation ChangePreviewRequestOperation = "complete_rotation"
	ChangePreviewRequestOperationSuspend          ChangePreviewRequestOperation = "suspend"
	ChangePreviewRequestOperationActivate         ChangePreviewRequestOperation = "activate"
	ChangePreviewRequestOperationExpire           ChangePreviewRequestOperation = "expire"
	ChangePreviewRequestOperationRevoke           ChangePreviewRequestOperation = "revoke"
)

type ChangePreviewRequestResourceType string

const (
	ChangePreviewRequestResourceTypeProduct            ChangePreviewRequestResourceType = "product"
	ChangePreviewRequestResourceTypeConsumer           ChangePreviewRequestResourceType = "consumer"
	ChangePreviewRequestResourceTypeAPIKey             ChangePreviewRequestResourceType = "api_key"
	ChangePreviewRequestResourceTypeRateLimitPolicy    ChangePreviewRequestResourceType = "rate_limit_policy"
	ChangePreviewRequestResourceTypeUsageLimitPolicy   ChangePreviewRequestResourceType = "usage_limit_policy"
	ChangePreviewRequestResourceTypeConsumerUserAccess ChangePreviewRequestResourceType = "consumer_user_access"
	ChangePreviewRequestResourceTypeUser               ChangePreviewRequestResourceType = "user"
)

type ConfigurationEntrySource string

const (
	ConfigurationEntrySourceProductDefault  ConfigurationEntrySource = "product_default"
	ConfigurationEntrySourceLicenseOverride ConfigurationEntrySource = "license_override"
	ConfigurationEntrySourceAPIKeyOverride  ConfigurationEntrySource = "api_key_override"
)

type ConfigurationEntryValueType string

const (
	ConfigurationEntryValueTypeString ConfigurationEntryValueType = "string"
	ConfigurationEntryValueTypeInt    ConfigurationEntryValueType = "int"
	ConfigurationEntryValueTypeFloat  ConfigurationEntryValueType = "float"
	ConfigurationEntryValueTypeBool   ConfigurationEntryValueType = "bool"
	ConfigurationEntryValueTypeJson   ConfigurationEntryValueType = "json"
)

type ConsumerStatus string

const (
	ConsumerStatusActive    ConsumerStatus = "active"
	ConsumerStatusSuspended ConsumerStatus = "suspended"
)

type DashboardSessionWriteSessionKind string

const (
	DashboardSessionWriteSessionKindInteractive DashboardSessionWriteSessionKind = "interactive"
	DashboardSessionWriteSessionKindRestored    DashboardSessionWriteSessionKind = "restored"
)

type DeleteRateLimitPolicySubject string

const (
	DeleteRateLimitPolicySubjectAPIKey DeleteRateLimitPolicySubject = "api_key"
)

type DeliveryStatus string

const (
	DeliveryStatusPending    DeliveryStatus = "pending"
	DeliveryStatusActivating DeliveryStatus = "activating"
	DeliveryStatusRedeemed   DeliveryStatus = "redeemed"
	DeliveryStatusExpired    DeliveryStatus = "expired"
	DeliveryStatusRevoked    DeliveryStatus = "revoked"
)

type Environment string

const (
	EnvironmentSandbox    Environment = "sandbox"
	EnvironmentProduction Environment = "production"
)

type EventBridgeDestinationProvider string

const (
	EventBridgeDestinationProviderAwsEventbridge EventBridgeDestinationProvider = "aws_eventbridge"
)

type ExportAuditEventsFormat string

const (
	ExportAuditEventsFormatCsv  ExportAuditEventsFormat = "csv"
	ExportAuditEventsFormatJson ExportAuditEventsFormat = "json"
)

type ExportAuditEventsResourceType string

const (
	ExportAuditEventsResourceTypeProduct             ExportAuditEventsResourceType = "product"
	ExportAuditEventsResourceTypeProductContract     ExportAuditEventsResourceType = "product_contract"
	ExportAuditEventsResourceTypeAPIKey              ExportAuditEventsResourceType = "api_key"
	ExportAuditEventsResourceTypeConsumer            ExportAuditEventsResourceType = "consumer"
	ExportAuditEventsResourceTypeIncident            ExportAuditEventsResourceType = "incident"
	ExportAuditEventsResourceTypeLicense             ExportAuditEventsResourceType = "license"
	ExportAuditEventsResourceTypeNotificationChannel ExportAuditEventsResourceType = "notification_channel"
	ExportAuditEventsResourceTypeNotificationRule    ExportAuditEventsResourceType = "notification_rule"
	ExportAuditEventsResourceTypeUser                ExportAuditEventsResourceType = "user"
	ExportAuditEventsResourceTypeUsageLimitPolicy    ExportAuditEventsResourceType = "usage_limit_policy"
	ExportAuditEventsResourceTypeOrganization        ExportAuditEventsResourceType = "organization"
	ExportAuditEventsResourceTypeMembership          ExportAuditEventsResourceType = "membership"
	ExportAuditEventsResourceTypeInvitation          ExportAuditEventsResourceType = "invitation"
	ExportAuditEventsResourceTypeServiceCredential   ExportAuditEventsResourceType = "service_credential"
	ExportAuditEventsResourceTypePlatform            ExportAuditEventsResourceType = "platform"
	ExportAuditEventsResourceTypeDemo                ExportAuditEventsResourceType = "demo"
)

type ExportOperatorAuditEventsFormat string

const (
	ExportOperatorAuditEventsFormatCsv  ExportOperatorAuditEventsFormat = "csv"
	ExportOperatorAuditEventsFormatJson ExportOperatorAuditEventsFormat = "json"
)

type ExportOperatorAuditEventsResourceType string

const (
	ExportOperatorAuditEventsResourceTypeProduct             ExportOperatorAuditEventsResourceType = "product"
	ExportOperatorAuditEventsResourceTypeProductContract     ExportOperatorAuditEventsResourceType = "product_contract"
	ExportOperatorAuditEventsResourceTypeAPIKey              ExportOperatorAuditEventsResourceType = "api_key"
	ExportOperatorAuditEventsResourceTypeConsumer            ExportOperatorAuditEventsResourceType = "consumer"
	ExportOperatorAuditEventsResourceTypeIncident            ExportOperatorAuditEventsResourceType = "incident"
	ExportOperatorAuditEventsResourceTypeLicense             ExportOperatorAuditEventsResourceType = "license"
	ExportOperatorAuditEventsResourceTypeNotificationChannel ExportOperatorAuditEventsResourceType = "notification_channel"
	ExportOperatorAuditEventsResourceTypeNotificationRule    ExportOperatorAuditEventsResourceType = "notification_rule"
	ExportOperatorAuditEventsResourceTypeUser                ExportOperatorAuditEventsResourceType = "user"
	ExportOperatorAuditEventsResourceTypeUsageLimitPolicy    ExportOperatorAuditEventsResourceType = "usage_limit_policy"
	ExportOperatorAuditEventsResourceTypeOrganization        ExportOperatorAuditEventsResourceType = "organization"
	ExportOperatorAuditEventsResourceTypeMembership          ExportOperatorAuditEventsResourceType = "membership"
	ExportOperatorAuditEventsResourceTypeInvitation          ExportOperatorAuditEventsResourceType = "invitation"
	ExportOperatorAuditEventsResourceTypeServiceCredential   ExportOperatorAuditEventsResourceType = "service_credential"
	ExportOperatorAuditEventsResourceTypePlatform            ExportOperatorAuditEventsResourceType = "platform"
	ExportOperatorAuditEventsResourceTypeDemo                ExportOperatorAuditEventsResourceType = "demo"
)

type ExportUsageAggregatesFormat string

const (
	ExportUsageAggregatesFormatCsv  ExportUsageAggregatesFormat = "csv"
	ExportUsageAggregatesFormatJson ExportUsageAggregatesFormat = "json"
)

type ExportUsageAggregatesOutcome string

const (
	ExportUsageAggregatesOutcomeAccepted ExportUsageAggregatesOutcome = "accepted"
	ExportUsageAggregatesOutcomeRejected ExportUsageAggregatesOutcome = "rejected"
)

type ExportValidationEventsFormat string

const (
	ExportValidationEventsFormatCsv  ExportValidationEventsFormat = "csv"
	ExportValidationEventsFormatJson ExportValidationEventsFormat = "json"
)

type ExportValidationEventsOutcome string

const (
	ExportValidationEventsOutcomeAccepted ExportValidationEventsOutcome = "accepted"
	ExportValidationEventsOutcomeRejected ExportValidationEventsOutcome = "rejected"
)

type GetAnalyticsBreakdownOutcome string

const (
	GetAnalyticsBreakdownOutcomeAccepted GetAnalyticsBreakdownOutcome = "accepted"
	GetAnalyticsBreakdownOutcomeRejected GetAnalyticsBreakdownOutcome = "rejected"
)

type GetAnalyticsSummaryOutcome string

const (
	GetAnalyticsSummaryOutcomeAccepted GetAnalyticsSummaryOutcome = "accepted"
	GetAnalyticsSummaryOutcomeRejected GetAnalyticsSummaryOutcome = "rejected"
)

type GetOperationalReportOutcome string

const (
	GetOperationalReportOutcomeAccepted GetOperationalReportOutcome = "accepted"
	GetOperationalReportOutcomeRejected GetOperationalReportOutcome = "rejected"
)

type GetProductReportOutcome string

const (
	GetProductReportOutcomeAccepted GetProductReportOutcome = "accepted"
	GetProductReportOutcomeRejected GetProductReportOutcome = "rejected"
)

type IncidentCreationSeverity string

const (
	IncidentCreationSeverityLow      IncidentCreationSeverity = "low"
	IncidentCreationSeverityMedium   IncidentCreationSeverity = "medium"
	IncidentCreationSeverityHigh     IncidentCreationSeverity = "high"
	IncidentCreationSeverityCritical IncidentCreationSeverity = "critical"
)

type IncidentSeverity string

const (
	IncidentSeverityLow      IncidentSeverity = "low"
	IncidentSeverityMedium   IncidentSeverity = "medium"
	IncidentSeverityHigh     IncidentSeverity = "high"
	IncidentSeverityCritical IncidentSeverity = "critical"
)

type IncidentStatus string

const (
	IncidentStatusOpen         IncidentStatus = "open"
	IncidentStatusAcknowledged IncidentStatus = "acknowledged"
	IncidentStatusResolved     IncidentStatus = "resolved"
)

type LicenseLineageStatus string

const (
	LicenseLineageStatusPendingActivation LicenseLineageStatus = "pending_activation"
	LicenseLineageStatusActive            LicenseLineageStatus = "active"
	LicenseLineageStatusRevoked           LicenseLineageStatus = "revoked"
)

type LicenseMode string

const (
	LicenseModeOnline  LicenseMode = "online"
	LicenseModeOutpost LicenseMode = "outpost"
)

type LicenseStatus string

const (
	LicenseStatusPendingActivation LicenseStatus = "pending_activation"
	LicenseStatusIssued            LicenseStatus = "issued"
	LicenseStatusRevoked           LicenseStatus = "revoked"
)

type ListAPIKeyAuditEventsResourceType string

const (
	ListAPIKeyAuditEventsResourceTypeProduct             ListAPIKeyAuditEventsResourceType = "product"
	ListAPIKeyAuditEventsResourceTypeProductContract     ListAPIKeyAuditEventsResourceType = "product_contract"
	ListAPIKeyAuditEventsResourceTypeAPIKey              ListAPIKeyAuditEventsResourceType = "api_key"
	ListAPIKeyAuditEventsResourceTypeConsumer            ListAPIKeyAuditEventsResourceType = "consumer"
	ListAPIKeyAuditEventsResourceTypeIncident            ListAPIKeyAuditEventsResourceType = "incident"
	ListAPIKeyAuditEventsResourceTypeLicense             ListAPIKeyAuditEventsResourceType = "license"
	ListAPIKeyAuditEventsResourceTypeNotificationChannel ListAPIKeyAuditEventsResourceType = "notification_channel"
	ListAPIKeyAuditEventsResourceTypeNotificationRule    ListAPIKeyAuditEventsResourceType = "notification_rule"
	ListAPIKeyAuditEventsResourceTypeUser                ListAPIKeyAuditEventsResourceType = "user"
	ListAPIKeyAuditEventsResourceTypeUsageLimitPolicy    ListAPIKeyAuditEventsResourceType = "usage_limit_policy"
	ListAPIKeyAuditEventsResourceTypeOrganization        ListAPIKeyAuditEventsResourceType = "organization"
	ListAPIKeyAuditEventsResourceTypeMembership          ListAPIKeyAuditEventsResourceType = "membership"
	ListAPIKeyAuditEventsResourceTypeInvitation          ListAPIKeyAuditEventsResourceType = "invitation"
	ListAPIKeyAuditEventsResourceTypeServiceCredential   ListAPIKeyAuditEventsResourceType = "service_credential"
	ListAPIKeyAuditEventsResourceTypePlatform            ListAPIKeyAuditEventsResourceType = "platform"
	ListAPIKeyAuditEventsResourceTypeDemo                ListAPIKeyAuditEventsResourceType = "demo"
)

type ListAPIKeysEffectiveAccess string

const (
	ListAPIKeysEffectiveAccessAllowed ListAPIKeysEffectiveAccess = "allowed"
	ListAPIKeysEffectiveAccessBlocked ListAPIKeysEffectiveAccess = "blocked"
)

type ListAPIKeysKind string

const (
	ListAPIKeysKindSecret      ListAPIKeysKind = "secret"
	ListAPIKeysKindPublishable ListAPIKeysKind = "publishable"
)

type ListAPIKeysStatus string

const (
	ListAPIKeysStatusActive           ListAPIKeysStatus = "active"
	ListAPIKeysStatusSuspended        ListAPIKeysStatus = "suspended"
	ListAPIKeysStatusPendingRotation  ListAPIKeysStatus = "pending_rotation"
	ListAPIKeysStatusRevoked          ListAPIKeysStatus = "revoked"
	ListAPIKeysStatusExpired          ListAPIKeysStatus = "expired"
	ListAPIKeysStatusActiveOrRotating ListAPIKeysStatus = "active_or_rotating"
)

type ListAuditEventsResourceType string

const (
	ListAuditEventsResourceTypeProduct             ListAuditEventsResourceType = "product"
	ListAuditEventsResourceTypeProductContract     ListAuditEventsResourceType = "product_contract"
	ListAuditEventsResourceTypeAPIKey              ListAuditEventsResourceType = "api_key"
	ListAuditEventsResourceTypeConsumer            ListAuditEventsResourceType = "consumer"
	ListAuditEventsResourceTypeIncident            ListAuditEventsResourceType = "incident"
	ListAuditEventsResourceTypeLicense             ListAuditEventsResourceType = "license"
	ListAuditEventsResourceTypeNotificationChannel ListAuditEventsResourceType = "notification_channel"
	ListAuditEventsResourceTypeNotificationRule    ListAuditEventsResourceType = "notification_rule"
	ListAuditEventsResourceTypeUser                ListAuditEventsResourceType = "user"
	ListAuditEventsResourceTypeUsageLimitPolicy    ListAuditEventsResourceType = "usage_limit_policy"
	ListAuditEventsResourceTypeOrganization        ListAuditEventsResourceType = "organization"
	ListAuditEventsResourceTypeMembership          ListAuditEventsResourceType = "membership"
	ListAuditEventsResourceTypeInvitation          ListAuditEventsResourceType = "invitation"
	ListAuditEventsResourceTypeServiceCredential   ListAuditEventsResourceType = "service_credential"
	ListAuditEventsResourceTypePlatform            ListAuditEventsResourceType = "platform"
	ListAuditEventsResourceTypeDemo                ListAuditEventsResourceType = "demo"
)

type ListConsumerAuditEventsResourceType string

const (
	ListConsumerAuditEventsResourceTypeProduct             ListConsumerAuditEventsResourceType = "product"
	ListConsumerAuditEventsResourceTypeProductContract     ListConsumerAuditEventsResourceType = "product_contract"
	ListConsumerAuditEventsResourceTypeAPIKey              ListConsumerAuditEventsResourceType = "api_key"
	ListConsumerAuditEventsResourceTypeConsumer            ListConsumerAuditEventsResourceType = "consumer"
	ListConsumerAuditEventsResourceTypeIncident            ListConsumerAuditEventsResourceType = "incident"
	ListConsumerAuditEventsResourceTypeLicense             ListConsumerAuditEventsResourceType = "license"
	ListConsumerAuditEventsResourceTypeNotificationChannel ListConsumerAuditEventsResourceType = "notification_channel"
	ListConsumerAuditEventsResourceTypeNotificationRule    ListConsumerAuditEventsResourceType = "notification_rule"
	ListConsumerAuditEventsResourceTypeUser                ListConsumerAuditEventsResourceType = "user"
	ListConsumerAuditEventsResourceTypeUsageLimitPolicy    ListConsumerAuditEventsResourceType = "usage_limit_policy"
	ListConsumerAuditEventsResourceTypeOrganization        ListConsumerAuditEventsResourceType = "organization"
	ListConsumerAuditEventsResourceTypeMembership          ListConsumerAuditEventsResourceType = "membership"
	ListConsumerAuditEventsResourceTypeInvitation          ListConsumerAuditEventsResourceType = "invitation"
	ListConsumerAuditEventsResourceTypeServiceCredential   ListConsumerAuditEventsResourceType = "service_credential"
	ListConsumerAuditEventsResourceTypePlatform            ListConsumerAuditEventsResourceType = "platform"
	ListConsumerAuditEventsResourceTypeDemo                ListConsumerAuditEventsResourceType = "demo"
)

type ListConsumersStatus string

const (
	ListConsumersStatusActive    ListConsumersStatus = "active"
	ListConsumersStatusSuspended ListConsumersStatus = "suspended"
)

type ListIncidentAuditEventsResourceType string

const (
	ListIncidentAuditEventsResourceTypeProduct             ListIncidentAuditEventsResourceType = "product"
	ListIncidentAuditEventsResourceTypeProductContract     ListIncidentAuditEventsResourceType = "product_contract"
	ListIncidentAuditEventsResourceTypeAPIKey              ListIncidentAuditEventsResourceType = "api_key"
	ListIncidentAuditEventsResourceTypeConsumer            ListIncidentAuditEventsResourceType = "consumer"
	ListIncidentAuditEventsResourceTypeIncident            ListIncidentAuditEventsResourceType = "incident"
	ListIncidentAuditEventsResourceTypeLicense             ListIncidentAuditEventsResourceType = "license"
	ListIncidentAuditEventsResourceTypeNotificationChannel ListIncidentAuditEventsResourceType = "notification_channel"
	ListIncidentAuditEventsResourceTypeNotificationRule    ListIncidentAuditEventsResourceType = "notification_rule"
	ListIncidentAuditEventsResourceTypeUser                ListIncidentAuditEventsResourceType = "user"
	ListIncidentAuditEventsResourceTypeUsageLimitPolicy    ListIncidentAuditEventsResourceType = "usage_limit_policy"
	ListIncidentAuditEventsResourceTypeOrganization        ListIncidentAuditEventsResourceType = "organization"
	ListIncidentAuditEventsResourceTypeMembership          ListIncidentAuditEventsResourceType = "membership"
	ListIncidentAuditEventsResourceTypeInvitation          ListIncidentAuditEventsResourceType = "invitation"
	ListIncidentAuditEventsResourceTypeServiceCredential   ListIncidentAuditEventsResourceType = "service_credential"
	ListIncidentAuditEventsResourceTypePlatform            ListIncidentAuditEventsResourceType = "platform"
	ListIncidentAuditEventsResourceTypeDemo                ListIncidentAuditEventsResourceType = "demo"
)

type ListIncidentsSeverity string

const (
	ListIncidentsSeverityLow      ListIncidentsSeverity = "low"
	ListIncidentsSeverityMedium   ListIncidentsSeverity = "medium"
	ListIncidentsSeverityHigh     ListIncidentsSeverity = "high"
	ListIncidentsSeverityCritical ListIncidentsSeverity = "critical"
)

type ListIncidentsStatus string

const (
	ListIncidentsStatusOpen         ListIncidentsStatus = "open"
	ListIncidentsStatusAcknowledged ListIncidentsStatus = "acknowledged"
	ListIncidentsStatusResolved     ListIncidentsStatus = "resolved"
	ListIncidentsStatusUnresolved   ListIncidentsStatus = "unresolved"
)

type ListIntegrationHealthOutcome string

const (
	ListIntegrationHealthOutcomeAccepted ListIntegrationHealthOutcome = "accepted"
	ListIntegrationHealthOutcomeRejected ListIntegrationHealthOutcome = "rejected"
)

type ListLicenseLineageAuditEventsResourceType string

const (
	ListLicenseLineageAuditEventsResourceTypeProduct             ListLicenseLineageAuditEventsResourceType = "product"
	ListLicenseLineageAuditEventsResourceTypeProductContract     ListLicenseLineageAuditEventsResourceType = "product_contract"
	ListLicenseLineageAuditEventsResourceTypeAPIKey              ListLicenseLineageAuditEventsResourceType = "api_key"
	ListLicenseLineageAuditEventsResourceTypeConsumer            ListLicenseLineageAuditEventsResourceType = "consumer"
	ListLicenseLineageAuditEventsResourceTypeIncident            ListLicenseLineageAuditEventsResourceType = "incident"
	ListLicenseLineageAuditEventsResourceTypeLicense             ListLicenseLineageAuditEventsResourceType = "license"
	ListLicenseLineageAuditEventsResourceTypeNotificationChannel ListLicenseLineageAuditEventsResourceType = "notification_channel"
	ListLicenseLineageAuditEventsResourceTypeNotificationRule    ListLicenseLineageAuditEventsResourceType = "notification_rule"
	ListLicenseLineageAuditEventsResourceTypeUser                ListLicenseLineageAuditEventsResourceType = "user"
	ListLicenseLineageAuditEventsResourceTypeUsageLimitPolicy    ListLicenseLineageAuditEventsResourceType = "usage_limit_policy"
	ListLicenseLineageAuditEventsResourceTypeOrganization        ListLicenseLineageAuditEventsResourceType = "organization"
	ListLicenseLineageAuditEventsResourceTypeMembership          ListLicenseLineageAuditEventsResourceType = "membership"
	ListLicenseLineageAuditEventsResourceTypeInvitation          ListLicenseLineageAuditEventsResourceType = "invitation"
	ListLicenseLineageAuditEventsResourceTypeServiceCredential   ListLicenseLineageAuditEventsResourceType = "service_credential"
	ListLicenseLineageAuditEventsResourceTypePlatform            ListLicenseLineageAuditEventsResourceType = "platform"
	ListLicenseLineageAuditEventsResourceTypeDemo                ListLicenseLineageAuditEventsResourceType = "demo"
)

type ListLicenseLineagesStatus string

const (
	ListLicenseLineagesStatusPendingActivation ListLicenseLineagesStatus = "pending_activation"
	ListLicenseLineagesStatusActive            ListLicenseLineagesStatus = "active"
	ListLicenseLineagesStatusRevoked           ListLicenseLineagesStatus = "revoked"
)

type ListLicensesStatus string

const (
	ListLicensesStatusPendingActivation ListLicensesStatus = "pending_activation"
	ListLicensesStatusIssued            ListLicensesStatus = "issued"
	ListLicensesStatusRevoked           ListLicensesStatus = "revoked"
	ListLicensesStatusExpired           ListLicensesStatus = "expired"
	ListLicensesStatusActiveDeployment  ListLicensesStatus = "active_deployment"
	ListLicensesStatusExpiring7d        ListLicensesStatus = "expiring_7d"
)

type ListNotificationChannelsKind string

const (
	ListNotificationChannelsKindWebhook  ListNotificationChannelsKind = "webhook"
	ListNotificationChannelsKindTeams    ListNotificationChannelsKind = "teams"
	ListNotificationChannelsKindLog      ListNotificationChannelsKind = "log"
	ListNotificationChannelsKindEventBus ListNotificationChannelsKind = "event_bus"
)

type ListNotificationDeliveriesEventType string

const (
	ListNotificationDeliveriesEventTypeSignalDetected  ListNotificationDeliveriesEventType = "signal_detected"
	ListNotificationDeliveriesEventTypeAPIKeyExpiring  ListNotificationDeliveriesEventType = "api_key_expiring"
	ListNotificationDeliveriesEventTypeLicenseExpiring ListNotificationDeliveriesEventType = "license_expiring"
)

type ListNotificationDeliveriesStatus string

const (
	ListNotificationDeliveriesStatusPending   ListNotificationDeliveriesStatus = "pending"
	ListNotificationDeliveriesStatusDelivered ListNotificationDeliveriesStatus = "delivered"
	ListNotificationDeliveriesStatusFailed    ListNotificationDeliveriesStatus = "failed"
)

type ListNotificationRulesEventType string

const (
	ListNotificationRulesEventTypeSignalDetected  ListNotificationRulesEventType = "signal_detected"
	ListNotificationRulesEventTypeAPIKeyExpiring  ListNotificationRulesEventType = "api_key_expiring"
	ListNotificationRulesEventTypeLicenseExpiring ListNotificationRulesEventType = "license_expiring"
)

type ListOperationalSignalsSeverity string

const (
	ListOperationalSignalsSeverityLow               ListOperationalSignalsSeverity = "low"
	ListOperationalSignalsSeverityMedium            ListOperationalSignalsSeverity = "medium"
	ListOperationalSignalsSeverityHigh              ListOperationalSignalsSeverity = "high"
	ListOperationalSignalsSeverityCritical          ListOperationalSignalsSeverity = "critical"
	ListOperationalSignalsSeverityHighOrCritical24h ListOperationalSignalsSeverity = "high_or_critical_24h"
)

type ListOperatorAuditEventsResourceType string

const (
	ListOperatorAuditEventsResourceTypeProduct             ListOperatorAuditEventsResourceType = "product"
	ListOperatorAuditEventsResourceTypeProductContract     ListOperatorAuditEventsResourceType = "product_contract"
	ListOperatorAuditEventsResourceTypeAPIKey              ListOperatorAuditEventsResourceType = "api_key"
	ListOperatorAuditEventsResourceTypeConsumer            ListOperatorAuditEventsResourceType = "consumer"
	ListOperatorAuditEventsResourceTypeIncident            ListOperatorAuditEventsResourceType = "incident"
	ListOperatorAuditEventsResourceTypeLicense             ListOperatorAuditEventsResourceType = "license"
	ListOperatorAuditEventsResourceTypeNotificationChannel ListOperatorAuditEventsResourceType = "notification_channel"
	ListOperatorAuditEventsResourceTypeNotificationRule    ListOperatorAuditEventsResourceType = "notification_rule"
	ListOperatorAuditEventsResourceTypeUser                ListOperatorAuditEventsResourceType = "user"
	ListOperatorAuditEventsResourceTypeUsageLimitPolicy    ListOperatorAuditEventsResourceType = "usage_limit_policy"
	ListOperatorAuditEventsResourceTypeOrganization        ListOperatorAuditEventsResourceType = "organization"
	ListOperatorAuditEventsResourceTypeMembership          ListOperatorAuditEventsResourceType = "membership"
	ListOperatorAuditEventsResourceTypeInvitation          ListOperatorAuditEventsResourceType = "invitation"
	ListOperatorAuditEventsResourceTypeServiceCredential   ListOperatorAuditEventsResourceType = "service_credential"
	ListOperatorAuditEventsResourceTypePlatform            ListOperatorAuditEventsResourceType = "platform"
	ListOperatorAuditEventsResourceTypeDemo                ListOperatorAuditEventsResourceType = "demo"
)

type ListProductAuditEventsResourceType string

const (
	ListProductAuditEventsResourceTypeProduct             ListProductAuditEventsResourceType = "product"
	ListProductAuditEventsResourceTypeProductContract     ListProductAuditEventsResourceType = "product_contract"
	ListProductAuditEventsResourceTypeAPIKey              ListProductAuditEventsResourceType = "api_key"
	ListProductAuditEventsResourceTypeConsumer            ListProductAuditEventsResourceType = "consumer"
	ListProductAuditEventsResourceTypeIncident            ListProductAuditEventsResourceType = "incident"
	ListProductAuditEventsResourceTypeLicense             ListProductAuditEventsResourceType = "license"
	ListProductAuditEventsResourceTypeNotificationChannel ListProductAuditEventsResourceType = "notification_channel"
	ListProductAuditEventsResourceTypeNotificationRule    ListProductAuditEventsResourceType = "notification_rule"
	ListProductAuditEventsResourceTypeUser                ListProductAuditEventsResourceType = "user"
	ListProductAuditEventsResourceTypeUsageLimitPolicy    ListProductAuditEventsResourceType = "usage_limit_policy"
	ListProductAuditEventsResourceTypeOrganization        ListProductAuditEventsResourceType = "organization"
	ListProductAuditEventsResourceTypeMembership          ListProductAuditEventsResourceType = "membership"
	ListProductAuditEventsResourceTypeInvitation          ListProductAuditEventsResourceType = "invitation"
	ListProductAuditEventsResourceTypeServiceCredential   ListProductAuditEventsResourceType = "service_credential"
	ListProductAuditEventsResourceTypePlatform            ListProductAuditEventsResourceType = "platform"
	ListProductAuditEventsResourceTypeDemo                ListProductAuditEventsResourceType = "demo"
)

type ListProductContractsSourceType string

const (
	ListProductContractsSourceTypeUpload     ListProductContractsSourceType = "upload"
	ListProductContractsSourceTypeFilesystem ListProductContractsSourceType = "filesystem"
)

type ListProductContractsStatus string

const (
	ListProductContractsStatusPending   ListProductContractsStatus = "pending"
	ListProductContractsStatusBlocked   ListProductContractsStatus = "blocked"
	ListProductContractsStatusApplied   ListProductContractsStatus = "applied"
	ListProductContractsStatusDismissed ListProductContractsStatus = "dismissed"
	ListProductContractsStatusInvalid   ListProductContractsStatus = "invalid"
)

type ListRateLimitPoliciesSubject string

const (
	ListRateLimitPoliciesSubjectAPIKey ListRateLimitPoliciesSubject = "api_key"
)

type ListUsageAggregatesOutcome string

const (
	ListUsageAggregatesOutcomeAccepted ListUsageAggregatesOutcome = "accepted"
	ListUsageAggregatesOutcomeRejected ListUsageAggregatesOutcome = "rejected"
)

type ListValidationEventsOutcome string

const (
	ListValidationEventsOutcomeAccepted ListValidationEventsOutcome = "accepted"
	ListValidationEventsOutcomeRejected ListValidationEventsOutcome = "rejected"
)

type ListValidationReasonsOutcome string

const (
	ListValidationReasonsOutcomeAccepted ListValidationReasonsOutcome = "accepted"
	ListValidationReasonsOutcomeRejected ListValidationReasonsOutcome = "rejected"
)

type MigrationDestination string

const (
	MigrationDestinationProvider   MigrationDestination = "provider"
	MigrationDestinationSelfHosted MigrationDestination = "self_hosted"
	MigrationDestinationErase      MigrationDestination = "erase"
)

type NATSDestinationProvider string

const (
	NATSDestinationProviderNats NATSDestinationProvider = "nats"
)

type NotificationChannelKind string

const (
	NotificationChannelKindWebhook  NotificationChannelKind = "webhook"
	NotificationChannelKindTeams    NotificationChannelKind = "teams"
	NotificationChannelKindLog      NotificationChannelKind = "log"
	NotificationChannelKindEventBus NotificationChannelKind = "event_bus"
)

type NotificationChannelWriteKind string

const (
	NotificationChannelWriteKindWebhook  NotificationChannelWriteKind = "webhook"
	NotificationChannelWriteKindTeams    NotificationChannelWriteKind = "teams"
	NotificationChannelWriteKindEventBus NotificationChannelWriteKind = "event_bus"
)

type NotificationDeliveryEventType string

const (
	NotificationDeliveryEventTypeSignalDetected  NotificationDeliveryEventType = "signal_detected"
	NotificationDeliveryEventTypeAPIKeyExpiring  NotificationDeliveryEventType = "api_key_expiring"
	NotificationDeliveryEventTypeLicenseExpiring NotificationDeliveryEventType = "license_expiring"
)

type NotificationDeliveryStatus string

const (
	NotificationDeliveryStatusPending   NotificationDeliveryStatus = "pending"
	NotificationDeliveryStatusDelivered NotificationDeliveryStatus = "delivered"
	NotificationDeliveryStatusFailed    NotificationDeliveryStatus = "failed"
)

type NotificationDestinationStateProvider string

const (
	NotificationDestinationStateProviderAwsEventbridge NotificationDestinationStateProvider = "aws_eventbridge"
	NotificationDestinationStateProviderNats           NotificationDestinationStateProvider = "nats"
)

type NotificationRuleEventType string

const (
	NotificationRuleEventTypeSignalDetected  NotificationRuleEventType = "signal_detected"
	NotificationRuleEventTypeAPIKeyExpiring  NotificationRuleEventType = "api_key_expiring"
	NotificationRuleEventTypeLicenseExpiring NotificationRuleEventType = "license_expiring"
)

type NotificationRuleWriteEventType string

const (
	NotificationRuleWriteEventTypeSignalDetected  NotificationRuleWriteEventType = "signal_detected"
	NotificationRuleWriteEventTypeAPIKeyExpiring  NotificationRuleWriteEventType = "api_key_expiring"
	NotificationRuleWriteEventTypeLicenseExpiring NotificationRuleWriteEventType = "license_expiring"
)

type OperatorAccountState string

const (
	OperatorAccountStateActive    OperatorAccountState = "active"
	OperatorAccountStateSuspended OperatorAccountState = "suspended"
	OperatorAccountStateRevoked   OperatorAccountState = "revoked"
)

type OperatorLoginTransport string

const (
	OperatorLoginTransportCookie OperatorLoginTransport = "cookie"
	OperatorLoginTransportBearer OperatorLoginTransport = "bearer"
)

type OrganizationExportGroup string

const (
	OrganizationExportGroupProducts    OrganizationExportGroup = "products"
	OrganizationExportGroupLicenses    OrganizationExportGroup = "licenses"
	OrganizationExportGroupCredentials OrganizationExportGroup = "credentials"
	OrganizationExportGroupPolicies    OrganizationExportGroup = "policies"
	OrganizationExportGroupMembers     OrganizationExportGroup = "members"
	OrganizationExportGroupAnalytics   OrganizationExportGroup = "analytics"
	OrganizationExportGroupAudit       OrganizationExportGroup = "audit"
	OrganizationExportGroupMonitoring  OrganizationExportGroup = "monitoring"
	OrganizationExportGroupBilling     OrganizationExportGroup = "billing"
)

type OrganizationExportStatus string

const (
	OrganizationExportStatusQueued     OrganizationExportStatus = "queued"
	OrganizationExportStatusProcessing OrganizationExportStatus = "processing"
	OrganizationExportStatusPackaging  OrganizationExportStatus = "packaging"
	OrganizationExportStatusReady      OrganizationExportStatus = "ready"
	OrganizationExportStatusFailed     OrganizationExportStatus = "failed"
	OrganizationExportStatusCancelled  OrganizationExportStatus = "cancelled"
	OrganizationExportStatusExpired    OrganizationExportStatus = "expired"
)

type OrganizationLifecycleAction string

const (
	OrganizationLifecycleActionSuspend    OrganizationLifecycleAction = "suspend"
	OrganizationLifecycleActionReactivate OrganizationLifecycleAction = "reactivate"
	OrganizationLifecycleActionDelete     OrganizationLifecycleAction = "delete"
	OrganizationLifecycleActionRestore    OrganizationLifecycleAction = "restore"
)

type OrganizationMembershipChangeAction string

const (
	OrganizationMembershipChangeActionChangeRole OrganizationMembershipChangeAction = "change_role"
	OrganizationMembershipChangeActionSuspend    OrganizationMembershipChangeAction = "suspend"
	OrganizationMembershipChangeActionReactivate OrganizationMembershipChangeAction = "reactivate"
	OrganizationMembershipChangeActionRevoke     OrganizationMembershipChangeAction = "revoke"
)

type OrganizationMembershipStatus string

const (
	OrganizationMembershipStatusActive    OrganizationMembershipStatus = "active"
	OrganizationMembershipStatusSuspended OrganizationMembershipStatus = "suspended"
	OrganizationMembershipStatusRevoked   OrganizationMembershipStatus = "revoked"
)

type OrganizationMigrationChangeAction string

const (
	OrganizationMigrationChangeActionPlan    OrganizationMigrationChangeAction = "plan"
	OrganizationMigrationChangeActionExtend  OrganizationMigrationChangeAction = "extend"
	OrganizationMigrationChangeActionCancel  OrganizationMigrationChangeAction = "cancel"
	OrganizationMigrationChangeActionCutover OrganizationMigrationChangeAction = "cutover"
	OrganizationMigrationChangeActionRetry   OrganizationMigrationChangeAction = "retry"
)

type OrganizationMigrationStage string

const (
	OrganizationMigrationStageNone       OrganizationMigrationStage = "none"
	OrganizationMigrationStageNotice     OrganizationMigrationStage = "notice"
	OrganizationMigrationStageTransition OrganizationMigrationStage = "transition"
	OrganizationMigrationStagePreparing  OrganizationMigrationStage = "preparing"
	OrganizationMigrationStageFailed     OrganizationMigrationStage = "failed"
	OrganizationMigrationStageRetrieval  OrganizationMigrationStage = "retrieval"
	OrganizationMigrationStageCompleted  OrganizationMigrationStage = "completed"
)

type OrganizationRole string

const (
	OrganizationRoleOwner    OrganizationRole = "owner"
	OrganizationRoleAdmin    OrganizationRole = "admin"
	OrganizationRoleMember   OrganizationRole = "member"
	OrganizationRoleReadOnly OrganizationRole = "read_only"
)

type OrganizationServiceCredentialPermissionsItem string

const (
	OrganizationServiceCredentialPermissionsItemRead  OrganizationServiceCredentialPermissionsItem = "read"
	OrganizationServiceCredentialPermissionsItemWrite OrganizationServiceCredentialPermissionsItem = "write"
)

type OrganizationServiceCredentialWritePermissionsItem string

const (
	OrganizationServiceCredentialWritePermissionsItemRead  OrganizationServiceCredentialWritePermissionsItem = "read"
	OrganizationServiceCredentialWritePermissionsItemWrite OrganizationServiceCredentialWritePermissionsItem = "write"
)

type OrganizationStatus string

const (
	OrganizationStatusActive    OrganizationStatus = "active"
	OrganizationStatusSuspended OrganizationStatus = "suspended"
	OrganizationStatusDeleting  OrganizationStatus = "deleting"
	OrganizationStatusDeleted   OrganizationStatus = "deleted"
)

type OrganizationSuspensionAuthority string

const (
	OrganizationSuspensionAuthorityOwner    OrganizationSuspensionAuthority = "owner"
	OrganizationSuspensionAuthorityPlatform OrganizationSuspensionAuthority = "platform"
)

type PreviewProposedChangeType string

const (
	PreviewProposedChangeTypeIPRestrictions PreviewProposedChangeType = "ip_restrictions"
	PreviewProposedChangeTypeLifecycle      PreviewProposedChangeType = "lifecycle"
)

type PreviewRateLimitSubject string

const (
	PreviewRateLimitSubjectAPIKey PreviewRateLimitSubject = "api_key"
)

type ProductConfigEntryWriteValueType string

const (
	ProductConfigEntryWriteValueTypeString ProductConfigEntryWriteValueType = "string"
	ProductConfigEntryWriteValueTypeInt    ProductConfigEntryWriteValueType = "int"
	ProductConfigEntryWriteValueTypeFloat  ProductConfigEntryWriteValueType = "float"
	ProductConfigEntryWriteValueTypeBool   ProductConfigEntryWriteValueType = "bool"
	ProductConfigEntryWriteValueTypeJson   ProductConfigEntryWriteValueType = "json"
)

type ProductContractReviewSourceType string

const (
	ProductContractReviewSourceTypeUpload     ProductContractReviewSourceType = "upload"
	ProductContractReviewSourceTypeFilesystem ProductContractReviewSourceType = "filesystem"
)

type ProductContractReviewStatus string

const (
	ProductContractReviewStatusPending   ProductContractReviewStatus = "pending"
	ProductContractReviewStatusBlocked   ProductContractReviewStatus = "blocked"
	ProductContractReviewStatusApplied   ProductContractReviewStatus = "applied"
	ProductContractReviewStatusDismissed ProductContractReviewStatus = "dismissed"
	ProductContractReviewStatusInvalid   ProductContractReviewStatus = "invalid"
)

type RatePolicySubject string

const (
	RatePolicySubjectAPIKey RatePolicySubject = "api_key"
)

type RatePolicyWriteSubject string

const (
	RatePolicyWriteSubjectAPIKey RatePolicyWriteSubject = "api_key"
)

type ReasonBucketOutcome string

const (
	ReasonBucketOutcomeAccepted ReasonBucketOutcome = "accepted"
	ReasonBucketOutcomeRejected ReasonBucketOutcome = "rejected"
)

type RestrictionMode string

const (
	RestrictionModeAllow RestrictionMode = "allow"
	RestrictionModeDeny  RestrictionMode = "deny"
)

type RuntimeCapability string

const (
	RuntimeCapabilityAPIKeysValidate          RuntimeCapability = "api-keys:validate"
	RuntimeCapabilityAPIKeyConfigurationRead  RuntimeCapability = "api-key-configuration:read"
	RuntimeCapabilityLicenseConfigurationRead RuntimeCapability = "license-configuration:read"
	RuntimeCapabilityRuntimeInstancesEnroll   RuntimeCapability = "runtime-instances:enroll"
	RuntimeCapabilityRuntimeInstancesRenew    RuntimeCapability = "runtime-instances:renew"
)

type RuntimeInstanceStatus string

const (
	RuntimeInstanceStatusActive  RuntimeInstanceStatus = "active"
	RuntimeInstanceStatusRevoked RuntimeInstanceStatus = "revoked"
)

type SimulatedUsagePolicyMode string

const (
	SimulatedUsagePolicyModeObserve SimulatedUsagePolicyMode = "observe"
	SimulatedUsagePolicyModeEnforce SimulatedUsagePolicyMode = "enforce"
)

type SimulatedUsagePolicyPeriod string

const (
	SimulatedUsagePolicyPeriodLifetime      SimulatedUsagePolicyPeriod = "lifetime"
	SimulatedUsagePolicyPeriodCalendarMonth SimulatedUsagePolicyPeriod = "calendar_month"
	SimulatedUsagePolicyPeriodCalendarDay   SimulatedUsagePolicyPeriod = "calendar_day"
)

type UkkuConfirm string

const (
	UkkuConfirmTrue UkkuConfirm = "true"
)

type UsageAggregateOutcome string

const (
	UsageAggregateOutcomeAccepted UsageAggregateOutcome = "accepted"
	UsageAggregateOutcomeRejected UsageAggregateOutcome = "rejected"
)

type UsageLimitMode string

const (
	UsageLimitModeObserve UsageLimitMode = "observe"
	UsageLimitModeEnforce UsageLimitMode = "enforce"
)

type UsageLimitPeriod string

const (
	UsageLimitPeriodLifetime      UsageLimitPeriod = "lifetime"
	UsageLimitPeriodCalendarMonth UsageLimitPeriod = "calendar_month"
	UsageLimitPeriodCalendarDay   UsageLimitPeriod = "calendar_day"
)

type UsagePolicyMode string

const (
	UsagePolicyModeObserve UsagePolicyMode = "observe"
	UsagePolicyModeEnforce UsagePolicyMode = "enforce"
)

type UsagePolicyPeriod string

const (
	UsagePolicyPeriodLifetime      UsagePolicyPeriod = "lifetime"
	UsagePolicyPeriodCalendarMonth UsagePolicyPeriod = "calendar_month"
	UsagePolicyPeriodCalendarDay   UsagePolicyPeriod = "calendar_day"
)

type UsagePolicyWriteMode string

const (
	UsagePolicyWriteModeObserve UsagePolicyWriteMode = "observe"
	UsagePolicyWriteModeEnforce UsagePolicyWriteMode = "enforce"
)

type UsagePolicyWritePeriod string

const (
	UsagePolicyWritePeriodLifetime      UsagePolicyWritePeriod = "lifetime"
	UsagePolicyWritePeriodCalendarMonth UsagePolicyWritePeriod = "calendar_month"
	UsagePolicyWritePeriodCalendarDay   UsagePolicyWritePeriod = "calendar_day"
)

type UsageSubject string

const (
	UsageSubjectAPIKeyProduct   UsageSubject = "api_key_product"
	UsageSubjectConsumerProduct UsageSubject = "consumer_product"
	UsageSubjectLicenseProduct  UsageSubject = "license_product"
)

type ValidationEventOutcome string

const (
	ValidationEventOutcomeAccepted ValidationEventOutcome = "accepted"
	ValidationEventOutcomeRejected ValidationEventOutcome = "rejected"
)

type APIError struct {
	Level   *APIErrorLevel `json:"level,omitzero"`
	Message string         `json:"message"`
	Reason  *string        `json:"reason,omitzero"`
}

type APIKey struct {
	ConsumerID         string                `json:"consumer_id"`
	ConsumerName       string                `json:"consumer_name"`
	ConsumerStatus     string                `json:"consumer_status"`
	CreatedAt          Timestamp             `json:"created_at"`
	Description        string                `json:"description"`
	EffectiveAccess    APIKeyEffectiveAccess `json:"effective_access"`
	EffectiveReason    string                `json:"effective_reason"`
	EffectiveScopes    []string              `json:"effective_scopes"`
	Environment        Environment           `json:"environment"`
	ExpiresAt          *Timestamp            `json:"expires_at,omitzero"`
	ID                 UUID                  `json:"id"`
	Kind               APIKeyKind            `json:"kind"`
	LicenseLineageID   UUID                  `json:"license_lineage_id"`
	LicensedDeployment APIKeyDeployment      `json:"licensed_deployment"`
	Metadata           map[string]string     `json:"metadata"`
	Name               string                `json:"name"`
	ProductID          UUID                  `json:"product_id"`
	PublishablePolicy  *PublishablePolicy    `json:"publishable_policy,omitzero"`
	RateLimitPolicy    RateLimitStatus       `json:"rate_limit_policy"`
	Scopes             []string              `json:"scopes"`
	Status             APIKeyStatus          `json:"status"`
	UpdatedAt          Timestamp             `json:"updated_at"`
}

type APIKeyCreation struct {
	ConsumerID             string                  `json:"consumer_id"`
	Description            *string                 `json:"description,omitzero"`
	ExpiresAt              *Timestamp              `json:"expires_at,omitzero"`
	IPRestrictions         []Restriction           `json:"ip_restrictions,omitzero"`
	Kind                   APIKeyCreationKind      `json:"kind"`
	LicenseLineageID       UUID                    `json:"license_lineage_id"`
	Metadata               map[string]string       `json:"metadata,omitzero"`
	Name                   string                  `json:"name"`
	ProductConfigOverrides []ProductConfigOverride `json:"product_config_overrides,omitzero"`
	PublishablePolicy      *PublishablePolicy      `json:"publishable_policy,omitzero"`
	RateLimitPolicy        *RateLimit              `json:"rate_limit_policy,omitzero"`
	Reason                 *string                 `json:"reason,omitzero"`
	Scopes                 []string                `json:"scopes"`
	UsageLimitPolicies     []UsageLimit            `json:"usage_limit_policies,omitzero"`
}

type APIKeyPage struct {
	Items      []APIKey `json:"items"`
	Limit      int64    `json:"limit"`
	Offset     int64    `json:"offset"`
	TotalCount int64    `json:"total_count"`
}

type APIKeyWrite struct {
	ConsumerID        string             `json:"consumer_id"`
	Description       *string            `json:"description,omitzero"`
	ExpiresAt         *Timestamp         `json:"expires_at,omitzero"`
	Metadata          map[string]string  `json:"metadata"`
	Name              string             `json:"name"`
	PublishablePolicy *PublishablePolicy `json:"publishable_policy,omitzero"`
	Reason            *string            `json:"reason,omitzero"`
	Scopes            []string           `json:"scopes"`
}

type AnalyticsBreakdown struct {
	TopConsumers []EntityBucket `json:"top_consumers"`
	TopProducts  []EntityBucket `json:"top_products"`
	TopScopes    []EntityBucket `json:"top_scopes"`
}

type AnalyticsSummary struct {
	AcceptedValidations int64 `json:"accepted_validations"`
	Activity            []struct {
		Accepted    int64     `json:"accepted"`
		Rejected    int64     `json:"rejected"`
		WindowStart Timestamp `json:"window_start"`
	} `json:"activity,omitzero"`
	EnvironmentDeniedRate        float64    `json:"environment_denied_rate"`
	EnvironmentDeniedValidations int64      `json:"environment_denied_validations"`
	FirstOccurredAt              *Timestamp `json:"first_occurred_at,omitzero"`
	InactiveKeyUsage             int64      `json:"inactive_key_usage"`
	LastOccurredAt               *Timestamp `json:"last_occurred_at,omitzero"`
	NewRemoteIps                 int64      `json:"new_remote_ips"`
	NoisyKeys                    int64      `json:"noisy_keys"`
	RateLimitedRate              float64    `json:"rate_limited_rate"`
	RateLimitedValidations       int64      `json:"rate_limited_validations"`
	RejectedValidations          int64      `json:"rejected_validations"`
	RejectionRate                float64    `json:"rejection_rate"`
	ScopeDeniedRate              float64    `json:"scope_denied_rate"`
	ScopeDeniedValidations       int64      `json:"scope_denied_validations"`
	StaleActiveKeys              int64      `json:"stale_active_keys"`
	SuccessRate                  float64    `json:"success_rate"`
	TotalValidations             int64      `json:"total_validations"`
	UniqueRemoteIps              int64      `json:"unique_remote_ips"`
}

type AssignedOperatorList struct {
	Items []AssignedOperator `json:"items"`
}

type AuditExport struct {
	ExportedAt Timestamp    `json:"exported_at"`
	Items      []AuditEvent `json:"items"`
	Limit      int64        `json:"limit"`
	Offset     int64        `json:"offset"`
	TotalCount int64        `json:"total_count"`
}

type AuditInput struct {
	Reason *string `json:"reason,omitzero"`
}

type AuditPage struct {
	Items      []AuditEvent `json:"items"`
	Limit      int64        `json:"limit"`
	Offset     int64        `json:"offset"`
	TotalCount int64        `json:"total_count"`
}

type AuditReason struct {
	Reason string `json:"reason"`
}

type AuthorizationSimulation struct {
	Checks       []SimulationCheck           `json:"checks"`
	ConsumerID   string                      `json:"consumer_id"`
	ConsumerName string                      `json:"consumer_name"`
	Description  string                      `json:"description"`
	Environment  Environment                 `json:"environment"`
	ExpiresAt    *Timestamp                  `json:"expires_at,omitzero"`
	KeyID        UUID                        `json:"key_id"`
	Kind         AuthorizationSimulationKind `json:"kind"`
	License      APIKeyDeployment            `json:"license"`
	Metadata     map[string]string           `json:"metadata"`
	ProductID    UUID                        `json:"product_id"`
	RateLimit    *SimulatedRate              `json:"rate_limit,omitzero"`
	Reason       string                      `json:"reason"`
	Scopes       []string                    `json:"scopes"`
	Status       string                      `json:"status"`
	UsageLimit   *SimulatedUsage             `json:"usage_limit,omitzero"`
	Valid        bool                        `json:"valid"`
}

type AuthorizationSimulationRequest struct {
	APIKeyID         UUID    `json:"api_key_id"`
	LicenseLineageID UUID    `json:"license_lineage_id"`
	Origin           *string `json:"origin,omitzero"`
	RemoteIP         *string `json:"remote_ip,omitzero"`
	Scope            string  `json:"scope"`
}

type BillingPeriodList struct {
	Items []BillingPeriod `json:"items"`
}

type BrowserOperatorSession struct {
	ExpiresAt Timestamp `json:"expires_at"`
}

type ChangePreview struct {
	Affected     PreviewAffected  `json:"affected"`
	Operation    string           `json:"operation"`
	ResourceID   string           `json:"resource_id"`
	ResourceType string           `json:"resource_type"`
	Summary      PreviewSummary   `json:"summary"`
	Truncated    bool             `json:"truncated"`
	Warnings     []PreviewWarning `json:"warnings"`
}

type ChangePreviewRequest struct {
	Operation    ChangePreviewRequestOperation    `json:"operation"`
	Proposed     *PreviewProposed                 `json:"proposed,omitzero"`
	ResourceID   string                           `json:"resource_id"`
	ResourceType ChangePreviewRequestResourceType `json:"resource_type"`
}

type ConfigurationEntry struct {
	Key       string                      `json:"key"`
	Masked    bool                        `json:"masked"`
	ProductID UUID                        `json:"product_id"`
	Secret    bool                        `json:"secret"`
	Source    ConfigurationEntrySource    `json:"source"`
	Value     json.RawMessage             `json:"value,omitzero"`
	ValueType ConfigurationEntryValueType `json:"value_type"`
}

type ConfigurationKey string

type Consumer struct {
	CreatedAt       Timestamp      `json:"created_at"`
	Description     string         `json:"description"`
	ExternalID      *string        `json:"external_id,omitzero"`
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	Status          ConsumerStatus `json:"status"`
	UpdatedAt       Timestamp      `json:"updated_at"`
	UserAccessCount int64          `json:"user_access_count"`
}

type ConsumerPage struct {
	Items      []Consumer `json:"items"`
	Limit      int64      `json:"limit"`
	Offset     int64      `json:"offset"`
	TotalCount int64      `json:"total_count"`
}

type ConsumerWrite struct {
	Description *string `json:"description,omitzero"`
	ExternalID  *string `json:"external_id,omitzero"`
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Reason      *string `json:"reason,omitzero"`
}

type ContractImportWrite struct {
	Content    string  `json:"content"`
	Reason     *string `json:"reason,omitzero"`
	SourceName string  `json:"source_name"`
}

type ContractPreviewWrite struct {
	Content    string  `json:"content"`
	Reason     *string `json:"reason,omitzero"`
	SourceName string  `json:"source_name"`
}

type CurrentOperator struct {
	Admin           bool     `json:"admin"`
	DisplayName     string   `json:"display_name"`
	ID              UUID     `json:"id"`
	PasskeyVerified bool     `json:"passkey_verified"`
	Roles           []string `json:"roles"`
	Type            string   `json:"type"`
	Username        string   `json:"username"`
}

type DashboardOverview struct {
	ActiveDeployments *int64 `json:"active_deployments,omitzero"`
	Activity          []struct {
		Accepted    int64     `json:"accepted"`
		Rejected    int64     `json:"rejected"`
		WindowStart Timestamp `json:"window_start"`
	} `json:"activity,omitzero"`
	Attention   DashboardAttention `json:"attention"`
	Counts      DashboardCounts    `json:"counts"`
	Deployments []struct {
		Environment string    `json:"environment"`
		ExpiresAt   Timestamp `json:"expires_at"`
		LicenseID   UUID      `json:"license_id"`
		Mode        string    `json:"mode"`
		Name        string    `json:"name"`
		Status      string    `json:"status"`
	} `json:"deployments,omitzero"`
	GeneratedAt       Timestamp             `json:"generated_at"`
	KeyStatus         []DashboardBucket     `json:"key_status"`
	LicenseMode       []DashboardBucket     `json:"license_mode"`
	LicenseStatus     []DashboardBucket     `json:"license_status"`
	LicenseUsage      DashboardLicenseUsage `json:"license_usage"`
	OpenIncidents     []Incident            `json:"open_incidents"`
	RecentAuditEvents []AuditEvent          `json:"recent_audit_events"`
	RecentRotation    *struct {
		APIKeyID UUID   `json:"api_key_id"`
		Name     string `json:"name"`
	} `json:"recent_rotation,omitzero"`
	RecentSignals []OperationalSignal `json:"recent_signals"`
	Usage         DashboardUsage      `json:"usage"`
	UsageOutcome  []DashboardBucket   `json:"usage_outcome"`
}

type DashboardSessionWrite struct {
	SessionID   UUID                             `json:"session_id"`
	SessionKind DashboardSessionWriteSessionKind `json:"session_kind"`
}

type DecisionReasonList struct {
	Items []ReasonBucket `json:"items"`
}

type Delivery struct {
	CandidateThumbprint  *string           `json:"candidate_thumbprint,omitzero"`
	ControlRevision      int64             `json:"control_revision"`
	CreatedAt            Timestamp         `json:"created_at"`
	ExpiresAt            Timestamp         `json:"expires_at"`
	ID                   UUID              `json:"id"`
	LicenseID            UUID              `json:"license_id"`
	RedeemedAt           *Timestamp        `json:"redeemed_at,omitzero"`
	ReplacedByDeliveryID *string           `json:"replaced_by_delivery_id,omitzero"`
	ReplacesDeliveryID   *string           `json:"replaces_delivery_id,omitzero"`
	RevokedAt            *Timestamp        `json:"revoked_at,omitzero"`
	Status               DeliveryStatus    `json:"status"`
	Token                *Bytes32Base64URL `json:"token,omitzero"`
	UpdatedAt            Timestamp         `json:"updated_at"`
	URL                  *string           `json:"url,omitzero"`
}

type EnrollmentKeyPage struct {
	Items      []EnrollmentKey `json:"items"`
	TotalCount int64           `json:"total_count"`
}

type FinishPasskeyVerificationResult struct {
	AccessToken *Bytes32Base64URL `json:"access_token,omitzero"`
	ExpiresAt   Timestamp         `json:"expires_at"`
}

type GrantConsumerAccess struct {
	Reason string `json:"reason"`
	UserID UUID   `json:"user_id"`
}

type IPPolicy struct {
	APIKeyID     string        `json:"api_key_id"`
	Restrictions []Restriction `json:"restrictions"`
}

type IPRestrictionsWrite struct {
	Reason       *string       `json:"reason,omitzero"`
	Restrictions []Restriction `json:"restrictions"`
}

type Incident struct {
	AcknowledgedAt *Timestamp       `json:"acknowledged_at,omitzero"`
	APIKeyID       *UUID            `json:"api_key_id,omitzero"`
	CreatedAt      Timestamp        `json:"created_at"`
	Description    string           `json:"description"`
	ID             UUID             `json:"id"`
	ResolvedAt     *Timestamp       `json:"resolved_at,omitzero"`
	Severity       IncidentSeverity `json:"severity"`
	SignalID       *UUID            `json:"signal_id,omitzero"`
	Status         IncidentStatus   `json:"status"`
	Title          string           `json:"title"`
	UpdatedAt      Timestamp        `json:"updated_at"`
}

type IncidentCreation struct {
	APIKeyID    *string                   `json:"api_key_id,omitzero"`
	Description *string                   `json:"description,omitzero"`
	Reason      *string                   `json:"reason,omitzero"`
	Severity    *IncidentCreationSeverity `json:"severity,omitzero"`
	SignalID    *string                   `json:"signal_id,omitzero"`
	Title       *string                   `json:"title,omitzero"`
}

type IncidentPage struct {
	Items      []Incident `json:"items"`
	Limit      int64      `json:"limit"`
	Offset     int64      `json:"offset"`
	TotalCount int64      `json:"total_count"`
}

type IntegrationHealthList struct {
	Items []IntegrationHealth `json:"items"`
}

type IssuedAPIKey struct {
	Key       APIKey            `json:"key"`
	Plaintext string            `json:"plaintext"`
	Secret    CredentialVersion `json:"secret"`
}

type KeyEffectiveConfiguration struct {
	APIKeyID       UUID                 `json:"api_key_id"`
	GeneratedAt    Timestamp            `json:"generated_at"`
	IPRestrictions []Restriction        `json:"ip_restrictions"`
	ProductConfig  ProductConfiguration `json:"product_config"`
	RateLimits     []RatePolicy         `json:"rate_limits"`
}

type KeyIntegrationContract struct {
	Checks             []IntegrationCheck  `json:"checks"`
	Expected           ExpectedIntegration `json:"expected"`
	GeneratedAt        Timestamp           `json:"generated_at"`
	Key                APIKey              `json:"key"`
	ValidationContexts []ValidationContext `json:"validation_contexts"`
}

type KeyIssuanceOptions struct {
	Configuration    []ConfigField `json:"configuration"`
	CurrentLicenseID *UUID         `json:"current_license_id,omitzero"`
	Environment      Environment   `json:"environment"`
	LicenseLineageID UUID          `json:"license_lineage_id"`
	Mode             LicenseMode   `json:"mode"`
	Name             string        `json:"name"`
	ProductID        UUID          `json:"product_id"`
	ProductName      string        `json:"product_name"`
	Reason           string        `json:"reason"`
	Scopes           []string      `json:"scopes"`
}

type KeyLifecycleRequest struct {
	Force       *bool   `json:"force,omitzero"`
	GracePeriod *string `json:"grace_period,omitzero"`
	Reason      *string `json:"reason,omitzero"`
}

type KeyRotationReport struct {
	GeneratedAt      Timestamp       `json:"generated_at"`
	RotationAdoption Adoption        `json:"rotation_adoption"`
	Secrets          []SecretVersion `json:"secrets"`
}

type License struct {
	CreatedAt                  Timestamp                   `json:"created_at"`
	Description                string                      `json:"description"`
	Environment                Environment                 `json:"environment"`
	ExpiresAt                  Timestamp                   `json:"expires_at"`
	ID                         UUID                        `json:"id"`
	IssuedAt                   *Timestamp                  `json:"issued_at,omitzero"`
	LeaseTTL                   string                      `json:"lease_ttl"`
	LicenseLineageID           UUID                        `json:"license_lineage_id"`
	MaxInstances               int64                       `json:"max_instances"`
	Metadata                   map[string]string           `json:"metadata"`
	Mode                       LicenseMode                 `json:"mode"`
	Name                       string                      `json:"name"`
	OfflineResponseSigningKeys []OfflineResponseSigningKey `json:"offline_response_signing_keys,omitzero"`
	ProductID                  UUID                        `json:"product_id"`
	RuntimeCapabilities        []RuntimeCapability         `json:"runtime_capabilities"`
	Scopes                     []string                    `json:"scopes"`
	SigningKeyID               *string                     `json:"signing_key_id,omitzero"`
	Status                     LicenseStatus               `json:"status"`
	SupersedesLicenseID        *UUID                       `json:"supersedes_license_id,omitzero"`
	Version                    int64                       `json:"version"`
}

type LicenseCreation struct {
	Description                *string                     `json:"description,omitzero"`
	Environment                Environment                 `json:"environment"`
	ExpiresAt                  Timestamp                   `json:"expires_at"`
	LeaseTTL                   string                      `json:"lease_ttl"`
	MaxInstances               int64                       `json:"max_instances"`
	Metadata                   map[string]string           `json:"metadata,omitzero"`
	Mode                       LicenseMode                 `json:"mode"`
	Name                       string                      `json:"name"`
	OfflineResponseSigningKeys []OfflineResponseSigningKey `json:"offline_response_signing_keys,omitzero"`
	ProductID                  UUID                        `json:"product_id"`
	Reason                     *string                     `json:"reason,omitzero"`
	RuntimeCapabilities        []RuntimeCapability         `json:"runtime_capabilities"`
	Scopes                     []string                    `json:"scopes"`
}

type LicenseDeliveryPage struct {
	Items      []Delivery `json:"items"`
	TotalCount int64      `json:"total_count"`
}

type LicenseLineage struct {
	ActivatedAt      *Timestamp           `json:"activated_at,omitzero"`
	ControlRevision  int64                `json:"control_revision"`
	CreatedAt        Timestamp            `json:"created_at"`
	CurrentLicenseID *UUID                `json:"current_license_id,omitzero"`
	Description      string               `json:"description"`
	Environment      Environment          `json:"environment"`
	ID               UUID                 `json:"id"`
	Mode             LicenseMode          `json:"mode"`
	Name             string               `json:"name"`
	ProductID        UUID                 `json:"product_id"`
	RevokedAt        *Timestamp           `json:"revoked_at,omitzero"`
	Status           LicenseLineageStatus `json:"status"`
	UpdatedAt        Timestamp            `json:"updated_at"`
}

type LicenseLineagePage struct {
	Items      []LicenseLineage `json:"items"`
	Limit      int64            `json:"limit"`
	Offset     int64            `json:"offset"`
	TotalCount int64            `json:"total_count"`
}

type LicensePage struct {
	Items      []License `json:"items"`
	Limit      int64     `json:"limit"`
	Offset     int64     `json:"offset"`
	TotalCount int64     `json:"total_count"`
}

type LicenseRenewal struct {
	ExpiresAt                  Timestamp                   `json:"expires_at"`
	LeaseTTL                   string                      `json:"lease_ttl"`
	MaxInstances               int64                       `json:"max_instances"`
	Metadata                   map[string]string           `json:"metadata,omitzero"`
	OfflineResponseSigningKeys []OfflineResponseSigningKey `json:"offline_response_signing_keys,omitzero"`
	Reason                     *string                     `json:"reason,omitzero"`
	RuntimeCapabilities        []RuntimeCapability         `json:"runtime_capabilities"`
	Scopes                     []string                    `json:"scopes"`
}

type LicenseVersions struct {
	Items      []License `json:"items"`
	TotalCount int64     `json:"total_count"`
}

type LoginOperatorResult struct {
	AccessToken *Bytes32Base64URL `json:"access_token,omitzero"`
	ExpiresAt   Timestamp         `json:"expires_at"`
}

type NotificationChannel struct {
	APIVersion    string                       `json:"api_version"`
	Config        NotificationDestinationState `json:"config"`
	CreatedAt     Timestamp                    `json:"created_at"`
	Enabled       bool                         `json:"enabled"`
	ID            UUID                         `json:"id"`
	Kind          NotificationChannelKind      `json:"kind"`
	Name          string                       `json:"name"`
	SigningSecret *Bytes32Base64URL            `json:"signing_secret,omitzero"`
	UpdatedAt     Timestamp                    `json:"updated_at"`
}

type NotificationChannelPage struct {
	Items      []NotificationChannel `json:"items"`
	Limit      int64                 `json:"limit"`
	Offset     int64                 `json:"offset"`
	TotalCount int64                 `json:"total_count"`
}

type NotificationChannelWrite struct {
	APIVersion          *string                      `json:"api_version,omitzero"`
	Config              NotificationDestination      `json:"config,omitzero"`
	Enabled             *bool                        `json:"enabled,omitzero"`
	Kind                NotificationChannelWriteKind `json:"kind"`
	Name                string                       `json:"name"`
	Reason              *string                      `json:"reason,omitzero"`
	RotateSigningSecret *bool                        `json:"rotate_signing_secret,omitzero"`
}

type NotificationDeliveryPage struct {
	Items      []NotificationDelivery `json:"items"`
	Limit      int64                  `json:"limit"`
	Offset     int64                  `json:"offset"`
	TotalCount int64                  `json:"total_count"`
}

type NotificationRule struct {
	ChannelIds  []string                  `json:"channel_ids"`
	Config      NotificationRuleConfig    `json:"config"`
	CreatedAt   Timestamp                 `json:"created_at"`
	Enabled     bool                      `json:"enabled"`
	EventType   NotificationRuleEventType `json:"event_type"`
	ID          UUID                      `json:"id"`
	MinSeverity string                    `json:"min_severity"`
	Name        string                    `json:"name"`
	UpdatedAt   Timestamp                 `json:"updated_at"`
}

type NotificationRulePage struct {
	Items      []NotificationRule `json:"items"`
	Limit      int64              `json:"limit"`
	Offset     int64              `json:"offset"`
	TotalCount int64              `json:"total_count"`
}

type NotificationRuleWrite struct {
	ChannelIds  []string                       `json:"channel_ids"`
	Config      *NotificationRuleConfig        `json:"config,omitzero"`
	Enabled     *bool                          `json:"enabled,omitzero"`
	EventType   NotificationRuleWriteEventType `json:"event_type"`
	MinSeverity *string                        `json:"min_severity,omitzero"`
	Name        string                         `json:"name"`
	Reason      *string                        `json:"reason,omitzero"`
}

type OfflineOwnershipArtifact struct {
	Artifact string `json:"artifact"`
}

type OfflineOwnershipWrite struct {
	LineageIds []UUID `json:"lineage_ids"`
	Reason     string `json:"reason"`
}

type OfflineSnapshotPage struct {
	Items      []Snapshot `json:"items"`
	TotalCount int64      `json:"total_count"`
}

type OperationalReport struct {
	IntegrationHealth []IntegrationHealth `json:"integration_health"`
	Reasons           []ReasonBucket      `json:"reasons"`
	Signals           AnalyticsSummary    `json:"signals"`
}

type Operator struct {
	AccountState      OperatorAccountState `json:"account_state"`
	Admin             bool                 `json:"admin"`
	ConsumerCount     int64                `json:"consumer_count"`
	CreatedAt         Timestamp            `json:"created_at"`
	DisplayName       string               `json:"display_name"`
	Email             string               `json:"email"`
	ID                UUID                 `json:"id"`
	LastSeenAt        Timestamp            `json:"last_seen_at"`
	Role              OrganizationRole     `json:"role"`
	UpdatedAt         Timestamp            `json:"updated_at"`
	UserPrincipalName string               `json:"user_principal_name"`
}

type OperatorConsumerPage struct {
	Items      []AssignedConsumer `json:"items"`
	Limit      int64              `json:"limit"`
	Offset     int64              `json:"offset"`
	TotalCount int64              `json:"total_count"`
}

type OperatorLogin struct {
	Password  string                  `json:"password"`
	Transport *OperatorLoginTransport `json:"transport,omitzero"`
	Username  string                  `json:"username"`
}

type OperatorPage struct {
	Items      []Operator `json:"items"`
	Limit      int64      `json:"limit"`
	Offset     int64      `json:"offset"`
	TotalCount int64      `json:"total_count"`
}

type Organization struct {
	CreatedAt           Timestamp                        `json:"created_at"`
	ID                  UUID                             `json:"id"`
	Metadata            map[string]json.RawMessage       `json:"metadata"`
	Name                string                           `json:"name"`
	RequirePasskey      bool                             `json:"require_passkey"`
	Role                *OrganizationRole                `json:"role,omitzero"`
	Settings            map[string]json.RawMessage       `json:"settings"`
	Slug                string                           `json:"slug"`
	Status              OrganizationStatus               `json:"status"`
	SuspensionAuthority *OrganizationSuspensionAuthority `json:"suspension_authority,omitzero"`
	UpdatedAt           Timestamp                        `json:"updated_at"`
}

type OrganizationCreation struct {
	Metadata       map[string]json.RawMessage `json:"metadata,omitzero"`
	Name           string                     `json:"name"`
	Reason         *string                    `json:"reason,omitzero"`
	RequirePasskey *bool                      `json:"require_passkey,omitzero"`
	Settings       map[string]json.RawMessage `json:"settings,omitzero"`
	Slug           *string                    `json:"slug,omitzero"`
}

type OrganizationExport struct {
	CapturedAt     *Timestamp                `json:"captured_at,omitzero"`
	CreatedAt      Timestamp                 `json:"created_at"`
	ExpiresAt      *Timestamp                `json:"expires_at,omitzero"`
	Final          bool                      `json:"final"`
	From           *Timestamp                `json:"from,omitzero"`
	Groups         []OrganizationExportGroup `json:"groups"`
	ID             UUID                      `json:"id"`
	OrganizationID UUID                      `json:"organization_id"`
	RequestedBy    UUID                      `json:"requested_by"`
	SizeBytes      int64                     `json:"size_bytes"`
	Status         OrganizationExportStatus  `json:"status"`
	Until          *Timestamp                `json:"until,omitzero"`
}

type OrganizationExportList struct {
	Items []OrganizationExport `json:"items"`
}

type OrganizationExportPart struct {
	Data string `json:"data"`
	Last bool   `json:"last"`
	Part int64  `json:"part"`
}

type OrganizationExportRequest struct {
	From   *Timestamp                `json:"from,omitzero"`
	Groups []OrganizationExportGroup `json:"groups,omitzero"`
	Reason string                    `json:"reason"`
	Until  *Timestamp                `json:"until,omitzero"`
}

type OrganizationInvitation struct {
	ConsumedAt     *Timestamp       `json:"consumed_at,omitzero"`
	CreatedAt      Timestamp        `json:"created_at"`
	Email          string           `json:"email"`
	ExpiresAt      Timestamp        `json:"expires_at"`
	ID             UUID             `json:"id"`
	OrganizationID UUID             `json:"organization_id"`
	RevokedAt      *Timestamp       `json:"revoked_at,omitzero"`
	Role           OrganizationRole `json:"role"`
	Token          *string          `json:"token,omitzero"`
}

type OrganizationInvitationAccept struct {
	Token string `json:"token"`
}

type OrganizationInvitationList struct {
	Items []OrganizationInvitation `json:"items"`
}

type OrganizationInvitationRegister struct {
	DisplayName string `json:"display_name"`
	Password    string `json:"password"`
	Token       string `json:"token"`
	Username    string `json:"username"`
}

type OrganizationInvitationWrite struct {
	Email     string           `json:"email"`
	ExpiresAt Timestamp        `json:"expires_at"`
	Reason    *string          `json:"reason,omitzero"`
	Role      OrganizationRole `json:"role"`
}

type OrganizationLifecycle struct {
	Action OrganizationLifecycleAction `json:"action"`
	Reason string                      `json:"reason"`
}

type OrganizationList struct {
	Items []Organization `json:"items"`
}

type OrganizationMembership struct {
	CreatedAt      Timestamp                    `json:"created_at"`
	DisplayName    string                       `json:"display_name"`
	Email          string                       `json:"email"`
	OrganizationID UUID                         `json:"organization_id"`
	Role           OrganizationRole             `json:"role"`
	Status         OrganizationMembershipStatus `json:"status"`
	UpdatedAt      Timestamp                    `json:"updated_at"`
	UserID         UUID                         `json:"user_id"`
	Username       string                       `json:"username"`
}

type OrganizationMembershipChange struct {
	Action OrganizationMembershipChangeAction `json:"action"`
	Reason string                             `json:"reason"`
	Role   *OrganizationRole                  `json:"role,omitzero"`
}

type OrganizationMembershipList struct {
	Items []OrganizationMembership `json:"items"`
}

type OrganizationMigration struct {
	Destination     *MigrationDestination      `json:"destination,omitzero"`
	Extended        bool                       `json:"extended"`
	FinalExportID   *UUID                      `json:"final_export_id,omitzero"`
	RequestedAt     *Timestamp                 `json:"requested_at,omitzero"`
	RetrievalUntil  *Timestamp                 `json:"retrieval_until,omitzero"`
	Stage           OrganizationMigrationStage `json:"stage"`
	TransitionAt    *Timestamp                 `json:"transition_at,omitzero"`
	TransitionUntil *Timestamp                 `json:"transition_until,omitzero"`
}

type OrganizationMigrationChange struct {
	Action         OrganizationMigrationChangeAction `json:"action"`
	Destination    *MigrationDestination             `json:"destination,omitzero"`
	NoticeDays     *int64                            `json:"notice_days,omitzero"`
	Reason         string                            `json:"reason"`
	TransitionDays *int64                            `json:"transition_days,omitzero"`
}

type OrganizationServiceCredential struct {
	CreatedAt      Timestamp                                      `json:"created_at"`
	ExpiresAt      Timestamp                                      `json:"expires_at"`
	ID             UUID                                           `json:"id"`
	Name           string                                         `json:"name"`
	OrganizationID UUID                                           `json:"organization_id"`
	Permissions    []OrganizationServiceCredentialPermissionsItem `json:"permissions"`
	RevokedAt      *Timestamp                                     `json:"revoked_at,omitzero"`
	Token          *string                                        `json:"token,omitzero"`
}

type OrganizationServiceCredentialList struct {
	Items []OrganizationServiceCredential `json:"items"`
}

type OrganizationServiceCredentialWrite struct {
	ExpiresAt   Timestamp                                           `json:"expires_at"`
	Name        string                                              `json:"name"`
	Permissions []OrganizationServiceCredentialWritePermissionsItem `json:"permissions"`
	Reason      *string                                             `json:"reason,omitzero"`
}

type OrganizationTransfer struct {
	Reason string `json:"reason"`
	UserID UUID   `json:"user_id"`
}

type OrganizationUsage struct {
	AcceptedOnlineValidations *int64                 `json:"accepted_online_validations,omitzero"`
	ActiveProductionLineages  int64                  `json:"active_production_lineages"`
	At                        Timestamp              `json:"at"`
	BillingPeriod             *BillingPeriod         `json:"billing_period,omitzero"`
	Entitlement               *EntitlementDefinition `json:"entitlement,omitzero"`
	OrganizationID            UUID                   `json:"organization_id"`
	ProductionLineageSeconds  *int64                 `json:"production_lineage_seconds,omitzero"`
	Resources                 map[string]int64       `json:"resources"`
	Subscription              *Subscription          `json:"subscription,omitzero"`
}

type OrganizationWrite struct {
	Metadata       map[string]json.RawMessage `json:"metadata,omitzero"`
	Name           string                     `json:"name"`
	Reason         *string                    `json:"reason,omitzero"`
	RequirePasskey *bool                      `json:"require_passkey,omitzero"`
	Settings       map[string]json.RawMessage `json:"settings,omitzero"`
	Slug           *string                    `json:"slug,omitzero"`
}

type PasskeyAssertion struct {
	Challenge  string                     `json:"challenge"`
	Credential map[string]json.RawMessage `json:"credential"`
}

type PasskeyList struct {
	Items []Passkey `json:"items"`
}

type PasskeyOptions struct {
	PublicKey map[string]json.RawMessage `json:"publicKey"`
}

type PasskeyRegistration struct {
	Challenge  string                     `json:"challenge"`
	Credential map[string]json.RawMessage `json:"credential"`
	Name       string                     `json:"name"`
}

type PasskeyRemoval struct {
	ID UUID `json:"id"`
}

type Product struct {
	CreatedAt   Timestamp `json:"created_at"`
	Description string    `json:"description"`
	ID          UUID      `json:"id"`
	Name        string    `json:"name"`
	Scopes      []string  `json:"scopes"`
	Slug        string    `json:"slug"`
	UpdatedAt   Timestamp `json:"updated_at"`
}

type ProductConfigReplacement struct {
	Entries []ProductConfigEntryWrite `json:"entries"`
	Reason  *string                   `json:"reason,omitzero"`
}

type ProductConfiguration struct {
	Entries   []ConfigurationEntry `json:"entries"`
	ProductID UUID                 `json:"product_id"`
}

type ProductContractPage struct {
	Items      []*ProductContractReview `json:"items"`
	Limit      int64                    `json:"limit"`
	Offset     int64                    `json:"offset"`
	TotalCount int64                    `json:"total_count"`
}

type ProductContractReview struct {
	AppliedAt        *Timestamp                      `json:"applied_at,omitzero"`
	Blocking         bool                            `json:"blocking"`
	Changes          []Change                        `json:"changes"`
	ContentSha256    string                          `json:"content_sha256"`
	CreatedAt        Timestamp                       `json:"created_at"`
	DiscoveredAt     Timestamp                       `json:"discovered_at"`
	ID               string                          `json:"id"`
	Manifest         *Manifest                       `json:"manifest"`
	ProductID        *string                         `json:"product_id,omitzero"`
	ProductName      string                          `json:"product_name"`
	ProductSlug      string                          `json:"product_slug"`
	ReviewedAt       *Timestamp                      `json:"reviewed_at,omitzero"`
	SourceIdentifier string                          `json:"source_identifier"`
	SourceName       string                          `json:"source_name"`
	SourceType       ProductContractReviewSourceType `json:"source_type"`
	Status           ProductContractReviewStatus     `json:"status"`
	UpdatedAt        Timestamp                       `json:"updated_at"`
	ValidationError  *string                         `json:"validation_error,omitzero"`
}

type ProductPage struct {
	Items      []Product `json:"items"`
	Limit      int64     `json:"limit"`
	Offset     int64     `json:"offset"`
	TotalCount int64     `json:"total_count"`
}

type ProductReport struct {
	Breakdown AnalyticsBreakdown `json:"breakdown"`
	Signals   AnalyticsSummary   `json:"signals"`
}

type ProductWrite struct {
	Description *string  `json:"description,omitzero"`
	Name        string   `json:"name"`
	Reason      *string  `json:"reason,omitzero"`
	Scopes      []string `json:"scopes"`
	Slug        *string  `json:"slug,omitzero"`
}

type RatePolicy struct {
	Burst     int64             `json:"burst"`
	Limit     int64             `json:"limit"`
	Subject   RatePolicySubject `json:"subject"`
	SubjectID UUID              `json:"subject_id"`
	Window    string            `json:"window"`
}

type RatePolicyPage struct {
	Items      []RatePolicy `json:"items"`
	Limit      int64        `json:"limit"`
	Offset     int64        `json:"offset"`
	TotalCount int64        `json:"total_count"`
}

type RatePolicyWrite struct {
	Burst     int64                  `json:"burst"`
	Limit     int64                  `json:"limit"`
	Reason    *string                `json:"reason,omitzero"`
	Subject   RatePolicyWriteSubject `json:"subject"`
	SubjectID UUID                   `json:"subject_id"`
	Window    string                 `json:"window"`
}

type ReplacementDelivery struct {
	Delivery Delivery         `json:"delivery"`
	Token    Bytes32Base64URL `json:"token"`
	URL      string           `json:"url"`
}

type RevokeConsumerAccess struct {
	Reason string `json:"reason"`
	UserID *UUID  `json:"user_id,omitzero"`
}

type RuntimeInstance struct {
	ControlRevision  int64                 `json:"control_revision"`
	CreatedAt        Timestamp             `json:"created_at"`
	CurrentLease     *RuntimeLease         `json:"current_lease,omitzero"`
	ID               RuntimeInstanceID     `json:"id"`
	LastSeenAt       *Timestamp            `json:"last_seen_at,omitzero"`
	LicenseLineageID UUID                  `json:"license_lineage_id"`
	Name             string                `json:"name"`
	PublicJwk        Ed25519PublicKey      `json:"public_jwk"`
	RevokedAt        *Timestamp            `json:"revoked_at,omitzero"`
	Status           RuntimeInstanceStatus `json:"status"`
	Thumbprint       Bytes32Base64URL      `json:"thumbprint"`
	UpdatedAt        Timestamp             `json:"updated_at"`
}

type RuntimeInstanceID string

type RuntimeInstancePage struct {
	ActiveLeases       int64             `json:"active_leases"`
	AvailableInstances int64             `json:"available_instances"`
	Items              []RuntimeInstance `json:"items"`
	MaxInstances       int64             `json:"max_instances"`
	TotalCount         int64             `json:"total_count"`
}

type ScopedConfigReplacement struct {
	Overrides []ProductConfigOverride `json:"overrides"`
	Reason    *string                 `json:"reason,omitzero"`
}

type ScopedConfiguration struct {
	APIKeyID    *UUID                `json:"api_key_id,omitzero"`
	Entries     []ConfigurationEntry `json:"entries"`
	GeneratedAt *Timestamp           `json:"generated_at,omitzero"`
	LicenseID   *UUID                `json:"license_id,omitzero"`
	ProductID   UUID                 `json:"product_id"`
}

type SignalPage struct {
	Items      []OperationalSignal `json:"items"`
	Limit      int64               `json:"limit"`
	Offset     int64               `json:"offset"`
	TotalCount int64               `json:"total_count"`
}

type Snapshot struct {
	Artifact         ArtifactString `json:"artifact"`
	ExpiresAt        Timestamp      `json:"expires_at"`
	ID               UUID           `json:"id"`
	IssuedAt         Timestamp      `json:"issued_at"`
	LicenseID        UUID           `json:"license_id"`
	LicenseLineageID UUID           `json:"license_lineage_id"`
	OutpostIssuer    *OutpostIssuer `json:"outpost_issuer,omitzero"`
	Revision         int64          `json:"revision"`
	SigningKeyID     string         `json:"signing_key_id"`
}

type StagedLicense struct {
	Delivery           Delivery       `json:"delivery"`
	License            License        `json:"license"`
	LicensedDeployment LicenseLineage `json:"licensed_deployment"`
}

type StrongEntityTag string

type Timestamp string

type TroubleshootingReport struct {
	Checks      []ResourceCheck `json:"checks"`
	GeneratedAt Timestamp       `json:"generated_at"`
	Status      string          `json:"status"`
}

type UUID string

type UsageAggregateExport struct {
	ExportedAt Timestamp        `json:"exported_at"`
	Items      []UsageAggregate `json:"items"`
	Limit      int64            `json:"limit"`
	Offset     int64            `json:"offset"`
	TotalCount int64            `json:"total_count"`
}

type UsageAggregatePage struct {
	Items      []UsageAggregate `json:"items"`
	Limit      int64            `json:"limit"`
	Offset     int64            `json:"offset"`
	TotalCount int64            `json:"total_count"`
}

type UsagePolicy struct {
	CreatedAt                Timestamp         `json:"created_at"`
	CriticalThresholdPercent int64             `json:"critical_threshold_percent"`
	CurrentWindow            UsageWindow       `json:"current_window"`
	ID                       UUID              `json:"id"`
	Limit                    int64             `json:"limit"`
	Mode                     UsagePolicyMode   `json:"mode"`
	Period                   UsagePolicyPeriod `json:"period"`
	PrivateReserve           *int64            `json:"private_reserve,omitzero"`
	ProductID                UUID              `json:"product_id"`
	Subject                  UsageSubject      `json:"subject"`
	SubjectID                string            `json:"subject_id"`
	UpdatedAt                Timestamp         `json:"updated_at"`
	WarningThresholdPercent  int64             `json:"warning_threshold_percent"`
}

type UsagePolicyPage struct {
	Items      []UsagePolicy `json:"items"`
	Limit      int64         `json:"limit"`
	Offset     int64         `json:"offset"`
	TotalCount int64         `json:"total_count"`
}

type UsagePolicyWrite struct {
	CriticalThresholdPercent int64                  `json:"critical_threshold_percent"`
	Limit                    int64                  `json:"limit"`
	Mode                     UsagePolicyWriteMode   `json:"mode"`
	Period                   UsagePolicyWritePeriod `json:"period"`
	PrivateReserve           *int64                 `json:"private_reserve,omitzero"`
	ProductID                UUID                   `json:"product_id"`
	Reason                   *string                `json:"reason,omitzero"`
	Subject                  UsageSubject           `json:"subject"`
	SubjectID                string                 `json:"subject_id"`
	WarningThresholdPercent  int64                  `json:"warning_threshold_percent"`
}

type ValidationEventExport struct {
	ExportedAt Timestamp         `json:"exported_at"`
	Items      []ValidationEvent `json:"items"`
	Limit      int64             `json:"limit"`
	Offset     int64             `json:"offset"`
	TotalCount int64             `json:"total_count"`
}

type ValidationEventPage struct {
	Items      []ValidationEvent `json:"items"`
	Limit      int64             `json:"limit"`
	Offset     int64             `json:"offset"`
	TotalCount int64             `json:"total_count"`
}

type APIKeyDeployment struct {
	CurrentLicenseID *UUID       `json:"current_license_id,omitzero"`
	Environment      Environment `json:"environment"`
	ID               UUID        `json:"id"`
	Mode             LicenseMode `json:"mode"`
	Name             string      `json:"name"`
	ProductID        UUID        `json:"product_id"`
	Status           string      `json:"status"`
}

type Adoption struct {
	ObservedSince    Timestamp         `json:"observed_since"`
	ObservedUntil    Timestamp         `json:"observed_until"`
	TotalValidations int64             `json:"total_validations"`
	Versions         []AdoptionVersion `json:"versions"`
}

type ArtifactString string

type AssignedConsumer struct {
	Consumer  Consumer  `json:"consumer"`
	CreatedAt Timestamp `json:"created_at"`
	UpdatedAt Timestamp `json:"updated_at"`
}

type AssignedOperator struct {
	ConsumerID string    `json:"consumer_id"`
	CreatedAt  Timestamp `json:"created_at"`
	UpdatedAt  Timestamp `json:"updated_at"`
	User       Operator  `json:"user"`
}

type AuditEvent struct {
	Action               string          `json:"action"`
	Actor                AuditActor      `json:"actor"`
	EffectivePermissions []string        `json:"effective_permissions"`
	ID                   UUID            `json:"id"`
	Metadata             json.RawMessage `json:"metadata"`
	OccurredAt           Timestamp       `json:"occurred_at"`
	OrganizationID       string          `json:"organization_id"`
	Outcome              string          `json:"outcome"`
	Reason               string          `json:"reason"`
	ResourceID           string          `json:"resource_id"`
	ResourceType         string          `json:"resource_type"`
}

type BillingPeriod struct {
	CreatedAt      Timestamp `json:"created_at"`
	EndsAt         Timestamp `json:"ends_at"`
	ID             UUID      `json:"id"`
	OrganizationID UUID      `json:"organization_id"`
	StartsAt       Timestamp `json:"starts_at"`
}

type Bytes32Base64URL string

type Change struct {
	Blocking bool      `json:"blocking"`
	Config   *Config   `json:"config,omitzero"`
	Endpoint *Endpoint `json:"endpoint,omitzero"`
	Kind     string    `json:"kind"`
	Message  string    `json:"message"`
	Scope    *string   `json:"scope,omitzero"`
	Severity string    `json:"severity"`
}

type ConfigField struct {
	Key       string `json:"key"`
	Secret    bool   `json:"secret"`
	ValueType string `json:"value_type"`
}

type CredentialVersion struct {
	APIKeyID  UUID      `json:"api_key_id"`
	CreatedAt Timestamp `json:"created_at"`
	ID        UUID      `json:"id"`
	Prefix    string    `json:"prefix"`
	Status    string    `json:"status"`
	Version   int64     `json:"version"`
}

type DashboardAttention struct {
	ExpiringLicenses    int64 `json:"expiring_licenses"`
	HighSeveritySignals int64 `json:"high_severity_signals"`
	OpenIncidents       int64 `json:"open_incidents"`
	RejectedValidations int64 `json:"rejected_validations"`
}

type DashboardBucket struct {
	Count int64  `json:"count"`
	Label string `json:"label"`
}

type DashboardCounts struct {
	ActiveAPIKeys  int64 `json:"active_api_keys"`
	APIKeys        int64 `json:"api_keys"`
	Consumers      int64 `json:"consumers"`
	IssuedLicenses int64 `json:"issued_licenses"`
	Licenses       int64 `json:"licenses"`
	Users          int64 `json:"users"`
}

type DashboardLicenseUsage struct {
	AcceptedValidations int64      `json:"accepted_validations"`
	ActiveLicenses      int64      `json:"active_licenses"`
	LastOccurredAt      *Timestamp `json:"last_occurred_at,omitzero"`
	RejectedValidations int64      `json:"rejected_validations"`
	TotalValidations    int64      `json:"total_validations"`
}

type DashboardUsage struct {
	AcceptedValidations int64 `json:"accepted_validations"`
	RejectedValidations int64 `json:"rejected_validations"`
	TotalValidations    int64 `json:"total_validations"`
}

type Ed25519PublicKey struct {
	Crv string           `json:"crv"`
	Kty string           `json:"kty"`
	X   Bytes32Base64URL `json:"x"`
}

type EnrollmentKey struct {
	ActivatedAt      *Timestamp       `json:"activated_at,omitzero"`
	Algorithm        string           `json:"algorithm"`
	CreatedAt        Timestamp        `json:"created_at"`
	ID               UUID             `json:"id"`
	LicenseLineageID UUID             `json:"license_lineage_id"`
	PublicJwk        Ed25519PublicKey `json:"public_jwk"`
	RetireAt         *Timestamp       `json:"retire_at,omitzero"`
	RevokedAt        *Timestamp       `json:"revoked_at,omitzero"`
	Status           string           `json:"status"`
	Thumbprint       string           `json:"thumbprint"`
	Version          int64            `json:"version"`
}

type EntitlementDefinition struct {
	CreatedAt Timestamp         `json:"created_at"`
	ID        UUID              `json:"id"`
	Limits    map[string]*int64 `json:"limits"`
	Name      string            `json:"name"`
	Slug      string            `json:"slug"`
	Version   int64             `json:"version"`
}

type EntityBucket struct {
	AcceptedValidations int64     `json:"accepted_validations"`
	ID                  string    `json:"id"`
	LastOccurredAt      Timestamp `json:"last_occurred_at"`
	Name                string    `json:"name"`
	ProductID           *string   `json:"product_id,omitzero"`
	RejectedValidations int64     `json:"rejected_validations"`
	RejectionRate       float64   `json:"rejection_rate"`
	Scope               *string   `json:"scope,omitzero"`
	SuccessRate         float64   `json:"success_rate"`
	TotalValidations    int64     `json:"total_validations"`
}

type ExpectedIntegration struct {
	RequiredInputs     []IntegrationInput `json:"required_inputs"`
	ValidationEndpoint ValidationEndpoint `json:"validation_endpoint"`
}

type IntegrationCheck struct {
	Category string `json:"category"`
	Message  string `json:"message"`
	Name     string `json:"name"`
	Status   string `json:"status"`
}

type IntegrationHealth struct {
	AcceptedValidations int64     `json:"accepted_validations"`
	APIKeyID            UUID      `json:"api_key_id"`
	APIKeyName          string    `json:"api_key_name"`
	ConsumerID          string    `json:"consumer_id"`
	ConsumerName        string    `json:"consumer_name"`
	HealthScore         float64   `json:"health_score"`
	LastOccurredAt      Timestamp `json:"last_occurred_at"`
	RejectedValidations int64     `json:"rejected_validations"`
	RejectionRate       float64   `json:"rejection_rate"`
	SuccessRate         float64   `json:"success_rate"`
	TopIssueCount       *int64    `json:"top_issue_count,omitzero"`
	TopIssueReason      *string   `json:"top_issue_reason,omitzero"`
	TotalValidations    int64     `json:"total_validations"`
}

type Manifest struct {
	Endpoints     []Endpoint        `json:"endpoints"`
	Metadata      map[string]string `json:"metadata,omitzero"`
	Product       Product           `json:"product"`
	ProductConfig []Config          `json:"product_config,omitzero"`
	SchemaVersion int64             `json:"schema_version"`
	Scopes        []Scope           `json:"scopes"`
}

type NotificationDelivery struct {
	APIVersion     string                        `json:"api_version"`
	Attempts       int64                         `json:"attempts"`
	ChannelID      UUID                          `json:"channel_id"`
	CreatedAt      Timestamp                     `json:"created_at"`
	DeliveredAt    *Timestamp                    `json:"delivered_at,omitzero"`
	Error          *string                       `json:"error,omitzero"`
	EventType      NotificationDeliveryEventType `json:"event_type"`
	ID             UUID                          `json:"id"`
	LastAttemptAt  *Timestamp                    `json:"last_attempt_at,omitzero"`
	NextAttemptAt  Timestamp                     `json:"next_attempt_at"`
	OrganizationID UUID                          `json:"organization_id"`
	Payload        json.RawMessage               `json:"payload"`
	RuleID         UUID                          `json:"rule_id"`
	Severity       string                        `json:"severity"`
	SourceID       string                        `json:"source_id"`
	SourceType     string                        `json:"source_type"`
	Status         NotificationDeliveryStatus    `json:"status"`
	UpdatedAt      Timestamp                     `json:"updated_at"`
}

type NotificationDestination interface{ isNotificationDestination() }

func (WebhookDestination) isNotificationDestination()     {}
func (EventBridgeDestination) isNotificationDestination() {}
func (NATSDestination) isNotificationDestination()        {}
func (EmptyObject) isNotificationDestination()            {}

type NotificationDestinationState struct {
	DestinationConfigured          *bool                                 `json:"destination_configured,omitzero"`
	HeadersConfigured              *bool                                 `json:"headers_configured,omitzero"`
	PreviousSigningSecretExpiresAt *Timestamp                            `json:"previous_signing_secret_expires_at,omitzero"`
	Provider                       *NotificationDestinationStateProvider `json:"provider,omitzero"`
	SigningSecretActivatedAt       *Timestamp                            `json:"signing_secret_activated_at,omitzero"`
	URLConfigured                  *bool                                 `json:"url_configured,omitzero"`
}

type NotificationRuleConfig struct {
	DaysBeforeExpiry *int64   `json:"days_before_expiry,omitzero"`
	SignalRules      []string `json:"signal_rules,omitzero"`
}

type OfflineResponseSigningKey struct {
	KeyID         string           `json:"key_id"`
	Proof         Ed25519Proof     `json:"proof"`
	PublicJwk     Ed25519PublicKey `json:"public_jwk"`
	ValidatorUrls []string         `json:"validator_urls"`
}

type OperationalSignal struct {
	APIKeyID   UUID            `json:"api_key_id"`
	DetectedAt Timestamp       `json:"detected_at"`
	ID         UUID            `json:"id"`
	Message    string          `json:"message"`
	Metadata   json.RawMessage `json:"metadata"`
	Rule       string          `json:"rule"`
	Severity   string          `json:"severity"`
}

type OperatorSession struct {
	AccessToken Bytes32Base64URL `json:"access_token"`
	ExpiresAt   Timestamp        `json:"expires_at"`
}

type OutpostIssuer struct {
	Key      LicenseIssuerKey `json:"key"`
	Rotation *IssuerRotation  `json:"rotation,omitzero"`
	Sha256   string           `json:"sha256"`
}

type Passkey struct {
	CreatedAt  Timestamp `json:"created_at"`
	Current    bool      `json:"current"`
	ID         UUID      `json:"id"`
	LastUsedAt *string   `json:"last_used_at"`
	Name       string    `json:"name"`
}

type PreviewAffected struct {
	APIKeys   []PreviewKey      `json:"api_keys"`
	Consumers []PreviewConsumer `json:"consumers"`
	Users     []PreviewUser     `json:"users"`
}

type PreviewProposed struct {
	ChangeType *PreviewProposedChangeType `json:"change_type,omitzero"`
	ConsumerID *string                    `json:"consumer_id,omitzero"`
	RateLimit  *PreviewRateLimit          `json:"rate_limit,omitzero"`
	Scopes     []string                   `json:"scopes,omitzero"`
	UsageLimit *PreviewUsageLimit         `json:"usage_limit,omitzero"`
	UserID     *string                    `json:"user_id,omitzero"`
}

type PreviewSummary struct {
	AffectedAPIKeys          int64 `json:"affected_api_keys"`
	AffectedConsumers        int64 `json:"affected_consumers"`
	AffectedLicenses         int64 `json:"affected_licenses"`
	AffectedRuntimeInstances int64 `json:"affected_runtime_instances"`
	AffectedUsers            int64 `json:"affected_users"`
	BreakingChanges          int64 `json:"breaking_changes"`
}

type PreviewWarning struct {
	Message  string `json:"message"`
	Severity string `json:"severity"`
}

type ProductConfigEntryWrite struct {
	Key       ConfigurationKey                 `json:"key"`
	Secret    bool                             `json:"secret"`
	Value     json.RawMessage                  `json:"value,omitzero"`
	ValueType ProductConfigEntryWriteValueType `json:"value_type"`
}

type ProductConfigOverride struct {
	Key   ConfigurationKey `json:"key"`
	Value json.RawMessage  `json:"value"`
}

type PublishablePolicy struct {
	AllowedOrigins         []string `json:"allowed_origins,omitzero"`
	RequestsPerIPPerMinute *int64   `json:"requests_per_ip_per_minute,omitzero"`
	RequireAuthorization   *bool    `json:"require_authorization,omitzero"`
}

type RateLimit struct {
	Burst  int64  `json:"burst"`
	Limit  int64  `json:"limit"`
	Window string `json:"window"`
}

type RateLimitStatus struct {
	Configured bool `json:"configured"`
	Direct     bool `json:"direct"`
}

type ReasonBucket struct {
	Category string              `json:"category"`
	Count    int64               `json:"count"`
	Outcome  ReasonBucketOutcome `json:"outcome"`
	Rate     float64             `json:"rate"`
	Reason   string              `json:"reason"`
}

type ResourceCheck struct {
	Action   *string `json:"action,omitzero"`
	Category string  `json:"category"`
	Message  string  `json:"message"`
	Name     string  `json:"name"`
	Status   string  `json:"status"`
}

type Restriction struct {
	CIDR string          `json:"cidr"`
	Mode RestrictionMode `json:"mode"`
}

type RuntimeLease struct {
	ExpiresAt         Timestamp         `json:"expires_at"`
	ID                UUID              `json:"id"`
	IssuedAt          Timestamp         `json:"issued_at"`
	LicenseID         UUID              `json:"license_id"`
	LicenseLineageID  UUID              `json:"license_lineage_id"`
	RuntimeInstanceID RuntimeInstanceID `json:"runtime_instance_id"`
}

type SecretVersion struct {
	CreatedAt      Timestamp  `json:"created_at"`
	GraceExpiresAt *Timestamp `json:"grace_expires_at,omitzero"`
	RetiredAt      *Timestamp `json:"retired_at,omitzero"`
	Status         string     `json:"status"`
	Usable         bool       `json:"usable"`
	Version        int64      `json:"version"`
}

type SimulatedRate struct {
	Allowed    bool      `json:"allowed"`
	Limit      int64     `json:"limit"`
	Remaining  int64     `json:"remaining"`
	ResetAt    Timestamp `json:"reset_at"`
	RetryAfter *string   `json:"retry_after,omitzero"`
	Subject    string    `json:"subject"`
	SubjectID  string    `json:"subject_id"`
}

type SimulatedUsage struct {
	Allowed   bool                   `json:"allowed"`
	BlockedBy *SimulatedUsagePolicy  `json:"blocked_by,omitzero"`
	Policies  []SimulatedUsagePolicy `json:"policies"`
}

type SimulationCheck struct {
	Message string  `json:"message"`
	Name    string  `json:"name"`
	Reason  *string `json:"reason,omitzero"`
	Status  string  `json:"status"`
}

type Subscription struct {
	CreatedAt               Timestamp  `json:"created_at"`
	EndsAt                  *Timestamp `json:"ends_at,omitzero"`
	EntitlementDefinitionID UUID       `json:"entitlement_definition_id"`
	GraceEndsAt             *Timestamp `json:"grace_ends_at,omitzero"`
	ID                      UUID       `json:"id"`
	OrganizationID          UUID       `json:"organization_id"`
	StartsAt                Timestamp  `json:"starts_at"`
	TrialEndsAt             *Timestamp `json:"trial_ends_at,omitzero"`
}

type UsageAggregate struct {
	APIKeyID       string                `json:"api_key_id"`
	Count          int64                 `json:"count"`
	LastOccurredAt Timestamp             `json:"last_occurred_at"`
	LicenseID      *UUID                 `json:"license_id,omitzero"`
	Outcome        UsageAggregateOutcome `json:"outcome"`
	ProductID      UUID                  `json:"product_id"`
	Reason         string                `json:"reason"`
	Scope          string                `json:"scope"`
	WindowDuration string                `json:"window_duration"`
	WindowStart    Timestamp             `json:"window_start"`
}

type UsageLimit struct {
	CriticalThresholdPercent int64            `json:"critical_threshold_percent"`
	Limit                    int64            `json:"limit"`
	Mode                     UsageLimitMode   `json:"mode"`
	Period                   UsageLimitPeriod `json:"period"`
	PrivateReserve           *int64           `json:"private_reserve,omitzero"`
	WarningThresholdPercent  int64            `json:"warning_threshold_percent"`
}

type UsageWindow struct {
	PublicUsed  *int64     `json:"public_used,omitzero"`
	Remaining   int64      `json:"remaining"`
	Used        int64      `json:"used"`
	WindowEnd   *Timestamp `json:"window_end,omitzero"`
	WindowStart Timestamp  `json:"window_start"`
}

type ValidationContext struct {
	Environment Environment `json:"environment"`
	ProductID   UUID        `json:"product_id"`
	Scope       string      `json:"scope"`
}

type ValidationEvent struct {
	APIKeyID      *UUID                  `json:"api_key_id,omitzero"`
	ID            UUID                   `json:"id"`
	LicenseID     *UUID                  `json:"license_id,omitzero"`
	OccurredAt    Timestamp              `json:"occurred_at"`
	Outcome       ValidationEventOutcome `json:"outcome"`
	ProductID     UUID                   `json:"product_id"`
	Reason        string                 `json:"reason"`
	RemoteIP      *string                `json:"remote_ip,omitzero"`
	Scope         string                 `json:"scope"`
	SecretID      *UUID                  `json:"secret_id,omitzero"`
	SecretVersion *int64                 `json:"secret_version,omitzero"`
	UserAgent     *string                `json:"user_agent,omitzero"`
}

type AdoptionVersion struct {
	GraceExpiresAt *Timestamp `json:"grace_expires_at,omitzero"`
	LastSeenAt     *Timestamp `json:"last_seen_at,omitzero"`
	Share          float64    `json:"share"`
	Status         string     `json:"status"`
	Usable         bool       `json:"usable"`
	Validations    int64      `json:"validations"`
	Version        int64      `json:"version"`
}

type AuditActor struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

type Config struct {
	Key       string          `json:"key"`
	Secret    bool            `json:"secret"`
	Value     json.RawMessage `json:"value"`
	ValueType string          `json:"value_type"`
}

type Ed25519Proof string

type EmptyObject struct{}

type Endpoint struct {
	Description *string `json:"description,omitzero"`
	Method      string  `json:"method"`
	Path        string  `json:"path"`
	Scope       string  `json:"scope"`
}

type EventBridgeDestination struct {
	DetailType   *string                        `json:"detail_type,omitzero"`
	EventBusName string                         `json:"event_bus_name"`
	Provider     EventBridgeDestinationProvider `json:"provider"`
	Region       string                         `json:"region"`
	Source       string                         `json:"source"`
}

type IntegrationInput struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
	Source string `json:"source"`
}

type IssuerRotation struct {
	Authorization string           `json:"authorization"`
	Previous      LicenseIssuerKey `json:"previous"`
}

type LicenseIssuerKey struct {
	KeyID     string           `json:"key_id"`
	PublicJwk Ed25519PublicKey `json:"public_jwk"`
}

type NATSDestination struct {
	Name     *string                 `json:"name,omitzero"`
	Provider NATSDestinationProvider `json:"provider"`
	Subject  string                  `json:"subject"`
	Urls     []string                `json:"urls"`
}

type PreviewConsumer struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Reasons []string `json:"reasons"`
}

type PreviewKey struct {
	ConsumerID   string      `json:"consumer_id"`
	ConsumerName string      `json:"consumer_name"`
	Environment  Environment `json:"environment"`
	ID           UUID        `json:"id"`
	Name         string      `json:"name"`
	Products     []string    `json:"products"`
	Reasons      []string    `json:"reasons"`
	Scopes       []string    `json:"scopes"`
	Status       string      `json:"status"`
}

type PreviewRateLimit struct {
	Burst     *int64                  `json:"burst,omitzero"`
	Limit     *int64                  `json:"limit,omitzero"`
	Subject   PreviewRateLimitSubject `json:"subject"`
	SubjectID string                  `json:"subject_id"`
	Window    *string                 `json:"window,omitzero"`
}

type PreviewUsageLimit struct {
	ProductID UUID         `json:"product_id"`
	Subject   UsageSubject `json:"subject"`
	SubjectID string       `json:"subject_id"`
}

type PreviewUser struct {
	Admin       bool     `json:"admin"`
	DisplayName string   `json:"display_name"`
	Email       string   `json:"email"`
	ID          UUID     `json:"id"`
	Reasons     []string `json:"reasons"`
}

type Scope struct {
	Description *string `json:"description,omitzero"`
	Name        string  `json:"name"`
}

type SimulatedUsagePolicy struct {
	Limit          int64                      `json:"limit"`
	Mode           SimulatedUsagePolicyMode   `json:"mode"`
	Period         SimulatedUsagePolicyPeriod `json:"period"`
	PolicyID       UUID                       `json:"policy_id"`
	PrivateReserve *int64                     `json:"private_reserve,omitzero"`
	ProductID      UUID                       `json:"product_id"`
	PublicUsed     *int64                     `json:"public_used,omitzero"`
	Remaining      int64                      `json:"remaining"`
	Subject        UsageSubject               `json:"subject"`
	SubjectID      string                     `json:"subject_id"`
	Used           int64                      `json:"used"`
	WindowEnd      *Timestamp                 `json:"window_end,omitzero"`
	WindowStart    Timestamp                  `json:"window_start"`
}

type ValidationEndpoint struct {
	BodyFields []string `json:"body_fields"`
	Headers    []string `json:"headers"`
	Method     string   `json:"method"`
	Path       string   `json:"path"`
}

type WebhookDestination struct {
	Headers map[string]string `json:"headers,omitzero"`
	URL     string            `json:"url"`
}

type AcceptOrganizationInvitationParams struct {
	Body OrganizationInvitationAccept
}

// AcceptOrganizationInvitation Accept an invitation as the intended signed-in identity.
func (c *Client) AcceptOrganizationInvitation(ctx context.Context, params AcceptOrganizationInvitationParams, options ...CallOptions) (Organization, error) {
	return requestJSON[Organization](ctx, c, "POST", "/organization-invitations/accept", nil, nil, params.Body, true, []int{200}, options)
}

type AcknowledgeIncidentParams struct {
	UkkuOrganization UUID
	ID               UUID
	Body             AuditInput
}

// AcknowledgeIncident Acknowledge an incident.
func (c *Client) AcknowledgeIncident(ctx context.Context, params AcknowledgeIncidentParams, options ...CallOptions) (Incident, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[Incident](ctx, c, "POST", "/incidents/"+segment(string(params.ID))+"/acknowledge", nil, headers, params.Body, true, []int{200}, options)
}

type ActivateAPIKeyParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	IfMatch          *StrongEntityTag
	Body             KeyLifecycleRequest
}

// ActivateAPIKey Activate an API key.
func (c *Client) ActivateAPIKey(ctx context.Context, params ActivateAPIKeyParams, options ...CallOptions) (APIKey, error) {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.IfMatch != nil {
		headers.Set("If-Match", string(*params.IfMatch))
	}
	return requestJSON[APIKey](ctx, c, "POST", "/api-keys/"+segment(string(params.ID))+"/activate", nil, headers, params.Body, true, []int{200}, options)
}

type ActivateConsumerParams struct {
	UkkuOrganization UUID
	Consumer         string
	Body             AuditReason
}

// ActivateConsumer Activate a consumer.
func (c *Client) ActivateConsumer(ctx context.Context, params ActivateConsumerParams, options ...CallOptions) (Consumer, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[Consumer](ctx, c, "POST", "/consumers/"+segment(string(params.Consumer))+"/activate", nil, headers, params.Body, true, []int{200}, options)
}

type ApplyProductContractParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	Body             AuditInput
}

// ApplyProductContract Apply a product contract review.
func (c *Client) ApplyProductContract(ctx context.Context, params ApplyProductContractParams, options ...CallOptions) (ProductContractReview, error) {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[ProductContractReview](ctx, c, "POST", "/product-contracts/"+segment(string(params.ID))+"/apply", nil, headers, params.Body, true, []int{200}, options)
}

// BeginPasskeyLogin Begin passwordless sign-in.
func (c *Client) BeginPasskeyLogin(ctx context.Context, options ...CallOptions) (PasskeyOptions, error) {
	return requestJSON[PasskeyOptions](ctx, c, "POST", "/auth/passkeys/login/options", nil, nil, nil, false, []int{200}, options)
}

// BeginPasskeyRegistration Begin registration from a recent session.
func (c *Client) BeginPasskeyRegistration(ctx context.Context, options ...CallOptions) (PasskeyOptions, error) {
	return requestJSON[PasskeyOptions](ctx, c, "POST", "/auth/passkeys/register/options", nil, nil, nil, true, []int{200}, options)
}

// BeginPasskeyVerification Begin verification for the current operator.
func (c *Client) BeginPasskeyVerification(ctx context.Context, options ...CallOptions) (PasskeyOptions, error) {
	return requestJSON[PasskeyOptions](ctx, c, "POST", "/auth/passkeys/verify/options", nil, nil, nil, true, []int{200}, options)
}

type ChangeOrganizationLifecycleParams struct {
	ID   UUID
	Body OrganizationLifecycle
}

// ChangeOrganizationLifecycle Change organization lifecycle.
func (c *Client) ChangeOrganizationLifecycle(ctx context.Context, params ChangeOrganizationLifecycleParams, options ...CallOptions) (Organization, error) {
	return requestJSON[Organization](ctx, c, "POST", "/organizations/"+segment(string(params.ID))+"/lifecycle", nil, nil, params.Body, true, []int{200}, options)
}

type ChangeOrganizationMemberParams struct {
	ID   UUID
	User UUID
	Body OrganizationMembershipChange
}

// ChangeOrganizationMember Change membership role or lifecycle.
func (c *Client) ChangeOrganizationMember(ctx context.Context, params ChangeOrganizationMemberParams, options ...CallOptions) (OrganizationMembership, error) {
	return requestJSON[OrganizationMembership](ctx, c, "POST", "/organizations/"+segment(string(params.ID))+"/members/"+segment(string(params.User))+"/change", nil, nil, params.Body, true, []int{200}, options)
}

type ChangeOrganizationMigrationParams struct {
	ID   UUID
	Body OrganizationMigrationChange
}

// ChangeOrganizationMigration Update switching instructions after a fresh owner sign-in.
func (c *Client) ChangeOrganizationMigration(ctx context.Context, params ChangeOrganizationMigrationParams, options ...CallOptions) (OrganizationMigration, error) {
	return requestJSON[OrganizationMigration](ctx, c, "POST", "/organizations/"+segment(string(params.ID))+"/migration", nil, nil, params.Body, true, []int{200}, options)
}

type ClearOperatorConsumerAccessParams struct {
	UkkuOrganization UUID
	ID               UUID
	Body             AuditReason
}

// ClearOperatorConsumerAccess Clear an operator’s consumer assignments.
func (c *Client) ClearOperatorConsumerAccess(ctx context.Context, params ClearOperatorConsumerAccessParams, options ...CallOptions) error {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return noContent(ctx, c, "DELETE", "/users/"+segment(string(params.ID))+"", nil, headers, params.Body, true, []int{204}, options)
}

type CompleteAPIKeyRotationParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	IfMatch          *StrongEntityTag
	Body             KeyLifecycleRequest
}

// CompleteAPIKeyRotation Complete credential rotation.
func (c *Client) CompleteAPIKeyRotation(ctx context.Context, params CompleteAPIKeyRotationParams, options ...CallOptions) (APIKey, error) {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.IfMatch != nil {
		headers.Set("If-Match", string(*params.IfMatch))
	}
	return requestJSON[APIKey](ctx, c, "POST", "/api-keys/"+segment(string(params.ID))+"/complete-rotation", nil, headers, params.Body, true, []int{200}, options)
}

type CreateAPIKeyParams struct {
	UkkuOrganization UUID
	Body             APIKeyCreation
}

// CreateAPIKey Issue a key for an eligible deployment and consumer.
func (c *Client) CreateAPIKey(ctx context.Context, params CreateAPIKeyParams, options ...CallOptions) (IssuedAPIKey, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[IssuedAPIKey](ctx, c, "POST", "/api-keys", nil, headers, params.Body, true, []int{201}, options)
}

type CreateConsumerParams struct {
	UkkuOrganization UUID
	Body             ConsumerWrite
}

// CreateConsumer Create a consumer.
func (c *Client) CreateConsumer(ctx context.Context, params CreateConsumerParams, options ...CallOptions) (Consumer, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[Consumer](ctx, c, "POST", "/consumers", nil, headers, params.Body, true, []int{201}, options)
}

type CreateIncidentParams struct {
	UkkuOrganization UUID
	Body             IncidentCreation
}

// CreateIncident Open an incident or reuse its existing signal incident.
func (c *Client) CreateIncident(ctx context.Context, params CreateIncidentParams, options ...CallOptions) (Incident, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[Incident](ctx, c, "POST", "/incidents", nil, headers, params.Body, true, []int{200, 201}, options)
}

type CreateNotificationChannelParams struct {
	UkkuOrganization UUID
	Body             NotificationChannelWrite
}

// CreateNotificationChannel Create a channel.
func (c *Client) CreateNotificationChannel(ctx context.Context, params CreateNotificationChannelParams, options ...CallOptions) (NotificationChannel, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[NotificationChannel](ctx, c, "POST", "/notification-channels", nil, headers, params.Body, true, []int{201}, options)
}

type CreateNotificationRuleParams struct {
	UkkuOrganization UUID
	Body             NotificationRuleWrite
}

// CreateNotificationRule Create a rule.
func (c *Client) CreateNotificationRule(ctx context.Context, params CreateNotificationRuleParams, options ...CallOptions) (NotificationRule, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[NotificationRule](ctx, c, "POST", "/notification-rules", nil, headers, params.Body, true, []int{201}, options)
}

type CreateOrganizationParams struct {
	Body OrganizationCreation
}

// CreateOrganization Create and onboard an organization.
func (c *Client) CreateOrganization(ctx context.Context, params CreateOrganizationParams, options ...CallOptions) (Organization, error) {
	return requestJSON[Organization](ctx, c, "POST", "/organizations", nil, nil, params.Body, true, []int{201}, options)
}

type CreateProductParams struct {
	UkkuOrganization UUID
	Body             ProductWrite
}

// CreateProduct Create a product.
func (c *Client) CreateProduct(ctx context.Context, params CreateProductParams, options ...CallOptions) (Product, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[Product](ctx, c, "POST", "/products", nil, headers, params.Body, true, []int{201}, options)
}

type DeleteConsumerParams struct {
	UkkuOrganization UUID
	Consumer         string
	Body             AuditReason
}

// DeleteConsumer Delete a consumer.
func (c *Client) DeleteConsumer(ctx context.Context, params DeleteConsumerParams, options ...CallOptions) error {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return noContent(ctx, c, "DELETE", "/consumers/"+segment(string(params.Consumer))+"", nil, headers, params.Body, true, []int{204}, options)
}

type DeleteNotificationChannelParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	Body             AuditInput
}

// DeleteNotificationChannel Delete a channel.
func (c *Client) DeleteNotificationChannel(ctx context.Context, params DeleteNotificationChannelParams, options ...CallOptions) error {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return noContent(ctx, c, "DELETE", "/notification-channels/"+segment(string(params.ID))+"", nil, headers, params.Body, true, []int{204}, options)
}

type DeleteNotificationRuleParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	Body             AuditInput
}

// DeleteNotificationRule Delete a rule.
func (c *Client) DeleteNotificationRule(ctx context.Context, params DeleteNotificationRuleParams, options ...CallOptions) error {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return noContent(ctx, c, "DELETE", "/notification-rules/"+segment(string(params.ID))+"", nil, headers, params.Body, true, []int{204}, options)
}

type DeleteProductParams struct {
	UkkuOrganization UUID
	ID               UUID
	Body             AuditReason
}

// DeleteProduct Delete a product.
func (c *Client) DeleteProduct(ctx context.Context, params DeleteProductParams, options ...CallOptions) error {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return noContent(ctx, c, "DELETE", "/products/"+segment(string(params.ID))+"", nil, headers, params.Body, true, []int{204}, options)
}

type DeleteRateLimitPolicyParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	IfMatch          StrongEntityTag
	Subject          DeleteRateLimitPolicySubject
	SubjectID        UUID
	Body             AuditInput
}

// DeleteRateLimitPolicy Delete a direct API key rate policy.
func (c *Client) DeleteRateLimitPolicy(ctx context.Context, params DeleteRateLimitPolicyParams, options ...CallOptions) error {
	query := make(url.Values)
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	headers.Set("If-Match", string(params.IfMatch))
	query.Set("subject", fmt.Sprint(params.Subject))
	query.Set("subject_id", fmt.Sprint(params.SubjectID))
	return noContent(ctx, c, "DELETE", "/rate-limit-policies", query, headers, params.Body, true, []int{204}, options)
}

type DeleteUsageLimitPolicyParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	IfMatch          StrongEntityTag
	Body             AuditInput
}

// DeleteUsageLimitPolicy Delete a usage policy.
func (c *Client) DeleteUsageLimitPolicy(ctx context.Context, params DeleteUsageLimitPolicyParams, options ...CallOptions) error {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	headers.Set("If-Match", string(params.IfMatch))
	return noContent(ctx, c, "DELETE", "/usage-limit-policies/"+segment(string(params.ID))+"", nil, headers, params.Body, true, []int{204}, options)
}

type DismissProductContractParams struct {
	UkkuOrganization UUID
	ID               UUID
	Body             AuditInput
}

// DismissProductContract Dismiss a product contract review.
func (c *Client) DismissProductContract(ctx context.Context, params DismissProductContractParams, options ...CallOptions) (ProductContractReview, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[ProductContractReview](ctx, c, "POST", "/product-contracts/"+segment(string(params.ID))+"/dismiss", nil, headers, params.Body, true, []int{200}, options)
}

type DownloadOrganizationExportParams struct {
	ID       UUID
	ExportId UUID
	Part     int64
}

// DownloadOrganizationExport Download a ZIP or one base64-encoded part.
func (c *Client) DownloadOrganizationExport(ctx context.Context, params DownloadOrganizationExportParams, options ...CallOptions) (OrganizationExportPart, error) {
	query := make(url.Values)
	query.Set("part", fmt.Sprint(params.Part))
	return requestJSON[OrganizationExportPart](ctx, c, "GET", "/organizations/"+segment(string(params.ID))+"/exports/"+segment(string(params.ExportId))+"/download", query, nil, nil, true, []int{200}, options)
}

type ExpireAPIKeyParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	IfMatch          *StrongEntityTag
	Body             KeyLifecycleRequest
}

// ExpireAPIKey Expire an API key.
func (c *Client) ExpireAPIKey(ctx context.Context, params ExpireAPIKeyParams, options ...CallOptions) (APIKey, error) {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.IfMatch != nil {
		headers.Set("If-Match", string(*params.IfMatch))
	}
	return requestJSON[APIKey](ctx, c, "POST", "/api-keys/"+segment(string(params.ID))+"/expire", nil, headers, params.Body, true, []int{200}, options)
}

type ExportAuditEventsParams struct {
	UkkuOrganization UUID
	Format           *ExportAuditEventsFormat
	Limit            *int64
	Cursor           *string
	ResourceType     *ExportAuditEventsResourceType
	ResourceID       *string
	Action           *string
	ActorID          *string
	From             *Timestamp
	To               *Timestamp
}

// ExportAuditEvents Export matching audit events.
func (c *Client) ExportAuditEvents(ctx context.Context, params ExportAuditEventsParams, options ...CallOptions) (Download[AuditExport], error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Format != nil {
		query.Set("format", fmt.Sprint(*params.Format))
	}
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Cursor != nil {
		query.Set("cursor", fmt.Sprint(*params.Cursor))
	}
	if params.ResourceType != nil {
		query.Set("resource_type", fmt.Sprint(*params.ResourceType))
	}
	if params.ResourceID != nil {
		query.Set("resource_id", fmt.Sprint(*params.ResourceID))
	}
	if params.Action != nil {
		query.Set("action", fmt.Sprint(*params.Action))
	}
	if params.ActorID != nil {
		query.Set("actor_id", fmt.Sprint(*params.ActorID))
	}
	if params.From != nil {
		query.Set("from", fmt.Sprint(*params.From))
	}
	if params.To != nil {
		query.Set("to", fmt.Sprint(*params.To))
	}
	return download[AuditExport](ctx, c, "GET", "/audit-events/export", query, headers, nil, true, []int{200}, options)
}

type ExportOfflineSnapshotParams struct {
	UkkuOrganization UUID
	ID               UUID
	IfMatch          StrongEntityTag
	Body             AuditInput
}

// ExportOfflineSnapshot Sign and export an offline snapshot.
func (c *Client) ExportOfflineSnapshot(ctx context.Context, params ExportOfflineSnapshotParams, options ...CallOptions) (Snapshot, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	headers.Set("If-Match", string(params.IfMatch))
	return requestJSON[Snapshot](ctx, c, "POST", "/license-lineages/"+segment(string(params.ID))+"/offline-snapshots/export", nil, headers, params.Body, true, []int{201}, options)
}

type ExportOfflineStateOwnershipParams struct {
	UkkuOrganization UUID
	Body             OfflineOwnershipWrite
}

// ExportOfflineStateOwnership Export signed ownership history for offline deployments.
func (c *Client) ExportOfflineStateOwnership(ctx context.Context, params ExportOfflineStateOwnershipParams, options ...CallOptions) (OfflineOwnershipArtifact, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[OfflineOwnershipArtifact](ctx, c, "POST", "/offline-state-ownership", nil, headers, params.Body, true, []int{200}, options)
}

type ExportOperatorAuditEventsParams struct {
	UkkuOrganization UUID
	ID               UUID
	Format           *ExportOperatorAuditEventsFormat
	Limit            *int64
	Cursor           *string
	ResourceType     *ExportOperatorAuditEventsResourceType
	ResourceID       *string
	Action           *string
	ActorID          *string
	From             *Timestamp
	To               *Timestamp
}

// ExportOperatorAuditEvents Export an operator’s audit events.
func (c *Client) ExportOperatorAuditEvents(ctx context.Context, params ExportOperatorAuditEventsParams, options ...CallOptions) (Download[AuditExport], error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Format != nil {
		query.Set("format", fmt.Sprint(*params.Format))
	}
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Cursor != nil {
		query.Set("cursor", fmt.Sprint(*params.Cursor))
	}
	if params.ResourceType != nil {
		query.Set("resource_type", fmt.Sprint(*params.ResourceType))
	}
	if params.ResourceID != nil {
		query.Set("resource_id", fmt.Sprint(*params.ResourceID))
	}
	if params.Action != nil {
		query.Set("action", fmt.Sprint(*params.Action))
	}
	if params.ActorID != nil {
		query.Set("actor_id", fmt.Sprint(*params.ActorID))
	}
	if params.From != nil {
		query.Set("from", fmt.Sprint(*params.From))
	}
	if params.To != nil {
		query.Set("to", fmt.Sprint(*params.To))
	}
	return download[AuditExport](ctx, c, "GET", "/users/"+segment(string(params.ID))+"/audit-events/export", query, headers, nil, true, []int{200}, options)
}

type ExportUsageAggregatesParams struct {
	UkkuOrganization UUID
	APIKeyID         *UUID
	LicenseID        *UUID
	ProductID        *UUID
	ConsumerID       *string
	Scope            []string
	Outcome          *ExportUsageAggregatesOutcome
	Reason           *string
	RemoteIP         *string
	From             *Timestamp
	To               *Timestamp
	Window           *string
	Format           *ExportUsageAggregatesFormat
	Limit            *int64
	Offset           *int64
}

// ExportUsageAggregates Export matching validation activity.
func (c *Client) ExportUsageAggregates(ctx context.Context, params ExportUsageAggregatesParams, options ...CallOptions) (Download[UsageAggregateExport], error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.APIKeyID != nil {
		query.Set("api_key_id", fmt.Sprint(*params.APIKeyID))
	}
	if params.LicenseID != nil {
		query.Set("license_id", fmt.Sprint(*params.LicenseID))
	}
	if params.ProductID != nil {
		query.Set("product_id", fmt.Sprint(*params.ProductID))
	}
	if params.ConsumerID != nil {
		query.Set("consumer_id", fmt.Sprint(*params.ConsumerID))
	}
	for _, item := range params.Scope {
		query.Add("scope", fmt.Sprint(item))
	}
	if params.Outcome != nil {
		query.Set("outcome", fmt.Sprint(*params.Outcome))
	}
	if params.Reason != nil {
		query.Set("reason", fmt.Sprint(*params.Reason))
	}
	if params.RemoteIP != nil {
		query.Set("remote_ip", fmt.Sprint(*params.RemoteIP))
	}
	if params.From != nil {
		query.Set("from", fmt.Sprint(*params.From))
	}
	if params.To != nil {
		query.Set("to", fmt.Sprint(*params.To))
	}
	if params.Window != nil {
		query.Set("window", fmt.Sprint(*params.Window))
	}
	if params.Format != nil {
		query.Set("format", fmt.Sprint(*params.Format))
	}
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	return download[UsageAggregateExport](ctx, c, "GET", "/analytics/usage/export", query, headers, nil, true, []int{200}, options)
}

type ExportValidationEventsParams struct {
	UkkuOrganization UUID
	APIKeyID         *UUID
	LicenseID        *UUID
	ProductID        *UUID
	ConsumerID       *string
	Scope            []string
	Outcome          *ExportValidationEventsOutcome
	Reason           *string
	RemoteIP         *string
	From             *Timestamp
	To               *Timestamp
	Format           *ExportValidationEventsFormat
	Limit            *int64
	Offset           *int64
}

// ExportValidationEvents Export matching validation activity.
func (c *Client) ExportValidationEvents(ctx context.Context, params ExportValidationEventsParams, options ...CallOptions) (Download[ValidationEventExport], error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.APIKeyID != nil {
		query.Set("api_key_id", fmt.Sprint(*params.APIKeyID))
	}
	if params.LicenseID != nil {
		query.Set("license_id", fmt.Sprint(*params.LicenseID))
	}
	if params.ProductID != nil {
		query.Set("product_id", fmt.Sprint(*params.ProductID))
	}
	if params.ConsumerID != nil {
		query.Set("consumer_id", fmt.Sprint(*params.ConsumerID))
	}
	for _, item := range params.Scope {
		query.Add("scope", fmt.Sprint(item))
	}
	if params.Outcome != nil {
		query.Set("outcome", fmt.Sprint(*params.Outcome))
	}
	if params.Reason != nil {
		query.Set("reason", fmt.Sprint(*params.Reason))
	}
	if params.RemoteIP != nil {
		query.Set("remote_ip", fmt.Sprint(*params.RemoteIP))
	}
	if params.From != nil {
		query.Set("from", fmt.Sprint(*params.From))
	}
	if params.To != nil {
		query.Set("to", fmt.Sprint(*params.To))
	}
	if params.Format != nil {
		query.Set("format", fmt.Sprint(*params.Format))
	}
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	return download[ValidationEventExport](ctx, c, "GET", "/analytics/validation-events/export", query, headers, nil, true, []int{200}, options)
}

type FinishPasskeyLoginParams struct {
	Body PasskeyAssertion
}

// FinishPasskeyLogin Sign in with a discoverable passkey.
func (c *Client) FinishPasskeyLogin(ctx context.Context, params FinishPasskeyLoginParams, options ...CallOptions) (BrowserOperatorSession, error) {
	return requestJSON[BrowserOperatorSession](ctx, c, "POST", "/auth/passkeys/login", nil, nil, params.Body, false, []int{200}, options)
}

type FinishPasskeyVerificationParams struct {
	Body PasskeyAssertion
}

// FinishPasskeyVerification Verify a passkey and rotate the current session.
func (c *Client) FinishPasskeyVerification(ctx context.Context, params FinishPasskeyVerificationParams, options ...CallOptions) (FinishPasskeyVerificationResult, error) {
	return requestJSON[FinishPasskeyVerificationResult](ctx, c, "POST", "/auth/passkeys/verify", nil, nil, params.Body, true, []int{200}, options)
}

type GetAPIKeyParams struct {
	UkkuOrganization UUID
	ID               UUID
}

// GetAPIKey Read an API key.
func (c *Client) GetAPIKey(ctx context.Context, params GetAPIKeyParams, options ...CallOptions) (APIKey, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[APIKey](ctx, c, "GET", "/api-keys/"+segment(string(params.ID))+"", nil, headers, nil, true, []int{200}, options)
}

type GetAPIKeyConfigurationParams struct {
	UkkuOrganization UUID
	ID               UUID
}

// GetAPIKeyConfiguration Read effective product configuration.
func (c *Client) GetAPIKeyConfiguration(ctx context.Context, params GetAPIKeyConfigurationParams, options ...CallOptions) (ScopedConfiguration, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[ScopedConfiguration](ctx, c, "GET", "/api-keys/"+segment(string(params.ID))+"/product-config", nil, headers, nil, true, []int{200}, options)
}

type GetAPIKeyEffectiveSettingsParams struct {
	UkkuOrganization UUID
	ID               UUID
}

// GetAPIKeyEffectiveSettings Read the key’s effective configuration and direct policies.
func (c *Client) GetAPIKeyEffectiveSettings(ctx context.Context, params GetAPIKeyEffectiveSettingsParams, options ...CallOptions) (KeyEffectiveConfiguration, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[KeyEffectiveConfiguration](ctx, c, "GET", "/api-keys/"+segment(string(params.ID))+"/effective-configuration", nil, headers, nil, true, []int{200}, options)
}

type GetAPIKeyIntegrationContractParams struct {
	UkkuOrganization UUID
	ID               UUID
}

// GetAPIKeyIntegrationContract Read the server validation requirements for a key.
func (c *Client) GetAPIKeyIntegrationContract(ctx context.Context, params GetAPIKeyIntegrationContractParams, options ...CallOptions) (KeyIntegrationContract, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[KeyIntegrationContract](ctx, c, "GET", "/api-keys/"+segment(string(params.ID))+"/integration-contract", nil, headers, nil, true, []int{200}, options)
}

type GetAPIKeyOverridesParams struct {
	UkkuOrganization UUID
	ID               UUID
}

// GetAPIKeyOverrides Read declared product configuration overrides.
func (c *Client) GetAPIKeyOverrides(ctx context.Context, params GetAPIKeyOverridesParams, options ...CallOptions) (ScopedConfiguration, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[ScopedConfiguration](ctx, c, "GET", "/api-keys/"+segment(string(params.ID))+"/product-config-overrides", nil, headers, nil, true, []int{200}, options)
}

type GetAPIKeyRotationParams struct {
	UkkuOrganization UUID
	ID               UUID
}

// GetAPIKeyRotation Read credential version and rotation adoption status.
func (c *Client) GetAPIKeyRotation(ctx context.Context, params GetAPIKeyRotationParams, options ...CallOptions) (KeyRotationReport, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[KeyRotationReport](ctx, c, "GET", "/api-keys/"+segment(string(params.ID))+"/rotation", nil, headers, nil, true, []int{200}, options)
}

type GetAnalyticsBreakdownParams struct {
	UkkuOrganization UUID
	APIKeyID         *UUID
	LicenseID        *UUID
	ProductID        *UUID
	ConsumerID       *string
	Scope            []string
	Outcome          *GetAnalyticsBreakdownOutcome
	Reason           *string
	RemoteIP         *string
	From             *Timestamp
	To               *Timestamp
	Limit            *int64
}

// GetAnalyticsBreakdown Rank consumers, products and scopes by usage.
func (c *Client) GetAnalyticsBreakdown(ctx context.Context, params GetAnalyticsBreakdownParams, options ...CallOptions) (AnalyticsBreakdown, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.APIKeyID != nil {
		query.Set("api_key_id", fmt.Sprint(*params.APIKeyID))
	}
	if params.LicenseID != nil {
		query.Set("license_id", fmt.Sprint(*params.LicenseID))
	}
	if params.ProductID != nil {
		query.Set("product_id", fmt.Sprint(*params.ProductID))
	}
	if params.ConsumerID != nil {
		query.Set("consumer_id", fmt.Sprint(*params.ConsumerID))
	}
	for _, item := range params.Scope {
		query.Add("scope", fmt.Sprint(item))
	}
	if params.Outcome != nil {
		query.Set("outcome", fmt.Sprint(*params.Outcome))
	}
	if params.Reason != nil {
		query.Set("reason", fmt.Sprint(*params.Reason))
	}
	if params.RemoteIP != nil {
		query.Set("remote_ip", fmt.Sprint(*params.RemoteIP))
	}
	if params.From != nil {
		query.Set("from", fmt.Sprint(*params.From))
	}
	if params.To != nil {
		query.Set("to", fmt.Sprint(*params.To))
	}
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	return requestJSON[AnalyticsBreakdown](ctx, c, "GET", "/analytics/breakdown", query, headers, nil, true, []int{200}, options)
}

type GetAnalyticsSummaryParams struct {
	UkkuOrganization UUID
	APIKeyID         *UUID
	LicenseID        *UUID
	ProductID        *UUID
	ConsumerID       *string
	Scope            []string
	Outcome          *GetAnalyticsSummaryOutcome
	Reason           *string
	RemoteIP         *string
	From             *Timestamp
	To               *Timestamp
	Limit            *int64
}

// GetAnalyticsSummary Summarize validation outcomes and activity.
func (c *Client) GetAnalyticsSummary(ctx context.Context, params GetAnalyticsSummaryParams, options ...CallOptions) (AnalyticsSummary, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.APIKeyID != nil {
		query.Set("api_key_id", fmt.Sprint(*params.APIKeyID))
	}
	if params.LicenseID != nil {
		query.Set("license_id", fmt.Sprint(*params.LicenseID))
	}
	if params.ProductID != nil {
		query.Set("product_id", fmt.Sprint(*params.ProductID))
	}
	if params.ConsumerID != nil {
		query.Set("consumer_id", fmt.Sprint(*params.ConsumerID))
	}
	for _, item := range params.Scope {
		query.Add("scope", fmt.Sprint(item))
	}
	if params.Outcome != nil {
		query.Set("outcome", fmt.Sprint(*params.Outcome))
	}
	if params.Reason != nil {
		query.Set("reason", fmt.Sprint(*params.Reason))
	}
	if params.RemoteIP != nil {
		query.Set("remote_ip", fmt.Sprint(*params.RemoteIP))
	}
	if params.From != nil {
		query.Set("from", fmt.Sprint(*params.From))
	}
	if params.To != nil {
		query.Set("to", fmt.Sprint(*params.To))
	}
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	return requestJSON[AnalyticsSummary](ctx, c, "GET", "/analytics/summary", query, headers, nil, true, []int{200}, options)
}

type GetConsumerParams struct {
	UkkuOrganization UUID
	Consumer         string
}

// GetConsumer Read a consumer.
func (c *Client) GetConsumer(ctx context.Context, params GetConsumerParams, options ...CallOptions) (Consumer, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[Consumer](ctx, c, "GET", "/consumers/"+segment(string(params.Consumer))+"", nil, headers, nil, true, []int{200}, options)
}

type GetDashboardOverviewParams struct {
	UkkuOrganization UUID
}

// GetDashboardOverview Read the current operational dashboard overview.
func (c *Client) GetDashboardOverview(ctx context.Context, params GetDashboardOverviewParams, options ...CallOptions) (DashboardOverview, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[DashboardOverview](ctx, c, "GET", "/dashboard/overview", nil, headers, nil, true, []int{200}, options)
}

type GetIPRestrictionsParams struct {
	UkkuOrganization UUID
	ID               UUID
}

// GetIPRestrictions Read API key IP restrictions.
func (c *Client) GetIPRestrictions(ctx context.Context, params GetIPRestrictionsParams, options ...CallOptions) (IPPolicy, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[IPPolicy](ctx, c, "GET", "/api-keys/"+segment(string(params.ID))+"/ip-restrictions", nil, headers, nil, true, []int{200}, options)
}

type GetIncidentParams struct {
	UkkuOrganization UUID
	ID               UUID
}

// GetIncident Read an incident.
func (c *Client) GetIncident(ctx context.Context, params GetIncidentParams, options ...CallOptions) (Incident, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[Incident](ctx, c, "GET", "/incidents/"+segment(string(params.ID))+"", nil, headers, nil, true, []int{200}, options)
}

type GetKeyIssuanceOptionsParams struct {
	UkkuOrganization UUID
	ID               UUID
	ConsumerID       *string
}

// GetKeyIssuanceOptions Read eligibility and allowed scopes for API key issuance.
func (c *Client) GetKeyIssuanceOptions(ctx context.Context, params GetKeyIssuanceOptionsParams, options ...CallOptions) (KeyIssuanceOptions, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.ConsumerID != nil {
		query.Set("consumer_id", fmt.Sprint(*params.ConsumerID))
	}
	return requestJSON[KeyIssuanceOptions](ctx, c, "GET", "/license-lineages/"+segment(string(params.ID))+"/key-issuance", query, headers, nil, true, []int{200}, options)
}

type GetLicenseParams struct {
	UkkuOrganization UUID
	ID               UUID
}

// GetLicense Read a license version.
func (c *Client) GetLicense(ctx context.Context, params GetLicenseParams, options ...CallOptions) (License, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[License](ctx, c, "GET", "/licenses/"+segment(string(params.ID))+"", nil, headers, nil, true, []int{200}, options)
}

type GetLicenseConfigurationParams struct {
	UkkuOrganization UUID
	ID               UUID
}

// GetLicenseConfiguration Read effective product configuration.
func (c *Client) GetLicenseConfiguration(ctx context.Context, params GetLicenseConfigurationParams, options ...CallOptions) (ScopedConfiguration, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[ScopedConfiguration](ctx, c, "GET", "/licenses/"+segment(string(params.ID))+"/product-config", nil, headers, nil, true, []int{200}, options)
}

type GetLicenseLineageParams struct {
	UkkuOrganization UUID
	ID               UUID
}

// GetLicenseLineage Read a deployment and its current license.
func (c *Client) GetLicenseLineage(ctx context.Context, params GetLicenseLineageParams, options ...CallOptions) (LicenseLineage, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[LicenseLineage](ctx, c, "GET", "/license-lineages/"+segment(string(params.ID))+"", nil, headers, nil, true, []int{200}, options)
}

type GetLicenseOverridesParams struct {
	UkkuOrganization UUID
	ID               UUID
}

// GetLicenseOverrides Read declared product configuration overrides.
func (c *Client) GetLicenseOverrides(ctx context.Context, params GetLicenseOverridesParams, options ...CallOptions) (ScopedConfiguration, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[ScopedConfiguration](ctx, c, "GET", "/licenses/"+segment(string(params.ID))+"/product-config-overrides", nil, headers, nil, true, []int{200}, options)
}

type GetOperationalReportParams struct {
	UkkuOrganization UUID
	APIKeyID         *UUID
	LicenseID        *UUID
	ProductID        *UUID
	ConsumerID       *string
	Scope            []string
	Outcome          *GetOperationalReportOutcome
	Reason           *string
	RemoteIP         *string
	From             *Timestamp
	To               *Timestamp
	Limit            *int64
}

// GetOperationalReport Read the operational analytics report.
func (c *Client) GetOperationalReport(ctx context.Context, params GetOperationalReportParams, options ...CallOptions) (OperationalReport, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.APIKeyID != nil {
		query.Set("api_key_id", fmt.Sprint(*params.APIKeyID))
	}
	if params.LicenseID != nil {
		query.Set("license_id", fmt.Sprint(*params.LicenseID))
	}
	if params.ProductID != nil {
		query.Set("product_id", fmt.Sprint(*params.ProductID))
	}
	if params.ConsumerID != nil {
		query.Set("consumer_id", fmt.Sprint(*params.ConsumerID))
	}
	for _, item := range params.Scope {
		query.Add("scope", fmt.Sprint(item))
	}
	if params.Outcome != nil {
		query.Set("outcome", fmt.Sprint(*params.Outcome))
	}
	if params.Reason != nil {
		query.Set("reason", fmt.Sprint(*params.Reason))
	}
	if params.RemoteIP != nil {
		query.Set("remote_ip", fmt.Sprint(*params.RemoteIP))
	}
	if params.From != nil {
		query.Set("from", fmt.Sprint(*params.From))
	}
	if params.To != nil {
		query.Set("to", fmt.Sprint(*params.To))
	}
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	return requestJSON[OperationalReport](ctx, c, "GET", "/analytics/operational-report", query, headers, nil, true, []int{200}, options)
}

type GetOperatorParams struct {
	UkkuOrganization UUID
	ID               UUID
}

// GetOperator View an operator in the organization.
func (c *Client) GetOperator(ctx context.Context, params GetOperatorParams, options ...CallOptions) (Operator, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[Operator](ctx, c, "GET", "/users/"+segment(string(params.ID))+"", nil, headers, nil, true, []int{200}, options)
}

type GetOrganizationParams struct {
	ID UUID
}

// GetOrganization Read an organization and the caller membership.
func (c *Client) GetOrganization(ctx context.Context, params GetOrganizationParams, options ...CallOptions) (Organization, error) {
	return requestJSON[Organization](ctx, c, "GET", "/organizations/"+segment(string(params.ID))+"", nil, nil, nil, true, []int{200}, options)
}

type GetOrganizationExportParams struct {
	ID       UUID
	ExportId UUID
}

// GetOrganizationExport Check the status and expiry of an export.
func (c *Client) GetOrganizationExport(ctx context.Context, params GetOrganizationExportParams, options ...CallOptions) (OrganizationExport, error) {
	return requestJSON[OrganizationExport](ctx, c, "GET", "/organizations/"+segment(string(params.ID))+"/exports/"+segment(string(params.ExportId))+"", nil, nil, nil, true, []int{200}, options)
}

type GetOrganizationMigrationParams struct {
	ID UUID
}

// GetOrganizationMigration Check the switching plan and retrieval deadline.
func (c *Client) GetOrganizationMigration(ctx context.Context, params GetOrganizationMigrationParams, options ...CallOptions) (OrganizationMigration, error) {
	return requestJSON[OrganizationMigration](ctx, c, "GET", "/organizations/"+segment(string(params.ID))+"/migration", nil, nil, nil, true, []int{200}, options)
}

type GetOrganizationUsageParams struct {
	ID       UUID
	PeriodID *string
}

// GetOrganizationUsage View plan limits and usage for an organization.
func (c *Client) GetOrganizationUsage(ctx context.Context, params GetOrganizationUsageParams, options ...CallOptions) (OrganizationUsage, error) {
	query := make(url.Values)
	if params.PeriodID != nil {
		query.Set("period_id", fmt.Sprint(*params.PeriodID))
	}
	return requestJSON[OrganizationUsage](ctx, c, "GET", "/organizations/"+segment(string(params.ID))+"/usage", query, nil, nil, true, []int{200}, options)
}

type GetProductParams struct {
	UkkuOrganization UUID
	ID               UUID
}

// GetProduct Read a product.
func (c *Client) GetProduct(ctx context.Context, params GetProductParams, options ...CallOptions) (Product, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[Product](ctx, c, "GET", "/products/"+segment(string(params.ID))+"", nil, headers, nil, true, []int{200}, options)
}

type GetProductConfigurationParams struct {
	UkkuOrganization UUID
	ID               UUID
}

// GetProductConfiguration Read product configuration defaults.
func (c *Client) GetProductConfiguration(ctx context.Context, params GetProductConfigurationParams, options ...CallOptions) (ProductConfiguration, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[ProductConfiguration](ctx, c, "GET", "/products/"+segment(string(params.ID))+"/config", nil, headers, nil, true, []int{200}, options)
}

type GetProductContractParams struct {
	UkkuOrganization UUID
	ID               UUID
}

// GetProductContract Read a product contract review.
func (c *Client) GetProductContract(ctx context.Context, params GetProductContractParams, options ...CallOptions) (ProductContractReview, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[ProductContractReview](ctx, c, "GET", "/product-contracts/"+segment(string(params.ID))+"", nil, headers, nil, true, []int{200}, options)
}

type GetProductReportParams struct {
	UkkuOrganization UUID
	APIKeyID         *UUID
	LicenseID        *UUID
	ProductID        *UUID
	ConsumerID       *string
	Scope            []string
	Outcome          *GetProductReportOutcome
	Reason           *string
	RemoteIP         *string
	From             *Timestamp
	To               *Timestamp
	Limit            *int64
}

// GetProductReport Read the product analytics report.
func (c *Client) GetProductReport(ctx context.Context, params GetProductReportParams, options ...CallOptions) (ProductReport, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.APIKeyID != nil {
		query.Set("api_key_id", fmt.Sprint(*params.APIKeyID))
	}
	if params.LicenseID != nil {
		query.Set("license_id", fmt.Sprint(*params.LicenseID))
	}
	if params.ProductID != nil {
		query.Set("product_id", fmt.Sprint(*params.ProductID))
	}
	if params.ConsumerID != nil {
		query.Set("consumer_id", fmt.Sprint(*params.ConsumerID))
	}
	for _, item := range params.Scope {
		query.Add("scope", fmt.Sprint(item))
	}
	if params.Outcome != nil {
		query.Set("outcome", fmt.Sprint(*params.Outcome))
	}
	if params.Reason != nil {
		query.Set("reason", fmt.Sprint(*params.Reason))
	}
	if params.RemoteIP != nil {
		query.Set("remote_ip", fmt.Sprint(*params.RemoteIP))
	}
	if params.From != nil {
		query.Set("from", fmt.Sprint(*params.From))
	}
	if params.To != nil {
		query.Set("to", fmt.Sprint(*params.To))
	}
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	return requestJSON[ProductReport](ctx, c, "GET", "/analytics/product-report", query, headers, nil, true, []int{200}, options)
}

type GrantConsumerAccessParams struct {
	UkkuOrganization UUID
	Consumer         string
	Body             GrantConsumerAccess
}

// GrantConsumerAccess Grant an operator access to a consumer.
func (c *Client) GrantConsumerAccess(ctx context.Context, params GrantConsumerAccessParams, options ...CallOptions) error {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return noContent(ctx, c, "PUT", "/consumers/"+segment(string(params.Consumer))+"/user-access", nil, headers, params.Body, true, []int{204}, options)
}

type ImportProductContractParams struct {
	UkkuOrganization UUID
	Body             ContractImportWrite
}

// ImportProductContract Import a product contract for review.
func (c *Client) ImportProductContract(ctx context.Context, params ImportProductContractParams, options ...CallOptions) (ProductContractReview, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[ProductContractReview](ctx, c, "POST", "/product-contracts/import", nil, headers, params.Body, true, []int{201}, options)
}

type InviteOrganizationMemberParams struct {
	ID   UUID
	Body OrganizationInvitationWrite
}

// InviteOrganizationMember Issue an expiring single-use invitation.
func (c *Client) InviteOrganizationMember(ctx context.Context, params InviteOrganizationMemberParams, options ...CallOptions) (OrganizationInvitation, error) {
	return requestJSON[OrganizationInvitation](ctx, c, "POST", "/organizations/"+segment(string(params.ID))+"/invitations", nil, nil, params.Body, true, []int{201}, options)
}

type IssueOrganizationServiceCredentialParams struct {
	ID   UUID
	Body OrganizationServiceCredentialWrite
}

// IssueOrganizationServiceCredential Issue an expiring Control credential for an organization.
func (c *Client) IssueOrganizationServiceCredential(ctx context.Context, params IssueOrganizationServiceCredentialParams, options ...CallOptions) (OrganizationServiceCredential, error) {
	return requestJSON[OrganizationServiceCredential](ctx, c, "POST", "/organizations/"+segment(string(params.ID))+"/service-credentials", nil, nil, params.Body, true, []int{201}, options)
}

type ListAPIKeyAuditEventsParams struct {
	UkkuOrganization UUID
	ID               UUID
	Limit            *int64
	Offset           *int64
	ResourceType     *ListAPIKeyAuditEventsResourceType
	ResourceID       *string
	Action           *string
	ActorID          *string
	From             *Timestamp
	To               *Timestamp
}

// ListAPIKeyAuditEvents List audit events for this resource.
func (c *Client) ListAPIKeyAuditEvents(ctx context.Context, params ListAPIKeyAuditEventsParams, options ...CallOptions) (AuditPage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.ResourceType != nil {
		query.Set("resource_type", fmt.Sprint(*params.ResourceType))
	}
	if params.ResourceID != nil {
		query.Set("resource_id", fmt.Sprint(*params.ResourceID))
	}
	if params.Action != nil {
		query.Set("action", fmt.Sprint(*params.Action))
	}
	if params.ActorID != nil {
		query.Set("actor_id", fmt.Sprint(*params.ActorID))
	}
	if params.From != nil {
		query.Set("from", fmt.Sprint(*params.From))
	}
	if params.To != nil {
		query.Set("to", fmt.Sprint(*params.To))
	}
	return requestJSON[AuditPage](ctx, c, "GET", "/api-keys/"+segment(string(params.ID))+"/audit-events", query, headers, nil, true, []int{200}, options)
}

type ListAPIKeysParams struct {
	UkkuOrganization UUID
	Limit            *int64
	Offset           *int64
	Name             *string
	ConsumerID       *string
	LicenseLineageID *UUID
	ProductID        *UUID
	Kind             *ListAPIKeysKind
	Environment      *Environment
	Status           *ListAPIKeysStatus
	EffectiveAccess  *ListAPIKeysEffectiveAccess
}

// ListAPIKeys List visible API keys.
func (c *Client) ListAPIKeys(ctx context.Context, params ListAPIKeysParams, options ...CallOptions) (APIKeyPage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.Name != nil {
		query.Set("name", fmt.Sprint(*params.Name))
	}
	if params.ConsumerID != nil {
		query.Set("consumer_id", fmt.Sprint(*params.ConsumerID))
	}
	if params.LicenseLineageID != nil {
		query.Set("license_lineage_id", fmt.Sprint(*params.LicenseLineageID))
	}
	if params.ProductID != nil {
		query.Set("product_id", fmt.Sprint(*params.ProductID))
	}
	if params.Kind != nil {
		query.Set("kind", fmt.Sprint(*params.Kind))
	}
	if params.Environment != nil {
		query.Set("environment", fmt.Sprint(*params.Environment))
	}
	if params.Status != nil {
		query.Set("status", fmt.Sprint(*params.Status))
	}
	if params.EffectiveAccess != nil {
		query.Set("effective_access", fmt.Sprint(*params.EffectiveAccess))
	}
	return requestJSON[APIKeyPage](ctx, c, "GET", "/api-keys", query, headers, nil, true, []int{200}, options)
}

type ListAuditEventsParams struct {
	UkkuOrganization UUID
	Limit            *int64
	Offset           *int64
	ResourceType     *ListAuditEventsResourceType
	ResourceID       *string
	Action           *string
	ActorID          *string
	From             *Timestamp
	To               *Timestamp
}

// ListAuditEvents List audit events.
func (c *Client) ListAuditEvents(ctx context.Context, params ListAuditEventsParams, options ...CallOptions) (AuditPage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.ResourceType != nil {
		query.Set("resource_type", fmt.Sprint(*params.ResourceType))
	}
	if params.ResourceID != nil {
		query.Set("resource_id", fmt.Sprint(*params.ResourceID))
	}
	if params.Action != nil {
		query.Set("action", fmt.Sprint(*params.Action))
	}
	if params.ActorID != nil {
		query.Set("actor_id", fmt.Sprint(*params.ActorID))
	}
	if params.From != nil {
		query.Set("from", fmt.Sprint(*params.From))
	}
	if params.To != nil {
		query.Set("to", fmt.Sprint(*params.To))
	}
	return requestJSON[AuditPage](ctx, c, "GET", "/audit-events", query, headers, nil, true, []int{200}, options)
}

type ListConsumerAuditEventsParams struct {
	UkkuOrganization UUID
	Consumer         string
	Limit            *int64
	Offset           *int64
	ResourceType     *ListConsumerAuditEventsResourceType
	ResourceID       *string
	Action           *string
	ActorID          *string
	From             *Timestamp
	To               *Timestamp
}

// ListConsumerAuditEvents List audit events for this resource.
func (c *Client) ListConsumerAuditEvents(ctx context.Context, params ListConsumerAuditEventsParams, options ...CallOptions) (AuditPage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.ResourceType != nil {
		query.Set("resource_type", fmt.Sprint(*params.ResourceType))
	}
	if params.ResourceID != nil {
		query.Set("resource_id", fmt.Sprint(*params.ResourceID))
	}
	if params.Action != nil {
		query.Set("action", fmt.Sprint(*params.Action))
	}
	if params.ActorID != nil {
		query.Set("actor_id", fmt.Sprint(*params.ActorID))
	}
	if params.From != nil {
		query.Set("from", fmt.Sprint(*params.From))
	}
	if params.To != nil {
		query.Set("to", fmt.Sprint(*params.To))
	}
	return requestJSON[AuditPage](ctx, c, "GET", "/consumers/"+segment(string(params.Consumer))+"/audit-events", query, headers, nil, true, []int{200}, options)
}

type ListConsumerOperatorsParams struct {
	UkkuOrganization UUID
	Consumer         string
}

// ListConsumerOperators List operators assigned to a consumer.
func (c *Client) ListConsumerOperators(ctx context.Context, params ListConsumerOperatorsParams, options ...CallOptions) (AssignedOperatorList, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[AssignedOperatorList](ctx, c, "GET", "/consumers/"+segment(string(params.Consumer))+"/user-access", nil, headers, nil, true, []int{200}, options)
}

type ListConsumersParams struct {
	UkkuOrganization UUID
	Limit            *int64
	Offset           *int64
	Search           *string
	Status           *ListConsumersStatus
}

// ListConsumers List visible consumers.
func (c *Client) ListConsumers(ctx context.Context, params ListConsumersParams, options ...CallOptions) (ConsumerPage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.Search != nil {
		query.Set("search", fmt.Sprint(*params.Search))
	}
	if params.Status != nil {
		query.Set("status", fmt.Sprint(*params.Status))
	}
	return requestJSON[ConsumerPage](ctx, c, "GET", "/consumers", query, headers, nil, true, []int{200}, options)
}

type ListEnrollmentKeysParams struct {
	UkkuOrganization UUID
	ID               UUID
}

// ListEnrollmentKeys List a deployment’s enrollment keys.
func (c *Client) ListEnrollmentKeys(ctx context.Context, params ListEnrollmentKeysParams, options ...CallOptions) (EnrollmentKeyPage, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[EnrollmentKeyPage](ctx, c, "GET", "/license-lineages/"+segment(string(params.ID))+"/enrollment-keys", nil, headers, nil, true, []int{200}, options)
}

type ListIncidentAuditEventsParams struct {
	UkkuOrganization UUID
	ID               UUID
	Limit            *int64
	Offset           *int64
	ResourceType     *ListIncidentAuditEventsResourceType
	ResourceID       *string
	Action           *string
	ActorID          *string
	From             *Timestamp
	To               *Timestamp
}

// ListIncidentAuditEvents List audit events for this resource.
func (c *Client) ListIncidentAuditEvents(ctx context.Context, params ListIncidentAuditEventsParams, options ...CallOptions) (AuditPage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.ResourceType != nil {
		query.Set("resource_type", fmt.Sprint(*params.ResourceType))
	}
	if params.ResourceID != nil {
		query.Set("resource_id", fmt.Sprint(*params.ResourceID))
	}
	if params.Action != nil {
		query.Set("action", fmt.Sprint(*params.Action))
	}
	if params.ActorID != nil {
		query.Set("actor_id", fmt.Sprint(*params.ActorID))
	}
	if params.From != nil {
		query.Set("from", fmt.Sprint(*params.From))
	}
	if params.To != nil {
		query.Set("to", fmt.Sprint(*params.To))
	}
	return requestJSON[AuditPage](ctx, c, "GET", "/incidents/"+segment(string(params.ID))+"/audit-events", query, headers, nil, true, []int{200}, options)
}

type ListIncidentsParams struct {
	UkkuOrganization UUID
	Limit            *int64
	Offset           *int64
	APIKeyID         *UUID
	Severity         *ListIncidentsSeverity
	Status           *ListIncidentsStatus
	Search           *string
}

// ListIncidents List visible incidents.
func (c *Client) ListIncidents(ctx context.Context, params ListIncidentsParams, options ...CallOptions) (IncidentPage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.APIKeyID != nil {
		query.Set("api_key_id", fmt.Sprint(*params.APIKeyID))
	}
	if params.Severity != nil {
		query.Set("severity", fmt.Sprint(*params.Severity))
	}
	if params.Status != nil {
		query.Set("status", fmt.Sprint(*params.Status))
	}
	if params.Search != nil {
		query.Set("search", fmt.Sprint(*params.Search))
	}
	return requestJSON[IncidentPage](ctx, c, "GET", "/incidents", query, headers, nil, true, []int{200}, options)
}

type ListIntegrationHealthParams struct {
	UkkuOrganization UUID
	APIKeyID         *UUID
	LicenseID        *UUID
	ProductID        *UUID
	ConsumerID       *string
	Scope            []string
	Outcome          *ListIntegrationHealthOutcome
	Reason           *string
	RemoteIP         *string
	From             *Timestamp
	To               *Timestamp
	Limit            *int64
}

// ListIntegrationHealth Rank keys by rejection rate and volume.
func (c *Client) ListIntegrationHealth(ctx context.Context, params ListIntegrationHealthParams, options ...CallOptions) (IntegrationHealthList, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.APIKeyID != nil {
		query.Set("api_key_id", fmt.Sprint(*params.APIKeyID))
	}
	if params.LicenseID != nil {
		query.Set("license_id", fmt.Sprint(*params.LicenseID))
	}
	if params.ProductID != nil {
		query.Set("product_id", fmt.Sprint(*params.ProductID))
	}
	if params.ConsumerID != nil {
		query.Set("consumer_id", fmt.Sprint(*params.ConsumerID))
	}
	for _, item := range params.Scope {
		query.Add("scope", fmt.Sprint(item))
	}
	if params.Outcome != nil {
		query.Set("outcome", fmt.Sprint(*params.Outcome))
	}
	if params.Reason != nil {
		query.Set("reason", fmt.Sprint(*params.Reason))
	}
	if params.RemoteIP != nil {
		query.Set("remote_ip", fmt.Sprint(*params.RemoteIP))
	}
	if params.From != nil {
		query.Set("from", fmt.Sprint(*params.From))
	}
	if params.To != nil {
		query.Set("to", fmt.Sprint(*params.To))
	}
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	return requestJSON[IntegrationHealthList](ctx, c, "GET", "/analytics/integration-health", query, headers, nil, true, []int{200}, options)
}

type ListLicenseDeliveriesParams struct {
	UkkuOrganization UUID
	ID               UUID
}

// ListLicenseDeliveries List a deployment’s activation deliveries.
func (c *Client) ListLicenseDeliveries(ctx context.Context, params ListLicenseDeliveriesParams, options ...CallOptions) (LicenseDeliveryPage, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[LicenseDeliveryPage](ctx, c, "GET", "/license-lineages/"+segment(string(params.ID))+"/deliveries", nil, headers, nil, true, []int{200}, options)
}

type ListLicenseLineageAuditEventsParams struct {
	UkkuOrganization UUID
	ID               UUID
	Limit            *int64
	Offset           *int64
	ResourceType     *ListLicenseLineageAuditEventsResourceType
	ResourceID       *string
	Action           *string
	ActorID          *string
	From             *Timestamp
	To               *Timestamp
}

// ListLicenseLineageAuditEvents List audit events for this resource.
func (c *Client) ListLicenseLineageAuditEvents(ctx context.Context, params ListLicenseLineageAuditEventsParams, options ...CallOptions) (AuditPage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.ResourceType != nil {
		query.Set("resource_type", fmt.Sprint(*params.ResourceType))
	}
	if params.ResourceID != nil {
		query.Set("resource_id", fmt.Sprint(*params.ResourceID))
	}
	if params.Action != nil {
		query.Set("action", fmt.Sprint(*params.Action))
	}
	if params.ActorID != nil {
		query.Set("actor_id", fmt.Sprint(*params.ActorID))
	}
	if params.From != nil {
		query.Set("from", fmt.Sprint(*params.From))
	}
	if params.To != nil {
		query.Set("to", fmt.Sprint(*params.To))
	}
	return requestJSON[AuditPage](ctx, c, "GET", "/license-lineages/"+segment(string(params.ID))+"/audit-events", query, headers, nil, true, []int{200}, options)
}

type ListLicenseLineagesParams struct {
	UkkuOrganization UUID
	Limit            *int64
	Offset           *int64
	Search           *string
	Environment      *Environment
	Mode             *LicenseMode
	Status           *ListLicenseLineagesStatus
}

// ListLicenseLineages List unique licensed deployments.
func (c *Client) ListLicenseLineages(ctx context.Context, params ListLicenseLineagesParams, options ...CallOptions) (LicenseLineagePage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.Search != nil {
		query.Set("search", fmt.Sprint(*params.Search))
	}
	if params.Environment != nil {
		query.Set("environment", fmt.Sprint(*params.Environment))
	}
	if params.Mode != nil {
		query.Set("mode", fmt.Sprint(*params.Mode))
	}
	if params.Status != nil {
		query.Set("status", fmt.Sprint(*params.Status))
	}
	return requestJSON[LicenseLineagePage](ctx, c, "GET", "/license-lineages", query, headers, nil, true, []int{200}, options)
}

type ListLicenseVersionsParams struct {
	UkkuOrganization UUID
	ID               UUID
}

// ListLicenseVersions List license versions in a deployment.
func (c *Client) ListLicenseVersions(ctx context.Context, params ListLicenseVersionsParams, options ...CallOptions) (LicenseVersions, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[LicenseVersions](ctx, c, "GET", "/license-lineages/"+segment(string(params.ID))+"/versions", nil, headers, nil, true, []int{200}, options)
}

type ListLicensesParams struct {
	UkkuOrganization UUID
	Limit            *int64
	Offset           *int64
	Name             *string
	Mode             *LicenseMode
	Environment      *Environment
	Status           *ListLicensesStatus
	KeyIssuable      *bool
}

// ListLicenses List license versions.
func (c *Client) ListLicenses(ctx context.Context, params ListLicensesParams, options ...CallOptions) (LicensePage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.Name != nil {
		query.Set("name", fmt.Sprint(*params.Name))
	}
	if params.Mode != nil {
		query.Set("mode", fmt.Sprint(*params.Mode))
	}
	if params.Environment != nil {
		query.Set("environment", fmt.Sprint(*params.Environment))
	}
	if params.Status != nil {
		query.Set("status", fmt.Sprint(*params.Status))
	}
	if params.KeyIssuable != nil {
		query.Set("key_issuable", fmt.Sprint(*params.KeyIssuable))
	}
	return requestJSON[LicensePage](ctx, c, "GET", "/licenses", query, headers, nil, true, []int{200}, options)
}

type ListNotificationChannelsParams struct {
	UkkuOrganization UUID
	Limit            *int64
	Offset           *int64
	Kind             *ListNotificationChannelsKind
	Enabled          *bool
	Search           *string
	Ids              *string
}

// ListNotificationChannels List notification channels.
func (c *Client) ListNotificationChannels(ctx context.Context, params ListNotificationChannelsParams, options ...CallOptions) (NotificationChannelPage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.Kind != nil {
		query.Set("kind", fmt.Sprint(*params.Kind))
	}
	if params.Enabled != nil {
		query.Set("enabled", fmt.Sprint(*params.Enabled))
	}
	if params.Search != nil {
		query.Set("search", fmt.Sprint(*params.Search))
	}
	if params.Ids != nil {
		query.Set("ids", fmt.Sprint(*params.Ids))
	}
	return requestJSON[NotificationChannelPage](ctx, c, "GET", "/notification-channels", query, headers, nil, true, []int{200}, options)
}

type ListNotificationDeliveriesParams struct {
	UkkuOrganization UUID
	Limit            *int64
	Offset           *int64
	Status           *ListNotificationDeliveriesStatus
	EventType        *ListNotificationDeliveriesEventType
	RuleID           *UUID
	ChannelID        *UUID
}

// ListNotificationDeliveries List notification delivery attempts.
func (c *Client) ListNotificationDeliveries(ctx context.Context, params ListNotificationDeliveriesParams, options ...CallOptions) (NotificationDeliveryPage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.Status != nil {
		query.Set("status", fmt.Sprint(*params.Status))
	}
	if params.EventType != nil {
		query.Set("event_type", fmt.Sprint(*params.EventType))
	}
	if params.RuleID != nil {
		query.Set("rule_id", fmt.Sprint(*params.RuleID))
	}
	if params.ChannelID != nil {
		query.Set("channel_id", fmt.Sprint(*params.ChannelID))
	}
	return requestJSON[NotificationDeliveryPage](ctx, c, "GET", "/notification-deliveries", query, headers, nil, true, []int{200}, options)
}

type ListNotificationRulesParams struct {
	UkkuOrganization UUID
	Limit            *int64
	Offset           *int64
	EventType        *ListNotificationRulesEventType
	Enabled          *bool
	Search           *string
	Ids              *string
}

// ListNotificationRules List notification rules.
func (c *Client) ListNotificationRules(ctx context.Context, params ListNotificationRulesParams, options ...CallOptions) (NotificationRulePage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.EventType != nil {
		query.Set("event_type", fmt.Sprint(*params.EventType))
	}
	if params.Enabled != nil {
		query.Set("enabled", fmt.Sprint(*params.Enabled))
	}
	if params.Search != nil {
		query.Set("search", fmt.Sprint(*params.Search))
	}
	if params.Ids != nil {
		query.Set("ids", fmt.Sprint(*params.Ids))
	}
	return requestJSON[NotificationRulePage](ctx, c, "GET", "/notification-rules", query, headers, nil, true, []int{200}, options)
}

type ListOfflineSnapshotsParams struct {
	UkkuOrganization UUID
	ID               UUID
	Limit            *int64
	Offset           *int64
}

// ListOfflineSnapshots List signed offline snapshots.
func (c *Client) ListOfflineSnapshots(ctx context.Context, params ListOfflineSnapshotsParams, options ...CallOptions) (OfflineSnapshotPage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	return requestJSON[OfflineSnapshotPage](ctx, c, "GET", "/license-lineages/"+segment(string(params.ID))+"/offline-snapshots", query, headers, nil, true, []int{200}, options)
}

type ListOperationalSignalsParams struct {
	UkkuOrganization UUID
	Limit            *int64
	Offset           *int64
	APIKeyID         *UUID
	Severity         *ListOperationalSignalsSeverity
	Rule             *string
}

// ListOperationalSignals List visible operational signals.
func (c *Client) ListOperationalSignals(ctx context.Context, params ListOperationalSignalsParams, options ...CallOptions) (SignalPage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.APIKeyID != nil {
		query.Set("api_key_id", fmt.Sprint(*params.APIKeyID))
	}
	if params.Severity != nil {
		query.Set("severity", fmt.Sprint(*params.Severity))
	}
	if params.Rule != nil {
		query.Set("rule", fmt.Sprint(*params.Rule))
	}
	return requestJSON[SignalPage](ctx, c, "GET", "/signals", query, headers, nil, true, []int{200}, options)
}

type ListOperatorAuditEventsParams struct {
	UkkuOrganization UUID
	ID               UUID
	Limit            *int64
	Offset           *int64
	ResourceType     *ListOperatorAuditEventsResourceType
	ResourceID       *string
	Action           *string
	ActorID          *string
	From             *Timestamp
	To               *Timestamp
}

// ListOperatorAuditEvents List audit events for this resource.
func (c *Client) ListOperatorAuditEvents(ctx context.Context, params ListOperatorAuditEventsParams, options ...CallOptions) (AuditPage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.ResourceType != nil {
		query.Set("resource_type", fmt.Sprint(*params.ResourceType))
	}
	if params.ResourceID != nil {
		query.Set("resource_id", fmt.Sprint(*params.ResourceID))
	}
	if params.Action != nil {
		query.Set("action", fmt.Sprint(*params.Action))
	}
	if params.ActorID != nil {
		query.Set("actor_id", fmt.Sprint(*params.ActorID))
	}
	if params.From != nil {
		query.Set("from", fmt.Sprint(*params.From))
	}
	if params.To != nil {
		query.Set("to", fmt.Sprint(*params.To))
	}
	return requestJSON[AuditPage](ctx, c, "GET", "/users/"+segment(string(params.ID))+"/audit-events", query, headers, nil, true, []int{200}, options)
}

type ListOperatorConsumersParams struct {
	UkkuOrganization UUID
	ID               UUID
	Limit            *int64
	Offset           *int64
}

// ListOperatorConsumers List consumers assigned to an operator.
func (c *Client) ListOperatorConsumers(ctx context.Context, params ListOperatorConsumersParams, options ...CallOptions) (OperatorConsumerPage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	return requestJSON[OperatorConsumerPage](ctx, c, "GET", "/users/"+segment(string(params.ID))+"/consumers", query, headers, nil, true, []int{200}, options)
}

type ListOperatorsParams struct {
	UkkuOrganization UUID
	Limit            *int64
	Offset           *int64
	Search           *string
}

// ListOperators List operators in the organization.
func (c *Client) ListOperators(ctx context.Context, params ListOperatorsParams, options ...CallOptions) (OperatorPage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.Search != nil {
		query.Set("search", fmt.Sprint(*params.Search))
	}
	return requestJSON[OperatorPage](ctx, c, "GET", "/users", query, headers, nil, true, []int{200}, options)
}

type ListOrganizationBillingPeriodsParams struct {
	ID UUID
}

// ListOrganizationBillingPeriods List organization billing periods.
func (c *Client) ListOrganizationBillingPeriods(ctx context.Context, params ListOrganizationBillingPeriodsParams, options ...CallOptions) (BillingPeriodList, error) {
	return requestJSON[BillingPeriodList](ctx, c, "GET", "/organizations/"+segment(string(params.ID))+"/billing-periods", nil, nil, nil, true, []int{200}, options)
}

type ListOrganizationExportsParams struct {
	ID UUID
}

// ListOrganizationExports List the 100 most recent organization exports.
func (c *Client) ListOrganizationExports(ctx context.Context, params ListOrganizationExportsParams, options ...CallOptions) (OrganizationExportList, error) {
	return requestJSON[OrganizationExportList](ctx, c, "GET", "/organizations/"+segment(string(params.ID))+"/exports", nil, nil, nil, true, []int{200}, options)
}

type ListOrganizationInvitationsParams struct {
	ID UUID
}

// ListOrganizationInvitations List organization invitations.
func (c *Client) ListOrganizationInvitations(ctx context.Context, params ListOrganizationInvitationsParams, options ...CallOptions) (OrganizationInvitationList, error) {
	return requestJSON[OrganizationInvitationList](ctx, c, "GET", "/organizations/"+segment(string(params.ID))+"/invitations", nil, nil, nil, true, []int{200}, options)
}

type ListOrganizationMembersParams struct {
	ID UUID
}

// ListOrganizationMembers List organization members.
func (c *Client) ListOrganizationMembers(ctx context.Context, params ListOrganizationMembersParams, options ...CallOptions) (OrganizationMembershipList, error) {
	return requestJSON[OrganizationMembershipList](ctx, c, "GET", "/organizations/"+segment(string(params.ID))+"/members", nil, nil, nil, true, []int{200}, options)
}

type ListOrganizationServiceCredentialsParams struct {
	ID UUID
}

// ListOrganizationServiceCredentials List Control service credentials for an organization.
func (c *Client) ListOrganizationServiceCredentials(ctx context.Context, params ListOrganizationServiceCredentialsParams, options ...CallOptions) (OrganizationServiceCredentialList, error) {
	return requestJSON[OrganizationServiceCredentialList](ctx, c, "GET", "/organizations/"+segment(string(params.ID))+"/service-credentials", nil, nil, nil, true, []int{200}, options)
}

// ListOrganizations List organizations for the signed-in identity.
func (c *Client) ListOrganizations(ctx context.Context, options ...CallOptions) (OrganizationList, error) {
	return requestJSON[OrganizationList](ctx, c, "GET", "/organizations", nil, nil, nil, true, []int{200}, options)
}

// ListPasskeys List your passkeys.
func (c *Client) ListPasskeys(ctx context.Context, options ...CallOptions) (PasskeyList, error) {
	return requestJSON[PasskeyList](ctx, c, "GET", "/auth/passkeys", nil, nil, nil, true, []int{200}, options)
}

type ListProductAuditEventsParams struct {
	UkkuOrganization UUID
	ID               UUID
	Limit            *int64
	Offset           *int64
	ResourceType     *ListProductAuditEventsResourceType
	ResourceID       *string
	Action           *string
	ActorID          *string
	From             *Timestamp
	To               *Timestamp
}

// ListProductAuditEvents List audit events for this resource.
func (c *Client) ListProductAuditEvents(ctx context.Context, params ListProductAuditEventsParams, options ...CallOptions) (AuditPage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.ResourceType != nil {
		query.Set("resource_type", fmt.Sprint(*params.ResourceType))
	}
	if params.ResourceID != nil {
		query.Set("resource_id", fmt.Sprint(*params.ResourceID))
	}
	if params.Action != nil {
		query.Set("action", fmt.Sprint(*params.Action))
	}
	if params.ActorID != nil {
		query.Set("actor_id", fmt.Sprint(*params.ActorID))
	}
	if params.From != nil {
		query.Set("from", fmt.Sprint(*params.From))
	}
	if params.To != nil {
		query.Set("to", fmt.Sprint(*params.To))
	}
	return requestJSON[AuditPage](ctx, c, "GET", "/products/"+segment(string(params.ID))+"/audit-events", query, headers, nil, true, []int{200}, options)
}

type ListProductContractsParams struct {
	UkkuOrganization UUID
	Limit            *int64
	Offset           *int64
	Status           *ListProductContractsStatus
	SourceType       *ListProductContractsSourceType
	ProductSlug      *string
	ReviewQueue      *bool
}

// ListProductContracts List product contract reviews.
func (c *Client) ListProductContracts(ctx context.Context, params ListProductContractsParams, options ...CallOptions) (ProductContractPage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.Status != nil {
		query.Set("status", fmt.Sprint(*params.Status))
	}
	if params.SourceType != nil {
		query.Set("source_type", fmt.Sprint(*params.SourceType))
	}
	if params.ProductSlug != nil {
		query.Set("product_slug", fmt.Sprint(*params.ProductSlug))
	}
	if params.ReviewQueue != nil {
		query.Set("review_queue", fmt.Sprint(*params.ReviewQueue))
	}
	return requestJSON[ProductContractPage](ctx, c, "GET", "/product-contracts", query, headers, nil, true, []int{200}, options)
}

type ListProductsParams struct {
	UkkuOrganization UUID
	Limit            *int64
	Offset           *int64
	Search           *string
	Scope            *string
	HasScopes        *bool
	Slug             *string
}

// ListProducts List products.
func (c *Client) ListProducts(ctx context.Context, params ListProductsParams, options ...CallOptions) (ProductPage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.Search != nil {
		query.Set("search", fmt.Sprint(*params.Search))
	}
	if params.Scope != nil {
		query.Set("scope", fmt.Sprint(*params.Scope))
	}
	if params.HasScopes != nil {
		query.Set("has_scopes", fmt.Sprint(*params.HasScopes))
	}
	if params.Slug != nil {
		query.Set("slug", fmt.Sprint(*params.Slug))
	}
	return requestJSON[ProductPage](ctx, c, "GET", "/products", query, headers, nil, true, []int{200}, options)
}

type ListRateLimitPoliciesParams struct {
	UkkuOrganization UUID
	Limit            *int64
	Offset           *int64
	Subject          *ListRateLimitPoliciesSubject
	SubjectID        *UUID
}

// ListRateLimitPolicies List direct API key rate policies.
func (c *Client) ListRateLimitPolicies(ctx context.Context, params ListRateLimitPoliciesParams, options ...CallOptions) (RatePolicyPage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.Subject != nil {
		query.Set("subject", fmt.Sprint(*params.Subject))
	}
	if params.SubjectID != nil {
		query.Set("subject_id", fmt.Sprint(*params.SubjectID))
	}
	return requestJSON[RatePolicyPage](ctx, c, "GET", "/rate-limit-policies", query, headers, nil, true, []int{200}, options)
}

type ListRuntimeInstancesParams struct {
	UkkuOrganization UUID
	ID               UUID
	Limit            *int64
	Offset           *int64
}

// ListRuntimeInstances List runtime instances and slot usage.
func (c *Client) ListRuntimeInstances(ctx context.Context, params ListRuntimeInstancesParams, options ...CallOptions) (RuntimeInstancePage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	return requestJSON[RuntimeInstancePage](ctx, c, "GET", "/license-lineages/"+segment(string(params.ID))+"/instances", query, headers, nil, true, []int{200}, options)
}

type ListUsageAggregatesParams struct {
	UkkuOrganization UUID
	APIKeyID         *UUID
	LicenseID        *UUID
	ProductID        *UUID
	ConsumerID       *string
	Scope            []string
	Outcome          *ListUsageAggregatesOutcome
	Reason           *string
	RemoteIP         *string
	From             *Timestamp
	To               *Timestamp
	Window           *string
	Limit            *int64
	Offset           *int64
}

// ListUsageAggregates List matching validation activity.
func (c *Client) ListUsageAggregates(ctx context.Context, params ListUsageAggregatesParams, options ...CallOptions) (UsageAggregatePage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.APIKeyID != nil {
		query.Set("api_key_id", fmt.Sprint(*params.APIKeyID))
	}
	if params.LicenseID != nil {
		query.Set("license_id", fmt.Sprint(*params.LicenseID))
	}
	if params.ProductID != nil {
		query.Set("product_id", fmt.Sprint(*params.ProductID))
	}
	if params.ConsumerID != nil {
		query.Set("consumer_id", fmt.Sprint(*params.ConsumerID))
	}
	for _, item := range params.Scope {
		query.Add("scope", fmt.Sprint(item))
	}
	if params.Outcome != nil {
		query.Set("outcome", fmt.Sprint(*params.Outcome))
	}
	if params.Reason != nil {
		query.Set("reason", fmt.Sprint(*params.Reason))
	}
	if params.RemoteIP != nil {
		query.Set("remote_ip", fmt.Sprint(*params.RemoteIP))
	}
	if params.From != nil {
		query.Set("from", fmt.Sprint(*params.From))
	}
	if params.To != nil {
		query.Set("to", fmt.Sprint(*params.To))
	}
	if params.Window != nil {
		query.Set("window", fmt.Sprint(*params.Window))
	}
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	return requestJSON[UsageAggregatePage](ctx, c, "GET", "/analytics/usage", query, headers, nil, true, []int{200}, options)
}

type ListUsageLimitPoliciesParams struct {
	UkkuOrganization UUID
	Limit            *int64
	Offset           *int64
	Subject          *UsageSubject
	SubjectID        *string
	ProductID        *UUID
}

// ListUsageLimitPolicies List runtime usage policies with current usage.
func (c *Client) ListUsageLimitPolicies(ctx context.Context, params ListUsageLimitPoliciesParams, options ...CallOptions) (UsagePolicyPage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.Subject != nil {
		query.Set("subject", fmt.Sprint(*params.Subject))
	}
	if params.SubjectID != nil {
		query.Set("subject_id", fmt.Sprint(*params.SubjectID))
	}
	if params.ProductID != nil {
		query.Set("product_id", fmt.Sprint(*params.ProductID))
	}
	return requestJSON[UsagePolicyPage](ctx, c, "GET", "/usage-limit-policies", query, headers, nil, true, []int{200}, options)
}

type ListValidationEventsParams struct {
	UkkuOrganization UUID
	APIKeyID         *UUID
	LicenseID        *UUID
	ProductID        *UUID
	ConsumerID       *string
	Scope            []string
	Outcome          *ListValidationEventsOutcome
	Reason           *string
	RemoteIP         *string
	From             *Timestamp
	To               *Timestamp
	Limit            *int64
	Offset           *int64
}

// ListValidationEvents List matching validation activity.
func (c *Client) ListValidationEvents(ctx context.Context, params ListValidationEventsParams, options ...CallOptions) (ValidationEventPage, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.APIKeyID != nil {
		query.Set("api_key_id", fmt.Sprint(*params.APIKeyID))
	}
	if params.LicenseID != nil {
		query.Set("license_id", fmt.Sprint(*params.LicenseID))
	}
	if params.ProductID != nil {
		query.Set("product_id", fmt.Sprint(*params.ProductID))
	}
	if params.ConsumerID != nil {
		query.Set("consumer_id", fmt.Sprint(*params.ConsumerID))
	}
	for _, item := range params.Scope {
		query.Add("scope", fmt.Sprint(item))
	}
	if params.Outcome != nil {
		query.Set("outcome", fmt.Sprint(*params.Outcome))
	}
	if params.Reason != nil {
		query.Set("reason", fmt.Sprint(*params.Reason))
	}
	if params.RemoteIP != nil {
		query.Set("remote_ip", fmt.Sprint(*params.RemoteIP))
	}
	if params.From != nil {
		query.Set("from", fmt.Sprint(*params.From))
	}
	if params.To != nil {
		query.Set("to", fmt.Sprint(*params.To))
	}
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	return requestJSON[ValidationEventPage](ctx, c, "GET", "/analytics/validation-events", query, headers, nil, true, []int{200}, options)
}

type ListValidationReasonsParams struct {
	UkkuOrganization UUID
	APIKeyID         *UUID
	LicenseID        *UUID
	ProductID        *UUID
	ConsumerID       *string
	Scope            []string
	Outcome          *ListValidationReasonsOutcome
	Reason           *string
	RemoteIP         *string
	From             *Timestamp
	To               *Timestamp
	Limit            *int64
}

// ListValidationReasons Summarize decision reasons by outcome.
func (c *Client) ListValidationReasons(ctx context.Context, params ListValidationReasonsParams, options ...CallOptions) (DecisionReasonList, error) {
	query := make(url.Values)
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.APIKeyID != nil {
		query.Set("api_key_id", fmt.Sprint(*params.APIKeyID))
	}
	if params.LicenseID != nil {
		query.Set("license_id", fmt.Sprint(*params.LicenseID))
	}
	if params.ProductID != nil {
		query.Set("product_id", fmt.Sprint(*params.ProductID))
	}
	if params.ConsumerID != nil {
		query.Set("consumer_id", fmt.Sprint(*params.ConsumerID))
	}
	for _, item := range params.Scope {
		query.Add("scope", fmt.Sprint(item))
	}
	if params.Outcome != nil {
		query.Set("outcome", fmt.Sprint(*params.Outcome))
	}
	if params.Reason != nil {
		query.Set("reason", fmt.Sprint(*params.Reason))
	}
	if params.RemoteIP != nil {
		query.Set("remote_ip", fmt.Sprint(*params.RemoteIP))
	}
	if params.From != nil {
		query.Set("from", fmt.Sprint(*params.From))
	}
	if params.To != nil {
		query.Set("to", fmt.Sprint(*params.To))
	}
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	return requestJSON[DecisionReasonList](ctx, c, "GET", "/analytics/reasons", query, headers, nil, true, []int{200}, options)
}

type LoginOperatorParams struct {
	Body OperatorLogin
}

// LoginOperator Start an operator session.
func (c *Client) LoginOperator(ctx context.Context, params LoginOperatorParams, options ...CallOptions) (LoginOperatorResult, error) {
	return requestJSON[LoginOperatorResult](ctx, c, "POST", "/auth/login", nil, nil, params.Body, false, []int{200}, options)
}

// LogoutOperator End the current operator session.
func (c *Client) LogoutOperator(ctx context.Context, options ...CallOptions) error {
	return noContent(ctx, c, "POST", "/auth/logout", nil, nil, nil, true, []int{204}, options)
}

type PreviewControlPlaneChangeParams struct {
	UkkuOrganization UUID
	Body             ChangePreviewRequest
}

// PreviewControlPlaneChange Preview the impact of a proposed administrative change.
func (c *Client) PreviewControlPlaneChange(ctx context.Context, params PreviewControlPlaneChangeParams, options ...CallOptions) (ChangePreview, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[ChangePreview](ctx, c, "POST", "/change-previews", nil, headers, params.Body, true, []int{200}, options)
}

type PreviewProductContractParams struct {
	UkkuOrganization UUID
	Body             ContractPreviewWrite
}

// PreviewProductContract Preview a product contract.
func (c *Client) PreviewProductContract(ctx context.Context, params PreviewProductContractParams, options ...CallOptions) (ProductContractReview, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[ProductContractReview](ctx, c, "POST", "/product-contracts/preview", nil, headers, params.Body, true, []int{200}, options)
}

// ReadCurrentOperator Read the signed-in operator profile.
func (c *Client) ReadCurrentOperator(ctx context.Context, options ...CallOptions) (CurrentOperator, error) {
	return requestJSON[CurrentOperator](ctx, c, "GET", "/me", nil, nil, nil, true, []int{200}, options)
}

type RecordDashboardSessionParams struct {
	Body DashboardSessionWrite
}

// RecordDashboardSession Record a dashboard session.
func (c *Client) RecordDashboardSession(ctx context.Context, params RecordDashboardSessionParams, options ...CallOptions) error {
	return noContent(ctx, c, "POST", "/me/session", nil, nil, params.Body, true, []int{204}, options)
}

type RegisterInvitedOperatorParams struct {
	Body OrganizationInvitationRegister
}

// RegisterInvitedOperator Create an account with an invitation.
func (c *Client) RegisterInvitedOperator(ctx context.Context, params RegisterInvitedOperatorParams, options ...CallOptions) (Organization, error) {
	return requestJSON[Organization](ctx, c, "POST", "/organization-invitations/register", nil, nil, params.Body, true, []int{201}, options)
}

type RegisterPasskeyParams struct {
	Body PasskeyRegistration
}

// RegisterPasskey Register a verified discoverable passkey.
func (c *Client) RegisterPasskey(ctx context.Context, params RegisterPasskeyParams, options ...CallOptions) error {
	return noContent(ctx, c, "POST", "/auth/passkeys/register", nil, nil, params.Body, true, []int{204}, options)
}

type RemoveOrganizationExportParams struct {
	ID       UUID
	ExportId UUID
	Body     AuditReason
}

// RemoveOrganizationExport Cancel or revoke an ordinary export.
func (c *Client) RemoveOrganizationExport(ctx context.Context, params RemoveOrganizationExportParams, options ...CallOptions) error {
	return noContent(ctx, c, "DELETE", "/organizations/"+segment(string(params.ID))+"/exports/"+segment(string(params.ExportId))+"", nil, nil, params.Body, true, []int{204}, options)
}

type RemovePasskeyParams struct {
	Body PasskeyRemoval
}

// RemovePasskey Remove a passkey and revoke sessions using it.
func (c *Client) RemovePasskey(ctx context.Context, params RemovePasskeyParams, options ...CallOptions) error {
	return noContent(ctx, c, "POST", "/auth/passkeys/remove", nil, nil, params.Body, true, []int{204}, options)
}

type RenewLicenseParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	IfMatch          StrongEntityTag
	Body             LicenseRenewal
}

// RenewLicense Stage a license renewal.
func (c *Client) RenewLicense(ctx context.Context, params RenewLicenseParams, options ...CallOptions) (StagedLicense, error) {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	headers.Set("If-Match", string(params.IfMatch))
	return requestJSON[StagedLicense](ctx, c, "POST", "/license-lineages/"+segment(string(params.ID))+"/renew", nil, headers, params.Body, true, []int{201}, options)
}

type ReplaceAPIKeyOverridesParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	IfMatch          StrongEntityTag
	Body             ScopedConfigReplacement
}

// ReplaceAPIKeyOverrides Replace product configuration overrides.
func (c *Client) ReplaceAPIKeyOverrides(ctx context.Context, params ReplaceAPIKeyOverridesParams, options ...CallOptions) (ScopedConfiguration, error) {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	headers.Set("If-Match", string(params.IfMatch))
	return requestJSON[ScopedConfiguration](ctx, c, "PUT", "/api-keys/"+segment(string(params.ID))+"/product-config-overrides", nil, headers, params.Body, true, []int{200}, options)
}

type ReplaceIPRestrictionsParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	IfMatch          StrongEntityTag
	Body             IPRestrictionsWrite
}

// ReplaceIPRestrictions Replace API key IP restrictions.
func (c *Client) ReplaceIPRestrictions(ctx context.Context, params ReplaceIPRestrictionsParams, options ...CallOptions) (IPPolicy, error) {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	headers.Set("If-Match", string(params.IfMatch))
	return requestJSON[IPPolicy](ctx, c, "PUT", "/api-keys/"+segment(string(params.ID))+"/ip-restrictions", nil, headers, params.Body, true, []int{200}, options)
}

type ReplaceLicenseDeliveryParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	Delivery         UUID
	IfMatch          StrongEntityTag
	Body             AuditInput
}

// ReplaceLicenseDelivery Create a replacement activation delivery.
func (c *Client) ReplaceLicenseDelivery(ctx context.Context, params ReplaceLicenseDeliveryParams, options ...CallOptions) (ReplacementDelivery, error) {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	headers.Set("If-Match", string(params.IfMatch))
	return requestJSON[ReplacementDelivery](ctx, c, "POST", "/license-lineages/"+segment(string(params.ID))+"/deliveries/"+segment(string(params.Delivery))+"/replace", nil, headers, params.Body, true, []int{201}, options)
}

type ReplaceLicenseOverridesParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	IfMatch          StrongEntityTag
	Body             ScopedConfigReplacement
}

// ReplaceLicenseOverrides Replace product configuration overrides.
func (c *Client) ReplaceLicenseOverrides(ctx context.Context, params ReplaceLicenseOverridesParams, options ...CallOptions) (ScopedConfiguration, error) {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	headers.Set("If-Match", string(params.IfMatch))
	return requestJSON[ScopedConfiguration](ctx, c, "PUT", "/licenses/"+segment(string(params.ID))+"/product-config-overrides", nil, headers, params.Body, true, []int{200}, options)
}

type ReplaceProductConfigurationParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	IfMatch          StrongEntityTag
	Body             ProductConfigReplacement
}

// ReplaceProductConfiguration Replace product configuration defaults.
func (c *Client) ReplaceProductConfiguration(ctx context.Context, params ReplaceProductConfigurationParams, options ...CallOptions) (ProductConfiguration, error) {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	headers.Set("If-Match", string(params.IfMatch))
	return requestJSON[ProductConfiguration](ctx, c, "PUT", "/products/"+segment(string(params.ID))+"/config", nil, headers, params.Body, true, []int{200}, options)
}

type RequestOrganizationExportParams struct {
	ID   UUID
	Body OrganizationExportRequest
}

// RequestOrganizationExport Request a data export after signing in again as an owner.
func (c *Client) RequestOrganizationExport(ctx context.Context, params RequestOrganizationExportParams, options ...CallOptions) (OrganizationExport, error) {
	return requestJSON[OrganizationExport](ctx, c, "POST", "/organizations/"+segment(string(params.ID))+"/exports", nil, nil, params.Body, true, []int{202}, options)
}

type ResolveIncidentParams struct {
	UkkuOrganization UUID
	ID               UUID
	Body             AuditReason
}

// ResolveIncident Resolve an incident.
func (c *Client) ResolveIncident(ctx context.Context, params ResolveIncidentParams, options ...CallOptions) (Incident, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[Incident](ctx, c, "POST", "/incidents/"+segment(string(params.ID))+"/resolve", nil, headers, params.Body, true, []int{200}, options)
}

type RevealAPIKeyConfigValueParams struct {
	UkkuOrganization UUID
	ID               UUID
	Key              ConfigurationKey
	Body             AuditReason
}

// RevealAPIKeyConfigValue Reveal an audited effective configuration value.
func (c *Client) RevealAPIKeyConfigValue(ctx context.Context, params RevealAPIKeyConfigValueParams, options ...CallOptions) (ConfigurationEntry, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[ConfigurationEntry](ctx, c, "POST", "/api-keys/"+segment(string(params.ID))+"/product-config/"+segment(string(params.Key))+"/reveal", nil, headers, params.Body, true, []int{200}, options)
}

type RevealLicenseConfigValueParams struct {
	UkkuOrganization UUID
	ID               UUID
	Key              ConfigurationKey
	Body             AuditReason
}

// RevealLicenseConfigValue Reveal an audited effective configuration value.
func (c *Client) RevealLicenseConfigValue(ctx context.Context, params RevealLicenseConfigValueParams, options ...CallOptions) (ConfigurationEntry, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[ConfigurationEntry](ctx, c, "POST", "/licenses/"+segment(string(params.ID))+"/product-config/"+segment(string(params.Key))+"/reveal", nil, headers, params.Body, true, []int{200}, options)
}

type RevealProductConfigValueParams struct {
	UkkuOrganization UUID
	ID               UUID
	Key              ConfigurationKey
	Body             AuditReason
}

// RevealProductConfigValue Reveal an audited product configuration value.
func (c *Client) RevealProductConfigValue(ctx context.Context, params RevealProductConfigValueParams, options ...CallOptions) (ConfigurationEntry, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[ConfigurationEntry](ctx, c, "POST", "/products/"+segment(string(params.ID))+"/config/"+segment(string(params.Key))+"/reveal", nil, headers, params.Body, true, []int{200}, options)
}

type RevokeAPIKeyParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	IfMatch          *StrongEntityTag
	Body             KeyLifecycleRequest
}

// RevokeAPIKey Revoke an API key.
func (c *Client) RevokeAPIKey(ctx context.Context, params RevokeAPIKeyParams, options ...CallOptions) (APIKey, error) {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.IfMatch != nil {
		headers.Set("If-Match", string(*params.IfMatch))
	}
	return requestJSON[APIKey](ctx, c, "POST", "/api-keys/"+segment(string(params.ID))+"/revoke", nil, headers, params.Body, true, []int{200}, options)
}

type RevokeConsumerAccessParams struct {
	UkkuOrganization UUID
	Consumer         string
	User             UUID
	Body             RevokeConsumerAccess
}

// RevokeConsumerAccess Revoke an operator’s consumer access.
func (c *Client) RevokeConsumerAccess(ctx context.Context, params RevokeConsumerAccessParams, options ...CallOptions) error {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return noContent(ctx, c, "DELETE", "/consumers/"+segment(string(params.Consumer))+"/user-access/"+segment(string(params.User))+"", nil, headers, params.Body, true, []int{204}, options)
}

type RevokeLicenseDeliveryParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	Delivery         UUID
	IfMatch          StrongEntityTag
	Body             AuditInput
}

// RevokeLicenseDelivery Revoke an activation delivery.
func (c *Client) RevokeLicenseDelivery(ctx context.Context, params RevokeLicenseDeliveryParams, options ...CallOptions) (Delivery, error) {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	headers.Set("If-Match", string(params.IfMatch))
	return requestJSON[Delivery](ctx, c, "POST", "/license-lineages/"+segment(string(params.ID))+"/deliveries/"+segment(string(params.Delivery))+"/revoke", nil, headers, params.Body, true, []int{200}, options)
}

type RevokeLicenseLineageParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	IfMatch          StrongEntityTag
	Body             AuditInput
}

// RevokeLicenseLineage Revoke a deployment and its license versions.
func (c *Client) RevokeLicenseLineage(ctx context.Context, params RevokeLicenseLineageParams, options ...CallOptions) (LicenseLineage, error) {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	headers.Set("If-Match", string(params.IfMatch))
	return requestJSON[LicenseLineage](ctx, c, "POST", "/license-lineages/"+segment(string(params.ID))+"/revoke", nil, headers, params.Body, true, []int{200}, options)
}

type RevokeOrganizationInvitationParams struct {
	UkkuConfirm *UkkuConfirm
	ID          UUID
	Invitation  UUID
	Body        AuditInput
}

// RevokeOrganizationInvitation Revoke an invitation.
func (c *Client) RevokeOrganizationInvitation(ctx context.Context, params RevokeOrganizationInvitationParams, options ...CallOptions) error {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	return noContent(ctx, c, "DELETE", "/organizations/"+segment(string(params.ID))+"/invitations/"+segment(string(params.Invitation))+"", nil, headers, params.Body, true, []int{204}, options)
}

type RevokeOrganizationServiceCredentialParams struct {
	UkkuConfirm *UkkuConfirm
	ID          UUID
	Credential  UUID
	Body        AuditInput
}

// RevokeOrganizationServiceCredential Revoke a Control credential for an organization.
func (c *Client) RevokeOrganizationServiceCredential(ctx context.Context, params RevokeOrganizationServiceCredentialParams, options ...CallOptions) error {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	return noContent(ctx, c, "DELETE", "/organizations/"+segment(string(params.ID))+"/service-credentials/"+segment(string(params.Credential))+"", nil, headers, params.Body, true, []int{204}, options)
}

type RevokeRuntimeInstanceParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	InstanceID       RuntimeInstanceID
	IfMatch          StrongEntityTag
	Body             AuditInput
}

// RevokeRuntimeInstance Revoke a runtime instance identity and release its lease.
func (c *Client) RevokeRuntimeInstance(ctx context.Context, params RevokeRuntimeInstanceParams, options ...CallOptions) (RuntimeInstance, error) {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	headers.Set("If-Match", string(params.IfMatch))
	return requestJSON[RuntimeInstance](ctx, c, "POST", "/license-lineages/"+segment(string(params.ID))+"/instances/"+segment(string(params.InstanceID))+"/revoke", nil, headers, params.Body, true, []int{200}, options)
}

type RotateAPIKeyParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	IfMatch          *StrongEntityTag
	Body             KeyLifecycleRequest
}

// RotateAPIKey Issue a replacement credential version.
func (c *Client) RotateAPIKey(ctx context.Context, params RotateAPIKeyParams, options ...CallOptions) (IssuedAPIKey, error) {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.IfMatch != nil {
		headers.Set("If-Match", string(*params.IfMatch))
	}
	return requestJSON[IssuedAPIKey](ctx, c, "POST", "/api-keys/"+segment(string(params.ID))+"/rotate", nil, headers, params.Body, true, []int{200}, options)
}

type RotateEnrollmentKeyParams struct {
	UkkuOrganization UUID
	ID               UUID
	IfMatch          StrongEntityTag
	Body             AuditInput
}

// RotateEnrollmentKey Stage enrollment key rotation.
func (c *Client) RotateEnrollmentKey(ctx context.Context, params RotateEnrollmentKeyParams, options ...CallOptions) (StagedLicense, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	headers.Set("If-Match", string(params.IfMatch))
	return requestJSON[StagedLicense](ctx, c, "POST", "/license-lineages/"+segment(string(params.ID))+"/rotate-enrollment-key", nil, headers, params.Body, true, []int{201}, options)
}

type SimulateAuthorizationParams struct {
	UkkuOrganization UUID
	Body             AuthorizationSimulationRequest
}

// SimulateAuthorization Simulate access under the current rules.
func (c *Client) SimulateAuthorization(ctx context.Context, params SimulateAuthorizationParams, options ...CallOptions) (AuthorizationSimulation, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[AuthorizationSimulation](ctx, c, "POST", "/diagnostics/authorization-simulations", nil, headers, params.Body, true, []int{200}, options)
}

type StageLicenseParams struct {
	UkkuOrganization UUID
	Body             LicenseCreation
}

// StageLicense Stage a new license and create its activation delivery.
func (c *Client) StageLicense(ctx context.Context, params StageLicenseParams, options ...CallOptions) (StagedLicense, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[StagedLicense](ctx, c, "POST", "/licenses", nil, headers, params.Body, true, []int{201}, options)
}

type SuspendAPIKeyParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	IfMatch          *StrongEntityTag
	Body             KeyLifecycleRequest
}

// SuspendAPIKey Suspend an API key.
func (c *Client) SuspendAPIKey(ctx context.Context, params SuspendAPIKeyParams, options ...CallOptions) (APIKey, error) {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.IfMatch != nil {
		headers.Set("If-Match", string(*params.IfMatch))
	}
	return requestJSON[APIKey](ctx, c, "POST", "/api-keys/"+segment(string(params.ID))+"/suspend", nil, headers, params.Body, true, []int{200}, options)
}

type SuspendConsumerParams struct {
	UkkuOrganization UUID
	Consumer         string
	Body             AuditReason
}

// SuspendConsumer Suspend a consumer.
func (c *Client) SuspendConsumer(ctx context.Context, params SuspendConsumerParams, options ...CallOptions) (Consumer, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[Consumer](ctx, c, "POST", "/consumers/"+segment(string(params.Consumer))+"/suspend", nil, headers, params.Body, true, []int{200}, options)
}

type TransferOrganizationOwnershipParams struct {
	ID   UUID
	Body OrganizationTransfer
}

// TransferOrganizationOwnership Transfer the owner role.
func (c *Client) TransferOrganizationOwnership(ctx context.Context, params TransferOrganizationOwnershipParams, options ...CallOptions) error {
	return noContent(ctx, c, "POST", "/organizations/"+segment(string(params.ID))+"/ownership-transfer", nil, nil, params.Body, true, []int{204}, options)
}

type TroubleshootAPIKeyParams struct {
	UkkuOrganization UUID
	ID               UUID
}

// TroubleshootAPIKey Inspect an API key for operational issues.
func (c *Client) TroubleshootAPIKey(ctx context.Context, params TroubleshootAPIKeyParams, options ...CallOptions) (TroubleshootingReport, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[TroubleshootingReport](ctx, c, "GET", "/api-keys/"+segment(string(params.ID))+"/troubleshooting", nil, headers, nil, true, []int{200}, options)
}

type TroubleshootLicenseParams struct {
	UkkuOrganization UUID
	ID               UUID
}

// TroubleshootLicense Inspect a license version for operational issues.
func (c *Client) TroubleshootLicense(ctx context.Context, params TroubleshootLicenseParams, options ...CallOptions) (TroubleshootingReport, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[TroubleshootingReport](ctx, c, "GET", "/licenses/"+segment(string(params.ID))+"/troubleshooting", nil, headers, nil, true, []int{200}, options)
}

type UpdateAPIKeyParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	IfMatch          StrongEntityTag
	Body             APIKeyWrite
}

// UpdateAPIKey Update API key settings.
func (c *Client) UpdateAPIKey(ctx context.Context, params UpdateAPIKeyParams, options ...CallOptions) (APIKey, error) {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	headers.Set("If-Match", string(params.IfMatch))
	return requestJSON[APIKey](ctx, c, "PUT", "/api-keys/"+segment(string(params.ID))+"", nil, headers, params.Body, true, []int{200}, options)
}

type UpdateConsumerParams struct {
	UkkuOrganization UUID
	Consumer         string
	Body             ConsumerWrite
}

// UpdateConsumer Update a consumer.
func (c *Client) UpdateConsumer(ctx context.Context, params UpdateConsumerParams, options ...CallOptions) (Consumer, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[Consumer](ctx, c, "PUT", "/consumers/"+segment(string(params.Consumer))+"", nil, headers, params.Body, true, []int{200}, options)
}

type UpdateNotificationChannelParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	Body             NotificationChannelWrite
}

// UpdateNotificationChannel Update a channel.
func (c *Client) UpdateNotificationChannel(ctx context.Context, params UpdateNotificationChannelParams, options ...CallOptions) (NotificationChannel, error) {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[NotificationChannel](ctx, c, "PUT", "/notification-channels/"+segment(string(params.ID))+"", nil, headers, params.Body, true, []int{200}, options)
}

type UpdateNotificationRuleParams struct {
	UkkuOrganization UUID
	ID               UUID
	Body             NotificationRuleWrite
}

// UpdateNotificationRule Update a rule.
func (c *Client) UpdateNotificationRule(ctx context.Context, params UpdateNotificationRuleParams, options ...CallOptions) (NotificationRule, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[NotificationRule](ctx, c, "PUT", "/notification-rules/"+segment(string(params.ID))+"", nil, headers, params.Body, true, []int{200}, options)
}

type UpdateOrganizationParams struct {
	ID   UUID
	Body OrganizationWrite
}

// UpdateOrganization Update organization profile and settings.
func (c *Client) UpdateOrganization(ctx context.Context, params UpdateOrganizationParams, options ...CallOptions) (Organization, error) {
	return requestJSON[Organization](ctx, c, "PUT", "/organizations/"+segment(string(params.ID))+"", nil, nil, params.Body, true, []int{200}, options)
}

type UpdateProductParams struct {
	UkkuConfirm      *UkkuConfirm
	UkkuOrganization UUID
	ID               UUID
	Body             ProductWrite
}

// UpdateProduct Update a product and its declared scopes.
func (c *Client) UpdateProduct(ctx context.Context, params UpdateProductParams, options ...CallOptions) (Product, error) {
	headers := make(http.Header)
	if params.UkkuConfirm != nil {
		headers.Set("Ukku-Confirm", string(*params.UkkuConfirm))
	}
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	return requestJSON[Product](ctx, c, "PUT", "/products/"+segment(string(params.ID))+"", nil, headers, params.Body, true, []int{200}, options)
}

type UpsertRateLimitPolicyParams struct {
	UkkuOrganization UUID
	IfMatch          StrongEntityTag
	Body             RatePolicyWrite
}

// UpsertRateLimitPolicy Set a direct API key rate policy.
func (c *Client) UpsertRateLimitPolicy(ctx context.Context, params UpsertRateLimitPolicyParams, options ...CallOptions) (RatePolicy, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	headers.Set("If-Match", string(params.IfMatch))
	return requestJSON[RatePolicy](ctx, c, "PUT", "/rate-limit-policies", nil, headers, params.Body, true, []int{200}, options)
}

type UpsertUsageLimitPolicyParams struct {
	UkkuOrganization UUID
	IfMatch          *StrongEntityTag
	Body             UsagePolicyWrite
}

// UpsertUsageLimitPolicy Create or update a usage policy.
func (c *Client) UpsertUsageLimitPolicy(ctx context.Context, params UpsertUsageLimitPolicyParams, options ...CallOptions) (UsagePolicy, error) {
	headers := make(http.Header)
	headers.Set("Ukku-Organization", string(params.UkkuOrganization))
	if params.IfMatch != nil {
		headers.Set("If-Match", string(*params.IfMatch))
	}
	return requestJSON[UsagePolicy](ctx, c, "PUT", "/usage-limit-policies", nil, headers, params.Body, true, []int{200}, options)
}

// OrganizationClient binds a validated organization UUID to one client without changing it.
type OrganizationClient struct {
	client *Client
	id     UUID
}

func (c *Client) Organization(id UUID) (OrganizationClient, error) {
	if !organizationUUID.MatchString(string(id)) {
		return OrganizationClient{}, fmt.Errorf("invalid ukku organization UUID")
	}
	return OrganizationClient{c, id}, nil
}

type ActivationsResource struct{ scope OrganizationClient }

func (s OrganizationClient) Activations() ActivationsResource { return ActivationsResource{s} }
func (r ActivationsResource) List(ctx context.Context, p ListLicenseDeliveriesParams, options ...CallOptions) (LicenseDeliveryPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListLicenseDeliveries(ctx, p, boundOptions(options)...)
}
func (r ActivationsResource) Replace(ctx context.Context, id UUID, delivery UUID, change ReviewedChange, options ...CallOptions) (ReplacementDelivery, error) {
	if change.revision == "" {
		var zero ReplacementDelivery
		return zero, fmt.Errorf("missing ukku change revision")
	}
	p := ReplaceLicenseDeliveryParams{ID: id, Delivery: delivery, IfMatch: change.revision, UkkuConfirm: change.confirmation, Body: change.audit}
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ReplaceLicenseDelivery(ctx, p, boundOptions(options)...)
}
func (r ActivationsResource) Revoke(ctx context.Context, id UUID, delivery UUID, change ReviewedChange, options ...CallOptions) (Delivery, error) {
	if change.revision == "" {
		var zero Delivery
		return zero, fmt.Errorf("missing ukku change revision")
	}
	p := RevokeLicenseDeliveryParams{ID: id, Delivery: delivery, IfMatch: change.revision, UkkuConfirm: change.confirmation, Body: change.audit}
	p.UkkuOrganization = r.scope.id
	return r.scope.client.RevokeLicenseDelivery(ctx, p, boundOptions(options)...)
}

type AnalyticsResource struct{ scope OrganizationClient }

func (s OrganizationClient) Analytics() AnalyticsResource { return AnalyticsResource{s} }
func (r AnalyticsResource) ExportValidationEvents(ctx context.Context, p ExportValidationEventsParams, options ...CallOptions) (Download[ValidationEventExport], error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ExportValidationEvents(ctx, p, boundOptions(options)...)
}
func (r AnalyticsResource) GetBreakdown(ctx context.Context, p GetAnalyticsBreakdownParams, options ...CallOptions) (AnalyticsBreakdown, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetAnalyticsBreakdown(ctx, p, boundOptions(options)...)
}
func (r AnalyticsResource) GetSummary(ctx context.Context, p GetAnalyticsSummaryParams, options ...CallOptions) (AnalyticsSummary, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetAnalyticsSummary(ctx, p, boundOptions(options)...)
}
func (r AnalyticsResource) GetOperationalReport(ctx context.Context, p GetOperationalReportParams, options ...CallOptions) (OperationalReport, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetOperationalReport(ctx, p, boundOptions(options)...)
}
func (r AnalyticsResource) GetProductReport(ctx context.Context, p GetProductReportParams, options ...CallOptions) (ProductReport, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetProductReport(ctx, p, boundOptions(options)...)
}
func (r AnalyticsResource) ListIntegrationHealth(ctx context.Context, p ListIntegrationHealthParams, options ...CallOptions) (IntegrationHealthList, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListIntegrationHealth(ctx, p, boundOptions(options)...)
}
func (r AnalyticsResource) ListValidationEvents(ctx context.Context, p ListValidationEventsParams, options ...CallOptions) (ValidationEventPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListValidationEvents(ctx, p, boundOptions(options)...)
}
func (r AnalyticsResource) ListValidationReasons(ctx context.Context, p ListValidationReasonsParams, options ...CallOptions) (DecisionReasonList, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListValidationReasons(ctx, p, boundOptions(options)...)
}

type AuditResource struct{ scope OrganizationClient }

func (s OrganizationClient) Audit() AuditResource { return AuditResource{s} }
func (r AuditResource) Export(ctx context.Context, p ExportAuditEventsParams, options ...CallOptions) (Download[AuditExport], error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ExportAuditEvents(ctx, p, boundOptions(options)...)
}
func (r AuditResource) List(ctx context.Context, p ListAuditEventsParams, options ...CallOptions) (AuditPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListAuditEvents(ctx, p, boundOptions(options)...)
}
func (r AuditResource) Iterate(ctx context.Context, p ListAuditEventsParams, options ...CallOptions) iter.Seq2[AuditEvent, error] {
	return func(yield func(AuditEvent, error) bool) {
		var offset int64
		if p.Offset != nil {
			offset = *p.Offset
		}
		for {
			p.Offset = &offset
			page, err := r.List(ctx, p, options...)
			if err == nil && (page.Offset != offset || offset < 0) {
				err = fmt.Errorf("invalid ukku page")
			}
			if err != nil {
				var empty AuditEvent
				yield(empty, err)
				return
			}
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
			offset += int64(len(page.Items))
			if len(page.Items) == 0 || offset >= page.TotalCount {
				return
			}
		}
	}
}

type ChangesResource struct{ scope OrganizationClient }

func (s OrganizationClient) Changes() ChangesResource { return ChangesResource{s} }
func (r ChangesResource) Preview(ctx context.Context, p PreviewControlPlaneChangeParams, options ...CallOptions) (ChangePreview, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.PreviewControlPlaneChange(ctx, p, boundOptions(options)...)
}

type ChannelsResource struct{ scope OrganizationClient }

func (s OrganizationClient) Channels() ChannelsResource { return ChannelsResource{s} }
func (r ChannelsResource) Create(ctx context.Context, p CreateNotificationChannelParams, options ...CallOptions) (NotificationChannel, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.CreateNotificationChannel(ctx, p, boundOptions(options)...)
}
func (r ChannelsResource) Delete(ctx context.Context, p DeleteNotificationChannelParams, options ...CallOptions) error {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.DeleteNotificationChannel(ctx, p, boundOptions(options)...)
}
func (r ChannelsResource) List(ctx context.Context, p ListNotificationChannelsParams, options ...CallOptions) (NotificationChannelPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListNotificationChannels(ctx, p, boundOptions(options)...)
}
func (r ChannelsResource) Iterate(ctx context.Context, p ListNotificationChannelsParams, options ...CallOptions) iter.Seq2[NotificationChannel, error] {
	return func(yield func(NotificationChannel, error) bool) {
		var offset int64
		if p.Offset != nil {
			offset = *p.Offset
		}
		for {
			p.Offset = &offset
			page, err := r.List(ctx, p, options...)
			if err == nil && (page.Offset != offset || offset < 0) {
				err = fmt.Errorf("invalid ukku page")
			}
			if err != nil {
				var empty NotificationChannel
				yield(empty, err)
				return
			}
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
			offset += int64(len(page.Items))
			if len(page.Items) == 0 || offset >= page.TotalCount {
				return
			}
		}
	}
}
func (r ChannelsResource) Update(ctx context.Context, p UpdateNotificationChannelParams, options ...CallOptions) (NotificationChannel, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.UpdateNotificationChannel(ctx, p, boundOptions(options)...)
}

type ConsumersResource struct{ scope OrganizationClient }

func (s OrganizationClient) Consumers() ConsumersResource { return ConsumersResource{s} }
func (r ConsumersResource) Activate(ctx context.Context, p ActivateConsumerParams, options ...CallOptions) (Consumer, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ActivateConsumer(ctx, p, boundOptions(options)...)
}
func (r ConsumersResource) Create(ctx context.Context, p CreateConsumerParams, options ...CallOptions) (Consumer, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.CreateConsumer(ctx, p, boundOptions(options)...)
}
func (r ConsumersResource) Delete(ctx context.Context, p DeleteConsumerParams, options ...CallOptions) error {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.DeleteConsumer(ctx, p, boundOptions(options)...)
}
func (r ConsumersResource) Get(ctx context.Context, p GetConsumerParams, options ...CallOptions) (Consumer, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetConsumer(ctx, p, boundOptions(options)...)
}
func (r ConsumersResource) GrantAccess(ctx context.Context, p GrantConsumerAccessParams, options ...CallOptions) error {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GrantConsumerAccess(ctx, p, boundOptions(options)...)
}
func (r ConsumersResource) ListAuditEvents(ctx context.Context, p ListConsumerAuditEventsParams, options ...CallOptions) (AuditPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListConsumerAuditEvents(ctx, p, boundOptions(options)...)
}
func (r ConsumersResource) ListOperators(ctx context.Context, p ListConsumerOperatorsParams, options ...CallOptions) (AssignedOperatorList, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListConsumerOperators(ctx, p, boundOptions(options)...)
}
func (r ConsumersResource) List(ctx context.Context, p ListConsumersParams, options ...CallOptions) (ConsumerPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListConsumers(ctx, p, boundOptions(options)...)
}
func (r ConsumersResource) Iterate(ctx context.Context, p ListConsumersParams, options ...CallOptions) iter.Seq2[Consumer, error] {
	return func(yield func(Consumer, error) bool) {
		var offset int64
		if p.Offset != nil {
			offset = *p.Offset
		}
		for {
			p.Offset = &offset
			page, err := r.List(ctx, p, options...)
			if err == nil && (page.Offset != offset || offset < 0) {
				err = fmt.Errorf("invalid ukku page")
			}
			if err != nil {
				var empty Consumer
				yield(empty, err)
				return
			}
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
			offset += int64(len(page.Items))
			if len(page.Items) == 0 || offset >= page.TotalCount {
				return
			}
		}
	}
}
func (r ConsumersResource) RevokeAccess(ctx context.Context, p RevokeConsumerAccessParams, options ...CallOptions) error {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.RevokeConsumerAccess(ctx, p, boundOptions(options)...)
}
func (r ConsumersResource) Suspend(ctx context.Context, p SuspendConsumerParams, options ...CallOptions) (Consumer, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.SuspendConsumer(ctx, p, boundOptions(options)...)
}
func (r ConsumersResource) Update(ctx context.Context, p UpdateConsumerParams, options ...CallOptions) (Consumer, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.UpdateConsumer(ctx, p, boundOptions(options)...)
}

type ContractsResource struct{ scope OrganizationClient }

func (s OrganizationClient) Contracts() ContractsResource { return ContractsResource{s} }
func (r ContractsResource) Apply(ctx context.Context, p ApplyProductContractParams, options ...CallOptions) (ProductContractReview, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ApplyProductContract(ctx, p, boundOptions(options)...)
}
func (r ContractsResource) Dismiss(ctx context.Context, p DismissProductContractParams, options ...CallOptions) (ProductContractReview, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.DismissProductContract(ctx, p, boundOptions(options)...)
}
func (r ContractsResource) Get(ctx context.Context, p GetProductContractParams, options ...CallOptions) (ProductContractReview, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetProductContract(ctx, p, boundOptions(options)...)
}
func (r ContractsResource) ImportContract(ctx context.Context, p ImportProductContractParams, options ...CallOptions) (ProductContractReview, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ImportProductContract(ctx, p, boundOptions(options)...)
}
func (r ContractsResource) List(ctx context.Context, p ListProductContractsParams, options ...CallOptions) (ProductContractPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListProductContracts(ctx, p, boundOptions(options)...)
}
func (r ContractsResource) Preview(ctx context.Context, p PreviewProductContractParams, options ...CallOptions) (ProductContractReview, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.PreviewProductContract(ctx, p, boundOptions(options)...)
}

type DashboardResource struct{ scope OrganizationClient }

func (s OrganizationClient) Dashboard() DashboardResource { return DashboardResource{s} }
func (r DashboardResource) GetOverview(ctx context.Context, options ...CallOptions) (DashboardOverview, error) {
	var p GetDashboardOverviewParams
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetDashboardOverview(ctx, p, boundOptions(options)...)
}

type DeliveriesResource struct{ scope OrganizationClient }

func (s OrganizationClient) Deliveries() DeliveriesResource { return DeliveriesResource{s} }
func (r DeliveriesResource) List(ctx context.Context, p ListNotificationDeliveriesParams, options ...CallOptions) (NotificationDeliveryPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListNotificationDeliveries(ctx, p, boundOptions(options)...)
}
func (r DeliveriesResource) Iterate(ctx context.Context, p ListNotificationDeliveriesParams, options ...CallOptions) iter.Seq2[NotificationDelivery, error] {
	return func(yield func(NotificationDelivery, error) bool) {
		var offset int64
		if p.Offset != nil {
			offset = *p.Offset
		}
		for {
			p.Offset = &offset
			page, err := r.List(ctx, p, options...)
			if err == nil && (page.Offset != offset || offset < 0) {
				err = fmt.Errorf("invalid ukku page")
			}
			if err != nil {
				var empty NotificationDelivery
				yield(empty, err)
				return
			}
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
			offset += int64(len(page.Items))
			if len(page.Items) == 0 || offset >= page.TotalCount {
				return
			}
		}
	}
}

type DeploymentsResource struct{ scope OrganizationClient }

func (s OrganizationClient) Deployments() DeploymentsResource { return DeploymentsResource{s} }
func (r DeploymentsResource) ExportOfflineSnapshot(ctx context.Context, p ExportOfflineSnapshotParams, options ...CallOptions) (Snapshot, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ExportOfflineSnapshot(ctx, p, boundOptions(options)...)
}
func (r DeploymentsResource) GetKeyIssuanceOptions(ctx context.Context, p GetKeyIssuanceOptionsParams, options ...CallOptions) (KeyIssuanceOptions, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetKeyIssuanceOptions(ctx, p, boundOptions(options)...)
}
func (r DeploymentsResource) Get(ctx context.Context, p GetLicenseLineageParams, options ...CallOptions) (LicenseLineage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetLicenseLineage(ctx, p, boundOptions(options)...)
}
func (r DeploymentsResource) ListEnrollmentKeys(ctx context.Context, p ListEnrollmentKeysParams, options ...CallOptions) (EnrollmentKeyPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListEnrollmentKeys(ctx, p, boundOptions(options)...)
}
func (r DeploymentsResource) ListAuditEvents(ctx context.Context, p ListLicenseLineageAuditEventsParams, options ...CallOptions) (AuditPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListLicenseLineageAuditEvents(ctx, p, boundOptions(options)...)
}
func (r DeploymentsResource) List(ctx context.Context, p ListLicenseLineagesParams, options ...CallOptions) (LicenseLineagePage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListLicenseLineages(ctx, p, boundOptions(options)...)
}
func (r DeploymentsResource) Iterate(ctx context.Context, p ListLicenseLineagesParams, options ...CallOptions) iter.Seq2[LicenseLineage, error] {
	return func(yield func(LicenseLineage, error) bool) {
		var offset int64
		if p.Offset != nil {
			offset = *p.Offset
		}
		for {
			p.Offset = &offset
			page, err := r.List(ctx, p, options...)
			if err == nil && (page.Offset != offset || offset < 0) {
				err = fmt.Errorf("invalid ukku page")
			}
			if err != nil {
				var empty LicenseLineage
				yield(empty, err)
				return
			}
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
			offset += int64(len(page.Items))
			if len(page.Items) == 0 || offset >= page.TotalCount {
				return
			}
		}
	}
}
func (r DeploymentsResource) ListLicenseVersions(ctx context.Context, p ListLicenseVersionsParams, options ...CallOptions) (LicenseVersions, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListLicenseVersions(ctx, p, boundOptions(options)...)
}
func (r DeploymentsResource) ListOfflineSnapshots(ctx context.Context, p ListOfflineSnapshotsParams, options ...CallOptions) (OfflineSnapshotPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListOfflineSnapshots(ctx, p, boundOptions(options)...)
}
func (r DeploymentsResource) RotateEnrollmentKey(ctx context.Context, p RotateEnrollmentKeyParams, options ...CallOptions) (StagedLicense, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.RotateEnrollmentKey(ctx, p, boundOptions(options)...)
}

type DiagnosticsResource struct{ scope OrganizationClient }

func (s OrganizationClient) Diagnostics() DiagnosticsResource { return DiagnosticsResource{s} }
func (r DiagnosticsResource) SimulateAuthorization(ctx context.Context, p SimulateAuthorizationParams, options ...CallOptions) (AuthorizationSimulation, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.SimulateAuthorization(ctx, p, boundOptions(options)...)
}

type ExportsResource struct{ scope OrganizationClient }

func (s OrganizationClient) Exports() ExportsResource { return ExportsResource{s} }
func (r ExportsResource) Download(ctx context.Context, p DownloadOrganizationExportParams, options ...CallOptions) (OrganizationExportPart, error) {
	p.ID = r.scope.id
	return r.scope.client.DownloadOrganizationExport(ctx, p, boundOptions(options)...)
}
func (r ExportsResource) Get(ctx context.Context, p GetOrganizationExportParams, options ...CallOptions) (OrganizationExport, error) {
	p.ID = r.scope.id
	return r.scope.client.GetOrganizationExport(ctx, p, boundOptions(options)...)
}
func (r ExportsResource) List(ctx context.Context, options ...CallOptions) (OrganizationExportList, error) {
	var p ListOrganizationExportsParams
	p.ID = r.scope.id
	return r.scope.client.ListOrganizationExports(ctx, p, boundOptions(options)...)
}
func (r ExportsResource) Remove(ctx context.Context, p RemoveOrganizationExportParams, options ...CallOptions) error {
	p.ID = r.scope.id
	return r.scope.client.RemoveOrganizationExport(ctx, p, boundOptions(options)...)
}
func (r ExportsResource) Request(ctx context.Context, p RequestOrganizationExportParams, options ...CallOptions) (OrganizationExport, error) {
	p.ID = r.scope.id
	return r.scope.client.RequestOrganizationExport(ctx, p, boundOptions(options)...)
}

type IncidentsResource struct{ scope OrganizationClient }

func (s OrganizationClient) Incidents() IncidentsResource { return IncidentsResource{s} }
func (r IncidentsResource) Acknowledge(ctx context.Context, p AcknowledgeIncidentParams, options ...CallOptions) (Incident, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.AcknowledgeIncident(ctx, p, boundOptions(options)...)
}
func (r IncidentsResource) Create(ctx context.Context, p CreateIncidentParams, options ...CallOptions) (Incident, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.CreateIncident(ctx, p, boundOptions(options)...)
}
func (r IncidentsResource) Get(ctx context.Context, p GetIncidentParams, options ...CallOptions) (Incident, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetIncident(ctx, p, boundOptions(options)...)
}
func (r IncidentsResource) ListAuditEvents(ctx context.Context, p ListIncidentAuditEventsParams, options ...CallOptions) (AuditPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListIncidentAuditEvents(ctx, p, boundOptions(options)...)
}
func (r IncidentsResource) List(ctx context.Context, p ListIncidentsParams, options ...CallOptions) (IncidentPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListIncidents(ctx, p, boundOptions(options)...)
}
func (r IncidentsResource) Iterate(ctx context.Context, p ListIncidentsParams, options ...CallOptions) iter.Seq2[Incident, error] {
	return func(yield func(Incident, error) bool) {
		var offset int64
		if p.Offset != nil {
			offset = *p.Offset
		}
		for {
			p.Offset = &offset
			page, err := r.List(ctx, p, options...)
			if err == nil && (page.Offset != offset || offset < 0) {
				err = fmt.Errorf("invalid ukku page")
			}
			if err != nil {
				var empty Incident
				yield(empty, err)
				return
			}
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
			offset += int64(len(page.Items))
			if len(page.Items) == 0 || offset >= page.TotalCount {
				return
			}
		}
	}
}
func (r IncidentsResource) Resolve(ctx context.Context, p ResolveIncidentParams, options ...CallOptions) (Incident, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ResolveIncident(ctx, p, boundOptions(options)...)
}

type InstancesResource struct{ scope OrganizationClient }

func (s OrganizationClient) Instances() InstancesResource { return InstancesResource{s} }
func (r InstancesResource) List(ctx context.Context, p ListRuntimeInstancesParams, options ...CallOptions) (RuntimeInstancePage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListRuntimeInstances(ctx, p, boundOptions(options)...)
}
func (r InstancesResource) Revoke(ctx context.Context, id UUID, instanceID RuntimeInstanceID, change ReviewedChange, options ...CallOptions) (RuntimeInstance, error) {
	if change.revision == "" {
		var zero RuntimeInstance
		return zero, fmt.Errorf("missing ukku change revision")
	}
	p := RevokeRuntimeInstanceParams{ID: id, InstanceID: instanceID, IfMatch: change.revision, UkkuConfirm: change.confirmation, Body: change.audit}
	p.UkkuOrganization = r.scope.id
	return r.scope.client.RevokeRuntimeInstance(ctx, p, boundOptions(options)...)
}

type KeysResource struct{ scope OrganizationClient }

func (s OrganizationClient) Keys() KeysResource { return KeysResource{s} }
func (r KeysResource) Activate(ctx context.Context, p ActivateAPIKeyParams, options ...CallOptions) (APIKey, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ActivateAPIKey(ctx, p, boundOptions(options)...)
}
func (r KeysResource) CompleteRotation(ctx context.Context, p CompleteAPIKeyRotationParams, options ...CallOptions) (APIKey, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.CompleteAPIKeyRotation(ctx, p, boundOptions(options)...)
}
func (r KeysResource) Create(ctx context.Context, p CreateAPIKeyParams, options ...CallOptions) (IssuedAPIKey, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.CreateAPIKey(ctx, p, boundOptions(options)...)
}
func (r KeysResource) Expire(ctx context.Context, p ExpireAPIKeyParams, options ...CallOptions) (APIKey, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ExpireAPIKey(ctx, p, boundOptions(options)...)
}
func (r KeysResource) Get(ctx context.Context, p GetAPIKeyParams, options ...CallOptions) (APIKey, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetAPIKey(ctx, p, boundOptions(options)...)
}
func (r KeysResource) GetConfiguration(ctx context.Context, p GetAPIKeyConfigurationParams, options ...CallOptions) (ScopedConfiguration, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetAPIKeyConfiguration(ctx, p, boundOptions(options)...)
}
func (r KeysResource) GetEffectiveSettings(ctx context.Context, p GetAPIKeyEffectiveSettingsParams, options ...CallOptions) (KeyEffectiveConfiguration, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetAPIKeyEffectiveSettings(ctx, p, boundOptions(options)...)
}
func (r KeysResource) GetIntegrationContract(ctx context.Context, p GetAPIKeyIntegrationContractParams, options ...CallOptions) (KeyIntegrationContract, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetAPIKeyIntegrationContract(ctx, p, boundOptions(options)...)
}
func (r KeysResource) GetOverrides(ctx context.Context, p GetAPIKeyOverridesParams, options ...CallOptions) (ScopedConfiguration, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetAPIKeyOverrides(ctx, p, boundOptions(options)...)
}
func (r KeysResource) GetRotation(ctx context.Context, p GetAPIKeyRotationParams, options ...CallOptions) (KeyRotationReport, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetAPIKeyRotation(ctx, p, boundOptions(options)...)
}
func (r KeysResource) GetIPRestrictions(ctx context.Context, p GetIPRestrictionsParams, options ...CallOptions) (IPPolicy, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetIPRestrictions(ctx, p, boundOptions(options)...)
}
func (r KeysResource) ListAuditEvents(ctx context.Context, p ListAPIKeyAuditEventsParams, options ...CallOptions) (AuditPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListAPIKeyAuditEvents(ctx, p, boundOptions(options)...)
}
func (r KeysResource) List(ctx context.Context, p ListAPIKeysParams, options ...CallOptions) (APIKeyPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListAPIKeys(ctx, p, boundOptions(options)...)
}
func (r KeysResource) Iterate(ctx context.Context, p ListAPIKeysParams, options ...CallOptions) iter.Seq2[APIKey, error] {
	return func(yield func(APIKey, error) bool) {
		var offset int64
		if p.Offset != nil {
			offset = *p.Offset
		}
		for {
			p.Offset = &offset
			page, err := r.List(ctx, p, options...)
			if err == nil && (page.Offset != offset || offset < 0) {
				err = fmt.Errorf("invalid ukku page")
			}
			if err != nil {
				var empty APIKey
				yield(empty, err)
				return
			}
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
			offset += int64(len(page.Items))
			if len(page.Items) == 0 || offset >= page.TotalCount {
				return
			}
		}
	}
}
func (r KeysResource) ReplaceOverrides(ctx context.Context, p ReplaceAPIKeyOverridesParams, options ...CallOptions) (ScopedConfiguration, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ReplaceAPIKeyOverrides(ctx, p, boundOptions(options)...)
}
func (r KeysResource) ReplaceIPRestrictions(ctx context.Context, p ReplaceIPRestrictionsParams, options ...CallOptions) (IPPolicy, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ReplaceIPRestrictions(ctx, p, boundOptions(options)...)
}
func (r KeysResource) RevealConfigValue(ctx context.Context, p RevealAPIKeyConfigValueParams, options ...CallOptions) (ConfigurationEntry, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.RevealAPIKeyConfigValue(ctx, p, boundOptions(options)...)
}
func (r KeysResource) Revoke(ctx context.Context, p RevokeAPIKeyParams, options ...CallOptions) (APIKey, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.RevokeAPIKey(ctx, p, boundOptions(options)...)
}
func (r KeysResource) Rotate(ctx context.Context, p RotateAPIKeyParams, options ...CallOptions) (IssuedAPIKey, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.RotateAPIKey(ctx, p, boundOptions(options)...)
}
func (r KeysResource) Suspend(ctx context.Context, p SuspendAPIKeyParams, options ...CallOptions) (APIKey, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.SuspendAPIKey(ctx, p, boundOptions(options)...)
}
func (r KeysResource) Troubleshoot(ctx context.Context, p TroubleshootAPIKeyParams, options ...CallOptions) (TroubleshootingReport, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.TroubleshootAPIKey(ctx, p, boundOptions(options)...)
}
func (r KeysResource) Update(ctx context.Context, p UpdateAPIKeyParams, options ...CallOptions) (APIKey, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.UpdateAPIKey(ctx, p, boundOptions(options)...)
}

type LicensesResource struct{ scope OrganizationClient }

func (s OrganizationClient) Licenses() LicensesResource { return LicensesResource{s} }
func (r LicensesResource) Get(ctx context.Context, p GetLicenseParams, options ...CallOptions) (License, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetLicense(ctx, p, boundOptions(options)...)
}
func (r LicensesResource) GetConfiguration(ctx context.Context, p GetLicenseConfigurationParams, options ...CallOptions) (ScopedConfiguration, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetLicenseConfiguration(ctx, p, boundOptions(options)...)
}
func (r LicensesResource) GetOverrides(ctx context.Context, p GetLicenseOverridesParams, options ...CallOptions) (ScopedConfiguration, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetLicenseOverrides(ctx, p, boundOptions(options)...)
}
func (r LicensesResource) List(ctx context.Context, p ListLicensesParams, options ...CallOptions) (LicensePage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListLicenses(ctx, p, boundOptions(options)...)
}
func (r LicensesResource) Iterate(ctx context.Context, p ListLicensesParams, options ...CallOptions) iter.Seq2[License, error] {
	return func(yield func(License, error) bool) {
		var offset int64
		if p.Offset != nil {
			offset = *p.Offset
		}
		for {
			p.Offset = &offset
			page, err := r.List(ctx, p, options...)
			if err == nil && (page.Offset != offset || offset < 0) {
				err = fmt.Errorf("invalid ukku page")
			}
			if err != nil {
				var empty License
				yield(empty, err)
				return
			}
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
			offset += int64(len(page.Items))
			if len(page.Items) == 0 || offset >= page.TotalCount {
				return
			}
		}
	}
}
func (r LicensesResource) Renew(ctx context.Context, p RenewLicenseParams, options ...CallOptions) (StagedLicense, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.RenewLicense(ctx, p, boundOptions(options)...)
}
func (r LicensesResource) ReplaceOverrides(ctx context.Context, p ReplaceLicenseOverridesParams, options ...CallOptions) (ScopedConfiguration, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ReplaceLicenseOverrides(ctx, p, boundOptions(options)...)
}
func (r LicensesResource) RevealConfigValue(ctx context.Context, p RevealLicenseConfigValueParams, options ...CallOptions) (ConfigurationEntry, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.RevealLicenseConfigValue(ctx, p, boundOptions(options)...)
}
func (r LicensesResource) Revoke(ctx context.Context, id UUID, change ReviewedChange, options ...CallOptions) (LicenseLineage, error) {
	if change.revision == "" {
		var zero LicenseLineage
		return zero, fmt.Errorf("missing ukku change revision")
	}
	p := RevokeLicenseLineageParams{ID: id, IfMatch: change.revision, UkkuConfirm: change.confirmation, Body: change.audit}
	p.UkkuOrganization = r.scope.id
	return r.scope.client.RevokeLicenseLineage(ctx, p, boundOptions(options)...)
}
func (r LicensesResource) Create(ctx context.Context, p StageLicenseParams, options ...CallOptions) (StagedLicense, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.StageLicense(ctx, p, boundOptions(options)...)
}
func (r LicensesResource) Troubleshoot(ctx context.Context, p TroubleshootLicenseParams, options ...CallOptions) (TroubleshootingReport, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.TroubleshootLicense(ctx, p, boundOptions(options)...)
}

type MembersResource struct{ scope OrganizationClient }

func (s OrganizationClient) Members() MembersResource { return MembersResource{s} }
func (r MembersResource) List(ctx context.Context, options ...CallOptions) (OrganizationMembershipList, error) {
	var p ListOrganizationMembersParams
	p.ID = r.scope.id
	return r.scope.client.ListOrganizationMembers(ctx, p, boundOptions(options)...)
}

type OfflineResource struct{ scope OrganizationClient }

func (s OrganizationClient) Offline() OfflineResource { return OfflineResource{s} }
func (r OfflineResource) Export(ctx context.Context, p ExportOfflineStateOwnershipParams, options ...CallOptions) (OfflineOwnershipArtifact, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ExportOfflineStateOwnership(ctx, p, boundOptions(options)...)
}

type OperatorsResource struct{ scope OrganizationClient }

func (s OrganizationClient) Operators() OperatorsResource { return OperatorsResource{s} }
func (r OperatorsResource) ClearConsumerAccess(ctx context.Context, p ClearOperatorConsumerAccessParams, options ...CallOptions) error {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ClearOperatorConsumerAccess(ctx, p, boundOptions(options)...)
}
func (r OperatorsResource) ExportAuditEvents(ctx context.Context, p ExportOperatorAuditEventsParams, options ...CallOptions) (Download[AuditExport], error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ExportOperatorAuditEvents(ctx, p, boundOptions(options)...)
}
func (r OperatorsResource) Get(ctx context.Context, p GetOperatorParams, options ...CallOptions) (Operator, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetOperator(ctx, p, boundOptions(options)...)
}
func (r OperatorsResource) ListAuditEvents(ctx context.Context, p ListOperatorAuditEventsParams, options ...CallOptions) (AuditPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListOperatorAuditEvents(ctx, p, boundOptions(options)...)
}
func (r OperatorsResource) ListConsumers(ctx context.Context, p ListOperatorConsumersParams, options ...CallOptions) (OperatorConsumerPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListOperatorConsumers(ctx, p, boundOptions(options)...)
}
func (r OperatorsResource) List(ctx context.Context, p ListOperatorsParams, options ...CallOptions) (OperatorPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListOperators(ctx, p, boundOptions(options)...)
}
func (r OperatorsResource) Iterate(ctx context.Context, p ListOperatorsParams, options ...CallOptions) iter.Seq2[Operator, error] {
	return func(yield func(Operator, error) bool) {
		var offset int64
		if p.Offset != nil {
			offset = *p.Offset
		}
		for {
			p.Offset = &offset
			page, err := r.List(ctx, p, options...)
			if err == nil && (page.Offset != offset || offset < 0) {
				err = fmt.Errorf("invalid ukku page")
			}
			if err != nil {
				var empty Operator
				yield(empty, err)
				return
			}
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
			offset += int64(len(page.Items))
			if len(page.Items) == 0 || offset >= page.TotalCount {
				return
			}
		}
	}
}

type ProductsResource struct{ scope OrganizationClient }

func (s OrganizationClient) Products() ProductsResource { return ProductsResource{s} }
func (r ProductsResource) Create(ctx context.Context, p CreateProductParams, options ...CallOptions) (Product, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.CreateProduct(ctx, p, boundOptions(options)...)
}
func (r ProductsResource) Delete(ctx context.Context, p DeleteProductParams, options ...CallOptions) error {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.DeleteProduct(ctx, p, boundOptions(options)...)
}
func (r ProductsResource) Get(ctx context.Context, p GetProductParams, options ...CallOptions) (Product, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetProduct(ctx, p, boundOptions(options)...)
}
func (r ProductsResource) GetConfiguration(ctx context.Context, p GetProductConfigurationParams, options ...CallOptions) (ProductConfiguration, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.GetProductConfiguration(ctx, p, boundOptions(options)...)
}
func (r ProductsResource) ListAuditEvents(ctx context.Context, p ListProductAuditEventsParams, options ...CallOptions) (AuditPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListProductAuditEvents(ctx, p, boundOptions(options)...)
}
func (r ProductsResource) List(ctx context.Context, p ListProductsParams, options ...CallOptions) (ProductPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListProducts(ctx, p, boundOptions(options)...)
}
func (r ProductsResource) Iterate(ctx context.Context, p ListProductsParams, options ...CallOptions) iter.Seq2[Product, error] {
	return func(yield func(Product, error) bool) {
		var offset int64
		if p.Offset != nil {
			offset = *p.Offset
		}
		for {
			p.Offset = &offset
			page, err := r.List(ctx, p, options...)
			if err == nil && (page.Offset != offset || offset < 0) {
				err = fmt.Errorf("invalid ukku page")
			}
			if err != nil {
				var empty Product
				yield(empty, err)
				return
			}
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
			offset += int64(len(page.Items))
			if len(page.Items) == 0 || offset >= page.TotalCount {
				return
			}
		}
	}
}
func (r ProductsResource) ReplaceConfiguration(ctx context.Context, p ReplaceProductConfigurationParams, options ...CallOptions) (ProductConfiguration, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ReplaceProductConfiguration(ctx, p, boundOptions(options)...)
}
func (r ProductsResource) RevealConfigValue(ctx context.Context, p RevealProductConfigValueParams, options ...CallOptions) (ConfigurationEntry, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.RevealProductConfigValue(ctx, p, boundOptions(options)...)
}
func (r ProductsResource) Update(ctx context.Context, p UpdateProductParams, options ...CallOptions) (Product, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.UpdateProduct(ctx, p, boundOptions(options)...)
}

type RateLimitsResource struct{ scope OrganizationClient }

func (s OrganizationClient) RateLimits() RateLimitsResource { return RateLimitsResource{s} }
func (r RateLimitsResource) Delete(ctx context.Context, p DeleteRateLimitPolicyParams, options ...CallOptions) error {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.DeleteRateLimitPolicy(ctx, p, boundOptions(options)...)
}
func (r RateLimitsResource) List(ctx context.Context, p ListRateLimitPoliciesParams, options ...CallOptions) (RatePolicyPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListRateLimitPolicies(ctx, p, boundOptions(options)...)
}
func (r RateLimitsResource) Iterate(ctx context.Context, p ListRateLimitPoliciesParams, options ...CallOptions) iter.Seq2[RatePolicy, error] {
	return func(yield func(RatePolicy, error) bool) {
		var offset int64
		if p.Offset != nil {
			offset = *p.Offset
		}
		for {
			p.Offset = &offset
			page, err := r.List(ctx, p, options...)
			if err == nil && (page.Offset != offset || offset < 0) {
				err = fmt.Errorf("invalid ukku page")
			}
			if err != nil {
				var empty RatePolicy
				yield(empty, err)
				return
			}
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
			offset += int64(len(page.Items))
			if len(page.Items) == 0 || offset >= page.TotalCount {
				return
			}
		}
	}
}
func (r RateLimitsResource) Upsert(ctx context.Context, p UpsertRateLimitPolicyParams, options ...CallOptions) (RatePolicy, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.UpsertRateLimitPolicy(ctx, p, boundOptions(options)...)
}

type RulesResource struct{ scope OrganizationClient }

func (s OrganizationClient) Rules() RulesResource { return RulesResource{s} }
func (r RulesResource) Create(ctx context.Context, p CreateNotificationRuleParams, options ...CallOptions) (NotificationRule, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.CreateNotificationRule(ctx, p, boundOptions(options)...)
}
func (r RulesResource) Delete(ctx context.Context, p DeleteNotificationRuleParams, options ...CallOptions) error {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.DeleteNotificationRule(ctx, p, boundOptions(options)...)
}
func (r RulesResource) List(ctx context.Context, p ListNotificationRulesParams, options ...CallOptions) (NotificationRulePage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListNotificationRules(ctx, p, boundOptions(options)...)
}
func (r RulesResource) Iterate(ctx context.Context, p ListNotificationRulesParams, options ...CallOptions) iter.Seq2[NotificationRule, error] {
	return func(yield func(NotificationRule, error) bool) {
		var offset int64
		if p.Offset != nil {
			offset = *p.Offset
		}
		for {
			p.Offset = &offset
			page, err := r.List(ctx, p, options...)
			if err == nil && (page.Offset != offset || offset < 0) {
				err = fmt.Errorf("invalid ukku page")
			}
			if err != nil {
				var empty NotificationRule
				yield(empty, err)
				return
			}
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
			offset += int64(len(page.Items))
			if len(page.Items) == 0 || offset >= page.TotalCount {
				return
			}
		}
	}
}
func (r RulesResource) Update(ctx context.Context, p UpdateNotificationRuleParams, options ...CallOptions) (NotificationRule, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.UpdateNotificationRule(ctx, p, boundOptions(options)...)
}

type SettingsResource struct{ scope OrganizationClient }

func (s OrganizationClient) Settings() SettingsResource { return SettingsResource{s} }
func (r SettingsResource) ChangeLifecycle(ctx context.Context, p ChangeOrganizationLifecycleParams, options ...CallOptions) (Organization, error) {
	p.ID = r.scope.id
	return r.scope.client.ChangeOrganizationLifecycle(ctx, p, boundOptions(options)...)
}
func (r SettingsResource) ChangeMember(ctx context.Context, p ChangeOrganizationMemberParams, options ...CallOptions) (OrganizationMembership, error) {
	p.ID = r.scope.id
	return r.scope.client.ChangeOrganizationMember(ctx, p, boundOptions(options)...)
}
func (r SettingsResource) ChangeMigration(ctx context.Context, p ChangeOrganizationMigrationParams, options ...CallOptions) (OrganizationMigration, error) {
	p.ID = r.scope.id
	return r.scope.client.ChangeOrganizationMigration(ctx, p, boundOptions(options)...)
}
func (r SettingsResource) Get(ctx context.Context, options ...CallOptions) (Organization, error) {
	var p GetOrganizationParams
	p.ID = r.scope.id
	return r.scope.client.GetOrganization(ctx, p, boundOptions(options)...)
}
func (r SettingsResource) GetMigration(ctx context.Context, options ...CallOptions) (OrganizationMigration, error) {
	var p GetOrganizationMigrationParams
	p.ID = r.scope.id
	return r.scope.client.GetOrganizationMigration(ctx, p, boundOptions(options)...)
}
func (r SettingsResource) InviteMember(ctx context.Context, p InviteOrganizationMemberParams, options ...CallOptions) (OrganizationInvitation, error) {
	p.ID = r.scope.id
	return r.scope.client.InviteOrganizationMember(ctx, p, boundOptions(options)...)
}
func (r SettingsResource) IssueServiceCredential(ctx context.Context, p IssueOrganizationServiceCredentialParams, options ...CallOptions) (OrganizationServiceCredential, error) {
	p.ID = r.scope.id
	return r.scope.client.IssueOrganizationServiceCredential(ctx, p, boundOptions(options)...)
}
func (r SettingsResource) ListBillingPeriods(ctx context.Context, options ...CallOptions) (BillingPeriodList, error) {
	var p ListOrganizationBillingPeriodsParams
	p.ID = r.scope.id
	return r.scope.client.ListOrganizationBillingPeriods(ctx, p, boundOptions(options)...)
}
func (r SettingsResource) ListInvitations(ctx context.Context, options ...CallOptions) (OrganizationInvitationList, error) {
	var p ListOrganizationInvitationsParams
	p.ID = r.scope.id
	return r.scope.client.ListOrganizationInvitations(ctx, p, boundOptions(options)...)
}
func (r SettingsResource) ListServiceCredentials(ctx context.Context, options ...CallOptions) (OrganizationServiceCredentialList, error) {
	var p ListOrganizationServiceCredentialsParams
	p.ID = r.scope.id
	return r.scope.client.ListOrganizationServiceCredentials(ctx, p, boundOptions(options)...)
}
func (r SettingsResource) RevokeInvitation(ctx context.Context, p RevokeOrganizationInvitationParams, options ...CallOptions) error {
	p.ID = r.scope.id
	return r.scope.client.RevokeOrganizationInvitation(ctx, p, boundOptions(options)...)
}
func (r SettingsResource) RevokeServiceCredential(ctx context.Context, p RevokeOrganizationServiceCredentialParams, options ...CallOptions) error {
	p.ID = r.scope.id
	return r.scope.client.RevokeOrganizationServiceCredential(ctx, p, boundOptions(options)...)
}
func (r SettingsResource) TransferOwnership(ctx context.Context, p TransferOrganizationOwnershipParams, options ...CallOptions) error {
	p.ID = r.scope.id
	return r.scope.client.TransferOrganizationOwnership(ctx, p, boundOptions(options)...)
}
func (r SettingsResource) Update(ctx context.Context, p UpdateOrganizationParams, options ...CallOptions) (Organization, error) {
	p.ID = r.scope.id
	return r.scope.client.UpdateOrganization(ctx, p, boundOptions(options)...)
}

type SignalsResource struct{ scope OrganizationClient }

func (s OrganizationClient) Signals() SignalsResource { return SignalsResource{s} }
func (r SignalsResource) List(ctx context.Context, p ListOperationalSignalsParams, options ...CallOptions) (SignalPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListOperationalSignals(ctx, p, boundOptions(options)...)
}
func (r SignalsResource) Iterate(ctx context.Context, p ListOperationalSignalsParams, options ...CallOptions) iter.Seq2[OperationalSignal, error] {
	return func(yield func(OperationalSignal, error) bool) {
		var offset int64
		if p.Offset != nil {
			offset = *p.Offset
		}
		for {
			p.Offset = &offset
			page, err := r.List(ctx, p, options...)
			if err == nil && (page.Offset != offset || offset < 0) {
				err = fmt.Errorf("invalid ukku page")
			}
			if err != nil {
				var empty OperationalSignal
				yield(empty, err)
				return
			}
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
			offset += int64(len(page.Items))
			if len(page.Items) == 0 || offset >= page.TotalCount {
				return
			}
		}
	}
}

type UsageResource struct{ scope OrganizationClient }

func (s OrganizationClient) Usage() UsageResource { return UsageResource{s} }
func (r UsageResource) Export(ctx context.Context, p ExportUsageAggregatesParams, options ...CallOptions) (Download[UsageAggregateExport], error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ExportUsageAggregates(ctx, p, boundOptions(options)...)
}
func (r UsageResource) Get(ctx context.Context, p GetOrganizationUsageParams, options ...CallOptions) (OrganizationUsage, error) {
	p.ID = r.scope.id
	return r.scope.client.GetOrganizationUsage(ctx, p, boundOptions(options)...)
}
func (r UsageResource) List(ctx context.Context, p ListUsageAggregatesParams, options ...CallOptions) (UsageAggregatePage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListUsageAggregates(ctx, p, boundOptions(options)...)
}
func (r UsageResource) Iterate(ctx context.Context, p ListUsageAggregatesParams, options ...CallOptions) iter.Seq2[UsageAggregate, error] {
	return func(yield func(UsageAggregate, error) bool) {
		var offset int64
		if p.Offset != nil {
			offset = *p.Offset
		}
		for {
			p.Offset = &offset
			page, err := r.List(ctx, p, options...)
			if err == nil && (page.Offset != offset || offset < 0) {
				err = fmt.Errorf("invalid ukku page")
			}
			if err != nil {
				var empty UsageAggregate
				yield(empty, err)
				return
			}
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
			offset += int64(len(page.Items))
			if len(page.Items) == 0 || offset >= page.TotalCount {
				return
			}
		}
	}
}

type UsageLimitsResource struct{ scope OrganizationClient }

func (s OrganizationClient) UsageLimits() UsageLimitsResource { return UsageLimitsResource{s} }
func (r UsageLimitsResource) Delete(ctx context.Context, id UUID, change ReviewedChange, options ...CallOptions) error {
	if change.revision == "" {
		return fmt.Errorf("missing ukku change revision")
	}
	p := DeleteUsageLimitPolicyParams{ID: id, IfMatch: change.revision, UkkuConfirm: change.confirmation, Body: change.audit}
	p.UkkuOrganization = r.scope.id
	return r.scope.client.DeleteUsageLimitPolicy(ctx, p, boundOptions(options)...)
}
func (r UsageLimitsResource) List(ctx context.Context, p ListUsageLimitPoliciesParams, options ...CallOptions) (UsagePolicyPage, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.ListUsageLimitPolicies(ctx, p, boundOptions(options)...)
}
func (r UsageLimitsResource) Iterate(ctx context.Context, p ListUsageLimitPoliciesParams, options ...CallOptions) iter.Seq2[UsagePolicy, error] {
	return func(yield func(UsagePolicy, error) bool) {
		var offset int64
		if p.Offset != nil {
			offset = *p.Offset
		}
		for {
			p.Offset = &offset
			page, err := r.List(ctx, p, options...)
			if err == nil && (page.Offset != offset || offset < 0) {
				err = fmt.Errorf("invalid ukku page")
			}
			if err != nil {
				var empty UsagePolicy
				yield(empty, err)
				return
			}
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
			offset += int64(len(page.Items))
			if len(page.Items) == 0 || offset >= page.TotalCount {
				return
			}
		}
	}
}
func (r UsageLimitsResource) Upsert(ctx context.Context, p UpsertUsageLimitPolicyParams, options ...CallOptions) (UsagePolicy, error) {
	p.UkkuOrganization = r.scope.id
	return r.scope.client.UpsertUsageLimitPolicy(ctx, p, boundOptions(options)...)
}

type AccountResource struct{ client *Client }

func (c *Client) Account() AccountResource { return AccountResource{c} }
func (r AccountResource) ReadCurrentOperator(ctx context.Context, options ...CallOptions) (CurrentOperator, error) {
	return r.client.ReadCurrentOperator(ctx, boundOptions(options)...)
}
func (r AccountResource) RecordDashboardSession(ctx context.Context, p RecordDashboardSessionParams, options ...CallOptions) error {
	return r.client.RecordDashboardSession(ctx, p, boundOptions(options)...)
}

type AuthResource struct{ client *Client }

func (c *Client) Auth() AuthResource { return AuthResource{c} }
func (r AuthResource) BeginPasskeyLogin(ctx context.Context, options ...CallOptions) (PasskeyOptions, error) {
	return r.client.BeginPasskeyLogin(ctx, boundOptions(options)...)
}
func (r AuthResource) BeginPasskeyRegistration(ctx context.Context, options ...CallOptions) (PasskeyOptions, error) {
	return r.client.BeginPasskeyRegistration(ctx, boundOptions(options)...)
}
func (r AuthResource) BeginPasskeyVerification(ctx context.Context, options ...CallOptions) (PasskeyOptions, error) {
	return r.client.BeginPasskeyVerification(ctx, boundOptions(options)...)
}
func (r AuthResource) FinishPasskeyLogin(ctx context.Context, p FinishPasskeyLoginParams, options ...CallOptions) (BrowserOperatorSession, error) {
	return r.client.FinishPasskeyLogin(ctx, p, boundOptions(options)...)
}
func (r AuthResource) FinishPasskeyVerification(ctx context.Context, p FinishPasskeyVerificationParams, options ...CallOptions) (FinishPasskeyVerificationResult, error) {
	return r.client.FinishPasskeyVerification(ctx, p, boundOptions(options)...)
}
func (r AuthResource) ListPasskeys(ctx context.Context, options ...CallOptions) (PasskeyList, error) {
	return r.client.ListPasskeys(ctx, boundOptions(options)...)
}
func (r AuthResource) LoginOperator(ctx context.Context, p LoginOperatorParams, options ...CallOptions) (LoginOperatorResult, error) {
	return r.client.LoginOperator(ctx, p, boundOptions(options)...)
}
func (r AuthResource) LogoutOperator(ctx context.Context, options ...CallOptions) error {
	return r.client.LogoutOperator(ctx, boundOptions(options)...)
}
func (r AuthResource) RegisterPasskey(ctx context.Context, p RegisterPasskeyParams, options ...CallOptions) error {
	return r.client.RegisterPasskey(ctx, p, boundOptions(options)...)
}
func (r AuthResource) RemovePasskey(ctx context.Context, p RemovePasskeyParams, options ...CallOptions) error {
	return r.client.RemovePasskey(ctx, p, boundOptions(options)...)
}

type InvitationsResource struct{ client *Client }

func (c *Client) Invitations() InvitationsResource { return InvitationsResource{c} }
func (r InvitationsResource) Accept(ctx context.Context, p AcceptOrganizationInvitationParams, options ...CallOptions) (Organization, error) {
	return r.client.AcceptOrganizationInvitation(ctx, p, boundOptions(options)...)
}
func (r InvitationsResource) RegisterInvitedOperator(ctx context.Context, p RegisterInvitedOperatorParams, options ...CallOptions) (Organization, error) {
	return r.client.RegisterInvitedOperator(ctx, p, boundOptions(options)...)
}

type OrganizationsResource struct{ client *Client }

func (c *Client) Organizations() OrganizationsResource { return OrganizationsResource{c} }
func (r OrganizationsResource) Create(ctx context.Context, p CreateOrganizationParams, options ...CallOptions) (Organization, error) {
	return r.client.CreateOrganization(ctx, p, boundOptions(options)...)
}
func (r OrganizationsResource) List(ctx context.Context, options ...CallOptions) (OrganizationList, error) {
	return r.client.ListOrganizations(ctx, boundOptions(options)...)
}
