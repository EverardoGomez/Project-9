package main

import rl "github.com/gen2brain/raylib-go/raylib"

/*
	For this project I couldn't figure out how to get the FSM to work at the start.
	So I coded player 1 with manual changes and had I designed it with that in mind.
	When I begun on player 2 I realized why the FSM wasn't working and it was cause I
	never actually set a state at the start. Facepalm. So I implemented it for player 2
	and left the old method for player 1 cause I thought it would make the code more interesting
	since the FSM code is mainly based off of the slides. :)

	I would probably just each player their own FSM if I had realized earlier.
	It's also hold back to block which is a little awkawrd with no block stun but i'm too smooth
	brain to figure out how to have something on the level of street fighter. So this is more like
	shimmy and take pot shots at each other.
*/

func main() {
	rl.InitWindow(800, 450, "Camera Swap")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	speed := 200
	reset := false
	player1 := Player{
		Hitbox: rl.NewRectangle(350, 300, 50, 100),
		Health: 100,
		Anim:   Idle,
		State:  Neutral,
	}
	player2 := Player{
		Hitbox: rl.NewRectangle(450, 300, 50, 100),
		Health: 100,
		Anim:   Idle,
		State:  Neutral,
	}

	idle := rl.LoadTexture("Sprites\\Idle.png")
	walk := rl.LoadTexture("Sprites\\walk.png")
	punch := rl.LoadTexture("Sprites\\punch.png")
	idleAnimation := NewAnimation("idle", idle, 3, 0.12)
	walkAnimation := NewAnimation("walk", walk, 3, 0.12)
	punchAnimation := NewAnimation("punch", punch, 3, 0.12)

	fsm := NewAnimationFSM()
	fsm.AddAnimation(idleAnimation)
	fsm.AddAnimation(walkAnimation)
	fsm.AddAnimation(punchAnimation)

	fsm.ChangeState("idle")

	for !rl.WindowShouldClose() {
		if !reset {
			rl.BeginDrawing()

			rl.ClearBackground(rl.Black)

			rl.DrawRectangleRec(player1.Hitbox, rl.Blue)
			rl.DrawRectangleRec(player2.Hitbox, rl.Beige)

			// Determines player 1's animations
			if player1.Anim == Idle {
				idleAnimation.DrawAnimation(rl.NewVector2(player1.Hitbox.X, player1.Hitbox.Y))
				idleAnimation.UpdateAnimation()
			}
			if player1.Anim == Walk {
				walkAnimation.DrawAnimation(rl.NewVector2(player1.Hitbox.X, player1.Hitbox.Y))
				walkAnimation.UpdateAnimation()
			}
			if player1.Anim == Punch {
				punchAnimation.DrawAnimation(rl.NewVector2(player1.Hitbox.X, player1.Hitbox.Y))
				punchAnimation.UpdateAnimation()
			}

			// Draws Player 2's animations
			fsm.DrawFSM(rl.NewVector2(player2.Hitbox.X, player2.Hitbox.Y))

			// Player Movement
			if rl.IsKeyDown(rl.KeyA) {
				player1.Anim = Walk
				dx := -float32(speed) * rl.GetFrameTime()
				var dy float32 = 0
				if canMove(&player1, &player2, dx, dy) {
					player1.Hitbox.X += dx
				}
				player1.State = Block
			}
			if rl.IsKeyReleased(rl.KeyA) {
				player1.Anim = Idle
			}
			if rl.IsKeyDown(rl.KeyD) {
				player1.Anim = Walk
				dx := float32(speed) * rl.GetFrameTime()
				var dy float32 = 0
				if canMove(&player1, &player2, dx, dy) {
					player1.Hitbox.X += dx
				}
				player1.State = Neutral
			}
			if rl.IsKeyReleased(rl.KeyD) {
				player1.Anim = Idle
			}
			if rl.IsKeyDown(rl.KeyLeft) {
				fsm.ChangeState("walk")
				dx := rl.GetFrameTime() * -float32(speed)
				var dy float32 = 0
				if canMove(&player2, &player1, dx, dy) {
					player2.Hitbox.X += dx
				}
				player2.State = Neutral
			}

			if rl.IsKeyReleased(rl.KeyLeft) {
				fsm.ChangeState("idle")
			}

			if rl.IsKeyDown(rl.KeyRight) {
				fsm.ChangeState("walk")
				dx := rl.GetFrameTime() * float32(speed)
				var dy float32 = 0
				if canMove(&player2, &player1, dx, dy) {
					player2.Hitbox.X += dx
				}
				player2.State = Block
			}

			if rl.IsKeyReleased(rl.KeyRight) {
				fsm.ChangeState("idle")
			}

			// Player 1 Attacks
			if rl.IsKeyPressed(rl.KeyF) {
				player1.Anim = Punch
				tempRect := rl.NewRectangle(player1.Hitbox.X+50, player1.Hitbox.Y+40, 30, 30)
				DamageCheck(&player2, tempRect)
			}
			if rl.IsKeyReleased(rl.KeyF) {
				player1.Anim = Idle
			}

			// Player 2 Attacks
			if rl.IsKeyPressed(rl.KeyL) {
				fsm.ChangeState("punch")
				tempRect := rl.NewRectangle(player2.Hitbox.X-50, player2.Hitbox.Y+40, 30, 30)
				DamageCheck(&player1, tempRect)
			}
			if rl.IsKeyReleased(rl.KeyL) {
				fsm.ChangeState("idle")
			}

			// This handles the health bars for the players
			rl.DrawRectangle(10, 10, 200, 40, rl.White)
			rl.DrawRectangle(10, 10, int32(player1.Health)*2, 40, rl.Red)
			rl.DrawRectangle(590, 10, 200, 40, rl.White)
			rl.DrawRectangle(590, 10, int32(player2.Health)*2, 40, rl.Red)

			// This checks to see if either player dies to send them to the death screen
			if player1.Health <= 0 || player2.Health <= 0 {
				reset = true
			}

			rl.EndDrawing()
		} else {
			rl.BeginDrawing()

			// This is the death text
			rl.ClearBackground(rl.Black)
			if player1.Health <= 0 {
				rl.DrawText("Player 2 Wins!\nPress R to Restart", 200, 300, 50, rl.White)
			} else if player2.Health <= 0 {
				rl.DrawText("Player 1 Wins!\nPress R to Restart", 200, 300, 50, rl.White)
			} else {
				rl.DrawText("It's a draw ):\nPress R to Restart", 200, 300, 50, rl.White)
			}

			// This restarts the game and puts the players back to the start.
			if rl.IsKeyPressed(rl.KeyR) {
				reset = false
				player1.Health = 100
				player2.Health = 100
				player1.Hitbox.X = 350
				player2.Hitbox.X = 450
				player1.Anim = Idle
				fsm.ChangeState("idle")
			}

			rl.EndDrawing()
		}

	}
}

// This controls whether the players can be damaged or not
type PlayerState int

const (
	Block = iota
	Neutral
)

// The garbage I came up with. So in a sense its my bootleg FS.
type AnimState int

const (
	Idle = iota
	Walk
	Punch
)

type Player struct {
	Hitbox rl.Rectangle
	Health int
	State  PlayerState
	Anim   AnimState
}

// This checks the collisions of the players so they can't run into each other or get unstuck inside of each other.
func canMove(p1 *Player, p2 *Player, dx float32, dy float32) bool {
	overlapping := rl.CheckCollisionRecs(p1.Hitbox, p2.Hitbox)

	newHitbox := p1.Hitbox
	newHitbox.X += dx
	newHitbox.Y += dy

	nextOverlap := rl.CheckCollisionRecs(newHitbox, p2.Hitbox)

	if overlapping && !nextOverlap {
		return true
	}

	return !nextOverlap
}

// This checks to see if the attack lands; if it does it checks to see if the opponent was blocking
func DamageCheck(p *Player, r rl.Rectangle) {
	if rl.CheckCollisionRecs(p.Hitbox, r) {
		if p.State != Block {
			p.Health -= 10
		}
	}
}
