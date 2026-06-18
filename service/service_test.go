package service

import (
	"bytes"
	"encoding/csv"
	"inspection-center/database"
	"inspection-center/models"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func setupTestDB(t *testing.T) (*database.DB, func()) {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	db, err := database.NewDB(dbPath)
	if err != nil {
		t.Fatalf("NewDB: %v", err)
	}
	return db, func() {
		db.Close()
		os.Remove(dbPath)
	}
}

func makeThreshold(min, max float64) (*float64, *float64) {
	return &min, &max
}

func TestInspectionPass(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	svc := NewService(db)

	device := &models.Device{
		Name:       "温度传感器A",
		DeviceType: models.DeviceTypeSensor,
		Location:   "机房1",
	}
	if err := svc.CreateDevice(device); err != nil {
		t.Fatalf("CreateDevice: %v", err)
	}

	tmin, tmax := makeThreshold(10, 40)
	plan := &models.InspectionPlan{
		DeviceID:     device.ID,
		MetricName:   "温度",
		MetricUnit:   "°C",
		IntervalSec:  3600,
		ThresholdMin: tmin,
		ThresholdMax: tmax,
		Enabled:      true,
	}
	if err := svc.CreatePlan(plan); err != nil {
		t.Fatalf("CreatePlan: %v", err)
	}

	record, alert, err := svc.ReportInspection(plan.ID, 25.0, "张三", "正常巡检", time.Now())
	if err != nil {
		t.Fatalf("ReportInspection: %v", err)
	}
	if record.Decision != models.InspectionPassed {
		t.Errorf("期望 passed, 实际 %s", record.Decision)
	}
	if alert != nil {
		t.Errorf("正常值不应产生告警, 但得到 %+v", alert)
	}
	if record.RawValue != 25.0 {
		t.Errorf("原始值应为 25.0, 实际 %.2f", record.RawValue)
	}
	if record.Operator != "张三" {
		t.Errorf("操作员应为张三, 实际 %s", record.Operator)
	}
	if record.Note != "正常巡检" {
		t.Errorf("备注应为正常巡检, 实际 %s", record.Note)
	}
	t.Logf("通过 ✓ 正常巡检通过记录已创建: ID=%d Decision=%s 原始值=%.2f", record.ID, record.Decision, record.RawValue)
}

func TestInspectionFailWithThresholdAlert(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	svc := NewService(db)

	device := &models.Device{
		Name:       "电机B",
		DeviceType: models.DeviceTypeMotor,
		Location:   "车间A",
	}
	if err := svc.CreateDevice(device); err != nil {
		t.Fatalf("CreateDevice: %v", err)
	}

	tmin, tmax := makeThreshold(0, 1500)
	plan := &models.InspectionPlan{
		DeviceID:     device.ID,
		MetricName:   "转速",
		MetricUnit:   "RPM",
		IntervalSec:  3600,
		ThresholdMin: tmin,
		ThresholdMax: tmax,
		Enabled:      true,
	}
	if err := svc.CreatePlan(plan); err != nil {
		t.Fatalf("CreatePlan: %v", err)
	}

	record, alert, err := svc.ReportInspection(plan.ID, 2000.0, "李四", "转速异常偏高", time.Now())
	if err != nil {
		t.Fatalf("ReportInspection: %v", err)
	}
	if record.Decision != models.InspectionFailed {
		t.Errorf("期望 failed, 实际 %s", record.Decision)
	}
	if alert == nil {
		t.Fatal("应产生告警, 但为 nil")
	}
	if alert.AlertType != "threshold" {
		t.Errorf("告警类型应为 threshold, 实际 %s", alert.AlertType)
	}
	if alert.Status != models.AlertStatusPending {
		t.Errorf("告警状态应为 pending, 实际 %s", alert.Status)
	}
	if alert.RawValue == nil || *alert.RawValue != 2000.0 {
		t.Errorf("告警原始值应为 2000.0")
	}
	if alert.Severity != models.SeverityCritical {
		t.Errorf("电机告警严重级别应为 critical, 实际 %s", alert.Severity)
	}
	t.Logf("通过 ✓ 阈值告警已触发: AlertID=%d Severity=%s 原始值=%.2f", alert.ID, alert.Severity, *alert.RawValue)
}

func TestAlertConfirmAndClose_NoDuplicateClose(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	svc := NewService(db)

	device := &models.Device{
		Name:       "开关C",
		DeviceType: models.DeviceTypeSwitch,
		Location:   "配电室",
	}
	if err := svc.CreateDevice(device); err != nil {
		t.Fatalf("CreateDevice: %v", err)
	}

	tmin, tmax := makeThreshold(0, 1)
	plan := &models.InspectionPlan{
		DeviceID:     device.ID,
		MetricName:   "状态",
		MetricUnit:   "",
		IntervalSec:  3600,
		ThresholdMin: tmin,
		ThresholdMax: tmax,
		Enabled:      true,
	}
	if err := svc.CreatePlan(plan); err != nil {
		t.Fatalf("CreatePlan: %v", err)
	}

	_, alert, err := svc.ReportInspection(plan.ID, 5.0, "操作员1", "", time.Now())
	if err != nil {
		t.Fatalf("ReportInspection: %v", err)
	}
	if alert == nil {
		t.Fatal("应有告警")
	}
	alertID := alert.ID

	a, err := svc.ConfirmAlert(alertID, "王工")
	if err != nil {
		t.Fatalf("ConfirmAlert: %v", err)
	}
	if a.Status != models.AlertStatusConfirmed {
		t.Errorf("确认后期望 confirmed, 实际 %s", a.Status)
	}
	if a.ConfirmedBy == nil || *a.ConfirmedBy != "王工" {
		t.Errorf("确认人应为王工")
	}
	if a.ConfirmedAt == nil {
		t.Errorf("确认时间应不为空")
	}
	t.Logf("通过 ✓ 告警已确认: Status=%s ConfirmedBy=%s", a.Status, *a.ConfirmedBy)

	a2, err := svc.ConfirmAlert(alertID, "重复确认")
	if err != nil {
		t.Fatalf("重复确认不应出错: %v", err)
	}
	if a2.Status != models.AlertStatusConfirmed {
		t.Errorf("重复确认后仍应为 confirmed, 实际 %s", a2.Status)
	}
	if a2.ConfirmedBy == nil || *a2.ConfirmedBy != "王工" {
		t.Errorf("重复确认不应覆盖原确认人: %s", *a2.ConfirmedBy)
	}
	t.Logf("通过 ✓ 重复确认不改变状态")

	a3, err := svc.CloseAlert(alertID, "赵工", "已修复异常")
	if err != nil {
		t.Fatalf("CloseAlert: %v", err)
	}
	if a3.Status != models.AlertStatusClosed {
		t.Errorf("关闭后期望 closed, 实际 %s", a3.Status)
	}
	if a3.ClosedBy == nil || *a3.ClosedBy != "赵工" {
		t.Errorf("关闭人应为赵工")
	}
	if a3.CloseNote != "已修复异常" {
		t.Errorf("关闭备注不匹配")
	}
	t.Logf("通过 ✓ 告警已关闭: Status=%s ClosedBy=%s Note=%s", a3.Status, *a3.ClosedBy, a3.CloseNote)

	_, err = svc.CloseAlert(alertID, "重复关闭", "")
	if err == nil {
		t.Errorf("重复关闭应返回错误, 但成功了")
	} else {
		t.Logf("通过 ✓ 重复关闭已被拒绝: %v", err)
	}
}

func TestTimeoutAlert(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	svc := NewService(db)

	device := &models.Device{
		Name:       "传感器超时测试",
		DeviceType: models.DeviceTypeSensor,
		Location:   "测试位",
	}
	if err := svc.CreateDevice(device); err != nil {
		t.Fatalf("CreateDevice: %v", err)
	}

	plan := &models.InspectionPlan{
		DeviceID:    device.ID,
		MetricName:  "电压",
		MetricUnit:  "V",
		IntervalSec: 10,
		Enabled:     true,
	}
	if err := svc.CreatePlan(plan); err != nil {
		t.Fatalf("CreatePlan: %v", err)
	}

	now := time.Now()
	alerts, err := svc.CheckTimeouts(now)
	if err != nil {
		t.Fatalf("CheckTimeouts: %v", err)
	}
	if len(alerts) == 0 {
		t.Fatal("应产生超时告警")
	}
	alert := alerts[0]
	if alert.AlertType != "timeout" {
		t.Errorf("应为 timeout 告警, 实际 %s", alert.AlertType)
	}
	if alert.Severity != models.SeverityMedium {
		t.Errorf("传感器超时告警严重级别应为 medium, 实际 %s", alert.Severity)
	}
	t.Logf("通过 ✓ 超时告警已生成: ID=%d Type=%s Severity=%s", alert.ID, alert.AlertType, alert.Severity)

	alerts2, err := svc.CheckTimeouts(now)
	if err != nil {
		t.Fatalf("CheckTimeouts 第二次: %v", err)
	}
	if len(alerts2) != 0 {
		t.Errorf("同一超时计划不应重复生成告警, 实际 %d 条", len(alerts2))
	}
	t.Logf("通过 ✓ 同一超时计划未重复生成告警")
}

func TestAlertPersistenceAndRestartRecovery(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "restart_test.db")
	db, err := database.NewDB(dbPath)
	if err != nil {
		t.Fatalf("NewDB: %v", err)
	}
	svc := NewService(db)

	device := &models.Device{
		Name:       "持久化测试设备",
		DeviceType: models.DeviceTypeTerminal,
		Location:   "测试区",
	}
	if err := svc.CreateDevice(device); err != nil {
		t.Fatalf("CreateDevice: %v", err)
	}

	tmin, tmax := makeThreshold(0, 100)
	plan := &models.InspectionPlan{
		DeviceID:     device.ID,
		MetricName:   "信号强度",
		MetricUnit:   "%",
		IntervalSec:  3600,
		ThresholdMin: tmin,
		ThresholdMax: tmax,
		Enabled:      true,
	}
	if err := svc.CreatePlan(plan); err != nil {
		t.Fatalf("CreatePlan: %v", err)
	}

	_, alert1, err := svc.ReportInspection(plan.ID, 150.0, "持久化测试员", "", time.Now())
	if err != nil {
		t.Fatalf("ReportInspection: %v", err)
	}
	if alert1 == nil {
		t.Fatal("应有告警")
	}
	pendingAlertID := alert1.ID

	confirmed, err := svc.ConfirmAlert(pendingAlertID, "确认者")
	if err != nil {
		t.Fatalf("ConfirmAlert: %v", err)
	}
	_ = confirmed

	_, alert2, err := svc.ReportInspection(plan.ID, 200.0, "持久化测试员2", "", time.Now())
	if err != nil {
		t.Fatalf("ReportInspection 2: %v", err)
	}
	confirmedAlertID := alert2.ID

	db.Close()

	db2, err := database.NewDB(dbPath)
	if err != nil {
		t.Fatalf("重新打开数据库失败: %v", err)
	}
	defer db2.Close()
	svc2 := NewService(db2)

	pendingFilter := models.AlertFilter{
		Status: statusPtr(models.AlertStatusPending),
	}
	pendingAlerts, err := svc2.ListAlerts(pendingFilter)
	if err != nil {
		t.Fatalf("List pending alerts: %v", err)
	}
	found := false
	for _, a := range pendingAlerts {
		if a.ID == confirmedAlertID {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("重启后未恢复待处理告警 ID=%d", confirmedAlertID)
	}
	t.Logf("通过 ✓ 重启后恢复待处理告警 %d 条", len(pendingAlerts))

	confirmedFilter := models.AlertFilter{
		Status: statusPtr(models.AlertStatusConfirmed),
	}
	confirmedAlerts, err := svc2.ListAlerts(confirmedFilter)
	if err != nil {
		t.Fatalf("List confirmed alerts: %v", err)
	}
	found2 := false
	for _, a := range confirmedAlerts {
		if a.ID == pendingAlertID {
			found2 = true
			break
		}
	}
	if !found2 {
		t.Errorf("重启后未恢复已确认告警 ID=%d", pendingAlertID)
	}
	t.Logf("通过 ✓ 重启后恢复已确认告警 %d 条", len(confirmedAlerts))
}

func statusPtr(s models.AlertStatus) *models.AlertStatus {
	return &s
}

func inspStatusPtr(s models.InspectionStatus) *models.InspectionStatus {
	return &s
}

func TestExportReportCSV(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	svc := NewService(db)

	device := &models.Device{
		Name:       "报表测试传感器",
		DeviceType: models.DeviceTypeSensor,
		Location:   "报表测试位",
	}
	if err := svc.CreateDevice(device); err != nil {
		t.Fatalf("CreateDevice: %v", err)
	}

	tmin, tmax := makeThreshold(10, 30)
	plan := &models.InspectionPlan{
		DeviceID:     device.ID,
		MetricName:   "湿度",
		MetricUnit:   "%RH",
		IntervalSec:  3600,
		ThresholdMin: tmin,
		ThresholdMax: tmax,
		Enabled:      true,
	}
	if err := svc.CreatePlan(plan); err != nil {
		t.Fatalf("CreatePlan: %v", err)
	}

	reportTime := time.Date(2026, 6, 18, 10, 0, 0, 0, time.UTC)
	if _, _, err := svc.ReportInspection(plan.ID, 20.0, "报表员1", "湿度正常", reportTime); err != nil {
		t.Fatalf("ReportInspection pass: %v", err)
	}
	if _, _, err := svc.ReportInspection(plan.ID, 50.0, "报表员2", "湿度偏高", reportTime.Add(time.Hour)); err != nil {
		t.Fatalf("ReportInspection fail: %v", err)
	}

	buf := &bytes.Buffer{}
	start := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 6, 30, 23, 59, 59, 0, time.UTC)
	filter := models.InspectionFilter{
		StartDate: &start,
		EndDate:   &end,
	}
	if err := svc.ExportReportCSV(buf, filter); err != nil {
		t.Fatalf("ExportReportCSV: %v", err)
	}

	csvContent := buf.String()
	reader := csv.NewReader(bytes.NewReader(buf.Bytes()))
	reader.FieldsPerRecord = -1
	allRows, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("parse csv: %v", err)
	}

	foundSummary := false
	foundTimestamp := false
	for _, row := range allRows {
		if len(row) >= 2 {
			if row[0] == "筛选条件" && row[1] != "" {
				foundSummary = true
				t.Logf("通过 ✓ 找到筛选摘要: %s=%s", row[0], row[1])
			}
			if row[0] == "生成时间" {
				foundTimestamp = true
				t.Logf("通过 ✓ 找到生成时间戳: %s=%s", row[0], row[1])
			}
		}
	}
	if !foundSummary {
		t.Errorf("CSV 中未找到筛选摘要")
	}
	if !foundTimestamp {
		t.Errorf("CSV 中未找到生成时间戳")
	}

	foundRecordSection := false
	foundAlertSection := false
	for _, row := range allRows {
		if len(row) > 0 {
			if row[0] == "# 巡检记录明细" {
				foundRecordSection = true
			}
			if row[0] == "# 告警明细" {
				foundAlertSection = true
			}
		}
	}
	if !foundRecordSection {
		t.Errorf("CSV 中未找到巡检记录明细")
	}
	if !foundAlertSection {
		t.Errorf("CSV 中未找到告警明细")
	}

	_ = csvContent
	t.Logf("通过 ✓ 报表导出成功，共 %d 行数据", len(allRows))
}

