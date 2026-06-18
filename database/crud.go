package database

import (
	"database/sql"
	"fmt"
	"inspection-center/models"
	"strings"
	"time"
)

func (db *DB) CreateDevice(d *models.Device) error {
	now := time.Now()
	d.CreatedAt = now
	d.UpdatedAt = now
	res, err := db.Exec(
		`INSERT INTO devices(name, device_type, location, description, created_at, updated_at) VALUES(?,?,?,?,?,?)`,
		d.Name, d.DeviceType, d.Location, d.Description, now, now,
	)
	if err != nil {
		return fmt.Errorf("insert device: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	d.ID = id
	return nil
}

func (db *DB) GetDevice(id int64) (*models.Device, error) {
	row := db.QueryRow(`SELECT id, name, device_type, location, description, created_at, updated_at FROM devices WHERE id=?`, id)
	d := &models.Device{}
	err := row.Scan(&d.ID, &d.Name, &d.DeviceType, &d.Location, &d.Description, &d.CreatedAt, &d.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return d, nil
}

func (db *DB) ListDevices(deviceType *models.DeviceType) ([]*models.Device, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if deviceType != nil {
		rows, err = db.Query(`SELECT id, name, device_type, location, description, created_at, updated_at FROM devices WHERE device_type=? ORDER BY id DESC`, *deviceType)
	} else {
		rows, err = db.Query(`SELECT id, name, device_type, location, description, created_at, updated_at FROM devices ORDER BY id DESC`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*models.Device
	for rows.Next() {
		d := &models.Device{}
		if err := rows.Scan(&d.ID, &d.Name, &d.DeviceType, &d.Location, &d.Description, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, d)
	}
	return result, rows.Err()
}

func (db *DB) UpdateDevice(d *models.Device) error {
	d.UpdatedAt = time.Now()
	_, err := db.Exec(
		`UPDATE devices SET name=?, device_type=?, location=?, description=?, updated_at=? WHERE id=?`,
		d.Name, d.DeviceType, d.Location, d.Description, d.UpdatedAt, d.ID,
	)
	return err
}

func (db *DB) DeleteDevice(id int64) error {
	_, err := db.Exec(`DELETE FROM devices WHERE id=?`, id)
	return err
}

func (db *DB) CreatePlan(p *models.InspectionPlan) error {
	now := time.Now()
	p.CreatedAt = now
	p.UpdatedAt = now
	res, err := db.Exec(
		`INSERT INTO inspection_plans(device_id, metric_name, metric_unit, interval_sec, threshold_min, threshold_max, enabled, created_at, updated_at, last_check_at) VALUES(?,?,?,?,?,?,?,?,?,?)`,
		p.DeviceID, p.MetricName, p.MetricUnit, p.IntervalSec, toNullFloat64(p.ThresholdMin), toNullFloat64(p.ThresholdMax), p.Enabled, now, now, toNullTime(p.LastCheckAt),
	)
	if err != nil {
		return fmt.Errorf("insert plan: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	p.ID = id
	return nil
}

func (db *DB) GetPlan(id int64) (*models.InspectionPlan, error) {
	row := db.QueryRow(`SELECT id, device_id, metric_name, metric_unit, interval_sec, threshold_min, threshold_max, enabled, created_at, updated_at, last_check_at FROM inspection_plans WHERE id=?`, id)
	p := &models.InspectionPlan{}
	var tMin, tMax sql.NullFloat64
	var lastCheck sql.NullTime
	err := row.Scan(&p.ID, &p.DeviceID, &p.MetricName, &p.MetricUnit, &p.IntervalSec, &tMin, &tMax, &p.Enabled, &p.CreatedAt, &p.UpdatedAt, &lastCheck)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if tMin.Valid {
		v := tMin.Float64
		p.ThresholdMin = &v
	}
	if tMax.Valid {
		v := tMax.Float64
		p.ThresholdMax = &v
	}
	if lastCheck.Valid {
		v := lastCheck.Time
		p.LastCheckAt = &v
	}
	return p, nil
}

func (db *DB) ListPlans(deviceID *int64) ([]*models.InspectionPlan, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if deviceID != nil {
		rows, err = db.Query(`SELECT p.id, p.device_id, d.name, p.metric_name, p.metric_unit, p.interval_sec, p.threshold_min, p.threshold_max, p.enabled, p.created_at, p.updated_at, p.last_check_at FROM inspection_plans p LEFT JOIN devices d ON p.device_id=d.id WHERE p.device_id=? ORDER BY p.id DESC`, *deviceID)
	} else {
		rows, err = db.Query(`SELECT p.id, p.device_id, d.name, p.metric_name, p.metric_unit, p.interval_sec, p.threshold_min, p.threshold_max, p.enabled, p.created_at, p.updated_at, p.last_check_at FROM inspection_plans p LEFT JOIN devices d ON p.device_id=d.id ORDER BY p.id DESC`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*models.InspectionPlan
	for rows.Next() {
		p := &models.InspectionPlan{}
		var tMin, tMax sql.NullFloat64
		var lastCheck sql.NullTime
		var deviceName sql.NullString
		if err := rows.Scan(&p.ID, &p.DeviceID, &deviceName, &p.MetricName, &p.MetricUnit, &p.IntervalSec, &tMin, &tMax, &p.Enabled, &p.CreatedAt, &p.UpdatedAt, &lastCheck); err != nil {
			return nil, err
		}
		if deviceName.Valid {
			p.DeviceName = deviceName.String
		}
		if tMin.Valid {
			v := tMin.Float64
			p.ThresholdMin = &v
		}
		if tMax.Valid {
			v := tMax.Float64
			p.ThresholdMax = &v
		}
		if lastCheck.Valid {
			v := lastCheck.Time
			p.LastCheckAt = &v
		}
		result = append(result, p)
	}
	return result, rows.Err()
}

func (db *DB) UpdatePlanLastCheck(planID int64, t time.Time) error {
	_, err := db.Exec(`UPDATE inspection_plans SET last_check_at=?, updated_at=? WHERE id=?`, t, t, planID)
	return err
}

func (db *DB) GetPlansNeedingCheck(now time.Time) ([]*models.InspectionPlan, error) {
	rows, err := db.Query(`
		SELECT p.id, p.device_id, d.name, p.metric_name, p.metric_unit, p.interval_sec, p.threshold_min, p.threshold_max, p.enabled, p.created_at, p.updated_at, p.last_check_at
		FROM inspection_plans p LEFT JOIN devices d ON p.device_id=d.id
		WHERE p.enabled=1 AND (p.last_check_at IS NULL OR (strftime('%s', ?) - strftime('%s', p.last_check_at)) > p.interval_sec)
	`, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*models.InspectionPlan
	for rows.Next() {
		p := &models.InspectionPlan{}
		var tMin, tMax sql.NullFloat64
		var lastCheck sql.NullTime
		var deviceName sql.NullString
		if err := rows.Scan(&p.ID, &p.DeviceID, &deviceName, &p.MetricName, &p.MetricUnit, &p.IntervalSec, &tMin, &tMax, &p.Enabled, &p.CreatedAt, &p.UpdatedAt, &lastCheck); err != nil {
			return nil, err
		}
		if deviceName.Valid {
			p.DeviceName = deviceName.String
		}
		if tMin.Valid {
			v := tMin.Float64
			p.ThresholdMin = &v
		}
		if tMax.Valid {
			v := tMax.Float64
			p.ThresholdMax = &v
		}
		if lastCheck.Valid {
			v := lastCheck.Time
			p.LastCheckAt = &v
		}
		result = append(result, p)
	}
	return result, rows.Err()
}

func (db *DB) CreateRecord(r *models.InspectionRecord) error {
	now := time.Now()
	r.CreatedAt = now
	if r.ReportedAt.IsZero() {
		r.ReportedAt = now
	}
	res, err := db.Exec(
		`INSERT INTO inspection_records(plan_id, device_id, metric_name, metric_unit, raw_value, decision, note, operator, reported_at, created_at) VALUES(?,?,?,?,?,?,?,?,?,?)`,
		r.PlanID, r.DeviceID, r.MetricName, r.MetricUnit, r.RawValue, r.Decision, r.Note, r.Operator, r.ReportedAt, now,
	)
	if err != nil {
		return fmt.Errorf("insert record: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	r.ID = id
	return nil
}

func (db *DB) ListRecords(filter models.InspectionFilter) ([]*models.InspectionRecord, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	if filter.StartDate != nil {
		where = append(where, "r.reported_at >= ?")
		args = append(args, *filter.StartDate)
	}
	if filter.EndDate != nil {
		where = append(where, "r.reported_at <= ?")
		args = append(args, *filter.EndDate)
	}
	if filter.Status != nil {
		where = append(where, "r.decision = ?")
		args = append(args, *filter.Status)
	}
	if filter.DeviceID != nil {
		where = append(where, "r.device_id = ?")
		args = append(args, *filter.DeviceID)
	}
	if filter.DeviceType != nil {
		where = append(where, "d.device_type = ?")
		args = append(args, *filter.DeviceType)
	}
	q := fmt.Sprintf(`SELECT r.id, r.plan_id, r.device_id, d.name, r.metric_name, r.metric_unit, r.raw_value, r.decision, r.note, r.operator, r.reported_at, r.created_at FROM inspection_records r LEFT JOIN devices d ON r.device_id=d.id WHERE %s ORDER BY r.reported_at DESC`, strings.Join(where, " AND "))
	rows, err := db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*models.InspectionRecord
	for rows.Next() {
		r := &models.InspectionRecord{}
		var deviceName sql.NullString
		if err := rows.Scan(&r.ID, &r.PlanID, &r.DeviceID, &deviceName, &r.MetricName, &r.MetricUnit, &r.RawValue, &r.Decision, &r.Note, &r.Operator, &r.ReportedAt, &r.CreatedAt); err != nil {
			return nil, err
		}
		if deviceName.Valid {
			r.DeviceName = deviceName.String
		}
		result = append(result, r)
	}
	return result, rows.Err()
}

func (db *DB) CreateAlert(a *models.Alert) error {
	now := time.Now()
	a.CreatedAt = now
	a.UpdatedAt = now
	res, err := db.Exec(
		`INSERT INTO alerts(device_id, device_type, plan_id, record_id, severity, alert_type, message, status, raw_value, confirmed_by, confirmed_at, closed_by, closed_at, close_note, created_at, updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		a.DeviceID, a.DeviceType, toNullInt64(a.PlanID), toNullInt64(a.RecordID), a.Severity, a.AlertType, a.Message, a.Status, toNullFloat64(a.RawValue),
		toNullString(""), toNullTime(nil), toNullString(""), toNullTime(nil), a.CloseNote, now, now,
	)
	if err != nil {
		return fmt.Errorf("insert alert: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	a.ID = id
	return nil
}

func (db *DB) GetAlert(id int64) (*models.Alert, error) {
	row := db.QueryRow(`
		SELECT a.id, a.device_id, d.name, a.device_type, a.plan_id, a.record_id, a.severity, a.alert_type, a.message, a.status, a.raw_value, a.confirmed_by, a.confirmed_at, a.closed_by, a.closed_at, a.close_note, a.created_at, a.updated_at
		FROM alerts a LEFT JOIN devices d ON a.device_id=d.id WHERE a.id=?
	`, id)
	a := &models.Alert{}
	var (
		deviceName  sql.NullString
		planID      sql.NullInt64
		recordID    sql.NullInt64
		rawValue    sql.NullFloat64
		confirmedBy sql.NullString
		confirmedAt sql.NullTime
		closedBy    sql.NullString
		closedAt    sql.NullTime
	)
	err := row.Scan(&a.ID, &a.DeviceID, &deviceName, &a.DeviceType, &planID, &recordID, &a.Severity, &a.AlertType, &a.Message, &a.Status, &rawValue, &confirmedBy, &confirmedAt, &closedBy, &closedAt, &a.CloseNote, &a.CreatedAt, &a.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if deviceName.Valid {
		a.DeviceName = deviceName.String
	}
	if planID.Valid {
		a.PlanID = &planID.Int64
	}
	if recordID.Valid {
		a.RecordID = &recordID.Int64
	}
	if rawValue.Valid {
		a.RawValue = &rawValue.Float64
	}
	if confirmedBy.Valid {
		a.ConfirmedBy = &confirmedBy.String
	}
	if confirmedAt.Valid {
		a.ConfirmedAt = &confirmedAt.Time
	}
	if closedBy.Valid {
		a.ClosedBy = &closedBy.String
	}
	if closedAt.Valid {
		a.ClosedAt = &closedAt.Time
	}
	return a, nil
}

func (db *DB) ListAlerts(filter models.AlertFilter) ([]*models.Alert, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	if filter.StartDate != nil {
		where = append(where, "a.created_at >= ?")
		args = append(args, *filter.StartDate)
	}
	if filter.EndDate != nil {
		where = append(where, "a.created_at <= ?")
		args = append(args, *filter.EndDate)
	}
	if filter.Status != nil {
		where = append(where, "a.status = ?")
		args = append(args, *filter.Status)
	}
	if filter.Severity != nil {
		where = append(where, "a.severity = ?")
		args = append(args, *filter.Severity)
	}
	if filter.DeviceID != nil {
		where = append(where, "a.device_id = ?")
		args = append(args, *filter.DeviceID)
	}
	if filter.DeviceType != nil {
		where = append(where, "a.device_type = ?")
		args = append(args, *filter.DeviceType)
	}
	q := fmt.Sprintf(`SELECT a.id, a.device_id, d.name, a.device_type, a.plan_id, a.record_id, a.severity, a.alert_type, a.message, a.status, a.raw_value, a.confirmed_by, a.confirmed_at, a.closed_by, a.closed_at, a.close_note, a.created_at, a.updated_at FROM alerts a LEFT JOIN devices d ON a.device_id=d.id WHERE %s ORDER BY a.created_at DESC`, strings.Join(where, " AND "))
	rows, err := db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*models.Alert
	for rows.Next() {
		a := &models.Alert{}
		var (
			deviceName  sql.NullString
			planID      sql.NullInt64
			recordID    sql.NullInt64
			rawValue    sql.NullFloat64
			confirmedBy sql.NullString
			confirmedAt sql.NullTime
			closedBy    sql.NullString
			closedAt    sql.NullTime
		)
		if err := rows.Scan(&a.ID, &a.DeviceID, &deviceName, &a.DeviceType, &planID, &recordID, &a.Severity, &a.AlertType, &a.Message, &a.Status, &rawValue, &confirmedBy, &confirmedAt, &closedBy, &closedAt, &a.CloseNote, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		if deviceName.Valid {
			a.DeviceName = deviceName.String
		}
		if planID.Valid {
			a.PlanID = &planID.Int64
		}
		if recordID.Valid {
			a.RecordID = &recordID.Int64
		}
		if rawValue.Valid {
			a.RawValue = &rawValue.Float64
		}
		if confirmedBy.Valid {
			a.ConfirmedBy = &confirmedBy.String
		}
		if confirmedAt.Valid {
			a.ConfirmedAt = &confirmedAt.Time
		}
		if closedBy.Valid {
			a.ClosedBy = &closedBy.String
		}
		if closedAt.Valid {
			a.ClosedAt = &closedAt.Time
		}
		result = append(result, a)
	}
	return result, rows.Err()
}

func (db *DB) ConfirmAlert(id int64, operator string) error {
	now := time.Now()
	_, err := db.Exec(
		`UPDATE alerts SET status=?, confirmed_by=?, confirmed_at=?, updated_at=? WHERE id=? AND status=?`,
		models.AlertStatusConfirmed, operator, now, now, id, models.AlertStatusPending,
	)
	return err
}

func (db *DB) CloseAlert(id int64, operator, note string) error {
	now := time.Now()
	result, err := db.Exec(
		`UPDATE alerts SET status=?, closed_by=?, closed_at=?, close_note=?, updated_at=? WHERE id=? AND status IN (?,?)`,
		models.AlertStatusClosed, operator, now, note, now, id, models.AlertStatusPending, models.AlertStatusConfirmed,
	)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("alert already closed or not found")
	}
	return nil
}

func (db *DB) HasActiveTimeoutAlert(deviceID int64, planID int64) (bool, error) {
	row := db.QueryRow(
		`SELECT COUNT(*) FROM alerts WHERE device_id=? AND plan_id=? AND alert_type='timeout' AND status IN (?,?)`,
		deviceID, planID, models.AlertStatusPending, models.AlertStatusConfirmed,
	)
	var count int
	if err := row.Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (db *DB) ListAlertRules() ([]*models.AlertRule, error) {
	rows, err := db.Query(`SELECT id, device_type, severity, trigger_type, message, enabled, created_at FROM alert_rules ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*models.AlertRule
	for rows.Next() {
		r := &models.AlertRule{}
		var enabled int
		if err := rows.Scan(&r.ID, &r.DeviceType, &r.Severity, &r.TriggerType, &r.Message, &enabled, &r.CreatedAt); err != nil {
			return nil, err
		}
		r.Enabled = enabled == 1
		result = append(result, r)
	}
	return result, rows.Err()
}

func (db *DB) GetAlertRule(deviceType models.DeviceType, triggerType string) (*models.AlertRule, error) {
	row := db.QueryRow(`SELECT id, device_type, severity, trigger_type, message, enabled, created_at FROM alert_rules WHERE device_type=? AND trigger_type=? AND enabled=1`, deviceType, triggerType)
	r := &models.AlertRule{}
	var enabled int
	err := row.Scan(&r.ID, &r.DeviceType, &r.Severity, &r.TriggerType, &r.Message, &enabled, &r.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	r.Enabled = enabled == 1
	return r, nil
}

func (db *DB) GetAlertRuleByID(id int64) (*models.AlertRule, error) {
	row := db.QueryRow(`SELECT id, device_type, severity, trigger_type, message, enabled, created_at FROM alert_rules WHERE id=?`, id)
	r := &models.AlertRule{}
	var enabled int
	err := row.Scan(&r.ID, &r.DeviceType, &r.Severity, &r.TriggerType, &r.Message, &enabled, &r.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	r.Enabled = enabled == 1
	return r, nil
}

func (db *DB) GetAlertRuleByDeviceTypeAndTrigger(deviceType models.DeviceType, triggerType string) (*models.AlertRule, error) {
	row := db.QueryRow(`SELECT id, device_type, severity, trigger_type, message, enabled, created_at FROM alert_rules WHERE device_type=? AND trigger_type=?`, deviceType, triggerType)
	r := &models.AlertRule{}
	var enabled int
	err := row.Scan(&r.ID, &r.DeviceType, &r.Severity, &r.TriggerType, &r.Message, &enabled, &r.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	r.Enabled = enabled == 1
	return r, nil
}

func (db *DB) CreateAlertRule(r *models.AlertRule) error {
	now := time.Now()
	r.CreatedAt = now
	enabledInt := 0
	if r.Enabled {
		enabledInt = 1
	}
	res, err := db.Exec(
		`INSERT INTO alert_rules(device_type, severity, trigger_type, message, enabled, created_at) VALUES(?,?,?,?,?,?)`,
		r.DeviceType, r.Severity, r.TriggerType, r.Message, enabledInt, now,
	)
	if err != nil {
		return fmt.Errorf("insert alert rule: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	r.ID = id
	return nil
}

func (db *DB) UpdateAlertRule(r *models.AlertRule) error {
	enabledInt := 0
	if r.Enabled {
		enabledInt = 1
	}
	result, err := db.Exec(
		`UPDATE alert_rules SET severity=?, message=?, enabled=? WHERE id=?`,
		r.Severity, r.Message, enabledInt, r.ID,
	)
	if err != nil {
		return fmt.Errorf("update alert rule: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("alert rule not found")
	}
	fresh, err := db.GetAlertRuleByID(r.ID)
	if err != nil {
		return err
	}
	if fresh != nil {
		r.DeviceType = fresh.DeviceType
		r.TriggerType = fresh.TriggerType
		r.CreatedAt = fresh.CreatedAt
		r.Enabled = fresh.Enabled
	}
	return nil
}

func (db *DB) SetAlertRuleEnabled(id int64, enabled bool) error {
	enabledInt := 0
	if enabled {
		enabledInt = 1
	}
	result, err := db.Exec(`UPDATE alert_rules SET enabled=? WHERE id=?`, enabledInt, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("alert rule not found")
	}
	return nil
}

func (db *DB) DeleteAlertRule(id int64) error {
	result, err := db.Exec(`DELETE FROM alert_rules WHERE id=?`, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("alert rule not found")
	}
	return nil
}
