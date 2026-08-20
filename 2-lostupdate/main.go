package main

import (
	"fmt"
	"time"

	"beyond200ok/lostupdate/boss"
	unsafemutable "beyond200ok/lostupdate/boss/0-unsafemutable"
	pessimisticmutable "beyond200ok/lostupdate/boss/1-pessimisticmutable"
	optimisticmutable "beyond200ok/lostupdate/boss/2-optimisticmutable"
	unsharedmutable "beyond200ok/lostupdate/boss/3-unsharedmutable"
)

func main() {
	implementations := struct {
		Unsafe      boss.Boss
		Pessimistic boss.Boss
		Optimistic  boss.Boss
		Unshared    boss.Boss
	}{
		Unsafe:      unsafemutable.New(100),
		Pessimistic: pessimisticmutable.New(100),
		Optimistic:  optimisticmutable.New(100),
		Unshared:    unsharedmutable.New(100),
	}

	// selectedBoss := implementations.Unsafe
	selectedBoss := implementations.Pessimistic
	// selectedBoss := implementations.Optimistic
	// selectedBoss := implementations.Unshared

	run(selectedBoss)
}

func run(b boss.Boss) {
	go b.UpdateHealth(boss.HealthChange{Source: "Knight", Amount: -20})
	go b.UpdateHealth(boss.HealthChange{Source: "Mage", Amount: -30})

	// Keep main alive long enough for both attacks to finish.
	time.Sleep(100 * time.Millisecond)

	finalHealth := b.ReadHealth()
	expectedHealth := 50

	fmt.Println("\n======= Result =======")
	fmt.Printf("Expected health:   %d\n", expectedHealth)
	fmt.Printf("Actual health:   %d\n", finalHealth)
	if finalHealth == expectedHealth {
		fmt.Println("✅")
	} else {
		fmt.Println("❌")
	}
}
