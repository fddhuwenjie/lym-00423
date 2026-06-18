package acceptance_test

import (
	"inspection-center/database"
	"inspection-center/models"
	"inspection-center/service"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func setupDB(t *testing.T, name string) (*database.DB, *service.Service, func()) {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, name)
	db, err := database.NewDB(dbPath)
	if err != nil {
		t.Fatalf("NewDB: %v", err)
	}
	svc := service.NewService(db)
	return db, svc, func() {
		db.Close()
		os.Remove(dbPath)
	}
}

func boolPtr(b bool) *bool     { return &b }
func f64Ptr(f float64) *float64 { return &f }

func TestCreateAlertRule_InvalidDeviceType(t *testing.T) {
	_, svc, cleanup := setupDB(t, "invalid_dt.db")
	defer cleanup()

	r := &models.AlertRule{
		DeviceType:  "weird_device",
		Severity:    models.SeverityHigh,
		TriggerType: "threshold",
		Message:     "测试消息",
		Enabled:     true,
	}
	_, err := svc.CreateAlertRule(r)
	if err == nil {
		t.Fatalf("应拒绝无效设备类型")
	}
	if !strings.Contains(err.Error(), "无效的 device_type") {
		t.Errorf("错误信息不匹配: %v", err)
	}
	t.Logf("通过 ✓ 无效设备类型被拒绝: %v", err)
}

func TestCreateAlertRule_InvalidSeverity(t *testing.T) {
	_, svc, cleanup := setupDB(t, "invalid_sev.db")
	defer cleanup()

	r := &models.AlertRule{
		DeviceType:  models.DeviceTypeSensor,
		Severity:    "extreme",
		TriggerType: "threshold",
		Message:     "测试消息",
		Enabled:     true,
	}
	_, err := svc.CreateAlertRule(r)
	if err == nil {
		t.Fatalf("应拒绝无效严重级别")
	}
	if !strings.Contains(err.Error(), "无效的 severity") {
		t.Errorf("错误信息不匹配: %v", err)
	}
	t.Logf("通过 ✓ 无效严重级别被拒绝: %v", err)
}

func TestCreateAlertRule_InvalidTriggerType(t *testing.T) {
	_, svc, cleanup := setupDB(t, "invalid_tt.db")
	defer cleanup()

	r := &models.AlertRule{
		DeviceType:  models.DeviceTypeSensor,
		Severity:    models.SeverityHigh,
		TriggerType: "manual",
		Message:     "测试消息",
		Enabled:     true,
	}
	_, err := svc.CreateAlertRule(r)
	if err == nil {
		t.Fatalf("应拒绝无效触发类型")
	}
	if !strings.Contains(err.Error(), "无效的 trigger_type") {
		t.Errorf("错误信息不匹配: %v", err)
	}
	t.Logf("通过 ✓ 无效触发类型被拒绝: %v", err)
}

func TestCreateAlertRule_DuplicateRejected(t *testing.T) {
	_, svc, cleanup := setupDB(t, "dup.db")
	defer cleanup()

	existing, err := svc.ListAlertRules()
	if err != nil {
		t.Fatal(err)
	}
	if len(existing) == 0 {
		t.Fatal("应至少有预置规则")
	}
	sample := existing[0]

	dup := &models.AlertRule{
		DeviceType:  sample.DeviceType,
		Severity:    models.SeverityCritical,
		TriggerType: sample.TriggerType,
		Message:     "重复规则",
		Enabled:     true,
	}
	_, err = svc.CreateAlertRule(dup)
	if err == nil {
		t.Fatalf("重复规则应被拒绝")
	}
	if !strings.Contains(err.Error(), "已存在") {
		t.Errorf("错误信息应提示已存在: %v", err)
	}
	t.Logf("通过 ✓ 重复配置被拒绝: %v", err)
}

