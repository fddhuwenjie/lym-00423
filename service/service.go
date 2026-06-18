package service

import (
	"encoding/csv"
	"fmt"
	"io"
	"inspection-center/database"
	"inspection-center/models"
	"strconv"
	"strings"
	"time"
)

type Service struct {
	db *database.DB
}

func NewService(db *database.DB) *Service {
	return &Service{db: db}
}

func (s *Service) CreateDevice(d *models.Device) error {
	return s.db.CreateDevice(d)
}

func (s *Service) GetDevice(id int64) (*models.Device, error) {
	return s.db.GetDevice(id)
}

func (s *Service) ListDevices(deviceType *models.DeviceType) ([]*models.Device, error) {
	return s.db.ListDevices(deviceType)
}

func (s *Service) UpdateDevice(d *models.Device) error {
	return s.db.UpdateDevice(d)
}

func (s *Service) DeleteDevice(id int64) error {
	return s.db.DeleteDevice(id)
}

func (s *Service) CreatePlan(p *models.InspectionPlan) error {
	return s.db.CreatePlan(p)
}

func (s *Service) GetPlan(id int64) (*models.InspectionPlan, error) {
	return s.db.GetPlan(id)
}

func (s *Service) ListPlans(deviceID *int64) ([]*models.InspectionPlan, error) {
	return s.db.ListPlans(deviceID)
}

func (s *Service) ListAlertRules() ([]*models.AlertRule, error) {
	return s.db.ListAlertRules()
}

func (s *Service) ReportInspection(planID int64, rawValue float64, operator, note string, reportedAt time.Time) (*models.InspectionRecord, *models.Alert, error) {
	plan, err := s.db.GetPlan(planID)
	if err != nil {
		return nil, nil, fmt.Errorf("get plan: %w", err)
	}
	if plan == nil {
		return nil, nil, fmt.Errorf("plan not found")
	}
	device, err := s.db.GetDevice(plan.DeviceID)
	if err != nil {
		return nil, nil, fmt.Errorf("get device: %w", err)
	}
	if device == nil {
		return nil, nil, fmt.Errorf("device not found")
	}
	decision := s.evaluateDecision(plan, rawValue)
	record := &models.InspectionRecord{
		PlanID:     planID,
		DeviceID:   plan.DeviceID,
		MetricName: plan.MetricName,
		MetricUnit: plan.MetricUnit,
		RawValue:   rawValue,
		Decision:   decision,
		Note:       note,
		Operator:   operator,
		ReportedAt: reportedAt,
	}
	if err := s.db.CreateRecord(record); err != nil {
		return nil, nil, fmt.Errorf("create record: %w", err)
	}
	now := time.Now()
	if err := s.db.UpdatePlanLastCheck(planID, now); err != nil {
		return nil, nil, fmt.Errorf("update plan: %w", err)
	}
	var alert *models.Alert
	if decision == models.InspectionFailed {
		alert, err = s.createThresholdAlert(device, plan, record)
		if err != nil {
			return record, nil, fmt.Errorf("create alert: %w", err)
		}
	}
	return record, alert, nil
}

func (s *Service) evaluateDecision(plan *models.InspectionPlan, rawValue float64) models.InspectionStatus {
	if plan.ThresholdMin != nil && rawValue < *plan.ThresholdMin {
		return models.InspectionFailed
	}
	if plan.ThresholdMax != nil && rawValue > *plan.ThresholdMax {
		return models.InspectionFailed
	}
	return models.InspectionPassed
}

func (s *Service) createThresholdAlert(device *models.Device, plan *models.InspectionPlan, record *models.InspectionRecord) (*models.Alert, error) {
	rule, err := s.db.GetAlertRule(device.DeviceType, "threshold")
	if err != nil {
		return nil, err
	}
	severity := models.SeverityHigh
	message := fmt.Sprintf("巡检指标 %s=%.2f%s 超出阈值", plan.MetricName, record.RawValue, plan.MetricUnit)
	if rule != nil {
		severity = rule.Severity
		if rule.Message != "" {
			message = fmt.Sprintf("%s: %s=%.2f%s", rule.Message, plan.MetricName, record.RawValue, plan.MetricUnit)
		}
	}
	if plan.ThresholdMin != nil {
		message += fmt.Sprintf(" (最小值=%.2f)", *plan.ThresholdMin)
	}
	if plan.ThresholdMax != nil {
		message += fmt.Sprintf(" (最大值=%.2f)", *plan.ThresholdMax)
	}
	alert := &models.Alert{
		DeviceID:   device.ID,
		DeviceType: device.DeviceType,
		PlanID:     &plan.ID,
		RecordID:   &record.ID,
		Severity:   severity,
		AlertType:  "threshold",
		Message:    message,
		Status:     models.AlertStatusPending,
		RawValue:   &record.RawValue,
	}
	if err := s.db.CreateAlert(alert); err != nil {
		return nil, err
	}
	alert.DeviceName = device.Name
	return alert, nil
}

