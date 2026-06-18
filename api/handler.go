package api

import (
	"encoding/json"
	"fmt"
	"inspection-center/models"
	"inspection-center/service"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func parseInt64Param(r *http.Request, name string) (int64, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return 0, nil
	}
	return strconv.ParseInt(v, 10, 64)
}

func parseTimeParam(r *http.Request, name string) (*time.Time, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return nil, nil
	}
	for _, layout := range []string{"2006-01-02", "2006-01-02T15:04:05Z07:00", time.RFC3339} {
		t, err := time.Parse(layout, v)
		if err == nil {
			return &t, nil
		}
	}
	return nil, fmt.Errorf("invalid time format for %s", name)
}

func parseDeviceTypeParam(r *http.Request, name string) (*models.DeviceType, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return nil, nil
	}
	dt := models.DeviceType(v)
	return &dt, nil
}

func parseSeverityParam(r *http.Request, name string) (*models.SeverityLevel, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return nil, nil
	}
	s := models.SeverityLevel(v)
	return &s, nil
}

func parseAlertStatusParam(r *http.Request, name string) (*models.AlertStatus, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return nil, nil
	}
	s := models.AlertStatus(v)
	return &s, nil
}

func parseInspectionStatusParam(r *http.Request, name string) (*models.InspectionStatus, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return nil, nil
	}
	s := models.InspectionStatus(v)
	return &s, nil
}

func decodeJSON(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/devices", h.devices)
	mux.HandleFunc("/api/devices/", h.deviceByID)
	mux.HandleFunc("/api/plans", h.plans)
	mux.HandleFunc("/api/plans/", h.planByID)
	mux.HandleFunc("/api/records", h.records)
	mux.HandleFunc("/api/report", h.exportReport)
	mux.HandleFunc("/api/alerts", h.alerts)
	mux.HandleFunc("/api/alerts/", h.alertByID)
	mux.HandleFunc("/api/alert-rules", h.alertRules)
	mux.HandleFunc("/api/alert-rules/", h.alertRuleByID)
	mux.HandleFunc("/api/inspect", h.reportInspection)
	mux.HandleFunc("/api/check-timeouts", h.checkTimeouts)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
}

func (h *Handler) devices(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		dt, err := parseDeviceTypeParam(r, "device_type")
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		list, err := h.svc.ListDevices(dt)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, list)
	case http.MethodPost:
		var d models.Device
		if err := decodeJSON(r, &d); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		if err := h.svc.CreateDevice(&d); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusCreated, d)
	default:
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
	}
}

func (h *Handler) deviceByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/api/devices/"):]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid id"))
		return
	}
	switch r.Method {
	case http.MethodGet:
		d, err := h.svc.GetDevice(id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		if d == nil {
			writeError(w, http.StatusNotFound, fmt.Errorf("not found"))
			return
		}
		writeJSON(w, http.StatusOK, d)
	case http.MethodPut:
		var d models.Device
		if err := decodeJSON(r, &d); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		d.ID = id
		if err := h.svc.UpdateDevice(&d); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, d)
	case http.MethodDelete:
		if err := h.svc.DeleteDevice(id); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
	default:
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
	}
}

func (h *Handler) plans(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		deviceID, err := parseInt64Param(r, "device_id")
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		var devPtr *int64
		if deviceID > 0 {
			devPtr = &deviceID
		}
		list, err := h.svc.ListPlans(devPtr)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, list)
	case http.MethodPost:
		var p models.InspectionPlan
		if err := decodeJSON(r, &p); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		if err := h.svc.CreatePlan(&p); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusCreated, p)
	default:
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
	}
}

func (h *Handler) planByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/api/plans/"):]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid id"))
		return
	}
	p, err := h.svc.GetPlan(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if p == nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("not found"))
		return
	}
	writeJSON(w, http.StatusOK, p)
}

type ReportInspectionRequest struct {
	PlanID     int64     `json:"plan_id"`
	RawValue   float64   `json:"raw_value"`
	Operator   string    `json:"operator"`
	Note       string    `json:"note"`
	ReportedAt time.Time `json:"reported_at"`
}

func (h *Handler) reportInspection(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		return
	}
	var req ReportInspectionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.ReportedAt.IsZero() {
		req.ReportedAt = time.Now()
	}
	record, alert, err := h.svc.ReportInspection(req.PlanID, req.RawValue, req.Operator, req.Note, req.ReportedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"record": record,
		"alert":  alert,
	})
}

func (h *Handler) checkTimeouts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		return
	}
	alerts, err := h.svc.CheckTimeouts(time.Now())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"alerts_generated": len(alerts),
		"alerts":           alerts,
	})
}

func (h *Handler) records(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		return
	}
	start, err := parseTimeParam(r, "start_date")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	end, err := parseTimeParam(r, "end_date")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	status, err := parseInspectionStatusParam(r, "status")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	deviceID, err := parseInt64Param(r, "device_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	deviceType, err := parseDeviceTypeParam(r, "device_type")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var devPtr *int64
	if deviceID > 0 {
		devPtr = &deviceID
	}
	filter := models.InspectionFilter{
		StartDate:  start,
		EndDate:    end,
		Status:     status,
		DeviceID:   devPtr,
		DeviceType: deviceType,
	}
	list, err := h.svc.ListRecords(filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *Handler) exportReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		return
	}
	start, err := parseTimeParam(r, "start_date")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	end, err := parseTimeParam(r, "end_date")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	status, err := parseInspectionStatusParam(r, "status")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	deviceID, err := parseInt64Param(r, "device_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	deviceType, err := parseDeviceTypeParam(r, "device_type")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var devPtr *int64
	if deviceID > 0 {
		devPtr = &deviceID
	}
	filter := models.InspectionFilter{
		StartDate:  start,
		EndDate:    end,
		Status:     status,
		DeviceID:   devPtr,
		DeviceType: deviceType,
	}
	filename := fmt.Sprintf("inspection_report_%s.csv", time.Now().Format("20060102_150405"))
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	if err := h.svc.ExportReportCSV(w, filter); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
}

