package optimisticmutable

import (
	"fmt"
	"sync/atomic"

	"beyond200ok/lostupdate/boss"
)

type OptimisticMutableBoss struct {
	health atomic.Int64
}

func New(initialHealth int) *OptimisticMutableBoss {
	b := &OptimisticMutableBoss{}
	b.health.Store(int64(initialHealth))
	return b
}

func (b *OptimisticMutableBoss) ReadHealth() int {
	return int(b.health.Load())
}

func (b *OptimisticMutableBoss) UpdateHealth(change boss.HealthChange) {
	for attempt := 1; ; attempt++ {
		healthSeen := b.health.Load()
		newHealth := healthSeen + int64(change.Amount)

		fmt.Printf(
			"%s attempt %d reads health = %d\n",
			change.Source,
			attempt,
			healthSeen,
		)

		if !b.health.CompareAndSwap(healthSeen, newHealth) {
			fmt.Printf("%s detects a conflict and retries\n", change.Source)
			continue
		}

		fmt.Printf("%s writes health = %d\n", change.Source, newHealth)
		return
	}
}