func TestCreateCustomAlertRule_ThenAffectsNewAlerts(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "custom.db")
	db, err := database.NewDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	svc := service.NewService(db)

	existingRules, err := svc.ListAlertRules()
	if err != nil {
		t.Fatal(err)
	}
	var oldTerminalThresholdID int64
	for _, r := range existingRules {
		if r.DeviceType == models.DeviceTypeTerminal && r.TriggerType == "threshold" {
			oldTerminalThresholdID = r.ID
			break
		}
	}
	if err := svc.DeleteAlertRule(oldTerminalThresholdID); err != nil {
		t.Fatalf("删除预置规则失败: %v", err)
	}
	t.Logf("已删除预置 terminal/threshold 规则 (ID=%d) 以便测试新增", oldTerminalThresholdID)

	custom := &models.AlertRule{
		DeviceType:  models.DeviceTypeTerminal,
		Severity:    models.SeverityCritical,
		TriggerType: "threshold",
		Message:     "终端数据严重异常请立即处理",
		Enabled:     true,
	}
	created, err := svc.CreateAlertRule(custom)
	if err != nil {
		t.Fatalf("创建自定义规则失败: %v", err)
	}
	t.Logf("通过 ✓ 新增自定义规则成功: ID=%d Type=%s Severity=%s Trigger=%s",
		created.ID, created.DeviceType, created.Severity, created.TriggerType)

	dev := &models.Device{Name: "终端设备A", DeviceType: models.DeviceTypeTerminal, Location: "前台"}
	if err := svc.CreateDevice(dev); err != nil {
		t.Fatal(err)
	}
	tmin, tmax := 0.0, 100.0
	plan := &models.InspectionPlan{
		DeviceID:     dev.ID,
		MetricName:   "信号强度",
		MetricUnit:   "dBm",
		IntervalSec:  3600,
		ThresholdMin: &tmin,
		ThresholdMax: &tmax,
		Enabled:      true,
	}
	if err := svc.CreatePlan(plan); err != nil {
		t.Fatal(err)
	}

	_, alert, err := svc.ReportInspection(plan.ID, 150, "测试员", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if alert == nil {
		t.Fatal("应有告警")
	}
	if alert.Severity != models.SeverityCritical {
		t.Errorf("新规则应产生 critical 告警, 实际 %s", alert.Severity)
	}
	if !strings.Contains(alert.Message, "终端数据严重异常请立即处理") {
		t.Errorf("告警消息应使用新规则文案, 实际: %s", alert.Message)
	}
	t.Logf("通过 ✓ 新增规则生效: 新告警 Severity=%s Message=%s", alert.Severity, alert.Message)
	db.Close()

	db2, err := database.NewDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		db2.Close()
		os.Remove(dbPath)
	}()
	svc2 := service.NewService(db2)

	reloaded, err := svc2.GetAlertRule(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded == nil {
		t.Fatal("重启后自定义规则丢失")
	}
	if reloaded.Severity != models.SeverityCritical || reloaded.Message != "终端数据严重异常请立即处理" {
		t.Errorf("重启后规则内容不匹配: %+v", reloaded)
	}
	if !reloaded.Enabled {
		t.Errorf("重启后应为启用状态")
	}
	t.Logf("通过 ✓ 重启后规则配置保留: ID=%d Severity=%s Message=%s Enabled=%v",
		reloaded.ID, reloaded.Severity, reloaded.Message, reloaded.Enabled)
}

