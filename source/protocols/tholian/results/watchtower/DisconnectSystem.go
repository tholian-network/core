package watchtower

type DisconnectSystem struct {
	Result bool   `json:"result"`
	System string `json:"system"`
}
