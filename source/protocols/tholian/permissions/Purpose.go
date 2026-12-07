package permissions

type Purpose string

const (
	PurposeForensics   Purpose = "forensics"
	PurposeIncident    Purpose = "incident"
	PurposeMaintenance Purpose = "maintenance"
	PurposeMitigation  Purpose = "mitigation"
	PurposeResponse    Purpose = "response"
)