func (h *Handler) alerts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		return
	}
	start, err := parseTimeParam(r, "start_date")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	end, err := parseTimeParam(r, "end_date")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	status, err := parseAlertStatusParam(r, "status")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	severity, err := parseSeverityParam(r, "severity")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	deviceID, err := parseInt64Param(r, "device_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	deviceType, err := parseDeviceTypeParam(r, "device_type")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var devPtr *int64
	if deviceID > 0 {
		devPtr = &deviceID
	}
	filter := models.AlertFilter{
		StartDate:  start,
		EndDate:    end,
		Status:     status,
		Severity:   severity,
		DeviceID:   devPtr,
		DeviceType: deviceType,
	}
	list, err := h.svc.ListAlerts(filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

type AlertActionRequest struct {
	Operator string `json:"operator"`
	Note     string `json:"note"`
}

func (h *Handler) alertByID(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path[len("/api/alerts/"):]
	parts := splitPath(path)
	if len(parts) < 1 {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid path"))
		return
	}
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid id"))
		return
	}
	if len(parts) == 1 {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
			return
		}
		a, err := h.svc.GetAlert(id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		if a == nil {
			writeError(w, http.StatusNotFound, fmt.Errorf("not found"))
			return
		}
		writeJSON(w, http.StatusOK, a)
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		return
	}
	var req AlertActionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	switch parts[1] {
	case "confirm":
		a, err := h.svc.ConfirmAlert(id, req.Operator)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, a)
	case "close":
		a, err := h.svc.CloseAlert(id, req.Operator, req.Note)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, a)
	default:
		writeError(w, http.StatusBadRequest, fmt.Errorf("unknown action"))
	}
}

func splitPath(p string) []string {
	var parts []string
	for _, s := range splitByte(p, '/') {
		if s != "" {
			parts = append(parts, s)
		}
	}
	return parts
}

func splitByte(s string, b byte) []string {
	var result []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			result = append(result, s[start:i])
			start = i + 1
		}
	}
	result = append(result, s[start:])
	return result
}

func (h *Handler) alertRules(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := h.svc.ListAlertRules()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, list)
	case http.MethodPost:
		var rl models.AlertRule
		if err := decodeJSON(r, &rl); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		created, err := h.svc.CreateAlertRule(&rl)
		if err != nil {
			if strings.Contains(err.Error(), "已存在") {
				writeError(w, http.StatusConflict, err)
			} else if strings.Contains(err.Error(), "无效") || strings.Contains(err.Error(), "不能为空") {
				writeError(w, http.StatusBadRequest, err)
			} else {
				writeError(w, http.StatusInternalServerError, err)
			}
			return
		}
		writeJSON(w, http.StatusCreated, created)
	default:
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
	}
}

type UpdateAlertRuleRequest struct {
	Severity models.SeverityLevel `json:"severity"`
	Message  string               `json:"message"`
	Enabled  *bool                `json:"enabled,omitempty"`
}

type ToggleAlertRuleRequest struct {
	Enabled *bool `json:"enabled"`
}

func (h *Handler) alertRuleByID(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path[len("/api/alert-rules/"):]
	parts := splitPath(path)
	if len(parts) < 1 {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid path"))
		return
	}
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid id"))
		return
	}
	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			rl, err := h.svc.GetAlertRule(id)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err)
				return
			}
			if rl == nil {
				writeError(w, http.StatusNotFound, fmt.Errorf("not found"))
				return
			}
			writeJSON(w, http.StatusOK, rl)
		case http.MethodPut:
			var req UpdateAlertRuleRequest
			if err := decodeJSON(r, &req); err != nil {
				writeError(w, http.StatusBadRequest, err)
				return
			}
			updated, err := h.svc.UpdateAlertRule(id, req.Severity, req.Message, req.Enabled)
			if err != nil {
				if strings.Contains(err.Error(), "不存在") {
					writeError(w, http.StatusNotFound, err)
				} else if strings.Contains(err.Error(), "无效") {
					writeError(w, http.StatusBadRequest, err)
				} else {
					writeError(w, http.StatusInternalServerError, err)
				}
				return
			}
			writeJSON(w, http.StatusOK, updated)
		case http.MethodDelete:
			if err := h.svc.DeleteAlertRule(id); err != nil {
				if strings.Contains(err.Error(), "不存在") {
					writeError(w, http.StatusNotFound, err)
				} else {
					writeError(w, http.StatusInternalServerError, err)
				}
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
		default:
			writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		}
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		return
	}
	switch parts[1] {
	case "enable":
		var req ToggleAlertRuleRequest
		if err := decodeJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		if req.Enabled == nil {
			writeError(w, http.StatusBadRequest, fmt.Errorf("enabled 不能为空"))
			return
		}
		rl, err := h.svc.SetAlertRuleEnabled(id, *req.Enabled)
		if err != nil {
			if strings.Contains(err.Error(), "不存在") {
				writeError(w, http.StatusNotFound, err)
			} else {
				writeError(w, http.StatusInternalServerError, err)
			}
			return
		}
		writeJSON(w, http.StatusOK, rl)
	default:
		writeError(w, http.StatusBadRequest, fmt.Errorf("unknown action"))
	}
}
