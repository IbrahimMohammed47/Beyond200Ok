package unsharedmutable

import (
	"fmt"

	"beyond200ok/lostupdate/boss"
)

type command struct {
	change   *boss.HealthChange
	response chan int
	done     chan struct{}
}

type UnsharedMutableBoss struct {
	commands chan command
}

func New(initialHealth int) *UnsharedMutableBoss {
	b := &UnsharedMutableBoss{commands: make(chan command)}
	go b.ownHealth(initialHealth)
	return b
}

func (b *UnsharedMutableBoss) ReadHealth() int {
	response := make(chan int)
	b.commands <- command{response: response}
	return <-response
}

func (b *UnsharedMutableBoss) UpdateHealth(change boss.HealthChange) {
	done := make(chan struct{})
	b.commands <- command{change: &change, done: done}
	<-done
}

func (b *UnsharedMutableBoss) ownHealth(health int) {
	for command := range b.commands {
		if command.change != nil {
			fmt.Printf("%s reads health = %d\n", command.change.Source, health)
			health += command.change.Amount
			fmt.Printf("%s writes health = %d\n", command.change.Source, health)
			close(command.done)
			continue
		}

		command.response <- health
	}
}
