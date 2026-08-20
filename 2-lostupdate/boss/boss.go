package boss

type HealthChange struct {
	Source string `json:"source"`
	Amount int    `json:"amount"`
}

type Boss interface {
	ReadHealth() int
	UpdateHealth(change HealthChange)
}
