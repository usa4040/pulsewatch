package events

type IncidentOpened struct {
	IncidentID int64 `json:"incident_id"`
	MonitorID  int64 `json:"monitor_id"`
}

type IncidentResolved struct {
	IncidentID int64 `json:"incident_id"`
	MonitorID  int64 `json:"monitor_id"`
}