func TestUpdateAlertRule_ChangesNewAlerts_HistoryIntact(t *testing.T) {
	_, svc, cleanup := setupDB(t, "update_rule.db")
	defer cleanup()

	dev := &models.Device{Name: "开关设备A", DeviceType: models.DeviceTypeSwitch, Location: "配电室"}
	if err := svc.CreateDevice(dev); err != nil {
		t.Fatal(err)
	}
	tmin, tmax := 0.0, 1.0
	plan := &models.InspectionPlan{
		DeviceID:     dev.ID,
		MetricName:   "状态",
		MetricUnit:   "",
		IntervalSec:  3600,
		ThresholdMin: &tmin,
		ThresholdMax: &tmax,
		Enabled:      true,
	}
	if err := svc.CreatePlan(plan); err != nil {
		t.Fatal(err)
	}

	_, alert1, err := svc.ReportInspection(plan.ID, 5.0, "操作员1", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if alert1 == nil {
		t.Fatal("应有告警")
	}
	origSeverity := alert1.Severity
	t.Logf("修改规则前产生告警: ID=%d Severity=%s", alert1.ID, origSeverity)

	rules, _ := svc.ListAlertRules()
	var ruleID int64
	for _, r := range rules {
		if r.DeviceType == models.DeviceTypeSwitch && r.TriggerType == "threshold" {
			ruleID = r.ID
			break
		}
	}

	updated, err := svc.UpdateAlertRule(ruleID, models.SeverityCritical, "开关状态异常严重超标", boolPtr(true))
	if err != nil {
		t.Fatalf("修改规则失败: %v", err)
	}
	t.Logf("通过 ✓ 修改规则成功: Severity=%s Message=%s", updated.Severity, updated.Message)

	_, alert2, err := svc.ReportInspection(plan.ID, 6.0, "操作员2", "", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if alert2 == nil {
		t.Fatal("应有告警")
	}
	if alert2.Severity != models.SeverityCritical {
		t.Errorf("修改后期望 severity=critical, 实际 %s", alert2.Severity)
	}
	if !strings.Contains(alert2.Message, "开关状态异常严重超标") {
		t.Errorf("应使用修改后的文案, 实际: %s", alert2.Message)
	}
	t.Logf("通过 ✓ 修改后新告警按最新规则: Severity=%s Message=%s", alert2.Severity, alert2.Message)

	pendingStatus := models.AlertStatusPending
	allAlerts, _ := svc.ListAlerts(models.AlertFilter{Status: &pendingStatus})
	var first *models.Alert
	for _, a := range allAlerts {
		if a.ID == alert1.ID {
			first = a
			break
		}
	}
	if first == nil {
		t.Fatal("历史告警丢失")
	}
	if first.Severity != origSeverity {
		t.Errorf("历史告警严重级别不应改变: 期望 %s, 实际 %s", origSeverity, first.Severity)
	}
	t.Logf("通过 ✓ 历史告警保持原样: ID=%d Severity=%s", first.ID, first.Severity)
}

func TestDisableAlertRule_NewAlertsFallback(t *testing.T) {
	_, svc, cleanup := setupDB(t, "disable.db")
	defer cleanup()

	dev := &models.Device{Name: "电机M1", DeviceType: models.DeviceTypeMotor, Location: "车间"}
	if err := svc.CreateDevice(dev); err != nil {
		t.Fatal(err)
	}
	tmin, tmax := 0.0, 1500.0
	plan := &models.InspectionPlan{
		DeviceID:     dev.ID,
		MetricName:   "转速",
		MetricUnit:   "RPM",
		IntervalSec:  3600,
		ThresholdMin: &tmin,
		ThresholdMax: &tmax,
		Enabled:      true,
	}
	if err := svc.CreatePlan(plan); err != nil {
		t.Fatal(err)
	}

	_, alertBefore, err := svc.ReportInspection(plan.ID, 2000.0, "操作员", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("规则启用时告警: Severity=%s", alertBefore.Severity)

	rules, _ := svc.ListAlertRules()
	var ruleID int64
	for _, r := range rules {
		if r.DeviceType == models.DeviceTypeMotor && r.TriggerType == "threshold" {
			ruleID = r.ID
			break
		}
	}

	disabled, err := svc.SetAlertRuleEnabled(ruleID, false)
	if err != nil {
		t.Fatalf("停用失败: %v", err)
	}
	if disabled.Enabled {
		t.Errorf("应为停用状态")
	}
	t.Logf("通过 ✓ 规则已停用: ID=%d Enabled=%v", disabled.ID, disabled.Enabled)

	_, alertAfter, err := svc.ReportInspection(plan.ID, 2500.0, "操作员", "", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if alertAfter == nil {
		t.Fatal("仍应产生告警(使用默认级别)")
	}
	if alertAfter.Severity == alertBefore.Severity {
		t.Errorf("规则停用后应回退到默认级别而不是使用原规则")
	}
	t.Logf("通过 ✓ 规则停用后告警回退默认严重级别: Severity=%s", alertAfter.Severity)

	reEnabled, err := svc.SetAlertRuleEnabled(ruleID, true)
	if err != nil {
		t.Fatalf("启用失败: %v", err)
	}
	if !reEnabled.Enabled {
		t.Errorf("应为启用状态")
	}
	t.Logf("通过 ✓ 规则重新启用成功")
}

func TestAlertRuleRestart_AllConfigsPreserved(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "restart_rules.db")
	db1, err := database.NewDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	svc1 := service.NewService(db1)

	initRules, _ := svc1.ListAlertRules()
	var oldTerminalTimeoutID int64
	for _, r := range initRules {
		if r.DeviceType == models.DeviceTypeTerminal && r.TriggerType == "timeout" {
			oldTerminalTimeoutID = r.ID
			break
		}
	}
	if err := svc1.DeleteAlertRule(oldTerminalTimeoutID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	custom1 := &models.AlertRule{
		DeviceType:  models.DeviceTypeTerminal,
		Severity:    models.SeverityCritical,
		TriggerType: "timeout",
		Message:     "终端超时自定义",
		Enabled:     true,
	}
	c1, err := svc1.CreateAlertRule(custom1)
	if err != nil {
		t.Fatalf("Create 1: %v", err)
	}

	rules1, _ := svc1.ListAlertRules()
	var sensorThresholdID int64
	for _, r := range rules1 {
		if r.DeviceType == models.DeviceTypeSensor && r.TriggerType == "threshold" {
			sensorThresholdID = r.ID
			break
		}
	}
	if _, err := svc1.UpdateAlertRule(sensorThresholdID, models.SeverityCritical, "传感器严重超限", boolPtr(true)); err != nil {
		t.Fatalf("Update: %v", err)
	}

	var motorTimeoutID int64
	for _, r := range rules1 {
		if r.DeviceType == models.DeviceTypeMotor && r.TriggerType == "timeout" {
			motorTimeoutID = r.ID
			break
		}
	}
	if _, err := svc1.SetAlertRuleEnabled(motorTimeoutID, false); err != nil {
		t.Fatalf("Disable: %v", err)
	}
	db1.Close()

	db2, err := database.NewDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		db2.Close()
		os.Remove(dbPath)
	}()
	svc2 := service.NewService(db2)

	reloadedC1, err := svc2.GetAlertRule(c1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloadedC1 == nil || reloadedC1.Severity != models.SeverityCritical || reloadedC1.Message != "终端超时自定义" || !reloadedC1.Enabled {
		t.Errorf("自定义规则重启丢失或内容变化: %+v", reloadedC1)
	}
	t.Logf("通过 ✓ 新增规则重启保留: Severity=%s Message=%s Enabled=%v",
		reloadedC1.Severity, reloadedC1.Message, reloadedC1.Enabled)

	reloadedST, err := svc2.GetAlertRule(sensorThresholdID)
	if err != nil {
		t.Fatal(err)
	}
	if reloadedST.Severity != models.SeverityCritical || reloadedST.Message != "传感器严重超限" {
		t.Errorf("修改的规则重启未保留: %+v", reloadedST)
	}
	t.Logf("通过 ✓ 修改的规则重启保留: Severity=%s Message=%s", reloadedST.Severity, reloadedST.Message)

	reloadedMT, err := svc2.GetAlertRule(motorTimeoutID)
	if err != nil {
		t.Fatal(err)
	}
	if reloadedMT.Enabled {
		t.Errorf("停用的规则重启后应为停用")
	}
	t.Logf("通过 ✓ 停用的规则重启仍为停用状态: Enabled=%v", reloadedMT.Enabled)
}
