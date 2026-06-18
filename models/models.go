package models

import "time"

type DeviceType string

const (
	DeviceTypeSensor   DeviceType = "sensor"
	DeviceTypeMotor    DeviceType = "motor"
	DeviceTypeSwitch   DeviceType = "switch"
	DeviceTypeTerminal DeviceType = "terminal"
)

type SeverityLevel string

const (
	SeverityLow    SeverityLevel = "low"
	SeverityMedium SeverityLevel = "medium"
	SeverityHigh   SeverityLevel = "high"
	SeverityCritical SeverityLevel = "critical"
)

type AlertStatus string

const (
	AlertStatusPending   AlertStatus = "pending"
	AlertStatusConfirmed AlertStatus = "confirmed"
	AlertStatusClosed    AlertStatus = "closed"
)

type InspectionStatus string

const (
	InspectionPending  InspectionStatus = "pending"
	InspectionPassed   InspectionStatus = "passed"
	InspectionFailed   InspectionStatus = "failed"
	InspectionTimeout  InspectionStatus = "timeout"
)

type Device struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	DeviceType  DeviceType `json:"device_type"`
	Location    string     `json:"location"`
	Description string     `json:"description"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type InspectionPlan struct {
	ID           int64     `json:"id"`
	DeviceID     int64     `json:"device_id"`
	DeviceName   string    `json:"device_name,omitempty"`
	MetricName   string    `json:"metric_name"`
	MetricUnit   string    `json:"metric_unit"`
	IntervalSec  int64     `json:"interval_sec"`
	ThresholdMin *float64  `json:"threshold_min,omitempty"`
	ThresholdMax *float64  `json:"threshold_max,omitempty"`
	Enabled      bool      `json:"enabled"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	LastCheckAt  *time.Time `json:"last_check_at,omitempty"`
}

type InspectionRecord struct {
	ID            int64            `json:"id"`
	PlanID        int64            `json:"plan_id"`
	DeviceID      int64            `json:"device_id"`
	DeviceName    string           `json:"device_name,omitempty"`
	MetricName    string           `json:"metric_name"`
	MetricUnit    string           `json:"metric_unit"`
	RawValue      float64          `json:"raw_value"`
	Decision      InspectionStatus `json:"decision"`
	Note          string           `json:"note"`
	Operator      string           `json:"operator"`
	ReportedAt    time.Time        `json:"reported_at"`
	CreatedAt     time.Time        `json:"created_at"`
}

type AlertRule struct {
	ID          int64         `json:"id"`
	DeviceType  DeviceType    `json:"device_type"`
	Severity    SeverityLevel `json:"severity"`
	TriggerType string        `json:"trigger_type"`
	Message     string        `json:"message"`
	Enabled     bool          `json:"enabled"`
	CreatedAt   time.Time     `json:"created_at"`
}

type Alert struct {
	ID             int64         `json:"id"`
	DeviceID       int64         `json:"device_id"`
	DeviceName     string        `json:"device_name,omitempty"`
	DeviceType     DeviceType    `json:"device_type"`
	PlanID         *int64        `json:"plan_id,omitempty"`
	RecordID       *int64        `json:"record_id,omitempty"`
	Severity       SeverityLevel `json:"severity"`
	AlertType      string        `json:"alert_type"`
	Message        string        `json:"message"`
	Status         AlertStatus   `json:"status"`
	RawValue       *float64      `json:"raw_value,omitempty"`
	ConfirmedBy    *string       `json:"confirmed_by,omitempty"`
	ConfirmedAt    *time.Time    `json:"confirmed_at,omitempty"`
	ClosedBy       *string       `json:"closed_by,omitempty"`
	ClosedAt       *time.Time    `json:"closed_at,omitempty"`
	CloseNote      string        `json:"close_note"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

type InspectionFilter struct {
	StartDate    *time.Time        `json:"start_date,omitempty"`
	EndDate      *time.Time        `json:"end_date,omitempty"`
	Status       *InspectionStatus `json:"status,omitempty"`
	DeviceID     *int64            `json:"device_id,omitempty"`
	DeviceType   *DeviceType       `json:"device_type,omitempty"`
}

type AlertFilter struct {
	StartDate    *time.Time      `json:"start_date,omitempty"`
	EndDate      *time.Time      `json:"end_date,omitempty"`
	Status       *AlertStatus    `json:"status,omitempty"`
	Severity     *SeverityLevel  `json:"severity,omitempty"`
	DeviceID     *int64          `json:"device_id,omitempty"`
	DeviceType   *DeviceType     `json:"device_type,omitempty"`
}

type ReportSummary struct {
	FilterDescription string    `json:"filter_description"`
	GeneratedAt       time.Time `json:"generated_at"`
	TotalRecords      int       `json:"total_records"`
	PassedCount       int       `json:"passed_count"`
	FailedCount       int       `json:"failed_count"`
	TimeoutCount      int       `json:"timeout_count"`
	PendingCount      int       `json:"pending_count"`
	TotalAlerts       int       `json:"total_alerts"`
	OpenAlerts        int       `json:"open_alerts"`
}
