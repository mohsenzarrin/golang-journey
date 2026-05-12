package main

import "fmt"

type Player struct {
	name      string
	health    uint
	maxHealth uint
	energy    uint
	maxEnergy uint
}

func (player *Player) addHealth(healh uint) {
	player.health += healh
	if player.health > player.maxHealth {
		player.health = player.health
	}
}
func (player *Player) applyDamage(damage uint) {
	if player.health-damage > player.maxHealth {
		player.maxHealth = 0
	}
}
func main() {
	player := Player{name: "ahmad", health: 100, maxHealth: 500, energy: 100, maxEnergy: 500}
	player.addHealth(1)
	player.applyDamage(100)
	player.addHealth(5)
}
