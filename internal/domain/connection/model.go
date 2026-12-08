package connection

type Connection struct {
	ID               string `json:"id"`
	DisplayName      string `json:"displayName"`
	Email            string `json:"email"`
	ConnectionTypeID string `json:"connectionTypeId"`
	ConnectionType   string `json:"connectionType"`
}