func (s *Service) CheckTimeouts(now time.Time) ([]*models.Alert, error) {
	plans, err := s.db.GetPlansNeedingCheck(now)
	if err != nil {
		return nil, err
	}
	var alerts []*models.Alert
	for _, plan := range plans {
		exists, err := s.db.HasActiveTimeoutAlert(plan.DeviceID, plan.ID)
		if err != nil {
			return nil, err
		}
		if exists {
			continue
		}
		device, err := s.db.GetDevice(plan.DeviceID)
		if err != nil || device == nil {
			continue
		}
		rule, _ := s.db.GetAlertRule(device.DeviceType, "timeout")
		severity := models.SeverityMedium
		message := fmt.Sprintf("设备 [%s] 巡检指标 [%s] 超时未检", device.Name, plan.MetricName)
		if rule != nil {
			severity = rule.Severity
			if rule.Message != "" {
				message = fmt.Sprintf("%s: 设备 [%s] 指标 [%s] 超时 %d 秒", rule.Message, device.Name, plan.MetricName, plan.IntervalSec)
			}
		}
		alert := &models.Alert{
			DeviceID:   device.ID,
			DeviceType: device.DeviceType,
			PlanID:     &plan.ID,
			Severity:   severity,
			AlertType:  "timeout",
			Message:    message,
			Status:     models.AlertStatusPending,
		}
		if err := s.db.CreateAlert(alert); err != nil {
			return nil, err
		}
		alert.DeviceName = device.Name
		alerts = append(alerts, alert)
	}
	return alerts, nil
}

func (s *Service) GetAlert(id int64) (*models.Alert, error) {
	return s.db.GetAlert(id)
}

func (s *Service) ListAlerts(filter models.AlertFilter) ([]*models.Alert, error) {
	return s.db.ListAlerts(filter)
}

func (s *Service) ConfirmAlert(id int64, operator string) (*models.Alert, error) {
	if err := s.db.ConfirmAlert(id, operator); err != nil {
		return nil, err
	}
	return s.db.GetAlert(id)
}

func (s *Service) CloseAlert(id int64, operator, note string) (*models.Alert, error) {
	if err := s.db.CloseAlert(id, operator, note); err != nil {
		return nil, err
	}
	return s.db.GetAlert(id)
}

func (s *Service) ListRecords(filter models.InspectionFilter) ([]*models.InspectionRecord, error) {
	return s.db.ListRecords(filter)
}

func (s *Service) DescribeFilter(filter models.InspectionFilter) string {
	var parts []string
	if filter.StartDate != nil {
		parts = append(parts, fmt.Sprintf("开始日期=%s", filter.StartDate.Format("2006-01-02")))
	}
	if filter.EndDate != nil {
		parts = append(parts, fmt.Sprintf("结束日期=%s", filter.EndDate.Format("2006-01-02")))
	}
	if filter.Status != nil {
		parts = append(parts, fmt.Sprintf("状态=%s", *filter.Status))
	}
	if filter.DeviceID != nil {
		parts = append(parts, fmt.Sprintf("设备ID=%d", *filter.DeviceID))
	}
	if filter.DeviceType != nil {
		parts = append(parts, fmt.Sprintf("设备类型=%s", *filter.DeviceType))
	}
	if len(parts) == 0 {
		return "全部数据"
	}
	return strings.Join(parts, ", ")
}

