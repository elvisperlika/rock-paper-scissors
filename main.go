package main

import (
	"fmt"
	"math/rand"
	"time"
)

type Move struct {
	name   string
	player *Player
}

type Player struct {
	name  string
	wins  int
	wait  chan Move
	inBox chan string
}

type Referee struct {
	p1     *Player
	p2     *Player
	logger chan string
}

func (r Referee) Monitor() {
	for {
		time.Sleep(2 * time.Second)

		r.p1.inBox <- "GO"
		r.p2.inBox <- "GO"

		move1 := <-r.p1.wait
		move2 := <-r.p2.wait

		r.logger <- fmt.Sprintf("Player %s did move %s", r.p1.name, move1.name)
		r.logger <- fmt.Sprintf("Player %s did move %s", r.p2.name, move2.name)
		var winner = winner(move1, move2)
		if winner == nil {
			r.logger <- "It's a draw!"
		} else {
			winner.wins += 1
			r.logger <- fmt.Sprintf("The winner is %s! It has %d wins.", winner.name, winner.wins)
		}
	}
}

func winner(m1 Move, m2 Move) *Player {
	if m1.name == m2.name {
		return nil
	}
	if (m1.name == "🪨" && m2.name == "✂️") ||
		(m1.name == "📜" && m2.name == "🪨") ||
		(m1.name == "✂️" && m2.name == "📜") {
		return m1.player
	}
	return m2.player
}

func (p Player) Play() {
	for {
		if <-p.inBox == "GO" {
			r := rand.Intn(3)
			var moveName string
			switch r {
			case 0:
				moveName = "🪨"
			case 1:
				moveName = "📜"
			case 2:
				moveName = "✂️"
			}
			p.wait <- Move{name: moveName, player: &p}
		}
	}
}

func main() {
	mainLogger := make(chan string)
	alice := Player{
		name:  "Alice",
		wins:  0,
		wait:  make(chan Move, 1),
		inBox: make(chan string)}
	bob := Player{
		name:  "Bob",
		wins:  0,
		wait:  make(chan Move, 1),
		inBox: make(chan string)}

	referee := Referee{p1: &alice, p2: &bob, logger: mainLogger}

	fmt.Println("🪨,📜,✂️, GO!")
	fmt.Println(alice.name, "VS", bob.name)

	go referee.Monitor()
	go alice.Play()
	go bob.Play()

	for msg := range mainLogger {
		fmt.Println(msg)
	}
}