func TestFilterRecordsByDateAndStatus(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	svc := NewService(db)

	device := &models.Device{
		Name:       "筛选测试设备",
		DeviceType: models.DeviceTypeSensor,
		Location:   "筛选区",
	}
	if err := svc.CreateDevice(device); err != nil {
		t.Fatalf("CreateDevice: %v", err)
	}

	tmin, tmax := makeThreshold(0, 100)
	plan := &models.InspectionPlan{
		DeviceID:     device.ID,
		MetricName:   "数值",
		MetricUnit:   "",
		IntervalSec:  3600,
		ThresholdMin: tmin,
		ThresholdMax: tmax,
		Enabled:      true,
	}
	if err := svc.CreatePlan(plan); err != nil {
		t.Fatalf("CreatePlan: %v", err)
	}

	d1 := time.Date(2026, 6, 15, 10, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, 6, 17, 10, 0, 0, 0, time.UTC)
	d3 := time.Date(2026, 6, 19, 10, 0, 0, 0, time.UTC)

	if _, _, err := svc.ReportInspection(plan.ID, 50.0, "筛选员", "通过1", d1); err != nil {
		t.Fatalf("Report1: %v", err)
	}
	if _, _, err := svc.ReportInspection(plan.ID, 150.0, "筛选员", "失败1", d2); err != nil {
		t.Fatalf("Report2: %v", err)
	}
	if _, _, err := svc.ReportInspection(plan.ID, 70.0, "筛选员", "通过2", d3); err != nil {
		t.Fatalf("Report3: %v", err)
	}

	start := time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 6, 18, 23, 59, 59, 0, time.UTC)
	failed := models.InspectionFailed
	filter := models.InspectionFilter{
		StartDate: &start,
		EndDate:   &end,
		Status:    &failed,
	}
	records, err := svc.ListRecords(filter)
	if err != nil {
		t.Fatalf("ListRecords: %v", err)
	}
	if len(records) != 1 {
		t.Errorf("日期+状态筛选期望 1 条记录, 实际 %d 条", len(records))
	} else {
		if records[0].Decision != models.InspectionFailed {
			t.Errorf("筛选结果应为 failed, 实际 %s", records[0].Decision)
		}
		t.Logf("通过 ✓ 日期+状态筛选正确: %d 条符合条件", len(records))
	}
}