func (s *Service) BuildReportSummary(filter models.InspectionFilter, records []*models.InspectionRecord, alerts []*models.Alert) models.ReportSummary {
	summary := models.ReportSummary{
		FilterDescription: s.DescribeFilter(filter),
		GeneratedAt:       time.Now(),
		TotalRecords:      len(records),
	}
	for _, r := range records {
		switch r.Decision {
		case models.InspectionPassed:
			summary.PassedCount++
		case models.InspectionFailed:
			summary.FailedCount++
		case models.InspectionTimeout:
			summary.TimeoutCount++
		case models.InspectionPending:
			summary.PendingCount++
		}
	}
	summary.TotalAlerts = len(alerts)
	for _, a := range alerts {
		if a.Status != models.AlertStatusClosed {
			summary.OpenAlerts++
		}
	}
	return summary
}

func (s *Service) ExportReportCSV(w io.Writer, filter models.InspectionFilter) error {
	records, err := s.db.ListRecords(filter)
	if err != nil {
		return err
	}
	alertFilter := models.AlertFilter{
		StartDate:  filter.StartDate,
		EndDate:    filter.EndDate,
		DeviceID:   filter.DeviceID,
		DeviceType: filter.DeviceType,
	}
	alerts, err := s.db.ListAlerts(alertFilter)
	if err != nil {
		return err
	}
	summary := s.BuildReportSummary(filter, records, alerts)
	cw := csv.NewWriter(w)
	defer cw.Flush()
	_ = cw.Write([]string{"# 设备巡检报表"})
	_ = cw.Write([]string{"生成时间", summary.GeneratedAt.Format(time.RFC3339)})
	_ = cw.Write([]string{"筛选条件", summary.FilterDescription})
	_ = cw.Write([]string{"巡检总数", strconv.Itoa(summary.TotalRecords)})
	_ = cw.Write([]string{"通过数", strconv.Itoa(summary.PassedCount)})
	_ = cw.Write([]string{"未通过数", strconv.Itoa(summary.FailedCount)})
	_ = cw.Write([]string{"超时数", strconv.Itoa(summary.TimeoutCount)})
	_ = cw.Write([]string{"告警总数", strconv.Itoa(summary.TotalAlerts)})
	_ = cw.Write([]string{"未关闭告警", strconv.Itoa(summary.OpenAlerts)})
	_ = cw.Write([]string{})
	_ = cw.Write([]string{"# 巡检记录明细"})
	_ = cw.Write([]string{"ID", "设备ID", "设备名称", "指标", "单位", "原始值", "判定结果", "备注", "操作员", "上报时间"})
	for _, r := range records {
		_ = cw.Write([]string{
			strconv.FormatInt(r.ID, 10),
			strconv.FormatInt(r.DeviceID, 10),
			r.DeviceName,
			r.MetricName,
			r.MetricUnit,
			strconv.FormatFloat(r.RawValue, 'f', -1, 64),
			string(r.Decision),
			r.Note,
			r.Operator,
			r.ReportedAt.Format(time.RFC3339),
		})
	}
	_ = cw.Write([]string{})
	_ = cw.Write([]string{"# 告警明细"})
	_ = cw.Write([]string{"ID", "设备ID", "设备名称", "设备类型", "严重级别", "告警类型", "消息", "状态", "原始值", "确认人", "确认时间", "关闭人", "关闭时间", "关闭备注", "创建时间"})
	for _, a := range alerts {
		rawValue := ""
		if a.RawValue != nil {
			rawValue = strconv.FormatFloat(*a.RawValue, 'f', -1, 64)
		}
		confirmedBy := ""
		if a.ConfirmedBy != nil {
			confirmedBy = *a.ConfirmedBy
		}
		confirmedAt := ""
		if a.ConfirmedAt != nil {
			confirmedAt = a.ConfirmedAt.Format(time.RFC3339)
		}
		closedBy := ""
		if a.ClosedBy != nil {
			closedBy = *a.ClosedBy
		}
		closedAt := ""
		if a.ClosedAt != nil {
			closedAt = a.ClosedAt.Format(time.RFC3339)
		}
		_ = cw.Write([]string{
			strconv.FormatInt(a.ID, 10),
			strconv.FormatInt(a.DeviceID, 10),
			a.DeviceName,
			string(a.DeviceType),
			string(a.Severity),
			a.AlertType,
			a.Message,
			string(a.Status),
			rawValue,
			confirmedBy,
			confirmedAt,
			closedBy,
			closedAt,
			a.CloseNote,
			a.CreatedAt.Format(time.RFC3339),
		})
	}
	return nil
}
