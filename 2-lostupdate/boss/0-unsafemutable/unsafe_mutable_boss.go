package unsafemutable

import (
	"fmt"

	"beyond200ok/lostupdate/boss"
)

type UnsafeMutableBoss struct {
	health int
}

func New(initialHealth int) *UnsafeMutableBoss {
	return &UnsafeMutableBoss{health: initialHealth}
}

func (b *UnsafeMutableBoss) ReadHealth() int {
	return b.health
}

func (b *UnsafeMutableBoss) UpdateHealth(change boss.HealthChange) {
	health := b.ReadHealth()

	fmt.Printf("%s reads health = %d\n", change.Source, health)

	newHealth := health + change.Amount
	b.health = newHealth
	fmt.Printf("%s writes health = %d\n", change.Source, newHealth)
}
