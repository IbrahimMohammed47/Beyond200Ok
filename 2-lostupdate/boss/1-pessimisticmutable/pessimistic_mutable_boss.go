package pessimisticmutable

import (
	"fmt"
	"sync"

	"beyond200ok/lostupdate/boss"
)

type PessimisticMutableBoss struct {
	health int
	lock   sync.Mutex
}

func New(initialHealth int) *PessimisticMutableBoss {
	return &PessimisticMutableBoss{health: initialHealth}
}

func (b *PessimisticMutableBoss) ReadHealth() int {
	b.lock.Lock()
	defer b.lock.Unlock()
	return b.health
}

func (b *PessimisticMutableBoss) UpdateHealth(change boss.HealthChange) {
	b.lock.Lock()
	defer b.lock.Unlock()

	health := b.health
	fmt.Printf("%s reads health = %d\n", change.Source, health)

	newHealth := health + change.Amount
	b.health = newHealth
	fmt.Printf("%s writes health = %d\n", change.Source, newHealth)
}
