package dto

type GeofenceEvent struct {
	VehicleID string      `json:"vehicle_id"`
	Event     string      `json:"event"`
	Location  GeoLocation `json:"location"`
	Timestamp int64       `json:"timestamp"`
}

type GeoLocation struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}
